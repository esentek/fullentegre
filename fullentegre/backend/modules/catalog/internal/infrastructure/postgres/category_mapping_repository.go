// ROL:     DRIVEN ADAPTER
//          application/port.go'daki CategoryMappingRepository port'unu PostgreSQL
//          ile karşılar (ADR-0006, ADR-0016).
// KALIP:   Repository (DDD) + Adapter (GoF, yapısal)

package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fullentegre/modules/catalog/internal/domain"
)

// CategoryMappingRepo, uç kategori eşleşmelerinin deposu.
//
// SATICI KİMLİĞİ TAŞIMIYOR, bu bilinçli. Eşleşme kurulum geneli bir veri:
// Trendyol'daki "Şapka"nın Hepsiburada karşılığı hangi satıcıya bakılırsa
// bakılsın aynı. Satıcı kimliği yalnız HANGİ PAZARYERLERİNİN sorulacağını
// belirliyor ve o karar uygulama katmanında, bağlı pazaryerleri listesinde
// veriliyor (ADR-0036 kayıt sahipliği kuralı satıcıya ait kayıtlar için).
type CategoryMappingRepo struct {
	pool *pgxpool.Pool
}

func NewCategoryMappingRepo(pool *pgxpool.Pool) *CategoryMappingRepo {
	return &CategoryMappingRepo{pool: pool}
}

// mappingColumns, eşleşme okumalarının ortak kolon listesi.
//
// TEK YERDE: iki okuma (For ve ForMany) aynı kolonları aynı sırada istiyor
// ve tarama kodu ortak. Ayrı yazılsalardı birine kolon eklenip diğerine
// eklenmediğinde tarama sessizce kayardı.
const mappingColumns = `
		source_marketplace, source_external_id,
		target_marketplace, target_external_id, target_name, target_path,
		attribute_id, attribute_name,
		attribute_value_id, attribute_value_name, status`

// scanMapping, bir satırı domain tipine çevirir.
func scanMapping(rows pgx.Rows) (domain.CategoryMapping, error) {
	var m domain.CategoryMapping
	var status string
	err := rows.Scan(&m.SourceMarketplace, &m.SourceExternalID,
		&m.TargetMarketplace, &m.TargetExternalID, &m.TargetName, &m.TargetPath,
		&m.AttributeID, &m.AttributeName,
		&m.AttributeValueID, &m.AttributeValueName, &status)
	m.Status = domain.CategoryMappingStatus(status)
	return m, err
}

// For, bir uç kategorinin bütün eşleşme satırlarını döndürür.
//
// KOŞULSUZ SATIR ÖNCE: sıralama öznitelik kimliğine göre, koşulsuz satırın
// kimliği sıfır olduğu için başa geliyor. Domain hangisinin kazandığına
// kendisi karar veriyor ama deterministik sıra testleri okunur kılıyor.
func (r *CategoryMappingRepo) For(ctx context.Context,
	marketplace, externalID string) ([]domain.CategoryMapping, error) {

	rows, err := r.pool.Query(ctx, `
		SELECT `+mappingColumns+`
		FROM catalog.category_mappings
		WHERE source_marketplace = $1 AND source_external_id = $2
		ORDER BY target_marketplace, attribute_id, attribute_value_id`,
		marketplace, externalID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.CategoryMapping
	for rows.Next() {
		m, err := scanMapping(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// ForMany, birden fazla uç kategorinin satırlarını tek sorguda verir.
func (r *CategoryMappingRepo) ForMany(ctx context.Context, marketplace string,
	externalIDs []string) (map[string][]domain.CategoryMapping, error) {

	out := map[string][]domain.CategoryMapping{}
	if len(externalIDs) == 0 {
		return out, nil
	}

	rows, err := r.pool.Query(ctx, `
		SELECT `+mappingColumns+`
		FROM catalog.category_mappings
		WHERE source_marketplace = $1 AND source_external_id = ANY($2)
		ORDER BY source_external_id, target_marketplace,
		         attribute_id, attribute_value_id`,
		marketplace, externalIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		m, err := scanMapping(rows)
		if err != nil {
			return nil, err
		}
		out[m.SourceExternalID] = append(out[m.SourceExternalID], m)
	}
	return out, rows.Err()
}

// NotesFor, verilen uç kategorilerin uyarı metinlerini tek sorguda verir.
func (r *CategoryMappingRepo) NotesFor(ctx context.Context, marketplace string,
	externalIDs []string) (map[string]string, error) {

	out := map[string]string{}
	if len(externalIDs) == 0 {
		return out, nil
	}

	rows, err := r.pool.Query(ctx, `
		SELECT source_external_id, note
		FROM catalog.category_mapping_notes
		WHERE source_marketplace = $1 AND source_external_id = ANY($2)`,
		marketplace, externalIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var id, note string
		if err := rows.Scan(&id, &note); err != nil {
			return nil, err
		}
		out[id] = note
	}
	return out, rows.Err()
}

// Upsert, eşleşmeleri ve uyarıları yazar; var olanı günceller, çoğaltmaz.
//
// TEK İŞLEMDE: bozuk bir satırda yüklemenin tamamı geri alınıyor. Yarım
// yüklenmiş eşleşme tablosu, eksik olduğu belli olmayan bir tablo demek.
//
// UYARILAR AYNI İŞLEMDE: eşleşme yazılıp uyarı yazılmazsa kullanıcı o
// kategoride uyarı olduğunu hiç görmeden ilan açardı.
//
// ON CONFLICT (kaynak, hedef pazaryeri, öznitelik, değer): aynı uç
// kategorinin aynı pazaryerinde aynı öznitelik değeri için iki karşılığı
// olamaz. İkinci yükleme kaydı çoğaltmıyor, üstüne yazıyor.
func (r *CategoryMappingRepo) Upsert(ctx context.Context,
	mappings []domain.CategoryMapping,
	notes []domain.CategoryMappingNote) error {

	if len(mappings) == 0 && len(notes) == 0 {
		return nil
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	batch := &pgx.Batch{}
	for _, m := range mappings {
		batch.Queue(`
			INSERT INTO catalog.category_mappings (
				id, source_marketplace, source_external_id,
				target_marketplace, target_external_id,
				target_name, target_path,
				attribute_id, attribute_name,
				attribute_value_id, attribute_value_name, status)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
			ON CONFLICT (source_marketplace, source_external_id,
			             target_marketplace, attribute_id, attribute_value_id)
			DO UPDATE SET
				target_external_id   = EXCLUDED.target_external_id,
				target_name          = EXCLUDED.target_name,
				target_path          = EXCLUDED.target_path,
				attribute_name       = EXCLUDED.attribute_name,
				attribute_value_name = EXCLUDED.attribute_value_name,
				status               = EXCLUDED.status,
				updated_at           = now()`,
			uuid.NewString(), m.SourceMarketplace, m.SourceExternalID,
			m.TargetMarketplace, m.TargetExternalID,
			m.TargetName, m.TargetPath,
			m.AttributeID, m.AttributeName,
			m.AttributeValueID, m.AttributeValueName, string(m.Status))
	}
	for _, n := range notes {
		batch.Queue(`
			INSERT INTO catalog.category_mapping_notes (
				source_marketplace, source_external_id, note)
			VALUES ($1, $2, $3)
			ON CONFLICT (source_marketplace, source_external_id)
			DO UPDATE SET note = EXCLUDED.note, updated_at = now()`,
			n.SourceMarketplace, n.SourceExternalID, n.Note)
	}

	result := tx.SendBatch(ctx, batch)
	for i := 0; i < len(mappings)+len(notes); i++ {
		if _, err := result.Exec(); err != nil {
			_ = result.Close()
			return err
		}
	}
	if err := result.Close(); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// Count, yüklü eşleşme sayısını döndürür.
func (r *CategoryMappingRepo) Count(ctx context.Context) (int, error) {
	var quantity int
	err := r.pool.QueryRow(ctx,
		`SELECT count(*) FROM catalog.category_mappings`).Scan(&quantity)
	return quantity, err
}

// NoteCount, yüklü uyarı sayısını döndürür.
func (r *CategoryMappingRepo) NoteCount(ctx context.Context) (int, error) {
	var quantity int
	err := r.pool.QueryRow(ctx,
		`SELECT count(*) FROM catalog.category_mapping_notes`).Scan(&quantity)
	return quantity, err
}

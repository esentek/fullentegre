// ROL:     DRIVEN ADAPTER
//          application/port.go'daki CategoryChangeRepository port'unu PostgreSQL
//          ile karşılar (ADR-0006, ADR-0016).
// KALIP:   Repository (DDD) + Adapter (GoF, yapısal)

package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fullentegre/modules/catalog/internal/domain"
)

// CategoryChangeRepo, kategori değişiklik defterinin deposu.
type CategoryChangeRepo struct {
	pool *pgxpool.Pool
}

func NewCategoryChangeRepo(pool *pgxpool.Pool) *CategoryChangeRepo {
	return &CategoryChangeRepo{pool: pool}
}

const changeColumns = `
	sequence, marketplace, external_id, change_kind, category_path,
	coalesce(old_name, ''), coalesce(new_name, ''), detected_at`

// Append, değişiklikleri deftere ekler.
//
// TEK İŞLEMDE: yarım yazılmış bir senkron, kullanıcıya eksik değişiklik
// listesi gösterirdi ve eksik olduğu hiçbir yerde görünmezdi.
func (r *CategoryChangeRepo) Append(ctx context.Context,
	changes []domain.CategoryChange) (int, error) {

	if len(changes) == 0 {
		return 0, nil
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	batch := &pgx.Batch{}
	for _, d := range changes {
		var old, updated any
		if d.OldName != "" {
			old = d.OldName
		}
		if d.NewName != "" {
			updated = d.NewName
		}
		batch.Queue(`
			INSERT INTO catalog.category_changes (
				marketplace, external_id, change_kind,
				category_path, old_name, new_name)
			VALUES ($1, $2, $3, $4, $5, $6)`,
			d.Marketplace, d.ExternalID, string(d.Kind),
			d.CategoryPath, old, updated)
	}

	result := tx.SendBatch(ctx, batch)
	for range changes {
		if _, err := result.Exec(); err != nil {
			_ = result.Close()
			return 0, err
		}
	}
	if err := result.Close(); err != nil {
		return 0, err
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return len(changes), nil
}

// Since, verilen sıradan SONRAKİ değişiklikleri döndürür.
func (r *CategoryChangeRepo) Since(ctx context.Context,
	afterSequence int64, limit int) ([]domain.CategoryChange, error) {

	rows, err := r.pool.Query(ctx, `
		SELECT `+changeColumns+`
		FROM catalog.category_changes
		WHERE sequence > $1
		ORDER BY sequence
		LIMIT $2`, afterSequence, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return readChanges(rows)
}

// SinceTime, verilen andan SONRAKİ değişiklikleri döndürür.
//
// HİÇ OKUMAMIŞ KURULUM İÇİN. Sıra bilgisi yokken sıfırdan okunsa defterin
// tamamı dönerdi: kurulumdan önceki değişiklikler o kurulumu ilgilendirmiyor.
func (r *CategoryChangeRepo) SinceTime(ctx context.Context,
	after time.Time, limit int) ([]domain.CategoryChange, error) {

	rows, err := r.pool.Query(ctx, `
		SELECT `+changeColumns+`
		FROM catalog.category_changes
		WHERE detected_at > $1
		ORDER BY sequence
		LIMIT $2`, after, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return readChanges(rows)
}

// readChanges, satırları domain tipine çevirir.
func readChanges(rows pgx.Rows) ([]domain.CategoryChange, error) {
	var out []domain.CategoryChange
	for rows.Next() {
		var d domain.CategoryChange
		var kind string
		if err := rows.Scan(&d.Sequence, &d.Marketplace, &d.ExternalID,
			&kind, &d.CategoryPath, &d.OldName, &d.NewName,
			&d.DetectedAt); err != nil {
			return nil, err
		}
		d.Kind = domain.CategoryChangeKind(kind)
		out = append(out, d)
	}
	return out, rows.Err()
}

// ForMarketplace, bir pazaryerinin son değişikliklerini döndürür
// (ADR-0047 §5).
//
// YENİDEN ESKİYE: bildirim ekranı "en son ne oldu" sorusunu soruyor ve
// cevabın başı en yeni satır.
func (r *CategoryChangeRepo) ForMarketplace(ctx context.Context,
	marketplace string, limit int) ([]domain.CategoryChange, error) {

	if limit <= 0 {
		limit = 100
	}
	rows, err := r.pool.Query(ctx, `
		SELECT `+changeColumns+`
		  FROM catalog.category_changes
		 WHERE marketplace = $1
		 ORDER BY sequence DESC
		 LIMIT $2`, marketplace, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return readChanges(rows)
}

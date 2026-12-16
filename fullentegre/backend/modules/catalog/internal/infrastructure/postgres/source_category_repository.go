// ROL:     DRIVEN ADAPTER
//          application/port.go'daki SourceCategoryRepository port'unu PostgreSQL
//          ile karşılar (ADR-0006, ADR-0016).
// KALIP:   Repository (DDD) + Adapter (GoF, yapısal)

package postgres

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fullentegre/modules/catalog/internal/domain"
)

// SourceCategoryRepo, pazaryeri kategori ağacının deposu.
type SourceCategoryRepo struct {
	pool *pgxpool.Pool
}

func NewSourceCategoryRepo(pool *pgxpool.Pool) *SourceCategoryRepo {
	return &SourceCategoryRepo{pool: pool}
}

// sourceCategoryColumns, her okumada aynı sırayı garanti ediyor.
const sourceCategoryColumns = `
	marketplace, external_id, coalesce(parent_external_id, ''), name, path, is_leaf`

// Roots, ağacın en üst seviyesini döndürür.
func (r *SourceCategoryRepo) Roots(ctx context.Context, marketplace string) (
	[]domain.SourceCategory, error) {

	rows, err := r.pool.Query(ctx, `
		SELECT `+sourceCategoryColumns+`
		FROM catalog.marketplace_categories
		WHERE marketplace = $1 AND parent_external_id IS NULL
		ORDER BY name`, marketplace)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return readSourceCategories(rows)
}

// Children, bir kategorinin YALNIZ doğrudan çocuklarını döndürür.
func (r *SourceCategoryRepo) Children(ctx context.Context,
	marketplace, parentExternalID string) ([]domain.SourceCategory, error) {

	rows, err := r.pool.Query(ctx, `
		SELECT `+sourceCategoryColumns+`
		FROM catalog.marketplace_categories
		WHERE marketplace = $1 AND parent_external_id = $2
		ORDER BY name`, marketplace, parentExternalID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return readSourceCategories(rows)
}

// ChildCounts, verilen kategorilerin doğrudan çocuk sayılarını döndürür.
func (r *SourceCategoryRepo) ChildCounts(ctx context.Context, marketplace string,
	externalIDs []string) (map[string]int, error) {

	numbers := make(map[string]int, len(externalIDs))
	if len(externalIDs) == 0 {
		return numbers, nil
	}

	rows, err := r.pool.Query(ctx, `
		SELECT parent_external_id, count(*)
		FROM catalog.marketplace_categories
		WHERE marketplace = $1 AND parent_external_id = ANY($2)
		GROUP BY parent_external_id`, marketplace, externalIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var parent string
		var quantity int
		if err := rows.Scan(&parent, &quantity); err != nil {
			return nil, err
		}
		numbers[parent] = quantity
	}
	return numbers, rows.Err()
}

// Find, tek bir kategoriyi döndürür.
func (r *SourceCategoryRepo) Find(ctx context.Context,
	marketplace, externalID string) (domain.SourceCategory, bool, error) {

	var c domain.SourceCategory
	err := r.pool.QueryRow(ctx, `
		SELECT `+sourceCategoryColumns+`
		FROM catalog.marketplace_categories
		WHERE marketplace = $1 AND external_id = $2`,
		marketplace, externalID).
		Scan(&c.Marketplace, &c.ExternalID, &c.ParentExternalID,
			&c.Name, &c.Path, &c.Leaf)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.SourceCategory{}, false, nil
	}
	if err != nil {
		return domain.SourceCategory{}, false, err
	}
	return c, true, nil
}

// Search, adı aranan metni içeren UÇ kategorileri döndürür.
//
// ÖNCE BAŞTAN EŞLEŞENLER: "poşet" arayan kullanıcı "Çöp Poşeti"ni
// "Buzdolabı Poşeti Tutucu"dan önce görmek istiyor. Sıralama ikinci
// ölçütte yolun kısalığına bakıyor — sığ kategori genellikle daha genel.
func (r *SourceCategoryRepo) Search(ctx context.Context,
	marketplace, text string, limit int) ([]domain.SourceCategory, error) {

	pattern := "%" + escapedCategoryPattern(text) + "%"
	prefixPattern := escapedCategoryPattern(text) + "%"

	rows, err := r.pool.Query(ctx, `
		SELECT `+sourceCategoryColumns+`
		FROM catalog.marketplace_categories
		WHERE marketplace = $1
		  AND is_leaf
		  AND name ILIKE $2 ESCAPE '\'
		ORDER BY (name ILIKE $3 ESCAPE '\') DESC, length(path), name
		LIMIT $4`, marketplace, pattern, prefixPattern, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return readSourceCategories(rows)
}

// All, bir pazaryerinin ağacının tamamını döndürür.
//
// YALNIZ SENKRON KULLANIYOR. Ekran bu metodu çağırmıyor; on binlerce satır
// tek istekte taşınmıyor (ADR-0044 §5).
func (r *SourceCategoryRepo) All(ctx context.Context, marketplace string) (
	[]domain.SourceCategory, error) {

	rows, err := r.pool.Query(ctx, `
		SELECT `+sourceCategoryColumns+`
		FROM catalog.marketplace_categories
		WHERE marketplace = $1`, marketplace)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return readSourceCategories(rows)
}

// Replace, bir pazaryerinin ağacını yeni ağaçla değiştirir.
//
// TEK İŞLEMDE: ağaç yarım kalmış hâlde okunamaz. Senkron ortasında ekran
// açılırsa kullanıcı eksik ağaç görmemeli.
//
// SİL-YAZ, SATIR SATIR GÜNCELLEME DEĞİL. Ağacın tamamı zaten elimizde ve
// silinen kategorileri ayrıca bulmak gerekmiyor. Değişiklik defteri silme
// kayıtlarını ayrı tutuyor; tablodaki satırın kaybolması bilgi kaybı
// değil.
func (r *SourceCategoryRepo) Replace(ctx context.Context, marketplace string,
	tree []domain.SourceCategory) error {

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `
		DELETE FROM catalog.marketplace_categories
		WHERE marketplace = $1`, marketplace); err != nil {
		return err
	}

	rows := make([][]any, 0, len(tree))
	for _, c := range tree {
		var parent any
		if c.ParentExternalID != "" {
			parent = c.ParentExternalID
		}
		rows = append(rows, []any{
			uuid.NewString(), c.Marketplace, c.ExternalID, parent,
			c.Name, c.Path, c.Leaf,
		})
	}

	// COPY: on binlerce satır tek tek INSERT edilirse senkron dakikalar
	// sürüyor.
	if _, err := tx.CopyFrom(ctx,
		pgx.Identifier{"catalog", "marketplace_categories"},
		[]string{"id", "marketplace", "external_id", "parent_external_id",
			"name", "path", "is_leaf"},
		pgx.CopyFromRows(rows)); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// readSourceCategories, satırları domain tipine çevirir.
func readSourceCategories(rows pgx.Rows) ([]domain.SourceCategory, error) {
	var out []domain.SourceCategory
	for rows.Next() {
		var c domain.SourceCategory
		if err := rows.Scan(&c.Marketplace, &c.ExternalID,
			&c.ParentExternalID, &c.Name, &c.Path, &c.Leaf); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// escapedCategoryPattern, ILIKE desenindeki özel karakterleri kaçırır.
//
// Kullanıcı "%" yazarsa bütün ağaç dönerdi; "_" yazarsa tek harf joker
// olurdu. İkisi de aramayı kullanıcının kastetmediği bir şeye çevirir.
func escapedCategoryPattern(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(s)
}

// ExistingExternalIDs, verilen kimliklerden ağaçta gerçekten var olanları
// verir (ADR-0047 §4).
//
// TEK SORGU: kırık eşleşme tespiti bir seviyedeki bütün hedefleri birden
// soruyor. Kimlik başına sorgu açmak elli satırlık bir seviyede yüz sorgu
// ederdi.
func (r *SourceCategoryRepo) ExistingExternalIDs(ctx context.Context,
	marketplace string, externalIDs []string) (map[string]bool, error) {

	out := map[string]bool{}
	if len(externalIDs) == 0 {
		return out, nil
	}

	rows, err := r.pool.Query(ctx, `
		SELECT external_id
		  FROM catalog.marketplace_categories
		 WHERE marketplace = $1 AND external_id = ANY($2)`,
		marketplace, externalIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

// MarketplacesWithTree, ağacı çekilmiş pazaryerlerini verir (ADR-0047 §3).
//
// TEK SORGU, SEVİYE BAŞINA BİR KEZ: dört satırlık bir cevap ve kırık
// eşleşme tespitinin ön koşulu.
func (r *SourceCategoryRepo) MarketplacesWithTree(ctx context.Context) (
	map[string]bool, error) {

	rows, err := r.pool.Query(ctx, `
		SELECT DISTINCT marketplace FROM catalog.marketplace_categories`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := map[string]bool{}
	for rows.Next() {
		var marketplace string
		if err := rows.Scan(&marketplace); err != nil {
			return nil, err
		}
		out[marketplace] = true
	}
	return out, rows.Err()
}

// ROL:     DRIVEN ADAPTER
//          application/port.go'daki ProductCategoryRepository port'unu
//          PostgreSQL ile karşılar (ADR-0006, ADR-0016).
// KALIP:   Repository (DDD) + Adapter (GoF, yapısal)

package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// ProductCategoryRepo, ürün kategorisi deposu.
type ProductCategoryRepo struct {
	pool *pgxpool.Pool
}

func NewProductCategoryRepo(pool *pgxpool.Pool) *ProductCategoryRepo {
	return &ProductCategoryRepo{pool: pool}
}

// Create, kategoriyi yazar.
func (r *ProductCategoryRepo) Create(ctx context.Context,
	c *domain.ProductCategory) error {

	if c.SellerID == "" {
		return domain.ErrOwnerRequired()
	}
	_, err := r.pool.Exec(ctx, `
		INSERT INTO catalog.product_categories (id, seller_id, name, parent_id)
		VALUES ($1, $2, $3, NULLIF($4, '')::uuid)`,
		c.ID, c.SellerID, c.Name, c.ParentID)
	if err != nil {
		if isUniqueViolation(err) {
			return domain.ErrProductCategoryNameTaken(c.Name)
		}
		if isInvalidUUIDText(err) {
			return domain.ErrItemNotFound()
		}
		return err
	}
	return nil
}

// Update, kategorinin adını ve üstünü yazar.
func (r *ProductCategoryRepo) Update(ctx context.Context,
	c *domain.ProductCategory) error {

	if c.SellerID == "" {
		return domain.ErrOwnerRequired()
	}
	tag, err := r.pool.Exec(ctx, `
		UPDATE catalog.product_categories
		   SET name = $3, parent_id = NULLIF($4, '')::uuid, updated_at = now()
		 WHERE id = $1 AND seller_id = $2`,
		c.ID, c.SellerID, c.Name, c.ParentID)
	if err != nil {
		if isUniqueViolation(err) {
			return domain.ErrProductCategoryNameTaken(c.Name)
		}
		if isInvalidUUIDText(err) {
			return domain.ErrItemNotFound()
		}
		return err
	}
	// Satıcı eşleşmediyse hiçbir satır güncellenmiyor (ADR-0036).
	if tag.RowsAffected() == 0 {
		return domain.ErrItemNotFound()
	}
	return nil
}

// FindByID, kategoriyi satıcı kimliğiyle arar.
func (r *ProductCategoryRepo) FindByID(ctx context.Context,
	sellerID, categoryID string) (*domain.ProductCategory, error) {

	if sellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}
	var (
		c      domain.ProductCategory
		parent *string
	)
	err := r.pool.QueryRow(ctx, `
		SELECT id::text, seller_id::text, name, parent_id::text
		  FROM catalog.product_categories
		 WHERE id = $1 AND seller_id = $2`, categoryID, sellerID).
		Scan(&c.ID, &c.SellerID, &c.Name, &parent)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) || isInvalidUUIDText(err) {
			return nil, domain.ErrItemNotFound()
		}
		return nil, err
	}
	c.ParentID = emptyIfNull(parent)
	return &c, nil
}

// List, satıcının bütün kategorilerini ürün sayılarıyla verir.
//
// ÜRÜN SAYISI DOĞRUDAN bu kategoridekiler; alt kategorilerdekiler
// sayılmıyor. Toplamı isteyen ekran ağaçta kendisi toplar — iki sayıyı
// aynı kolonda vermek "burada kaç ürün var" sorusunu bulanıklaştırırdı.
func (r *ProductCategoryRepo) List(ctx context.Context,
	sellerID string) ([]application.ProductCategoryRow, error) {

	if sellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}
	rows, err := r.pool.Query(ctx, `
		SELECT c.id::text, c.name, c.parent_id::text,
		       (SELECT count(*) FROM catalog.products p
		         WHERE p.category_id = c.id) AS product_count
		  FROM catalog.product_categories c
		 WHERE c.seller_id = $1
		 ORDER BY c.name`, sellerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []application.ProductCategoryRow{}
	for rows.Next() {
		var (
			s      application.ProductCategoryRow
			parent *string
		)
		if err := rows.Scan(&s.ID, &s.Name, &parent, &s.ProductCount); err != nil {
			return nil, err
		}
		s.ParentID = emptyIfNull(parent)
		out = append(out, s)
	}
	return out, rows.Err()
}

// Descendants, kategorinin alt ağacındaki kimlikleri verir (kendisi dahil).
//
// ÖZYİNELEMELİ SORGU: döngü denetimi için gerekiyor ve ağaç derinliği
// bilinmiyor. `UNION` (ALL değil) kullanılıyor — veri bozulup döngü
// oluşmuşsa bile sorgu duruyor, sonsuza kadar dönmüyor.
func (r *ProductCategoryRepo) Descendants(ctx context.Context,
	sellerID, categoryID string) ([]string, error) {

	if sellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}
	rows, err := r.pool.Query(ctx, `
		WITH RECURSIVE alt AS (
		    SELECT id FROM catalog.product_categories
		     WHERE id = $1 AND seller_id = $2
		    UNION
		    SELECT c.id FROM catalog.product_categories c
		      JOIN alt ON c.parent_id = alt.id
		     WHERE c.seller_id = $2
		)
		SELECT id::text FROM alt`, categoryID, sellerID)
	if err != nil {
		if isInvalidUUIDText(err) {
			return nil, nil
		}
		return nil, err
	}
	defer rows.Close()

	out := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// Delete, kategoriyi siler ve kaç ürünün kategorisiz kaldığını söyler.
//
// ÜRÜNLER VE ALT KATEGORİLER SİLİNMİYOR: ikisinin de başvurusu
// `ON DELETE SET NULL`. Ürünler kategorisiz kalıyor, alt kategoriler köke
// çıkıyor.
func (r *ProductCategoryRepo) Delete(ctx context.Context,
	sellerID, categoryID string) (int, error) {

	if sellerID == "" {
		return 0, domain.ErrOwnerRequired()
	}

	// Sayı silmeden ÖNCE okunuyor: silindikten sonra o ürünlerin hangi
	// kategoriden koptuğu bilinemez.
	var uncategorizedCount int
	if err := r.pool.QueryRow(ctx, `
		SELECT count(*) FROM catalog.products
		 WHERE category_id = $1 AND seller_id = $2`,
		categoryID, sellerID).Scan(&uncategorizedCount); err != nil {
		if isInvalidUUIDText(err) {
			return 0, domain.ErrItemNotFound()
		}
		return 0, err
	}

	tag, err := r.pool.Exec(ctx, `
		DELETE FROM catalog.product_categories
		 WHERE id = $1 AND seller_id = $2`, categoryID, sellerID)
	if err != nil {
		return 0, err
	}
	if tag.RowsAffected() == 0 {
		return 0, domain.ErrItemNotFound()
	}
	return uncategorizedCount, nil
}

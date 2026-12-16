// ROL:     DRIVEN ADAPTER
//          application/port.go'daki BrandRepository port'unu PostgreSQL
//          ile karşılar (ADR-0006, ADR-0016).
//
//          Marka Katalog'da duruyor çünkü kalemin özniteliği, bir iş
//          ortağı değil; partners.business_partners rol taşıyan taraf
//          kayıtlarını tutuyor.
// KALIP:   Repository (DDD) + Adapter (GoF, yapısal)

package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fullentegre/modules/catalog/internal/application"
)

// BrandRepo, marka deposunun PostgreSQL uygulaması.
type BrandRepo struct {
	pool *pgxpool.Pool
}

func NewBrandRepo(pool *pgxpool.Pool) *BrandRepo { return &BrandRepo{pool: pool} }

func (r *BrandRepo) Create(ctx context.Context, sellerID, id, name string) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO catalog.brands (id, seller_id, name)
		VALUES ($1,$2,$3)`, id, sellerID, name)
	return err
}

// FindByName, aynı adlı markanın kimliğini döndürür; yoksa boş dize.
func (r *BrandRepo) FindByName(ctx context.Context, sellerID, name string) (string, error) {
	var id string
	err := r.pool.QueryRow(ctx, `
		SELECT id FROM catalog.brands
		 WHERE seller_id = $1 AND lower(btrim(name)) = lower(btrim($2))`,
		sellerID, name).Scan(&id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil
		}
		return "", err
	}
	return id, nil
}

func (r *BrandRepo) List(ctx context.Context, sellerID string) ([]application.NamedRecord, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, name FROM catalog.brands
		 WHERE seller_id = $1 ORDER BY name`, sellerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []application.NamedRecord{}
	for rows.Next() {
		var rec application.NamedRecord
		if err := rows.Scan(&rec.ID, &rec.Name); err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

// FindNameByID, markanın ADINI verir.
//
// Hareket marka kimliğini değil marka ADINI donduruyor: marka kaydı
// sonradan yeniden adlandırılırsa geçmiş hareket eski adı göstermeye devam
// etmek zorunda.
//
// Sorgu YALNIZ id ile çalışmıyor: satıcı koşulu WHERE'in parçası
// (ADR-0036). Bulunamazsa boş dize döner; yokluk hata değil.
func (r *BrandRepo) FindNameByID(ctx context.Context, sellerID, brandID string) (string, error) {
	var name string
	err := r.pool.QueryRow(ctx, `
		SELECT name FROM catalog.brands
		 WHERE id = $1 AND seller_id = $2`, brandID, sellerID).Scan(&name)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) || isInvalidUUIDText(err) {
			return "", nil
		}
		return "", err
	}
	return name, nil
}

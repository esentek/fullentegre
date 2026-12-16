// ROL:     DRIVEN ADAPTER
//          application/port.go'daki UnitRepository port'unu PostgreSQL
//          ile karşılar (ADR-0006, ADR-0016).
// KALIP:   Repository (DDD) + Adapter (GoF, yapısal)

package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fullentegre/modules/catalog/internal/domain"
)

// UnitRepo, birim deposunun PostgreSQL uygulaması.
type UnitRepo struct {
	pool *pgxpool.Pool
}

func NewUnitRepo(pool *pgxpool.Pool) *UnitRepo { return &UnitRepo{pool: pool} }

func (r *UnitRepo) Create(ctx context.Context, u *domain.UnitOfMeasure) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO catalog.units (id, seller_id, name)
		VALUES ($1,$2,$3)`, u.ID, u.SellerID, u.Name)
	if err != nil && isUniqueViolation(err) {
		// Aynı satıcıda iki kere "kg" olmaz. Handler zaten önceden sorup
		// var olanı döndürüyor; bu yol yarış durumunda devreye giriyor.
		return domain.ErrUnitNameRequired()
	}
	return err
}

// FindByName, aynı adlı birim olup olmadığını söyler.
//
// Karşılaştırma büyük küçük harf ve baştaki sondaki boşluk ayırmadan
// yapılıyor; indeks de aynı ifadeyle kurulduğu için kullanılıyor.
func (r *UnitRepo) FindByName(ctx context.Context, sellerID, name string) (*domain.UnitOfMeasure, error) {
	var u domain.UnitOfMeasure
	err := r.pool.QueryRow(ctx, `
		SELECT id, seller_id, name FROM catalog.units
		 WHERE seller_id = $1 AND lower(btrim(name)) = lower(btrim($2))`,
		sellerID, name).Scan(&u.ID, &u.SellerID, &u.Name)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *UnitRepo) List(ctx context.Context, sellerID string) ([]*domain.UnitOfMeasure, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, seller_id, name FROM catalog.units
		 WHERE seller_id = $1 ORDER BY name`, sellerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []*domain.UnitOfMeasure{}
	for rows.Next() {
		var u domain.UnitOfMeasure
		if err := rows.Scan(&u.ID, &u.SellerID, &u.Name); err != nil {
			return nil, err
		}
		out = append(out, &u)
	}
	return out, rows.Err()
}

// Names, verilen birimlerin adlarını döndürür.
//
// Üretim kaydı dondurulmuş kopyaya birim ADINI yazıyor, kimliğini değil:
// birim sonradan yeniden adlandırılsa bile kaydın anlattığı şey değişmesin.
func (r *UnitRepo) Names(ctx context.Context, sellerID string, unitIDs []string) (map[string]string, error) {
	out := map[string]string{}
	if len(unitIDs) == 0 {
		return out, nil
	}
	rows, err := r.pool.Query(ctx, `
		SELECT id, name FROM catalog.units
		 WHERE seller_id = $1 AND id = ANY($2)`, sellerID, unitIDs)
	if err != nil {
		if isInvalidUUIDText(err) {
			return out, nil
		}
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var id, name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		out[id] = name
	}
	return out, rows.Err()
}

// Rename, birimin yazımını düzeltir.
//
// Kimlik değişmediği için o birimi kullanan kalemler etkilenmiyor: kalem
// birime kimlikle bağlı, adla değil.
//
// Satıcı kimliği koşulda (ADR-0036): başka satıcının birimi bu sorguyla
// değiştirilemiyor.
func (r *UnitRepo) Rename(ctx context.Context, sellerID, unitID, name string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE catalog.units SET name = $3
		 WHERE seller_id = $1 AND id = $2`, sellerID, unitID, name)
	return err
}

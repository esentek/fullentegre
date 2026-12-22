// ROL:     DRIVEN ADAPTER
//          application/port.go'daki ListingOriginOverrideRepository
//          outbound port'unu PostgreSQL ile karşılar (ADR-0006, ADR-0016).
// KALIP:   Repository (DDD) + Adapter (GoF, yapısal)

package postgres

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"fullentegre/modules/listing/internal/application"
)

// ListingOriginOverrideRepo, kullanıcının elle verdiği menşe kararlarının
// deposu.
//
// NEDEN AYRI TABLO: menşe normalde koddan türüyor (ListingOrigin); bu
// tablo yalnız kuralın yanıldığı ilanlarda kullanıcının verdiği kararı
// saklıyor. Gerekçenin tamamı migrations/009'un başında.
type ListingOriginOverrideRepo struct {
	pool *pgxpool.Pool
}

func NewListingOriginOverrideRepo(pool *pgxpool.Pool) *ListingOriginOverrideRepo {
	return &ListingOriginOverrideRepo{pool: pool}
}

// Set, bir ilanın menşe kararını yazar; varsa üstüne yazar.
//
// UPSERT: aynı (satıcı, kanal, barkod, stok kodu) için ikinci kez karar
// verilince son karar geçerli. ON CONFLICT anahtarı tablonun birincil
// anahtarıyla birebir.
func (r *ListingOriginOverrideRepo) Set(ctx context.Context,
	sellerID string, ov application.ListingOriginOverride) error {

	_, err := r.pool.Exec(ctx, `
		INSERT INTO listing.listing_origin_overrides
			(seller_id, channel, barcode, merchant_sku, origin)
		VALUES ($1::uuid, $2, $3, $4, $5)
		ON CONFLICT (seller_id, channel, barcode, merchant_sku)
		DO UPDATE SET origin = EXCLUDED.origin, updated_at = now()`,
		sellerID, strings.TrimSpace(ov.Channel),
		strings.TrimSpace(ov.Barcode), strings.TrimSpace(ov.MerchantSKU),
		strings.TrimSpace(ov.Origin))
	return err
}

// ForSeller, satıcının bütün menşe kararlarını verir.
//
// TEK SORGU: ekran bir sayfa ilanı çizerken kararların tamamını bir kez
// okuyup bellekte eşliyor. Tablo satıcı başına küçük.
//
// GEÇERSİZ UUID METNİ BOŞ LİSTE: öyle bir satıcının kaydı zaten yok;
// sorgu 500 dönmüyor, liste boş dönüyor (öteki depolarla aynı davranış).
func (r *ListingOriginOverrideRepo) ForSeller(ctx context.Context,
	sellerID string) ([]application.ListingOriginOverride, error) {

	rows, err := r.pool.Query(ctx, `
		SELECT channel, barcode, merchant_sku, origin
		  FROM listing.listing_origin_overrides
		 WHERE seller_id = $1::uuid`, sellerID)
	if err != nil {
		if isInvalidUUIDText(err) {
			return []application.ListingOriginOverride{}, nil
		}
		return nil, err
	}
	defer rows.Close()

	out := []application.ListingOriginOverride{}
	for rows.Next() {
		var ov application.ListingOriginOverride
		if err := rows.Scan(&ov.Channel, &ov.Barcode, &ov.MerchantSKU,
			&ov.Origin); err != nil {
			return nil, err
		}
		out = append(out, ov)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

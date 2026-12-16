// ROL:     DRIVEN ADAPTER
//          application/port.go'daki CatalogVariantCodes outbound
//          port'unu Katalog modülünün dışa açık yüzüyle karşılar
//          (ADR-0012, ADR-0016, ADR-0055 §2).
// KALIP:   Adapter (GoF, yapısal) + Anti-Corruption Layer (DDD)

package gateway

import (
	"context"

	"fullentegre/modules/catalog"
	"fullentegre/modules/listing/internal/application"
)

// variantCodeReader, Katalog modülünün bu gateway'in kullandığı tek
// metodu.
//
// MODÜLÜN TAMAMINA BAĞLANILMIYOR: burada istenen tek şey "şu kod
// bizde hangi varyant". Dar arayüz, testte taklit etmeyi de
// kolaylaştırıyor.
type variantCodeReader interface {
	VariantsByCodes(ctx context.Context, sellerID string,
		codes []string) ([]catalog.ListingVariantMatch, error)
}

// CatalogVariantCodes, barkod ve satıcı kodundan varyant arar.
type CatalogVariantCodes struct {
	catalog variantCodeReader
}

func NewCatalogVariantCodes(c variantCodeReader) *CatalogVariantCodes {
	return &CatalogVariantCodes{catalog: c}
}

// FindByCodes, verilen kodların hangi varyanta karşılık geldiğini
// verir.
//
// ÇEVİRİ BURADA: Katalog'un eşleşme tipi Listeleme'nin kendi tipine
// dönüşüyor. İki context aynı tipi paylaşmıyor (ADR-0055 §2).
func (g *CatalogVariantCodes) FindByCodes(ctx context.Context,
	sellerID string, codes []string) (
	[]application.CatalogVariantMatch, error) {

	rows, err := g.catalog.VariantsByCodes(ctx, sellerID, codes)
	if err != nil {
		return nil, err
	}

	out := make([]application.CatalogVariantMatch, 0, len(rows))
	for _, v := range rows {
		out = append(out, application.CatalogVariantMatch{
			ProductID:   v.ProductID,
			VariantID:   v.VariantID,
			Barcode:     v.Barcode,
			MerchantSKU: v.MerchantSKU,
		})
	}
	return out, nil
}

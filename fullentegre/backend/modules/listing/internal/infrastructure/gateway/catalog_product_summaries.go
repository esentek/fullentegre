// ROL:     DRIVEN ADAPTER
//          application/port.go'daki CatalogProductSummaries outbound
//          port'unu Katalog modülünün dışa açık yüzüyle karşılar
//          (ADR-0012, ADR-0016, ADR-0055 §2).
// KALIP:   Adapter (GoF, yapısal) + Anti-Corruption Layer (DDD)

package gateway

import (
	"context"

	"fullentegre/modules/catalog"
	"fullentegre/modules/listing/internal/application"
)

// productSummaryReader, Katalog modülünün bu gateway'in kullandığı tek
// metodu.
//
// MODÜLÜN TAMAMINA BAĞLANILMIYOR: burada istenen tek şey "bu ürünün
// adı ve görseli ne". Dar arayüz, testte taklit etmeyi de
// kolaylaştırıyor.
type productSummaryReader interface {
	ProductSummariesByIDs(ctx context.Context, sellerID string,
		productIDs []string) ([]catalog.ListingProductSummary, error)
}

// CatalogProductSummaries, bağlı ana ürünlerin özetini okur.
type CatalogProductSummaries struct {
	catalog productSummaryReader
}

func NewCatalogProductSummaries(
	c productSummaryReader) *CatalogProductSummaries {

	return &CatalogProductSummaries{catalog: c}
}

// ByIDs, verilen ürünlerin özetini verir.
//
// ÇEVİRİ BURADA: Katalog'un özet tipi Listeleme'nin kendi tipine
// dönüşüyor. İki context aynı tipi paylaşmıyor (ADR-0055 §2).
func (g *CatalogProductSummaries) ByIDs(ctx context.Context,
	sellerID string, productIDs []string) (
	[]application.CatalogProductSummary, error) {

	rows, err := g.catalog.ProductSummariesByIDs(ctx, sellerID, productIDs)
	if err != nil {
		return nil, err
	}

	out := make([]application.CatalogProductSummary, 0, len(rows))
	for _, p := range rows {
		out = append(out, application.CatalogProductSummary{
			ID:           p.ID,
			Title:        p.Title,
			ImageURL:     p.ImageURL,
			VariantCount: p.VariantCount,
		})
	}
	return out, nil
}

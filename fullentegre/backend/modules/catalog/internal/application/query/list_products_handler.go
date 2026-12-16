// ROL:     INBOUND PORT
//          "Ürünleri listele" sorgusu ve handler'ı. Ürünün STOĞUNU bağlı
//          kalemlerin defterinden hesaplıyor.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"
	"strings"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// ListProductsRequest, ürün listesi isteği.
type ListProductsRequest struct {
	SellerID string `query:"seller_id"`

	// Search satış başlığında ve barkodda arıyor.
	Search string `query:"search"`
	// CategoryID boşsa bütün kategoriler.
	CategoryID string `query:"category_id"`

	Limit  int `query:"limit"`
	Offset int `query:"offset"`
}

// ListProductsHandler, ürün listesini döner.
//
// STOK BURADA HESAPLANIYOR, depoda değil. Ürün kaydında stok alanı yok
// (ADR-0043); bağlı kalemlerin bakiyesi okunup kaç adet ürün çıkabileceği
// bulunuyor.
type ListProductsHandler struct {
	products  application.ProductRepository
	items     application.ItemRepository
	movements application.MovementRepository
	units     application.UnitRepository
}

func NewListProductsHandler(
	products application.ProductRepository,
	items application.ItemRepository,
	movements application.MovementRepository,
	units application.UnitRepository,
) *ListProductsHandler {
	return &ListProductsHandler{
		products: products, items: items, movements: movements, units: units,
	}
}

// Handle, listeyi döner.
func (h *ListProductsHandler) Handle(ctx context.Context,
	req *ListProductsRequest) (*application.ProductListResponse, error) {

	if strings.TrimSpace(req.SellerID) == "" {
		return nil, domain.ErrOwnerRequired()
	}

	f := application.ProductFilter{
		SellerID:   req.SellerID,
		Search:     strings.TrimSpace(req.Search),
		CategoryID: strings.TrimSpace(req.CategoryID),
		Limit:      pageSize(req.Limit),
		Offset:     pageOffset(req.Offset),
	}
	rows, total, err := h.products.List(ctx, f)
	if err != nil {
		return nil, err
	}

	view, err := h.toProductRows(ctx, req.SellerID, rows)
	if err != nil {
		return nil, err
	}

	return &application.ProductListResponse{
		Products: view,
		Page:     application.Page{Total: total, Limit: f.Limit, Offset: f.Offset},
	}, nil
}

// toProductRows, depo satırlarını ekran görünümüne çevirir ve stoğu
// hesaplar.
//
// BAKİYELER TEK SORGUDA okunuyor. Ürün başına sorgu açılsa yüz ürünlük
// sayfa yüz sorgu ederdi; OnHand kalem kimliği listesi alıyor ve hepsini
// bir kerede veriyor.
func (h *ListProductsHandler) toProductRows(ctx context.Context, sellerID string,
	rows []application.ProductRow) ([]application.ProductRowView, error) {

	itemIDs := []string{}
	seen := map[string]bool{}
	for _, s := range rows {
		for _, b := range s.Items {
			if !seen[b.ItemID] {
				seen[b.ItemID] = true
				itemIDs = append(itemIDs, b.ItemID)
			}
		}
	}

	balances := map[string]domain.Quantity{}
	items := map[string]*domain.Item{}
	unitNames := map[string]string{}
	if len(itemIDs) > 0 {
		var err error
		balances, err = h.movements.OnHand(ctx, sellerID, itemIDs)
		if err != nil {
			return nil, err
		}
		unitIDs := []string{}
		for _, id := range itemIDs {
			it, err := h.items.FindByID(ctx, sellerID, id)
			if err != nil {
				// Kalem silinmiş olabilir; ürün satırı yine de
				// çizilmek zorunda, yalnız o bağ eksik görünüyor.
				continue
			}
			items[id] = it
			unitIDs = append(unitIDs, it.UnitID)
		}
		if len(unitIDs) > 0 {
			unitNames, err = h.units.Names(ctx, sellerID, unitIDs)
			if err != nil {
				return nil, err
			}
		}
	}

	out := make([]application.ProductRowView, 0, len(rows))
	for _, s := range rows {
		// SATIR TEK VARYANT GİBİ HESAPLANIYOR: listede ürünün BÜTÜN
		// kalemlerinin birleşimi duruyor ve satır tek bir stok sayısı
		// yazıyor. Varyant başına ayrışmış sayı ürün formunda
		// görünüyor (ADR-0049 §2).
		birlesik := domain.ProductVariant{Items: s.Items}
		limiting := birlesik.LimitingItem(balances)

		links := make([]application.ProductItemView, 0, len(s.Items))
		for _, b := range s.Items {
			g := application.ProductItemView{
				ItemID:   b.ItemID,
				Quantity: b.Quantity.String(),
				Balance:  balances[b.ItemID].String(),
			}
			if it := items[b.ItemID]; it != nil {
				g.ItemName = it.Name
				g.StockCode = it.StockCode
				g.UnitName = unitNames[it.UnitID]
			}
			links = append(links, g)
		}

		v := application.ProductRowView{
			ID: s.ID, Title: s.Title, Description: s.Description,
			BrandID: s.BrandID, BrandName: s.BrandName,
			CategoryID: s.CategoryID, CategoryName: s.CategoryName,
			SourceCategoryMarketplace: s.SourceCategoryMarketplace,
			SourceCategoryExternalID:  s.SourceCategoryExternalID,
			Barcode:                   s.Barcode,
			Stock:                     birlesik.StockFrom(balances).String(),
			Items:                     links,
			// VARYANT SAYISI SATIRDA: ekran stok ve fiyat kutusunu
			// buna bakıp yerleştiriyor — tek varyantlıda ürün
			// satırına, çok varyantlıda varyant başlığına.
			VariantCount: s.VariantCount,
			// VİTRİN GÖRSELİ: depo en küçük position'lı görseli aynı
			// sorguda veriyor, satır başına çağrı açılmıyor.
			ImageURL: s.ImageURL,
		}
		if s.SalePrice != nil {
			v.SalePrice = s.SalePrice.String()
		}
		if s.VATRate != nil {
			v.VATRate = s.VATRate.String()
		}
		// Kısıtlayan kalemin ADI yazılıyor: kullanıcı "stoğum neden az
		// görünüyor" sorusunun cevabını ipucunda okuyor. Tek kaleme
		// bağlı üründe anlamsız, o yüzden yalnız birden çok bağda.
		if len(s.Items) > 1 {
			if it := items[limiting]; it != nil {
				v.LimitingItemName = it.Name
			}
		}
		out = append(out, v)
	}
	return out, nil
}

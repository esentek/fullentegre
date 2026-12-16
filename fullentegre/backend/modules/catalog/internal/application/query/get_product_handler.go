// ROL:     INBOUND PORT
//          "Ürünü getir" sorgusu ve handler'ı: ürün düzeltme formunu
//          dolduruyor.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"
	"path/filepath"
	"strings"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// GetProductRequest, tek ürün isteği.
type GetProductRequest struct {
	ProductID string `params:"id"`
	SellerID  string `query:"seller_id"`
}

// GetProductHandler, ürünü bağlı kalemleriyle döner.
type GetProductHandler struct {
	list *ListProductsHandler

	// tree, akıllı kategorinin ADINI ve YOLUNU çözmek için.
	//
	// YALNIZ BURADA, listede değil: tek ürün için bir okuma kabul edilen
	// bedel, yüz ürünlük listede yüz okuma değil.
	tree application.SourceCategoryRepository
}

// NewGetProductHandler, liste handler'ını yeniden kullanır.
//
// AYNI ÇEVİRİ İKİ KEZ YAZILMIYOR: tek ürünün görünümü ile listedeki satır
// aynı alanları taşıyor ve stok hesabı da aynı. İki yerde yazılsa biri
// düzeltilip öteki unutulurdu.
func NewGetProductHandler(list *ListProductsHandler,
	tree application.SourceCategoryRepository) *GetProductHandler {
	return &GetProductHandler{list: list, tree: tree}
}

// Handle, ürünü döner.
func (h *GetProductHandler) Handle(ctx context.Context,
	req *GetProductRequest) (*application.ProductRowView, error) {

	if strings.TrimSpace(req.SellerID) == "" {
		return nil, domain.ErrOwnerRequired()
	}

	p, err := h.list.products.FindByID(ctx, req.SellerID, req.ProductID)
	if err != nil {
		return nil, err
	}

	// LİSTEDE GÖSTERİLEN FİYAT VE BARKOD İLK VARYANTIN: liste satırı tek
	// bir fiyat gösteriyor, oysa her varyantın kendi fiyatı var.
	var firstPrice, firstVAT *domain.Money
	firstBarcode := ""
	if len(p.Variants) > 0 {
		firstPrice = p.Variants[0].SalePrice
		firstVAT = p.Variants[0].VATRate
		firstBarcode = p.Variants[0].Barcode
	}

	row := application.ProductRow{
		ID: p.ID, Title: p.Title, Description: p.Description,
		SalePrice: firstPrice, VATRate: firstVAT,
		BrandID: p.BrandID, CategoryID: p.CategoryID,
		SourceCategoryMarketplace: p.SourceCategoryMarketplace,
		SourceCategoryExternalID:  p.SourceCategoryExternalID,
		Barcode:                   firstBarcode,
		VariantCount:              len(p.Variants),
		Items:                     p.ItemLinks(),
	}
	view, err := h.list.toProductRows(ctx, req.SellerID,
		[]application.ProductRow{row})
	if err != nil {
		return nil, err
	}
	if len(view) == 0 {
		return nil, domain.ErrItemNotFound()
	}

	// TEK ÜRÜN SORGUSUNDA VARYANTLAR VE GÖRSELLER DE DÖNÜYOR: form
	// bunları dolduruyor. Listede dönmüyorlar; yüz ürünlük sayfayı
	// binlerce satıra çevirirlerdi.
	view[0].OwnerPartnerID = p.OwnerPartnerID
	view[0].GroupCode = p.GroupCode
	view[0].SystemCode = p.SystemCode
	// VARYANT BAŞINA STOK: her varyantın kendi kalemleri var ve
	// pazaryerine giden sayı varyant başına (ADR-0049 §2).
	balances, err := h.variantBalances(ctx, req.SellerID, p)
	if err != nil {
		return nil, err
	}
	// KALEM ADI, STOK KODU VE BİRİMİ DE ÇÖZÜLÜYOR.
	//
	// Yalnız kimlik dönüyordu ve ekrandaki kalem tablosunda ad, stok
	// kodu ve birim kolonları boş kalıyordu: kullanıcı varyantın hangi
	// kaleme bağlı olduğunu göremiyordu.
	kalemler, birimler, err := h.variantItems(ctx, req.SellerID, p)
	if err != nil {
		return nil, err
	}
	view[0].Variants = toVariantViews(p.Variants, balances, kalemler,
		birimler)
	view[0].Images = toImageViews(p.Images)

	h.resolveSmartCategoryName(ctx, &view[0])
	return &view[0], nil
}

// variantBalances, ürünün bütün kalemlerinin bakiyesini TEK SORGUDA
// okur.
//
// VARYANT BAŞINA SORGU AÇILMIYOR: on varyantlı bir üründe on sorgu
// ederdi ve hepsi aynı deftere bakıyor.
func (h *GetProductHandler) variantBalances(ctx context.Context,
	sellerID string, p *domain.Product) (map[string]domain.Quantity, error) {

	seen := map[string]bool{}
	itemIDs := []string{}
	for _, v := range p.Variants {
		for _, b := range v.Items {
			if seen[b.ItemID] {
				continue
			}
			seen[b.ItemID] = true
			itemIDs = append(itemIDs, b.ItemID)
		}
	}
	if len(itemIDs) == 0 {
		return map[string]domain.Quantity{}, nil
	}
	return h.list.movements.OnHand(ctx, sellerID, itemIDs)
}

// variantItems, varyantlara bağlı kalemleri ve birim adlarını okur.
//
// TEK SORGUDA: varyant başına sorgu açmak on varyantlı bir üründe on
// sorgu ederdi.
func (h *GetProductHandler) variantItems(ctx context.Context,
	sellerID string, p *domain.Product) (
	map[string]*domain.Item, map[string]string, error) {

	kalemler := map[string]*domain.Item{}
	birimler := map[string]string{}

	unitIDs := []string{}
	for _, v := range p.Variants {
		for _, b := range v.Items {
			if _, varMi := kalemler[b.ItemID]; varMi {
				continue
			}
			it, err := h.list.items.FindByID(ctx, sellerID, b.ItemID)
			if err != nil {
				// KALEM SİLİNMİŞ OLABİLİR: ürün yine de okunmak
				// zorunda, yalnız o satır adsız görünüyor.
				continue
			}
			kalemler[b.ItemID] = it
			unitIDs = append(unitIDs, it.UnitID)
		}
	}
	if len(unitIDs) > 0 {
		adlar, err := h.list.units.Names(ctx, sellerID, unitIDs)
		if err != nil {
			return nil, nil, err
		}
		birimler = adlar
	}
	return kalemler, birimler, nil
}

// toVariantViews, varyantları yanıt tipine çevirir.
func toVariantViews(variants []domain.ProductVariant,
	balances map[string]domain.Quantity,
	kalemler map[string]*domain.Item,
	birimler map[string]string) []application.ProductVariantView {

	out := make([]application.ProductVariantView, 0, len(variants))
	for _, v := range variants {
		items := make([]application.ProductItemView, 0, len(v.Items))
		for _, b := range v.Items {
			satir := application.ProductItemView{
				ItemID:   b.ItemID,
				Quantity: b.Quantity.String(),
				Balance:  balances[b.ItemID].String(),
			}
			if it := kalemler[b.ItemID]; it != nil {
				satir.ItemName = it.Name
				satir.StockCode = it.StockCode
				satir.UnitName = birimler[it.UnitID]
			}
			items = append(items, satir)
		}
		out = append(out, application.ProductVariantView{
			ID:                v.ID,
			Position:          v.Position,
			Barcode:           v.Barcode,
			MerchantSKU:       v.MerchantSKU,
			ListPrice:         moneyText(v.ListPrice),
			SalePrice:         moneyText(v.SalePrice),
			VATRate:           moneyText(v.VATRate),
			DimensionalWeight: quantityText(v.DimensionalWeight),
			Label:             v.Label,
			Items:             items,
			Stock:             quantityText(v.Stock),
			ItemStock:         v.StockFrom(balances).String(),
			LimitingItemID:    v.LimitingItem(balances),
		})
	}
	return out
}

// toImageViews, görselleri yanıt tipine çevirir.
func toImageViews(images []domain.ProductImage) []application.ProductImageView {
	out := make([]application.ProductImageView, 0, len(images))
	for _, img := range images {
		// KİMLİK YOLDAN TÜRETİLİYOR, YOL DÖNMÜYOR. Düzenleme ekranı
		// ürünü okuyup aynı listeyi geri gönderiyor; kimlik dönmezse
		// yüklenmiş görsel ikinci kaydetmede kaynağını kaybediyor.
		imageID := ""
		if img.LocalPath != "" {
			imageID = filepath.Base(img.LocalPath)
		}
		out = append(out, application.ProductImageView{
			ID:          img.ID,
			Position:    img.Position,
			ImageID:     imageID,
			Source:      string(img.Source),
			OriginalURL: img.OriginalURL,
			PublicURL:   img.PublicURL,
			ContentType: img.ContentType,
			ByteSize:    img.ByteSize,
		})
	}
	return out
}

// moneyText, boş olabilen parayı metne çevirir.
func moneyText(m *domain.Money) string {
	if m == nil {
		return ""
	}
	return m.String()
}

// quantityText, boş olabilen miktarı metne çevirir.
func quantityText(q *domain.Quantity) string {
	if q == nil {
		return ""
	}
	return q.String()
}

// resolveSmartCategoryName, kaynaktaki kategorinin adını ve yolunu yazar.
//
// HATA YUTULUYOR ve bu bilinçli: kaynak kapalıyken ürün formu AÇILMAK
// ZORUNDA. Kategori kutusu kimliği gösterip adı gösteremiyor, ama
// kullanıcı fiyatı ya da barkodu düzeltmekten alıkonmuyor.
func (h *GetProductHandler) resolveSmartCategoryName(ctx context.Context,
	view *application.ProductRowView) {

	if h.tree == nil || view.SourceCategoryExternalID == "" {
		return
	}
	category, found, err := h.tree.Find(ctx,
		view.SourceCategoryMarketplace,
		view.SourceCategoryExternalID)
	if err != nil || !found {
		// BULUNAMAMASI DA HATA DEĞİL: senkronda silinen kategoriye bağlı
		// ürün hâlâ duruyor ve formu açılıyor.
		return
	}
	view.SourceCategoryName = category.Name
	view.SourceCategoryPath = category.Path
}

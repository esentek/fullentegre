// ROL:     INBOUND PORT
//          "Ürünü güncelle" use case'i: satış alanlarını ve kalem
//          bağlarını yeniden yazar.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"
	"strings"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// UpdateProductRequest, ürün düzeltme isteği.
type UpdateProductRequest struct {
	ProductID string `params:"id"`
	SellerID  string `json:"seller_id"`

	// OwnerPartnerID, malın sahibi iş ortağı (ADR-0048 §4).
	OwnerPartnerID string `json:"owner_partner_id"`

	Title       string `json:"title"`
	Description string `json:"description"`

	// SystemCode, kullanıcının İÇ KODU (ADR-0051 §1). Ürünün alanı.
	SystemCode string `json:"system_code"`

	BrandID string `json:"brand_id"`

	// CategoryID, SİSTEM modunun kategorisi.
	CategoryID string `json:"category_id"`

	// SourceCategory*, AKILLI modun kategorisi (ADR-0044).
	SourceCategoryMarketplace string `json:"source_category_marketplace"`
	SourceCategoryExternalID  string `json:"source_category_external_id"`

	// Items, Variants ve Images BAŞTAN YAZILIYOR: gelen liste tamamı.
	// Eksik gelen satır siliniyor. "Dokunma" diye bir hâl yok — ürünün
	// neyden oluştuğu her kaydetmede belli olmak zorunda.
	//
	// Varyant silinince ona bağlı kanal değerleri de düşüyor.
	Variants []ProductVariantInput `json:"variants"`
	Images   []ProductImageInput   `json:"images"`
}

// UpdateProductHandler, ürünü günceller.
//
// HİÇBİR HAREKET DOĞMUYOR. Ürün güncellemek satış yüzünü değiştirmek;
// deftere dokunmuyor.
type UpdateProductHandler struct {
	products   application.ProductRepository
	items      application.ItemRepository
	categories application.ProductCategoryRepository
	settings   application.CategorySettingsRepository
	tree       application.SourceCategoryRepository

	// images, yüklenen görselin kimliğinden yerel yolunu çözüyor.
	images application.ImageStore

	ids application.IDGenerator
}

func NewUpdateProductHandler(
	products application.ProductRepository,
	items application.ItemRepository,
	categories application.ProductCategoryRepository,
	settings application.CategorySettingsRepository,
	tree application.SourceCategoryRepository,
	images application.ImageStore,
	ids application.IDGenerator,
) *UpdateProductHandler {
	return &UpdateProductHandler{
		products: products, items: items, categories: categories,
		settings: settings, tree: tree, images: images, ids: ids,
	}
}

// Handle, ürünü günceller.
func (h *UpdateProductHandler) Handle(ctx context.Context,
	req *UpdateProductRequest) (*application.ProductRowView, error) {

	if strings.TrimSpace(req.SellerID) == "" {
		return nil, domain.ErrOwnerRequired()
	}

	p, err := h.products.FindByID(ctx, req.SellerID, req.ProductID)
	if err != nil {
		return nil, err
	}

	// ÖNCEKİ DEĞERLER GEÇİYOR: aktif olmayan modun kategorisi okunduğu
	// gibi geri yazılıyor, silinmiyor (ADR-0044 §8).
	choice, err := validateCategory(ctx, h.settings, h.tree, h.categories,
		req.SellerID, req.CategoryID,
		req.SourceCategoryMarketplace, req.SourceCategoryExternalID,
		p.CategoryID, p.SourceCategoryMarketplace, p.SourceCategoryExternalID)
	if err != nil {
		return nil, err
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		return nil, domain.ErrProductTitleRequired()
	}
	// VAR OLAN VARYANTLAR GEÇİYOR (ADR-0052): kimlikleri korunsun diye.
	variants, err := buildVariants(ctx, h.items, h.ids, p.SellerID, p.ID,
		req.Variants, p.Variants)
	if err != nil {
		return nil, err
	}
	images, err := buildImages(ctx, h.ids, h.images, h.products,
		p.SellerID, p.ID, req.Images, p.Images)
	if err != nil {
		return nil, err
	}

	description := strings.TrimSpace(req.Description)
	if description == "" {
		return nil, domain.ErrProductDescriptionRequired()
	}
	brandID := strings.TrimSpace(req.BrandID)
	if brandID == "" {
		return nil, domain.ErrProductBrandRequired()
	}
	owner := strings.TrimSpace(req.OwnerPartnerID)
	if owner == "" {
		return nil, domain.ErrProductOwnerRequired()
	}

	p.Title = title
	p.Description = description
	p.OwnerPartnerID = owner
	p.BrandID = brandID
	p.CategoryID = choice.CategoryID
	p.SystemCode = strings.TrimSpace(req.SystemCode)
	p.SystemCode = strings.TrimSpace(req.SystemCode)
	p.SourceCategoryMarketplace = choice.SourceMarketplace
	p.SourceCategoryExternalID = choice.SourceExternalID
	// KALEM BAĞI VARYANTLA BİRLİKTE YAZILIYOR (ADR-0049 §1): ürün
	// düzeyinde ayrı bir bağ listesi yok.
	// GRUP KODUNA DOKUNULMUYOR: kanal kartının kimliği, değişemez.
	if err := p.SetVariants(variants); err != nil {
		return nil, err
	}
	previous := p.Images
	if err := p.SetImages(images); err != nil {
		return nil, err
	}

	if err := h.products.Update(ctx, p); err != nil {
		return nil, err
	}

	// ÇIKARILAN GÖRSELİN HERKESE AÇIK KOPYASI SİLİNİYOR — kayıt
	// yazıldıktan SONRA ve arka planda. Silme başarısız olsa da
	// kullanıcının kaydı yerinde.
	releasePublicImages(ctx, h.products, h.images, p.SellerID,
		removedImages(previous, p.Images))
	return &application.ProductRowView{
		ID: p.ID, Title: p.Title, Description: p.Description,
		BrandID: p.BrandID, CategoryID: p.CategoryID,
		Barcode:      firstVariantBarcode(p.Variants),
		VariantCount: len(p.Variants),
		Items:        []application.ProductItemView{},
	}, nil
}

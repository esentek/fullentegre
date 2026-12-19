// ROL:     INBOUND PORT
//          "Ürün aç" use case'i: satış kaydını kurup kalemlere bağlar.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"
	"strings"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// ProductItemInput, ürünün bir kaleme bağı.
type ProductItemInput struct {
	ItemID string `json:"item_id"`
	// Quantity, BİR ADET üründe o kalemden kaç tane var. Ondalık alanlar
	// METİN olarak geliyor: JSON sayısına çevrilirse kayan noktaya düşüyor.
	Quantity string `json:"quantity"`
}

// ProductVariantInput, varyant satırı.
//
// Ondalık alanlar METİN olarak geliyor: JSON sayısına çevrilirse kayan
// noktaya düşüyor ve fiyat kuruş kaybediyor.
type ProductVariantInput struct {
	// ID, VAR OLAN varyantın kimliği (ADR-0052).
	//
	// EKRAN KAYITTAN OKUDUĞU KİMLİĞİ GERİ GÖNDERİYOR. Gönderilmezse
	// kayıt yeni varyant sayılır; kimliğe bağlı kanal yayını ve
	// öznitelik değerleri düşer. Yeni varyantta boş geliyor.
	ID string `json:"id"`

	// SİSTEM KODU ÜRÜNDE (ADR-0051 §1): varyantın değil ürünün alanı.
	Barcode     string `json:"barcode"`
	MerchantSKU string `json:"merchant_sku"`

	ListPrice string `json:"list_price"`
	SalePrice string `json:"sale_price"`
	VATRate   string `json:"vat_rate"`

	DimensionalWeight string `json:"dimensional_weight"`

	// Label, kullanıcının varyanta verdiği serbest ad (ADR-0049 §3).
	// Hiçbir pazaryerine gitmiyor.
	Label string `json:"label"`

	// Items, BU VARYANTIN kalemleri (ADR-0049 §1). En az bir satır
	// zorunlu: bağsız varyantın stoğu okunamıyor.
	Items []ProductItemInput `json:"items"`

	// Stock, PAZARYERİNE AÇILAN miktar (ADR-0050). Kullanıcı giriyor;
	// boş gelebiliyor.
	Stock string `json:"stock"`
}

// ProductImageInput, görsel satırı.
//
// İKİ KAYNAK: "url" yapıştırılan adres, "file" yüklenen dosya. Yüklenen
// dosyanın yolunu görsel yükleme ucu veriyor.
type ProductImageInput struct {
	Source string `json:"source"`

	// OriginalURL, "url" kaynağında yapıştırılan adres.
	OriginalURL string `json:"original_url"`

	// ImageID, "file" kaynağında yükleme ucunun döndürdüğü KİMLİK.
	//
	// YEREL YOL İSTEMCİDEN ALINMIYOR: sunucunun dosya yolu istemciye
	// sızmamalı ve istemci istediği yolu yazabilmemeli. Kimlik bizim
	// ürettiğimiz dosya adı; yol sunucuda çözülüyor.
	ImageID string `json:"image_id"`

	// PublicURL, yükleme ucunun döndürdüğü herkese açık adres.
	//
	// YALNIZ GERİYE UYUM İÇİN DURUYOR VE OKUNMUYOR: adres sunucunun
	// kendi kaydından geliyor (bkz. buildImages). İstemcinin yazdığı
	// adrese sunucu hiçbir zaman istek atmıyor.
	PublicURL string `json:"public_url"`

	ContentType string `json:"content_type"`
	ByteSize    int64  `json:"byte_size"`
}

// CreateProductRequest, ürün açma isteği.
type CreateProductRequest struct {
	SellerID string `json:"seller_id"`

	// OwnerPartnerID, malın sahibi iş ortağı (ADR-0048 §4).
	OwnerPartnerID string `json:"owner_partner_id"`

	Title       string `json:"title"`
	Description string `json:"description"`

	// SystemCode, kullanıcının İÇ KODU (ADR-0051 §1). Ürünün alanı:
	// bütün varyantlar aynı kodu paylaşıyor. Boş olabiliyor; doluysa
	// firma genelinde tekil.
	SystemCode string `json:"system_code"`

	BrandID string `json:"brand_id"`

	// CategoryID, SİSTEM modunun kategorisi.
	CategoryID string `json:"category_id"`

	// SourceCategory*, AKILLI modun kategorisi: pazaryerinin kendi
	// kimliği (ADR-0044). Kullanıcı tek kategori seçiyor; hangisinin
	// dolu geleceğini aktif mod belirliyor.
	SourceCategoryMarketplace string `json:"source_category_marketplace"`
	SourceCategoryExternalID  string `json:"source_category_external_id"`

	// KALEM BAĞI ÜRÜNDE DEĞİL VARYANTTA (ADR-0049 §1): her varyantın
	// kendi kalemleri ve adetleri var.
	Variants []ProductVariantInput `json:"variants"`
	Images   []ProductImageInput   `json:"images"`
}

// CreateProductHandler, ürünü açar.
//
// ÜRÜNE STOK YAZILMIYOR. Ürünün stoğu bağlı kalemlerin defterinden
// okunuyor (ADR-0043); bu komut hiçbir hareket doğurmuyor.
type CreateProductHandler struct {
	products   application.ProductRepository
	items      application.ItemRepository
	categories application.ProductCategoryRepository
	settings   application.CategorySettingsRepository
	tree       application.SourceCategoryRepository

	// images, yüklenen görselin kimliğinden yerel yolunu çözüyor.
	// Boş olabiliyor: yalnız adres yapıştırılan kurulumda gerekmiyor.
	images application.ImageStore

	ids application.IDGenerator
}

func NewCreateProductHandler(
	products application.ProductRepository,
	items application.ItemRepository,
	categories application.ProductCategoryRepository,
	settings application.CategorySettingsRepository,
	tree application.SourceCategoryRepository,
	images application.ImageStore,
	ids application.IDGenerator,
) *CreateProductHandler {
	return &CreateProductHandler{
		products: products, items: items, categories: categories,
		settings: settings, tree: tree, images: images, ids: ids,
	}
}

// Handle, ürünü açar.
func (h *CreateProductHandler) Handle(ctx context.Context,
	req *CreateProductRequest) (*application.ProductRowView, error) {

	if strings.TrimSpace(req.SellerID) == "" {
		return nil, domain.ErrOwnerRequired()
	}

	// Kategori AKTİF KAYNAĞA göre doğrulanıyor: akıllı modda uç kategori
	// şartı ve kaynağın ayakta olması aranıyor (ADR-0044 §6, §9).
	choice, err := validateCategory(ctx, h.settings, h.tree, h.categories,
		req.SellerID, req.CategoryID,
		req.SourceCategoryMarketplace, req.SourceCategoryExternalID,
		"", "", "")
	if err != nil {
		return nil, err
	}

	productID := h.ids.NewID()
	variants, err := buildVariants(ctx, h.items, h.ids, req.SellerID,
		productID, req.Variants, nil)
	if err != nil {
		return nil, err
	}
	images, err := buildImages(ctx, h.ids, h.images, h.products,
		req.SellerID, productID, req.Images, nil)
	if err != nil {
		return nil, err
	}

	p, err := domain.NewProduct(domain.NewProductRequest{
		ID:                        productID,
		SellerID:                  req.SellerID,
		OwnerPartnerID:            req.OwnerPartnerID,
		Title:                     req.Title,
		Description:               req.Description,
		BrandID:                   req.BrandID,
		CategoryID:                choice.CategoryID,
		SourceCategoryMarketplace: choice.SourceMarketplace,
		SourceCategoryExternalID:  choice.SourceExternalID,
		SystemCode:                req.SystemCode,
		Variants:                  variants,
		Images:                    images,
	})
	if err != nil {
		return nil, err
	}
	if err := h.products.Create(ctx, p); err != nil {
		return nil, err
	}

	return &application.ProductRowView{
		ID: p.ID, Title: p.Title, Description: p.Description,
		BrandID: p.BrandID, CategoryID: p.CategoryID,
		Barcode:      firstVariantBarcode(p.Variants),
		VariantCount: len(p.Variants),
		Items:        []application.ProductItemView{},
	}, nil
}

// buildVariants, istek satırlarını domain varyantlarına çevirir.
//
// SIRA İSTEĞİN SIRASIYLA: ekranda Varyant 1, Varyant 2 diye görünen şey
// bu. Domain sonradan yeniden numaralıyor, ama buradaki sıra o
// numaralamanın girdisi.
// mevcut, ürünün BUGÜNKÜ varyantları. Yeni üründe boş.
func buildVariants(ctx context.Context, items application.ItemRepository,
	ids application.IDGenerator, sellerID, productID string,
	inputs []ProductVariantInput,
	mevcut []domain.ProductVariant) ([]domain.ProductVariant, error) {

	// KİMLİK İKİ YOLDAN BULUNUYOR (ADR-0052 §2): istek kimliği
	// taşıyorsa o, taşımıyorsa BARKODU eşleşen varyantın kimliği.
	//
	// BARKOD YEDEĞİ GEREKLİ: eski bir istemci kimlik göndermiyor ve
	// göndermediğinde o varyantın pazaryeri bilgileri sessizce
	// silinirdi. Barkod zaten firma genelinde tekil (ADR-0051 §2).
	bilinen := map[string]bool{}
	barkodla := map[string]string{}
	for _, v := range mevcut {
		bilinen[v.ID] = true
		if v.Barcode != "" {
			barkodla[v.Barcode] = v.ID
		}
	}
	kimlikSec := func(in ProductVariantInput) string {
		if id := strings.TrimSpace(in.ID); id != "" && bilinen[id] {
			return id
		}
		if id := barkodla[domain.NormalizeBarcode(in.Barcode)]; id != "" {
			return id
		}
		return ids.NewID()
	}

	out := make([]domain.ProductVariant, 0, len(inputs))
	for i, in := range inputs {
		list, err := parseMoneyOrNil(in.ListPrice)
		if err != nil {
			return nil, err
		}
		sale, err := parseMoneyOrNil(in.SalePrice)
		if err != nil {
			return nil, err
		}
		vat, err := parseMoneyOrNil(in.VATRate)
		if err != nil {
			return nil, err
		}
		weight, err := parseQuantityOrNil(in.DimensionalWeight)
		if err != nil {
			return nil, err
		}
		// KALEM BAĞI VARYANT BAŞINA ÇÖZÜLÜYOR: her kalemin bu firmaya
		// ait olduğu ayrı ayrı sınanıyor (ADR-0048).
		links, err := resolveItemLinks(ctx, items, ids, sellerID, in.Items)
		if err != nil {
			return nil, err
		}
		stock, err := parseQuantityOrNil(in.Stock)
		if err != nil {
			return nil, err
		}

		v, err := domain.NewProductVariant(domain.NewVariantRequest{
			ID:                kimlikSec(in),
			SellerID:          sellerID,
			ProductID:         productID,
			Position:          i + 1,
			Barcode:           in.Barcode,
			MerchantSKU:       in.MerchantSKU,
			ListPrice:         list,
			SalePrice:         sale,
			VATRate:           vat,
			DimensionalWeight: weight,
			Label:             in.Label,
			Items:             links,
			Stock:             stock,
		})
		if err != nil {
			return nil, err
		}
		out = append(out, *v)
	}
	return out, nil
}

// buildImages, istek satırlarını domain görsellerine çevirir.
//
// YEREL YOL KİMLİKTEN ÇÖZÜLÜYOR: istemci yalnız yükleme ucunun verdiği
// kimliği geri gönderiyor. Yol istemciden alınsaydı kullanıcı istediği
// yolu yazabilirdi.
//
// SAHİPLİK DENETLENİYOR (ADR-0036): kimlik ya bu ürünün ZATEN bağlı bir
// görseli ya da bu satıcının yüklediği bir görsel olmak zorunda. Başka
// satıcının görsel kimliğini bilen biri onu kendi ürününe bağlayamıyor.
//
// HERKESE AÇIK ADRES İSTEMCİDEN ALINMIYOR: adres ve silme anahtarı
// sunucunun kendi kaydından geliyor. İstemcinin yazdığı adres kabul
// edilseydi sunucu gönderim öncesi o adrese istek atardı — istemci
// sunucuyu istediği adrese istek atmaya yönlendirebilirdi.
func buildImages(ctx context.Context, ids application.IDGenerator,
	store application.ImageStore, products application.ProductRepository,
	sellerID, productID string, inputs []ProductImageInput,
	existing []domain.ProductImage) ([]domain.ProductImage, error) {

	attached := make(map[string]domain.ProductImage, len(existing))
	for _, img := range existing {
		if img.Source == domain.ImageFromFile && img.LocalPath != "" {
			attached[img.LocalPath] = img
		}
	}

	out := make([]domain.ProductImage, 0, len(inputs))
	for i, in := range inputs {
		img := domain.ProductImage{
			ID:          ids.NewID(),
			SellerID:    sellerID,
			ProductID:   productID,
			Position:    i + 1,
			Source:      domain.ImageSource(strings.TrimSpace(in.Source)),
			OriginalURL: strings.TrimSpace(in.OriginalURL),
			ContentType: strings.TrimSpace(in.ContentType),
			ByteSize:    in.ByteSize,
		}

		if img.Source == domain.ImageFromFile {
			name := strings.TrimSpace(in.ImageID)
			if name == "" || store == nil {
				return nil, domain.ErrProductImageSourceInvalid()
			}
			localPath, err := store.PathFor(name)
			if err != nil {
				return nil, err
			}
			img.LocalPath = localPath

			if prev, ok := attached[localPath]; ok {
				// Ürünün zaten bağlı görseli: güncel adres ve anahtar
				// ürün kaydında (gönderimde yenilenmiş olabilir).
				img.PublicURL = prev.PublicURL
				img.PublicDeleteToken = prev.PublicDeleteToken
			} else {
				up, err := products.FindUploadedImage(ctx, sellerID, name)
				if err != nil {
					return nil, err
				}
				img.PublicURL = up.PublicURL
				img.PublicDeleteToken = up.PublicDeleteToken
			}
		}
		out = append(out, img)
	}
	return out, nil
}

// firstVariantBarcode, listede gösterilecek barkodu verir.
func firstVariantBarcode(variants []domain.ProductVariant) string {
	if len(variants) == 0 {
		return ""
	}
	return variants[0].Barcode
}

// resolveItemLinks, istek satırlarını domain bağlarına çevirir ve KALEM
// SAHİPLİĞİNİ denetler.
//
// Başka satıcının kalemi bağlanamıyor (ADR-0036): bağlanabilseydi ürünün
// stoğu bizim olmayan bir defterden okunurdu.
func resolveItemLinks(ctx context.Context, items application.ItemRepository,
	ids application.IDGenerator, sellerID string,
	entries []ProductItemInput) ([]domain.ProductItemLink, error) {

	if len(entries) == 0 {
		return nil, domain.ErrProductItemRequired()
	}
	out := make([]domain.ProductItemLink, 0, len(entries))
	for _, g := range entries {
		item := strings.TrimSpace(g.ItemID)
		if item == "" {
			return nil, domain.ErrProductItemRequired()
		}
		if _, err := items.FindByID(ctx, sellerID, item); err != nil {
			return nil, err
		}
		mustQuantity, err := domain.ParseQuantity(g.Quantity)
		if err != nil {
			return nil, err
		}
		out = append(out, domain.ProductItemLink{
			ID: ids.NewID(), ItemID: item, Quantity: mustQuantity,
		})
	}
	return out, nil
}

// validateProductCategory, kategori verilmişse sahipliğini sınar.
func validateProductCategory(ctx context.Context,
	categories application.ProductCategoryRepository,
	sellerID, categoryID string) error {

	if strings.TrimSpace(categoryID) == "" {
		return nil
	}
	_, err := categories.FindByID(ctx, sellerID, categoryID)
	return err
}

// parseMoneyOrNil, boş metni "değer yok" sayar.
//
// Satış fiyatı ve KDV BOŞ GEÇİLEBİLİYOR: fiyat sonra kararlaştırılabiliyor
// ve sıfır ile "henüz belli değil" aynı şey değil.
func parseMoneyOrNil(text string) (*domain.Money, error) {
	if strings.TrimSpace(text) == "" {
		return nil, nil
	}
	m, err := domain.ParseMoney(text)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// parseQuantityOrNil, boş metni "değer yok" sayar.
//
// Desi boş geçilebiliyor: kargo bedelini kanal kendi hesaplayabiliyor.
func parseQuantityOrNil(text string) (*domain.Quantity, error) {
	if strings.TrimSpace(text) == "" {
		return nil, nil
	}
	q, err := domain.ParseQuantity(text)
	if err != nil {
		return nil, err
	}
	return &q, nil
}

// categoryChoice, aktif kaynağa göre ürünün kategorisini çözer.
//
// İKİ ALAN, TEK SORU (ADR-0044 §8). Kullanıcı tek kategori seçiyor;
// hangisinin yazılacağını aktif mod belirliyor. Diğer alan okunduğu gibi
// geri yazılıyor, silinmiyor — mod değiştirip geri dönünce eski kategori
// yerinde duruyor.
type categoryChoice struct {
	// CategoryID, sistem ağacındaki kimlik.
	CategoryID string
	// SourceMarketplace ve SourceExternalID, akıllı kaynaktaki kimlik.
	SourceMarketplace string
	SourceExternalID  string
}

// validateCategory, seçilen kategoriyi aktif kaynağa göre doğrular.
//
// ÜST KATEGORİ REDDEDİLİYOR (ADR-0044 §6): pazaryerleri ilanı uç
// kategoriyle açıyor; üst kategori kaydetmek, ilan anında geçersiz olacak
// bir seçimi saklamak demek.
//
// KAYNAK CEVAP VERMİYORSA KAYIT REDDEDİLİYOR (ADR-0044 §9) ve sebebi
// yazılıyor. Sessizce kategorisiz kaydetmek, kullanıcının ürünü eksik
// olduğunu hiç öğrenmemesi olurdu.
func validateCategory(ctx context.Context,
	settings application.CategorySettingsRepository,
	tree application.SourceCategoryRepository,
	categories application.ProductCategoryRepository,
	sellerID, categoryID, sourceMarketplace, sourceExternalID string,
	previousSystem, previousMarketplace, previousExternalID string,
) (categoryChoice, error) {

	mode, err := settings.Mode(ctx, sellerID)
	if err != nil {
		return categoryChoice{}, err
	}

	// SİSTEM MODU: akıllı alan okunduğu gibi korunuyor.
	if mode != domain.SourceSmart {
		if err := validateProductCategory(ctx, categories, sellerID,
			categoryID); err != nil {
			return categoryChoice{}, err
		}
		return categoryChoice{
			CategoryID:        strings.TrimSpace(categoryID),
			SourceMarketplace: previousMarketplace,
			SourceExternalID:  previousExternalID,
		}, nil
	}

	// AKILLI MOD: sistem alanı okunduğu gibi korunuyor.
	choice := categoryChoice{CategoryID: previousSystem}

	externalID := strings.TrimSpace(sourceExternalID)
	if externalID == "" {
		return choice, nil
	}

	if tree == nil {
		return categoryChoice{}, domain.ErrCategorySourceUnreachable(
			"kategori kaynağı kurulmamış")
	}

	marketplace, err := validateCategoryMarketplace(sourceMarketplace)
	if err != nil {
		return categoryChoice{}, err
	}

	category, found, err := tree.Find(ctx, marketplace, externalID)
	if err != nil {
		// HATA YUTULMUYOR: kategori okunamadıysa ürün KAYDEDİLMİYOR.
		// Kategorisiz ürün yazmak, kullanıcının seçtiği kategoriyi
		// sessizce düşürmek olurdu (ADR-0044 §9).
		return categoryChoice{}, application.CategorySourceError(err)
	}
	if !found {
		return categoryChoice{}, domain.ErrCategoryNotInSource(externalID)
	}
	if !category.Leaf {
		return categoryChoice{}, domain.ErrCategoryNotLeaf(category.Name)
	}

	// KOŞULLU EŞLEŞME YAZMA YOLUNU ETKİLEMİYOR (ADR-0046 §5).
	//
	// Seçilen uç kategorinin hedef pazaryerindeki karşılığı bir özniteliğin
	// değerine bağlı olabiliyor ve o değer henüz girilmemiş olabiliyor. Bu
	// durumda ürün REDDEDİLMİYOR: üründe saklanan şey kategori kimliği,
	// çözülmüş hedef değil. Hedef her okumada yeniden çözülüyor, bu yüzden
	// kullanıcı özniteliği sonradan doldurduğunda eşleşme kendiliğinden
	// düzeliyor.
	//
	// Eksik olan şey ekranda yazılıyor: seviye listesi ve ürün formu
	// "şu öznitelik bekleniyor" diyor. Burada eşleşmeye hiç bakılmıyor —
	// bakılsaydı sonucu kullanılmayan bir sorgu açılmış olurdu.
	choice.SourceMarketplace = category.Marketplace
	choice.SourceExternalID = category.ExternalID
	return choice, nil
}

// validateCategoryMarketplace, istekte gelen pazaryerini doğrular; boşsa
// kaynağı verir.
func validateCategoryMarketplace(requested string) (string, error) {
	if requested == "" {
		return domain.SourceMarketplace, nil
	}
	if !domain.IsValidMarketplace(requested) {
		return "", domain.ErrInvalidMarketplace(requested)
	}
	return requested, nil
}

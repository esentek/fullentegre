// ROL:     DOMAIN
//          Ürün: SATTIĞIMIZ şeyin kaydı (ADR-0043).
// KALIP:   Aggregate Root (DDD) — bağları kendi içinde tutuyor

package domain

import "strings"

// Product, ÜRÜN.
//
// KALEMDEN AYRI BİR KAYIT. Kalem deponun dilini taşıyor (stok kodu, birim,
// tedarikçi, alış maliyeti, reçete); ürün satışın dilini taşıyor (satış
// başlığı, satış fiyatı, kategori).
//
// STOK ALANI YOK ve bilerek yok. Ürünün stoğu bağlı kalemlerin
// defterinden okunuyor; ürüne ayrı hareket defteri açılmıyor. İki defter
// aynı fiziksel malı iki yerde sayar ve sipariş geldiğinde hangisinin
// düşeceği belirsiz kalır.
//
// Bir kaleme BİRDEN ÇOK ürün bağlanabiliyor: aynı mal iki ayrı adla
// satılabiliyor ve ikisi aynı stoğu paylaşıyor.
type Product struct {
	ID       string
	SellerID string

	// OwnerPartnerID, MALIN SAHİBİ iş ortağı (ADR-0048 §4).
	//
	// SellerID'den AYRI BİR SORUNUN CEVABI:
	//   SellerID        hangi kurulumun kaydı  → her zaman firma
	//   OwnerPartnerID  mal kimin              → firma ya da başka firma
	//
	// Sahibi başka bir iş ortağı olan ürün dükkânda fiziksel olarak
	// bulunmayabiliyor: "şu ürünü sen listele" diye verilmiş mal.
	OwnerPartnerID string

	// Title, SATIŞ başlığı. Kalemin adından ayrı: kalem adı depoda
	// tanımak için kısa, satış başlığı müşteriye sunmak için uzun.
	Title       string
	Description string

	BrandID string

	// CategoryID, SİSTEM kategorisi ağacındaki kimlik (ADR-0043 madde 4).
	CategoryID string

	// SourceCategory*, AKILLI kaynaktaki kategori — pazaryerinin kendi
	// kimliği (ADR-0044 §8).
	//
	// İKİ AYRI ALAN ve bu bilerek böyle. Tek alan tutulup mod değişiminde
	// dönüştürülseydi dönüşüm kayıplı olurdu: iki ağacın karşılığı birebir
	// değil ve yanlış eşlenen bir kategori sessizce otururdu. Ekranda yine
	// tek kategori görünüyor; aktif mod hangisinin sorulduğunu belirliyor.
	SourceCategoryMarketplace string
	SourceCategoryExternalID  string

	// SystemCode, kullanıcının kendi İÇ KODU (ADR-0051 §1).
	//
	// ÜRÜN DÜZEYİNDE: bir ürünün bütün varyantları aynı kodu paylaşıyor.
	// Kullanıcı ürününü bu kodla arıyor ve varyant başına ayrı kod
	// tutmak aramayı bölüyordu.
	//
	// HİÇBİR KANALA GÖNDERİLMİYOR; kanala giden model kodu GroupCode.
	//
	// Boş olabiliyor; doluysa firma genelinde TEKİL.
	SystemCode string

	// GroupCode, varyantları KANALDA TEK İLAN KARTINDA toplayan kod.
	//
	// Ürünün alanı, varyantın değil: bir ürünün bütün varyantları aynı
	// kodu taşıyor. Sistem üretiyor, bir kez üretiliyor ve DEĞİŞMİYOR —
	// değişirse kart bölünür ve eski karttaki yorumlar kopar.
	GroupCode string

	// KALEM BAĞI ÜRÜNDE DEĞİL VARYANTTA (ADR-0049 §1): satılan birim
	// varyant ve pazaryeri stoğu barkod başına soruluyor. Ürün
	// düzeyinde liste istendiğinde ItemLinks() varyantların bağlarını
	// birleştiriyor.

	// Variants, satılan birimler. EN AZ BİR TANE zorunlu.
	//
	// Barkod, satıcı stok kodu, fiyat ve KDV ürün kaydında DEĞİL burada:
	// satılan şey ürün değil varyant.
	Variants []ProductVariant

	// Images, ürün görselleri. Sıralı; İLK GÖRSEL VİTRİN.
	//
	// Görsel ürün düzeyinde çünkü kanalların hepsi görseli kart düzeyinde
	// istiyor ve varyant başına ayrı görsel kabul etmiyor.
	Images []ProductImage
}

// ProductItemLink, ürünün bir kaleme bağı.
//
// Quantity: BİR ADET üründe o kalemden kaç tane var. Hazır alınıp satılan
// üründe bir; paketlenmiş sette setin kendisi bir kalem olduğu için yine
// bir — setin neyden oluştuğu kalemin REÇETESİNDE duruyor.
type ProductItemLink struct {
	ID       string
	ItemID   string
	Quantity Quantity
}

// NewProductRequest, ürün açma isteği.
type NewProductRequest struct {
	ID       string
	SellerID string

	// OwnerPartnerID, malın sahibi iş ortağı (ADR-0048 §4).
	OwnerPartnerID string

	Title       string
	Description string

	// SystemCode, kullanıcının iç kodu. Boş olabiliyor.
	SystemCode string

	BrandID string

	// CategoryID, SİSTEM kategorisi ağacındaki kimlik (ADR-0043 madde 4).
	CategoryID string

	// SourceCategory*, AKILLI kaynaktaki kategori — pazaryerinin kendi
	// kimliği (ADR-0044 §8).
	//
	// İKİ AYRI ALAN ve bu bilerek böyle. Tek alan tutulup mod değişiminde
	// dönüştürülseydi dönüşüm kayıplı olurdu: iki ağacın karşılığı birebir
	// değil ve yanlış eşlenen bir kategori sessizce otururdu. Ekranda yine
	// tek kategori görünüyor; aktif mod hangisinin sorulduğunu belirliyor.
	SourceCategoryMarketplace string
	SourceCategoryExternalID  string

	Variants []ProductVariant
	Images   []ProductImage
}

// NewProduct, ürünü kurallarını sınayarak kurar.
//
// BEŞ ALAN ZORUNLU: başlık, kategori, marka, açıklama ve en az bir görsel.
// Kanalların hepsi bunları istiyor; biri eksikse ürün hiçbir kanala
// gönderilemiyor. Eksikliğin KAYIT ANINDA söylenmesi, gönderim anında
// söylenmesinden iyi — gönderim asenkron ve cevabı dakikalar sonra
// geliyor.
func NewProduct(r NewProductRequest) (*Product, error) {
	if strings.TrimSpace(r.SellerID) == "" {
		return nil, ErrOwnerRequired()
	}
	if strings.TrimSpace(r.OwnerPartnerID) == "" {
		return nil, ErrProductOwnerRequired()
	}
	title := strings.TrimSpace(r.Title)
	if title == "" {
		return nil, ErrProductTitleRequired()
	}
	description := strings.TrimSpace(r.Description)
	if description == "" {
		return nil, ErrProductDescriptionRequired()
	}
	if strings.TrimSpace(r.BrandID) == "" {
		return nil, ErrProductBrandRequired()
	}
	if strings.TrimSpace(r.CategoryID) == "" &&
		strings.TrimSpace(r.SourceCategoryExternalID) == "" {
		return nil, ErrProductCategoryRequired()
	}

	if err := ValidateVariantSet(r.Variants); err != nil {
		return nil, err
	}
	images, err := ValidateImageSet(r.Images)
	if err != nil {
		return nil, err
	}

	id := strings.TrimSpace(r.ID)
	return &Product{
		ID:                        id,
		SellerID:                  strings.TrimSpace(r.SellerID),
		OwnerPartnerID:            strings.TrimSpace(r.OwnerPartnerID),
		Title:                     title,
		Description:               description,
		BrandID:                   strings.TrimSpace(r.BrandID),
		CategoryID:                strings.TrimSpace(r.CategoryID),
		SourceCategoryMarketplace: strings.TrimSpace(r.SourceCategoryMarketplace),
		SourceCategoryExternalID:  strings.TrimSpace(r.SourceCategoryExternalID),
		SystemCode:                strings.TrimSpace(r.SystemCode),
		// GRUP KODU ÜRÜN KİMLİĞİNDEN TÜRETİLİYOR: kimlik tekil ve
		// değişmiyor, dolayısıyla kod da öyle.
		GroupCode: GenerateGroupCode(id),
		Variants:  RenumberVariants(r.Variants),
		Images:    images,
	}, nil
}

// SetVariants, varyant listesini baştan yazar.
//
// GRUP KODUNA DOKUNMUYOR: kod kanal kartının kimliği ve varyant
// eklendiğinde değişemez.
func (p *Product) SetVariants(variants []ProductVariant) error {
	if err := ValidateVariantSet(variants); err != nil {
		return err
	}
	p.Variants = RenumberVariants(variants)
	return nil
}

// SetImages, görsel listesini baştan yazar.
func (p *Product) SetImages(images []ProductImage) error {
	validated, err := ValidateImageSet(images)
	if err != nil {
		return err
	}
	p.Images = validated
	return nil
}

// ItemLinks, bütün varyantların kalem bağlarını birleştirir.
//
// ÜRÜN DÜZEYİNDE BAĞ YOK (ADR-0049 §1); bu liste yalnız "bu ürün hangi
// kalemlere dokunuyor" sorusunu cevaplıyor — kalem silme engeli ve ürün
// listesindeki kalem kolonu bunu soruyor. Aynı kalem iki varyantta
// duruyorsa bir kez dönüyor.
func (p *Product) ItemLinks() []ProductItemLink {
	seen := map[string]bool{}
	out := []ProductItemLink{}
	for _, v := range p.Variants {
		for _, b := range v.Items {
			if seen[b.ItemID] {
				continue
			}
			seen[b.ItemID] = true
			out = append(out, b)
		}
	}
	return out
}

// validateItemLinks, bağ listesinin kurallarını sınar.
//
// ÜÇ KURAL: en az bir bağ, her bağın miktarı sıfırdan büyük, aynı kalem
// iki kez bağlanamıyor. Üçüncüsü olmazsa "kaç tane" sorusunun iki cevabı
// oluyor.
func validateItemLinks(links []ProductItemLink) ([]ProductItemLink, error) {
	if len(links) == 0 {
		return nil, ErrProductItemRequired()
	}

	seen := make(map[string]bool, len(links))
	out := make([]ProductItemLink, 0, len(links))
	for _, b := range links {
		itemID := strings.TrimSpace(b.ItemID)
		if itemID == "" {
			return nil, ErrProductItemRequired()
		}
		if b.Quantity <= 0 {
			return nil, ErrProductItemQuantityInvalid(itemID)
		}
		if seen[itemID] {
			return nil, ErrProductItemDuplicate(itemID)
		}
		seen[itemID] = true
		out = append(out, ProductItemLink{
			ID:       strings.TrimSpace(b.ID),
			ItemID:   itemID,
			Quantity: b.Quantity,
		})
	}
	return out, nil
}

// StockFrom, ürünün bütün varyantlarının toplam stoğunu söyler.
//
// VARYANT BAŞINA HESAPLANIP TOPLANIYOR (ADR-0049 §2): her varyantın
// kendi kalemleri var ve pazaryerine giden sayı varyant başına. Ürün
// listesindeki tek sayı bu toplamdır — satırda "bu üründen toplam kaç
// adet var" sorusunun cevabı.
func (p *Product) StockFrom(balances map[string]Quantity) Quantity {
	var total Quantity
	for _, v := range p.Variants {
		total += v.StockFrom(balances)
	}
	return total
}

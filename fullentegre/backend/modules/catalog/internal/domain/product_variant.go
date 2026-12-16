// ROL:     DOMAIN
//          Varyant: SATILAN birimin kaydı (ADR-0048, change 19).
// KALIP:   Entity (DDD) — ürün aggregate'inin içinde yaşıyor

package domain

import "strings"

// ProductVariant, VARYANT.
//
// SATILAN ŞEY BU. Ürün şemsiye; aynı ayakkabının 38 ve 39 numarası ayrı
// barkod, ayrı stok, ayrı fiyattır.
//
// Kanaldaki ilan ürüne değil varyanta bağlanıyor: sipariş geldiğinde
// hangi malın çıkacağı ancak varyanttan okunabiliyor. Zincir şöyle
// kuruluyor: sipariş satırı → ilan → varyant → kalem → stok.
//
// VARYANTSIZ ÜRÜN YOK, tek varyantlı ürün var. Bir kanal varyantsız
// üründe bile grup kodu istiyor; iki ayrı yol tutmak yerine her ürün en
// az bir varyant taşıyor.
//
// STOK ALANI YOK ve bilerek yok. Varyantın stoğu ürünün bağlı
// kalemlerinden okunuyor (Product.StockFrom). Burada saklansaydı aynı mal
// iki yerde sayılırdı.
type ProductVariant struct {
	ID        string
	SellerID  string
	ProductID string

	// Position, varyantın sırası. Ekranda "Varyant 1", "Varyant 2" diye
	// görünüyor ve 1'den başlıyor.
	//
	// VARYANTI ÖZELLİĞİ DEĞİL SIRASI ADLANDIRIYOR: özellik artık varyant
	// kutusunda değil, her kanalın kendi formunda giriliyor. Aynı varyantın
	// rengi Trendyol'da başka bir öznitelik kimliğiyle, Hepsiburada'da düz
	// metinle duruyor; ortak bir ad üretmeye çalışmak üçünü de yanlış
	// gösterirdi.
	Position int

	// SİSTEM KODU ÜRÜNDE, VARYANTTA DEĞİL (ADR-0051 §1): bir ürünün
	// bütün varyantları aynı iç kodu paylaşıyor. Üç pazaryeri de aynı
	// modeli istiyor — ortak bir model kodu ve varyant başına ayrı bir
	// stok kodu.

	// Barcode ve MerchantSKU kanala GİDEN kodlar. Kanal başına türetilmiş
	// hâlleri ChannelPublication içinde duruyor.
	Barcode     string
	MerchantSKU string

	// ListPrice üstü çizilen fiyat, SalePrice satış fiyatı.
	//
	// İKİSİ DE BOŞ OLABİLİYOR: fiyat sonra kararlaştırılabiliyor. Ama
	// ikisi de doluysa listenin satıştan küçük olması yasak.
	ListPrice *Money
	SalePrice *Money
	VATRate   *Money

	// DimensionalWeight, desi. Kargo bedelinin hesabı buna bakıyor.
	DimensionalWeight *Quantity

	// Label, kullanıcının varyanta verdiği serbest ad: "38 Numara / Mavi"
	// (ADR-0049 §3).
	//
	// HİÇBİR PAZARYERİNE GİTMİYOR ve hiçbir öznitelik kimliğiyle
	// eşleşmiyor. Pazaryerine giden ayrım o kanalın kendi formunda
	// seçilen öznitelik değerleri; etiket yalnız bizim ekranımızda
	// yaşıyor. Boş olabiliyor; boşsa ekran sırayı yazıyor.
	Label string

	// Stock, PAZARYERİNE AÇILAN miktar (ADR-0050).
	//
	// KULLANICI GİRİYOR, hesaplanmıyor. Bağlı kalemlerin defterinden
	// çıkan sayı depodaki malı söylüyor; pazaryerine açılan miktar bir
	// SATIŞ İZNİ ve ikisi bilerek farklı olabiliyor. Sipariş geldiğinde
	// bu sayı da, bağlı kalemlerin defteri de düşüyor.
	//
	// BOŞ OLABİLİYOR: stok sonradan girilebiliyor. Boşken pazaryerine
	// sayı gönderilmiyor.
	Stock *Quantity

	// Items, BU VARYANTIN hangi kalemlerden kaçar tane içerdiği
	// (ADR-0049 §1). En az bir satır zorunlu.
	//
	// ÜRÜNDE DEĞİL VARYANTTA: satılan birim varyant ve pazaryeri stoğu
	// barkod başına soruluyor. Bağ üründe kalsaydı bir ürünün bütün
	// varyantları aynı kalemlere bakar ve hepsi aynı stok sayısını
	// üretirdi — "38 Numara Mavi" tükendiğinde "40 Numara Kırmızı" da
	// tükenmiş görünürdü.
	Items []ProductItemLink
}

// NewVariantRequest, varyant kurma isteği.
type NewVariantRequest struct {
	ID        string
	SellerID  string
	ProductID string
	Position  int

	Barcode     string
	MerchantSKU string

	ListPrice *Money
	SalePrice *Money
	VATRate   *Money

	DimensionalWeight *Quantity

	Label string
	Items []ProductItemLink
	Stock *Quantity
}

// NewProductVariant, varyantı kurallarını sınayarak kurar.
func NewProductVariant(r NewVariantRequest) (*ProductVariant, error) {
	if strings.TrimSpace(r.SellerID) == "" {
		return nil, ErrOwnerRequired()
	}
	if r.Position < 1 {
		return nil, ErrVariantPositionInvalid(r.Position)
	}
	if err := validateVariantPrices(r.ListPrice, r.SalePrice); err != nil {
		return nil, err
	}
	if r.DimensionalWeight != nil && *r.DimensionalWeight < 0 {
		return nil, ErrVariantWeightInvalid()
	}
	links, err := validateItemLinks(r.Items)
	if err != nil {
		return nil, err
	}
	// EKSİ STOK DİYE BİR ŞEY YOK: eksi sayı pazaryerine gönderilemiyor
	// ve kullanıcının yazdığı eksi değer ancak yazım hatası olabilir.
	if r.Stock != nil && *r.Stock < 0 {
		return nil, ErrVariantStockInvalid()
	}

	return &ProductVariant{
		ID:                strings.TrimSpace(r.ID),
		SellerID:          strings.TrimSpace(r.SellerID),
		ProductID:         strings.TrimSpace(r.ProductID),
		Position:          r.Position,
		Barcode:           NormalizeBarcode(r.Barcode),
		MerchantSKU:       strings.TrimSpace(r.MerchantSKU),
		ListPrice:         r.ListPrice,
		SalePrice:         r.SalePrice,
		VATRate:           r.VATRate,
		DimensionalWeight: r.DimensionalWeight,
		Label:             strings.TrimSpace(r.Label),
		Items:             links,
		Stock:             r.Stock,
	}, nil
}

// StockFrom, varyantın bağlı kalemlerden hesaplanan stoğunu söyler
// (ADR-0049 §2).
//
// EN KISITLI KALEM BELİRLİYOR: bir varyantta iki kalem varsa ve birinde
// on, ötekinde dört birim kaldıysa dört adet çıkıyor. Ortalama ya da
// toplam almak yanlış olurdu — eksik kalan kalem varyantı durduruyor.
//
// Bakiyesi bilinmeyen kalem sıfır sayılıyor: eksik veriyle yüksek stok
// göstermek, düşük göstermekten kötü. Pazaryerine giden sayı bu.
func (v ProductVariant) StockFrom(balances map[string]Quantity) Quantity {
	lowest, _ := v.stockAndLimit(balances)
	return lowest
}

// LimitingItem, varyantın stoğunu KISITLAYAN kalemin kimliğini verir.
//
// Ekranda ipucu olarak yazılıyor: kullanıcı "stoğum neden az görünüyor"
// sorusunun cevabını satırda okuyor.
func (v ProductVariant) LimitingItem(balances map[string]Quantity) string {
	_, limiting := v.stockAndLimit(balances)
	return limiting
}

func (v ProductVariant) stockAndLimit(balances map[string]Quantity) (
	Quantity, string) {

	var lowest Quantity
	limiting := ""
	first := true
	for _, b := range v.Items {
		if b.Quantity <= 0 {
			continue
		}
		// Tam bölme: yarım ürün satılmıyor.
		quantity := balances[b.ItemID] / b.Quantity * OneUnit
		if first || quantity < lowest {
			lowest = quantity
			limiting = b.ItemID
			first = false
		}
	}
	if first || lowest < 0 {
		return 0, limiting
	}
	return lowest, limiting
}

// validateVariantPrices, indirimsiz fiyatın indirimliden küçük olmamasını
// sınar.
//
// ÜÇ KANAL BUNU KURALLA ZORLUYOR, dördüncüsü de pratikte kabul etmiyor.
// Burada reddetmek, gönderimde reddedilmekten iyi: kullanıcı yazarken
// görüyor, günler sonra pazaryeri panelinde değil.
func validateVariantPrices(list, sale *Money) error {
	if list != nil && *list < 0 {
		return ErrVariantPriceInvalid()
	}
	if sale != nil && *sale < 0 {
		return ErrVariantPriceInvalid()
	}
	if list != nil && sale != nil && *list < *sale {
		return ErrVariantListPriceBelowSale()
	}
	return nil
}

// NormalizeBarcode, barkodu kanala gitmeden önce TEMİZLER.
//
// ORTADAKİ BOŞLUK SİLİNİYOR. Bir kanal boşluklu barkodu sessizce
// birleştirip kaydediyor; biz temizlemezsek bizdeki barkod ile kanaldaki
// ayrışır ve sonraki stok ve fiyat güncellemeleri o ürünü bulamaz.
//
// Temizlik BURADA, kanal adaptöründe değil: boşluksuz barkod kanalın
// kuralı değil, barkodun kendi doğası. Kanala özel dönüşümler (hane
// dolgusu, büyük harf) adaptörde kalıyor.
func NormalizeBarcode(raw string) string {
	var b strings.Builder
	for _, r := range raw {
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// ValidateVariantSet, bir ürünün varyant listesinin kurallarını sınar.
//
// ÜÇ KURAL:
//   - en az bir varyant
//   - aynı üründe aynı barkod iki kez olamaz
//   - aynı sıra iki kez olamaz
//
// İkincisi olmazsa sipariş geldiğinde hangi varyantın çıkacağı
// bilinemiyor. Boş barkod kuraldan muaf: barkod bir kanalda zorunlu
// değil ve boş bırakılan iki varyant çakışma sayılmıyor.
func ValidateVariantSet(variants []ProductVariant) error {
	// HER VARYANT EN AZ BİR KALEME BAĞLI (ADR-0049 §1).
	//
	// BURADA DA SINANIYOR, yalnız NewProductVariant'ta değil: ürün
	// varyantları hazır struct olarak da alabiliyor (depodan okunan
	// kayıt böyle geliyor) ve o yol yapıcıdan geçmiyor. Sınanmasaydı
	// bağsız varyant kaydedilir ve stoğu hiç okunamazdı.
	for _, v := range variants {
		if _, err := validateItemLinks(v.Items); err != nil {
			return err
		}
	}

	if len(variants) == 0 {
		return ErrVariantRequired()
	}

	seenBarcode := make(map[string]bool, len(variants))
	seenPosition := make(map[int]bool, len(variants))
	for _, v := range variants {
		if seenPosition[v.Position] {
			return ErrVariantPositionDuplicate(v.Position)
		}
		seenPosition[v.Position] = true

		if v.Barcode == "" {
			continue
		}
		if seenBarcode[v.Barcode] {
			return ErrVariantBarcodeDuplicate(v.Barcode)
		}
		seenBarcode[v.Barcode] = true
	}
	return nil
}

// RenumberVariants, varyantları 1'den başlayarak yeniden sıralar.
//
// SİLME SONRASI BOŞLUK KALMASIN: üç varyanttan ortadaki silinince kalanlar
// 1 ve 3 olurdu ve ekranda "Varyant 3" diye iki numaralı bir şey görünürdü.
func RenumberVariants(variants []ProductVariant) []ProductVariant {
	out := make([]ProductVariant, 0, len(variants))
	for i, v := range variants {
		v.Position = i + 1
		out = append(out, v)
	}
	return out
}

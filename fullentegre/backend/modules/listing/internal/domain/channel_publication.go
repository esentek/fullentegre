// ROL:     DOMAIN
//          Kanal yayını: bir varyantın bir kanala hangi değerlerle
//          gideceği (change 19).
// KALIP:   Entity (DDD) + Value Object (alan değerleri)

package domain

import (
	"strings"
	"time"
)

// ChannelFieldValues, bir kanala gidecek alan değerleri.
//
// AYNI VARYANT HER KANALA AYNI DEĞERLERLE GİTMİYOR: biri barkodu on üç
// haneye tamamlıyor, biri satıcı kodunu büyük harfe çeviriyor, biri
// indirimsiz fiyat kavramını hiç tanımıyor.
type ChannelFieldValues struct {
	Barcode     string
	MerchantSKU string

	ListPrice *Money
	SalePrice *Money
	VATRate   *Money

	Stock *Quantity
}

// ChannelFieldFlags, alan başına bir bayrak.
//
// NEDEN AYRI AYRI ALAN, serbest bir liste değil: alan kümesi küçük ve
// durağan. Serbest liste olsaydı yazım hatası sessizce yutulurdu.
type ChannelFieldFlags struct {
	Barcode     bool
	MerchantSKU bool
	ListPrice   bool
	SalePrice   bool
	VATRate     bool
	Stock       bool
}

// Any, bayraklardan herhangi birinin açık olup olmadığını söyler.
func (f ChannelFieldFlags) Any() bool {
	return f.Barcode || f.MerchantSKU || f.ListPrice ||
		f.SalePrice || f.VATRate || f.Stock
}

// ChannelPublication, bir varyantın bir kanaldaki değerleri.
//
// SATIR (VARYANT × KANAL) DÜZEYİNDE, ürün düzeyinde DEĞİL.
//
// Daha önce kullanılan sistem bunu ürün düzeyinde tuttu, arayüzde varyant
// düzeyinde topladı, yalnız ilk varyantın satırını okudu ve bütün
// varyantlara bastı. Çok varyantlı üründe veri sessizce kayboluyordu.
type ChannelPublication struct {
	ID       string
	SellerID string

	// ProductID, ilanın ait olduğu ürün — SATIRIN KENDİ ATFI.
	//
	// NEDEN VARYANTTAN TÜRETİLMİYOR: "bu ürünün ilanları" sorusu için
	// varyant→ürün eşlemesi gerekiyor ve o eşleme Katalog'da. Depo o
	// yüzden `catalog.product_variants`'a JOIN atıyordu; iki context
	// birbirinin tablosunu okumuyor (ADR-0055 §2). Satır atfını kendi
	// taşıyınca JOIN kalktı.
	//
	// ATIF KİMLİKLE VERİLİYOR, VERİ KOPYALANMADAN: ürünün başlığı,
	// kategorisi ve varyantları Katalog'da kalıyor; Listeleme onları
	// gateway'den okuyor.
	ProductID string

	VariantID string
	Channel   string

	// TargetPartnerID, ilanı açan SATICI (ADR-0048, change 20).
	//
	// ANAHTARIN PARÇASI. Aynı varyantı iki satıcı aynı pazaryerinde
	// satabiliyor ve her birinin ayrı ilanı, ayrı pazaryeri kimliği,
	// ayrı stoğu ve ayrı fiyatı oluyor. Bu alan yokken ikisi tek satırı
	// paylaşıyor ve biri ötekinin verisini eziyordu.
	TargetPartnerID string

	// ExternalID, pazaryerinin ilana verdiği kimlik.
	//
	// Adı pazaryerine göre değişiyor (Trendyol contentId, Hepsiburada
	// hbSku, n11 ve Pazarama kendi kimlikleri); bizim için tek alan.
	// Kimlik olmadan ilan güncellenemiyor ve durumu sorulamıyor.
	ExternalID string

	// ListingTitle, PAZARYERİNİN KENDİ başlığı — bizim gönderdiğimiz
	// değil.
	//
	// AYRI ALAN, çünkü ikisi ayrışabiliyor: satıcı pazaryeri
	// panelinden başlığı değiştirmiş olabilir ya da pazaryeri kendi
	// kuralıyla kırpmış olabilir. Kullanıcı ekranda karşılaştırma
	// yapabilsin diye orada ne varsa o saklanıyor.
	//
	// MUTABAKAT DÖNGÜSÜ DOLDURUYOR: ilan zaten soruluyor, başlık o
	// cevapta geliyor. Ayrı bir çağrı yok.
	ListingTitle string

	// ExternalStatus, pazaryerinin KENDİ statü adı, ham.
	//
	// ORTAK BİR SÖZLÜĞE ÇEVRİLMİYOR (ADR-0054 §1): kullanıcı pazaryeri
	// panelinde kendi kelimesini görüyor. Çevirirsek panelde aynı şeyi
	// bulamıyor. Tanınmayan değer de olduğu gibi saklanıyor.
	ExternalStatus string

	// ExtraStatuses, BASKIN ad DIŞINDA aynı anda açık olan ham statüler.
	//
	// Trendyol tek bir statü alanı döndürmüyor; bir ilan aynı anda hem
	// arşivde hem kara listede olabiliyor. `ExternalStatus` baskın olanı
	// taşıyor, bu alan ötekileri — kova sayıları pazaryerinin kendi
	// paneliyle ancak böyle tutuyor. Bağlanmamış ilandaki aynı alanın
	// (UnlinkedListing.ExtraStatuses) bağlı ilandaki karşılığı; ikisi de
	// aynı sınıflandırmadan geçiyor.
	ExtraStatuses []string

	// ExternalStatusAt, statünün okunduğu an. Mutabakat döngüsü
	// aralığını buna bakarak seyreltiyor.
	ExternalStatusAt *time.Time

	// LastError, pazaryerinin kendi ret metni, ham (ADR-0054 §4).
	LastError string

	// RawState, çözülmemiş cevap. Doğrulanamayan alanlar tipe
	// bağlanmıyor (ADR-0054 §5).
	RawState []byte

	// Values, kanala gidecek değerler.
	Values ChannelFieldValues

	// Overridden, hangi alanların ELLE YAZILDIĞI.
	//
	// Elle yazılan alan ortak değer değişse bile KORUNUYOR; yazılmayan
	// alan ortak değerden yeniden hesaplanıyor.
	Overridden ChannelFieldFlags

	// CreatedAt, satırın açıldığı an.
	//
	// MUTABAKAT ARALIĞI BUNA BAKIYOR (change 20 · 6.6): yeni ilan sık,
	// aylardır duran ilan seyrek soruluyor. Onay süreci dört
	// pazaryerinde de belgelenmemiş olduğu için ilk günlerde sık
	// bakmaktan başka yol yok; aylar sonra aynı sıklık boşuna istek.
	CreatedAt time.Time
}

// NewChannelPublication, kanal yayınını kurar.
func NewChannelPublication(id, sellerID, variantID, channel string) (
	*ChannelPublication, error) {

	if strings.TrimSpace(sellerID) == "" {
		return nil, ErrOwnerRequired()
	}
	if strings.TrimSpace(variantID) == "" {
		return nil, ErrVariantRequired()
	}
	if strings.TrimSpace(channel) == "" {
		return nil, ErrChannelRequired()
	}
	return &ChannelPublication{
		ID:        strings.TrimSpace(id),
		SellerID:  strings.TrimSpace(sellerID),
		VariantID: strings.TrimSpace(variantID),
		Channel:   strings.TrimSpace(channel),
	}, nil
}

// ApplyDerived, kanal kuralından geçmiş değerleri uygular.
//
// ELLE YAZILAN ALAN KORUNUR, türetilmiş alan yeniden hesaplanır.
//
// NEDEN İKİ HÂL: elle yazılan korunmasaydı kullanıcının düzeltmesi
// sessizce geri alınırdı; hepsi korunsaydı ortak değeri değiştirmek
// hiçbir işe yaramazdı.
func (p *ChannelPublication) ApplyDerived(derived ChannelFieldValues) {
	if !p.Overridden.Barcode {
		p.Values.Barcode = derived.Barcode
	}
	if !p.Overridden.MerchantSKU {
		p.Values.MerchantSKU = derived.MerchantSKU
	}
	if !p.Overridden.ListPrice {
		p.Values.ListPrice = derived.ListPrice
	}
	if !p.Overridden.SalePrice {
		p.Values.SalePrice = derived.SalePrice
	}
	if !p.Overridden.VATRate {
		p.Values.VATRate = derived.VATRate
	}
	if !p.Overridden.Stock {
		p.Values.Stock = derived.Stock
	}
}

// OverrideBarcode, barkodu ELLE YAZILMIŞ işaretler.
//
// Elle yazılan değer bir daha türetilmiyor. Kullanıcı son eki silerse de
// bu yoldan geçiyor: silinen son ek "elle yazılmış boş değer" oluyor ve
// ortak barkod değişse bile geri gelmiyor.
func (p *ChannelPublication) OverrideBarcode(value string) {
	p.Values.Barcode = value
	p.Overridden.Barcode = true
}

// OverrideMerchantSKU, satıcı stok kodunu elle yazılmış işaretler.
func (p *ChannelPublication) OverrideMerchantSKU(value string) {
	p.Values.MerchantSKU = value
	p.Overridden.MerchantSKU = true
}

// OverrideListPrice, indirimsiz fiyatı elle yazılmış işaretler.
func (p *ChannelPublication) OverrideListPrice(value *Money) {
	p.Values.ListPrice = value
	p.Overridden.ListPrice = true
}

// OverrideSalePrice, indirimli fiyatı elle yazılmış işaretler.
func (p *ChannelPublication) OverrideSalePrice(value *Money) {
	p.Values.SalePrice = value
	p.Overridden.SalePrice = true
}

// OverrideVATRate, KDV oranını elle yazılmış işaretler.
func (p *ChannelPublication) OverrideVATRate(value *Money) {
	p.Values.VATRate = value
	p.Overridden.VATRate = true
}

// OverrideStock, stoğu elle yazılmış işaretler.
func (p *ChannelPublication) OverrideStock(value *Quantity) {
	p.Values.Stock = value
	p.Overridden.Stock = true
}

// ClearOverride, bir alanın elle yazılmış işaretini kaldırır.
//
// Kullanıcı "ortak değere dön" dediğinde çağrılıyor; bir sonraki
// türetmede alan yeniden hesaplanıyor.
func (p *ChannelPublication) ClearOverride(field ChannelField) {
	switch field {
	case ChannelFieldBarcode:
		p.Overridden.Barcode = false
	case ChannelFieldMerchantSKU:
		p.Overridden.MerchantSKU = false
	case ChannelFieldListPrice:
		p.Overridden.ListPrice = false
	case ChannelFieldSalePrice:
		p.Overridden.SalePrice = false
	case ChannelFieldVATRate:
		p.Overridden.VATRate = false
	case ChannelFieldStock:
		p.Overridden.Stock = false
	}
}

// ChannelField, kanal satırındaki bir alanın adı.
type ChannelField string

const (
	ChannelFieldBarcode     ChannelField = "barcode"
	ChannelFieldMerchantSKU ChannelField = "merchant_sku"
	ChannelFieldListPrice   ChannelField = "list_price"
	ChannelFieldSalePrice   ChannelField = "sale_price"
	ChannelFieldVATRate     ChannelField = "vat_rate"
	ChannelFieldStock       ChannelField = "stock"
)

// ChannelFieldNotice, bir alanın kanal kuralı yüzünden değiştiğini
// söyleyen not.
//
// SESSİZ KIRPMA YOK. Kullanıcı gönderdiğini sandığı şeyden başkasının
// gittiğini ancak kanalın panelinde fark ediyor; bu notlar o farkı
// gönderimden ÖNCE ekrana getiriyor.
type ChannelFieldNotice struct {
	Field ChannelField

	// Original, kullanıcının girdiği değer.
	Original string

	// Applied, kanala gidecek değer.
	Applied string

	// Reason, neden değiştiği. Kanal adaptörü yazıyor, ekran olduğu gibi
	// gösteriyor.
	Reason string
}

// DiffChannelValues, ortak değerlerle kanala gidecek değerleri
// karşılaştırır ve farkları not olarak verir.
//
// YALNIZ FARKLI OLANLAR DÖNÜYOR: aynı kalan alan için not göstermek
// ekranı gereksiz uyarıyla doldururdu.
func DiffChannelValues(common, applied ChannelFieldValues,
	reasons map[ChannelField]string) []ChannelFieldNotice {

	var out []ChannelFieldNotice
	add := func(field ChannelField, original, result string) {
		if original == result {
			return
		}
		out = append(out, ChannelFieldNotice{
			Field:    field,
			Original: original,
			Applied:  result,
			Reason:   reasons[field],
		})
	}

	add(ChannelFieldBarcode, common.Barcode, applied.Barcode)
	add(ChannelFieldMerchantSKU, common.MerchantSKU, applied.MerchantSKU)
	add(ChannelFieldListPrice, moneyString(common.ListPrice), moneyString(applied.ListPrice))
	add(ChannelFieldSalePrice, moneyString(common.SalePrice), moneyString(applied.SalePrice))
	add(ChannelFieldVATRate, moneyString(common.VATRate), moneyString(applied.VATRate))
	add(ChannelFieldStock, quantityString(common.Stock), quantityString(applied.Stock))
	return out
}

// moneyString, boş olabilen parayı metne çevirir.
func moneyString(m *Money) string {
	if m == nil {
		return ""
	}
	return m.String()
}

// quantityString, boş olabilen miktarı metne çevirir.
func quantityString(q *Quantity) string {
	if q == nil {
		return ""
	}
	return q.String()
}

// CommonValuesOf, varyantın ortak değerlerini verir.
//
// Kanal kuralı bu değerlerin üstüne uygulanıyor.
func CommonValuesOf(v ListedVariant, stock *Quantity) ChannelFieldValues {
	return ChannelFieldValues{
		Barcode:     v.Barcode,
		MerchantSKU: v.MerchantSKU,
		ListPrice:   v.ListPrice,
		SalePrice:   v.SalePrice,
		VATRate:     v.VATRate,
		Stock:       stock,
	}
}

// ── İlan kimliği ve ham durum (change 20) ─────────────────────────────

// PublicationKey, bir ilanı tekil kılan üçlü.
//
// ÜÇ PARÇA: varyant, kanal ve HEDEF SATICI. Üçüncüsü olmadan aynı
// varyantı iki satıcı aynı pazaryerinde sattığında ikisi tek ilan
// sayılıyor ve biri ötekinin pazaryeri kimliğini, stoğunu ve fiyatını
// eziyordu (ADR-0048, change 20 · 2.2).
type PublicationKey struct {
	VariantID       string
	Channel         string
	TargetPartnerID string
}

// Key, ilanın tekillik anahtarını verir.
func (p *ChannelPublication) Key() PublicationKey {
	return PublicationKey{
		VariantID:       strings.TrimSpace(p.VariantID),
		Channel:         strings.TrimSpace(p.Channel),
		TargetPartnerID: strings.TrimSpace(p.TargetPartnerID),
	}
}

// FindPublication, listeden anahtara uyan ilanı verir.
//
// İŞARETÇİ DÖNÜYOR ki çağıran yerinde güncelleyebilsin; bulunamazsa nil
// dönüyor ve bu HATA DEĞİL: ilan henüz açılmamış olabilir.
//
// HEDEF SATICI KARŞILAŞTIRMAYA GİRİYOR. Yalnız varyant ve kanala
// bakılsaydı ilk eşleşen satır dönerdi ve o satır başka bir satıcının
// ilanı olabilirdi.
func FindPublication(list []ChannelPublication,
	key PublicationKey) *ChannelPublication {

	for i := range list {
		if list[i].Key() == key {
			return &list[i]
		}
	}
	return nil
}

// MarkExternalState, pazaryerinden okunan ham durumu işler.
//
// STATÜ ÇEVRİLMİYOR, OLDUĞU GİBİ YAZILIYOR (ADR-0054 §1). Ham cevap da
// saklanıyor: doğrulanamayan alanlar tipe bağlanmıyor (ADR-0054 §5).
//
// BAŞLIK AYRI BİR METODA KONMADI, BU İMZAYA GİRDİ. Gerekçe: başlık
// statüyle AYNI CEVAPTAN geliyor ve onu yazan her yol zaten buradan
// geçiyor. Ayrı metot olsaydı iki yazma yolu olurdu ve birini çağırıp
// ötekini unutmak sessizce yarım kayıt bırakırdı — kolon da zaten tam o
// yüzden boş kalmıştı. Tek metot, tek çağrı, unutulacak bir adım yok.
func (p *ChannelPublication) MarkExternalState(externalID, status,
	title string, reasons, extraStatuses []string, raw []byte,
	at time.Time) {

	if trimmed := strings.TrimSpace(externalID); trimmed != "" {
		// KİMLİK BOŞ GELİRSE ESKİSİ KORUNUYOR: bazı uçlar statüyü
		// verip kimliği vermiyor. Boş değeri yazmak, ilanı
		// güncelleyemez hâle getirirdi.
		p.ExternalID = trimmed
	}
	if trimmed := strings.TrimSpace(title); trimmed != "" {
		// BAŞLIK BOŞ GELİRSE ESKİSİ KORUNUYOR, aynı gerekçeyle.
		//
		// Üç durum boş başlık üretiyor ve üçü de "başlık silindi"
		// demek DEĞİL: (1) gönderim sonucu okunuyor, o cevapta başlık
		// hiç yok; (2) ilan pazaryerinde bulunamıyor, cevap diye bir
		// şey yok; (3) pazaryeri o uçta başlığı döndürmüyor. Boş
		// değeri yazmak, ekranda bir tur dolu bir tur boş görünen bir
		// kolon demek olurdu.
		p.ListingTitle = trimmed
	}
	p.ExternalStatus = strings.TrimSpace(status)
	// EK STATÜLER HER ZAMAN YENİDEN YAZILIYOR: ilan arşivden çıkınca ya
	// da kara listeden kurtulunca o bayrak düşmeli. Boş/nil gelince alan
	// temizleniyor — eski bayrağı bırakmak, geçmiş bir durumu bugünkü
	// kovada saymak olurdu.
	p.ExtraStatuses = extraStatuses
	p.LastError = strings.TrimSpace(strings.Join(reasons, " · "))
	if len(raw) > 0 {
		p.RawState = raw
	}
	stamp := at.UTC()
	p.ExternalStatusAt = &stamp
}

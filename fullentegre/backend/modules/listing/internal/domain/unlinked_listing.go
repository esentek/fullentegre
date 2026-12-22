// ROL:     DOMAIN
//          Pazaryerinde duran ama bizde karşılığı olmayan ilan
//          (change 20 · 11.1).
// KALIP:   Entity (DDD)

package domain

import (
	"strings"
	"time"
)

// Aday eşleşmenin kaynağı: adayın HANGİ ALANLA bulunduğu.
//
// EKRANA YAZILIYOR: kullanıcı "neden bu ürün öneriliyor" diye
// soruyor ve cevabı bu. Kanal adı değil, alan adı — ekranda
// pazaryeri adına bakan koşul yok (ADR-0054 §3).
const (
	CandidateByBarcode     = "barcode"
	CandidateByMerchantSKU = "merchant_sku"
)

// UnlinkedListing, pazaryerinden okunmuş ama hiçbir varyanta
// bağlanmamış ilan.
//
// NEDEN AYRI TİP, ChannelPublication DEĞİL: yayın kaydı BİZİM
// niyetimiz — hangi varyant hangi kanala hangi değerlerle gidecek.
// Bu kayıt ise PAZARYERİNDE NE OLDUĞU. İkisinin anahtarı da ayrı:
// yayın (varyant, kanal, hedef satıcı) ile tekil, bunun varyantı hiç
// yok ve kimliği yalnız pazaryerinin verdiği şey.
//
// GELEN KUTUSU KAYDI: bağlama bu kaydı tüketip bir yayın üretiyor.
type UnlinkedListing struct {
	ID       string
	SellerID string
	Channel  string

	// TargetPartnerID, ilanın hangi mağazada durduğu.
	//
	// HER ZAMAN DOLU: ilan o hesabın anahtarıyla okundu. Bağlama
	// sırasında hedef satıcı buradan alınıyor, çağırandan değil —
	// istemci hangi mağazadan geldiğini sunucudan iyi bilemez.
	TargetPartnerID string

	// ExternalKey, satırın pazaryerindeki kimliği. Tekillik anahtarı;
	// adaptör dolduruyor.
	ExternalKey string

	// ExternalID, pazaryerinin ilana verdiği kimlik. Boş olabilir:
	// Pazarama ayrı bir kimlik döndürmüyor.
	ExternalID string

	Barcode     string
	MerchantSKU string

	// ListingTitle, PAZARYERİNİN KENDİ başlığı (ADR-0054 §1).
	ListingTitle string

	// ExternalStatus, pazaryerinin KENDİ statü adı, HAM. Çevrilmiyor.
	ExternalStatus string

	// ExtraStatuses, ilanın AYNI ANDA taşıdığı öteki ham statüler.
	//
	// Trendyol tek bir statü alanı döndürmüyor; `archived`,
	// `blacklisted`, `locked`, `onSale` ayrı bayraklar ve bir ilan
	// birkaçını birden taşıyabiliyor. `ExternalStatus` baskın adı
	// tutuyor (izin matrisi tek anahtarla çalışıyor), bu alan
	// ötekileri — kova sayıları panelle ancak böyle tutuyor.
	ExtraStatuses []string

	// StatusReason, pazaryerinin KENDİ ret / bekleme metni, ham
	// (ADR-0054 §4).
	StatusReason string

	// Stock ve fiyatlar, PAZARYERİNDE ŞU AN DURAN değerler — bizim
	// yazmak istediğimiz değerler değil.
	Stock     *int64
	ListPrice *Money
	SalePrice *Money

	// ImageURL, PAZARYERİNDEKİ ilanın görseli (ilk görsel).
	//
	// Bağlanmamış ilanın bizde ürünü yok, yani Katalog'dan çözülecek
	// bir görsel de yok — tek kaynak pazaryerinin kendi cevabı.
	ImageURL string

	// RawState, çözülmemiş cevap (ADR-0054 §5).
	RawState []byte

	// CandidateProductID ve CandidateVariantID, ADAY eşleşme —
	// kurulmuş bağ DEĞİL (change 20 · 11.3).
	//
	// Ekran bunu önceden seçili gösteriyor, kullanıcı onaylıyor.
	// Otomatik bağlansaydı yanlış eşleşme yanlış ürünün stoğunu
	// pazaryerine yazardı.
	CandidateProductID string
	CandidateVariantID string

	// CandidateSource, adayın hangi alanla bulunduğu.
	CandidateSource string

	SeenAt    time.Time
	CreatedAt time.Time
}

// Validate, kaydın yazılabilir olup olmadığını söyler.
//
// KONTROL DOMAIN'DE, DEPODA DEĞİL: aynı kural hem çekme işinin
// yazmasında hem testte geçerli ve veritabanı kısıtı yalnız SON
// savunma hattı — hatayı kullanıcıya anlatan metin burada.
func (u UnlinkedListing) Validate() error {
	if strings.TrimSpace(u.SellerID) == "" {
		return ErrOwnerRequired()
	}
	if strings.TrimSpace(u.Channel) == "" {
		return ErrChannelRequired()
	}
	if strings.TrimSpace(u.TargetPartnerID) == "" {
		return ErrDispatchTargetRequired()
	}
	if strings.TrimSpace(u.ExternalKey) == "" {
		return ErrUnlinkedListingKeyRequired()
	}
	return nil
}

// HasCandidate, aday eşleşme olup olmadığını söyler.
func (u UnlinkedListing) HasCandidate() bool {
	return strings.TrimSpace(u.CandidateProductID) != "" &&
		strings.TrimSpace(u.CandidateVariantID) != ""
}

// MatchCandidate, verilen varyant eşlemesinden ADAY işaretler.
//
// SIRA BARKOD ÖNCE: barkod ürünün evrensel kimliği, satıcı kodu ise
// bizim kendi kodumuz ve başka bir entegratörün açtığı ilanda bambaşka
// bir şey olabiliyor. İkisi farklı ürünü gösterirse barkod kazanıyor.
//
// BULUNAMAZSA ADAY BOŞ KALIYOR ve bu hata değil: ilan elle bağlanmak
// üzere listede bekliyor.
func (u *UnlinkedListing) MatchCandidate(
	byBarcode, byMerchantSKU func(code string) (productID, variantID string, ok bool)) {

	if code := strings.TrimSpace(u.Barcode); code != "" && byBarcode != nil {
		if p, v, ok := byBarcode(code); ok {
			u.CandidateProductID = p
			u.CandidateVariantID = v
			u.CandidateSource = CandidateByBarcode
			return
		}
	}
	if code := strings.TrimSpace(u.MerchantSKU); code != "" &&
		byMerchantSKU != nil {

		if p, v, ok := byMerchantSKU(code); ok {
			u.CandidateProductID = p
			u.CandidateVariantID = v
			u.CandidateSource = CandidateByMerchantSKU
			return
		}
	}
	u.CandidateProductID = ""
	u.CandidateVariantID = ""
	u.CandidateSource = ""
}

// Codes, ilanın bizde arayacağımız kodlarını verir.
//
// BOŞ KOD DÖNMÜYOR: boş barkodla arama yapmak bütün barkodsuz
// varyantları eşleştirirdi.
func (u UnlinkedListing) Codes() []string {
	out := make([]string, 0, 2)
	if c := strings.TrimSpace(u.Barcode); c != "" {
		out = append(out, c)
	}
	if c := strings.TrimSpace(u.MerchantSKU); c != "" {
		out = append(out, c)
	}
	return out
}

// ChannelPullRun, bir mağazadan ilan çekme turunun sonucu
// (change 20 · 11.2).
//
// NEDEN SAKLANIYOR: ekranda boş listenin iki ayrı sebebi olabiliyor —
// mağazada gerçekten ilan yok, ya da ilanlar çekilemedi. İkisi
// kullanıcıya farklı şey söylüyor ve ayrım yapılmazsa kullanıcı
// pazaryerinde duran ilanları bizde yeniden açmaya kalkıyor.
type ChannelPullRun struct {
	SellerID        string
	Channel         string
	TargetPartnerID string

	// LastError, son turun HAM hata metni (ADR-0054 §4).
	//
	// PAZARYERİNİN KENDİ CEVABI, çevrilmiyor: kullanıcı sebebi
	// görmeden bağlantıyı düzeltemiyor. Boş = tur başarılı.
	LastError string

	// LastRunAt, turun bittiği an — başarılı ya da değil.
	LastRunAt time.Time

	// LastSuccessAt, EN SON BAŞARILI turun anı.
	//
	// LastRunAt'TEN AYRI: "en son ne zaman denedik" ile "en son ne
	// zaman gerçekten okuduk" ayrı sorular. Bağlantı bozulduktan
	// sonra tur koşmaya devam ediyor; ekranda görünmesi gereken şey
	// listenin ne kadar bayat olduğu.
	LastSuccessAt *time.Time

	// ListingCount, son BAŞARILI turda okunan ilan sayısı.
	ListingCount int

	// StatusCounts, pazaryerinin KENDİ panelinden okunan kova sayıları.
	//
	// Anahtar pazaryerinin kendi statü adı (Trendyol'da `archived`,
	// `blacklisted`, `locked`, `onSale`, `notOnSale`, `unapproved`),
	// değer o statünün `totalElements` değeri. Ekran kovaları bu
	// sayılardan gösteriyor; yerel bayrak sayımı Trendyol'un iç kuralını
	// tutturamadığı için (ham 6812 vs panel 6801). Boş = pazaryeri bu
	// sayıyı vermiyor ya da tur başarısız; ekran o zaman yerel sayıma
	// düşüyor.
	StatusCounts map[string]int
}

// Succeeded, turun başarılı olup olmadığını söyler.
func (r ChannelPullRun) Succeeded() bool {
	return strings.TrimSpace(r.LastError) == ""
}

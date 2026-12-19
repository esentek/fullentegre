// ROL:     DOMAIN
//          Platform enum, her platformun kimlik bilgisi alan tanımları ve
//          bağlantı kurulabilirlik durumu. Yeni platform eklemek bu dosyada
//          tek değişiklik (ADR-0005).
//
//          Alan listeleri pazaryerlerinin kendi API dokümanlarından alındı
//          (docs/04-api/). Bir alan uydurulmaz: pazaryeri neyi istiyorsa o
//          yazılır, yoksa doğrulama isteği reddedilir.
// KALIP:   -

package domain

import "fullentegre/pkg/apperr"

// Platform, desteklenen pazaryeri ve kargo servisi.
type Platform string

const (
	PlatformTrendyol    Platform = "trendyol"
	PlatformHepsiburada Platform = "hepsiburada"
	PlatformN11         Platform = "n11"
	PlatformPazarama    Platform = "pazarama"
	PlatformAmazon      Platform = "amazon"
	PlatformIdefix      Platform = "idefix"
	PlatformPttAVM      Platform = "pttavm"
	PlatformIdeaSoft    Platform = "ideasoft"
	PlatformKargonomi   Platform = "kargonomi"
)

// Availability, platforma bağlantı kurulup kurulamayacağı ve kurulamıyorsa
// sebebi. Üç hâl ayrı tutuluyor çünkü kullanıcıya söylenen şey farklı.
type Availability string

const (
	// AvailabilityReady: bağlantı kurulabilir.
	AvailabilityReady Availability = "ready"
	// AvailabilityComingSoon: pazaryerinin API desteği yok. Beklemekten başka
	// yapılacak bir şey yok.
	AvailabilityComingSoon Availability = "coming_soon"
	// AvailabilityDeferred: API var ama bizim tarafta gereken yetkilendirme
	// akışı henüz yazılmadı. Kullanıcının hatası değil, bizim eksiğimiz.
	AvailabilityDeferred Availability = "deferred"
)

// PlatformField, bir platformun kimlik bilgisi alanı.
//
// Secret ve Required arayüzün davranışını belirliyor: gizli alan okunamaz
// yazılır ve maskeli döner, zorunlu alan boşken kayıt reddedilir. Bu bilgi
// burada duruyor çünkü hangi alanın gizli olduğu platformun kendi
// sözleşmesinin parçası, arayüzün tercihi değil.
type PlatformField struct {
	Key      string // JSON anahtarı: "supplier_id", "api_key" vb.
	Label    string // arayüzde gösterilecek etiket
	Secret   bool   // gizli mi (maskelenir, göz düğmesiyle açılır)
	Required bool   // boş bırakılabilir mi
}

// platformFields, her platformun gerektirdiği kimlik bilgisi alanları.
var platformFields = map[Platform][]PlatformField{
	// Trendyol: Basic kimlik doğrulama. Ayrıca her isteğe istemci kimliği
	// başlığı zorunlu; başlıksız istek 403 alıyor. Başlığın biçimi
	// "<satıcı kimliği> - <entegratör adı>"; entegratör adı boş bırakılırsa
	// kendi entegrasyonumuz anlamına gelen sabit değer gönderilir. Bu yüzden
	// entegratör adı zorunlu değil ama bir alan olarak duruyor.
	PlatformTrendyol: {
		{Key: "supplier_id", Label: "Satıcı ID", Required: true},
		{Key: "api_key", Label: "API Key", Secret: true, Required: true},
		{Key: "api_secret", Label: "API Secret", Secret: true, Required: true},
		{Key: "integrator_name", Label: "Entegratör Adı"},
	},
	// Hepsiburada: Basic kimlik doğrulama. "Şifre" alanı aslında satıcı
	// panelinden alınan servis anahtarı.
	//
	// Sipariş servislerinde User-Agent başlığı da zorunlu; eksikse istek 403
	// alıyor. Başlık entegratörü tanımlıyor ve değeri entegratörün
	// Hepsiburada'da kayıtlı "developer user" adı. Alan boş bırakılırsa
	// kullanıcı adı gönderiliyor: kendi hesabına bağlanan satıcıda ikisi aynı.
	PlatformHepsiburada: {
		{Key: "store_id", Label: "Mağaza ID", Required: true},
		{Key: "username", Label: "Kullanıcı Adı", Required: true},
		{Key: "password", Label: "Servis Anahtarı", Secret: true, Required: true},
		{Key: "integrator_name", Label: "Entegratör Adı"},
	},
	// N11: kimlik istek başlıklarında taşınıyor.
	PlatformN11: {
		{Key: "app_key", Label: "App Key", Secret: true, Required: true},
		{Key: "app_secret", Label: "App Secret", Secret: true, Required: true},
	},
	// Pazarama: önce jeton alınıyor, sonra isteklerde kullanılıyor.
	PlatformPazarama: {
		{Key: "client_id", Label: "Client ID", Required: true},
		{Key: "client_secret", Label: "Client Secret", Secret: true, Required: true},
	},
	// IdeaSoft: tarayıcı üzerinden yetki verme akışı gerekiyor; alan listesi
	// duruyor ama bağlantı henüz kurulamıyor (AvailabilityDeferred).
	PlatformIdeaSoft: {
		{Key: "client_id", Label: "Client ID", Required: true},
		{Key: "client_secret", Label: "Client Secret", Secret: true, Required: true},
		{Key: "redirect_uri", Label: "Redirect URI", Required: true},
	},
	// Kargonomi: tek bir erişim jetonu taşıyor; iki parçalı anahtar yok.
	PlatformKargonomi: {
		{Key: "token", Label: "Erişim Jetonu", Secret: true, Required: true},
	},
}

// availability, bağlantı kurulamayan platformlar ve sebepleri. Listede
// olmayan platform bağlantıya hazır sayılır.
var availability = map[Platform]Availability{
	PlatformAmazon:   AvailabilityComingSoon,
	PlatformIdefix:   AvailabilityComingSoon,
	PlatformPttAVM:   AvailabilityComingSoon,
	PlatformIdeaSoft: AvailabilityDeferred,
}

// credentialGuide, kimlik bilgilerinin satıcı panelinde nerede olduğunu
// anlatan yönlendirme. Kullanıcı bilgiyi nereden bulacağını aramak zorunda
// kalmasın diye forma basılıyor.
var credentialGuide = map[Platform]string{
	PlatformTrendyol: "Trendyol Satıcı Paneli > sağ üstte Mağaza Adınız > " +
		"Hesap Bilgilerim > Entegrasyon Bilgileri. Bu bilgiler yalnızca " +
		"yönetici (master user) yetkisiyle giriş yapıldığında görünür.\n\n" +
		"Entegratör Adı: kendi Trendyol hesabınıza bağlanıyorsanız BOŞ " +
		"bırakın. Bir müşterinizin hesabına bağlanıyorsanız kendi firma " +
		"adınızı yazın — yalnızca İngilizce harf ve rakam, en fazla 30 " +
		"karakter (örnek: YazanTeknoloji).",
	PlatformHepsiburada: "Hepsiburada Merchant Panel > sağ üstte mağaza adınız > " +
		"Hesabım > Bilgilerim > Entegrasyon. Önce \"Entegratör ekle\" ile " +
		"yetkilendirme yapılır, sonra Mağaza ID ve Servis Anahtarı kopyalanır. " +
		"Yetkilendirmenin devreye girmesi birkaç saat sürebilir.\n\n" +
		"Entegratör Adı: kendi Hepsiburada hesabınıza bağlanıyorsanız BOŞ " +
		"bırakın — kullanıcı adınız gönderilir. Yetkilendirme ekranında " +
		"entegratör olarak başka bir ad tanımlıysa o adı yazın.",
	PlatformN11: "N11 Satıcı Paneli > Entegrasyon Bilgileri bölümünden App Key " +
		"ve App Secret alınır.",
	PlatformPazarama: "Pazarama İş Ortağım Paneli > Hesap Bilgileri > " +
		"Entegrasyon Bilgileri. Yeni anahtar üretmek için aynı ekrandaki " +
		"\"Yeni API Key Üret\" kullanılır.",
	PlatformKargonomi: "Kargonomi Paneli > hesap ayarlarındaki API bölümünden " +
		"erişim jetonu alınır.",
	PlatformIdeaSoft: "IdeaSoft bağlantısı tarayıcı üzerinden yetki verme " +
		"gerektiriyor ve henüz desteklenmiyor.",
}

// credentialRules, platforma özel BİÇİM kuralları. Alanın zorunlu olup
// olmadığı ayrı (PlatformField.Required); burası değerin şeklini denetler.
//
// Bu kurallar pazaryerinin kendi dokümanından geliyor. Kuralı burada
// uygulamazsak pazaryeri isteği reddediyor ve kullanıcı "bilgileriniz
// yanlış" mesajını görüyor — oysa yanlış olan tek bir alanın biçimi.
var credentialRules = map[Platform]func(map[string]string) error{
	PlatformTrendyol: validateTrendyolCredentials,
}

// validateTrendyolCredentials, entegratör adının biçimini denetler.
//
// Trendyol istemci kimliği başlığını "<satıcı kimliği> - <entegratör adı>"
// biçiminde istiyor ve entegratör adının alfanumerik, en fazla 30 karakter
// olmasını şart koşuyor. Boş bırakılabilir: o durumda başlığa Trendyol'un
// tanımladığı sabit "SelfIntegration" kelimesi yazılıyor.
func validateTrendyolCredentials(c map[string]string) error {
	name := c["integrator_name"]
	if name == "" {
		return nil // firma kendi hesabı: SelfIntegration gönderilecek
	}
	if len([]rune(name)) > 30 {
		return apperr.Invalid("connection.integrator_name_too_long",
			"entegratör adı en fazla 30 karakter olabilir")
	}
	for _, r := range name {
		isDigit := r >= '0' && r <= '9'
		isUpper := r >= 'A' && r <= 'Z'
		isLower := r >= 'a' && r <= 'z'
		if !isDigit && !isUpper && !isLower {
			return apperr.Invalid("connection.integrator_name_invalid",
				"entegratör adı yalnızca İngilizce harf ve rakam içerebilir; "+
					"boşluk ve Türkçe karakter kullanılamaz (örnek: YazanTeknoloji)")
		}
	}
	return nil
}

// MaxCredentialValueLength, tek bir kimlik bilgisi değerinin en fazla kaç
// karakter olabileceği. Pazaryerlerinin anahtarları bunun çok altında;
// sınır, şifrelenip saklanacak veriyi ve pazaryerine gidecek başlığı
// istemcinin keyfine bırakmamak için.
const MaxCredentialValueLength = 512

// numericFields, yalnız rakamdan oluşması gereken alanlar.
//
// Bu alanlar pazaryeri isteğinin ADRESİNE (URL yoluna) yazılıyor. Rakam
// dışı bir karakter ("/", "?", "..") isteği başka bir uca yöneltebilir;
// pazaryerine hiç gitmeden burada reddediliyor.
var numericFields = map[Platform][]string{
	// Trendyol satıcı kimliği sayısal bir kimlik.
	PlatformTrendyol: {"supplier_id"},
}

// guidFields, GUID biçiminde olması gereken alanlar. Aynı sebep: değer URL
// yoluna yazılıyor.
//
// Hepsiburada Mağaza ID'si rakam değil GUID (sipariş entegrasyonu belgesi:
// "merchantid (URL) — guid"); rakam şartı koymak gerçek mağaza kimliğini
// reddederdi.
var guidFields = map[Platform][]string{
	PlatformHepsiburada: {"store_id"},
}

// ValidateCredentials, kimlik bilgisi haritasını platformun sözleşmesine
// göre denetler:
//
//   - platformun tanımadığı anahtar reddedilir (alan listesi Fields()),
//   - her değer en fazla MaxCredentialValueLength karakter olabilir,
//   - URL yoluna yazılan alanlar biçim kuralına uymalı,
//   - platforma özel biçim kuralları (ör. Trendyol entegratör adı).
func (p Platform) ValidateCredentials(creds map[string]string) error {
	known := make(map[string]PlatformField, len(platformFields[p]))
	for _, f := range platformFields[p] {
		known[f.Key] = f
	}
	for k, v := range creds {
		f, ok := known[k]
		if !ok {
			return apperr.Invalid("connection.unknown_field",
				"bu platform için tanımsız kimlik bilgisi alanı: "+k)
		}
		if len([]rune(v)) > MaxCredentialValueLength {
			return apperr.Invalid("connection.field_too_long",
				f.Label+" alanı çok uzun")
		}
	}
	for _, k := range numericFields[p] {
		if v := creds[k]; v != "" && !isDigits(v) {
			return apperr.Invalid("connection.field_not_numeric",
				known[k].Label+" yalnızca rakamlardan oluşmalı")
		}
	}
	for _, k := range guidFields[p] {
		if v := creds[k]; v != "" && !isGUID(v) {
			return apperr.Invalid("connection.field_not_guid",
				known[k].Label+" geçerli bir kimlik değil; satıcı panelindeki "+
					"değeri olduğu gibi kopyalayın (ör. 1a2b3c4d-...)")
		}
	}
	if rule, ok := credentialRules[p]; ok {
		return rule(creds)
	}
	return nil
}

// IsSecretField, verilen anahtarın gizli alan olup olmadığını söyler.
//
// Platformun tanımadığı anahtar GİZLİ sayılır: eski bir kayıtta kalmış ya da
// alan listesinden çıkarılmış bir değerin ne olduğunu bilmiyoruz; yanlışlıkla
// açık göstermektense tamamen maskelemek güvenli olan.
func (p Platform) IsSecretField(key string) bool {
	for _, f := range platformFields[p] {
		if f.Key == key {
			return f.Secret
		}
	}
	return true
}

// HasField, anahtarın platformun alan listesinde olup olmadığını söyler.
func (p Platform) HasField(key string) bool {
	for _, f := range platformFields[p] {
		if f.Key == key {
			return true
		}
	}
	return false
}

func isDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return s != ""
}

// isGUID, 8-4-4-4-12 biçimindeki onaltılık kimliği tanır. Domain üçüncü parti
// kütüphane kullanmadığı için elle denetleniyor.
func isGUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, r := range s {
		switch i {
		case 8, 13, 18, 23:
			if r != '-' {
				return false
			}
		default:
			isHex := (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')
			if !isHex {
				return false
			}
		}
	}
	return true
}

// Valid, platformun tanımlı platformlardan biri olup olmadığını söyler.
func (p Platform) Valid() bool {
	switch p {
	case PlatformTrendyol, PlatformHepsiburada, PlatformN11, PlatformPazarama,
		PlatformAmazon, PlatformIdefix, PlatformPttAVM,
		PlatformIdeaSoft, PlatformKargonomi:
		return true
	default:
		return false
	}
}

// Availability, platforma bağlantı kurulabilirliğini döndürür.
func (p Platform) Availability() Availability {
	if a, ok := availability[p]; ok {
		return a
	}
	return AvailabilityReady
}

// IsSalesChannel, platformun ÜRÜN SATILAN bir kanal olup olmadığını
// söyler.
//
// KARGO ENTEGRASYONU SATIŞ KANALI DEĞİL: Kargonomi gönderi oluşturmak
// için bağlanıyor, oraya ürün açılmıyor. Ürün ekleme ekranı bu ayrıma
// bakıyor; bakmadığı sürece kullanıcıya "Kargonomi'ye ürün gönder"
// gibi bir seçenek gösteriliyordu.
func (p Platform) IsSalesChannel() bool {
	switch p {
	case PlatformTrendyol, PlatformHepsiburada, PlatformN11,
		PlatformPazarama, PlatformAmazon, PlatformIdefix,
		PlatformPttAVM, PlatformIdeaSoft:
		return true
	default:
		return false
	}
}

// SupportsProductUpload, platforma ÜRÜN GÖNDERİMİ yazılmış mı.
//
// SATIŞ KANALI OLMAK YETMİYOR: Amazon da İdefix de satış kanalı ama
// ürün gönderimi henüz yazılmadı. Ürün ekleme ekranı bu ayrıma bakıyor:
// gönderimi olmayan pazaryeri için varyant satırı açılmıyor, kutusu
// kapalı duruyor ve sebebi yazıyor.
func (p Platform) SupportsProductUpload() bool {
	switch p {
	case PlatformTrendyol, PlatformHepsiburada, PlatformN11,
		PlatformPazarama:
		return true
	default:
		return false
	}
}

// ProductUploadNote, gönderimi olmayan pazaryerinin sebebini söyler.
func (p Platform) ProductUploadNote() string {
	if p.SupportsProductUpload() {
		return ""
	}
	if !p.IsSalesChannel() {
		return "Bu bir kargo entegrasyonu; ürün gönderilmiyor."
	}
	return "Bu pazaryerine ürün gönderimi yakında geliyor."
}

// CanConnect, platforma kimlik bilgisi girilip bağlantı kurulabilir mi.
func (p Platform) CanConnect() bool {
	return p.Valid() && p.Availability() == AvailabilityReady
}

// IsComingSoon, platformun "yakında" etiketli olup olmadığını söyler.
// Yetkilendirme akışı yazılmadığı için bekleyen platformlar (IdeaSoft) bu
// kapsamda DEĞİL; onlar için Availability'ye bakılır.
func (p Platform) IsComingSoon() bool {
	return p.Availability() == AvailabilityComingSoon
}

// Fields, platformun gerektirdiği kimlik bilgisi alanlarının bir kopyasını
// döndürür. Kopya döndürmek önemli: çağıran diziyi değiştirse bile içteki
// tanım bozulmaz.
func (p Platform) Fields() []PlatformField {
	src := platformFields[p]
	out := make([]PlatformField, len(src))
	copy(out, src)
	return out
}

// RequiredFields, zorunlu alanların anahtarlarını döndürür. Doğrulama bu
// listeye bakıyor.
func (p Platform) RequiredFields() []string {
	var out []string
	for _, f := range platformFields[p] {
		if f.Required {
			out = append(out, f.Key)
		}
	}
	return out
}

// CredentialGuide, kimlik bilgilerinin satıcı panelinde nerede olduğunu
// anlatan metni döndürür.
func (p Platform) CredentialGuide() string {
	return credentialGuide[p]
}

// AllPlatforms, tüm desteklenen platformları döndürür.
func AllPlatforms() []Platform {
	return []Platform{
		PlatformTrendyol, PlatformHepsiburada, PlatformN11, PlatformPazarama,
		PlatformAmazon, PlatformIdefix, PlatformPttAVM,
		PlatformIdeaSoft, PlatformKargonomi,
	}
}

// ROL:     OUTBOUND PORT
//          Listeleme'nin dış dünyaya bakan arayüzleri ve paylaştığı
//          yanıt tipleri (ADR-0006, ADR-0055).
//
//          KATALOG'UN PORT'LARINDAN AYRI: iki context birbirinin
//          arayüzünü görmüyor. Listeleme ürünü Katalog'dan gateway
//          üzerinden okuyor (ADR-0012, ADR-0016).
// KALIP:   -

package application

import (
	"context"
	"time"

	"fullentegre/modules/listing/internal/domain"
)

// ── Katalog köprüsü ───────────────────────────────────────────────────

// CatalogProducts, ilanlanacak ürünün tarifini Katalog'dan okur.
//
// TEK METOT ve bilerek dar: Listeleme'nin Katalog'dan istediği tek şey
// "bu ürün pazaryerine nasıl gidecek" sorusunun cevabı. Katalog'un
// kalem defteri, reçetesi ve üretim kaydı bu context'i hiç
// ilgilendirmiyor.
//
// GÖRSEL ADRESİ ÇÖZÜLMÜŞ GELİYOR: görsel Katalog'un verisi, yerel dosya
// asıl kaynak ve herkese açık adres tek kullanımlık. Listeleme o
// dosyaya hiç dokunmuyor (ADR-0055 §2).
type CatalogProducts interface {
	// ForListing, ürünün ilan için gereken tarifini verir.
	//
	// KAYIT SAHİPLİĞİ (ADR-0036): sorgu satıcı kimliğiyle birlikte
	// çalışıyor; başka firmanın ürünü dönmüyor.
	ForListing(ctx context.Context, sellerID, productID string) (
		*domain.ListedProduct, error)
}

// CatalogVariantCodes, BARKOD VE SATICI KODUNDAN varyant arar
// (change 20 · 11.3).
//
// CatalogProducts'TAN AYRI PORT ve ayrım bilerek: öteki "şu ürünü ver"
// diyor, bu "şu kod bizde var mı" diye soruyor. İkisi aynı arayüzde
// olsaydı, yalnız ürün tarifi isteyen bir çağıran kod aramasını da
// taklit etmek zorunda kalırdı.
//
// NEDEN KATALOG'A SORULUYOR: varyant Katalog'un verisi ve iki context
// birbirinin tablosunu okumuyor (ADR-0055 §2). Listeleme kodu biliyor,
// o kodun hangi varyant olduğunu bilmiyor.
type CatalogVariantCodes interface {
	// FindByCodes, verilen kodların hangi varyanta karşılık geldiğini
	// verir.
	//
	// TEK SORGUDA ÇOK KOD: çekilen bir mağazada binlerce ilan
	// olabiliyor; kod başına sorgu açmak binlerce sorgu demek.
	//
	// BULUNAMAYAN KOD SONUÇTA YOK, hata değil: pazaryerindeki ilanın
	// bizde karşılığı olmaması zaten beklenen durum.
	//
	// KAYIT SAHİPLİĞİ (ADR-0036): sorgu satıcı kimliğiyle birlikte
	// çalışıyor; başka firmanın varyantı dönmüyor.
	FindByCodes(ctx context.Context, sellerID string, codes []string) (
		[]CatalogVariantMatch, error)
}

// CatalogVariantMatch, bir kodun bizdeki karşılığı.
type CatalogVariantMatch struct {
	ProductID string
	VariantID string

	// Barcode ve MerchantSKU, varyantın BİZDEKİ kodları. İkisi de
	// dönüyor çünkü çağıran hangi alanın tuttuğunu ekrana yazıyor.
	Barcode     string
	MerchantSKU string
}

// CatalogProductSummaries, bağlı ana ürünlerin ADINI ve görselini
// Katalog'dan okur (change 20 · "Satıcı / Pazaryeri Ürünleri").
//
// AYRI PORT VE BİLEREK DAR: ilan listesi satır başına yalnız "bağlı
// ana ürün" sütununu dolduruyor. `CatalogProducts.ForListing`
// kullanılsaydı satır başına bir çağrı açılır ve her biri varyantları,
// görselleri, çözülmüş adresleri de taşırdı.
type CatalogProductSummaries interface {
	// ByIDs, verilen ürünlerin özetini TEK ÇAĞRIDA verir.
	//
	// BULUNAMAYAN ÜRÜN SONUÇTA YOK, hata değil: silinmiş tek bir ürün
	// yüzünden bütün liste kapanmıyor.
	//
	// KAYIT SAHİPLİĞİ (ADR-0036): satıcı kimliği zorunlu.
	ByIDs(ctx context.Context, sellerID string, productIDs []string) (
		[]CatalogProductSummary, error)
}

// CatalogProductSummary, bağlı ana ürünün listede gösterilen özeti.
type CatalogProductSummary struct {
	ID    string
	Title string

	// ImageURL, ilk görselin gösterilebilir adresi. Boş olabilir.
	ImageURL string

	// VariantCount, ürünün kaç varyantı olduğu.
	VariantCount int
}

// ChannelPullRunRepository, ilan çekme turlarının sonucunu saklar
// (change 20 · 11.2).
//
// NEDEN GEREKİYOR: ekranda boş listenin iki ayrı sebebi olabiliyor —
// mağazada gerçekten ilan yok, ya da ilanlar çekilemedi (jeton
// geçersiz, hesap kısıtlı, pazaryeri düşük). İkisi kullanıcıya farklı
// şey söylüyor; ayrım yapılmazsa kullanıcı pazaryerinde duran ilanları
// bizde yeniden açmaya kalkıyor.
type ChannelPullRunRepository interface {
	// Save, bir turun sonucunu yazar.
	//
	// BAŞARISIZ TUR İLANLARI SİLMİYOR: bu yazma yalnız tur kaydına
	// dokunuyor. Çekilmiş ilanlar yerinde kalıyor — silinseydi geçici
	// bir jeton hatası kullanıcının bütün listesini süpürürdü.
	Save(ctx context.Context, run domain.ChannelPullRun) error

	// ForTarget, bir mağazanın SON tur sonucunu verir.
	//
	// HİÇ TUR KOŞMAMIŞSA nil, hata değil: kurulum yeni olabilir ve
	// ekran boş listeyi "henüz çekilmedi" diye açıklıyor.
	ForTarget(ctx context.Context, sellerID, channel,
		targetPartnerID string) (*domain.ChannelPullRun, error)
}

// BrandRequest, marka çözümleme isteği.
type BrandRequest struct {
	Name               string
	CategoryExternalID string
}

type BrandResolution struct {
	Channel string
	Name    string

	// Kind, değerin kanalda ne olduğu: kimlik, guid, metin ya da
	// öznitelik.
	Kind  string
	Value string

	// AttributeExternalID, marka bir öznitelik olarak taşınıyorsa o
	// özniteliğin kimliği (bir kanalda marka ayrı alan değil).
	AttributeExternalID string

	// CustomValue, öznitelik değeri listeden değil serbest metin olarak
	// gidiyorsa true.
	CustomValue bool

	Resolved bool
	Warning  string
}

// CatalogMatch, bir barkodun kanal kataloğundaki durumu.
type CatalogMatch struct {
	Found bool

	// SellerCount, o barkodu satan satıcı sayısı. Bilinmiyorsa sıfır.
	SellerCount int

	// Note, kanala özel açıklama. Ekran olduğu gibi gösteriyor.
	Note string
}

// ChannelAttributeFormResponse, bir kanalın bir kategorideki formu.
type ChannelAttributeFormResponse struct {
	Channel            string `json:"channel"`
	CategoryExternalID string `json:"category_external_id"`

	// Required ve Optional AYRI LİSTELER: ekran zorunluları üstte,
	// opsiyonelleri KAPALI bir bölümde gösteriyor. Bir kanalın opsiyonel
	// listesi otuzdan fazla alan olabiliyor.
	Required []ChannelAttributeView `json:"required"`
	Optional []ChannelAttributeView `json:"optional"`

	// Fetched, şemanın çekilip çekilmediği. Çekilmemişse ekran boş form
	// göstermiyor, sebebini yazıyor.
	Fetched bool `json:"fetched"`
}

// ChannelAttributeOptionView, bir özniteliğin seçilebilir değeri.
type ChannelAttributeOptionView struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// ChannelAttributeRepository, kanal kategorilerinin öznitelik şemasını
// saklar.
//
// ŞEMA ÖNBELLEKLENİYOR: kullanıcı kategoriyi seçtiği anda form dolmak
// zorunda. Her seçimde dört kanala gitmek hem yavaş hem hız sınırını
// yiyor.
type ChannelAttributeRepository interface {
	// ForCategory, bir kanal kategorisinin özniteliklerini verir.
	ForCategory(ctx context.Context, channel, categoryExternalID string) (
		[]domain.ChannelAttribute, error)

	// OptionsFor, bir özniteliğin seçilebilir değerlerini verir.
	//
	// AYRI ÇAĞRI: bir özniteliğin binlerce değeri olabiliyor ve şema
	// okunurken hepsini taşımak gereksiz.
	OptionsFor(ctx context.Context, channel, categoryExternalID,
		attributeExternalID string) ([]domain.ChannelAttributeOption, error)

	// Replace, bir kanal kategorisinin şemasını baştan yazar.
	Replace(ctx context.Context, channel, categoryExternalID string,
		attrs []domain.ChannelAttribute,
		options map[string][]domain.ChannelAttributeOption) error

	// FetchedAt, şemanın en son ne zaman tazelendiğini verir.
	//
	// Bayat şema geçersiz değer gönderilmesine yol açıyor: kanal
	// öznitelik ekleyip çıkarıyor.
	FetchedAt(ctx context.Context, channel, categoryExternalID string) (
		time.Time, error)
}

// ChannelAttributeSource, kanal kategorisinin öznitelik şemasını
// KANALDAN okur.
//
// Depo saklıyor, bu port çekiyor. İkisi ayrı: biri bizim veritabanımız,
// öteki dış servis.
type ChannelAttributeSource interface {
	// Channel, hangi kanalın istemcisi olduğunu söyler.
	Channel() string

	// NeedsCredentials, kimlik gerektirip gerektirmediği.
	NeedsCredentials() bool

	// FetchAttributes, bir kategorinin öznitelik şemasını ve değer
	// listelerini çeker.
	FetchAttributes(ctx context.Context, creds map[string]string,
		categoryExternalID string) ([]domain.ChannelAttribute,
		map[string][]domain.ChannelAttributeOption, error)
}

// ChannelAttributeValueRepository, kullanıcının kanal formunda
// doldurduğu değerleri saklar.
type ChannelAttributeValueRepository interface {
	ForProduct(ctx context.Context, sellerID, productID string) (
		[]domain.ChannelAttributeValue, error)

	Replace(ctx context.Context, sellerID, productID string,
		values []domain.ChannelAttributeValue) error
}

// ChannelAttributeValueView, kanal formunda doldurulmuş bir değer.
type ChannelAttributeValueView struct {
	Channel             string `json:"channel"`
	AttributeExternalID string `json:"attribute_external_id"`

	// VariantPosition sıfırsa değer ÜRÜN düzeyinde: bütün varyantlara
	// aynı gidiyor. Doluysa o varyanta ait.
	VariantPosition int `json:"variant_position,omitempty"`

	ValueExternalID string `json:"value_external_id,omitempty"`
	ValueText       string `json:"value_text,omitempty"`
}

// ChannelAttributeView, kanal formundaki bir alan.
type ChannelAttributeView struct {
	ID   string `json:"id"`
	Name string `json:"name"`

	// Required, zorunlu alanlar formun BAŞINDA gösteriliyor.
	Required bool `json:"required"`

	// VariantAxis true ise alan VARYANT SAYISI KADAR soruluyor.
	VariantAxis bool `json:"variant_axis"`

	// SplitsCard true ise değeri değişince kanal AYRI İLAN KARTI açıyor.
	// Kullanıcıya bu fark anlatılıyor.
	SplitsCard bool `json:"splits_card"`

	// AllowsCustomValue false ise değer yalnız listeden seçilebiliyor.
	AllowsCustomValue    bool `json:"allows_custom_value"`
	AllowsMultipleValues bool `json:"allows_multiple_values"`

	Options []ChannelAttributeOptionView `json:"options,omitempty"`
}

// ChannelBrandResolver, ortak marka adını kanalın istediği biçime çevirir.
//
// DÖRT KANAL DÖRT AYRI ŞEY İSTİYOR: biri tam sayı kimlik, biri guid, biri
// serbest metin, biri markayı bir öznitelik olarak taşıyor. Kullanıcı tek
// bir ad yazıyor; çeviri burada.
type ChannelBrandResolver interface {
	Channel() string
	NeedsCredentials() bool

	Resolve(ctx context.Context, creds map[string]string,
		req BrandRequest) (BrandResolution, error)
}

// ChannelCatalogQuery, bir barkodun kanalın KATALOĞUNDA olup olmadığını
// sorar.
//
// GÖNDERİM ENGELLENMİYOR, SÖYLENİYOR: ortak bir ürün sayfasında durmanın
// mı yoksa ayrı sayfa açmanın mı daha iyi olduğu ticari bir karar.
type ChannelCatalogQuery interface {
	Channel() string
	NeedsCredentials() bool

	// LookupBarcodes, barkodların katalogdaki durumunu verir.
	LookupBarcodes(ctx context.Context, creds map[string]string,
		barcodes []string) (map[string]CatalogMatch, error)
}

// ChannelDispatchResultReader, takip anahtarıyla sonucu SORAR.
//
// AYRI PORT, çünkü ayrı bir arka plan işi kullanıyor ve bazı kanallarda
// gönderimden tamamen farklı bir uca gidiyor.
type ChannelDispatchResultReader interface {
	Channel() string

	// TrackingWindow, takip anahtarının sorgulanabildiği süre.
	//
	// KANAL SÖYLÜYOR, boru hattı varsaymıyor: Trendyol ve Pazarama'da
	// dört saat, ötekilerde belgelenmemiş. Sıfır dönerse süre
	// bilinmiyor demek ve anahtar kendiliğinden atılmıyor.
	TrackingWindow() time.Duration

	// ReadResult, anahtarla sonucu sorar.
	ReadResult(ctx context.Context, creds map[string]string,
		trackingKey string) (*DispatchResult, error)
}

// ChannelFieldFlagsView, hangi alanların ELLE YAZILDIĞI.
//
// Ekran bunu işaretliyor: elle yazılan alan ortak değer değişse bile
// korunuyor, kullanıcının hangi değeri kendi yazdığını görmesi gerekiyor.
type ChannelFieldFlagsView struct {
	Barcode     bool `json:"barcode"`
	MerchantSKU bool `json:"merchant_sku"`
	ListPrice   bool `json:"list_price"`
	SalePrice   bool `json:"sale_price"`
	VATRate     bool `json:"vat_rate"`
	Stock       bool `json:"stock"`
}

// ChannelFieldRuleView, bir kanalın bir alandaki kuralının ANLATIMI.
//
// NOT'TAN FARKI: not yalnız DEĞİŞEN alan için doğuyor. Bu ise değer
// değişmese de duruyor — kullanıcı o kanalın ne beklediğini her zaman
// görebilsin diye.
type ChannelFieldRuleView struct {
	Channel string `json:"channel"`
	Field   string `json:"field"`
	Text    string `json:"text"`
}

// ChannelFieldRules, bir kanalın alan kurallarını uygular.
//
// KURAL TEK YERDE: barkod dolgusu, büyük harfe çevirme, liste fiyatı
// yükseltme, uzunluk kırpma — hepsi kanal adaptöründe.
//
// Daha önce kullanılan sistem barkod dolgusunu hem arayüzde hem sunucuda
// ayrı yazmıştı; kendi belgesinde "birini değiştirirsen diğerini de
// değiştir" uyarısı duruyordu. İki kopya zamanla ayrışır.
type ChannelFieldRules interface {
	Channel() string

	// Apply, ortak değerleri kanalın kuralından geçirir.
	//
	// İKİNCİ DÖNÜŞ DEĞERİ: hangi alanın neden değiştiği. Ekran bunu
	// olduğu gibi gösteriyor — SESSİZ KIRPMA YOK.
	Apply(common domain.ChannelFieldValues, suffix bool) (
		domain.ChannelFieldValues, map[domain.ChannelField]string)

	// ValidateTemplate, aktarım şablonunun alanlarını doğrular.
	//
	// Her kanal farklı şey istiyor; hangi anahtarların geçerli olduğunu
	// kanal söylüyor.
	ValidateTemplate(fields map[string]string) error

	// TemplateFields, şablon formunda sorulacak alanları tanımlar.
	TemplateFields() []ChannelTemplateField

	// Describe, alan başına kanalın kuralını ANLATIR.
	//
	// Apply yalnız DEĞİŞEN alanın sebebini döndürüyor; kullanıcı ise
	// değer değişmese de o kanalın ne beklediğini görmek istiyor.
	// Ekranda her alanın yanındaki ⓘ bu metni gösteriyor.
	//
	// KURAL TEK YERDE: metin de kuralı uygulayan adaptörde duruyor,
	// ekranda kanal adı geçen tek bir satır yok.
	Describe() map[domain.ChannelField]string
}

// ChannelListingActions, verilen HAM STATÜDE hangi işlere izin
// verildiğini söyler.
//
// MATRİS VERİ, KOD DEĞİL (ADR-0054 §3). Dört pazaryeri × sekiz statü ×
// yedi iş; if zinciriyle yazıldığında okunmaz oluyor ve beşinci
// pazaryerinde her ekran tek tek açılıyor. Ekran bu port'a soruyor ve
// kanal adına bakan tek bir koşul taşımıyor.
type ChannelListingActions interface {
	Channel() string

	// AllowedActions, o statüde açık olan işleri verir.
	//
	// TANINMAYAN STATÜ HATA DEĞİL: pazaryeri yeni bir statü adı
	// döndürdüğünde boş liste dönüyor ve ekran bütün düğmeleri kapatıp
	// sebebini yazıyor. Uydurulmuş izin, kullanıcıyı pazaryerinin
	// reddedeceği bir işe yollardı.
	AllowedActions(externalStatus string) []ListingAction

	// ActionReason, izin verilmeyen bir işin NEDEN kapalı olduğunu
	// kullanıcıya yazacak metni verir.
	ActionReason(externalStatus string, action ListingAction) string

	// FilterGroups, kanalın KENDİ süzgeç gruplarını verir — sayısız
	// tanım olarak.
	//
	// NEDEN SABİT ÜÇ KOVA DEĞİL: "aktif · onay · pasif" üçlüsü
	// Trendyol'un paneline uyuyor, Hepsiburada'nınkine UYMUYOR.
	// Hepsiburada panelinde onay süreci HİÇ GÖSTERİLMİYOR; orada ana
	// kovalar "Satışta · Tükendi · Satışa Kapalı · Kilitli" ve onay
	// süreci yalnız API'den dönüyor, yani ayrı bir eksen. Sabit üçlü
	// bu kuralı ilk pazaryerinde kırıyordu.
	//
	// EKRAN NE GELİRSE ONU ÇİZİYOR (ADR-0054 §3): grup başlığını,
	// öğeleri, rozet rengini ve ⓘ metnini sunucu söylüyor. Beşinci
	// pazaryeri eklendiğinde masaüstünde tek satır değişmiyor —
	// yalnız o kanalın grup tanımı yazılıyor.
	//
	// SAYILAR BURADA YOK: tanım durağan, sayı o anki veriye ait.
	// İkisi birlikte dönseydi tanım her sorguda yeniden kurulurdu.
	FilterGroups() []ListingFilterGroup

	// FilterCodes, bir ilanın HANGİ GRUPTA HANGİ KODA düştüğünü verir.
	//
	// SAYIM VE SÜZME BUNUNLA YAPILIYOR: uygulama katmanı her satır
	// için bunu bir kez çağırıp kodları sayıyor. Kova başına ayrı
	// sorgu açılmıyor.
	//
	// EN ALT KODU VERİYOR: Trendyol'un "Onay Sürecindeki Ürünler"
	// kovasının altındaki "Onay Bekleyenler" gibi. Üst kovanın sayısı
	// çocuklarının toplamından çıkıyor; iki yerde sayılmıyor.
	//
	// GRUBA DÜŞMEYEN SATIR O GRUPTA SAYILMIYOR: tanınmayan statüde
	// anahtar hiç dönmüyor. Uydurulmuş bir kovaya koymak, kullanıcıyı
	// yanlış sayıya baktırmak olurdu (ADR-0054 §5).
	//
	// GRUP BAŞINA BİRDEN ÇOK KOD DÖNEBİLİR ve bu pazaryerinin kendi
	// davranışı. Trendyol'da bir ilan aynı anda hem arşivde hem kara
	// listede olabiliyor; panel onu İKİ KOVADA BİRDEN sayıyor ve
	// kullanıcı iki kovada da görüyor.
	//
	// ÜST KOVA KODU DA DÖNÜYOR. Üst kovanın sayısı çocuklarının
	// toplamı DEĞİL: aynı ilan iki çocuğa birden düşebildiği için
	// toplam gerçek ilan sayısını aşardı. Trendyol panelinde de
	// öyle — alt kovaların toplamı üst kovadan büyük.
	FilterCodes(in ListingStatusInput) map[string][]string

	// SplitReasons, ham sebep metnini AYRI SEBEPLERE ayırır ve
	// kodlu olanları adlandırır.
	//
	// NEDEN KANALA SORULUYOR: dört pazaryerinin yalnız BİRİNDE kodlu
	// sebep var — Hepsiburada `LockReasons[]` içinde
	// `PriceIsLessThanThreshold` gibi sabitler döndürüyor. Ötekiler
	// serbest Türkçe cümle veriyor. Hangi metnin kod olduğunu yalnız
	// o kanalın dosyası biliyor; uygulama katmanı yalnız sonucu
	// taşıyor (ADR-0054 §3).
	//
	// SERBEST METİN ÇEVRİLMİYOR (ADR-0054 §1): kod değilse `Label`
	// pazaryerinin cümlesinin kendisi oluyor. Kodluysa `Code` da
	// dönüyor ve KAYBOLMUYOR; ekran süzgeci onunla çalışıyor.
	//
	// BİRDEN ÇOK SEBEP: aynı ilan birden fazla sebeple kapanmış
	// olabiliyor ve Hepsiburada bunu liste olarak veriyor. Biri
	// seçilmiyor, hepsi dönüyor.
	SplitReasons(raw string) []ListingReason

	// Classify, ham statüyü EKRANIN OKUDUĞU alanlara indirir: üst kova,
	// alt durum, sebep metni, değiştirilebilir alanlar ve o alt durumda
	// açık olan işler.
	//
	// AllowedActions'DAN AYRI DURUYOR ve onu kapsıyor. Gerekçe: bazı
	// alt durumlar ham statüden değil SAYIDAN türüyor (Trendyol
	// `approved` aynı anda tükenen, fiyatsız ve satışa kapalı
	// olabiliyor) ve o üç durumda açık olan işler aynı değil. Ham
	// statüyü anahtar alan AllowedActions bu ayrımı yapamıyor; kendisi
	// hâlâ duruyor çünkü yalnız statü bilinen yerlerde (izin matrisi
	// testleri, kural listesi) tek başına soruluyor.
	Classify(in ListingStatusInput) ListingStatusView
}

// ListingStatusInput, bir ilanın sınıflandırılması için gereken girdi.
//
// SAYILAR DA GİRİYOR, YALNIZ STATÜ DEĞİL: dört pazaryerinin üçünde alt
// durum ham statüden türemiyor. Trendyol'da `tukendi` ile
// `fiyat_gerekli` ayrımı `stock.quantity` ve `price.salePrice`
// sayılarından, n11'de `tukendi` ikinci bir alandan (`saleStatus`),
// Hepsiburada'da `tukendi` ile `satisa_kapali` ayrımı
// `availableStock`'tan geliyor (pazaryeri_statu_islemleri.md §1-§4,
// "Üst kova ve alt durum nasıl türüyor").
type ListingStatusInput struct {
	// ExternalStatus, pazaryerinin KENDİ statü adı, HAM.
	//
	// BOŞ OLABİLİR ve boşluğun iki ayrı anlamı var; ikisini
	// StatusRead ayırıyor.
	ExternalStatus string

	// StatusRead, ham statünün pazaryerine SORULUP sorulmadığı.
	//
	// NEDEN GEREKİYOR: Hepsiburada "tükendi" ve "satışa kapalı" için
	// metin statü DÖNDÜRMÜYOR, yalnız bayrak ve sayı veriyor
	// (pazaryeri_statu_islemleri.md §2, ⚠ notu). Ad uydurmak ADR-0054
	// §1'e aykırı olduğu için o iki durumda ham statü boş kalıyor. Boş
	// statü ile "henüz hiç okunmadı" aynı şey değil: ilki
	// sınıflandırılıyor, ikincisi boş kova dönüyor.
	StatusRead bool

	// Stock, ilanın adedi. nil = bilinmiyor.
	Stock *int64

	// SalePrice, ilanın satış fiyatı. nil = bilinmiyor.
	SalePrice *domain.Money

	// Reason, pazaryerinin KENDİ ret / durdurma metni, ham.
	//
	// ÇEVRİLMİYOR (ADR-0054 §1, §4). Adaptör bunu olduğu gibi
	// taşıyor; yalnız pazaryerinin hiç sebep alanı olmadığı
	// durumlarda (Trendyol `tukendi` · `fiyat_gerekli`) eksiğin ne
	// olduğunu kendi cümlemizle yazıyor.
	Reason string

	// ExtraStatuses, ilanın AYNI ANDA taşıdığı ÖTEKİ ham statüler.
	//
	// NEDEN GEREKİYOR: Trendyol tek bir statü alanı döndürmüyor;
	// `archived`, `blacklisted`, `locked`, `onSale` ayrı ayrı
	// bayraklar ve bir ilan birkaçını birden taşıyabiliyor. Biz
	// `ExternalStatus` alanına BİR baskın ad yazıyoruz — izin matrisi
	// tek anahtarla çalışıyor — ama kova sayıları baskın ada göre
	// sayılınca panelle tutmuyordu: 6812 arşivli ilanın 578'i aynı
	// zamanda kara listede olduğu için "Arşivdekiler" 6234 görünüyor,
	// panelde 6801 yazıyordu.
	//
	// BOŞ OLABİLİR: tek statü alanı döndüren pazaryerlerinde (n11,
	// Pazarama) hiç dolmuyor.
	ExtraStatuses []string
}

// ListingStatusView, ham statünün ekranın okuduğu hâle indirilmiş
// karşılığı (change 20 · 13.19-13.23).
type ListingStatusView struct {
	// Group, üst kova: aktif · onay · pasif. BOŞ = tanınmayan statü.
	Group string

	// Detail, alt durum. Aktif kovada boş kalıyor; o kovanın alt
	// durumu yok.
	Detail string

	// Reason, satışa durdurulma ya da ret sebebi.
	Reason string

	// EditableFields, o durumda pazaryerinin güncellemeyi KABUL ETTİĞİ
	// alanlar.
	EditableFields []string

	// Actions, o durumda açık olan işler.
	Actions []ListingAction

	// StatusLabel, pazaryeri HİÇ STATÜ ADI VERMEDİĞİNDE ekranda
	// gösterilecek ad — BİZİM YAZDIĞIMIZ metin.
	//
	// ⚠ ADR-0054 §1'DEN BİLİNÇLİ SAPMA, KULLANICININ KARARI.
	//
	// Kural "pazaryerinin statüsü çevrilmez" diyor ve geçerli. Ama
	// Hepsiburada İKİ KOVA İÇİN HİÇ METİN DÖNDÜRMÜYOR: "tükendi" ve
	// "satışa kapalı" yalnız `IsSalable` bayrağı ve `availableStock`
	// sayısı olarak geliyor (pazaryeri_statu_islemleri.md §2, ⚠ notu).
	// Çevrilecek bir metin yok; seçenek "boş bırakmak" ile "kendi
	// kelimemizi yazmak" arasındaydı. Boş statü kullanıcıya hiçbir şey
	// söylemiyordu.
	//
	// HAM KARŞILIĞI KAYBOLMUYOR: hangi alanlardan türediği
	// StatusSource'ta ve çözülmemiş cevabın tamamı `raw_state`
	// kolonunda duruyor.
	//
	// YALNIZ ADSIZ KOVALAR İÇİN: pazaryerinin metin döndürdüğü her
	// statüde bu alan BOŞ kalıyor ve ham statü olduğu gibi
	// gösteriliyor.
	StatusLabel string

	// StatusSource, StatusLabel'ın HANGİ HAM ALANLARDAN türediği.
	//
	// EKRAN İPUCUNDA GÖSTERİLİYOR: kullanıcı "bu adı siz mi
	// uydurdunuz" diye sorduğunda cevabı burada —
	// "IsSalable=false · availableStock=0" gibi. Pazaryerinin ham
	// verisi hiçbir yerde kaybolmuyor.
	//
	// StatusLabel boşken bu da boş.
	StatusSource string
}

// ChannelListingCatalog, MAĞAZADAKİ BÜTÜN İLANLARI okur
// (change 20 · 11.2).
//
// ChannelListingReader'DAN AYRI PORT, çünkü soru ters yönde: öteki
// "bizdeki şu kodun ilanı var mı" diye soruyor, bu "mağazada ne varsa
// söyle" diyor. Bizde karşılığı olmayan ilan ancak bu yönden
// bulunabiliyor — mutabakat döngüsü yalnız bizde zaten satırı olan
// ilanları tazeliyor.
//
// SAYFA SAYFA OKUNUYOR VE SAYFALAMA DÖRT KANALDA DÖRT AYRI ŞEY:
// Trendyol onaylı/onaysız iki ayrı uç ve sayfa × boyut 10.000'i
// geçemiyor, Hepsiburada statüyü ZORUNLU sorgu parametresi yapıyor ve
// "bütün statüler" diye bir çağrı yok, n11 tek uçtan `totalPages` ile
// veriyor, Pazarama onaylıda imleç (cursor) onaysızda sayfa numarası
// kullanıyor. Adaptör kendi yöntemini biliyor; uygulama katmanı
// bilmiyor (ADR-0053 §4).
type ChannelListingCatalog interface {
	Channel() string

	// ListAll, mağazadaki ilanları okur ve her birini yield'a verir.
	//
	// GERİ ÇAĞRI, DİZİ DEĞİL: bir mağazada on binlerce ilan olabiliyor
	// ve hepsini belleğe toplamak gereksiz. Çağıran her kaydı alıp
	// işliyor, bellekte yalnız bir sayfa duruyor.
	//
	// BÜTÜN SAYFALAR DOLAŞILIYOR, yarıda bırakılmıyor: eksik çekilen
	// liste ekranda "bu ilan pazaryerinde yok" demek olurdu.
	//
	// yield HATA DÖNDÜRÜRSE OKUMA DURUYOR: yazma başarısızsa kalan
	// sayfaları çekmenin anlamı yok, hız sınırı boşuna tükenir.
	ListAll(ctx context.Context, creds map[string]string,
		yield func(ChannelListingRecord) error) error
}

// ChannelPanelCounts, pazaryerinin panel sayılarını (statü adı → sayı)
// EKRANIN kova kodlarına çeviren OPSİYONEL port.
//
// NEDEN KANALDA: hangi statü hangi kovaya düşüyor pazaryerine özel bir
// bilgi (Trendyol'da notOnSale → Pasif, blacklisted → Satışa Kapananlar).
// Handler kanal adına bakmıyor (ADR-0054 §3); eşlemeyi kanalın kendisi
// yapıyor. Dönen haritanın anahtarları ListingGroup*/ListingDetail*
// kodları; listede olmayan kovalar (Trendyol'da Tükenenler, Fiyatı
// Girilmesi Gerekenler) haritada yok ve yerel sayımda kalıyor.
type ChannelPanelCounts interface {
	PanelCounts(panel map[string]int) map[string]int
}

// ChannelStatusCounts, pazaryerinin KENDİ panelindeki kova sayılarını
// doğrudan veren OPSİYONEL port.
//
// NEDEN AYRI ARAYÜZ: her pazaryeri kova sayısını filtreyle veremiyor.
// Trendyol'un ürün filtre ucu `status` parametresiyle her kovanın
// `totalElements`'ini döndürüyor ve bu sayı panelde görünenin ta
// kendisi. Veren kanal bunu karşılıyor; vermeyen kanalda çekme işi tip
// doğrulamasıyla atlıyor ve ekran yerel sayıma düşüyor.
//
// NEDEN ListAll'A EKLENMEDİ: ListAll bütün ilanları dolaşıyor; bu ise
// kova başına tek `size=1` sorgusu — ayrı bir iş, ayrı maliyet.
type ChannelStatusCounts interface {
	Channel() string

	// StatusCounts, kova adı → o kovadaki ilan sayısı. Anahtar
	// pazaryerinin kendi statü adı (Trendyol'da archived/blacklisted/
	// locked/onSale/notOnSale/unapproved).
	StatusCounts(ctx context.Context, creds map[string]string) (
		map[string]int, error)
}

// ChannelListingRecord, mağazadan okunmuş tek bir ilan.
//
// HAM VERİ TAŞIYOR (ADR-0054 §1): statü ve sebep metni pazaryerinin
// kendi kelimesiyle duruyor, çevrilmiyor.
type ChannelListingRecord struct {
	// ExternalKey, satırın pazaryerindeki kimliği — TEKİLLİK ANAHTARI.
	//
	// ADAPTÖR DOLDURUYOR: dört kanalda dört ayrı alan kimlik oluyor ve
	// Pazarama ayrı bir ilan kimliği hiç döndürmüyor. Hangi alanın
	// kimlik olduğunu yalnız adaptör biliyor.
	ExternalKey string

	// ExternalID, pazaryerinin ilana verdiği kimlik. Boş olabilir.
	ExternalID string

	Barcode     string
	MerchantSKU string

	// Title, PAZARYERİNİN KENDİ başlığı, ham.
	Title string

	// Status, pazaryerinin KENDİ statü adı, HAM. Çevrilmiyor.
	Status string

	// Reason, pazaryerinin KENDİ ret / bekleme metni, ham.
	Reason string

	// Stock ve fiyatlar, PAZARYERİNDE ŞU AN DURAN değerler. nil =
	// pazaryeri o alanı döndürmedi; sıfır ile "bilinmiyor" aynı şey
	// değil.
	Stock     *int64
	ListPrice *domain.Money
	SalePrice *domain.Money

	// ImageURL, pazaryerindeki ilanın İLK görseli.
	//
	// YALNIZ BİRİ: ekran satırda tek küçük resim gösteriyor ve bir
	// ilanın on görseli olabiliyor. Boş olabilir — pazaryeri o uçta
	// görsel döndürmemiş olabilir.
	ImageURL string

	// Raw, çözülmemiş sayfa gövdesi (ADR-0054 §5).
	// ExtraStatuses, ilanın AYNI ANDA taşıdığı öteki ham statüler.
	//
	// Trendyol bir ilanı hem `archived` hem `blacklisted`
	// işaretleyebiliyor ve PANELİ onu iki kovada birden sayıyor.
	// `Status` alanına yalnız baskın ad yazılıyor (izin matrisi tek
	// anahtarla çalışıyor); kova sayılarının panelle tutması için
	// ötekiler de taşınıyor.
	ExtraStatuses []string

	Raw []byte
}

// ChannelListingReader, ürünü KENDİ KODUMUZLA sorar.
//
// MUTABAKAT DÖNGÜSÜNÜN PORT'U (ADR-0054 §2). Takip anahtarı saatler
// yaşıyor, onay süreci günler sürüyor ve dört pazaryerinde de onay
// süresi belgelenmemiş. Ürün onayı anahtardan öğrenilemiyor.
//
// AYNI PORT VAR OLAN İLANI BULMAK İÇİN DE KULLANILIYOR: gönderimden
// önce barkod soruluyor, ilan varsa yeni ilan açılmıyor.
type ChannelListingReader interface {
	Channel() string

	// ReadByCode, barkod ya da satıcı kodundan ilanı sorar.
	//
	// İLAN YOKSA nil döner ve bu hata DEĞİLDİR: ürün henüz açılmamış
	// olabilir.
	ReadByCode(ctx context.Context, creds map[string]string,
		barcode, merchantSKU string) (*ListingState, error)
}

// ChannelListingView, bir ilanın ekranda görünen hâli (change 20 · 7.1).
type ChannelListingView struct {
	Channel   string `json:"channel"`
	VariantID string `json:"variant_id"`

	// VariantLabel, varyantın kullanıcının yazdığı etiketi. Hiçbir
	// pazaryerine gitmiyor (ADR-0049).
	VariantLabel string `json:"variant_label,omitempty"`

	// ListingTitle, PAZARYERİNİN KENDİ başlığı — bizim gönderdiğimiz
	// değil.
	//
	// AYRI ALAN, çünkü ikisi ayrışabiliyor: satıcı pazaryeri
	// panelinden başlığı değiştirmiş olabilir, ya da pazaryeri
	// kendi kurallarına göre kırpmış olabilir. Kullanıcı ekranda
	// karşılaştırma yapabilsin diye orada ne varsa o yazılıyor.
	//
	// BOŞ OLABİLİR: ilan henüz okunmamışsa ya da pazaryeri başlığı
	// döndürmüyorsa. O zaman ekran bizim başlığımızı gösteriyor.
	ListingTitle string `json:"listing_title,omitempty"`

	Barcode     string `json:"barcode,omitempty"`
	MerchantSKU string `json:"merchant_sku,omitempty"`

	// ExternalID, pazaryerinin ilana verdiği kimlik.
	ExternalID string `json:"external_id,omitempty"`

	// ExternalStatus, pazaryerinin KENDİ statü adı, HAM.
	//
	// ORTAK SÖZLÜĞE ÇEVRİLMİYOR (ADR-0054 §1): kullanıcı pazaryeri
	// panelinde kendi kelimesini görüyor.
	ExternalStatus   string `json:"external_status,omitempty"`
	ExternalStatusAt string `json:"external_status_at,omitempty"`

	// ExternalStatusRaw, PAZARYERİNİN HAM KARŞILIĞI — ekran ipucunda
	// gösteriyor.
	//
	// Pazaryeri statü adı verdiyse o adın kendisi; hiç vermediyse adın
	// TÜREDİĞİ ALANLAR ("IsSalable=false · availableStock=0" gibi).
	// Pazaryerinin ham verisi hiçbir yerde kaybolmuyor
	// (ADR-0054 §1, §5).
	ExternalStatusRaw string `json:"external_status_raw,omitempty"`

	// StatusGroup, üst kova: `aktif` · `onay` · `pasif`.
	//
	// BİZİM SINIFLANDIRMAMIZ, pazaryerinin kelimesi değil. İki eksen
	// karıştırılmıyor: ham statü ExternalStatus alanında duruyor ve
	// izin matrisinin anahtarı o; bu alan yalnız ekranın ürünü hangi
	// sekmede göstereceğini söylüyor.
	//
	// BOŞ OLABİLİR: statü hiç okunmamışsa ya da pazaryeri
	// tanımadığımız bir değer döndürmüşse. Ekran o satırı GİZLEMİYOR,
	// kovasız gösteriyor — tanınmayan statü yüzünden ilanın kaybolması
	// kullanıcıyı ürünün silindiğini sanmaya götürürdü.
	StatusGroup string `json:"status_group,omitempty"`

	// StatusDetail, alt durum: `onay_bekliyor` · `revize_gerekli` ·
	// `tukendi` · `fiyat_gerekli` · `kilitli` · `arsivde` ·
	// `satisa_kapali`.
	//
	// `aktif` kovasında BOŞ: o kovanın alt durumu yok.
	StatusDetail string `json:"status_detail,omitempty"`

	// StatusReason, satışa durdurulma ya da ret sebebi.
	//
	// PAZARYERİNİN KENDİ METNİ, ÇEVRİLMİYOR (ADR-0054 §1, §4). Aynı
	// ilanda birden çok sebep dönebiliyor; hepsi saklanıyor, biri
	// seçilmiyor.
	StatusReason string `json:"status_reason,omitempty"`

	// EditableFields, o durumda pazaryerinin güncellemeyi kabul ettiği
	// alanlar: `title` · `description` · `images` · `category` ·
	// `brand` · `attributes` · `list_price` · `sale_price` · `stock` ·
	// `vat_rate`.
	//
	// KANAL DOSYASINDAKİ ALAN ALAN İZİN TABLOSUNDAN GELİYOR. Ekran
	// kutuları bu listeye bakarak açıyor; kanal adına bakan tek bir
	// koşul taşımıyor (ADR-0054 §3).
	EditableFields []string `json:"editable_fields,omitempty"`

	Stock     *int64  `json:"stock,omitempty"`
	SalePrice *string `json:"sale_price,omitempty"`

	LastError string `json:"last_error,omitempty"`

	// AllowedActions, o ham statüde açık olan işler. İZİN MATRİSİNDEN
	// GELİYOR (ADR-0054 §3); ekranda kanal adına bakan koşul yok.
	AllowedActions []string `json:"allowed_actions"`

	// BlockedActions, kapalı işler ve sebepleri.
	BlockedActions []ListingActionBlockView `json:"blocked_actions,omitempty"`
}

// ChannelNoticeView, bir alanın kanal kuralı yüzünden değiştiğini
// söyleyen not.
//
// SESSİZ KIRPMA YOK: kullanıcı gönderdiğini sandığı şeyden başkasının
// gittiğini kanal panelinde değil burada görüyor.
type ChannelNoticeView struct {
	Field    string `json:"field"`
	Original string `json:"original"`
	Applied  string `json:"applied"`
	Reason   string `json:"reason,omitempty"`
}

// ChannelPreviewResponse, ortak değerlerin pazaryeri kuralından geçmiş
// hâli. Hiçbir kayda bakmıyor; ekran varyant doldurulur doldurulmaz
// satırları bununla dolduruyor.
type ChannelPreviewResponse struct {
	Values []ChannelValueView `json:"values"`
}

// ChannelProductPublisher, ürünü pazaryerine GÖNDERİR.
//
// KANALIN GÖVDEYİ KURMASI BURADA (ADR-0053 §4): uygulama katmanı hiçbir
// pazaryerinin alan adını bilmiyor; ürünü, varyantları ve çözülmüş
// değerleri veriyor, karşılığında takip anahtarını alıyor.
type ChannelProductPublisher interface {
	Channel() string

	// MaxItemsPerRequest, tek istekte gönderilebilecek azami varyant
	// sayısı. Kanala göre değişiyor (1000, 500 ya da belgelenmemiş).
	// Sıfır dönerse sınır bilinmiyor demek.
	MaxItemsPerRequest() int

	// Publish, ürünü ve varyantlarını gönderir.
	//
	// VARYANTLAR BİRLİKTE GİDİYOR (ADR-0053 §2): ayrı gönderilirse
	// pazaryerinde ilan kartları bölünüyor.
	Publish(ctx context.Context, creds map[string]string,
		req ChannelPublishRequest) (*DispatchHandle, error)
}

// ChannelPublicationCounts, bir ürünün ilan sayıları.
//
// LİSTE EKRANININ İLAN KOLONU BUNDAN ÇİZİLİYOR: satırda "kaç ilan var"
// ve "hangi durumda kaç tane" yazıyor. İlanların kendisi çekilseydi yüz
// ürünlük sayfa binlerce satır taşırdı; sayfa açıldığında yalnız sayılar
// isteniyor, satırın ayrıntısı ürün sayfasında.
type ChannelPublicationCounts struct {
	Total int

	// ByStatus, PAZARYERİNİN HAM STATÜSÜ başına sayı. Statü ortak bir
	// sözlüğe çevrilmiyor (ADR-0054 §1): kullanıcı pazaryeri panelinde
	// kendi kelimesini görüyor.
	//
	// Statüsü hiç okunmamış satırlar BOŞ ANAHTARDA toplanıyor; "durumu
	// bilinmiyor" ile "onaylı" aynı şey değil.
	ByStatus map[string]int
}

// ChannelPublicationRepository, varyantların kanal değerlerini saklar.
//
// SATIR (VARYANT × KANAL) DÜZEYİNDE. Ürün düzeyinde tutulsaydı çok
// varyantlı üründe yalnız bir varyantın değeri saklanır ve diğerleri
// sessizce kaybolurdu.
type ChannelPublicationRepository interface {
	// ForProduct, bir ürünün BÜTÜN varyantlarının BÜTÜN kanal
	// satırlarını TEK sorguda verir.
	//
	// Satır başına sorgu açılsa üç varyant × dört kanallı bir üründe on
	// iki sorgu olurdu.
	ForProduct(ctx context.Context, sellerID, productID string) (
		[]domain.ChannelPublication, error)

	// CountsByProduct, verilen ürünlerin ilan sayılarını TEK sorguda
	// verir.
	//
	// ÜRÜN BAŞINA SORGU AÇILMIYOR: yüz ürünlük bir sayfa yüz sorgu
	// ederdi. Sayım veritabanında yapılıyor, satırlar çekilip Go
	// tarafında sayılmıyor.
	//
	// KAYIT SAHİPLİĞİ (ADR-0036): satıcı kimliği zorunlu; kimlik
	// listesiyle tek başına çalışmıyor.
	//
	// İLANI OLMAYAN ÜRÜN SONUÇTA YOK: haritada anahtarı bulunmuyor.
	// Çağıran taraf onu sıfır sayıyor.
	CountsByProduct(ctx context.Context, sellerID string,
		productIDs []string) (map[string]ChannelPublicationCounts, error)

	// Replace, bir ürünün kanal satırlarını baştan yazar.
	//
	// Silip yazmak, aradaki farkı hesaplama hatasını tamamen kaldırıyor.
	Replace(ctx context.Context, sellerID, productID string,
		rows []domain.ChannelPublication) error

	// ReplaceWithDispatches, kanal satırlarını ve gönderim işlerini
	// AYNI VERİTABANI İŞLEMİNDE yazar (change 20 · 6.1).
	//
	// NEDEN TEK İŞLEM: ilan satırı yazılıp gönderim işi yazılamazsa
	// ürün ekranda "gönderilecek" görünür ama hiç gönderilmez; tersi
	// olursa olmayan bir ilan için gönderim açılır. İkisi de sessiz
	// kalıyor — kullanıcı hatayı ancak günler sonra, ürün pazaryerinde
	// görünmeyince fark ediyor.
	//
	// İŞLER GÖNDERİLMEZ, YALNIZ KUYRUĞA YAZILIR: ağ çağrısı bir
	// veritabanı işleminin içinde durmaz; arka plan işi kuyruktan
	// alıyor.
	ReplaceWithDispatches(ctx context.Context, sellerID,
		productID string, rows []domain.ChannelPublication,
		jobs []domain.ProductDispatch) error

	// ByTarget, bir satıcının bir kanaldaki ilanını verir.
	//
	// HEDEF SATICI ANAHTARIN PARÇASI (ADR-0048): yalnız varyant ve
	// kanalla sorulsaydı başka bir satıcının ilanı dönerdi.
	ByTarget(ctx context.Context, sellerID string,
		key domain.PublicationKey) (*domain.ChannelPublication, error)

	// SaveState, bir ilanın pazaryerinden okunan durumunu yazar.
	//
	// YALNIZ DURUM ALANLARI: fiyat ve stok burada değişmiyor. İkisini
	// aynı yazmaya koymak, mutabakat döngüsünün kullanıcının elle
	// yazdığı değeri ezmesi demek olurdu.
	SaveState(ctx context.Context, sellerID string,
		pub domain.ChannelPublication) error

	// ForTarget, BİR MAĞAZANIN bütün ilan satırlarını verir
	// (change 20 · "Satıcı / Pazaryeri Ürünleri" ekranı).
	//
	// SAYFALAMA YOK VE BU BİLEREK BÖYLE: ekran kova sayılarını
	// gösteriyor ve kovalar Classify ile Go tarafında türüyor — ham
	// statüden değil, stok ve fiyat sayılarından. SQL onları GROUP BY
	// ile sayamıyor; sayfalanmış bir okuma yalnız o sayfanın kovasını
	// bilirdi, oysa ekranın istediği MAĞAZANIN TAMAMININ sayıları.
	//
	// SINIR MAĞAZA: kanal ve hedef satıcı boş geçilebilir, o zaman
	// satıcının bütün mağazaları geliyor.
	//
	// ARAMA SQL'DE: başlık, satıcı kodu ve barkodda. Go tarafında
	// süzülseydi arama sonucu az olan bir mağazada bile bütün satırlar
	// ağdan geçerdi.
	ForTarget(ctx context.Context, sellerID, channel, targetPartnerID,
		search string) ([]domain.ChannelPublication, error)

	// PublishedCodes, bir hedefte ZATEN BAĞLI ilanların kodlarını verir
	// (change 20 · 11.2).
	//
	// ÇEKME İŞİ BUNU SORUYOR: mağazadan okunan ilanın bizde karşılığı
	// zaten varsa gelen kutusuna yazılmıyor — o satırı mutabakat
	// döngüsü tazeliyor ve iki yer aynı ilanı göstermiyor.
	//
	// KÜME DÖNÜYOR, SATIR DEĞİL: sorulan tek şey "bu kod var mı".
	// Barkod ve satıcı kodu AYNI KÜMEDE: ilan ikisinden biriyle
	// eşleşiyorsa zaten bizim.
	PublishedCodes(ctx context.Context, sellerID, channel,
		targetPartnerID string) (map[string]struct{}, error)

	// DueForReconcile, durumu en eskiden okunmuş ilanları verir
	// (change 20 · 6.6).
	//
	// SATICI SÜZGECİ YOK ve bu bilerek böyle: mutabakat arka plan işi,
	// bir kullanıcının isteğiyle çalışmıyor. Sahiplik kontrolü satırın
	// kendi satıcı kimliğiyle, pazaryerine gidilirken yapılıyor.
	//
	// SIRALAMA EN ESKİDEN: hiç okunmamış satırlar başta. Rastgele
	// sırayla gezilseydi bazı ilanlar hiç sıra alamazdı.
	DueForReconcile(ctx context.Context, limit int) (
		[]domain.ChannelPublication, error)

	// LinkFromUnlinked, GELEN KUTUSUNDAKİ bir ilanı varyanta bağlar:
	// yayın satırını açar ve gelen kutusu kaydını siler
	// (change 20 · 6.10, 11.1).
	//
	// TEK VERİTABANI İŞLEMİNDE: yayın yazılıp gelen kutusu kaydı
	// silinemezse aynı ilan hem bağlı hem bağlanmamış görünür ve
	// kullanıcı onu ikinci kez bağlamaya çalışır. Tersi olursa ilan
	// listeden kaybolur ama hiçbir ürüne bağlanmamıştır — kullanıcı
	// bağladığını sanıp bir daha bakmaz.
	//
	// SATIR YOKSA ya da başka bir satıcınınsa ErrItemNotFound: kaydın
	// var olup olmadığı sızdırılmıyor (ADR-0036).
	//
	// AYNI HEDEFTE O VARYANTIN İLANI ZATEN VARSA ÜZERİNE YAZILIYOR:
	// anahtar (varyant, kanal, hedef satıcı) ile tekil ve pazaryerinde
	// gerçekten duran ilan hangisiyse o doğru olanı. İkinci bir satır
	// açmak tekillik kısıtına takılıp bağlamayı hiç yaptırmazdı.
	LinkFromUnlinked(ctx context.Context, sellerID, unlinkedID,
		publicationID, productID, variantID string) error
}

// ChannelPublishAttribute, bir öznitelik değeri.
type ChannelPublishAttribute struct {
	ExternalID      string
	ValueExternalID string
	ValueText       string
}

// ChannelPublishRequest, bir gönderim işinin yükü.
//
// KAYNAKTAN BAĞIMSIZ (ADR-0053 §9): bu yapıyı tekil ürün formu da,
// ileride bir tedarikçi akışı da aynı şekilde dolduruyor. Kaynak kanalı,
// kanal kaynağı tanımıyor.
type ChannelPublishRequest struct {
	// GroupCode, varyantları pazaryerinde TEK İLAN KARTINDA toplayan
	// model kodu. Dört pazaryeri de bunu istiyor; adı değişiyor.
	GroupCode string

	Title       string
	Description string

	// BrandName ve BrandID birlikte duruyor: bir kanal markayı ADIYLA
	// istiyor, öteki pazaryerindeki KİMLİĞİYLE. Hangisinin
	// gönderileceğine kanal karar veriyor; uygulama katmanı ikisini de
	// çözüp veriyor.
	BrandName string
	BrandID   string

	CategoryID string

	ImageURLs []string

	// Template, o kanalın AKTARIM ŞABLONU değerleri.
	//
	// ANAHTARLAR KANALIN KENDİ ANAHTARLARI (ChannelTemplateField.Key).
	// Uygulama katmanı hiçbirini tanımıyor; şablonu olduğu gibi
	// taşıyor, kanal kendi istediğini buradan okuyor. Kargo şablonu
	// adı, hazırlık günü, para birimi gibi alanlar burada duruyor.
	Template map[string]string

	// Variants, gönderilecek varyantlar ve kanala özel değerleri.
	Variants []ChannelPublishVariant
}

// ChannelPublishVariant, gönderilecek tek bir varyant.
type ChannelPublishVariant struct {
	VariantID   string
	Barcode     string
	MerchantSKU string

	ListPrice string
	SalePrice string
	VATRate   string
	Stock     string

	// Attributes, o kanalın kategorisi için doldurulmuş öznitelikler.
	Attributes []ChannelPublishAttribute
}

// ChannelRuleListResponse, bütün pazaryerlerinin alan kuralları.
type ChannelRuleListResponse struct {
	Rules []ChannelFieldRuleView `json:"rules"`
}

// ChannelSetupResponse, ürünün kanal kurulumu.
type ChannelSetupResponse struct {
	ProductID string              `json:"product_id"`
	Targets   []ChannelTargetView `json:"targets"`
	Values    []ChannelValueView  `json:"values"`

	// FieldRules, kanal × alan başına kuralın anlatımı. Ekran her alanın
	// yanındaki ⓘ'ye bunu yazıyor.
	FieldRules []ChannelFieldRuleView `json:"field_rules,omitempty"`

	Attributes []ChannelAttributeValueView `json:"attributes,omitempty"`

	// Brands, markanın her kanaldaki çözümlemesi.
	//
	// ÇÖZÜLEMEYEN MARKA SESSİZCE GEÇİLMİYOR: bir kanalda marka
	// gönderilmeden ürün hiç açılmıyor ve kullanıcı sebebini ancak kanal
	// panelinde arardı. Kayıt engellenmiyor, uyarı gösteriliyor.
	Brands []BrandResolution `json:"brands,omitempty"`

	// DispatchBlocked, gönderim işi AÇILMAYAN hedefler ve sebepleri
	// (change 20 · 6.2).
	//
	// KAYIT ANINDA SÖYLENİYOR: sessizce atlansaydı kullanıcı ürünün
	// neden pazaryerinde görünmediğini günler sonra arardı.
	DispatchBlocked []DispatchBlockedView `json:"dispatch_blocked,omitempty"`
}

// ChannelTargetRepository, ürünün hangi kanala hangi satıcıyla
// gideceğini saklar.
type ChannelTargetRepository interface {
	ForProduct(ctx context.Context, sellerID, productID string) (
		[]domain.ChannelTarget, error)

	Replace(ctx context.Context, sellerID, productID string,
		targets []domain.ChannelTarget) error
}

// ChannelTargetView, ürünün bir kanal–satıcı seçimi.
type ChannelTargetView struct {
	Channel         string `json:"channel"`
	TargetPartnerID string `json:"target_partner_id"`

	// TemplateID, o satıcının o kanaldaki aktarım şablonu.
	TemplateID string `json:"template_id,omitempty"`

	ChannelCategoryExternalID string `json:"channel_category_external_id,omitempty"`

	// Ready, bu hedefin gönderime hazır olup olmadığı. Şablonu ya da
	// kategorisi eksikse false ve ekran sebebini yazıyor.
	Ready bool `json:"ready"`
}

// ChannelTemplateField, aktarım şablonu formundaki bir alan.
//
// ALANLAR KANALDAN GELİYOR: masaüstünde kanal başına ayrı form kodu
// yazılmıyor. Beşinci kanal eklendiğinde ekran değişmiyor.
type ChannelTemplateField struct {
	Key      string
	Label    string
	Kind     string
	Required bool

	// Options doluysa alan listeden seçiliyor.
	Options []ChannelTemplateOption

	// Hint, alanın altında görünen açıklama.
	Hint string
}

// ChannelTemplateOption, şablon alanının seçeneği.
type ChannelTemplateOption struct {
	Value string
	Label string
}

// ChannelValueView, bir varyantın bir kanaldaki değerleri.
type ChannelValueView struct {
	VariantPosition int    `json:"variant_position"`
	Channel         string `json:"channel"`

	Barcode     string `json:"barcode,omitempty"`
	MerchantSKU string `json:"merchant_sku,omitempty"`
	ListPrice   string `json:"list_price,omitempty"`
	SalePrice   string `json:"sale_price,omitempty"`
	VATRate     string `json:"vat_rate,omitempty"`
	Stock       string `json:"stock,omitempty"`

	Overridden ChannelFieldFlagsView `json:"overridden"`

	Notices []ChannelNoticeView `json:"notices,omitempty"`
}

// DispatchBlockedView, gönderim işi açılmayan bir hedef.
type DispatchBlockedView struct {
	Channel         string `json:"channel"`
	TargetPartnerID string `json:"target_partner_id"`

	// Reason, BİZİM yazdığımız sebep. Pazaryerinin hata metni değil:
	// bu aşamada pazaryerine hiç gidilmedi.
	Reason string `json:"reason"`
}

// DispatchHandle, gönderim isteğinin karşılığı.
type DispatchHandle struct {
	// TrackingKey, pazaryerinin verdiği takip anahtarı.
	//
	// BOŞ OLABİLİYOR: bir pazaryeri tek ürün gönderiminde anahtar
	// vermiyor ve sonucu doğrudan cevapta dönüyor. O durumda Result
	// doluyor ve anahtarla sorgulamaya gerek kalmıyor.
	TrackingKey string

	// Result, anahtarsız cevapta doğrudan gelen sonuç. Anahtar varsa
	// boş.
	Result *DispatchResult
}

// DispatchItemResult, gönderilen BİR VARYANTIN pazaryerindeki sonucu.
//
// KALEM BAŞINA, iş başına değil. Pazaryeri "iş tamamlandı" derken
// kalemlerin hepsi reddedilmiş olabiliyor (ADR-0054 §1).
type DispatchItemResult struct {
	// Barcode, kalemi eşleştiren anahtar. Pazaryerleri sonucu bizim
	// gönderdiğimiz barkod ya da satıcı kodu üzerinden söylüyor.
	Barcode string

	// MerchantSKU, barkodun eşleşmediği kanallar için ikinci anahtar.
	MerchantSKU string

	Accepted bool

	// ExternalID, kabul edilen kalemin pazaryerindeki kimliği. Her
	// pazaryeri bunu gönderim sonucunda vermiyor; boş olabilir.
	ExternalID string

	// Reasons, pazaryerinin KENDİ hata metinleri.
	//
	// DİZİ, çünkü aynı kalem için birden çok metin dönebiliyor. Hiçbiri
	// seçilmiyor, hepsi saklanıyor. Hata KODU veren pazaryeri yok;
	// metin tek kaynak (ADR-0054 §4).
	Reasons []string
}

// DispatchResult, bir gönderim işinin sonucu.
type DispatchResult struct {
	// Finished, pazaryerinin işi bitirip bitirmediği.
	//
	// BAŞARI DEMEK DEĞİL: kalemlerin hepsi reddedilmiş olabilir.
	Finished bool

	Items []DispatchItemResult

	// Raw, cevabın çözülmemiş hâli.
	//
	// DOĞRULANAMAYAN ALANLAR TİPE BAĞLANMIYOR (ADR-0054 §5): dört
	// pazaryerinde de şeması belgelenmemiş alanlar var. İlk canlı
	// gönderimlerde buradan okunup şema sabitlenecek.
	Raw []byte
}

// DispatchStatusView, bir hedefin gönderim durumu (change 20 · 7.4).
type DispatchStatusView struct {
	Channel         string `json:"channel"`
	TargetPartnerID string `json:"target_partner_id"`
	TargetName      string `json:"target_name,omitempty"`

	// Status, BİZİM ürettiğimiz küçük durum. Pazaryerinin kendi statüsü
	// ilan satırında ham duruyor (ADR-0054 §1).
	Status string `json:"status"`

	AttemptCount int `json:"attempt_count"`

	// LastError, pazaryerinin KENDİ hata metni, ham (ADR-0054 §4).
	LastError string `json:"last_error,omitempty"`

	UpdatedAt string `json:"updated_at,omitempty"`
}

// Empty, gövdesi olmayan (204) yanıtlar için. Silme ucu bunu dönüyor:
// silinen kaydın geri dönecek bir hâli yok.
type Empty struct{}

// IDGenerator, yeni kayıt kimliği üretir. Handler'lar uuid kütüphanesini
// doğrudan çağırmıyor; application katmanı üçüncü parti görmüyor.
type IDGenerator interface {
	NewID() string
}

// ListingAction, bir ilan üzerinde yapılabilecek iş.
type ListingAction string

// ── Süzgeç grupları ───────────────────────────────────────────────────

// Süzgeç grubunun anahtarları — İSTEK PARAMETRESİNİN ADI.
//
// ORTAK SÖZLÜK, KANAL ADI DEĞİL: her kanal bu anahtarlardan
// HANGİLERİNİ kullanacağına ve içlerine hangi öğeleri koyacağına kendi
// karar veriyor. Ekran anahtarı yanıttan okuyup aynısını geri
// gönderiyor; pazaryeri adına bakan bir koşul taşımıyor
// (ADR-0054 §3).
//
// NEDEN SERBEST METİN DEĞİL: anahtar aynı zamanda sorgu parametresinin
// adı ve istek tipindeki alana bağlanıyor. Serbest bırakılsaydı
// sunucunun ürettiği her yeni anahtar için istek tipine elle alan
// eklemek gerekirdi ve eklenmeyen anahtar SESSİZCE süzmezdi.
const (
	// ListingFilterKeyStatus, pazaryeri PANELİNDEKİ kovalar.
	ListingFilterKeyStatus = "durum"

	// ListingFilterKeyAPIStatus, YALNIZ API'DEN dönen eksen.
	//
	// Hepsiburada'da onay süreci panelde hiç gösterilmiyor; kullanıcı
	// onu yalnız bizim ekranımızda görüyor. Ayrı grup olmasının
	// sebebi bu — panel kovalarıyla aynı kutuya konsaydı kullanıcı
	// panelde karşılığını arar ve bulamazdı.
	ListingFilterKeyAPIStatus = "api_statu"
)

// Rozet renkleri — EKRAN RENGE KENDİ KARAR VERMİYOR.
//
// Renk pazaryerine göre değişiyor: Hepsiburada'da "Tükendi" bir uyarı
// (stok yazılınca satışa dönüyor), "Reddedilen Eşleşme" ise engel.
// Ekranda hangi kovanın hangi renk olduğunu bilen bir tablo olsaydı, o
// tablo pazaryeri adına bakan bir koşul olurdu (ADR-0054 §3).
const (
	ListingToneActive  = "aktif"
	ListingToneWarning = "uyari"
	ListingToneBlocked = "engel"
	ListingToneNeutral = "notr"
)

// ListingFilterGroup, bir kanalın süzgeç grubunun TANIMI.
//
// SAYISIZ: tanım durağan, sayı o anki veriye ait. Sayılar
// ListingFilterGroupView içinde dönüyor.
type ListingFilterGroup struct {
	// Key, istek parametresinin adı. Yukarıdaki sabitlerden biri.
	Key string

	// Label, grup başlığı. BOŞ OLABİLİR: ana kova grubunun başlığı
	// yok, ekranda doğrudan öğeler duruyor.
	Label string

	// Hint, başlığın yanındaki ⓘ metni. Boşsa ⓘ çıkmıyor.
	//
	// NEDEN GEREKİYOR: Hepsiburada'nın onay süreci panelde hiç
	// görünmüyor ve kullanıcı "bu kovayı panelde neden bulamıyorum"
	// diye soruyor. Cevabı ekranda, o soruyu sorduğu yerde duruyor.
	Hint string

	Items []ListingFilterItem
}

// ListingFilterItem, bir süzgeç öğesinin TANIMI.
type ListingFilterItem struct {
	// Code, süzme değeri. Pazaryerinin ham değeri de olabilir, bizim
	// kodumuz da; ekran ayırt etmiyor.
	Code string

	// Label, kullanıcının göreceği ad — PAZARYERİNİN PANELİNDEKİ
	// KELİME.
	//
	// Hepsiburada'nın `productStatus` kodları için Türkçe panel adı
	// yazılıyor (`MISSING_INFO` → "Ürün bilgileri eksik") ve ham kod
	// `Code` alanında KAYBOLMUYOR. ADR-0054 §1'in koruduğu şey
	// kullanıcının panelde bulabilmesi; burada onu sağlayan şey panel
	// adının kendisi.
	Label string

	// Tone, rozetin rengi. Yukarıdaki sabitlerden biri.
	Tone string

	// Children, alt kovalar. Trendyol'un "Onay Sürecindeki Ürünler →
	// Onay Bekleyenler / Revize Yapılması Gerekenler" kırılımı böyle
	// geliyor.
	//
	// ÜST KOVANIN SAYISI ÇOCUKLARININ TOPLAMI: satır en alt koda
	// düşüyor, toplama yukarı taşınıyor. İki yerde sayılsaydı toplam
	// gerçek ilan sayısından büyük çıkardı.
	//
	// ÜST KOVAYLA SÜZMEK BÜTÜN ALTINI SÜZÜYOR: kullanıcı "Onay
	// Sürecindekiler" seçtiğinde iki çocuğu da görüyor.
	Children []ListingFilterItem

	// HasReasons, bu kovada SEBEP SÜZGECİ anlamlı mı.
	//
	// NEDEN KOVADA YAZILI: sebep listesi yalnız birkaç kovada işe
	// yarıyor — Trendyol'da "Kilitliler" ve "Satışa Kapananlar".
	// Ötekilerde ya hiç sebep yok ya da bizim yazdığımız tek bir
	// yedek cümle var ve tek seçenekli bir süzgeç kullanıcıya hiçbir
	// şey söylemiyor.
	//
	// EKRANDA KOŞUL YAZILMIYOR (ADR-0054 §3): ekran "kilitli kovası
	// seçiliyse göster" diye bir kural tutmuyor, sunucunun bu
	// bayrağına bakıyor. Pazaryeri başına kovalar başka ve ekranın
	// onları adıyla tanıması yasak.
	//
	// İŞARETLİ KOVASI OLMAYAN PAZARYERİNDE SÜZGEÇ HİÇ ÇIKMIYOR:
	// ekran düğmeyi işaretli kovanın şeridine takıyor ve takılacak
	// yer yoksa göstermiyor. Yeni bir pazaryeri eklenirken sebep
	// metni taşıyan kovası burada işaretlenmeli.
	HasReasons bool
}

// ListingFilterGroupView, sayılarıyla birlikte bir süzgeç grubu.
type ListingFilterGroupView struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Hint  string `json:"hint,omitempty"`

	Items []ListingFilterItemView `json:"items"`
}

// ListingFilterItemView, sayısıyla birlikte bir süzgeç öğesi.
type ListingFilterItemView struct {
	Code  string `json:"code"`
	Label string `json:"label"`

	// Count, o kovadaki ilan sayısı. SIFIR DA DÖNÜYOR: kova yanıttan
	// düşseydi ekran onu hiç çizmez, kullanıcı o kovanın var olduğunu
	// bilemezdi.
	Count int `json:"count"`

	Tone string `json:"tone"`

	Children []ListingFilterItemView `json:"children,omitempty"`

	// HasReasons, bu kova seçiliyken SEBEP SÜZGECİ gösterilsin mi.
	// Gerekçe ListingFilterItem.HasReasons'ta.
	HasReasons bool `json:"has_reasons,omitempty"`
}

// ListingReason, bir ilanın satışa kapanma / kilitlenme sebebi.
//
// KOD VE METİN AYRI DURUYOR ve bu ayrım zorunlu: süzgeç kodla
// çalışmak zorunda (metin noktalama farkıyla değişebiliyor) ama
// kullanıcı metni okuyor. Tek alanda toplansaydı ya süzgeç kırılgan
// olurdu ya kod ekranda görünürdü.
type ListingReason struct {
	// Code, pazaryerinin KODLU sebebi. Dört pazaryerinde yalnız
	// Hepsiburada kod veriyor; ötekilerde BOŞ.
	Code string

	// Label, kullanıcının göreceği metin.
	//
	// SERBEST METİNSE OLDUĞU GİBİ (ADR-0054 §1); kodluysa kodun
	// Türkçe karşılığı. İkinci durumda kod `Code` alanında duruyor ve
	// kaybolmuyor.
	Label string
}

// ListingReasonCount, bir sebebin o kovadaki ilan sayısı.
type ListingReasonCount struct {
	Code  string `json:"code"`
	Label string `json:"label"`
	Count int    `json:"count"`
}

// ListingActionBlockView, kapalı bir işin sebebi.
type ListingActionBlockView struct {
	Action string `json:"action"`
	Reason string `json:"reason"`
}

// ListingState, bir ilanın pazaryerindeki durumu.
type ListingState struct {
	// ExternalID, pazaryerindeki ilan kimliği.
	ExternalID string

	// Status, pazaryerinin KENDİ statü adı, HAM.
	//
	// ORTAK SÖZLÜĞE ÇEVRİLMİYOR (ADR-0054 §1): kullanıcı pazaryeri
	// panelinde kendi kelimesini görüyor.
	Status string

	// Title, PAZARYERİNDEKİ ilanın başlığı, ham.
	//
	// DÖRT KANALDA DÖRT AYRI ALAN ADI: Trendyol `title`, n11 `title`,
	// Hepsiburada `productName`, Pazarama `name`. Adaptör kendi adını
	// biliyor, uygulama katmanı bilmiyor (ADR-0053 §4).
	//
	// BOŞ OLABİLİR: pazaryeri o uçta başlığı döndürmemiş olabilir. Boş
	// gelen başlık bizdeki değeri SİLMİYOR; kural
	// `domain.ChannelPublication.MarkExternalState` içinde.
	Title string

	// Reasons, ret ya da bekleme sebebi, pazaryerinin kendi metniyle.
	Reasons []string

	// ExtraStatuses, BASKIN ad DIŞINDA aynı anda açık olan ham statüler
	// (archived + blacklisted gibi). Bağlı ilanın kova sayıları
	// pazaryerinin paneliyle ancak böyle tutuyor; tek statü alanı
	// döndüren pazaryerlerinde boş kalıyor.
	ExtraStatuses []string

	Raw []byte
}

// MarketplaceCredentials, bir pazaryerine bağlı herhangi bir hesabın kimlik
// bilgilerini veren outbound port (ADR-0047 §2).
//
// HESAP MODÜLÜNE DOĞRUDAN BAĞLANILMIYOR: Katalog, bağlantıların nerede
// durduğunu bilmiyor. Port'un karşılayıcısı infrastructure/gateway
// altında ve ADR-0012'deki gateway kalıbını izliyor.
type MarketplaceCredentials interface {
	// For, pazaryerine bağlı doğrulanmış bir hesabın kimliğini verir.
	//
	// HİÇ BAĞLANTI YOKSA HATA DÖNÜYOR, boş harita değil: "bağlantı yok"
	// ile "kimlik boş geldi" ekranda ayrı görünmek zorunda
	// (ADR-0047 §3).
	For(ctx context.Context, marketplace string) (map[string]string, error)
}

// MarketplaceConnections, kurulumdaki DOĞRULANMIŞ pazaryeri
// bağlantılarını listeler (change 20 · 11.2).
//
// ÇEKME İŞİNİN KAPSAMI BURADAN ÇIKIYOR: hangi mağazalardan ilan
// okunacağı, hangi hesapların bağlı olduğundan belli. Kanal
// kurulumundan türetilseydi, hiç ürün göndermemiş bir mağazadan ilan
// hiç çekilmezdi — oysa bu işin bütün sebebi tam olarak o mağaza:
// pazaryerinde ilan var, bizde hiçbir şey yok.
type MarketplaceConnections interface {
	// List, doğrulanmış bağlantıları verir.
	//
	// DOĞRULANMAMIŞ BAĞLANTI YOK: anahtarı yanlış bir hesaptan ilan
	// çekmek her turda yetki hatası üretirdi.
	List(ctx context.Context) ([]MarketplaceConnection, error)

	// OwnerPartnerID, kurulumun sahibi FİRMANIN iş ortağı kimliğini
	// verir.
	//
	// NEDEN GEREKİYOR: gelen kutusuna yazılan ilanın "kimin ürünü"
	// sorusunun cevabı yok — bizde karşılığı olmadığı için.
	// `seller_id` kolonu o yüzden firmanın kimliğiyle dolduruluyor:
	// kurulum tek bir firmaya ait ve ekrandaki satıcı listesinde firma
	// ilk sırada duruyor, yani ekran varsayılan olarak o listeyi
	// gösteriyor.
	OwnerPartnerID(ctx context.Context) (string, error)
}

// MarketplaceConnection, bir mağaza: iş ortağı × pazaryeri.
type MarketplaceConnection struct {
	PartnerID string
	Channel   string
}

// Page, sayfalanmış bir listenin sayaçları.
//
// Toplam kayıt sayısı yanıtta ZORUNLU: masaüstü sayfa sayısını ve "kaç
// kayıttan kaçı" bilgisini bundan hesaplıyor.
type Page struct {
	Total  int `json:"total"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

// PartnerMarketplaceCredentials, BİR SATICININ bir pazaryerindeki
// kimlik bilgisini verir (change 20).
//
// MarketplaceCredentials'DAN AYRI PORT ve bu ayrım zorunlu:
//
//   - Kategori ağacı HERKESTE AYNI. Onu çekmek için hangi hesabın
//     anahtarıyla gidildiği fark etmiyor; MarketplaceCredentials
//     "bağlı olan herhangi bir hesap" veriyor.
//   - İLAN SATICIYA AİT (ADR-0048). Ürün yanlış hesabın anahtarıyla
//     gönderilirse BAŞKA BİR MAĞAZADA açılıyor ve bu sessiz bir hata:
//     istek başarılı dönüyor, ilan da doğuyor — yalnız yanlış yerde.
//
// Bu yüzden gönderim, sonuç sorgusu ve mutabakat bu port'u kullanıyor,
// ötekini değil.
type PartnerMarketplaceCredentials interface {
	// ForPartner, satıcının o pazaryerindeki DOĞRULANMIŞ bağlantısının
	// kimliğini verir.
	//
	// BAĞLANTI YOKSA ya da doğrulanmamışsa HATA DÖNÜYOR: boş harita
	// ile gönderim denemek, pazaryerinden yetki hatası almak ve o
	// hatayı kullanıcıya "ürün reddedildi" diye göstermek olurdu.
	ForPartner(ctx context.Context, partnerID, marketplace string) (
		map[string]string, error)
}

// ProductDispatchRepository, gönderim işlerini saklar.
//
// KUYRUK VERİTABANINDA (change 20 · 6.1): ayrı bir kuyruk altyapısı
// kurulmadı. Tek binary ve tek kurulum için fazladan bir servis, bakımı
// olan ama karşılığı olmayan bir parça olurdu.
type ProductDispatchRepository interface {
	// ForProduct, bir ürünün gönderim işlerini verir.
	ForProduct(ctx context.Context, sellerID, productID string) (
		[]domain.ProductDispatch, error)

	// Claim, sırası gelmiş işleri KİLİTLEYEREK alır.
	//
	// KİLİT GEREKİYOR: iki arka plan işi aynı anda koşarsa aynı ürünü
	// iki kez göndermeleri gerekir. Pazaryerinde ikinci gönderim ya
	// ikinci ilan açıyor ya da hata dönüyor; ikisi de istenmiyor.
	Claim(ctx context.Context, status domain.DispatchStatus,
		now time.Time, limit int) ([]domain.ProductDispatch, error)

	// Save, bir işin durumunu yazar.
	Save(ctx context.Context, job domain.ProductDispatch) error
}

// ProductListingsResponse, bir ürünün ilanları.
type ProductListingsResponse struct {
	ProductID string               `json:"product_id"`
	Sellers   []SellerListingsView `json:"sellers"`

	// Variants, ürünün varyantları ve BİZDEKİ değerleri.
	//
	// EKRAN BUNA MUHTAÇ: çok varyantlı üründe stok ve fiyat kutusu
	// varyant seviyesine iniyor, çünkü ürünün tek bir stoğu yok.
	// İlan satırları pazaryerindeki değeri taşıyor; bizdeki değer
	// burada.
	//
	// İLANI OLMAYAN VARYANT DA LİSTEDE: ekran "bu varyant hiçbir
	// yere gitmemiş" diyebilsin. İlan satırlarından türetilseydi o
	// varyant hiç görünmezdi.
	Variants []ListedVariantView `json:"variants,omitempty"`

	// Dispatches, hedef başına gönderim durumu.
	Dispatches []DispatchStatusView `json:"dispatches,omitempty"`
}

// ListedVariantView, varyantın ekrandaki hâli.
type ListedVariantView struct {
	ID string `json:"id"`

	// Position, varyantın sırası (1'den başlıyor). Etiket boşsa ekran
	// "Varyant N" yazmak için bunu kullanıyor.
	Position int `json:"position"`

	// Label, kullanıcının yazdığı etiket ("Siyah / M"). Hiçbir
	// pazaryerine gitmiyor (ADR-0049).
	Label string `json:"label,omitempty"`

	Barcode     string `json:"barcode,omitempty"`
	MerchantSKU string `json:"merchant_sku,omitempty"`

	// Stock, varyantın BİZDEKİ stoğu (ADR-0050: elle giriliyor).
	//
	// METİN DEĞİL SAYI: ekran kutuya yazıyor ve adet tam sayı.
	// Boşsa `null` — "stok girilmemiş" ile "stok sıfır" aynı şey
	// değil.
	Stock *int64 `json:"stock,omitempty"`

	// SalePrice, varyantın bizdeki satış fiyatı. Metin, çünkü JSON'da
	// ondalık sayı yuvarlanıyor ve kuruş kayboluyor.
	SalePrice string `json:"sale_price,omitempty"`
}

// SellerDirectory, satıcı hesaplarının listesini İş ortakları modülünden
// alır.
//
// Katalog'un KENDİ satıcı ucu var çünkü sipariş modülünün ucu iki sebepten
// bu işi göremiyor: o uç `panel.siparisler` izninin arkasında ve yalnız
// doğrulanmış pazaryeri bağlantısı olan satıcıları veriyor. Pazaryerine hiç
// bağlanmamış bir satıcının da kalemi olur.
//
// SATICI KİMLİĞİ PARAMETRESİ YOK: bu sorgunun kendisi "hangi satıcılar var"
// sorusu ve iş ortağı kaydı firma çapında.
type SellerDirectory interface {
	List(ctx context.Context) ([]NamedRecord, error)
}

// SellerListingsView, bir satıcının bir ürün için ilanları.
//
// SATICI BAŞLIĞI ALTINDA GRUPLANIYOR (change 20 · 6.8): aynı ürün iki
// satıcının mağazasında ayrı ilanlarla duruyor ve ikisi karıştırılırsa
// kullanıcı hangi stoğun kime ait olduğunu göremiyor.
type SellerListingsView struct {
	TargetPartnerID string `json:"target_partner_id"`
	TargetName      string `json:"target_name,omitempty"`

	Listings []ChannelListingView `json:"listings"`
}

// TransferTemplateFieldView, şablon formundaki bir alan.
//
// ALANLAR KANALDAN GELİYOR: masaüstünde kanal başına ayrı form kodu
// yazılmıyor. Beşinci kanal eklendiğinde ekran değişmiyor.
type TransferTemplateFieldView struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	Kind     string `json:"kind"`
	Required bool   `json:"required"`
	Hint     string `json:"hint,omitempty"`

	Options []ChannelAttributeOptionView `json:"options,omitempty"`
}

// TransferTemplateListResponse, bir kanalın şablon listesi.
type TransferTemplateListResponse struct {
	Channel   string                 `json:"channel"`
	Templates []TransferTemplateView `json:"templates"`

	// Schema, şablon formunda sorulacak alanlar.
	Schema []TransferTemplateFieldView `json:"schema"`
}

// TransferTemplateRepository, aktarım şablonlarını saklar.
type TransferTemplateRepository interface {
	// ForChannel, bir kanalın şablonlarını verir. partnerID boşsa
	// kanaldaki bütün satıcıların şablonları dönüyor.
	ForChannel(ctx context.Context, sellerID, channel, partnerID string) (
		[]domain.TransferTemplate, error)

	FindByID(ctx context.Context, sellerID, templateID string) (
		*domain.TransferTemplate, error)

	Upsert(ctx context.Context, t *domain.TransferTemplate) error

	Delete(ctx context.Context, sellerID, templateID string) error
}

// TransferTemplateView, bir aktarım şablonu.
type TransferTemplateView struct {
	ID              string `json:"id"`
	Channel         string `json:"channel"`
	TargetPartnerID string `json:"target_partner_id"`
	TargetName      string `json:"target_name,omitempty"`
	Name            string `json:"name"`

	Fields map[string]string `json:"fields"`
}

// UnlinkedListingRepository, pazaryerinden çekilmiş ama bizde
// karşılığı olmayan ilanları saklar (change 20 · 11.1).
//
// AYRI DEPO, AYRI TABLO ve gerekçesi göç dosyasının başında
// (migrations/004): iki kaydın anahtarı ayrı, aynı kolon iki anlama
// gelirdi ve var olan bütün yayın sorguları zayıflardı.
type UnlinkedListingRepository interface {
	// UpsertBatch, çekilen ilanları yazar; var olanı tazeler.
	//
	// TOPLU YAZIYOR: bir mağazada on binlerce ilan olabiliyor ve satır
	// başına işlem açmak o kadar gidiş dönüş demek.
	//
	// TAZELEME ÜZERİNE YAZIYOR: statü, fiyat ve stok pazaryerinde
	// değişiyor ve ekranda duran değer bayatlamamalı. Aday eşleşme de
	// yeniden hesaplanıyor — kullanıcı arada o barkodla bir ürün açmış
	// olabilir.
	UpsertBatch(ctx context.Context, rows []domain.UnlinkedListing) error

	// List, satıcının bağlanmamış ilanlarını SAYFALI verir.
	//
	// KANAL SÜZGECİ BOŞ GEÇİLEBİLİR: boşsa bütün kanallar.
	//
	// TOPLAM SAYI DA DÖNÜYOR: ekran sayfa sayısını ondan hesaplıyor.
	//
	// KAYIT SAHİPLİĞİ (ADR-0036): satıcı kimliği zorunlu.
	List(ctx context.Context, sellerID, channel string,
		limit, offset int) ([]domain.UnlinkedListing, int, error)

	// ForTarget, BİR MAĞAZANIN bütün bağlanmamış ilanlarını verir
	// (change 20 · "Satıcı / Pazaryeri Ürünleri" ekranı).
	//
	// SAYFALAMA YOK: gerekçe ChannelPublicationRepository.ForTarget
	// ile aynı — kovalar Go tarafında türüyor ve ekran mağazanın
	// TAMAMININ sayılarını istiyor.
	ForTarget(ctx context.Context, sellerID, channel, targetPartnerID,
		search string) ([]domain.UnlinkedListing, error)

	// FindByID, tek bir bağlanmamış ilanı verir.
	//
	// BAĞLAMA KOMUTU BUNU OKUYOR: hedef satıcı istekten değil
	// SATIRDAN geliyor — ilan hangi hesabın anahtarıyla okunduysa o
	// mağazada duruyor ve istemci bunu sunucudan iyi bilemez.
	//
	// BULUNAMAZSA nil, hata değil: çağıran kendi diliyle söylüyor.
	FindByID(ctx context.Context, sellerID, id string) (
		*domain.UnlinkedListing, error)

	// CountBySeller, satıcının bağlanmamış ilan sayısını verir.
	//
	// AYRI METOT: ekrandaki rozet yalnız sayıyı istiyor ve bir sayfa
	// dolusu satırı çekip saymanın karşılığı yok.
	CountBySeller(ctx context.Context, sellerID string) (int, error)
}

// ── İlan menşe geçersiz kılma ──────────────────────────────────────────

// ListingOriginOverride, kullanıcının bir ilan için ELLE verdiği menşe
// kararı.
//
// NEDEN VAR: menşe normalde satıcı kodu ve barkoddaki önek/sonek
// kuralından türüyor (ListingOrigin) ama o kural her ilanı doğru
// ayıramıyor — kodunda işaret olmayan bir dropshipping ürünü firma
// sanılıyor. Bu kayıt kuralın yanıldığı ilanlarda kullanıcının ekrandan
// verdiği kararı taşıyor ve kuralı eziyor.
//
// KODLARLA EŞLEŞİYOR: anahtar (satıcı, kanal, barkod, stok kodu). Bağlı ve
// bağlanmamış satır ikisi de bu alanları taşıyor; menşe kuralı da zaten
// yalnız kodlara bakıyor. Mağaza anahtarda yok: menşe ürünün kendi
// özelliği, hangi mağazada listelendiğinden bağımsız.
type ListingOriginOverride struct {
	Channel     string
	Barcode     string
	MerchantSKU string
	// Origin, ListingOriginFirma ya da ListingOriginDropshipping.
	Origin string
}

// ListingOriginOverrideRepository, elle verilmiş menşe kararlarını yazar
// ve okur.
//
// KOMUT YAZIYOR, SORGU OKUYOR: İşlemler menüsündeki "… olarak tanımla"
// Set'i çağırıyor; satıcı/pazaryeri ürünleri ekranı listeyi çizerken
// ForSeller ile bütün kararları tek seferde okuyup her satırın menşesini
// ona göre belirliyor.
type ListingOriginOverrideRepository interface {
	// Set, bir ilanın menşe kararını yazar; varsa üstüne yazar.
	//
	// ÜSTÜNE YAZIYOR: kullanıcı aynı ürünü önce dropshipping, sonra
	// firma işaretleyebiliyor ve son karar geçerli.
	Set(ctx context.Context, sellerID string,
		ov ListingOriginOverride) error

	// ForSeller, satıcının BÜTÜN menşe kararlarını verir.
	//
	// TEK SORGU, SATIR BAŞINA DEĞİL: ekran bir sayfa ilanı çizerken her
	// satır için ayrı sorgu açmak yerine kararların tamamını bir kez
	// okuyup bellekte eşliyor. Tablo satıcı başına küçük.
	ForSeller(ctx context.Context, sellerID string) (
		[]ListingOriginOverride, error)
}

// UnlinkedListingView, bağlanmamış bir ilan.
type UnlinkedListingView struct {
	ID      string `json:"id"`
	Channel string `json:"channel"`

	// TargetPartnerID ve TargetName, ilanın HANGİ MAĞAZADA durduğu.
	//
	// YANITTA ZORUNLU: aynı barkod iki satıcının mağazasında ayrı ayrı
	// durabiliyor (ADR-0048) ve ekran hangisinin hangisi olduğunu
	// ancak bu alandan söyleyebiliyor.
	TargetPartnerID string `json:"target_partner_id"`
	TargetName      string `json:"target_name,omitempty"`

	Barcode     string `json:"barcode,omitempty"`
	MerchantSKU string `json:"merchant_sku,omitempty"`
	ExternalID  string `json:"external_id,omitempty"`

	// ListingTitle, PAZARYERİNİN KENDİ başlığı (ADR-0054 §1).
	ListingTitle string `json:"listing_title,omitempty"`

	// ExternalStatus, pazaryerinin KENDİ statü adı, HAM. Çevrilmiyor.
	ExternalStatus string `json:"external_status,omitempty"`

	// StatusReason, pazaryerinin kendi ret / bekleme metni, ham.
	StatusReason string `json:"status_reason,omitempty"`

	// Stock, Fiyat: PAZARYERİNDE ŞU AN DURAN değerler.
	//
	// METİN OLARAK DÖNÜYOR: JSON'da ondalık sayı yuvarlanıyor ve kuruş
	// kayboluyor. Boş metin "pazaryeri o alanı döndürmedi" demek.
	Stock     string `json:"stock,omitempty"`
	ListPrice string `json:"list_price,omitempty"`
	SalePrice string `json:"sale_price,omitempty"`

	// ADAY EŞLEŞME — KURULMUŞ BAĞ DEĞİL (change 20 · 11.3).
	//
	// Ekran bu ürünü önceden seçili gösteriyor; bağı kullanıcı
	// onaylıyor. Otomatik bağlansaydı yanlış eşleşme yanlış ürünün
	// stoğunu pazaryerine yazardı.
	CandidateProductID string `json:"candidate_product_id,omitempty"`
	CandidateVariantID string `json:"candidate_variant_id,omitempty"`

	// CandidateSource, adayın HANGİ ALANLA bulunduğu: `barcode` ya da
	// `merchant_sku`. "Neden bu ürün öneriliyor" sorusunun cevabı.
	CandidateSource string `json:"candidate_source,omitempty"`

	// SeenAt, ilanın pazaryerinde en son görüldüğü an (RFC3339).
	SeenAt string `json:"seen_at,omitempty"`
}

// UnlinkedListingsResponse, bağlanmamış ilanlar listesi.
type UnlinkedListingsResponse struct {
	Listings []UnlinkedListingView `json:"listings"`
	Page     Page                  `json:"page"`
}

// NamedRecord, listeden seçilen bir kayıt: tedarikçi, marka, birim.
//
// Üçü de serbest metin olarak yazılmıyor, listeden seçiliyor; listede yoksa
// yerinde eklenip aynı tip olarak dönüyor.
type NamedRecord struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ── Marka değerinin türü ──────────────────────────────────────────────

// Kind alanının alabileceği değerler.
//
// PORT'TA DURUYOR, adaptörde değil: uygulama katmanı çözümlemenin ne tür
// bir değer olduğuna bakıp gövdeye nereye koyacağına karar veriyor.
// Adaptörde kalsaydı uygulama katmanı infrastructure'ı import etmek
// zorunda kalırdı — katman kuralı buna izin vermiyor (ADR-0005).
const (
	BrandValueID        = "id"        // tam sayı kimlik
	BrandValueGUID      = "guid"      // guid
	BrandValueText      = "text"      // serbest metin
	BrandValueAttribute = "attribute" // öznitelik değeri
)

// ── İlan üzerinde yapılabilecek işler ─────────────────────────────────

const (
	ListingActionStock     ListingAction = "stok"
	ListingActionPrice     ListingAction = "fiyat"
	ListingActionContent   ListingAction = "icerik"
	ListingActionOpenSale  ListingAction = "satisa_ac"
	ListingActionCloseSale ListingAction = "satistan_cek"
	ListingActionArchive   ListingAction = "arsivle"
	ListingActionDelete    ListingAction = "sil"

	// ListingActionUnarchive, arşivden çıkarma.
	//
	// ARŞİVLEMEDEN AYRI BİR İŞ: Trendyol'da ikisi aynı ucun iki ayrı
	// değeri (`archive-state`, `archived` true/false) ama ekranda aynı
	// düğme olamıyor — arşivdeki üründe "arşivle" yazan bir düğme
	// kullanıcıya hiçbir şey söylemiyor.
	ListingActionUnarchive ListingAction = "arsivden_cik"

	// ListingActionRevise, reddedilmiş ilanı düzeltip yeniden onaya
	// göndermek.
	//
	// İÇERİK GÜNCELLEMEDEN AYRI: içerik her statüde gönderilebiliyor
	// olabilir, ama "düzeltince yeniden onaya düşer" yalnız reddedilmiş
	// ilanda doğru. Trendyol'un resmi metni: ret sebebi düzeltilirse
	// ürün yeniden onay sürecine girer.
	ListingActionRevise ListingAction = "revize"

	// ListingActionUnlock, pazaryerinin koyduğu kilidi açmak.
	//
	// AYRI İŞ, çünkü kilitli ilanda başka hiçbir iş çalışmıyor: kilit
	// açılmadan stok ve fiyat beklenmiyor. Trendyol
	// `PUT …/products/unlock`, Hepsiburada `POST …/bulk-unlock`. n11
	// ve Pazarama'da kilit kavramı yok.
	ListingActionUnlock ListingAction = "kilit_ac"
)

// ── İlanın üst kovası ve alt durumu ───────────────────────────────────

// Üst kova: pazaryerinin onlarca ham statüsü bu üçe iniyor
// (change 20 · 13.19).
const (
	ListingGroupActive   = "aktif"
	ListingGroupApproval = "onay"
	ListingGroupPassive  = "pasif"
)

// Alt durum: Trendyol panelindeki kırılımın karşılığı
// (change 20 · 13.20). Dört pazaryerinin durumları bu yedi adda
// toplanıyor; karşılığı olmayan pazaryerinde o ad hiç kullanılmıyor
// (n11'de arşiv ve kilit, Pazarama'da fiyat eksiği gibi).
const (
	ListingDetailPendingApproval = "onay_bekliyor"
	ListingDetailReviseRequired  = "revize_gerekli"
	ListingDetailOutOfStock      = "tukendi"
	ListingDetailPriceRequired   = "fiyat_gerekli"
	ListingDetailLocked          = "kilitli"
	ListingDetailArchived        = "arsivde"
	ListingDetailSaleClosed      = "satisa_kapali"
)

// ── Güncellenebilir alanlar ───────────────────────────────────────────

// Alan adları: ekran hangi kutuyu açacağını bu adlardan okuyor
// (change 20 · 13.22).
//
// DOMAIN'DEKİ ChannelField İLE AYNI ŞEY DEĞİL: orası bizim kanala
// gönderdiğimiz değerlerin adları (barkod, satıcı kodu, desi), burası
// pazaryerinin güncellemeye izin verdiği içerik alanları. İkisini tek
// listede toplamak, "barkodu değiştirebilir miyim" ile "başlığı
// değiştirebilir miyim" sorularını karıştırırdı.
const (
	ListingFieldTitle       = "title"
	ListingFieldDescription = "description"
	ListingFieldImages      = "images"
	ListingFieldCategory    = "category"
	ListingFieldBrand       = "brand"
	ListingFieldAttributes  = "attributes"
	ListingFieldListPrice   = "list_price"
	ListingFieldSalePrice   = "sale_price"
	ListingFieldStock       = "stock"
	ListingFieldVATRate     = "vat_rate"
)

// ── Barkod kataloğu ───────────────────────────────────────────────────

// BarcodeCatalogResponse, barkod katalog sorgusunun sonucu.
type BarcodeCatalogResponse struct {
	Matches []BarcodeCatalogMatchView `json:"matches"`
}

// BarcodeCatalogMatchView, bir barkodun bir kanaldaki durumu.
type BarcodeCatalogMatchView struct {
	Channel string `json:"channel"`
	Barcode string `json:"barcode"`

	// Found, barkodun kanalın kataloğunda bulunup bulunmadığı.
	Found bool `json:"found"`

	// SellerCount, o barkodu satan satıcı sayısı. Bilinmiyorsa sıfır.
	SellerCount int `json:"seller_count,omitempty"`

	// Note, kanala özel açıklama. Ekran olduğu gibi gösteriyor.
	Note string `json:"note,omitempty"`
}

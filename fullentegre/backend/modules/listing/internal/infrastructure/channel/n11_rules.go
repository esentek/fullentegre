// ROL:     DRIVEN ADAPTER
//          application/port.go'daki ChannelFieldRules, ChannelAttributeSource
//          ve ChannelCatalogQuery port'larını n11 için karşılar
//          (change 19 · 4. karar).
//
//          KANAL KURALI YALNIZ BURADA. Başlığın en az on beş karakter
//          olması, KDV listesinin kapalı olması ve geçersiz barkodun
//          sessizce düşmesi masaüstünde değil burada yazıyor.
// KALIP:   Adapter (GoF, yapısal)

package channel

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/domain"
	"fullentegre/pkg/httpclient"
)

const (
	// n11Base, n11 servis adresi.
	n11Base = "https://api.n11.com"

	// n11TitleMin, ürün adının en az karakter sayısı.
	//
	// Belge: "Ürün ekleme isteğinizde 15 karakter altında ürün adları
	// tespit edilmiştir. Bu değerler için işlem sağlanamamaktadır."
	n11TitleMin = 15

	// n11StockCodeMax, satıcı stok kodunun azami karakter sayısı.
	n11StockCodeMax = 255

	// n11StockMax, azami stok adedi.
	n11StockMax = 999_999

	// n11PriceDigits, fiyatın ondalık hane sayısı.
	n11PriceDigits = 2

	// n11BarcodeSuffix, barkoda eklenebilen kanal son eki.
	n11BarcodeSuffix = "_n11"

	// n11BrandAttributeID, markanın taşındığı öznitelik kimliği.
	//
	// n11'de marka ayrı bir alan değil: attributes listesinde 1 numaralı
	// öznitelik olarak gidiyor.
	n11BrandAttributeID = "1"
)

// n11VATRates, n11'in kabul ettiği KDV oranları.
//
// LİSTE KAPALI: belge "0, 1, 10, 20 değerlerini alabilir" diyor, "gibi"
// demiyor. Liste dışı oran reddediliyor.
var n11VATRates = []int64{0, 1, 10, 20}

// n11NationalBarcodeLengths, ulusal barkodun hane sayıları.
//
// n11 "gönderilen değerden hata vermeden sadece ulusal barkodlar
// kaydedilir" diyor. Ulusal barkod rakamlardan oluşan GTIN: 8, 12, 13 ya
// da 14 hane.
var n11NationalBarcodeLengths = []int{8, 12, 13, 14}

// N11Rules, n11 alan kuralları.
type N11Rules struct{}

func NewN11Rules() *N11Rules { return &N11Rules{} }

func (r *N11Rules) Channel() string { return domain.MarketplaceN11 }

// Apply, ortak değerleri n11 kuralından geçirir.
func (r *N11Rules) Apply(common domain.ChannelFieldValues, suffix bool) (
	domain.ChannelFieldValues, map[domain.ChannelField]string) {

	out := common
	reasons := map[domain.ChannelField]string{}

	// ── Barkod ────────────────────────────────────────────────────────
	//
	// BARKOD ZORUNLU DEĞİL. Boşsa ürün yine açılıyor, yalnız n11
	// kataloğuyla eşleşmiyor.
	barcode := stripAllSpaces(withSuffix(strings.TrimSpace(common.Barcode),
		n11BarcodeSuffix, suffix))
	out.Barcode = barcode

	// GEÇERSİZ BARKOD SESSİZCE DÜŞÜYOR: n11 hata vermiyor, barkodu
	// kaydetmiyor ve ürün barkodsuz açılıyor. Kullanıcı bunu ancak
	// panelde fark ediyor; bu yüzden gönderimden önce uyarı yazılıyor.
	// DEĞER DEĞİŞTİRİLMİYOR — barkodu bizim yeniden yazmamız gerekmez.
	if barcode != "" && !n11NationalBarcode(barcode) {
		reasons[domain.ChannelFieldBarcode] = fmt.Sprintf(
			"n11 yalnız ulusal barkodları (%s haneli rakam) kaydediyor ve "+
				"geçersiz barkodu HATA VERMEDEN düşürüyor. Bu barkod "+
				"gönderilecek ama n11 kaydetmeyebilir; ürün barkodsuz "+
				"açılır ve katalogla eşleşmez.",
			n11LengthListText())
	}

	// ── Satıcı stok kodu ─────────────────────────────────────────────
	// KANAL EKİ SATICI KODUNA DA GİDİYOR: sipariş geldiğinde hangi
	// pazaryerinden geldiği stok kodundan okunuyor.
	sku, cut := truncateRunes(
		withSuffix(strings.TrimSpace(common.MerchantSKU),
			n11BarcodeSuffix, suffix),
		n11StockCodeMax)
	out.MerchantSKU = sku
	if cut {
		reasons[domain.ChannelFieldMerchantSKU] = fmt.Sprintf(
			"n11 satıcı stok kodunu en fazla %d karakter kabul ediyor; "+
				"fazlası kırpıldı.", n11StockCodeMax)
	}

	// ── Fiyat ─────────────────────────────────────────────────────────
	//
	// İKİ ONDALIK HANE: n11 fiyatı nokta ayırıcıyla ve iki haneyle
	// bekliyor. Fazla hane gönderilirse görünen fiyat ile gönderilen
	// fiyat ayrışırdı.
	if common.SalePrice != nil {
		rounded := roundMoney(*common.SalePrice, n11PriceDigits)
		if rounded != *common.SalePrice {
			out.SalePrice = moneyPtr(rounded)
			reasons[domain.ChannelFieldSalePrice] = fmt.Sprintf(
				"n11 fiyatı iki ondalık haneyle istiyor; fiyat %s olarak "+
					"yuvarlandı.", formatMoney(rounded, n11PriceDigits, "."))
		}
	}
	if common.ListPrice != nil {
		rounded := roundMoney(*common.ListPrice, n11PriceDigits)
		if rounded != *common.ListPrice {
			out.ListPrice = moneyPtr(rounded)
			reasons[domain.ChannelFieldListPrice] = fmt.Sprintf(
				"n11 fiyatı iki ondalık haneyle istiyor; indirimsiz fiyat "+
					"%s olarak yuvarlandı.",
				formatMoney(rounded, n11PriceDigits, "."))
		}
	}

	// LİSTE FİYATI SATIŞTAN KÜÇÜK OLAMAZ; küçükse satışa yükseltiliyor.
	// Satış fiyatını düşürmek kullanıcının kazancını bizim kararımızla
	// azaltmak olurdu.
	if out.ListPrice != nil && out.SalePrice != nil &&
		*out.ListPrice < *out.SalePrice {
		out.ListPrice = moneyPtr(*out.SalePrice)
		reasons[domain.ChannelFieldListPrice] =
			"n11 indirimsiz fiyatın satış fiyatından küçük olmasını kabul " +
				"etmiyor; indirimsiz fiyat satış fiyatına yükseltildi."
	}

	// ── KDV ───────────────────────────────────────────────────────────
	if common.VATRate != nil {
		percent, whole := wholePercent(*common.VATRate)
		if !whole || !percentAllowed(percent, n11VATRates) {
			reasons[domain.ChannelFieldVATRate] = fmt.Sprintf(
				"n11 KDV oranı olarak yalnız %s kabul ediyor; girilen oran "+
					"reddedilecek. Değer değiştirilmedi — hangi oranın "+
					"doğru olduğu ticari bir karar.",
				percentListText(n11VATRates))
		}
	}

	// ── Stok ──────────────────────────────────────────────────────────
	if common.Stock != nil {
		stock, floored, capped := clampStock(*common.Stock, n11StockMax)
		out.Stock = quantityPtr(stock)
		switch {
		case capped:
			reasons[domain.ChannelFieldStock] = fmt.Sprintf(
				"n11 en fazla %d stok kabul ediyor; stok tavana çekildi.",
				n11StockMax)
		case floored:
			reasons[domain.ChannelFieldStock] =
				"n11 stoğu tam sayı istiyor; küsurat aşağı yuvarlandı."
		}
	}

	return out, reasons
}

// n11NationalBarcode, barkodun ulusal barkod olup olmadığını söyler.
func n11NationalBarcode(barcode string) bool {
	if !allDigits(barcode) {
		return false
	}
	for _, l := range n11NationalBarcodeLengths {
		if len(barcode) == l {
			return true
		}
	}
	return false
}

// n11LengthListText, kabul edilen hane sayılarını metne çevirir.
func n11LengthListText() string {
	parts := make([]string, 0, len(n11NationalBarcodeLengths))
	for _, l := range n11NationalBarcodeLengths {
		parts = append(parts, strconv.Itoa(l))
	}
	return strings.Join(parts, "/")
}

// ApplyTitle, başlığı n11'in asgari uzunluk kuralına karşı sınar.
//
// KISA BAŞLIK KIRPILMIYOR — zaten kırpmak uzatmaz. n11 on beş karakterin
// altındaki başlıkları işleme almıyor; bu yüzden SEBEP DÖNÜYOR ve
// gönderim öncesi ekranda görünüyor.
//
// AZAMİ UZUNLUK KODA YAZILMIYOR: n11 bir üst sınır belgelemiyor, yalnız
// altmış beş karakteri hedef olarak öneriyor. Belgelenmemiş sınır koda
// yazılmıyor.
func (r *N11Rules) ApplyTitle(title string) (string, string) {
	trimmed := strings.TrimSpace(title)
	if runeLen(trimmed) >= n11TitleMin {
		return trimmed, ""
	}
	return trimmed, fmt.Sprintf(
		"n11 ürün adını en az %d karakter istiyor; başlık %d karakter ve "+
			"%d karakter daha gerekiyor. Kısa başlık kırpılarak "+
			"düzeltilemez, uzatılması gerekiyor.",
		n11TitleMin, runeLen(trimmed), n11TitleMin-runeLen(trimmed))
}

// FormatPrice, fiyatı n11'in istediği biçime çevirir: NOKTA ayırıcı, tam
// iki ondalık hane.
func (r *N11Rules) FormatPrice(m domain.Money) string {
	return formatMoney(m, n11PriceDigits, ".")
}

// n11TemplateFields, n11 aktarım şablonunun alanları.
//
// N11 KENDİ PANELİNDEKİ ŞABLONUN ADINI İSTİYOR, kargo firması kodunu
// değil: teslimat bilgileri panelde tanımlanıyor ve gönderimde yalnız
// adıyla anılıyor.
//
// ADRES VE DESİ ALANI YOK: n11 ürün gönderim gövdesinde ne depo adresi
// ne de desi/ağırlık alanı var. Olmayan bir alanı sormak, kullanıcıya
// hiçbir yere gitmeyen bir kutu doldurtmak olurdu.
//
// PARA BİRİMİ VE AZAMİ ADET ŞABLONDAN ÇIKTI: ikisi de ürün başına
// değişen değerler ve satıcı-kanal ikilisine ait değil.
//
// PARA BİRİMİ TL SABİT — KARAR (15 Aralık 2026). n11 belgesi
// `currencyType`'ı zorunlu sayıyor ve USD ile EUR'u kabul ediyor, ama
// bu kurulumdaki satıcıların hepsi TL ile satıyor. Daha önce kullanılan
// sistemde de böyleydi.
//
// Doldurulmayacak bir kutu sormak, kullanıcıya her şablonda bir adım
// daha ekler. TL dışı satış gerekirse alan buraya geri gelir; gönderim
// kodu şablondan okumaya devam ediyor (n11_dispatch.go), yani yalnız bu
// listeye bir satır eklemek yetiyor.
var n11TemplateFields = []application.ChannelTemplateField{
	{
		Key: "shipment_template", Label: "Kargo Şablonu Adı",
		Kind: templateKindText, Required: true,
		Hint: "n11 panelinde Hesabım > Teslimat Bilgilerim altında " +
			"tanımladığınız şablonun adı; birebir aynı yazılmalı.",
	},
	{
		Key: "preparing_day", Label: "Kargoya Veriliş Süresi (gün)",
		Kind: templateKindNumber, Required: true,
		Hint: "Ürünün kargoya verilmesi için gereken gün sayısı; " +
			"sıfırdan büyük olmalı.",
	},
}

func (r *N11Rules) TemplateFields() []application.ChannelTemplateField {
	return n11TemplateFields
}

func (r *N11Rules) ValidateTemplate(fields map[string]string) error {
	return validateTemplate("n11", fields, n11TemplateFields)
}

// ── Öznitelik şeması ──────────────────────────────────────────────────

// n11AttributePath, kategori özellik listesi ucu.
const n11AttributePath = "/cdn/category/%s/attribute"

// N11AttributeSource, n11 kategori öznitelik şemasını okur.
type N11AttributeSource struct {
	client  doer
	baseURL string
}

func NewN11AttributeSource(c doer) *N11AttributeSource {
	return &N11AttributeSource{client: c, baseURL: n11Base}
}

// SetBaseURL, testte sahte sunucuya yönlendirmek için. Üretimde çağrılmaz.
func (s *N11AttributeSource) SetBaseURL(u string) { s.baseURL = u }

func (s *N11AttributeSource) Channel() string { return domain.MarketplaceN11 }

// NeedsCredentials, n11 appKey/appSecret başlıklarını istediği için true.
func (s *N11AttributeSource) NeedsCredentials() bool { return true }

// n11CategoryAttributes, öznitelik ucunun cevabı.
//
// DEĞER LİSTESİ ŞEMANIN İÇİNDE GELİYOR: n11 ayrı bir değer ucu
// vermiyor, her özniteliğin değerleri aynı cevapta duruyor.
type n11CategoryAttributes struct {
	CategoryAttributes []struct {
		AttributeID     int64  `json:"attributeId"`
		AttributeName   string `json:"attributeName"`
		IsMandatory     bool   `json:"isMandatory"`
		IsVariant       bool   `json:"isVariant"`
		IsSlicer        bool   `json:"isSlicer"`
		IsCustomValue   bool   `json:"isCustomValue"`
		AttributeOrder  int    `json:"attributeOrder"`
		AttributeValues []struct {
			ID    int64  `json:"id"`
			Value string `json:"value"`
		} `json:"attributeValues"`
	} `json:"categoryAttributes"`
}

// FetchAttributes, kategorinin şemasını ve değer listelerini çeker.
//
// BAYRAK EŞLEMESİ:
//   - isMandatory   -> zorunlu
//   - isVariant     -> varyant ekseni
//   - isSlicer      -> ayrı ürün kartı
//   - isCustomValue -> serbest metin
func (s *N11AttributeSource) FetchAttributes(ctx context.Context,
	creds map[string]string, categoryExternalID string) (
	[]domain.ChannelAttribute, map[string][]domain.ChannelAttributeOption,
	error) {

	ctx = ensureContext(ctx)
	if err := requireCreds("n11 öznitelik", creds,
		"app_key", "app_secret"); err != nil {
		return nil, nil, err
	}
	category, err := numericCategoryID("n11 öznitelik", categoryExternalID)
	if err != nil {
		return nil, nil, err
	}

	url := s.baseURL + fmt.Sprintf(n11AttributePath, category)
	req, err := n11Request(ctx, http.MethodGet, url, creds)
	if err != nil {
		return nil, nil, err
	}

	resp, err := s.client.Do(ctx, httpclient.Key{
		// Satıcı boş: öznitelik şeması satıcıdan bağımsız, hız sınırı
		// pazaryeri bazında tutuluyor.
		Source: domain.MarketplaceN11,
	}, req)
	if err != nil {
		return nil, nil, fmt.Errorf("n11 öznitelik çağrısı: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 400 {
		return nil, nil, fmt.Errorf("n11 öznitelik %d: %s", resp.StatusCode,
			readErrorBody(resp.Body))
	}

	var decoded n11CategoryAttributes
	if err := json.NewDecoder(io.LimitReader(resp.Body, schemaBodyLimit)).Decode(&decoded); err != nil {
		return nil, nil, fmt.Errorf("n11 öznitelik cevabı çözülemedi: %w", err)
	}

	attrs := make([]domain.ChannelAttribute, 0,
		len(decoded.CategoryAttributes))
	options := map[string][]domain.ChannelAttributeOption{}

	for _, a := range decoded.CategoryAttributes {
		if a.AttributeID == 0 || strings.TrimSpace(a.AttributeName) == "" {
			continue
		}
		id := strconv.FormatInt(a.AttributeID, 10)
		attrs = append(attrs, domain.ChannelAttribute{
			Channel:             domain.MarketplaceN11,
			CategoryExternalID:  category,
			AttributeExternalID: id,
			Name:                strings.TrimSpace(a.AttributeName),
			Required:            a.IsMandatory,
			VariantAxis:         a.IsVariant,
			SplitsCard:          a.IsSlicer,
			AllowsCustomValue:   a.IsCustomValue,
			// MARKA ÜRÜN FORMUNDAN GELİYOR: n11'de marka ayrı bir
			// alan değil, 1 numaralı öznitelik. Ürünün markası zaten
			// formda seçiliyor; burada ikinci kez sorulsaydı aynı
			// değer iki yere yazılır ve ikisi saparlardı.
			SuppliedByProduct: id == n11BrandAttributeID,
			// BİRDEN ÇOK DEĞER BAYRAĞI YOK: n11 böyle bir alan
			// vermiyor. Varsayılan kapalı; uydurulmuyor.
			DisplayOrder: a.AttributeOrder,
		})

		values := make([]domain.ChannelAttributeOption, 0,
			len(a.AttributeValues))
		for _, v := range a.AttributeValues {
			if v.ID == 0 {
				continue
			}
			values = append(values, domain.ChannelAttributeOption{
				ValueExternalID: strconv.FormatInt(v.ID, 10),
				ValueLabel:      strings.TrimSpace(v.Value),
			})
		}
		if len(values) > 0 {
			options[id] = values
		}
	}

	return attrs, options, nil
}

// n11Request, n11'in istediği başlıklarla istek kurar.
//
// KİMLİK BAŞLIKLARDA, Basic kimlik değil; belge "Authorization: No Auth"
// diyor ve appKey/appSecret başlıklarını istiyor.
func n11Request(ctx context.Context, method, url string,
	creds map[string]string) (*http.Request, error) {

	req, err := http.NewRequestWithContext(ctx, method, url, nil)
	if err != nil {
		return nil, fmt.Errorf("n11 isteği kurulamadı: %w", err)
	}
	req.Header.Set("appKey", strings.TrimSpace(creds["app_key"]))
	req.Header.Set("appSecret", strings.TrimSpace(creds["app_secret"]))
	req.Header.Set("Accept", "application/json")
	return req, nil
}

// ── Katalog barkod sorgusu ────────────────────────────────────────────

// N11CatalogQuery, barkod katalog sorgusunu karşılar.
//
// UÇ YOK. n11'in ürün sorgulama servisi yalnız KENDİ ürünlerinizi
// listeliyor ve barkod parametresi almıyor (kimlik, grup kodu, stok kodu,
// marka ve kategoriyle sorgulanıyor). n11 kataloğunda barkod arayan
// belgelenmiş bir servis bulunmuyor; UYDURMA UÇ YAZILMIYOR.
//
// Buybox davranışı yine de söyleniyor: gönderilen barkod n11
// kataloğundaki bir barkodla eşleşirse ürün öznitelik kontrolüne
// bakılmaksızın "satıcı onayı bekliyor" statüsünde açılıyor.
type N11CatalogQuery struct{}

func NewN11CatalogQuery() *N11CatalogQuery { return &N11CatalogQuery{} }

func (q *N11CatalogQuery) Channel() string { return domain.MarketplaceN11 }

// NeedsCredentials, çağrı yapılmadığı için false.
func (q *N11CatalogQuery) NeedsCredentials() bool { return false }

// n11CatalogNote, kullanıcıya gösterilen sebep.
const n11CatalogNote = "n11 kataloğunda barkod sorgulayan belgelenmiş bir " +
	"servis yok; barkodun katalogda olup olmadığı gönderimden önce " +
	"bilinemiyor. Barkod katalogdaki bir ürünle eşleşirse ilan " +
	"\"satıcı onayı bekliyor\" statüsünde açılıyor."

// LookupBarcodes, her barkod için bulunamadı ve sebebini verir.
func (q *N11CatalogQuery) LookupBarcodes(_ context.Context,
	_ map[string]string, barcodes []string) (
	map[string]application.CatalogMatch, error) {

	out := map[string]application.CatalogMatch{}
	for _, raw := range barcodes {
		barcode := strings.TrimSpace(raw)
		if barcode == "" {
			continue
		}
		out[barcode] = application.CatalogMatch{
			Found: false,
			Note:  n11CatalogNote,
		}
	}
	return out, nil
}

// Describe, n11'in alan kurallarını anlatır.
func (r *N11Rules) Describe() map[domain.ChannelField]string {
	return map[domain.ChannelField]string{
		domain.ChannelFieldBarcode: fmt.Sprintf(
			"n11: barkod satıcı kodu ekiyle gönderiliyor: %s.",
			n11BarcodeSuffix),
		domain.ChannelFieldMerchantSKU: fmt.Sprintf(
			"n11: satıcı stok kodu en fazla %d karakter ve kanal ekiyle "+
				"gönderiliyor: %s.", n11StockCodeMax, n11BarcodeSuffix),
		domain.ChannelFieldListPrice: "n11: piyasa fiyatı indirimli " +
			"fiyattan küçük olamaz.",
		domain.ChannelFieldSalePrice: fmt.Sprintf(
			"n11: fiyat %d ondalık haneye yuvarlanıyor.", n11PriceDigits),
		domain.ChannelFieldVATRate: "n11: KDV oranı tam sayı olarak " +
			"gönderiliyor.",
		domain.ChannelFieldStock: fmt.Sprintf(
			"n11: stok tam sayı ve en fazla %d.", n11StockMax),
	}
}

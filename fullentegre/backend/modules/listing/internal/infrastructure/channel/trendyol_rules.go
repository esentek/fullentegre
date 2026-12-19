// ROL:     DRIVEN ADAPTER
//          application/port.go'daki ChannelFieldRules, ChannelAttributeSource
//          ve ChannelCatalogQuery port'larını Trendyol için karşılar
//          (change 19 · 4. karar).
//
//          KANAL KURALI YALNIZ BURADA. Masaüstü hiçbir Trendyol kuralı
//          bilmiyor; "bu değerleri göndersem ne gider" diye soruyor ve
//          dönen cevabı gösteriyor. Trendyol yarın kırk karakteri elli
//          yaparsa yalnız bu dosya değişiyor.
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
	"unicode"

	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/domain"
	"fullentegre/pkg/httpclient"
)

const (
	// tyBase, Trendyol genel API adresi.
	tyBase = "https://apigw.trendyol.com"

	// tyBarcodeMax, barkodun azami karakter sayısı (ürün yaratma servisi
	// alan tablosu).
	tyBarcodeMax = 40

	// tyTitleMax, başlığın azami karakter sayısı.
	tyTitleMax = 100

	// tyGroupCodeMax, productMainId'nin (model kodu) azami karakter sayısı.
	tyGroupCodeMax = 40

	// tyStockCodeMax, satıcı stok kodunun azami karakter sayısı.
	tyStockCodeMax = 100

	// tyStockMax, bir barkod için gönderilebilecek azami stok.
	tyStockMax = 20_000

	// tyImageMax, bir barkod için azami görsel sayısı.
	tyImageMax = 8

	// tyBarcodeSuffix, barkoda eklenebilen kanal son eki.
	tyBarcodeSuffix = "_ty"
)

// tyVATRates, Trendyol'un kabul ettiği KDV oranları.
//
// Belge "0, 1, 10, 20 gibi olmalı" diyor; "gibi" yüzünden liste dışı bir
// oran REDDEDİLMİYOR, yalnız kullanıcıya listenin bu olduğu söyleniyor.
var tyVATRates = []int64{0, 1, 10, 20}

// TrendyolRules, Trendyol alan kuralları.
type TrendyolRules struct{}

func NewTrendyolRules() *TrendyolRules { return &TrendyolRules{} }

// Channel, hangi kanalın kuralı olduğunu söyler.
func (r *TrendyolRules) Channel() string { return domain.MarketplaceTrendyol }

// Apply, ortak değerleri Trendyol kuralından geçirir.
//
// İKİNCİ DÖNÜŞ DEĞERİ hangi alanın neden değiştiği. Değişmeyen ama
// kanalda sorun çıkaracak alanlar için de not yazılıyor (liste dışı KDV
// gibi): sessiz kırpma kadar sessiz ret de kullanıcıyı kanal panelinde
// yakalıyor.
func (r *TrendyolRules) Apply(common domain.ChannelFieldValues, suffix bool) (
	domain.ChannelFieldValues, map[domain.ChannelField]string) {

	out := common
	reasons := map[domain.ChannelField]string{}

	// ── Barkod ────────────────────────────────────────────────────────
	barcode := withSuffix(strings.TrimSpace(common.Barcode),
		tyBarcodeSuffix, suffix)

	// ORTADAKİ BOŞLUK SİLİNİYOR. Trendyol barkodun ortasındaki boşluğu
	// kendisi birleştirip ürünü öyle içeri alıyor ve stok/fiyat
	// güncellemelerinin İÇERİ ALINAN barkoda göre yapılmasını istiyor.
	// Biz silmezsek bizdeki barkod ile kanaldaki ayrışır ve sonraki hiçbir
	// güncelleme ürünü bulamaz.
	noSpace := stripAllSpaces(barcode)
	if noSpace != barcode {
		reasons[domain.ChannelFieldBarcode] =
			"Trendyol barkodun ortasındaki boşluğu birleştirerek içeri " +
				"alıyor. Stok ve fiyat güncellemeleri içeri alınan barkoda " +
				"göre yapıldığı için boşluk burada da siliniyor."
	}
	barcode = noSpace

	if trimmed, cut := truncateRunes(barcode, tyBarcodeMax); cut {
		barcode = trimmed
		reasons[domain.ChannelFieldBarcode] = fmt.Sprintf(
			"Trendyol barkodu en fazla %d karakter kabul ediyor; fazlası "+
				"kırpıldı.", tyBarcodeMax)
	}

	// GEÇERSİZ KARAKTER KIRPILMIYOR, SÖYLENİYOR: hangi karakterin
	// atılacağına karar vermek kullanıcının barkodunu bizim yeniden
	// yazmamız olurdu. Trendyol'un döndüğü doğrulama mesajı da aynı şeyi
	// söylüyor.
	if invalid := tyInvalidBarcodeChars(barcode); invalid != "" {
		reasons[domain.ChannelFieldBarcode] = fmt.Sprintf(
			"Trendyol barkodda özel karakter olarak yalnız nokta, tire ve "+
				"alt tire kabul ediyor. Kabul edilmeyen karakter(ler): %s. "+
				"Değer değiştirilmedi; kanal reddederse mesajı burada "+
				"görünecek.", invalid)
	}
	out.Barcode = barcode

	// ── Satıcı stok kodu ─────────────────────────────────────────────
	//
	// KANAL EKİ SATICI KODUNA DA GİDİYOR: aynı ürün dört pazaryerinde
	// birden listeleniyor ve sipariş geldiğinde hangi pazaryerinden
	// geldiği stok kodundan okunuyor.
	if sku, cut := truncateRunes(
		withSuffix(strings.TrimSpace(common.MerchantSKU),
			tyBarcodeSuffix, suffix),
		tyStockCodeMax); cut {
		out.MerchantSKU = sku
		reasons[domain.ChannelFieldMerchantSKU] = fmt.Sprintf(
			"Trendyol satıcı stok kodunu en fazla %d karakter kabul "+
				"ediyor; fazlası kırpıldı.", tyStockCodeMax)
	} else {
		out.MerchantSKU = sku
	}

	// ── Fiyat ─────────────────────────────────────────────────────────
	// LİSTE FİYATI SATIŞTAN KÜÇÜK OLAMAZ. Küçükse ürün reddediliyor;
	// liste fiyatı satışa YÜKSELTİLİYOR, satış fiyatı düşürülmüyor —
	// satışı düşürmek kullanıcının kazancını bizim kararımızla azaltmak
	// olurdu.
	if common.ListPrice != nil && common.SalePrice != nil &&
		*common.ListPrice < *common.SalePrice {
		out.ListPrice = moneyPtr(*common.SalePrice)
		reasons[domain.ChannelFieldListPrice] =
			"Trendyol indirimsiz fiyatın satış fiyatından küçük olmasını " +
				"kabul etmiyor; indirimsiz fiyat satış fiyatına yükseltildi."
	}

	// ONDALIK HANE SINIRI YOK: Trendyol fiyatı sayı olarak alıyor ve kaç
	// hane kabul ettiğini belgelemiyor. Belgelenmemiş sınır koda
	// yazılmıyor; yuvarlama yapılmıyor.

	// ── KDV ───────────────────────────────────────────────────────────
	if common.VATRate != nil {
		percent, whole := wholePercent(*common.VATRate)
		if !whole || !percentAllowed(percent, tyVATRates) {
			reasons[domain.ChannelFieldVATRate] = fmt.Sprintf(
				"Trendyol KDV oranını %s değerlerinden biri olarak "+
					"bekliyor. Girilen oran bu listede değil; değer "+
					"değiştirilmedi.", percentListText(tyVATRates))
		}
	}

	// ── Stok ──────────────────────────────────────────────────────────
	if common.Stock != nil {
		stock, floored, capped := clampStock(*common.Stock, tyStockMax)
		out.Stock = quantityPtr(stock)
		switch {
		case capped:
			reasons[domain.ChannelFieldStock] = fmt.Sprintf(
				"Trendyol bir barkod için en fazla %d stok kabul ediyor; "+
					"stok tavana çekildi.", tyStockMax)
		case floored:
			reasons[domain.ChannelFieldStock] =
				"Trendyol stoğu tam sayı istiyor; küsurat aşağı yuvarlandı."
		}
	}

	return out, reasons
}

// tyInvalidBarcodeChars, barkodda kabul edilmeyen karakterleri verir.
//
// Harf ve rakam serbest (Türkçe harfler dahil, belge açıkça söylüyor);
// özel karakter olarak yalnız nokta, tire ve alt tire.
func tyInvalidBarcodeChars(barcode string) string {
	var bad []rune
	seen := map[rune]bool{}
	for _, r := range barcode {
		switch {
		case unicode.IsLetter(r), unicode.IsDigit(r):
			continue
		case r == '.', r == '-', r == '_':
			continue
		}
		if !seen[r] {
			seen[r] = true
			bad = append(bad, r)
		}
	}
	return string(bad)
}

// ApplyTitle, başlığı Trendyol'un karakter sınırına göre kırpar.
//
// KARAKTER (RUNE) BAZINDA: bayttan kesmek Türkçe harfi ortadan bölüyor.
func (r *TrendyolRules) ApplyTitle(title string) (string, string) {
	trimmed, cut := truncateRunes(strings.TrimSpace(title), tyTitleMax)
	if !cut {
		return trimmed, ""
	}
	return trimmed, fmt.Sprintf(
		"Trendyol ürün adını en fazla %d karakter kabul ediyor; başlık "+
			"%d karakter uzun ve kırpıldı.",
		tyTitleMax, runeLen(strings.TrimSpace(title))-tyTitleMax)
}

// ApplyGroupCode, varyant grup kodunu (productMainId) sınıra göre kırpar.
//
// Grup kodu domain'de on karakter üretiliyor; bu kontrol kullanıcının elle
// yazdığı model kodu için duruyor.
func (r *TrendyolRules) ApplyGroupCode(code string) (string, string) {
	trimmed, cut := truncateRunes(strings.TrimSpace(code), tyGroupCodeMax)
	if !cut {
		return trimmed, ""
	}
	return trimmed, fmt.Sprintf(
		"Trendyol model kodunu en fazla %d karakter kabul ediyor; fazlası "+
			"kırpıldı.", tyGroupCodeMax)
}

// FormatPrice, fiyatı Trendyol'un istediği biçime çevirir: SAYI, ondalık
// ayırıcı NOKTA.
func (r *TrendyolRules) FormatPrice(m domain.Money) string {
	return m.String()
}

// tyTemplateFields, Trendyol aktarım şablonunun alanları.
//
// ALANLAR KANALDAN GELİYOR (change 19 · 8. karar): Trendyol kargo
// firması kodu, İKİ ayrı depo adresi (sevkiyat ve iade), sevkiyat
// süresi ve desi istiyor.
//
// SIRA EKRANDAKİ SIRA: form da liste kolonları da bu diziden
// üretiliyor. Kargo firması başta, süre ve desi sonda.
//
// ADRES KİMLİKLERİ ZORUNLU DEĞİL: belge ikisini de "Zorunluluk: Hayır"
// diyor ve boş bırakılırsa sözleşmedeki varsayılan adres işliyor.
// Zorunlu tutmak, kimliğini henüz öğrenmemiş satıcıya hiç şablon
// kaydettirmezdi.
var tyTemplateFields = []application.ChannelTemplateField{
	{
		Key: "cargo_provider", Label: "Kargo Firması Kodu",
		Kind: templateKindText, Required: true,
		Hint: "Trendyol kargo servisleri ucundan dönen kodlardan biri " +
			"(örnek: ARASMP, YKMP). Sözleşmede onayladığınız firmadan " +
			"farklı bir kod gönderilemiyor.",
	},
	{
		Key: "shipment_address_id", Label: "Sevkiyat Depo Adresi",
		Kind: templateKindNumber,
		Hint: "Trendyol'daki sevkiyat deposunun sayısal kimliği. Bu " +
			"kimlik pazaryeri panelinden alınır; boş bırakılırsa " +
			"varsayılan sevkiyat adresi işler.",
	},
	{
		Key: "returning_address_id", Label: "İade Depo Adresi",
		Kind: templateKindNumber,
		Hint: "Trendyol'daki iade deposunun sayısal kimliği. Bu kimlik " +
			"pazaryeri panelinden alınır; boş bırakılırsa varsayılan " +
			"iade adresi işler.",
	},
	{
		Key: "delivery_duration", Label: "Sevkiyat Süresi (gün)",
		Kind: templateKindNumber,
		Hint: "Boş bırakılırsa barkod üzerindeki varsayılan termin " +
			"işler. 'Bugün Kargoda' için 0, 'En Geç Yarın Kargoda' " +
			"için 1.",
	},
	{
		Key: "desi", Label: "Desi",
		Kind: templateKindNumber,
		Hint: "Ürünün kendi desisi yoksa bu değer gönderiliyor. " +
			"Trendyol alanı dimensionalWeight adıyla taşıyor.",
	},
}

// TemplateFields, şablon formunda sorulacak alanları verir.
func (r *TrendyolRules) TemplateFields() []application.ChannelTemplateField {
	return tyTemplateFields
}

// ValidateTemplate, şablon alanlarını doğrular.
func (r *TrendyolRules) ValidateTemplate(fields map[string]string) error {
	return validateTemplate("Trendyol", fields, tyTemplateFields)
}

// ── Öznitelik şeması ──────────────────────────────────────────────────

const (
	// tyAttributesPath, kategori özellik listesi ucu.
	tyAttributesPath = "/integration/product/categories/%s/attributes"

	// tyAttributeValuesPath, bir özelliğin değer listesi ucu.
	tyAttributeValuesPath = "/integration/product/categories/%s/attributes/%s/values"

	// tyValuePageSize, değer listesi sayfa boyutu. Belge azami 1000 diyor.
	tyValuePageSize = 1000
)

// TrendyolAttributeSource, Trendyol kategori öznitelik şemasını okur.
type TrendyolAttributeSource struct {
	client  doer
	baseURL string
}

func NewTrendyolAttributeSource(c doer) *TrendyolAttributeSource {
	return &TrendyolAttributeSource{client: c, baseURL: tyBase}
}

// SetBaseURL, testte sahte sunucuya yönlendirmek için. Üretimde çağrılmaz.
func (s *TrendyolAttributeSource) SetBaseURL(u string) { s.baseURL = u }

func (s *TrendyolAttributeSource) Channel() string {
	return domain.MarketplaceTrendyol
}

// NeedsCredentials, Trendyol öznitelik ucu Basic kimlik istediği için true.
func (s *TrendyolAttributeSource) NeedsCredentials() bool { return true }

// tyCategoryAttributes, öznitelik ucunun cevabı.
type tyCategoryAttributes struct {
	CategoryAttributes []struct {
		AllowCustom bool `json:"allowCustom"`
		Attribute   struct {
			ID   int64  `json:"id"`
			Name string `json:"name"`
		} `json:"attribute"`
		Required                     bool `json:"required"`
		Varianter                    bool `json:"varianter"`
		Slicer                       bool `json:"slicer"`
		AllowMultipleAttributeValues bool `json:"allowMultipleAttributeValues"`
	} `json:"categoryAttributes"`
}

// tyAttributeValues, değer listesi ucunun cevabı.
type tyAttributeValues struct {
	TotalPages int `json:"totalPages"`
	Content    []struct {
		AttributeValueID int64  `json:"attributeValueId"`
		AttributeValue   string `json:"attributeValue"`
	} `json:"content"`
}

// FetchAttributes, kategorinin şemasını ve değer listelerini çeker.
//
// BAYRAKLAR TRENDYOL'UN KENDİ ALANLARINDAN EŞLENİYOR:
//   - required   -> zorunlu
//   - varianter  -> varyant ekseni (kartta seçenek olarak görünüyor)
//   - slicer     -> ayrı ürün kartı açıyor
//   - allowCustom-> serbest metne izin var
//
// Ortak bir öznitelik modeline çevrilmiyor: aynı şeye bir kanal "Beden",
// biri "Numara" diyor ve değer listeleri farklı (change 19 · 3. karar).
func (s *TrendyolAttributeSource) FetchAttributes(ctx context.Context,
	creds map[string]string, categoryExternalID string) (
	[]domain.ChannelAttribute, map[string][]domain.ChannelAttributeOption,
	error) {

	ctx = ensureContext(ctx)
	if err := requireCreds("trendyol öznitelik", creds,
		"api_key", "api_secret", "supplier_id"); err != nil {
		return nil, nil, err
	}
	category, err := numericCategoryID("trendyol öznitelik", categoryExternalID)
	if err != nil {
		return nil, nil, err
	}

	var decoded tyCategoryAttributes
	url := s.baseURL + fmt.Sprintf(tyAttributesPath, category)
	if err := s.get(ctx, creds, url, &decoded); err != nil {
		return nil, nil, err
	}

	attrs := make([]domain.ChannelAttribute, 0,
		len(decoded.CategoryAttributes))
	options := map[string][]domain.ChannelAttributeOption{}

	for i, a := range decoded.CategoryAttributes {
		if a.Attribute.ID == 0 || strings.TrimSpace(a.Attribute.Name) == "" {
			continue
		}
		attrID := strconv.FormatInt(a.Attribute.ID, 10)
		attrs = append(attrs, domain.ChannelAttribute{
			Channel:              domain.MarketplaceTrendyol,
			CategoryExternalID:   category,
			AttributeExternalID:  attrID,
			Name:                 strings.TrimSpace(a.Attribute.Name),
			Required:             a.Required,
			VariantAxis:          a.Varianter,
			SplitsCard:           a.Slicer,
			AllowsCustomValue:    a.AllowCustom,
			AllowsMultipleValues: a.AllowMultipleAttributeValues,
			// SIRA CEVAPTAKİ SIRA: Trendyol ayrı bir sıra alanı
			// vermiyor, listedeki yer kategorinin kendi sıralaması.
			DisplayOrder: i,
		})

		values, err := s.fetchValues(ctx, creds, category, attrID)
		if err != nil {
			return nil, nil, err
		}
		if len(values) > 0 {
			options[attrID] = values
		}
	}

	return attrs, options, nil
}

// fetchValues, bir özniteliğin değer listesini sayfa sayfa çeker.
func (s *TrendyolAttributeSource) fetchValues(ctx context.Context,
	creds map[string]string, category, attributeID string) (
	[]domain.ChannelAttributeOption, error) {

	var out []domain.ChannelAttributeOption
	for page := 0; page < maxOptionPages; page++ {
		url := fmt.Sprintf("%s%s?page=%d&size=%d", s.baseURL,
			fmt.Sprintf(tyAttributeValuesPath, category, attributeID),
			page, tyValuePageSize)

		var decoded tyAttributeValues
		if err := s.get(ctx, creds, url, &decoded); err != nil {
			return nil, err
		}
		if len(decoded.Content) == 0 {
			break
		}
		for _, v := range decoded.Content {
			if v.AttributeValueID == 0 {
				continue
			}
			out = append(out, domain.ChannelAttributeOption{
				ValueExternalID: strconv.FormatInt(v.AttributeValueID, 10),
				ValueLabel:      strings.TrimSpace(v.AttributeValue),
			})
		}
		if len(decoded.Content) < tyValuePageSize {
			break
		}
	}
	return out, nil
}

// get, Trendyol'a kimlikli bir GET isteği atar ve cevabı çözer.
func (s *TrendyolAttributeSource) get(ctx context.Context,
	creds map[string]string, url string, into any) error {

	req, err := tyRequest(ctx, http.MethodGet, url, creds)
	if err != nil {
		return err
	}

	resp, err := s.client.Do(ctx, httpclient.Key{
		// Satıcı dolu: Trendyol hız sınırını satıcı bazında işletiyor.
		Source: domain.MarketplaceTrendyol,
		Seller: strings.TrimSpace(creds["supplier_id"]),
	}, req)
	if err != nil {
		return fmt.Errorf("trendyol öznitelik çağrısı: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("trendyol öznitelik %d: %s", resp.StatusCode,
			readErrorBody(resp.Body))
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, schemaBodyLimit)).Decode(into); err != nil {
		return fmt.Errorf("trendyol öznitelik cevabı çözülemedi: %w", err)
	}
	return nil
}

// tyRequest, Trendyol'un istediği başlıklarla istek kurar.
//
// İSTEMCİ KİMLİĞİ BAŞLIĞI ZORUNLU; olmadan istek 403 alıyor. Biçim
// "<satıcı kimliği> - <entegratör adı>"; entegratör adı boşsa yazılım
// firmaya ait demektir ve sabit değer gönderilir (hesap modülündeki
// doğrulayıcı ile aynı davranış).
func tyRequest(ctx context.Context, method, url string,
	creds map[string]string) (*http.Request, error) {

	req, err := http.NewRequestWithContext(ctx, method, url, nil)
	if err != nil {
		return nil, fmt.Errorf("trendyol isteği kurulamadı: %w", err)
	}
	req.SetBasicAuth(strings.TrimSpace(creds["api_key"]),
		creds["api_secret"])

	integrator := strings.TrimSpace(creds["integrator_name"])
	if integrator == "" {
		integrator = "SelfIntegration"
	}
	req.Header.Set("User-Agent",
		strings.TrimSpace(creds["supplier_id"])+" - "+integrator)
	req.Header.Set("Accept", "application/json")
	return req, nil
}

// ── Katalog barkod sorgusu ────────────────────────────────────────────

// tyProductByBarcodePath, barkoda göre ürün durumu ucu.
const tyProductByBarcodePath = "/integration/product/sellers/%s/product/%s"

// TrendyolCatalogQuery, barkodun Trendyol'daki durumunu sorar.
//
// SINIRINI KENDİ SÖYLÜYOR: Trendyol'un ORTAK KATALOĞUNU barkodla
// sorgulayan belgelenmiş bir uç yok. Belgelenmiş olan uç yalnız KENDİ
// MAĞAZANIZDAKİ barkodu ve ona bağlı içerik kimliğini döndürüyor. Bu
// yüzden her cevapta Note ile sorgunun kapsamı yazılıyor — kullanıcı
// "katalogda yok" cevabını "ortak sayfada yok" diye okumasın.
type TrendyolCatalogQuery struct {
	client  doer
	baseURL string
}

func NewTrendyolCatalogQuery(c doer) *TrendyolCatalogQuery {
	return &TrendyolCatalogQuery{client: c, baseURL: tyBase}
}

// SetBaseURL, testte sahte sunucuya yönlendirmek için. Üretimde çağrılmaz.
func (q *TrendyolCatalogQuery) SetBaseURL(u string) { q.baseURL = u }

func (q *TrendyolCatalogQuery) Channel() string {
	return domain.MarketplaceTrendyol
}

func (q *TrendyolCatalogQuery) NeedsCredentials() bool { return true }

// tyProductByBarcode, barkod sorgusunun cevabı.
type tyProductByBarcode struct {
	Barcode   string `json:"barcode"`
	Approved  bool   `json:"approved"`
	Archived  bool   `json:"archived"`
	ContentID int64  `json:"contentId"`
}

// tyCatalogScopeNote, her cevaba eklenen kapsam açıklaması.
const tyCatalogScopeNote = "Trendyol'un ortak kataloğunu barkodla " +
	"sorgulayan belgelenmiş bir uç yok; sonuç yalnız kendi mağazanızdaki " +
	"ürünleri kapsıyor."

// LookupBarcodes, barkodların durumunu verir.
//
// SATICI SAYISI DÖNMÜYOR: barkodu kaç satıcının sattığını veren
// belgelenmiş bir uç yok, bu yüzden SellerCount sıfır kalıyor. Uydurma
// bir sayı göstermek kullanıcıyı ticari bir kararda yanıltırdı.
func (q *TrendyolCatalogQuery) LookupBarcodes(ctx context.Context,
	creds map[string]string, barcodes []string) (
	map[string]application.CatalogMatch, error) {

	ctx = ensureContext(ctx)
	if err := requireCreds("trendyol katalog", creds,
		"api_key", "api_secret", "supplier_id"); err != nil {
		return nil, err
	}

	supplier := strings.TrimSpace(creds["supplier_id"])
	out := map[string]application.CatalogMatch{}

	for _, raw := range barcodes {
		barcode := strings.TrimSpace(raw)
		if barcode == "" {
			continue
		}

		url := q.baseURL + fmt.Sprintf(tyProductByBarcodePath,
			supplier, barcode)
		req, err := tyRequest(ctx, http.MethodGet, url, creds)
		if err != nil {
			return nil, err
		}

		resp, err := q.client.Do(ctx, httpclient.Key{
			Source: domain.MarketplaceTrendyol,
			Seller: supplier,
		}, req)
		if err != nil {
			return nil, fmt.Errorf("trendyol katalog çağrısı: %w", err)
		}

		// BULUNAMADI HATA DEĞİL: 404 "bu barkod yok" cevabının kendisi.
		if resp.StatusCode == http.StatusNotFound {
			_ = resp.Body.Close()
			out[barcode] = application.CatalogMatch{
				Found: false,
				Note:  tyCatalogScopeNote,
			}
			continue
		}
		if resp.StatusCode >= 400 {
			message := readErrorBody(resp.Body)
			_ = resp.Body.Close()
			return nil, fmt.Errorf("trendyol katalog %d: %s",
				resp.StatusCode, message)
		}

		var decoded tyProductByBarcode
		err = json.NewDecoder(io.LimitReader(resp.Body, smallBodyLimit)).Decode(&decoded)
		_ = resp.Body.Close()
		if err != nil {
			return nil, fmt.Errorf(
				"trendyol katalog cevabı çözülemedi: %w", err)
		}

		note := tyCatalogScopeNote
		if decoded.ContentID != 0 {
			note = fmt.Sprintf(
				"Bu barkod mağazanızda zaten var ve %d numaralı Trendyol "+
					"içeriğine bağlı. Barkoda kanal son eki eklenirse o "+
					"sayfayla eşleşme kopar ve yeni bir sayfa açılır. %s",
				decoded.ContentID, tyCatalogScopeNote)
		}
		out[barcode] = application.CatalogMatch{
			Found: strings.TrimSpace(decoded.Barcode) != "" ||
				decoded.ContentID != 0,
			Note: note,
		}
	}

	return out, nil
}

// Describe, Trendyol'un alan kurallarını anlatır.
func (r *TrendyolRules) Describe() map[domain.ChannelField]string {
	return map[domain.ChannelField]string{
		domain.ChannelFieldBarcode: fmt.Sprintf(
			"Trendyol: barkod en fazla %d karakter. Ortadaki boşluklar "+
				"siliniyor; özel karakter olarak yalnız nokta, tire ve alt "+
				"tire kabul ediliyor. Satıcı kodu ekiyle gönderiliyor: %s.",
			tyBarcodeMax, tyBarcodeSuffix),
		domain.ChannelFieldMerchantSKU: fmt.Sprintf(
			"Trendyol: satıcı stok kodu en fazla %d karakter ve kanal "+
				"ekiyle gönderiliyor: %s.", tyStockCodeMax,
			tyBarcodeSuffix),
		domain.ChannelFieldListPrice: "Trendyol: piyasa satış fiyatı " +
			"indirimli fiyattan küçük olamaz.",
		domain.ChannelFieldSalePrice: "Trendyol: satış fiyatı virgüllü " +
			"iki hane ile gönderiliyor.",
		domain.ChannelFieldVATRate: "Trendyol: KDV oranı tam sayı " +
			"olarak gönderiliyor.",
		domain.ChannelFieldStock: fmt.Sprintf(
			"Trendyol: stok tam sayı ve en fazla %d. Fazlası bu sayıya "+
				"indiriliyor.", tyStockMax),
	}
}

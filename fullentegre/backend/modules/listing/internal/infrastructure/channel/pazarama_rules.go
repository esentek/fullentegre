// ROL:     DRIVEN ADAPTER
//          application/port.go'daki ChannelFieldRules, ChannelAttributeSource
//          ve ChannelCatalogQuery port'larını Pazarama için karşılar
//          (change 19 · 4. karar).
//
//          KANAL KURALI YALNIZ BURADA. Başlığın iki alana bölünmesi, grup
//          kodunun on karaktere sığması ve desinin yukarı yuvarlanması
//          masaüstünde değil burada yazıyor.
// KALIP:   Adapter (GoF, yapısal)

package channel

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/domain"
	"fullentegre/pkg/httpclient"
)

const (
	// pzBase, Pazarama iş ortağı API adresi.
	pzBase = "https://isortagimapi.pazarama.com"

	// pzTokenBase, jeton alınan adres. API adresinden AYRI bir alan adı.
	pzTokenBase = "https://isortagimgiris.pazarama.com"

	pzTokenPath = "/connect/token"

	// pzNameMax, `Name` alanının azami karakter sayısı.
	pzNameMax = 100

	// pzDisplayNameMax, `DisplayName` alanının azami karakter sayısı.
	pzDisplayNameMax = 250

	// pzGroupCodeMax, `GroupCode` alanının azami karakter sayısı.
	//
	// ON KARAKTER; domain grup kodunu zaten on karakter üretiyor
	// (domain.GroupCodeLength). Burada yalnız DOĞRULANIYOR: elle yazılmış
	// uzun bir kod kırpılsaydı ilk on karakteri aynı olan iki ayrı ürün
	// Pazarama'da TEK KARTTA birleşirdi.
	pzGroupCodeMax = 10

	// pzBarcodeMax, `Code` alanının azami karakter sayısı.
	pzBarcodeMax = 500

	// pzStockCodeMax, `StockCode` alanının azami karakter sayısı.
	pzStockCodeMax = 100

	// pzImageURLMax, görsel adresinin azami karakter sayısı.
	pzImageURLMax = 500

	// pzPriceDigits, fiyatın ondalık hane sayısı — decimal(18,2).
	pzPriceDigits = 2

	// pzBarcodeSuffix, barkoda eklenebilen kanal son eki.
	pzBarcodeSuffix = "_pa"

	// pzEmptyGUID, Pazarama'nın "değer yok" anlamında döndürdüğü kimlik.
	pzEmptyGUID = "00000000-0000-0000-0000-000000000000"
)

// PazaramaRules, Pazarama alan kuralları.
type PazaramaRules struct{}

func NewPazaramaRules() *PazaramaRules { return &PazaramaRules{} }

func (r *PazaramaRules) Channel() string { return domain.MarketplacePazarama }

// Apply, ortak değerleri Pazarama kuralından geçirir.
func (r *PazaramaRules) Apply(common domain.ChannelFieldValues, suffix bool) (
	domain.ChannelFieldValues, map[domain.ChannelField]string) {

	out := common
	reasons := map[domain.ChannelField]string{}

	// ── Barkod ────────────────────────────────────────────────────────
	barcode := withSuffix(strings.TrimSpace(common.Barcode),
		pzBarcodeSuffix, suffix)
	if trimmed, cut := truncateRunes(barcode, pzBarcodeMax); cut {
		barcode = trimmed
		reasons[domain.ChannelFieldBarcode] = fmt.Sprintf(
			"Pazarama barkodu en fazla %d karakter kabul ediyor; fazlası "+
				"kırpıldı.", pzBarcodeMax)
	}
	out.Barcode = barcode

	// ── Satıcı stok kodu ─────────────────────────────────────────────
	// KANAL EKİ SATICI KODUNA DA GİDİYOR: sipariş geldiğinde hangi
	// pazaryerinden geldiği stok kodundan okunuyor.
	sku, cut := truncateRunes(
		withSuffix(strings.TrimSpace(common.MerchantSKU),
			pzBarcodeSuffix, suffix),
		pzStockCodeMax)
	out.MerchantSKU = sku
	if cut {
		reasons[domain.ChannelFieldMerchantSKU] = fmt.Sprintf(
			"Pazarama stok kodunu en fazla %d karakter kabul ediyor; "+
				"fazlası kırpıldı.", pzStockCodeMax)
	}

	// ── Fiyat ─────────────────────────────────────────────────────────
	//
	// İKİ ONDALIK HANE: alan decimal(18,2); fazla hane gönderilirse
	// ekranda gördüğümüz fiyat ile kanaldaki ayrışır.
	if common.SalePrice != nil {
		rounded := roundMoney(*common.SalePrice, pzPriceDigits)
		if rounded != *common.SalePrice {
			out.SalePrice = moneyPtr(rounded)
			reasons[domain.ChannelFieldSalePrice] = fmt.Sprintf(
				"Pazarama fiyatı iki ondalık haneyle tutuyor; fiyat %s "+
					"olarak yuvarlandı.",
				formatMoney(rounded, pzPriceDigits, "."))
		}
	}
	if common.ListPrice != nil {
		rounded := roundMoney(*common.ListPrice, pzPriceDigits)
		if rounded != *common.ListPrice {
			out.ListPrice = moneyPtr(rounded)
			reasons[domain.ChannelFieldListPrice] = fmt.Sprintf(
				"Pazarama fiyatı iki ondalık haneyle tutuyor; indirimsiz "+
					"fiyat %s olarak yuvarlandı.",
				formatMoney(rounded, pzPriceDigits, "."))
		}
	}

	// LİSTE FİYATI SATIŞTAN KÜÇÜK OLAMAZ; küçükse satışa eşitleniyor.
	if out.ListPrice != nil && out.SalePrice != nil &&
		*out.ListPrice < *out.SalePrice {
		out.ListPrice = moneyPtr(*out.SalePrice)
		reasons[domain.ChannelFieldListPrice] =
			"Pazarama indirimsiz fiyatın satış fiyatından küçük olmasını " +
				"kabul etmiyor; indirimsiz fiyat satış fiyatına eşitlendi."
	}

	// ── KDV ───────────────────────────────────────────────────────────
	//
	// ORAN LİSTESİ KODA YAZILMIYOR: Pazarama alanı tam sayı diye
	// tanımlıyor ama hangi oranları kabul ettiğini belgelemiyor. Yalnız
	// tam sayı olmadığında uyarılıyor.
	if common.VATRate != nil {
		if _, whole := wholePercent(*common.VATRate); !whole {
			reasons[domain.ChannelFieldVATRate] =
				"Pazarama KDV oranını tam sayı olarak istiyor; kesirli " +
					"oran reddedilecek. Değer değiştirilmedi."
		}
	}

	// ── Stok ──────────────────────────────────────────────────────────
	//
	// TAVAN YOK (belgelenmemiş), alan tam sayı.
	if common.Stock != nil {
		stock, floored, _ := clampStock(*common.Stock, 0)
		out.Stock = quantityPtr(stock)
		if floored {
			reasons[domain.ChannelFieldStock] =
				"Pazarama stoğu tam sayı istiyor; küsurat aşağı yuvarlandı."
		}
	}

	return out, reasons
}

// PazaramaTitle, Pazarama'nın iki başlık alanı.
//
// BAŞLIK İKİ ALANA BÖLÜNÜYOR: `Name` kısa ad (100), `DisplayName` ön
// yüzde görünen ad (250). İkisi de zorunlu ve ikisinin sınırı farklı; tek
// alan gibi davranmak uzun başlığı gereksiz yere yüz karaktere indirirdi.
type PazaramaTitle struct {
	Name        string
	DisplayName string
}

// ApplyTitle, başlığı iki alana böler ve her birini kendi sınırına göre
// kırpar.
//
// İkinci dönüş değeri alan adına göre sebepler.
func (r *PazaramaRules) ApplyTitle(title string) (
	PazaramaTitle, map[string]string) {

	trimmed := strings.TrimSpace(title)
	reasons := map[string]string{}

	name, nameCut := truncateRunes(trimmed, pzNameMax)
	if nameCut {
		reasons["Name"] = fmt.Sprintf(
			"Pazarama `Name` alanını en fazla %d karakter kabul ediyor; "+
				"kısa ad kırpıldı. Ön yüzde görünen ad (`DisplayName`) "+
				"%d karaktere kadar tam gidiyor.",
			pzNameMax, pzDisplayNameMax)
	}

	display, displayCut := truncateRunes(trimmed, pzDisplayNameMax)
	if displayCut {
		reasons["DisplayName"] = fmt.Sprintf(
			"Pazarama `DisplayName` alanını en fazla %d karakter kabul "+
				"ediyor; fazlası kırpıldı.", pzDisplayNameMax)
	}

	return PazaramaTitle{Name: name, DisplayName: display}, reasons
}

// ValidateGroupCode, varyant grup kodunu DOĞRULAR — kırpmaz.
//
// KIRPILMIYOR: aynı grup kodu Pazarama'da aynı ürün kartı demek. Daha
// önce kullanılan sistem uzun kodu on karaktere kesiyordu; ilk on
// karakteri aynı olan iki ayrı ürün tek kartta birleşiyordu ve müşteri
// birbiriyle ilgisiz iki ürünü tek kartta seçenek olarak görüyordu.
func (r *PazaramaRules) ValidateGroupCode(code string) error {
	trimmed := strings.TrimSpace(code)
	if trimmed == "" {
		return fmt.Errorf("pazarama: varyant grup kodu zorunlu")
	}
	if runeLen(trimmed) > pzGroupCodeMax {
		return fmt.Errorf(
			"pazarama: varyant grup kodu en fazla %d karakter olabilir, "+
				"%d karakter verildi. Kod kırpılmıyor: ilk %d karakteri "+
				"aynı olan iki ürün Pazarama'da tek kartta birleşir",
			pzGroupCodeMax, runeLen(trimmed), pzGroupCodeMax)
	}
	return nil
}

// ApplyDesi, desiyi Pazarama'nın istediği tam sayıya çevirir.
//
// YUKARI YUVARLANIYOR. Aşağı yuvarlamak kargo bedelini eksik
// hesaplatıyor: 1,2 desi 1 gönderilirse kanal bir desilik ücret
// hesaplıyor, kargo firması iki desilik kesiyor ve fark satıcıda kalıyor.
func (r *PazaramaRules) ApplyDesi(desi domain.Quantity) (int64, string) {
	units := ceilUnits(desi)
	if unitsToQuantity(units) == desi {
		return units, ""
	}
	return units, fmt.Sprintf(
		"Pazarama desiyi tam sayı istiyor; %s desi yukarı yuvarlanarak %d "+
			"gönderiliyor. Aşağı yuvarlansaydı kargo bedeli eksik "+
			"hesaplanırdı.", desi.String(), units)
}

// FormatPrice, fiyatı Pazarama'nın istediği biçime çevirir: NOKTA
// ayırıcı, tam iki ondalık hane.
func (r *PazaramaRules) FormatPrice(m domain.Money) string {
	return formatMoney(m, pzPriceDigits, ".")
}

// pzTemplateFields, Pazarama aktarım şablonunun alanları.
//
// YALNIZ DESİ: Pazarama kargo firmasını ve depo adresini gönderimde
// istemiyor, teslimat tipleri panelden tanımlanıyor. Desi ise ZORUNLU
// ve TAM SAYI — küsuratlı değer reddediliyor.
var pzTemplateFields = []application.ChannelTemplateField{
	{
		Key: "desi", Label: "Desi",
		Kind: templateKindNumber, Required: true,
		Hint: "Ürünün kendi desisi boşsa bu değer gönderiliyor. Tam " +
			"sayı; küsurat yukarı yuvarlanıyor.",
	},
}

func (r *PazaramaRules) TemplateFields() []application.ChannelTemplateField {
	return pzTemplateFields
}

func (r *PazaramaRules) ValidateTemplate(fields map[string]string) error {
	return validateTemplate("Pazarama", fields, pzTemplateFields)
}

// ── Jeton ─────────────────────────────────────────────────────────────

// pzTokenResponse, jeton cevabı.
type pzTokenResponse struct {
	AccessToken string `json:"access_token"`
}

// pzToken, kimlik bilgileriyle erişim jetonu alır.
//
// JETON SAKLANMIYOR: öznitelik şeması ve katalog sorgusu seyrek
// çalışıyor; saklamak süresi dolmuş jetonu yönetmek demek olurdu.
//
// ANAHTAR ADLARI HESAP MODÜLÜNDEKİ ADLAR: client_id / client_secret
// (account/domain/platform.go). Eski kurulumlarda apiKey / apiSecret
// adıyla saklanmış kayıtlar da okunuyor; adı değişince bağlantı
// çalışmaz hâle gelmesin diye ikisi de kabul ediliyor.
func pzToken(ctx context.Context, client doer, tokenURL string,
	creds map[string]string) (string, error) {

	id := firstNonEmpty(creds["client_id"], creds["clientId"],
		creds["apiKey"])
	secret := firstNonEmpty(creds["client_secret"], creds["clientSecret"],
		creds["apiSecret"])
	if id == "" || secret == "" {
		return "", fmt.Errorf(
			"pazarama: kimlik eksik (client_id, client_secret)")
	}

	form := url.Values{}
	form.Set("grant_type", "client_credentials")
	form.Set("scope", "merchantgatewayapi.fullaccess")

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		tokenURL+pzTokenPath, strings.NewReader(form.Encode()))
	if err != nil {
		return "", fmt.Errorf("pazarama jeton isteği kurulamadı: %w", err)
	}
	req.SetBasicAuth(id, secret)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := client.Do(ctx, httpclient.Key{
		Source: domain.MarketplacePazarama,
	}, req)
	if err != nil {
		return "", fmt.Errorf("pazarama jeton çağrısı: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("pazarama jeton %d: %s", resp.StatusCode,
			readErrorBody(resp.Body))
	}

	var decoded pzTokenResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, smallBodyLimit)).Decode(&decoded); err != nil {
		return "", fmt.Errorf("pazarama jeton cevabı çözülemedi: %w", err)
	}
	if decoded.AccessToken == "" {
		return "", fmt.Errorf("pazarama jeton boş döndü")
	}
	return decoded.AccessToken, nil
}

// ── Öznitelik şeması ──────────────────────────────────────────────────

// pzAttributePath, kategori özellik listesi ucu.
const pzAttributePath = "/category/getCategoryWithAttributes"

// PazaramaAttributeSource, Pazarama kategori öznitelik şemasını okur.
type PazaramaAttributeSource struct {
	client   doer
	baseURL  string
	tokenURL string
}

func NewPazaramaAttributeSource(c doer) *PazaramaAttributeSource {
	return &PazaramaAttributeSource{
		client:   c,
		baseURL:  pzBase,
		tokenURL: pzTokenBase,
	}
}

// SetBaseURL, testte sahte sunucuya yönlendirmek için. Üretimde çağrılmaz.
func (s *PazaramaAttributeSource) SetBaseURL(u string) {
	s.baseURL = u
	s.tokenURL = u
}

func (s *PazaramaAttributeSource) Channel() string {
	return domain.MarketplacePazarama
}

func (s *PazaramaAttributeSource) NeedsCredentials() bool { return true }

// pzCategoryAttributes, öznitelik ucunun cevabı.
type pzCategoryAttributes struct {
	Data struct {
		Attributes []struct {
			ID              string `json:"id"`
			Name            string `json:"name"`
			IsVariantable   bool   `json:"isVariantable"`
			IsRequired      bool   `json:"isRequired"`
			AttributeValues []struct {
				ID    string `json:"id"`
				Value string `json:"value"`
			} `json:"attributeValues"`
		} `json:"attributes"`
	} `json:"data"`
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// FetchAttributes, kategorinin şemasını ve değer listelerini çeker.
//
// BAYRAK EŞLEMESİ:
//   - isRequired    -> zorunlu
//   - isVariantable -> varyant ekseni
//
// SERBEST METİN KAÇIŞI HİÇ YOK: Pazarama öznitelik değerini yalnız guid
// olarak alıyor. AllowsCustomValue bu yüzden hiçbir özniteliğe
// açılmıyor — değer listede bulunamazsa ürün bu kanala gönderilemiyor.
//
// AYRI KART AÇMA BAYRAĞI YOK (belgelenmemiş); SplitsCard işaretlenmiyor.
func (s *PazaramaAttributeSource) FetchAttributes(ctx context.Context,
	creds map[string]string, categoryExternalID string) (
	[]domain.ChannelAttribute, map[string][]domain.ChannelAttributeOption,
	error) {

	ctx = ensureContext(ctx)
	category := strings.TrimSpace(categoryExternalID)
	if category == "" {
		return nil, nil, fmt.Errorf("pazarama öznitelik: kategori boş")
	}

	token, err := pzToken(ctx, s.client, s.tokenURL, creds)
	if err != nil {
		return nil, nil, err
	}

	address := s.baseURL + pzAttributePath + "?Id=" + url.QueryEscape(category)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, nil, fmt.Errorf(
			"pazarama öznitelik isteği kurulamadı: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")

	resp, err := s.client.Do(ctx, httpclient.Key{
		Source: domain.MarketplacePazarama,
	}, req)
	if err != nil {
		return nil, nil, fmt.Errorf("pazarama öznitelik çağrısı: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 400 {
		return nil, nil, fmt.Errorf("pazarama öznitelik %d: %s",
			resp.StatusCode, readErrorBody(resp.Body))
	}

	var decoded pzCategoryAttributes
	if err := json.NewDecoder(io.LimitReader(resp.Body, schemaBodyLimit)).Decode(&decoded); err != nil {
		return nil, nil, fmt.Errorf(
			"pazarama öznitelik cevabı çözülemedi: %w", err)
	}
	// ZARF HATA TAŞIYOR: HTTP 200 dönerken success false olabiliyor.
	if !decoded.Success {
		return nil, nil, fmt.Errorf("pazarama öznitelik hatası: %s",
			strings.TrimSpace(decoded.Message))
	}

	attrs := make([]domain.ChannelAttribute, 0,
		len(decoded.Data.Attributes))
	options := map[string][]domain.ChannelAttributeOption{}

	for i, a := range decoded.Data.Attributes {
		id := strings.TrimSpace(a.ID)
		name := strings.TrimSpace(a.Name)
		if id == "" || id == pzEmptyGUID || name == "" {
			continue
		}
		attrs = append(attrs, domain.ChannelAttribute{
			Channel:             domain.MarketplacePazarama,
			CategoryExternalID:  category,
			AttributeExternalID: id,
			Name:                name,
			Required:            a.IsRequired,
			VariantAxis:         a.IsVariantable,
			AllowsCustomValue:   false,
			// SIRA CEVAPTAKİ SIRA: Pazarama ayrı bir sıra alanı
			// vermiyor.
			DisplayOrder: i,
		})

		values := make([]domain.ChannelAttributeOption, 0,
			len(a.AttributeValues))
		for _, v := range a.AttributeValues {
			valueID := strings.TrimSpace(v.ID)
			if valueID == "" || valueID == pzEmptyGUID {
				continue
			}
			values = append(values, domain.ChannelAttributeOption{
				ValueExternalID: valueID,
				ValueLabel:      strings.TrimSpace(v.Value),
			})
		}
		if len(values) > 0 {
			options[id] = values
		}
	}

	return attrs, options, nil
}

// ── Katalog barkod sorgusu ────────────────────────────────────────────

// pzCatalogPath, katalog ürün sorgusu ucu.
const pzCatalogPath = "/product/getProductTitleCodeSearch"

// pzCatalogOwnBarcodeCode, "bu barkod zaten sizin ürünlerinizde" cevabının
// kodu.
//
// BU CEVAP BAŞARISIZ GÖRÜNÜYOR AMA BİLGİ TAŞIYOR: success false ve
// messageCode CAT_133 dönüyor; hata sayılsaydı kullanıcı barkodun zaten
// kendi ürünlerinde olduğunu hiç öğrenemezdi.
const pzCatalogOwnBarcodeCode = "CAT_133"

// PazaramaCatalogQuery, barkodun Pazarama kataloğundaki durumunu sorar.
//
// GERÇEK KATALOG SORGUSU: dört kanaldan yalnız Pazarama kataloğunu
// barkodla sorgulayan belgelenmiş bir uç veriyor.
type PazaramaCatalogQuery struct {
	client   doer
	baseURL  string
	tokenURL string
}

func NewPazaramaCatalogQuery(c doer) *PazaramaCatalogQuery {
	return &PazaramaCatalogQuery{
		client:   c,
		baseURL:  pzBase,
		tokenURL: pzTokenBase,
	}
}

// SetBaseURL, testte sahte sunucuya yönlendirmek için. Üretimde çağrılmaz.
func (q *PazaramaCatalogQuery) SetBaseURL(u string) {
	q.baseURL = u
	q.tokenURL = u
}

func (q *PazaramaCatalogQuery) Channel() string {
	return domain.MarketplacePazarama
}

func (q *PazaramaCatalogQuery) NeedsCredentials() bool { return true }

// pzCatalogRequest, katalog sorgusunun gövdesi.
type pzCatalogRequest struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	Size     int    `json:"size"`
	Page     int    `json:"page"`
	SellerID string `json:"sellerId,omitempty"`
}

// pzCatalogResponse, katalog sorgusunun cevabı.
type pzCatalogResponse struct {
	Data *struct {
		Products []struct {
			ProductID string `json:"productId"`
			Name      string `json:"name"`
			Code      string `json:"code"`
			BrandName string `json:"brandName"`
		} `json:"products"`
	} `json:"data"`
	Success     bool   `json:"success"`
	MessageCode string `json:"messageCode"`
	UserMessage string `json:"userMessage"`
	Message     string `json:"message"`
}

// LookupBarcodes, barkodların katalogdaki durumunu verir.
//
// SATICI SAYISI DÖNMÜYOR: uç barkodu kaç satıcının sattığını vermiyor,
// yalnız katalog kaydını veriyor. SellerCount sıfır kalıyor; uydurma bir
// sayı ticari bir kararda kullanıcıyı yanıltırdı.
func (q *PazaramaCatalogQuery) LookupBarcodes(ctx context.Context,
	creds map[string]string, barcodes []string) (
	map[string]application.CatalogMatch, error) {

	ctx = ensureContext(ctx)
	token, err := pzToken(ctx, q.client, q.tokenURL, creds)
	if err != nil {
		return nil, err
	}

	out := map[string]application.CatalogMatch{}
	for _, raw := range barcodes {
		barcode := strings.TrimSpace(raw)
		if barcode == "" {
			continue
		}
		match, err := q.lookupOne(ctx, token, creds, barcode)
		if err != nil {
			return nil, err
		}
		out[barcode] = match
	}
	return out, nil
}

// lookupOne, tek bir barkodu sorar.
func (q *PazaramaCatalogQuery) lookupOne(ctx context.Context, token string,
	creds map[string]string, barcode string) (
	application.CatalogMatch, error) {

	body, err := json.Marshal(pzCatalogRequest{
		Code:     barcode,
		Size:     10,
		Page:     1,
		SellerID: firstNonEmpty(creds["seller_id"], creds["sellerId"]),
	})
	if err != nil {
		return application.CatalogMatch{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		q.baseURL+pzCatalogPath, strings.NewReader(string(body)))
	if err != nil {
		return application.CatalogMatch{}, fmt.Errorf(
			"pazarama katalog isteği kurulamadı: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := q.client.Do(ctx, httpclient.Key{
		Source: domain.MarketplacePazarama,
	}, req)
	if err != nil {
		return application.CatalogMatch{}, fmt.Errorf(
			"pazarama katalog çağrısı: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 400 {
		return application.CatalogMatch{}, fmt.Errorf(
			"pazarama katalog %d: %s", resp.StatusCode,
			readErrorBody(resp.Body))
	}

	var decoded pzCatalogResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, smallBodyLimit)).Decode(&decoded); err != nil {
		return application.CatalogMatch{}, fmt.Errorf(
			"pazarama katalog cevabı çözülemedi: %w", err)
	}

	// BARKOD ZATEN BİZİM ÜRÜNLERİMİZDE: uç bunu başarısızlık gibi
	// döndürüyor ama kullanıcının bilmesi gereken bilgi bu.
	if decoded.MessageCode == pzCatalogOwnBarcodeCode {
		return application.CatalogMatch{
			Found: true,
			Note: firstNonEmpty(decoded.UserMessage, decoded.Message,
				"Bu barkod Pazarama'daki ürünleriniz arasında zaten var."),
		}, nil
	}

	if decoded.Data == nil || len(decoded.Data.Products) == 0 {
		return application.CatalogMatch{Found: false}, nil
	}

	first := decoded.Data.Products[0]
	return application.CatalogMatch{
		Found: true,
		Note: fmt.Sprintf(
			"Bu barkod Pazarama kataloğunda \"%s\" adıyla zaten var "+
				"(marka: %s). Barkoda kanal son eki eklenirse o sayfayla "+
				"eşleşme kopar ve yeni bir sayfa açılır.",
			strings.TrimSpace(first.Name), strings.TrimSpace(first.BrandName)),
	}, nil
}

// FormatStock, stoğu Pazarama'nın istediği tam sayıya çevirir.
func (r *PazaramaRules) FormatStock(q domain.Quantity) int64 {
	return floorUnits(q)
}

// Describe, Pazarama'nın alan kurallarını anlatır.
func (r *PazaramaRules) Describe() map[domain.ChannelField]string {
	return map[domain.ChannelField]string{
		domain.ChannelFieldBarcode: fmt.Sprintf(
			"Pazarama: barkod en fazla %d karakter ve satıcı kodu ekiyle "+
				"gönderiliyor: %s.", pzBarcodeMax, pzBarcodeSuffix),
		domain.ChannelFieldMerchantSKU: fmt.Sprintf(
			"Pazarama: satıcı stok kodu en fazla %d karakter ve kanal "+
				"ekiyle gönderiliyor: %s.", pzStockCodeMax,
			pzBarcodeSuffix),
		domain.ChannelFieldListPrice: "Pazarama: piyasa fiyatı indirimli " +
			"fiyattan küçük olamaz.",
		domain.ChannelFieldSalePrice: fmt.Sprintf(
			"Pazarama: fiyat %d ondalık haneye yuvarlanıyor.",
			pzPriceDigits),
		domain.ChannelFieldVATRate: "Pazarama: KDV oranı tam sayı olarak " +
			"gönderiliyor.",
		domain.ChannelFieldStock: "Pazarama: stok tam sayı olarak " +
			"gönderiliyor.",
	}
}

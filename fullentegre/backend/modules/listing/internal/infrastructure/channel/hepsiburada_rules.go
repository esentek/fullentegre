// ROL:     DRIVEN ADAPTER
//          application/port.go'daki ChannelFieldRules, ChannelAttributeSource
//          ve ChannelCatalogQuery port'larını Hepsiburada için karşılar
//          (change 19 · 4. karar).
//
//          KANAL KURALI YALNIZ BURADA. Barkodun on üç haneye
//          tamamlanması, satıcı kodunun büyük harfe çevrilmesi ve
//          indirimsiz fiyatın hiç gönderilmemesi masaüstünde DEĞİL burada
//          yazıyor.
// KALIP:   Adapter (GoF, yapısal)

package channel

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/domain"
	"fullentegre/pkg/httpclient"
)

const (
	// hbBase, Hepsiburada ürün yönetimi adresi.
	hbBase = "https://mpop.hepsiburada.com"

	// hbStockCodeSuffix, satıcı stok koduna eklenen kanal son eki.
	// Barkoda EKLENMİYOR: barkod on üç hane olmak zorunda.
	hbStockCodeSuffix = "_hb"

	// hbBarcodeLength, barkodun gönderileceği hane sayısı.
	//
	// Hepsiburada barkodu EAN13 olarak tanımlıyor: on üç hane.
	hbBarcodeLength = 13

	// hbPriceDigits, fiyatın virgülden sonraki azami hane sayısı.
	hbPriceDigits = 2

	// hbImageMax, azami görsel sayısı (Image1..Image10).
	hbImageMax = 10
)

// hbImageExtensions, kabul edilen görsel uzantıları.
//
// Belge açıkça "yalnızca png/jpg, GIF vb. kabul edilmez" diyor.
var hbImageExtensions = []string{".png", ".jpg", ".jpeg"}

// HepsiburadaRules, Hepsiburada alan kuralları.
type HepsiburadaRules struct{}

func NewHepsiburadaRules() *HepsiburadaRules { return &HepsiburadaRules{} }

func (r *HepsiburadaRules) Channel() string {
	return domain.MarketplaceHepsiburada
}

// Apply, ortak değerleri Hepsiburada kuralından geçirir.
func (r *HepsiburadaRules) Apply(common domain.ChannelFieldValues,
	suffix bool) (domain.ChannelFieldValues,
	map[domain.ChannelField]string) {

	out := common
	reasons := map[domain.ChannelField]string{}

	// ── Barkod ────────────────────────────────────────────────────────
	//
	// ON ÜÇ HANEYE NORMALLEŞTİRME BİZİM KURALIMIZ, KANALIN DEĞİL.
	// Hepsiburada barkodu EAN13 olarak tanımlıyor ama kısa barkodu ne
	// yaptığını belgelemiyor. Biz sola sıfır dolduruyoruz çünkü EAN13'te
	// baştaki sıfır barkodun değerini değiştirmiyor; doldurmazsak kanal
	// barkodu geçersiz sayıp ürünü eksik bilgi statüsünde bırakıyor ve
	// bunu ancak panelde görüyoruz.
	//
	// SEBEP METNİ KULLANICIYA DÖNÜYOR: değerin neden değiştiği ekranda
	// yazıyor, sessizce değişmiyor.
	barcode := stripAllSpaces(strings.TrimSpace(common.Barcode))

	// SON EK BU KANALDA UYGULANMIYOR. On üç haneye tamamlanan bir barkoda
	// "_HB" eklenirse hane sayısı bozulur ve normalleştirmenin kendisi
	// anlamsız hâle gelir. Son ekin amacı ortak katalog eşleşmesini
	// bozmak; Hepsiburada'nın barkod eşleşmesi zaten on üç hane üzerinden
	// yürüyor.
	suffixSkipped := suffix && barcode != ""

	if barcode != "" {
		switch {
		case !allDigits(barcode):
			// RAKAM DIŞI KARAKTER VARSA DOKUNULMUYOR: sıfır doldurmak da
			// kırpmak da barkodu bizim yeniden yazmamız olurdu.
			// Hepsiburada'nın döndüğü doğrulama mesajı kullanıcıya
			// gösterilecek.
			reasons[domain.ChannelFieldBarcode] =
				"Hepsiburada barkodu on üç haneli rakam (EAN13) olarak " +
					"bekliyor. Barkodda rakam dışı karakter olduğu için " +
					"değer değiştirilmedi; kanal reddederse mesajı burada " +
					"görünecek."
		case len(barcode) < hbBarcodeLength:
			padded := padLeftZeros(barcode, hbBarcodeLength)
			reasons[domain.ChannelFieldBarcode] = fmt.Sprintf(
				"Hepsiburada barkodu %d haneli bekliyor. Barkod %d haneli "+
					"olduğu için soluna sıfır eklenerek %s yapıldı; "+
					"baştaki sıfır barkodun değerini değiştirmiyor.",
				hbBarcodeLength, len(barcode), padded)
			barcode = padded
		case len(barcode) > hbBarcodeLength:
			cut := barcode[:hbBarcodeLength]
			reasons[domain.ChannelFieldBarcode] = fmt.Sprintf(
				"Hepsiburada barkodu %d haneli bekliyor. Barkod %d haneli "+
					"olduğu için baştan %d hanesi alındı (%s). Bu bizim "+
					"kuralımız; doğrusu buysa barkodu elle yazın.",
				hbBarcodeLength, len(barcode), hbBarcodeLength, cut)
			barcode = cut
		}
	}
	if suffixSkipped {
		reasons[domain.ChannelFieldBarcode] = strings.TrimSpace(
			reasons[domain.ChannelFieldBarcode] + " Kanal son eki " +
				"eklenmedi: Hepsiburada barkodu on üç hane bekliyor ve " +
				"son ek hane sayısını bozuyor.")
	}
	out.Barcode = barcode

	// ── Satıcı stok kodu ─────────────────────────────────────────────
	//
	// BÜYÜK HARF + BOŞLUKSUZ. Hepsiburada küçük harfli kodu kendisi
	// büyük harfe çeviriyor. Biz çevirmezsek bizdeki kod ile kanaldaki
	// kod ayrışır ve stok/fiyat güncellemeleri ürünü bulamaz.
	// KANAL EKİ SATICI KODUNA GİDİYOR, BARKODA GİTMİYOR: barkod on üç
	// hane olmak zorunda ve ek haneyi bozuyor. Sipariş geldiğinde hangi
	// pazaryerinden geldiği stok kodundan okunuyor.
	sku := upperNoSpace(withSuffix(common.MerchantSKU,
		hbStockCodeSuffix, suffix))
	if sku != upperNoSpace(common.MerchantSKU) ||
		sku != strings.TrimSpace(common.MerchantSKU) {
		reasons[domain.ChannelFieldMerchantSKU] =
			"Hepsiburada satıcı stok kodunu büyük harfe çevirip " +
				"boşluklarını siliyor. Kod burada da çevriliyor; yoksa " +
				"bizdeki kod ile kanaldaki kod ayrışır ve sonraki " +
				"güncellemeler ürünü bulamaz."
	}
	out.MerchantSKU = sku

	// ── İndirimsiz fiyat ─────────────────────────────────────────────
	//
	// HEPSİBURADA'DA LİSTE FİYATI KAVRAMI YOK: tek fiyat gönderiliyor.
	// Alan boşaltılıyor ki kullanıcı girdiği indirimsiz fiyatın gittiğini
	// sanmasın.
	if common.ListPrice != nil {
		out.ListPrice = nil
		reasons[domain.ChannelFieldListPrice] =
			"Hepsiburada'da indirimsiz (üstü çizili) fiyat kavramı yok; " +
				"tek fiyat gönderiliyor. Girilen indirimsiz fiyat bu " +
				"kanala gitmiyor."
	}

	// ── Satış fiyatı ──────────────────────────────────────────────────
	//
	// VİRGÜLDEN SONRA EN FAZLA İKİ HANE. Fazla hane "değer uygun formatta
	// değildir" uyarısına düşüyor ve ürün SIFIR FİYAT SIFIR STOKLA satışa
	// hazır hâle geliyor — reddedilmiyor, bu yüzden fark edilmiyor.
	if common.SalePrice != nil {
		rounded := roundMoney(*common.SalePrice, hbPriceDigits)
		if rounded != *common.SalePrice {
			out.SalePrice = moneyPtr(rounded)
			reasons[domain.ChannelFieldSalePrice] = fmt.Sprintf(
				"Hepsiburada fiyatı virgüllü metin olarak ve virgülden "+
					"sonra en fazla %d haneyle istiyor; fiyat %s olarak "+
					"yuvarlandı.", hbPriceDigits,
				formatMoney(rounded, hbPriceDigits, ","))
		}
	}

	// KDV SINIRI YOK: Hepsiburada kabul ettiği oranları belgelemiyor.
	// BELGELENMEMİŞ SINIR KODA YAZILMIYOR; kanalın döndüğü doğrulama
	// mesajı kullanıcıya olduğu gibi gösterilecek.

	// ── Stok ──────────────────────────────────────────────────────────
	//
	// TAVAN YOK (belgelenmemiş), yalnız tam sayıya indiriliyor: alan
	// metin olarak gidiyor ama adet anlamında.
	if common.Stock != nil {
		stock, floored, _ := clampStock(*common.Stock, 0)
		out.Stock = quantityPtr(stock)
		if floored {
			reasons[domain.ChannelFieldStock] =
				"Hepsiburada stoğu tam sayı adet olarak istiyor; küsurat " +
					"aşağı yuvarlandı."
		}
	}

	return out, reasons
}

// FormatPrice, fiyatı Hepsiburada'nın istediği biçime çevirir: VİRGÜLLÜ
// METİN, tam iki ondalık hane ("130,50").
//
// NEDEN TAM İKİ HANE: "130,5" gönderildiğinde kanal biçimi uygun saymıyor
// ve ürünü sıfır fiyatla açıyor.
func (r *HepsiburadaRules) FormatPrice(m domain.Money) string {
	return formatMoney(m, hbPriceDigits, ",")
}

// ApplyTitle, başlığı olduğu gibi bırakır.
//
// BAŞLIK SINIRI BELGELENMEMİŞ. Uydurma bir sınırla kırpmak, kullanıcının
// yazdığından başkasının gitmesi demek olurdu; kanal uzun bulursa kendi
// doğrulama mesajını döndürüyor ve o mesaj kullanıcıya gösteriliyor.
func (r *HepsiburadaRules) ApplyTitle(title string) (string, string) {
	return strings.TrimSpace(title), ""
}

// hbTemplateFields, Hepsiburada aktarım şablonunun alanları.
//
// ÜÇ KARGO FİRMASI: Hepsiburada listelemede en fazla üç kargo firması
// taşıyor ve yalnız özel kargo (HepsiJet, Horoz, Borusan) seçilirse
// yanında standart bir firma şart — yoksa güncelleme
// MissingStandardCargoCompany ile düşüyor. Bu yüzden ikinci ve üçüncü
// kutu duruyor ama zorunlu değil.
//
// GARANTİ SÜRESİ YALNIZ BU KANALDA: dört pazaryeri içinde garanti
// süresini ürün gövdesinde isteyen tek kanal Hepsiburada. Kanal onu iki
// serviste iki ayrı adla taşıyor (oluşturmada GarantiSuresi,
// güncellemede warrantyPeriod); şablonda tek alan duruyor, eşleme
// gönderim kodunun işi.
var hbTemplateFields = []application.ChannelTemplateField{
	{
		Key: "cargo_company_1", Label: "Kargo Firması",
		Kind: templateKindText, Required: true,
		Hint: "Merchant panelindeki kargo firması adı (örnek: Yurtiçi " +
			"Kargo, Aras Kargo, HepsiJet).",
	},
	{
		Key: "cargo_company_2", Label: "Kargo Firması 2",
		Kind: templateKindText,
		Hint: "Yalnız HepsiJet/Horoz/Borusan seçilirse yanına standart " +
			"bir kargo firması da gerekiyor; o firma buraya yazılır.",
	},
	{
		Key: "cargo_company_3", Label: "Kargo Firması 3",
		Kind: templateKindText,
		Hint: "Üçüncü kargo firması. Boş bırakılabilir.",
	},
	{
		Key: "shipping_address_label", Label: "Gönderim Adresi Etiketi",
		Kind: templateKindText, Required: true,
		Hint: "Merchant panelinde tanımlı gönderim adresinin etiketi. " +
			"Bu etiket pazaryeri panelinden alınır; birebir aynı " +
			"yazılmalı.",
	},
	{
		Key: "claim_address_label", Label: "İade Adresi Etiketi",
		Kind: templateKindText,
		Hint: "Merchant panelinde tanımlı iade adresinin etiketi. Boş " +
			"bırakılırsa gönderim adresi iade için de kullanılıyor.",
	},
	{
		Key: "warranty_period", Label: "Garanti Süresi (ay)",
		Kind: templateKindNumber, Required: true,
		Hint: "AY cinsinden tam sayı. İki yıllık garanti için 24.",
	},
	{
		Key: "dispatch_time", Label: "Kargoya Veriliş Süresi (gün)",
		Kind: templateKindNumber, Required: true,
		Hint: "Siparişin kargoya verilmesi için gereken gün sayısı.",
	},
	{
		Key: "desi", Label: "Desi",
		Kind: templateKindNumber, Required: true,
		Hint: "Ürünün kargo desisi. Hepsiburada alanı ürün yüklemede " +
			"kg adıyla taşıyor.",
	},
}

func (r *HepsiburadaRules) TemplateFields() []application.ChannelTemplateField {
	return hbTemplateFields
}

func (r *HepsiburadaRules) ValidateTemplate(fields map[string]string) error {
	return validateTemplate("Hepsiburada", fields, hbTemplateFields)
}

// ── Öznitelik şeması ──────────────────────────────────────────────────

const (
	// hbAttributesPath, kategori özellik listesi ucu.
	hbAttributesPath = "/product/api/categories/%s/attributes"

	// hbAttributeValuesPath, bir özelliğin değer listesi ucu.
	hbAttributeValuesPath = "/product/api/categories/%s/attribute/%s/values"

	// hbValuePageSize, değer listesi sayfa boyutu. Belge üst sınırı bin
	// diyor ve sayfalamayı zorunlu tutuyor.
	hbValuePageSize = 1000

	// hbAttributeTypeEnum, listeden seçilen özellik türü.
	hbAttributeTypeEnum = "enum"
)

// HepsiburadaAttributeSource, Hepsiburada kategori öznitelik şemasını okur.
type HepsiburadaAttributeSource struct {
	client  doer
	baseURL string
}

func NewHepsiburadaAttributeSource(c doer) *HepsiburadaAttributeSource {
	return &HepsiburadaAttributeSource{client: c, baseURL: hbBase}
}

// SetBaseURL, testte sahte sunucuya yönlendirmek için. Üretimde çağrılmaz.
func (s *HepsiburadaAttributeSource) SetBaseURL(u string) { s.baseURL = u }

func (s *HepsiburadaAttributeSource) Channel() string {
	return domain.MarketplaceHepsiburada
}

func (s *HepsiburadaAttributeSource) NeedsCredentials() bool { return true }

// hbUrundenGelenler, ürün formunun ZATEN doldurduğu Hepsiburada
// özniteliklerinin kimlikleri.
//
// Hepsiburada kategori öznitelik ucu kendi TEMEL ALANLARINI da
// döndürüyor (baseAttributes grubu): barkod, satıcı stok kodu, ürün
// adı, marka, KDV, fiyat, stok, görseller. Bunların hepsi ürün ve
// varyant formunda zaten var; kategori özniteliği olarak ikinci kez
// sorulduklarında aynı değer iki yere yazılıyor ve ikisi sapıyordu.
//
// GRUP ADINA GÜVENİLMİYOR, KİMLİK LİSTESİ TUTULUYOR: uç eski sürümde
// hepsini tek `attributes` listesinde döndürüyor, o zaman grup bilgisi
// hiç gelmiyor. Ayrıca temel grupta ürün formunda OLMAYAN alanlar da
// var (Garanti Süresi, Desi); onlar sorulmaya devam ediyor.
var hbUrundenGelenler = map[string]bool{
	"merchantSku":    true,
	"VaryantGroupID": true,
	"UrunAdi":        true,
	"UrunAciklamasi": true,
	"Barcode":        true,
	"Marka":          true,
	"tax_vat_rate":   true,
	"price":          true,
	"stock":          true,
	"Image1":         true,
	"Image2":         true,
	"Image3":         true,
	"Image4":         true,
	"Image5":         true,
	"Image6":         true,
	"Image7":         true,
	"Image8":         true,
	"Image9":         true,
	"Image10":        true,
}

// hbAttribute, cevaptaki tek özellik kaydı.
type hbAttribute struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Mandatory  bool   `json:"mandatory"`
	Type       string `json:"type"`
	MultiValue bool   `json:"multiValue"`
}

// hbAttributeGroups, cevabın `data` alanı.
//
// ÜÇ LİSTE BİRDEN OKUNUYOR: uç sürüme göre özellikleri ya tek `attributes`
// listesinde ya da `baseAttributes` / `variantAttributes` olarak ayrı
// gruplarda döndürüyor. VARYANT EKSENİ YALNIZ variantAttributes
// grubundan geliyor — Hepsiburada özellik kaydının içinde "bu varyant
// yapar" diye bir bayrak vermiyor, grubun kendisi bunu söylüyor.
type hbAttributeGroups struct {
	Attributes        []hbAttribute `json:"attributes"`
	BaseAttributes    []hbAttribute `json:"baseAttributes"`
	VariantAttributes []hbAttribute `json:"variantAttributes"`
}

// hbEnvelope, Hepsiburada cevap zarfı.
type hbEnvelope struct {
	Success bool            `json:"success"`
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

// hbAttributeValue, bir özelliğin değeri.
type hbAttributeValue struct {
	ID    string `json:"id"`
	Value string `json:"value"`
}

// FetchAttributes, kategorinin şemasını ve değer listelerini çeker.
//
// BAYRAK EŞLEMESİ:
//   - mandatory           -> zorunlu
//   - variantAttributes   -> varyant ekseni (grup bilgisi)
//   - type == "String"    -> serbest metin
//   - multiValue          -> birden çok değer
//
// AYRI KART AÇMA BAYRAĞI YOK: Hepsiburada hangi özelliğin ayrı ürün kartı
// açtığını belgelemiyor, bu yüzden SplitsCard hiçbir özellikte
// işaretlenmiyor. Uydurulsaydı ekran olmayan bir uyarı gösterirdi.
func (s *HepsiburadaAttributeSource) FetchAttributes(ctx context.Context,
	creds map[string]string, categoryExternalID string) (
	[]domain.ChannelAttribute, map[string][]domain.ChannelAttributeOption,
	error) {

	ctx = ensureContext(ctx)
	if err := requireCreds("hepsiburada öznitelik", creds,
		"username", "password"); err != nil {
		return nil, nil, err
	}
	category, err := numericCategoryID("hepsiburada öznitelik", categoryExternalID)
	if err != nil {
		return nil, nil, err
	}

	url := s.baseURL + fmt.Sprintf(hbAttributesPath, category) + "?version=2"
	data, err := s.get(ctx, creds, url)
	if err != nil {
		return nil, nil, err
	}

	groups, err := hbDecodeGroups(data)
	if err != nil {
		return nil, nil, err
	}

	attrs := make([]domain.ChannelAttribute, 0)
	options := map[string][]domain.ChannelAttributeOption{}
	order := 0

	add := func(list []hbAttribute, variantAxis bool) error {
		for _, a := range list {
			id := strings.TrimSpace(a.ID)
			name := strings.TrimSpace(a.Name)
			if id == "" || name == "" {
				continue
			}
			freeText := !strings.EqualFold(a.Type, hbAttributeTypeEnum)
			attrs = append(attrs, domain.ChannelAttribute{
				Channel:              domain.MarketplaceHepsiburada,
				CategoryExternalID:   category,
				AttributeExternalID:  id,
				Name:                 name,
				Required:             a.Mandatory,
				VariantAxis:          variantAxis,
				AllowsCustomValue:    freeText,
				AllowsMultipleValues: a.MultiValue,
				SuppliedByProduct:    hbUrundenGelenler[id],
				DisplayOrder:         order,
			})
			order++

			// DEĞER LİSTESİ YALNIZ ENUM İÇİN ÇEKİLİYOR: serbest metin
			// özelliğinde uç "özellik enum değer değil" hatası dönüyor.
			if freeText {
				continue
			}
			values, err := s.fetchValues(ctx, creds, category, id)
			if err != nil {
				return err
			}
			if len(values) > 0 {
				options[id] = values
			}
		}
		return nil
	}

	if err := add(groups.Attributes, false); err != nil {
		return nil, nil, err
	}
	if err := add(groups.BaseAttributes, false); err != nil {
		return nil, nil, err
	}
	if err := add(groups.VariantAttributes, true); err != nil {
		return nil, nil, err
	}

	return attrs, options, nil
}

// hbDecodeGroups, `data` alanını çözer.
//
// İKİ ŞEKİL DE KABUL EDİLİYOR: nesne (gruplu) ya da doğrudan dizi. Uç
// sürüme göre ikisinden birini döndürüyor ve tek şekil beklemek,
// sürümün değiştiği gün bütün formu boş bırakırdı.
func hbDecodeGroups(data json.RawMessage) (hbAttributeGroups, error) {
	var groups hbAttributeGroups
	if err := json.Unmarshal(data, &groups); err == nil {
		return groups, nil
	}
	var list []hbAttribute
	if err := json.Unmarshal(data, &list); err != nil {
		return groups, fmt.Errorf(
			"hepsiburada öznitelik cevabı çözülemedi: %w", err)
	}
	groups.Attributes = list
	return groups, nil
}

// fetchValues, bir özelliğin değer listesini sayfa sayfa çeker.
func (s *HepsiburadaAttributeSource) fetchValues(ctx context.Context,
	creds map[string]string, category, attributeID string) (
	[]domain.ChannelAttributeOption, error) {

	var out []domain.ChannelAttributeOption
	for page := 0; page < maxOptionPages; page++ {
		url := fmt.Sprintf("%s%s?version=5&page=%d&size=%d", s.baseURL,
			fmt.Sprintf(hbAttributeValuesPath, url.PathEscape(category),
				url.PathEscape(attributeID)),
			page, hbValuePageSize)

		data, err := s.get(ctx, creds, url)
		if err != nil {
			return nil, err
		}
		var values []hbAttributeValue
		if err := json.Unmarshal(data, &values); err != nil {
			return nil, fmt.Errorf(
				"hepsiburada öznitelik değeri çözülemedi: %w", err)
		}
		if len(values) == 0 {
			break
		}
		for _, v := range values {
			if strings.TrimSpace(v.ID) == "" {
				continue
			}
			out = append(out, domain.ChannelAttributeOption{
				ValueExternalID: strings.TrimSpace(v.ID),
				ValueLabel:      strings.TrimSpace(v.Value),
			})
		}
		if len(values) < hbValuePageSize {
			break
		}
	}
	return out, nil
}

// get, Hepsiburada'ya kimlikli bir GET atar ve zarfın `data` alanını verir.
func (s *HepsiburadaAttributeSource) get(ctx context.Context,
	creds map[string]string, url string) (json.RawMessage, error) {

	req, err := hbRequest(ctx, http.MethodGet, url, creds)
	if err != nil {
		return nil, err
	}

	resp, err := s.client.Do(ctx, httpclient.Key{
		Source: domain.MarketplaceHepsiburada,
		Seller: strings.TrimSpace(creds["store_id"]),
	}, req)
	if err != nil {
		return nil, fmt.Errorf("hepsiburada öznitelik çağrısı: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("hepsiburada öznitelik %d: %s",
			resp.StatusCode, readErrorBody(resp.Body))
	}

	var envelope hbEnvelope
	if err := json.NewDecoder(io.LimitReader(resp.Body, schemaBodyLimit)).Decode(&envelope); err != nil {
		return nil, fmt.Errorf(
			"hepsiburada öznitelik cevabı çözülemedi: %w", err)
	}
	// ZARFIN KENDİSİ HATA TAŞIYOR: HTTP 200 dönerken code sıfırdan farklı
	// olabiliyor. Yalnız durum koduna bakmak hatayı boş şema olarak
	// gösterirdi.
	if envelope.Code != 0 {
		return nil, fmt.Errorf("hepsiburada öznitelik hatası %d: %s",
			envelope.Code, strings.TrimSpace(envelope.Message))
	}
	return envelope.Data, nil
}

// hbRequest, Hepsiburada'nın istediği başlıklarla istek kurar.
//
// USER-AGENT ZORUNLU ve entegratörü tanımlıyor; eksikse 403 dönüyor.
// Anahtar adı integrator_name — hesap doğrulayıcısı da aynısını
// kullanıyor. Boşsa kullanıcı adı gönderiliyor: kendi hesabına bağlanan
// satıcıda ikisi aynı.
func hbRequest(ctx context.Context, method, url string,
	creds map[string]string) (*http.Request, error) {

	req, err := http.NewRequestWithContext(ctx, method, url, nil)
	if err != nil {
		return nil, fmt.Errorf("hepsiburada isteği kurulamadı: %w", err)
	}
	username := strings.TrimSpace(creds["username"])
	req.SetBasicAuth(username, creds["password"])
	req.Header.Set("User-Agent",
		firstNonEmpty(creds["integrator_name"], username))
	req.Header.Set("Accept", "application/json")
	return req, nil
}

// ── Katalog barkod sorgusu ────────────────────────────────────────────

// HepsiburadaCatalogQuery, barkod katalog sorgusunu karşılar.
//
// UÇ YOK. Hepsiburada'nın kataloğunu barkodla sorgulayan belgelenmiş bir
// servis bulunmuyor: hızlı listeleme servisi katalogda olan ürünü
// yüklüyor ama "bu barkod katalogda var mı" sorusunu cevaplayan bir uç
// vermiyor. UYDURMA UÇ YAZILMIYOR; sorgu her barkod için "bilinmiyor"
// diyor ve sebebini yazıyor.
type HepsiburadaCatalogQuery struct{}

func NewHepsiburadaCatalogQuery() *HepsiburadaCatalogQuery {
	return &HepsiburadaCatalogQuery{}
}

func (q *HepsiburadaCatalogQuery) Channel() string {
	return domain.MarketplaceHepsiburada
}

// NeedsCredentials, çağrı yapılmadığı için false.
func (q *HepsiburadaCatalogQuery) NeedsCredentials() bool { return false }

// hbCatalogNote, kullanıcıya gösterilen sebep.
const hbCatalogNote = "Hepsiburada kataloğunda barkod sorgulayan " +
	"belgelenmiş bir servis yok; bu kanalda barkodun katalogda olup " +
	"olmadığı gönderimden önce bilinemiyor."

// LookupBarcodes, her barkod için bulunamadı ve sebebini verir.
func (q *HepsiburadaCatalogQuery) LookupBarcodes(_ context.Context,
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
			Note:  hbCatalogNote,
		}
	}
	return out, nil
}

// FormatStock, stoğu Hepsiburada'nın istediği biçime çevirir.
//
// STOK METİN ALANINDA GİDİYOR ama adet anlamında; dönüşüm burada duruyor
// ki gönderim adaptörü kuralı kendi içinde yeniden yazmasın.
func (r *HepsiburadaRules) FormatStock(q domain.Quantity) string {
	return strconv.FormatInt(floorUnits(q), 10)
}

// Describe, Hepsiburada'nın alan kurallarını anlatır.
func (r *HepsiburadaRules) Describe() map[domain.ChannelField]string {
	return map[domain.ChannelField]string{
		domain.ChannelFieldBarcode: fmt.Sprintf(
			"Hepsiburada: barkod %d hane olmak zorunda. Kısa barkodun "+
				"başına sıfır ekleniyor.", hbBarcodeLength),
		domain.ChannelFieldMerchantSKU: "Hepsiburada: satıcı stok kodu " +
			"büyük harfe çevriliyor, boşlukları siliniyor ve kanal " +
			"ekiyle gönderiliyor: " + hbStockCodeSuffix + ".",
		domain.ChannelFieldListPrice: "Hepsiburada: piyasa fiyatı " +
			"indirimli fiyattan küçük olamaz.",
		domain.ChannelFieldSalePrice: fmt.Sprintf(
			"Hepsiburada: fiyat %d ondalık haneye yuvarlanıyor.",
			hbPriceDigits),
		domain.ChannelFieldVATRate: "Hepsiburada: KDV oranı tam sayı " +
			"olarak gönderiliyor.",
		domain.ChannelFieldStock: "Hepsiburada: stok tam sayı olarak " +
			"gönderiliyor.",
	}
}

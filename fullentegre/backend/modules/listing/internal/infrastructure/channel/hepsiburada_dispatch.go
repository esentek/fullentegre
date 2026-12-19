// ROL:     DRIVEN ADAPTER
//          Hepsiburada ürün gönderimi: gönder, sonucu sor, ilanın
//          durumunu sor, izin matrisi, statü eşlemesi
//          (change 20 · 5.5–5.9).
// KALIP:   Adapter (GoF, yapısal)

package channel

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/domain"
	"fullentegre/pkg/httpclient"
)

const (
	// hbImportPath, ANA YÜKLEME ucu. Gövde JSON değil, form-data
	// içinde JSON DOSYASI.
	hbImportPath = "/product/api/products/import?version=1"

	// hbStatusPathDefault, gönderim sonucu ucu.
	//
	// ⚠ İKİ ADAY VAR (design.md açık soru 1): yerel belge
	// `products/status/{trackingId}` diyor, portalın başka bir yerinde
	// `products/import/{trackingId}` geçiyor ve portal otomatik
	// isteklere kapalı olduğu için çözülemedi. Bu yüzden yol
	// YAPILANDIRILABİLİR: ilk canlı çağrıda doğru olan seçilir, kod
	// değişmez.
	hbStatusPathDefault = "/product/api/products/status/%s?version=1&page=0&size=1000"

	// hbStatusPathAlternate, ikinci aday.
	hbStatusPathAlternate = "/product/api/products/import/%s?version=1&page=0&size=1000"

	// hbByStatusPath, statü bazlı ürün listesi ucu — KATALOG EKSENİ.
	hbByStatusPath = "/product/api/products/products-by-merchant-and-status"

	// hbListingBase ve hbListingsPath, mağazanın İLAN listesi —
	// LİSTİNG EKSENİ.
	//
	// AYRI HOST: katalog uçları `mpop.hepsiburada.com`, listing
	// uçları `listing-external.hepsiburada.com`
	// (listeleme_satisa_acma.md başlığı).
	//
	// NEDEN GEREKİYOR: katalog ekseni ürünün ONAY SÜRECİNİ anlatıyor
	// (`WAITING`, `MISSING_INFO`, `MATCHED` …), mağazada DURAN ilanı
	// değil. Onay süreci bitmiş bir mağazada o uç hiçbir şey
	// döndürmüyor ve ekran "Hepsiburada'da ilanım yok" diyordu —
	// oysa satıcının panelinde ilanlar duruyordu. Stok, fiyat,
	// satışta olup olmadığı ve kilit yalnız bu eksende var
	// (pazaryeri_statu_islemleri.md §2 · "Ham alanlar hangi uçtan
	// geliyor").
	hbListingBase  = "https://listing-external.hepsiburada.com"
	hbListingsPath = "/listings/merchantid/%s"
)

// Hepsiburada'nın KENDİ ürün statüleri (`productStatus`).
//
// Panel Türkçe gösteriyor, API İngilizce sabit döndürüyor. Saklanan ve
// matriste anahtar olan değer API'nin döndürdüğü sabit; ekranda
// gösterilen metin kullanıcıya pazaryerinin Türkçe karşılığıyla birlikte
// yazılıyor.
const (
	hbStatusWaiting     = "WAITING"             // İncelenecek
	hbStatusMissingInfo = "MISSING_INFO"        // Ürün bilgileri eksik
	hbStatusPreMatched  = "PRE_MATCHED"         // Eşleşen
	hbStatusMatched     = "MATCHED"             // Satışa Hazır
	hbStatusRejected    = "REJECTED"            // Reddedilen Eşleşme
	hbStatusStaged      = "MATCHED_WITH_STAGED" // Ön katalog Eşleşen
	hbStatusCreated     = "CREATED"             // Yaratıldı
)

// Hepsiburada'nın İKİNCİ EKSENİ: canlı ilanın (listing) bayrakları.
//
// İKİ EKSEN BİRBİRİNİN DEVAMI DEĞİL, AYRI: yukarıdaki `productStatus`
// ürünün KATALOG sürecini anlatıyor, buradakiler kataloğa girmiş bir
// ürünün İLANININ durumunu. Bir ilanın hangi eksende olduğu `hbSku`'nun
// varlığıyla belli: katalog süreci bitmeden listing doğmuyor
// (pazaryeri_statu_islemleri.md §2 · "Ham alanlar hangi uçtan geliyor").
//
// NEDEN SONRADAN EKLENDİ: matris yalnız katalog eksenini tanıyordu ve
// canlı bir ilanın statüsü hiçbir anahtara uymadığı için ekran
// Hepsiburada'da hiçbir düğme çizemiyordu.
//
// AD OLARAK BAYRAĞIN KENDİSİ KULLANILIYOR, Türkçe panel adı değil:
// Hepsiburada bu kovalar için metin statü döndürmüyor, yalnız bool
// bayrak veriyor; panel adını ham statü diye saklamak kendi kelimemizi
// uydurmak olurdu (ADR-0054 §1).
const (
	// hbStatusSalable, `IsSalable = true` — panelde "Satışta".
	hbStatusSalable = "IsSalable"

	// hbStatusLocked, `IsLocked = true` — panelde "Kilitli". Resmi
	// hata `ListingFrozen`, çözümü `POST …/bulk-unlock`.
	hbStatusLocked = "IsLocked"

	// hbStatusFrozen, `IsFrozen = true` — panelde "Dondurulmuş".
	//
	// `IsLocked`'DAN AYRI SAKLANIYOR, alt durumu aynı olsa bile:
	// `bulk-unlock` kilidi açıyor, dondurulmuşu AÇMIYOR. Tek ada
	// indirseydik ekran dondurulmuş ilanda çalışmayacak bir kilit açma
	// düğmesi çizerdi.
	hbStatusFrozen = "IsFrozen"
)

// ── 5.5 Gönderim ──────────────────────────────────────────────────────

// HepsiburadaPublisher, ürünü Hepsiburada'ya gönderir.
type HepsiburadaPublisher struct {
	client  doer
	baseURL string
}

func NewHepsiburadaPublisher(c doer) *HepsiburadaPublisher {
	return &HepsiburadaPublisher{client: c, baseURL: hbBase}
}

func (p *HepsiburadaPublisher) SetBaseURL(u string) { p.baseURL = u }

func (p *HepsiburadaPublisher) Channel() string {
	return domain.MarketplaceHepsiburada
}

// MaxItemsPerRequest, azami kalem sayısı.
//
// SIFIR DÖNÜYOR — SINIR BİLİNMİYOR: Hepsiburada import ucu için kalem
// sınırı belgelemiyor. Uydurulmuş bir sınır, sığabilecek bir gönderimi
// sebepsiz bölerdi.
func (p *HepsiburadaPublisher) MaxItemsPerRequest() int { return 0 }

// hbImportItem, yüklenen dosyadaki tek kalem.
//
// `attributes` DÜZ BİR SÖZLÜK: Hepsiburada ürün alanlarını da (başlık,
// barkod, fiyat) öznitelikleri de (renk, beden) aynı nesnenin içinde
// istiyor. Bu yüzden tip güvenli alanlar yok; anahtar adları
// Hepsiburada'nın öznitelik şemasından geliyor.
type hbImportItem struct {
	CategoryID int64             `json:"categoryId"`
	Merchant   string            `json:"merchant"`
	Attributes map[string]string `json:"attributes"`
}

type hbImportResponse struct {
	Success    bool   `json:"success"`
	Code       int    `json:"code"`
	Message    string `json:"message"`
	TrackingID string `json:"trackingId"`
}

// Publish, ürünü ve varyantlarını tek dosyada gönderir.
func (p *HepsiburadaPublisher) Publish(ctx context.Context,
	creds map[string]string, req application.ChannelPublishRequest) (
	*application.DispatchHandle, error) {

	ctx = ensureContext(ctx)
	if err := requireCreds("hepsiburada gönderim", creds,
		"store_id", "username", "password"); err != nil {
		return nil, err
	}
	if len(req.Variants) == 0 {
		return nil, fmt.Errorf("hepsiburada gönderim: varyant yok")
	}

	merchant := strings.TrimSpace(creds["store_id"])

	// ŞABLON ALANLARI KANALIN KENDİ ANAHTARLARI: uygulama katmanı
	// bunları tanımıyor, şablonu olduğu gibi taşıyor.
	//
	// KARGO FİRMASI VE ADRES ETİKETİ BURADA GİTMİYOR: Hepsiburada
	// onları ürün yükleme gövdesinde değil AYRI bir listeleme
	// çağrısında istiyor. Şablonda duruyorlar ama bu uca konulmuyor.
	warranty := strings.TrimSpace(req.Template["warranty_period"])
	desi := strings.TrimSpace(req.Template["desi"])

	items := make([]hbImportItem, 0, len(req.Variants))

	for _, v := range req.Variants {
		attrs := map[string]string{
			// merchantSku BÜYÜK HARF, BOŞLUKSUZ: belge küçük harf
			// gönderilse de büyüğe çevrildiğini söylüyor. Biz
			// çeviriyoruz ki kayıttaki değerle pazaryerindeki değer
			// aynı olsun ve sonuç eşleşmesi kopmasın.
			"merchantSku":    hbSKU(v.MerchantSKU),
			"VaryantGroupID": strings.TrimSpace(req.GroupCode),
			"Barcode":        strings.TrimSpace(v.Barcode),
			"UrunAdi":        strings.TrimSpace(req.Title),
			"UrunAciklamasi": req.Description,
			"Marka":          strings.TrimSpace(req.BrandName),
			"tax_vat_rate":   strings.TrimSpace(v.VATRate),
			// FİYAT VİRGÜLLÜ: belge "130,50" biçimini istiyor.
			"price": hbPrice(v.SalePrice),
			"stock": strings.TrimSpace(v.Stock),
		}
		// GARANTİ VE DESİ ŞABLONDAN: ikisi de ürün yükleme gövdesinde
		// kendi adlarıyla duruyor — garanti AY cinsinden GarantiSuresi,
		// desi ise kg.
		if warranty != "" {
			attrs["GarantiSuresi"] = warranty
		}
		if desi != "" {
			attrs["kg"] = desi
		}
		// GÖRSEL EN FAZLA 10 ve numaralı anahtarlarla gidiyor.
		for i, u := range req.ImageURLs {
			if i >= 10 {
				break
			}
			if strings.TrimSpace(u) == "" {
				continue
			}
			attrs[fmt.Sprintf("Image%d", i+1)] = strings.TrimSpace(u)
		}
		// ÖZNİTELİK ANAHTARI HEPSİBURADA'NIN KENDİ ADI: şema
		// çağrısından gelen `id` ne ise o. Varyant ekseni olanlar
		// `<ad>_variant_property` biçiminde geliyor ve ek bir işlem
		// gerekmiyor.
		for _, a := range v.Attributes {
			key := strings.TrimSpace(a.ExternalID)
			if key == "" {
				continue
			}
			value := firstNonEmpty(a.ValueText, a.ValueExternalID)
			if value == "" {
				continue
			}
			attrs[key] = value
		}

		items = append(items, hbImportItem{
			CategoryID: parseInt64(req.CategoryID),
			Merchant:   merchant,
			Attributes: attrs,
		})
	}

	body, contentType, err := hbMultipart(items)
	if err != nil {
		return nil, err
	}

	httpReq, err := hbRequestBody(ctx, http.MethodPost,
		p.baseURL+hbImportPath, body, creds)
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", contentType)

	resp, err := p.client.Do(ctx, httpclient.Key{
		Source: domain.MarketplaceHepsiburada,
		Seller: merchant,
	}, httpReq)
	if err != nil {
		return nil, fmt.Errorf("hepsiburada gönderim çağrısı: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("hepsiburada gönderim %d: %s",
			resp.StatusCode, readErrorBody(resp.Body))
	}

	var decoded hbImportResponse
	if _, err := decodeRaw(resp.Body, &decoded); err != nil {
		return nil, fmt.Errorf("hepsiburada gönderim: %w", err)
	}
	key := strings.TrimSpace(decoded.TrackingID)
	if key == "" {
		// ZARF OKUNUYOR: Hepsiburada 200 dönüp gövdede hata
		// söyleyebiliyor (`code` sıfırdan farklı).
		return nil, fmt.Errorf(
			"hepsiburada gönderim: takip anahtarı boş döndü (kod %d, %s)",
			decoded.Code, strings.TrimSpace(decoded.Message))
	}
	return &application.DispatchHandle{TrackingKey: key}, nil
}

// hbMultipart, kalemleri form-data gövdesine sarar.
//
// JSON GÖVDE DEĞİL, DOSYA: belge `file` alanında bir JSON dosyası
// istiyor. Gövde olarak gönderilirse uç 3002 "Dosya türü geçersiz"
// dönüyor.
func hbMultipart(items []hbImportItem) (*bytes.Reader, string, error) {
	payload, err := json.Marshal(items)
	if err != nil {
		return nil, "", fmt.Errorf(
			"hepsiburada gönderim dosyası kurulamadı: %w", err)
	}

	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile("file", "integrator.json")
	if err != nil {
		return nil, "", fmt.Errorf(
			"hepsiburada form alanı kurulamadı: %w", err)
	}
	if _, err := part.Write(payload); err != nil {
		return nil, "", fmt.Errorf(
			"hepsiburada form alanı yazılamadı: %w", err)
	}
	if err := w.Close(); err != nil {
		return nil, "", fmt.Errorf(
			"hepsiburada form gövdesi kapatılamadı: %w", err)
	}
	return bytes.NewReader(buf.Bytes()), w.FormDataContentType(), nil
}

// hbSKU, satıcı kodunu Hepsiburada'nın istediği biçime getirir.
func hbSKU(s string) string {
	return strings.ToUpper(strings.Join(strings.Fields(s), ""))
}

// hbPrice, fiyatı virgüllü biçime çevirir.
func hbPrice(s string) string {
	return strings.ReplaceAll(strings.TrimSpace(s), ".", ",")
}

// ── 5.6 Sonuç ─────────────────────────────────────────────────────────

// HepsiburadaDispatchResult, takip anahtarıyla gönderim sonucunu okur.
//
// YOL YAPILANDIRILABİLİR: iki aday uç var ve hangisinin doğru olduğu
// canlı çağrıyla belirlenecek (design.md açık soru 1). Yanlış yol
// seçilirse 404 dönüyor; adaptör o zaman ikinci adayı deniyor ve hangisi
// çalıştıysa onu hatırlıyor.
type HepsiburadaDispatchResult struct {
	client  doer
	baseURL string

	// statusPath, sonuç ucunun yol şablonu.
	statusPath string

	// alternatePath, ilk yol 404 dönerse denenecek ikinci aday. Boşsa
	// ikinci deneme yapılmıyor.
	alternatePath string
}

func NewHepsiburadaDispatchResult(c doer) *HepsiburadaDispatchResult {
	return &HepsiburadaDispatchResult{
		client:        c,
		baseURL:       hbBase,
		statusPath:    hbStatusPathDefault,
		alternatePath: hbStatusPathAlternate,
	}
}

func (r *HepsiburadaDispatchResult) SetBaseURL(u string) { r.baseURL = u }

// SetStatusPath, sonuç ucunun yolunu değiştirir. Canlı doğrulamadan
// sonra yapılandırmadan verilecek.
func (r *HepsiburadaDispatchResult) SetStatusPath(primary, alternate string) {
	r.statusPath = primary
	r.alternatePath = alternate
}

func (r *HepsiburadaDispatchResult) Channel() string {
	return domain.MarketplaceHepsiburada
}

// TrackingWindow, takip anahtarının ömrü.
//
// SIFIR — BELGELENMEMİŞ. Hepsiburada anahtarın ne kadar sorgulanabildiğini
// yazmıyor. Uydurulmuş bir süre, hâlâ okunabilecek bir sonucu atmak
// olurdu; anahtar kendiliğinden atılmıyor.
func (r *HepsiburadaDispatchResult) TrackingWindow() time.Duration {
	return 0
}

// hbStatusItem, sonuç cevabındaki tek kalem.
type hbStatusItem struct {
	ItemOrderID int    `json:"itemOrderID"`
	Merchant    string `json:"merchant"`
	MerchantSKU string `json:"merchantSku"`
	HBSKU       string `json:"hbSku"`
	ProductName string `json:"productName"`
	// ProductStatus, ürünün KATALOG statüsü. İmport statüsünden AYRI:
	// import başarılı olup ürün eksik statüde kalabiliyor.
	ProductStatus string `json:"productStatus"`
	ImportStatus  string `json:"importStatus"`
	TaskDetails   struct {
		Reason string `json:"reason"`
		URL    string `json:"url"`
	} `json:"taskDetails"`
	ValidationResults []struct {
		AttributeName string `json:"attributeName"`
		Message       string `json:"message"`
	} `json:"validationResults"`
	ImportMessages []struct {
		Severity string `json:"severity"`
		Message  string `json:"message"`
	} `json:"importMessages"`
}

// ReadResult, anahtarla sonucu sorar.
func (r *HepsiburadaDispatchResult) ReadResult(ctx context.Context,
	creds map[string]string, trackingKey string) (
	*application.DispatchResult, error) {

	ctx = ensureContext(ctx)
	if err := requireCreds("hepsiburada sonuç", creds,
		"store_id", "username", "password"); err != nil {
		return nil, err
	}
	key := strings.TrimSpace(trackingKey)
	if key == "" {
		return nil, fmt.Errorf("hepsiburada sonuç: takip anahtarı boş")
	}

	paths := []string{r.statusPath}
	if r.alternatePath != "" && r.alternatePath != r.statusPath {
		paths = append(paths, r.alternatePath)
	}

	var lastErr error
	for _, path := range paths {
		result, notFound, err := r.read(ctx, creds, key, path)
		if err != nil {
			lastErr = err
			continue
		}
		if notFound {
			// İKİNCİ ADAY DENENİYOR; doğru yol bulunursa hatırlanıyor.
			lastErr = fmt.Errorf(
				"hepsiburada sonuç: takip anahtarı %s yolunda bulunamadı",
				path)
			continue
		}
		r.statusPath = path
		return result, nil
	}
	return nil, lastErr
}

func (r *HepsiburadaDispatchResult) read(ctx context.Context,
	creds map[string]string, key, path string) (
	*application.DispatchResult, bool, error) {

	merchant := strings.TrimSpace(creds["store_id"])
	target := r.baseURL + fmt.Sprintf(path, url.PathEscape(key))

	req, err := hbRequest(ctx, http.MethodGet, target, creds)
	if err != nil {
		return nil, false, err
	}
	resp, err := r.client.Do(ctx, httpclient.Key{
		Source: domain.MarketplaceHepsiburada,
		Seller: merchant,
	}, req)
	if err != nil {
		return nil, false, fmt.Errorf("hepsiburada sonuç çağrısı: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound {
		return nil, true, nil
	}
	if resp.StatusCode >= 400 {
		return nil, false, fmt.Errorf("hepsiburada sonuç %d: %s",
			resp.StatusCode, readErrorBody(resp.Body))
	}

	var envelope struct {
		Code int             `json:"code"`
		Data json.RawMessage `json:"data"`
	}
	raw, err := decodeRaw(resp.Body, &envelope)
	if err != nil {
		return nil, false, fmt.Errorf("hepsiburada sonuç: %w", err)
	}
	// HATA KODU 4000 "TrackingId bulunamadı": gövdede geliyor, durum
	// kodunda değil.
	if envelope.Code == 4000 {
		return nil, true, nil
	}

	var items []hbStatusItem
	if len(envelope.Data) > 0 {
		// DATA HEM DİZİ HEM NESNE OLABİLİYOR: sayfalı cevapta nesne
		// içinde liste, tek kalemde doğrudan dizi geliyor.
		if err := json.Unmarshal(envelope.Data, &items); err != nil {
			var page struct {
				Content []hbStatusItem `json:"content"`
				Items   []hbStatusItem `json:"items"`
			}
			if err2 := json.Unmarshal(envelope.Data, &page); err2 != nil {
				return nil, false, fmt.Errorf(
					"hepsiburada sonuç verisi çözülemedi: %w", err)
			}
			items = append(page.Content, page.Items...)
		}
	}

	out := &application.DispatchResult{Raw: raw}

	// BATCH STATÜSÜ YOK (ADR-0054 §1): Hepsiburada iş düzeyinde bir
	// durum alanı döndürmüyor. İş, HİÇBİR KALEM işlenmeyi beklemiyorsa
	// bitmiş sayılıyor.
	finished := len(items) > 0
	for _, it := range items {
		if strings.EqualFold(it.ImportStatus, "PROCESSING") {
			finished = false
		}
		messages := make([]string, 0, len(it.ImportMessages))
		for _, m := range it.ImportMessages {
			messages = append(messages, strings.TrimSpace(m.Message))
		}
		validations := make([]string, 0, len(it.ValidationResults))
		for _, v := range it.ValidationResults {
			text := strings.TrimSpace(v.Message)
			if name := strings.TrimSpace(v.AttributeName); name != "" {
				text = name + ": " + text
			}
			validations = append(validations, text)
		}
		out.Items = append(out.Items, application.DispatchItemResult{
			MerchantSKU: strings.TrimSpace(it.MerchantSKU),
			Accepted:    strings.EqualFold(it.ImportStatus, "SUCCESS"),
			ExternalID:  strings.TrimSpace(it.HBSKU),
			Reasons: uniqueReasons(messages, validations,
				[]string{it.TaskDetails.Reason}),
		})
	}
	out.Finished = finished
	return out, false, nil
}

// ── 5.7 İlan durumu ───────────────────────────────────────────────────

// HepsiburadaListing, ilanı satıcı koduyla sorar.
//
// STATÜ BAŞINA SORULUYOR: `products-by-merchant-and-status` ucu
// `productStatus` parametresini ZORUNLU istiyor; "bütün statüler" diye
// bir değer yok. Bu yüzden statüler sırayla sorulup kodun hangisinde
// göründüğüne bakılıyor.
type HepsiburadaListing struct {
	client doer

	// baseURL katalog uçlarının, listingURL ilan uçlarının kökü.
	// İKİ AYRI HOST (hbListingBase'in başındaki nota bak).
	baseURL    string
	listingURL string
}

func NewHepsiburadaListing(c doer) *HepsiburadaListing {
	return &HepsiburadaListing{
		client: c, baseURL: hbBase, listingURL: hbListingBase,
	}
}

// SetBaseURL, İKİ KÖKÜ BİRDEN değiştirir.
//
// Test tek bir sahte sunucu kuruyor ve iki uç da ona gidiyor; yollar
// farklı olduğu için ayırt edilebiliyorlar. Yalnız biri
// değiştirilseydi test koşarken gerçek Hepsiburada'ya istek giderdi.
func (l *HepsiburadaListing) SetBaseURL(u string) {
	l.baseURL = u
	l.listingURL = u
}

func (l *HepsiburadaListing) Channel() string {
	return domain.MarketplaceHepsiburada
}

// hbLookupOrder, sorgulanacak statülerin sırası.
//
// SIRA ÖNEMLİ: satışa hazır ürün en sık aranan durum, onay süreci
// sonra. Kod ilk bulunduğu statüde dönüyor ve kalan çağrılar
// yapılmıyor — yedi statünün hepsini sormak her ilan için yedi istek
// demek olurdu.
var hbLookupOrder = []string{
	hbStatusMatched,
	hbStatusPreMatched,
	hbStatusWaiting,
	hbStatusMissingInfo,
	hbStatusStaged,
	hbStatusCreated,
	hbStatusRejected,
}

// hbByStatusItem, statü listesi cevabındaki tek kayıt.
type hbByStatusItem struct {
	MerchantSKU string `json:"merchantSku"`
	Barcode     string `json:"barcode"`
	HBSKU       string `json:"hbSku"`
	ProductName string `json:"productName"`
	TaskDetails struct {
		Reason string `json:"reason"`
	} `json:"taskDetails"`
}

// ReadByCode, satıcı kodundan ilanı sorar. İlan yoksa nil döner.
func (l *HepsiburadaListing) ReadByCode(ctx context.Context,
	creds map[string]string, barcode, merchantSKU string) (
	*application.ListingState, error) {

	ctx = ensureContext(ctx)
	if err := requireCreds("hepsiburada ilan", creds,
		"store_id", "username", "password"); err != nil {
		return nil, err
	}
	sku := hbSKU(merchantSKU)
	code := strings.TrimSpace(barcode)
	if sku == "" && code == "" {
		return nil, fmt.Errorf("hepsiburada ilan: satıcı kodu yok")
	}

	for _, status := range hbLookupOrder {
		state, err := l.query(ctx, creds, status, code, sku)
		if err != nil {
			return nil, err
		}
		if state != nil {
			return state, nil
		}
	}
	// İLAN YOK — HATA DEĞİL.
	return nil, nil
}

func (l *HepsiburadaListing) query(ctx context.Context,
	creds map[string]string, status, barcode, sku string) (
	*application.ListingState, error) {

	merchant := strings.TrimSpace(creds["store_id"])
	q := url.Values{}
	q.Set("merchantId", merchant)
	q.Set("productStatus", status)
	// GÖREV BİLGİSİ İSTENİYOR: ret ve eksik bilgi sebebi yalnız
	// taskStatus=true iken geliyor.
	q.Set("taskStatus", "true")
	q.Set("version", "1")
	q.Set("page", "0")
	q.Set("size", "1000")

	target := l.baseURL + hbByStatusPath + "?" + q.Encode()
	req, err := hbRequest(ctx, http.MethodGet, target, creds)
	if err != nil {
		return nil, err
	}
	resp, err := l.client.Do(ctx, httpclient.Key{
		Source: domain.MarketplaceHepsiburada,
		Seller: merchant,
	}, req)
	if err != nil {
		return nil, fmt.Errorf("hepsiburada ilan çağrısı: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("hepsiburada ilan %d: %s",
			resp.StatusCode, readErrorBody(resp.Body))
	}

	var envelope struct {
		Data json.RawMessage `json:"data"`
	}
	raw, err := decodeRaw(resp.Body, &envelope)
	if err != nil {
		return nil, fmt.Errorf("hepsiburada ilan: %w", err)
	}

	var items []hbByStatusItem
	if len(envelope.Data) > 0 {
		if err := json.Unmarshal(envelope.Data, &items); err != nil {
			var page struct {
				Content []hbByStatusItem `json:"content"`
				Items   []hbByStatusItem `json:"items"`
			}
			if err2 := json.Unmarshal(envelope.Data, &page); err2 != nil {
				return nil, fmt.Errorf(
					"hepsiburada ilan verisi çözülemedi: %w", err)
			}
			items = append(page.Content, page.Items...)
		}
	}

	for _, it := range items {
		if !hbMatches(it, barcode, sku) {
			continue
		}
		return &application.ListingState{
			ExternalID: strings.TrimSpace(it.HBSKU),
			Status:     status,
			// BAŞLIK `productName` ALANINDAN. Hepsiburada ürün adını
			// her uçta bu adla taşıyor (belge: hepsiburada/
			// urun_entegrasyonu/urun_guncelleme.md · "productName |
			// string | Ürün adı"; urun_yonetimi.md · listeleme
			// cevabının alanları). `title` diye bir alanı yok.
			Title:   strings.TrimSpace(it.ProductName),
			Reasons: uniqueReasons([]string{it.TaskDetails.Reason}),
			Raw:     raw,
		}, nil
	}
	return nil, nil
}

// hbMatches, kaydın aradığımız ürün olup olmadığını söyler.
func hbMatches(it hbByStatusItem, barcode, sku string) bool {
	if sku != "" && hbSKU(it.MerchantSKU) == sku {
		return true
	}
	if barcode != "" && strings.TrimSpace(it.Barcode) == barcode {
		return true
	}
	return false
}

// ── 5.8 İzin matrisi ──────────────────────────────────────────────────

// HepsiburadaListingActions, ham statüde hangi işlere izin verildiğini
// söyler.
//
// TABLO BELGEDEN GELİYOR: urun_entegrasyonu/urun_yonetimi.md §7'deki
// "Ürün statüleri ve açıklamaları" tablosu ile
// pazaryeri_statu_islemleri.md §2.
type HepsiburadaListingActions struct{ matrix actionMatrix }

func NewHepsiburadaListingActions() *HepsiburadaListingActions {
	// STOK VE FİYAT HER STATÜDE AÇIK DEĞİL ama envanter servisi ürün
	// kataloğa girdikten sonra çalışıyor. Katalog sürecindeki ürüne
	// stok yazmak sessizce kayboluyor.
	envanter := []application.ListingAction{
		application.ListingActionStock,
		application.ListingActionPrice,
	}

	return &HepsiburadaListingActions{matrix: actionMatrix{
		allowed: map[string][]application.ListingAction{
			// Satışa Hazır: ilan doğdu. İÇERİK İMPORT'U KAPALI —
			// güncelleme yalnız ticket-api ile hbSku üzerinden.
			// İçerik işi bu change'in dışında olduğu için burada yok.
			hbStatusMatched: append(append([]application.ListingAction{},
				envanter...),
				application.ListingActionOpenSale,
				application.ListingActionCloseSale),
			// Eşleşen: göz kontrolü bekliyor; bu statüde güncelleme
			// gönderilebiliyor. Yeniden import `MATCHED`'e taşıyor,
			// yani revize burada da açık.
			hbStatusPreMatched: {
				application.ListingActionContent,
				application.ListingActionRevise,
				application.ListingActionDelete,
			},
			// Ürün bilgileri eksik: ASIL DÜZELTME YERİ. Yeniden import
			// edilerek düzeltiliyor.
			hbStatusMissingInfo: {
				application.ListingActionContent,
				application.ListingActionRevise,
				application.ListingActionDelete,
			},
			// İncelenecek: ürün giriş ekibini bekliyor, silinebiliyor.
			hbStatusWaiting: {
				application.ListingActionDelete,
			},
			// Katalog/ön katalog sürecinde: API'den güncelleme
			// gönderilemiyor.
			hbStatusStaged: {},
			hbStatusCreated: append([]application.ListingAction{},
				envanter...),
			hbStatusRejected: {
				application.ListingActionContent,
				application.ListingActionRevise,
				application.ListingActionDelete,
			},

			// ── Listing ekseni ────────────────────────────────────
			//
			// KAYNAK: pazaryeri_statu_islemleri.md §2 · "Panel
			// statüsüne göre (listing)" tablosu.

			// Satışta: envanter açık, satıştan çekilebiliyor.
			// SİLME KAPALI: satıştaki listing silinemiyor, önce
			// `deactivate` gerekiyor.
			hbStatusSalable: append(append([]application.ListingAction{},
				envanter...),
				application.ListingActionCloseSale),

			// Kilitli: TEK AÇIK İŞ KİLİT AÇMA (`bulk-unlock`). Resmi
			// hata `ListingFrozen`; kilit kalkmadan stok ve fiyat
			// işlemiyor.
			hbStatusLocked: {
				application.ListingActionUnlock,
			},

			// Dondurulmuş: HİÇBİR İŞ AÇIK DEĞİL. `bulk-unlock` bunu
			// açmıyor; o yüzden kilit açma düğmesi de çizilmiyor.
			hbStatusFrozen: {},
		},
		reasons: map[string]string{
			hbStatusMatched: "Ürün Hepsiburada kataloğuna eklendi ve " +
				"ilanı yaratıldı. Bu statüde içerik yüklemesi kapalı; " +
				"başlık, görsel ve özellik değişiklikleri yalnız " +
				"Hepsiburada'nın güncelleme servisinden geçiyor.",
			hbStatusPreMatched: "Ürün Hepsiburada kataloğunda bulundu " +
				"ve göz kontrolü bekliyor. Stok ve fiyat henüz işlemiyor.",
			hbStatusMissingInfo: "Hepsiburada ürün bilgilerinde eksik " +
				"buldu. Eksikler düzeltilip ürün yeniden gönderilmeli.",
			hbStatusWaiting: "Ürün Hepsiburada ürün giriş ekibinin " +
				"kontrolünü bekliyor. Bu statüde yalnız silme açık.",
			hbStatusStaged: "Ürün ön katalog eşleşmesinde. Hepsiburada " +
				"bu statüde API'den güncelleme kabul etmiyor.",
			hbStatusCreated: "Ürün yaratıldı. Satışa çıkması için fiyat " +
				"ve stok gönderilmesi gerekebilir.",
			hbStatusRejected: "Hepsiburada eşleşmeyi reddetti. Ürün " +
				"bilgileri düzeltilip yeniden gönderilebilir.",
			hbStatusSalable: "İlan Hepsiburada'da satışta. Satıştaki " +
				"ilan silinemiyor; önce satıştan çekilmesi gerekiyor. " +
				"Başlık, görsel ve özellik Hepsiburada'nın güncelleme " +
				"servisinden geçiyor.",
			hbStatusLocked: "İlanı Hepsiburada kilitledi. Kilit " +
				"açılmadan stok ve fiyat işlemiyor; sebepleri ilanın " +
				"kilit listesinde yazıyor.",
			hbStatusFrozen: "İlan Hepsiburada tarafından donduruldu. " +
				"Kilit açma işlemi dondurulmuş ilanı açmıyor; " +
				"Hepsiburada ile görüşülmesi gerekiyor.",
		},
		unknownReason: "Hepsiburada bu ürün için tanımadığımız bir " +
			"durum bildirdi. Hangi işlemlere izin verildiği bilinmediği " +
			"için hepsi kapatıldı.",
	}}
}

func (a *HepsiburadaListingActions) Channel() string {
	return domain.MarketplaceHepsiburada
}

func (a *HepsiburadaListingActions) AllowedActions(
	externalStatus string) []application.ListingAction {
	return a.matrix.allowedActions(externalStatus)
}

func (a *HepsiburadaListingActions) ActionReason(externalStatus string,
	action application.ListingAction) string {
	return a.matrix.actionReason(externalStatus, action)
}

// ── 5.9 Ham statü → üst kova · alt durum · alan izni ───────────────────

// hbEditableInventory, canlı ilanda güncellenebilen alanlar.
//
// KAYNAK: pazaryeri_statu_islemleri.md §2 · "Alan alan güncelleme izni",
// `IsSalable` satırı: içerik sütunlarının HEPSİ kapalı, yalnız fiyat ve
// stok açık. İçerik güncellemesi `ticket-api` üzerinden ve yalnız
// `MATCHED`'te.
var hbEditableInventory = []string{
	application.ListingFieldListPrice,
	application.ListingFieldSalePrice,
	application.ListingFieldStock,
}

// hbEditableImport, katalog düzeltmesinde gönderilebilen alanlar.
//
// KAYNAK: aynı tablo, `MISSING_INFO` · `PRE_MATCHED` · `REJECTED`
// satırları.
//
// KATEGORİ VE MARKA YOK: o hücreler `?`. Yeniden import `import`'un TAM
// gövdesini gönderiyor ve gövdede ikisi de var, ama gönderimin bu iki
// alanı gerçekten değiştirip değiştirmediği — yoksa ilk eşleşmeyi mi
// koruduğu — belgede yazılı değil, DOĞRULANMADI.
var hbEditableImport = []string{
	application.ListingFieldTitle,
	application.ListingFieldDescription,
	application.ListingFieldImages,
	application.ListingFieldAttributes,
}

// hbEditableMatched, `MATCHED` statüsünde güncellenebilen alanlar.
//
// KAYNAK: aynı tablo, `MATCHED` satırı ve altındaki ¹ dipnotu.
// `ticket-api` gövdesi ürün adı, açıklama, barkod, garanti süresi, desi,
// KDV, görsel 1-10 ve öznitelikleri taşıyor; envanter servisleri fiyat
// ve stoğu. Marka ve kategori bu statüde DEĞİŞMİYOR — ne ticket
// gövdesinde var, ne de `import` açık.
var hbEditableMatched = []string{
	application.ListingFieldTitle,
	application.ListingFieldDescription,
	application.ListingFieldImages,
	application.ListingFieldAttributes,
	application.ListingFieldListPrice,
	application.ListingFieldSalePrice,
	application.ListingFieldStock,
	application.ListingFieldVATRate,
}

// hbStatusTable, Hepsiburada ham statüsünden ekranın okuduğu alanlara.
//
// KAYNAK: pazaryeri_statu_islemleri.md §2 · "Üst kova ve alt durum nasıl
// türüyor".
//
// KATALOG EKSENİNİN YEDİ DEĞERİ DE `onay` KOVASINDA: ürün henüz bir
// ilan değil, katalog sürecinde. `REJECTED` ile `MISSING_INFO` düzeltme
// bekliyor (`revize_gerekli`), kalan beşi onay bekliyor.
//
// BELGEDEKİ 3. VE 4. SATIR BURADA YOK: Hepsiburada "tükendi" ve "satışa
// kapalı" için metin statü döndürmüyor, yalnız bayrak ve sayı veriyor;
// ham statü ADI YOK ve ad uydurmak ADR-0054 §1'e aykırı. O iki durum
// hbClassify içinde, ham statü BOŞ bırakılarak sınıflandırılıyor.
var hbStatusTable = statusTable{rows: map[string]statusRow{
	// Listing ekseni, belge satır 2: IsSalable = true.
	hbStatusSalable: {
		group:  application.ListingGroupActive,
		fields: hbEditableInventory,
	},
	// Listing ekseni, belge satır 1: IsLocked ya da IsFrozen.
	hbStatusLocked: {
		group:  application.ListingGroupPassive,
		detail: application.ListingDetailLocked,
	},
	hbStatusFrozen: {
		group:  application.ListingGroupPassive,
		detail: application.ListingDetailLocked,
	},

	// Katalog ekseni: yedi `productStatus` değeri.
	hbStatusWaiting: {
		group:  application.ListingGroupApproval,
		detail: application.ListingDetailPendingApproval,
	},
	hbStatusMissingInfo: {
		group:  application.ListingGroupApproval,
		detail: application.ListingDetailReviseRequired,
		fields: hbEditableImport,
	},
	hbStatusPreMatched: {
		group:  application.ListingGroupApproval,
		detail: application.ListingDetailPendingApproval,
		fields: hbEditableImport,
	},
	hbStatusRejected: {
		group:  application.ListingGroupApproval,
		detail: application.ListingDetailReviseRequired,
		fields: hbEditableImport,
	},
	// `MATCHED` SINIR DURUM: ilan doğmuş olabiliyor ama satışta
	// olmayabiliyor — fiyat ve stok ayrıca gönderiliyor. Belge yedi
	// katalog statüsünün hepsini `onay` kovasında sayıyor; satışa çıkış
	// listing ekseninden okunuyor.
	hbStatusMatched: {
		group:  application.ListingGroupApproval,
		detail: application.ListingDetailPendingApproval,
		fields: hbEditableMatched,
	},
	hbStatusStaged: {
		group:  application.ListingGroupApproval,
		detail: application.ListingDetailPendingApproval,
	},
	hbStatusCreated: {
		group:  application.ListingGroupApproval,
		detail: application.ListingDetailPendingApproval,
		fields: hbEditableInventory,
	},
}}

// Hepsiburada'nın adsız iki kovasında kullanıcıya yazılan metin.
//
// Pazaryerinin sebep alanı YOK (pazaryeri_statu_islemleri.md §2 ·
// "Sebep metni hangi alandan okunuyor", son satır), o yüzden eksiği biz
// söylüyoruz.
const (
	// KİLİT VE DONDURMA İÇİN YEDEK CÜMLELER: Hepsiburada kilidin
	// sebeplerini `LockReasons` listesinde veriyor ve o liste
	// geldiğinde bu cümleler kullanılmıyor (ADR-0054 §1). Dondurma
	// için hiçbir metin dönmüyor; sebep bayrağın kendisi.
	hbReasonLocked = "İlan Hepsiburada'da kilitli. Kilit API'den " +
		"açılmıyor; Hepsiburada panelinden ya da destekten çözülüyor."
	hbReasonFrozen = "İlan Hepsiburada'da dondurulmuş. Dondurma " +
		"API'den kaldırılmıyor; Hepsiburada panelinden çözülüyor."

	hbReasonOutOfStock = "Hepsiburada'da ilanın stoğu sıfır. Stok " +
		"yazılınca ilan satışa dönüyor."
	hbReasonSaleClosed = "İlan Hepsiburada'da satışa kapalı. " +
		"Hepsiburada kapalı olma sebebini ayrı bir alanda " +
		"döndürmüyor; stok ve fiyat yazılarak ya da satışa açılarak " +
		"geri alınıyor."
)

// Classify, ham statüyü ekranın okuduğu alanlara indirir.
//
// BOŞ HAM STATÜNÜN İKİ ANLAMI VAR ve ikisi StatusRead ile ayrılıyor:
// statü hiç okunmamışsa boş kova dönüyor, okunmuş ama Hepsiburada metin
// statü döndürmemişse ilan "tükendi" ya da "satışa kapalı" kovasına
// düşüyor. Bu ikisi için Hepsiburada yalnız `IsSalable=false` bayrağı ve
// `availableStock` sayısı veriyor; ad uydurulmadığı için ham statü boş
// kalıyor ve kova sayıdan türüyor.
func (a *HepsiburadaListingActions) Classify(
	in application.ListingStatusInput) application.ListingStatusView {

	if row, known := hbStatusTable.lookup(in.ExternalStatus); known {
		return application.ListingStatusView{
			Group:  row.group,
			Detail: row.detail,
			// PAZARYERİNİN METNİ ÖNCELİKLİ, satırın yedek cümlesi yalnız
			// boşluğu dolduruyor (ADR-0054 §1): "Kilitliler" ve "Satışa
			// Kapananlar" kovalarında ekran her satırın yanına sebep
			// yazıyor ve o kovalarda pazaryeri çoğu zaman hiç metin
			// vermiyor.
			Reason:         firstNonEmpty(in.Reason, row.reason),
			EditableFields: copyFields(row.fields),
			Actions:        a.matrix.allowedActions(in.ExternalStatus),
		}
	}

	if strings.TrimSpace(in.ExternalStatus) != "" || !in.StatusRead {
		// TANINMAYAN YA DA HİÇ OKUNMAMIŞ: boş kova (ADR-0054 §5).
		return application.ListingStatusView{Reason: in.Reason}
	}

	// ADSIZ KOVALAR. Belge satır 3: availableStock <= 0 → tükendi.
	// Satır 4: kalan → satışa kapalı.
	//
	// TÜKENEN × FİYAT KESİŞİMİ HEPSİBURADA'DA YOK: panelde "fiyatı
	// girilmesi gerekenler" diye bir kova bulunmuyor, fiyatı sıfır olan
	// ilan da satışa kapalı kovasına düşüyor.
	view := application.ListingStatusView{
		Group:  application.ListingGroupPassive,
		Detail: application.ListingDetailSaleClosed,
		// ADI BİZ YAZIYORUZ ve ham karşılığı yanında duruyor.
		// Gerekçe application.ListingStatusView.StatusLabel'ın
		// başında: Hepsiburada bu iki kova için HİÇ METİN
		// döndürmüyor, çevrilecek bir şey yok ve boş statü
		// kullanıcıya hiçbir şey söylemiyordu.
		StatusLabel:    hbLabelSaleClosed,
		StatusSource:   hbStatusSource(in),
		Reason:         firstNonEmpty(in.Reason, hbReasonSaleClosed),
		EditableFields: copyFields(hbEditableInventory),
		// Satışa kapalı ilanda `activate` çalışıyor (stok ve fiyat
		// sıfırdan büyükse) ve silme açık.
		Actions: []application.ListingAction{
			application.ListingActionStock,
			application.ListingActionPrice,
			application.ListingActionOpenSale,
			application.ListingActionDelete,
		},
	}
	if zeroStock(in.Stock) {
		view.Detail = application.ListingDetailOutOfStock
		view.StatusLabel = hbLabelOutOfStock
		view.Reason = firstNonEmpty(in.Reason, hbReasonOutOfStock)
		// SATIŞA AÇ KAPALI: stok sıfırken `activate` çalışmıyor.
		view.Actions = []application.ListingAction{
			application.ListingActionStock,
			application.ListingActionPrice,
			application.ListingActionDelete,
		}
	}
	return view
}

// ── Ortak ─────────────────────────────────────────────────────────────

// hbRequestBody, gövdeli Hepsiburada isteği kurar.
//
// İÇERİK BAŞLIĞI BURADA YAZILMIYOR: form-data sınırı çağıran tarafta
// üretiliyor ve başlığın içinde taşınıyor.
func hbRequestBody(ctx context.Context, method, target string,
	body *bytes.Reader, creds map[string]string) (*http.Request, error) {

	req, err := http.NewRequestWithContext(ctx, method, target, body)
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

// ── 11.2 Mağazadaki bütün ilanlar ─────────────────────────────────────

// hbPullPageSize, statü listesi ucunun sayfa boyu.
//
// BELGEDE 1000: `products-by-merchant-and-status` için örnek çağrı
// `page=0&size=1000` yazıyor (urun_yonetimi.md:220). Azami değer
// belgede yok; örnekteki değer kullanılıyor ve uydurulmuyor.
const hbPullPageSize = 1000

// hbCatalogItem, statü listesi cevabındaki tek kayıt.
//
// hbByStatusItem'DAN AYRI TİP: öteki tek bir kodu arıyor ve stok ile
// fiyata hiç bakmıyor. Çekme işi ekranda gösterilecek stoğu ve fiyatı
// da taşıyor.
type hbCatalogItem struct {
	MerchantSKU string `json:"merchantSku"`
	Barcode     string `json:"barcode"`
	HBSKU       string `json:"hbSku"`
	ProductName string `json:"productName"`

	// ⚠ STOK VE FİYAT KATALOG EKSENİNDE BELGELENMEMİŞ.
	//
	// Belgedeki ham alan tablosu (pazaryeri_statu_islemleri.md §2)
	// `availableStock`'u LİSTİNG ekseninde gösteriyor
	// (`listings/merchantid/{id}`), katalog ekseninde değil. İki alan
	// da okunuyor ama GELMEZSE SORUN DEĞİL: işaretçi nil kalıyor ve
	// ekran "pazaryeri bu alanı vermedi" diyor. Uydurulmuş sıfır,
	// tükenmiş ilan gibi görünürdü.
	AvailableStock *int64   `json:"availableStock"`
	Price          *float64 `json:"price"`
	ListPrice      *float64 `json:"listPrice"`

	// ⚠ GÖRSEL ALANI KATALOG EKSENİNDE BELGELENMEMİŞ: yerel belge
	// `products-by-merchant-and-status` cevabında görsel alanı
	// yazmıyor ve portal otomatik isteklere kapalı — DOĞRULANMADI.
	// İki aday ad okunuyor; gelmezse alan boş kalıyor ve ekran
	// görselsiz satır çiziyor. Uydurulmuş bir adres kırık resim
	// olurdu.
	Images []string `json:"images"`
	Image  string   `json:"image"`

	TaskDetails struct {
		Reason string `json:"reason"`
	} `json:"taskDetails"`

	// ValidationResults ve ImportMessages, eksik bilgi statüsündeki
	// ilanın sebebi. Ham metin (ADR-0054 §4).
	ValidationResults []struct {
		AttributeName string `json:"attributeName"`
		Message       string `json:"message"`
	} `json:"validationResults"`
	ImportMessages []struct {
		Message string `json:"message"`
	} `json:"importMessages"`
}

// ListAll, mağazadaki bütün ilanları okur.
//
// YEDİ AYRI ÇAĞRI, çünkü `productStatus` ZORUNLU sorgu parametresi ve
// "bütün statüler" diye bir çağrı YOK (urun_yonetimi.md:219). Yedi
// statü tek tek sorulmak zorunda; biri atlanırsa o statüdeki ilanlar
// hiç çekilmez ve ekranda "pazaryerinde yok" görünür.
//
// KATALOG EKSENİ OKUNUYOR, LİSTİNG EKSENİ DEĞİL. Gerekçe: bizde
// karşılığı olmayan ilanın bulunması gereken yer katalog ekseni —
// listing ekseni yalnız katalog süreci bitmiş, `hbSku` almış ilanları
// gösteriyor (pazaryeri_statu_islemleri.md §2: "katalog süreci
// bitmeden listing doğmuyor"). Eksik bilgi ya da onay bekleyen bir
// ilan listing ekseninde hiç görünmüyor ve tam olarak o ilanlar
// kullanıcıyı ilgilendiriyor.
//
// SAYFALAMA: `page` ve `size`, statü başına ayrı sayaç.
func (l *HepsiburadaListing) ListAll(ctx context.Context,
	creds map[string]string,
	yield func(application.ChannelListingRecord) error) error {

	ctx = ensureContext(ctx)
	if err := requireCreds("hepsiburada ilan listesi", creds,
		"store_id", "username", "password"); err != nil {
		return err
	}

	// KATALOG EKSENİ ÖNCE, LİSTİNG EKSENİ SONRA.
	//
	// SIRA BİLEREK BÖYLE. Onay süreci bitmiş bir ürün iki eksende de
	// görünüyor ve ikisinin anahtarı aynı (`hbSku`), yani ikinci
	// yazan kazanıyor. Kazanması gereken LİSTİNG ekseni: kullanıcının
	// panelinde gördüğü kova "Satışta / Tükendi / Satışa Kapalı /
	// Kilitli" ve o bilgi yalnız orada var. Katalog ekseni ise
	// yalnızca HENÜZ İLANI OLMAYAN ürünleri (onay bekleyen, bilgisi
	// eksik, reddedilen) listeye katıyor.
	for _, status := range hbLookupOrder {
		if err := l.pullStatus(ctx, creds, status, yield); err != nil {
			return err
		}
	}
	return l.pullListings(ctx, creds, yield)
}

// pullListings, mağazada DURAN ilanları okur — listing ekseni.
//
// SAYFALAMA `offset` VE `limit` İLE, ikisi de ZORUNLU
// (listeleme_satisa_acma.md:93). Trendyol'daki gibi sayfa numarası
// yok.
func (l *HepsiburadaListing) pullListings(ctx context.Context,
	creds map[string]string,
	yield func(application.ChannelListingRecord) error) error {

	merchant := strings.TrimSpace(creds["store_id"])

	for tur := 0; tur < maxPullPages; tur++ {
		if err := ctx.Err(); err != nil {
			return err
		}

		q := url.Values{}
		q.Set("offset", strconv.Itoa(tur*hbListingPageSize))
		q.Set("limit", strconv.Itoa(hbListingPageSize))

		target := l.listingURL +
			fmt.Sprintf(hbListingsPath, url.PathEscape(merchant)) + "?" + q.Encode()
		req, err := hbRequest(ctx, http.MethodGet, target, creds)
		if err != nil {
			return err
		}
		resp, err := l.client.Do(ctx, httpclient.Key{
			Source: domain.MarketplaceHepsiburada,
			Seller: merchant,
		}, req)
		if err != nil {
			return fmt.Errorf("hepsiburada ilan listesi çağrısı: %w", err)
		}

		items, raw, err := hbReadListingPage(resp)
		if err != nil {
			return err
		}
		if len(items) == 0 {
			return nil
		}

		hamlar := pullItemRaws(raw, "listings")
		if len(hamlar) == 0 {
			hamlar = pullItemRaws(raw, "data")
		}
		for i, it := range items {
			kayit := hbListingRecord(it, pullItemRaw(hamlar, i))
			if kayit.ExternalKey == "" {
				// KİMLİKSİZ İLAN ATLANIYOR: tekillik anahtarı o alan
				// ve boşsa her turda bir kez daha eklenirdi.
				continue
			}
			if err := yield(kayit); err != nil {
				return err
			}
		}

		if len(items) < hbListingPageSize {
			return nil
		}
	}
	return errTooManyPages("hepsiburada")
}

// pullStatus, tek bir statünün bütün sayfalarını dolaşır.
func (l *HepsiburadaListing) pullStatus(ctx context.Context,
	creds map[string]string, status string,
	yield func(application.ChannelListingRecord) error) error {

	merchant := strings.TrimSpace(creds["store_id"])

	for page := 0; page < maxPullPages; page++ {
		if err := ctx.Err(); err != nil {
			return err
		}

		q := url.Values{}
		q.Set("merchantId", merchant)
		q.Set("productStatus", status)
		// GÖREV BİLGİSİ İSTENİYOR: ret ve eksik bilgi sebebi yalnız
		// `taskStatus=true` iken geliyor.
		q.Set("taskStatus", "true")
		q.Set("version", "1")
		q.Set("page", strconv.Itoa(page))
		q.Set("size", strconv.Itoa(hbPullPageSize))

		target := l.baseURL + hbByStatusPath + "?" + q.Encode()
		req, err := hbRequest(ctx, http.MethodGet, target, creds)
		if err != nil {
			return err
		}
		resp, err := l.client.Do(ctx, httpclient.Key{
			Source: domain.MarketplaceHepsiburada,
			Seller: merchant,
		}, req)
		if err != nil {
			return fmt.Errorf("hepsiburada ilan listesi çağrısı: %w", err)
		}

		items, raw, err := hbReadCatalogPage(resp)
		if err != nil {
			return err
		}
		if len(items) == 0 {
			return nil
		}

		// `data` KİMİ CEVAPTA DÜZ DİZİ, KİMİNDE `content` TAŞIYAN
		// NESNE: ikisi de deneniyor, dolu olan kullanılıyor.
		hamlar := pullItemRaws(raw, "data")
		if len(hamlar) == 0 {
			hamlar = pullItemRaws(raw, "data", "content")
		}
		for i, it := range items {
			kayit := hbRecord(it, status, pullItemRaw(hamlar, i))
			if kayit.ExternalKey == "" {
				// KİMLİKSİZ İLAN ATLANIYOR: tekillik anahtarı o alan.
				continue
			}
			if err := yield(kayit); err != nil {
				return err
			}
		}

		if len(items) < hbPullPageSize {
			return nil
		}
	}
	return errTooManyPages("hepsiburada")
}

// hbListingPageSize, ilan listesi ucunun sayfa boyu.
//
// Belge azami bir sayı yazmıyor; yüz, tek sayfanın belleğe sığdığı ve
// sayfa sayısının makul kaldığı bir değer.
const hbListingPageSize = 100

// hbListingItem, LİSTİNG ekseninden dönen tek ilan.
//
// Alan adları listeleme_satisa_acma.md:20-25'teki listeden. Gövde
// örneği belgede YOK; alan adları büyük harfle yazılmış ama JSON'da
// küçük harfle geliyor — Go'nun çözümleyicisi büyük-küçük harf ayırt
// etmediği için ikisi de okunuyor.
type hbListingItem struct {
	HepsiburadaSKU string   `json:"hepsiburadaSku"`
	MerchantSKU    string   `json:"merchantSku"`
	ProductName    string   `json:"productName"`
	Price          *float64 `json:"price"`
	AvailableStock *int64   `json:"availableStock"`
	IsSalable      bool     `json:"isSalable"`
	IsLocked       bool     `json:"isLocked"`
	LockReasons    []string `json:"lockReasons"`
	IsFrozen       bool     `json:"isFrozen"`
	IsSuspended    bool     `json:"isSuspended"`
}

// hbReadListingPage, ilan listesi cevabını okur ve gövdeyi kapatır.
//
// ZARFIN BİÇİMİ BELGEDE YAZILI DEĞİL. Belge dönen ALANLARI sayıyor
// ama örnek gövde vermiyor; bu yüzden bilinen zarflar sırayla
// deneniyor: `listings`, `data` (düz dizi ya da `content`/`items`
// taşıyan nesne) ve düz dizi.
//
// ÇÖZÜLEMEYEN GÖVDE HATA, SESSİZ BOŞ LİSTE DEĞİL. Yaşanmış hata tam
// buydu: ekran "Hepsiburada'da ilanın yok" diyordu, oysa istek bile
// atılmamıştı. Zarf tutmazsa kullanıcı sebebini ekranda görüyor.
func hbReadListingPage(resp *http.Response) ([]hbListingItem, []byte,
	error) {

	raw, err := readPullBody("hepsiburada", resp)
	if err != nil {
		return nil, nil, err
	}
	if raw == nil {
		return nil, nil, nil
	}

	var zarf struct {
		Listings []hbListingItem `json:"listings"`
		Content  []hbListingItem `json:"content"`
		Items    []hbListingItem `json:"items"`
		Data     json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &zarf); err == nil {
		if len(zarf.Listings) > 0 {
			return zarf.Listings, raw, nil
		}
		if len(zarf.Content) > 0 {
			return zarf.Content, raw, nil
		}
		if len(zarf.Items) > 0 {
			return zarf.Items, raw, nil
		}
		if len(zarf.Data) > 0 {
			var icerik []hbListingItem
			if err := json.Unmarshal(zarf.Data, &icerik); err == nil {
				return icerik, raw, nil
			}
			var ic struct {
				Content []hbListingItem `json:"content"`
				Items   []hbListingItem `json:"items"`
			}
			if err := json.Unmarshal(zarf.Data, &ic); err == nil {
				return append(ic.Content, ic.Items...), raw, nil
			}
		}
		// NESNE ÇÖZÜLDÜ AMA İÇİNDE İLAN YOK: son sayfa.
		return nil, raw, nil
	}

	// DÜZ DİZİ: zarf hiç yok.
	var dizi []hbListingItem
	if err := json.Unmarshal(raw, &dizi); err == nil {
		return dizi, raw, nil
	}

	return nil, raw, fmt.Errorf(
		"hepsiburada ilan listesi gövdesi tanınmadı: zarf `listings`, "+
			"`data`, `content`, `items` ya da düz dizi değil (%d bayt)",
		len(raw))
}

// hbListingRecord, listing ekseninden gelen ilanı kayda çevirir.
//
// HAM STATÜ BAYRAKTAN TÜRÜYOR. Hepsiburada bu eksende metin statü
// DÖNDÜRMÜYOR; `IsSalable` ve `IsLocked` bayrakları var. "Tükendi" ve
// "Satışa Kapalı" için ad bile vermiyor, o yüzden ham statü BOŞ
// bırakılıyor ve kova stok sayısından türüyor (ADR-0054 §1: ad
// uydurulmuyor).
func hbListingRecord(it hbListingItem,
	raw []byte) application.ChannelListingRecord {

	sku := hbSKU(it.MerchantSKU)
	external := strings.TrimSpace(it.HepsiburadaSKU)

	// KİLİT ÖNCE: kilitli ilan satışta da görünebiliyor ama
	// kullanıcının yapabileceği iş kilidi açmak.
	status := ""
	switch {
	case it.IsLocked:
		status = hbStatusLocked
	case it.IsSalable:
		status = hbStatusSalable
	}

	kayit := application.ChannelListingRecord{
		ExternalKey: pullKey(external, "", sku),
		ExternalID:  external,
		MerchantSKU: sku,
		Title:       strings.TrimSpace(it.ProductName),
		Status:      status,
		Reason: strings.Join(uniqueReasons(it.LockReasons),
			reasonSeparator),
		Raw: raw,
	}
	// ALAN GELMEDİYSE nil KALIYOR: sıfır yazmak tükenmiş ilan gibi
	// görünürdü.
	if it.AvailableStock != nil {
		kayit.Stock = stockPtr(*it.AvailableStock)
	}
	if it.Price != nil {
		kayit.SalePrice = moneyFromFloat(*it.Price)
	}
	return kayit
}

// hbReadCatalogPage, cevabı okur ve gövdeyi kapatır.
//
// ÜÇ AYRI GÖVDE BİÇİMİ DENENİYOR: `data` kimi cevapta düz dizi, kimi
// cevapta `content` ya da `items` taşıyan bir nesne. Belge hangisinin
// hangi durumda geldiğini yazmıyor; üçü de denenip çözülen
// kullanılıyor. Kalıp `ReadByCode`'dan geliyor ve orada da aynı sebeple
// duruyor.
//
// 404 BOŞ SAYFA SAYILIYOR, hata değil: o statüde hiç ilan olmaması
// beklenen durum.
func hbReadCatalogPage(resp *http.Response) ([]hbCatalogItem, []byte,
	error) {

	raw, err := readPullBody("hepsiburada", resp)
	if err != nil {
		return nil, nil, err
	}
	if raw == nil {
		return nil, nil, nil
	}

	var envelope struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return nil, raw, pullDecodeError("hepsiburada", raw, err)
	}
	if len(envelope.Data) == 0 {
		return nil, raw, nil
	}

	var items []hbCatalogItem
	if err := json.Unmarshal(envelope.Data, &items); err != nil {
		var page struct {
			Content []hbCatalogItem `json:"content"`
			Items   []hbCatalogItem `json:"items"`
		}
		if err2 := json.Unmarshal(envelope.Data, &page); err2 != nil {
			return nil, raw, fmt.Errorf(
				"hepsiburada ilan listesi verisi çözülemedi: %w", err)
		}
		items = append(page.Content, page.Items...)
	}
	return items, raw, nil
}

// hbRecord, bir kaydı ilan kaydına çevirir.
//
// STATÜ SORGU PARAMETRESİNDEN GELİYOR, cevaptan değil: uç zaten o
// statüdeki ilanları döndürüyor ve cevapta ayrı bir statü alanı yok.
// Değer Hepsiburada'nın kendi sabiti, çevrilmiyor (ADR-0054 §1).
func hbRecord(it hbCatalogItem, status string,
	raw []byte) application.ChannelListingRecord {

	// SEBEP ÜÇ AYRI ALANA DAĞILMIŞ (pazaryeri_statu_islemleri.md §2):
	// `taskDetails.reason`, `importMessages[].message` ve
	// `validationResults[].attributeName`. Üçü de ham birleştiriliyor;
	// biri seçilmiyor çünkü hangisinin dolu geleceği belgede yazılı
	// değil.
	parcalar := []string{strings.TrimSpace(it.TaskDetails.Reason)}
	for _, m := range it.ImportMessages {
		parcalar = append(parcalar, strings.TrimSpace(m.Message))
	}
	for _, v := range it.ValidationResults {
		text := strings.TrimSpace(v.Message)
		if text == "" {
			text = strings.TrimSpace(v.AttributeName)
		}
		parcalar = append(parcalar, text)
	}

	sku := hbSKU(it.MerchantSKU)
	barcode := strings.TrimSpace(it.Barcode)
	external := strings.TrimSpace(it.HBSKU)

	kayit := application.ChannelListingRecord{
		// KİMLİK SIRASI: `hbSku` varsa o. Katalog süreci bitmemiş
		// ilanda `hbSku` HENÜZ YOK ve orada satıcı kodu kimlik
		// oluyor — ürünü Hepsiburada'ya o kodla biz gönderdik.
		ExternalKey: pullKey(external, barcode, sku),
		ExternalID:  external,
		Barcode:     barcode,
		MerchantSKU: sku,
		Title:       strings.TrimSpace(it.ProductName),
		Status:      status,
		Reason:      strings.Join(uniqueReasons(parcalar), reasonSeparator),
		ImageURL:    firstImage(append(it.Images, it.Image)),
		Raw:         raw,
	}
	// ALAN GELMEDİYSE nil KALIYOR: sıfır yazmak tükenmiş ilan gibi
	// görünürdü.
	if it.AvailableStock != nil {
		kayit.Stock = stockPtr(*it.AvailableStock)
	}
	if it.Price != nil {
		kayit.SalePrice = moneyFromFloat(*it.Price)
	}
	if it.ListPrice != nil {
		kayit.ListPrice = moneyFromFloat(*it.ListPrice)
	}
	return kayit
}

// hbLockReasonLabels, Hepsiburada'nın KODLU kilit sebeplerinin Türkçe
// karşılığı.
//
// DÖRT PAZARYERİ İÇİNDE KODLU SEBEP YALNIZ BURADA
// (pazaryeri_statu_islemleri.md §2 · "Sebep metni hangi alandan
// okunuyor": "LİSTE ve KODLU — dört pazaryeri içinde kodlu sebep yalnız
// burada"). Ötekiler serbest Türkçe cümle veriyor ve onlarda çeviri
// YAPILMIYOR (ADR-0054 §1).
//
// NEDEN BURADA ÇEVRİLİYOR: `PriceIsLessThanThreshold` kullanıcının
// göreceği bir metin değil, bir sabit. Pazaryeri paneli de onu Türkçe
// gösteriyor — yani ham değeri yazmak, kullanıcının panelde gördüğünden
// UZAKLAŞMAK olurdu. ADR-0054 §1'in koruduğu şey kullanıcının panelde
// bulabilmesi; burada onu sağlayan şey çeviri.
//
// KOD KAYBOLMUYOR: `ListingReason.Code` alanında duruyor ve ekran
// süzgeci onunla çalışıyor. Metne göre süzülseydi çeviri değiştiğinde
// süzgeç sessizce bozulurdu.
//
// TABLO BELGEDEN GELİYOR: pazaryeri_statu_islemleri.md §2 · "Kilit
// kodları" ve listeleme_satisa_acma.md:223-228.
var hbLockReasonLabels = map[string]string{
	"PriceIsLessThanThreshold": "Fiyat alt eşiğin altında olduğu için " +
		"ilan kilitlendi. Fiyat düzeltilip kilit kaldırılıyor.",
	"PriceIsHigherThanThreshold": "Fiyat üst eşiğin üstünde olduğu için " +
		"ilan kilitlendi. Fiyat düzeltilip kilit kaldırılıyor.",
	"ByCheckoutPriceAnomaly": "Kampanyalı final fiyat izin verilen " +
		"aralığın dışında. Kampanya kurgusu düzeltilip kilit " +
		"kaldırılıyor.",
	// SİPARİŞ İPTALİ İKİ İŞ BİRDEN YAPIYOR: Hepsiburada ilanı
	// kilitliyor VE stoğu sıfırlıyor. Kilidi kaldırmak yetmiyor;
	// kullanıcıya ikisi birden söyleniyor.
	"OrderCancellation": "Sipariş iptali nedeniyle ilan kilitlendi. " +
		"Hepsiburada bu durumda stoğu da sıfırlıyor: kilit " +
		"kaldırıldıktan sonra stok yeniden yazılmalı.",
}

// SplitReasons, ham sebep metnini ayrı sebeplere böler ve kodlu
// olanları adlandırır.
//
// KOD TANINIRSA Türkçe karşılığı `Label`'a, kodun kendisi `Code`'a
// yazılıyor. TANINMAYAN KOD HATA DEĞİL (ADR-0054 §5): Hepsiburada yeni
// bir kilit kodu eklediğinde değer olduğu gibi gösteriliyor — uydurma
// bir açıklama yazmak, kullanıcıyı yanlış çözüme yönlendirirdi.
//
// KOD OLMAYAN PARÇA SERBEST METİN SAYILIYOR: aynı alanda hem kod hem
// cümle gelebiliyor (`taskDetails.reason` serbest, `LockReasons[]`
// kodlu) ve ikisi birleştirilmiş olarak saklanıyor.
func (a *HepsiburadaListingActions) SplitReasons(
	raw string) []application.ListingReason {

	parts := strings.Split(raw, reasonSeparator)
	out := make([]application.ListingReason, 0, len(parts))
	for _, p := range parts {
		text := normalizeReason(p)
		if text == "" {
			continue
		}
		if code, label, known := hbLookupLockReason(text); known {
			// KOD TABLODAKİ YAZIMIYLA DÖNÜYOR, gelen yazımla değil:
			// sayım ve süzgeç anahtarı bu. Gelen yazım kullanılsaydı
			// aynı kod iki ayrı yazımla iki ayrı satır üretirdi.
			out = append(out, application.ListingReason{
				Code: code, Label: label,
			})
			continue
		}
		out = append(out, application.ListingReason{Label: text})
	}
	return out
}

// hbLookupLockReason, metnin bilinen bir kilit kodu olup olmadığını
// söyler ve kodun TABLODAKİ yazımını geri verir.
//
// BÜYÜK-KÜÇÜK HARF AYIRT EDİLMİYOR: izin matrisindeki `lookupStatus`
// ile aynı gerekçe — aynı pazaryeri aynı sabiti iki uçta iki ayrı
// yazımla döndürebiliyor.
func hbLookupLockReason(text string) (string, string, bool) {
	for code, label := range hbLockReasonLabels {
		if strings.EqualFold(code, text) {
			return code, label, true
		}
	}
	return "", "", false
}

// ── Süzgeç grupları ───────────────────────────────────────────────────

// hbAPIStatusHint, "API STATÜSÜ" grubunun ⓘ metni.
//
// NEDEN BÖYLE BİR AÇIKLAMA GEREKİYOR: Hepsiburada'nın panelinde onay
// süreci HİÇ GÖSTERİLMİYOR; o kovaların karşılığı yalnız API'den
// dönüyor. Kullanıcı "bu kovayı Hepsiburada panelinde neden
// bulamıyorum" diye soruyor ve cevabı tam o soruyu sorduğu yerde
// duruyor.
const hbAPIStatusHint = "Hepsiburada'ya gönderilen ürünlerin onay " +
	"süreci Hepsiburada panelinde yer almıyor; yalnız API'den dönüyor."

// hbFilterGroups, Hepsiburada'nın İKİ AYRI süzgeç ekseni.
//
// SABİT "aktif · onay · pasif" ÜÇLÜSÜ BURAYA UYMUYOR ve ayrı grup
// olmasının sebebi bu. Hepsiburada panelinde ana kovalar "Satışta ·
// Tükendi · Satışa Kapalı · Kilitli" — onay süreci ana kovalardan
// biri DEĞİL. Onay süreci ikinci bir eksen ve yalnız API'de var
// (pazaryeri_statu_islemleri.md §2 · "İki uç, iki ayrı statü ekseni").
//
// İKİ EKSEN AYNI KUTUYA KONSAYDI kullanıcı "Satışa Hazır" kovasını
// panelde arar ve bulamazdı.
//
// ⓘ YALNIZ İKİNCİ GRUPTA: birincinin kovaları panelde birebir duruyor
// ve açıklanacak bir şey yok.
var hbFilterGroups = []application.ListingFilterGroup{
	{
		Key: application.ListingFilterKeyStatus,
		Items: []application.ListingFilterItem{
			{
				Code:  application.ListingGroupActive,
				Label: "Satışta",
				Tone:  application.ListingToneActive,
			},
			{
				// TÜKENEN UYARI RENGİ: stok yazılınca ilan satışa
				// dönüyor, yani kullanıcının yapabileceği bir iş var.
				Code:  application.ListingDetailOutOfStock,
				Label: "Tükendi",
				Tone:  application.ListingToneWarning,
			},
			{
				Code:  application.ListingDetailSaleClosed,
				Label: "Satışa Kapalı",
				Tone:  application.ListingToneNeutral,
			},
			{
				// KİLİT ENGEL RENGİ: API'den açılmıyor; Hepsiburada
				// panelinden ya da destekten çözülüyor. `IsFrozen`
				// de bu kovaya düşüyor — ikisi de `kilitli` alt
				// durumu.
				Code:  application.ListingDetailLocked,
				Label: "Kilitli",
				Tone:  application.ListingToneBlocked,
				// SEBEP SÜZGECİ BURADA: kilidin sebebi
				// `lockReasons` ile geliyor (fiyat eşiği, belge
				// eksikliği…) ve bir kovada birkaç ayrı sebep var.
				HasReasons: true,
			},
		},
	},
	{
		Key:   application.ListingFilterKeyAPIStatus,
		Label: "API STATÜSÜ",
		Hint:  hbAPIStatusHint,
		// ÖĞE KODLARI HAM `productStatus` DEĞERLERİ: ekran süzgeci
		// onlarla çalışıyor ve kod `Code` alanında KAYBOLMUYOR.
		// Etiketler Hepsiburada'nın KENDİ PANEL ADLARI
		// (urun_yonetimi.md:223-225).
		//
		// SIRA KATALOG SÜRECİNİN SIRASI: yaratıldı → incelenecek →
		// eksik bilgi → eşleşen → ön katalog → reddedilen → satışa
		// hazır. Alfabetik sıralansaydı kullanıcı sürecin nerede
		// olduğunu okuyamazdı.
		Items: []application.ListingFilterItem{
			{
				Code:  hbStatusCreated,
				Label: "Yaratıldı",
				Tone:  application.ListingToneNeutral,
			},
			{
				Code:  hbStatusWaiting,
				Label: "İncelenecek",
				Tone:  application.ListingToneNeutral,
			},
			{
				// EKSİK BİLGİ UYARI RENGİ: kullanıcının yapabileceği
				// bir iş var — eksik alan doldurulup yeniden
				// gönderiliyor.
				Code:  hbStatusMissingInfo,
				Label: "Ürün bilgileri eksik",
				Tone:  application.ListingToneWarning,
			},
			{
				Code:  hbStatusPreMatched,
				Label: "Eşleşen",
				Tone:  application.ListingToneNeutral,
			},
			{
				Code:  hbStatusStaged,
				Label: "Ön katalog Eşleşen",
				Tone:  application.ListingToneNeutral,
			},
			{
				Code:  hbStatusRejected,
				Label: "Reddedilen Eşleşme",
				Tone:  application.ListingToneBlocked,
			},
			{
				// `MATCHED` = "Satışa Hazır" (urun_yonetimi.md:224).
				// İLAN DOĞDU AMA SATIŞTA OLMAYABİLİR: fiyat ve stok
				// ayrıca gönderiliyor. O yüzden bu kovada olan bir
				// ilan panel ekseninde "Satışa Kapalı" görünebiliyor
				// ve ikisi çelişmiyor — iki ayrı eksen.
				Code:  hbStatusMatched,
				Label: "Satışa Hazır",
				Tone:  application.ListingToneActive,
			},
		},
	},
}

// FilterGroups, Hepsiburada'nın süzgeç gruplarını verir.
func (a *HepsiburadaListingActions) FilterGroups() []application.ListingFilterGroup {
	return hbFilterGroups
}

// FilterCodes, bir ilanın hangi kovalara düştüğünü verir.
//
// BİR İLAN İKİ GRUPTA BİRDEN SAYILABİLİR ve bu doğru: katalog
// eksenindeki `MATCHED` bir ilan, panel ekseninde "Satışa Kapalı"
// olabiliyor. İki eksen birbirini kapsamıyor.
//
// HAM STATÜ KATALOG EKSENİNDEYSE `api_statu` DOLUYOR: değer zaten o
// eksenin kendi sabiti. Panel ekseni ise `Classify`'ın sonucundan
// geliyor — tükenen ve satışa kapalı ayrımı ham statüden değil
// `availableStock` sayısından türüyor ve o kural tek yerde, `Classify`
// içinde duruyor.
func (a *HepsiburadaListingActions) FilterCodes(
	in application.ListingStatusInput) map[string][]string {

	out := statusFilterCodes(a.Classify(in))

	// KATALOG EKSENİ AYRI ANAHTARA YAZILIYOR.
	//
	// Panel ekseninin kodu `Classify`'dan geliyor ve katalog
	// statüsündeki ilan orada `onay` kovasına düşüyor — oysa
	// Hepsiburada'nın panelinde öyle bir kova YOK. Panel ekseninden
	// çıkarılıyor ve kendi grubuna yazılıyor.
	if code, known := hbCatalogAxisCode(in.ExternalStatus); known {
		delete(out, application.ListingFilterKeyStatus)
		out[application.ListingFilterKeyAPIStatus] = []string{code}
	}
	return out
}

// hbCatalogAxisCode, ham statünün KATALOG ekseninde olup olmadığını
// söyler ve kodun tablodaki yazımını verir.
//
// BÜYÜK-KÜÇÜK HARF AYIRT EDİLMİYOR: izin matrisindeki `lookupStatus`
// ile aynı gerekçe.
func hbCatalogAxisCode(status string) (string, bool) {
	for _, code := range []string{
		hbStatusCreated, hbStatusWaiting, hbStatusMissingInfo,
		hbStatusPreMatched, hbStatusStaged, hbStatusRejected,
		hbStatusMatched,
	} {
		if strings.EqualFold(code, strings.TrimSpace(status)) {
			return code, true
		}
	}
	return "", false
}

// Hepsiburada'nın ADSIZ KOVALARINA BİZİM YAZDIĞIMIZ adlar.
//
// ⚠ ADR-0054 §1'DEN BİLİNÇLİ SAPMA, KULLANICININ KARARI. Kural
// "pazaryerinin statüsü çevrilmez" diyor ve geçerli — ama burada
// çevrilecek bir metin YOK. Hepsiburada bu iki kova için yalnız
// `IsSalable` bayrağını ve `availableStock` sayısını döndürüyor
// (pazaryeri_statu_islemleri.md §2, ⚠ notu). Seçenek "boş bırakmak"
// ile "kendi kelimemizi yazmak" arasındaydı; boş statü kullanıcıya
// hiçbir şey söylemiyordu.
//
// ADLAR HEPSİBURADA PANELİNİN KENDİ KOVA ADLARI: kullanıcı panelde
// "Tükendi" ve "Satışa Kapalı" görüyor, biz de onu yazıyoruz. Yani
// uydurulmuş bir kelime değil, panelin kelimesi — API'nin
// döndürmediği.
//
// HAM KARŞILIĞI KAYBOLMUYOR: hangi alanlardan türediği
// `StatusSource`'ta, çözülmemiş cevabın tamamı `raw_state`
// kolonunda duruyor.
//
// YALNIZ BU İKİ KOVA: Hepsiburada'nın metin döndürdüğü statüler
// (`MATCHED`, `WAITING`, `MISSING_INFO` …) aynen ham kalıyor ve bu
// adlar onlara hiç dokunmuyor.
const (
	hbLabelOutOfStock = "Tükendi"
	hbLabelSaleClosed = "Satışa Kapalı"
)

// hbStatusSource, adsız kovanın HANGİ HAM ALANLARDAN türediğini yazar.
//
// EKRAN İPUCUNDA GÖSTERİLİYOR: kullanıcı "bu adı siz mi uydurdunuz"
// diye sorduğunda cevabı burada. Pazaryerinin ham verisi hiçbir yerde
// kaybolmuyor.
//
// `IsSalable=false` SABİT: bu yola yalnız ilan satışta DEĞİLKEN
// giriliyor — kova zaten o bayraktan türüyor. Stok ve fiyat ise
// cevaptan geldiği gibi yazılıyor; gelmediyse "bilinmiyor".
func hbStatusSource(in application.ListingStatusInput) string {
	parcalar := []string{"IsSalable=false"}

	if in.Stock != nil {
		parcalar = append(parcalar,
			"availableStock="+strconv.FormatInt(*in.Stock, 10))
	} else {
		parcalar = append(parcalar, "availableStock=bilinmiyor")
	}
	if in.SalePrice != nil {
		parcalar = append(parcalar, "price="+in.SalePrice.String())
	}
	return strings.Join(parcalar, reasonSeparator)
}

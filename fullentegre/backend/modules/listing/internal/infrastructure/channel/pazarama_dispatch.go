// ROL:     DRIVEN ADAPTER
//          Pazarama ürün gönderimi: gönder, sonucu sor, ilanın durumunu
//          sor, izin matrisi, statü eşlemesi (change 20 · 5.13–5.17).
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
	"sync"
	"time"

	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/domain"
	"fullentegre/pkg/httpclient"
)

const (
	// pzCreatePath, ürün gönderim ucu.
	pzCreatePath = "/product/create"

	// pzBatchResultPath, ürün ekleme sonucu ucu.
	//
	// ⚠ FİYAT-STOK SONUCUYLA KARIŞTIRILMAMALI: fiyat ve stok
	// güncellemelerinin sonucu `listing-state/.../lake-projections`
	// ucundan soruluyor. Bu dosyanın eski hâli ürün eklemeyi de oraya
	// yönlendiriyordu; yanlıştı (ADR-0054).
	pzBatchResultPath = "/product/getProductBatchResult"

	// pzProductDetailPath, tek ürünün durumunu veren uç.
	pzProductDetailPath = "/product/getProductDetail"

	// pzMaxItems, tek istekte gönderilebilecek azami kalem.
	pzMaxItems = 500

	// pzTrackingWindow, takip anahtarının sorgulanabildiği süre.
	pzTrackingWindow = 4 * time.Hour

	// pzSendGap, iki ürün gönderimi arasındaki asgari aralık.
	// Belge satıcı bazında on saniye diyor.
	pzSendGap = 10 * time.Second

	// pzZeroGUID, tek ürün gönderiminde dönen boş anahtar.
	//
	// TEK ÜRÜN GÖNDERİMİNDE BATCH AÇILMIYOR: Pazarama sıfır GUID
	// döndürüyor ve sonucu ilk cevabın içinde veriyor. Bu anahtarla
	// sorgu yapılamaz; yapılırsa iş sonsuza kadar "sonuç bekleniyor"da
	// kalırdı.
	pzZeroGUID = "00000000-0000-0000-0000-000000000000"
)

// Pazarama'nın KENDİ durum açıklamaları (`stateDescription`).
//
// SAYISAL KOD DEĞİL AÇIKLAMA KULLANILIYOR: Pazarama `state` için tam
// bir kod listesi belgelemiyor (yalnız 3 = Onaylandı yazılı).
// Belgelenmemiş bir sayıyı statü diye saklamak, ileride anlamı
// değiştiğinde fark edilmeyen bir hata olurdu. `stateDescription`
// Pazarama'nın kullanıcıya gösterdiği kelimenin kendisi.
const (
	pzStatusApproved = "Onaylandı"
	pzStatusWaiting  = "Onay Bekliyor"
	pzStatusRejected = "Reddedildi"
)

// ── 5.13 Gönderim ─────────────────────────────────────────────────────

// PazaramaPublisher, ürünü Pazarama'ya gönderir.
//
// İSTEKLER ARASI ON SANİYE BEKLİYOR. Pazarama ürün ekleme belgesi
// satıcı bazında on saniyelik bir aralık koyuyor ve bu sınır YALNIZ
// ÜRÜN EKLEMEYE ait — kategori ve marka okumaları aynı sınıra tabi
// değil. Bu yüzden bekleme genel hız sınırına (pkg/httpclient)
// yazılmadı: oraya yazılsaydı günde bir koşan kategori ağacı senkronu
// da on saniyede bir isteğe düşer ve saatler sürerdi.
type PazaramaPublisher struct {
	client   doer
	baseURL  string
	tokenURL string

	// gap, iki gönderim arasındaki asgari aralık.
	gap time.Duration

	// mu ve lastSend, son gönderim anını koruyor. İki arka plan işi
	// aynı anda gönderirse ikisi de sınırı yerdi.
	mu       sync.Mutex
	lastSend time.Time
}

func NewPazaramaPublisher(c doer) *PazaramaPublisher {
	return &PazaramaPublisher{
		client: c, baseURL: pzBase, tokenURL: pzTokenBase,
		gap: pzSendGap,
	}
}

// SetSendGap, bekleme aralığını değiştirir. TESTTE SIFIRLANIYOR; üretimde
// çağrılmaz.
func (p *PazaramaPublisher) SetSendGap(d time.Duration) { p.gap = d }

// waitForGap, önceki gönderimden bu yana on saniye geçmesini bekler.
//
// CONTEXT İPTAL EDİLİRSE BEKLEME KESİLİYOR: uygulama kapanırken
// on saniye beklemenin anlamı yok.
func (p *PazaramaPublisher) waitForGap(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.gap <= 0 || p.lastSend.IsZero() {
		p.lastSend = time.Now()
		return nil
	}
	kalan := p.gap - time.Since(p.lastSend)
	if kalan > 0 {
		timer := time.NewTimer(kalan)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
		}
	}
	p.lastSend = time.Now()
	return nil
}

func (p *PazaramaPublisher) SetBaseURL(u string) {
	p.baseURL = u
	p.tokenURL = u
}

func (p *PazaramaPublisher) Channel() string {
	return domain.MarketplacePazarama
}

func (p *PazaramaPublisher) MaxItemsPerRequest() int { return pzMaxItems }

// pzCreateProduct, gönderim gövdesindeki tek kalem.
//
// ALAN ADLARI BÜYÜK HARFLE BAŞLIYOR: Pazarama belgesi hem `Name` hem
// `brandId` yazıyor; uç ikisini de kabul ediyor. Belgedeki örnek
// gövdeye birebir uyuluyor.
type pzCreateProduct struct {
	Name         string          `json:"Name"`
	DisplayName  string          `json:"DisplayName"`
	Description  string          `json:"Description"`
	BrandID      string          `json:"brandId"`
	Desi         int             `json:"Desi"`
	Code         string          `json:"Code"`
	GroupCode    string          `json:"groupCode"`
	StockCount   int             `json:"StockCount"`
	StockCode    string          `json:"stockCode"`
	VatRate      int             `json:"VatRate"`
	ListPrice    float64         `json:"ListPrice"`
	SalePrice    float64         `json:"SalePrice"`
	CurrencyType string          `json:"currencyType"`
	CategoryID   string          `json:"CategoryId"`
	Images       []pzCreateImage `json:"images"`
	Attributes   []pzCreateAttr  `json:"attributes"`
	Deliveries   []any           `json:"deliveries"`
}

type pzCreateImage struct {
	ImageURL string `json:"imageurl"`
}

// pzCreateAttr, öznitelik değeri.
//
// İKİSİ DE GUID: Pazarama serbest metin kabul etmiyor, hem özniteliğin
// hem değerin kimliği gerekiyor.
type pzCreateAttr struct {
	AttributeID      string `json:"attributeId"`
	AttributeValueID string `json:"attributeValueId"`
}

type pzCreateRequest struct {
	Products []pzCreateProduct `json:"products"`
}

// pzCreateResponse, gönderim cevabı.
//
// SONUÇ BURADA DA OLABİLİYOR: tek ürün gönderiminde `data.error`
// doluyor ve batch sorgusu yapılamıyor.
type pzCreateResponse struct {
	Data struct {
		BatchRequestID string `json:"batchRequestId"`
		CreationDate   string `json:"creationDate"`
		Error          struct {
			Errors  []string `json:"errors"`
			Message *string  `json:"message"`
		} `json:"error"`
	} `json:"data"`
	Success     bool   `json:"success"`
	Message     string `json:"message"`
	UserMessage string `json:"userMessage"`
}

// Publish, ürünü ve varyantlarını tek istekte gönderir.
func (p *PazaramaPublisher) Publish(ctx context.Context,
	creds map[string]string, req application.ChannelPublishRequest) (
	*application.DispatchHandle, error) {

	ctx = ensureContext(ctx)
	if len(req.Variants) == 0 {
		return nil, fmt.Errorf("pazarama gönderim: varyant yok")
	}
	if len(req.Variants) > pzMaxItems {
		return nil, fmt.Errorf("pazarama gönderim: %d varyant, azami %d",
			len(req.Variants), pzMaxItems)
	}

	// SINIRA UYULUYOR: önceki gönderimden bu yana on saniye geçmediyse
	// bekleniyor.
	if err := p.waitForGap(ctx); err != nil {
		return nil, err
	}

	token, err := pzToken(ctx, p.client, p.tokenURL, creds)
	if err != nil {
		return nil, err
	}

	desi := int(parseInt64(req.Template["desi"]))

	images := make([]pzCreateImage, 0, len(req.ImageURLs))
	for _, u := range req.ImageURLs {
		if strings.TrimSpace(u) == "" {
			continue
		}
		images = append(images, pzCreateImage{
			ImageURL: strings.TrimSpace(u),
		})
	}

	body := pzCreateRequest{
		Products: make([]pzCreateProduct, 0, len(req.Variants)),
	}
	for _, v := range req.Variants {
		item := pzCreateProduct{
			Name:        strings.TrimSpace(req.Title),
			DisplayName: strings.TrimSpace(req.Title),
			Description: req.Description,
			BrandID:     strings.TrimSpace(req.BrandID),
			Desi:        desi,
			Code:        strings.TrimSpace(v.Barcode),
			GroupCode:   strings.TrimSpace(req.GroupCode),
			StockCount:  int(parseInt64(v.Stock)),
			StockCode:   strings.TrimSpace(v.MerchantSKU),
			VatRate:     int(parseInt64(v.VATRate)),
			ListPrice:   parseFloat(v.ListPrice),
			SalePrice:   parseFloat(v.SalePrice),
			// PARA BİRİMİ "TRY": Pazarama belgesinde ISO kodu geçiyor,
			// n11'deki "TL" değil.
			CurrencyType: "TRY",
			CategoryID:   strings.TrimSpace(req.CategoryID),
			Images:       images,
			// TESLİMAT TİPLERİ PANELDEN: gönderimde boş liste gidiyor.
			Deliveries: []any{},
		}
		for _, a := range v.Attributes {
			id := strings.TrimSpace(a.ExternalID)
			valueID := strings.TrimSpace(a.ValueExternalID)
			if id == "" || valueID == "" {
				// SERBEST METİN GÖNDERİLMİYOR: Pazarama değerin
				// kimliğini istiyor, metni kabul etmiyor. Kimliği
				// olmayan değer atlanıyor ve eksik alanı Pazarama
				// kendi hata metniyle söylüyor.
				continue
			}
			item.Attributes = append(item.Attributes, pzCreateAttr{
				AttributeID:      id,
				AttributeValueID: valueID,
			})
		}
		body.Products = append(body.Products, item)
	}

	httpReq, err := postJSON(ctx, p.baseURL+pzCreatePath, body,
		func(c context.Context, method, u string, b io.Reader) (
			*http.Request, error) {
			return pzRequestBody(c, method, u, b, token)
		})
	if err != nil {
		return nil, err
	}

	resp, err := p.client.Do(ctx, httpclient.Key{
		Source: domain.MarketplacePazarama,
	}, httpReq)
	if err != nil {
		return nil, fmt.Errorf("pazarama gönderim çağrısı: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("pazarama gönderim %d: %s",
			resp.StatusCode, readErrorBody(resp.Body))
	}

	var decoded pzCreateResponse
	raw, err := decodeRaw(resp.Body, &decoded)
	if err != nil {
		return nil, fmt.Errorf("pazarama gönderim: %w", err)
	}

	key := strings.TrimSpace(decoded.Data.BatchRequestID)

	// SIFIR GUID: sonuç doğrudan bu cevapta. Anahtarla sorgu
	// yapılamayacağı için inline sonuç dönüyor.
	if key == "" || key == pzZeroGUID {
		return &application.DispatchHandle{
			Result: pzInlineResult(req, decoded, raw),
		}, nil
	}
	return &application.DispatchHandle{TrackingKey: key}, nil
}

// pzInlineResult, sıfır GUID'li cevaptan sonuç üretir.
//
// GÖNDERİLEN KALEMLERDEN KURULUYOR: Pazarama inline cevapta barkod
// başına satır vermiyor, yalnız bir hata listesi veriyor. Hata varsa
// gönderilen tek kalem reddedilmiş sayılıyor; sebep metni olduğu gibi
// taşınıyor.
func pzInlineResult(req application.ChannelPublishRequest,
	decoded pzCreateResponse, raw []byte) *application.DispatchResult {

	reasons := decoded.Data.Error.Errors
	if decoded.Data.Error.Message != nil {
		reasons = append(reasons, *decoded.Data.Error.Message)
	}
	if !decoded.Success && len(reasons) == 0 {
		// BAŞARISIZ AMA SEBEPSİZ: zarf mesajı tek kaynak kalıyor.
		reasons = append(reasons, firstNonEmpty(decoded.UserMessage,
			decoded.Message, "Pazarama isteği kabul etmedi."))
	}
	accepted := decoded.Success && len(reasons) == 0

	out := &application.DispatchResult{Finished: true, Raw: raw}
	for _, v := range req.Variants {
		out.Items = append(out.Items, application.DispatchItemResult{
			Barcode:     strings.TrimSpace(v.Barcode),
			MerchantSKU: strings.TrimSpace(v.MerchantSKU),
			Accepted:    accepted,
			Reasons:     uniqueReasons(reasons),
		})
	}
	return out
}

// ── 5.14 Sonuç ────────────────────────────────────────────────────────

// PazaramaDispatchResult, takip anahtarıyla gönderim sonucunu okur.
type PazaramaDispatchResult struct {
	client   doer
	baseURL  string
	tokenURL string
}

func NewPazaramaDispatchResult(c doer) *PazaramaDispatchResult {
	return &PazaramaDispatchResult{
		client: c, baseURL: pzBase, tokenURL: pzTokenBase,
	}
}

func (r *PazaramaDispatchResult) SetBaseURL(u string) {
	r.baseURL = u
	r.tokenURL = u
}

func (r *PazaramaDispatchResult) Channel() string {
	return domain.MarketplacePazarama
}

func (r *PazaramaDispatchResult) TrackingWindow() time.Duration {
	return pzTrackingWindow
}

// pzBatchResult, sonuç cevabı.
type pzBatchResult struct {
	Data struct {
		// Status: 1 InProgress · 2 Done · 3 Error.
		Status          int    `json:"status"`
		BatchRequestID  string `json:"batchRequestId"`
		TotalCount      int    `json:"totalCount"`
		SuccessfulCount int    `json:"successfulCount"`
		FailedCount     int    `json:"failedCount"`
		FailedProducts  []struct {
			ProductName string `json:"productName"`
			ProductCode string `json:"productCode"`
			ErrorReason string `json:"errorReason"`
		} `json:"failedProducts"`
		CreationDate string `json:"creationDate"`
	} `json:"data"`
	Success bool `json:"success"`
}

// ReadResult, anahtarla sonucu sorar.
func (r *PazaramaDispatchResult) ReadResult(ctx context.Context,
	creds map[string]string, trackingKey string) (
	*application.DispatchResult, error) {

	ctx = ensureContext(ctx)
	key := strings.TrimSpace(trackingKey)
	if key == "" || key == pzZeroGUID {
		// SIFIR GUID SORGULANMIYOR: sonuç gönderim cevabındaydı.
		return nil, fmt.Errorf(
			"pazarama sonuç: tek ürün gönderiminde batch sorgusu yapılmaz")
	}

	token, err := pzToken(ctx, r.client, r.tokenURL, creds)
	if err != nil {
		return nil, err
	}

	target := fmt.Sprintf("%s%s?BatchRequestId=%s", r.baseURL,
		pzBatchResultPath, url.QueryEscape(key))
	req, err := pzRequestBody(ctx, http.MethodGet, target, nil, token)
	if err != nil {
		return nil, err
	}

	resp, err := r.client.Do(ctx, httpclient.Key{
		Source: domain.MarketplacePazarama,
	}, req)
	if err != nil {
		return nil, fmt.Errorf("pazarama sonuç çağrısı: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("pazarama sonuç %d: %s", resp.StatusCode,
			readErrorBody(resp.Body))
	}

	var decoded pzBatchResult
	raw, err := decodeRaw(resp.Body, &decoded)
	if err != nil {
		return nil, fmt.Errorf("pazarama sonuç: %w", err)
	}

	out := &application.DispatchResult{
		// 2 Done, 3 Error: ikisi de bitti demek. 1 InProgress sürüyor.
		Finished: decoded.Data.Status == 2 || decoded.Data.Status == 3,
		Raw:      raw,
	}

	// AYNI BARKOD İÇİN BİRDEN ÇOK SATIR GELEBİLİYOR: belgedeki örnekte
	// aynı `productCode` iki ayrı sebeple iki kez geçiyor. Sebepler
	// barkod altında toplanıyor, satırlar değil.
	order := make([]string, 0, len(decoded.Data.FailedProducts))
	byCode := map[string][]string{}
	for _, f := range decoded.Data.FailedProducts {
		code := strings.TrimSpace(f.ProductCode)
		if _, seen := byCode[code]; !seen {
			order = append(order, code)
		}
		byCode[code] = append(byCode[code],
			strings.TrimSpace(f.ErrorReason))
	}
	for _, code := range order {
		out.Items = append(out.Items, application.DispatchItemResult{
			Barcode:  code,
			Accepted: false,
			Reasons:  uniqueReasons(byCode[code]),
		})
	}

	// BAŞARILI KALEMLER LİSTELENMİYOR: Pazarama yalnız başarısızları
	// döndürüyor, `successfulCount` sayıyı veriyor ama hangi barkodlar
	// olduğunu söylemiyor. Uydurulmuş bir eşleşme yerine sayı ham
	// gövdede bırakılıyor; başarılı kalemler mutabakat sorgusundan
	// öğreniliyor.
	return out, nil
}

// ── 5.15 İlan durumu ──────────────────────────────────────────────────

// PazaramaListing, ilanı barkodla sorar.
type PazaramaListing struct {
	client   doer
	baseURL  string
	tokenURL string

	// gap, iki okuma arasındaki asgari aralık.
	//
	// PAZARAMA İSTEKLER ARASI ON SANİYE İSTİYOR, satıcı bazında
	// (pazaryeri_statu_islemleri.md §0 · Hız sınırı). Mağazanın
	// tamamını okumak peş peşe onlarca istek demek ve aralık
	// gözetilmezse Pazarama isteği reddediyor.
	gap requestGap
}

func NewPazaramaListing(c doer) *PazaramaListing {
	return &PazaramaListing{
		client: c, baseURL: pzBase, tokenURL: pzTokenBase,
		gap: requestGap{gap: pzSendGap},
	}
}

// SetPullGap, okuma aralığını değiştirir. TESTTE SIFIRLANIYOR; üretimde
// çağrılmaz — sıfır aralıkla koşan bir test on saniye beklemiyor.
func (l *PazaramaListing) SetPullGap(d time.Duration) {
	l.gap = requestGap{gap: d}
}

func (l *PazaramaListing) SetBaseURL(u string) {
	l.baseURL = u
	l.tokenURL = u
}

func (l *PazaramaListing) Channel() string {
	return domain.MarketplacePazarama
}

// pzProductDetail, tek ürün sorgusu cevabı.
type pzProductDetail struct {
	Data struct {
		Name      string `json:"name"`
		Code      string `json:"code"`
		StockCode string `json:"stockCode"`
		GroupCode string `json:"groupCode"`
		// State sayısal; kod listesi belgelenmemiş.
		State int `json:"state"`
		// StateDescription Pazarama'nın kendi kelimesi.
		StateDescription  string `json:"stateDescription"`
		WaitingApproveExp string `json:"waitingApproveExp"`
		IsCatalogProduct  bool   `json:"isCatalogProduct"`
	} `json:"data"`
	Success bool `json:"success"`
}

// ReadByCode, barkoddan ilanı sorar. İlan yoksa nil döner.
func (l *PazaramaListing) ReadByCode(ctx context.Context,
	creds map[string]string, barcode, merchantSKU string) (
	*application.ListingState, error) {

	ctx = ensureContext(ctx)
	// BARKOD KİMLİK: Pazarama ürünü `Code` ile soruyor, stok koduyla
	// değil.
	code := strings.TrimSpace(barcode)
	if code == "" {
		return nil, fmt.Errorf("pazarama ilan: barkod yok")
	}

	token, err := pzToken(ctx, l.client, l.tokenURL, creds)
	if err != nil {
		return nil, err
	}

	payload := map[string]string{"Code": code}
	req, err := postJSON(ctx, l.baseURL+pzProductDetailPath, payload,
		func(c context.Context, method, u string, b io.Reader) (
			*http.Request, error) {
			return pzRequestBody(c, method, u, b, token)
		})
	if err != nil {
		return nil, err
	}

	resp, err := l.client.Do(ctx, httpclient.Key{
		Source: domain.MarketplacePazarama,
	}, req)
	if err != nil {
		return nil, fmt.Errorf("pazarama ilan çağrısı: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("pazarama ilan %d: %s", resp.StatusCode,
			readErrorBody(resp.Body))
	}

	var decoded pzProductDetail
	raw, err := decodeRaw(resp.Body, &decoded)
	if err != nil {
		return nil, fmt.Errorf("pazarama ilan: %w", err)
	}
	if strings.TrimSpace(decoded.Data.Code) == "" {
		// İLAN YOK — HATA DEĞİL.
		return nil, nil
	}

	status := strings.TrimSpace(decoded.Data.StateDescription)
	if status == "" {
		// AÇIKLAMA BOŞSA sayıya düşülüyor — ama uydurma bir ad
		// verilmiyor, sayının kendisi yazılıyor. Ekran bunu tanımaz ve
		// bütün düğmeleri kapatır; doğrusu da bu.
		status = fmt.Sprintf("state:%d", decoded.Data.State)
	}

	return &application.ListingState{
		// KİMLİK OLARAK BARKOD: Pazarama ürün detayında ayrı bir ilan
		// kimliği döndürmüyor; kendi kimliği barkodun kendisi.
		ExternalID: strings.TrimSpace(decoded.Data.Code),
		Status:     status,
		// BAŞLIK `name` ALANINDAN, `displayName`'DEN DEĞİL. Tekli ürün
		// filtreleme cevabı ikisini de döndürüyor (belge: pazarama/
		// 04_Urun_Entegrasyonu/13_tekli_urun_filtreleme.md). `name`
		// ürünün kendi adı; `displayName` vitrinde gösterilen ad ve
		// belgede ikisinin ne zaman ayrıştığı yazılı değil. Doğrulanmış
		// olan alan seçiliyor, tahmin edilen değil.
		Title: strings.TrimSpace(decoded.Data.Name),
		// ⚠ RET SEBEBİ ALANI DOĞRULANMADI (design.md açık soru 5):
		// `waitingApproveExp` onay bekleme açıklaması diye
		// belgeleniyor, ret sebebinin de buradan gelip gelmediği
		// yazılı değil.
		Reasons: uniqueReasons([]string{decoded.Data.WaitingApproveExp}),
		Raw:     raw,
	}, nil
}

// ── 5.16 İzin matrisi ─────────────────────────────────────────────────

// PazaramaListingActions, ham statüde hangi işlere izin verildiğini
// söyler.
//
// TABLO BELGEDEN GELİYOR: pazaryeri_statu_islemleri.md §4'teki "Panel
// statüsüne göre" tablosu.
type PazaramaListingActions struct{ matrix actionMatrix }

func NewPazaramaListingActions() *PazaramaListingActions {
	return &PazaramaListingActions{matrix: actionMatrix{
		allowed: map[string][]application.ListingAction{
			// Onaylandı: satıştaki, satışa kapalı ve stoğu biten
			// kovalarının üçü de onaylı ürün. Belge üçüne de aynı
			// işleri veriyor.
			//
			// İÇERİK YOK: Pazarama'nın içerik güncelleme ucu HİÇ YOK.
			// Başlık, açıklama ve görsel yalnız panelden değişiyor.
			//
			// SİLME YOK: kalıcı silme servisi yok. Satıştan düşürmek
			// stok sıfırlamak ya da satışa kapatmak demek.
			pzStatusApproved: {
				application.ListingActionStock,
				application.ListingActionPrice,
				application.ListingActionOpenSale,
				application.ListingActionCloseSale,
			},
			// Onay bekliyor: canlı API fiyat ve stoğu reddediyor —
			// "Ürün onayda olduğu için fiyat ve stok bilgisi
			// güncellenemedi".
			pzStatusWaiting:  {},
			pzStatusRejected: {},
		},
		reasons: map[string]string{
			pzStatusApproved: "Ürün Pazarama'da onaylı. Pazarama'nın " +
				"içerik güncelleme servisi yok: başlık, açıklama ve " +
				"görsel yalnız Pazarama panelinden değiştirilebiliyor. " +
				"Kalıcı silme servisi de yok; ürünü satıştan düşürmek " +
				"için stok sıfırlanır ya da satışa kapatılır.",
			pzStatusWaiting: "Ürün Pazarama onay sürecinde. Pazarama bu " +
				"durumda fiyat ve stok güncellemesini reddediyor.",
			pzStatusRejected: "Pazarama ürünü reddetti. Düzeltme " +
				"Pazarama panelinden yapılıyor; API'den içerik " +
				"güncelleme yolu yok.",
		},
		unknownReason: "Pazarama bu ürün için tanımadığımız bir durum " +
			"bildirdi. Hangi işlemlere izin verildiği bilinmediği için " +
			"hepsi kapatıldı.",
	}}
}

func (a *PazaramaListingActions) Channel() string {
	return domain.MarketplacePazarama
}

func (a *PazaramaListingActions) AllowedActions(
	externalStatus string) []application.ListingAction {
	return a.matrix.allowedActions(externalStatus)
}

func (a *PazaramaListingActions) ActionReason(externalStatus string,
	action application.ListingAction) string {
	return a.matrix.actionReason(externalStatus, action)
}

// ── 5.17 Ham statü → üst kova · alt durum · alan izni ──────────────────

// pzEditable, onaylı üründe güncellenebilen alanlar.
//
// KAYNAK: pazaryeri_statu_islemleri.md §4 · "Alan alan güncelleme izni",
// `Onaylandı` satırı.
//
// İÇERİK HİÇ YOK: Pazarama'nın içerik güncelleme ucu bulunmuyor. Başlık,
// açıklama, görsel, kategori, marka ve özellik yalnız `product/create`
// ile, yani ilk gönderimde giriyor; sonra değişmiyor. Dört pazaryeri
// içinde içerik güncellemesi hiç olmayan tek yer.
//
// FİYAT VE STOK AYRI SERVİSLERDEN gidiyor (`updatePrice-v2`,
// `updateStock-v2`), KDV ayrı bir uçtan (`PUT /product/vatRate/bulk`).
var pzEditable = []string{
	application.ListingFieldListPrice,
	application.ListingFieldSalePrice,
	application.ListingFieldStock,
	application.ListingFieldVATRate,
}

// pzStatusTable, Pazarama ham statüsünden ekranın okuduğu alanlara.
//
// KAYNAK: pazaryeri_statu_islemleri.md §4 · "Üst kova ve alt durum nasıl
// türüyor".
//
// BELGEDEKİ ALTI SATIRIN ÜÇÜ BURADA YOK ve üçü de aynı sebeple:
// kaynakları DOĞRULANMADI.
//
//  1. Satır 1 (`Reddedildi` → revize_gerekli). `Reddedildi` Pazarama
//     belgelerinde bir `stateDescription` değeri olarak GEÇMİYOR.
//     Kodumuzda sabit olarak duruyor ama kaynağı yok; canlı hesapta
//     reddedilmiş bir ürünün alanına bakılmadan satır yazılmıyor.
//     Böyle bir ilan boş kova dönüyor — ilanı gizlemiyor, yalnız kova
//     yazmıyor.
//  2. Satır 3 (marka ihlali). Pazarama bunun için statü kodu
//     döndürmüyor; kova üç serbest metin alanının İÇİNDEN kelime
//     aranarak türetiliyordu. Pazarama cümleyi değiştirdiğinde kova
//     sessizce kayboluyor.
//  3. Satır 4 (`productStatus = 10` → satışa kapalı). `productStatus`
//     YAZMA yönünde belgeli (1 = aç, 10 = kapat); okuma yönünde onaylı
//     liste bu alanı `0` basıyor ve 1/10 değerinin nereden geldiği
//     resmi belgede yazılı değil.
//
// `Onaylandı` SATIRININ ALT DURUMU: belge satır 5 ve 6 aynı ham
// statüye düşüyor; ayrımı `stockCount` yapıyor ve o ayrım pzClassify
// içinde.
var pzStatusTable = statusTable{rows: map[string]statusRow{
	// Belge satır 6: onaylı, kalan.
	pzStatusApproved: {
		group:  application.ListingGroupActive,
		fields: pzEditable,
	},
	// Belge satır 2: onaysız listedeki kalan.
	pzStatusWaiting: {
		group:  application.ListingGroupApproval,
		detail: application.ListingDetailPendingApproval,
	},
}}

// pzReasonOutOfStock, stoğu biten ilanda kullanıcıya yazılan metin.
//
// Pazarama'nın sebep alanı YOK (pazaryeri_statu_islemleri.md §4 ·
// "Sebep metni hangi alandan okunuyor", `tukendi` satırı).
const pzReasonOutOfStock = "Pazarama'da ilanın stoğu bitti. Stok " +
	"yazılınca ilan satıştaki ürünlere dönüyor."

// Classify, ham statüyü ekranın okuduğu alanlara indirir.
//
// TÜKENEN × FİYAT KESİŞİMİ PAZARAMA'DA YOK: sıfır fiyatlı ürün
// oluşmuyor ve panelde "fiyatı girilmesi gerekenler" diye bir kova
// bulunmuyor. Fiyat kilidi de ayrı bir kova değil — satıcının kendi
// kurduğu tarihli kilit; kilitli üründe stok yine gidiyor.
func (a *PazaramaListingActions) Classify(
	in application.ListingStatusInput) application.ListingStatusView {

	row, known := pzStatusTable.lookup(in.ExternalStatus)
	if !known {
		return application.ListingStatusView{Reason: in.Reason}
	}

	view := application.ListingStatusView{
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

	// Belge satır 5: onaylı ve stockCount <= 0 → tükendi.
	if strings.EqualFold(strings.TrimSpace(in.ExternalStatus),
		pzStatusApproved) && zeroStock(in.Stock) {

		view.Group = application.ListingGroupPassive
		view.Detail = application.ListingDetailOutOfStock
		view.Reason = firstNonEmpty(in.Reason, pzReasonOutOfStock)
	}
	return view
}

// ── Ortak ─────────────────────────────────────────────────────────────

// pzRequestBody, jetonlu Pazarama isteği kurar.
func pzRequestBody(ctx context.Context, method, target string,
	body io.Reader, token string) (*http.Request, error) {

	req, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		return nil, fmt.Errorf("pazarama isteği kurulamadı: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	return req, nil
}

// ── 11.2 Mağazadaki bütün ilanlar ─────────────────────────────────────

const (
	// pzApprovedPath, ONAYLI ürün listesi ucu.
	pzApprovedPath = "/product/products/approved"

	// pzUnapprovedPath, ONAYSIZ ürün listesi ucu.
	//
	// AYRI UÇ VE AYRI SAYFALAMA: eski tek `product/products` servisi
	// ikiye ayrıldı; onaylı imleçle, onaysız sayfa numarasıyla
	// çalışıyor (12_urun_listeleme_onayli_onaysiz.md).
	pzUnapprovedPath = "/product/products/unapproved"

	// pzPullPageSize, iki ucun da sayfa boyu.
	//
	// BELGEDE AZAMİ 100: "Her istekte maksimum 100 adet (Size=100)
	// ürün çekilebilir" (12_urun_listeleme_onayli_onaysiz.md).
	pzPullPageSize = 100
)

// pzCatalogPage, ilan listesi cevabı.
//
// İKİ AYRI GÖVDE BİÇİMİ TEK TİPTE: onaylı uç `data.sellerProducts` ve
// `data.nextCursor` döndürüyor, onaysız uç `data`yı düz dizi olarak
// veriyor ve sayfa sayaçlarını üst seviyeye koyuyor. Belgedeki iki
// örnek cevap bunu açıkça gösteriyor. İki ayrı tip yazmak yerine ikisi
// de okunuyor; dolu olan kullanılıyor.
type pzCatalogPage struct {
	Data struct {
		SellerProducts []pzCatalogItem `json:"sellerProducts"`
		NextCursor     *string         `json:"nextCursor"`
	} `json:"data"`

	HasNextPage bool `json:"hasNextPage"`
	TotalPages  int  `json:"totalPages"`
}

// pzCatalogItem, listedeki tek ilan.
type pzCatalogItem struct {
	Name        string `json:"name"`
	DisplayName string `json:"displayName"`

	// Code, Pazarama'nın BARKOD alanı. Pazarama ürünü bu kodla
	// soruyor ve ayrı bir ilan kimliği döndürmüyor.
	Code      string `json:"code"`
	StockCode string `json:"stockCode"`
	GroupCode string `json:"groupCode"`

	StockCount int64   `json:"stockCount"`
	ListPrice  float64 `json:"listPrice"`
	SalePrice  float64 `json:"salePrice"`

	// State sayısal; kod listesi belgelenmemiş (yalnız 3 = Onaylandı
	// yazılı). Statü olarak SAYI DEĞİL metin saklanıyor.
	State int `json:"state"`

	// Status, Pazarama'nın metin durum alanı. Örnek cevapta `null`
	// geliyor; dolu geldiğinde o kullanılıyor.
	Status string `json:"status"`

	// StateDescription, tekli sorgunun döndürdüğü açıklama. Liste
	// ucunda belgede yok ama gelirse okunuyor.
	StateDescription string `json:"stateDescription"`

	// Images, görseller. Belgedeki tam alan şemasında
	// `images[].imageUrl` ve `sortOrder` duruyor
	// (12_urun_listeleme_onayli_onaysiz.md).
	Images []struct {
		ImageURL  string `json:"imageUrl"`
		SortOrder int    `json:"sortOrder"`
	} `json:"images"`

	// WaitingApproveExp, onay bekleme / ret açıklaması.
	//
	// ⚠ RET SEBEBİNİN DE BU ALANDAN GELDİĞİ DOĞRULANMADI
	// (design.md açık soru 5): belge alanı "onay bekleme / red
	// açıklaması" diye tarif ediyor ama ikisinin de buradan geldiği
	// açıkça yazmıyor.
	WaitingApproveExp string `json:"waitingApproveExp"`
}

// ListAll, mağazadaki bütün ilanları okur.
//
// İKİ AYRI UÇ VE İKİ AYRI SAYFALAMA YÖNTEMİ:
//
//   - ONAYLI (`products/approved`): İMLEÇ. Cevaptaki `nextCursor`
//     bir sonraki isteğe `Cursor` parametresi olarak veriliyor.
//     "Kalan ürün sayısı 100'den az olduğunda veya çekilecek ürün
//     kalmadığında nextCursor alanı null döner."
//   - ONAYSIZ (`products/unapproved`): SAYFA NUMARASI. Standart
//     `pageIndex` ve `pageSize`.
//
// İkisi tek döngüye sığmıyor; o yüzden iki ayrı geçiş var. Yalnız biri
// okunsaydı onay sürecindeki ilanlar — yani kullanıcıyı en çok
// ilgilendirenler — hiç çekilmezdi.
//
// İSTEKLER ARASI ON SANİYE: Pazarama'nın kuralı satıcı bazında
// (pazaryeri_statu_islemleri.md §0). Aralık `requestGap` ile
// bekleniyor; pkg/httpclient'ın saniyedeki istek sınırı bu kuralı
// karşılamıyor çünkü token bucket biriken jetonları peş peşe harcıyor.
func (l *PazaramaListing) ListAll(ctx context.Context,
	creds map[string]string,
	yield func(application.ChannelListingRecord) error) error {

	ctx = ensureContext(ctx)

	token, err := pzToken(ctx, l.client, l.tokenURL, creds)
	if err != nil {
		return err
	}

	if err := l.pullApproved(ctx, token, yield); err != nil {
		return err
	}
	return l.pullUnapproved(ctx, token, yield)
}

// pullApproved, onaylı ilanları İMLEÇLE dolaşır.
func (l *PazaramaListing) pullApproved(ctx context.Context, token string,
	yield func(application.ChannelListingRecord) error) error {

	cursor := ""
	for tur := 0; tur < maxPullPages; tur++ {
		q := url.Values{}
		q.Set("Size", strconv.Itoa(pzPullPageSize))
		if cursor != "" {
			q.Set("Cursor", cursor)
		}

		page, raw, err := l.pullPage(ctx, token,
			l.baseURL+pzApprovedPath+"?"+q.Encode())
		if err != nil {
			return err
		}

		items := page.Data.SellerProducts
		if len(items) == 0 {
			return nil
		}
		hamlar := pzItemRaws(raw)
		for i, it := range items {
			if err := pzYield(it, pzStatusApproved,
				pullItemRaw(hamlar, i), yield); err != nil {
				return err
			}
		}

		// `nextCursor` NULL = BİTTİ. Belgenin kendi tarifi; sayfa
		// sayısına bakılmıyor çünkü imleçli uç onu vermiyor.
		if page.Data.NextCursor == nil ||
			strings.TrimSpace(*page.Data.NextCursor) == "" {
			return nil
		}
		cursor = strings.TrimSpace(*page.Data.NextCursor)
	}
	return errTooManyPages("pazarama")
}

// pullUnapproved, onaysız ilanları SAYFA NUMARASIYLA dolaşır.
//
// STATÜ "Onay Bekliyor" VARSAYILMIYOR, kaydın kendi alanından
// okunuyor: onaysız havuzda hem onay bekleyen hem REDDEDİLEN ilan
// duruyor (belge: "Onay sürecinde olan veya onaylanmamış (reddedilen)
// ürünler"). İkisini tek statüye yazmak, reddedilmiş bir ilanı onay
// bekliyor göstermek olurdu.
func (l *PazaramaListing) pullUnapproved(ctx context.Context, token string,
	yield func(application.ChannelListingRecord) error) error {

	for page := 0; page < maxPullPages; page++ {
		q := url.Values{}
		q.Set("pageIndex", strconv.Itoa(page))
		q.Set("pageSize", strconv.Itoa(pzPullPageSize))

		decoded, raw, err := l.pullPage(ctx, token,
			l.baseURL+pzUnapprovedPath+"?"+q.Encode())
		if err != nil {
			return err
		}

		items := decoded.Data.SellerProducts
		if len(items) == 0 {
			return nil
		}
		hamlar := pzItemRaws(raw)
		for i, it := range items {
			if err := pzYield(it, pzStatusWaiting,
				pullItemRaw(hamlar, i), yield); err != nil {
				return err
			}
		}

		if len(items) < pzPullPageSize || !decoded.HasNextPage {
			return nil
		}
	}
	return errTooManyPages("pazarama")
}

// pullPage, tek bir sayfayı okur.
//
// İKİ GÖVDE BİÇİMİ BURADA BİRLEŞİYOR: onaysız uç `data`yı düz dizi
// olarak veriyor; o biçim `pzCatalogPage.Data` nesnesine çözülemiyor
// ve ikinci bir denemeyle diziye okunup aynı alana taşınıyor. Çağıran
// iki biçimi görmüyor.
func (l *PazaramaListing) pullPage(ctx context.Context,
	token, target string) (pzCatalogPage, []byte, error) {

	if err := ctx.Err(); err != nil {
		return pzCatalogPage{}, nil, err
	}
	if err := l.gap.wait(ctx); err != nil {
		return pzCatalogPage{}, nil, err
	}

	req, err := pzRequestBody(ctx, http.MethodGet, target, nil, token)
	if err != nil {
		return pzCatalogPage{}, nil, err
	}
	resp, err := l.client.Do(ctx, httpclient.Key{
		Source: domain.MarketplacePazarama,
	}, req)
	if err != nil {
		return pzCatalogPage{}, nil, fmt.Errorf(
			"pazarama ilan listesi çağrısı: %w", err)
	}
	raw, err := readPullBody("pazarama", resp)
	if err != nil {
		return pzCatalogPage{}, nil, err
	}
	if raw == nil {
		return pzCatalogPage{}, nil, nil
	}

	var decoded pzCatalogPage
	if err := json.Unmarshal(raw, &decoded); err == nil &&
		len(decoded.Data.SellerProducts) > 0 {
		return decoded, raw, nil
	}

	// İKİNCİ BİÇİM: `data` düz dizi.
	var duz struct {
		Data        []pzCatalogItem `json:"data"`
		HasNextPage bool            `json:"hasNextPage"`
		TotalPages  int             `json:"totalPages"`
	}
	if err := json.Unmarshal(raw, &duz); err != nil {
		return pzCatalogPage{}, raw, pullDecodeError("pazarama", raw, err)
	}
	decoded.Data.SellerProducts = duz.Data
	decoded.HasNextPage = duz.HasNextPage
	decoded.TotalPages = duz.TotalPages
	return decoded, raw, nil
}

// pzYield, bir kaydı ilan kaydına çevirip çağırana verir.
func pzYield(it pzCatalogItem, havuzStatusu string, raw []byte,
	yield func(application.ChannelListingRecord) error) error {

	// HAM STATÜ SIRASI: önce kaydın kendi metin alanları, sonra
	// havuzun söylediği. SAYI HİÇ KULLANILMIYOR — `state` kod listesi
	// belgelenmemiş ve belgelenmemiş bir sayının anlamı ileride
	// sessizce değişebiliyor (ADR-0054 §1).
	status := strings.TrimSpace(it.StateDescription)
	if status == "" {
		status = strings.TrimSpace(it.Status)
	}
	if status == "" {
		status = havuzStatusu
	}

	barcode := strings.TrimSpace(it.Code)
	sku := strings.TrimSpace(it.StockCode)

	kayit := application.ChannelListingRecord{
		// KİMLİK BARKOD: Pazarama ayrı bir ilan kimliği döndürmüyor,
		// kendi kimliği `Code` alanının kendisi.
		ExternalKey: pullKey("", barcode, sku),
		ExternalID:  barcode,
		Barcode:     barcode,
		MerchantSKU: sku,
		// BAŞLIK `name` ALANINDAN, `displayName`'DEN DEĞİL: belgede
		// ikisinin ne zaman ayrıştığı yazılı değil ve doğrulanmış
		// olan alan seçiliyor.
		Title:     strings.TrimSpace(it.Name),
		Status:    status,
		Reason:    strings.TrimSpace(it.WaitingApproveExp),
		Stock:     stockPtr(it.StockCount),
		ListPrice: moneyFromFloat(it.ListPrice),
		SalePrice: moneyFromFloat(it.SalePrice),
		ImageURL:  pzFirstImage(it),
		Raw:       raw,
	}
	if kayit.ExternalKey == "" {
		// KİMLİKSİZ İLAN ATLANIYOR: tekillik anahtarı o alan.
		return nil
	}
	return yield(kayit)
}

// SplitReasons, ham sebep metnini ayrı sebeplere böler.
//
// Pazarama HATA KODU VERMİYOR (ADR-0054 §4): sebep serbest metin, o
// yüzden `Code` boş kalıyor ve ekran süzgeci sebebi metniyle süzüyor.
// Metin çevrilmiyor, olduğu gibi taşınıyor (ADR-0054 §1).
func (a *PazaramaListingActions) SplitReasons(
	raw string) []application.ListingReason {

	return splitPlainReasons(raw)
}

// pzFirstImage, ilanın ilk görselini verir.
//
// SIRA ALANINA BAKILMIYOR: Pazarama `sortOrder` döndürüyor ama
// belgedeki örnek cevapta sıralamanın garantili olup olmadığı yazılı
// değil. Listenin ilk dolu elemanı alınıyor; ekranda gösterilecek tek
// bir küçük resim için bu yeterli ve varsayım üretmiyor.
func pzFirstImage(it pzCatalogItem) string {
	urls := make([]string, 0, len(it.Images))
	for _, img := range it.Images {
		urls = append(urls, img.ImageURL)
	}
	return firstImage(urls)
}

// ── Süzgeç grupları ───────────────────────────────────────────────────

// pzFilterGroups, Pazarama panelinin kovaları.
//
// TEK GRUP: Pazarama'da yalnız API'de var olan bir eksen yok; onay
// süreci panelde "Onay Bekleyenler" kovası olarak duruyor.
//
// DÖRT KOVA YAZILI, ALTI DEĞİL. Kullanıcının panelinde altı kova var
// ama ikisinin API karşılığı BELGEDE YOK ve uydurulmuyor:
//
//   - "Marka İhlali" RESMİ BİR ALAN DEĞİL. Belge açıkça yazıyor:
//     "Resmi bir productStatus kodu değil; onay açıklaması
//     metninden türetilir" (pazaryeri_statu_islemleri.md §4).
//     Serbest metinden kova türetmek, pazaryerinin haber vermeden
//     değiştirdiği bir metne davranış bağlamak olurdu (ADR-0054 §4)
//     ve metin değiştiği gün kova sessizce boşalırdı. O ilanlar
//     "Satışa Kapalı Ürünler" kovasında, SEBEP METİNLERİYLE
//     birlikte duruyor — kullanıcı marka ihlalini sebep süzgecinden
//     seçebiliyor.
//   - "Değişiklik" kovasının hiçbir API karşılığı belgede geçmiyor.
//     Pazarama belgelerinde "revision" yalnız İADE akışında var
//     (`POST /order/api/refund/revision`), ürün statüsünde değil.
//
// ÜÇ KOVA AYNI HAM STATÜDE: "Satıştaki", "Satışa Kapalı" ve "Stoğu
// Bitenler" üçü de `Onaylandı` ilanlar; ayrım `productStatus` ve
// `stockCount` sayılarından türüyor (pazaryeri_statu_islemleri.md
// §4). O yüzden kodlar ham statü değil, bizim kova kodlarımız.
//
// DÜZ LİSTE, ALT KOVA YOK: Pazarama panelinde kovalar yan yana
// duruyor, iç içe değil.
var pzFilterGroups = []application.ListingFilterGroup{{
	Key: application.ListingFilterKeyStatus,
	Items: []application.ListingFilterItem{
		{
			Code:  application.ListingGroupActive,
			Label: "Satıştaki Ürünlerim",
			Tone:  application.ListingToneActive,
		},
		{
			Code:  application.ListingDetailSaleClosed,
			Label: "Satışa Kapalı Ürünler",
			Tone:  application.ListingToneNeutral,
			// SEBEP SÜZGECİ BURADA: panelin "Marka İhlali"
			// kovasının ilanları bu kovada ve sebep metniyle
			// duruyor; kullanıcı marka ihlalini buradan süzüyor.
			HasReasons: true,
		},
		{
			// STOĞU BİTEN UYARI RENGİ: stok yazılınca ilan satıştaki
			// kovasına dönüyor (belge: "Stok dolunca satıştaki
			// sekmeye döner").
			Code:  application.ListingDetailOutOfStock,
			Label: "Stoğu Bitenler",
			Tone:  application.ListingToneWarning,
		},
		{
			Code:  application.ListingDetailPendingApproval,
			Label: "Onay Bekleyenler",
			Tone:  application.ListingToneNeutral,
			// SEBEP SÜZGECİ BURADA: bekleme açıklaması
			// `waitingApproveExp` ile geliyor.
			HasReasons: true,
		},
	},
}}

// FilterGroups, Pazarama'nın süzgeç gruplarını verir.
func (a *PazaramaListingActions) FilterGroups() []application.ListingFilterGroup {
	return pzFilterGroups
}

// FilterCodes, bir ilanın hangi kovaya düştüğünü verir.
//
// REDDEDİLEN İLAN HİÇBİR KOVAYA DÜŞMÜYOR ve bu bilerek böyle:
// Pazarama panelinde "Reddedilen" diye bir kova yok ve belge o
// ilanların panelde hangi kovada göründüğünü YAZMIYOR. Uydurulmuş bir
// kovaya koymak, kullanıcıyı yanlış sayıya baktırmak olurdu. O ilanlar
// süzgeçsiz listede, ham statüleri ("Reddedildi") ve sebep metinleriyle
// birlikte görünüyor.
func (a *PazaramaListingActions) FilterCodes(
	in application.ListingStatusInput) map[string][]string {

	view := a.Classify(in)
	if view.Group == "" {
		return map[string][]string{}
	}

	code := view.Detail
	if code == "" {
		code = view.Group
	}
	// KOVASI OLMAYAN KOD SAYILMIYOR: `revize_gerekli` tabloda var ama
	// panelde kovası yok.
	for _, item := range pzFilterGroups[0].Items {
		if item.Code == code {
			return map[string][]string{
				application.ListingFilterKeyStatus: {code},
			}
		}
	}
	return map[string][]string{}
}

// pzItemRaws, Pazarama'nın İKİ AYRI gövde biçiminden kayıt başına ham
// baytları çıkarır.
//
// ONAYLI UÇ `data.sellerProducts`, ONAYSIZ UÇ `data`yı düz dizi olarak
// veriyor (12_urun_listeleme_onayli_onaysiz.md'deki iki örnek cevap).
// İkisi de deneniyor; çağıran hangi biçimde olduğunu bilmiyor.
func pzItemRaws(raw []byte) []json.RawMessage {
	if hamlar := pullItemRaws(raw, "data", "sellerProducts"); len(hamlar) > 0 {
		return hamlar
	}
	return pullItemRaws(raw, "data")
}

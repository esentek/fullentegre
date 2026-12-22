// ROL:     DRIVEN ADAPTER
//          Trendyol ürün gönderimi: gönder, sonucu sor, ilanın durumunu
//          sor, izin matrisi, statü eşlemesi (change 20 · 5.1–5.5).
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
	"time"

	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/domain"
	"fullentegre/pkg/httpclient"
)

const (
	// tyCreatePath, ürün gönderim ucu.
	//
	// V2 — V1 EMEKLİYE AYRILDI (15 Ekim 2026). Eski yol
	// `.../sellers/{id}/products` idi; artık `v2` ara segmenti zorunlu
	// (ADR-0054, ADR-0053 §5'in düştüğü yer).
	tyCreatePath = "/integration/product/sellers/%s/v2/products"

	// tyBatchPath, gönderim sonucu ucu.
	tyBatchPath = "/integration/product/sellers/%s/products/batch-requests/%s"

	// tyApprovedPath ve tyUnapprovedPath, ilan listesi uçları.
	//
	// İKİ AYRI YOL, TEK UÇ + `approved` PARAMETRESİ DEĞİL.
	//
	// Yaşanmış hata: liste `/sellers/{id}/products?approved=true|false`
	// ile okunuyordu. O yol V1 ve Trendyol onu emekliye ayırdı; canlıda
	// HTTP 426 dönüyor:
	//
	//   "TrendyolUpgradeRequiredException — Bu endpoint, planlanmış bir
	//    brownout nedeniyle geçici olarak kullanılamıyor. Servisinizi
	//    Product v2'ye taşımak için güncel entegrasyon dokümantasyonuna
	//    başvurun." (errorCode: UPGRADE_REQUIRED)
	//
	// Brownout demek: uç henüz silinmedi ama belirli aralıklarla
	// kapatılıyor. Bu yüzden hata SÜREKLİ DEĞİLDİ ve kimi turda liste
	// geliyor, kimi turda gelmiyordu.
	//
	// V2'de "hepsi" diye tek bir uç yok; ürün iki havuzda duruyor ve
	// onaysızdaki ürün onaylı listesinde hiç görünmüyor
	// (urun_islemleri.md · Ürün Filtreleme Servisleri).
	tyApprovedPath   = "/integration/product/sellers/%s/products/approved"
	tyUnapprovedPath = "/integration/product/sellers/%s/products/unapproved"

	// tyMaxItems, tek istekte gönderilebilecek azami kalem. Belge 1000
	// diyor.
	tyMaxItems = 1000

	// tyTrackingWindow, takip anahtarının sorgulanabildiği süre. Belge
	// dört saat diyor.
	tyTrackingWindow = 4 * time.Hour
)

// Trendyol'un KENDİ statü adları.
//
// ORTAK SÖZLÜĞE ÇEVRİLMİYOR (ADR-0054 §1). Trendyol tek bir statü alanı
// döndürmüyor; `approved`, `onSale`, `archived`, `locked`,
// `blacklisted`, `rejected` ayrı bayraklar. Bunlardan BİR ad seçiliyor
// ama seçilen ad yine Trendyol'un kendi kelimesi — biz bir kelime
// uydurmuyoruz, yalnız hangi bayrağın baskın olduğunu söylüyoruz.
const (
	tyStatusOnSale      = "onSale"
	tyStatusApproved    = "approved"
	tyStatusPending     = "pendingApproval"
	tyStatusRejected    = "rejected"
	tyStatusArchived    = "archived"
	tyStatusLocked      = "locked"
	tyStatusBlacklisted = "blacklisted"
)

// ── 5.1 Gönderim ──────────────────────────────────────────────────────

// TrendyolPublisher, ürünü Trendyol'a gönderir.
type TrendyolPublisher struct {
	client  doer
	baseURL string
}

func NewTrendyolPublisher(c doer) *TrendyolPublisher {
	return &TrendyolPublisher{client: c, baseURL: tyBase}
}

// SetBaseURL, testte sahte sunucuya yönlendirmek için. Üretimde
// çağrılmaz.
func (p *TrendyolPublisher) SetBaseURL(u string) { p.baseURL = u }

func (p *TrendyolPublisher) Channel() string { return domain.MarketplaceTrendyol }

func (p *TrendyolPublisher) MaxItemsPerRequest() int { return tyMaxItems }

// tyCreateItem, gönderim gövdesindeki tek kalem.
//
// ALAN ADLARI TRENDYOL'UN: `productMainId` varyantları tek ilan
// kartında toplayan model kodu, `stockCode` satıcı kodu.
type tyCreateItem struct {
	Barcode       string            `json:"barcode"`
	Title         string            `json:"title"`
	ProductMainID string            `json:"productMainId"`
	BrandID       int64             `json:"brandId,omitempty"`
	CategoryID    int64             `json:"categoryId,omitempty"`
	Quantity      int               `json:"quantity"`
	StockCode     string            `json:"stockCode"`
	Description   string            `json:"description,omitempty"`
	VatRate       int               `json:"vatRate"`
	ListPrice     float64           `json:"listPrice"`
	SalePrice     float64           `json:"salePrice"`
	Images        []tyCreateImage   `json:"images,omitempty"`
	Attributes    []tyCreateAttrRaw `json:"attributes,omitempty"`

	// ── Aktarım şablonundan gelenler ──
	//
	// HEPSİ omitempty: belge dördünü de "Zorunluluk: Hayır" diyor ve
	// boş gönderilen bir adres kimliği sıfır olarak gider, bu da
	// varsayılan adresi ezer.
	DimensionalWeight  float64        `json:"dimensionalWeight,omitempty"`
	CargoProviders     []string       `json:"cargoProviders,omitempty"`
	ShipmentAddressID  int64          `json:"shipmentAddressId,omitempty"`
	ReturningAddressID int64          `json:"returningAddressId,omitempty"`
	DeliveryOption     *tyDeliveryOpt `json:"deliveryOption,omitempty"`
}

// tyDeliveryOpt, sevkiyat süresi zarfı.
//
// ZARF İÇİNDE GİDİYOR: parametre tablosu `deliveryDuration`'ı üst düzey
// alan gibi listeliyor ama bütün örnek gövdeler onu `deliveryOption`
// içinde gösteriyor. Örnekler esas alındı.
type tyDeliveryOpt struct {
	DeliveryDuration int `json:"deliveryDuration"`
}

type tyCreateImage struct {
	URL string `json:"url"`
}

// tyCreateAttrRaw, öznitelik değeri.
//
// ⚠ ALAN ADLANDIRMASI DOĞRULANMADI (design.md açık soru 2): belgede
// `attributeId`/`attributeValueId` ile `customAttributeValue` birlikte
// geçiyor, hangisinin hangi durumda zorunlu olduğu net değil. İlk canlı
// gönderimde doğrulanacak; bu yüzden üçü de `omitempty`.
type tyCreateAttrRaw struct {
	AttributeID          int64  `json:"attributeId,omitempty"`
	AttributeValueID     int64  `json:"attributeValueId,omitempty"`
	CustomAttributeValue string `json:"customAttributeValue,omitempty"`
}

type tyCreateRequest struct {
	Items []tyCreateItem `json:"items"`
}

type tyCreateResponse struct {
	BatchRequestID string `json:"batchRequestId"`
}

// Publish, ürünü ve varyantlarını tek istekte gönderir.
func (p *TrendyolPublisher) Publish(ctx context.Context,
	creds map[string]string, req application.ChannelPublishRequest) (
	*application.DispatchHandle, error) {

	ctx = ensureContext(ctx)
	if err := requireCreds("trendyol gönderim", creds,
		"api_key", "api_secret", "supplier_id"); err != nil {
		return nil, err
	}
	if len(req.Variants) == 0 {
		return nil, fmt.Errorf("trendyol gönderim: varyant yok")
	}
	if len(req.Variants) > tyMaxItems {
		return nil, fmt.Errorf(
			"trendyol gönderim: %d varyant, azami %d",
			len(req.Variants), tyMaxItems)
	}

	// ŞABLON ALANLARI KANALIN KENDİ ANAHTARLARI: uygulama katmanı
	// bunları tanımıyor, şablonu olduğu gibi taşıyor.
	cargoCode := strings.TrimSpace(req.Template["cargo_provider"])
	shipmentAddr := parseInt64(req.Template["shipment_address_id"])
	returningAddr := parseInt64(req.Template["returning_address_id"])
	desi := parseFloat(req.Template["desi"])

	// SEVKİYAT SÜRESİ YALNIZ YAZILMIŞSA GİDİYOR: sıfır geçerli bir
	// değer ("Bugün Kargoda"), bu yüzden boş alan ile sıfır ayrı
	// tutuluyor.
	var delivery *tyDeliveryOpt
	if d := strings.TrimSpace(req.Template["delivery_duration"]); d != "" {
		delivery = &tyDeliveryOpt{DeliveryDuration: int(parseInt64(d))}
	}

	items := make([]tyCreateItem, 0, len(req.Variants))
	for _, v := range req.Variants {
		item := tyCreateItem{
			Barcode:       strings.TrimSpace(v.Barcode),
			Title:         strings.TrimSpace(req.Title),
			ProductMainID: strings.TrimSpace(req.GroupCode),
			BrandID:       parseInt64(req.BrandID),
			CategoryID:    parseInt64(req.CategoryID),
			Quantity:      int(parseInt64(v.Stock)),
			StockCode:     strings.TrimSpace(v.MerchantSKU),
			Description:   req.Description,
			VatRate:       int(parseInt64(v.VATRate)),
			ListPrice:     parseFloat(v.ListPrice),
			SalePrice:     parseFloat(v.SalePrice),

			DimensionalWeight:  desi,
			ShipmentAddressID:  shipmentAddr,
			ReturningAddressID: returningAddr,
			DeliveryOption:     delivery,
		}
		if cargoCode != "" {
			item.CargoProviders = []string{cargoCode}
		}
		for _, u := range req.ImageURLs {
			if strings.TrimSpace(u) != "" {
				item.Images = append(item.Images, tyCreateImage{URL: u})
			}
		}
		for _, a := range v.Attributes {
			item.Attributes = append(item.Attributes, tyCreateAttrRaw{
				AttributeID:          parseInt64(a.ExternalID),
				AttributeValueID:     parseInt64(a.ValueExternalID),
				CustomAttributeValue: strings.TrimSpace(a.ValueText),
			})
		}
		items = append(items, item)
	}

	supplier := strings.TrimSpace(creds["supplier_id"])
	target := p.baseURL + fmt.Sprintf(tyCreatePath, url.PathEscape(supplier))

	httpReq, err := postJSON(ctx, target, tyCreateRequest{Items: items},
		func(c context.Context, method, u string, body io.Reader) (
			*http.Request, error) {
			return tyRequestBody(c, method, u, body, creds)
		})
	if err != nil {
		return nil, err
	}

	resp, err := p.client.Do(ctx, httpclient.Key{
		Source: domain.MarketplaceTrendyol,
		Seller: supplier,
	}, httpReq)
	if err != nil {
		return nil, fmt.Errorf("trendyol gönderim çağrısı: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("trendyol gönderim %d: %s",
			resp.StatusCode, readErrorBody(resp.Body))
	}

	var decoded tyCreateResponse
	if _, err := decodeRaw(resp.Body, &decoded); err != nil {
		return nil, fmt.Errorf("trendyol gönderim: %w", err)
	}
	key := strings.TrimSpace(decoded.BatchRequestID)
	if key == "" {
		return nil, fmt.Errorf(
			"trendyol gönderim: takip anahtarı boş döndü")
	}
	return &application.DispatchHandle{TrackingKey: key}, nil
}

// ── 5.2 Sonuç ─────────────────────────────────────────────────────────

// TrendyolDispatchResult, takip anahtarıyla gönderim sonucunu okur.
type TrendyolDispatchResult struct {
	client  doer
	baseURL string
}

func NewTrendyolDispatchResult(c doer) *TrendyolDispatchResult {
	return &TrendyolDispatchResult{client: c, baseURL: tyBase}
}

func (r *TrendyolDispatchResult) SetBaseURL(u string) { r.baseURL = u }

func (r *TrendyolDispatchResult) Channel() string {
	return domain.MarketplaceTrendyol
}

func (r *TrendyolDispatchResult) TrackingWindow() time.Duration {
	return tyTrackingWindow
}

// tyBatchResult, sonuç cevabı.
//
// `requestItem` TİPE BAĞLANMIYOR: gönderdiğimiz kalemin aynası ve
// şeması gönderim gövdesiyle birlikte değişiyor. Barkodu okumak için
// yalnız iki alanı çözülüyor, gerisi ham gövdede duruyor.
type tyBatchResult struct {
	BatchRequestID  string `json:"batchRequestId"`
	Status          string `json:"status"`
	ItemCount       int    `json:"itemCount"`
	FailedItemCount int    `json:"failedItemCount"`
	Items           []struct {
		RequestItem struct {
			Barcode   string `json:"barcode"`
			StockCode string `json:"stockCode"`
		} `json:"requestItem"`
		Status         string   `json:"status"`
		FailureReasons []string `json:"failureReasons"`
	} `json:"items"`
}

// ReadResult, anahtarla sonucu sorar.
func (r *TrendyolDispatchResult) ReadResult(ctx context.Context,
	creds map[string]string, trackingKey string) (
	*application.DispatchResult, error) {

	ctx = ensureContext(ctx)
	if err := requireCreds("trendyol sonuç", creds,
		"api_key", "api_secret", "supplier_id"); err != nil {
		return nil, err
	}
	key := strings.TrimSpace(trackingKey)
	if key == "" {
		return nil, fmt.Errorf("trendyol sonuç: takip anahtarı boş")
	}

	supplier := strings.TrimSpace(creds["supplier_id"])
	target := r.baseURL + fmt.Sprintf(tyBatchPath, url.PathEscape(supplier),
		url.PathEscape(key))

	req, err := tyRequest(ctx, http.MethodGet, target, creds)
	if err != nil {
		return nil, err
	}
	resp, err := r.client.Do(ctx, httpclient.Key{
		Source: domain.MarketplaceTrendyol,
		Seller: supplier,
	}, req)
	if err != nil {
		return nil, fmt.Errorf("trendyol sonuç çağrısı: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("trendyol sonuç %d: %s", resp.StatusCode,
			readErrorBody(resp.Body))
	}

	var decoded tyBatchResult
	raw, err := decodeRaw(resp.Body, &decoded)
	if err != nil {
		return nil, fmt.Errorf("trendyol sonuç: %w", err)
	}

	out := &application.DispatchResult{
		// İŞ BİTTİ ≠ BAŞARILI (ADR-0054 §1): `COMPLETED` dönerken
		// kalemlerin hepsi `FAILED` olabiliyor.
		Finished: strings.EqualFold(decoded.Status, "COMPLETED"),
		Raw:      raw,
	}
	for _, it := range decoded.Items {
		out.Items = append(out.Items, application.DispatchItemResult{
			Barcode:     strings.TrimSpace(it.RequestItem.Barcode),
			MerchantSKU: strings.TrimSpace(it.RequestItem.StockCode),
			Accepted:    strings.EqualFold(it.Status, "SUCCESS"),
			Reasons:     uniqueReasons(it.FailureReasons),
		})
	}
	return out, nil
}

// ── 5.3 İlan durumu ───────────────────────────────────────────────────

// TrendyolListing, ilanı barkodla sorar.
//
// İKİ ÇAĞRI: önce onaylı havuz, bulunamazsa onaysız havuz. Trendyol tek
// bir uçta "hangi havuzda" bilgisini vermiyor; `approved` filtresi
// zorunlu değil ama filtresiz çağrı onay sürecindeki ürünü de aynı
// listede döndürdüğü için bayrakların hangisinin baskın olduğu
// ayırt edilemiyor.
type TrendyolListing struct {
	client  doer
	baseURL string
}

func NewTrendyolListing(c doer) *TrendyolListing {
	return &TrendyolListing{client: c, baseURL: tyBase}
}

func (l *TrendyolListing) SetBaseURL(u string) { l.baseURL = u }

func (l *TrendyolListing) Channel() string { return domain.MarketplaceTrendyol }

// tyListingPage, ilan listesi cevabı.
type tyListingPage struct {
	TotalElements int `json:"totalElements"`
	Content       []struct {
		ID            string `json:"id"`
		Barcode       string `json:"barcode"`
		ProductMainID string `json:"productMainId"`
		StockCode     string `json:"stockCode"`
		ContentID     int64  `json:"productContentId"`
		// Title, TRENDYOL'DAKİ ilan başlığı. İki filtreleme ucunun da
		// örnek cevabında duruyor (belge: trendyol/urun_entegrasyonu/
		// urun_islemleri.md · "Ürün Filtreleme - Onaylı Ürün v2" ve
		// "- Onaysız Ürün v2"). Onaylı cevaptaki örnek değer
		// "Açık Gri T-" — Trendyol başlığı kendi kuralıyla kırpıyor ve
		// kullanıcının ekranda göreceği şey tam olarak bu.
		Title       string `json:"title"`
		Approved    bool   `json:"approved"`
		OnSale      bool   `json:"onSale"`
		Archived    bool   `json:"archived"`
		Locked      bool   `json:"locked"`
		Blacklisted bool   `json:"blacklisted"`
		Rejected    bool   `json:"rejected"`
		// RejectReasonDetails ham saklanıyor; alt alanları yalnız
		// kullanıcıya gösterilecek metin için çözülüyor.
		RejectReasonDetails []struct {
			RejectReason       string `json:"rejectReason"`
			RejectReasonDetail string `json:"rejectReasonDetail"`
		} `json:"rejectReasonDetails"`
	} `json:"content"`
}

// ReadByCode, barkoddan ilanı sorar. İlan yoksa nil döner.
func (l *TrendyolListing) ReadByCode(ctx context.Context,
	creds map[string]string, barcode, merchantSKU string) (
	*application.ListingState, error) {

	ctx = ensureContext(ctx)
	if err := requireCreds("trendyol ilan", creds,
		"api_key", "api_secret", "supplier_id"); err != nil {
		return nil, err
	}
	code := strings.TrimSpace(barcode)
	if code == "" {
		code = strings.TrimSpace(merchantSKU)
	}
	if code == "" {
		return nil, fmt.Errorf("trendyol ilan: barkod yok")
	}

	// ÖNCE ONAYLI, SONRA ONAYSIZ: ürün iki havuzdan birinde duruyor.
	for _, approved := range []bool{true, false} {
		state, err := l.query(ctx, creds, code, approved)
		if err != nil {
			return nil, err
		}
		if state != nil {
			return state, nil
		}
	}
	// İLAN YOK — HATA DEĞİL: ürün henüz açılmamış olabilir.
	return nil, nil
}

func (l *TrendyolListing) query(ctx context.Context,
	creds map[string]string, barcode string, approved bool) (
	*application.ListingState, error) {

	supplier := strings.TrimSpace(creds["supplier_id"])
	target := fmt.Sprintf("%s%s?barcode=%s&size=1",
		l.baseURL, fmt.Sprintf(tyPoolPath(approved), supplier),
		url.QueryEscape(barcode))

	req, err := tyRequest(ctx, http.MethodGet, target, creds)
	if err != nil {
		return nil, err
	}
	resp, err := l.client.Do(ctx, httpclient.Key{
		Source: domain.MarketplaceTrendyol,
		Seller: supplier,
	}, req)
	if err != nil {
		return nil, fmt.Errorf("trendyol ilan çağrısı: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("trendyol ilan %d: %s", resp.StatusCode,
			readErrorBody(resp.Body))
	}

	var page tyListingPage
	raw, err := decodeRaw(resp.Body, &page)
	if err != nil {
		return nil, fmt.Errorf("trendyol ilan: %w", err)
	}
	if len(page.Content) == 0 {
		return nil, nil
	}

	c := page.Content[0]
	reasons := make([]string, 0, len(c.RejectReasonDetails))
	for _, d := range c.RejectReasonDetails {
		text := strings.TrimSpace(d.RejectReason)
		if detail := strings.TrimSpace(d.RejectReasonDetail); detail != "" {
			if text != "" {
				text += " — " + detail
			} else {
				text = detail
			}
		}
		reasons = append(reasons, text)
	}

	external := strings.TrimSpace(c.ID)
	if external == "" && c.ContentID != 0 {
		external = fmt.Sprintf("%d", c.ContentID)
	}

	// BASKIN AD DIŞINDAKİ BAYRAKLAR DA TAŞINIYOR: bağlı ilanın kova
	// sayıları panelle ancak böyle tutuyor (tek barkod sorgusunda
	// bayraklar kart seviyesinde geliyor). FilterCodes'un başındaki
	// tabloya bak.
	dominant := tyDominantStatus(c.Approved, c.OnSale, c.Archived,
		c.Locked, c.Blacklisted, c.Rejected)

	return &application.ListingState{
		ExternalID:    external,
		Status:        dominant,
		ExtraStatuses: tyOtherStatuses(dominant, c.OnSale, c.Archived, c.Locked, c.Blacklisted),
		// BAŞLIK OLDUĞU GİBİ: kırpılmışsa kırpılmış hâli yazılıyor
		// (ADR-0054 §1). Bizim tarifimizle tamamlanmıyor — kullanıcı
		// zaten farkı görmek için bakıyor.
		Title:   strings.TrimSpace(c.Title),
		Reasons: uniqueReasons(reasons),
		Raw:     raw,
	}, nil
}

// tyDominantStatus, bayraklardan baskın olanı seçer.
//
// SIRA ÖNEMLİ ve belgedeki panel kovalarıyla birebir: marka ihlali
// kilidi, kilit, arşiv, ret, onay süreci, satışta, onaylı-ama-pasif.
// Ürün aynı anda hem arşivde hem satışta olabiliyor; ekranda tek satır
// göstereceğimiz için kullanıcıyı ilgilendiren en kısıtlayıcı bayrak
// kazanıyor. Bayrakların tamamı ham gövdede duruyor.
func tyDominantStatus(approved, onSale, archived, locked, blacklisted,
	rejected bool) string {

	switch {
	case blacklisted:
		return tyStatusBlacklisted
	case locked:
		return tyStatusLocked
	case archived:
		return tyStatusArchived
	case rejected:
		return tyStatusRejected
	case !approved:
		return tyStatusPending
	case onSale:
		return tyStatusOnSale
	default:
		return tyStatusApproved
	}
}

// ── 5.4 İzin matrisi ──────────────────────────────────────────────────

// TrendyolListingActions, ham statüde hangi işlere izin verildiğini
// söyler.
//
// TABLO BELGEDEN GELİYOR: docs/04-api/api_dokumantasyonlari/
// pazaryeri_statu_islemleri.md §1'deki "Panel statüsüne göre" tablosu.
type TrendyolListingActions struct{ matrix actionMatrix }

func NewTrendyolListingActions() *TrendyolListingActions {
	return &TrendyolListingActions{matrix: actionMatrix{
		allowed: map[string][]application.ListingAction{
			// Satışta: envanter ve içerik açık, arşive atılabiliyor.
			// Silme için önce arşiv gerekiyor.
			tyStatusOnSale: {
				application.ListingActionStock,
				application.ListingActionPrice,
				application.ListingActionContent,
				application.ListingActionCloseSale,
				application.ListingActionArchive,
			},
			// Onaylı ama satışta değil (stok yok / fiyat yok / satışa
			// kapalı). Stok ve fiyat yazmak ürünü satışa döndürüyor.
			tyStatusApproved: {
				application.ListingActionStock,
				application.ListingActionPrice,
				application.ListingActionContent,
				application.ListingActionOpenSale,
				application.ListingActionArchive,
			},
			// Onay sürecinde: ASIL SİLME YERİ burası. Stok ve fiyat
			// yazılmıyor — belge "aktarılan ve ONAYLANAN ürünler" diyor.
			tyStatusPending: {
				application.ListingActionContent,
				application.ListingActionDelete,
			},
			// Reddedilen: REVİZE BURADA. Resmi metin: ret sebebini
			// düzeltirseniz ürün yeniden onay sürecine girer
			// (pazaryeri_statu_islemleri.md §1 · "Statü geçişleri",
			// `rejected` → `pendingApproval`).
			tyStatusRejected: {
				application.ListingActionContent,
				application.ListingActionRevise,
				application.ListingActionDelete,
			},
			// Arşivde: arşivden çıkarmak ve silmek açık.
			//
			// ARŞİVLEME DEĞİL ARŞİVDEN ÇIKARMA: aynı uç (`archive-state`)
			// ama `archived=false`. Arşivdeki üründe "arşivle" düğmesi
			// kullanıcıya hiçbir şey söylemiyordu.
			tyStatusArchived: {
				application.ListingActionUnarchive,
				application.ListingActionDelete,
			},
			// Kilitli: TEK AÇIK İŞ KİLİT AÇMA.
			//
			// Resmi uç `PUT …/products/unlock` ve resmi kilit sebepleri
			// düşük/yüksek fiyat, kritik fiyat hatası, tedarik
			// edememe. Kilit açılmadan stok ve fiyat beklenmiyor; o
			// yüzden başka hiçbir iş açık değil. Daha önce bu satır
			// BOŞTU ve ekran kilitli ilanda hiçbir düğme çizemiyordu.
			tyStatusLocked: {
				application.ListingActionUnlock,
			},
			// Marka ihlali: hiçbir iş açık değil. Kara liste kilit
			// değildir, kilit açma ucu burada çalışmıyor.
			tyStatusBlacklisted: {},
		},
		reasons: map[string]string{
			tyStatusOnSale: "Ürün Trendyol'da satışta. Silmek için önce " +
				"arşive alınması, arşivden sonra bir gün geçmesi gerekiyor.",
			tyStatusApproved: "Ürün onaylı ama satışta değil. Stok ve " +
				"fiyat gönderilince satışa döner.",
			tyStatusPending: "Ürün Trendyol onay sürecinde. Trendyol " +
				"stok ve fiyatı yalnız onaylanmış ürünlerde kabul ediyor.",
			tyStatusRejected: "Ürün Trendyol tarafından reddedildi. " +
				"İçerik düzeltilip yeniden gönderilebilir.",
			tyStatusArchived: "Ürün arşivde. Stok ve fiyat yazmak " +
				"arşivden çıkarmıyor; önce arşivden çıkarılması gerekiyor.",
			tyStatusLocked: "Ürünü Trendyol kilitledi. Kilit açılmadan " +
				"hiçbir işlem yapılamıyor.",
			tyStatusBlacklisted: "Ürün marka ihlali nedeniyle kara " +
				"listede. Bu durum kilit değildir ve kilit açma işlemiyle " +
				"çözülmüyor; Trendyol ile görüşülmesi gerekiyor.",
		},
		unknownReason: "Trendyol bu ürün için tanımadığımız bir durum " +
			"bildirdi. Hangi işlemlere izin verildiği bilinmediği için " +
			"hepsi kapatıldı.",
	}}
}

func (a *TrendyolListingActions) Channel() string {
	return domain.MarketplaceTrendyol
}

func (a *TrendyolListingActions) AllowedActions(
	externalStatus string) []application.ListingAction {
	return a.matrix.allowedActions(externalStatus)
}

func (a *TrendyolListingActions) ActionReason(externalStatus string,
	action application.ListingAction) string {
	return a.matrix.actionReason(externalStatus, action)
}

// ── 5.5 Ham statü → üst kova · alt durum · alan izni ───────────────────

// tyEditableApproved, ONAYLI üründe güncellenebilen alanlar.
//
// KAYNAK: pazaryeri_statu_islemleri.md §1 · "Alan alan güncelleme izni",
// `onSale` ve `approved` satırları + altındaki "hangi servis hangi alanı
// taşıyor" listesi.
//
// KATEGORİ VE MARKA YOK: `content-bulk-update` gövdesinde barkod,
// `productMainId`, `brandId` ve `categoryId` bulunmuyor — onaylı üründe
// bu alanlar değişmiyor. KDV var: `variant-bulk-update` `vatRate`
// taşıyor.
var tyEditableApproved = []string{
	application.ListingFieldTitle,
	application.ListingFieldDescription,
	application.ListingFieldImages,
	application.ListingFieldAttributes,
	application.ListingFieldListPrice,
	application.ListingFieldSalePrice,
	application.ListingFieldStock,
	application.ListingFieldVATRate,
}

// tyEditableUnapproved, ONAYSIZ üründe güncellenebilen alanlar.
//
// KAYNAK: aynı tablo, `pendingApproval` ve `rejected` satırları.
//
// KATEGORİ VE MARKA YALNIZ BURADA: `unapproved-bulk-update` gövdesi
// `brandId` ve `categoryId` taşıyan tek servis. Buna karşılık FİYAT VE
// STOK YOK: resmi stok-fiyat metni "aktarılan ve ONAYLANAN ürünler"
// diyor.
var tyEditableUnapproved = []string{
	application.ListingFieldTitle,
	application.ListingFieldDescription,
	application.ListingFieldImages,
	application.ListingFieldCategory,
	application.ListingFieldBrand,
	application.ListingFieldAttributes,
	application.ListingFieldVATRate,
}

// tyStatusTable, Trendyol ham statüsünden ekranın okuduğu alanlara.
//
// KAYNAK: pazaryeri_statu_islemleri.md §1 · "Üst kova ve alt durum nasıl
// türüyor" tablosunun dokuz satırı.
//
// ÖNCELİK SIRASI BU TABLODA DEĞİL, tyDominantStatus'ta: ürün aynı anda
// birden çok bayrak taşıyabiliyor ve ham statü oraya düşerken zaten
// çözülüyor (blacklisted > locked > archived > rejected >
// pendingApproval > onSale > approved).
//
// `approved` SATIRININ ALT DURUMU BURADA YAZILI DEĞİL: belgedeki 7, 8 ve
// 9. satır AYNI ham statüye düşüyor ve ayrımı stok ile fiyat sayıları
// yapıyor. O ayrım tyClassify içinde.
var tyStatusTable = statusTable{rows: map[string]statusRow{
	// Belge satır 6: onaylı + onSale = true.
	tyStatusOnSale: {
		group:  application.ListingGroupActive,
		fields: tyEditableApproved,
	},
	// Belge satır 7-8-9: onaylı + onSale = false. Alt durumu
	// tyClassify sayılardan türetiyor; buradaki değer kovası sabit
	// olduğu için duruyor.
	tyStatusApproved: {
		group:  application.ListingGroupPassive,
		detail: application.ListingDetailSaleClosed,
		fields: tyEditableApproved,
	},
	// Belge satır 5: onaysız listede status = pendingApproval.
	tyStatusPending: {
		group:  application.ListingGroupApproval,
		detail: application.ListingDetailPendingApproval,
		fields: tyEditableUnapproved,
	},
	// Belge satır 4: onaysız listede status = rejected.
	tyStatusRejected: {
		group:  application.ListingGroupApproval,
		detail: application.ListingDetailReviseRequired,
		fields: tyEditableUnapproved,
	},
	// Belge satır 3: archived = true.
	//
	// ALAN LİSTESİ BOŞ: izin tablosunun `archived` satırı baştan sona
	// `?` ve belge bu statüde içerik gönderimi hakkında bir şey
	// yazmıyor — DOĞRULANMADI. Doğrulanmamış izni açık çizmek,
	// kullanıcıyı sonucu panelde görünmeyen bir gönderime yollardı.
	tyStatusArchived: {
		group:  application.ListingGroupPassive,
		detail: application.ListingDetailArchived,
		reason: tyReasonArchived,
	},
	// Belge satır 2: locked = true.
	tyStatusLocked: {
		group:  application.ListingGroupPassive,
		detail: application.ListingDetailLocked,
		reason: tyReasonLocked,
	},
	// Belge satır 1: blacklisted = true (marka ihlali).
	tyStatusBlacklisted: {
		group:  application.ListingGroupPassive,
		detail: application.ListingDetailSaleClosed,
		reason: tyReasonBlacklisted,
	},
}}

// Trendyol'un sebep alanı olmayan iki alt durumunda kullanıcıya yazılan
// metin.
//
// PAZARYERİNİN METNİ DEĞİL, BİZİMKİ — ve bu ADR-0054 §1'e aykırı değil:
// Trendyol tükenen ve fiyatsız ürün için SEBEP ALANI DÖNDÜRMÜYOR
// (pazaryeri_statu_islemleri.md §1 · "Sebep metni hangi alandan
// okunuyor", son satır: "sebep alanı YOK; sebep stok/fiyat sayısının
// kendisi"). Çevirecek bir metin yokken eksiği söylemek, kutuyu sebepsiz
// açık bırakmaktan iyi.
const (
	tyReasonOutOfStock = "Trendyol'da stok sıfır olduğu için ürün " +
		"satışta değil. Stok yazılınca satışa dönüyor."
	tyReasonPriceRequired = "Trendyol'da satış fiyatı sıfır olduğu için " +
		"ürün satışta değil. Fiyat yazılınca satışa dönüyor."
	tyReasonBothMissing = "Trendyol'da hem stok hem satış fiyatı sıfır. " +
		"İkisi tek istekte birlikte gidiyor; ürünün satışa dönmesi için " +
		"ikisinin de yazılması gerekiyor."

	// KİLİT VE ARŞİV İÇİN YEDEK CÜMLELER.
	//
	// Trendyol kilidin sebebini `lockReason` alanında veriyor ve o
	// metin geldiğinde bu cümleler kullanılmıyor (ADR-0054 §1).
	// Arşiv ve kara liste için ise hiçbir metin dönmüyor: sebep
	// bayrağın kendisi. "Kilitliler" ve "Arşivdekiler" kovalarında
	// ekran her satırın yanına sebep yazdığı için boşluk burada
	// dolduruluyor.
	tyReasonLocked = "Ürün Trendyol tarafından kilitlendi. Kilit " +
		"API'den açılmıyor; Trendyol panelinden ya da Trendyol " +
		"destekten çözülüyor."
	tyReasonArchived = "Ürün Trendyol'da arşivde. Arşivdeki ürün " +
		"satışta görünmüyor; arşivden çıkarılınca eski statüsüne " +
		"dönüyor."
	tyReasonBlacklisted = "Ürün Trendyol'un kara listesinde (genelde " +
		"marka ya da içerik ihlali). Bu durum API'den düzeltilmiyor; " +
		"Trendyol panelinden itiraz ediliyor."
)

// Classify, ham statüyü ekranın okuduğu alanlara indirir.
//
// `approved` ÜÇ ALT DURUMU BİRDEN TAŞIYOR ve ayrım ham statüden
// çıkmıyor: Trendyol tükenen, fiyatı girilmesi gereken ve satışa kapalı
// ürünü aynı `approved` kovasında, `onSale=false` bayrağıyla
// döndürüyor. Ayrım `variants[].stock.quantity` ve
// `variants[].price.salePrice` sayılarından türüyor.
func (a *TrendyolListingActions) Classify(
	in application.ListingStatusInput) application.ListingStatusView {

	row, known := tyStatusTable.lookup(in.ExternalStatus)
	if !known {
		// TANINMAYAN STATÜ BOŞ KOVA DÖNÜYOR, hata değil (ADR-0054 §5).
		// Ekran satırı gizlemiyor, kovasız gösteriyor.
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

	if !strings.EqualFold(strings.TrimSpace(in.ExternalStatus),
		tyStatusApproved) {
		return view
	}

	// TÜKENEN × FİYATI GİRİLMESİ GEREKEN KESİŞİMİ.
	//
	// Trendyol paneli iki kovayı ayrı gösteriyor ve kesişimi HER İKİ
	// KOVADA BİRDEN sayıyor; bizim ekranımızda alt durum tek olmak
	// zorunda. Belgedeki karar (§1 · "Tükenen × fiyatı girilmesi
	// gereken kesişimi" tablosu): ikisi birden sıfırsa alt durum
	// `tukendi`, çünkü fiyatı stoksuz yazmak ürünü satışa
	// döndürmüyor — önce stok. Sebep metni yine İKİ EKSİĞİ DE yazıyor
	// ve iki kutu birden açık kalıyor: `price-and-inventory` tek
	// istekte hem stoğu hem fiyatı taşıdığı için iki eksik tek çağrıda
	// kapanıyor.
	switch {
	case zeroStock(in.Stock) && zeroPrice(in.SalePrice):
		view.Detail = application.ListingDetailOutOfStock
		view.Reason = firstNonEmpty(in.Reason, tyReasonBothMissing)
	case zeroStock(in.Stock):
		view.Detail = application.ListingDetailOutOfStock
		view.Reason = firstNonEmpty(in.Reason, tyReasonOutOfStock)
	case zeroPrice(in.SalePrice):
		view.Detail = application.ListingDetailPriceRequired
		view.Reason = firstNonEmpty(in.Reason, tyReasonPriceRequired)
	}
	return view
}

// ── Ortak ─────────────────────────────────────────────────────────────

// tyRequestBody, gövdeli Trendyol isteği kurar.
//
// tyRequest'in gövdeli ikizi. Başlık kuralı aynı: istemci kimliği
// başlığı olmadan istek 403 alıyor.
func tyRequestBody(ctx context.Context, method, target string,
	body io.Reader, creds map[string]string) (*http.Request, error) {

	req, err := http.NewRequestWithContext(ctx, method, target, body)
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

// ── 11.2 Mağazadaki bütün ilanlar ─────────────────────────────────────

const (
	// tyApprovedPageSize, onaylı ürün ucunun azami sayfa boyu.
	//
	// BELGEDE 100: "Bir sayfada listelenecek maksimum adeti belirtir.
	// Maksimum 100 değerini alabilir" (urun_islemleri.md · "Ürün
	// Filtreleme - Onaylı Ürün v2").
	tyApprovedPageSize = 100

	// tyUnapprovedPageSize, onaysız ürün ucunun azami sayfa boyu.
	//
	// BELGEDE 1000 ve onaylıdan FARKLI: aynı uç gibi görünen iki adres
	// iki ayrı sınır taşıyor (urun_islemleri.md · "Ürün Filtreleme -
	// Onaysız Ürün v2").
	tyUnapprovedPageSize = 1000

	// tyMaxOffset, sayfa × boyut çarpımının üst sınırı.
	//
	// BELGEDE 10.000: "Page x size maksimum 10.000 değerini
	// alabilir". Bu sınırdan sonra `nextPageToken` ile devam ediliyor.
	tyMaxOffset = 10000
)

// tyCatalogPage, ilan listesi cevabının çekme işinin okuduğu hâli.
//
// tyListingPage'DEN AYRI TİP: öteki tek bir barkodu soruyor ve stok ile
// fiyata hiç bakmıyor. Çekme işi ekranda gösterilecek stoğu ve fiyatı
// da taşıyor, ayrıca `nextPageToken` okuyor. İki tipi birleştirmek,
// tek barkod sorgusunun da bu alanları taşıması demek olurdu.
//
// ONAYLI VE ONAYSIZ CEVAPLAR AYNI TİPE OKUNUYOR: alan adları ortak,
// yalnız bir kısmı tek tarafta dolu geliyor. Boş gelen alan sorun
// değil — o kanalda o bilgi yok demek.
type tyCatalogPage struct {
	TotalElements int             `json:"totalElements"`
	TotalPages    int             `json:"totalPages"`
	NextPageToken string          `json:"nextPageToken"`
	Content       []tyCatalogItem `json:"content"`
}

// tyCatalogItem, ilan listesindeki tek bir ilan KARTI.
//
// ONAYLI VE ONAYSIZ CEVAPLAR AYNI TİPE OKUNUYOR: alan adları ortak,
// yalnız bir kısmı tek tarafta dolu geliyor. Boş gelen alan sorun
// değil — o havuzda o bilgi yok demek.
type tyCatalogItem struct {
	ID            string `json:"id"`
	Barcode       string `json:"barcode"`
	StockCode     string `json:"stockCode"`
	ProductMainID string `json:"productMainId"`

	// İKİ AYRI İÇERİK KİMLİĞİ ALANI: onaylı cevap `contentId`,
	// onaysız cevap `productContentId` yazıyor (urun_islemleri.md'deki
	// iki örnek cevap). İkisi de okunuyor, dolu olan kullanılıyor.
	ContentID  int64 `json:"productContentId"`
	ContentID2 int64 `json:"contentId"`

	Title string `json:"title"`

	// Status, ONAYSIZ cevabın statü alanı: `pendingApproval` ya da
	// `rejected` (urun_islemleri.md:1034, :1050). Onaylı cevapta boş
	// geliyor ve statü bayraklardan türüyor.
	Status string `json:"status"`

	Approved    bool `json:"approved"`
	OnSale      bool `json:"onSale"`
	Archived    bool `json:"archived"`
	Locked      bool `json:"locked"`
	Blacklisted bool `json:"blacklisted"`
	Rejected    bool `json:"rejected"`

	// RejectReasonDetails ham saklanıyor; alt alanları yalnız
	// kullanıcıya gösterilecek metin için çözülüyor (ADR-0054 §4).
	RejectReasonDetails []struct {
		RejectReason       string `json:"rejectReason"`
		RejectReasonDetail string `json:"rejectReasonDetail"`
	} `json:"rejectReasonDetails"`

	// ONAYSIZ CEVAP STOK VE FİYATI ÜST SEVİYEDE veriyor; onaylı cevap
	// `variants[]` altında. İkisi de okunuyor.
	Quantity  int64   `json:"quantity"`
	SalePrice float64 `json:"salePrice"`
	ListPrice float64 `json:"listPrice"`

	// İKİ AYRI GÖRSEL ALANI: onaylı cevap `images[].url`, onaysız
	// cevap `media[].url` yazıyor (urun_islemleri.md'deki iki örnek
	// cevap). İkisi de okunuyor, dolu olan kullanılıyor.
	//
	// ⚠ ONAYLI CEVAPTAKİ ADRES GÖRELİ: örnek değer
	// "/mediacenter-stage3/..." diye başlıyor, tam adres değil.
	// Önekinin ne olduğu belgede YAZILI DEĞİL — DOĞRULANMADI. Adres
	// OLDUĞU GİBİ saklanıyor; uydurulmuş bir önek eklemek, ekranda
	// kırık resim göstermekten kötü olurdu çünkü hatanın nereden
	// geldiği anlaşılmazdı.
	Images []tyCatalogImage `json:"images"`
	Media  []tyCatalogImage `json:"media"`

	Variants []tyCatalogVariant `json:"variants"`
}

// tyCatalogImage, görsel adresi taşıyan kayıt.
type tyCatalogImage struct {
	URL string `json:"url"`
}

// tyCatalogVariant, onaylı cevapta kartın altındaki tek barkod.
//
// HER BARKOD AYRI BİR İLAN: bayraklar da, stok da, fiyat da varyant
// seviyesinde geliyor (pazaryeri_statu_islemleri.md §1'deki ham alan
// tablosu).
type tyCatalogVariant struct {
	Barcode string `json:"barcode"`
	Stock   struct {
		Quantity int64 `json:"quantity"`
	} `json:"stock"`
	Price struct {
		SalePrice float64 `json:"salePrice"`
		ListPrice float64 `json:"listPrice"`
	} `json:"price"`
	OnSale      bool `json:"onSale"`
	Locked      bool `json:"locked"`
	Archived    bool `json:"archived"`
	Blacklisted bool `json:"blacklisted"`

	// StockCode, SATICI STOK KODU — VARYANT SEVİYESİNDE.
	//
	// Onaylı cevapta kartın kendisinde `stockCode` yok, her varyantın
	// altında var (urun_islemleri.md · Onaylı Ürün v2 örnek cevabı).
	// Yalnız kart seviyesi okunduğu için onaylı ilanların stok kodu
	// boş geliyordu.
	StockCode string `json:"stockCode"`
}

// ListAll, mağazadaki bütün ilanları okur.
//
// İKİ AYRI UÇ, çünkü Trendyol ürünü iki havuzda tutuyor: onaylı
// (`products/approved`) ve onaysız (`products/unapproved`). "Hepsi"
// diye tek bir uç yok; onaysızdaki ürün onaylı listesinde hiç
// görünmüyor. Yalnız biri okunsaydı, onay sürecindeki ilanlar ya da
// yayındaki ilanlar hiç çekilmezdi.
//
// SAYFALAMA: `page` ve `size`. Sayfa × boyut 10.000'i geçemiyor; o
// noktadan sonra cevaptaki `nextPageToken` sorgu parametresi olarak
// geri gönderiliyor ve `page` sıfırlanıyor.
//
// HIZ SINIRI VE DEVRE KESİCİ pkg/httpclient'ta, anahtar başına
// (ADR-0021): her istek `Key{Source: trendyol, Seller: supplier}` ile
// gidiyor, yani bir satıcının kısıtı diğerinin okumasını kesmiyor.
func (l *TrendyolListing) ListAll(ctx context.Context,
	creds map[string]string,
	yield func(application.ChannelListingRecord) error) error {

	ctx = ensureContext(ctx)
	if err := requireCreds("trendyol ilan listesi", creds,
		"api_key", "api_secret", "supplier_id"); err != nil {
		return err
	}

	// ONAYLI ÖNCE: satıcının ilanlarının çoğu onaylı havuzda ve
	// kullanıcı ekranda önce onları görmek istiyor.
	for _, approved := range []bool{true, false} {
		if err := l.pullPool(ctx, creds, approved, yield); err != nil {
			return err
		}
	}
	return nil
}

// tyPoolPath, havuzun yolunu verir.
//
// TEK YERDE: iki çağıran da (tekil barkod sorgusu ve tam liste
// dolaşımı) aynı seçimi yapıyor. Ayrı ayrı yazılsaydı biri V2'ye
// taşınıp öteki V1'de kalabilirdi — tam olarak başımıza gelen şey.
func tyPoolPath(approved bool) string {
	if approved {
		return tyApprovedPath
	}
	return tyUnapprovedPath
}

// pullPool, tek bir havuzun bütün sayfalarını dolaşır.
func (l *TrendyolListing) pullPool(ctx context.Context,
	creds map[string]string, approved bool,
	yield func(application.ChannelListingRecord) error) error {

	supplier := strings.TrimSpace(creds["supplier_id"])
	size := tyUnapprovedPageSize
	if approved {
		size = tyApprovedPageSize
	}

	var (
		page  int
		token string
	)
	for tur := 0; tur < maxPullPages; tur++ {
		if err := ctx.Err(); err != nil {
			return err
		}

		q := url.Values{}
		q.Set("size", strconv.Itoa(size))
		q.Set("page", strconv.Itoa(page))
		if token != "" {
			q.Set("nextPageToken", token)
		}

		// HAVUZ YOLDAN BELLİ, PARAMETREDEN DEĞİL: V2'de `approved`
		// diye bir sorgu parametresi yok, iki ayrı uç var.
		target := l.baseURL +
			fmt.Sprintf(tyPoolPath(approved), supplier) + "?" + q.Encode()
		req, err := tyRequest(ctx, http.MethodGet, target, creds)
		if err != nil {
			return err
		}
		resp, err := l.client.Do(ctx, httpclient.Key{
			Source: domain.MarketplaceTrendyol,
			Seller: supplier,
		}, req)
		if err != nil {
			return fmt.Errorf("trendyol ilan listesi çağrısı: %w", err)
		}

		decoded, raw, err := tyReadCatalogPage(resp)
		if err != nil {
			return err
		}

		// BOŞ SAYFA SON SAYFA: Trendyol `totalPages` veriyor ama
		// `nextPageToken` ile ilerlerken o sayı güvenilir bir bitiş
		// koşulu değil. Boş `content` ikisinde de kesin bitiş.
		if len(decoded.Content) == 0 {
			return nil
		}

		// HAM BAYTLAR KAYIT BAŞINA: sayfanın tamamı her satıra
		// yazılsaydı aynı yarım megabayt yüz kez saklanırdı.
		hamlar := pullItemRaws(raw, "content")
		for i, c := range decoded.Content {
			kayitlar := tyRecords(c, approved, pullItemRaw(hamlar, i))
			for _, kayit := range kayitlar {
				if kayit.ExternalKey == "" {
					// KİMLİKSİZ İLAN ATLANIYOR: tekillik anahtarı o
					// alan ve boşsa her turda bir kez daha eklenirdi.
					continue
				}
				if err := yield(kayit); err != nil {
					return err
				}
			}
		}

		// SON SAYFA MI: gelen kayıt sayısı istenen boydan azsa
		// arkasında sayfa yok.
		if len(decoded.Content) < size {
			return nil
		}

		page++
		if (page+1)*size > tyMaxOffset {
			// 10.000'İNCİ KAYITTAN SONRA İMLEÇLE DEVAM: belge
			// `nextPageToken` alanını bunun için veriyor. Jeton
			// gelmediyse okunacak bir şey kalmamıştır.
			if strings.TrimSpace(decoded.NextPageToken) == "" {
				return nil
			}
			token = strings.TrimSpace(decoded.NextPageToken)
			page = 0
		}
	}
	return errTooManyPages("trendyol")
}

// tyReadCatalogPage, cevabı okur ve gövdeyi kapatır.
//
// AYRI FONKSİYON, çünkü gövdenin kapatılması `defer` ile döngünün
// SONUNA değil her turun sonuna bağlanmak zorunda. Döngü içinde
// `defer` yazılsaydı bin sayfalık bir okumada bin bağlantı açık
// kalırdı (pkg/httpclient zaman aşımını gövdenin kapanmasına
// bağlıyor).
func tyReadCatalogPage(resp *http.Response) (tyCatalogPage, []byte,
	error) {

	raw, err := readPullBody("trendyol", resp)
	if err != nil {
		return tyCatalogPage{}, nil, err
	}
	// 404: boş sayfa, hata değil.
	if raw == nil {
		return tyCatalogPage{}, nil, nil
	}

	var decoded tyCatalogPage
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return tyCatalogPage{}, raw,
			pullDecodeError("trendyol", raw, err)
	}
	return decoded, raw, nil
}

// tyRecords, bir içerik kaydını ilan kayıtlarına çevirir.
//
// BİR KART BİRDEN ÇOK SATIR ÜRETEBİLİYOR: onaylı cevapta bir
// `content` kaydı bir ilan KARTI ve altındaki her `variants[]` ayrı
// bir barkod, yani ayrı bir ilan. Kart düzeyinde tek satır üretilseydi
// çok varyantlı ürünün yalnız bir barkodu çekilir, kalanı
// "pazaryerinde yok" görünürdü.
//
// VARYANT YOKSA KARTIN KENDİSİ TEK SATIR: onaysız cevap `variants[]`
// döndürmüyor, barkodu üst seviyede veriyor.
func tyRecords(c tyCatalogItem, approved bool, raw []byte) []application.ChannelListingRecord {

	// SEBEP METNİ HAM (ADR-0054 §4): kod yok, serbest metin var.
	reasons := make([]string, 0, len(c.RejectReasonDetails))
	for _, d := range c.RejectReasonDetails {
		text := strings.TrimSpace(d.RejectReason)
		if detail := strings.TrimSpace(d.RejectReasonDetail); detail != "" {
			if text != "" {
				text += " — " + detail
			} else {
				text = detail
			}
		}
		reasons = append(reasons, text)
	}
	reason := strings.Join(uniqueReasons(reasons), reasonSeparator)

	external := strings.TrimSpace(c.ID)
	if external == "" {
		for _, id := range []int64{c.ContentID, c.ContentID2} {
			if id != 0 {
				external = strconv.FormatInt(id, 10)
				break
			}
		}
	}

	title := strings.TrimSpace(c.Title)
	sku := strings.TrimSpace(c.StockCode)

	if len(c.Variants) == 0 {
		// ONAYSIZ CEVAP: statü alanı doğrudan geliyor
		// (`pendingApproval` / `rejected`). Boşsa bayraklardan
		// türetiliyor.
		status := strings.TrimSpace(c.Status)
		if status == "" {
			status = tyDominantStatus(c.Approved, c.OnSale, c.Archived,
				c.Locked, c.Blacklisted, c.Rejected)
		}
		barcode := strings.TrimSpace(c.Barcode)
		return []application.ChannelListingRecord{{
			ExternalKey: pullKey(external, barcode, sku),
			ExternalID:  external,
			Barcode:     barcode,
			MerchantSKU: sku,
			Title:       title,
			Status:      status,
			Reason:      reason,
			Stock:       stockPtr(c.Quantity),
			ListPrice:   moneyFromFloat(c.ListPrice),
			SalePrice:   moneyFromFloat(c.SalePrice),
			ImageURL:    tyFirstImage(c),
			Raw:         raw,
		}}
	}

	out := make([]application.ChannelListingRecord, 0, len(c.Variants))
	for _, v := range c.Variants {
		barcode := strings.TrimSpace(v.Barcode)
		// VARYANTINKİ ÖNCE, KARTINKİ YEDEK: onaylı cevap stok kodunu
		// varyantta, onaysız cevap kartta veriyor.
		varyantSku := strings.TrimSpace(v.StockCode)
		if varyantSku == "" {
			varyantSku = sku
		}
		// BAYRAKLAR VARYANT SEVİYESİNDE: belgedeki ham alan tablosu
		// `variants[].onSale`, `variants[].locked`,
		// `variants[].archived`, `variants[].blacklisted` diyor
		// (pazaryeri_statu_islemleri.md §1). Kart seviyesindeki
		// `approved` ise havuzu söylüyor.
		status := tyDominantStatus(approved, v.OnSale, v.Archived,
			v.Locked, v.Blacklisted, c.Rejected)
		// BASKIN AD DIŞINDAKİ BAYRAKLAR DA TAŞINIYOR: kova sayıları
		// panelle ancak böyle tutuyor (FilterCodes'un başındaki
		// tabloya bak).
		ekler := tyOtherStatuses(status, v.OnSale, v.Archived,
			v.Locked, v.Blacklisted)
		out = append(out, application.ChannelListingRecord{
			// KİMLİK VARYANT BAŞINA AYRI: bir kartın altındaki iki
			// barkod iki ayrı ilan. Kart kimliği anahtar yapılsaydı
			// ikisi tek satıra düşer, biri sessizce kaybolurdu.
			ExternalKey:   pullKey("", barcode, varyantSku),
			ExtraStatuses: ekler,
			ExternalID:    external,
			Barcode:       barcode,
			MerchantSKU:   varyantSku,
			Title:         title,
			Status:        status,
			Reason:        reason,
			Stock:         stockPtr(v.Stock.Quantity),
			ListPrice:     moneyFromFloat(v.Price.ListPrice),
			SalePrice:     moneyFromFloat(v.Price.SalePrice),
			// GÖRSEL KART DÜZEYİNDE: Trendyol varyant başına ayrı
			// görsel döndürmüyor, kartın görselleri bütün
			// varyantlarda aynı.
			ImageURL: tyFirstImage(c),
			Raw:      raw,
		})
	}
	return out
}

// SplitReasons, ham sebep metnini ayrı sebeplere böler.
//
// Trendyol HATA KODU VERMİYOR (ADR-0054 §4): sebep serbest metin, o
// yüzden `Code` boş kalıyor ve ekran süzgeci sebebi metniyle süzüyor.
// Metin çevrilmiyor, olduğu gibi taşınıyor (ADR-0054 §1).
func (a *TrendyolListingActions) SplitReasons(
	raw string) []application.ListingReason {

	return splitPlainReasons(raw)
}

// tyOtherStatuses, baskın ad DIŞINDA açık olan bayrakların adlarını
// verir.
//
// Trendyol'un bayrakları birbirini dışlamıyor; bir ilan hem arşivde
// hem kara listede olabiliyor. Baskın ad tek bir kova seçiyor, bu
// liste ötekilerin de sayılmasını sağlıyor.
func tyOtherStatuses(dominant string, onSale, archived, locked,
	blacklisted bool) []string {

	var out []string
	for _, c := range []struct {
		acik bool
		ad   string
	}{
		{blacklisted, tyStatusBlacklisted},
		{locked, tyStatusLocked},
		{archived, tyStatusArchived},
		{onSale, tyStatusOnSale},
	} {
		if c.acik && c.ad != dominant {
			out = append(out, c.ad)
		}
	}
	return out
}

// tyFirstImage, kartın ilk görselini verir.
//
// İKİ ALAN SIRAYLA DENENİYOR: onaylı cevap `images`, onaysız cevap
// `media` dolduruyor. Hangisinin geldiği havuza göre değişiyor ve
// çağıran hangi havuzda olduğunu bilmek zorunda kalmıyor.
func tyFirstImage(c tyCatalogItem) string {
	urls := make([]string, 0, len(c.Images)+len(c.Media))
	for _, g := range c.Images {
		urls = append(urls, g.URL)
	}
	for _, g := range c.Media {
		urls = append(urls, g.URL)
	}
	return firstImage(urls)
}

// ── 11.3 Pazaryeri kova sayıları ───────────────────────────────────────

// tyCountStatuses, Trendyol panelinin kova süzgeçleri.
//
// BELGE: urun_islemleri.md · "status" parametresi archived/blacklisted/
// locked/onSale/notOnSale alabiliyor; cevabın totalElements'i o süzgece
// uyan ilan sayısı — panelde görünen sayının ta kendisi. Yerel bayrak
// sayımı Trendyol'un iç kuralını tutturamadığı için (ham arşiv 6812 vs
// panel 6801) kova sayıları buradan okunuyor.
var tyCountStatuses = []string{
	tyStatusOnSale, "notOnSale", tyStatusArchived, tyStatusLocked,
	tyStatusBlacklisted,
}

// StatusCounts, her kovanın pazaryerindeki ilan sayısını okur
// (application.ChannelStatusCounts).
//
// KOVA BAŞINA TEK `size=1` SORGUSU: yalnız totalElements okunuyor,
// içeriğe gerek yok. Beş statü + onaysız havuz = altı hafif istek; hız
// sınırı ListAll'ın sayfalarıyla aynı anahtardan geçiyor (ADR-0021).
func (l *TrendyolListing) StatusCounts(ctx context.Context,
	creds map[string]string) (map[string]int, error) {

	ctx = ensureContext(ctx)
	if err := requireCreds("trendyol kova sayısı", creds,
		"api_key", "api_secret", "supplier_id"); err != nil {
		return nil, err
	}

	out := make(map[string]int, len(tyCountStatuses)+1)
	// STATÜ KOVALARI ONAYLI HAVUZDAN: arşiv/kilit/kara liste de bir kez
	// onaylanmış ürünler; onaylı havuzun status süzgeci panelle aynı
	// sayıyı veriyor.
	for _, s := range tyCountStatuses {
		n, err := l.poolTotal(ctx, creds, true, s)
		if err != nil {
			return nil, err
		}
		out[s] = n
	}
	// ONAY SÜRECİ ONAYSIZ HAVUZUN TAMAMI: ayrı bir status süzgeci yok,
	// havuzun kendisi bu kova.
	un, err := l.poolTotal(ctx, creds, false, "")
	if err != nil {
		return nil, err
	}
	out["unapproved"] = un
	return out, nil
}

// poolTotal, bir havuzun (status süzgeçli) totalElements değerini verir.
func (l *TrendyolListing) poolTotal(ctx context.Context,
	creds map[string]string, approved bool, status string) (int, error) {

	supplier := strings.TrimSpace(creds["supplier_id"])
	q := url.Values{}
	q.Set("size", "1")
	q.Set("page", "0")
	if status != "" {
		q.Set("status", status)
	}
	target := l.baseURL +
		fmt.Sprintf(tyPoolPath(approved), supplier) + "?" + q.Encode()
	req, err := tyRequest(ctx, http.MethodGet, target, creds)
	if err != nil {
		return 0, err
	}
	resp, err := l.client.Do(ctx, httpclient.Key{
		Source: domain.MarketplaceTrendyol, Seller: supplier,
	}, req)
	if err != nil {
		return 0, fmt.Errorf("trendyol kova sayısı çağrısı: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode >= 400 {
		return 0, fmt.Errorf("trendyol kova sayısı %d: %s",
			resp.StatusCode, readErrorBody(resp.Body))
	}
	var page tyCatalogPage
	if _, err := decodeRaw(resp.Body, &page); err != nil {
		return 0, fmt.Errorf("trendyol kova sayısı: %w", err)
	}
	return page.TotalElements, nil
}

// ── Süzgeç grupları ───────────────────────────────────────────────────

// tyFilterGroups, Trendyol panelinin kova kırılımı.
//
// TEK GRUP: Trendyol panelinde onay süreci ana kovalardan biri ve
// kullanıcı onu orada görüyor — Hepsiburada'daki gibi ayrı bir "API
// statüsü" ekseni yok.
//
// TABLO BELGEDEN GELİYOR: pazaryeri_statu_islemleri.md §1 · "Üst kova
// ve alt durum nasıl türüyor". Belgede olmayan kova yazılmıyor.
//
// ÖĞE KODLARI `Classify`'IN ÜRETTİĞİ DEĞERLER: üst kova için
// `status_group`, alt kova için `status_detail`. Ayrı bir kod kümesi
// uydurulsaydı iki yerde iki ayrı eşleme tutmak gerekirdi ve biri
// ötekinden sessizce ayrışırdı.
var tyFilterGroups = []application.ListingFilterGroup{{
	Key: application.ListingFilterKeyStatus,
	Items: []application.ListingFilterItem{
		{
			Code:  application.ListingGroupActive,
			Label: "Aktif Ürünler",
			Tone:  application.ListingToneActive,
		},
		{
			Code:  application.ListingGroupApproval,
			Label: "Onay Sürecindeki Ürünler",
			Tone:  application.ListingToneNeutral,
			Children: []application.ListingFilterItem{
				{
					Code:  application.ListingDetailPendingApproval,
					Label: "Onay Bekleyenler",
					Tone:  application.ListingToneNeutral,
				},
				{
					Code:  application.ListingDetailReviseRequired,
					Label: "Revize Yapılması Gerekenler",
					Tone:  application.ListingToneBlocked,
				},
			},
		},
		{
			Code:  application.ListingGroupPassive,
			Label: "Pasif Ürünler",
			Tone:  application.ListingToneNeutral,
			Children: []application.ListingFilterItem{
				{
					// TÜKENEN UYARI RENGİ: stok yazılınca ilan satışa
					// dönüyor, yani kullanıcının yapabileceği bir iş
					// var. Engel değil.
					Code:  application.ListingDetailOutOfStock,
					Label: "Tükenenler",
					Tone:  application.ListingToneWarning,
				},
				{
					Code:  application.ListingDetailPriceRequired,
					Label: "Fiyatı Girilmesi Gerekenler",
					Tone:  application.ListingToneWarning,
				},
				{
					// KİLİT ENGEL RENGİ: API'den açılmıyor, Trendyol
					// panelinden ya da destekten çözülüyor.
					Code:  application.ListingDetailLocked,
					Label: "Kilitliler",
					Tone:  application.ListingToneBlocked,
					// SEBEP SÜZGECİ BURADA ANLAMLI: Trendyol kilidin
					// sebebini `lockReason` ile bildiriyor ve aynı
					// kovada birkaç ayrı sebep bir arada duruyor.
					HasReasons: true,
				},
				{
					Code:  application.ListingDetailArchived,
					Label: "Arşivdekiler",
					Tone:  application.ListingToneNeutral,
				},
				{
					Code:  application.ListingDetailSaleClosed,
					Label: "Satışa Kapananlar",
					Tone:  application.ListingToneNeutral,
					// SEBEP SÜZGECİ BURADA ANLAMLI: kara listeye
					// alınan ilanın sebebi `blacklistReason` ile
					// geliyor (marka ihlali, içerik ihlali…).
					HasReasons: true,
				},
			},
		},
	},
}}

// FilterGroups, Trendyol'un süzgeç gruplarını verir.
func (a *TrendyolListingActions) FilterGroups() []application.ListingFilterGroup {
	return tyFilterGroups
}

// tyPanelCountMap, Trendyol'un status adlarını ekranın kova kodlarına
// eşler. Canlı ölçümle doğrulandı (Yazan Teknoloji · Trendyol):
//
//	status        totalElements   kova
//	onSale              457        Aktif Ürünler
//	notOnSale          7229        Pasif Ürünler
//	archived           6801        Arşivdekiler
//	locked                9        Kilitliler
//	blacklisted         635        Satışa Kapananlar
//	unapproved            8        Onay Sürecindeki Ürünler
//
// TÜKENENLER VE FİYATI GİRİLMESİ GEREKENLER YOK: Trendyol bunları ayrı
// bir status süzgeciyle vermiyor (ikisi de notOnSale'in alt kırılımı,
// stok/fiyat sayısından türüyor). O iki kova yerel sayımda kalıyor ve
// zaten panelle tutuyor.
var tyPanelCountMap = map[string]string{
	tyStatusOnSale:      application.ListingGroupActive,
	"notOnSale":         application.ListingGroupPassive,
	tyStatusArchived:    application.ListingDetailArchived,
	tyStatusLocked:      application.ListingDetailLocked,
	tyStatusBlacklisted: application.ListingDetailSaleClosed,
	"unapproved":        application.ListingGroupApproval,
}

// PanelCounts, Trendyol'un panel sayılarını ekranın kova kodlarına
// çevirir (application.ChannelPanelCounts).
//
// Yerel bayrak sayımı Trendyol'un iç kuralını tutturamıyordu (ham arşiv
// 6812 vs panel 6801); bu eşlemeyle kovalar doğrudan panelin kendi
// sayısından geliyor.
func (a *TrendyolListingActions) PanelCounts(
	panel map[string]int) map[string]int {

	if len(panel) == 0 {
		return nil
	}
	out := make(map[string]int, len(tyPanelCountMap))
	for status, code := range tyPanelCountMap {
		if n, varsa := panel[status]; varsa {
			out[code] = n
		}
	}
	return out
}

// FilterCodes, bir ilanın hangi kovaya düştüğünü verir.
//
// ⚠ KOVA ROZETLERİNDEKİ SAYILAR ARTIK BURADAN GELMİYOR: rozet sayıları
// PanelCounts ile Trendyol'un kendi panelinden (`status` süzgeci →
// totalElements) okunuyor, çünkü Trendyol bir ilanı birden çok bayrakla
// işaretliyor ve kendi iç kuralıyla sayıyor; ham bayrak sayımı panelden
// sapıyordu (aşağıdaki tablo). FilterCodes bugün SATIR SÜZMEYİ sürdürüyor:
// kullanıcı bir kovaya tıkladığında o koda düşen satırlar listeleniyor.
//
// `Classify`'IN SONUCU, yeniden sınıflandırma YAPILMIYOR: alt durum ham
// statüden değil stok ve fiyat sayılarından türüyor ve o kural tek yerde,
// `Classify` içinde duruyor. İkinci bir yerde tekrarlansaydı ikisi
// sessizce ayrışırdı.
//
// EN ALT KOD DÖNÜYOR: alt durumu varsa o, yoksa üst kova.
func (a *TrendyolListingActions) FilterCodes(
	in application.ListingStatusInput) map[string][]string {

	out := statusFilterCodes(a.Classify(in))

	mevcut := map[string]bool{}
	for _, c := range out[application.ListingFilterKeyStatus] {
		mevcut[c] = true
	}
	ekle := func(kod string) {
		if kod == "" || mevcut[kod] {
			return
		}
		mevcut[kod] = true
		out[application.ListingFilterKeyStatus] = append(
			out[application.ListingFilterKeyStatus], kod)
	}

	// TÜKENEN × FİYATI GİRİLMESİ GEREKEN KESİŞİMİ: İKİ KOVADA BİRDEN.
	//
	// `approved` havuzunda bir ilan hem stoksuz hem fiyatsız olabilir.
	// Classify SATIRDA tek alt durum gösteriyor (tukendi; stoksuz ürüne
	// fiyat yazmak onu satışa döndürmüyor, önce stok) — ama KOVA
	// SAYILARI tek alt duruma göre sayılınca panelle tutmuyordu:
	//
	//   Yazan Teknoloji · Trendyol, approved havuzu:
	//     stoksuz           365   → Tükenenler
	//     fiyatsız          117   → Fiyatı Girilmesi Gerekenler
	//     ikisi birden      117   (fiyatsızların HEPSİ aynı zamanda stoksuz)
	//
	// Baskın alt durum tukendi olduğu için o 117 ilan "Fiyatı Girilmesi
	// Gerekenler" kovasından düşüyordu: panel 117, bizde 0. Trendyol'un
	// kendi paneli aynı ilanı İKİ KOVADA BİRDEN sayıyor; stok ve fiyat
	// bağımsız eksikler.
	//
	// YALNIZ `approved` HAVUZUNDA: arşiv/kilit/kara liste ilanları stok
	// ya da fiyat sıfır olsa bile Tükenenler/Fiyat kovasına girmiyor
	// (panel de öyle). Onların alt durumu kendi bayrağından geliyor.
	if strings.EqualFold(strings.TrimSpace(in.ExternalStatus),
		tyStatusApproved) {
		if zeroStock(in.Stock) {
			ekle(application.ListingDetailOutOfStock)
		}
		if zeroPrice(in.SalePrice) {
			ekle(application.ListingDetailPriceRequired)
		}
	}

	// ÖTEKİ BAYRAKLAR DA KENDİ KOVASINI SAYIYOR.
	//
	// Trendyol tek bir statü alanı döndürmüyor: `archived`,
	// `blacklisted`, `locked`, `onSale` ayrı ayrı bayraklar ve bir
	// ilan birkaçını birden taşıyabiliyor. `ExternalStatus` alanına
	// baskın olanın adı yazılıyor — izin matrisi tek anahtarla
	// çalışıyor — ama KOVA SAYILARI baskın ada göre sayılınca
	// panelle tutmuyordu:
	//
	//   bayrak           ham sayı   baskın ada göre   panel
	//   archived            6812          6234         6801
	//   blacklisted          633           633          629
	//   locked                 9             8            9
	//
	// 578 ilan hem arşivde hem kara listede; baskın ad kara listeyi
	// seçtiği için arşiv kovasından düşüyorlardı. Trendyol'un kendi
	// paneli onları İKİ KOVADA BİRDEN sayıyor ve kullanıcı ikisinde
	// de görüyor — alt kovaların toplamı bu yüzden üst kovadan
	// büyük.
	//
	// ÜST KOVA YİNE BİR KEZ SAYILIYOR: `statusFilterCodes` grup
	// kodunu zaten koydu, buraya yalnız alt kovalar ekleniyor.
	for _, ham := range in.ExtraStatuses {
		row, known := tyStatusTable.lookup(ham)
		if !known {
			continue
		}
		ekle(row.detail)
	}
	return out
}

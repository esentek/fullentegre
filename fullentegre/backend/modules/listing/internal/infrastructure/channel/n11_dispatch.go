// ROL:     DRIVEN ADAPTER
//          n11 ürün gönderimi: gönder, sonucu sor, ilanın durumunu sor,
//          izin matrisi, statü eşlemesi (change 20 · 5.9–5.13).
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
	// n11CreatePath, ürün gönderim ucu.
	n11CreatePath = "/ms/product/tasks/product-create"

	// n11TaskDetailPath, gönderim sonucu ucu. GET DEĞİL, POST: n11 iş
	// numarasını gövdede istiyor.
	n11TaskDetailPath = "/ms/product/task-details/page-query"

	// n11ProductQueryPath, satıcının kendi ürünlerini sorgulama ucu.
	n11ProductQueryPath = "/ms/product-query"

	// n11MaxItems, tek istekte gönderilebilecek azami kalem.
	n11MaxItems = 1000

	// n11DateLayout, n11'in tarih biçimi. GÜN ÖNCE: "12-08-2024" 12
	// Ağustos demek, 8 Aralık değil.
	n11DateLayout = "02-01-2006 15:04:05"
)

// n11'in KENDİ ürün statüleri (`status`).
//
// ⚠ İSTEKTEKİ ADI `productStatus`, CEVAPTAKİ ADI `status`. İki ad aynı
// şeyi gösteriyor; cevabı `productStatus` diye okumak boş değer
// döndürüyordu.
const (
	n11StatusActive            = "Active"
	n11StatusSuspended         = "Suspended"
	n11StatusInApproval        = "InApproval"
	n11StatusInCatalogApproval = "InCatalogApproval"
	n11StatusCatalogRejected   = "CatalogRejected"
	n11StatusProhibited        = "Prohibited"
	n11StatusUnlisted          = "Unlisted"
)

// ── 5.9 Gönderim ──────────────────────────────────────────────────────

// N11Publisher, ürünü n11'e gönderir.
type N11Publisher struct {
	client  doer
	baseURL string
}

func NewN11Publisher(c doer) *N11Publisher {
	return &N11Publisher{client: c, baseURL: n11Base}
}

func (p *N11Publisher) SetBaseURL(u string) { p.baseURL = u }

func (p *N11Publisher) Channel() string { return domain.MarketplaceN11 }

func (p *N11Publisher) MaxItemsPerRequest() int { return n11MaxItems }

// n11CreateSKU, gönderim gövdesindeki tek kalem.
type n11CreateSKU struct {
	Title               string           `json:"title"`
	Description         string           `json:"description"`
	CategoryID          int64            `json:"categoryId"`
	CurrencyType        string           `json:"currencyType"`
	ProductMainID       string           `json:"productMainId"`
	PreparingDay        int              `json:"preparingDay"`
	ShipmentTemplate    string           `json:"shipmentTemplate"`
	MaxPurchaseQuantity int              `json:"maxPurchaseQuantity,omitempty"`
	StockCode           string           `json:"stockCode"`
	Barcode             string           `json:"barcode,omitempty"`
	Quantity            int              `json:"quantity"`
	Images              []n11CreateImage `json:"images"`
	Attributes          []n11CreateAttr  `json:"attributes"`
	SalePrice           float64          `json:"salePrice"`
	ListPrice           float64          `json:"listPrice"`
	VatRate             int              `json:"vatRate"`
}

type n11CreateImage struct {
	URL   string `json:"url"`
	Order int    `json:"order"`
}

// n11CreateAttr, öznitelik değeri.
//
// İKİ ALANDAN BİRİ DOLUYOR: kategori şeması `customValue=false` dediyse
// `valueId`, `true` dediyse `customValue`. İkisini birden göndermek
// n11'de hataya yol açıyor; bu yüzden ikisi de `omitempty`.
type n11CreateAttr struct {
	ID          int64  `json:"id"`
	ValueID     int64  `json:"valueId,omitempty"`
	CustomValue string `json:"customValue,omitempty"`
}

type n11CreateRequest struct {
	Payload struct {
		Integrator string         `json:"integrator"`
		SKUs       []n11CreateSKU `json:"skus"`
	} `json:"payload"`
}

type n11CreateResponse struct {
	ID      int64    `json:"id"`
	Type    string   `json:"type"`
	Status  string   `json:"status"`
	Reasons []string `json:"reasons"`
}

// Publish, ürünü ve varyantlarını tek istekte gönderir.
func (p *N11Publisher) Publish(ctx context.Context,
	creds map[string]string, req application.ChannelPublishRequest) (
	*application.DispatchHandle, error) {

	ctx = ensureContext(ctx)
	if err := requireCreds("n11 gönderim", creds,
		"app_key", "app_secret"); err != nil {
		return nil, err
	}
	if len(req.Variants) == 0 {
		return nil, fmt.Errorf("n11 gönderim: varyant yok")
	}
	if len(req.Variants) > n11MaxItems {
		return nil, fmt.Errorf("n11 gönderim: %d varyant, azami %d",
			len(req.Variants), n11MaxItems)
	}

	// ŞABLON ALANLARI KANALIN KENDİ ANAHTARLARI: uygulama katmanı
	// bunları tanımıyor, şablonu olduğu gibi taşıyor.
	//
	// PARA BİRİMİ VE AZAMİ ADET ŞABLON FORMUNDA SORULMUYOR (bkz.
	// n11_rules.go) ama okumaları duruyor: eski bir şablonda yazıyorsa
	// değeri yine geçerli. Para birimi boşsa TL gidiyor, azami adet
	// sıfırsa alan hiç gönderilmiyor.
	shipment := strings.TrimSpace(req.Template["shipment_template"])
	currency := firstNonEmpty(req.Template["currency_type"], "TL")
	preparing := int(parseInt64(req.Template["preparing_day"]))
	maxPurchase := int(parseInt64(req.Template["max_purchase_quantity"]))

	images := make([]n11CreateImage, 0, len(req.ImageURLs))
	for i, u := range req.ImageURLs {
		if strings.TrimSpace(u) == "" {
			continue
		}
		// SIRA 1'DEN BAŞLIYOR: belge örneğinde sıfır da geçiyor ama
		// birinci görselin kapak olması için birden başlatılıyor.
		images = append(images, n11CreateImage{
			URL: strings.TrimSpace(u), Order: i + 1,
		})
	}

	var body n11CreateRequest
	body.Payload.Integrator = firstNonEmpty(creds["integrator_name"],
		"SelfIntegration")

	for _, v := range req.Variants {
		sku := n11CreateSKU{
			Title:               strings.TrimSpace(req.Title),
			Description:         req.Description,
			CategoryID:          parseInt64(req.CategoryID),
			CurrencyType:        currency,
			ProductMainID:       strings.TrimSpace(req.GroupCode),
			PreparingDay:        preparing,
			ShipmentTemplate:    shipment,
			MaxPurchaseQuantity: maxPurchase,
			StockCode:           strings.TrimSpace(v.MerchantSKU),
			Barcode:             strings.TrimSpace(v.Barcode),
			Quantity:            int(parseInt64(v.Stock)),
			Images:              images,
			SalePrice:           parseFloat(v.SalePrice),
			ListPrice:           parseFloat(v.ListPrice),
			VatRate:             int(parseInt64(v.VATRate)),
		}
		for _, a := range v.Attributes {
			attr := n11CreateAttr{ID: parseInt64(a.ExternalID)}
			if id := parseInt64(a.ValueExternalID); id != 0 {
				attr.ValueID = id
			} else {
				attr.CustomValue = strings.TrimSpace(a.ValueText)
			}
			sku.Attributes = append(sku.Attributes, attr)
		}
		body.Payload.SKUs = append(body.Payload.SKUs, sku)
	}

	httpReq, err := postJSON(ctx, p.baseURL+n11CreatePath, body,
		func(c context.Context, method, u string, b io.Reader) (
			*http.Request, error) {
			return n11RequestBody(c, method, u, b, creds)
		})
	if err != nil {
		return nil, err
	}

	resp, err := p.client.Do(ctx, httpclient.Key{
		Source: domain.MarketplaceN11,
	}, httpReq)
	if err != nil {
		return nil, fmt.Errorf("n11 gönderim çağrısı: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("n11 gönderim %d: %s", resp.StatusCode,
			readErrorBody(resp.Body))
	}

	var decoded n11CreateResponse
	if _, err := decodeRaw(resp.Body, &decoded); err != nil {
		return nil, fmt.Errorf("n11 gönderim: %w", err)
	}
	// REJECT = İŞ HİÇ İŞLEME ALINMADI: takip anahtarı verilse de
	// sorgulanacak bir şey yok. Sebep metinleri olduğu gibi taşınıyor.
	if strings.EqualFold(decoded.Status, "REJECT") {
		return nil, fmt.Errorf("n11 gönderim reddedildi: %s",
			strings.Join(uniqueReasons(decoded.Reasons), " · "))
	}
	if decoded.ID == 0 {
		return nil, fmt.Errorf("n11 gönderim: takip anahtarı boş döndü")
	}
	return &application.DispatchHandle{
		TrackingKey: fmt.Sprintf("%d", decoded.ID),
	}, nil
}

// ── 5.10 Sonuç ────────────────────────────────────────────────────────

// N11DispatchResult, takip anahtarıyla gönderim sonucunu okur.
type N11DispatchResult struct {
	client  doer
	baseURL string
}

func NewN11DispatchResult(c doer) *N11DispatchResult {
	return &N11DispatchResult{client: c, baseURL: n11Base}
}

func (r *N11DispatchResult) SetBaseURL(u string) { r.baseURL = u }

func (r *N11DispatchResult) Channel() string { return domain.MarketplaceN11 }

// TrackingWindow, takip anahtarının ömrü.
//
// SIFIR — BELGELENMEMİŞ. n11 iş numarasının ne kadar sorgulanabildiğini
// yazmıyor.
func (r *N11DispatchResult) TrackingWindow() time.Duration { return 0 }

type n11TaskDetailRequest struct {
	TaskID   int64 `json:"taskId"`
	Pageable struct {
		Page int `json:"page"`
		Size int `json:"size"`
	} `json:"pageable"`
}

// n11TaskDetail, sonuç cevabı.
//
// İKİ AYRI `reasons` DİZİSİ VAR: biri kalemin kendisinde
// (`content[].reasons`), biri içindeki `sku` nesnesinde
// (`content[].sku.reasons`). İkisi her zaman aynı değil; ikisi de
// okunup birleştiriliyor, tekrarı atılıyor.
type n11TaskDetail struct {
	TaskID int64 `json:"taskId"`
	SKUs   struct {
		Content []struct {
			ItemCode string   `json:"itemCode"`
			Status   string   `json:"status"`
			Reasons  []string `json:"reasons"`
			SKU      struct {
				Reasons []string `json:"reasons"`
			} `json:"sku"`
		} `json:"content"`
		TotalPages int  `json:"totalPages"`
		Last       bool `json:"last"`
	} `json:"skus"`
	CreatedDate  string `json:"createdDate"`
	ModifiedDate string `json:"modifiedDate"`
	Status       string `json:"status"`
}

// ReadResult, iş numarasıyla sonucu sorar.
func (r *N11DispatchResult) ReadResult(ctx context.Context,
	creds map[string]string, trackingKey string) (
	*application.DispatchResult, error) {

	ctx = ensureContext(ctx)
	if err := requireCreds("n11 sonuç", creds,
		"app_key", "app_secret"); err != nil {
		return nil, err
	}
	taskID := parseInt64(trackingKey)
	if taskID == 0 {
		return nil, fmt.Errorf("n11 sonuç: takip anahtarı geçersiz (%q)",
			trackingKey)
	}

	var body n11TaskDetailRequest
	body.TaskID = taskID
	body.Pageable.Page = 0
	body.Pageable.Size = n11MaxItems

	httpReq, err := postJSON(ctx, r.baseURL+n11TaskDetailPath, body,
		func(c context.Context, method, u string, b io.Reader) (
			*http.Request, error) {
			return n11RequestBody(c, method, u, b, creds)
		})
	if err != nil {
		return nil, err
	}

	resp, err := r.client.Do(ctx, httpclient.Key{
		Source: domain.MarketplaceN11,
	}, httpReq)
	if err != nil {
		return nil, fmt.Errorf("n11 sonuç çağrısı: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("n11 sonuç %d: %s", resp.StatusCode,
			readErrorBody(resp.Body))
	}

	var decoded n11TaskDetail
	raw, err := decodeRaw(resp.Body, &decoded)
	if err != nil {
		return nil, fmt.Errorf("n11 sonuç: %w", err)
	}

	out := &application.DispatchResult{
		// ÜST SEVİYE `status` İŞİN DURUMU, kalemin değil.
		// `PROCESSED` bitti demek; `IN_QUEUE` sürüyor; `REJECT` iş hiç
		// işlenmedi ve bu da bitmiş sayılıyor — beklemenin anlamı yok.
		Finished: strings.EqualFold(decoded.Status, "PROCESSED") ||
			strings.EqualFold(decoded.Status, "REJECT"),
		Raw: raw,
	}
	for _, c := range decoded.SKUs.Content {
		out.Items = append(out.Items, application.DispatchItemResult{
			// `itemCode` STOK KODU, barkod değil: n11 sonucu satıcı
			// kodu üzerinden söylüyor.
			MerchantSKU: strings.TrimSpace(c.ItemCode),
			Accepted:    strings.EqualFold(c.Status, "SUCCESS"),
			Reasons:     uniqueReasons(c.Reasons, c.SKU.Reasons),
		})
	}
	return out, nil
}

// n11ParseDate, n11'in tarih biçimini çözer.
//
// AYRI DURUYOR ve hata döndürmüyor: tarih yalnız kullanıcıya
// gösterilecek bilgi, akışı belirlemiyor. Çözülemeyen tarih sıfır
// zaman olarak geliyor ve ham gövdede olduğu gibi duruyor.
func n11ParseDate(s string) time.Time {
	t, err := time.Parse(n11DateLayout, strings.TrimSpace(s))
	if err != nil {
		return time.Time{}
	}
	return t
}

// ── 5.11 İlan durumu ──────────────────────────────────────────────────

// N11Listing, ilanı stok koduyla sorar.
type N11Listing struct {
	client  doer
	baseURL string
}

func NewN11Listing(c doer) *N11Listing {
	return &N11Listing{client: c, baseURL: n11Base}
}

func (l *N11Listing) SetBaseURL(u string) { l.baseURL = u }

func (l *N11Listing) Channel() string { return domain.MarketplaceN11 }

// n11ProductPage, ürün sorgusu cevabı.
type n11ProductPage struct {
	Content []struct {
		N11ProductID int64  `json:"n11ProductId"`
		StockCode    string `json:"stockCode"`
		Barcode      string `json:"barcode"`
		Title        string `json:"title"`
		// Status, ÜRÜNÜN ONAY STATÜSÜ. Cevapta adı `status`.
		Status string `json:"status"`
		// SaleStatus, SATIŞ DURUMU — onay statüsünden AYRI bir eksen.
		// Ürün aynı anda `Active` ve `Out_Of_Stock` olabiliyor.
		SaleStatus string `json:"saleStatus"`
		// RejectInfo ŞEMASI BELGELENMEMİŞ (design.md açık soru 4).
		// Tipe bağlanmıyor; ham gövdede duruyor ve metin olarak
		// okunabiliyorsa kullanıcıya yazılıyor.
		RejectInfo any `json:"rejectInfo"`
	} `json:"content"`
	TotalElements int `json:"totalElements"`
}

// ReadByCode, stok kodundan ilanı sorar. İlan yoksa nil döner.
func (l *N11Listing) ReadByCode(ctx context.Context,
	creds map[string]string, barcode, merchantSKU string) (
	*application.ListingState, error) {

	ctx = ensureContext(ctx)
	if err := requireCreds("n11 ilan", creds,
		"app_key", "app_secret"); err != nil {
		return nil, err
	}
	// STOK KODUYLA SORULUYOR: n11'in ürün sorgusu barkod parametresi
	// almıyor (kimlik, grup kodu, stok kodu, marka, kategori).
	code := strings.TrimSpace(merchantSKU)
	if code == "" {
		return nil, fmt.Errorf("n11 ilan: satıcı stok kodu yok")
	}

	q := url.Values{}
	q.Set("stockCode", code)
	q.Set("page", "0")
	q.Set("size", "1")

	target := l.baseURL + n11ProductQueryPath + "?" + q.Encode()
	req, err := n11Request(ctx, http.MethodGet, target, creds)
	if err != nil {
		return nil, err
	}
	resp, err := l.client.Do(ctx, httpclient.Key{
		Source: domain.MarketplaceN11,
	}, req)
	if err != nil {
		return nil, fmt.Errorf("n11 ilan çağrısı: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("n11 ilan %d: %s", resp.StatusCode,
			readErrorBody(resp.Body))
	}

	var page n11ProductPage
	raw, err := decodeRaw(resp.Body, &page)
	if err != nil {
		return nil, fmt.Errorf("n11 ilan: %w", err)
	}
	if len(page.Content) == 0 {
		// İLAN YOK — HATA DEĞİL.
		return nil, nil
	}

	c := page.Content[0]
	return &application.ListingState{
		ExternalID: fmt.Sprintf("%d", c.N11ProductID),
		Status:     strings.TrimSpace(c.Status),
		// BAŞLIK `title` ALANINDAN. Belge bunu "Ürün Adı" diye
		// yazıyor (n11/urun_entegrasyonu/urun_entegrasyonu.md ·
		// product-query cevap alanları tablosu ve örnek cevap).
		Title:   strings.TrimSpace(c.Title),
		Reasons: uniqueReasons([]string{n11RejectText(c.RejectInfo)}),
		Raw:     raw,
	}, nil
}

// n11RejectText, şeması belgelenmemiş ret bilgisinden okunabilir metni
// çıkarır.
//
// ŞEMA UYDURULMUYOR: alan metinse olduğu gibi, nesneyse içindeki metin
// alanları birleştirilerek alınıyor. Tanınmayan biçim boş dönüyor ve
// ham gövdeden okunmaya devam ediyor.
func n11RejectText(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(t)
	case map[string]any:
		parts := make([]string, 0, len(t))
		for _, val := range t {
			if s, ok := val.(string); ok && strings.TrimSpace(s) != "" {
				parts = append(parts, strings.TrimSpace(s))
			}
		}
		return strings.Join(parts, reasonSeparator)
	default:
		return ""
	}
}

// ── 5.12 İzin matrisi ─────────────────────────────────────────────────

// N11ListingActions, ham statüde hangi işlere izin verildiğini söyler.
//
// TABLO BELGEDEN GELİYOR: pazaryeri_statu_islemleri.md §3'teki "Panel
// statüsüne göre" tablosu. Resmi kilit şu: "Ürünü yalnızca onaylı ve
// beklemede statülerini seçerek güncelleyebilirsiniz."
type N11ListingActions struct{ matrix actionMatrix }

func NewN11ListingActions() *N11ListingActions {
	// ARŞİV YOK: n11'de arşiv servisi bulunmuyor. Pasife almak
	// `status: Suspended` göndermek demek, yani satıştan çekmek.
	return &N11ListingActions{matrix: actionMatrix{
		allowed: map[string][]application.ListingAction{
			n11StatusActive: {
				application.ListingActionStock,
				application.ListingActionPrice,
				application.ListingActionContent,
				application.ListingActionCloseSale,
				application.ListingActionDelete,
			},
			n11StatusSuspended: {
				application.ListingActionStock,
				application.ListingActionPrice,
				application.ListingActionContent,
				application.ListingActionOpenSale,
				application.ListingActionDelete,
			},
			// Onay ve katalog süreçlerinde YALNIZ SİLME açık: silme
			// belgesinde statü yasağı yazmıyor, güncelleme
			// belgelerinde açıkça yazıyor.
			n11StatusInApproval: {
				application.ListingActionDelete,
			},
			n11StatusInCatalogApproval: {
				application.ListingActionDelete,
			},
			n11StatusCatalogRejected: {
				application.ListingActionDelete,
			},
			n11StatusProhibited: {
				application.ListingActionDelete,
			},
			n11StatusUnlisted: {
				application.ListingActionDelete,
			},
		},
		reasons: map[string]string{
			n11StatusActive: "Ürün n11'de onaylı. Marka, renk ve beden " +
				"n11'de hiçbir statüde güncellenmiyor.",
			n11StatusSuspended: "Ürün n11'de beklemede. Stok ve fiyat " +
				"yazılabiliyor; satışa açmak için durumu onaylıya " +
				"çevirmek gerekiyor.",
			n11StatusInApproval: "Ürün n11 onay sürecinde. n11 bu " +
				"statüde güncelleme kabul etmiyor; yalnız silme açık.",
			n11StatusInCatalogApproval: "Ürün n11 katalog onayını " +
				"bekliyor. Bu statüde güncelleme kabul edilmiyor.",
			n11StatusCatalogRejected: "n11 ürünü katalogda reddetti. " +
				"API'den düzeltme yolu yok: ürün silinip düzeltilerek " +
				"yeniden yüklenmeli.",
			n11StatusProhibited: "Ürün n11'de yasaklı. Hiçbir güncelleme " +
				"kabul edilmiyor.",
			n11StatusUnlisted: "Ürün n11'de limit dışı. Hiçbir " +
				"güncelleme kabul edilmiyor.",
		},
		unknownReason: "n11 bu ürün için tanımadığımız bir durum " +
			"bildirdi. Hangi işlemlere izin verildiği bilinmediği için " +
			"hepsi kapatıldı.",
	}}
}

func (a *N11ListingActions) Channel() string { return domain.MarketplaceN11 }

func (a *N11ListingActions) AllowedActions(
	externalStatus string) []application.ListingAction {
	return a.matrix.allowedActions(externalStatus)
}

func (a *N11ListingActions) ActionReason(externalStatus string,
	action application.ListingAction) string {
	return a.matrix.actionReason(externalStatus, action)
}

// ── 5.13 Ham statü → üst kova · alt durum · alan izni ──────────────────

// n11Editable, `Active` ve `Suspended` statüsünde güncellenebilen
// alanlar.
//
// KAYNAK: pazaryeri_statu_islemleri.md §3 · "Alan alan güncelleme izni"
// ve altındaki gövde listesi.
//
// BAŞLIK, GÖRSEL, KATEGORİ, MARKA YOK — n11'de HİÇBİR STATÜDE
// değişmiyorlar. `product-update` gövdesinin tamamı: `stockCode`,
// `description`, `vatRate`, `preparingDay`, `shipmentTemplate`,
// `productMainId`, güvenlik özellikleri, `status`. Başlık ve görsel
// yalnız `product-create` ile, yani ilk gönderimde giriyor; sonradan
// düzeltmek ürünü silip yeniden yüklemek demek.
var n11Editable = []string{
	application.ListingFieldDescription,
	application.ListingFieldListPrice,
	application.ListingFieldSalePrice,
	application.ListingFieldStock,
	application.ListingFieldVATRate,
}

// n11StatusTable, n11 ham statüsünden ekranın okuduğu alanlara.
//
// KAYNAK: pazaryeri_statu_islemleri.md §3 · "Üst kova ve alt durum nasıl
// türüyor".
//
// n11'DE ARŞİV, KİLİT VE KARA LİSTE YOK: pasife almak `status:
// Suspended` göndermek demek. "Fiyatı girilmesi gerekenler" kovası da
// yok — n11 sıfır fiyatlı ürünü kabul etmiyor, ilan zaten açılmıyor.
// Yani tükenen × fiyat kesişimi n11'de bulunmuyor.
//
// `Active` SATIRININ KOVASI İKİ EKSENDEN TÜRÜYOR: alt durumu
// n11Classify, stoğa bakarak belirliyor.
var n11StatusTable = statusTable{rows: map[string]statusRow{
	n11StatusActive: {
		group:  application.ListingGroupActive,
		fields: n11Editable,
	},
	n11StatusSuspended: {
		group:  application.ListingGroupPassive,
		detail: application.ListingDetailSaleClosed,
		fields: n11Editable,
		reason: n11ReasonSuspended,
	},
	n11StatusInApproval: {
		group:  application.ListingGroupApproval,
		detail: application.ListingDetailPendingApproval,
	},
	n11StatusInCatalogApproval: {
		group:  application.ListingGroupApproval,
		detail: application.ListingDetailPendingApproval,
	},
	// Katalogda reddedilen: düzeltme bekliyor ama API'den düzeltme yolu
	// YOK. Kova yine `revize_gerekli`, çünkü kullanıcının yapması
	// gereken iş bu; işin nerede yapılacağını sebep metni söylüyor.
	n11StatusCatalogRejected: {
		group:  application.ListingGroupApproval,
		detail: application.ListingDetailReviseRequired,
	},
	n11StatusProhibited: {
		group:  application.ListingGroupPassive,
		detail: application.ListingDetailSaleClosed,
		reason: n11ReasonProhibited,
	},
	n11StatusUnlisted: {
		group:  application.ListingGroupPassive,
		detail: application.ListingDetailSaleClosed,
		reason: n11ReasonUnlisted,
	},
}}

// n11ReasonOutOfStock, tükenen ilanda kullanıcıya yazılan metin.
//
// n11'in sebep alanı YOK (pazaryeri_statu_islemleri.md §3 · "Sebep
// metni hangi alandan okunuyor", `tukendi` satırı).
// YEDEK SEBEP CÜMLELERİ: n11 pasif kovaların hiçbirinde metin
// döndürmüyor — `rejectInfo` yalnız `CatalogRejected` statüsünde
// geliyor (belge: "status: CatalogRejected ise bu parametre
// verilmektedir"). "Satışa Kapananlar" kovasında ekran her satırın
// yanına sebep yazdığı için boşluk burada dolduruluyor.
//
// n11'DE ARŞİV, KİLİT VE KARA LİSTE YOK: üç ayrı ham statü de aynı
// alt duruma (`satisa_kapali`) düşüyor ve kullanıcıya söylenecek şey
// üçünde FARKLI. Tek bir cümle yazılsaydı "pasife aldın" ile
// "yasaklandı" aynı görünürdü.
const (
	n11ReasonSuspended = "İlan n11'de beklemede (Suspended), yani " +
		"satışa kapalı. Satışa açmak statüyü Active'e çevirmekle " +
		"oluyor."
	n11ReasonProhibited = "Ürün n11'de yasaklı. Bu durum API'den " +
		"düzeltilmiyor; n11 panelinden çözülüyor."
	n11ReasonUnlisted = "İlan n11'de limit dışı (Unlisted): mağazanın " +
		"ilan hakkı dolduğu için satışta görünmüyor."
)

const n11ReasonOutOfStock = "n11'de ilanın stoğu tükendi. Ürün hâlâ " +
	"onaylı; stok yazılınca satışa dönüyor."

// Classify, ham statüyü ekranın okuduğu alanlara indirir.
//
// İKİ EKSEN BİRBİRİNİ KAPATMIYOR: n11 onay durumunu `status`, satış
// durumunu `saleStatus` alanında döndürüyor. `Out_Of_Stock` ham statüyü
// DEĞİŞTİRMİYOR — ürün hâlâ `Active`. Bu yüzden `tukendi` alt durumu
// ham statüden değil, ikinci eksenden türüyor.
//
// `saleStatus` AYRI BİR KOLONDA SAKLANMIYOR; ikinci eksenin karşılığı
// stok adedi. n11'de `Out_Of_Stock` zaten "stok sıfır" demek, o yüzden
// stoğun kendisi aynı ayrımı veriyor.
func (a *N11ListingActions) Classify(
	in application.ListingStatusInput) application.ListingStatusView {

	row, known := n11StatusTable.lookup(in.ExternalStatus)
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

	if strings.EqualFold(strings.TrimSpace(in.ExternalStatus),
		n11StatusActive) && zeroStock(in.Stock) {

		view.Group = application.ListingGroupPassive
		view.Detail = application.ListingDetailOutOfStock
		view.Reason = firstNonEmpty(in.Reason, n11ReasonOutOfStock)
		// İZİNLER DEĞİŞMİYOR: izin matrisi `status` ile çalışıyor ve
		// tükenen üründe de `Active`'in izinleri geçerli. Ekrandaki
		// ayrım yalnız kullanıcıya "ne eksik" demek için.
	}
	return view
}

// ── Ortak ─────────────────────────────────────────────────────────────

// n11RequestBody, gövdeli n11 isteği kurar.
//
// KİMLİK BAŞLIKLARDA: n11 Basic kimlik kullanmıyor, appKey ve appSecret
// başlık olarak gidiyor.
func n11RequestBody(ctx context.Context, method, target string,
	body io.Reader, creds map[string]string) (*http.Request, error) {

	req, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		return nil, fmt.Errorf("n11 isteği kurulamadı: %w", err)
	}
	req.Header.Set("appKey", strings.TrimSpace(creds["app_key"]))
	req.Header.Set("appSecret", strings.TrimSpace(creds["app_secret"]))
	req.Header.Set("Accept", "application/json")
	return req, nil
}

// ── 11.2 Mağazadaki bütün ilanlar ─────────────────────────────────────

// n11PullPageSize, ürün sorgusunun sayfa boyu.
//
// BELGEDE AZAMİ 250: "size | Varsayılan 20, maksimum 250"
// (urun_entegrasyonu.md · ProductQuery istek parametreleri). Azami
// değer kullanılıyor: sayfa küçüldükçe istek sayısı artıyor ve n11'in
// resmi hız sınırı YAYINLANMAMIŞ — az istekle çalışmak tek güvenli
// yol.
const n11PullPageSize = 250

// n11CatalogPage, ürün sorgusu cevabının çekme işinin okuduğu hâli.
//
// n11ProductPage'DEN AYRI TİP: öteki tek bir stok kodunu soruyor ve
// stok ile fiyata hiç bakmıyor; bu tip ekranda gösterilecek değerleri
// ve `totalPages` alanını da taşıyor.
type n11CatalogPage struct {
	Content    []n11CatalogItem `json:"content"`
	TotalPages int              `json:"totalPages"`
	// TotalElements, süzgece uyan TOPLAM ilan sayısı (belge:
	// urun_entegrasyonu.md · product-query cevabı). Kova sayıları
	// StatusCounts'ta bu alandan okunuyor.
	TotalElements int `json:"totalElements"`
	Page          int `json:"page"`
	Size          int `json:"size"`
}

// n11CatalogItem, ürün sorgusu cevabındaki tek ilan.
type n11CatalogItem struct {
	N11ProductID int64  `json:"n11ProductId"`
	StockCode    string `json:"stockCode"`
	Barcode      string `json:"barcode"`
	Title        string `json:"title"`

	// Status, ÜRÜNÜN ONAY STATÜSÜ. Cevapta adı `status`.
	//
	// ⚠ İSTEKTEKİ ADI `productStatus`, CEVAPTAKİ ADI `status`
	// (pazaryeri_statu_islemleri.md §3). Cevabı `productStatus` diye
	// okumak boş değer döndürüyor.
	Status string `json:"status"`

	// SaleStatus, SATIŞ DURUMU — onay statüsünden AYRI bir eksen.
	// Ürün aynı anda `Active` ve `Out_Of_Stock` olabiliyor.
	SaleStatus string `json:"saleStatus"`

	Quantity  int64   `json:"quantity"`
	SalePrice float64 `json:"salePrice"`
	ListPrice float64 `json:"listPrice"`

	// ImageURLs, görsel adresleri. Belge alanı "Görsel Linkleri" diye
	// yazıyor (urun_entegrasyonu.md · ProductQuery cevap alanları).
	ImageURLs []string `json:"imageUrls"`

	// RejectInfo ŞEMASI BELGELENMEMİŞ (design.md açık soru 4). Tipe
	// bağlanmıyor; ham gövdede duruyor ve metin olarak okunabiliyorsa
	// kullanıcıya yazılıyor (ADR-0054 §5).
	RejectInfo any `json:"rejectInfo"`
}

// ListAll, mağazadaki bütün ilanları okur.
//
// TEK UÇ, TEK ÇAĞRI DİZİSİ. Belge açıkça yazıyor: "Request
// parametrelerinde zorunluluk yer almamaktadır; parametreler boş
// olacak şekilde listeleme yapabilirsiniz. Hiçbir parametre
// girilmediğinde satıcının tüm ürünleri page 0, size 20 olacak şekilde
// listelenecektir" (urun_entegrasyonu.md · ProductQuery).
//
// SAYFALAMA: `page` ve `size`. Bitiş koşulunu da belge söylüyor:
// "page 0 başlatıp, Response Body'de dönen totalPages alanını dikkate
// alarak content boş dönen sayfayı son sayfa olarak
// belirleyebilirsiniz."
//
// SOAP DEĞİL, REST. n11'in SOAP servisleri yalnız eski sipariş
// listeleme ve fatura linki için duruyor
// (n11/api_hata_mesajlari/bilgilendirmeler.md §2,
// siparis_entegrasyonu.md:24); ürün sorgusu REST ve adresi
// `/ms/product-query`.
func (l *N11Listing) ListAll(ctx context.Context,
	creds map[string]string,
	yield func(application.ChannelListingRecord) error) error {

	ctx = ensureContext(ctx)
	if err := requireCreds("n11 ilan listesi", creds,
		"app_key", "app_secret"); err != nil {
		return err
	}

	for page := 0; page < maxPullPages; page++ {
		if err := ctx.Err(); err != nil {
			return err
		}

		q := url.Values{}
		q.Set("page", strconv.Itoa(page))
		q.Set("size", strconv.Itoa(n11PullPageSize))

		target := l.baseURL + n11ProductQueryPath + "?" + q.Encode()
		req, err := n11Request(ctx, http.MethodGet, target, creds)
		if err != nil {
			return err
		}
		resp, err := l.client.Do(ctx, httpclient.Key{
			Source: domain.MarketplaceN11,
		}, req)
		if err != nil {
			return fmt.Errorf("n11 ilan listesi çağrısı: %w", err)
		}

		decoded, raw, err := n11ReadCatalogPage(resp)
		if err != nil {
			return err
		}
		// BOŞ SAYFA SON SAYFA — belgenin kendi tarifi.
		if len(decoded.Content) == 0 {
			return nil
		}

		hamlar := pullItemRaws(raw, "content")
		for i, c := range decoded.Content {
			kayit := n11Record(c, pullItemRaw(hamlar, i))
			if kayit.ExternalKey == "" {
				continue
			}
			if err := yield(kayit); err != nil {
				return err
			}
		}

		if len(decoded.Content) < n11PullPageSize {
			return nil
		}
		// `totalPages` DA BİTİŞ KOŞULU: belge ikisini birden
		// söylüyor. İkisi çelişirse okuma erken bitiyor, geç değil —
		// eksik liste, sonsuz döngüden iyi.
		if decoded.TotalPages > 0 && page+1 >= decoded.TotalPages {
			return nil
		}
	}
	return errTooManyPages("n11")
}

// n11ReadCatalogPage, cevabı okur ve gövdeyi kapatır.
//
// 404 BOŞ SAYFA SAYILIYOR, hata değil.
func n11ReadCatalogPage(resp *http.Response) (n11CatalogPage, []byte,
	error) {

	raw, err := readPullBody("n11", resp)
	if err != nil {
		return n11CatalogPage{}, nil, err
	}
	if raw == nil {
		return n11CatalogPage{}, nil, nil
	}

	var decoded n11CatalogPage
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return n11CatalogPage{}, raw, pullDecodeError("n11", raw, err)
	}
	return decoded, raw, nil
}

// n11Record, bir kaydı ilan kaydına çevirir.
//
// HAM STATÜ `status` ALANINDAN, `saleStatus` İLE BİRLEŞTİRİLMEDEN.
// Gerekçe belgede: "İKİ EKSEN BİRBİRİNİ KAPATMIYOR: `tukendi` alt
// durumu ham statüyü DEĞİŞTİRMİYOR, ürün hâlâ `Active`" ve izin
// matrisi `status` ile çalışıyor (pazaryeri_statu_islemleri.md §3).
// İkisi birleştirilseydi matris tanımadığı bir anahtarla sorulur ve
// bütün düğmeler kapanırdı.
//
// `saleStatus` HAM GÖVDEDE DURUYOR: alt durumu türeten sınıflandırma
// onu oradan okuyor.
func n11Record(c n11CatalogItem,
	raw []byte) application.ChannelListingRecord {

	external := ""
	if c.N11ProductID != 0 {
		external = strconv.FormatInt(c.N11ProductID, 10)
	}
	barcode := strings.TrimSpace(c.Barcode)
	sku := strings.TrimSpace(c.StockCode)

	return application.ChannelListingRecord{
		// KİMLİK SIRASI: n11 ürün kimliği varsa o, yoksa stok kodu.
		// Barkod araya girmiyor çünkü n11 barkodu `null`
		// döndürebiliyor (belgedeki örnek cevapta öyle).
		ExternalKey: pullKey(external, barcode, sku),
		ExternalID:  external,
		Barcode:     barcode,
		MerchantSKU: sku,
		Title:       strings.TrimSpace(c.Title),
		Status:      strings.TrimSpace(c.Status),
		// SEBEP ŞEMASI BELGELENMEMİŞ: metne çevrilebiliyorsa
		// yazılıyor, çevrilemiyorsa boş kalıyor ve ham gövdeden
		// okunmaya devam ediyor (ADR-0054 §5).
		Reason:    n11RejectText(c.RejectInfo),
		Stock:     stockPtr(c.Quantity),
		ListPrice: moneyFromFloat(c.ListPrice),
		SalePrice: moneyFromFloat(c.SalePrice),
		ImageURL:  firstImage(c.ImageURLs),
		Raw:       raw,
	}
}

// SplitReasons, ham sebep metnini ayrı sebeplere böler.
//
// n11 HATA KODU VERMİYOR (ADR-0054 §4): sebep serbest metin, o
// yüzden `Code` boş kalıyor ve ekran süzgeci sebebi metniyle süzüyor.
// Metin çevrilmiyor, olduğu gibi taşınıyor (ADR-0054 §1).
func (a *N11ListingActions) SplitReasons(
	raw string) []application.ListingReason {

	return splitPlainReasons(raw)
}

// ── 11.3 Pazaryeri kova sayıları ───────────────────────────────────────

// n11CountStatuses, panel kovalarının `productStatus` süzgeçleri —
// `Active` HARİÇ: o `saleStatus` ile Satışta/Tükenen'e ikiye ayrılıyor.
var n11CountStatuses = []string{
	n11StatusSuspended, n11StatusInApproval, n11StatusInCatalogApproval,
	n11StatusCatalogRejected, n11StatusProhibited, n11StatusUnlisted,
}

// StatusCounts, her panel kovasının n11'deki ilan sayısını okur
// (application.ChannelStatusCounts).
//
// n11'in `product-query` ucu `productStatus` ve `saleStatus` süzgeçlerini
// alıyor ve `totalElements` döndürüyor (urun_entegrasyonu.md). n11 tek
// statü kullandığı için Trendyol'daki çakışan-bayrak sorunu yok; ama
// panelin sayısını kullanmak büyük katalogda EKSİK ÇEKİMDEN doğan
// sapmayı da kapatıyor (yerel satır sayımı eksik sayfada düşerdi).
func (l *N11Listing) StatusCounts(ctx context.Context,
	creds map[string]string) (map[string]int, error) {

	ctx = ensureContext(ctx)
	if err := requireCreds("n11 kova sayısı", creds,
		"app_key", "app_secret"); err != nil {
		return nil, err
	}

	out := make(map[string]int, len(n11CountStatuses)+2)

	// SATIŞTA / TÜKENEN: ikisi de `Active`, `saleStatus` ile ayrılıyor.
	satista, err := l.statusTotal(ctx, creds, url.Values{
		"productStatus": {n11StatusActive}, "saleStatus": {"On_Sale"},
	})
	if err != nil {
		return nil, err
	}
	out["Active:On_Sale"] = satista

	tukenen, err := l.statusTotal(ctx, creds, url.Values{
		"productStatus": {n11StatusActive}, "saleStatus": {"Out_Of_Stock"},
	})
	if err != nil {
		return nil, err
	}
	out["Active:Out_Of_Stock"] = tukenen

	for _, s := range n11CountStatuses {
		n, err := l.statusTotal(ctx, creds,
			url.Values{"productStatus": {s}})
		if err != nil {
			return nil, err
		}
		out[s] = n
	}
	return out, nil
}

// statusTotal, verilen süzgeçle product-query'nin totalElements değerini
// verir. size=1: yalnız sayıyı okuyoruz.
func (l *N11Listing) statusTotal(ctx context.Context,
	creds map[string]string, q url.Values) (int, error) {

	q.Set("page", "0")
	q.Set("size", "1")
	target := l.baseURL + n11ProductQueryPath + "?" + q.Encode()
	req, err := n11Request(ctx, http.MethodGet, target, creds)
	if err != nil {
		return 0, err
	}
	resp, err := l.client.Do(ctx, httpclient.Key{
		Source: domain.MarketplaceN11,
	}, req)
	if err != nil {
		return 0, fmt.Errorf("n11 kova sayısı çağrısı: %w", err)
	}
	decoded, _, err := n11ReadCatalogPage(resp)
	if err != nil {
		return 0, err
	}
	return decoded.TotalElements, nil
}

// ── Süzgeç grupları ───────────────────────────────────────────────────

// n11FilterGroups, n11 panelinin SEKİZ kovası.
//
// TEK GRUP, çünkü sekizinin de karşılığı PANELDE görünüyor. Belge
// yedi `productStatus` değerinin Türkçe panel adını tek tek yazıyor —
// "Yasaklı" ve "Limit Dışı" dahil (pazaryeri_statu_islemleri.md §3:
// "Active (Onaylı), Suspended (Beklemede / Satışta Olmayan),
// InApproval (Aksiyon Bekleyen), InCatalogApproval (Katalog Onayı
// Bekleyen), CatalogRejected (Katalogda Reddedilen), Prohibited
// (Yasaklı), Unlisted (Limit Dışı)"). Hepsiburada'daki gibi yalnız
// API'de var olan bir eksen YOK, o yüzden "API STATÜSÜ" grubu da yok.
//
// SEKİZİNCİ KOVA İKİNCİ EKSENDEN: "Tükenen" `saleStatus` alanından
// geliyor ve ham statüyü DEĞİŞTİRMİYOR — ürün hâlâ `Active`
// (pazaryeri_statu_islemleri.md §3: "İKİ EKSEN BİRBİRİNİ
// KAPATMIYOR"). O yüzden kodu ham statü değil, bizim alt durumumuz.
//
// KODLAR KARIŞIK VE BU BİLEREK BÖYLE: "Satışta" ile "Tükenen" iki
// ayrı eksende olduğu için bizim kodumuzla, kalan altısı n11'in
// KENDİ ham statüsüyle süzülüyor. Ekran ayırt etmiyor; kodu yanıttan
// okuyup aynısını geri gönderiyor.
//
// DÜZ LİSTE, ALT KOVA YOK: n11 panelinde kovalar yan yana duruyor,
// iç içe değil. Üç pasif kovayı (`Suspended`, `Prohibited`,
// `Unlisted`) tek bir "Pasifler" başlığı altında toplamak, panelde
// olmayan bir kırılım uydurmak olurdu.
//
// ARŞİV VE FİYAT KOVASI YOK, bilerek: belge açıkça yazıyor —
// "n11'de arşiv, kilit ve kara liste YOK" ve "'Fiyatı girilmesi
// gerekenler' kovası da yok: n11 sıfır fiyatlı ürünü kabul etmiyor,
// ilan zaten açılmıyor".
var n11FilterGroups = []application.ListingFilterGroup{{
	Key: application.ListingFilterKeyStatus,
	Items: []application.ListingFilterItem{
		{
			Code:  application.ListingGroupActive,
			Label: "Satışta",
			Tone:  application.ListingToneActive,
		},
		{
			// TÜKENEN UYARI RENGİ: ürün hâlâ `Active` ve stok
			// yazılınca satışa dönüyor. Kullanıcının yapabileceği
			// bir iş var, engel değil.
			Code:  application.ListingDetailOutOfStock,
			Label: "Tükenen",
			Tone:  application.ListingToneWarning,
		},
		{
			Code:  n11StatusSuspended,
			Label: "Satışta Olmayan",
			Tone:  application.ListingToneNeutral,
		},
		{
			Code:  n11StatusInApproval,
			Label: "Aksiyon Bekleyen",
			Tone:  application.ListingToneNeutral,
		},
		{
			Code:  n11StatusCatalogRejected,
			Label: "Katalogda Reddedilen",
			Tone:  application.ListingToneBlocked,
			// SEBEP SÜZGECİ BURADA: ret sebebi `rejectInfo` ile
			// geliyor. Öteki kovalarda n11 sebep metni vermiyor.
			HasReasons: true,
		},
		{
			Code:  n11StatusInCatalogApproval,
			Label: "Katalog Onayı Bekleyen",
			Tone:  application.ListingToneNeutral,
		},
		{
			// YASAKLI ENGEL RENGİ: API'den düzeltilmiyor, n11
			// panelinden çözülüyor.
			Code:  n11StatusProhibited,
			Label: "Yasaklı",
			Tone:  application.ListingToneBlocked,
		},
		{
			Code:  n11StatusUnlisted,
			Label: "Limit Dışı",
			Tone:  application.ListingToneBlocked,
		},
	},
}}

// FilterGroups, n11'in süzgeç gruplarını verir.
func (a *N11ListingActions) FilterGroups() []application.ListingFilterGroup {
	return n11FilterGroups
}

// n11PanelCountMap, StatusCounts'un anahtarlarını ekranın kova kodlarına
// eşler. Pasif/onay kovalarının kodu zaten n11'in kendi ham statüsü
// (FilterGroups'a bak), o yüzden kimlik eşlemesi; Satışta/Tükenen ikinci
// eksenden (saleStatus) geldiği için ayrı anahtar.
var n11PanelCountMap = map[string]string{
	"Active:On_Sale":           application.ListingGroupActive,
	"Active:Out_Of_Stock":      application.ListingDetailOutOfStock,
	n11StatusSuspended:         n11StatusSuspended,
	n11StatusInApproval:        n11StatusInApproval,
	n11StatusInCatalogApproval: n11StatusInCatalogApproval,
	n11StatusCatalogRejected:   n11StatusCatalogRejected,
	n11StatusProhibited:        n11StatusProhibited,
	n11StatusUnlisted:          n11StatusUnlisted,
}

// PanelCounts, n11'in panel sayılarını ekranın kova kodlarına çevirir
// (application.ChannelPanelCounts).
func (a *N11ListingActions) PanelCounts(
	panel map[string]int) map[string]int {

	if len(panel) == 0 {
		return nil
	}
	out := make(map[string]int, len(n11PanelCountMap))
	for status, code := range n11PanelCountMap {
		if n, varsa := panel[status]; varsa {
			out[code] = n
		}
	}
	return out
}

// FilterCodes, bir ilanın hangi kovaya düştüğünü verir.
//
// İKİ EKSEN BİRLEŞTİRİLİYOR AMA KARIŞTIRILMIYOR:
//
//   - "Tükenen" kovası `saleStatus` ekseninden ve onu `Classify`
//     türetiyor (stok sıfırsa). Ham statü hâlâ `Active`.
//   - Kalan kovalar `status` ekseninden, yani n11'in KENDİ ham
//     statüsü. Panel onları ayrı ayrı gösteriyor; bizim alt
//     durumumuz üçünü birden `satisa_kapali`ya indirdiği için o
//     koddan süzülemezlerdi.
//
// TANINMAYAN STATÜ HİÇ ANAHTAR DÖNDÜRMÜYOR (ADR-0054 §5): o satır
// hiçbir kovada sayılmıyor ama süzgeçsiz listede görünmeye devam
// ediyor.
func (a *N11ListingActions) FilterCodes(
	in application.ListingStatusInput) map[string][]string {

	view := a.Classify(in)
	if view.Group == "" {
		return map[string][]string{}
	}

	// TÜKENEN ÖNCE: ürün hem `Active` hem stoksuz olabiliyor ve panel
	// onu "Tükenen" kovasında gösteriyor, "Satışta"da değil.
	if view.Detail == application.ListingDetailOutOfStock {
		return map[string][]string{
			application.ListingFilterKeyStatus: {
				application.ListingDetailOutOfStock,
			},
		}
	}
	if view.Group == application.ListingGroupActive {
		return map[string][]string{
			application.ListingFilterKeyStatus: {
				application.ListingGroupActive,
			},
		}
	}

	// KALANLAR HAM STATÜYLE: tabloda tanınan bir statüyse kovası var.
	row, known := n11StatusTable.lookup(in.ExternalStatus)
	if !known || row.group == "" {
		return map[string][]string{}
	}
	// KOD TABLODAKİ YAZIMIYLA: gelen yazım kullanılsaydı aynı statü
	// iki ayrı yazımla iki ayrı kovaya düşerdi.
	for _, code := range n11StatusTable.statuses() {
		if strings.EqualFold(code, strings.TrimSpace(in.ExternalStatus)) {
			return map[string][]string{
				application.ListingFilterKeyStatus: {code},
			}
		}
	}
	return map[string][]string{}
}

// ROL:     INBOUND PORT
//          Handler'ların döndürdüğü ortak yanıt tipleri ve domain -> yanıt
//          dönüşümü. Düz Go struct'ı; dış dünyaya (HTTP/JSON) taşınır.
// KALIP:   DTO (Data Transfer Object)

package application

import (
	"time"

	"fullentegre/modules/order/internal/domain"
)

// OrderLineResponse, paketin içindeki tek ürün satırı.
type OrderLineResponse struct {
	ProductName string `json:"product_name"`
	Barcode     string `json:"barcode"`
	SKU         string `json:"sku"`
	Quantity    int    `json:"quantity"`
	// Tutarlar kuruş cinsinden tam sayı; istemci bölerek gösteriyor.
	UnitPrice int64  `json:"unit_price"`
	Total     int64  `json:"total"`
	Currency  string `json:"currency"`
	ImageURL  string `json:"image_url"`
}

// PackageResponse, PANELDE BİR SATIR.
//
// İki durum birden taşınıyor ve biri diğerine çevrilmiyor: lokal durum bizim
// defterimiz, pazaryeri durumu onların (00-domain-vision §9/5).
type PackageResponse struct {
	ID string `json:"id"`

	// --- Sipariş bilgileri sütunu ---
	MarketplaceOrderNo   string `json:"marketplace_order_no"`
	MarketplacePackageID string `json:"marketplace_package_id"`
	OrderedAt            string `json:"ordered_at"` // RFC3339, UTC

	// --- İş modeli ---
	//
	// Pazaryeri adı taşımıyor: "mikro ihracat" Trendyol'da `micro`
	// bayrağından, başka pazaryerinde başka bir alandan geliyor. Arayüz
	// yalnız bu iki alanı görüyor.
	FulfillmentModel string `json:"fulfillment_model"`
	// SpecialFulfillment, siparişin yurt içi akıştan ayrıldığı. Panelde
	// işaret, faturada ayrı kural demek.
	SpecialFulfillment bool   `json:"special_fulfillment"`
	CountryCode        string `json:"country_code"`

	// --- Kargo firması sütunu ---
	CargoCarrier string `json:"cargo_carrier"`
	CargoCode    string `json:"cargo_code"`
	TrackingNo   string `json:"tracking_no"`

	// --- Pazaryeri durumu sütunu ---
	Marketplace   string `json:"marketplace"`
	ChannelStatus string `json:"channel_status"` // pazaryerinin HAM adı
	// ChannelStatusLabel, aynı durumun Türkçe karşılığı. Ham değer de
	// gönderiliyor: ikisi ayrı, biri diğerinin yerini almıyor.
	ChannelStatusLabel string `json:"channel_status_label"`
	LocalStatus        string `json:"local_status"`

	// --- Termin ---
	DispatchDeadline string `json:"dispatch_deadline"` // RFC3339 UTC, boş olabilir
	Overdue          bool   `json:"overdue"`

	// --- İade cevap süresi ---
	//
	// Süresi dolan iade talebini pazaryeri kendiliğinden kabul ediyor
	// (Trendyol: 48 saat). Bu bir bildirim değil, işleyen bir saat.
	//
	// Süre bildirmeyen pazaryerinde boş kalıyor ve ClaimOverdue her
	// zaman false — alan boş diye satırı "süresi geçmiş" işaretlemek
	// yanlış bilgi olurdu.
	ClaimDeadline string `json:"claim_deadline"`
	ClaimOverdue  bool   `json:"claim_overdue"`

	// --- Müşteri ismi sütunu ---
	CustomerName     string `json:"customer_name"`
	CustomerCity     string `json:"customer_city"`
	CustomerDistrict string `json:"customer_district"`
	CustomerAddress  string `json:"customer_address"`

	// --- Ürün adı / fiyatı sütunu ---
	Lines []OrderLineResponse `json:"lines"`
	Total int64               `json:"total"`

	// --- İşlemler sütunu ---
	//
	// Hangi işlemin gösterileceğine SUNUCU karar veriyor: masaüstünde
	// pazaryeri adı geçen bir koşul yazılmıyor.
	CanPrepare bool `json:"can_prepare"`
	CanUnpack  bool `json:"can_unpack"`
	CanLabel   bool `json:"can_label"`

	// CanChangeCarrier, bu pakette kargo firması değiştirilebilir mi.
	// Kararı SUNUCU veriyor; masaüstünde pazaryeri adı geçen koşul yok.
	CanChangeCarrier bool `json:"can_change_carrier"`

	// PrepareNotifies, bu paket için "Paketi Hazırla"nın pazaryerine
	// gerçekten bildirim gönderip göndermeyeceği.
	//
	// Pazaryeri paketi ZATEN hazırlamışsa bildirim gitmiyor — orada
	// değişecek bir şey yok. Masaüstü onay kutusunu buna bakarak çıkarıyor:
	// olmayacak bir değişiklik için kullanıcıya onay sorulmuyor.
	PrepareNotifies bool `json:"prepare_notifies"`

	// UnpackNotifies, "Paketi Boz"un pazaryerine bildirim gönderip
	// göndermeyeceği. Pazaryerinde paket yoksa bozacak bir şey de yok.
	UnpackNotifies bool `json:"unpack_notifies"`
}

// PackageListResponse, liste ve sayaçları birlikte taşır. Panel tek istekte
// hem satırları hem sekme ve kenar çubuğu sayılarını alıyor.
type PackageListResponse struct {
	Packages          []PackageResponse      `json:"packages"`
	StatusCounts      []StatusCountResponse  `json:"status_counts"`
	MarketplaceCounts []MarketplaceCountResp `json:"marketplace_counts"`

	// --- Sayfalama ---
	//
	// Total, süzgece uyan paketlerin TAMAMI; Packages ise yalnız bu
	// sayfadakiler. Sayfa gezinme şeridi ikisini birlikte okuyor
	// ("1-50 / 243"). Dönen satır sayısından kaç sayfa olduğu
	// anlaşılamıyor, bu yüzden ayrı alan.
	Total int `json:"total"`
	// Limit ve Offset, SUNUCUNUN UYGULADIĞI değerler — istemcinin
	// istediği değil. İstemci limit=999999 gönderdiyse buradan tavana
	// çekilmiş hâlini görüyor ve şeridi doğru çiziyor.
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

type StatusCountResponse struct {
	Status string `json:"status"`
	Count  int    `json:"count"`
}

type MarketplaceCountResp struct {
	Marketplace string `json:"marketplace"`
	Count       int    `json:"count"`
}

// PendingShipmentResponse, panelin sağ üst sayacı.
type PendingShipmentResponse struct {
	Count int `json:"count"`
}

// SellerResponse, satıcı sekmesi.
type SellerResponse struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	IsOwner      bool     `json:"is_owner"`
	Marketplaces []string `json:"marketplaces"`
}

type SellerListResponse []SellerResponse

// CapabilityResponse, Panel Bilgi Tablosu'nun bir satırı.
type CapabilityResponse struct {
	Marketplace string `json:"marketplace"`

	PreparePushes        bool `json:"prepare_pushes"`
	UnpackSupported      bool `json:"unpack_supported"`
	UnpackPushes         bool `json:"unpack_pushes"`
	UnpackLosesCargoCode bool `json:"unpack_loses_cargo_code"`
	CargoCodeAtNew       bool `json:"cargo_code_at_new"`
	SplitSupported       bool `json:"split_supported"`

	PrepareWarning string `json:"prepare_warning"`
}

type CapabilityListResponse []CapabilityResponse

// PrepareResultResponse, toplu hazırlamanın paket başına sonucu.
type PrepareResultResponse struct {
	PackageID string `json:"package_id"`
	OK        bool   `json:"ok"`
	Message   string `json:"message"`
}

type PrepareBatchResponse struct {
	Results []PrepareResultResponse `json:"results"`
}

// Empty, gövdesi olmayan yanıtlar için.
type Empty struct{}

// ToPackageResponse, bir paketi dışa dönen yanıta çevirir.
//
// caps, o pazaryerinin yetenek beyanı. Hangi düğmenin görüneceği buradan
// hesaplanıyor; beyan edilmemiş pazaryerinde durum değiştiren işlem
// sunulmuyor.
func ToPackageResponse(o *domain.Order, p *domain.Package, caps Capabilities, now time.Time) PackageResponse {
	lines := make([]OrderLineResponse, 0, len(p.Lines()))
	for _, l := range p.Lines() {
		lines = append(lines, OrderLineResponse{
			ProductName: l.ProductName(),
			Barcode:     l.Barcode(),
			SKU:         l.SKU(),
			Quantity:    l.Quantity(),
			UnitPrice:   l.UnitPrice(),
			Total:       l.Total(),
			Currency:    l.Currency(),
			ImageURL:    l.ImageURL(),
		})
	}

	status := p.LocalStatus()
	hasCapabilities := caps.Marketplace != ""

	// Pazaryerinin ZATEN hazırladığı pakete bildirim gitmiyor. Hepsiburada
	// paketi kendi panelinden paketlenmiş olabiliyor; bizde hâlâ "yeni"
	// görünür ama orada değiştirecek bir şey kalmamıştır.
	alreadyPrepared := ChannelAlreadyPrepared(caps, p.ChannelStatus())
	return PackageResponse{
		ID:                   string(p.ID()),
		MarketplaceOrderNo:   o.MarketplaceOrderNo(),
		MarketplacePackageID: p.MarketplacePackageID(),
		OrderedAt:            formatUTC(o.OrderedAt()),

		FulfillmentModel:   string(o.FulfillmentModel()),
		SpecialFulfillment: o.FulfillmentModel().Special(),
		CountryCode:        o.CountryCode(),

		CargoCarrier: p.CargoCarrier(),
		CargoCode:    p.CargoCode(),
		TrackingNo:   p.TrackingNo(),

		Marketplace:        string(o.Marketplace()),
		ChannelStatus:      p.ChannelStatus(),
		ChannelStatusLabel: channelStatusLabel(caps, p.ChannelStatus()),
		LocalStatus:        string(status),

		DispatchDeadline: formatUTC(p.DispatchDeadline()),
		Overdue:          p.Overdue(now),

		ClaimDeadline: formatUTC(p.ClaimDeadline()),
		ClaimOverdue:  p.ClaimOverdue(now),

		CustomerName:     o.Customer().FullName,
		CustomerCity:     o.Customer().City,
		CustomerDistrict: o.Customer().District,
		CustomerAddress:  o.Customer().Address,

		Lines: lines,
		Total: p.Total(),

		// Hazırlama yalnız yeni pakette ve beyanı olan pazaryerinde.
		CanPrepare: hasCapabilities && status == domain.StatusNew,
		// Bozma, pazaryeri desteklemiyorsa HİÇ gösterilmiyor.
		CanUnpack: hasCapabilities && caps.UnpackSupported && status == domain.StatusReadyToShip,
		// Etiket kuralı istisnasız: yalnız gönderime hazır pakete.
		CanLabel: status == domain.StatusReadyToShip,

		CanChangeCarrier: CarrierChangeAllowed(caps, status),

		PrepareNotifies: caps.PreparePushes && !alreadyPrepared,
		UnpackNotifies:  caps.UnpackPushes && p.MarketplacePackageID() != "",
	}
}

// ChannelAlreadyPrepared, pazaryerinin bu ham durumda paketi zaten
// hazırlamış sayılıp sayılmayacağını söyler.
//
// Hem yanıt (onay kutusu çıkacak mı) hem hazırlık handler'ı (istek
// atılacak mı) bunu kullanıyor; ikisi ayrışırsa kullanıcı onay verdiği
// işlemden başkasını almış olur.
func ChannelAlreadyPrepared(caps Capabilities, raw string) bool {
	if raw == "" {
		return false
	}
	for _, s := range caps.AlreadyPreparedStatuses {
		if s == raw {
			return true
		}
	}
	return false
}

// channelStatusLabel, ham durumun sözlükteki karşılığını verir. Karşılığı
// yoksa ham değer dönüyor: tanımadığımız bir durum panelde kaybolmasın.
func channelStatusLabel(caps Capabilities, raw string) string {
	if raw == "" {
		return ""
	}
	if l, ok := caps.StatusLabels[raw]; ok && l != "" {
		return l
	}
	return raw
}

func formatUTC(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

// ToCapabilityResponse, yetenek beyanını tabloya çevirir.
func ToCapabilityResponse(c Capabilities) CapabilityResponse {
	return CapabilityResponse{
		Marketplace:          string(c.Marketplace),
		PreparePushes:        c.PreparePushes,
		UnpackSupported:      c.UnpackSupported,
		UnpackPushes:         c.UnpackPushes,
		UnpackLosesCargoCode: c.UnpackLosesCargoCode,
		CargoCodeAtNew:       c.CargoCodeAtNew,
		SplitSupported:       c.SplitSupported,
		PrepareWarning:       c.PrepareWarning,
	}
}

// CarrierResponse, kargo firması seçeneği.
type CarrierResponse struct {
	Code string `json:"code"`
	Name string `json:"name"`
	// Current, paketin şu anki taşıyıcısı mı. Arayüz bunu seçilemez
	// çiziyor: aynı firmayı yeniden seçmek soğuma süresini boşa harcar.
	Current bool `json:"current"`
}

// CarrierListResponse, taşıyıcı değiştirme kutusunun içeriği.
type CarrierListResponse struct {
	// CurrentCarrier, paketin panelde görünen taşıyıcısı. Listede
	// eşleşen seçenek olmasa bile kullanıcı neyden neye geçtiğini
	// görebilsin diye ayrıca taşınıyor.
	CurrentCarrier string            `json:"current_carrier"`
	Carriers       []CarrierResponse `json:"carriers"`
}

// CarrierChangeResultResponse, toplu taşıyıcı değiştirmenin paket başına
// sonucu.
type CarrierChangeResultResponse struct {
	PackageID string `json:"package_id"`
	OK        bool   `json:"ok"`
	Message   string `json:"message"`
	// Carrier, başarılıysa paketin yeni taşıyıcısı.
	Carrier string `json:"carrier"`
}

type CarrierChangeBatchResponse struct {
	Results []CarrierChangeResultResponse `json:"results"`
}

// CarrierChangeAllowed, taşıyıcının bu yerel durumda değiştirilip
// değiştirilemeyeceğini söyler.
//
// Hem sorgu, hem komut, hem de yanıttaki can_change_carrier alanı bunu
// kullanıyor; üçü ayrışırsa kullanıcıya gösterilen düğme ile sunucunun
// kabul ettiği işlem birbirini tutmaz.
func CarrierChangeAllowed(caps Capabilities, status domain.LocalStatus) bool {
	if !caps.CarrierChangeSupported || len(caps.CarrierChangeStatuses) == 0 {
		return false
	}
	for _, s := range caps.CarrierChangeStatuses {
		if s == status {
			return true
		}
	}
	return false
}

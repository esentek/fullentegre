// ROL:     DRIVEN ADAPTER
//          Pazarama sipariş çekme ve hazırlık bildirimi. Sipariş 12'ye
//          alınmadan kargo kartı açılamıyor; bu yüzden hazırlık BİLDİRİLİYOR
//          ve lokal durum Pazarama'ya BAĞLI.
// KALIP:   Strategy (GoF, davranışsal)

package marketplace

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"fullentegre/modules/order/internal/application"
	"fullentegre/modules/order/internal/domain"
	"fullentegre/pkg/apperr"
)

// Pazarama, Pazarama sipariş adapter'ı.
type Pazarama struct {
	client  doer
	baseURL string
}

func NewPazarama(c doer) *Pazarama {
	return &Pazarama{client: c, baseURL: "https://isortagimapi.pazarama.com"}
}

func (p *Pazarama) SetBaseURL(u string) { p.baseURL = u }

func (p *Pazarama) Capabilities() application.Capabilities {
	return application.Capabilities{
		Marketplace: domain.Pazarama,

		// Kargo kodu "yeni"de geliyor ama sipariş 12'ye alınmadan kargo
		// kartı açılamıyor; bu yüzden hazırlık bildirilmek zorunda.
		PreparePushes: true,

		// 12'den 3'e dönüş yok.
		UnpackSupported: false,

		// Hazırlık isteği siparişi 12'ye (İşlem Alındı) alıyor.
		PreparedChannelStatus:   pzPreparing,
		AlreadyPreparedStatuses: []string{pzPreparing},
		CargoCodeAtNew:          true,
		SplitSupported:          true,

		// Pazarama tarih aralığını en çok 1 ay kabul ediyor. Daha eskisi
		// dilimlenerek isteniyor; buradaki sınır tek bir isteğin değil
		// bütün pencerenin tabanı.
		MaxHistory: pzMaxHistory,

		// Taşıyıcı değiştirme: paket oluşturulduktan sonra mümkün.
		// Hazırlık (12) kargo kartını açıyor; ondan önce paket yok.
		CarrierChangeSupported: true,
		CarrierChangeStatuses: []domain.LocalStatus{
			domain.StatusNew, domain.StatusReadyToShip,
		},

		// Hazırlık masum değil: 12'ye alınıp kargoya verilmeyen sipariş için
		// Pazarama otomatik iade süreci başlatıyor ve satıcı puanı düşüyor.
		PrepareWarning: "Pazarama, hazırlanıp kargoya verilmeyen siparişler için " +
			"otomatik iade süreci başlatır ve satıcı puanınız düşer. " +
			"Bu paketi bugün kargoya vereceğinizden emin olun.",

		// Ham durumun Türkçe karşılığı; masaüstü bunu gösteriyor.
		StatusLabels: map[string]string{
			"3":  "Yeni",
			"12": "İşlem Alındı",
			"5":  "Kargoda",
			"11": "Teslim Edildi",
			"6":  "İptal",
			"13": "Tedarik Edilemedi",
			"14": "Teslim Edilemedi",
			"16": "Mağazada Hazır",
			"18": "İptal Talebi",
			"19": "Teslimat Noktasında",
			"7":  "İade",
			"8":  "İade",
			"10": "İade",
			"9":  "İadesi Reddedildi",
		},
	}
}

// Pazarama durum kodları sayıdır.
const (
	pzReceived  = "3"  // Siparişiniz Alındı
	pzPreparing = "12" // Siparişiniz Hazırlanıyor
)

// pzStatus, Pazarama'nın sayısal durum kodunu bizimkine çevirir.
func pzStatus(raw string) (domain.LocalStatus, bool) {
	switch strings.TrimSpace(raw) {
	case pzReceived, pzPreparing, "16": // 16 = mağazada hazır
		return domain.StatusNew, true
	case "5", "19": // kargoya verildi, teslimat noktasında
		return domain.StatusInTransit, true
	case "11", "9": // teslim edildi, iade reddedildi (teslim sayılıyor)
		return domain.StatusDelivered, true
	case "6", "13", "14": // iptal, tedarik edilemedi, teslim edilemedi
		return domain.StatusCancelled, true
	case "7", "8", "10": // iade süreci, iade onaylandı, iade edildi
		return domain.StatusReturned, true
	case "18": // iptal süreci başlatıldı — henüz kesin iptal değil
		return domain.StatusNew, true
	}
	return "", false
}

// --- Yanıt şekli ---

type pzResponse struct {
	Data    []pzOrder `json:"data"`
	Success bool      `json:"success"`
}

type pzOrder struct {
	OrderID     string `json:"orderId"`
	OrderNumber string `json:"orderNumber"`
	// OrderDate OFFSETSİZ ve SANİYESİZ geliyor: "2026-02-17 17:23".
	// estimatedShippingDate ise aynı yanıtta offsetli. Tek biçim varsaymak
	// sipariş tarihini sıfırlıyordu.
	OrderDate string   `json:"orderDate"`
	Customer  pzBuyer  `json:"customer"`
	Items     []pzItem `json:"items"`
}

type pzBuyer struct {
	FullName string `json:"fullName"`
	City     string `json:"city"`
	District string `json:"district"`
	Address  string `json:"address"`
}

type pzItem struct {
	OrderItemID           string    `json:"orderItemId"`
	Status                string    `json:"status"`
	ShipmentCode          string    `json:"shipmentCode"`
	EstimatedShippingDate string    `json:"estimatedShippingDate"`
	Quantity              int       `json:"quantity"`
	SalePrice             pzMoney   `json:"salePrice"`
	Cargo                 pzCargo   `json:"cargo"`
	Product               pzProduct `json:"product"`
	// PackageNumber, kalemin bağlı olduğu kargo paketi. Hazırlanıyor (12) ve
	// kargoda (5) iken 0 kalıp gönderi kodunu ayrı döndürüyor.
	PackageNumber int64 `json:"packageNumber"`
}

type pzMoney struct {
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
}

type pzCargo struct {
	CompanyName    string `json:"companyName"`
	TrackingNumber string `json:"trackingNumber"`
}

type pzProduct struct {
	Name      string `json:"name"`
	Code      string `json:"code"`      // barkod
	StockCode string `json:"stockCode"` // SKU
	ImageURL  string `json:"imageUrl"`
}

// Pazarama çekme sınırları.
const (
	// pzSliceSize, tek istekte sorulabilen en uzun aralık. Belge kuralı: tarih
	// aralığı 1 ayı geçemiyor.
	pzSliceSize = 30 * 24 * time.Hour

	// pzPageSize, sayfa başına istenen kayıt.
	pzPageSize = 200

	// pzMaxPages, tek dilimde dönülebilecek en çok sayfa. 200 × 200 =
	// 40.000 kayıt; bir aylık dilim için fazlasıyla yeterli. Tavan sonsuz
	// döngüye karşı: sunucu her sayfada dolu yanıt verirse döngü durmazdı.
	pzMaxPages = 200

	// pzMaxHistory, pencerenin inebileceği en eski nokta. Dilimleme
	// olduğu için tek isteğin 1 aylık sınırından bağımsız.
	pzMaxHistory = 180 * 24 * time.Hour
)

// Fetch, Pazarama'dan verilen aralıktaki siparişleri çeker.
//
// İKİ DÖNGÜ VAR, ikisi de ADR-0023'ün gereği:
//
//	dis dongu  ->  pencereyi 1 aylik dilimlere boluyor (kural 6)
//	ic dongu   ->  her dilimin sayfalarini sonuna kadar geziyor (kural 3)
//
// İç döngü eskiden hiç yoktu: yalnız page=0 isteniyordu ve 200. siparişten
// sonrası sessizce kayboluyordu.
//
// HATA DURUMU: eldeki siparişler ve TAMAMLANAN dilimin sonu imleç olarak
// birlikte dönüyor, hatayla beraber. Çağıran hem yazdıklarını saklıyor hem
// kaldığı yeri biliyor; yoksa her hatada en baştan başlanırdı.
func (p *Pazarama) Fetch(
	ctx context.Context, sellerID string, creds map[string]string,
	w application.SyncWindow,
) (application.FetchResult, error) {
	if _, err := requiredCred(creds, "client_id", "Client ID"); err != nil {
		return application.FetchResult{}, err
	}

	ledger := newUniqueOrders()
	var completed time.Time

	parts := splitWindow(w, pzSliceSize)
	for i, d := range parts {
		raw, err := p.fetchRange(ctx, sellerID, creds, d)

		// Hata olsa bile o dilimden dönen sayfalar işleniyor.
		for _, src := range raw {
			ledger.add(p.convert(sellerID, src))
		}

		if err != nil {
			return application.FetchResult{
				Orders:  ledger.all(),
				Cursor:  application.SyncCursor{LastSynced: completed, State: w.State},
				HasMore: true,
			}, fmt.Errorf("pazarama: %d/%d. dilim: %w", i+1, len(parts), err)
		}
		completed = d.Until
	}

	return application.FetchResult{
		Orders: ledger.all(),
		Cursor: application.SyncCursor{LastSynced: completed, State: w.State},
	}, nil
}

// fetchRange, tek dilimin BÜTÜN sayfalarını getirir.
//
// Durma ölçütü: dönen kayıt sayısı sayfa boyundan küçük. Eşitse bir sayfa
// daha isteniyor — son sayfa tam dolu olabilir.
func (p *Pazarama) fetchRange(
	ctx context.Context, sellerID string, creds map[string]string,
	d application.SyncWindow,
) ([]pzOrder, error) {
	var all []pzOrder

	for page := 0; ; page++ {
		if page >= pzMaxPages {
			// SESSİZ GEÇİLMİYOR: tavana çarpmak "veri kalmış olabilir"
			// demek. Hata dönüyor ki imleç ilerlemesin ve aralık yeniden
			// istensin.
			return all, fmt.Errorf(
				"sayfa tavanı (%d) aşıldı, aralık %s – %s; veri kalmış olabilir",
				pzMaxPages,
				d.Since.In(istanbul).Format("2006-01-02 15:04"),
				d.Until.In(istanbul).Format("2006-01-02 15:04"))
		}

		resp, err := p.page(ctx, sellerID, creds, d, page)
		if err != nil {
			return all, err
		}
		all = append(all, resp.Data...)

		if len(resp.Data) < pzPageSize {
			return all, nil
		}
	}
}

// page, tek sayfayı ister.
func (p *Pazarama) page(
	ctx context.Context, sellerID string, creds map[string]string,
	d application.SyncWindow, page int,
) (pzResponse, error) {
	body := map[string]any{
		"startDate": d.Since.In(istanbul).Format("2006-01-02T15:04"),
		"endDate":   d.Until.In(istanbul).Format("2006-01-02T15:04"),
		"pageSize":  pzPageSize,
		"page":      page,
	}

	req, err := jsonRequest(ctx, http.MethodPost, p.baseURL+"/order/getOrdersForApi", body)
	if err != nil {
		return pzResponse{}, err
	}
	if token, err := requiredCred(creds, "access_token", "Erişim Jetonu"); err == nil {
		req.Header.Set("Authorization", "Bearer "+token)
	} else {
		// Jeton henüz alınmamışsa client_id/secret ile Basic deneniyor.
		req.SetBasicAuth(creds["client_id"], creds["client_secret"])
	}

	var resp pzResponse
	if err := request(ctx, p.client, key(domain.Pazarama, sellerID), req, &resp); err != nil {
		return pzResponse{}, err
	}
	return resp, nil
}

// convert, Pazarama siparişini bizim modelimize çevirir.
//
// PAKET KİMLİĞİ KURALI — burası kritik:
//
//	packageNumber > 0   ->  paket kimligi = packageNumber
//	packageNumber == 0  ->  paket kimligi = kargo takip numarasi
//
// Pazarama hazırlanıyor (12) ve kargoda (5) iken packageNumber'ı 0 bırakıp
// gönderi kodunu ayrı döndürüyor. Kodu paketsiz bırakırsak satır durumu boş
// bir pakete yapışıyor; panel "Sipariş Alındı"da donuyor ve kargoya çıkınca
// Kargoda sekmesine geçmiyor.
//
// Ürün kimliği paket kimliği olarak KULLANILMAZ: yoksa tek sipariş, kalem
// sayısı kadar satıra bölünür ve "satır = paket" kuralı kırılır.
func (p *Pazarama) convert(sellerID string, src pzOrder) *domain.Order {
	at, _ := isoWithZone(src.OrderDate)

	o, err := domain.NewOrder(
		domain.OrderID(newID()), sellerID, domain.ChannelMarketplace,
		domain.Pazarama, src.OrderNumber,
		domain.Customer{
			FullName: src.Customer.FullName,
			City:     src.Customer.City,
			District: src.Customer.District,
			Address:  src.Customer.Address,
		}, at)
	if err != nil {
		return nil
	}

	// Kalemler paket kimliğine göre gruplanıyor.
	type group struct {
		lines    []domain.OrderLine
		status   string
		cargo    pzCargo
		deadline string
	}
	groups := map[string]*group{}

	for _, it := range src.Items {
		pkgKey := ""
		if it.PackageNumber > 0 {
			pkgKey = itoa(it.PackageNumber)
		} else if t := strings.TrimSpace(it.Cargo.TrackingNumber); t != "" {
			pkgKey = t
		} else if s := strings.TrimSpace(it.ShipmentCode); s != "" {
			pkgKey = s
		}
		// pkgKey boş kalabilir: henüz hiçbir kod yok. O zaman siparişin tek
		// paketi sayılıyor — ürün kimliği ASLA kullanılmıyor.

		g, ok := groups[pkgKey]
		if !ok {
			g = &group{status: it.Status, cargo: it.Cargo, deadline: it.EstimatedShippingDate}
			groups[pkgKey] = g
		}

		line, err := domain.NewOrderLine(
			it.OrderItemID, it.Product.Name, it.Product.Code, it.Product.StockCode,
			it.Quantity, toMinorUnits(it.SalePrice.Amount), it.SalePrice.Currency,
			it.Product.ImageURL)
		if err != nil {
			continue
		}
		g.lines = append(g.lines, line)
	}

	for pkgKey, g := range groups {
		status, ok := pzStatus(g.status)
		if !ok {
			status = domain.StatusNew
		}
		if len(g.lines) == 0 {
			continue
		}

		pkg, err := domain.NewPackage(domain.PackageID(newID()), o.ID(), status, g.lines)
		if err != nil {
			continue
		}
		pkg.AssignCargo(pkgKey, g.cargo.TrackingNumber, g.cargo.CompanyName,
			g.cargo.TrackingNumber)
		// BAĞLI DEĞİL: Pazarama'da 12'den 3'e dönüş yok
		// (UnpackSupported false), yani Pazarama bize "paketlemeni geri
		// aldım" diyemiyor. Bağlı sayılsaydı kendi hazırlık isteğimizden
		// sonra gelen durum satırı Yeni'ye geri çekerdi.
		pkg.SyncFromMarketplace(g.status, status, false)
		if d, err := isoWithZone(g.deadline); err == nil && !d.IsZero() {
			pkg.SetDispatchDeadline(d)
		}
		_ = o.AddPackage(pkg)
	}

	if len(o.Packages()) == 0 {
		return nil
	}
	return o
}

// Prepare, siparişi Pazarama'da 12 (Hazırlanıyor) durumuna çeker.
//
// Kargo kartı ancak bundan sonra açılabiliyor. Saat başlatıyor: kargoya
// verilmezse Pazarama otomatik iade süreci başlatır (Capabilities'teki
// PrepareWarning bunu kullanıcıya söylüyor).
func (p *Pazarama) Prepare(
	ctx context.Context, creds map[string]string,
	o *domain.Order, pkg *domain.Package,
) (application.PreparedPackage, error) {
	itemIDs := make([]string, 0, len(pkg.Lines()))
	for _, l := range pkg.Lines() {
		itemIDs = append(itemIDs, l.MarketplaceLineID())
	}

	body := map[string]any{
		"orderItemIds": itemIDs,
		"status":       pzPreparing,
	}
	req, err := jsonRequest(ctx, http.MethodPut, p.baseURL+"/order/updateOrderStatus", body)
	if err != nil {
		return application.PreparedPackage{}, err
	}
	if token := creds["access_token"]; token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	} else {
		req.SetBasicAuth(creds["client_id"], creds["client_secret"])
	}

	if err := request(ctx, p.client, key(domain.Pazarama, o.SellerID()), req, nil); err != nil {
		return application.PreparedPackage{}, err
	}

	// Pazarama yeni kargo bilgisi döndürmüyor; var olan korunuyor.
	return application.PreparedPackage{
		MarketplacePackageID: pkg.MarketplacePackageID(),
		CargoCode:            pkg.CargoCode(),
		Carrier:              pkg.CargoCarrier(),
		TrackingNo:           pkg.TrackingNo(),
	}, nil
}

// Unpack, Pazarama'da DESTEKLENMİYOR. 12'den 3'e dönüş yok.
//
// Arayüz bu düğmeyi zaten göstermiyor (UnpackSupported: false); bu, API'ye
// doğrudan gelen isteğe karşı ikinci savunma hattı.
func (p *Pazarama) Unpack(
	ctx context.Context, creds map[string]string,
	o *domain.Order, pkg *domain.Package,
) error {
	return domain.ErrUnsupportedOperation("paket bozma")
}

var (
	_ application.OrderFetcher    = (*Pazarama)(nil)
	_ application.PackagePreparer = (*Pazarama)(nil)
)

// --- Taşıyıcı değiştirme ---

// pzDeliveryResponse, satıcının teslimat tiplerini döndüren uç.
//
// Belge: "cargoCompanyId değerleri sellerRegister/getSellerDelivery
// servisinden alınır." Pakete özel bir liste değil, satıcının tanımlı
// kargo firmaları.
type pzDeliveryResponse struct {
	Data []pzDelivery `json:"data"`
}

type pzDelivery struct {
	CargoCompanyID   string `json:"cargoCompanyId"`
	CargoCompanyName string `json:"cargoCompanyName"`
	DeliveryID       string `json:"deliveryId"`
}

// AvailableCarriers, satıcının Pazarama'da tanımlı kargo firmalarını verir.
//
// PAKETE ÖZEL DEĞİL: Pazarama "bu pakete hangi firmalar olur" diyen bir
// uç sunmuyor. Seçimin kabul edilip edilmeyeceği ancak değiştirme
// denendiğinde belli oluyor.
func (p *Pazarama) AvailableCarriers(
	ctx context.Context, creds map[string]string,
	o *domain.Order, pkg *domain.Package,
) ([]application.CargoCarrier, error) {
	if _, err := requiredCred(creds, "client_id", "Client ID"); err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		p.baseURL+"/sellerRegister/getSellerDelivery", nil)
	if err != nil {
		return nil, err
	}
	pzAuth(req, creds)

	var resp pzDeliveryResponse
	if err := request(ctx, p.client, key(domain.Pazarama, o.SellerID()), req, &resp); err != nil {
		return nil, err
	}

	current := strings.TrimSpace(pkg.CargoCarrier())
	seen := map[string]bool{}
	out := make([]application.CargoCarrier, 0, len(resp.Data))
	for _, d := range resp.Data {
		code := strings.TrimSpace(d.CargoCompanyID)
		if code == "" || seen[code] {
			continue // aynı firma birden çok teslimat tipinde olabiliyor
		}
		seen[code] = true

		name := strings.TrimSpace(d.CargoCompanyName)
		if name == "" {
			name = code
		}
		out = append(out, application.CargoCarrier{
			Code: code, Name: name,
			Current: current != "" && strings.EqualFold(name, current),
		})
	}
	return out, nil
}

// ChangeCarrier, paketin kargo firmasını değiştirir.
//
// Pazarama paketi KALEM KİMLİKLERİYLE tanıyor, paket numarasıyla değil.
// Paketin bütün kalemleri gönderiliyor; eksik gönderim paketi bölerdi.
func (p *Pazarama) ChangeCarrier(
	ctx context.Context, creds map[string]string,
	o *domain.Order, pkg *domain.Package, carrier application.CargoCarrier,
) error {
	if _, err := requiredCred(creds, "client_id", "Client ID"); err != nil {
		return err
	}
	if strings.TrimSpace(carrier.Code) == "" {
		return apperr.Invalid("cargo.carrier_required", "kargo firması seçilmedi")
	}

	itemIDs := make([]string, 0, len(pkg.Lines()))
	for _, l := range pkg.Lines() {
		if id := strings.TrimSpace(l.MarketplaceLineID()); id != "" {
			itemIDs = append(itemIDs, id)
		}
	}
	if len(itemIDs) == 0 {
		return apperr.Invalid("cargo.lines_required",
			"paketin kalem kimlikleri yok; Pazarama paketi kalemlerle tanıyor")
	}

	body := map[string]any{
		"orderId": o.MarketplaceOrderNo(),
		"apiOrderItemPackages": []map[string]any{{
			"orderItemIds":   itemIDs,
			"cargoCompanyId": carrier.Code,
		}},
	}
	// sellerId örnekte var ama bizde o kimlik saklanmıyor (yalnız
	// client_id/client_secret). Bağlantıda tanımlıysa gönderiliyor;
	// yoksa Pazarama kimliği zaten istemci bilgilerinden çözüyor.
	if sid := strings.TrimSpace(creds["seller_id"]); sid != "" {
		body["sellerId"] = sid
	}
	req, err := jsonRequest(ctx, http.MethodPut, p.baseURL+"/order/update-packages", body)
	if err != nil {
		return err
	}
	pzAuth(req, creds)

	// PAKET NUMARASI DEĞİŞİYOR. Belge: "tekrar istek atıldığında paket
	// numarası güncellenir ve önceki numara silinerek işlem sağlanmış
	// olur." Trendyol ve Hepsiburada'da numara sabit kalıyor; Pazarama
	// tek istisna.
	//
	// Yanıt yeni numarayı veriyor; okunup yazılmazsa bizim kaydımız ölü
	// bir numarayla kalır ve sonraki işlemler eşleşmez.
	//
	// Pazarama soğuma süresi bildirmiyor.
	var resp pzPackageResponse
	if err := requestWithStatusJSON(ctx, p.client, key(domain.Pazarama, o.SellerID()),
		req, nil, &resp); err != nil {
		return carrierChangeError(err, "Pazarama", 0)
	}

	for _, d := range resp.Data.ShipmentPackageDtos {
		if no := strings.TrimSpace(d.PackageNumber); no != "" {
			pkg.AssignCargo(no, "", strings.TrimSpace(d.CargoCompanyName), "")
			break
		}
	}
	return nil
}

// pzPackageResponse, update-packages yanıtı. Yeni paket numarasını taşıyor.
type pzPackageResponse struct {
	Data struct {
		ShipmentPackageDtos []struct {
			PackageNumber    string `json:"packageNumber"`
			CargoCompanyName string `json:"cargoCompanyName"`
		} `json:"shipmentPackageDtos"`
	} `json:"data"`
}

// pzAuth, Pazarama kimliğini ekler. Jeton varsa Bearer, yoksa Basic.
func pzAuth(req *http.Request, creds map[string]string) {
	if token := strings.TrimSpace(creds["access_token"]); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
		return
	}
	req.SetBasicAuth(creds["client_id"], creds["client_secret"])
}

var _ application.CargoCarrierChanger = (*Pazarama)(nil)

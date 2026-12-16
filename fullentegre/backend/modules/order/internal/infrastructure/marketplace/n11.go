// ROL:     DRIVEN ADAPTER
//          N11 sipariş çekme ve hazırlık bildirimi.
//
//          İKİ PROTOKOL BİRDEN KULLANILIYOR:
//
//            SOAP  /ws/orderService  DetailedOrderList
//                  -> satirin KAYNAGI; panelde gorunen paket numarasi
//                     yalniz burada (item.campaignNumber)
//            REST  /rest/delivery/v1/shipmentPackages
//                  -> SOAP'in gormedigi siparisi kacirmamak ve kargo takip
//                     numarasini almak icin
//
//          Aynı sipariş ikisinde de varsa SOAP satırı yazılır: REST, panelde
//          görünmeyen başka bir paket numarası döndürebiliyor.
//
//          SOAP bir HTTP POST'tur; gövdesinin XML olması adapter'ın iç
//          meselesi. Port değişmiyor, pkg/httpclient sarmalaması da.
// KALIP:   Strategy (GoF, davranışsal)

package marketplace

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"fullentegre/modules/order/internal/application"
	"fullentegre/modules/order/internal/domain"
)

// N11, N11 sipariş adapter'ı.
type N11 struct {
	// soapGap, iki SOAP çağrısı arasında beklenecek en az süre.
	//
	// DetailedOrderList üst üste çağrılırsa N11 "belli süre aralıklarıyla
	// güncellenebilir" hatası veriyor. Zamanlayıcı 10 saniyede bir tur
	// atıyor ama N11 daha seyrek sorulmak istiyor; adapter kendi aralığını
	// koruyor.
	soapGap  time.Duration
	soapMu   sync.Mutex
	soapLast time.Time

	client  doer
	baseURL string
}

func NewN11(c doer) *N11 {
	// 20 saniye: önceki uygulamanın sahada bulduğu güvenli aralık.
	return &N11{client: c, baseURL: "https://api.n11.com", soapGap: 20 * time.Second}
}

func (n *N11) SetBaseURL(u string) { n.baseURL = u }

func (n *N11) Capabilities() application.Capabilities {
	return application.Capabilities{
		Marketplace: domain.N11,

		// Kargo kodu "yeni"de geliyor ama sipariş onaylanmadan çıkış
		// yapılamıyor; hazırlık bildirilmek zorunda.
		PreparePushes: true,

		// N11'de bozma ucu yok; belgesinde böyle bir servis bulunmuyor.
		UnpackSupported: false,

		// Hazırlık isteği siparişi "Approved" yapıyor; N11 bunu sonraki
		// turlarda "Picking" diye de bildirebiliyor. İkisi de "zaten
		// hazırlandı" demek.
		PreparedChannelStatus:   "Approved",
		AlreadyPreparedStatuses: []string{"Approved", "Picking", "Accepted"},
		CargoCodeAtNew:          true,
		SplitSupported:          true,

		// N11 SOAP tarih aralığını 14 günden uzun kabul etmiyor; sınır
		// aşılırsa bütün turu reddediyor. Pencere bu yüzden burada
		// kesiliyor, adapter içinde değil.
		MaxHistory: n11MaxHistory,

		// TAŞIYICI DEĞİŞTİRME YOK. N11'de kargo firması ayrı bir işlem
		// değil; toplama talebi (collectionRequest) gövdesinin bir alanı
		// ve yalnız üç lojistik firma kısa kodu kabul ediliyor (HLZ,
		// CEVA, BL). Üstelik paketteki BÜTÜN kalemler aynı istekte
		// gönderilmek zorunda. Bu, "taşıyıcıyı değiştir" ile aynı iş
		// değil; düğme hiç çizilmiyor.
		CarrierChangeSupported: false,

		// Ham durumun Türkçe karşılığı; masaüstü bunu gösteriyor.
		StatusLabels: map[string]string{
			"Created":       "Yeni",
			"Approved":      "İşlem Alındı",
			"Accepted":      "İşlem Alındı",
			"Picking":       "İşlem Alındı",
			"Shipped":       "Kargoda",
			"Delivered":     "Teslim Edildi",
			"Canceled":      "İptal",
			"Cancelled":     "İptal",
			"UnSupplied":    "Tedarik Edilemedi",
			"Unpacked":      "Paketi Bozuldu",
			"Claimed":       "İade Talebi",
			"LATE_SHIPMENT": "Yeni (termin geçti)",
			"Returned":      "İade",
		},
	}
}

// n11SearchStatuses, SOAP DetailedOrderList'e tek tek sorulacak durumlar.
//
// NİÇİN TEK TEK: SOAP araması statüsüz yapılınca N11 yalnız yeni siparişi
// döndürüyor; kargodaki sipariş listede yok sayılıyor ve kaybolmuş sanılıp
// iptal ediliyor. Her statü ayrı ayrı sorulmak zorunda.
//
// NİÇİN TURLA: DetailedOrderList üst üste çağrılırsa N11 "belli süre" hatası
// veriyor. Her turda TEK statü isteniyor; imleç hangi statüde kalındığını
// hatırlıyor ve sıradaki tura devrediyor.
var n11SearchStatuses = []string{
	// AÇIK DURUMLAR ÖNDE: statü turu sırayla ilerliyor ve her adım ~20
	// saniye sürüyor. Panelde en çok izlenenler en erken sorulsun.
	//
	// LATE_SHIPMENT ATLANAMAZ: termini geçmiş YENİ sipariş bu statüye
	// düşüyor ve "New" sorgusundan artık gelmiyor. Listede olmadığı için
	// o siparişler panelde hiç görünmüyordu — tam da en acil olanlar.
	"New", "LATE_SHIPMENT", "Approved", "Shipped",

	// Kapalı uçlar: akıbeti öğrenmek için yine soruluyor ama sırada
	// sonra geliyorlar.
	"Delivered", "Completed", "Rejected", "Claimed",
}

// n11MaxHistory, pencerenin inebileceği en eski nokta.
//
// N11 SOAP tarih aralığını 14 günden uzun kabul etmiyor ve sınır aşılırsa
// BÜTÜN turu reddediyor — kısmi sonuç bile dönmüyor. Bu yüzden sınır
// adapter içinde kırpılmıyor, Capabilities ile beyan ediliyor; pencereyi
// kuran handler bunu görüp daha eskisini hiç istemiyor.
const n11MaxHistory = 14 * 24 * time.Hour

// n11Status, N11'in durum adını bizimkine çevirir.
func n11Status(raw string) (domain.LocalStatus, bool) {
	switch strings.TrimSpace(raw) {
	case "New", "Created", "Approved", "Picking", "Accepted", "LATE_SHIPMENT":
		// LATE_SHIPMENT, termini geçmiş YENİ sipariş. Hâlâ gönderilmeyi
		// bekliyor, yani bizde Yeni; gecikme ayrı bir aşama değil.
		return domain.StatusNew, true
	case "Shipped":
		return domain.StatusInTransit, true
	case "Delivered", "Completed":
		return domain.StatusDelivered, true
	case "Cancelled", "Canceled", "Rejected", "UnSupplied":
		return domain.StatusCancelled, true
	case "Claimed", "Returned":
		return domain.StatusReturned, true
	case "Unpacked":
		// N11'de Unpacked = BÖLÜNDÜKTEN SONRA KALAN ESKİ KABUK. Canlı paket
		// varken satır değil — yani ÖLÜ.
		//
		// Hepsiburada'da aynı ad CANLI anlamına geliyor. Üç pazaryerinde aynı
		// kelime, iki zıt anlam; açık/kapalı kararı bu yüzden adapter'a ait.
		return domain.StatusCancelled, true
	}
	return "", false
}

// --- SOAP ---

type n11SOAPEnvelope struct {
	XMLName xml.Name        `xml:"Envelope"`
	Body    n11SOAPRespBody `xml:"Body"`
}

type n11SOAPRespBody struct {
	Response n11DetailedOrderListResponse `xml:"DetailedOrderListResponse"`
}

type n11DetailedOrderListResponse struct {
	Result     n11SOAPResult  `xml:"result"`
	OrderList  []n11SOAPOrder `xml:"orderList>order"`
	PagingData n11Paging      `xml:"pagingData"`
}

type n11SOAPResult struct {
	Status       string `xml:"status"`
	ErrorMessage string `xml:"errorMessage"`
}

type n11Paging struct {
	PageCount   int `xml:"pageCount"`
	CurrentPage int `xml:"currentPage"`
}

type n11SOAPOrder struct {
	OrderNumber string        `xml:"orderNumber"`
	CreateDate  string        `xml:"createDate"`
	Status      string        `xml:"status"`
	Buyer       n11SOAPBuyer  `xml:"buyer"`
	ShipAddress n11SOAPAddr   `xml:"shippingAddress"`
	ItemList    []n11SOAPItem `xml:"itemList>item"`
}

type n11SOAPBuyer struct {
	FullName string `xml:"fullName"`
}

type n11SOAPAddr struct {
	City     string `xml:"city"`
	District string `xml:"district"`
	Address  string `xml:"address"`
}

type n11SOAPItem struct {
	ID       int64   `xml:"id"`
	Status   string  `xml:"status"`
	Quantity int     `xml:"quantity"`
	Price    float64 `xml:"price"`
	// CampaignNumber, PANELDE GÖRÜNEN PAKET NUMARASI. REST'in döndürdüğü
	// paket numarası panelde görünmüyor; satırın kaynağı bu yüzden SOAP.
	CampaignNumber string         `xml:"campaignNumber"`
	ShipmentCode   string         `xml:"shipmentCode"`
	Product        n11SOAPProduct `xml:"product"`
}

type n11SOAPProduct struct {
	Name       string `xml:"name"`
	SellerCode string `xml:"sellerCode"`
	Barcode    string `xml:"barcode"`
}

// soapBody, DetailedOrderList isteğinin XML gövdesini kurar.
func n11SOAPBody(appKey, appSecret, status string, page int, start, end time.Time) string {
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:sch="http://www.n11.com/ws/schemas">
  <soapenv:Header/>
  <soapenv:Body>
    <sch:DetailedOrderListRequest>
      <auth><appKey>%s</appKey><appSecret>%s</appSecret></auth>
      <searchData>
        <status>%s</status>
        <period><startDate>%s</startDate><endDate>%s</endDate></period>
      </searchData>
      <pagingData><currentPage>%d</currentPage><pageSize>100</pageSize></pagingData>
    </sch:DetailedOrderListRequest>
  </soapenv:Body>
</soapenv:Envelope>`,
		xmlEscape(appKey), xmlEscape(appSecret), xmlEscape(status),
		start.In(istanbul).Format("02/01/2006"),
		end.In(istanbul).Format("02/01/2006"),
		page)
}

func xmlEscape(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

// Fetch, bir turda TEK STATÜ çeker ve imleci sıradaki statüye ilerletir.
//
// HasMore true dönüyorsa statü turu bitmemiştir; çağıran hemen devam
// edebilir ya da bir sonraki tura bırakabilir. N11'in SOAP hız sınırı
// yüzünden statüler yaklaşık 20 saniyede bir dönüyor.
func (n *N11) Fetch(
	ctx context.Context, sellerID string, creds map[string]string,
	w application.SyncWindow,
) (application.FetchResult, error) {
	appKey, err := requiredCred(creds, "app_key", "App Key")
	if err != nil {
		return application.FetchResult{}, err
	}
	appSecret, err := requiredCred(creds, "app_secret", "App Secret")
	if err != nil {
		return application.FetchResult{}, err
	}

	status, next := n11NextStatus(w.State)

	// Aralık handler'dan geliyor; sabit 14 gün tabanı kalktı. N11'in kendi
	// sınırı Capabilities.MaxHistory'de beyan edildiği için pencere bu
	// sınırdan büyük gelmiyor ve dilimlemeye gerek kalmıyor.
	start, now := w.Since, w.Until

	seen := map[string]*domain.Order{}
	// SOAP kendi aralığını koruyor: sınır aşılırsa N11 bütün turu reddediyor.
	// Çok erken gelen tur sessizce atlanıyor ve imleç ilerlemiyor; bir
	// sonraki tur aynı statüden devam ediyor.
	if !n.soapReady() {
		// State olduğu gibi geri veriliyor, LastSynced sıfır: "zamanda
		// ilerlemedim" (FetchResult sözleşmesi).
		return application.FetchResult{
			Cursor:  application.SyncCursor{State: w.State},
			HasMore: true,
		}, nil
	}
	if err := n.fetchSOAP(ctx, sellerID, appKey, appSecret, status, start, now, seen); err != nil {
		return application.FetchResult{}, err
	}

	// REST, SOAP'ın görmediği siparişi kaçırmamak ve kargo takip numarasını
	// yazmak için. Aynı sipariş ikisinde de varsa SOAP satırı korunuyor.
	if err := n.fetchREST(ctx, sellerID, creds, status, seen); err != nil {
		return application.FetchResult{}, err
	}

	out := make([]*domain.Order, 0, len(seen))
	for _, o := range seen {
		out = append(out, o)
	}

	c := application.SyncCursor{State: next}
	if next == n11SearchStatuses[0] {
		// Tur başa döndü: bütün statüler soruldu, zaman imleci ilerliyor.
		// Pencerenin sonu yazılıyor, "şimdi" değil — tamamlanan aralık bu.
		c.LastSynced = now
	}
	// Tur bitmediyse LastSynced SIFIR kalıyor: handler var olanı koruyor.
	// Yarım turda zaman imlecini ilerletmek sorulmamış statüleri atlardı.

	return application.FetchResult{
		Orders:  out,
		Cursor:  c,
		HasMore: next != n11SearchStatuses[0],
	}, nil
}

// n11NextStatus, imleçteki statüden sıradakini verir. Boşsa baştan başlar.
func n11NextStatus(state string) (current, next string) {
	idx := 0
	for i, s := range n11SearchStatuses {
		if s == state {
			idx = i
			break
		}
	}
	current = n11SearchStatuses[idx]
	next = n11SearchStatuses[(idx+1)%len(n11SearchStatuses)]
	return current, next
}

func (n *N11) fetchSOAP(
	ctx context.Context, sellerID, appKey, appSecret, status string,
	start, end time.Time, out map[string]*domain.Order,
) error {
	const maxPages = 200

	for page := 0; ; page++ {
		if page >= maxPages {
			return fmt.Errorf("n11: SOAP sayfa tavanına çarpıldı (%d)", maxPages)
		}

		body := n11SOAPBody(appKey, appSecret, status, page, start, end)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost,
			n.baseURL+"/ws/orderService", strings.NewReader(body))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "text/xml; charset=utf-8")
		req.Header.Set("SOAPAction", "DetailedOrderList")

		resp, err := n.client.Do(ctx, key(domain.N11, sellerID), req)
		if resp != nil {
			defer func() { _, _ = io.Copy(io.Discard, resp.Body); _ = resp.Body.Close() }()
		}
		if err != nil {
			return err
		}
		if resp.StatusCode >= 400 {
			return fmt.Errorf("n11 SOAP %d döndü", resp.StatusCode)
		}

		var env n11SOAPEnvelope
		if err := xml.NewDecoder(resp.Body).Decode(&env); err != nil {
			return fmt.Errorf("n11 SOAP yanıtı çözümlenemedi: %w", err)
		}
		if env.Body.Response.Result.Status == "failure" {
			return fmt.Errorf("n11 SOAP hatası: %s", env.Body.Response.Result.ErrorMessage)
		}

		for _, o := range env.Body.Response.OrderList {
			n.mergeSOAP(out, sellerID, o)
		}

		paging := env.Body.Response.PagingData
		if paging.CurrentPage+1 >= paging.PageCount || len(env.Body.Response.OrderList) == 0 {
			return nil
		}
	}
}

// mergeSOAP, SOAP siparişini modele çevirir.
//
// Kalemler campaignNumber'a göre gruplanıyor: panelde görünen paket numarası
// budur ve "satır = paket" kuralı buna dayanıyor.
func (n *N11) mergeSOAP(out map[string]*domain.Order, sellerID string, src n11SOAPOrder) {
	// N11 SOAP tarihi gün/ay/yıl biçiminde gönderiyor ("22/08/2016 14:40");
	// REST ucu epoch milisaniye. İkisini de isoNoZone çözüyor. Çözülemezse
	// sıfır zaman kalıyor ve panelde tarih "—" görünüyor — uydurma bir
	// tarih yazmaktan iyidir.
	at, _ := isoNoZone(src.CreateDate)

	o, err := domain.NewOrder(
		domain.OrderID(newID()), sellerID, domain.ChannelMarketplace,
		domain.N11, src.OrderNumber,
		domain.Customer{
			FullName: src.Buyer.FullName,
			City:     src.ShipAddress.City,
			District: src.ShipAddress.District,
			Address:  src.ShipAddress.Address,
		}, at)
	if err != nil {
		return
	}

	type group struct {
		lines    []domain.OrderLine
		status   string
		shipment string
	}
	groups := map[string]*group{}

	for _, it := range src.ItemList {
		pkgKey := strings.TrimSpace(it.CampaignNumber)
		if pkgKey == "" {
			pkgKey = strings.TrimSpace(it.ShipmentCode)
		}

		g, ok := groups[pkgKey]
		if !ok {
			g = &group{status: it.Status, shipment: it.ShipmentCode}
			groups[pkgKey] = g
		}
		line, err := domain.NewOrderLine(
			itoa(it.ID), it.Product.Name, it.Product.Barcode,
			it.Product.SellerCode, it.Quantity, toMinorUnits(it.Price), "TRY", "")
		if err != nil {
			continue
		}
		g.lines = append(g.lines, line)
	}

	for pkgKey, g := range groups {
		raw := g.status
		if raw == "" {
			raw = src.Status
		}
		status, ok := n11Status(raw)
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
		pkg.AssignCargo(pkgKey, g.shipment, "", "")
		// BAĞLI DEĞİL: N11'de paket bozma ucu yok (UnpackSupported false),
		// yani N11 bize "paketlemeni geri aldım" diyemiyor. Bağlı sayılsaydı
		// kendi hazırlık isteğimizden saniyeler sonra gelen "Picking" yanıtı
		// satırı Yeni'ye geri çekerdi.
		pkg.SyncFromMarketplace(raw, status, false)
		_ = o.AddPackage(pkg)
	}

	if len(o.Packages()) > 0 {
		out[src.OrderNumber] = o
	}
}

// --- REST ---

type n11RESTResponse struct {
	Content []n11RESTPackage `json:"content"`
}

type n11RESTPackage struct {
	// N11 paket kimliğini METİN olarak döndürüyor; int64 sanmak
	// çözümlemeyi düşürüyor (canlıda görüldü).
	ID                string `json:"id"`
	OrderNumber       string `json:"orderNumber"`
	Status            string `json:"status"`
	CargoSenderNumber string `json:"cargoSenderNumber"`
	CargoCompany      string `json:"cargoCompany"`
}

// fetchREST, kargo takip numarasını yazar ve SOAP'ın görmediği siparişleri
// yakalar. SOAP'ta zaten olan sipariş ÜZERİNE YAZILMIYOR.
func (n *N11) fetchREST(
	ctx context.Context, sellerID string, creds map[string]string,
	status string, out map[string]*domain.Order,
) error {
	u := fmt.Sprintf("%s/rest/delivery/v1/shipmentPackages?status=%s&page=0&size=100",
		n.baseURL, status)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	n11RESTAuth(req, creds)

	var resp n11RESTResponse
	if err := request(ctx, n.client, key(domain.N11, sellerID), req, &resp); err != nil {
		return err
	}

	for _, p := range resp.Content {
		o, exists := out[p.OrderNumber]
		if !exists {
			continue // SOAP görmediyse REST tek başına satır kurmuyor
		}
		// Kargo takip numarasını paketlere yaz.
		for _, pkg := range o.Packages() {
			if pkg.TrackingNo() == "" && p.CargoSenderNumber != "" {
				pkg.AssignCargo("", "", p.CargoCompany, p.CargoSenderNumber)
			}
		}
	}
	return nil
}

// n11RESTAuth, kimliği İKİ AYRI BAŞLIKTA taşır; Basic kimlik kullanılmıyor.
func n11RESTAuth(req *http.Request, creds map[string]string) {
	req.Header.Set("appKey", creds["app_key"])
	req.Header.Set("appSecret", creds["app_secret"])
	req.Header.Set("Accept", "application/json")
}

// Prepare, siparişi N11'de onaylanmış duruma çeker. Kargo kodu zaten var ama
// onay olmadan çıkış yapılamıyor.
func (n *N11) Prepare(
	ctx context.Context, creds map[string]string,
	o *domain.Order, pkg *domain.Package,
) (application.PreparedPackage, error) {
	body := map[string]any{
		"orderNumber": o.MarketplaceOrderNo(),
		"status":      "Approved",
	}
	req, err := jsonRequest(ctx, http.MethodPut, n.baseURL+"/rest/order/v1/update", body)
	if err != nil {
		return application.PreparedPackage{}, err
	}
	n11RESTAuth(req, creds)

	if err := request(ctx, n.client, key(domain.N11, o.SellerID()), req, nil); err != nil {
		return application.PreparedPackage{}, err
	}
	return application.PreparedPackage{
		MarketplacePackageID: pkg.MarketplacePackageID(),
		CargoCode:            pkg.CargoCode(),
		Carrier:              pkg.CargoCarrier(),
		TrackingNo:           pkg.TrackingNo(),
	}, nil
}

// Unpack, N11'de DESTEKLENMİYOR. Belgesinde bozma ucu bulunmuyor.
func (n *N11) Unpack(
	ctx context.Context, creds map[string]string,
	o *domain.Order, pkg *domain.Package,
) error {
	return domain.ErrUnsupportedOperation("paket bozma")
}

var (
	_ application.OrderFetcher    = (*N11)(nil)
	_ application.PackagePreparer = (*N11)(nil)
)

// soapReady, SOAP'a yeniden gidilip gidilemeyeceğini söyler ve gidilebiliyorsa
// saati ilerletir.
//
// Goroutine güvenli: aynı satıcı için iki tur çakışırsa biri bekler.
func (n *N11) soapReady() bool {
	n.soapMu.Lock()
	defer n.soapMu.Unlock()

	if time.Since(n.soapLast) < n.soapGap {
		return false
	}
	n.soapLast = time.Now()
	return true
}

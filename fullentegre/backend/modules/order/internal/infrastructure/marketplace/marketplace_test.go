// ROL:     DRIVEN ADAPTER
//          Pazaryeri adapter'larının birim testleri (ADR-0029, 1. seviye).
//          Gerçek pazaryerine istek atılmıyor; httptest ile sahte sunucu.
//
//          Testler isteğin BİÇİMİNİ de ölçüyor (başlıklar, yol, sayfalama)
//          çünkü pazaryerinin sessizce kaybettiği sipariş çoğu zaman eksik
//          bir parametreden geliyor ve bunu ancak canlıda görmek pahalı.
// KALIP:   -

package marketplace

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fullentegre/modules/order/internal/application"
	"fullentegre/modules/order/internal/domain"
	"fullentegre/pkg/httpclient"
)

// directClient, pkg/httpclient'ı atlayıp isteği doğrudan atan sahte istemci.
// Dayanıklılık katmanı ayrıca sınanıyor; burada adapter'ın kendisi ölçülüyor.
type directClient struct{ c *http.Client }

func (d directClient) Do(ctx context.Context, _ httpclient.Key, req *http.Request) (*http.Response, error) {
	return d.c.Do(req)
}

func newServer(t *testing.T, h http.HandlerFunc) (*httptest.Server, directClient) {
	t.Helper()
	s := httptest.NewServer(h)
	t.Cleanup(s.Close)
	return s, directClient{c: s.Client()}
}

// --- Durum eşlemesi ---

// Aynı ad iki pazaryerinde ZIT anlama geliyor. Ortak bir canonical set bu
// kararı süremez; bu yüzden eşleme adapter'a ait.
func TestUnpackedHasOppositeMeaningPerMarketplace(t *testing.T) {
	ty, ok := tyStatus("UnPacked")
	if !ok || ty != domain.StatusCancelled {
		t.Errorf("Trendyol UnPacked ölü paket olmalı (iptal), %v geldi", ty)
	}

	n, ok := n11Status("Unpacked")
	if !ok || n != domain.StatusCancelled {
		t.Errorf("N11 Unpacked bölünmüş eski kabuk olmalı (iptal), %v geldi", n)
	}

	hb, ok := hbStatus("Unpacked")
	if !ok || hb != domain.StatusNew {
		t.Errorf("Hepsiburada Unpacked CANLI olmalı (yeni), %v geldi", hb)
	}
	if !hb.Open() {
		t.Error("Hepsiburada'da bozulan paket açık kalmalı; kapalı sayılırsa " +
			"senkron onu sormayı bırakır ve panelde donar")
	}
}

func TestMapsMarketplaceStatuses(t *testing.T) {
	cases := []struct {
		name   string
		mapper statusMapper
		raw    string
		want   domain.LocalStatus
	}{
		{"trendyol yeni", tyStatus, "Created", domain.StatusNew},
		{"trendyol işleme alındı", tyStatus, "Picking", domain.StatusNew},
		{"trendyol faturalandı", tyStatus, "Invoiced", domain.StatusNew},
		{"trendyol kargoda", tyStatus, "Shipped", domain.StatusInTransit},
		{"trendyol teslimat noktası", tyStatus, "AtCollectionPoint", domain.StatusInTransit},
		{"trendyol teslim", tyStatus, "Delivered", domain.StatusDelivered},

		{"hepsiburada paketlenecek", hbStatus, "Open", domain.StatusNew},
		{"hepsiburada gönderime hazır", hbStatus, "Packaged", domain.StatusNew},
		{"hepsiburada kargoda", hbStatus, "InTransit", domain.StatusInTransit},
		{"hepsiburada iptal", hbStatus, "CancelledByCustomer", domain.StatusCancelled},

		{"n11 yeni", n11Status, "New", domain.StatusNew},
		{"n11 onaylandı", n11Status, "Approved", domain.StatusNew},
		{"n11 kargoda", n11Status, "Shipped", domain.StatusInTransit},

		{"pazarama alındı", pzStatus, "3", domain.StatusNew},
		{"pazarama hazırlanıyor", pzStatus, "12", domain.StatusNew},
		{"pazarama kargoda", pzStatus, "5", domain.StatusInTransit},
		{"pazarama teslimat noktası", pzStatus, "19", domain.StatusInTransit},
		{"pazarama teslim", pzStatus, "11", domain.StatusDelivered},
		{"pazarama iade", pzStatus, "8", domain.StatusReturned},
	}
	for _, d := range cases {
		t.Run(d.name, func(t *testing.T) {
			got, ok := d.mapper(d.raw)
			if !ok {
				t.Fatalf("%q eşlenemedi", d.raw)
			}
			if got != d.want {
				t.Errorf("%s beklendi, %s geldi", d.want, got)
			}
		})
	}
}

// Pazaryerinin "gönderime hazır" demesi bizi oraya taşımamalı: gönderime
// hazır BİZİM kaydımız.
func TestStaysNewEvenWhenMarketplaceSaysReady(t *testing.T) {
	if s, _ := tyStatus("ReadyToShip"); s != domain.StatusNew {
		t.Error("Trendyol ReadyToShip bizde Yeni kalmalı")
	}
	if s, _ := hbStatus("Packaged"); s != domain.StatusNew {
		t.Error("Hepsiburada Packaged bizde Yeni kalmalı")
	}
	if s, _ := pzStatus("12"); s != domain.StatusNew {
		t.Error("Pazarama 12 bizde Yeni kalmalı")
	}
}

// --- Yetenek beyanları ---

// Beyan iki şeyi birden sürüyor: arayüzdeki düğmeyi ve senkronun bağlılığını.
func TestDeclaresCapabilities(t *testing.T) {
	ty := NewTrendyol(nil).Capabilities()
	if ty.PreparePushes {
		t.Error("Trendyol'da hazırlık bildirilmemeli; kargo kodu zaten var")
	}
	if !ty.UnpackSupported {
		t.Error("Trendyol'da bozma desteklenmeli")
	}
	if !ty.CargoCodeAtNew {
		t.Error("Trendyol kargo kodunu yenide veriyor")
	}

	hb := NewHepsiburada(nil).Capabilities()
	if !hb.PreparePushes {
		t.Error("Hepsiburada'da hazırlık bildirilmeli; kargo kodu ancak sonra oluşuyor")
	}
	if !hb.UnpackLosesCargoCode {
		t.Error("Hepsiburada'da bozma kargo kodunu geçersizleştiriyor")
	}
	if hb.CargoCodeAtNew {
		t.Error("Hepsiburada kargo kodunu yenide vermiyor")
	}

	n := NewN11(nil).Capabilities()
	if !n.PreparePushes {
		t.Error("N11'de onay olmadan çıkış yapılamıyor; hazırlık bildirilmeli")
	}
	if n.UnpackSupported {
		t.Error("N11'de bozma ucu yok; düğme hiç gösterilmemeli")
	}

	pz := NewPazarama(nil).Capabilities()
	if !pz.PreparePushes {
		t.Error("Pazarama'da 12'ye alınmadan kargo kartı açılamıyor")
	}
	if pz.UnpackSupported {
		t.Error("Pazarama'da 12'den 3'e dönüş yok")
	}
	if pz.PrepareWarning == "" {
		t.Error("Pazarama'da hazırlık otomatik iade başlatabiliyor; uyarı metni zorunlu")
	}
}

// --- Trendyol ---

// Teslimat noktası siparişleri statü filtresinden kaçıyor. İkinci, STATÜSÜZ
// pencere olmadan o siparişler hiç görünmez.
func TestTrendyolAsksSecondWindowForCollectionPoint(t *testing.T) {
	var queries []string

	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		queries = append(queries, r.URL.RawQuery)
		_, _ = w.Write([]byte(`{"hasMore":false,"size":2,"content":[
			{"orderNumber":"PUDO-1","shipmentPackageId":77,
			 "status":"Created","orderDate":1767225600000,
			 "deliveryAddressType":"CollectionPoint",
			 "shipmentAddress":{"city":"İstanbul","fullName":"Ali"},
			 "lines":[{"id":1,"productName":"Ürün","quantity":1,"price":100}]},
			{"orderNumber":"PUDO-2","shipmentPackageId":78,
			 "status":"AtCollectionPoint","orderDate":1767225600000,
			 "deliveryAddressType":"CollectionPoint",
			 "shipmentAddress":{"city":"İstanbul","fullName":"Veli"},
			 "lines":[{"id":2,"productName":"Ürün","quantity":1,"price":100}]}]}`))
	})

	ty := NewTrendyol(c)
	ty.SetBaseURL(s.URL)

	res, err := ty.Fetch(context.Background(), "satici-1", map[string]string{
		"supplier_id": "1234", "api_key": "k", "api_secret": "s",
	}, testWindow())
	if err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}

	// TEK ÇAĞRI YETİYOR.
	//
	// Bu test eskiden İKİ çağrı bekliyordu: statü filtreli bir tane, bir
	// de teslimat noktası için statüsüz olan. Gerekçe "PUDO siparişleri
	// statü filtresinden gelmiyor" diye yazılmıştı ve yanlış teşhisti —
	// AtCollectionPoint geçerli bir statü ve listede duruyordu. Statüsüz
	// çağrının gerçekte sakladığı sorun, statü listesinin eksik olmasıydı.
	//
	// Filtre tamamen kalktı; artık tek çağrı her statüyü getiriyor.
	if len(queries) != 1 {
		t.Fatalf("dilim başına tek çağrı beklenir, %d geldi: %v",
			len(queries), queries)
	}
	if len(res.Orders) != 2 {
		t.Fatalf("teslimat noktası siparişleri kaybedildi; %d sipariş geldi",
			len(res.Orders))
	}

	// Hem hazırlanmayı bekleyen hem noktaya ulaşmış PUDO siparişi gelmeli.
	found := map[string]domain.LocalStatus{}
	for _, o := range res.Orders {
		found[o.MarketplaceOrderNo()] = o.Packages()[0].LocalStatus()
	}
	if found["PUDO-1"] != domain.StatusNew {
		t.Errorf("PUDO-1 yeni olmalı, %v geldi", found["PUDO-1"])
	}
	if found["PUDO-2"] != domain.StatusInTransit {
		t.Errorf("teslimat noktasındaki paket kargoda sayılmalı, %v geldi",
			found["PUDO-2"])
	}
}

// Trendyol'un zorunlu User-Agent başlığı: eksikse istek 403 alıyor.
func TestTrendyolSendsUserAgentHeader(t *testing.T) {
	var agent string
	var basic bool

	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		agent = r.Header.Get("User-Agent")
		_, _, basic = r.BasicAuth()
		_, _ = w.Write([]byte(`{"content":[]}`))
	})

	ty := NewTrendyol(c)
	ty.SetBaseURL(s.URL)
	_, _ = ty.Fetch(context.Background(), "satici-1", map[string]string{
		"supplier_id": "1234", "api_key": "k", "api_secret": "s",
	}, testWindow())

	if agent != "1234 - SelfIntegration" {
		t.Errorf("User-Agent %q beklenir, %q geldi", "1234 - SelfIntegration", agent)
	}
	if !basic {
		t.Error("Basic kimlik gönderilmemiş")
	}
}

// --- Hepsiburada ---

// /packages ucu sayfalama parametreleri olmadan yalnız kısa bir dilimi
// döndürüyor; limit+offset İKİLİSİ zorunlu.
//
// Bu test eskiden timespan=168'i de ARIYORDU. O yanlıştı: belge "limit +
// offset YA DA beginDate + endDate" diyor, timespan üçüncü bir alternatif.
// timespan verilince sonuç son 7 güne kısılıyor ve daha eski paketler
// kayboluyordu. timespan'in verilmediğini ayrıca
// TestHepsiburadaTimespanVerilmiyor ölçüyor.
func TestHepsiburadaSendsLimitAndOffset(t *testing.T) {
	var packageQuery string

	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if hbUnknownPackageEndpoint(w, r) {
			return
		}
		if r.URL.Path == "/packages/merchantid/M1" {
			packageQuery = r.URL.RawQuery
		}
		if contains(r.URL.Path, "/packages/") {
			_, _ = w.Write([]byte(`[]`))
			return
		}
		_, _ = w.Write([]byte(`{"items":[]}`))
	})

	hb := NewHepsiburada(c)
	hb.SetBaseURL(s.URL)
	_, _ = hb.Fetch(context.Background(), "satici-1", map[string]string{
		"store_id": "M1", "username": "u", "password": "p",
	}, testWindow())

	for _, param := range []string{"limit=10", "offset=0"} {
		if !contains(packageQuery, param) {
			t.Errorf("%s eksik; sayfalanmayan uç eski paketleri kaybediyor. Sorgu: %s",
				param, packageQuery)
		}
	}
}

// Hepsiburada'da paket, hazırlanmadan önce pazaryerinde YOK. Kalem ucundan
// gelen sipariş paket numarasız bir satır olarak kurulmalı.
func TestHepsiburadaBuildsRowWithoutPackageNumber(t *testing.T) {
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if hbUnknownPackageEndpoint(w, r) {
			return
		}
		if r.URL.Path == "/packages/merchantid/M1" {
			_, _ = w.Write([]byte(`[]`))
			return
		}
		// ALAN ADLARI GERÇEK. /orders ucu ürün adını "name", satıcı stok
		// kodunu "merchantSKU" (büyük harfli) gönderiyor. Uydurma adlarla
		// yazılan test, kalemleri boş bırakan hatayı yakalayamıyordu.
		_, _ = w.Write([]byte(`{"items":[{
			"id":"LI-1","orderNumber":"SIP-1","orderDate":"2026-03-01T10:00:00",
			"status":"Open","quantity":2,"unitPrice":{"amount":150.5,"currency":"TRY"},
			"merchantSKU":"SKU-1","sku":"HB-1","name":"Çöp Poşeti 3 Paket",
			"customerName":"Ali Veli",
			"shippingAddress":{"address":"Bağdat Cad. 5","city":"İstanbul","town":"Kadıköy"}}]}`))
	})

	hb := NewHepsiburada(c)
	hb.SetBaseURL(s.URL)
	res, err := hb.Fetch(context.Background(), "satici-1", map[string]string{
		"store_id": "M1", "username": "u", "password": "p",
	}, testWindow())
	if err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}
	if len(res.Orders) != 1 {
		t.Fatalf("1 sipariş beklendi, %d geldi", len(res.Orders))
	}
	pkgs := res.Orders[0].Packages()
	if len(pkgs) != 1 {
		t.Fatalf("1 paket beklendi, %d geldi", len(pkgs))
	}
	if pkgs[0].MarketplacePackageID() != "" {
		t.Error("paket henüz pazaryerinde yok; numara boş olmalı")
	}
	if pkgs[0].LocalStatus() != domain.StatusNew {
		t.Error("paketlenmemiş kalem Yeni durumunda olmalı")
	}
	if pkgs[0].Total() != 30100 {
		t.Errorf("toplam 30100 kuruş beklendi, %d geldi", pkgs[0].Total())
	}
	l := pkgs[0].Lines()[0]
	if l.ProductName() != "Çöp Poşeti 3 Paket" {
		t.Errorf("ürün adı \"name\" alanından okunmalı: %q", l.ProductName())
	}
	if l.SKU() != "SKU-1" {
		t.Errorf("satıcı stok kodu \"merchantSKU\" alanından okunmalı: %q", l.SKU())
	}
	if res.Orders[0].Customer().FullName != "Ali Veli" {
		t.Errorf("müşteri adı okunmalı: %q", res.Orders[0].Customer().FullName)
	}
}

// /packages ucu HER ŞEYİ FARKLI ADLANDIRIYOR: kalem kimliği "lineItemId",
// ürün adı "productName", tutar "price", adres düz alanlar. Üstelik pakette
// sipariş numarası yok — numara kalemin üzerinde. Yanlış adlarla okunan
// paketin kalemleri boş kalıyor ve paket sessizce düşüyordu.
func TestHepsiburadaReadsPackageEndpointFieldNames(t *testing.T) {
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if hbUnknownPackageEndpoint(w, r) {
			return
		}
		if r.URL.Path == "/packages/merchantid/M1" {
			_, _ = w.Write([]byte(`[{
				"id":"P-1","packageNumber":"PKT-1","barcode":"BRK-9",
				"orderDate":"2026-03-01T10:00:00","dueDate":"2026-03-03T10:00:00",
				"cargoCompany":"hepsiJET","customerName":"Ayşe Yılmaz",
				"shippingCity":"Ankara","shippingTown":"Çankaya",
				"shippingAddressDetail":"Atatürk Bul. 1",
				"items":[{"lineItemId":"LI-9","orderNumber":"SIP-9",
				"productName":"Çöp Poşeti 13 Paket","merchantSku":"SKU-9",
				"hbSku":"HB-9","quantity":3,
				"price":{"amount":500,"currency":"TRY"}}]}]`))
			return
		}
		_, _ = w.Write([]byte(`{"items":[]}`))
	})

	hb := NewHepsiburada(c)
	hb.SetBaseURL(s.URL)
	res, err := hb.Fetch(context.Background(), "satici-1", map[string]string{
		"store_id": "M1", "username": "u", "password": "p",
	}, testWindow())
	if err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}
	if len(res.Orders) != 1 {
		t.Fatalf("paket ucundan 1 sipariş beklendi, %d geldi", len(res.Orders))
	}
	o := res.Orders[0]
	if o.MarketplaceOrderNo() != "SIP-9" {
		t.Errorf("sipariş numarası kalemden okunmalı: %q", o.MarketplaceOrderNo())
	}
	if o.Customer().FullName != "Ayşe Yılmaz" || o.Customer().City != "Ankara" {
		t.Errorf("müşteri ve şehir düz alanlardan okunmalı: %+v", o.Customer())
	}
	pkgs := o.Packages()
	if len(pkgs) != 1 {
		t.Fatalf("1 paket beklendi, %d geldi", len(pkgs))
	}
	if pkgs[0].MarketplacePackageID() != "PKT-1" {
		t.Errorf("paket numarası okunmalı: %q", pkgs[0].MarketplacePackageID())
	}
	if len(pkgs[0].Lines()) != 1 {
		t.Fatalf("paket kalemi düşmemeli, %d kalem geldi", len(pkgs[0].Lines()))
	}
	l := pkgs[0].Lines()[0]
	if l.ProductName() != "Çöp Poşeti 13 Paket" || l.SKU() != "SKU-9" {
		t.Errorf("kalem alanları paket adlarıyla okunmalı: %q / %q",
			l.ProductName(), l.SKU())
	}
	if pkgs[0].Total() != 150000 {
		t.Errorf("tutar \"price\" alanından okunmalı, 150000 beklendi: %d", pkgs[0].Total())
	}

	// Pazaryerinde paketlenmiş olması BİZİM Gönderime Hazır kaydımız
	// değil: iki panel birbirini bloke etmiyor.
	if pkgs[0].LocalStatus() != domain.StatusNew {
		t.Errorf("lokal durum Yeni kalmalı: %s", pkgs[0].LocalStatus())
	}
}

// Paketleme gövdesinin alan adı "lineItemRequests"; "items" değil. Yanlış
// adla gönderilen gövdeyi Hepsiburada boş sanıp isteği reddediyor ve
// kullanıcı panelde sebepsiz bir hata görüyordu.
func TestHepsiburadaSendsLineItemRequestsBody(t *testing.T) {
	var body string
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		_, _ = w.Write([]byte(`{"packageNumber":"PKT-7","barcode":"BRK-7",
			"cargoCompany":"hepsiJET"}`))
	})

	hb := NewHepsiburada(c)
	hb.SetBaseURL(s.URL)

	o, err := domain.NewOrder(domain.OrderID("o1"), "satici-1",
		domain.ChannelMarketplace, domain.Hepsiburada, "SIP-7",
		domain.Customer{FullName: "Ali"}, time.Now())
	if err != nil {
		t.Fatalf("sipariş kurulamadı: %v", err)
	}
	l, err := domain.NewOrderLine("LI-7", "Ürün", "", "SKU-7", 2, 1000, "TRY", "")
	if err != nil {
		t.Fatalf("kalem kurulamadı: %v", err)
	}
	pkg, err := domain.NewPackage(domain.PackageID("p1"), o.ID(),
		domain.StatusNew, []domain.OrderLine{l})
	if err != nil {
		t.Fatalf("paket kurulamadı: %v", err)
	}

	res, err := hb.Prepare(context.Background(),
		map[string]string{"store_id": "M1", "username": "u", "password": "p"}, o, pkg)
	if err != nil {
		t.Fatalf("paketleme hatası: %v", err)
	}
	if !contains(body, `"lineItemRequests"`) {
		t.Errorf("gövde lineItemRequests taşımalı: %s", body)
	}
	if !contains(body, `"id":"LI-7"`) {
		t.Errorf("kalem kimliği \"id\" alanıyla gitmeli: %s", body)
	}
	if res.MarketplacePackageID != "PKT-7" || res.CargoCode != "BRK-7" {
		t.Errorf("paket numarası ve kargo kodu okunmalı: %+v", res)
	}
}

// --- Pazarama ---

// packageNumber 0 geldiğinde kargo takip numarası paket kimliği olmalı.
// Olmazsa satır durumu boş bir pakete yapışıp panelde donuyor.
func TestPazaramaUsesTrackingNumberAsPackageId(t *testing.T) {
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"success":true,"data":[{
			"orderNumber":"SIP-1","orderDate":"2026-03-01T10:00:00+03:00",
			"customer":{"fullName":"Ali","city":"İstanbul"},
			"items":[
			  {"orderItemId":"I1","status":"5","quantity":1,
			   "salePrice":{"amount":100,"currency":"TRY"},
			   "packageNumber":0,
			   "cargo":{"companyName":"Sürat","trackingNumber":"TRK-9"},
			   "product":{"name":"Ürün A","code":"B1","stockCode":"S1"}},
			  {"orderItemId":"I2","status":"5","quantity":1,
			   "salePrice":{"amount":50,"currency":"TRY"},
			   "packageNumber":0,
			   "cargo":{"companyName":"Sürat","trackingNumber":"TRK-9"},
			   "product":{"name":"Ürün B","code":"B2","stockCode":"S2"}}]}]}`))
	})

	pz := NewPazarama(c)
	pz.SetBaseURL(s.URL)
	res, err := pz.Fetch(context.Background(), "satici-1", map[string]string{
		"client_id": "c", "client_secret": "s",
	}, testWindow())
	if err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}
	if len(res.Orders) != 1 {
		t.Fatalf("1 sipariş beklendi, %d geldi", len(res.Orders))
	}

	pkgs := res.Orders[0].Packages()
	if len(pkgs) != 1 {
		t.Fatalf("iki kalem AYNI pakete girmeli (aynı takip numarası); "+
			"%d paket geldi — ürün kimliği paket sanılmış olabilir", len(pkgs))
	}
	if pkgs[0].MarketplacePackageID() != "TRK-9" {
		t.Errorf("packageNumber 0 iken paket kimliği takip numarası olmalı, %q geldi",
			pkgs[0].MarketplacePackageID())
	}
	if pkgs[0].LocalStatus() != domain.StatusInTransit {
		t.Error("kargodaki sipariş Kargoda sekmesine geçmeli; donmuş")
	}
}

// --- N11 ---

// SOAP statüsüz sorulursa kargodaki sipariş kayboluyor. Her turda TEK statü
// soruluyor ve imleç sıradakine ilerliyor.
func TestN11AsksOneStatusPerRound(t *testing.T) {
	var asked []string

	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ws/orderService" {
			body := make([]byte, r.ContentLength)
			_, _ = r.Body.Read(body)
			asked = append(asked, string(body))
			_, _ = w.Write([]byte(`<?xml version="1.0"?><Envelope><Body>
				<DetailedOrderListResponse><result><status>success</status></result>
				<orderList></orderList><pagingData><pageCount>0</pageCount>
				<currentPage>0</currentPage></pagingData>
				</DetailedOrderListResponse></Body></Envelope>`))
			return
		}
		_, _ = w.Write([]byte(`{"content":[]}`))
	})

	n := NewN11(c)
	n.soapGap = 0 // statü turu sınanıyor; hız sınırı ayrı testte
	n.SetBaseURL(s.URL)
	creds := map[string]string{"app_key": "k", "app_secret": "s"}

	window := testWindow()
	for i := 0; i < len(n11SearchStatuses); i++ {
		res, err := n.Fetch(context.Background(), "satici-1", creds, window)
		if err != nil {
			t.Fatalf("%d. tur hatası: %v", i+1, err)
		}
		window.State = res.Cursor.State

		lastRound := i == len(n11SearchStatuses)-1
		if res.HasMore == lastRound {
			t.Errorf("%d. turda HasMore %v olmamalıydı", i+1, res.HasMore)
		}
	}

	if len(asked) != len(n11SearchStatuses) {
		t.Fatalf("%d statü sorulmalıydı, %d soruldu",
			len(n11SearchStatuses), len(asked))
	}
	for _, st := range n11SearchStatuses {
		found := false
		for _, g := range asked {
			if contains(g, "<status>"+st+"</status>") {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("%q statüsü hiç sorulmadı; statüsüz sorgu kargodaki "+
				"siparişi kaybettirir", st)
		}
	}
}

// Satırın kaynağı SOAP: panelde görünen paket numarası (campaignNumber)
// yalnız orada.
func TestN11ReadsPackageNumberFromSoap(t *testing.T) {
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ws/orderService" {
			_, _ = w.Write([]byte(`<?xml version="1.0"?><Envelope><Body>
			<DetailedOrderListResponse><result><status>success</status></result>
			<orderList><order>
			  <orderNumber>SIP-1</orderNumber>
			  <createDate>01/03/2026 10:00</createDate>
			  <status>New</status>
			  <buyer><fullName>Ali</fullName></buyer>
			  <shippingAddress><city>İstanbul</city></shippingAddress>
			  <itemList><item>
			    <id>1</id><status>New</status><quantity>2</quantity><price>75.25</price>
			    <campaignNumber>PANEL-PKT-1</campaignNumber>
			    <product><name>Ürün</name><sellerCode>SKU-1</sellerCode><barcode>B1</barcode></product>
			  </item></itemList>
			</order></orderList>
			<pagingData><pageCount>1</pageCount><currentPage>0</currentPage></pagingData>
			</DetailedOrderListResponse></Body></Envelope>`))
			return
		}
		_, _ = w.Write([]byte(`{"content":[]}`))
	})

	n := NewN11(c)
	n.soapGap = 0 // statü turu sınanıyor; hız sınırı ayrı testte
	n.SetBaseURL(s.URL)
	res, err := n.Fetch(context.Background(), "satici-1",
		map[string]string{"app_key": "k", "app_secret": "s"}, testWindow())
	if err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}
	if len(res.Orders) != 1 {
		t.Fatalf("1 sipariş beklendi, %d geldi", len(res.Orders))
	}
	pkgs := res.Orders[0].Packages()
	if len(pkgs) != 1 {
		t.Fatalf("1 paket beklendi, %d geldi", len(pkgs))
	}
	if pkgs[0].MarketplacePackageID() != "PANEL-PKT-1" {
		t.Errorf("panelde görünen paket numarası campaignNumber olmalı, %q geldi",
			pkgs[0].MarketplacePackageID())
	}

	// Tarih BELGEDEKİ biçimde (gün/ay/yıl). ISO varsayılsaydı sipariş sıfır
	// tarihle kaydedilirdi. 2026-03-01 10:00 İstanbul = 07:00 UTC.
	want := time.Date(2026, 3, 1, 7, 0, 0, 0, time.UTC)
	if got := res.Orders[0].OrderedAt(); !got.Equal(want) {
		t.Errorf("sipariş tarihi %v beklendi, %v geldi", want, got)
	}
	if pkgs[0].Total() != 15050 {
		t.Errorf("toplam 15050 kuruş beklendi, %d geldi", pkgs[0].Total())
	}
}

// Desteklenmeyen işlem API'ye doğrudan gelirse reddedilmeli.
func TestRejectsUnsupportedUnpack(t *testing.T) {
	o, _ := domain.NewOrder("o1", "s1", domain.ChannelMarketplace,
		domain.N11, "SIP-1", domain.Customer{}, time.Now())
	l, _ := domain.NewOrderLine("l", "Ü", "", "", 1, 100, "TRY", "")
	p, _ := domain.NewPackage("p1", "o1", domain.StatusReadyToShip, []domain.OrderLine{l})

	if err := NewN11(nil).Unpack(context.Background(), nil, o, p); err == nil {
		t.Error("N11'de bozma reddedilmeli")
	}
	if err := NewPazarama(nil).Unpack(context.Background(), nil, o, p); err == nil {
		t.Error("Pazarama'da bozma reddedilmeli")
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 ||
		func() bool {
			for i := 0; i+len(sub) <= len(s); i++ {
				if s[i:i+len(sub)] == sub {
					return true
				}
			}
			return false
		}())
}

// --- Zaman dilimi ---
//
// Dört pazaryeri tarihi dört ayrı biçimde gönderiyor ve İKİSİ TUZAK.
// Saat dilimsiz bir metni yerel saat sanmak üç saatlik kaymaya yol açıyor;
// termin süresi yanlış görünüyor.

func TestConvertsMarketplaceTimestamps(t *testing.T) {
	// 2026-03-01 10:00 İstanbul = 2026-03-01 07:00 UTC
	want := time.Date(2026, 3, 1, 7, 0, 0, 0, time.UTC)

	t.Run("Trendyol orderDate GMT+3", func(t *testing.T) {
		// Pazaryeri yerel saatten ürettiği için üç saat kayma içeriyor.
		ms := want.Add(3 * time.Hour).UnixMilli()
		if got := epochMillisLocal(ms); !got.Equal(want) {
			t.Errorf("%v beklendi, %v geldi", want, got)
		}
	})

	t.Run("Trendyol createdDate GMT", func(t *testing.T) {
		// AYNI YANITTA ikinci bir alan, farklı dilimde. Trendyol belgesi
		// bunu açıkça yazıyor; ikisini aynı sanmak üç saat kaydırır.
		if got := epochMillisUTC(want.UnixMilli()); !got.Equal(want) {
			t.Errorf("%v beklendi, %v geldi", want, got)
		}
	})

	t.Run("Hepsiburada saat dilimsiz ISO", func(t *testing.T) {
		got, err := isoNoZone("2026-03-01T10:00:00")
		if err != nil {
			t.Fatalf("çözümlenemedi: %v", err)
		}
		if !got.Equal(want) {
			t.Errorf("%v beklendi, %v geldi — saat dilimsiz metin "+
				"Türkiye yerel saati varsayılıyor", want, got)
		}
	})

	t.Run("Pazarama offsetli ISO", func(t *testing.T) {
		got, err := isoWithZone("2026-03-01T10:00:00+03:00")
		if err != nil {
			t.Fatalf("çözümlenemedi: %v", err)
		}
		if !got.Equal(want) {
			t.Errorf("%v beklendi, %v geldi", want, got)
		}
	})
}

// Trendyol'un iki alanı aynı sayıdan ÜÇ SAAT farklı zaman üretmeli; bu fark
// kaybolursa tuzağa düşülmüş demektir.
func TestTrendyolFieldsDifferByThreeHours(t *testing.T) {
	const ms = int64(1772352000000)
	utc := epochMillisUTC(ms)
	local := epochMillisLocal(ms)

	if diff := utc.Sub(local); diff != 3*time.Hour {
		t.Errorf("iki alan arasında 3 saat fark olmalı, %v geldi — "+
			"ikisi aynı çevrildiyse termin yanlış görünür", diff)
	}
}

// Boş tarih sıfır zaman olmalı; "1970" göstermemeli.
func TestEmptyDateYieldsZeroTime(t *testing.T) {
	if !epochMillisLocal(0).IsZero() {
		t.Error("boş epoch sıfır zaman olmalı")
	}
	got, err := isoNoZone("")
	if err != nil || !got.IsZero() {
		t.Error("boş metin sıfır zaman olmalı")
	}
}

func TestInvalidDateReturnsError(t *testing.T) {
	if _, err := isoNoZone("bu bir tarih değil"); err == nil {
		t.Error("geçersiz tarih sessizce sıfır dönmemeli")
	}
}

// Para kuruş cinsinden tam sayı; kayan sayı yuvarlama hatası birikiyor.
func TestConvertsToMinorUnits(t *testing.T) {
	cases := []struct {
		input float64
		want  int64
	}{
		{100, 10000},
		{150.5, 15050},
		{75.25, 7525},
		{0.1, 10},
		{19.99, 1999},
	}
	for _, d := range cases {
		if got := toMinorUnits(d.input); got != d.want {
			t.Errorf("%.2f -> %d beklendi, %d geldi", d.input, d.want, got)
		}
	}
}

// N11'in SOAP ucu üst üste çağrılırsa "belli süre aralıklarıyla
// güncellenebilir" hatası veriyor ve BÜTÜN tur reddediliyor (canlıda
// görüldü). Adapter kendi aralığını koruyor; çok erken gelen tur sessizce
// atlanıyor ve imleç ilerlemiyor.
func TestN11ThrottlesSoapCalls(t *testing.T) {
	var calls int
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ws/orderService" {
			calls++
			_, _ = w.Write([]byte(`<?xml version="1.0"?><Envelope><Body>
				<DetailedOrderListResponse><result><status>success</status></result>
				<orderList></orderList><pagingData><pageCount>0</pageCount>
				<currentPage>0</currentPage></pagingData>
				</DetailedOrderListResponse></Body></Envelope>`))
			return
		}
		_, _ = w.Write([]byte(`{"content":[]}`))
	})

	n := NewN11(c)
	n.SetBaseURL(s.URL)
	creds := map[string]string{"app_key": "k", "app_secret": "s"}

	window := testWindow()
	res, err := n.Fetch(context.Background(), "satici-1", creds, window)
	if err != nil {
		t.Fatalf("ilk tur hatası: %v", err)
	}
	if calls != 1 {
		t.Fatalf("ilk tur SOAP'a gitmeliydi, %d çağrı", calls)
	}

	// Hemen ardından gelen tur atlanmalı. İmleçteki statü pencerede
	// taşınıyor: handler bunu böyle veriyor.
	second := testWindow()
	second.State = res.Cursor.State
	res2, err := n.Fetch(context.Background(), "satici-1", creds, second)
	if err != nil {
		t.Fatalf("ikinci tur hata döndürmemeli: %v", err)
	}
	if calls != 1 {
		t.Errorf("çok erken gelen tur SOAP'a gitmemeliydi, %d çağrı", calls)
	}
	if !res2.HasMore {
		t.Error("atlanan tur HasMore true dönmeli; iş bitmedi")
	}
	if res2.Cursor.State != res.Cursor.State {
		t.Error("atlanan turda imleç ilerlememeli; statü kaybolur")
	}
}

// --- Hazırlık sonrası senkron turu ---
//
// Aşağıdaki iki test, "Paketi Hazırla dedikten saniyeler sonra satır yeniden
// Yeni'ye düşüyor" hatasının iki ayrı sebebini ayrı ayrı tutuyor.

// Hepsiburada'nın kalem ucu, biz paketleme isteği attıktan sonra aynı
// kalemleri bir süre daha "Open" diye listelemeye devam ediyor. "Open"
// yalnız "henüz paketlenmedi" demek; bizim hazırlık kaydımızı bozamaz.
// Pazaryerinin paketlemeyi geri aldığını söylediği tek ad "Unpacked".
func TestHepsiburadaOpenDoesNotRevertReadiness(t *testing.T) {
	itemsBody := func(status string) string {
		return `{"items":[{
			"id":"LI-1","orderNumber":"SIP-1","orderDate":"2026-03-01T10:00:00",
			"status":"` + status + `","quantity":1,
			"unitPrice":{"amount":10,"currency":"TRY"},
			"merchantSKU":"SKU-1","name":"Ürün","customerName":"Ali Veli",
			"shippingAddress":{"city":"İstanbul"}}]}`
	}

	fetch := func(status string) domain.MarketplaceView {
		t.Helper()
		s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
			if hbUnknownPackageEndpoint(w, r) {
				return
			}
			if r.URL.Path == "/packages/merchantid/M1" {
				_, _ = w.Write([]byte(`[]`))
				return
			}
			_, _ = w.Write([]byte(itemsBody(status)))
		})
		hb := NewHepsiburada(c)
		hb.SetBaseURL(s.URL)
		res, err := hb.Fetch(context.Background(), "satici-1", map[string]string{
			"store_id": "M1", "username": "u", "password": "p",
		}, testWindow())
		if err != nil {
			t.Fatalf("çekme hatası: %v", err)
		}
		return res.Orders[0].Packages()[0].MarketplaceView()
	}

	if v := fetch("Open"); v.Coupled {
		t.Error(`"Open" yalnız "henüz paketlenmedi" demek; bağlı sayılırsa ` +
			"kendi hazırlık isteğimizden sonra satır Yeni'ye geri düşer")
	}
	if v := fetch(hbUnpacked); !v.Coupled {
		t.Error(`"Unpacked" pazaryerinin paketlemeyi geri aldığıdır; ` +
			"bizim hazırlık kaydımız da düşmeli")
	}
}

// İki uç aynı kalemi aynı turda döndürebiliyor: paketleme isteğimizden sonra
// kalem hem /packages'ta (paketlenmiş) hem /orders'ta (hâlâ Open) görünüyor.
// Elenmezse aynı paket panelde iki satır oluyor.
func TestHepsiburadaBuildsOnePackageWhenLineAppearsTwice(t *testing.T) {
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if hbUnknownPackageEndpoint(w, r) {
			return
		}
		if r.URL.Path == "/packages/merchantid/M1" {
			_, _ = w.Write([]byte(`[{
				"id":"P-1","packageNumber":"PKT-1","barcode":"BRK-9",
				"orderDate":"2026-03-01T10:00:00","customerName":"Ali Veli",
				"shippingCity":"İstanbul",
				"items":[{"lineItemId":"LI-1","orderNumber":"SIP-1",
					"productName":"Ürün","merchantSku":"SKU-1","quantity":1,
					"price":{"amount":10,"currency":"TRY"}}]}]`))
			return
		}
		_, _ = w.Write([]byte(`{"items":[{
			"id":"LI-1","orderNumber":"SIP-1","orderDate":"2026-03-01T10:00:00",
			"status":"Open","quantity":1,"unitPrice":{"amount":10,"currency":"TRY"},
			"merchantSKU":"SKU-1","name":"Ürün","customerName":"Ali Veli",
			"shippingAddress":{"city":"İstanbul"}}]}`))
	})

	hb := NewHepsiburada(c)
	hb.SetBaseURL(s.URL)
	res, err := hb.Fetch(context.Background(), "satici-1", map[string]string{
		"store_id": "M1", "username": "u", "password": "p",
	}, testWindow())
	if err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}
	pkgs := res.Orders[0].Packages()
	if len(pkgs) != 1 {
		t.Fatalf("aynı kalem tek pakete düşmeli, %d paket geldi", len(pkgs))
	}
	if pkgs[0].MarketplacePackageID() != "PKT-1" {
		t.Errorf("paketli hâl kazanmalı, numara %q geldi",
			pkgs[0].MarketplacePackageID())
	}
}

// Bölünmüş siparişte eleme KALEM bazlı: paketlenen yarı düşerken
// paketlenmemiş yarı kayda girmeye devam ediyor.
func TestHepsiburadaKeepsUnpackedLineOfSplitOrder(t *testing.T) {
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if hbUnknownPackageEndpoint(w, r) {
			return
		}
		if r.URL.Path == "/packages/merchantid/M1" {
			_, _ = w.Write([]byte(`[{
				"id":"P-1","packageNumber":"PKT-1",
				"orderDate":"2026-03-01T10:00:00","customerName":"Ali Veli",
				"items":[{"lineItemId":"LI-1","orderNumber":"SIP-1",
					"productName":"Ürün A","quantity":1,
					"price":{"amount":10,"currency":"TRY"}}]}]`))
			return
		}
		_, _ = w.Write([]byte(`{"items":[
			{"id":"LI-1","orderNumber":"SIP-1","orderDate":"2026-03-01T10:00:00",
			 "status":"Open","quantity":1,"unitPrice":{"amount":10,"currency":"TRY"},
			 "name":"Ürün A","customerName":"Ali Veli"},
			{"id":"LI-2","orderNumber":"SIP-1","orderDate":"2026-03-01T10:00:00",
			 "status":"Open","quantity":1,"unitPrice":{"amount":20,"currency":"TRY"},
			 "name":"Ürün B","customerName":"Ali Veli"}]}`))
	})

	hb := NewHepsiburada(c)
	hb.SetBaseURL(s.URL)
	res, err := hb.Fetch(context.Background(), "satici-1", map[string]string{
		"store_id": "M1", "username": "u", "password": "p",
	}, testWindow())
	if err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}
	pkgs := res.Orders[0].Packages()
	if len(pkgs) != 2 {
		t.Fatalf("paketlenen ve paketlenmeyen ayrı satır olmalı, %d geldi", len(pkgs))
	}
	for _, p := range pkgs {
		if len(p.Lines()) != 1 {
			t.Fatalf("her pakette tek kalem beklenir, %d geldi", len(p.Lines()))
		}
		if p.MarketplacePackageID() == "" && p.Lines()[0].MarketplaceLineID() != "LI-2" {
			t.Error("numarasız pakette yalnız paketlenmemiş kalem kalmalı")
		}
	}
}

// Bozma ucu olmayan pazaryeri bize "paketlemeni geri aldım" diyemez; bağlı
// sayılırsa kendi hazırlık isteğimizden sonra gelen durum satırı Yeni'ye
// geri çeker.
func TestMarketplaceWithoutUnpackIsNotBound(t *testing.T) {
	for _, f := range []application.OrderFetcher{
		NewN11(nil), NewPazarama(nil), NewTrendyol(nil),
	} {
		caps := f.Capabilities()
		if caps.UnpackSupported {
			continue
		}
		if caps.PreparePushes && caps.UnpackPushes {
			t.Errorf("%s: bozma desteklenmiyorken bozma bildirimi olamaz",
				caps.Marketplace)
		}
	}
}

// --- Sipariş tarihi: belgedeki GERÇEK biçimler ---
//
// Bu testteki metinler uydurma DEĞİL, docs/04-api altındaki pazaryeri
// belgelerinden birebir alındı. Önceki testler uydurma biçimlerle
// yazıldığı için Pazarama'nın saniyesiz tarihini ve N11'in gün/ay/yıl
// biçimini kimse yakalamamıştı: ikisi de sessizce SIFIR tarih üretiyordu.
func TestParsesDocumentedOrderDateFormats(t *testing.T) {
	// 2026-02-17 17:23 İstanbul = 2026-02-17 14:23 UTC
	cases := []struct {
		name string
		text string
		want time.Time
	}{
		{
			"Pazarama sipariş tarihi — offsetsiz, SANİYESİZ",
			"2026-02-17 17:23",
			time.Date(2026, 2, 17, 14, 23, 0, 0, time.UTC),
		},
		{
			"Pazarama termin tarihi — aynı yanıtta, offsetli",
			"2026-02-18T19:00:00+03:00",
			time.Date(2026, 2, 18, 16, 0, 0, 0, time.UTC),
		},
		{
			"Hepsiburada — saat dilimsiz ISO",
			"2026-02-17T17:23:45",
			time.Date(2026, 2, 17, 14, 23, 45, 0, time.UTC),
		},
		{
			"N11 SOAP — gün/ay/yıl",
			"17/02/2026 17:23",
			time.Date(2026, 2, 17, 14, 23, 0, 0, time.UTC),
		},
		{
			"N11 REST — epoch milisaniye, GMT+3",
			"1731312671000",
			time.UnixMilli(1731312671000).Add(-3 * time.Hour).UTC(),
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			got, err := isoWithZone(tt.text)
			if err != nil {
				t.Fatalf("%q çözümlenemedi: %v", tt.text, err)
			}
			if !got.Equal(tt.want) {
				t.Errorf("%q: %v beklendi, %v geldi", tt.text, tt.want, got)
			}
		})
	}
}

// Tanınmayan biçim SESSİZCE sıfır tarih üretmemeli: hata dönmeli ki
// çağıran ne yapacağına karar verebilsin.
func TestUnrecognizedDateReturnsError(t *testing.T) {
	if _, err := isoNoZone("6 Ekim 2021 14:53"); err == nil {
		t.Error("Türkçe uzun tarih biçimi için hata beklenirdi")
	}
	if _, err := isoNoZone("bugün"); err == nil {
		t.Error("anlamsız metin için hata beklenirdi")
	}

	// Boş metin hata değil: pazaryeri alanı hiç göndermemiş olabilir.
	if got, err := isoNoZone(""); err != nil || !got.IsZero() {
		t.Errorf("boş metin sıfır zaman vermeli: %v / %v", got, err)
	}
}

// Pazarama siparişi uçtan uca: BELGEDEKİ tarih biçimiyle çekildiğinde
// sipariş tarihi dolu gelmeli. Bu test yazılmadan önce Pazarama'nın
// saniyesiz tarihi hiçbir biçime uymuyor ve her sipariş sıfır tarihle
// kaydediliyordu.
func TestPazaramaFillsOrderDate(t *testing.T) {
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		// orderDate belgedeki gerçek biçimde: offsetsiz ve SANİYESİZ.
		_, _ = w.Write([]byte(`{"success":true,"data":[{
			"orderNumber":"SIP-1","orderDate":"2026-02-17 17:23",
			"customer":{"fullName":"Ali","city":"Ankara"},
			"items":[
			  {"orderItemId":"I1","status":"3","quantity":1,
			   "salePrice":{"amount":7,"currency":"TRY"},
			   "packageNumber":0,
			   "estimatedShippingDate":"2026-02-18T19:00:00+03:00",
			   "product":{"name":"Ürün","code":"B1","stockCode":"S1"}}]}]}`))
	})

	pz := NewPazarama(c)
	pz.SetBaseURL(s.URL)
	res, err := pz.Fetch(context.Background(), "satici-1", map[string]string{
		"client_id": "c", "client_secret": "s",
	}, testWindow())
	if err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}
	if len(res.Orders) != 1 {
		t.Fatalf("1 sipariş beklendi, %d geldi", len(res.Orders))
	}

	// 2026-02-17 17:23 İstanbul = 14:23 UTC
	want := time.Date(2026, 2, 17, 14, 23, 0, 0, time.UTC)
	if got := res.Orders[0].OrderedAt(); !got.Equal(want) {
		t.Errorf("sipariş tarihi %v beklendi, %v geldi — "+
			"sıfır tarih panelde \"—\" olarak görünür", want, got)
	}
}

// --- Pencere yardımcıları ---

// testWindow, tek dilime sığan sağlam bir pencere. Dilimleme kuralı ayrı
// testlerde sınanıyor; buradaki testler çekme davranışına bakıyor.
func testWindow() application.SyncWindow {
	now := time.Now().UTC()
	return application.SyncWindow{Since: now.Add(-6 * time.Hour), Until: now}
}

// windowOf, verilen uzunlukta pencere kurar.
func windowOf(d time.Duration) application.SyncWindow {
	now := time.Now().UTC()
	return application.SyncWindow{Since: now.Add(-d), Until: now}
}

// hbUnknownPackageEndpoint, bu dosyadaki sahte sunucuların tanımadığı paket
// uçlarına boş liste yazar.
//
// Niçin gerekti: adapter artık DÖRT paket ucu çağırıyor (gönderime hazır,
// kargoda, teslim, teslim edilemedi). Eski testlerin sunucuları yalnız
// birincisini tanıyordu ve geri kalanına sipariş gövdesi (nesne) dönüyordu;
// paket listesi (dizi) bekleyen çözümleyici hata veriyordu.
func hbUnknownPackageEndpoint(w http.ResponseWriter, r *http.Request) bool {
	if contains(r.URL.Path, "/packages/") && r.URL.Path != "/packages/merchantid/M1" {
		_, _ = w.Write([]byte(`[]`))
		return true
	}
	return false
}

// --- Aynı ham durum iki uçta ZIT anlamda ---
//
// /packages ucu `"status":"Open"` döndürüyor (canlıda ölçüldü) ama o "Open"
// belgeye göre GÖNDERİME HAZIR demek; /orders ucundaki "Open" ise
// PAKETLENMEMİŞ demek. Anlamı çağrılan uç belirliyor.
//
// Bu test yanıttaki adın OLDUĞU GİBİ YAZILMADIĞINI koruyor. Bir kez tam
// tersi yapıldı: "API Open diyor, biz Packaged yazıyoruz, hata" diye
// düzeltildi ve panel bozuldu — gönderime hazır paket "Paketlenecek"
// göründü, pazaryerinin verdiği bilgi kayboldu.
func TestHepsiburadaPackageStatusDependsOnEndpoint(t *testing.T) {
	body := `[{"id":"ID-1","packageNumber":"PK-1","status":"Open",
		"orderDate":"2026-12-03T11:15:00","dueDate":"2026-12-04T18:30:00",
		"barcode":"BRK-1","cargoCompany":"hepsiJET","customerName":"Ali",
		"shippingCity":"İstanbul",
		"items":[{"lineItemId":"L-1","orderNumber":"SIP-1",
		  "productName":"Ürün","merchantSku":"S1","hbSku":"H1",
		  "quantity":1,"price":{"amount":100,"currency":"TRY"}}]}]`

	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/packages/merchantid/magaza-1" &&
			r.URL.Query().Get("offset") == "0" {
			_, _ = w.Write([]byte(body))
			return
		}
		if strings.HasPrefix(r.URL.Path, "/packages") {
			_, _ = w.Write([]byte(`[]`))
			return
		}
		_, _ = w.Write([]byte(`{"items":[]}`))
	})

	hb := NewHepsiburada(c)
	hb.SetBaseURL(s.URL)
	res, err := hb.Fetch(context.Background(), "satici-1", hbCreds(), testWindow())
	if err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}

	var p *domain.Package
	for _, o := range res.Orders {
		for _, pk := range o.Packages() {
			if pk.MarketplacePackageID() == "PK-1" {
				p = pk
			}
		}
	}
	if p == nil {
		t.Fatal("PK-1 paketi çekilmedi")
	}

	if got := p.ChannelStatus(); got != hbPackaged {
		t.Errorf("ucun ima ettiği ad (%q) yazılmalı, %q oldu; yanıttaki "+
			"\"Open\" bu uçta gönderime hazır demek, paketlenecek değil",
			hbPackaged, got)
	}
	// Lokal durum: "Gönderime Hazır" KAYDIMIZ yalnız kullanıcı "Paketi
	// Hazırla" dediğinde doğuyor, pazaryeri paketlemiş olsa bile.
	if got := p.LocalStatus(); got != domain.StatusNew {
		t.Errorf("lokal durum %q olmalı, %q oldu", domain.StatusNew, got)
	}
}

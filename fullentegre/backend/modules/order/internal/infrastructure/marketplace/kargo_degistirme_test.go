// ROL:     DRIVEN ADAPTER
//          Taşıyıcı değiştirmenin testleri. Ağırlık HATA
//          SINIFLANDIRMASINDA: "firma kabul edilmedi" ile "çok sık
//          denediniz" karışırsa kullanıcı yanlış şeyi yapıyor.
// KALIP:   -

package marketplace

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"fullentegre/modules/order/internal/application"
	"fullentegre/modules/order/internal/domain"
	"fullentegre/pkg/apperr"
)

func carrierPackage(t *testing.T, mp domain.Marketplace, pkgNo, carrier string) (*domain.Order, *domain.Package) {
	t.Helper()
	o, err := domain.NewOrder("o1", "satici-1", domain.ChannelMarketplace,
		mp, "SIP-1", domain.Customer{FullName: "Ali"}, testWindow().Until)
	if err != nil {
		t.Fatalf("sipariş kurulamadı: %v", err)
	}
	l, _ := domain.NewOrderLine("L1", "Ürün", "B1", "S1", 1, 10000, "TRY", "")
	p, err := domain.NewPackage("p1", o.ID(), domain.StatusReadyToShip,
		[]domain.OrderLine{l})
	if err != nil {
		t.Fatalf("paket kurulamadı: %v", err)
	}
	p.AssignCargo(pkgNo, "KRG-1", carrier, "TRK-1")
	_ = o.AddPackage(p)
	return o, p
}

// TRENDYOL 409 + RTE003 = SOĞUMA SÜRESİ, red değil.
//
// Trendyol bekleme süresini 429 ile değil 409 + RTE003 ile bildiriyor.
// Durum koduna bakmak yetmiyor: diğer 409'lar "bu firma kabul edilmedi"
// demek ve kullanıcı BAŞKA FİRMA seçmeli, beklememeli.
func TestTrendyolReportsCooldownSeparately(t *testing.T) {
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"errors":[{"code":"RTE003",` +
			`"message":"You have recently made partner change."}]}`))
	})

	ty := NewTrendyol(c)
	ty.SetBaseURL(s.URL)
	o, p := carrierPackage(t, domain.Trendyol, "9900000001", "Trendyol Express")

	err := ty.ChangeCarrier(context.Background(), tyCreds(), o, p,
		application.CargoCarrier{Code: "SURATMP", Name: "Sürat Kargo"})
	if err == nil {
		t.Fatal("soğuma süresi hatası dönmeliydi")
	}
	if code := apperr.CodeOf(err); code != changeTooSoonCode {
		t.Errorf("hata kodu %q olmalı, %q geldi; kullanıcı beklemesi "+
			"gerekirken firma değiştirir", changeTooSoonCode, code)
	}
	message := apperr.MessageOf(err)
	if !strings.Contains(message, "5 dakika") {
		t.Errorf("mesaj bekleme süresini söylemeli: %q", message)
	}
}

// Diğer 409'lar RED: kullanıcı başka firma seçmeli.
func TestTrendyolReportsRejectionSeparately(t *testing.T) {
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"errors":[{"code":"CPE002",` +
			`"message":"Cargo provider cannot be changed for this order"}]}`))
	})

	ty := NewTrendyol(c)
	ty.SetBaseURL(s.URL)
	o, p := carrierPackage(t, domain.Trendyol, "9900000001", "Trendyol Express")

	err := ty.ChangeCarrier(context.Background(), tyCreds(), o, p,
		application.CargoCarrier{Code: "SURATMP", Name: "Sürat Kargo"})
	if err == nil {
		t.Fatal("red hatası dönmeliydi")
	}
	if code := apperr.CodeOf(err); code != carrierRejectedCode {
		t.Errorf("hata kodu %q olmalı, %q geldi", carrierRejectedCode, code)
	}
	if message := apperr.MessageOf(err); !strings.Contains(message, "Trendyol") {
		t.Errorf("mesaj hangi pazaryerinin reddettiğini söylemeli: %q", message)
	}
}

// Başarılı değişiklikte hata dönmüyor ve doğru uç çağrılıyor.
func TestTrendyolChangesCarrier(t *testing.T) {
	var path, body string
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		b := make([]byte, r.ContentLength)
		_, _ = r.Body.Read(b)
		body = string(b)
		w.WriteHeader(http.StatusOK)
	})

	ty := NewTrendyol(c)
	ty.SetBaseURL(s.URL)
	o, p := carrierPackage(t, domain.Trendyol, "9900000001", "Trendyol Express")

	if err := ty.ChangeCarrier(context.Background(), tyCreds(), o, p,
		application.CargoCarrier{Code: "SURATMP", Name: "Sürat Kargo"}); err != nil {
		t.Fatalf("değiştirme hatası: %v", err)
	}
	if !strings.HasSuffix(path, "/shipment-packages/9900000001/cargo-providers") {
		t.Errorf("yanlış uç: %s", path)
	}
	if !strings.Contains(body, `"cargoProvider"`) || !strings.Contains(body, "SURATMP") {
		t.Errorf("gövde cargoProvider taşımalı: %s", body)
	}
}

// MEVCUT FİRMA LİSTEDE İŞARETLENİYOR.
//
// Trendyol çekme yanıtında "Sürat Kargo Marketplace" gibi son ekli adlar
// döndürüyor; tam eşleşme arayınca hiçbir firma mevcut işaretlenmiyordu
// ve kullanıcı aynı firmayı seçip soğuma süresini boşa harcıyordu.
func TestTrendyolMarksCurrentCarrierInList(t *testing.T) {
	ty := NewTrendyol(directClient{})
	o, p := carrierPackage(t, domain.Trendyol, "1", "Sürat Kargo Marketplace")

	list, err := ty.AvailableCarriers(context.Background(), tyCreds(), o, p)
	if err != nil {
		t.Fatalf("listeleme hatası: %v", err)
	}

	var current int
	for _, c := range list {
		if c.Current {
			current++
			if c.Code != "SURATMP" {
				t.Errorf("yanlış firma mevcut işaretlendi: %s", c.Code)
			}
		}
	}
	if current != 1 {
		t.Errorf("tam bir firma mevcut işaretlenmeli, %d işaretlendi", current)
	}
}

// Trendyol Express listede olmalı: ürün arama ucu onu çoğu hesapta
// döndürmüyor, kullanıcı en çok onu arıyor.
func TestTrendyolExpressIsInCarrierList(t *testing.T) {
	ty := NewTrendyol(directClient{})
	o, p := carrierPackage(t, domain.Trendyol, "1", "Aras Kargo")

	list, _ := ty.AvailableCarriers(context.Background(), tyCreds(), o, p)
	for _, c := range list {
		if c.Code == "TEXMP" {
			return
		}
	}
	t.Error("TEXMP (Trendyol Express) listede olmalı")
}

// HEPSİBURADA LİSTEYİ PAZARYERİNDEN ALIYOR; uydurmuyor.
func TestHepsiburadaFetchesCarriersFromMarketplace(t *testing.T) {
	var path string
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		_, _ = w.Write([]byte(`[{"shortName":"ARAS","name":"Aras Kargo"},
			{"shortName":"SURAT","name":"Sürat Kargo"}]`))
	})

	hb := NewHepsiburada(c)
	hb.SetBaseURL(s.URL)
	o, p := carrierPackage(t, domain.Hepsiburada, "PK-1", "Aras Kargo")

	list, err := hb.AvailableCarriers(context.Background(), hbCreds(), o, p)
	if err != nil {
		t.Fatalf("listeleme hatası: %v", err)
	}
	if !strings.HasSuffix(path, "/packagenumber/PK-1/changablecargocompanies") {
		t.Errorf("yanlış uç: %s", path)
	}
	if len(list) != 2 {
		t.Fatalf("iki firma beklenir, %d geldi", len(list))
	}
	if !list[0].Current {
		t.Error("paketin mevcut firması işaretlenmeli")
	}
}

// Hepsiburada 409: statü uygun değil → RED (bekleme değil).
func TestHepsiburadaReportsRejection(t *testing.T) {
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusConflict)
	})

	hb := NewHepsiburada(c)
	hb.SetBaseURL(s.URL)
	o, p := carrierPackage(t, domain.Hepsiburada, "PK-1", "Aras Kargo")

	err := hb.ChangeCarrier(context.Background(), hbCreds(), o, p,
		application.CargoCarrier{Code: "SURAT", Name: "Sürat Kargo"})
	if code := apperr.CodeOf(err); code != carrierRejectedCode {
		t.Errorf("409 red olmalı, %q geldi", code)
	}
}

// Ağa ulaşılamazsa AYRI mesaj: kullanıcı ne firma değiştirmeli ne de
// belirli bir süre beklemeli.
func TestReportsNetworkFailureSeparately(t *testing.T) {
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {})
	s.Close() // sunucu kapalı: bağlantı kurulamayacak

	ty := NewTrendyol(c)
	ty.SetBaseURL(s.URL)
	o, p := carrierPackage(t, domain.Trendyol, "1", "Aras Kargo")

	err := ty.ChangeCarrier(context.Background(), tyCreds(), o, p,
		application.CargoCarrier{Code: "SURATMP"})
	if code := apperr.CodeOf(err); code != unreachableCode {
		t.Errorf("ulaşılamadı kodu beklenir, %q geldi", code)
	}
}

// N11 BU PORTU UYGULAMIYOR. Orada kargo firması ayrı bir işlem değil.
func TestN11DoesNotImplementCarrierChange(t *testing.T) {
	var n any = NewN11(directClient{})
	if _, ok := n.(application.CargoCarrierChanger); ok {
		t.Error("N11 taşıyıcı değiştirme portunu uygulamamalı; orada kargo " +
			"firması toplama talebinin bir alanı, ayrı işlem değil")
	}
	if NewN11(directClient{}).Capabilities().CarrierChangeSupported {
		t.Error("N11 beyanında taşıyıcı değiştirme kapalı olmalı")
	}
}

// Üç pazaryeri portu uyguluyor ve beyanları açık.
func TestThreeMarketplacesSupportCarrierChange(t *testing.T) {
	for _, c := range []application.Capabilities{
		NewTrendyol(directClient{}).Capabilities(),
		NewHepsiburada(directClient{}).Capabilities(),
		NewPazarama(directClient{}).Capabilities(),
	} {
		if !c.CarrierChangeSupported {
			t.Errorf("%s beyanında taşıyıcı değiştirme açık olmalı", c.Marketplace)
		}
		if len(c.CarrierChangeStatuses) == 0 {
			t.Errorf("%s hangi durumlarda değiştirilebileceğini söylemeli",
				c.Marketplace)
		}
		// Kargodaki paketin taşıyıcısı değiştirilemez: paket çoktan o firmada.
		for _, s := range c.CarrierChangeStatuses {
			if s == domain.StatusInTransit || s == domain.StatusDelivered {
				t.Errorf("%s: %v durumunda taşıyıcı değiştirilmemeli",
					c.Marketplace, s)
			}
		}
	}
}

// --- Hepsiburada: iki ayrı servis ---

// carrierPackageWithoutNumber, paket numarası OLMAYAN paket kurar (Hepsiburada'da
// paketlenmemiş sipariş böyle).
func carrierPackageWithoutNumber(t *testing.T, lineID string) (*domain.Order, *domain.Package) {
	t.Helper()
	o, _ := domain.NewOrder("o1", "satici-1", domain.ChannelMarketplace,
		domain.Hepsiburada, "SIP-1", domain.Customer{FullName: "Ali"},
		testWindow().Until)
	l, _ := domain.NewOrderLine(lineID, "Ürün", "B1", "S1", 1, 10000, "TRY", "")
	p, _ := domain.NewPackage("p1", o.ID(), domain.StatusNew, []domain.OrderLine{l})
	// AssignCargo ÇAĞRILMIYOR: paket henüz Hepsiburada'da yok.
	_ = o.AddPackage(p)
	return o, p
}

// PAKETLENMEMİŞ SİPARİŞTE KALEM UCU KULLANILIYOR.
//
// Hepsiburada'da paket ancak paketleme yapıldıktan sonra var oluyor.
// Paketlenmemiş siparişin paket numarası yok — ama kargo firması yine
// değiştirilebiliyor, bu kez KALEM kimliğiyle.
//
// Canlıda bu eksikti: "paketin Hepsiburada paket numarası yok" hatası
// veriyordu, oysa Hepsiburada o siparişte değişikliğe izin veriyor.
func TestHepsiburadaUsesLineEndpointForUnpackedOrder(t *testing.T) {
	var path string
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		_, _ = w.Write([]byte(`[{"shortName":"YK","name":"Yurtiçi Kargo"}]`))
	})

	hb := NewHepsiburada(c)
	hb.SetBaseURL(s.URL)
	o, p := carrierPackageWithoutNumber(t, "LI-777")

	list, err := hb.AvailableCarriers(context.Background(), hbCreds(), o, p)
	if err != nil {
		t.Fatalf("paketlenmemiş siparişte de liste alınabilmeli: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("bir firma beklenir, %d geldi", len(list))
	}
	if !strings.Contains(path, "/delivery/changeablecargocompanies/") ||
		!strings.Contains(path, "/orderlineid/LI-777") {
		t.Errorf("kalem ucu kullanılmalı, %s çağrıldı", path)
	}
}

func TestHepsiburadaChangesCarrierViaLineEndpoint(t *testing.T) {
	var path string
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		w.WriteHeader(http.StatusNoContent)
	})

	hb := NewHepsiburada(c)
	hb.SetBaseURL(s.URL)
	o, p := carrierPackageWithoutNumber(t, "LI-777")

	if err := hb.ChangeCarrier(context.Background(), hbCreds(), o, p,
		application.CargoCarrier{Code: "YK", Name: "Yurtiçi Kargo"}); err != nil {
		t.Fatalf("paketlenmemiş siparişte de değiştirilebilmeli: %v", err)
	}
	if !strings.Contains(path, "/lineitems/") ||
		!strings.Contains(path, "/orderlineid/LI-777/cargocompany") {
		t.Errorf("kalem değiştirme ucu kullanılmalı, %s çağrıldı", path)
	}
}

// Paketlenmiş siparişte PAKET ucu kullanılıyor.
func TestHepsiburadaUsesPackageEndpointForPackedOrder(t *testing.T) {
	var path string
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		w.WriteHeader(http.StatusNoContent)
	})

	hb := NewHepsiburada(c)
	hb.SetBaseURL(s.URL)
	o, p := carrierPackage(t, domain.Hepsiburada, "PK-500", "Aras Kargo")

	if err := hb.ChangeCarrier(context.Background(), hbCreds(), o, p,
		application.CargoCarrier{Code: "YK"}); err != nil {
		t.Fatalf("değiştirme hatası: %v", err)
	}
	if !strings.Contains(path, "/packagenumber/PK-500/changecargocompany") {
		t.Errorf("paket ucu kullanılmalı, %s çağrıldı", path)
	}
}

// Ne paket numarası ne kalem kimliği varsa AÇIK HATA.
//
// Böyle bir paket pazaryerinde eşleştirilemez; sessizce yanlış uca
// istek atmaktansa kullanıcıya söylenmeli.
func TestHepsiburadaReturnsErrorWithoutAnyIdentifier(t *testing.T) {
	hb := NewHepsiburada(directClient{})
	o, _ := domain.NewOrder("o1", "satici-1", domain.ChannelMarketplace,
		domain.Hepsiburada, "SIP-1", domain.Customer{}, testWindow().Until)
	// Kalem kimliği BOŞ: ne paket numarası ne kalem kimliği var.
	l, _ := domain.NewOrderLine("", "Ürün", "B1", "S1", 1, 100, "TRY", "")
	p, _ := domain.NewPackage("p1", o.ID(), domain.StatusNew, []domain.OrderLine{l})
	_ = o.AddPackage(p)

	_, err := hb.AvailableCarriers(context.Background(), hbCreds(), o, p)
	if err == nil {
		t.Fatal("kimliksiz pakette hata dönmeliydi")
	}
	if !strings.Contains(apperr.MessageOf(err), "kalem kimliği") {
		t.Errorf("hata sebebini söylemeli: %q", apperr.MessageOf(err))
	}
}

// --- Pazarama: paket numarası yenileniyor ---

// PAZARAMA PAKET NUMARASINI DEĞİŞTİRİYOR.
//
// Belge: "tekrar istek atıldığında paket numarası güncellenir ve önceki
// numara silinerek işlem sağlanmış olur." Trendyol ve Hepsiburada'da
// numara sabit; Pazarama tek istisna.
//
// Yeni numara okunup yazılmazsa bizim kaydımız ölü bir numarayla kalır
// ve sonraki işlemler eşleşmez.
func TestPazaramaWritesNewPackageNumber(t *testing.T) {
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"customerAddress":"x",
			"shipmentPackageDtos":[{"packageNumber":"9900000002",
			"cargoCompanyName":"MNG","cargoCompanyId":"abc"}]}}`))
	})

	pz := NewPazarama(c)
	pz.SetBaseURL(s.URL)
	o, p := carrierPackage(t, domain.Pazarama, "ESKI-123", "Sürat Kargo")

	if err := pz.ChangeCarrier(context.Background(),
		map[string]string{"client_id": "c", "client_secret": "s"},
		o, p, application.CargoCarrier{Code: "abc", Name: "MNG"}); err != nil {
		t.Fatalf("değiştirme hatası: %v", err)
	}

	if p.MarketplacePackageID() != "9900000002" {
		t.Errorf("yeni paket numarası yazılmalı, %q kaldı",
			p.MarketplacePackageID())
	}
}

// Yanıt numara vermezse var olan korunuyor.
func TestPazaramaKeepsPackageNumberWhenResponseOmitsIt(t *testing.T) {
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"shipmentPackageDtos":[]}}`))
	})

	pz := NewPazarama(c)
	pz.SetBaseURL(s.URL)
	o, p := carrierPackage(t, domain.Pazarama, "ESKI-123", "Sürat Kargo")

	if err := pz.ChangeCarrier(context.Background(),
		map[string]string{"client_id": "c", "client_secret": "s"},
		o, p, application.CargoCarrier{Code: "abc"}); err != nil {
		t.Fatalf("değiştirme hatası: %v", err)
	}
	if p.MarketplacePackageID() != "ESKI-123" {
		t.Errorf("numara gelmediyse eski korunmalı, %q oldu",
			p.MarketplacePackageID())
	}
}

// --- Hepsiburada: kargo firması paketlenmeden önce de belli ---

// KARGO FİRMASI İLE KARGO KODU AYRI ŞEYLER.
//
// Hepsiburada firmayı sipariş düşer düşmez atıyor; kod ancak paketlenince
// oluşuyor. Firma okunmazsa panelde taşıyıcı sütunu boş kalıyor ve kargo
// değiştirme kutusu "henüz atanmamış" diye açılıyor — oysa pazaryerinde
// yazılı.
func TestHepsiburadaReadsCarrierBeforePacking(t *testing.T) {
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/packages/") {
			_, _ = w.Write([]byte(`[]`))
			return
		}
		// ALAN ADLARI BELGEDEN: cargoCompanyModel.name / .shortName
		_, _ = w.Write([]byte(`{"items":[{
			"id":"LI-1","orderNumber":"SIP-1","orderDate":"2026-03-01T10:00:00",
			"status":"Open","quantity":1,
			"unitPrice":{"amount":100,"currency":"TRY"},
			"merchantSKU":"SKU-1","name":"Ürün","customerName":"Ali",
			"cargoCompanyModel":{"id":1,"name":"Sürat Kargo","shortName":"SURAT"},
			"shippingAddress":{"city":"İstanbul"}}]}`))
	})

	hb := NewHepsiburada(c)
	hb.SetBaseURL(s.URL)

	res, err := hb.Fetch(context.Background(), "satici-1", hbCreds(), testWindow())
	if err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}
	if len(res.Orders) != 1 {
		t.Fatalf("bir sipariş beklenir, %d geldi", len(res.Orders))
	}

	p := res.Orders[0].Packages()[0]
	if p.CargoCarrier() != "Sürat Kargo" {
		t.Errorf("paketlenmemiş siparişte de kargo firması okunmalı, %q geldi",
			p.CargoCarrier())
	}
	// KARGO KODU HÂLÂ BOŞ: o ancak paketlenince oluşuyor. İkisi ayrı şey.
	if p.CargoCode() != "" {
		t.Errorf("paketlenmeden kargo kodu olmamalı, %q geldi", p.CargoCode())
	}
}

// Model gelmezse düz ad alanı yedek.
func TestHepsiburadaFallsBackToPlainCarrierName(t *testing.T) {
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/packages/") {
			_, _ = w.Write([]byte(`[]`))
			return
		}
		_, _ = w.Write([]byte(`{"items":[{
			"id":"LI-1","orderNumber":"SIP-1","orderDate":"2026-03-01T10:00:00",
			"status":"Open","quantity":1,
			"unitPrice":{"amount":100,"currency":"TRY"},
			"merchantSKU":"S","name":"Ürün","customerName":"Ali",
			"cargoCompany":"Aras Kargo",
			"shippingAddress":{"city":"İstanbul"}}]}`))
	})

	hb := NewHepsiburada(c)
	hb.SetBaseURL(s.URL)
	res, _ := hb.Fetch(context.Background(), "satici-1", hbCreds(), testWindow())
	if len(res.Orders) == 0 {
		t.Fatal("sipariş gelmedi")
	}
	if got := res.Orders[0].Packages()[0].CargoCarrier(); got != "Aras Kargo" {
		t.Errorf("model yoksa düz ad kullanılmalı, %q geldi", got)
	}
}

// --- N11'de kargo firması değiştirme ucu YOK ---

// N11'in TESLİMAT UCU YÜZEYİNİN TAMAMI belgede şu: listeleme, bölme,
// birleştirme, toplama talebi. Kargo firması değiştirme servisi yok.
//
// Üç kaynaktan doğrulandı: kendi belgelerimiz, eski üretim sistemi (o da
// N11 için uygulamamış) ve resmi kaynak araması.
//
// Bu test kararın sessizce değişmesini engelliyor: biri N11'e bu portu
// eklerse, önce ucun gerçekten var olduğunu belgelemek zorunda kalacak.
func TestN11HasNoCarrierChangeEndpoint(t *testing.T) {
	caps := NewN11(directClient{}).Capabilities()

	if caps.CarrierChangeSupported {
		t.Error("N11'de kargo firması değiştirme ucu yok; beyan açılmışsa " +
			"önce ucun belgesi bulunmalı")
	}
	if len(caps.CarrierChangeStatuses) != 0 {
		t.Error("desteklenmeyen işlemin durum listesi boş olmalı")
	}

	var n any = NewN11(directClient{})
	if _, ok := n.(application.CargoCarrierChanger); ok {
		t.Error("N11 portu uygulamamalı: kargo firması orada toplama " +
			"talebinin bir alanı, ayrı işlem değil")
	}
}

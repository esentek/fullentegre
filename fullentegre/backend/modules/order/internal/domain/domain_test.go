// ROL:     DOMAIN
//          Sipariş aggregate'inin birim testleri (ADR-0029, 1. seviye).
// KALIP:   -

package domain_test

import (
	"testing"
	"time"

	"fullentegre/modules/order/internal/domain"
	"fullentegre/pkg/apperr"
)

func line(t *testing.T, adet int, fiyat int64) domain.OrderLine {
	t.Helper()
	l, err := domain.NewOrderLine("l1", "Ürün", "BRK", "SKU", adet, fiyat, "TRY", "")
	if err != nil {
		t.Fatalf("kalem kurulamadı: %v", err)
	}
	return l
}

func pkg(t *testing.T, id string, status domain.LocalStatus) *domain.Package {
	t.Helper()
	p, err := domain.NewPackage(domain.PackageID(id), "o1", status,
		[]domain.OrderLine{line(t, 1, 10000)})
	if err != nil {
		t.Fatalf("paket kurulamadı: %v", err)
	}
	return p
}

// --- Kanal ---

func TestKanalGecerliligi(t *testing.T) {
	for _, c := range []domain.Channel{
		domain.ChannelMarketplace, domain.ChannelWebsite,
		domain.ChannelWholesale, domain.ChannelRetail,
	} {
		if !c.Valid() {
			t.Errorf("%s geçerli sayılmalı", c)
		}
	}
	if domain.Channel("telepati").Valid() {
		t.Error("tanımsız kanal geçerli sayıldı")
	}
}

// Çekilen kanalda pazaryeri durumu ve senkron turu var; bizde doğan kanalda
// yok. Ayrım bu metoda bakılarak yapılıyor.
func TestCekilenKanallar(t *testing.T) {
	if !domain.ChannelMarketplace.Fetched() || !domain.ChannelWebsite.Fetched() {
		t.Error("pazaryeri ve web sitesi çekilen kanallar olmalı")
	}
	if domain.ChannelWholesale.Fetched() || domain.ChannelRetail.Fetched() {
		t.Error("toptan ve perakende siparişi bizde doğar, çekilmez")
	}
}

// --- Lokal durum ---

func TestAcikDurumlar(t *testing.T) {
	acik := []domain.LocalStatus{
		domain.StatusNew, domain.StatusReadyToShip, domain.StatusInTransit,
	}
	for _, s := range acik {
		if !s.Open() {
			t.Errorf("%s açık sayılmalı; kapalı sayılırsa senkron turu onu sormayı bırakır", s)
		}
	}
	kapali := []domain.LocalStatus{
		domain.StatusDelivered, domain.StatusCancelled, domain.StatusReturned,
	}
	for _, s := range kapali {
		if s.Open() {
			t.Errorf("%s kapalı sayılmalı", s)
		}
	}
}

func TestGonderilmeyiBekleyen(t *testing.T) {
	if !domain.StatusNew.PendingShipment() || !domain.StatusReadyToShip.PendingShipment() {
		t.Error("yeni ve gönderime hazır, gönderilmeyi bekleyen sayılmalı")
	}
	if domain.StatusInTransit.PendingShipment() {
		t.Error("kargodaki paket gönderilmeyi beklemiyor")
	}
}

func TestDurumGecisleri(t *testing.T) {
	durumlar := []struct {
		ad       string
		from, to domain.LocalStatus
		izinli   bool
	}{
		{"yeni -> gönderime hazır", domain.StatusNew, domain.StatusReadyToShip, true},
		{"gönderime hazır -> yeni (bozma)", domain.StatusReadyToShip, domain.StatusNew, true},
		{"yeni -> kargoda", domain.StatusNew, domain.StatusInTransit, true},
		{"kargoda -> teslim", domain.StatusInTransit, domain.StatusDelivered, true},
		{"teslim -> iade", domain.StatusDelivered, domain.StatusReturned, true},
		{"kargoda -> yeni", domain.StatusInTransit, domain.StatusNew, false},
		{"kargoda -> gönderime hazır", domain.StatusInTransit, domain.StatusReadyToShip, false},
		{"teslim -> kargoda", domain.StatusDelivered, domain.StatusInTransit, false},
		{"iptal -> yeni", domain.StatusCancelled, domain.StatusNew, false},
		{"iade -> teslim", domain.StatusReturned, domain.StatusDelivered, false},
	}
	for _, d := range durumlar {
		t.Run(d.ad, func(t *testing.T) {
			if got := d.from.CanTransitionTo(d.to); got != d.izinli {
				t.Errorf("%s -> %s: %v beklendi, %v geldi", d.from, d.to, d.izinli, got)
			}
		})
	}
}

// Senkron turu aynı durumu tekrar yazabiliyor; bu zararsız olmalı
// (ADR-0019: tekrar işlemek zararsız).
func TestAyniDurumaGecisSerbest(t *testing.T) {
	if !domain.StatusDelivered.CanTransitionTo(domain.StatusDelivered) {
		t.Error("aynı durumun yeniden yazılması reddedilmemeli")
	}
}

// --- Kalem ---

func TestKalemToplami(t *testing.T) {
	l := line(t, 3, 12550)
	if l.Total() != 37650 {
		t.Errorf("37650 beklendi, %d geldi", l.Total())
	}
}

func TestKalemGecersizAdet(t *testing.T) {
	if _, err := domain.NewOrderLine("l", "Ü", "", "", 0, 100, "TRY", ""); !apperr.IsInvalid(err) {
		t.Errorf("sıfır adet reddedilmeli: %v", err)
	}
}

// --- Paket ---

func TestPaketKalemsizKurulamaz(t *testing.T) {
	_, err := domain.NewPackage("p1", "o1", domain.StatusNew, nil)
	if !apperr.IsInvalid(err) {
		t.Errorf("kalemsiz paket reddedilmeli: %v", err)
	}
}

func TestPaketToplami(t *testing.T) {
	p, _ := domain.NewPackage("p1", "o1", domain.StatusNew,
		[]domain.OrderLine{line(t, 2, 10000), line(t, 1, 5500)})
	if p.Total() != 25500 {
		t.Errorf("25500 beklendi, %d geldi", p.Total())
	}
}

func TestPaketHazirlanirVeBozulur(t *testing.T) {
	p := pkg(t, "p1", domain.StatusNew)

	if err := p.MarkReadyToShip(); err != nil {
		t.Fatalf("hazırlanamadı: %v", err)
	}
	if p.LocalStatus() != domain.StatusReadyToShip {
		t.Fatal("durum gönderime hazır olmalı")
	}

	if err := p.Unpack(); err != nil {
		t.Fatalf("bozulamadı: %v", err)
	}
	if p.LocalStatus() != domain.StatusNew {
		t.Error("bozulan paket yeni durumuna dönmeli")
	}
}

func TestHazirPaketTekrarHazirlanmaz(t *testing.T) {
	p := pkg(t, "p1", domain.StatusReadyToShip)
	if !apperr.IsInvalid(p.MarkReadyToShip()) {
		t.Error("zaten hazır olan paket yeniden hazırlanmamalı")
	}
}

func TestKargodakiPaketHazirlanmaz(t *testing.T) {
	p := pkg(t, "p1", domain.StatusInTransit)
	if !apperr.IsInvalid(p.MarkReadyToShip()) {
		t.Error("kargodaki paket gönderime hazır yapılmamalı")
	}
}

func TestHazirOlmayanPaketBozulmaz(t *testing.T) {
	p := pkg(t, "p1", domain.StatusNew)
	if !apperr.IsInvalid(p.Unpack()) {
		t.Error("yeni durumdaki paket bozulamaz")
	}
}

// --- Senkron ---

// Pazaryeri "paketlendi" dese bile ürün hâlâ rafta olabilir. Gönderime hazır
// BİZİM kaydımız; pazaryeri onu bize veremez.
func TestPazaryeriGonderimeHaziriVeremez(t *testing.T) {
	p := pkg(t, "p1", domain.StatusNew)
	p.SyncFromMarketplace("Packaged", domain.StatusReadyToShip, false)
	if p.LocalStatus() != domain.StatusNew {
		t.Error("pazaryeri bizi gönderime hazıra taşıyamamalı")
	}
	if p.ChannelStatus() != "Packaged" {
		t.Error("ham pazaryeri durumu saklanmalı")
	}
}

// Bildirim yapılan pazaryerinde (bağlı) pazaryeri hazırlığı geri alırsa biz de
// geri alırız.
func TestBagliPazaryeriHazirligiGeriAlir(t *testing.T) {
	p := pkg(t, "p1", domain.StatusReadyToShip)
	p.SyncFromMarketplace("Unpacked", domain.StatusNew, true)
	if p.LocalStatus() != domain.StatusNew {
		t.Error("bağlı pazaryerinde bozulan paket yeniye dönmeli")
	}
}

// Bildirim yapılmayan pazaryerinde (bağımsız) kendi kaydımızı koruruz.
func TestBagimsizPazaryeriHazirligiBozmaz(t *testing.T) {
	p := pkg(t, "p1", domain.StatusReadyToShip)
	p.SyncFromMarketplace("Created", domain.StatusNew, false)
	if p.LocalStatus() != domain.StatusReadyToShip {
		t.Error("bağımsız pazaryerinde hazırlık kaydımız korunmalı")
	}
	if p.ChannelStatus() != "Created" {
		t.Error("ham durum yine de güncellenmeli")
	}
}

func TestTanimadigimizDurumBilgiKaybettirmez(t *testing.T) {
	p := pkg(t, "p1", domain.StatusNew)
	p.SyncFromMarketplace("BilinmeyenSey", domain.LocalStatus("???"), false)
	if p.ChannelStatus() != "BilinmeyenSey" {
		t.Error("tanımadığımız durum olduğu gibi saklanmalı")
	}
	if p.LocalStatus() != domain.StatusNew {
		t.Error("tanımadığımız durum lokal durumu bozmamalı")
	}
}

func TestKargoyaVerilmeyeHazirPaketIlerler(t *testing.T) {
	p := pkg(t, "p1", domain.StatusReadyToShip)
	p.SyncFromMarketplace("Shipped", domain.StatusInTransit, true)
	if p.LocalStatus() != domain.StatusInTransit {
		t.Error("pazaryeri kargoya verdiyse kargoda durumuna geçilmeli")
	}
}

// --- Kargo bilgisi ---

func TestKargoBilgisiAtanirVeSilinir(t *testing.T) {
	p := pkg(t, "p1", domain.StatusNew)
	p.AssignCargo("PKT-1", "KRG-9", "Sürat", "TRK-5")

	if p.MarketplacePackageID() != "PKT-1" || p.CargoCode() != "KRG-9" {
		t.Error("paket ve kargo bilgisi atanmadı")
	}

	p.ClearCargo()
	if p.CargoCode() != "" || p.TrackingNo() != "" {
		t.Error("bozulan pakette kargo kodu silinmeli")
	}
	if p.MarketplacePackageID() != "PKT-1" {
		t.Error("paket numarası kargo kodu ile birlikte silinmemeli")
	}
}

// Hepsiburada'da paket hazırlanmadan önce pazaryerinde yoktur; kayıt paket
// numarası ve kargo kodu olmadan da var olabilmeli.
func TestPaketPazaryerindeOlmadanVarOlabilir(t *testing.T) {
	p := pkg(t, "p1", domain.StatusNew)
	if p.MarketplacePackageID() != "" || p.CargoCode() != "" {
		t.Error("yeni paket, pazaryeri karşılığı olmadan kurulabilmeli")
	}
}

// --- Termin ---

func TestTerminGecmesi(t *testing.T) {
	p := pkg(t, "p1", domain.StatusNew)
	son := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	p.SetDispatchDeadline(son)

	if p.Overdue(son.Add(-time.Hour)) {
		t.Error("termin dolmadan geçmiş sayılmamalı")
	}
	if !p.Overdue(son.Add(time.Hour)) {
		t.Error("termin geçtikten sonra geçmiş sayılmalı")
	}
}

func TestTerminYoksaGecmisSayilmaz(t *testing.T) {
	p := pkg(t, "p1", domain.StatusNew)
	if p.Overdue(time.Now()) {
		t.Error("termini bilinmeyen paket geçmiş sayılmamalı")
	}
}

// --- Sipariş ---

func TestSiparisKurulur(t *testing.T) {
	o, err := domain.NewOrder("o1", "s1", domain.ChannelMarketplace,
		domain.Trendyol, "SIP-1", domain.Customer{FullName: "Ali"}, time.Now().UTC())
	if err != nil {
		t.Fatalf("sipariş kurulamadı: %v", err)
	}
	if o.Channel() != domain.ChannelMarketplace {
		t.Error("kanal taşınmadı")
	}
}

func TestCekilenKanaldaPazaryeriZorunlu(t *testing.T) {
	_, err := domain.NewOrder("o1", "s1", domain.ChannelMarketplace,
		"", "SIP-1", domain.Customer{}, time.Now())
	if !apperr.IsInvalid(err) {
		t.Errorf("pazaryerisiz çekilen sipariş reddedilmeli: %v", err)
	}
}

func TestBizdeDoganKanaldaPazaryeriGerekmez(t *testing.T) {
	_, err := domain.NewOrder("o1", "s1", domain.ChannelRetail,
		"", "", domain.Customer{}, time.Now())
	if err != nil {
		t.Errorf("dükkan satışı pazaryeri olmadan kurulabilmeli: %v", err)
	}
}

func TestSaticisizSiparisReddedilir(t *testing.T) {
	_, err := domain.NewOrder("o1", "", domain.ChannelMarketplace,
		domain.Trendyol, "SIP-1", domain.Customer{}, time.Now())
	if !apperr.IsInvalid(err) {
		t.Errorf("satıcısız sipariş reddedilmeli (kayıt sahipliği): %v", err)
	}
}

// Bölünmüş siparişin paketleri BİRBİRİNDEN BAĞIMSIZ ilerler. Önceki sistemde
// bir paketin kargoya verilmesi diğerini de sürüklüyordu.
func TestPaketlerBagimsizIlerler(t *testing.T) {
	o, _ := domain.NewOrder("o1", "s1", domain.ChannelMarketplace,
		domain.Trendyol, "SIP-1", domain.Customer{}, time.Now().UTC())

	p1 := pkg(t, "p1", domain.StatusNew)
	p2 := pkg(t, "p2", domain.StatusNew)
	if err := o.AddPackage(p1); err != nil {
		t.Fatalf("ilk paket eklenemedi: %v", err)
	}
	if err := o.AddPackage(p2); err != nil {
		t.Fatalf("ikinci paket eklenemedi: %v", err)
	}

	p1.SyncFromMarketplace("Shipped", domain.StatusInTransit, false)

	if p1.LocalStatus() != domain.StatusInTransit {
		t.Error("kargoya verilen paket ilerlemeliydi")
	}
	if p2.LocalStatus() != domain.StatusNew {
		t.Error("diğer paket yerinde kalmalıydı — paketler bağımsız ilerler")
	}
}

func TestAyniPaketIkiKezEklenmez(t *testing.T) {
	o, _ := domain.NewOrder("o1", "s1", domain.ChannelMarketplace,
		domain.Trendyol, "SIP-1", domain.Customer{}, time.Now())
	p := pkg(t, "p1", domain.StatusNew)
	_ = o.AddPackage(p)
	if o.AddPackage(p) == nil {
		t.Error("aynı paket iki kez eklenmemeli")
	}
}

func TestAcikPaketiOlanSiparis(t *testing.T) {
	o, _ := domain.NewOrder("o1", "s1", domain.ChannelMarketplace,
		domain.Trendyol, "SIP-1", domain.Customer{}, time.Now())
	_ = o.AddPackage(pkg(t, "p1", domain.StatusDelivered))

	if o.HasOpenPackage() {
		t.Error("yalnız teslim paketi olan sipariş kapalı sayılmalı")
	}

	_ = o.AddPackage(pkg(t, "p2", domain.StatusNew))
	if !o.HasOpenPackage() {
		t.Error("bir paketi bile açıksa sipariş takip edilmeye devam etmeli")
	}
}

func TestPaketBulunamadi(t *testing.T) {
	o, _ := domain.NewOrder("o1", "s1", domain.ChannelMarketplace,
		domain.Trendyol, "SIP-1", domain.Customer{}, time.Now())
	if _, err := o.FindPackage("yok"); !apperr.IsNotFound(err) {
		t.Errorf("olmayan paket için NotFound beklenir: %v", err)
	}
}

// --- Senkron turu ile kullanıcının hazırlık kaydı ---
//
// Çekme turu paketi sıfırdan kuruyor; elinde bizim defterimizdeki durum yok.
// NextLocalStatus iki girdiyi birleştiriyor: var olan kayıt ve pazaryerinin
// sözü. Buradaki kurallar bozulursa panel, kullanıcı "Paketi Hazırla"
// dedikten saniyeler sonra satırı Yeni'ye geri düşürür.
func TestSenkronHazirlikKaydiniKoruyor(t *testing.T) {
	testler := []struct {
		ad     string
		mevcut domain.LocalStatus
		view   domain.MarketplaceView
		beklen domain.LocalStatus
	}{
		{
			"bağımsız pazaryeri yeni derken hazırlık korunur",
			domain.StatusReadyToShip,
			domain.MarketplaceView{Target: domain.StatusNew, Coupled: false, Known: true},
			domain.StatusReadyToShip,
		},
		{
			"pazaryeri paketlemeyi geri aldıysa hazırlık da düşer",
			domain.StatusReadyToShip,
			domain.MarketplaceView{Target: domain.StatusNew, Coupled: true, Known: true},
			domain.StatusNew,
		},
		{
			"gönderime hazır bizim kaydımız; pazaryeri veremez",
			domain.StatusNew,
			domain.MarketplaceView{Target: domain.StatusReadyToShip, Known: true},
			domain.StatusNew,
		},
		{
			"kargoya verilme hazırlıktan ileri taşır",
			domain.StatusReadyToShip,
			domain.MarketplaceView{Target: domain.StatusInTransit, Known: true},
			domain.StatusInTransit,
		},
		{
			"tanınmayan ham durum lokale dokunmaz",
			domain.StatusReadyToShip,
			domain.MarketplaceView{Target: "", Known: true},
			domain.StatusReadyToShip,
		},
		{
			"kullanıcı komutuyla yazılan pakette senkron sözü yok",
			domain.StatusReadyToShip,
			domain.MarketplaceView{Target: domain.StatusNew, Coupled: true},
			domain.StatusReadyToShip,
		},
		{
			"kargodaki paket hazırlığa geri dönmez",
			domain.StatusInTransit,
			domain.MarketplaceView{Target: domain.StatusNew, Coupled: true, Known: true},
			domain.StatusInTransit,
		},
	}

	for _, tt := range testler {
		t.Run(tt.ad, func(t *testing.T) {
			got := domain.NextLocalStatus(tt.mevcut, tt.view)
			if got != tt.beklen {
				t.Errorf("%s -> %s beklendi, %s geldi", tt.mevcut, tt.beklen, got)
			}
		})
	}
}

// SyncFromMarketplace, pazaryerinin söylediğini pakete not ediyor: depo
// katmanı var olan kayda uygularken bu nota bakıyor.
func TestSyncPazaryerininSozunuNotEdiyor(t *testing.T) {
	l, _ := domain.NewOrderLine("ml-1", "Ürün", "", "SKU", 1, 1000, "TRY", "")
	p, err := domain.NewPackage("p-1", "o-1", domain.StatusNew, []domain.OrderLine{l})
	if err != nil {
		t.Fatalf("paket kurulamadı: %v", err)
	}

	if p.MarketplaceView().Known {
		t.Error("yeni kurulan pakette pazaryeri sözü olmamalı")
	}

	p.SyncFromMarketplace("Unpacked", domain.StatusNew, true)
	v := p.MarketplaceView()
	if !v.Known || v.Reported != "Unpacked" || !v.Coupled ||
		v.Target != domain.StatusNew {
		t.Errorf("pazaryerinin sözü olduğu gibi not edilmeli: %+v", v)
	}
	if p.ChannelStatus() != "Unpacked" {
		t.Errorf("ham durum saklanmalı: %q", p.ChannelStatus())
	}
}

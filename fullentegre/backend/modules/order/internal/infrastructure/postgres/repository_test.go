// ROL:     DRIVEN ADAPTER
//          Depo entegrasyon testleri. Gerçek PostgreSQL'e karşı koşar
//          (testcontainers); ADR-0029, 3. seviye.
// KALIP:   -

package postgres_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"fullentegre/modules/order"
	"fullentegre/modules/order/internal/application"
	"fullentegre/modules/order/internal/domain"
	"fullentegre/modules/order/internal/infrastructure/postgres"
	"fullentegre/pkg/apperr"
	"fullentegre/pkg/testdb"
)

const (
	satici1 = "00000000-0000-0000-0000-000000000901"
	satici2 = "00000000-0000-0000-0000-000000000902"
)

func id(n int) string { return fmt.Sprintf("00000000-0000-0000-0000-%012d", n) }

func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	return testdb.Start(t, order.Migrations()).Pool
}

func kalem(t *testing.T, ad string, adet int, fiyat int64) domain.OrderLine {
	t.Helper()
	l, err := domain.NewOrderLine("ml-1", ad, "BRK-1", "SKU-1", adet, fiyat, "TRY", "")
	if err != nil {
		t.Fatalf("kalem kurulamadı: %v", err)
	}
	return l
}

// siparis, tek paketli bir pazaryeri siparişi kurar.
func siparis(t *testing.T, oID, pID int, satici string, mp domain.Marketplace,
	no string, durum domain.LocalStatus) *domain.Order {
	t.Helper()

	o, err := domain.NewOrder(domain.OrderID(id(oID)), satici,
		domain.ChannelMarketplace, mp, no,
		domain.Customer{FullName: "Ali Veli", City: "İstanbul"},
		time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("sipariş kurulamadı: %v", err)
	}

	p, err := domain.NewPackage(domain.PackageID(id(pID)), o.ID(), durum,
		[]domain.OrderLine{kalem(t, "Ürün A", 2, 15000)})
	if err != nil {
		t.Fatalf("paket kurulamadı: %v", err)
	}
	if err := o.AddPackage(p); err != nil {
		t.Fatalf("paket eklenemedi: %v", err)
	}
	return o
}

func TestYazVeOku(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	o := siparis(t, 1, 10, satici1, domain.Trendyol, "SIP-1", domain.StatusNew)
	o.Packages()[0].AssignCargo("PKT-1", "KRG-1", "Sürat", "TRK-1")

	if err := repo.Upsert(ctx, o); err != nil {
		t.Fatalf("yazılamadı: %v", err)
	}

	found, err := repo.FindOrderByPackage(ctx, satici1, domain.PackageID(id(10)))
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if found.MarketplaceOrderNo() != "SIP-1" {
		t.Errorf("sipariş numarası yanlış: %s", found.MarketplaceOrderNo())
	}
	if len(found.Packages()) != 1 {
		t.Fatalf("1 paket beklendi, %d geldi", len(found.Packages()))
	}
	p := found.Packages()[0]
	if p.CargoCode() != "KRG-1" || p.MarketplacePackageID() != "PKT-1" {
		t.Error("kargo bilgisi okunamadı")
	}
	if len(p.Lines()) != 1 || p.Lines()[0].Quantity() != 2 {
		t.Error("kalemler okunamadı")
	}
	if p.Total() != 30000 {
		t.Errorf("toplam 30000 beklendi, %d geldi", p.Total())
	}
}

// Senaryo: senkron turu aynı siparişi tekrar tekrar getiriyor. İkinci yazma
// yeni kayıt üretmemeli (ADR-0019: tekrar işlemek zararsız).
func TestTekrarYazmaCogaltmiyor(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		o := siparis(t, 1, 10, satici1, domain.Trendyol, "SIP-1", domain.StatusNew)
		o.Packages()[0].AssignCargo("PKT-1", "KRG-1", "", "")
		if err := repo.Upsert(ctx, o); err != nil {
			t.Fatalf("%d. yazma başarısız: %v", i+1, err)
		}
	}

	var siparisSayisi, paketSayisi, kalemSayisi int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM orders.orders`).Scan(&siparisSayisi)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM orders.packages`).Scan(&paketSayisi)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM orders.order_lines`).Scan(&kalemSayisi)

	if siparisSayisi != 1 || paketSayisi != 1 || kalemSayisi != 1 {
		t.Errorf("çoğalma var: %d sipariş, %d paket, %d kalem",
			siparisSayisi, paketSayisi, kalemSayisi)
	}
}

// Senaryo: iki satıcının aynı pazaryerinde aynı sipariş numarası olabilir.
func TestFarkliSaticiAyniNumara(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	if err := repo.Upsert(ctx, siparis(t, 1, 10, satici1, domain.Trendyol, "SIP-1", domain.StatusNew)); err != nil {
		t.Fatalf("ilk satıcı yazılamadı: %v", err)
	}
	if err := repo.Upsert(ctx, siparis(t, 2, 11, satici2, domain.Trendyol, "SIP-1", domain.StatusNew)); err != nil {
		t.Fatalf("ikinci satıcı yazılamadı: %v", err)
	}

	var n int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM orders.orders`).Scan(&n)
	if n != 2 {
		t.Errorf("2 sipariş beklendi, %d geldi", n)
	}
}

// Senaryo: kayıt sahipliği (ADR-0036). Satıcı kimliği olmadan sorgu
// çalıştırılamaz ve başka satıcının kaydı görülemez.
func TestSaticiKimligiZorunlu(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	_ = repo.Upsert(ctx, siparis(t, 1, 10, satici1, domain.Trendyol, "SIP-1", domain.StatusNew))

	if _, err := repo.ListPackages(ctx, application.PackageFilter{}); !apperr.IsInvalid(err) {
		t.Errorf("satıcısız liste sorgusu reddedilmeli: %v", err)
	}
	if _, err := repo.FindOrderByPackage(ctx, "", domain.PackageID(id(10))); !apperr.IsInvalid(err) {
		t.Errorf("satıcısız tekil sorgu reddedilmeli: %v", err)
	}

	// Başka satıcının paketi görünmemeli.
	if _, err := repo.FindOrderByPackage(ctx, satici2, domain.PackageID(id(10))); !apperr.IsNotFound(err) {
		t.Errorf("başka satıcının paketi için NotFound beklenir: %v", err)
	}
}

// Senaryo: bölünmüş siparişin paketleri ayrı satırlar ve bağımsız durumlar.
func TestBolunmusSiparisAyriSatirlar(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	o := siparis(t, 1, 10, satici1, domain.Trendyol, "SIP-1", domain.StatusNew)
	o.Packages()[0].AssignCargo("PKT-A", "KRG-A", "", "")

	p2, _ := domain.NewPackage(domain.PackageID(id(11)), o.ID(), domain.StatusInTransit,
		[]domain.OrderLine{kalem(t, "Ürün B", 1, 5000)})
	p2.AssignCargo("PKT-B", "KRG-B", "", "")
	_ = o.AddPackage(p2)

	if err := repo.Upsert(ctx, o); err != nil {
		t.Fatalf("yazılamadı: %v", err)
	}

	found, err := repo.FindOrderByPackage(ctx, satici1, domain.PackageID(id(10)))
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if len(found.Packages()) != 2 {
		t.Fatalf("2 paket beklendi, %d geldi", len(found.Packages()))
	}

	durumlar := map[string]domain.LocalStatus{}
	for _, p := range found.Packages() {
		durumlar[p.MarketplacePackageID()] = p.LocalStatus()
	}
	if durumlar["PKT-A"] != domain.StatusNew {
		t.Error("ilk paket yeni kalmalıydı")
	}
	if durumlar["PKT-B"] != domain.StatusInTransit {
		t.Error("ikinci paket kargoda olmalıydı — paketler bağımsız ilerler")
	}
}

// Senaryo: Hepsiburada'da paket hazırlanmadan önce yok. Paket numarasız kayıt
// yazılıp sonra numara atanabilmeli, kayıt çoğalmamalı.
func TestPaketNumarasiSonradanAtaniyor(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	o := siparis(t, 1, 10, satici1, domain.Hepsiburada, "SIP-1", domain.StatusNew)
	if err := repo.Upsert(ctx, o); err != nil {
		t.Fatalf("numarasız paket yazılamadı: %v", err)
	}

	o2 := siparis(t, 1, 10, satici1, domain.Hepsiburada, "SIP-1", domain.StatusReadyToShip)
	o2.Packages()[0].AssignCargo("PKT-1", "KRG-1", "", "")
	if err := repo.Upsert(ctx, o2); err != nil {
		t.Fatalf("numara atanamadı: %v", err)
	}

	var n int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM orders.packages`).Scan(&n)
	if n != 1 {
		t.Errorf("paket çoğaldı: %d", n)
	}

	found, _ := repo.FindOrderByPackage(ctx, satici1, domain.PackageID(id(10)))
	p := found.Packages()[0]
	if p.MarketplacePackageID() != "PKT-1" {
		t.Error("paket numarası atanmadı")
	}
	if p.LocalStatus() != domain.StatusReadyToShip {
		t.Error("durum güncellenmedi")
	}
}

func TestSuzgecler(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	_ = repo.Upsert(ctx, siparis(t, 1, 10, satici1, domain.Trendyol, "SIP-1", domain.StatusNew))
	_ = repo.Upsert(ctx, siparis(t, 2, 11, satici1, domain.Hepsiburada, "SIP-2", domain.StatusInTransit))
	_ = repo.Upsert(ctx, siparis(t, 3, 12, satici2, domain.Trendyol, "SIP-3", domain.StatusNew))

	durumlar := []struct {
		ad       string
		f        application.PackageFilter
		beklenen int
	}{
		{"satıcıya göre", application.PackageFilter{SellerID: satici1}, 2},
		{"pazaryerine göre", application.PackageFilter{
			SellerID: satici1, Marketplace: domain.Trendyol}, 1},
		{"duruma göre", application.PackageFilter{
			SellerID: satici1, Status: domain.StatusNew}, 1},
		{"kanala göre", application.PackageFilter{
			SellerID: satici1, Channel: domain.ChannelMarketplace}, 2},
		{"müşteri adına göre", application.PackageFilter{
			SellerID: satici1, CustomerName: "Ali"}, 2},
		{"eşleşmeyen müşteri", application.PackageFilter{
			SellerID: satici1, CustomerName: "Yok Böyle"}, 0},
		{"sipariş numarasına göre", application.PackageFilter{
			SellerID: satici1, MarketplaceOrderNo: "SIP-2"}, 1},
		{"barkoda göre", application.PackageFilter{
			SellerID: satici1, Barcode: "BRK-1"}, 2},
		{"eşleşmeyen barkod", application.PackageFilter{
			SellerID: satici1, Barcode: "YOK"}, 0},
		{"SKU'ya göre", application.PackageFilter{
			SellerID: satici1, SKU: "SKU-1"}, 2},
		{"ürün adına göre", application.PackageFilter{
			SellerID: satici1, ProductName: "Ürün"}, 2},
		{"tarih aralığı içinde", application.PackageFilter{
			SellerID:    satici1,
			OrderedFrom: time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC),
			OrderedTo:   time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)}, 2},
		{"tarih aralığı dışında", application.PackageFilter{
			SellerID:    satici1,
			OrderedFrom: time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)}, 0},
		{"iki ölçüt birlikte", application.PackageFilter{
			SellerID: satici1, Marketplace: domain.Trendyol,
			Status: domain.StatusInTransit}, 0},
	}

	for _, d := range durumlar {
		t.Run(d.ad, func(t *testing.T) {
			got, err := repo.ListPackages(ctx, d.f)
			if err != nil {
				t.Fatalf("sorgu hatası: %v", err)
			}
			n := 0
			for _, o := range got {
				n += len(o.Packages())
			}
			if n != d.beklenen {
				t.Errorf("%d paket beklendi, %d geldi", d.beklenen, n)
			}
		})
	}
}

// Senaryo: sekme sayaçları. "Yeni" sekmesindeyken diğer sekmelerin sayısı da
// görünmeli — yani sayaç sorgusu durum süzgecini yok saymalı.
func TestDurumSayaclariSuzgeciYokSayiyor(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	_ = repo.Upsert(ctx, siparis(t, 1, 10, satici1, domain.Trendyol, "SIP-1", domain.StatusNew))
	_ = repo.Upsert(ctx, siparis(t, 2, 11, satici1, domain.Trendyol, "SIP-2", domain.StatusNew))
	_ = repo.Upsert(ctx, siparis(t, 3, 12, satici1, domain.Trendyol, "SIP-3", domain.StatusInTransit))

	sayaclar, err := repo.CountByStatus(ctx, application.PackageFilter{
		SellerID: satici1, Status: domain.StatusNew, // süzgeç yok sayılmalı
	})
	if err != nil {
		t.Fatalf("sayaç hatası: %v", err)
	}
	if len(sayaclar) != len(domain.AllStatuses) {
		t.Fatalf("%d sekme beklendi, %d geldi", len(domain.AllStatuses), len(sayaclar))
	}

	got := map[domain.LocalStatus]int{}
	for _, s := range sayaclar {
		got[s.Status] = s.Count
	}
	if got[domain.StatusNew] != 2 {
		t.Errorf("yeni: 2 beklendi, %d geldi", got[domain.StatusNew])
	}
	if got[domain.StatusInTransit] != 1 {
		t.Errorf("kargoda: 1 beklendi, %d geldi", got[domain.StatusInTransit])
	}
	if got[domain.StatusDelivered] != 0 {
		t.Error("boş sekme sıfırla görünmeli")
	}
}

// Senaryo: kenar çubuğu sayaçları. Trendyol seçiliyken Hepsiburada'nın sayısı
// da görünmeli.
func TestPazaryeriSayaclariSuzgeciYokSayiyor(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	_ = repo.Upsert(ctx, siparis(t, 1, 10, satici1, domain.Trendyol, "SIP-1", domain.StatusNew))
	_ = repo.Upsert(ctx, siparis(t, 2, 11, satici1, domain.Hepsiburada, "SIP-2", domain.StatusNew))

	sayaclar, err := repo.CountByMarketplace(ctx, application.PackageFilter{
		SellerID: satici1, Marketplace: domain.Trendyol,
	})
	if err != nil {
		t.Fatalf("sayaç hatası: %v", err)
	}

	got := map[domain.Marketplace]int{}
	for _, s := range sayaclar {
		got[s.Marketplace] = s.Count
	}
	if got[domain.Trendyol] != 1 || got[domain.Hepsiburada] != 1 {
		t.Errorf("iki pazaryeri de sayılmalıydı: %v", got)
	}
}

// Senaryo: sağ üst sayaç bütün satıcıları sayar ve seçimden etkilenmez.
func TestBekleyenSayaciTumSaticilariSayiyor(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	_ = repo.Upsert(ctx, siparis(t, 1, 10, satici1, domain.Trendyol, "SIP-1", domain.StatusNew))
	_ = repo.Upsert(ctx, siparis(t, 2, 11, satici2, domain.Trendyol, "SIP-2", domain.StatusReadyToShip))
	_ = repo.Upsert(ctx, siparis(t, 3, 12, satici1, domain.Trendyol, "SIP-3", domain.StatusInTransit))

	n, err := repo.CountPendingShipment(ctx)
	if err != nil {
		t.Fatalf("sayaç hatası: %v", err)
	}
	if n != 2 {
		t.Errorf("iki satıcının toplamı 2 beklendi, %d geldi", n)
	}
}

// --- Senkron imleci ---

func TestEnEskiAcikSiparis(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	bos, err := repo.OldestOpenOrderedAt(ctx, satici1, domain.Trendyol)
	if err != nil {
		t.Fatalf("sorgu hatası: %v", err)
	}
	if !bos.IsZero() {
		t.Error("açık sipariş yokken sıfır dönmeli — istek bile atılmamalı")
	}

	_ = repo.Upsert(ctx, siparis(t, 1, 10, satici1, domain.Trendyol, "SIP-1", domain.StatusNew))
	_ = repo.Upsert(ctx, siparis(t, 2, 11, satici1, domain.Trendyol, "SIP-2", domain.StatusDelivered))

	t2, err := repo.OldestOpenOrderedAt(ctx, satici1, domain.Trendyol)
	if err != nil {
		t.Fatalf("sorgu hatası: %v", err)
	}
	if t2.IsZero() {
		t.Error("açık sipariş varken tarih dönmeli")
	}
}

func TestImlecYazVeOku(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	bos, err := repo.LoadCursor(ctx, satici1, domain.N11, "open")
	if err != nil {
		t.Fatalf("okuma hatası: %v", err)
	}
	if !bos.LastSynced.IsZero() || bos.State != "" {
		t.Error("hiç çalışmamış iş için boş imleç dönmeli")
	}

	an := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	if err := repo.SaveCursor(ctx, satici1, domain.N11, "open",
		application.SyncCursor{LastSynced: an, State: "Picking"}); err != nil {
		t.Fatalf("yazma hatası: %v", err)
	}

	got, _ := repo.LoadCursor(ctx, satici1, domain.N11, "open")
	if !got.LastSynced.Equal(an) {
		t.Errorf("zaman okunamadı: %v", got.LastSynced)
	}
	if got.State != "Picking" {
		t.Errorf("durum okunamadı: %q — N11 statü turu buna bağlı", got.State)
	}

	// İkinci yazma çoğaltmamalı.
	_ = repo.SaveCursor(ctx, satici1, domain.N11, "open",
		application.SyncCursor{LastSynced: an, State: "Shipped"})
	var n int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM orders.sync_cursors`).Scan(&n)
	if n != 1 {
		t.Errorf("imleç çoğaldı: %d", n)
	}
}

// --- Senkron turu ile kullanıcının kaydı ---
//
// Buradaki testler "Paketi Hazırla dedikten saniyeler sonra satır yeniden
// Yeni'ye düşüyor" hatasının depo tarafındaki yarısını tutuyor: çekme turu
// paketi SIFIRDAN kuruyor, elinde bizim defterimizdeki durum yok. Depo o
// paketi olduğu gibi yazarsa kullanıcının hazırlık kaydı her turda siliniyor.

// cekilenSiparis, bir çekme turundan gelmiş gibi sipariş kurar: paket
// numarasız, pazaryerinin sözü üzerinde.
func cekilenSiparis(t *testing.T, oID, pID int, no, hamDurum string,
	bagli bool) *domain.Order {
	t.Helper()

	o, err := domain.NewOrder(domain.OrderID(id(oID)), satici1,
		domain.ChannelMarketplace, domain.Hepsiburada, no,
		domain.Customer{FullName: "Ali Veli", City: "İstanbul"},
		time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("sipariş kurulamadı: %v", err)
	}
	p, err := domain.NewPackage(domain.PackageID(id(pID)), o.ID(),
		domain.StatusNew, []domain.OrderLine{kalem(t, "Ürün A", 2, 15000)})
	if err != nil {
		t.Fatalf("paket kurulamadı: %v", err)
	}
	p.SyncFromMarketplace(hamDurum, domain.StatusNew, bagli)
	if err := o.AddPackage(p); err != nil {
		t.Fatalf("paket eklenemedi: %v", err)
	}
	return o
}

// hazirla, paketi kullanıcı komutu yoluyla gönderime hazıra çeker ve yazar.
func hazirla(t *testing.T, repo *postgres.OrderRepo, pkgID string,
	paketNo, kargoKodu string) {
	t.Helper()
	ctx := context.Background()

	o, err := repo.FindOrderByPackage(ctx, satici1, domain.PackageID(pkgID))
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	p, err := o.FindPackage(domain.PackageID(pkgID))
	if err != nil {
		t.Fatalf("paket bulunamadı: %v", err)
	}
	if err := p.MarkReadyToShip(); err != nil {
		t.Fatalf("hazırlanamadı: %v", err)
	}
	p.AssignCargo(paketNo, kargoKodu, "Aras", kargoKodu)
	if err := repo.Upsert(ctx, o); err != nil {
		t.Fatalf("yazılamadı: %v", err)
	}
}

// okuPaket, siparişin tek paketini döner; paket sayısını da doğrular.
func okuPaket(t *testing.T, repo *postgres.OrderRepo, pkgID string) *domain.Package {
	t.Helper()
	o, err := repo.FindOrderByPackage(context.Background(), satici1,
		domain.PackageID(pkgID))
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if len(o.Packages()) != 1 {
		t.Fatalf("1 paket beklendi, %d geldi — senkron satırı çoğaltmış",
			len(o.Packages()))
	}
	return o.Packages()[0]
}

// Pazaryeri "henüz paketlenmedi" diyor ama bağlı değil: hazırlık kaydımız
// duruyor. Hepsiburada'nın kalem ucu paketleme isteğimizden sonra kalemi bir
// süre daha listelediği için bu tam olarak canlıdaki senaryo.
func TestSenkronHazirlikKaydiniSilmiyor(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	if err := repo.Upsert(ctx, cekilenSiparis(t, 1, 10, "SIP-1", "Open", false)); err != nil {
		t.Fatalf("ilk yazma: %v", err)
	}
	hazirla(t, repo, id(10), "PKT-1", "KRG-1")

	// Senkron turu aynı kalemi yeniden getiriyor; paket numarasını bilmiyor.
	if err := repo.Upsert(ctx, cekilenSiparis(t, 2, 11, "SIP-1", "Open", false)); err != nil {
		t.Fatalf("senkron yazması: %v", err)
	}

	p := okuPaket(t, repo, id(10))
	if p.LocalStatus() != domain.StatusReadyToShip {
		t.Errorf("hazırlık kaydı korunmalıydı, %s geldi", p.LocalStatus())
	}
	if p.MarketplacePackageID() != "PKT-1" {
		t.Errorf("paket numarası silinmemeliydi, %q geldi", p.MarketplacePackageID())
	}
	if p.CargoCode() != "KRG-1" || p.CargoCarrier() != "Aras" {
		t.Errorf("kargo bilgisi silinmemeliydi: %q / %q",
			p.CargoCode(), p.CargoCarrier())
	}
	if p.ChannelStatus() != "Open" {
		t.Errorf("pazaryerinin ham durumu yazılmalıydı, %q geldi", p.ChannelStatus())
	}
}

// Hazırlanmış paket için pazaryeri hâlâ "henüz paketlenmedi" diyorsa ve
// paketlemeyi geri aldığını söylemiyorsa, bu yalnız kendi uçlarının
// gecikmesidir: ham durum da yazılmıyor. Yoksa panelde "bizde gönderime
// hazır, pazaryerinde paketlenecek" gibi imkânsız bir çift kalıyor.
func TestHazirlananPaketeGecGelenRaporYokSayiliyor(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	if err := repo.Upsert(ctx, cekilenSiparis(t, 1, 10, "SIP-1", "Open", false)); err != nil {
		t.Fatalf("ilk yazma: %v", err)
	}

	// Kullanıcı hazırladı; pazaryerinin durumu da hemen yazıldı.
	o, err := repo.FindOrderByPackage(ctx, satici1, domain.PackageID(id(10)))
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	pkg, _ := o.FindPackage(domain.PackageID(id(10)))
	if err := pkg.MarkReadyToShip(); err != nil {
		t.Fatalf("hazırlanamadı: %v", err)
	}
	pkg.AssignCargo("PKT-1", "KRG-1", "Aras", "KRG-1")
	pkg.SetChannelStatus("Packaged")
	if err := repo.Upsert(ctx, o); err != nil {
		t.Fatalf("yazılamadı: %v", err)
	}

	// Pazaryerinin kalem ucu gecikmeli: hâlâ "Open" diyor.
	if err := repo.Upsert(ctx, cekilenSiparis(t, 2, 11, "SIP-1", "Open", false)); err != nil {
		t.Fatalf("senkron yazması: %v", err)
	}

	okunan := okuPaket(t, repo, id(10))
	if okunan.LocalStatus() != domain.StatusReadyToShip {
		t.Errorf("hazırlık kaydı korunmalıydı, %s geldi", okunan.LocalStatus())
	}
	if okunan.ChannelStatus() != "Packaged" {
		t.Errorf("geç gelen rapor yok sayılmalıydı, %q geldi",
			okunan.ChannelStatus())
	}
}

// Pazaryeri paketlemeyi GERİ ALDIĞINI söylüyor: hazırlık kaydımız da düşer.
// Satıcı pazaryerinin kendi panelinden paketi bozduğunda olan budur.
func TestSenkronPazaryeriBozduysaYeniyeDonuyor(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	if err := repo.Upsert(ctx, cekilenSiparis(t, 1, 10, "SIP-1", "Open", false)); err != nil {
		t.Fatalf("ilk yazma: %v", err)
	}
	hazirla(t, repo, id(10), "PKT-1", "KRG-1")

	if err := repo.Upsert(ctx,
		cekilenSiparis(t, 2, 11, "SIP-1", "Unpacked", true)); err != nil {
		t.Fatalf("senkron yazması: %v", err)
	}

	p := okuPaket(t, repo, id(10))
	if p.LocalStatus() != domain.StatusNew {
		t.Errorf("pazaryeri bozduysa satır Yeni'ye dönmeli, %s geldi", p.LocalStatus())
	}

	// Pazaryerindeki paket artık yok: numarası ve kargo kodu da gitmeli.
	// Kalsaydı bir sonraki hazırlık isteği "zaten paketlenmiş" sanıp
	// pazaryerine hiç gitmez, paket orada hazırlanmamış kalırdı.
	if p.MarketplacePackageID() != "" {
		t.Errorf("bozulan paketin numarası silinmeliydi, %q geldi",
			p.MarketplacePackageID())
	}
	if p.CargoCode() != "" || p.TrackingNo() != "" {
		t.Errorf("bozulan paketin kargo kodu silinmeliydi: %q / %q",
			p.CargoCode(), p.TrackingNo())
	}
}

// Paket bozulduğunda kargo kodu gerçekten siliniyor. Kullanıcı komutuyla
// gelen pakette aggregate TAM YETKİLİ: boş değer var olanı ezer.
func TestBozmaKargoKodunuSiliyor(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	if err := repo.Upsert(ctx, cekilenSiparis(t, 1, 10, "SIP-1", "Open", false)); err != nil {
		t.Fatalf("ilk yazma: %v", err)
	}
	hazirla(t, repo, id(10), "PKT-1", "KRG-1")

	o, err := repo.FindOrderByPackage(ctx, satici1, domain.PackageID(id(10)))
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	p, _ := o.FindPackage(domain.PackageID(id(10)))
	if err := p.Unpack(); err != nil {
		t.Fatalf("bozulamadı: %v", err)
	}
	p.ClearCargo()
	if err := repo.Upsert(ctx, o); err != nil {
		t.Fatalf("yazılamadı: %v", err)
	}

	okunan := okuPaket(t, repo, id(10))
	if okunan.CargoCode() != "" || okunan.TrackingNo() != "" {
		t.Errorf("bozulan pakette kargo kodu silinmeliydi: %q / %q",
			okunan.CargoCode(), okunan.TrackingNo())
	}
	if okunan.LocalStatus() != domain.StatusNew {
		t.Errorf("bozulan paket Yeni olmalı, %s geldi", okunan.LocalStatus())
	}
}

// Pazaryeri sütunu SEÇİLİ SEKMEYİ DEĞİL, KALAN İŞİ sayıyor: yalnız
// gönderilmeyi bekleyen paketler (yeni + gönderime hazır). Teslim sekmesine
// geçmek sol sütundaki sayıları değiştirmiyor.
func TestPazaryeriSayaciBekleyenleriSayiyor(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	yaz := func(oID, pID int, mp domain.Marketplace, no string, d domain.LocalStatus) {
		t.Helper()
		if err := repo.Upsert(ctx, siparis(t, oID, pID, satici1, mp, no, d)); err != nil {
			t.Fatalf("yazılamadı: %v", err)
		}
	}

	yaz(1, 10, domain.Trendyol, "TY-1", domain.StatusNew)
	yaz(2, 11, domain.Trendyol, "TY-2", domain.StatusReadyToShip)
	yaz(3, 12, domain.Trendyol, "TY-3", domain.StatusDelivered) // sayılmaz
	yaz(4, 13, domain.Trendyol, "TY-4", domain.StatusCancelled) // sayılmaz
	yaz(5, 14, domain.Hepsiburada, "HB-1", domain.StatusNew)
	yaz(6, 15, domain.Hepsiburada, "HB-2", domain.StatusInTransit) // sayılmaz

	oku := func(f application.PackageFilter) map[string]int {
		t.Helper()
		cs, err := repo.CountByMarketplace(ctx, f)
		if err != nil {
			t.Fatalf("sayaç alınamadı: %v", err)
		}
		m := map[string]int{}
		for _, c := range cs {
			m[string(c.Marketplace)] = c.Count
		}
		return m
	}

	bekle := func(ad string, got map[string]int) {
		t.Helper()
		if got["trendyol"] != 2 {
			t.Errorf("%s: Trendyol 2 beklendi (yeni + gönderime hazır), %d geldi",
				ad, got["trendyol"])
		}
		if got["hepsiburada"] != 1 {
			t.Errorf("%s: Hepsiburada 1 beklendi, %d geldi", ad, got["hepsiburada"])
		}
	}

	bekle("sekme seçilmemiş", oku(application.PackageFilter{SellerID: satici1}))

	// Teslim sekmesi seçili: sayılar DEĞİŞMİYOR.
	bekle("teslim sekmesi", oku(application.PackageFilter{
		SellerID: satici1, Status: domain.StatusDelivered,
	}))

	// Trendyol seçili: Hepsiburada'nın sayısı yine görünüyor.
	bekle("trendyol seçili", oku(application.PackageFilter{
		SellerID: satici1, Marketplace: domain.Trendyol,
	}))
}

// --- Kayıp tespiti: TURUN SORDUĞU ARALIK ---
//
// Canlıda bir sipariş bu yüzden öldü. Hepsiburada'nın açık paket ucu
// timespan verilmeyince son 24 saati döndürüyordu; 25 saatlik açık bir
// paket listeden düştü ve tespit onu iptal etti. Pazaryerinde paket
// hâlâ açıktı ve o gün 15:30'da kargoya verilmesi gerekiyordu.
//
// Tespitin tarih tabanı o yüzden var: turun sormadığı tarihteki paket,
// listede olmadığı için kayıp sayılamaz.

// siparisTarihli, sipariş tarihi verilebilen tek paketli sipariş kurar.
func siparisTarihli(t *testing.T, oID, pID int, satici string, mp domain.Marketplace,
	no string, durum domain.LocalStatus, tarih time.Time) *domain.Order {
	t.Helper()

	o, err := domain.NewOrder(domain.OrderID(id(oID)), satici,
		domain.ChannelMarketplace, mp, no,
		domain.Customer{FullName: "Ali Veli", City: "İstanbul"}, tarih)
	if err != nil {
		t.Fatalf("sipariş kurulamadı: %v", err)
	}
	p, err := domain.NewPackage(domain.PackageID(id(pID)), o.ID(), durum,
		[]domain.OrderLine{kalem(t, "Ürün A", 1, 15000)})
	if err != nil {
		t.Fatalf("paket kurulamadı: %v", err)
	}
	if err := o.AddPackage(p); err != nil {
		t.Fatalf("paket eklenemedi: %v", err)
	}
	return o
}

func TestKayipTespitiTurunSormadigiTariheUzanmiyor(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	simdi := time.Now().UTC()
	// Tur son 24 saati sordu. 25 saatlik paket aralığın DIŞINDA.
	kapsanan := simdi.Add(-24 * time.Hour)

	icinde := siparisTarihli(t, 1, 10, satici1, domain.Hepsiburada, "SIP-ICINDE",
		domain.StatusNew, simdi.Add(-2*time.Hour))
	icinde.Packages()[0].AssignCargo("PKT-ICINDE", "", "hepsiJET", "")

	disinda := siparisTarihli(t, 2, 20, satici1, domain.Hepsiburada, "SIP-DISINDA",
		domain.StatusNew, simdi.Add(-25*time.Hour))
	disinda.Packages()[0].AssignCargo("PKT-DISINDA", "", "hepsiJET", "")

	for _, o := range []*domain.Order{icinde, disinda} {
		if err := repo.Upsert(ctx, o); err != nil {
			t.Fatalf("yazılamadı: %v", err)
		}
	}

	// İkisi de turda GÖRÜLMEDİ (seen boş).
	if _, err := repo.MarkMissing(ctx, satici1, domain.Hepsiburada,
		nil, kapsanan, simdi); err != nil {
		t.Fatalf("tespit hatası: %v", err)
	}

	if !adayMi(t, pool, id(10)) {
		t.Error("aralığın İÇİNDEKİ paket kayıp adayı olmalı")
	}
	if adayMi(t, pool, id(20)) {
		t.Error("aralığın DIŞINDAKİ paket kayıp adayı OLMAMALI; " +
			"tur o tarihi hiç sormadı, listede olmaması bir şey kanıtlamıyor")
	}
}

// Bekleme süresi dolsa bile aralığın dışındaki paket iptal EDİLMİYOR.
// İki adımdan yalnız birini sınırlamak kapıyı açık bırakırdı.
func TestAralikDisindakiPaketIptalEdilmiyor(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	simdi := time.Now().UTC()

	o := siparisTarihli(t, 1, 10, satici1, domain.Hepsiburada, "SIP-1",
		domain.StatusNew, simdi.Add(-25*time.Hour))
	o.Packages()[0].AssignCargo("PKT-1", "", "hepsiJET", "")
	if err := repo.Upsert(ctx, o); err != nil {
		t.Fatalf("yazılamadı: %v", err)
	}

	// 1 · Geniş aralıkla aday işaretleniyor.
	if _, err := repo.MarkMissing(ctx, satici1, domain.Hepsiburada,
		nil, simdi.Add(-48*time.Hour), simdi); err != nil {
		t.Fatalf("tespit hatası: %v", err)
	}
	if !adayMi(t, pool, id(10)) {
		t.Fatal("geniş aralıkta aday işaretlenmeliydi")
	}

	// 2 · Aralık daralıyor ve bekleme süresi dolmuş sayılıyor.
	sonra := simdi.Add(domain.KayipBeklemeSuresi + time.Minute)
	kapatilan, err := repo.MarkMissing(ctx, satici1, domain.Hepsiburada,
		nil, sonra.Add(-24*time.Hour), sonra)
	if err != nil {
		t.Fatalf("tespit hatası: %v", err)
	}
	if kapatilan != 0 {
		t.Errorf("daralan aralıkta iptal olmamalı, %d paket kapatıldı", kapatilan)
	}
	if got := okuPaket(t, repo, id(10)).LocalStatus(); got != domain.StatusNew {
		t.Errorf("paket açık kalmalı, %q oldu", got)
	}
}

// Kapsanan aralık SIFIR geçilirse metot çalışmıyor: sıfır "sınır yok"
// demek olur ve tam o sınır yanlış iptali engelliyor.
func TestKayipTespitiAralikSifirsaHataDonuyor(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)

	_, err := repo.MarkMissing(context.Background(), satici1, domain.Hepsiburada,
		nil, time.Time{}, time.Now().UTC())
	if err == nil {
		t.Error("sıfır aralıkla çağrı hata döndürmeli")
	}
}

// adayMi, paketin kayıp adayı olup olmadığını VERİTABANINDAN okur.
//
// Niçin doğrudan sorgu: missing_since domain'de yok. Kayıp adaylığı
// tespitin kendi defteri, iş kuralı değil — paketin durumunu
// değiştirmiyor, yalnız "ne zamandır görünmüyor" sayacını tutuyor.
func adayMi(t *testing.T, pool *pgxpool.Pool, pkgID string) bool {
	t.Helper()

	var aday bool
	err := pool.QueryRow(context.Background(),
		`SELECT missing_since IS NOT NULL FROM orders.packages WHERE id = $1`,
		pkgID).Scan(&aday)
	if err != nil {
		t.Fatalf("kayıp adaylığı okunamadı: %v", err)
	}
	return aday
}

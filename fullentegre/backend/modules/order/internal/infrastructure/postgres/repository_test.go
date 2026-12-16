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
	seller1 = "00000000-0000-0000-0000-000000000901"
	seller2 = "00000000-0000-0000-0000-000000000902"
)

func id(n int) string { return fmt.Sprintf("00000000-0000-0000-0000-%012d", n) }

func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	return testdb.Start(t, order.Migrations()).Pool
}

func line(t *testing.T, name string, quantity int, unitPrice int64) domain.OrderLine {
	t.Helper()
	l, err := domain.NewOrderLine("ml-1", name, "BRK-1", "SKU-1", quantity, unitPrice, "TRY", "")
	if err != nil {
		t.Fatalf("kalem kurulamadı: %v", err)
	}
	return l
}

// newOrder, tek paketli bir pazaryeri siparişi kurar.
func newOrder(t *testing.T, oID, pID int, seller string, mp domain.Marketplace,
	orderNo string, status domain.LocalStatus) *domain.Order {
	t.Helper()

	o, err := domain.NewOrder(domain.OrderID(id(oID)), seller,
		domain.ChannelMarketplace, mp, orderNo,
		domain.Customer{FullName: "Ali Veli", City: "İstanbul"},
		time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("sipariş kurulamadı: %v", err)
	}

	p, err := domain.NewPackage(domain.PackageID(id(pID)), o.ID(), status,
		[]domain.OrderLine{line(t, "Ürün A", 2, 15000)})
	if err != nil {
		t.Fatalf("paket kurulamadı: %v", err)
	}
	if err := o.AddPackage(p); err != nil {
		t.Fatalf("paket eklenemedi: %v", err)
	}
	return o
}

func TestSavesAndReadsOrder(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	o := newOrder(t, 1, 10, seller1, domain.Trendyol, "SIP-1", domain.StatusNew)
	o.Packages()[0].AssignCargo("PKT-1", "KRG-1", "Sürat", "TRK-1")

	if err := repo.Upsert(ctx, o); err != nil {
		t.Fatalf("yazılamadı: %v", err)
	}

	found, err := repo.FindOrderByPackage(ctx, seller1, domain.PackageID(id(10)))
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
func TestRepeatedSaveDoesNotDuplicate(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		o := newOrder(t, 1, 10, seller1, domain.Trendyol, "SIP-1", domain.StatusNew)
		o.Packages()[0].AssignCargo("PKT-1", "KRG-1", "", "")
		if err := repo.Upsert(ctx, o); err != nil {
			t.Fatalf("%d. yazma başarısız: %v", i+1, err)
		}
	}

	var orderCount, packageCount, lineCount int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM orders.orders`).Scan(&orderCount)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM orders.packages`).Scan(&packageCount)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM orders.order_lines`).Scan(&lineCount)

	if orderCount != 1 || packageCount != 1 || lineCount != 1 {
		t.Errorf("çoğalma var: %d sipariş, %d paket, %d kalem",
			orderCount, packageCount, lineCount)
	}
}

// Senaryo: iki satıcının aynı pazaryerinde aynı sipariş numarası olabilir.
func TestAllowsSameOrderNumberForDifferentSellers(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	if err := repo.Upsert(ctx, newOrder(t, 1, 10, seller1, domain.Trendyol, "SIP-1", domain.StatusNew)); err != nil {
		t.Fatalf("ilk satıcı yazılamadı: %v", err)
	}
	if err := repo.Upsert(ctx, newOrder(t, 2, 11, seller2, domain.Trendyol, "SIP-1", domain.StatusNew)); err != nil {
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
func TestRequiresSellerID(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	_ = repo.Upsert(ctx, newOrder(t, 1, 10, seller1, domain.Trendyol, "SIP-1", domain.StatusNew))

	if _, err := repo.ListPackages(ctx, application.PackageFilter{}); !apperr.IsInvalid(err) {
		t.Errorf("satıcısız liste sorgusu reddedilmeli: %v", err)
	}
	if _, err := repo.FindOrderByPackage(ctx, "", domain.PackageID(id(10))); !apperr.IsInvalid(err) {
		t.Errorf("satıcısız tekil sorgu reddedilmeli: %v", err)
	}

	// Başka satıcının paketi görünmemeli.
	if _, err := repo.FindOrderByPackage(ctx, seller2, domain.PackageID(id(10))); !apperr.IsNotFound(err) {
		t.Errorf("başka satıcının paketi için NotFound beklenir: %v", err)
	}
}

// Senaryo: bölünmüş siparişin paketleri ayrı satırlar ve bağımsız durumlar.
func TestSplitOrderStoresSeparateRows(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	o := newOrder(t, 1, 10, seller1, domain.Trendyol, "SIP-1", domain.StatusNew)
	o.Packages()[0].AssignCargo("PKT-A", "KRG-A", "", "")

	p2, _ := domain.NewPackage(domain.PackageID(id(11)), o.ID(), domain.StatusInTransit,
		[]domain.OrderLine{line(t, "Ürün B", 1, 5000)})
	p2.AssignCargo("PKT-B", "KRG-B", "", "")
	_ = o.AddPackage(p2)

	if err := repo.Upsert(ctx, o); err != nil {
		t.Fatalf("yazılamadı: %v", err)
	}

	found, err := repo.FindOrderByPackage(ctx, seller1, domain.PackageID(id(10)))
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if len(found.Packages()) != 2 {
		t.Fatalf("2 paket beklendi, %d geldi", len(found.Packages()))
	}

	cases := map[string]domain.LocalStatus{}
	for _, p := range found.Packages() {
		cases[p.MarketplacePackageID()] = p.LocalStatus()
	}
	if cases["PKT-A"] != domain.StatusNew {
		t.Error("ilk paket yeni kalmalıydı")
	}
	if cases["PKT-B"] != domain.StatusInTransit {
		t.Error("ikinci paket kargoda olmalıydı — paketler bağımsız ilerler")
	}
}

// Senaryo: Hepsiburada'da paket hazırlanmadan önce yok. Paket numarasız kayıt
// yazılıp sonra numara atanabilmeli, kayıt çoğalmamalı.
func TestAssignsPackageNumberLater(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	o := newOrder(t, 1, 10, seller1, domain.Hepsiburada, "SIP-1", domain.StatusNew)
	if err := repo.Upsert(ctx, o); err != nil {
		t.Fatalf("numarasız paket yazılamadı: %v", err)
	}

	o2 := newOrder(t, 1, 10, seller1, domain.Hepsiburada, "SIP-1", domain.StatusReadyToShip)
	o2.Packages()[0].AssignCargo("PKT-1", "KRG-1", "", "")
	if err := repo.Upsert(ctx, o2); err != nil {
		t.Fatalf("numara atanamadı: %v", err)
	}

	var n int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM orders.packages`).Scan(&n)
	if n != 1 {
		t.Errorf("paket çoğaldı: %d", n)
	}

	found, _ := repo.FindOrderByPackage(ctx, seller1, domain.PackageID(id(10)))
	p := found.Packages()[0]
	if p.MarketplacePackageID() != "PKT-1" {
		t.Error("paket numarası atanmadı")
	}
	if p.LocalStatus() != domain.StatusReadyToShip {
		t.Error("durum güncellenmedi")
	}
}

func TestAppliesPackageFilters(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	_ = repo.Upsert(ctx, newOrder(t, 1, 10, seller1, domain.Trendyol, "SIP-1", domain.StatusNew))
	_ = repo.Upsert(ctx, newOrder(t, 2, 11, seller1, domain.Hepsiburada, "SIP-2", domain.StatusInTransit))
	_ = repo.Upsert(ctx, newOrder(t, 3, 12, seller2, domain.Trendyol, "SIP-3", domain.StatusNew))

	cases := []struct {
		name string
		f    application.PackageFilter
		want int
	}{
		{"satıcıya göre", application.PackageFilter{SellerID: seller1}, 2},
		{"pazaryerine göre", application.PackageFilter{
			SellerID: seller1, Marketplace: domain.Trendyol}, 1},
		{"duruma göre", application.PackageFilter{
			SellerID: seller1, Status: domain.StatusNew}, 1},
		{"kanala göre", application.PackageFilter{
			SellerID: seller1, Channel: domain.ChannelMarketplace}, 2},
		{"müşteri adına göre", application.PackageFilter{
			SellerID: seller1, CustomerName: "Ali"}, 2},
		{"eşleşmeyen müşteri", application.PackageFilter{
			SellerID: seller1, CustomerName: "Yok Böyle"}, 0},
		{"sipariş numarasına göre", application.PackageFilter{
			SellerID: seller1, MarketplaceOrderNo: "SIP-2"}, 1},
		{"barkoda göre", application.PackageFilter{
			SellerID: seller1, Barcode: "BRK-1"}, 2},
		{"eşleşmeyen barkod", application.PackageFilter{
			SellerID: seller1, Barcode: "YOK"}, 0},
		{"SKU'ya göre", application.PackageFilter{
			SellerID: seller1, SKU: "SKU-1"}, 2},
		{"ürün adına göre", application.PackageFilter{
			SellerID: seller1, ProductName: "Ürün"}, 2},
		{"tarih aralığı içinde", application.PackageFilter{
			SellerID:    seller1,
			OrderedFrom: time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC),
			OrderedTo:   time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)}, 2},
		{"tarih aralığı dışında", application.PackageFilter{
			SellerID:    seller1,
			OrderedFrom: time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)}, 0},
		{"iki ölçüt birlikte", application.PackageFilter{
			SellerID: seller1, Marketplace: domain.Trendyol,
			Status: domain.StatusInTransit}, 0},
	}

	for _, d := range cases {
		t.Run(d.name, func(t *testing.T) {
			got, err := repo.ListPackages(ctx, d.f)
			if err != nil {
				t.Fatalf("sorgu hatası: %v", err)
			}
			n := 0
			for _, o := range got {
				n += len(o.Packages())
			}
			if n != d.want {
				t.Errorf("%d paket beklendi, %d geldi", d.want, n)
			}
		})
	}
}

// Senaryo: sekme sayaçları. "Yeni" sekmesindeyken diğer sekmelerin sayısı da
// görünmeli — yani sayaç sorgusu durum süzgecini yok saymalı.
func TestStatusCountsIgnoreStatusFilter(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	_ = repo.Upsert(ctx, newOrder(t, 1, 10, seller1, domain.Trendyol, "SIP-1", domain.StatusNew))
	_ = repo.Upsert(ctx, newOrder(t, 2, 11, seller1, domain.Trendyol, "SIP-2", domain.StatusNew))
	_ = repo.Upsert(ctx, newOrder(t, 3, 12, seller1, domain.Trendyol, "SIP-3", domain.StatusInTransit))

	counts, err := repo.CountByStatus(ctx, application.PackageFilter{
		SellerID: seller1, Status: domain.StatusNew, // süzgeç yok sayılmalı
	})
	if err != nil {
		t.Fatalf("sayaç hatası: %v", err)
	}
	if len(counts) != len(domain.AllStatuses) {
		t.Fatalf("%d sekme beklendi, %d geldi", len(domain.AllStatuses), len(counts))
	}

	got := map[domain.LocalStatus]int{}
	for _, s := range counts {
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
func TestMarketplaceCountsIgnoreMarketplaceFilter(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	_ = repo.Upsert(ctx, newOrder(t, 1, 10, seller1, domain.Trendyol, "SIP-1", domain.StatusNew))
	_ = repo.Upsert(ctx, newOrder(t, 2, 11, seller1, domain.Hepsiburada, "SIP-2", domain.StatusNew))

	counts, err := repo.CountByMarketplace(ctx, application.PackageFilter{
		SellerID: seller1, Marketplace: domain.Trendyol,
	})
	if err != nil {
		t.Fatalf("sayaç hatası: %v", err)
	}

	got := map[domain.Marketplace]int{}
	for _, s := range counts {
		got[s.Marketplace] = s.Count
	}
	if got[domain.Trendyol] != 1 || got[domain.Hepsiburada] != 1 {
		t.Errorf("iki pazaryeri de sayılmalıydı: %v", got)
	}
}

// Senaryo: sağ üst sayaç bütün satıcıları sayar ve seçimden etkilenmez.
func TestPendingCountCoversAllSellers(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	_ = repo.Upsert(ctx, newOrder(t, 1, 10, seller1, domain.Trendyol, "SIP-1", domain.StatusNew))
	_ = repo.Upsert(ctx, newOrder(t, 2, 11, seller2, domain.Trendyol, "SIP-2", domain.StatusReadyToShip))
	_ = repo.Upsert(ctx, newOrder(t, 3, 12, seller1, domain.Trendyol, "SIP-3", domain.StatusInTransit))

	n, err := repo.CountPendingShipment(ctx)
	if err != nil {
		t.Fatalf("sayaç hatası: %v", err)
	}
	if n != 2 {
		t.Errorf("iki satıcının toplamı 2 beklendi, %d geldi", n)
	}
}

// --- Senkron imleci ---

func TestReturnsOldestOpenOrder(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	empty, err := repo.OldestOpenOrderedAt(ctx, seller1, domain.Trendyol)
	if err != nil {
		t.Fatalf("sorgu hatası: %v", err)
	}
	if !empty.IsZero() {
		t.Error("açık sipariş yokken sıfır dönmeli — istek bile atılmamalı")
	}

	_ = repo.Upsert(ctx, newOrder(t, 1, 10, seller1, domain.Trendyol, "SIP-1", domain.StatusNew))
	_ = repo.Upsert(ctx, newOrder(t, 2, 11, seller1, domain.Trendyol, "SIP-2", domain.StatusDelivered))

	t2, err := repo.OldestOpenOrderedAt(ctx, seller1, domain.Trendyol)
	if err != nil {
		t.Fatalf("sorgu hatası: %v", err)
	}
	if t2.IsZero() {
		t.Error("açık sipariş varken tarih dönmeli")
	}
}

func TestSavesAndReadsCursor(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	empty, err := repo.LoadCursor(ctx, seller1, domain.N11, "open")
	if err != nil {
		t.Fatalf("okuma hatası: %v", err)
	}
	if !empty.LastSynced.IsZero() || empty.State != "" {
		t.Error("hiç çalışmamış iş için boş imleç dönmeli")
	}

	at := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	if err := repo.SaveCursor(ctx, seller1, domain.N11, "open",
		application.SyncCursor{LastSynced: at, State: "Picking"}); err != nil {
		t.Fatalf("yazma hatası: %v", err)
	}

	got, _ := repo.LoadCursor(ctx, seller1, domain.N11, "open")
	if !got.LastSynced.Equal(at) {
		t.Errorf("zaman okunamadı: %v", got.LastSynced)
	}
	if got.State != "Picking" {
		t.Errorf("durum okunamadı: %q — N11 statü turu buna bağlı", got.State)
	}

	// İkinci yazma çoğaltmamalı.
	_ = repo.SaveCursor(ctx, seller1, domain.N11, "open",
		application.SyncCursor{LastSynced: at, State: "Shipped"})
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

// fetchedOrder, bir çekme turundan gelmiş gibi sipariş kurar: paket
// numarasız, pazaryerinin sözü üzerinde.
func fetchedOrder(t *testing.T, oID, pID int, orderNo, rawStatus string,
	coupled bool) *domain.Order {
	t.Helper()

	o, err := domain.NewOrder(domain.OrderID(id(oID)), seller1,
		domain.ChannelMarketplace, domain.Hepsiburada, orderNo,
		domain.Customer{FullName: "Ali Veli", City: "İstanbul"},
		time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("sipariş kurulamadı: %v", err)
	}
	p, err := domain.NewPackage(domain.PackageID(id(pID)), o.ID(),
		domain.StatusNew, []domain.OrderLine{line(t, "Ürün A", 2, 15000)})
	if err != nil {
		t.Fatalf("paket kurulamadı: %v", err)
	}
	p.SyncFromMarketplace(rawStatus, domain.StatusNew, coupled)
	if err := o.AddPackage(p); err != nil {
		t.Fatalf("paket eklenemedi: %v", err)
	}
	return o
}

// prepare, paketi kullanıcı komutu yoluyla gönderime hazıra çeker ve yazar.
func prepare(t *testing.T, repo *postgres.OrderRepo, pkgID string,
	packageNo, cargoCode string) {
	t.Helper()
	ctx := context.Background()

	o, err := repo.FindOrderByPackage(ctx, seller1, domain.PackageID(pkgID))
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
	p.AssignCargo(packageNo, cargoCode, "Aras", cargoCode)
	if err := repo.Upsert(ctx, o); err != nil {
		t.Fatalf("yazılamadı: %v", err)
	}
}

// readPackage, siparişin tek paketini döner; paket sayısını da doğrular.
func readPackage(t *testing.T, repo *postgres.OrderRepo, pkgID string) *domain.Package {
	t.Helper()
	o, err := repo.FindOrderByPackage(context.Background(), seller1,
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
func TestSyncKeepsStoredReadiness(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	if err := repo.Upsert(ctx, fetchedOrder(t, 1, 10, "SIP-1", "Open", false)); err != nil {
		t.Fatalf("ilk yazma: %v", err)
	}
	prepare(t, repo, id(10), "PKT-1", "KRG-1")

	// Senkron turu aynı kalemi yeniden getiriyor; paket numarasını bilmiyor.
	if err := repo.Upsert(ctx, fetchedOrder(t, 2, 11, "SIP-1", "Open", false)); err != nil {
		t.Fatalf("senkron yazması: %v", err)
	}

	p := readPackage(t, repo, id(10))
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
func TestIgnoresLateReportForPreparedPackage(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	if err := repo.Upsert(ctx, fetchedOrder(t, 1, 10, "SIP-1", "Open", false)); err != nil {
		t.Fatalf("ilk yazma: %v", err)
	}

	// Kullanıcı hazırladı; pazaryerinin durumu da hemen yazıldı.
	o, err := repo.FindOrderByPackage(ctx, seller1, domain.PackageID(id(10)))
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
	if err := repo.Upsert(ctx, fetchedOrder(t, 2, 11, "SIP-1", "Open", false)); err != nil {
		t.Fatalf("senkron yazması: %v", err)
	}

	got := readPackage(t, repo, id(10))
	if got.LocalStatus() != domain.StatusReadyToShip {
		t.Errorf("hazırlık kaydı korunmalıydı, %s geldi", got.LocalStatus())
	}
	if got.ChannelStatus() != "Packaged" {
		t.Errorf("geç gelen rapor yok sayılmalıydı, %q geldi",
			got.ChannelStatus())
	}
}

// Pazaryeri paketlemeyi GERİ ALDIĞINI söylüyor: hazırlık kaydımız da düşer.
// Satıcı pazaryerinin kendi panelinden paketi bozduğunda olan budur.
func TestRevertsToNewWhenMarketplaceUnpacked(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	if err := repo.Upsert(ctx, fetchedOrder(t, 1, 10, "SIP-1", "Open", false)); err != nil {
		t.Fatalf("ilk yazma: %v", err)
	}
	prepare(t, repo, id(10), "PKT-1", "KRG-1")

	if err := repo.Upsert(ctx,
		fetchedOrder(t, 2, 11, "SIP-1", "Unpacked", true)); err != nil {
		t.Fatalf("senkron yazması: %v", err)
	}

	p := readPackage(t, repo, id(10))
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
func TestUnpackClearsStoredCargoCode(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	if err := repo.Upsert(ctx, fetchedOrder(t, 1, 10, "SIP-1", "Open", false)); err != nil {
		t.Fatalf("ilk yazma: %v", err)
	}
	prepare(t, repo, id(10), "PKT-1", "KRG-1")

	o, err := repo.FindOrderByPackage(ctx, seller1, domain.PackageID(id(10)))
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

	got := readPackage(t, repo, id(10))
	if got.CargoCode() != "" || got.TrackingNo() != "" {
		t.Errorf("bozulan pakette kargo kodu silinmeliydi: %q / %q",
			got.CargoCode(), got.TrackingNo())
	}
	if got.LocalStatus() != domain.StatusNew {
		t.Errorf("bozulan paket Yeni olmalı, %s geldi", got.LocalStatus())
	}
}

// Pazaryeri sütunu SEÇİLİ SEKMEYİ DEĞİL, KALAN İŞİ sayıyor: yalnız
// gönderilmeyi bekleyen paketler (yeni + gönderime hazır). Teslim sekmesine
// geçmek sol sütundaki sayıları değiştirmiyor.
func TestMarketplaceCountCountsPendingPackages(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	write := func(oID, pID int, mp domain.Marketplace, orderNo string, d domain.LocalStatus) {
		t.Helper()
		if err := repo.Upsert(ctx, newOrder(t, oID, pID, seller1, mp, orderNo, d)); err != nil {
			t.Fatalf("yazılamadı: %v", err)
		}
	}

	write(1, 10, domain.Trendyol, "TY-1", domain.StatusNew)
	write(2, 11, domain.Trendyol, "TY-2", domain.StatusReadyToShip)
	write(3, 12, domain.Trendyol, "TY-3", domain.StatusDelivered) // sayılmaz
	write(4, 13, domain.Trendyol, "TY-4", domain.StatusCancelled) // sayılmaz
	write(5, 14, domain.Hepsiburada, "HB-1", domain.StatusNew)
	write(6, 15, domain.Hepsiburada, "HB-2", domain.StatusInTransit) // sayılmaz

	read := func(f application.PackageFilter) map[string]int {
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

	expect := func(name string, got map[string]int) {
		t.Helper()
		if got["trendyol"] != 2 {
			t.Errorf("%s: Trendyol 2 beklendi (yeni + gönderime hazır), %d geldi",
				name, got["trendyol"])
		}
		if got["hepsiburada"] != 1 {
			t.Errorf("%s: Hepsiburada 1 beklendi, %d geldi", name, got["hepsiburada"])
		}
	}

	expect("sekme seçilmemiş", read(application.PackageFilter{SellerID: seller1}))

	// Teslim sekmesi seçili: sayılar DEĞİŞMİYOR.
	expect("teslim sekmesi", read(application.PackageFilter{
		SellerID: seller1, Status: domain.StatusDelivered,
	}))

	// Trendyol seçili: Hepsiburada'nın sayısı yine görünüyor.
	expect("trendyol seçili", read(application.PackageFilter{
		SellerID: seller1, Marketplace: domain.Trendyol,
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

// newOrderAt, sipariş tarihi verilebilen tek paketli sipariş kurar.
func newOrderAt(t *testing.T, oID, pID int, seller string, mp domain.Marketplace,
	orderNo string, status domain.LocalStatus, orderedAt time.Time) *domain.Order {
	t.Helper()

	o, err := domain.NewOrder(domain.OrderID(id(oID)), seller,
		domain.ChannelMarketplace, mp, orderNo,
		domain.Customer{FullName: "Ali Veli", City: "İstanbul"}, orderedAt)
	if err != nil {
		t.Fatalf("sipariş kurulamadı: %v", err)
	}
	p, err := domain.NewPackage(domain.PackageID(id(pID)), o.ID(), status,
		[]domain.OrderLine{line(t, "Ürün A", 1, 15000)})
	if err != nil {
		t.Fatalf("paket kurulamadı: %v", err)
	}
	if err := o.AddPackage(p); err != nil {
		t.Fatalf("paket eklenemedi: %v", err)
	}
	return o
}

func TestMissingDetectionStaysWithinCoveredSince(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	now := time.Now().UTC()
	// Tur son 24 saati sordu. 25 saatlik paket aralığın DIŞINDA.
	covered := now.Add(-24 * time.Hour)

	inside := newOrderAt(t, 1, 10, seller1, domain.Hepsiburada, "SIP-ICINDE",
		domain.StatusNew, now.Add(-2*time.Hour))
	inside.Packages()[0].AssignCargo("PKT-ICINDE", "", "hepsiJET", "")

	outside := newOrderAt(t, 2, 20, seller1, domain.Hepsiburada, "SIP-DISINDA",
		domain.StatusNew, now.Add(-25*time.Hour))
	outside.Packages()[0].AssignCargo("PKT-DISINDA", "", "hepsiJET", "")

	for _, o := range []*domain.Order{inside, outside} {
		if err := repo.Upsert(ctx, o); err != nil {
			t.Fatalf("yazılamadı: %v", err)
		}
	}

	// İkisi de turda GÖRÜLMEDİ (seen boş).
	if _, err := repo.MarkMissing(ctx, seller1, domain.Hepsiburada,
		nil, covered, now); err != nil {
		t.Fatalf("tespit hatası: %v", err)
	}

	if !isMissingCandidate(t, pool, id(10)) {
		t.Error("aralığın İÇİNDEKİ paket kayıp adayı olmalı")
	}
	if isMissingCandidate(t, pool, id(20)) {
		t.Error("aralığın DIŞINDAKİ paket kayıp adayı OLMAMALI; " +
			"tur o tarihi hiç sormadı, listede olmaması bir şey kanıtlamıyor")
	}
}

// Bekleme süresi dolsa bile aralığın dışındaki paket iptal EDİLMİYOR.
// İki adımdan yalnız birini sınırlamak kapıyı açık bırakırdı.
func TestKeepsPackageOutsideCoveredRange(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	now := time.Now().UTC()

	o := newOrderAt(t, 1, 10, seller1, domain.Hepsiburada, "SIP-1",
		domain.StatusNew, now.Add(-25*time.Hour))
	o.Packages()[0].AssignCargo("PKT-1", "", "hepsiJET", "")
	if err := repo.Upsert(ctx, o); err != nil {
		t.Fatalf("yazılamadı: %v", err)
	}

	// 1 · Geniş aralıkla aday işaretleniyor.
	if _, err := repo.MarkMissing(ctx, seller1, domain.Hepsiburada,
		nil, now.Add(-48*time.Hour), now); err != nil {
		t.Fatalf("tespit hatası: %v", err)
	}
	if !isMissingCandidate(t, pool, id(10)) {
		t.Fatal("geniş aralıkta aday işaretlenmeliydi")
	}

	// 2 · Aralık daralıyor ve bekleme süresi dolmuş sayılıyor.
	later := now.Add(domain.MissingGracePeriod + time.Minute)
	closed, err := repo.MarkMissing(ctx, seller1, domain.Hepsiburada,
		nil, later.Add(-24*time.Hour), later)
	if err != nil {
		t.Fatalf("tespit hatası: %v", err)
	}
	if closed != 0 {
		t.Errorf("daralan aralıkta iptal olmamalı, %d paket kapatıldı", closed)
	}
	if got := readPackage(t, repo, id(10)).LocalStatus(); got != domain.StatusNew {
		t.Errorf("paket açık kalmalı, %q oldu", got)
	}
}

// Kapsanan aralık SIFIR geçilirse metot çalışmıyor: sıfır "sınır yok"
// demek olur ve tam o sınır yanlış iptali engelliyor.
func TestMissingDetectionReturnsErrorOnZeroCoveredSince(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)

	_, err := repo.MarkMissing(context.Background(), seller1, domain.Hepsiburada,
		nil, time.Time{}, time.Now().UTC())
	if err == nil {
		t.Error("sıfır aralıkla çağrı hata döndürmeli")
	}
}

// isMissingCandidate, paketin kayıp adayı olup olmadığını VERİTABANINDAN okur.
//
// Niçin doğrudan sorgu: missing_since domain'de yok. Kayıp adaylığı
// tespitin kendi defteri, iş kuralı değil — paketin durumunu
// değiştirmiyor, yalnız "ne zamandır görünmüyor" sayacını tutuyor.
func isMissingCandidate(t *testing.T, pool *pgxpool.Pool, pkgID string) bool {
	t.Helper()

	var candidate bool
	err := pool.QueryRow(context.Background(),
		`SELECT missing_since IS NOT NULL FROM orders.packages WHERE id = $1`,
		pkgID).Scan(&candidate)
	if err != nil {
		t.Fatalf("kayıp adaylığı okunamadı: %v", err)
	}
	return candidate
}

// PAKETLENMEMİŞ SİPARİŞ DOĞRUDAN KARGO BİLDİRİMİYLE KAPANIYOR.
//
// Hepsiburada'da paket numarası PAKETLEME ANINDA doğuyor; paketlenmemiş
// sipariş bizde numarasız duruyor. Sunucu, paketlemenin olduğu süre
// boyunca kapalı kalırsa o ara aşamayı hiç görmüyoruz: pazaryeri siparişi
// artık /packages ucunda değil yalnız /shipped ucunda veriyor ve bildirim
// yepyeni bir numarayla geliyor.
//
// Yalnız numaraya bakılsaydı eşleşme bulunamaz, yanına İKİNCİ bir paket
// açılır ve numarasız satır sonsuza kadar "yeni" olarak asılı kalırdı —
// panel bir fazla sipariş gösterirdi. Canlıda olan tam buydu.
func TestMatchesNumberlessPackageWithShipmentReport(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	// Sipariş paketlenmemiş geldi: numarası yok.
	if err := repo.Upsert(ctx,
		fetchedOrder(t, 1, 10, "SIP-1", "Open", false)); err != nil {
		t.Fatalf("numarasız paket yazılamadı: %v", err)
	}

	// Sunucu kapalıyken paketlendi ve kargoya verildi; geri döndüğümüzde
	// yalnız kargo ucu konuşuyor ve elinde yeni bir paket numarası var.
	changed, err := repo.ApplyStatusReports(ctx, seller1, domain.Hepsiburada,
		[]application.PackageStatusReport{{
			MarketplaceOrderNo:   "SIP-1",
			MarketplacePackageID: "PKT-1",
			ChannelStatus:        "Shipped",
			Target:               domain.StatusInTransit,
			CargoCode:            "KRG-1",
			CreateIfMissing:      true,
		}})
	if err != nil {
		t.Fatalf("bildirim işlenemedi: %v", err)
	}
	if changed != 1 {
		t.Errorf("%d paket değişti, 1 bekleniyordu", changed)
	}

	// readPackage paket sayısını da doğruluyor: ikinci satır açılmış olsaydı
	// burada düşerdi.
	p := readPackage(t, repo, id(10))
	if p.LocalStatus() != domain.StatusInTransit {
		t.Errorf("durum %s, kargoda bekleniyordu", p.LocalStatus())
	}
	if p.MarketplacePackageID() != "PKT-1" {
		t.Errorf("paket numarası %q, PKT-1 bekleniyordu",
			p.MarketplacePackageID())
	}

	// İkinci bildirim artık NUMARAYLA eşleşiyor: aynı satır ilerliyor,
	// yeni satır doğmuyor.
	if _, err := repo.ApplyStatusReports(ctx, seller1, domain.Hepsiburada,
		[]application.PackageStatusReport{{
			MarketplaceOrderNo:   "SIP-1",
			MarketplacePackageID: "PKT-1",
			ChannelStatus:        "Delivered",
			Target:               domain.StatusDelivered,
			CreateIfMissing:      true,
		}}); err != nil {
		t.Fatalf("ikinci bildirim işlenemedi: %v", err)
	}
	if readPackage(t, repo, id(10)).LocalStatus() != domain.StatusDelivered {
		t.Error("ikinci bildirim aynı satıra işlenmedi")
	}
}

// BAŞKA SİPARİŞİN numarasız paketine yapışmıyor.
//
// Eşleşme sipariş numarasıyla birlikte aranıyor; yoksa bir siparişin
// kargo bildirimi bambaşka bir siparişin açık paketini kapatırdı.
func TestShipmentReportDoesNotCloseAnotherOrder(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	if err := repo.Upsert(ctx,
		fetchedOrder(t, 1, 10, "SIP-1", "Open", false)); err != nil {
		t.Fatalf("yazılamadı: %v", err)
	}

	// Bildirim BAŞKA bir siparişe ait.
	if _, err := repo.ApplyStatusReports(ctx, seller1, domain.Hepsiburada,
		[]application.PackageStatusReport{{
			MarketplaceOrderNo:   "SIP-2",
			MarketplacePackageID: "PKT-9",
			ChannelStatus:        "Shipped",
			Target:               domain.StatusInTransit,
			CreateIfMissing:      true,
		}}); err != nil {
		t.Fatalf("bildirim işlenemedi: %v", err)
	}

	p := readPackage(t, repo, id(10))
	if p.LocalStatus() != domain.StatusNew {
		t.Errorf("SIP-1 durumu %s oldu; başka siparişin bildirimi "+
			"dokunmamalıydı", p.LocalStatus())
	}
	if p.MarketplacePackageID() != "" {
		t.Errorf("SIP-1 paketine %q numarası yazıldı",
			p.MarketplacePackageID())
	}
}

// BÖLÜNMÜŞ SİPARİŞTE TAHMİN EDİLMİYOR.
//
// Siparişin bir paketi numaralı, öteki hâlâ yer tutucu. Tanımadığı bir
// numarayla gelen kargo bildirimi yer tutucuya YAPIŞMAMALI: hangi parçanın
// kargoya çıktığı oradan okunamaz ve yanlış kalemler kapatılırdı.
//
// Fazladan bir satır kullanıcıya görünür ve düzeltilebilir; yanlış
// birleştirme sessizce yanlış kalır.
func TestDoesNotMatchPlaceholderInSplitOrder(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	// A paketi: numarası var.
	if err := repo.Upsert(ctx,
		fetchedOrder(t, 1, 10, "SIP-1", "Open", false)); err != nil {
		t.Fatalf("A yazılamadı: %v", err)
	}
	prepare(t, repo, id(10), "PKT-A", "KRG-A")

	// B paketi: aynı siparişin ikinci parçası, hâlâ yer tutucu.
	if _, err := pool.Exec(ctx, `
		INSERT INTO orders.packages
			(id, order_id, marketplace_package_id, cargo_code, cargo_carrier,
			 tracking_no, local_status, channel_status)
		VALUES ($1, $2, NULL, NULL, '', '', 'new', 'Open')`,
		id(11), id(1)); err != nil {
		t.Fatalf("B yazılamadı: %v", err)
	}

	// Tanımadığımız bir numarayla kargo bildirimi gelir.
	if _, err := repo.ApplyStatusReports(ctx, seller1, domain.Hepsiburada,
		[]application.PackageStatusReport{{
			MarketplaceOrderNo:   "SIP-1",
			MarketplacePackageID: "PKT-C",
			ChannelStatus:        "Shipped",
			Target:               domain.StatusInTransit,
			CreateIfMissing:      true,
		}}); err != nil {
		t.Fatalf("bildirim işlenemedi: %v", err)
	}

	var status string
	var packageNo *string
	if err := pool.QueryRow(ctx, `
		SELECT local_status, marketplace_package_id
		  FROM orders.packages WHERE id = $1`, id(11)).
		Scan(&status, &packageNo); err != nil {
		t.Fatalf("B okunamadı: %v", err)
	}
	if status != "new" {
		t.Errorf("yer tutucu %s oldu; dokunulmamalıydı", status)
	}
	if packageNo != nil {
		t.Errorf("yer tutucuya %q numarası yazıldı", *packageNo)
	}
}

// ROL:     INBOUND PORT
//          Command handler'larının birim testleri. Sahte depo ve sahte
//          pazaryeri ile iş kurallarını doğrular (ADR-0029, 1. seviye).
// KALIP:   -

package command

import (
	"context"
	"errors"
	"testing"
	"time"

	"fullentegre/modules/order/internal/application"
	"fullentegre/modules/order/internal/domain"
	"fullentegre/pkg/apperr"
)

// --- Sahteler ---

type mockRepo struct {
	orders     map[domain.PackageID]*domain.Order
	cursors    map[string]application.SyncCursor
	upserts    int
	failUpsert bool

	// oldest, en eski açık siparişin tarihi. Pencere hesabı bunu okuyor.
	oldest    time.Time
	oldestErr error

	total    int
	reports  []application.PackageStatusReport
	lineLess []string
	fills    []application.LineFill

	// markMissingCalls, kayıp tespitinin kaç kez çağrıldığı.
	markMissingCalls int
	// lastSeen, kayıp tespitine geçen "turda görülen" listesi.
	lastSeen []string
	// lastCoveredSince, kayıp tespitine geçen tarih tabanı.
	lastCoveredSince time.Time
	countFilters     []application.PackageFilter

	// status, "veritabanındaki" lokal durum. Sahte depo aggregate'i
	// işaretçiyle sakladığı için handler'ın bellekteki değişikliği
	// veritabanına yazılmış gibi görünürdü; koşullu yazma bu ayrı tabloya
	// bakıyor.
	status map[domain.PackageID]domain.LocalStatus
	// claims, başarılı ClaimStatus çağrıları ("from->to").
	claims []string
	// rebuild verilirse FindOrderByPackage her çağrıda YENİ bir aggregate
	// kuruyor (gerçek depo gibi); eşzamanlılık testleri bunu kullanıyor.
	rebuild func(status domain.LocalStatus) *domain.Order
	// beforeSave, koşullu yazmadan hemen önce çalışır; senkron turunun
	// arada durumu değiştirmesini taklit etmek için.
	beforeSave func()
}

func newMockRepo() *mockRepo {
	return &mockRepo{
		orders:  map[domain.PackageID]*domain.Order{},
		cursors: map[string]application.SyncCursor{},
		status:  map[domain.PackageID]domain.LocalStatus{},
	}
}

func (m *mockRepo) add(o *domain.Order) {
	for _, p := range o.Packages() {
		m.orders[p.ID()] = o
		m.status[p.ID()] = p.LocalStatus()
	}
}

func (m *mockRepo) ClaimStatus(_ context.Context, sellerID string, id domain.PackageID,
	from, to domain.LocalStatus) error {
	o, ok := m.orders[id]
	if !ok || o.SellerID() != sellerID {
		return apperr.NotFound("package.not_found", "paket bulunamadı")
	}
	if m.status[id] != from {
		return apperr.Conflict("package.status_changed", "paketin durumu değişti")
	}
	m.status[id] = to
	m.claims = append(m.claims, string(from)+"->"+string(to))
	return nil
}

func (m *mockRepo) SavePackageIf(_ context.Context, sellerID string, p *domain.Package,
	expect application.PackageGuard) (bool, error) {
	if m.beforeSave != nil {
		m.beforeSave()
	}
	if m.failUpsert {
		return false, errors.New("yazılamadı")
	}
	if m.status[p.ID()] != expect.LocalStatus {
		return false, nil
	}
	m.status[p.ID()] = p.LocalStatus()
	m.upserts++
	return true, nil
}

func (m *mockRepo) Upsert(_ context.Context, o *domain.Order) error {
	if m.failUpsert {
		return errors.New("yazılamadı")
	}
	m.upserts++
	m.add(o)
	return nil
}

func (m *mockRepo) FindOrderByPackage(_ context.Context, sellerID string, id domain.PackageID) (*domain.Order, error) {
	if sellerID == "" {
		return nil, apperr.Invalid("order.seller_required", "satıcı kimliği boş olamaz")
	}
	o, ok := m.orders[id]
	if !ok || o.SellerID() != sellerID {
		return nil, apperr.NotFound("package.not_found", "paket bulunamadı")
	}
	if m.rebuild != nil {
		return m.rebuild(m.status[id]), nil
	}
	return o, nil
}

func (m *mockRepo) ListPackages(context.Context, application.PackageFilter) ([]*domain.Order, error) {
	return nil, nil
}
func (m *mockRepo) CountByStatus(context.Context, application.PackageFilter) ([]application.StatusCount, error) {
	return nil, nil
}
func (m *mockRepo) CountByMarketplace(context.Context, application.PackageFilter) ([]application.MarketplaceCount, error) {
	return nil, nil
}
func (m *mockRepo) CountPendingShipment(context.Context) (int, error) { return 0, nil }

// CountPackages, süzgece uyan toplam sayı. Sayfalama testleri filtreyi de
// kaydediyor: toplam sayının sayfa boyundan etkilenmediği böyle ölçülüyor.
func (m *mockRepo) CountPackages(_ context.Context, f application.PackageFilter) (int, error) {
	m.countFilters = append(m.countFilters, f)
	return m.total, nil
}
func (m *mockRepo) OldestOpenOrderedAt(context.Context, string, domain.Marketplace) (time.Time, error) {
	if m.oldestErr != nil {
		return time.Time{}, m.oldestErr
	}
	return m.oldest, nil
}
func (m *mockRepo) LoadCursor(_ context.Context, s string, mp domain.Marketplace, job string) (application.SyncCursor, error) {
	return m.cursors[s+string(mp)+job], nil
}
func (m *mockRepo) SaveCursor(_ context.Context, s string, mp domain.Marketplace, job string, c application.SyncCursor) error {
	m.cursors[s+string(mp)+job] = c
	return nil
}

// mockFetcher, yetenek beyanı ayarlanabilir sahte pazaryeri.
type mockFetcher struct {
	caps   application.Capabilities
	orders []*domain.Order
	more   bool
	err    error
	calls  int

	// windows, Fetch'e geçen pencereler. Pencere hesabını doğrulayan
	// testler bunu okuyor.
	windows []application.SyncWindow
	// reports, Fetch'in döndüreceği kalemsiz durum bildirimleri.
	reports []application.PackageStatusReport

	// cursor, Fetch'in döndüreceği imleç. Sıfır LastSynced "ilerlemedim"
	// demek (FetchResult sözleşmesi).
	cursor application.SyncCursor

	// partialErr, SONUÇLA BİRLİKTE dönen hata. Dilimlenmiş pencerede
	// üçüncü dilim patladığında adapter'ın yaptığı şey bu: eldeki
	// siparişleri ve tamamlanan ilerlemeyi hatayla beraber döndürüyor.
	// err alanından farklı — o, sonucu da boşaltıyor.
	partialErr error

	// noCoveredSince, adapter'ın CoveredSince DÖNDÜRMEDİĞİ hâli.
	// Öntanımlı davranış bildirmek; bildirmemek ayrıca seçiliyor çünkü
	// gerçek adapter'ların yapması gereken şey bildirmek.
	noCoveredSince bool
}

func (f *mockFetcher) Capabilities() application.Capabilities { return f.caps }
func (f *mockFetcher) Fetch(_ context.Context, _ string, _ map[string]string, w application.SyncWindow) (application.FetchResult, error) {
	f.calls++
	f.windows = append(f.windows, w)
	if f.err != nil {
		return application.FetchResult{}, f.err
	}
	out := application.FetchResult{
		Orders: f.orders, Reports: f.reports, HasMore: f.more, Cursor: f.cursor,
	}
	if !f.noCoveredSince {
		// Gerçek adapter'ın yaptığı: sorduğu en eski tarihi bildirmek.
		out.CoveredSince = time.Now().UTC().Add(-180 * 24 * time.Hour)
	}
	return out, f.partialErr
}

// mockPreparer, bildirim yapan sahte pazaryeri.
type mockPreparer struct {
	prepared     application.PreparedPackage
	prepareErr   error
	unpackErr    error
	prepareCalls int
	unpackCalls  int
}

func (p *mockPreparer) Prepare(context.Context, map[string]string, *domain.Order, *domain.Package) (application.PreparedPackage, error) {
	p.prepareCalls++
	if p.prepareErr != nil {
		return application.PreparedPackage{}, p.prepareErr
	}
	return p.prepared, nil
}

func (p *mockPreparer) Unpack(context.Context, map[string]string, *domain.Order, *domain.Package) error {
	p.unpackCalls++
	return p.unpackErr
}

type mockSellers struct{ err error }

func (m mockSellers) ListSellers(context.Context) ([]application.Seller, error) { return nil, nil }
func (m mockSellers) Credentials(context.Context, string, domain.Marketplace) (map[string]string, error) {
	if m.err != nil {
		return nil, m.err
	}
	return map[string]string{"api_key": "k"}, nil
}

// --- Yardımcılar ---

const seller = "satici-1"

func newOrder(t *testing.T, mp domain.Marketplace, status domain.LocalStatus) *domain.Order {
	t.Helper()
	o, err := domain.NewOrder("o1", seller, domain.ChannelMarketplace, mp, "SIP-1",
		domain.Customer{FullName: "Ali"}, time.Now().UTC())
	if err != nil {
		t.Fatalf("sipariş kurulamadı: %v", err)
	}
	l, _ := domain.NewOrderLine("l1", "Ürün", "B1", "S1", 1, 10000, "TRY", "")
	p, err := domain.NewPackage("p1", o.ID(), status, []domain.OrderLine{l})
	if err != nil {
		t.Fatalf("paket kurulamadı: %v", err)
	}
	_ = o.AddPackage(p)
	return o
}

// --- Hazırlama ---

// Bildirim gerektirmeyen pazaryerinde (Trendyol) pazaryerine HİÇBİR ŞEY
// gönderilmiyor; yalnız bizim kaydımız değişiyor.
func TestPreparesWithoutNotifyingMarketplace(t *testing.T) {
	repo := newMockRepo()
	o := newOrder(t, domain.Trendyol, domain.StatusNew)
	repo.add(o)

	fetcher := &mockFetcher{caps: application.Capabilities{
		Marketplace: domain.Trendyol, PreparePushes: false, UnpackSupported: true,
	}}
	preparer := &mockPreparer{}

	h := NewPreparePackageHandler(repo,
		map[domain.Marketplace]application.CapabilityRegistry{domain.Trendyol: fetcher},
		map[domain.Marketplace]application.PackagePreparer{domain.Trendyol: preparer},
		mockSellers{})

	resp, err := h.Handle(context.Background(), &PreparePackageRequest{
		PackageID: "p1", SellerID: seller,
	})
	if err != nil {
		t.Fatalf("hazırlanamadı: %v", err)
	}
	if resp.LocalStatus != string(domain.StatusReadyToShip) {
		t.Errorf("gönderime hazır beklendi, %s geldi", resp.LocalStatus)
	}
	if preparer.prepareCalls != 0 {
		t.Error("bildirim gerektirmeyen pazaryerine istek atıldı")
	}
}

// Bildirim gerektiren pazaryerinde (Hepsiburada) istek atılıyor ve dönen
// kargo kodu pakete işleniyor.
func TestPreparePushesAndStoresCargoCode(t *testing.T) {
	repo := newMockRepo()
	o := newOrder(t, domain.Hepsiburada, domain.StatusNew)
	repo.add(o)

	fetcher := &mockFetcher{caps: application.Capabilities{
		Marketplace: domain.Hepsiburada, PreparePushes: true, UnpackSupported: true,
	}}
	preparer := &mockPreparer{prepared: application.PreparedPackage{
		MarketplacePackageID: "PKT-9", CargoCode: "KRG-9",
		Carrier: "Sürat", TrackingNo: "TRK-9",
	}}

	h := NewPreparePackageHandler(repo,
		map[domain.Marketplace]application.CapabilityRegistry{domain.Hepsiburada: fetcher},
		map[domain.Marketplace]application.PackagePreparer{domain.Hepsiburada: preparer},
		mockSellers{})

	resp, err := h.Handle(context.Background(), &PreparePackageRequest{
		PackageID: "p1", SellerID: seller,
	})
	if err != nil {
		t.Fatalf("hazırlanamadı: %v", err)
	}
	if preparer.prepareCalls != 1 {
		t.Error("bildirim gerektiren pazaryerine istek atılmadı")
	}
	if resp.CargoCode != "KRG-9" || resp.MarketplacePackageID != "PKT-9" {
		t.Error("bildirimden dönen kargo bilgisi işlenmedi")
	}
}

// Bildirim başarısız olursa DURUM DEĞİŞMEMELİ: kullanıcıya yalan
// söylenmiyor, paket Yeni kalıyor.
func TestKeepsStatusWhenPushFails(t *testing.T) {
	repo := newMockRepo()
	o := newOrder(t, domain.Hepsiburada, domain.StatusNew)
	repo.add(o)

	fetcher := &mockFetcher{caps: application.Capabilities{
		Marketplace: domain.Hepsiburada, PreparePushes: true,
	}}
	preparer := &mockPreparer{prepareErr: errors.New("pazaryeri reddetti")}

	h := NewPreparePackageHandler(repo,
		map[domain.Marketplace]application.CapabilityRegistry{domain.Hepsiburada: fetcher},
		map[domain.Marketplace]application.PackagePreparer{domain.Hepsiburada: preparer},
		mockSellers{})

	if _, err := h.Handle(context.Background(), &PreparePackageRequest{
		PackageID: "p1", SellerID: seller,
	}); err == nil {
		t.Fatal("bildirim hatası yukarı taşınmalı")
	}
	if repo.upserts != 0 {
		t.Error("bildirim başarısızken durum yazılmamalı")
	}
}

func TestRejectsPreparingAlreadyReadyPackage(t *testing.T) {
	repo := newMockRepo()
	repo.add(newOrder(t, domain.Trendyol, domain.StatusReadyToShip))

	h := NewPreparePackageHandler(repo,
		map[domain.Marketplace]application.CapabilityRegistry{
			domain.Trendyol: &mockFetcher{caps: application.Capabilities{Marketplace: domain.Trendyol}},
		}, nil, mockSellers{})

	if _, err := h.Handle(context.Background(), &PreparePackageRequest{
		PackageID: "p1", SellerID: seller,
	}); !apperr.IsInvalid(err) {
		t.Errorf("zaten hazır paket reddedilmeli: %v", err)
	}
}

func TestRejectsPrepareWithoutSeller(t *testing.T) {
	h := NewPreparePackageHandler(newMockRepo(), nil, nil, mockSellers{})
	if _, err := h.Handle(context.Background(), &PreparePackageRequest{
		PackageID: "p1",
	}); !apperr.IsInvalid(err) {
		t.Errorf("satıcısız istek reddedilmeli: %v", err)
	}
}

// --- Bozma ---

func TestRejectsUnpackOnUnsupportedMarketplace(t *testing.T) {
	repo := newMockRepo()
	repo.add(newOrder(t, domain.N11, domain.StatusReadyToShip))

	h := NewUnpackPackageHandler(repo,
		map[domain.Marketplace]application.CapabilityRegistry{
			domain.N11: &mockFetcher{caps: application.Capabilities{
				Marketplace: domain.N11, UnpackSupported: false,
			}},
		}, nil, mockSellers{})

	if _, err := h.Handle(context.Background(), &UnpackPackageRequest{
		PackageID: "p1", SellerID: seller,
	}); err == nil {
		t.Error("N11'de bozma reddedilmeli; arayüz düğmeyi göstermese bile " +
			"API'ye doğrudan gelen istek korunmalı")
	}
}

// Bozma kargo kodunu geçersizleştiriyorsa kod siliniyor.
func TestUnpackClearsCargoCode(t *testing.T) {
	repo := newMockRepo()
	o := newOrder(t, domain.Hepsiburada, domain.StatusReadyToShip)
	o.Packages()[0].AssignCargo("PKT-1", "KRG-1", "Sürat", "TRK-1")
	repo.add(o)

	preparer := &mockPreparer{}
	h := NewUnpackPackageHandler(repo,
		map[domain.Marketplace]application.CapabilityRegistry{
			domain.Hepsiburada: &mockFetcher{caps: application.Capabilities{
				Marketplace: domain.Hepsiburada, UnpackSupported: true,
				UnpackPushes: true, UnpackLosesCargoCode: true,
			}},
		},
		map[domain.Marketplace]application.PackagePreparer{domain.Hepsiburada: preparer},
		mockSellers{})

	resp, err := h.Handle(context.Background(), &UnpackPackageRequest{
		PackageID: "p1", SellerID: seller,
	})
	if err != nil {
		t.Fatalf("bozulamadı: %v", err)
	}
	if preparer.unpackCalls != 1 {
		t.Error("bozma pazaryerine bildirilmedi")
	}
	if resp.CargoCode != "" {
		t.Error("kargo kodu geçersizleşmeli ve silinmeli")
	}
	if resp.LocalStatus != string(domain.StatusNew) {
		t.Error("bozulan paket Yeni durumuna dönmeli")
	}
}

// Trendyol'da bozma pazaryerine bildirilmiyor; yalnız bizim kaydımız dönüyor.
func TestUnpacksWithoutNotifyingMarketplace(t *testing.T) {
	repo := newMockRepo()
	o := newOrder(t, domain.Trendyol, domain.StatusReadyToShip)
	o.Packages()[0].AssignCargo("PKT-1", "KRG-1", "", "")
	repo.add(o)

	preparer := &mockPreparer{}
	h := NewUnpackPackageHandler(repo,
		map[domain.Marketplace]application.CapabilityRegistry{
			domain.Trendyol: &mockFetcher{caps: application.Capabilities{
				Marketplace: domain.Trendyol, UnpackSupported: true,
				UnpackPushes: false, UnpackLosesCargoCode: false,
			}},
		},
		map[domain.Marketplace]application.PackagePreparer{domain.Trendyol: preparer},
		mockSellers{})

	resp, err := h.Handle(context.Background(), &UnpackPackageRequest{
		PackageID: "p1", SellerID: seller,
	})
	if err != nil {
		t.Fatalf("bozulamadı: %v", err)
	}
	if preparer.unpackCalls != 0 {
		t.Error("bildirim gerektirmeyen pazaryerine istek atıldı")
	}
	if resp.CargoCode != "KRG-1" {
		t.Error("Trendyol'da kargo kodu korunmalı")
	}
}

// --- Toplu hazırlama ---

// Biri başarısız olunca diğerleri devam etmeli ve kullanıcı hangilerinin
// olmadığını görmeli.
func TestBulkPrepareReportsPartialFailure(t *testing.T) {
	repo := newMockRepo()

	o1 := newOrder(t, domain.Trendyol, domain.StatusNew)
	repo.add(o1)

	// İkinci paket zaten hazır: hazırlanamaz.
	o2, _ := domain.NewOrder("o2", seller, domain.ChannelMarketplace,
		domain.Trendyol, "SIP-2", domain.Customer{}, time.Now())
	l, _ := domain.NewOrderLine("l", "Ü", "", "", 1, 100, "TRY", "")
	p2, _ := domain.NewPackage("p2", o2.ID(), domain.StatusReadyToShip, []domain.OrderLine{l})
	_ = o2.AddPackage(p2)
	repo.add(o2)

	single := NewPreparePackageHandler(repo,
		map[domain.Marketplace]application.CapabilityRegistry{
			domain.Trendyol: &mockFetcher{caps: application.Capabilities{Marketplace: domain.Trendyol}},
		}, nil, mockSellers{})

	h := NewPreparePackagesHandler(single)
	res, err := h.Handle(context.Background(), &PreparePackagesRequest{
		SellerID: seller, PackageIDs: []string{"p1", "p2"},
	})
	if err != nil {
		t.Fatalf("toplu işlem hata döndürmemeli: %v", err)
	}
	if len(res.Results) != 2 {
		t.Fatalf("2 sonuç beklendi, %d geldi", len(res.Results))
	}
	if !res.Results[0].OK {
		t.Error("ilk paket hazırlanmalıydı")
	}
	if res.Results[1].OK {
		t.Error("ikinci paket hazırlanmamalıydı")
	}
	if res.Results[1].Message == "" {
		t.Error("başarısız paketin sebebi kullanıcıya söylenmeli")
	}
}

func TestRejectsBulkPrepareWithEmptySelection(t *testing.T) {
	h := NewPreparePackagesHandler(nil)
	if _, err := h.Handle(context.Background(), &PreparePackagesRequest{
		SellerID: seller,
	}); !apperr.IsInvalid(err) {
		t.Errorf("boş seçim reddedilmeli: %v", err)
	}
}

// --- Senkron ---

func TestSyncAdvancesCursor(t *testing.T) {
	repo := newMockRepo()
	o := newOrder(t, domain.Trendyol, domain.StatusNew)

	fetcher := &mockFetcher{
		caps:   application.Capabilities{Marketplace: domain.Trendyol},
		orders: []*domain.Order{o},
	}
	h := NewSyncOrdersHandler(repo,
		map[domain.Marketplace]application.OrderFetcher{domain.Trendyol: fetcher},
		nil,
		nil,
		mockSellers{})

	res, err := h.Handle(context.Background(), &SyncOrdersRequest{
		SellerID: seller, Marketplace: domain.Trendyol,
	})
	if err != nil {
		t.Fatalf("tur hatası: %v", err)
	}
	if res.Fetched != 1 {
		t.Errorf("1 sipariş beklendi, %d geldi", res.Fetched)
	}
}

// Bir siparişin yazılamaması turu durdurmamalı; diğerleri yazılmaya devam
// etmeli.
func TestSyncContinuesAfterSingleOrderFailure(t *testing.T) {
	repo := newMockRepo()
	repo.failUpsert = true

	fetcher := &mockFetcher{
		caps:   application.Capabilities{Marketplace: domain.Trendyol},
		orders: []*domain.Order{newOrder(t, domain.Trendyol, domain.StatusNew)},
	}
	h := NewSyncOrdersHandler(repo,
		map[domain.Marketplace]application.OrderFetcher{domain.Trendyol: fetcher},
		nil,
		nil,
		mockSellers{})

	res, err := h.Handle(context.Background(), &SyncOrdersRequest{
		SellerID: seller, Marketplace: domain.Trendyol,
	})
	if err != nil {
		t.Fatalf("tur, tek sipariş hatasında düşmemeli: %v", err)
	}
	if res.Fetched != 0 {
		t.Error("yazılamayan sipariş sayılmamalı")
	}
	// Handler log yazamıyor (ADR-0006); yazılamayan siparişin numarasını
	// döndürüyor, loglamaya composition root karar veriyor.
	if len(res.Failed) != 1 {
		t.Errorf("yazılamayan sipariş numarası döndürülmeli: %v", res.Failed)
	}
}

// N11 statü turu: HasMore true dönüyorsa tur bitmemiştir.
func TestSyncCarriesHasMore(t *testing.T) {
	repo := newMockRepo()
	fetcher := &mockFetcher{
		caps: application.Capabilities{Marketplace: domain.N11}, more: true,
	}
	h := NewSyncOrdersHandler(repo,
		map[domain.Marketplace]application.OrderFetcher{domain.N11: fetcher},
		nil,
		nil,
		mockSellers{})

	res, err := h.Handle(context.Background(), &SyncOrdersRequest{
		SellerID: seller, Marketplace: domain.N11,
	})
	if err != nil {
		t.Fatalf("tur hatası: %v", err)
	}
	if !res.HasMore {
		t.Error("N11 statü turu bitmediyse HasMore taşınmalı")
	}
}

func TestRejectsSyncForUnknownMarketplace(t *testing.T) {
	h := NewSyncOrdersHandler(newMockRepo(), nil, nil, nil, mockSellers{})
	if _, err := h.Handle(context.Background(), &SyncOrdersRequest{
		SellerID: seller, Marketplace: "yokboyle",
	}); !apperr.IsInvalid(err) {
		t.Errorf("tanımsız pazaryeri reddedilmeli: %v", err)
	}
}

func TestSyncStopsWithoutCredentials(t *testing.T) {
	fetcher := &mockFetcher{caps: application.Capabilities{Marketplace: domain.Trendyol}}
	h := NewSyncOrdersHandler(newMockRepo(),
		map[domain.Marketplace]application.OrderFetcher{domain.Trendyol: fetcher},
		nil,
		nil,
		mockSellers{err: apperr.NotFound("x", "bağlantı yok")})

	if _, err := h.Handle(context.Background(), &SyncOrdersRequest{
		SellerID: seller, Marketplace: domain.Trendyol,
	}); err == nil {
		t.Error("kimlik bilgisi çözülemezse tur başlamamalı")
	}
	if fetcher.calls != 0 {
		t.Error("kimlik bilgisi olmadan pazaryerine istek atılmamalı")
	}
}

// --- Pazaryerinin ZATEN hazırladığı paket ---
//
// Hepsiburada'da satıcı paketi kendi panelinden paketlemiş olabiliyor; o
// paket bizde hâlâ "yeni" görünür. "Paketi Hazırla" dendiğinde pazaryerine
// istek ATILMIYOR: orada değişecek bir şey yok. Masaüstü de aynı kurala
// bakarak onay kutusu çıkarmıyor; ikisi ayrışırsa kullanıcı onay verdiği
// işlemden başkasını almış olur.
func TestSkipsPushWhenMarketplaceAlreadyPacked(t *testing.T) {
	repo := newMockRepo()
	o := newOrder(t, domain.Hepsiburada, domain.StatusNew)
	o.Packages()[0].SyncFromMarketplace("Packaged", "", false)
	repo.add(o)

	fetcher := &mockFetcher{caps: application.Capabilities{
		Marketplace: domain.Hepsiburada, PreparePushes: true,
		PreparedChannelStatus:   "Packaged",
		AlreadyPreparedStatuses: []string{"Packaged"},
	}}
	preparer := &mockPreparer{}

	h := NewPreparePackageHandler(repo,
		map[domain.Marketplace]application.CapabilityRegistry{domain.Hepsiburada: fetcher},
		map[domain.Marketplace]application.PackagePreparer{domain.Hepsiburada: preparer},
		mockSellers{})

	resp, err := h.Handle(context.Background(),
		&PreparePackageRequest{PackageID: "p1", SellerID: seller})
	if err != nil {
		t.Fatalf("hazırlanamadı: %v", err)
	}
	if preparer.prepareCalls != 0 {
		t.Error("pazaryeri paketi zaten hazırlamış; istek atılmamalıydı")
	}
	if resp.LocalStatus != string(domain.StatusReadyToShip) {
		t.Errorf("bizim kaydımız gönderime hazır olmalı, %q geldi", resp.LocalStatus)
	}
	if resp.PrepareNotifies {
		t.Error("onay kutusu çıkmamalıydı")
	}
}

// Bildirim gidince pazaryerinin durumu BİR SONRAKİ SENKRON TURU BEKLENMEDEN
// yazılıyor. Yazılmazsa panelde "bizde gönderime hazır, pazaryerinde
// paketlenecek" gibi imkânsız bir çift kalıyor.
func TestPrepareWritesMarketplaceStatusImmediately(t *testing.T) {
	repo := newMockRepo()
	o := newOrder(t, domain.Hepsiburada, domain.StatusNew)
	o.Packages()[0].SyncFromMarketplace("Open", domain.StatusNew, false)
	repo.add(o)

	fetcher := &mockFetcher{caps: application.Capabilities{
		Marketplace: domain.Hepsiburada, PreparePushes: true,
		PreparedChannelStatus:   "Packaged",
		AlreadyPreparedStatuses: []string{"Packaged"},
		StatusLabels:            map[string]string{"Packaged": "Gönderime Hazır"},
	}}
	preparer := &mockPreparer{prepared: application.PreparedPackage{
		MarketplacePackageID: "PKT-1", CargoCode: "KRG-1",
	}}

	h := NewPreparePackageHandler(repo,
		map[domain.Marketplace]application.CapabilityRegistry{domain.Hepsiburada: fetcher},
		map[domain.Marketplace]application.PackagePreparer{domain.Hepsiburada: preparer},
		mockSellers{})

	resp, err := h.Handle(context.Background(),
		&PreparePackageRequest{PackageID: "p1", SellerID: seller})
	if err != nil {
		t.Fatalf("hazırlanamadı: %v", err)
	}
	if preparer.prepareCalls != 1 {
		t.Fatalf("pazaryerine bir istek atılmalıydı, %d atıldı", preparer.prepareCalls)
	}
	if resp.ChannelStatus != "Packaged" {
		t.Errorf("pazaryeri durumu hemen yazılmalıydı, %q geldi", resp.ChannelStatus)
	}
	if resp.ChannelStatusLabel != "Gönderime Hazır" {
		t.Errorf("Türkçe karşılık beklenirdi, %q geldi", resp.ChannelStatusLabel)
	}
	if resp.LocalStatus != string(domain.StatusReadyToShip) {
		t.Errorf("lokal durum gönderime hazır olmalı, %q geldi", resp.LocalStatus)
	}
}

// Bozma bildirimi gidince pazaryerindeki paket yok oluyor: durumu ve
// numarası da gitmeli. Numara kalırsa bir sonraki hazırlık isteği "zaten
// paketlenmiş" sanıp pazaryerine hiç gitmiyor.
func TestUnpackClearsMarketplaceStatusAndPackageNumber(t *testing.T) {
	repo := newMockRepo()
	o := newOrder(t, domain.Hepsiburada, domain.StatusReadyToShip)
	o.Packages()[0].AssignCargo("PKT-1", "KRG-1", "Aras", "KRG-1")
	o.Packages()[0].SyncFromMarketplace("Packaged", "", false)
	repo.add(o)

	fetcher := &mockFetcher{caps: application.Capabilities{
		Marketplace:     domain.Hepsiburada,
		UnpackSupported: true, UnpackPushes: true, UnpackLosesCargoCode: true,
		UnpackedChannelStatus: "Unpacked",
	}}
	preparer := &mockPreparer{}

	h := NewUnpackPackageHandler(repo,
		map[domain.Marketplace]application.CapabilityRegistry{domain.Hepsiburada: fetcher},
		map[domain.Marketplace]application.PackagePreparer{domain.Hepsiburada: preparer},
		mockSellers{})

	resp, err := h.Handle(context.Background(),
		&UnpackPackageRequest{PackageID: "p1", SellerID: seller})
	if err != nil {
		t.Fatalf("bozulamadı: %v", err)
	}
	if resp.ChannelStatus != "Unpacked" {
		t.Errorf("pazaryeri durumu hemen yazılmalıydı, %q geldi", resp.ChannelStatus)
	}
	if resp.MarketplacePackageID != "" {
		t.Errorf("pazaryerindeki paket yok oldu; numarası silinmeliydi, %q geldi",
			resp.MarketplacePackageID)
	}
	if resp.CargoCode != "" {
		t.Errorf("kargo kodu silinmeliydi, %q geldi", resp.CargoCode)
	}
}

// ApplyStatusReports, kalemsiz durum bildirimlerini işler. Mock yalnız
// çağrıyı kaydediyor; geçiş kuralı domain testlerinde sınanıyor.
func (m *mockRepo) ApplyStatusReports(_ context.Context, sellerID string,
	_ domain.Marketplace, reports []application.PackageStatusReport) (int, error) {
	if sellerID == "" {
		return 0, apperr.Invalid("order.seller_required", "satıcı kimliği boş olamaz")
	}
	m.reports = append(m.reports, reports...)
	return len(reports), nil
}

// LineLessOrderNos, kalemsiz siparişlerin numaraları.
func (m *mockRepo) LineLessOrderNos(_ context.Context, sellerID string,
	_ domain.Marketplace, limit int) ([]string, error) {
	if sellerID == "" {
		return nil, apperr.Invalid("order.seller_required", "satıcı kimliği boş olamaz")
	}
	if limit <= 0 || len(m.lineLess) == 0 {
		return nil, nil
	}
	if limit > len(m.lineLess) {
		limit = len(m.lineLess)
	}
	return m.lineLess[:limit], nil
}

// FillPackageLines, ayrıntı ucundan gelen kalemleri yazar.
func (m *mockRepo) FillPackageLines(_ context.Context, sellerID string,
	_ domain.Marketplace, fills []application.LineFill) (int, error) {
	if sellerID == "" {
		return 0, apperr.Invalid("order.seller_required", "satıcı kimliği boş olamaz")
	}
	m.fills = append(m.fills, fills...)
	return len(fills), nil
}

// mockClaimFetcher, iade talebi veren sahte pazaryeri.
type mockClaimFetcher struct {
	reports []application.PackageStatusReport
	err     error
	calls   int
}

func (m *mockClaimFetcher) FetchClaims(context.Context, string, map[string]string,
	application.SyncWindow) ([]application.PackageStatusReport, error) {
	m.calls++
	return m.reports, m.err
}

// MarkMissing, kayıp paket tespiti. Testler çağrının yapılıp
// yapılmadığını, hangi listeyle ve hangi tarih tabanıyla yapıldığını
// ölçüyor.
func (m *mockRepo) MarkMissing(_ context.Context, sellerID string,
	_ domain.Marketplace, seen []string, coveredSince, _ time.Time) (int, error) {
	if sellerID == "" {
		return 0, apperr.Invalid("order.seller_required", "satıcı kimliği boş olamaz")
	}
	m.markMissingCalls++
	m.lastSeen = seen
	m.lastCoveredSince = coveredSince
	return 0, nil
}

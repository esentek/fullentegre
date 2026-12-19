// ROL:     INBOUND PORT
//          Query handler'larının birim testleri. Sahte depo ile okuma
//          davranışını doğrular (ADR-0029, 1. seviye).
// KALIP:   -

package query

import (
	"context"
	"testing"
	"time"

	"fullentegre/modules/order/internal/application"
	"fullentegre/modules/order/internal/domain"
	"fullentegre/pkg/apperr"
)

// --- Sahteler ---

type mockRepo struct {
	orders       []*domain.Order
	lastFilter   application.PackageFilter
	statusCounts []application.StatusCount
	mpCounts     []application.MarketplaceCount
	pending      int

	// total, CountPackages'ın döndüreceği toplam.
	total int
	// countFilters, toplam sayı sorgusuna geçen süzgeçler.
	countFilters []application.PackageFilter
}

func (m *mockRepo) Upsert(context.Context, *domain.Order) error { return nil }
func (m *mockRepo) ClaimStatus(context.Context, string, domain.PackageID, domain.LocalStatus, domain.LocalStatus) error {
	return nil
}
func (m *mockRepo) SavePackageIf(context.Context, string, *domain.Package, application.PackageGuard) (bool, error) {
	return true, nil
}

func (m *mockRepo) FindOrderByPackage(_ context.Context, sellerID string, id domain.PackageID) (*domain.Order, error) {
	if sellerID == "" {
		return nil, apperr.Invalid("order.seller_required", "satıcı kimliği boş olamaz")
	}
	for _, o := range m.orders {
		for _, p := range o.Packages() {
			if p.ID() == id {
				return o, nil
			}
		}
	}
	return nil, apperr.NotFound("package.not_found", "paket bulunamadı")
}

func (m *mockRepo) ListPackages(_ context.Context, f application.PackageFilter) ([]*domain.Order, error) {
	m.lastFilter = f
	if err := m.requireSeller(f); err != nil {
		return nil, err
	}
	return m.orders, nil
}

// requireSeller, GERÇEK deponun kayıt sahipliği kuralını taklit eder (ADR-0036).
//
// Niçin mock'ta da var: mock bu kuralı uygulamazsa "satıcısız sorgu
// reddedilmeli" diyen test gerçekte reddedilmeyen bir yolda da geçer. Mock
// gerçeğinden daha hoşgörülü olduğu anda test anlamını yitiriyor.
func (m *mockRepo) requireSeller(f application.PackageFilter) error {
	if f.SellerID == "" {
		return apperr.Invalid("order.seller_required", "satıcı kimliği boş olamaz")
	}
	return nil
}
func (m *mockRepo) CountByStatus(_ context.Context, f application.PackageFilter) ([]application.StatusCount, error) {
	m.lastFilter = f
	return m.statusCounts, nil
}
func (m *mockRepo) CountByMarketplace(context.Context, application.PackageFilter) ([]application.MarketplaceCount, error) {
	return m.mpCounts, nil
}
func (m *mockRepo) CountPendingShipment(context.Context) (int, error) { return m.pending, nil }

// CountPackages, süzgece uyan toplam sayı. Sayfalama testleri süzgeci de
// kaydediyor: toplam sayının sayfa boyundan etkilenmediği böyle ölçülüyor.
func (m *mockRepo) CountPackages(_ context.Context, f application.PackageFilter) (int, error) {
	if err := m.requireSeller(f); err != nil {
		return 0, err
	}
	m.countFilters = append(m.countFilters, f)
	return m.total, nil
}
func (m *mockRepo) OldestOpenOrderedAt(context.Context, string, domain.Marketplace) (time.Time, error) {
	return time.Time{}, nil
}
func (m *mockRepo) LoadCursor(context.Context, string, domain.Marketplace, string) (application.SyncCursor, error) {
	return application.SyncCursor{}, nil
}
func (m *mockRepo) SaveCursor(context.Context, string, domain.Marketplace, string, application.SyncCursor) error {
	return nil
}

// mockCaps, yalnız DAVRANIŞ BEYANI veren sahte pazaryeri.
//
// Eskiden burada bir Fetch metodu da vardı — sorgu handler'ları sipariş
// çekebilen bir arayüz istediği için. Hiçbir sorgu testi onu çağırmıyordu;
// yalnız derleyiciyi susturmak için duruyordu. Arayüz ayrıldığı için artık
// gerekmiyor.
type mockCaps struct{ caps application.Capabilities }

func (f *mockCaps) Capabilities() application.Capabilities { return f.caps }

type mockSellers struct{ list []application.Seller }

func (m mockSellers) ListSellers(context.Context) ([]application.Seller, error) {
	return m.list, nil
}
func (m mockSellers) Credentials(context.Context, string, domain.Marketplace) (map[string]string, error) {
	return nil, nil
}

const seller = "satici-1"

func newOrder(t *testing.T, mp domain.Marketplace, status domain.LocalStatus) *domain.Order {
	t.Helper()
	o, _ := domain.NewOrder("o1", seller, domain.ChannelMarketplace, mp, "SIP-1",
		domain.Customer{FullName: "Ali", City: "İstanbul"}, time.Now().UTC())
	l, _ := domain.NewOrderLine("l1", "Ürün", "B1", "S1", 2, 15000, "TRY", "")
	p, _ := domain.NewPackage("p1", o.ID(), status, []domain.OrderLine{l})
	p.AssignCargo("PKT-1", "KRG-1", "Sürat", "TRK-1")
	p.SyncFromMarketplace("Picking", status, false)
	_ = o.AddPackage(p)
	return o
}

func fetchers(caps application.Capabilities) map[domain.Marketplace]application.CapabilityRegistry {
	return map[domain.Marketplace]application.CapabilityRegistry{
		caps.Marketplace: &mockCaps{caps: caps},
	}
}

// --- Liste ---

// Panel tek istekte hem satırları hem sayaçları alıyor.
func TestListReturnsRowsWithCounts(t *testing.T) {
	repo := &mockRepo{
		orders: []*domain.Order{newOrder(t, domain.Trendyol, domain.StatusNew)},
		statusCounts: []application.StatusCount{
			{Status: domain.StatusNew, Count: 3},
			{Status: domain.StatusInTransit, Count: 5},
		},
		mpCounts: []application.MarketplaceCount{
			{Marketplace: domain.Trendyol, Count: 2},
		},
	}
	h := NewListPackagesHandler(repo, fetchers(application.Capabilities{
		Marketplace: domain.Trendyol, UnpackSupported: true,
	}))

	res, err := h.Handle(context.Background(), &ListPackagesRequest{SellerID: seller})
	if err != nil {
		t.Fatalf("liste hatası: %v", err)
	}
	if len(res.Packages) != 1 {
		t.Fatalf("1 paket beklendi, %d geldi", len(res.Packages))
	}
	if len(res.StatusCounts) != 2 || len(res.MarketplaceCounts) != 1 {
		t.Error("sayaçlar aynı yanıtta dönmeli")
	}
}

// Her satırda İKİ DURUM birden taşınıyor; biri diğerine çevrilmiyor.
func TestRowCarriesBothStatuses(t *testing.T) {
	repo := &mockRepo{orders: []*domain.Order{newOrder(t, domain.Trendyol, domain.StatusNew)}}
	h := NewListPackagesHandler(repo, fetchers(application.Capabilities{
		Marketplace: domain.Trendyol,
	}))

	res, _ := h.Handle(context.Background(), &ListPackagesRequest{SellerID: seller})
	p := res.Packages[0]

	if p.LocalStatus != string(domain.StatusNew) {
		t.Errorf("lokal durum yanlış: %s", p.LocalStatus)
	}
	if p.ChannelStatus != "Picking" {
		t.Errorf("pazaryerinin HAM durumu korunmalı, %q geldi", p.ChannelStatus)
	}
	if p.Marketplace != string(domain.Trendyol) {
		t.Error("pazaryeri adı taşınmalı")
	}
}

// Satır, kalemlerini ve toplam tutarını taşıyor.
func TestRowCarriesOrderLinesAndTotal(t *testing.T) {
	repo := &mockRepo{orders: []*domain.Order{newOrder(t, domain.Trendyol, domain.StatusNew)}}
	h := NewListPackagesHandler(repo, fetchers(application.Capabilities{Marketplace: domain.Trendyol}))

	res, _ := h.Handle(context.Background(), &ListPackagesRequest{SellerID: seller})
	p := res.Packages[0]

	if len(p.Lines) != 1 {
		t.Fatalf("1 kalem beklendi, %d geldi", len(p.Lines))
	}
	if p.Lines[0].Total != 30000 {
		t.Errorf("kalem toplamı 30000 beklendi, %d geldi", p.Lines[0].Total)
	}
	if p.Total != 30000 {
		t.Errorf("paket toplamı 30000 beklendi, %d geldi", p.Total)
	}
}

// Sipariş paneli yalnız pazaryeri kanalını gösteriyor.
func TestListShowsOnlyMarketplaceChannel(t *testing.T) {
	repo := &mockRepo{}
	h := NewListPackagesHandler(repo, nil)
	_, _ = h.Handle(context.Background(), &ListPackagesRequest{SellerID: seller})

	if repo.lastFilter.Channel != domain.ChannelMarketplace {
		t.Errorf("kanal süzgeci pazaryeri olmalı, %q geldi", repo.lastFilter.Channel)
	}
}

func TestRejectsInvalidStatusFilter(t *testing.T) {
	h := NewListPackagesHandler(&mockRepo{}, nil)
	if _, err := h.Handle(context.Background(), &ListPackagesRequest{
		SellerID: seller, Status: "uydurma",
	}); !apperr.IsInvalid(err) {
		t.Errorf("tanımsız durum reddedilmeli: %v", err)
	}
}

func TestRejectsInvalidDateFilter(t *testing.T) {
	h := NewListPackagesHandler(&mockRepo{}, nil)
	if _, err := h.Handle(context.Background(), &ListPackagesRequest{
		SellerID: seller, DateFrom: "01.03.2026",
	}); !apperr.IsInvalid(err) {
		t.Errorf("hatalı tarih biçimi reddedilmeli: %v", err)
	}
}

// Tarih süzgeci gün sınırlarını yerel saate göre kuruyor: "bugünün
// siparişleri" beklenen kümeyi vermeli.
func TestDateFilterUsesLocalDayBoundaries(t *testing.T) {
	repo := &mockRepo{}
	h := NewListPackagesHandler(repo, nil)
	_, err := h.Handle(context.Background(), &ListPackagesRequest{
		SellerID: seller, DateFrom: "2026-03-01", DateTo: "2026-03-01",
	})
	if err != nil {
		t.Fatalf("süzgeç hatası: %v", err)
	}

	// 2026-03-01 00:00 İstanbul = 2026-02-28 21:00 UTC
	wantFrom := time.Date(2026, 2, 28, 21, 0, 0, 0, time.UTC)
	if !repo.lastFilter.OrderedFrom.Equal(wantFrom) {
		t.Errorf("başlangıç %v beklendi, %v geldi", wantFrom, repo.lastFilter.OrderedFrom)
	}
	if !repo.lastFilter.OrderedTo.After(repo.lastFilter.OrderedFrom) {
		t.Error("bitiş günün sonunu kapsamalı")
	}
}

// --- İşlem düğmeleri ---

// Hangi düğmenin görüneceğine SUNUCU karar veriyor; masaüstünde pazaryeri
// adı geçen koşul yazılmıyor.
func TestDerivesActionsFromCapabilities(t *testing.T) {
	cases := []struct {
		name    string
		status  domain.LocalStatus
		caps    application.Capabilities
		prepare bool
		unpack  bool
		label   bool
	}{
		{"yeni paket hazırlanabilir", domain.StatusNew,
			application.Capabilities{Marketplace: domain.Trendyol, UnpackSupported: true},
			true, false, false},
		{"hazır paket bozulabilir", domain.StatusReadyToShip,
			application.Capabilities{Marketplace: domain.Trendyol, UnpackSupported: true},
			false, true, true},
		{"bozma desteklenmiyorsa gösterilmez", domain.StatusReadyToShip,
			application.Capabilities{Marketplace: domain.N11, UnpackSupported: false},
			false, false, true},
		{"kargodaki pakette işlem yok", domain.StatusInTransit,
			application.Capabilities{Marketplace: domain.Trendyol, UnpackSupported: true},
			false, false, false},
	}

	for _, d := range cases {
		t.Run(d.name, func(t *testing.T) {
			repo := &mockRepo{orders: []*domain.Order{newOrder(t, d.caps.Marketplace, d.status)}}
			h := NewListPackagesHandler(repo, fetchers(d.caps))

			res, _ := h.Handle(context.Background(), &ListPackagesRequest{SellerID: seller})
			p := res.Packages[0]

			if p.CanPrepare != d.prepare {
				t.Errorf("CanPrepare %v beklendi, %v geldi", d.prepare, p.CanPrepare)
			}
			if p.CanUnpack != d.unpack {
				t.Errorf("CanUnpack %v beklendi, %v geldi", d.unpack, p.CanUnpack)
			}
			if p.CanLabel != d.label {
				t.Errorf("CanLabel %v beklendi, %v geldi", d.label, p.CanLabel)
			}
		})
	}
}

// Beyanı olmayan pazaryerinde durum değiştiren işlem sunulmuyor.
func TestOffersNoActionsWithoutCapabilities(t *testing.T) {
	repo := &mockRepo{orders: []*domain.Order{newOrder(t, "bilinmeyen", domain.StatusNew)}}
	h := NewListPackagesHandler(repo, nil) // hiç beyan yok

	res, _ := h.Handle(context.Background(), &ListPackagesRequest{SellerID: seller})
	if res.Packages[0].CanPrepare {
		t.Error("beyanı olmayan pazaryerinde hazırlama sunulmamalı")
	}
}

// Etiket kuralı istisnasız: yalnız gönderime hazır pakete.
func TestOffersLabelOnlyForReadyToShipPackage(t *testing.T) {
	repo := &mockRepo{orders: []*domain.Order{newOrder(t, domain.Pazarama, domain.StatusNew)}}
	h := NewListPackagesHandler(repo, fetchers(application.Capabilities{
		Marketplace:    domain.Pazarama,
		CargoCodeAtNew: true, // kod var ama yine de etiket basılmaz
	}))

	res, _ := h.Handle(context.Background(), &ListPackagesRequest{SellerID: seller})
	if res.Packages[0].CanLabel {
		t.Error("kargo kodu yenide gelse bile hazırlık onaylanmadan etiket basılmaz")
	}
}

// --- Ayrıntı ---

func TestDetailReturnsSinglePackage(t *testing.T) {
	repo := &mockRepo{orders: []*domain.Order{newOrder(t, domain.Trendyol, domain.StatusNew)}}
	h := NewGetPackageHandler(repo, fetchers(application.Capabilities{Marketplace: domain.Trendyol}))

	res, err := h.Handle(context.Background(), &GetPackageRequest{
		PackageID: "p1", SellerID: seller,
	})
	if err != nil {
		t.Fatalf("ayrıntı hatası: %v", err)
	}
	if res.ID != "p1" {
		t.Error("yanlış paket döndü")
	}
	if res.CustomerName != "Ali" || res.CustomerCity != "İstanbul" {
		t.Error("müşteri bilgileri taşınmalı")
	}
}

func TestRejectsDetailWithoutSeller(t *testing.T) {
	h := NewGetPackageHandler(&mockRepo{}, nil)
	if _, err := h.Handle(context.Background(), &GetPackageRequest{
		PackageID: "p1",
	}); !apperr.IsInvalid(err) {
		t.Errorf("satıcısız istek reddedilmeli: %v", err)
	}
}

// --- Satıcılar ---

// Sekmede kanal satıcı adı yazıyor; girilmemişse unvana düşülüyor.
func TestSellerNameComesFromChannelSellerName(t *testing.T) {
	h := NewListSellersHandler(mockSellers{list: []application.Seller{
		{ID: "1", ChannelName: "Acme Mağaza", Title: "Acme Ltd.", IsOwner: true,
			Marketplaces: []domain.Marketplace{domain.Trendyol}},
		{ID: "2", ChannelName: "", Title: "Beta Ltd."},
	}})

	res, err := h.Handle(context.Background(), &ListSellersRequest{})
	if err != nil {
		t.Fatalf("satıcı listesi hatası: %v", err)
	}
	if (*res)[0].Name != "Acme Mağaza" {
		t.Errorf("kanal satıcı adı kullanılmalı, %q geldi", (*res)[0].Name)
	}
	if !(*res)[0].IsOwner {
		t.Error("firma kaydı işaretlenmeli")
	}
	if (*res)[1].Name != "Beta Ltd." {
		t.Error("kanal adı boşsa unvana düşülmeli; sekme adsız kalmamalı")
	}
}

// --- Bekleyen sayacı ---

func TestReturnsPendingShipmentCount(t *testing.T) {
	h := NewPendingShipmentCountHandler(&mockRepo{pending: 17})
	res, err := h.Handle(context.Background(), &PendingShipmentCountRequest{})
	if err != nil {
		t.Fatalf("sayaç hatası: %v", err)
	}
	if res.Count != 17 {
		t.Errorf("17 beklendi, %d geldi", res.Count)
	}
}

// --- Yetenek tablosu ---

// Tablo adapter beyanından üretiliyor, elle yazılmıyor.
func TestBuildsCapabilityTableFromDeclarations(t *testing.T) {
	h := NewListCapabilitiesHandler(map[domain.Marketplace]application.CapabilityRegistry{
		domain.Trendyol: &mockCaps{caps: application.Capabilities{
			Marketplace: domain.Trendyol, UnpackSupported: true, CargoCodeAtNew: true,
		}},
		domain.N11: &mockCaps{caps: application.Capabilities{
			Marketplace: domain.N11, PreparePushes: true, UnpackSupported: false,
		}},
	})

	res, err := h.Handle(context.Background(), &ListCapabilitiesRequest{})
	if err != nil {
		t.Fatalf("tablo hatası: %v", err)
	}
	if len(*res) != 2 {
		t.Fatalf("2 satır beklendi, %d geldi", len(*res))
	}

	// Sıra kararlı olmalı; map gezintisi her çağrıda farklı sıra veriyor.
	if (*res)[0].Marketplace != string(domain.N11) {
		t.Errorf("sıralama kararlı olmalı, ilk satır %q geldi", (*res)[0].Marketplace)
	}
	if (*res)[0].UnpackSupported {
		t.Error("N11'de bozma desteklenmiyor olarak görünmeli")
	}
}

// Pazaryerinin ham durumu yanıtta Türkçesiyle birlikte gidiyor. Sözlük
// adapter beyanından geliyor; karşılığı olmayan değer olduğu gibi kalıyor.
func TestReturnsMarketplaceStatusWithTurkishLabel(t *testing.T) {
	caps := application.Capabilities{
		Marketplace:  domain.Hepsiburada,
		StatusLabels: map[string]string{"Open": "Paketlenecek"},
	}

	o, p := samplePackage(t, "Open")
	r := application.ToPackageResponse(o, p, caps, time.Now())
	if r.ChannelStatusLabel != "Paketlenecek" {
		t.Errorf("ham durumun karşılığı gönderilmeli: %q", r.ChannelStatusLabel)
	}
	if r.ChannelStatus != "Open" {
		t.Errorf("ham durum da korunmalı: %q", r.ChannelStatus)
	}

	// Sözlükte olmayan değer kaybolmuyor.
	o2, p2 := samplePackage(t, "BilinmeyenDurum")
	r2 := application.ToPackageResponse(o2, p2, caps, time.Now())
	if r2.ChannelStatusLabel != "BilinmeyenDurum" {
		t.Errorf("tanınmayan durum olduğu gibi gösterilmeli: %q",
			r2.ChannelStatusLabel)
	}
}

// samplePackage, verilen ham durumla tek kalemli bir paket kurar.
func samplePackage(t *testing.T, raw string) (*domain.Order, *domain.Package) {
	t.Helper()
	o, err := domain.NewOrder(domain.OrderID("o1"), "satici-1",
		domain.ChannelMarketplace, domain.Hepsiburada, "SIP-1",
		domain.Customer{FullName: "Ali"}, time.Now())
	if err != nil {
		t.Fatalf("sipariş kurulamadı: %v", err)
	}
	l, err := domain.NewOrderLine("L1", "Ürün", "", "SKU", 1, 100, "TRY", "")
	if err != nil {
		t.Fatalf("kalem kurulamadı: %v", err)
	}
	p, err := domain.NewPackage(domain.PackageID("p1"), o.ID(),
		domain.StatusNew, []domain.OrderLine{l})
	if err != nil {
		t.Fatalf("paket kurulamadı: %v", err)
	}
	p.SyncFromMarketplace(raw, "", true)
	return o, p
}

// --- Onay kutusunun koşulu ---
//
// "Paketi Hazırla" onayı, pazaryerinde GERÇEKTEN bir şey değişecekse
// çıkıyor. Pazaryeri paketi zaten hazırlamışsa istek bile atılmıyor;
// kullanıcıya olmayacak bir değişiklik için onay sorulmuyor.
func TestNoConfirmationWhenMarketplaceAlreadyPacked(t *testing.T) {
	caps := application.Capabilities{
		Marketplace:             domain.Hepsiburada,
		PreparePushes:           true,
		AlreadyPreparedStatuses: []string{"Packaged", "ReadyToShip"},
	}

	cases := []struct {
		rawStatus string
		want      bool
	}{
		{"Open", true},      // paketlenecek: istek gidecek, onay çıkacak
		{"Unpacked", true},  // bozulmuş: yeniden paketlenecek
		{"Packaged", false}, // zaten hazır: değişecek bir şey yok
		{"ReadyToShip", false},
		{"", true}, // durum bilinmiyor: güvenli taraf, onay sor
	}

	for _, tt := range cases {
		t.Run(tt.rawStatus, func(t *testing.T) {
			o, p := samplePackage(t, tt.rawStatus)
			r := application.ToPackageResponse(o, p, caps, time.Now())
			if r.PrepareNotifies != tt.want {
				t.Errorf("%q için prepare_notifies %v beklendi, %v geldi",
					tt.rawStatus, tt.want, r.PrepareNotifies)
			}
		})
	}
}

// Bildirim yapmayan pazaryerinde (Trendyol) onay hiç çıkmıyor: hazırlık
// tamamen bizim defterimizde kalıyor.
func TestNoConfirmationWhenMarketplaceIsNotNotified(t *testing.T) {
	o, p := samplePackage(t, "Created")
	r := application.ToPackageResponse(o, p, application.Capabilities{
		Marketplace: domain.Trendyol, PreparePushes: false,
	}, time.Now())

	if r.PrepareNotifies {
		t.Error("bildirim yapmayan pazaryerinde onay kutusu çıkmamalı")
	}
}

// Bozma onayı, pazaryerinde paket varsa bildirimli. Paket yoksa bozacak bir
// şey de yok.
func TestUnpackConfirmationOnlyWhenPackageExistsOnMarketplace(t *testing.T) {
	caps := application.Capabilities{
		Marketplace:  domain.Hepsiburada,
		UnpackPushes: true, UnpackSupported: true,
	}

	o, p := samplePackage(t, "Open")
	if application.ToPackageResponse(o, p, caps, time.Now()).UnpackNotifies {
		t.Error("pazaryerinde paket yokken bozma bildirimi olmamalı")
	}

	p.AssignCargo("PKT-1", "KRG-1", "Aras", "KRG-1")
	if !application.ToPackageResponse(o, p, caps, time.Now()).UnpackNotifies {
		t.Error("pazaryerinde paket varken bozma bildirimi olmalı")
	}
}

// ApplyStatusReports, sorgu tarafının kullanmadığı yol. Arayüzü karşılamak
// için duruyor.
func (m *mockRepo) ApplyStatusReports(context.Context, string,
	domain.Marketplace, []application.PackageStatusReport) (int, error) {
	return 0, nil
}

// LineLessOrderNos, sorgu tarafının kullanmadığı yol.
func (m *mockRepo) LineLessOrderNos(context.Context, string,
	domain.Marketplace, int) ([]string, error) {
	return nil, nil
}

// FillPackageLines, sorgu tarafının kullanmadığı yol.
func (m *mockRepo) FillPackageLines(context.Context, string,
	domain.Marketplace, []application.LineFill) (int, error) {
	return 0, nil
}

// MarkMissing, sorgu tarafının kullanmadığı yol.
func (m *mockRepo) MarkMissing(context.Context, string, domain.Marketplace,
	[]string, time.Time, time.Time) (int, error) {
	return 0, nil
}

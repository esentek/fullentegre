// ROL:     INBOUND PORT
//          Komutların koruma testleri: toplu istek sınırı, aynı pakete
//          eşzamanlı ikinci istek, yavaş komutun senkronu ezmemesi ve
//          taşıyıcı adının sunucuda çözülmesi (ADR-0029, 1. seviye).
// KALIP:   -

package command

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"fullentegre/modules/order/internal/application"
	"fullentegre/modules/order/internal/domain"
	"fullentegre/pkg/apperr"
)

// --- Toplu istek sınırı ---

func manyIDs(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("p%d", i)
	}
	return out
}

func TestBulkCommandsRejectOversizedSelection(t *testing.T) {
	ctx := context.Background()
	tooMany := MaxBatchSize + 1

	prep := NewPreparePackagesHandler(NewPreparePackageHandler(newMockRepo(), nil, nil, mockSellers{}))
	if _, err := prep.Handle(ctx, &PreparePackagesRequest{
		SellerID: seller, PackageIDs: manyIDs(tooMany),
	}); !apperr.IsInvalid(err) || apperr.CodeOf(err) != "package.batch_too_large" {
		t.Errorf("toplu hazırlık sınırı aşınca reddedilmeli: %v", err)
	}

	unpack := NewUnpackPackagesHandler(NewUnpackPackageHandler(newMockRepo(), nil, nil, mockSellers{}))
	if _, err := unpack.Handle(ctx, &UnpackPackagesRequest{
		SellerID: seller, PackageIDs: manyIDs(tooMany),
	}); !apperr.IsInvalid(err) || apperr.CodeOf(err) != "package.batch_too_large" {
		t.Errorf("toplu bozma sınırı aşınca reddedilmeli: %v", err)
	}

	sels := make([]CarrierSelection, tooMany)
	for i := range sels {
		sels[i] = CarrierSelection{PackageID: fmt.Sprintf("p%d", i), CarrierCode: "X"}
	}
	carriers := NewChangeCarriersHandler(NewChangeCarrierHandler(newMockRepo(), nil, nil, mockSellers{}))
	if _, err := carriers.Handle(ctx, &ChangeCarriersRequest{
		SellerID: seller, Selections: sels,
	}); !apperr.IsInvalid(err) || apperr.CodeOf(err) != "package.batch_too_large" {
		t.Errorf("toplu kargo değişikliği sınırı aşınca reddedilmeli: %v", err)
	}
}

// Sınırın tam üstü değil tam kendisi kabul ediliyor: tek tek sonuçlar
// dönüyor (paketler yok, hepsi "bulunamadı").
func TestBulkPrepareAcceptsExactlyMaxBatch(t *testing.T) {
	prep := NewPreparePackagesHandler(NewPreparePackageHandler(newMockRepo(), nil, nil, mockSellers{}))
	res, err := prep.Handle(context.Background(), &PreparePackagesRequest{
		SellerID: seller, PackageIDs: manyIDs(MaxBatchSize),
	})
	if err != nil {
		t.Fatalf("sınırdaki seçim kabul edilmeli: %v", err)
	}
	if len(res.Results) != MaxBatchSize {
		t.Errorf("%d sonuç beklendi, %d geldi", MaxBatchSize, len(res.Results))
	}
}

// --- Eşzamanlılık ---

// reentrantPreparer, pazaryeri çağrısı sürerken AYNI pakete ikinci bir
// hazırlık isteği gönderir: iki kullanıcının aynı anda basması.
type reentrantPreparer struct {
	calls  int
	second func() error
	inner  error
}

func (p *reentrantPreparer) Prepare(context.Context, map[string]string, *domain.Order, *domain.Package) (application.PreparedPackage, error) {
	p.calls++
	if p.calls == 1 && p.second != nil {
		p.inner = p.second()
	}
	return application.PreparedPackage{MarketplacePackageID: "PKT-1"}, nil
}

func (p *reentrantPreparer) Unpack(context.Context, map[string]string, *domain.Order, *domain.Package) error {
	return nil
}

func TestConcurrentPrepareCallsMarketplaceOnce(t *testing.T) {
	repo := newMockRepo()
	repo.add(newOrder(t, domain.Hepsiburada, domain.StatusNew))
	// Her okuma yeni bir aggregate kuruyor; ikinci istek de "yeni" okuyor.
	repo.rebuild = func(s domain.LocalStatus) *domain.Order {
		return newOrder(t, domain.Hepsiburada, domain.StatusNew)
	}

	fetcher := &mockFetcher{caps: application.Capabilities{
		Marketplace: domain.Hepsiburada, PreparePushes: true,
	}}
	preparer := &reentrantPreparer{}
	h := NewPreparePackageHandler(repo,
		map[domain.Marketplace]application.CapabilityRegistry{domain.Hepsiburada: fetcher},
		map[domain.Marketplace]application.PackagePreparer{domain.Hepsiburada: preparer},
		mockSellers{})

	preparer.second = func() error {
		_, err := h.Handle(context.Background(), &PreparePackageRequest{PackageID: "p1", SellerID: seller})
		return err
	}

	if _, err := h.Handle(context.Background(), &PreparePackageRequest{
		PackageID: "p1", SellerID: seller,
	}); err != nil {
		t.Fatalf("ilk istek başarılı olmalı: %v", err)
	}
	if !apperr.IsConflict(preparer.inner) {
		t.Errorf("ikinci istek Conflict almalıydı: %v", preparer.inner)
	}
	if preparer.calls != 1 {
		t.Errorf("pazaryerine bir kez gidilmeliydi, %d kez gidildi", preparer.calls)
	}
}

// Pazaryeri reddederse sahiplenme geri alınıyor: paket Yeni kalıyor ve
// tekrar denenebiliyor.
func TestFailedPushReleasesClaim(t *testing.T) {
	repo := newMockRepo()
	repo.add(newOrder(t, domain.Hepsiburada, domain.StatusNew))

	h := NewPreparePackageHandler(repo,
		map[domain.Marketplace]application.CapabilityRegistry{
			domain.Hepsiburada: &mockFetcher{caps: application.Capabilities{
				Marketplace: domain.Hepsiburada, PreparePushes: true,
			}},
		},
		map[domain.Marketplace]application.PackagePreparer{
			domain.Hepsiburada: &mockPreparer{prepareErr: errors.New("reddetti")},
		}, mockSellers{})

	if _, err := h.Handle(context.Background(), &PreparePackageRequest{
		PackageID: "p1", SellerID: seller,
	}); err == nil {
		t.Fatal("bildirim hatası yukarı taşınmalı")
	}
	if got := repo.status["p1"]; got != domain.StatusNew {
		t.Errorf("sahiplenme geri alınmalıydı, durum %s", got)
	}
}

// Yavaş komut pazaryerinden dönerken senkron turu paketi ilerletmiş
// (kargoya çıkmış). Komut eski hâliyle onun üstüne yazmamalı.
func TestStaleCommandDoesNotOverwriteSync(t *testing.T) {
	repo := newMockRepo()
	repo.add(newOrder(t, domain.Trendyol, domain.StatusNew))
	repo.beforeSave = func() { repo.status["p1"] = domain.StatusInTransit }

	h := NewPreparePackageHandler(repo,
		map[domain.Marketplace]application.CapabilityRegistry{
			domain.Trendyol: &mockFetcher{caps: application.Capabilities{Marketplace: domain.Trendyol}},
		}, nil, mockSellers{})

	if _, err := h.Handle(context.Background(), &PreparePackageRequest{
		PackageID: "p1", SellerID: seller,
	}); err != nil {
		t.Fatalf("istek hata vermemeli: %v", err)
	}
	if repo.status["p1"] != domain.StatusInTransit {
		t.Errorf("senkronun yazdığı durum korunmalıydı, %s geldi", repo.status["p1"])
	}
	if repo.upserts != 0 {
		t.Error("eski komut sonucu yazılmamalıydı")
	}
}

// --- Taşıyıcı adı ---

type mockChanger struct {
	list    []application.CargoCarrier
	listErr error
	got     application.CargoCarrier
	calls   int
}

func (m *mockChanger) AvailableCarriers(context.Context, map[string]string,
	*domain.Order, *domain.Package) ([]application.CargoCarrier, error) {
	return m.list, m.listErr
}

func (m *mockChanger) ChangeCarrier(_ context.Context, _ map[string]string,
	_ *domain.Order, _ *domain.Package, c application.CargoCarrier) error {
	m.calls++
	m.got = c
	return nil
}

func carrierHandler(repo *mockRepo, ch *mockChanger) *ChangeCarrierHandler {
	return NewChangeCarrierHandler(repo,
		map[domain.Marketplace]application.CapabilityRegistry{
			domain.Trendyol: &mockFetcher{caps: application.Capabilities{
				Marketplace:            domain.Trendyol,
				CarrierChangeSupported: true,
				CarrierChangeStatuses:  []domain.LocalStatus{domain.StatusNew},
			}},
		},
		map[domain.Marketplace]application.CargoCarrierChanger{domain.Trendyol: ch},
		mockSellers{})
}

func TestCarrierNameComesFromCarrierListNotClient(t *testing.T) {
	repo := newMockRepo()
	repo.add(newOrder(t, domain.Trendyol, domain.StatusNew))
	ch := &mockChanger{list: []application.CargoCarrier{{Code: "SURATMP", Name: "Sürat Kargo"}}}

	resp, err := carrierHandler(repo, ch).Handle(context.Background(), &ChangeCarrierRequest{
		PackageID: "p1", SellerID: seller,
		CarrierCode: "SURATMP", CarrierName: "<script>uydurma</script>",
	})
	if err != nil {
		t.Fatalf("değişiklik başarılı olmalı: %v", err)
	}
	if resp.CargoCarrier != "Sürat Kargo" {
		t.Errorf("ad listeden gelmeliydi, %q geldi", resp.CargoCarrier)
	}
	if ch.got.Name != "Sürat Kargo" {
		t.Errorf("adapter'a listedeki ad gitmeliydi, %q gitti", ch.got.Name)
	}
}

func TestRejectsCarrierCodeNotInList(t *testing.T) {
	repo := newMockRepo()
	repo.add(newOrder(t, domain.Trendyol, domain.StatusNew))
	ch := &mockChanger{list: []application.CargoCarrier{{Code: "SURATMP", Name: "Sürat Kargo"}}}

	_, err := carrierHandler(repo, ch).Handle(context.Background(), &ChangeCarrierRequest{
		PackageID: "p1", SellerID: seller, CarrierCode: "YOK",
	})
	if !apperr.IsInvalid(err) {
		t.Errorf("listede olmayan kod reddedilmeli: %v", err)
	}
	if ch.calls != 0 {
		t.Error("reddedilen kod pazaryerine gitmemeli")
	}
}

func TestCarrierNameFallsBackToCodeWhenListUnavailable(t *testing.T) {
	repo := newMockRepo()
	repo.add(newOrder(t, domain.Trendyol, domain.StatusNew))
	ch := &mockChanger{listErr: errors.New("ulaşılamadı")}

	resp, err := carrierHandler(repo, ch).Handle(context.Background(), &ChangeCarrierRequest{
		PackageID: "p1", SellerID: seller, CarrierCode: "SURATMP", CarrierName: "uydurma",
	})
	if err != nil {
		t.Fatalf("değişiklik başarılı olmalı: %v", err)
	}
	if resp.CargoCarrier != "SURATMP" {
		t.Errorf("liste yoksa kod yazılmalıydı, %q geldi", resp.CargoCarrier)
	}
}

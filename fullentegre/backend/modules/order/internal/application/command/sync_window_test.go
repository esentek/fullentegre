// ROL:     INBOUND PORT
//          Çekme penceresinin kurulması ve imleç ilerlemesinin testleri
//          (ADR-0023 kural 5 ve 6).
//
//          Bu testler "veri doğru mu" diye değil "HANGİ ARALIK istendi"
//          diye soruyor. Yanlış pencere sessizce veri kaybediyor: istek
//          başarılı dönüyor, sipariş hiç gelmiyor.
// KALIP:   -

package command

import (
	"context"
	"errors"
	"testing"
	"time"

	"fullentegre/modules/order/internal/application"
	"fullentegre/modules/order/internal/domain"
)

func newSyncHandler(t *testing.T, repo *mockRepo, fetcher *mockFetcher) *SyncOrdersHandler {
	t.Helper()
	return NewSyncOrdersHandler(repo,
		map[domain.Marketplace]application.OrderFetcher{domain.Trendyol: fetcher},
		nil, // kalem tamamlama bu testlerin konusu değil
		nil, // iade talebi de değil
		mockSellers{})
}

func lastWindow(t *testing.T, f *mockFetcher) application.SyncWindow {
	t.Helper()
	if len(f.windows) == 0 {
		t.Fatal("Fetch hiç çağrılmadı")
	}
	return f.windows[len(f.windows)-1]
}

// İmleç varsa pencere oradan başlıyor; çakışma payı kadar geriden.
//
// Pay niçin: imleci yazdığımız an ile pazaryerinin siparişi listeye koyduğu
// an aynı değil. Pay olmazsa tam sınırda duran sipariş iki turun arasına
// düşüp hiç görünmüyor.
func TestWindowStartsFromCursor(t *testing.T) {
	repo := newMockRepo()
	cursor := time.Now().UTC().Add(-2 * time.Hour)
	repo.cursors["satici-1"+string(domain.Trendyol)+"orders"] =
		application.SyncCursor{LastSynced: cursor}

	fetcher := &mockFetcher{caps: application.Capabilities{
		Marketplace: domain.Trendyol, MaxHistory: 180 * 24 * time.Hour,
	}}
	h := newSyncHandler(t, repo, fetcher)

	if _, err := h.Handle(context.Background(), &SyncOrdersRequest{
		SellerID: "satici-1", Marketplace: domain.Trendyol,
	}); err != nil {
		t.Fatalf("tur hatası: %v", err)
	}

	w := lastWindow(t, fetcher)
	want := cursor.Add(-overlapMargin)
	if !w.Since.Equal(want) {
		t.Errorf("pencere imleçten çakışma payıyla başlamalı.\nbeklenen: %v\ngelen:    %v",
			want, w.Since)
	}
}

// EN ESKİ AÇIK SİPARİŞ İMLEÇTEN ERKENSE O KAZANIR.
//
// İmleç dün akşama kadar gelmiş olabilir ama üç haftalık açık siparişimiz
// hâlâ duruyorsa onun akıbeti sorulmadan tur tamamlanmış sayılmaz
// (ADR-0023 kural 5).
func TestWindowCoversOldestOpenOrder(t *testing.T) {
	repo := newMockRepo()
	repo.cursors["satici-1"+string(domain.Trendyol)+"orders"] =
		application.SyncCursor{LastSynced: time.Now().UTC().Add(-1 * time.Hour)}
	oldest := time.Now().UTC().Add(-21 * 24 * time.Hour)
	repo.oldest = oldest

	fetcher := &mockFetcher{caps: application.Capabilities{
		Marketplace: domain.Trendyol, MaxHistory: 180 * 24 * time.Hour,
	}}
	h := newSyncHandler(t, repo, fetcher)

	if _, err := h.Handle(context.Background(), &SyncOrdersRequest{
		SellerID: "satici-1", Marketplace: domain.Trendyol,
	}); err != nil {
		t.Fatalf("tur hatası: %v", err)
	}

	w := lastWindow(t, fetcher)
	if w.Since.After(oldest) {
		t.Errorf("pencere en eski açık siparişi kapsamalı.\n"+
			"en eski açık: %v\npencere başı: %v", oldest, w.Since)
	}
}

// İlk bağlantı: ne imleç ne açık sipariş var. Pencere pazaryerinin beyan
// ettiği geçmişten başlıyor.
func TestWindowDerivesFromDeclarationOnFirstConnect(t *testing.T) {
	repo := newMockRepo()
	fetcher := &mockFetcher{caps: application.Capabilities{
		Marketplace: domain.Trendyol, MaxHistory: 30 * 24 * time.Hour,
	}}
	h := newSyncHandler(t, repo, fetcher)

	before := time.Now().UTC()
	if _, err := h.Handle(context.Background(), &SyncOrdersRequest{
		SellerID: "satici-1", Marketplace: domain.Trendyol,
	}); err != nil {
		t.Fatalf("tur hatası: %v", err)
	}

	w := lastWindow(t, fetcher)
	span := w.Until.Sub(w.Since)
	if span < 29*24*time.Hour || span > 31*24*time.Hour {
		t.Errorf("ilk bağlantı penceresi beyan edilen 30 güne yakın olmalı, %v geldi", span)
	}
	if w.Until.Before(before) {
		t.Errorf("pencere sonu tur anından geride olmamalı: %v", w.Until)
	}
}

// Pazaryerinin kabul etmeyeceği aralık İSTENMİYOR.
//
// N11 SOAP 14 günden uzun aralıkta BÜTÜN turu reddediyor; kısmi sonuç bile
// dönmüyor. Pencere beyandan büyük çıkarsa her tur boşa giderdi.
func TestWindowNeverExceedsDeclaredHistory(t *testing.T) {
	repo := newMockRepo()
	// Altı aylık açık sipariş: pencere normalde 180 güne açılırdı.
	repo.oldest = time.Now().UTC().Add(-180 * 24 * time.Hour)

	fetcher := &mockFetcher{caps: application.Capabilities{
		Marketplace: domain.Trendyol, MaxHistory: 14 * 24 * time.Hour,
	}}
	h := newSyncHandler(t, repo, fetcher)

	if _, err := h.Handle(context.Background(), &SyncOrdersRequest{
		SellerID: "satici-1", Marketplace: domain.Trendyol,
	}); err != nil {
		t.Fatalf("tur hatası: %v", err)
	}

	w := lastWindow(t, fetcher)
	if w.Span() > 15*24*time.Hour {
		t.Errorf("pencere beyan edilen 14 günü aşmamalı, %v istendi", w.Span())
	}
}

// --- İmleç ilerlemesi ---

// LastSynced SIFIR dönerse var olan imleç KORUNUYOR.
//
// Yarım tur (N11 statü turu, dilimlenmiş pencere) böyle bildiriyor. İmleç
// "şimdi"ye atlatılırsa sorulmamış aralık bir daha hiç istenmez.
func TestKeepsCursorWhenSyncReportsZero(t *testing.T) {
	repo := newMockRepo()
	key := "satici-1" + string(domain.Trendyol) + "orders"
	prev := time.Now().UTC().Add(-3 * time.Hour).Truncate(time.Second)
	repo.cursors[key] = application.SyncCursor{LastSynced: prev}

	fetcher := &mockFetcher{
		caps:   application.Capabilities{Marketplace: domain.Trendyol},
		cursor: application.SyncCursor{State: "Shipped"}, // LastSynced sıfır
		more:   true,
	}
	h := newSyncHandler(t, repo, fetcher)

	res, err := h.Handle(context.Background(), &SyncOrdersRequest{
		SellerID: "satici-1", Marketplace: domain.Trendyol,
	})
	if err != nil {
		t.Fatalf("tur hatası: %v", err)
	}
	if !res.HasMore {
		t.Error("yarım tur HasMore true dönmeli")
	}

	saved := repo.cursors[key]
	if !saved.LastSynced.Equal(prev) {
		t.Errorf("sıfır dönüşte zaman imleci korunmalı.\nbeklenen: %v\ngelen:    %v",
			prev, saved.LastSynced)
	}
	if saved.State != "Shipped" {
		t.Errorf("adapter'ın kendi defteri her zaman yazılmalı, %q geldi", saved.State)
	}
}

// Dolu LastSynced yazılıyor: tamamlanan dilimin sonu.
func TestCursorAdvancesToCompletedSlice(t *testing.T) {
	repo := newMockRepo()
	key := "satici-1" + string(domain.Trendyol) + "orders"
	repo.cursors[key] = application.SyncCursor{
		LastSynced: time.Now().UTC().Add(-5 * time.Hour),
	}

	sliceEnd := time.Now().UTC().Add(-1 * time.Hour).Truncate(time.Second)
	fetcher := &mockFetcher{
		caps:   application.Capabilities{Marketplace: domain.Trendyol},
		cursor: application.SyncCursor{LastSynced: sliceEnd},
	}
	h := newSyncHandler(t, repo, fetcher)

	if _, err := h.Handle(context.Background(), &SyncOrdersRequest{
		SellerID: "satici-1", Marketplace: domain.Trendyol,
	}); err != nil {
		t.Fatalf("tur hatası: %v", err)
	}

	if saved := repo.cursors[key]; !saved.LastSynced.Equal(sliceEnd) {
		t.Errorf("imleç tamamlanan dilimin sonuna gitmeli.\nbeklenen: %v\ngelen:    %v",
			sliceEnd, saved.LastSynced)
	}
}

// Çekme hatası olsa bile ELDEKİLER YAZILIYOR ve ilerleme saklanıyor.
//
// Adapter uzun pencereyi dilimliyor; üçüncü dilimde patlasa bile ilk
// ikisinin siparişleri elinde. Erken çıkılsa her turda baştan başlanırdı.
func TestStoresFetchedOrdersWhenRoundFails(t *testing.T) {
	repo := newMockRepo()
	key := "satici-1" + string(domain.Trendyol) + "orders"

	o := newOrder(t, domain.Trendyol, domain.StatusNew)
	sliceEnd := time.Now().UTC().Add(-2 * time.Hour).Truncate(time.Second)

	fetcher := &mockFetcher{
		caps:   application.Capabilities{Marketplace: domain.Trendyol},
		orders: []*domain.Order{o},
		cursor: application.SyncCursor{LastSynced: sliceEnd},
		more:   true,
	}
	// mockFetcher err alanı sonucu da boşaltıyor; bu test kısmi sonuçla
	// birlikte hata dönen adapter'ı taklit ediyor.
	fetcher.partialErr = errors.New("üçüncü dilim patladı")

	h := newSyncHandler(t, repo, fetcher)

	res, err := h.Handle(context.Background(), &SyncOrdersRequest{
		SellerID: "satici-1", Marketplace: domain.Trendyol,
	})
	if err == nil {
		t.Fatal("adapter hata döndürdü, handler da döndürmeli")
	}
	if res == nil {
		t.Fatal("hata olsa bile sonuç dönmeli; yazılanlar kaybolmamalı")
	}
	if res.Fetched != 1 {
		t.Errorf("eldeki sipariş yazılmalıydı, %d yazıldı", res.Fetched)
	}
	if !res.HasMore {
		t.Error("kalan dilim var; HasMore true olmalı")
	}
	if saved := repo.cursors[key]; !saved.LastSynced.Equal(sliceEnd) {
		t.Errorf("tamamlanan dilimin ilerlemesi saklanmalı.\nbeklenen: %v\ngelen:    %v",
			sliceEnd, saved.LastSynced)
	}
}

// --- Kapalı sipariş turu ---

// AÇIK SİPARİŞİMİZ YOKSA KAPALI TUR İSTEK ATMIYOR: sorulacak bir şey yok
// (ADR-0023 kural 5).
func TestClosedRoundSkipsRequestWithoutOpenOrders(t *testing.T) {
	repo := newMockRepo() // oldest sıfır
	fetcher := &mockFetcher{caps: application.Capabilities{Marketplace: domain.Trendyol}}
	h := newSyncHandler(t, repo, fetcher)

	res, err := h.Handle(context.Background(), &SyncOrdersRequest{
		SellerID: "satici-1", Marketplace: domain.Trendyol, ClosedOnly: true,
	})
	if err != nil {
		t.Fatalf("atlanan tur hata dönmemeli: %v", err)
	}
	if !res.Skipped {
		t.Error("tur atlandığını bildirmeli")
	}
	if fetcher.calls != 0 {
		t.Errorf("hiç istek atılmamalıydı, %d çağrı yapıldı", fetcher.calls)
	}
}

// Açık siparişimiz varsa kapalı tur çalışıyor ve penceresi o siparişi
// kapsıyor.
func TestClosedRoundReachesBackToOldestOpenOrder(t *testing.T) {
	repo := newMockRepo()
	oldest := time.Now().UTC().Add(-10 * 24 * time.Hour)
	repo.oldest = oldest

	fetcher := &mockFetcher{caps: application.Capabilities{
		Marketplace: domain.Trendyol, MaxHistory: 180 * 24 * time.Hour,
	}}
	h := newSyncHandler(t, repo, fetcher)

	res, err := h.Handle(context.Background(), &SyncOrdersRequest{
		SellerID: "satici-1", Marketplace: domain.Trendyol, ClosedOnly: true,
	})
	if err != nil {
		t.Fatalf("tur hatası: %v", err)
	}
	if res.Skipped {
		t.Fatal("açık siparişimiz var; tur atlanmamalı")
	}

	w := lastWindow(t, fetcher)
	if w.Since.After(oldest) {
		t.Errorf("kapalı tur en eski açık siparişe kadar inmeli.\n"+
			"en eski: %v\npencere: %v", oldest, w.Since)
	}
}

// İKİ TUR AYRI DEFTER TUTUYOR. Aynı imleci paylaşsalar açık turun hızlı
// ilerlemesi kapalı turun penceresini kapatırdı.
func TestRoundsUseSeparateCursors(t *testing.T) {
	repo := newMockRepo()
	repo.oldest = time.Now().UTC().Add(-5 * 24 * time.Hour)

	fetcher := &mockFetcher{
		caps:   application.Capabilities{Marketplace: domain.Trendyol, MaxHistory: 180 * 24 * time.Hour},
		cursor: application.SyncCursor{LastSynced: time.Now().UTC()},
	}
	h := newSyncHandler(t, repo, fetcher)

	for _, closed := range []bool{false, true} {
		if _, err := h.Handle(context.Background(), &SyncOrdersRequest{
			SellerID: "satici-1", Marketplace: domain.Trendyol, ClosedOnly: closed,
		}); err != nil {
			t.Fatalf("tur hatası (kapali=%v): %v", closed, err)
		}
	}

	if _, ok := repo.cursors["satici-1"+string(domain.Trendyol)+"orders"]; !ok {
		t.Error("açık tur kendi imlecini yazmalı")
	}
	if _, ok := repo.cursors["satici-1"+string(domain.Trendyol)+"closed-orders"]; !ok {
		t.Error("kapalı tur AYRI imleç yazmalı")
	}
}

// --- İade talebi turu ---

func newClaimHandler(t *testing.T, repo *mockRepo, fetcher *mockFetcher,
	cf *mockClaimFetcher) *SyncOrdersHandler {
	t.Helper()
	return NewSyncOrdersHandler(repo,
		map[domain.Marketplace]application.OrderFetcher{domain.Trendyol: fetcher},
		nil,
		map[domain.Marketplace]application.ClaimFetcher{domain.Trendyol: cf},
		mockSellers{})
}

// İADE TALEBİ AÇIK TURDA SORULMAZ.
//
// ADR-0023 iade ve iptal talebini 60 saniyelik işe koyuyor. Açık tur 10
// saniyede bir çalışıyor; iadeyi oraya koymak pazaryerine altı kat fazla
// istek demek ve karşılığı yok — iade o hızda değişmiyor.
func TestSkipsReturnsInOpenRound(t *testing.T) {
	repo := newMockRepo()
	repo.oldest = time.Now().UTC().Add(-2 * 24 * time.Hour)
	fetcher := &mockFetcher{caps: application.Capabilities{Marketplace: domain.Trendyol}}
	cf := &mockClaimFetcher{}

	h := newClaimHandler(t, repo, fetcher, cf)

	if _, err := h.Handle(context.Background(), &SyncOrdersRequest{
		SellerID: "satici-1", Marketplace: domain.Trendyol, ClosedOnly: false,
	}); err != nil {
		t.Fatalf("açık tur hatası: %v", err)
	}
	if cf.calls != 0 {
		t.Errorf("açık turda iade sorulmamalı, %d çağrı yapıldı", cf.calls)
	}
}

// Kapalı turda sorulur ve bildirimler uygulanır.
func TestFetchesReturnsInClosedRound(t *testing.T) {
	repo := newMockRepo()
	repo.oldest = time.Now().UTC().Add(-2 * 24 * time.Hour)
	fetcher := &mockFetcher{caps: application.Capabilities{Marketplace: domain.Trendyol}}
	cf := &mockClaimFetcher{reports: []application.PackageStatusReport{{
		MarketplaceOrderNo:   "SIP-1",
		MarketplacePackageID: "PKT-1",
		ChannelStatus:        "WaitingInAction",
		Target:               domain.StatusReturned,
		ClaimDeadline:        time.Now().UTC().Add(48 * time.Hour),
	}}}

	h := newClaimHandler(t, repo, fetcher, cf)

	if _, err := h.Handle(context.Background(), &SyncOrdersRequest{
		SellerID: "satici-1", Marketplace: domain.Trendyol, ClosedOnly: true,
	}); err != nil {
		t.Fatalf("kapalı tur hatası: %v", err)
	}
	if cf.calls != 1 {
		t.Fatalf("kapalı turda bir kez sorulmalı, %d çağrı yapıldı", cf.calls)
	}
	if len(repo.reports) != 1 {
		t.Fatalf("iade bildirimi uygulanmalı, %d bildirim geldi", len(repo.reports))
	}
	if repo.reports[0].Target != domain.StatusReturned {
		t.Errorf("bildirim İade hedefi taşımalı, %v geldi", repo.reports[0].Target)
	}
	if repo.reports[0].ClaimDeadline.IsZero() {
		t.Error("cevap süresi taşınmalı")
	}
}

// İADE AÇIK SİPARİŞTEN BAĞIMSIZ SORULUR.
//
// İade talepleri TESLİM EDİLMİŞ siparişlere ait. Satıcı işini bitirip
// açık siparişi sıfırlandığında da müşteri iade açabiliyor. "Açık
// siparişin yoksa sorma" kuralı buraya uygulanırsa o talepler panele hiç
// düşmez — sessiz kayıp.
//
// Sipariş LİSTESİ yine sorulmuyor; sorulacak bir şey yok.
func TestFetchesReturnsWithoutOpenOrders(t *testing.T) {
	repo := newMockRepo() // oldest sıfır
	fetcher := &mockFetcher{caps: application.Capabilities{Marketplace: domain.Trendyol}}
	cf := &mockClaimFetcher{reports: []application.PackageStatusReport{{
		MarketplaceOrderNo:   "SIP-1",
		MarketplacePackageID: "PKT-1",
		Target:               domain.StatusReturned,
	}}}

	h := newClaimHandler(t, repo, fetcher, cf)

	res, err := h.Handle(context.Background(), &SyncOrdersRequest{
		SellerID: "satici-1", Marketplace: domain.Trendyol, ClosedOnly: true,
	})
	if err != nil {
		t.Fatalf("tur hata dönmemeli: %v", err)
	}
	if cf.calls != 1 {
		t.Errorf("iade yine de sorulmalıydı, %d çağrı yapıldı", cf.calls)
	}
	if len(repo.reports) != 1 {
		t.Errorf("gelen iade bildirimi uygulanmalı, %d geldi", len(repo.reports))
	}
	if fetcher.calls != 0 {
		t.Errorf("sipariş listesi sorulmamalıydı, %d çağrı yapıldı", fetcher.calls)
	}
	if !res.Skipped {
		t.Error("sipariş listesi atlandığı bildirilmeli")
	}
}

// İade talebi OLMAYAN pazaryerinde açık sipariş yoksa hiç istek atılmaz.
func TestSkipsRequestWithoutReturnSupportAndOpenOrders(t *testing.T) {
	repo := newMockRepo() // oldest sıfır
	fetcher := &mockFetcher{caps: application.Capabilities{Marketplace: domain.Trendyol}}

	h := NewSyncOrdersHandler(repo,
		map[domain.Marketplace]application.OrderFetcher{domain.Trendyol: fetcher},
		nil, nil, // iade portu yok
		mockSellers{})

	res, err := h.Handle(context.Background(), &SyncOrdersRequest{
		SellerID: "satici-1", Marketplace: domain.Trendyol, ClosedOnly: true,
	})
	if err != nil {
		t.Fatalf("atlanan tur hata dönmemeli: %v", err)
	}
	if !res.Skipped {
		t.Error("tur atlandığını bildirmeli")
	}
	if fetcher.calls != 0 {
		t.Errorf("hiç istek atılmamalıydı, %d çağrı yapıldı", fetcher.calls)
	}
}

// İADE KENDİ İMLECİNİ KULLANIR. Sipariş turunun imlecini paylaşsalar,
// sipariş turunun hızlı ilerlemesi iadenin penceresini kapatırdı.
func TestReturnsUseOwnCursor(t *testing.T) {
	repo := newMockRepo()
	repo.oldest = time.Now().UTC().Add(-2 * 24 * time.Hour)
	fetcher := &mockFetcher{caps: application.Capabilities{Marketplace: domain.Trendyol}}
	cf := &mockClaimFetcher{}

	h := newClaimHandler(t, repo, fetcher, cf)

	if _, err := h.Handle(context.Background(), &SyncOrdersRequest{
		SellerID: "satici-1", Marketplace: domain.Trendyol, ClosedOnly: true,
	}); err != nil {
		t.Fatalf("tur hatası: %v", err)
	}

	if _, ok := repo.cursors["satici-1"+string(domain.Trendyol)+claimsJob]; !ok {
		t.Error("iade kendi imlecini yazmalı")
	}
	if _, ok := repo.cursors["satici-1"+string(domain.Trendyol)+"closed-orders"]; !ok {
		t.Error("kapalı sipariş turu kendi imlecini yazmalı")
	}
}

// Yarıda kalan iade turu imleci İLERLETMEZ.
func TestKeepsReturnCursorOnPartialRound(t *testing.T) {
	repo := newMockRepo()
	repo.oldest = time.Now().UTC().Add(-2 * 24 * time.Hour)
	fetcher := &mockFetcher{caps: application.Capabilities{Marketplace: domain.Trendyol}}
	cf := &mockClaimFetcher{err: errors.New("iade ucu patladı")}

	h := newClaimHandler(t, repo, fetcher, cf)

	if _, err := h.Handle(context.Background(), &SyncOrdersRequest{
		SellerID: "satici-1", Marketplace: domain.Trendyol, ClosedOnly: true,
	}); err == nil {
		t.Fatal("iade ucu patladı, hata dönmeliydi")
	}

	if _, ok := repo.cursors["satici-1"+string(domain.Trendyol)+claimsJob]; ok {
		t.Error("yarıda kalan iade turu imleç yazmamalı; atlanan talepler " +
			"bir daha sorulmaz")
	}
}

// İade ucu patlarsa çekme turunun sonuçları KAYBOLMAZ.
func TestReturnFailureKeepsFetchedOrders(t *testing.T) {
	repo := newMockRepo()
	repo.oldest = time.Now().UTC().Add(-2 * 24 * time.Hour)

	o := newOrder(t, domain.Trendyol, domain.StatusNew)
	fetcher := &mockFetcher{
		caps:   application.Capabilities{Marketplace: domain.Trendyol},
		orders: []*domain.Order{o},
	}
	cf := &mockClaimFetcher{err: errors.New("iade ucu patladı")}

	h := newClaimHandler(t, repo, fetcher, cf)

	res, err := h.Handle(context.Background(), &SyncOrdersRequest{
		SellerID: "satici-1", Marketplace: domain.Trendyol, ClosedOnly: true,
	})
	if err == nil {
		t.Fatal("iade ucu patladı, hata dönmeliydi")
	}
	if res == nil || res.Fetched != 1 {
		t.Error("çekilen sipariş yazılmış olmalı; iade hatası onu düşürmemeli")
	}
}

// --- Kayıp paket tespiti ---

// HATALI TUR ADAY İŞARETLEMEZ.
//
// Tur yarıda kaldıysa elimizdeki liste eksiktir; görülmeyen her paket
// kayıp sayılırdı. Bir ağ hatası yüzünden bütün siparişleri iptal etmek,
// kaybolan siparişten çok daha kötü bir hata.
func TestFailedRoundMarksNoMissingCandidate(t *testing.T) {
	repo := newMockRepo()
	fetcher := &mockFetcher{
		caps:       application.Capabilities{Marketplace: domain.Trendyol},
		partialErr: errors.New("üçüncü dilim patladı"),
	}
	h := newSyncHandler(t, repo, fetcher)

	if _, err := h.Handle(context.Background(), &SyncOrdersRequest{
		SellerID: "satici-1", Marketplace: domain.Trendyol,
	}); err == nil {
		t.Fatal("tur hata döndürmeliydi")
	}
	if repo.markMissingCalls != 0 {
		t.Errorf("hatalı turda kayıp tespiti çalışmamalı, %d çağrı yapıldı",
			repo.markMissingCalls)
	}
}

// Temiz tur kayıp tespitini çalıştırır ve O TURDA GÖRÜLEN paketleri verir.
func TestCleanRoundRunsMissingDetection(t *testing.T) {
	repo := newMockRepo()
	o := newOrder(t, domain.Trendyol, domain.StatusNew)
	o.Packages()[0].AssignCargo("PKT-1", "KRG-1", "Sürat", "TRK-1")

	fetcher := &mockFetcher{
		caps:   application.Capabilities{Marketplace: domain.Trendyol, FullOpenListing: true},
		orders: []*domain.Order{o},
	}
	h := newSyncHandler(t, repo, fetcher)

	if _, err := h.Handle(context.Background(), &SyncOrdersRequest{
		SellerID: "satici-1", Marketplace: domain.Trendyol,
	}); err != nil {
		t.Fatalf("tur hatası: %v", err)
	}
	if repo.markMissingCalls != 1 {
		t.Fatalf("temiz turda bir kez çalışmalı, %d çağrı yapıldı",
			repo.markMissingCalls)
	}
	if len(repo.lastSeen) != 1 || repo.lastSeen[0] != "PKT-1" {
		t.Errorf("turda görülen paket listeye girmeli, %v geldi", repo.lastSeen)
	}
}

// Durum bildiriminden gelen paket de GÖRÜLDÜ sayılır.
//
// Hepsiburada'nın kargo ve teslim uçları paket değil bildirim döndürüyor;
// o paketler listeye girmezse her turda kayıp sayılırlar.
func TestStatusReportCountsPackageAsSeen(t *testing.T) {
	repo := newMockRepo()
	fetcher := &mockFetcher{
		caps: application.Capabilities{Marketplace: domain.Trendyol, FullOpenListing: true},
		reports: []application.PackageStatusReport{
			{MarketplacePackageID: "PKT-9", Target: domain.StatusInTransit},
		},
	}
	h := newSyncHandler(t, repo, fetcher)

	if _, err := h.Handle(context.Background(), &SyncOrdersRequest{
		SellerID: "satici-1", Marketplace: domain.Trendyol,
	}); err != nil {
		t.Fatalf("tur hatası: %v", err)
	}
	var found bool
	for _, s := range repo.lastSeen {
		if s == "PKT-9" {
			found = true
		}
	}
	if !found {
		t.Errorf("bildirimden gelen paket görüldü sayılmalı, %v geldi",
			repo.lastSeen)
	}
}

// KAPALI TURDA ÇALIŞMIYOR: o tur yalnız kapalı listeleri soruyor, açık
// paketlerin orada görünmemesi normal.
func TestClosedRoundSkipsMissingDetection(t *testing.T) {
	repo := newMockRepo()
	repo.oldest = time.Now().UTC().Add(-2 * 24 * time.Hour)
	fetcher := &mockFetcher{caps: application.Capabilities{Marketplace: domain.Trendyol}}
	h := newSyncHandler(t, repo, fetcher)

	if _, err := h.Handle(context.Background(), &SyncOrdersRequest{
		SellerID: "satici-1", Marketplace: domain.Trendyol, ClosedOnly: true,
	}); err != nil {
		t.Fatalf("tur hatası: %v", err)
	}
	if repo.markMissingCalls != 0 {
		t.Errorf("kapalı turda kayıp tespiti çalışmamalı, %d çağrı yapıldı",
			repo.markMissingCalls)
	}
}

// PENCERELİ ÇEKMEDE KAYIP TESPİTİ ÇALIŞMAZ.
//
// Tespit "listede yoksa pazaryerinde de yok" varsayımına dayanıyor. Tarih
// penceresiyle sorulan uçta yokluk "son pencerede DEĞİŞMEDİ" demek; üç
// gündür değişmemiş açık bir paket pencereye girmiyor ama pazaryerinde
// duruyor.
//
// Canlıda tam bunu gördük: kullanıcının kendi hazırladığı bir Trendyol
// paketi kayıp adayı işaretlendi ve iptal edilmek üzereydi.
func TestWindowedFetchSkipsMissingDetection(t *testing.T) {
	repo := newMockRepo()
	fetcher := &mockFetcher{caps: application.Capabilities{
		Marketplace:     domain.Trendyol,
		FullOpenListing: false, // pencereli
	}}
	h := newSyncHandler(t, repo, fetcher)

	if _, err := h.Handle(context.Background(), &SyncOrdersRequest{
		SellerID: "satici-1", Marketplace: domain.Trendyol,
	}); err != nil {
		t.Fatalf("tur hatası: %v", err)
	}
	if repo.markMissingCalls != 0 {
		t.Errorf("pencereli çekmede kayıp tespiti çalışmamalı, %d çağrı yapıldı; "+
			"kullanıcının hazırladığı paket iptal edilir", repo.markMissingCalls)
	}
}

// Listesi EKSİKSİZ olan pazaryerinde çalışır.
func TestRunsMissingDetectionOnFullListing(t *testing.T) {
	repo := newMockRepo()
	fetcher := &mockFetcher{caps: application.Capabilities{
		Marketplace:     domain.Hepsiburada,
		FullOpenListing: true,
	}}
	h := NewSyncOrdersHandler(repo,
		map[domain.Marketplace]application.OrderFetcher{domain.Hepsiburada: fetcher},
		nil, nil, mockSellers{})

	if _, err := h.Handle(context.Background(), &SyncOrdersRequest{
		SellerID: "satici-1", Marketplace: domain.Hepsiburada,
	}); err != nil {
		t.Fatalf("tur hatası: %v", err)
	}
	if repo.markMissingCalls != 1 {
		t.Errorf("tam listede kayıp tespiti çalışmalı, %d çağrı yapıldı",
			repo.markMissingCalls)
	}
}

// KAPSANAN ARALIK BİLDİRİLMEZSE TESPİT ÇALIŞMAZ.
//
// FullOpenListing beyanı tek başına yetmiyor. Bir kez yanlış beyan edildi:
// Hepsiburada'nın açık paket ucu timespan verilmeyince son 24 saati
// döndürüyordu, beyan yine true duruyordu ve 25 saatlik açık bir paket
// iptal edildi. İkinci koşul ölçülmüş bir değere dayanıyor.
func TestSkipsMissingDetectionWithoutCoveredSince(t *testing.T) {
	repo := newMockRepo()
	fetcher := &mockFetcher{
		caps: application.Capabilities{
			Marketplace:     domain.Hepsiburada,
			FullOpenListing: true,
		},
		noCoveredSince: true,
	}
	h := NewSyncOrdersHandler(repo,
		map[domain.Marketplace]application.OrderFetcher{domain.Hepsiburada: fetcher},
		nil, nil, mockSellers{})

	res, err := h.Handle(context.Background(), &SyncOrdersRequest{
		SellerID: "satici-1", Marketplace: domain.Hepsiburada,
	})
	if err != nil {
		t.Fatalf("tur hatası: %v", err)
	}
	if repo.markMissingCalls != 0 {
		t.Errorf("kapsanan aralık bildirilmemişken tespit çalışmamalı, %d çağrı yapıldı; "+
			"sınırsız tespit canlı siparişi iptal eder", repo.markMissingCalls)
	}
	if !res.MissingSkipped {
		t.Error("atlama SESSİZ kalmamalı: MissingSkipped true olmalı, " +
			"yoksa adapter'daki eksik hiç fark edilmez")
	}
}

// Kapsanan aralık bildirilmişse tespite TABAN olarak geçiyor.
func TestPassesCoveredSinceToMissingDetection(t *testing.T) {
	repo := newMockRepo()
	fetcher := &mockFetcher{caps: application.Capabilities{
		Marketplace:     domain.Hepsiburada,
		FullOpenListing: true,
	}}
	h := NewSyncOrdersHandler(repo,
		map[domain.Marketplace]application.OrderFetcher{domain.Hepsiburada: fetcher},
		nil, nil, mockSellers{})

	res, err := h.Handle(context.Background(), &SyncOrdersRequest{
		SellerID: "satici-1", Marketplace: domain.Hepsiburada,
	})
	if err != nil {
		t.Fatalf("tur hatası: %v", err)
	}
	if repo.markMissingCalls != 1 {
		t.Fatalf("tespit bir kez çalışmalı, %d çağrı yapıldı", repo.markMissingCalls)
	}
	if repo.lastCoveredSince.IsZero() {
		t.Error("tespite geçen tarih tabanı sıfır olmamalı")
	}
	if !repo.lastCoveredSince.Before(time.Now().UTC()) {
		t.Errorf("tarih tabanı geçmişte olmalı: %v", repo.lastCoveredSince)
	}
	if res.MissingSkipped {
		t.Error("tespit çalıştıysa MissingSkipped false olmalı")
	}
}

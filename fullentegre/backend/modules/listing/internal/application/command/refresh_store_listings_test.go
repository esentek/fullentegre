// ROL:     INBOUND PORT
//          Tek mağaza canlı yenileme komutunun testleri: TTL bekçisi,
//          eşzamanlılık bekçisi ve adaptör/bağlantı kontrolü
//          (hibrit tazeleme).
//
//          SAHTE ÇEKİMLE KOŞUYOR: gerçek pazaryerine istek atılmıyor,
//          veritabanı kullanılmıyor. Saat ve çekim enjekte ediliyor ki
//          zamanlama ve goroutine teste bağlı olsun.
// KALIP:   -

package command_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/application/command"
	"fullentegre/modules/listing/internal/domain"
)

// ── Sahteler ──────────────────────────────────────────────────────────

// sahteTurOkuma, TTL kararı için son tur kaydını taklit eder.
type sahteTurOkuma struct{ run *domain.ChannelPullRun }

func (d *sahteTurOkuma) Save(context.Context, domain.ChannelPullRun) error {
	return nil
}

func (d *sahteTurOkuma) ForTarget(_ context.Context, _, _, _ string) (
	*domain.ChannelPullRun, error) {
	return d.run, nil
}

// sahteSaat, zamanı teste bırakan Clock.
type sahteSaat struct{ an time.Time }

func (s sahteSaat) Now() time.Time { return s.an }

// sahteCekim, tek mağaza çekimini taklit eder.
//
// BLOK KANALI: doluysa çekim orada bekliyor — eşzamanlılık bekçisini
// sınarken ilk çekimi "sürüyor" tutmak için.
type sahteCekim struct {
	mu         sync.Mutex
	cagri      int
	sellerGoru string
	connGoru   application.MarketplaceConnection
	blok       chan struct{}
}

func (c *sahteCekim) pull(_ context.Context, sellerID string,
	conn application.MarketplaceConnection) error {

	c.mu.Lock()
	c.cagri++
	c.sellerGoru = sellerID
	c.connGoru = conn
	blok := c.blok
	c.mu.Unlock()

	if blok != nil {
		<-blok
	}
	return nil
}

func (c *sahteCekim) cagriSayisi() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.cagri
}

// kurYenileme, yenileme komutunu sahte parçalarla kurar.
func kurYenileme(run *domain.ChannelPullRun, now time.Time,
	cekim *sahteCekim, done chan string) *command.RefreshStoreListingsHandler {

	h := command.NewRefreshStoreListingsHandler(
		sahteBaglantilar{
			firma: firmaID,
			liste: []application.MarketplaceConnection{
				{PartnerID: magazaID, Channel: testKanal},
			},
		},
		&sahteTurOkuma{run: run},
		command.NewRefreshRegistry(),
		[]string{testKanal},
		cekim.pull,
		sahteSaat{an: now},
	)
	h.Done = done
	return h
}

func yenilemeIstegi() *command.RefreshStoreListingsRequest {
	return &command.RefreshStoreListingsRequest{
		SellerID: firmaID, TargetPartnerID: magazaID, Channel: testKanal,
	}
}

// ── TTL bekçisi ───────────────────────────────────────────────────────

// SON TUR TAZE İSE YENİ ÇEKİM BAŞLAMIYOR.
//
// Ekran her açılışta yenileme istiyor; kullanıcı sekmeler arasında gidip
// gelirken saniyede bir mağazayı yeniden okumanın karşılığı yok.
func TestYenilemeTazeTurdaAtliyor(t *testing.T) {
	now := time.Now()
	cekim := &sahteCekim{}
	h := kurYenileme(&domain.ChannelPullRun{
		LastRunAt: now.Add(-10 * time.Second),
	}, now, cekim, nil)

	resp, err := h.Handle(context.Background(), yenilemeIstegi())
	if err != nil {
		t.Fatalf("yenileme hatası: %v", err)
	}
	if resp.Status != "skipped" {
		t.Errorf("durum %q, skipped bekleniyordu", resp.Status)
	}
	if cekim.cagriSayisi() != 0 {
		t.Errorf("taze turda çekim başlatıldı: %d çağrı", cekim.cagriSayisi())
	}
	// SON TUR ANI YANITTA: masaüstü "en son güncelleme" diye yazıyor.
	if resp.LastRunAt == "" {
		t.Error("yanıtta son tur anı boş")
	}
}

// SON TUR BAYATSA ÇEKİM BAŞLIYOR.
func TestYenilemeBayatTurdaBasliyor(t *testing.T) {
	now := time.Now()
	done := make(chan string, 1)
	cekim := &sahteCekim{}
	h := kurYenileme(&domain.ChannelPullRun{
		LastRunAt: now.Add(-2 * time.Minute),
	}, now, cekim, done)

	resp, err := h.Handle(context.Background(), yenilemeIstegi())
	if err != nil {
		t.Fatalf("yenileme hatası: %v", err)
	}
	if resp.Status != "started" {
		t.Fatalf("durum %q, started bekleniyordu", resp.Status)
	}

	// GOROUTINE BİTENE KADAR BEKLE: zamanlama teste bağlı.
	<-done
	if cekim.cagriSayisi() != 1 {
		t.Fatalf("çekim %d kez çağrıldı, 1 bekleniyordu", cekim.cagriSayisi())
	}
	// SAHİPLİK FİRMADAN: çekim OwnerPartnerID ile gidiyor, istekteki
	// seller_id ile değil (ADR-0036).
	cekim.mu.Lock()
	seller, conn := cekim.sellerGoru, cekim.connGoru
	cekim.mu.Unlock()
	if seller != firmaID {
		t.Errorf("çekim satıcısı %q, firma bekleniyordu", seller)
	}
	if conn.PartnerID != magazaID || conn.Channel != testKanal {
		t.Errorf("çekim yanlış mağazaya gitti: %+v", conn)
	}
}

// HİÇ TUR YOKSA ÇEKİM BAŞLIYOR.
func TestYenilemeHicTurYoksaBasliyor(t *testing.T) {
	done := make(chan string, 1)
	cekim := &sahteCekim{}
	h := kurYenileme(nil, time.Now(), cekim, done)

	resp, err := h.Handle(context.Background(), yenilemeIstegi())
	if err != nil {
		t.Fatalf("yenileme hatası: %v", err)
	}
	if resp.Status != "started" {
		t.Errorf("durum %q, started bekleniyordu", resp.Status)
	}
	<-done
	if resp.LastRunAt != "" {
		t.Errorf("hiç tur yokken son tur anı dolu: %q", resp.LastRunAt)
	}
}

// ── Eşzamanlılık bekçisi ──────────────────────────────────────────────

// BİR ÇEKİM SÜRERKEN İKİNCİ İSTEK YENİSİNİ BAŞLATMIYOR.
//
// İki çekim aynı anda aynı mağazayı okur, hız sınırını iki katına
// çıkarır ve gelen kutusuna aynı ilanları iki kez yazmaya kalkardı.
func TestYenilemeEszamanliIkinciCagriRunning(t *testing.T) {
	now := time.Now()
	done := make(chan string, 1)
	// BLOK: ilk çekim release gelene kadar "sürüyor".
	cekim := &sahteCekim{blok: make(chan struct{})}
	h := kurYenileme(nil, now, cekim, done)

	// Birinci çağrı: çekim başlıyor ve bloklanıyor.
	r1, err := h.Handle(context.Background(), yenilemeIstegi())
	if err != nil {
		t.Fatalf("birinci yenileme hatası: %v", err)
	}
	if r1.Status != "started" {
		t.Fatalf("birinci durum %q, started bekleniyordu", r1.Status)
	}

	// İkinci çağrı: çekim hâlâ sürüyor → running, yeni çekim yok.
	r2, err := h.Handle(context.Background(), yenilemeIstegi())
	if err != nil {
		t.Fatalf("ikinci yenileme hatası: %v", err)
	}
	if r2.Status != "running" {
		t.Errorf("ikinci durum %q, running bekleniyordu", r2.Status)
	}

	// Çekimi bırak → goroutine bitiyor, işaret kalkıyor.
	close(cekim.blok)
	<-done
	// YALNIZ BİR ÇEKİM OLDU.
	if cekim.cagriSayisi() != 1 {
		t.Errorf("çekim %d kez çağrıldı, 1 bekleniyordu", cekim.cagriSayisi())
	}
}

// ── Adaptör ve bağlantı kontrolü ──────────────────────────────────────

// ADAPTÖRÜ OLMAYAN KANAL 404 DÖNÜYOR.
func TestYenilemeAdaptorYoksaReddediyor(t *testing.T) {
	cekim := &sahteCekim{}
	// Kanal kümesi boş: ilan çekme adaptörü yok.
	h := command.NewRefreshStoreListingsHandler(
		sahteBaglantilar{
			firma: firmaID,
			liste: []application.MarketplaceConnection{
				{PartnerID: magazaID, Channel: testKanal},
			},
		},
		&sahteTurOkuma{}, command.NewRefreshRegistry(),
		nil, cekim.pull, sahteSaat{an: time.Now()})

	if _, err := h.Handle(context.Background(), yenilemeIstegi()); err == nil {
		t.Fatal("adaptörsüz kanal hata vermedi")
	}
	if cekim.cagriSayisi() != 0 {
		t.Errorf("adaptörsüz kanalda çekim başlatıldı")
	}
}

// EŞLEŞEN BAĞLANTI YOKSA 404 DÖNÜYOR.
func TestYenilemeBaglantiYoksaReddediyor(t *testing.T) {
	cekim := &sahteCekim{}
	// Bağlantı listesi boş: istenen mağaza doğrulanmış değil.
	h := command.NewRefreshStoreListingsHandler(
		sahteBaglantilar{firma: firmaID},
		&sahteTurOkuma{}, command.NewRefreshRegistry(),
		[]string{testKanal}, cekim.pull, sahteSaat{an: time.Now()})

	if _, err := h.Handle(context.Background(), yenilemeIstegi()); err == nil {
		t.Fatal("bağlantısız mağaza hata vermedi")
	}
	if cekim.cagriSayisi() != 0 {
		t.Errorf("bağlantısız mağazada çekim başlatıldı")
	}
}

// SATICI KİMLİĞİ ÇÖZÜLEMEZSE ÇALIŞMIYOR (ADR-0036).
func TestYenilemeSaticisizCalismiyor(t *testing.T) {
	cekim := &sahteCekim{}
	h := command.NewRefreshStoreListingsHandler(
		sahteBaglantilar{firma: ""},
		&sahteTurOkuma{}, command.NewRefreshRegistry(),
		[]string{testKanal}, cekim.pull, sahteSaat{an: time.Now()})

	if _, err := h.Handle(context.Background(), yenilemeIstegi()); err == nil {
		t.Fatal("firma kimliği olmadan yenileme çalıştı")
	}
}

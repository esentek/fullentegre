// ROL:     INBOUND PORT
//          "Satıcı / Pazaryeri Ürünleri" ekranı açıldığında TEK bir
//          mağazanın ilanlarını ARKA PLANDA canlı çeken komut: çekimi
//          başlatır, hemen döner (hibrit tazeleme).
// KALIP:   Command Handler (CQRS) — DURUM DEĞİŞTİRİYOR

package command

import (
	"context"
	"strings"
	"sync"
	"time"

	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/domain"
)

const (
	// refreshTTL, aynı mağaza için iki canlı çekim arasındaki EN KISA
	// süre. Ekran her açılışta yenileme istiyor; kullanıcı sekmeler
	// arasında gidip gelirken saniyede bir mağazayı yeniden okumanın
	// karşılığı yok. Son tur bu süreden taze ise yeni çekim başlamıyor.
	refreshTTL = 60 * time.Second

	// refreshTimeout, arka plan çekiminin bağlamına verilen ömür. Büyük
	// bir mağazanın canlı okunması yirmi-kırk saniye sürebiliyor —
	// HTTP isteğinin yazma zaman aşımından uzun. İş bu yüzden istek
	// bağlamında değil, taze bir bağlamda koşuyor.
	refreshTimeout = 5 * time.Minute

	refreshStarted = "started"
	refreshSkipped = "skipped"
	refreshRunning = "running"
)

// StorePull, TEK bir mağazanın canlı çekimini yapan iş.
//
// FONKSİYON OLARAK ENJEKTE EDİLİYOR: üretimde
// PullChannelListingsHandler.PullOne, testte gerçek pazaryerine gitmeyen
// bir sahte. Clock'un saati enjekte etmesiyle aynı gerekçe — yan etkiyi
// teste bırakmak.
type StorePull func(ctx context.Context, sellerID string,
	conn application.MarketplaceConnection) error

// RefreshRegistry, o anda canlı çekimi süren mağazaları BELLEKTE tutar.
//
// NEDEN GEREKİYOR: aynı mağaza için ikinci bir yenileme isteği, biri
// sürerken yeni bir çekim BAŞLATMAMALI. İki çekim aynı anda aynı mağazayı
// okur, pazaryerinin hız sınırını iki katına çıkarır ve gelen kutusuna
// aynı ilanları iki kez yazmaya kalkardı.
//
// BELLEKTE: tek binary, tek kurulum; durum için ayrı bir servise gerek
// yok. Yeniden başlatmada küme boşalıyor — en kötüsü bir fazladan çekim.
//
// YENİLEME KOMUTU VE DURUM SORGUSU AYNI KÜMEYİ PAYLAŞIYOR: biri
// işaretliyor, öteki okuyor. İki ayrı küme olsaydı ekran
// "güncelleniyor…" göstergesini hiç göremezdi.
type RefreshRegistry struct {
	mu       sync.Mutex
	inflight map[string]struct{}
}

func NewRefreshRegistry() *RefreshRegistry {
	return &RefreshRegistry{inflight: make(map[string]struct{})}
}

// begin, mağazayı "çekiliyor" işaretler; zaten işaretliyse false döner.
//
// İŞARETLEME VE KONTROL TEK KİLİTTE: iki istek aynı anda gelse bile
// yalnız biri true alıyor, öteki çekimin sürdüğünü öğreniyor.
func (r *RefreshRegistry) begin(key string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.inflight[key]; ok {
		return false
	}
	r.inflight[key] = struct{}{}
	return true
}

func (r *RefreshRegistry) end(key string) {
	r.mu.Lock()
	delete(r.inflight, key)
	r.mu.Unlock()
}

// Refreshing, bir mağazanın canlı çekiminin sürüp sürmediğini söyler.
//
// DIŞA AÇIK: durum sorgusu (query.StoreRefreshStatusHandler) bu kümeyi
// okuyor — ekranın "güncelleniyor…" göstergesi buradan besleniyor.
func (r *RefreshRegistry) Refreshing(sellerID, channel,
	targetPartnerID string) bool {

	r.mu.Lock()
	defer r.mu.Unlock()
	_, ok := r.inflight[refreshKey(sellerID, channel, targetPartnerID)]
	return ok
}

// refreshKey, mağazayı tekilleştiren anahtar: satıcı × kanal × hedef.
func refreshKey(sellerID, channel, targetPartnerID string) string {
	return sellerID + "|" + channel + "|" + targetPartnerID
}

// rfc3339, zamanı RFC3339 metnine çevirir; sıfır zaman boş metin.
func rfc3339(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

// RefreshStoreListingsRequest, tek mağazanın canlı yenileme isteği.
type RefreshStoreListingsRequest struct {
	// SellerID, kurulumun sahibi firma. UÇ ONU TAŞIYOR ama sahiplik yine
	// de OwnerPartnerID'den çözülüyor (ADR-0036): istemcinin gönderdiği
	// kimliğe güvenilmiyor.
	SellerID string `query:"seller_id"`

	// TargetPartnerID, hangi mağaza (satıcı hesabı).
	TargetPartnerID string `query:"target_partner_id"`

	// Channel, hangi pazaryeri.
	Channel string `query:"channel"`
}

// RefreshStoreListingsHandler, tek bir mağazanın ilanlarını canlı çeker.
//
// ASENKRON VE BU ZORUNLU: büyük bir mağazanın canlı okunması HTTP yazma
// zaman aşımından uzun sürebiliyor. İstek çekimi arka planda başlatıp
// hemen dönüyor; ekran "güncelleniyor…" göstergesini durum ucundan
// yokluyor.
//
// İKİ BEKÇİ:
//   - TTL: son tur `refreshTTL` içindeyse yeni çekim başlamıyor
//     ("skipped"). Ekran her açılışta istiyor; saniyede bir mağazayı
//     yeniden okumanın karşılığı yok.
//   - EŞZAMANLILIK: bir çekim sürerken ikinci istek yenisini başlatmıyor
//     ("running").
type RefreshStoreListingsHandler struct {
	connections application.MarketplaceConnections
	pullRuns    application.ChannelPullRunRepository
	registry    *RefreshRegistry

	// channels, ilan ÇEKME ADAPTÖRÜ olan kanallar. Bağlantı bu kümede
	// olmayan bir kanala kuruluysa canlı yenileme yapılamıyor.
	channels map[string]struct{}

	// pull, asıl çekim. Adaptör yoksa (channels boş) hiç çağrılmıyor.
	pull StorePull

	clock Clock

	// Done, her arka plan çekimi bittiğinde mağaza anahtarını yazdığı
	// kanal. ÜRETİMDE NİL: yalnız testler goroutine'in bittiğini
	// beklemek için dolduruyor — Clock'un saati enjekte etmesiyle aynı
	// gerekçe, zamanlamayı teste bırakmak.
	Done chan<- string
}

func NewRefreshStoreListingsHandler(
	connections application.MarketplaceConnections,
	pullRuns application.ChannelPullRunRepository,
	registry *RefreshRegistry,
	channels []string,
	pull StorePull,
	clock Clock,
) *RefreshStoreListingsHandler {

	set := make(map[string]struct{}, len(channels))
	for _, c := range channels {
		if c = strings.TrimSpace(c); c != "" {
			set[c] = struct{}{}
		}
	}
	return &RefreshStoreListingsHandler{
		connections: connections, pullRuns: pullRuns,
		registry: registry, channels: set, pull: pull, clock: clock,
	}
}

// Handle, çekimi başlatır ve hemen döner.
func (h *RefreshStoreListingsHandler) Handle(ctx context.Context,
	req *RefreshStoreListingsRequest) (
	*application.StoreRefreshResponse, error) {

	// SAHİPLİK FİRMADAN (ADR-0036): istekteki seller_id değil, kurulumun
	// sahibi. Bağlantı yoksa çekilecek mağaza da yok.
	if h.connections == nil {
		return nil, domain.ErrOwnerRequired()
	}
	sellerID, err := h.connections.OwnerPartnerID(ctx)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(sellerID) == "" {
		return nil, domain.ErrOwnerRequired()
	}

	channel := strings.TrimSpace(req.Channel)
	partnerID := strings.TrimSpace(req.TargetPartnerID)
	if channel == "" {
		return nil, domain.ErrChannelRequired()
	}
	if partnerID == "" {
		return nil, domain.ErrDispatchTargetRequired()
	}

	// ADAPTÖR YOK → 404: o pazaryerinin ilan okuma kodu henüz yazılmamış.
	if _, ok := h.channels[channel]; !ok || h.pull == nil {
		return nil, domain.ErrStoreRefreshUnavailable(channel)
	}

	// EŞLEŞEN BAĞLANTI: mağaza doğrulanmış bir hesapla bağlı olmak
	// zorunda, yoksa her çekim yetki hatası üretirdi.
	conn, err := h.findConnection(ctx, channel, partnerID)
	if err != nil {
		return nil, err
	}

	key := refreshKey(sellerID, channel, partnerID)

	// SON TUR ZAMANI: hem TTL kararı hem yanıt alanı buradan. Hata
	// yutuluyor — tur kaydı okunamazsa çekim yine denensin.
	lastRunAt := h.lastRunAt(ctx, sellerID, channel, partnerID)

	// TTL: son tur tazeyse yeni çekim yok.
	if !lastRunAt.IsZero() && h.clock.Now().Sub(lastRunAt) < refreshTTL {
		return &application.StoreRefreshResponse{
			Status:    refreshSkipped,
			LastRunAt: rfc3339(lastRunAt),
		}, nil
	}

	// EŞZAMANLILIK: işaretleme başarısızsa bir çekim zaten sürüyor.
	if !h.registry.begin(key) {
		return &application.StoreRefreshResponse{
			Status:    refreshRunning,
			LastRunAt: rfc3339(lastRunAt),
		}, nil
	}

	// ARKA PLANDA: taze bir bağlamla, istek bağlamı dönüşte ölmesin diye.
	go h.run(key, sellerID, *conn)

	return &application.StoreRefreshResponse{
		Status:    refreshStarted,
		LastRunAt: rfc3339(lastRunAt),
	}, nil
}

// run, arka plan çekimini yürütür ve bitince işareti kaldırır.
//
// İŞARET HER DURUMDA KALKIYOR (defer): pull panik atsa bile mağaza
// sonsuza dek "çekiliyor" kalmamalı.
func (h *RefreshStoreListingsHandler) run(key, sellerID string,
	conn application.MarketplaceConnection) {

	defer func() {
		h.registry.end(key)
		if h.Done != nil {
			h.Done <- key
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), refreshTimeout)
	defer cancel()

	// HATA YUTULUYOR: çekim sonucu (ham hata dahil) tur kaydına pull'un
	// içinde yazılıyor; ekran durum ucundan okuyor.
	_ = h.pull(ctx, sellerID, conn)
}

// findConnection, mağazaya ait doğrulanmış bağlantıyı bulur.
//
// BAĞLANTI YOKSA 404: istenen mağaza bu kurulumda doğrulanmış bir
// hesaba karşılık gelmiyor.
func (h *RefreshStoreListingsHandler) findConnection(ctx context.Context,
	channel, partnerID string) (*application.MarketplaceConnection, error) {

	conns, err := h.connections.List(ctx)
	if err != nil {
		return nil, err
	}
	for i := range conns {
		if conns[i].Channel == channel && conns[i].PartnerID == partnerID {
			return &conns[i], nil
		}
	}
	return nil, domain.ErrStoreConnectionMissing(channel)
}

// lastRunAt, mağazanın son tur anını verir; yoksa ya da okunamazsa sıfır.
func (h *RefreshStoreListingsHandler) lastRunAt(ctx context.Context,
	sellerID, channel, partnerID string) time.Time {

	if h.pullRuns == nil {
		return time.Time{}
	}
	run, err := h.pullRuns.ForTarget(ctx, sellerID, channel, partnerID)
	if err != nil || run == nil {
		return time.Time{}
	}
	return run.LastRunAt
}

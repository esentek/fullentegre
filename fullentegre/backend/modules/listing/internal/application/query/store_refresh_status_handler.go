// ROL:     INBOUND PORT
//          "Satıcı / Pazaryeri Ürünleri" ekranının canlı yenileme
//          göstergesini besleyen ucuz yoklama sorgusu (hibrit tazeleme).
// KALIP:   Query Handler (CQRS) — YALNIZ OKUYOR

package query

import (
	"context"
	"strings"
	"time"

	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/domain"
)

// storeRefreshState, bir mağazanın canlı çekiminin sürüp sürmediğini
// söyleyen küçük yetenek.
//
// ARAYÜZ BURADA TANIMLI: tüketici kendi ihtiyacını tarif ediyor (Go
// kuralı). Karşılayıcısı command.RefreshRegistry; query katmanı command'ı
// import etmiyor, yalnız aynı imzayı örtülü karşılıyor.
type storeRefreshState interface {
	Refreshing(sellerID, channel, targetPartnerID string) bool
}

// StoreRefreshStatusRequest, yenileme durumu sorgusu.
type StoreRefreshStatusRequest struct {
	// SellerID, kurulumun sahibi firma. Sahiplik yine de
	// OwnerPartnerID'den çözülüyor (ADR-0036).
	SellerID string `query:"seller_id"`

	// TargetPartnerID, hangi mağaza.
	TargetPartnerID string `query:"target_partner_id"`

	// Channel, hangi pazaryeri.
	Channel string `query:"channel"`
}

// StoreRefreshStatusHandler, mağazanın canlı yenileme durumunu verir.
//
// MASAÜSTÜ ~3 SANİYEDE BİR YOKLUYOR: refreshing=true iken
// "güncelleniyor…" yazıyor; false'a dönüp last_run_at ilerleyince listeyi
// bir kez yeniden yüklüyor.
//
// İKİ KAYNAK: "şu an çekiliyor mu" bellekteki kümeden (RefreshRegistry),
// "en son ne zaman / hangi hatayla" tur kaydından.
type StoreRefreshStatusHandler struct {
	connections application.MarketplaceConnections
	pullRuns    application.ChannelPullRunRepository
	state       storeRefreshState
}

func NewStoreRefreshStatusHandler(
	connections application.MarketplaceConnections,
	pullRuns application.ChannelPullRunRepository,
	state storeRefreshState,
) *StoreRefreshStatusHandler {
	return &StoreRefreshStatusHandler{
		connections: connections, pullRuns: pullRuns, state: state,
	}
}

// Handle, mağazanın yenileme durumunu verir.
func (h *StoreRefreshStatusHandler) Handle(ctx context.Context,
	req *StoreRefreshStatusRequest) (
	*application.StoreRefreshStatusResponse, error) {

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

	out := &application.StoreRefreshStatusResponse{}
	if h.state != nil {
		out.Refreshing = h.state.Refreshing(sellerID, channel, partnerID)
	}

	// SON TUR: zaman damgası ve HAM hata (ADR-0054 §1, §4). Hata
	// yutuluyor — tur kaydı okunamazsa gösterge yine çalışsın.
	if h.pullRuns != nil {
		if run, err := h.pullRuns.ForTarget(ctx, sellerID, channel,
			partnerID); err == nil && run != nil {
			if !run.LastRunAt.IsZero() {
				out.LastRunAt = run.LastRunAt.UTC().Format(time.RFC3339)
			}
			out.LastError = run.LastError
		}
	}
	return out, nil
}

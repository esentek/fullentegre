// ROL:     INBOUND PORT
//          "Panel Bilgi Tablosu" sorgusu ve handler'ı. Pazaryerlerinin
//          davranış farklarını kullanıcıya gösteriyor.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"
	"sort"

	"fullentegre/modules/order/internal/application"
	"fullentegre/modules/order/internal/domain"
)

type ListCapabilitiesRequest struct{}

type ListCapabilitiesHandler struct {
	fetchers map[domain.Marketplace]application.CapabilityRegistry
}

func NewListCapabilitiesHandler(f map[domain.Marketplace]application.CapabilityRegistry) *ListCapabilitiesHandler {
	return &ListCapabilitiesHandler{fetchers: f}
}

// Handle, her pazaryerinin yetenek beyanını döner.
//
// Tablo ELLE YAZILMIYOR: adapter'ların beyanından üretiliyor. Aynı beyan
// arayüzdeki düğmeleri de sürdüğü için tablo ile davranış ayrışamaz.
func (h *ListCapabilitiesHandler) Handle(ctx context.Context, _ *ListCapabilitiesRequest) (*application.CapabilityListResponse, error) {
	out := make(application.CapabilityListResponse, 0, len(h.fetchers))
	for _, f := range h.fetchers {
		out = append(out, application.ToCapabilityResponse(f.Capabilities()))
	}

	// Sıra kararlı olsun: map gezintisi her çağrıda farklı sıra veriyor ve
	// tablo satırları yer değiştiriyor.
	sort.Slice(out, func(i, j int) bool {
		return out[i].Marketplace < out[j].Marketplace
	})
	return &out, nil
}

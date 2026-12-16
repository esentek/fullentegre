// ROL:     INBOUND PORT
//          Pazaryerlerinin alan kurallarının ANLATIMINI verir (change 19).
// KALIP:   Query Handler (CQRS) — YALNIZ OKUYOR

package query

import (
	"context"
	"sort"

	"fullentegre/modules/listing/internal/application"
)

// ChannelRulesRequest, kural listesi isteği.
//
// SATICI KİMLİĞİ YOK: kanal kuralı satıcıya göre değişmiyor, kanalın
// kendi kuralı. Hiçbir kayıt okunmuyor.
type ChannelRulesRequest struct{}

// ListChannelRulesHandler, kanal × alan kurallarını verir.
//
// EKRAN KURAL BİLMİYOR: her alanın yanındaki ⓘ bu listeden doluyor.
// Beşinci kanal eklendiğinde masaüstünde tek satır değişmiyor.
type ListChannelRulesHandler struct {
	rules []application.ChannelFieldRules
}

func NewListChannelRulesHandler(
	rules []application.ChannelFieldRules,
) *ListChannelRulesHandler {
	return &ListChannelRulesHandler{rules: rules}
}

// Handle, kuralları döner.
func (h *ListChannelRulesHandler) Handle(_ context.Context,
	_ *ChannelRulesRequest) (*application.ChannelRuleListResponse, error) {

	out := &application.ChannelRuleListResponse{
		Rules: []application.ChannelFieldRuleView{},
	}
	for _, r := range h.rules {
		if r == nil {
			continue
		}
		for field, text := range r.Describe() {
			out.Rules = append(out.Rules, application.ChannelFieldRuleView{
				Channel: r.Channel(),
				Field:   string(field),
				Text:    text,
			})
		}
	}
	// SIRA SABİT: eşleme gezintisi her koşuda başka sıra veriyor.
	sort.Slice(out.Rules, func(i, j int) bool {
		if out.Rules[i].Channel != out.Rules[j].Channel {
			return out.Rules[i].Channel < out.Rules[j].Channel
		}
		return out.Rules[i].Field < out.Rules[j].Field
	})
	return out, nil
}

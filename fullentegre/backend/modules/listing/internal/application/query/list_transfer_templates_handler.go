// ROL:     INBOUND PORT
//          Bir kanalın aktarım şablonlarını ve form şemasını verir
//          (change 19).
// KALIP:   Query Handler (CQRS) — YALNIZ OKUYOR

package query

import (
	"context"
	"strings"

	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/domain"
)

// ListTransferTemplatesRequest, şablon listesi isteği.
type ListTransferTemplatesRequest struct {
	SellerID string `query:"seller_id"`
	Channel  string `query:"channel"`

	// TargetPartnerID boşsa kanaldaki BÜTÜN satıcıların şablonları
	// dönüyor: liste ekranı satıcı kolonunu böyle dolduruyor.
	TargetPartnerID string `query:"target_partner_id"`
}

// ListTransferTemplatesHandler, şablonları ve form şemasını verir.
//
// ŞEMA DA DÖNÜYOR çünkü form alanları KANALDAN geliyor. Masaüstünde
// kanal başına ayrı form kodu yazılmıyor: beşinci kanal eklendiğinde
// ekran değişmiyor.
type ListTransferTemplatesHandler struct {
	templates application.TransferTemplateRepository
	rules     map[string]application.ChannelFieldRules
}

func NewListTransferTemplatesHandler(
	templates application.TransferTemplateRepository,
	rules []application.ChannelFieldRules,
) *ListTransferTemplatesHandler {
	byChannel := make(map[string]application.ChannelFieldRules, len(rules))
	for _, r := range rules {
		if r == nil {
			continue
		}
		byChannel[r.Channel()] = r
	}
	return &ListTransferTemplatesHandler{templates: templates, rules: byChannel}
}

// Handle, şablonları verir.
func (h *ListTransferTemplatesHandler) Handle(ctx context.Context,
	req *ListTransferTemplatesRequest) (
	*application.TransferTemplateListResponse, error) {

	if strings.TrimSpace(req.SellerID) == "" {
		return nil, domain.ErrOwnerRequired()
	}
	channel := strings.TrimSpace(req.Channel)
	if channel == "" {
		return nil, domain.ErrChannelRequired()
	}

	templates, err := h.templates.ForChannel(ctx, req.SellerID, channel,
		strings.TrimSpace(req.TargetPartnerID))
	if err != nil {
		return nil, err
	}

	out := &application.TransferTemplateListResponse{
		Channel:   channel,
		Templates: make([]application.TransferTemplateView, 0, len(templates)),
		Schema:    []application.TransferTemplateFieldView{},
	}
	for _, t := range templates {
		out.Templates = append(out.Templates, application.TransferTemplateView{
			ID:              t.ID,
			Channel:         t.Channel,
			TargetPartnerID: t.TargetPartnerID,
			Name:            t.Name,
			Fields:          t.Fields,
		})
	}

	if rules, known := h.rules[channel]; known {
		for _, f := range rules.TemplateFields() {
			view := application.TransferTemplateFieldView{
				Key:      f.Key,
				Label:    f.Label,
				Kind:     f.Kind,
				Required: f.Required,
				Hint:     f.Hint,
			}
			for _, o := range f.Options {
				view.Options = append(view.Options,
					application.ChannelAttributeOptionView{
						Value: o.Value, Label: o.Label,
					})
			}
			out.Schema = append(out.Schema, view)
		}
	}
	return out, nil
}

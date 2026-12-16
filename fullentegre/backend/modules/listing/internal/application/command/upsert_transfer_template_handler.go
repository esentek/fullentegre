// ROL:     INBOUND PORT
//          Aktarım şablonunu yazar ve siler (change 19).
// KALIP:   Command Handler (CQRS) — DURUM DEĞİŞTİRİYOR

package command

import (
	"context"
	"strings"

	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/domain"
)

// UpsertTransferTemplateRequest, şablon yazma isteği.
type UpsertTransferTemplateRequest struct {
	TemplateID string `params:"id"`
	SellerID   string `json:"seller_id"`

	// TargetPartnerID, şablonun ait olduğu SATICI.
	//
	// ZORUNLU: her satıcının kendi kanal panelindeki depo adresi ve kargo
	// anlaşması farklı. Satıcısız şablon hangi depodan çıkacağını
	// söyleyemiyor.
	TargetPartnerID string `json:"target_partner_id"`

	Channel string `json:"channel"`
	Name    string `json:"name"`

	// Fields, KANALA ÖZEL ALANLAR. Hangi anahtarların geçerli olduğunu
	// kanal adaptörü söylüyor ve yazmadan önce doğruluyor.
	Fields map[string]string `json:"fields"`
}

// UpsertTransferTemplateHandler, şablonu yazar ya da günceller.
type UpsertTransferTemplateHandler struct {
	templates application.TransferTemplateRepository
	rules     map[string]application.ChannelFieldRules
	ids       application.IDGenerator
}

func NewUpsertTransferTemplateHandler(
	templates application.TransferTemplateRepository,
	rules []application.ChannelFieldRules,
	ids application.IDGenerator,
) *UpsertTransferTemplateHandler {
	byChannel := make(map[string]application.ChannelFieldRules, len(rules))
	for _, r := range rules {
		if r == nil {
			continue
		}
		byChannel[r.Channel()] = r
	}
	return &UpsertTransferTemplateHandler{
		templates: templates, rules: byChannel, ids: ids,
	}
}

// Handle, şablonu yazar.
func (h *UpsertTransferTemplateHandler) Handle(ctx context.Context,
	req *UpsertTransferTemplateRequest) (
	*application.TransferTemplateView, error) {

	if strings.TrimSpace(req.SellerID) == "" {
		return nil, domain.ErrOwnerRequired()
	}

	channel := strings.TrimSpace(req.Channel)
	// ALANLAR KANALIN KURALINA KARŞI DOĞRULANIYOR: her kanal farklı şey
	// istiyor ve geçersiz anahtar sessizce saklanırsa gönderim anında
	// eksik gider.
	if rules, known := h.rules[channel]; known {
		if err := rules.ValidateTemplate(req.Fields); err != nil {
			return nil, err
		}
	}

	id := strings.TrimSpace(req.TemplateID)
	if id == "" {
		id = h.ids.NewID()
	}

	t, err := domain.NewTransferTemplate(domain.NewTransferTemplateRequest{
		ID:              id,
		SellerID:        req.SellerID,
		TargetPartnerID: req.TargetPartnerID,
		Channel:         channel,
		Name:            req.Name,
		Fields:          req.Fields,
	})
	if err != nil {
		return nil, err
	}
	if err := h.templates.Upsert(ctx, t); err != nil {
		return nil, err
	}

	return &application.TransferTemplateView{
		ID:              t.ID,
		Channel:         t.Channel,
		TargetPartnerID: t.TargetPartnerID,
		Name:            t.Name,
		Fields:          t.Fields,
	}, nil
}

// DeleteTransferTemplateRequest, şablon silme isteği.
type DeleteTransferTemplateRequest struct {
	TemplateID string `params:"id"`
	SellerID   string `query:"seller_id"`
}

// DeleteTransferTemplateHandler, şablonu siler.
//
// ŞABLONU KULLANAN ÜRÜN SEÇİMİ SİLİNMİYOR, yalnız şablonsuz kalıyor.
// Seçimi silmek, kullanıcının kurduğu hedefi habersiz kaldırmak olurdu;
// ekran "şablon tanımlı değil" diyor ve nereden ekleneceğini söylüyor.
type DeleteTransferTemplateHandler struct {
	templates application.TransferTemplateRepository
}

func NewDeleteTransferTemplateHandler(
	templates application.TransferTemplateRepository,
) *DeleteTransferTemplateHandler {
	return &DeleteTransferTemplateHandler{templates: templates}
}

// Handle, şablonu siler.
func (h *DeleteTransferTemplateHandler) Handle(ctx context.Context,
	req *DeleteTransferTemplateRequest) (*application.Empty, error) {

	if strings.TrimSpace(req.SellerID) == "" {
		return nil, domain.ErrOwnerRequired()
	}
	if err := h.templates.Delete(ctx, req.SellerID, req.TemplateID); err != nil {
		return nil, err
	}
	return &application.Empty{}, nil
}

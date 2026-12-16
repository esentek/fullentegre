// ROL:     INBOUND PORT
//          "Kalemin özelliklerini yaz" komutu ve handler'ı.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// SetItemAttributesRequest, kalemin özellik kümesini TAMAMEN değiştirir.
//
// Tek tek ekleme/silme uçları yok: ekran bütün listeyi gönderiyor ve
// kaydediyor. Parça parça uç olsa ekranın gösterdiği liste ile kayıt
// arasında ara durumlar doğuyor.
type SetItemAttributesRequest struct {
	ItemID   string `params:"id"`
	SellerID string `json:"seller_id"`

	Attributes []application.AttributeResponse `json:"attributes"`
}

// SetItemAttributesHandler, özellik kümesini yazar.
type SetItemAttributesHandler struct {
	items application.ItemRepository
}

func NewSetItemAttributesHandler(items application.ItemRepository) *SetItemAttributesHandler {
	return &SetItemAttributesHandler{items: items}
}

func (h *SetItemAttributesHandler) Handle(ctx context.Context, req *SetItemAttributesRequest) (*application.AttributeList, error) {
	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}
	if _, err := h.items.FindByID(ctx, req.SellerID, req.ItemID); err != nil {
		return nil, err
	}

	// Tür çözümü, sayı doğrulaması ve "aynı anahtar iki kere olmaz" kuralı
	// tek yerde: AttributesFromResponse.
	attrs, err := application.AttributesFromResponse(req.Attributes)
	if err != nil {
		return nil, err
	}

	if err := h.items.SetAttributes(ctx, req.SellerID, req.ItemID, attrs); err != nil {
		return nil, err
	}
	out := application.AttributeList(application.AttributesToResponse(attrs))
	return &out, nil
}

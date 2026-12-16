// ROL:     INBOUND PORT
//          "Birimleri listele" sorgusu ve handler'ı. Kalem formundaki birim
//          seçim kutusunu dolduruyor.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// ListUnitsRequest, birim listesi isteği.
type ListUnitsRequest struct {
	SellerID string `query:"seller_id"`
}

// ListUnitsHandler, satıcının birimlerini döner.
type ListUnitsHandler struct {
	units application.UnitRepository
}

func NewListUnitsHandler(units application.UnitRepository) *ListUnitsHandler {
	return &ListUnitsHandler{units: units}
}

// Handle, birimleri döner.
//
// Liste sayfalanmıyor: birim sayısı bir işletmede on-yirmiyi geçmiyor ve
// seçim kutusu hepsini birden göstermek zorunda.
func (h *ListUnitsHandler) Handle(ctx context.Context, req *ListUnitsRequest) (*application.NamedRecordList, error) {
	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}
	units, err := h.units.List(ctx, req.SellerID)
	if err != nil {
		return nil, err
	}
	out := make(application.NamedRecordList, 0, len(units))
	for _, u := range units {
		out = append(out, application.NamedRecord{ID: u.ID, Name: u.Name})
	}
	return &out, nil
}

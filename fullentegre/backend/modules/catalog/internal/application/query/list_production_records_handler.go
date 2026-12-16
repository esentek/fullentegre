// ROL:     INBOUND PORT
//          "Üretim kayıtlarını listele" sorgusu ve handler'ı.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// ListProductionRecordsRequest, üretim kaydı listesi isteği.
type ListProductionRecordsRequest struct {
	SellerID string `query:"seller_id"`
	// ItemID boşsa bütün kalemlerin kayıtları.
	ItemID string `query:"item_id"`

	Limit  int `query:"limit"`
	Offset int `query:"offset"`
}

// ListProductionRecordsHandler, üretim kayıtlarını döner.
type ListProductionRecordsHandler struct {
	production application.ProductionRepository
}

func NewListProductionRecordsHandler(production application.ProductionRepository) *ListProductionRecordsHandler {
	return &ListProductionRecordsHandler{production: production}
}

func (h *ListProductionRecordsHandler) Handle(ctx context.Context, req *ListProductionRecordsRequest) (*application.ProductionListResponse, error) {
	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	limit := pageSize(req.Limit)
	offset := pageOffset(req.Offset)
	records, total, err := h.production.List(ctx, req.SellerID, req.ItemID, limit, offset)
	if err != nil {
		return nil, err
	}
	if records == nil {
		records = []application.ProductionSummary{}
	}
	return &application.ProductionListResponse{
		Records: records,
		Page:    application.Page{Total: total, Limit: limit, Offset: offset},
	}, nil
}

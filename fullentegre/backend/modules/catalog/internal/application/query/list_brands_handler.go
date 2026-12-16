// ROL:     INBOUND PORT
//          "Markaları listele" sorgusu ve handler'ı.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// ListBrandsRequest, marka listesi isteği.
type ListBrandsRequest struct {
	SellerID string `query:"seller_id"`
}

// ListBrandsHandler, satıcının markalarını döner.
type ListBrandsHandler struct {
	brands application.BrandRepository
}

func NewListBrandsHandler(brands application.BrandRepository) *ListBrandsHandler {
	return &ListBrandsHandler{brands: brands}
}

func (h *ListBrandsHandler) Handle(ctx context.Context, req *ListBrandsRequest) (*application.NamedRecordList, error) {
	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}
	brands, err := h.brands.List(ctx, req.SellerID)
	if err != nil {
		return nil, err
	}
	out := application.NamedRecordList(brands)
	if out == nil {
		out = application.NamedRecordList{}
	}
	return &out, nil
}

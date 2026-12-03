// ROL:     INBOUND PORT
//          "İş ortağını kimliğiyle getir" sorgusu ve handler'ı.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"

	"fullentegre/modules/partners/internal/application"
	"fullentegre/modules/partners/internal/domain"
)

// GetBusinessPartnerRequest, yol parametresinden :id alır.
type GetBusinessPartnerRequest struct {
	ID string `params:"id"`
}

type GetBusinessPartnerHandler struct {
	repo application.BusinessPartnerRepository
}

func NewGetBusinessPartnerHandler(repo application.BusinessPartnerRepository) *GetBusinessPartnerHandler {
	return &GetBusinessPartnerHandler{repo: repo}
}

func (h *GetBusinessPartnerHandler) Handle(ctx context.Context, req *GetBusinessPartnerRequest) (*application.BusinessPartnerResponse, error) {
	p, err := h.repo.FindByID(ctx, domain.BusinessPartnerID(req.ID))
	if err != nil {
		return nil, err
	}
	return application.ToResponse(p), nil
}

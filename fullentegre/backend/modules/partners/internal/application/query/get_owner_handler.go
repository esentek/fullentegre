// ROL:     INBOUND PORT
//          "Firma (Owner) kaydını getir" sorgusu ve handler'ı. Durum
//          değiştirmez (query).
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"

	"fullentegre/modules/partners/internal/application"
)

// GetOwnerRequest, girdi gerektirmez.
type GetOwnerRequest struct{}

type GetOwnerHandler struct {
	repo application.BusinessPartnerRepository
}

func NewGetOwnerHandler(repo application.BusinessPartnerRepository) *GetOwnerHandler {
	return &GetOwnerHandler{repo: repo}
}

func (h *GetOwnerHandler) Handle(ctx context.Context, _ *GetOwnerRequest) (*application.BusinessPartnerResponse, error) {
	p, err := h.repo.FindOwner(ctx)
	if err != nil {
		return nil, err
	}
	return application.ToResponse(p), nil
}

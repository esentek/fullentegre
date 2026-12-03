// ROL:     INBOUND PORT
//          "Müşterileri listele" sorgusu ve handler'ı. Customer rolündeki
//          iş ortaklarını döner.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"

	"fullentegre/modules/partners/internal/application"
	"fullentegre/modules/partners/internal/domain"
)

// ListCustomersRequest, girdi gerektirmez.
type ListCustomersRequest struct{}

type ListCustomersHandler struct {
	repo application.BusinessPartnerRepository
}

func NewListCustomersHandler(repo application.BusinessPartnerRepository) *ListCustomersHandler {
	return &ListCustomersHandler{repo: repo}
}

func (h *ListCustomersHandler) Handle(ctx context.Context, _ *ListCustomersRequest) (*application.CustomerList, error) {
	partners, err := h.repo.List(ctx, domain.RoleCustomer)
	if err != nil {
		return nil, err
	}
	out := make(application.CustomerList, len(partners))
	for i, p := range partners {
		out[i] = *application.ToResponse(p)
	}
	return &out, nil
}

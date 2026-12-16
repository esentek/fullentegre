// ROL:     INBOUND PORT
//          "Tedarikçileri listele" sorgusu ve handler'ı. Supplier
//          rolündeki iş ortaklarını döner.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"

	"fullentegre/modules/partners/internal/application"
	"fullentegre/modules/partners/internal/domain"
)

// ListSuppliersRequest, girdi gerektirmez.
//
// Satıcı kimliği YOK ve bilerek yok: iş ortağı kaydı firma çapında, satıcı
// başına değil (partners.business_partners tablosunda seller_id yok). Her
// kurulum tek bir firmaya ait; tedarikçiden mal firma alıyor, hangi satıcı
// hesabının o malı sattığı ayrı bir soru.
type ListSuppliersRequest struct{}

// ListSuppliersHandler, tedarikçileri döner.
type ListSuppliersHandler struct {
	repo application.BusinessPartnerRepository
}

func NewListSuppliersHandler(repo application.BusinessPartnerRepository) *ListSuppliersHandler {
	return &ListSuppliersHandler{repo: repo}
}

func (h *ListSuppliersHandler) Handle(ctx context.Context, _ *ListSuppliersRequest) ([]*application.BusinessPartnerResponse, error) {
	partners, err := h.repo.List(ctx, domain.RoleSupplier)
	if err != nil {
		return nil, err
	}
	out := make([]*application.BusinessPartnerResponse, len(partners))
	for i, p := range partners {
		out[i] = application.ToResponse(p)
	}
	return out, nil
}

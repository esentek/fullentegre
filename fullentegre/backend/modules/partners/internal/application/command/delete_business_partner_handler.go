// ROL:     INBOUND PORT
//          "İş ortağını kalıcı sil" komutu ve handler'ı. Firma (Owner) kaydı
//          silinemez; yalnızca müşteri/tedarikçi kayıtları silinebilir.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"
	"fmt"

	"fullentegre/modules/partners/internal/application"
	"fullentegre/modules/partners/internal/domain"
	"fullentegre/pkg/apperr"
)

// DeleteBusinessPartnerRequest, :id yol parametresini alır.
type DeleteBusinessPartnerRequest struct {
	ID string `params:"id"`
}

type DeleteBusinessPartnerHandler struct {
	repo application.BusinessPartnerRepository
}

func NewDeleteBusinessPartnerHandler(repo application.BusinessPartnerRepository) *DeleteBusinessPartnerHandler {
	return &DeleteBusinessPartnerHandler{repo: repo}
}

func (h *DeleteBusinessPartnerHandler) Handle(ctx context.Context, req *DeleteBusinessPartnerRequest) (*application.Empty, error) {
	id := domain.BusinessPartnerID(req.ID)
	p, err := h.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if p.Role().IsOwner() {
		return nil, apperr.Invalid("business_partner.owner_cannot_delete", "firma kaydı silinemez")
	}
	if err := h.repo.Delete(ctx, id); err != nil {
		return nil, fmt.Errorf("iş ortağı silinemedi: %w", err)
	}
	return &application.Empty{}, nil
}

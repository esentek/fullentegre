// ROL:     INBOUND PORT
//          "İş ortağını pasife al" komutu ve handler'ı. Owner pasife alınamaz
//          (domain kuralı).
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"
	"fmt"

	"fullentegre/modules/partners/internal/application"
	"fullentegre/modules/partners/internal/domain"
)

// DeactivateBusinessPartnerRequest, :id yol parametresini alır.
type DeactivateBusinessPartnerRequest struct {
	ID string `params:"id"`
}

type DeactivateBusinessPartnerHandler struct {
	repo application.BusinessPartnerRepository
}

func NewDeactivateBusinessPartnerHandler(repo application.BusinessPartnerRepository) *DeactivateBusinessPartnerHandler {
	return &DeactivateBusinessPartnerHandler{repo: repo}
}

func (h *DeactivateBusinessPartnerHandler) Handle(ctx context.Context, req *DeactivateBusinessPartnerRequest) (*application.Empty, error) {
	p, err := h.repo.FindByID(ctx, domain.BusinessPartnerID(req.ID))
	if err != nil {
		return nil, err
	}
	if err := p.Deactivate(); err != nil {
		return nil, err
	}
	if err := h.repo.Update(ctx, p); err != nil {
		return nil, fmt.Errorf("pasife alma kaydedilemedi: %w", err)
	}
	return &application.Empty{}, nil
}

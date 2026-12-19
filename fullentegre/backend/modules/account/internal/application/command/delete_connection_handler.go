// ROL:     INBOUND PORT
//          "Bağlantıyı sil" komutu ve handler'ı. Kayıt veritabanından
//          kaldırılır; silinmiş işaretlemesi yapılmaz.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"

	"fullentegre/modules/account/internal/application"
	"fullentegre/modules/account/internal/domain"
)

// DeleteConnectionRequest, silme komutu. ID yol parametresinden, sahibi
// olan iş ortağı ?business_partner_id= sorgu parametresinden gelir
// (ADR-0036 kural 10).
type DeleteConnectionRequest struct {
	ID                string `params:"id"`
	BusinessPartnerID string `query:"business_partner_id"`
}

type DeleteConnectionHandler struct {
	repo application.ConnectionRepository
}

func NewDeleteConnectionHandler(repo application.ConnectionRepository) *DeleteConnectionHandler {
	return &DeleteConnectionHandler{repo: repo}
}

func (h *DeleteConnectionHandler) Handle(ctx context.Context, req *DeleteConnectionRequest) (*application.Empty, error) {
	partnerID, err := application.ParseBusinessPartnerID(req.BusinessPartnerID)
	if err != nil {
		return nil, err
	}
	id := domain.ConnectionID(req.ID)

	// Var olmayan ya da başka bir iş ortağına ait kayıt için 404 dönmesi
	// gerekiyor; silme sessizce başarılı görünmemeli.
	if _, err := h.repo.FindByID(ctx, id, partnerID); err != nil {
		return nil, err
	}
	if err := h.repo.Delete(ctx, id, partnerID); err != nil {
		return nil, err
	}
	return nil, nil
}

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

// DeleteConnectionRequest, silme komutu. ID yol parametresinden gelir.
type DeleteConnectionRequest struct {
	ID string `params:"id"`
}

type DeleteConnectionHandler struct {
	repo application.ConnectionRepository
}

func NewDeleteConnectionHandler(repo application.ConnectionRepository) *DeleteConnectionHandler {
	return &DeleteConnectionHandler{repo: repo}
}

func (h *DeleteConnectionHandler) Handle(ctx context.Context, req *DeleteConnectionRequest) (*application.Empty, error) {
	id := domain.ConnectionID(req.ID)

	// Var olmayan kayıt için 404 dönmesi gerekiyor; silme sessizce başarılı
	// görünmemeli.
	if _, err := h.repo.FindByID(ctx, id); err != nil {
		return nil, err
	}
	if err := h.repo.Delete(ctx, id); err != nil {
		return nil, err
	}
	return nil, nil
}

// ROL:     INBOUND PORT
//          "Bağlantıyı kes" komutu ve handler'ı. Kimlik bilgilerini SİLMEZ;
//          durumu "bağlı değil"e çeker.
//
//          Silmekten ayrı tutuluyor: kullanıcı bağlantıyı geçici olarak
//          kapatmak isteyebilir ve sonra tek adımda geri açabilsin. Kaydı
//          tamamen kaldırmak için ayrı bir silme ucu var.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"
	"fmt"

	"fullentegre/modules/account/internal/application"
	"fullentegre/modules/account/internal/domain"
)

// DisconnectConnectionRequest, kesme komutu. ID yol parametresinden gelir.
type DisconnectConnectionRequest struct {
	ID string `params:"id"`
}

type DisconnectConnectionHandler struct {
	repo application.ConnectionRepository
}

func NewDisconnectConnectionHandler(repo application.ConnectionRepository) *DisconnectConnectionHandler {
	return &DisconnectConnectionHandler{repo: repo}
}

func (h *DisconnectConnectionHandler) Handle(ctx context.Context, req *DisconnectConnectionRequest) (*application.ConnectionResponse, error) {
	conn, err := h.repo.FindByID(ctx, domain.ConnectionID(req.ID))
	if err != nil {
		return nil, err
	}

	conn.Disconnect()

	if err := h.repo.Update(ctx, conn); err != nil {
		return nil, fmt.Errorf("bağlantı kesilemedi: %w", err)
	}
	return application.ToResponse(conn), nil
}

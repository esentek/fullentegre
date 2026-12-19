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

// DisconnectConnectionRequest, kesme komutu. ID yol parametresinden, sahibi
// olan iş ortağı ?business_partner_id= sorgu parametresinden gelir
// (ADR-0036 kural 10).
type DisconnectConnectionRequest struct {
	ID                string `params:"id"`
	BusinessPartnerID string `query:"business_partner_id"`
}

type DisconnectConnectionHandler struct {
	repo application.ConnectionRepository
	enc  application.Encryptor
}

func NewDisconnectConnectionHandler(repo application.ConnectionRepository, enc application.Encryptor) *DisconnectConnectionHandler {
	return &DisconnectConnectionHandler{repo: repo, enc: enc}
}

func (h *DisconnectConnectionHandler) Handle(ctx context.Context, req *DisconnectConnectionRequest) (*application.ConnectionResponse, error) {
	partnerID, err := application.ParseBusinessPartnerID(req.BusinessPartnerID)
	if err != nil {
		return nil, err
	}
	conn, err := h.repo.FindByID(ctx, domain.ConnectionID(req.ID), partnerID)
	if err != nil {
		return nil, err
	}

	// Kayıt zaten yazılıyor; eski (AAD'siz) biçimdeyse bu fırsatla kayda
	// bağlı biçime geçiriliyor. Çözülemezse dokunulmuyor: kesme işlemi
	// kimlik bilgisine bağlı değil.
	_, _, _ = application.OpenCredentials(h.enc, conn)

	conn.Disconnect()

	if err := h.repo.Update(ctx, conn); err != nil {
		return nil, fmt.Errorf("bağlantı kesilemedi: %w", err)
	}
	return application.ToResponse(conn), nil
}

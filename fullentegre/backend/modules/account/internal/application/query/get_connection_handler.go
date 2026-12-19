// ROL:     INBOUND PORT
//          "Tek bağlantıyı getir" sorgusu ve handler'ı. Kimlik bilgilerini
//          çözer ama maskeleyerek döner; düz metin hiçbir zaman dışarı
//          çıkmaz (ADR-0022, ADR-0036).
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"

	"fullentegre/modules/account/internal/application"
	"fullentegre/modules/account/internal/domain"
)

// GetConnectionRequest, ID yol parametresinden, sahibi olan iş ortağı
// ?business_partner_id= sorgu parametresinden gelir (ADR-0036 kural 10).
type GetConnectionRequest struct {
	ID                string `params:"id"`
	BusinessPartnerID string `query:"business_partner_id"`
}

type GetConnectionHandler struct {
	repo application.ConnectionRepository
	enc  application.Encryptor
}

func NewGetConnectionHandler(repo application.ConnectionRepository, enc application.Encryptor) *GetConnectionHandler {
	return &GetConnectionHandler{repo: repo, enc: enc}
}

func (h *GetConnectionHandler) Handle(ctx context.Context, req *GetConnectionRequest) (*application.ConnectionDetailResponse, error) {
	partnerID, err := application.ParseBusinessPartnerID(req.BusinessPartnerID)
	if err != nil {
		return nil, err
	}
	conn, err := h.repo.FindByID(ctx, domain.ConnectionID(req.ID), partnerID)
	if err != nil {
		return nil, err
	}

	out := &application.ConnectionDetailResponse{
		ID:                string(conn.ID()),
		BusinessPartnerID: conn.BusinessPartnerID(),
		Platform:          string(conn.Platform()),
		Status:            string(conn.Status()),
	}

	// Kimlik bilgisi çözülemezse bağlantının kendisi yine döner; alan boş
	// kalır. Anahtar değişmiş olabilir ve bu, kaydı görünmez yapmamalı.
	//
	// Okuma yazmaz: eski biçimdeki kayıt burada yeniden şifrelenmiş olsa da
	// kaydedilmiyor; bir sonraki yazımda yeni biçime geçer.
	creds, _, err := application.OpenCredentials(h.enc, conn)
	if err != nil {
		return out, nil
	}
	out.Credentials = application.MaskCredentials(conn.Platform(), creds)
	return out, nil
}

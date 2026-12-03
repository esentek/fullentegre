// ROL:     INBOUND PORT
//          "Tek bağlantıyı getir" sorgusu ve handler'ı. Kimlik bilgilerini
//          çözer ama maskeleyerek döner; düz metin hiçbir zaman dışarı
//          çıkmaz (ADR-0022, ADR-0036).
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"
	"encoding/json"

	"fullentegre/modules/account/internal/application"
	"fullentegre/modules/account/internal/domain"
)

// GetConnectionRequest, ID yol parametresinden gelir.
type GetConnectionRequest struct {
	ID string `params:"id"`
}

type GetConnectionHandler struct {
	repo application.ConnectionRepository
	enc  application.Encryptor
}

func NewGetConnectionHandler(repo application.ConnectionRepository, enc application.Encryptor) *GetConnectionHandler {
	return &GetConnectionHandler{repo: repo, enc: enc}
}

func (h *GetConnectionHandler) Handle(ctx context.Context, req *GetConnectionRequest) (*application.ConnectionDetailResponse, error) {
	conn, err := h.repo.FindByID(ctx, domain.ConnectionID(req.ID))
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
	plain, err := h.enc.Decrypt(conn.Credentials())
	if err != nil {
		return out, nil
	}

	var creds map[string]string
	if err := json.Unmarshal(plain, &creds); err != nil {
		return out, nil
	}
	out.Credentials = maskCredentials(creds)
	return out, nil
}

// maskCredentials, her değerin yalnız son dört karakterini bırakır.
func maskCredentials(creds map[string]string) map[string]string {
	masked := make(map[string]string, len(creds))
	for k, v := range creds {
		if len(v) <= 4 {
			masked[k] = "****"
			continue
		}
		masked[k] = "****" + v[len(v)-4:]
	}
	return masked
}

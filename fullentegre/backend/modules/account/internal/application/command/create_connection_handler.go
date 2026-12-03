// ROL:     INBOUND PORT
//          "Platform bağlantısı oluştur" komutu ve handler'ı. Durum değiştiren
//          işlem. Kimlik bilgilerini şifreleyip saklar (ADR-0022).
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"fullentegre/modules/account/internal/application"
	"fullentegre/modules/account/internal/domain"
	"fullentegre/pkg/apperr"
)

// CreateConnectionRequest, bağlantı oluşturma komutu.
type CreateConnectionRequest struct {
	BusinessPartnerID string            `json:"business_partner_id"`
	Platform          string            `json:"platform"`
	Credentials       map[string]string `json:"credentials"`
}

// CreateConnectionHandler, depo ve şifreleyici port'larına bağımlı; somut
// PostgreSQL ve AES kodunu bilmez.
type CreateConnectionHandler struct {
	repo application.ConnectionRepository
	enc  application.Encryptor
}

func NewCreateConnectionHandler(repo application.ConnectionRepository, enc application.Encryptor) *CreateConnectionHandler {
	return &CreateConnectionHandler{repo: repo, enc: enc}
}

func (h *CreateConnectionHandler) Handle(ctx context.Context, req *CreateConnectionRequest) (*application.ConnectionResponse, error) {
	if req.BusinessPartnerID == "" {
		return nil, apperr.Invalid("connection.business_partner_required", "iş ortağı kimliği boş olamaz")
	}
	if req.Platform == "" {
		return nil, apperr.Invalid("connection.platform_required", "platform boş olamaz")
	}

	platform := domain.Platform(req.Platform)
	if !platform.Valid() {
		return nil, apperr.Invalid("connection.invalid_platform", "tanımsız platform")
	}

	// Bağlantı kurulamayan platformu şifreleme ve kimlik üretme adımlarına
	// hiç sokmuyoruz; cevabı baştan belli. Sebebi de ayrı ayrı söyleniyor.
	switch platform.Availability() {
	case domain.AvailabilityComingSoon:
		return nil, apperr.Invalid("connection.coming_soon",
			"bu platform henüz desteklenmiyor")
	case domain.AvailabilityDeferred:
		return nil, apperr.Invalid("connection.not_supported_yet",
			"bu platform tarayıcı üzerinden yetki verme gerektiriyor ve henüz desteklenmiyor")
	}

	// Zorunlu alanlar dolu olmalı; eksik alanla kayıt açmanın anlamı yok.
	if err := requireFields(platform, req.Credentials); err != nil {
		return nil, err
	}
	// Biçim kuralları (ör. Trendyol entegratör adı alfanumerik olmalı).
	// Burada yakalanmazsa pazaryeri isteği reddeder ve kullanıcı sebebini
	// anlamaz.
	if err := platform.ValidateCredentials(req.Credentials); err != nil {
		return nil, err
	}

	credsJSON, err := json.Marshal(req.Credentials)
	if err != nil {
		return nil, fmt.Errorf("kimlik bilgisi JSON'a çevrilemedi: %w", err)
	}

	encrypted, err := h.enc.Encrypt(credsJSON)
	if err != nil {
		return nil, fmt.Errorf("kimlik bilgisi şifrelenemedi: %w", err)
	}

	id, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("bağlantı kimliği üretilemedi: %w", err)
	}

	conn, err := domain.NewConnection(domain.ConnectionID(id.String()),
		req.BusinessPartnerID, platform, encrypted)
	if err != nil {
		return nil, err
	}

	if err := h.repo.Create(ctx, conn); err != nil {
		return nil, err
	}
	return application.ToResponse(conn), nil
}

// ROL:     INBOUND PORT
//          "Access jetonunu yenile" komutu ve handler'ı (ADR-0022).
//
//          Veritabanına satır yazmaz, ama yeni bir kimlik bilgisi üretir;
//          ADR-0040'a göre jeton üretmek durum değişikliği sayıldığı için
//          command/ altında.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"
	"fmt"

	"fullentegre/modules/identity/internal/application"
	"fullentegre/modules/identity/internal/domain"
	"fullentegre/pkg/apperr"
	"fullentegre/pkg/token"
)

// RefreshTokenRequest, yenileme komutu.
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type RefreshTokenHandler struct {
	users   application.UserRepository
	revoked application.RevokedTokenStore
	tokens  application.TokenIssuer
}

func NewRefreshTokenHandler(
	users application.UserRepository,
	revoked application.RevokedTokenStore,
	tokens application.TokenIssuer,
) *RefreshTokenHandler {
	return &RefreshTokenHandler{users: users, revoked: revoked, tokens: tokens}
}

// Handle akışı:
//
//  1. Refresh jetonunu doğrula (imza + süre + tür).
//  2. Jeton iptal edilmiş mi.
//  3. Kullanıcı hâlâ var ve aktif mi.
//  4. Yeni access jetonu üret — rol kullanıcının GÜNCEL rolünden okunur, eski
//     jetonun içindekinden değil.
func (h *RefreshTokenHandler) Handle(ctx context.Context, req *RefreshTokenRequest) (*application.RefreshResponse, error) {
	if req.RefreshToken == "" {
		return nil, apperr.Invalid("refresh.token_required", "refresh jetonu boş olamaz")
	}

	claims, err := h.tokens.Verify(req.RefreshToken, token.TypeRefresh)
	if err != nil {
		return nil, err
	}

	isRevoked, err := h.revoked.IsRevoked(ctx, claims.ID)
	if err != nil {
		return nil, fmt.Errorf("iptal kontrolü yapılamadı: %w", err)
	}
	if isRevoked {
		return nil, apperr.Unauthorized("refresh.revoked", "oturum sonlandırılmış")
	}

	row, err := h.users.FindByID(ctx, domain.UserID(claims.Subject))
	if err != nil {
		return nil, apperr.Unauthorized("refresh.user_gone", "kullanıcı bulunamadı")
	}
	if !row.User.IsActive() {
		return nil, apperr.Unauthorized("refresh.inactive", "hesap pasif")
	}

	access, err := h.tokens.IssueAccess(string(row.User.ID()), string(row.User.Role()))
	if err != nil {
		return nil, fmt.Errorf("access jeton üretilemedi: %w", err)
	}
	return &application.RefreshResponse{AccessToken: access.Token}, nil
}

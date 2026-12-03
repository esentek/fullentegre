// ROL:     INBOUND PORT
//          "Çıkış yap" komutu ve handler'ı. Jetonun jti'sini iptal listesine
//          yazar; bundan sonra jeton geçerli olsa bile AuthMiddleware reddeder
//          (ADR-0036 kural 3).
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

// LogoutRequest, çıkış komutu. Jeton istek gövdesinden değil Authorization
// başlığından geliyor; onu okuyup buraya koyan taraf api/ katmanı.
type LogoutRequest struct {
	AccessToken string `json:"-"`
}

type LogoutHandler struct {
	revoked  application.RevokedTokenStore
	activity application.ActivityLogger
	tokens   application.TokenIssuer
}

func NewLogoutHandler(
	revoked application.RevokedTokenStore,
	activity application.ActivityLogger,
	tokens application.TokenIssuer,
) *LogoutHandler {
	return &LogoutHandler{revoked: revoked, activity: activity, tokens: tokens}
}

func (h *LogoutHandler) Handle(ctx context.Context, req *LogoutRequest) (*application.Empty, error) {
	if req.AccessToken == "" {
		return nil, apperr.Invalid("logout.token_required", "jeton boş olamaz")
	}

	claims, err := h.tokens.Verify(req.AccessToken, token.TypeAccess)
	if err != nil {
		return nil, err
	}

	// Jetonun kendi son kullanma zamanı iptal kaydına yazılıyor; süresi geçince
	// temizlik işçisi kaydı siliyor (cleanup.go).
	if err := h.revoked.Revoke(ctx, claims.ID, claims.ExpiresAt.Time); err != nil {
		return nil, fmt.Errorf("jeton iptal edilemedi: %w", err)
	}

	uid := domain.UserID(claims.Subject)
	_ = h.activity.Log(ctx, &uid, "logout", "çıkış yaptı")
	return nil, nil
}

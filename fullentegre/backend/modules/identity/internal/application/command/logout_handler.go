// ROL:     INBOUND PORT
//          "Çıkış yap" komutu ve handler'ı. Jetonun jti'sini iptal listesine
//          yazar; bundan sonra jeton geçerli olsa bile AuthMiddleware reddeder
//          (ADR-0036 kural 3).
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"
	"errors"
	"fmt"

	"fullentegre/modules/identity/internal/application"
	"fullentegre/modules/identity/internal/domain"
	"fullentegre/pkg/apperr"
	"fullentegre/pkg/token"
)

// LogoutRequest, çıkış komutu. Access jetonu Authorization başlığından,
// refresh jetonu (isteğe bağlı) istek gövdesinden geliyor; ikisini okuyup
// buraya koyan taraf api/ katmanı.
//
// RefreshToken boşsa yalnız access jetonu iptal edilir (eski istemcilerle
// uyumluluk). Gönderilirse o da iptal edilir; aksi hâlde refresh jetonu 7 gün
// boyunca yeni access jetonu almaya devam edebilirdi.
type LogoutRequest struct {
	AccessToken  string `json:"-"`
	RefreshToken string `json:"refresh_token"`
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

	// Refresh jetonu iptalden ÖNCE doğrulanır: geçersizse hiçbir şey yazılmaz,
	// istemci hatayı görüp tekrar deneyebilir. Süresi dolmuş refresh jetonu
	// zaten işe yaramadığı için iptal gerektirmez, sessizce geçilir.
	var refresh *token.Claims
	if req.RefreshToken != "" {
		rc, err := h.tokens.Verify(req.RefreshToken, token.TypeRefresh)
		switch {
		case err == nil:
			if rc.Subject != claims.Subject {
				return nil, apperr.Forbidden("logout.token_mismatch",
					"refresh jetonu bu oturuma ait değil")
			}
			refresh = rc
		case isExpired(err):
			// iptal gerekmiyor
		default:
			return nil, err
		}
	}

	// Jetonun kendi son kullanma zamanı iptal kaydına yazılıyor; süresi geçince
	// temizlik işçisi kaydı siliyor (cleanup.go).
	if err := h.revoked.Revoke(ctx, claims.ID, claims.ExpiresAt.Time); err != nil {
		return nil, fmt.Errorf("jeton iptal edilemedi: %w", err)
	}
	if refresh != nil {
		if err := h.revoked.Revoke(ctx, refresh.ID, refresh.ExpiresAt.Time); err != nil {
			return nil, fmt.Errorf("refresh jetonu iptal edilemedi: %w", err)
		}
	}

	uid := domain.UserID(claims.Subject)
	_ = h.activity.Log(ctx, &uid, "logout", "çıkış yaptı")
	return nil, nil
}

// isExpired, jeton doğrulama hatasının "süresi dolmuş" olup olmadığını söyler
// (pkg/token bu durumda token.expired kodunu döner).
func isExpired(err error) bool {
	var ae *apperr.Error
	return errors.As(err, &ae) && ae.Code == "token.expired"
}

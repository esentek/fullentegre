// ROL:     DRIVING ADAPTER
//          authMiddleware: Bearer başlığından jetonu al, doğrula, iptal kontrolü
//          yap, kullanıcı/rolü context'e koy. requirePerm: panel izni kontrol et.
//          (ADR-0022, ADR-0036, ADR-0038).
// KALIP:   Chain of Responsibility (GoF, davranışsal) — Fiber middleware zinciri.

package api

import (
	"context"

	"github.com/gofiber/fiber/v2"

	"fullentegre/modules/identity/internal/application"
	"fullentegre/modules/identity/internal/domain"
	"fullentegre/pkg/apperr"
	"fullentegre/pkg/httpserver"
	"fullentegre/pkg/token"
)

// extractBearer, "Authorization: Bearer <jeton>" başlığından jetonu ayırır.
// Başlık yoksa ya da biçim tutmuyorsa boş dize döner.
func extractBearer(c *fiber.Ctx) string {
	h := c.Get("Authorization")
	if len(h) > 7 && h[:7] == "Bearer " {
		return h[7:]
	}
	return ""
}

type contextKey string

const (
	ctxUserID contextKey = "user_id"
	ctxRole   contextKey = "user_role"
)

// TokenVerifier, middleware'in jeton doğrulamak için kullandığı arayüz.
type TokenVerifier interface {
	Verify(tokenStr string, want token.Type) (*token.Claims, error)
}

// RevokeChecker, middleware'in iptal kontrolü için kullandığı arayüz.
type RevokeChecker interface {
	IsRevoked(ctx context.Context, jti string) (bool, error)
}

// PermChecker, requirePerm middleware'inin izin kontrolü için kullandığı arayüz.
type PermChecker interface {
	CheckPermission(ctx context.Context, userID domain.UserID, role domain.Role, want domain.Permission) error
}

// AuthMiddleware, Bearer başlığından jetonu alıp doğrulayan middleware.
// Doğrulama başarılıysa kullanıcı ID ve rolü Fiber locals'a koyar.
func AuthMiddleware(verifier TokenVerifier, revoked RevokeChecker) fiber.Handler {
	return func(c *fiber.Ctx) error {
		tok := extractBearer(c)
		if tok == "" {
			return httpserver.WriteError(c, apperr.Unauthorized("auth.no_token", "oturum jetonu bulunamadı"))
		}

		claims, err := verifier.Verify(tok, token.TypeAccess)
		if err != nil {
			return httpserver.WriteError(c, err)
		}

		isRevoked, err := revoked.IsRevoked(c.Context(), claims.ID)
		if err != nil {
			return httpserver.WriteError(c, apperr.Unauthorized("auth.revoke_check_failed", "iptal kontrolü yapılamadı"))
		}
		if isRevoked {
			return httpserver.WriteError(c, apperr.Unauthorized("auth.token_revoked", "oturum sonlandırılmış"))
		}

		c.Locals(string(ctxUserID), claims.Subject)
		c.Locals(string(ctxRole), claims.Role)
		// Handler'lar isteği yapanı context'ten okur (application.ActorFrom).
		// Fiber'da c.Locals ile konan değer handler'a giden c.Context()'in
		// Value() çağrısından okunur.
		c.Locals(application.ActorKey{}, application.Actor{ID: domain.UserID(claims.Subject)})

		return c.Next()
	}
}

// RequirePerm, verilen panel iznini kontrol eden middleware üreteci.
// Admin muafiyeti (ADR-0038) PermChecker'da, veritabanındaki güncel role göre
// uygulanır; jetondaki role güvenilmez.
func RequirePerm(checker PermChecker, perm domain.Permission) fiber.Handler {
	return RequireAnyPerm(checker, perm)
}

// RequireAnyPerm, verilen panel izinlerinden EN AZ BİRİNE sahip olmayı şart
// koşar. Tek izinli hâli RequirePerm'dir.
//
// Niçin gerekiyor: bazı uçlara birden fazla panelden ulaşılıyor. API bağlantısı
// hem "Firma Bilgileri" (panel.ayarlar) hem "Müşteri Ekle" (panel.musteri)
// ekranından yönetiliyor. Tek izne bağlanırsa iki ekrandan biri çalışmaz.
// Yetki yine panel seviyesinde kalıyor (ADR-0038); değişen tek şey, bir ucun
// birden çok panele ait olabildiğinin kabul edilmesi.
//
// Bir izin yeterli olduğu anda kalanlara bakılmaz; böylece izni olan kullanıcı
// için gereksiz veritabanı sorgusu yapılmaz.
func RequireAnyPerm(checker PermChecker, perms ...domain.Permission) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID, role := UserFromLocals(c)
		if userID == "" {
			return httpserver.WriteError(c, apperr.Unauthorized("perm.no_user", "kullanıcı kimliği bulunamadı"))
		}

		// İzin listesi boşsa uç korumasız kalırdı; bu bir yapılandırma hatası
		// olur ve sessizce geçirmek yanlış olur.
		if len(perms) == 0 {
			return httpserver.WriteError(c, apperr.Forbidden(
				"perm.not_configured", "bu uç için izin tanımlanmamış"))
		}

		var lastErr error
		for _, perm := range perms {
			lastErr = checker.CheckPermission(c.Context(),
				domain.UserID(userID), domain.Role(role), perm)
			if lastErr == nil {
				return c.Next()
			}
		}
		return httpserver.WriteError(c, lastErr)
	}
}

// UserFromLocals, middleware'in context'e koyduğu kullanıcı bilgilerini okur.
func UserFromLocals(c *fiber.Ctx) (userID string, role string) {
	if v, ok := c.Locals(string(ctxUserID)).(string); ok {
		userID = v
	}
	if v, ok := c.Locals(string(ctxRole)).(string); ok {
		role = v
	}
	return
}

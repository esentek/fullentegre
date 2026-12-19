// ROL:     DRIVING ADAPTER
//          Identity modülünün HTTP rota tablosu. Her use case'i (command/query
//          handler'ını) pkg/httpserver.Serve ile bir uca bağlar. Tekrar eden
//          controller kodu Serve'dedir; burada yalnız "hangi path -> hangi
//          handler" eşlemesi ve giriş ucunun hız sınırı yaşar
//          (ADR-0025, ADR-0035, ADR-0040).
// KALIP:   Adapter (GoF, yapısal)

package api

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"

	"fullentegre/modules/identity/internal/application"
	"fullentegre/modules/identity/internal/application/command"
	"fullentegre/modules/identity/internal/application/query"
	"fullentegre/pkg/apperr"
	"fullentegre/pkg/httpserver"
)

// Handlers, bu modülün HTTP'ye bağlanacak use case'leri. Durum değiştirenler
// Commands, yalnız okuyanlar Queries altında (ADR-0040). module.go kurup verir.
//
// CheckPermission burada yok: onun HTTP ucu yok, RequirePerm middleware'i
// modülün gateway metodu üzerinden çağırıyor.
type Handlers struct {
	Commands Commands
	Queries  Queries
}

type Commands struct {
	Login        *command.LoginHandler
	RefreshToken *command.RefreshTokenHandler
	Logout       *command.LogoutHandler
	CreateUser   *command.CreateUserHandler
	UpdateUser   *command.UpdateUserHandler
}

type Queries struct {
	ListUsers    *query.ListUsersHandler
	ListActivity *query.ListActivityHandler
}

// Register, identity uçlarını /api/v1 grubuna kaydeder.
//
// /auth/* uçları jeton istemez — jeton bu uçlardan alınır. Korumayı main.go
// /users ve /activity öneklerine uyguluyor.
func Register(router fiber.Router, h Handlers) {
	auth := router.Group("/auth")

	auth.Post("/login", loginRateLimiter(), withClientIP, httpserver.Serve[command.LoginRequest,
		application.LoginResponse](h.Commands.Login, fiber.StatusOK))

	auth.Post("/refresh", httpserver.Serve[command.RefreshTokenRequest,
		application.RefreshResponse](h.Commands.RefreshToken, fiber.StatusOK))

	auth.Post("/logout", logoutRoute(h.Commands.Logout))

	users := router.Group("/users")

	users.Post("/", httpserver.Serve[command.CreateUserRequest,
		application.UserResponse](h.Commands.CreateUser, fiber.StatusCreated))

	users.Put("/:id", httpserver.Serve[command.UpdateUserRequest,
		application.Empty](h.Commands.UpdateUser, fiber.StatusNoContent))

	users.Get("/", httpserver.Serve[query.ListUsersRequest,
		application.UserList](h.Queries.ListUsers, fiber.StatusOK))

	router.Get("/activity", httpserver.Serve[query.ListActivityRequest,
		application.ActivityList](h.Queries.ListActivity, fiber.StatusOK))
}

// withClientIP, istemci IP'sini handler'ın okuyacağı context anahtarına koyar.
// Giriş handler'ı hesap kilidini (ad-soyad, IP) çifti başına tutuyor.
func withClientIP(c *fiber.Ctx) error {
	c.Locals(application.ClientIPKey{}, c.IP())
	return c.Next()
}

// logoutRoute, Serve kalıbına girmeyen tek uç. Access jetonu istek gövdesinde
// değil Authorization başlığında; Serve gövde, sorgu ve yol parametrelerini
// bağlıyor, başlığı bağlamıyor. ADR-0006 bu durumu öngörmüştü: jenerik
// Handler[I,O] yalnız istek/yanıt biçimindeki uçlara uyuyor, kalanı elle
// yazılıyor.
//
// Gövde isteğe bağlı: {"refresh_token": "..."} gönderilirse refresh jetonu da
// iptal edilir. Gövdesiz çağrı eskisi gibi çalışır.
func logoutRoute(h *command.LogoutHandler) fiber.Handler {
	return func(c *fiber.Ctx) error {
		tok := extractBearer(c)
		if tok == "" {
			return httpserver.WriteError(c,
				apperr.Unauthorized("logout.no_token", "jeton bulunamadı"))
		}

		req := command.LogoutRequest{}
		if len(c.Body()) > 0 {
			if err := c.BodyParser(&req); err != nil {
				return httpserver.WriteError(c, apperr.Invalid(
					"request.invalid_body", "istek gövdesi okunamadı"))
			}
		}
		req.AccessToken = tok

		if _, err := h.Handle(c.Context(), &req); err != nil {
			return httpserver.WriteError(c, err)
		}
		return c.SendStatus(fiber.StatusNoContent)
	}
}

// loginRateLimiter, giriş ucuna IP başına hız sınırı uygular (ADR-0036 kural 4).
// 15 dakikada en fazla 10 deneme; aşılınca 429 Too Many Requests.
//
// Hesap kilidi bundan ayrı bir savunma: bu sınır IP başına, kilit ise
// (ad-soyad, IP) çifti başına çalışıyor (command/login_handler.go).
func loginRateLimiter() fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        10,
		Expiration: 15 * time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			return httpserver.WriteError(c, apperr.TooManyRequests(
				"login.rate_limited", "çok fazla giriş denemesi; lütfen bekleyin"))
		},
	})
}

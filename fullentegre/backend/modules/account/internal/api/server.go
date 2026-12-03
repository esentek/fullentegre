// ROL:     DRIVING ADAPTER
//          Account modülünün HTTP rota tablosu. Her use case'i (command/query
//          handler'ını) pkg/httpserver.Serve ile bir uca bağlar. Tekrar eden
//          controller kodu Serve'dedir; burada yalnız "hangi path -> hangi
//          handler" eşlemesi yaşar (ADR-0025, ADR-0035, ADR-0040).
// KALIP:   Adapter (GoF, yapısal)

package api

import (
	"github.com/gofiber/fiber/v2"

	"fullentegre/modules/account/internal/application"
	"fullentegre/modules/account/internal/application/command"
	"fullentegre/modules/account/internal/application/query"
	"fullentegre/pkg/httpserver"
)

// Handlers, bu modülün HTTP'ye bağlanacak use case'leri. Durum değiştirenler
// Commands, yalnız okuyanlar Queries altında (ADR-0040). module.go kurup verir.
type Handlers struct {
	Commands Commands
	Queries  Queries
}

type Commands struct {
	CreateConnection     *command.CreateConnectionHandler
	UpdateConnection     *command.UpdateConnectionHandler
	DeleteConnection     *command.DeleteConnectionHandler
	TestConnection       *command.TestConnectionHandler
	DisconnectConnection *command.DisconnectConnectionHandler
}

type Queries struct {
	GetConnection   *query.GetConnectionHandler
	ListConnections *query.ListConnectionsHandler
	ListPlatforms   *query.ListPlatformsHandler
}

// Register, bağlantı uçlarını /api/v1 grubuna kaydeder.
func Register(router fiber.Router, h Handlers) {
	g := router.Group("/connections")

	// --- Commands (durum değiştirir) ---
	g.Post("/", httpserver.Serve[command.CreateConnectionRequest,
		application.ConnectionResponse](h.Commands.CreateConnection, fiber.StatusCreated))

	g.Put("/:id", httpserver.Serve[command.UpdateConnectionRequest,
		application.ConnectionResponse](h.Commands.UpdateConnection, fiber.StatusOK))

	g.Delete("/:id", httpserver.Serve[command.DeleteConnectionRequest,
		application.Empty](h.Commands.DeleteConnection, fiber.StatusNoContent))

	// Doğrulama dört sonuçtan birini 200 ile döner (ok, bad_credentials,
	// unreachable, pending_authorization). Başarısızlık istemcinin hatası
	// değil, doğrulamanın sonucu; o yüzden 4xx değil 200.
	g.Post("/:id/test", httpserver.Serve[command.TestConnectionRequest,
		application.TestResult](h.Commands.TestConnection, fiber.StatusOK))

	// Bağlantıyı kes: kimlik bilgisi silinmez, durum "bağlı değil" olur.
	// Kaydı tamamen kaldırmak için DELETE var.
	g.Post("/:id/disconnect", httpserver.Serve[command.DisconnectConnectionRequest,
		application.ConnectionResponse](h.Commands.DisconnectConnection, fiber.StatusOK))

	// --- Queries (yalnız okur) ---
	//
	// /platforms kaydı /:id'den ÖNCE gelmek zorunda: Fiber rotaları kayıt
	// sırasına göre deniyor, ters sırada "platforms" bir kimlik sanılır.
	g.Get("/platforms", httpserver.Serve[query.ListPlatformsRequest,
		application.PlatformList](h.Queries.ListPlatforms, fiber.StatusOK))

	g.Get("/", httpserver.Serve[query.ListConnectionsRequest,
		application.ConnectionList](h.Queries.ListConnections, fiber.StatusOK))

	g.Get("/:id", httpserver.Serve[query.GetConnectionRequest,
		application.ConnectionDetailResponse](h.Queries.GetConnection, fiber.StatusOK))
}

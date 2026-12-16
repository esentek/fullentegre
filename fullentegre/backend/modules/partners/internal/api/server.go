// ROL:     DRIVING ADAPTER
//          BusinessPartner modülünün HTTP rota tablosu. Her use case'i (command/query
//          handler'ını) pkg/httpserver.Serve ile bir uca bağlar. Tekrar eden
//          controller kodu Serve'dedir; burada yalnız "hangi path -> hangi
//          handler" eşlemesi yaşar (ADR-0025, ADR-0035).
// KALIP:   Adapter (GoF, yapısal)

package api

import (
	"github.com/gofiber/fiber/v2"

	"fullentegre/modules/partners/internal/application"
	"fullentegre/modules/partners/internal/application/command"
	"fullentegre/modules/partners/internal/application/query"
	"fullentegre/pkg/httpserver"
)

// Handlers, bu modülün HTTP'ye bağlanacak use case'leri. Durum değiştirenler
// Commands, yalnız okuyanlar Queries altında (CQRS). module.go kurup verir.
type Handlers struct {
	Commands Commands
	Queries  Queries
}

type Commands struct {
	CreateBusinessPartner     *command.CreateBusinessPartnerHandler
	UpdateBusinessPartner     *command.UpdateBusinessPartnerHandler
	DeactivateBusinessPartner *command.DeactivateBusinessPartnerHandler
	DeleteBusinessPartner     *command.DeleteBusinessPartnerHandler
}

type Queries struct {
	GetOwner           *query.GetOwnerHandler
	GetBusinessPartner *query.GetBusinessPartnerHandler
	ListCustomers      *query.ListCustomersHandler
	ListSuppliers      *query.ListSuppliersHandler
}

// Register, iş ortağı uçlarını /api/v1 grubuna kaydeder.
func Register(router fiber.Router, h Handlers) {
	g := router.Group("/business-partners")

	// --- Commands (durum değiştirir) ---
	g.Post("/", httpserver.Serve[command.CreateBusinessPartnerRequest,
		application.BusinessPartnerResponse](h.Commands.CreateBusinessPartner, fiber.StatusCreated))

	g.Put("/:id", httpserver.Serve[command.UpdateBusinessPartnerRequest,
		application.BusinessPartnerResponse](h.Commands.UpdateBusinessPartner, fiber.StatusOK))

	g.Put("/:id/deactivate", httpserver.Serve[command.DeactivateBusinessPartnerRequest,
		application.Empty](h.Commands.DeactivateBusinessPartner, fiber.StatusNoContent))

	g.Delete("/:id", httpserver.Serve[command.DeleteBusinessPartnerRequest,
		application.Empty](h.Commands.DeleteBusinessPartner, fiber.StatusNoContent))

	// --- Queries (yalnız okur) ---
	g.Get("/", httpserver.Serve[query.ListCustomersRequest,
		application.CustomerList](h.Queries.ListCustomers, fiber.StatusOK))

	g.Get("/owner", httpserver.Serve[query.GetOwnerRequest,
		application.BusinessPartnerResponse](h.Queries.GetOwner, fiber.StatusOK))

	g.Get("/:id", httpserver.Serve[query.GetBusinessPartnerRequest,
		application.BusinessPartnerResponse](h.Queries.GetBusinessPartner, fiber.StatusOK))
}

// ROL:     DRIVING ADAPTER
//          Sipariş modülünün HTTP rota tablosu. Her use case'i
//          pkg/httpserver.Serve ile bir uca bağlar; tekrar eden controller
//          kodu Serve'dedir (ADR-0025, ADR-0035, ADR-0040).
// KALIP:   Adapter (GoF, yapısal)

package api

import (
	"github.com/gofiber/fiber/v2"

	"fullentegre/modules/order/internal/application"
	"fullentegre/modules/order/internal/application/command"
	"fullentegre/modules/order/internal/application/query"
	"fullentegre/pkg/httpserver"
)

// Handlers, bu modülün HTTP'ye bağlanacak use case'leri. Durum değiştirenler
// Commands, yalnız okuyanlar Queries altında (ADR-0040).
type Handlers struct {
	Commands Commands
	Queries  Queries
}

type Commands struct {
	PreparePackage  *command.PreparePackageHandler
	UnpackPackage   *command.UnpackPackageHandler
	PreparePackages *command.PreparePackagesHandler
	UnpackPackages  *command.UnpackPackagesHandler
	ChangeCarrier   *command.ChangeCarrierHandler
	ChangeCarriers  *command.ChangeCarriersHandler
}

type Queries struct {
	ListPackages     *query.ListPackagesHandler
	GetPackage       *query.GetPackageHandler
	ListSellers      *query.ListSellersHandler
	PendingShipments *query.PendingShipmentCountHandler
	ListCapabilities *query.ListCapabilitiesHandler
	ListCarriers     *query.ListCarriersHandler
}

// Register, sipariş uçlarını /api/v1 grubuna kaydeder.
//
// SIRA ÖNEMLİ: sabit yollar (/sellers, /capabilities, /pending) parametreli
// yoldan (/:id) ÖNCE kaydediliyor; yoksa Fiber "sellers" kelimesini paket
// kimliği sanar.
func Register(router fiber.Router, h Handlers) {
	g := router.Group("/orders")

	// --- Queries (yalnız okur) ---

	// Panelin satıcı sekmeleri.
	g.Get("/sellers", httpserver.Serve[query.ListSellersRequest,
		application.SellerListResponse](h.Queries.ListSellers, fiber.StatusOK))

	// Panel Bilgi Tablosu: pazaryerlerinin davranış farkları.
	g.Get("/capabilities", httpserver.Serve[query.ListCapabilitiesRequest,
		application.CapabilityListResponse](h.Queries.ListCapabilities, fiber.StatusOK))

	// Sağ üstteki sayaç: bütün satıcıların gönderilmeyi bekleyen paketleri.
	g.Get("/pending-shipments", httpserver.Serve[query.PendingShipmentCountRequest,
		application.PendingShipmentResponse](h.Queries.PendingShipments, fiber.StatusOK))

	// Liste: satırlar ve sekme/kenar çubuğu sayaçları tek yanıtta.
	g.Get("/packages", httpserver.Serve[query.ListPackagesRequest,
		application.PackageListResponse](h.Queries.ListPackages, fiber.StatusOK))

	// Sipariş ayrıntısı.
	g.Get("/packages/:id", httpserver.Serve[query.GetPackageRequest,
		application.PackageResponse](h.Queries.GetPackage, fiber.StatusOK))

	// --- Commands (durum değiştirir) ---

	// Toplu hazırlama ve toplu bozma; sabit yol oldukları için /:id'den önce.
	g.Post("/packages/prepare", httpserver.Serve[command.PreparePackagesRequest,
		application.PrepareBatchResponse](h.Commands.PreparePackages, fiber.StatusOK))

	g.Post("/packages/unpack", httpserver.Serve[command.UnpackPackagesRequest,
		application.PrepareBatchResponse](h.Commands.UnpackPackages, fiber.StatusOK))

	g.Post("/packages/carrier", httpserver.Serve[command.ChangeCarriersRequest,
		application.CarrierChangeBatchResponse](h.Commands.ChangeCarriers, fiber.StatusOK))
	g.Post("/packages/:id/prepare", httpserver.Serve[command.PreparePackageRequest,
		application.PackageResponse](h.Commands.PreparePackage, fiber.StatusOK))

	g.Post("/packages/:id/unpack", httpserver.Serve[command.UnpackPackageRequest,
		application.PackageResponse](h.Commands.UnpackPackage, fiber.StatusOK))

	// --- Kargo firmasi degistirme ---
	//
	// Listeleme QUERY: pazaryerine istek atiyor ama durum
	// degistirmiyor (ADR-0040).
	g.Get("/packages/:id/carriers", httpserver.Serve[query.ListCarriersRequest,
		application.CarrierListResponse](h.Queries.ListCarriers, fiber.StatusOK))

	g.Post("/packages/:id/carrier", httpserver.Serve[command.ChangeCarrierRequest,
		application.PackageResponse](h.Commands.ChangeCarrier, fiber.StatusOK))
}

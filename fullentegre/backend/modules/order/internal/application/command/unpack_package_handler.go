// ROL:     INBOUND PORT
//          "Paketi boz" komutu ve handler'ı. Desteklenmeyen pazaryerinde
//          reddediyor: arayüz düğmeyi zaten göstermiyor, bu API'ye doğrudan
//          gelen isteğe karşı ikinci savunma hattı.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"
	"time"

	"fullentegre/modules/order/internal/application"
	"fullentegre/modules/order/internal/domain"
	"fullentegre/pkg/apperr"
)

type UnpackPackageRequest struct {
	PackageID string `params:"id"`
	SellerID  string `json:"seller_id"`
}

type UnpackPackageHandler struct {
	repo      application.OrderRepository
	fetchers  map[domain.Marketplace]application.CapabilityRegistry
	preparers map[domain.Marketplace]application.PackagePreparer
	sellers   application.SellerDirectory
}

func NewUnpackPackageHandler(
	repo application.OrderRepository,
	fetchers map[domain.Marketplace]application.CapabilityRegistry,
	preparers map[domain.Marketplace]application.PackagePreparer,
	sellers application.SellerDirectory,
) *UnpackPackageHandler {
	return &UnpackPackageHandler{
		repo: repo, fetchers: fetchers, preparers: preparers, sellers: sellers,
	}
}

func (h *UnpackPackageHandler) Handle(ctx context.Context, req *UnpackPackageRequest) (*application.PackageResponse, error) {
	if req.SellerID == "" {
		return nil, apperr.Invalid("package.seller_required", "satıcı kimliği boş olamaz")
	}

	o, err := h.repo.FindOrderByPackage(ctx, req.SellerID, domain.PackageID(req.PackageID))
	if err != nil {
		return nil, err
	}
	p, err := o.FindPackage(domain.PackageID(req.PackageID))
	if err != nil {
		return nil, err
	}

	fetcher, ok := h.fetchers[o.Marketplace()]
	if !ok {
		return nil, apperr.Invalid("package.unsupported_marketplace",
			"bu pazaryeri için işlem tanımlı değil")
	}
	caps := fetcher.Capabilities()

	if !caps.UnpackSupported {
		return nil, domain.ErrUnsupportedOperation("paket bozma")
	}

	if err := p.Unpack(); err != nil {
		return nil, err
	}

	if caps.UnpackPushes {
		preparer, ok := h.preparers[o.Marketplace()]
		if !ok {
			return nil, apperr.Invalid("package.preparer_missing",
				"bu pazaryeri için bozma bildirimi tanımlı değil")
		}
		creds, err := h.sellers.Credentials(ctx, req.SellerID, o.Marketplace())
		if err != nil {
			return nil, err
		}
		if err := preparer.Unpack(ctx, creds, o, p); err != nil {
			return nil, err // durum yazılmadı
		}

		// Pazaryerinin durumu hemen yazılıyor; hazırlıktaki gerekçenin
		// aynısı (prepare_package_handler.go). Pazaryerindeki paket yok
		// olduğu için numarası da siliniyor.
		p.SetChannelStatus(caps.UnpackedChannelStatus)
		p.ClearMarketplacePackage()
	}

	// Kargo kodu geçersizleşiyorsa siliniyor; kullanıcı onay kutusunda
	// uyarılmıştı.
	if caps.UnpackLosesCargoCode {
		p.ClearCargo()
	}

	if err := h.repo.Upsert(ctx, o); err != nil {
		return nil, err
	}

	resp := application.ToPackageResponse(o, p, caps, time.Now().UTC())
	return &resp, nil
}

// ROL:     INBOUND PORT
//          "Paketi boz" komutu ve handler'ı. Desteklenmeyen pazaryerinde
//          reddediyor: arayüz düğmeyi zaten göstermiyor, bu API'ye doğrudan
//          gelen isteğe karşı ikinci savunma hattı.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"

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

	from, channelBefore := p.LocalStatus(), p.ChannelStatus()
	if err := p.Unpack(); err != nil {
		return nil, err
	}
	to := p.LocalStatus()

	// Bildirimin ön koşulları sahiplenmeden önce sınanıyor; hazırlıktaki
	// gerekçenin aynısı (prepare_package_handler.go).
	var preparer application.PackagePreparer
	var creds map[string]string
	if caps.UnpackPushes {
		var ok bool
		preparer, ok = h.preparers[o.Marketplace()]
		if !ok {
			return nil, apperr.Invalid("package.preparer_missing",
				"bu pazaryeri için bozma bildirimi tanımlı değil")
		}
		creds, err = h.sellers.Credentials(ctx, req.SellerID, o.Marketplace())
		if err != nil {
			return nil, err
		}
	}

	// Durum pazaryerine gitmeden önce sahipleniliyor: aynı anda gelen
	// ikinci bozma isteği Conflict alıyor ve pazaryerine gitmiyor.
	if err := h.repo.ClaimStatus(ctx, req.SellerID, p.ID(), from, to); err != nil {
		return nil, err
	}

	if caps.UnpackPushes {
		if err := preparer.Unpack(ctx, creds, o, p); err != nil {
			// Bildirim gitmedi: sahiplenme geri alınıyor.
			return nil, releaseClaim(ctx, h.repo, req.SellerID, p.ID(), to, from, err)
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

	return saveCommandResult(ctx, h.repo, req.SellerID, o, p, caps,
		application.PackageGuard{LocalStatus: to, ChannelStatus: channelBefore})
}

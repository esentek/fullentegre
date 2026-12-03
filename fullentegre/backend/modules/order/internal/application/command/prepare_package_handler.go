// ROL:     INBOUND PORT
//          "Paketi hazırla" komutu ve handler'ı. Pazaryerine bildirim gerekip
//          gerekmediğine YETENEK BEYANI karar veriyor; burada pazaryeri adı
//          geçen bir koşul yok.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"
	"time"

	"fullentegre/modules/order/internal/application"
	"fullentegre/modules/order/internal/domain"
	"fullentegre/pkg/apperr"
)

// PreparePackageRequest, tek paketi gönderime hazır hâle getirir.
type PreparePackageRequest struct {
	PackageID string `params:"id"`
	// SellerID jetondan değil, istemciden geliyor: panel hangi satıcının
	// sekmesinde olduğunu biliyor. Kayıt sahipliği depo katmanında zorlanıyor.
	SellerID string `json:"seller_id"`
}

// PreparePackageHandler, hazırlığı yürütür.
type PreparePackageHandler struct {
	repo      application.OrderRepository
	fetchers  map[domain.Marketplace]application.CapabilityRegistry
	preparers map[domain.Marketplace]application.PackagePreparer
	sellers   application.SellerDirectory
}

func NewPreparePackageHandler(
	repo application.OrderRepository,
	fetchers map[domain.Marketplace]application.CapabilityRegistry,
	preparers map[domain.Marketplace]application.PackagePreparer,
	sellers application.SellerDirectory,
) *PreparePackageHandler {
	return &PreparePackageHandler{
		repo: repo, fetchers: fetchers, preparers: preparers, sellers: sellers,
	}
}

func (h *PreparePackageHandler) Handle(ctx context.Context, req *PreparePackageRequest) (*application.PackageResponse, error) {
	o, p, caps, err := h.load(ctx, req.SellerID, req.PackageID)
	if err != nil {
		return nil, err
	}

	// Önce domain kuralı: yalnız yeni durumdaki paket hazırlanabilir.
	if err := p.MarkReadyToShip(); err != nil {
		return nil, err
	}

	// Pazaryerine bildirim GEREKİYORSA atılıyor. Bildirim başarısız olursa
	// DURUM DEĞİŞMİYOR: kullanıcıya yalan söylemiyoruz.
	//
	// Pazaryeri paketi ZATEN hazırlamışsa istek atılmıyor: orada değişecek
	// bir şey yok. Masaüstü de aynı kurala bakarak onay kutusunu çıkarmıyor
	// (PackageResponse.PrepareNotifies); ikisi ayrışırsa kullanıcı onay
	// verdiği işlemden başkasını almış olur.
	if caps.PreparePushes && !application.ChannelAlreadyPrepared(caps, p.ChannelStatus()) {
		preparer, ok := h.preparers[o.Marketplace()]
		if !ok {
			return nil, apperr.Invalid("package.preparer_missing",
				"bu pazaryeri için hazırlık bildirimi tanımlı değil")
		}
		creds, err := h.sellers.Credentials(ctx, req.SellerID, o.Marketplace())
		if err != nil {
			return nil, err
		}
		prepared, err := preparer.Prepare(ctx, creds, o, p)
		if err != nil {
			return nil, err // durum yazılmadı; paket Yeni kalıyor
		}
		p.AssignCargo(prepared.MarketplacePackageID, prepared.CargoCode,
			prepared.Carrier, prepared.TrackingNo)

		// Pazaryerinin durumu bir sonraki senkron turu beklenmeden
		// yazılıyor: yoksa panelde "bizde gönderime hazır, pazaryerinde
		// paketlenecek" gibi imkânsız bir çift kalıyor.
		p.SetChannelStatus(caps.PreparedChannelStatus)
	}
	if err := h.repo.Upsert(ctx, o); err != nil {
		return nil, err
	}

	resp := application.ToPackageResponse(o, p, caps, time.Now().UTC())
	return &resp, nil
}

// load, paketi siparişiyle ve pazaryerinin yetenek beyanıyla birlikte getirir.
func (h *PreparePackageHandler) load(ctx context.Context, sellerID, packageID string) (
	*domain.Order, *domain.Package, application.Capabilities, error,
) {
	if sellerID == "" {
		return nil, nil, application.Capabilities{},
			apperr.Invalid("package.seller_required", "satıcı kimliği boş olamaz")
	}

	o, err := h.repo.FindOrderByPackage(ctx, sellerID, domain.PackageID(packageID))
	if err != nil {
		return nil, nil, application.Capabilities{}, err
	}
	p, err := o.FindPackage(domain.PackageID(packageID))
	if err != nil {
		return nil, nil, application.Capabilities{}, err
	}

	fetcher, ok := h.fetchers[o.Marketplace()]
	if !ok {
		return nil, nil, application.Capabilities{},
			apperr.Invalid("package.unsupported_marketplace",
				"bu pazaryeri için işlem tanımlı değil")
	}
	return o, p, fetcher.Capabilities(), nil
}

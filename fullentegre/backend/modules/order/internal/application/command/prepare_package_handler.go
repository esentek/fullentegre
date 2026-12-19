// ROL:     INBOUND PORT
//          "Paketi hazırla" komutu ve handler'ı. Pazaryerine bildirim gerekip
//          gerekmediğine YETENEK BEYANI karar veriyor; burada pazaryeri adı
//          geçen bir koşul yok.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"
	"errors"
	"fmt"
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
	from, channelBefore := p.LocalStatus(), p.ChannelStatus()
	if err := p.MarkReadyToShip(); err != nil {
		return nil, err
	}
	to := p.LocalStatus()

	// Pazaryerine bildirim GEREKİYORSA atılıyor. Bildirim başarısız olursa
	// DURUM DEĞİŞMİYOR: kullanıcıya yalan söylemiyoruz.
	//
	// Pazaryeri paketi ZATEN hazırlamışsa istek atılmıyor: orada değişecek
	// bir şey yok. Masaüstü de aynı kurala bakarak onay kutusunu çıkarmıyor
	// (PackageResponse.PrepareNotifies); ikisi ayrışırsa kullanıcı onay
	// verdiği işlemden başkasını almış olur.
	push := caps.PreparePushes && !application.ChannelAlreadyPrepared(caps, p.ChannelStatus())

	// Bildirimin ön koşulları SAHİPLENMEDEN ÖNCE sınanıyor: burada
	// düşen istek veritabanına hiç dokunmamış olsun.
	var preparer application.PackagePreparer
	var creds map[string]string
	if push {
		var ok bool
		preparer, ok = h.preparers[o.Marketplace()]
		if !ok {
			return nil, apperr.Invalid("package.preparer_missing",
				"bu pazaryeri için hazırlık bildirimi tanımlı değil")
		}
		var err error
		creds, err = h.sellers.Credentials(ctx, req.SellerID, o.Marketplace())
		if err != nil {
			return nil, err
		}
	}

	// DURUM PAZARYERİNE GİTMEDEN ÖNCE SAHİPLENİLİYOR. Aynı pakete aynı
	// anda iki istek gelirse ikisi de "yeni" okuyor; koşullu yazmayı
	// yalnız biri geçiyor, öteki Conflict alıyor ve pazaryerine hiç
	// gitmiyor (port.go'daki ClaimStatus notu).
	if err := h.repo.ClaimStatus(ctx, req.SellerID, p.ID(), from, to); err != nil {
		return nil, err
	}

	if push {
		prepared, err := preparer.Prepare(ctx, creds, o, p)
		if err != nil {
			// Bildirim gitmedi: sahiplenme geri alınıyor, paket Yeni kalıyor.
			return nil, releaseClaim(ctx, h.repo, req.SellerID, p.ID(), to, from, err)
		}
		p.AssignCargo(prepared.MarketplacePackageID, prepared.CargoCode,
			prepared.Carrier, prepared.TrackingNo)

		// Pazaryerinin durumu bir sonraki senkron turu beklenmeden
		// yazılıyor: yoksa panelde "bizde gönderime hazır, pazaryerinde
		// paketlenecek" gibi imkânsız bir çift kalıyor.
		p.SetChannelStatus(caps.PreparedChannelStatus)
	}
	return saveCommandResult(ctx, h.repo, req.SellerID, o, p, caps,
		application.PackageGuard{LocalStatus: to, ChannelStatus: channelBefore})
}

// releaseClaim, pazaryeri işlemi BAŞARISIZ olduğunda ClaimStatus'un
// yazdığı durumu geri alır ve asıl hatayı döndürür.
//
// Geri alma da koşullu: arada senkron turu paketi başka bir duruma
// taşımışsa o durum korunuyor (Conflict yutuluyor). İstemci bağlantıyı
// kopardıysa bile geri alma yapılsın diye iptal edilmeyen bağlam
// kullanılıyor.
func releaseClaim(ctx context.Context, repo application.OrderRepository,
	sellerID string, id domain.PackageID, claimed, original domain.LocalStatus,
	cause error,
) error {
	err := repo.ClaimStatus(context.WithoutCancel(ctx), sellerID, id, claimed, original)
	if err == nil || apperr.IsConflict(err) || apperr.IsNotFound(err) {
		return cause
	}
	return errors.Join(cause, fmt.Errorf("paket durumu geri alınamadı: %w", err))
}

// saveCommandResult, komutun sonucunu koşullu yazar ve yanıtı kurar.
//
// Koşul tutmazsa (arada senkron turu daha yeni bir durum yazdı) eski
// hâliyle ezilmiyor; veritabanındaki güncel hâl okunup döndürülüyor.
// Pazaryeri işlemi zaten kabul edilmişti; hata dönmek kullanıcıya
// "olmadı" demek olurdu.
func saveCommandResult(ctx context.Context, repo application.OrderRepository,
	sellerID string, o *domain.Order, p *domain.Package,
	caps application.Capabilities, expect application.PackageGuard,
) (*application.PackageResponse, error) {
	saved, err := repo.SavePackageIf(ctx, sellerID, p, expect)
	if err != nil {
		return nil, err
	}
	if !saved {
		o, err = repo.FindOrderByPackage(ctx, sellerID, p.ID())
		if err != nil {
			return nil, err
		}
		if p, err = o.FindPackage(p.ID()); err != nil {
			return nil, err
		}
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

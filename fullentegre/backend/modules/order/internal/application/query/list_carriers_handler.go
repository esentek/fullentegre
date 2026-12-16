// ROL:     INBOUND PORT
//          "Bu paket için hangi kargo firmaları seçilebilir" sorgusu.
//          Pazaryerine istek atıyor ama durum DEĞİŞTİRMİYOR; bu yüzden
//          query (ADR-0040).
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"

	"fullentegre/modules/order/internal/application"
	"fullentegre/modules/order/internal/domain"
	"fullentegre/pkg/apperr"
)

// ListCarriersRequest, bir paketin seçilebilir taşıyıcılarını ister.
type ListCarriersRequest struct {
	PackageID string `params:"id"`
	// SellerID kayıt sahipliği için zorunlu (ADR-0036).
	SellerID string `query:"seller_id"`
}

type ListCarriersHandler struct {
	repo     application.OrderRepository
	caps     map[domain.Marketplace]application.CapabilityRegistry
	changers map[domain.Marketplace]application.CargoCarrierChanger
	sellers  application.SellerDirectory
}

func NewListCarriersHandler(
	repo application.OrderRepository,
	caps map[domain.Marketplace]application.CapabilityRegistry,
	changers map[domain.Marketplace]application.CargoCarrierChanger,
	sellers application.SellerDirectory,
) *ListCarriersHandler {
	return &ListCarriersHandler{
		repo: repo, caps: caps, changers: changers, sellers: sellers,
	}
}

func (h *ListCarriersHandler) Handle(ctx context.Context, req *ListCarriersRequest) (*application.CarrierListResponse, error) {
	o, p, caps, err := loadForCarrier(ctx, h.repo, h.caps, req.SellerID, req.PackageID)
	if err != nil {
		return nil, err
	}
	if !application.CarrierChangeAllowed(caps, p.LocalStatus()) {
		return nil, apperr.Invalid("cargo.change_not_allowed",
			"bu paketin kargo firması bu durumda değiştirilemiyor")
	}

	changer, ok := h.changers[o.Marketplace()]
	if !ok {
		return nil, apperr.Invalid("cargo.unsupported_marketplace",
			"bu pazaryerinde kargo firması değiştirme tanımlı değil")
	}
	creds, err := h.sellers.Credentials(ctx, req.SellerID, o.Marketplace())
	if err != nil {
		return nil, err
	}

	carriers, err := changer.AvailableCarriers(ctx, creds, o, p)
	if err != nil {
		return nil, err
	}

	out := &application.CarrierListResponse{
		CurrentCarrier: p.CargoCarrier(),
		Carriers:       make([]application.CarrierResponse, 0, len(carriers)),
	}
	for _, c := range carriers {
		out.Carriers = append(out.Carriers, application.CarrierResponse{
			Code: c.Code, Name: c.Name, Current: c.Current,
		})
	}
	return out, nil
}

// loadForCarrier, paketi siparişiyle ve yetenek beyanıyla getirir.
//
// Üç handler da aynı üç adımı yapıyor (paket bul, pazaryeri beyanını al,
// desteklenmiyorsa reddet); tek yerde durması ikisinin ayrışmasını
// engelliyor.
func loadForCarrier(
	ctx context.Context, repo application.OrderRepository,
	capsTable map[domain.Marketplace]application.CapabilityRegistry,
	sellerID, packageID string,
) (*domain.Order, *domain.Package, application.Capabilities, error) {
	var empty application.Capabilities
	if sellerID == "" {
		return nil, nil, empty, apperr.Invalid("package.seller_required",
			"satıcı kimliği boş olamaz")
	}

	o, err := repo.FindOrderByPackage(ctx, sellerID, domain.PackageID(packageID))
	if err != nil {
		return nil, nil, empty, err
	}
	p, err := o.FindPackage(domain.PackageID(packageID))
	if err != nil {
		return nil, nil, empty, err
	}

	reg, ok := capsTable[o.Marketplace()]
	if !ok {
		return nil, nil, empty, apperr.Invalid("cargo.unsupported_marketplace",
			"bu pazaryeri için işlem tanımlı değil")
	}
	return o, p, reg.Capabilities(), nil
}

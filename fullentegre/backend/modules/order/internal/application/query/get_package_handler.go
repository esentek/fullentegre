// ROL:     INBOUND PORT
//          "Sipariş ayrıntısı" sorgusu ve handler'ı. Yalnız okuyor.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"
	"time"

	"fullentegre/modules/order/internal/application"
	"fullentegre/modules/order/internal/domain"
	"fullentegre/pkg/apperr"
)

type GetPackageRequest struct {
	PackageID string `params:"id"`
	SellerID  string `query:"seller_id"`
}

type GetPackageHandler struct {
	repo     application.OrderRepository
	fetchers map[domain.Marketplace]application.CapabilityRegistry
}

func NewGetPackageHandler(
	repo application.OrderRepository,
	fetchers map[domain.Marketplace]application.CapabilityRegistry,
) *GetPackageHandler {
	return &GetPackageHandler{repo: repo, fetchers: fetchers}
}

// Handle, tek paketin ayrıntısını verir.
//
// Bölünmüş siparişte YALNIZ O PAKET dönüyor; aynı siparişin diğer paketleri
// ayrıntı ekranına karışmıyor.
func (h *GetPackageHandler) Handle(ctx context.Context, req *GetPackageRequest) (*application.PackageResponse, error) {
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

	var caps application.Capabilities
	if f, ok := h.fetchers[o.Marketplace()]; ok {
		caps = f.Capabilities()
	}

	resp := application.ToPackageResponse(o, p, caps, time.Now().UTC())
	return &resp, nil
}

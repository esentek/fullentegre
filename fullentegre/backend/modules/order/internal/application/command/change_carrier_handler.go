// ROL:     INBOUND PORT
//          "Kargo firmasını değiştir" komutu. Taşıyıcı pazaryerinin
//          kaydı; değişiklik ancak o kabul ederse gerçekleşmiş sayılıyor.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"
	"time"

	"fullentegre/modules/order/internal/application"
	"fullentegre/modules/order/internal/domain"
	"fullentegre/pkg/apperr"
)

// ChangeCarrierRequest, tek paketin taşıyıcısını değiştirir.
type ChangeCarrierRequest struct {
	PackageID string `params:"id"`
	SellerID  string `json:"seller_id"`
	// CarrierCode, pazaryerine gönderilecek kod. Listeleme ucundan
	// alınıyor; elle yazılmıyor.
	CarrierCode string `json:"carrier_code"`
	CarrierName string `json:"carrier_name"`
}

type ChangeCarrierHandler struct {
	repo     application.OrderRepository
	caps     map[domain.Marketplace]application.CapabilityRegistry
	changers map[domain.Marketplace]application.CargoCarrierChanger
	sellers  application.SellerDirectory
}

func NewChangeCarrierHandler(
	repo application.OrderRepository,
	caps map[domain.Marketplace]application.CapabilityRegistry,
	changers map[domain.Marketplace]application.CargoCarrierChanger,
	sellers application.SellerDirectory,
) *ChangeCarrierHandler {
	return &ChangeCarrierHandler{
		repo: repo, caps: caps, changers: changers, sellers: sellers,
	}
}

func (h *ChangeCarrierHandler) Handle(ctx context.Context, req *ChangeCarrierRequest) (*application.PackageResponse, error) {
	if req.CarrierCode == "" {
		return nil, apperr.Invalid("cargo.carrier_required",
			"kargo firması seçilmedi")
	}

	o, p, caps, err := loadForCarrierCmd(ctx, h.repo, h.caps, req.SellerID, req.PackageID)
	if err != nil {
		return nil, err
	}

	// İKİNCİ SAVUNMA HATTI: arayüz düğmeyi zaten göstermiyor ama API'ye
	// doğrudan gelen istek de reddedilmeli.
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

	// Pazaryeri KABUL ETMEZSE yerel kayıt değişmiyor: kullanıcıya yalan
	// söylenmiyor. Hata sınıflandırması adapter'da yapıldı; buraya
	// kullanıcının okuyabileceği hâliyle geliyor.
	if err := changer.ChangeCarrier(ctx, creds, o, p, application.CargoCarrier{
		Code: req.CarrierCode, Name: req.CarrierName,
	}); err != nil {
		return nil, err
	}

	// Pazaryeri kabul etti: taşıyıcı adı bir sonraki tur beklenmeden
	// yazılıyor. PAKET NUMARASI VE KARGO KODU ELLENMİYOR — belge kuralı:
	// "Kargo değişikliğinde paket numarası ve barkod değişmez."
	p.SetCarrier(carrierDisplayName(req))

	if err := h.repo.Upsert(ctx, o); err != nil {
		return nil, err
	}

	resp := application.ToPackageResponse(o, p, caps, time.Now().UTC())
	return &resp, nil
}

// carrierDisplayName, panelde gösterilecek taşıyıcı adı. Ad gelmediyse kod
// yazılıyor; boş bırakmak satırı kimliksiz bırakırdı.
func carrierDisplayName(req *ChangeCarrierRequest) string {
	if req.CarrierName != "" {
		return req.CarrierName
	}
	return req.CarrierCode
}

// loadForCarrierCmd, paketi siparişiyle ve yetenek beyanıyla getirir.
func loadForCarrierCmd(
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

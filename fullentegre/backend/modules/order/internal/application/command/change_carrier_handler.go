// ROL:     INBOUND PORT
//          "Kargo firmasını değiştir" komutu. Taşıyıcı pazaryerinin
//          kaydı; değişiklik ancak o kabul ederse gerçekleşmiş sayılıyor.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"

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
	// CarrierName YOK SAYILIYOR. Eski istemciler göndermeye devam
	// edebilsin diye alan duruyor; panelde gösterilecek ad sunucuda,
	// pazaryerinin taşıyıcı listesinden koda göre çözülüyor. İstemcinin
	// yazdığı serbest metin kayda girmiyor.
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
	if len(req.CarrierCode) > maxCarrierCode {
		return nil, apperr.Invalid("cargo.carrier_invalid",
			"kargo firması kodu geçersiz")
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

	// Görünen ad pazaryerinin listesinden geliyor, istemciden değil.
	name, err := resolveCarrierName(ctx, changer, creds, o, p, req.CarrierCode)
	if err != nil {
		return nil, err
	}
	localBefore, channelBefore := p.LocalStatus(), p.ChannelStatus()

	// Pazaryeri KABUL ETMEZSE yerel kayıt değişmiyor: kullanıcıya yalan
	// söylenmiyor. Hata sınıflandırması adapter'da yapıldı; buraya
	// kullanıcının okuyabileceği hâliyle geliyor.
	if err := changer.ChangeCarrier(ctx, creds, o, p, application.CargoCarrier{
		Code: req.CarrierCode, Name: name,
	}); err != nil {
		return nil, err
	}

	// Pazaryeri kabul etti: taşıyıcı adı bir sonraki tur beklenmeden
	// yazılıyor. PAKET NUMARASI VE KARGO KODU ELLENMİYOR — belge kuralı:
	// "Kargo değişikliğinde paket numarası ve barkod değişmez."
	p.SetCarrier(name)

	// Koşullu yazma: arada senkron turu paketi ilerlettiyse (örneğin
	// kargoya çıktı) o durum eski hâliyle ezilmiyor.
	return saveCommandResult(ctx, h.repo, req.SellerID, o, p, caps,
		application.PackageGuard{LocalStatus: localBefore, ChannelStatus: channelBefore})
}

// maxCarrierCode, taşıyıcı kodunun en uzun hâli. Pazaryeri kodları kısa
// (Trendyol "SURATMP", Pazarama kimlik); sınır uzun serbest metnin
// pazaryerine ve log'a gitmesini engelliyor.
const maxCarrierCode = 64

// resolveCarrierName, panelde gösterilecek taşıyıcı adını PAZARYERİNİN
// LİSTESİNDEN koda göre çözer.
//
// Niçin: ad eskiden istemciden serbest metin olarak alınıp kayda
// yazılıyordu; istemci istediği metni paketin taşıyıcısı olarak
// kaydettirebiliyordu.
//
//	liste geldi, kod listede   -> listedeki ad
//	liste geldi, kod yok       -> reddediliyor; pazaryerine hiç gidilmiyor
//	liste alınamadı            -> ad olarak kod yazılıyor; kodun geçerli
//	                              olup olmadığına pazaryeri karar veriyor
func resolveCarrierName(ctx context.Context, changer application.CargoCarrierChanger,
	creds map[string]string, o *domain.Order, p *domain.Package, code string,
) (string, error) {
	carriers, err := changer.AvailableCarriers(ctx, creds, o, p)
	if err != nil {
		return code, nil
	}
	for _, c := range carriers {
		if c.Code == code {
			if c.Name == "" {
				return code, nil
			}
			return c.Name, nil
		}
	}
	return "", apperr.Invalid("cargo.unknown_carrier",
		"seçilen kargo firması bu paket için listede yok")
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

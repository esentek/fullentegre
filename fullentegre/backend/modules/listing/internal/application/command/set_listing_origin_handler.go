// ROL:     INBOUND PORT
//          Bir ilanın menşesini (firma / dropshipping) ELLE tanımlar
//          (change 20 · 11). Menşe kuralının yanıldığı ilanlarda
//          kullanıcının İşlemler menüsünden verdiği kararı yazar.
// KALIP:   Command Handler (CQRS) — DURUM DEĞİŞTİRİYOR

package command

import (
	"context"
	"strings"

	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/domain"
)

// SetListingOriginRequest, bir ilanın menşesini elle tanımlama isteği.
//
// SATIR KİMLİĞİ DEĞİL KODLAR: istek ilanın barkodunu ve stok kodunu
// taşıyor, satır kimliğini değil. Menşe kararı kodlarla eşleşiyor çünkü
// aynı ilan bağlanınca gelen kutusu satırından (unlinked_listings) yayın
// satırına (channel_publications) taşınıyor ve kimliği değişiyor; kodları
// değişmiyor. İki tabloda ortak bir `external_key` da yok.
type SetListingOriginRequest struct {
	// SellerID ZORUNLU (ADR-0036): karar satıcının defterine yazılıyor.
	SellerID string `json:"seller_id"`

	// Channel, ilanın pazaryeri.
	Channel string `json:"channel"`

	Barcode     string `json:"barcode"`
	MerchantSKU string `json:"merchant_sku"`

	// Origin, "firma" ya da "dropshipping". "" (tümü) GEÇERSİZ: bir ilan
	// "tümü" olamaz, süzgeç değeridir.
	Origin string `json:"origin"`
}

// SetListingOriginHandler, ilanın menşesini elle yazar.
//
// NEDEN ELLE: menşe normalde satıcı kodu ve barkoddaki önek/sonek
// kuralından türüyor (application.ListingOrigin) ama o kural her ilanı
// doğru ayıramıyor — kodunda işaret taşımayan bir dropshipping ürünü
// firma sanılıyor, YCP-YT gibi kodlar da tersini yapabiliyor. Kuralı
// kodla her duruma uydurmak mümkün değil; son sözü kullanıcı veriyor.
//
// BÜTÜN SATICILAR, BÜTÜN PAZARYERLERİ, BÜTÜN STATÜLER: işlem kanal adına
// ya da statüye bakmıyor (ADR-0054 §3). Yalnız bizim defterimize yazılan
// bir karar; pazaryerine hiçbir istek gitmiyor.
type SetListingOriginHandler struct {
	overrides application.ListingOriginOverrideRepository
}

func NewSetListingOriginHandler(
	overrides application.ListingOriginOverrideRepository,
) *SetListingOriginHandler {
	return &SetListingOriginHandler{overrides: overrides}
}

// Handle, menşe kararını yazar.
func (h *SetListingOriginHandler) Handle(ctx context.Context,
	req *SetListingOriginRequest) (*application.Empty, error) {

	sellerID := strings.TrimSpace(req.SellerID)
	if sellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	channel := strings.TrimSpace(req.Channel)
	if channel == "" {
		return nil, domain.ErrChannelRequired()
	}

	origin := strings.TrimSpace(req.Origin)
	// TÜMÜ GEÇERSİZ: bir ilanı "firma" ya da "dropshipping" yaparsın,
	// "tümü" yapamazsın. validOrigin boşu geçerli sayıyor (süzgeç için);
	// burada boş bilerek reddediliyor.
	if origin != application.ListingOriginFirma &&
		origin != application.ListingOriginDropshipping {
		return nil, domain.ErrOriginInvalid(req.Origin)
	}

	barcode := strings.TrimSpace(req.Barcode)
	sku := strings.TrimSpace(req.MerchantSKU)
	if barcode == "" && sku == "" {
		return nil, domain.ErrOriginCodesRequired()
	}

	if err := h.overrides.Set(ctx, sellerID,
		application.ListingOriginOverride{
			Channel:     channel,
			Barcode:     barcode,
			MerchantSKU: sku,
			Origin:      origin,
		}); err != nil {
		return nil, err
	}
	return &application.Empty{}, nil
}

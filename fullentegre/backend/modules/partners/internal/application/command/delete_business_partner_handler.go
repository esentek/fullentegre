// ROL:     INBOUND PORT
//          "İş ortağını kalıcı sil" komutu ve handler'ı. Firma (Owner) kaydı
//          silinemez; yalnızca müşteri/tedarikçi kayıtları silinebilir.
//          Pazaryeri bağlantısı duran iş ortağı da silinemez: önce
//          bağlantıları kaldırılır.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"
	"fmt"

	"fullentegre/modules/partners/internal/application"
	"fullentegre/modules/partners/internal/domain"
	"fullentegre/pkg/apperr"
)

// DeleteBusinessPartnerRequest, :id yol parametresini alır.
type DeleteBusinessPartnerRequest struct {
	ID string `params:"id"`
}

type DeleteBusinessPartnerHandler struct {
	repo        application.BusinessPartnerRepository
	connections application.ConnectionChecker
}

func NewDeleteBusinessPartnerHandler(
	repo application.BusinessPartnerRepository,
	connections application.ConnectionChecker,
) *DeleteBusinessPartnerHandler {
	return &DeleteBusinessPartnerHandler{repo: repo, connections: connections}
}

func (h *DeleteBusinessPartnerHandler) Handle(ctx context.Context, req *DeleteBusinessPartnerRequest) (*application.Empty, error) {
	id := domain.BusinessPartnerID(req.ID)
	p, err := h.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if p.Role().IsOwner() {
		return nil, apperr.Invalid("business_partner.owner_cannot_delete", "firma kaydı silinemez")
	}

	// SİLMEK YERİNE REDDEDİLİYOR, bağlantılar kendiliğinden silinmiyor:
	// bağlantı satıcının pazaryeri anahtarlarını taşıyor ve yanlışlıkla
	// silinmesi geri alınamaz. Kullanıcı bağlantıları kendisi kaldırır;
	// geçici kapatmak istiyorsa iş ortağını pasife alır.
	//
	// Denetleyici kurulmamışsa silme yapılmıyor (güvenli taraf): sorunun
	// cevabını bilmeden silmek sahipsiz şifreli kayıt bırakabilir.
	if h.connections == nil {
		return nil, fmt.Errorf("iş ortağı silinemedi: bağlantı denetimi kurulmadı")
	}
	has, err := h.connections.HasConnections(ctx, string(id))
	if err != nil {
		return nil, fmt.Errorf("iş ortağının bağlantıları okunamadı: %w", err)
	}
	if has {
		return nil, apperr.Conflict("business_partner.has_connections",
			"bu iş ortağının pazaryeri bağlantıları var; önce Bağlantılar "+
				"ekranından bağlantıları silin ya da iş ortağını pasife alın")
	}
	if err := h.repo.Delete(ctx, id); err != nil {
		return nil, fmt.Errorf("iş ortağı silinemedi: %w", err)
	}
	return &application.Empty{}, nil
}

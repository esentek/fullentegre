// ROL:     OUTBOUND PORT
//          partners modülünün infrastructure'dan beklediği depo sözleşmesi.
//          Handler'lar yalnız bu arayüzü çağırır; infrastructure karşılar.
// KALIP:   Repository (DDD) + Strategy (GoF)

package application

import (
	"context"

	"fullentegre/modules/partners/internal/domain"
)

// BusinessPartnerRepository, iş ortağı deposu sözleşmesi (outbound port).
type BusinessPartnerRepository interface {
	Create(ctx context.Context, p *domain.BusinessPartner) error
	FindByID(ctx context.Context, id domain.BusinessPartnerID) (*domain.BusinessPartner, error)
	FindOwner(ctx context.Context) (*domain.BusinessPartner, error)
	List(ctx context.Context, role domain.BusinessPartnerRole) ([]*domain.BusinessPartner, error)
	Update(ctx context.Context, p *domain.BusinessPartner) error
	Delete(ctx context.Context, id domain.BusinessPartnerID) error
	ExistsByTaxNumber(ctx context.Context, taxNumber string) (bool, error)

	// ExistsByChannelSellerName, kanal satıcı adının başka bir kayıtta
	// kullanılıp kullanılmadığını söyler. excludeID güncellemede kaydın
	// kendisini hariç tutmak için; oluşturmada boş geçilir. Boş ad için
	// her zaman false döner.
	ExistsByChannelSellerName(
		ctx context.Context,
		name string,
		excludeID domain.BusinessPartnerID,
	) (bool, error)
}

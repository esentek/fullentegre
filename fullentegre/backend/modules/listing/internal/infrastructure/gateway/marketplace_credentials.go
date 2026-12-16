// ROL:     DRIVEN ADAPTER
//          application/port.go'daki PartnerMarketplaceCredentials
//          outbound port'unu Hesap modülünün dışa açık yüzüyle karşılar
//          (ADR-0012, ADR-0016).
// KALIP:   Adapter (GoF, yapısal)

package gateway

import (
	"context"
)

// partnerAccountReader, SATICI BAZINDA kimlik çözen tek metot.
//
// MODÜLÜN TAMAMINA BAĞLANILMIYOR: burada istenen tek şey kimlik çözmek.
// Dar arayüz, testte taklit etmeyi de kolaylaştırıyor.
type partnerAccountReader interface {
	ResolveCredentials(ctx context.Context, businessPartnerID,
		platform string) (map[string]string, error)
}

// PartnerMarketplaceCredentials, BİR SATICININ bir pazaryerindeki
// kimlik bilgisini verir (change 20).
//
// AYRI ADAPTÖR, çünkü soru ayrı: kategori ağacı herkeste aynı ve
// "bağlı olan herhangi bir hesap" yetiyor; ilan ise SATICIYA ait ve
// yanlış hesabın anahtarıyla gönderilen ürün başka bir mağazada
// açılıyor (ADR-0048).
type PartnerMarketplaceCredentials struct {
	accounts partnerAccountReader
}

func NewPartnerMarketplaceCredentials(
	accounts partnerAccountReader) *PartnerMarketplaceCredentials {
	return &PartnerMarketplaceCredentials{accounts: accounts}
}

// ForPartner, satıcının o pazaryerindeki doğrulanmış bağlantısının
// kimliğini verir.
func (g *PartnerMarketplaceCredentials) ForPartner(ctx context.Context,
	partnerID, marketplace string) (map[string]string, error) {

	return g.accounts.ResolveCredentials(ctx, partnerID, marketplace)
}

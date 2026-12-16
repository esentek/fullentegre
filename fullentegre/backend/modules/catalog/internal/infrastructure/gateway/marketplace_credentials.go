// ROL:     DRIVEN ADAPTER
//          application/port.go'daki MarketplaceCredentials outbound
//          port'unu Hesap modülünün dışa açık yüzüyle karşılar
//          (ADR-0012 gateway, ADR-0047 §2).
// KALIP:   Adapter (GoF, yapısal)

package gateway

import (
	"context"
)

// accountReader, Hesap modülünün bu gateway'in kullandığı tek metodu.
//
// MODÜLÜN TAMAMINA BAĞLANILMIYOR: burada istenen tek şey kimlik çözmek.
// Dar arayüz, testte taklit etmeyi de kolaylaştırıyor.
type accountReader interface {
	AnyConnectedCredentials(ctx context.Context, platform string) (
		map[string]string, error)
}

// partnerAccountReader, SATICI BAZINDA kimlik çözen tek metot
// (change 20).
//
// AYRI ARAYÜZ: iki gateway iki ayrı soru soruyor ve biri ötekinin
// metodunu görmek zorunda değil.
type partnerAccountReader interface {
	ResolveCredentials(ctx context.Context, businessPartnerID,
		platform string) (map[string]string, error)
}

// MarketplaceCredentials, kategori ağacı çekimi için kimlik verir.
type MarketplaceCredentials struct {
	accounts accountReader
}

func NewMarketplaceCredentials(a accountReader) *MarketplaceCredentials {
	return &MarketplaceCredentials{accounts: a}
}

// For, pazaryerine bağlı doğrulanmış bir hesabın kimliğini verir.
//
// HATA OLDUĞU GİBİ GEÇİYOR. Hesap modülü "bağlantı yok" ile başka bir
// arızayı zaten ayrı kodlarla bildiriyor; burada tek hataya indirmek o
// ayrımı kaybetmek olurdu (ADR-0047 §3).
func (g *MarketplaceCredentials) For(ctx context.Context,
	marketplace string) (map[string]string, error) {

	return g.accounts.AnyConnectedCredentials(ctx, marketplace)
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

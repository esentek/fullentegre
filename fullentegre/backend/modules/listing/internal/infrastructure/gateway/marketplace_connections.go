// ROL:     DRIVEN ADAPTER
//          application/port.go'daki MarketplaceConnections outbound
//          port'unu İş ortakları ve Hesap Bağlantıları modüllerinin dışa
//          açık yüzleriyle karşılar (ADR-0012, ADR-0016).
// KALIP:   Adapter (GoF, yapısal) + Facade

package gateway

import (
	"context"
	"fmt"

	"fullentegre/modules/account"
	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/partners"
)

// rolFirma, kurulumu yapan firmanın iş ortağı rolü.
//
// METİN OLARAK DURUYOR, İş ortakları modülünün sabitiyle DEĞİL: o sabit
// `partners/internal/domain` altında ve iki modül birbirinin
// `internal/`'ını görmüyor (ADR-0004). Modülün dışa açık yanıtı rolü
// zaten metin olarak veriyor.
const rolFirma = "owner"

// MarketplaceConnections, kurulumdaki doğrulanmış pazaryeri
// bağlantılarını listeler.
//
// İKİ MODÜLÜ BİRLEŞTİRİYOR ve bu bilerek böyle: hangi iş ortakları
// olduğunu İş ortakları modülü, hangilerinin pazaryerine bağlı
// olduğunu Hesap Bağlantıları biliyor. Soruyu tek başına ikisi de
// cevaplayamıyor; birleştirme gateway'in işi (ADR-0012).
type MarketplaceConnections struct {
	partners *partners.Module
	accounts *account.Module
}

func NewMarketplaceConnections(p *partners.Module,
	a *account.Module) *MarketplaceConnections {

	return &MarketplaceConnections{partners: p, accounts: a}
}

// List, doğrulanmış bağlantıları verir.
//
// SIRA DEĞİŞMEZ: İş ortakları modülü firmayı ilk sırada veriyor ve
// çekme işi mağazaları bu sırayla dolaşıyor. Rastgele sırayla
// gezilseydi, hız sınırına takılan bir turda hep aynı mağazalar
// atlanırdı.
func (g *MarketplaceConnections) List(ctx context.Context) (
	[]application.MarketplaceConnection, error) {

	records, err := g.partners.ListAllPartners(ctx)
	if err != nil {
		return nil, err
	}

	ids := make([]string, 0, len(records))
	for _, r := range records {
		ids = append(ids, r.ID)
	}

	conns, err := g.accounts.ListConnectedPlatforms(ctx, ids)
	if err != nil {
		return nil, err
	}

	out := make([]application.MarketplaceConnection, 0, len(conns))
	for _, c := range conns {
		out = append(out, application.MarketplaceConnection{
			PartnerID: c.BusinessPartnerID,
			Channel:   c.Platform,
		})
	}
	return out, nil
}

// OwnerPartnerID, kurulumun sahibi FİRMANIN iş ortağı kimliğini verir.
//
// NEDEN GEREKİYOR: pazaryerinden çekilen ilanın bizde karşılığı yok,
// yani "kimin ürünü" sorusunun cevabı da yok. Gelen kutusu satırının
// `seller_id` kolonu bu kimlikle dolduruluyor — kurulum tek bir
// firmaya ait (CLAUDE.md) ve ekrandaki satıcı listesinde firma ilk
// sırada duruyor, yani ekran varsayılan olarak tam o listeyi
// gösteriyor.
//
// FİRMA KAYDI YOKSA HATA: kimlik uydurulmuyor. Uydurulan bir kimlikle
// yazılan satır hiçbir ekranda görünmez ve kullanıcı ilanların neden
// gelmediğini anlayamazdı.
func (g *MarketplaceConnections) OwnerPartnerID(ctx context.Context) (
	string, error) {

	records, err := g.partners.ListAllPartners(ctx)
	if err != nil {
		return "", err
	}
	for _, r := range records {
		if r.Role == rolFirma {
			return r.ID, nil
		}
	}
	return "", fmt.Errorf(
		"firma kaydı yok: pazaryerinden çekilen ilanlar kimin defterine " +
			"yazılacağı bilinmeden saklanamıyor")
}

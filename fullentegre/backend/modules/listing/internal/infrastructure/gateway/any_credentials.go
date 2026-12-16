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

// MarketplaceCredentials, PAZARYERİNİN ORTAK VERİSİ için kimlik verir.
//
// "Bağlı olan herhangi bir hesap" döndürüyor ve bu yalnız HERKESTE AYNI
// olan veri için doğru: kategori ağacı, öznitelik şeması, marka listesi.
// İlan satıcıya ait (ADR-0048), o yüzden gönderim bu port'u değil
// PartnerMarketplaceCredentials'ı kullanıyor.
//
// ⚠ BARKOD KATALOG SORGUSU BU PORT'U KULLANIYOR ama Trendyol'un o ucu
// YALNIZ KENDİ MAĞAZANIZI döndürüyor — yani sonuç satıcıya göre
// değişiyor. Change 19'dan gelen davranış; taşıma sırasında
// değiştirilmedi. Düzeltmesi ayrı bir iş.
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

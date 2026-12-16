// ROL:     DOMAIN
//          Listeleme'nin tanıdığı pazaryeri adları.
// KALIP:   -

package domain

// Pazaryeri adları.
//
// KATALOG VE SİPARİŞ MODÜLLERİYLE AYNI YAZIM: üç modül aynı pazaryerini
// üç ayrı adla anarsa eşleşme tutmaz. Ad bir sözleşme; kopya olması
// sorun değil, ayrışması sorun.
//
// KOPYA NEDEN KABUL: iki context birbirinin domain'ini import etmiyor
// (ADR-0005, ADR-0055 §2). Paylaşılan bir çekirdek paketi, iki context'i
// yeniden birbirine bağlardı. Dört sabitin kopyası bu bağdan ucuz.
const (
	MarketplaceTrendyol    = "trendyol"
	MarketplaceHepsiburada = "hepsiburada"
	MarketplaceN11         = "n11"
	MarketplacePazarama    = "pazarama"
)

// Marketplaces, ürün gönderimi desteklenen pazaryerleri.
//
// SIRA SABİT: ekranda kutular hep aynı sırada diziliyor.
var Marketplaces = []string{
	MarketplaceTrendyol, MarketplaceHepsiburada,
	MarketplaceN11, MarketplacePazarama,
}

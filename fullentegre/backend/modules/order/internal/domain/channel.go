// ROL:     DOMAIN
//          Channel value object. Siparişin hangi kapıdan geldiğini söyler.
//          Sipariş context'i dört kanalı birden taşır; kanal ayrı bir sınır
//          değil, aynı sınırın içindeki varyasyondur (03-bounded-contexts §3.2).
// KALIP:   -

package domain

// Channel, siparişin geldiği kapı. Kanal farkı modeli değiştirmez; aynı
// Order/Package/OrderLine yapısı dört kanalda da kullanılır. Ayrıldıkları
// yerler şunlar:
//
//   - Pazaryeri ve web sitesi siparişleri DIŞARIDAN ÇEKİLİR; toptan ve
//     perakende siparişi BİZDE DOĞAR.
//   - Pazaryeri durumu yalnız çekilen kanallarda vardır; diğerlerinde boştur.
//   - Lokal durumların hepsi her kanalda anlamlı değildir (dükkan satışında
//     "kargoda" yoktur).
type Channel string

const (
	ChannelMarketplace Channel = "marketplace" // pazaryeri — bu aşamada kullanılan tek değer
	ChannelWebsite     Channel = "website"     // kendi web sitemiz (ileride)
	ChannelWholesale   Channel = "wholesale"   // toptan, cari müşteri (ileride)
	ChannelRetail      Channel = "retail"      // dükkan satışı (ileride)
)

// Valid, kanalın tanımlı kanallardan biri olup olmadığını söyler.
func (c Channel) Valid() bool {
	switch c {
	case ChannelMarketplace, ChannelWebsite, ChannelWholesale, ChannelRetail:
		return true
	}
	return false
}

// Fetched, bu kanalın siparişlerinin dışarıdan çekilip çekilmediğini söyler.
// Çekilen kanallarda pazaryeri durumu ve senkron turu vardır; diğerlerinde
// sipariş bizde doğduğu için ikisi de yoktur.
func (c Channel) Fetched() bool {
	return c == ChannelMarketplace || c == ChannelWebsite
}

func (c Channel) String() string { return string(c) }

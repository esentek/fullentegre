// ROL:     DOMAIN
//          Pazaryeri adları ve kategori ağacının çekildiği pazaryeri
//          (ADR-0044).
// KALIP:   -

package domain

// Pazaryeri adları. Sipariş modülündeki karşılayıcılarla aynı yazım:
// iki modül aynı pazaryerini iki ayrı adla anarsa eşleşme tutmaz.
const (
	MarketplaceTrendyol    = "trendyol"
	MarketplaceHepsiburada = "hepsiburada"
	MarketplaceN11         = "n11"
	MarketplacePazarama    = "pazarama"
)

// SourceMarketplace, kategori ağacının çekildiği pazaryeri.
//
// TRENDYOL KAYNAK SEÇİLDİ çünkü ağacı en geniş ve en ayrıntılı olan o;
// eşleşme dar ağaçtan geniş ağaca değil, geniş ağaçtan dar ağaca
// kuruluyor. Kullanıcı Trendyol'un ağacından seçiyor, diğerleri eşleşmeden
// geliyor (ADR-0044).
const SourceMarketplace = MarketplaceTrendyol

// TargetMarketplaces, eşleşmenin kurulduğu pazaryerleri.
//
// Kaynağın kendisi listede yok: kategori kendi pazaryerine eşlenmiyor.
var TargetMarketplaces = []string{
	MarketplaceHepsiburada, MarketplaceN11, MarketplacePazarama,
}

// AllCategoryMarketplaces, kategori ağacı çekilen pazaryerleri (ADR-0047 §1).
//
// KAYNAK DA LİSTEDE: Trendyol seçim ağacı olmaya devam ediyor ama ağacı da
// aynı mekanizmayla çekiliyor. Ayrı tutulsaydı senkron iki ayrı yol
// izlerdi ve Trendyol'un değişiklik defteri diğerlerinden farklı davranırdı.
//
// SIRA SABİT: günlük her turda aynı sırada okunuyor.
var AllCategoryMarketplaces = []string{
	MarketplaceTrendyol, MarketplaceHepsiburada,
	MarketplaceN11, MarketplacePazarama,
}

// IsValidMarketplace, adın tanıdığımız pazaryerlerinden biri olup olmadığını
// söyler.
func IsValidMarketplace(name string) bool {
	switch name {
	case MarketplaceTrendyol, MarketplaceHepsiburada,
		MarketplaceN11, MarketplacePazarama:
		return true
	default:
		return false
	}
}

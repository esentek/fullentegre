// ROL:     DOMAIN
//          CategorySourceMode value object. Kategorinin hangi kaynaktan
//          geldiği (ADR-0044 §1).
// KALIP:   Value Object (DDD)

package domain

// CategorySourceMode, kategori ağacının kaynağı.
//
// AYNI ANDA YALNIZ BİRİ AÇIK. Kullanıcı ürün eklerken tek kategori
// seçiyor; ikilik ekranda değil, kaynağın hangisi olduğu ayarında.
type CategorySourceMode string

const (
	// SourceSystem, kurulumun kendi kurduğu ağaç. ADR-0043 madde 4'ün
	// tarif ettiği davranış: ekle, düzelt, sil açık.
	SourceSystem CategorySourceMode = "system"

	// SourceSmart, akıllı kategori servisi. Ağaç pazaryerinden geliyor,
	// diğer pazaryerlerinin kategorileri otomatik eşleniyor, ağaç
	// düzenlenemiyor.
	SourceSmart CategorySourceMode = "smart"
)

// DefaultCategorySourceMode, hiç ayar yapılmamış kurulumun kaynağı.
//
// SİSTEM KATEGORİSİ VARSAYILAN ve bu bilerek böyle: var olan kurulumlar
// kendi ağaçlarını kurmuş durumda. Varsayılan akıllı olsaydı migration
// sonrası o ağaçlar bir anda gizlenir, kullanıcı kategorilerini kaybettiğini
// sanardı.
const DefaultCategorySourceMode = SourceSystem

// AllCategorySourceModes, ekranda gösterilme sırası.
var AllCategorySourceModes = []CategorySourceMode{SourceSmart, SourceSystem}

// Valid, kaynağın tanımlı değerlerden biri olup olmadığını söyler.
func (m CategorySourceMode) Valid() bool {
	switch m {
	case SourceSystem, SourceSmart:
		return true
	default:
		return false
	}
}

// Editable, bu kaynakta ağacın elle değiştirilip değiştirilemeyeceğini
// söyler.
//
// Akıllı kaynakta ağaç pazaryerinin; düzenlenirse senkron bir sonraki turda
// üstüne yazar ve kullanıcının emeği sessizce kaybolur.
func (m CategorySourceMode) Editable() bool { return m == SourceSystem }

// MarketplaceOrDefault, boş pazaryeri adını kaynak ağaca düşürür.
//
// Katalog hangi ağacın kaynak olduğunu bilmiyor; servis biliyor. Bu
// yardımcı yalnız taklit depoların cevabı tutarlı kurması için var.
func MarketplaceOrDefault(name string) string {
	if name == "" {
		return "trendyol"
	}
	return name
}

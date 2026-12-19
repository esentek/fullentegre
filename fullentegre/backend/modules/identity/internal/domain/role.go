// ROL:     DOMAIN
//          Roller, panel izin anahtarları ve rol başına varsayılan izin
//          kümeleri (ADR-0038). Saf veri ve kural; dışa bağımlı değil.
// KALIP:   -

package domain

// Role, bir kullanıcının rolü. Roller sabit ve kodda tanımlı; "rol ekle/sil"
// yok (ADR-0038). Yeni rol eklemek kod değişikliğidir.
type Role string

const (
	RoleAdmin       Role = "admin"
	RoleManager     Role = "yonetici"
	RoleWarehouse   Role = "depo"
	RoleFulfillment Role = "kargo_hazirlama"
	RoleMarketplace Role = "pazaryeri"
)

// Permission, tek bir panele erişim hakkı. Yetki panel seviyesinde; bir panele
// erişen o panelin bütün işlemlerini yapar (ADR-0038).
type Permission string

const (
	PanelOrders   Permission = "panel.siparisler" // Siparişler
	PanelPartners Permission = "panel.musteri"    // Müşteri ve Tedarikçi Yönetimi
	PanelCatalog  Permission = "panel.urun"       // Kalem ve Ürün Yönetimi
	PanelListings Permission = "panel.ilanlar"    // Pazaryeri ilanları
	PanelBrands   Permission = "panel.marka"      // Marka Yönetimi
	PanelSettings Permission = "panel.ayarlar"    // Hesap ve Yetkilendirme Ayarları
	PanelAdmin    Permission = "panel.admin"      // Admin etkinlik/sistem görünümü
)

// allPermissions, sistemdeki bütün panel izin anahtarları. Yeni modül yeni panel
// getirdiğinde buraya eklenir; sabit liste yazım hatasını engeller (ADR-0038).
// Anlık sipariş ekranının anahtarı yoktur — o açık uçtur, izne tabi değildir.
var allPermissions = []Permission{
	PanelOrders,
	PanelPartners,
	PanelCatalog,
	PanelListings,
	PanelBrands,
	PanelSettings,
	PanelAdmin,
}

// roleDefaults, her rolün varsayılan panel izinleri. Kullanıcı oluşturulurken
// seçilen rolün varsayılanı kullanıcıya uygulanır, sonra admin değiştirebilir
// (ADR-0038).
//
// Admin listede yok: admin izin kontrolünden muaftır, hepsine erişir. Bu yüzden
// ona varsayılan izin kümesi tanımlamaya gerek yok.
var roleDefaults = map[Role][]Permission{
	RoleManager: {
		PanelOrders, PanelPartners, PanelCatalog,
		PanelListings, PanelBrands, PanelSettings,
	}, // Admin Ayarları (panel.admin) hariç her şey
	RoleWarehouse: {PanelCatalog, PanelListings},
	// Kargo hazırlama yalnız siparişleri görür. Müşteri/Tedarikçi paneli
	// (panel.musteri) varsayılanda YOK: o panel iş ortağı silmeyi ve pazaryeri
	// API bağlantılarını yönetmeyi de kapsıyor; depo personeline varsayılan
	// olarak verilmez, gerekiyorsa admin tek tek verir.
	RoleFulfillment: {PanelOrders},
	RoleMarketplace: {PanelListings, PanelCatalog, PanelBrands},
}

// Valid, rolün tanımlı rollerden biri olup olmadığını söyler.
func (r Role) Valid() bool {
	switch r {
	case RoleAdmin, RoleManager, RoleWarehouse, RoleFulfillment, RoleMarketplace:
		return true
	default:
		return false
	}
}

// IsAdmin, rolün admin olup olmadığını söyler. İzin kontrolünde hızlı yol:
// admin ise tek tek izne bakılmaz (ADR-0038).
func (r Role) IsAdmin() bool { return r == RoleAdmin }

// DefaultPermissions, rolün varsayılan panel izinlerinin bir KOPYASINI döndürür.
// Kopya döndürmek önemli: çağıran dönen dilimi değiştirse bile içteki
// roleDefaults bozulmaz. Admin için boş döner (admin muaf, izne tabi değil).
func DefaultPermissions(r Role) []Permission {
	src := roleDefaults[r]
	out := make([]Permission, len(src))
	copy(out, src)
	return out
}

// ValidPermission, verilen anahtarın tanımlı panellerden biri olup olmadığını
// söyler. Yazım hatası yüzünden var olmayan bir izni kabul etmemek için.
func ValidPermission(p Permission) bool {
	for _, known := range allPermissions {
		if known == p {
			return true
		}
	}
	return false
}

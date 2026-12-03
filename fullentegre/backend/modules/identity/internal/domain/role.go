// ROL:     DOMAIN
//          Roller, panel izin anahtarları ve rol başına varsayılan izin
//          kümeleri (ADR-0038). Saf veri ve kural; dışa bağımlı değil.
// KALIP:   -

package domain

// Role, bir kullanıcının rolü. Roller sabit ve kodda tanımlı; "rol ekle/sil"
// yok (ADR-0038). Yeni rol eklemek kod değişikliğidir.
type Role string

const (
	RoleAdmin          Role = "admin"
	RoleYonetici       Role = "yonetici"
	RoleDepo           Role = "depo"
	RoleKargoHazirlama Role = "kargo_hazirlama"
	RolePazaryeri      Role = "pazaryeri"
)

// Permission, tek bir panele erişim hakkı. Yetki panel seviyesinde; bir panele
// erişen o panelin bütün işlemlerini yapar (ADR-0038).
type Permission string

const (
	PanelSiparisler Permission = "panel.siparisler" // Siparişler
	PanelMusteri    Permission = "panel.musteri"    // Müşteri ve Tedarikçi Yönetimi
	PanelUrun       Permission = "panel.urun"       // Bileşen ve Ürün Yönetimi
	PanelIlanlar    Permission = "panel.ilanlar"    // Pazaryeri ilanları
	PanelMarka      Permission = "panel.marka"      // Marka Yönetimi
	PanelAyarlar    Permission = "panel.ayarlar"    // Hesap ve Yetkilendirme Ayarları
	PanelAdmin      Permission = "panel.admin"      // Admin etkinlik/sistem görünümü
)

// allPermissions, sistemdeki bütün panel izin anahtarları. Yeni modül yeni panel
// getirdiğinde buraya eklenir; sabit liste yazım hatasını engeller (ADR-0038).
// Anlık sipariş ekranının anahtarı yoktur — o açık uçtur, izne tabi değildir.
var allPermissions = []Permission{
	PanelSiparisler,
	PanelMusteri,
	PanelUrun,
	PanelIlanlar,
	PanelMarka,
	PanelAyarlar,
	PanelAdmin,
}

// roleDefaults, her rolün varsayılan panel izinleri. Kullanıcı oluşturulurken
// seçilen rolün varsayılanı kullanıcıya uygulanır, sonra admin değiştirebilir
// (ADR-0038).
//
// Admin listede yok: admin izin kontrolünden muaftır, hepsine erişir. Bu yüzden
// ona varsayılan izin kümesi tanımlamaya gerek yok.
var roleDefaults = map[Role][]Permission{
	RoleYonetici: {
		PanelSiparisler, PanelMusteri, PanelUrun,
		PanelIlanlar, PanelMarka, PanelAyarlar,
	}, // Admin Ayarları (panel.admin) hariç her şey
	RoleDepo:           {PanelUrun, PanelIlanlar},
	RoleKargoHazirlama: {PanelSiparisler, PanelMusteri},
	RolePazaryeri:      {PanelIlanlar, PanelUrun, PanelMarka},
}

// Valid, rolün tanımlı rollerden biri olup olmadığını söyler.
func (r Role) Valid() bool {
	switch r {
	case RoleAdmin, RoleYonetici, RoleDepo, RoleKargoHazirlama, RolePazaryeri:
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

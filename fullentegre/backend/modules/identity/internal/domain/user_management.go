// ROL:     DOMAIN
//          Kullanıcı yönetimi yetki kuralları: kim kimi oluşturabilir, kimin
//          rolünü, aktifliğini ve izinlerini değiştirebilir (ADR-0036,
//          ADR-0038). Saf kural; dışa bağımlı değil.
// KALIP:   -

package domain

import "fullentegre/pkg/apperr"

// ValidatePermissions, izin listesindeki her anahtarın tanımlı bir panel
// olduğunu ve aynı anahtarın iki kez geçmediğini doğrular. Tanımsız anahtar
// veritabanına yazılırsa hiçbir panele karşılık gelmez ama listede görünür;
// tekrar eden anahtar ise birincil anahtar ihlaline (500) yol açar.
func ValidatePermissions(perms []Permission) error {
	seen := make(map[Permission]bool, len(perms))
	for _, p := range perms {
		if !ValidPermission(p) {
			return apperr.Invalid("user.invalid_permission", "tanımsız izin: "+string(p))
		}
		if seen[p] {
			return apperr.Invalid("user.duplicate_permission", "izin iki kez verilmiş: "+string(p))
		}
		seen[p] = true
	}
	return nil
}

// containsPermission, listede verilen izin var mı.
func containsPermission(perms []Permission, want Permission) bool {
	for _, p := range perms {
		if p == want {
			return true
		}
	}
	return false
}

// SamePermissions, iki izin listesinin sıradan bağımsız olarak aynı kümeyi
// tuttuğunu söyler.
func SamePermissions(a, b []Permission) bool {
	if len(a) != len(b) {
		return false
	}
	for _, p := range a {
		if !containsPermission(b, p) {
			return false
		}
	}
	return true
}

// isPrivileged, hedef hesabın yalnız admin tarafından yönetilebilecek bir hesap
// olup olmadığını söyler: rolü admin olan ya da Admin Ayarları iznini taşıyan
// hesap.
func isPrivileged(role Role, perms []Permission) bool {
	return role.IsAdmin() || containsPermission(perms, PanelAdmin)
}

// AuthorizeUserCreate, actor'ın verilen rol ve izinlerle yeni kullanıcı
// oluşturup oluşturamayacağını söyler.
//
// Kural: admin rolünü ve Admin Ayarları iznini (panel.admin) yalnız admin
// verebilir. Aksi hâlde Hesap Ayarları paneline erişen yönetici kendinden
// yetkili bir hesap açabilirdi.
func AuthorizeUserCreate(actor *User, role Role, perms []Permission) error {
	if actor.Role().IsAdmin() {
		return nil
	}
	if isPrivileged(role, perms) {
		return apperr.Forbidden("user.admin_only",
			"admin rolünü ve Admin Ayarları iznini yalnız admin verebilir")
	}
	return nil
}

// UserChange, bir güncelleme isteğinin hedef kullanıcıda gerçekten neyi
// değiştirdiği. Handler, istekle mevcut durumu karşılaştırıp doldurur.
type UserChange struct {
	RoleChanged        bool
	NewRole            Role
	ActiveChanged      bool
	PermissionsChanged bool
	NewPermissions     []Permission
}

// Any, değişiklik var mı.
func (c UserChange) Any() bool {
	return c.RoleChanged || c.ActiveChanged || c.PermissionsChanged
}

// AuthorizeUserUpdate, actor'ın target kullanıcıda change'i yapıp
// yapamayacağını söyler. targetPerms, hedefin MEVCUT izinleri.
//
// Kurallar:
//  1. Kimse kendi rolünü, aktifliğini ya da izinlerini değiştiremez. Aksi
//     hâlde tek admin kendini pasife alıp sistemi kilitleyebilir, ya da bir
//     yönetici kendi yetkisini büyütebilir.
//  2. Admin hesabı (ya da panel.admin izni taşıyan hesap) yalnız admin
//     tarafından değiştirilebilir.
//  3. Admin rolünü ve panel.admin iznini yalnız admin verebilir.
func AuthorizeUserUpdate(actor, target *User, targetPerms []Permission, change UserChange) error {
	if !change.Any() {
		return nil
	}
	if actor.ID() == target.ID() {
		return apperr.Forbidden("user.self_change",
			"kendi rolünüzü, aktifliğinizi veya izinlerinizi değiştiremezsiniz")
	}
	if actor.Role().IsAdmin() {
		return nil
	}
	if isPrivileged(target.Role(), targetPerms) {
		return apperr.Forbidden("user.admin_only",
			"admin hesabını yalnız admin değiştirebilir")
	}
	if change.RoleChanged && change.NewRole.IsAdmin() {
		return apperr.Forbidden("user.admin_only",
			"admin rolünü yalnız admin verebilir")
	}
	if change.PermissionsChanged && containsPermission(change.NewPermissions, PanelAdmin) {
		return apperr.Forbidden("user.admin_only",
			"Admin Ayarları iznini yalnız admin verebilir")
	}
	return nil
}

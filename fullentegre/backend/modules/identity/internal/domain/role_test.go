// ROL:     DOMAIN
//          Rol ve izin kurallarının birim testleri (ADR-0029, 1. seviye).
// KALIP:   -

package domain_test

import (
	"testing"

	"fullentegre/modules/identity/internal/domain"
)

func TestRoleValid(t *testing.T) {
	gecerli := []domain.Role{
		domain.RoleAdmin, domain.RoleYonetici, domain.RoleDepo,
		domain.RoleKargoHazirlama, domain.RolePazaryeri,
	}
	for _, r := range gecerli {
		if !r.Valid() {
			t.Errorf("%q geçerli olmalı ama değil", r)
		}
	}

	if domain.Role("mudur").Valid() {
		t.Error("tanımsız rol geçerli sayıldı")
	}
	if domain.Role("").Valid() {
		t.Error("boş rol geçerli sayıldı")
	}
}

func TestRoleIsAdmin(t *testing.T) {
	if !domain.RoleAdmin.IsAdmin() {
		t.Error("RoleAdmin.IsAdmin() false döndü")
	}
	if domain.RoleYonetici.IsAdmin() {
		t.Error("RoleYonetici admin sayıldı")
	}
}

func TestDefaultPermissions(t *testing.T) {
	// Depo: ürün + ilanlar.
	depo := domain.DefaultPermissions(domain.RoleDepo)
	if !izinKumesiEsit(depo, []domain.Permission{domain.PanelUrun, domain.PanelIlanlar}) {
		t.Errorf("depo varsayılanı yanlış: %v", depo)
	}

	// Yönetici: Admin Ayarları (panel.admin) hariç her şey.
	yonetici := domain.DefaultPermissions(domain.RoleYonetici)
	if izinIceriyor(yonetici, domain.PanelAdmin) {
		t.Error("yönetici panel.admin iznini almamalı")
	}
	if !izinIceriyor(yonetici, domain.PanelAyarlar) {
		t.Error("yönetici panel.ayarlar iznini almalı")
	}

	// Admin: muaf olduğu için varsayılan izin kümesi boş.
	admin := domain.DefaultPermissions(domain.RoleAdmin)
	if len(admin) != 0 {
		t.Errorf("admin için varsayılan izin boş olmalı, %d geldi", len(admin))
	}
}

// Dönen dilim bir kopya olmalı: değiştirmek içteki varsayılanı bozmamalı.
func TestDefaultPermissionsKopya(t *testing.T) {
	ilk := domain.DefaultPermissions(domain.RoleDepo)
	if len(ilk) == 0 {
		t.Fatal("depo varsayılanı boş gelemez")
	}
	ilk[0] = "panel.bozuk" // dönen kopyayı boz

	ikinci := domain.DefaultPermissions(domain.RoleDepo)
	if izinIceriyor(ikinci, "panel.bozuk") {
		t.Error("dönen dilim kopya değil; içteki varsayılan bozuldu")
	}
}

func TestValidPermission(t *testing.T) {
	if !domain.ValidPermission(domain.PanelSiparisler) {
		t.Error("tanımlı panel geçersiz sayıldı")
	}
	if domain.ValidPermission("panel.yok") {
		t.Error("tanımsız panel geçerli sayıldı")
	}
}

// izinIceriyor, dilimde verilen iznin olup olmadığını söyler.
func izinIceriyor(set []domain.Permission, p domain.Permission) bool {
	for _, x := range set {
		if x == p {
			return true
		}
	}
	return false
}

// izinKumesiEsit, iki izin kümesinin (sıradan bağımsız) aynı olup olmadığını söyler.
func izinKumesiEsit(a, b []domain.Permission) bool {
	if len(a) != len(b) {
		return false
	}
	for _, x := range a {
		if !izinIceriyor(b, x) {
			return false
		}
	}
	return true
}

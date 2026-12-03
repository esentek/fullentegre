// ROL:     DOMAIN
//          Etkin izin ve admin muafiyeti kuralının birim testleri
//          (ADR-0029, 1. seviye).
// KALIP:   -

package domain_test

import (
	"testing"

	"fullentegre/modules/identity/internal/domain"
)

func TestHasPermissionAdminMuaf(t *testing.T) {
	// Admin hiçbir izni olmasa bile her panele erişir.
	if !domain.HasPermission(domain.RoleAdmin, nil, domain.PanelAdmin) {
		t.Error("admin izinsiz de olsa erişmeli (muafiyet)")
	}
}

func TestHasPermissionUye(t *testing.T) {
	perms := []domain.Permission{domain.PanelSiparisler, domain.PanelMusteri}
	if !domain.HasPermission(domain.RoleKargoHazirlama, perms, domain.PanelSiparisler) {
		t.Error("izni olan panele erişememeli hatası")
	}
}

func TestHasPermissionUyeDegil(t *testing.T) {
	perms := []domain.Permission{domain.PanelSiparisler, domain.PanelMusteri}
	if domain.HasPermission(domain.RoleKargoHazirlama, perms, domain.PanelUrun) {
		t.Error("izni olmayan panele erişebildi")
	}
}

func TestHasPermissionBosIzin(t *testing.T) {
	// Admin olmayan, hiç izni olmayan kullanıcı hiçbir panele erişemez.
	if domain.HasPermission(domain.RoleDepo, nil, domain.PanelUrun) {
		t.Error("izinsiz kullanıcı erişebildi")
	}
}

// ROL:     DOMAIN
//          Etkin izin ve admin muafiyeti kuralının birim testleri
//          (ADR-0029, 1. seviye).
// KALIP:   -

package domain_test

import (
	"testing"

	"fullentegre/modules/identity/internal/domain"
)

func TestHasPermissionAdminIsExempt(t *testing.T) {
	// Admin hiçbir izni olmasa bile her panele erişir.
	if !domain.HasPermission(domain.RoleAdmin, nil, domain.PanelAdmin) {
		t.Error("admin izinsiz de olsa erişmeli (muafiyet)")
	}
}

func TestHasPermissionGranted(t *testing.T) {
	perms := []domain.Permission{domain.PanelOrders, domain.PanelPartners}
	if !domain.HasPermission(domain.RoleFulfillment, perms, domain.PanelOrders) {
		t.Error("izni olan panele erişememeli hatası")
	}
}

func TestHasPermissionNotGranted(t *testing.T) {
	perms := []domain.Permission{domain.PanelOrders, domain.PanelPartners}
	if domain.HasPermission(domain.RoleFulfillment, perms, domain.PanelCatalog) {
		t.Error("izni olmayan panele erişebildi")
	}
}

func TestHasPermissionEmptySet(t *testing.T) {
	// Admin olmayan, hiç izni olmayan kullanıcı hiçbir panele erişemez.
	if domain.HasPermission(domain.RoleWarehouse, nil, domain.PanelCatalog) {
		t.Error("izinsiz kullanıcı erişebildi")
	}
}

// ROL:     DOMAIN
//          Rol ve izin kurallarının birim testleri (ADR-0029, 1. seviye).
// KALIP:   -

package domain_test

import (
	"testing"

	"fullentegre/modules/identity/internal/domain"
)

func TestRoleValid(t *testing.T) {
	validRoles := []domain.Role{
		domain.RoleAdmin, domain.RoleManager, domain.RoleWarehouse,
		domain.RoleFulfillment, domain.RoleMarketplace,
	}
	for _, r := range validRoles {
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
	if domain.RoleManager.IsAdmin() {
		t.Error("RoleManager admin sayıldı")
	}
}

func TestDefaultPermissions(t *testing.T) {
	// Depo: ürün + ilanlar.
	warehousePerms := domain.DefaultPermissions(domain.RoleWarehouse)
	if !permSetsEqual(warehousePerms, []domain.Permission{domain.PanelCatalog, domain.PanelListings}) {
		t.Errorf("depo varsayılanı yanlış: %v", warehousePerms)
	}

	// Yönetici: Admin Ayarları (panel.admin) hariç her şey.
	managerPerms := domain.DefaultPermissions(domain.RoleManager)
	if containsPerm(managerPerms, domain.PanelAdmin) {
		t.Error("yönetici panel.admin iznini almamalı")
	}
	if !containsPerm(managerPerms, domain.PanelSettings) {
		t.Error("yönetici panel.ayarlar iznini almalı")
	}

	// Kargo hazırlama: yalnız siparişler. Müşteri/Tedarikçi paneli iş ortağı
	// silmeyi ve pazaryeri bağlantılarını kapsadığı için varsayılanda yok.
	fulfillmentPerms := domain.DefaultPermissions(domain.RoleFulfillment)
	if !permSetsEqual(fulfillmentPerms, []domain.Permission{domain.PanelOrders}) {
		t.Errorf("kargo hazırlama varsayılanı yanlış: %v", fulfillmentPerms)
	}

	// Admin: muaf olduğu için varsayılan izin kümesi boş.
	adminPerms := domain.DefaultPermissions(domain.RoleAdmin)
	if len(adminPerms) != 0 {
		t.Errorf("admin için varsayılan izin boş olmalı, %d geldi", len(adminPerms))
	}
}

// Dönen dilim bir kopya olmalı: değiştirmek içteki varsayılanı bozmamalı.
func TestDefaultPermissionsReturnsCopy(t *testing.T) {
	first := domain.DefaultPermissions(domain.RoleWarehouse)
	if len(first) == 0 {
		t.Fatal("depo varsayılanı boş gelemez")
	}
	first[0] = "panel.bozuk" // dönen kopyayı boz

	second := domain.DefaultPermissions(domain.RoleWarehouse)
	if containsPerm(second, "panel.bozuk") {
		t.Error("dönen dilim kopya değil; içteki varsayılan bozuldu")
	}
}

func TestValidPermission(t *testing.T) {
	if !domain.ValidPermission(domain.PanelOrders) {
		t.Error("tanımlı panel geçersiz sayıldı")
	}
	if domain.ValidPermission("panel.yok") {
		t.Error("tanımsız panel geçerli sayıldı")
	}
}

// containsPerm, dilimde verilen iznin olup olmadığını söyler.
func containsPerm(set []domain.Permission, p domain.Permission) bool {
	for _, x := range set {
		if x == p {
			return true
		}
	}
	return false
}

// permSetsEqual, iki izin kümesinin (sıradan bağımsız) aynı olup olmadığını söyler.
func permSetsEqual(a, b []domain.Permission) bool {
	if len(a) != len(b) {
		return false
	}
	for _, x := range a {
		if !containsPerm(b, x) {
			return false
		}
	}
	return true
}

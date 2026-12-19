// ROL:     DOMAIN
//          Kullanıcı yönetimi yetki kurallarının birim testleri (ADR-0029,
//          1. seviye).
// KALIP:   -

package domain_test

import (
	"testing"

	"fullentegre/modules/identity/internal/domain"
	"fullentegre/pkg/apperr"
)

func mustUser(t *testing.T, id string, role domain.Role) *domain.User {
	t.Helper()
	u, err := domain.NewUser(domain.UserID(id), "Ad"+id, "Soyad"+id, role)
	if err != nil {
		t.Fatalf("kullanıcı kurulamadı: %v", err)
	}
	return u
}

func TestValidatePermissionsRejectsUnknownKey(t *testing.T) {
	err := domain.ValidatePermissions([]domain.Permission{domain.PanelOrders, "panel.sahte"})
	if !apperr.IsInvalid(err) {
		t.Errorf("tanımsız izin KindInvalid döndürmeli: %v", err)
	}
}

func TestValidatePermissionsRejectsDuplicate(t *testing.T) {
	err := domain.ValidatePermissions([]domain.Permission{domain.PanelOrders, domain.PanelOrders})
	if !apperr.IsInvalid(err) {
		t.Errorf("tekrar eden izin KindInvalid döndürmeli: %v", err)
	}
}

func TestValidatePermissionsAcceptsKnownAndEmpty(t *testing.T) {
	if err := domain.ValidatePermissions(nil); err != nil {
		t.Errorf("boş liste geçerli olmalı: %v", err)
	}
	if err := domain.ValidatePermissions([]domain.Permission{domain.PanelOrders, domain.PanelAdmin}); err != nil {
		t.Errorf("tanımlı izinler geçerli olmalı: %v", err)
	}
}

func TestAuthorizeUserCreate(t *testing.T) {
	admin := mustUser(t, "a", domain.RoleAdmin)
	manager := mustUser(t, "m", domain.RoleManager)

	cases := []struct {
		name   string
		actor  *domain.User
		role   domain.Role
		perms  []domain.Permission
		denied bool
	}{
		{"yönetici admin açamaz", manager, domain.RoleAdmin, nil, true},
		{"yönetici panel.admin veremez", manager, domain.RoleWarehouse, []domain.Permission{domain.PanelAdmin}, true},
		{"yönetici depo açabilir", manager, domain.RoleWarehouse, []domain.Permission{domain.PanelCatalog}, false},
		{"admin admin açabilir", admin, domain.RoleAdmin, nil, false},
		{"admin panel.admin verebilir", admin, domain.RoleManager, []domain.Permission{domain.PanelAdmin}, false},
	}
	for _, c := range cases {
		err := domain.AuthorizeUserCreate(c.actor, c.role, c.perms)
		if c.denied && !apperr.IsForbidden(err) {
			t.Errorf("%s: KindForbidden beklendi: %v", c.name, err)
		}
		if !c.denied && err != nil {
			t.Errorf("%s: izin verilmeliydi: %v", c.name, err)
		}
	}
}

func TestAuthorizeUserUpdate(t *testing.T) {
	admin := mustUser(t, "a", domain.RoleAdmin)
	admin2 := mustUser(t, "a2", domain.RoleAdmin)
	manager := mustUser(t, "m", domain.RoleManager)
	worker := mustUser(t, "w", domain.RoleWarehouse)

	roleTo := func(r domain.Role) domain.UserChange {
		return domain.UserChange{RoleChanged: true, NewRole: r}
	}
	permsTo := func(p ...domain.Permission) domain.UserChange {
		return domain.UserChange{PermissionsChanged: true, NewPermissions: p}
	}
	deactivate := domain.UserChange{ActiveChanged: true}

	cases := []struct {
		name        string
		actor       *domain.User
		target      *domain.User
		targetPerms []domain.Permission
		change      domain.UserChange
		denied      bool
	}{
		{"yönetici kendini admin yapamaz", manager, manager, nil, roleTo(domain.RoleAdmin), true},
		{"yönetici kendi izinlerini değiştiremez", manager, manager, nil, permsTo(domain.PanelAdmin), true},
		{"admin kendini pasife alamaz", admin, admin, nil, deactivate, true},
		{"yönetici admini pasife alamaz", manager, admin, nil, deactivate, true},
		{"yönetici başkasını admin yapamaz", manager, worker, nil, roleTo(domain.RoleAdmin), true},
		{"yönetici panel.admin veremez", manager, worker, nil, permsTo(domain.PanelAdmin), true},
		{"yönetici panel.admin taşıyanı değiştiremez", manager, worker, []domain.Permission{domain.PanelAdmin}, deactivate, true},
		{"yönetici depocuyu pasife alabilir", manager, worker, nil, deactivate, false},
		{"yönetici depocunun izinlerini değiştirebilir", manager, worker, nil, permsTo(domain.PanelOrders), false},
		{"admin başka admini değiştirebilir", admin, admin2, nil, roleTo(domain.RoleManager), false},
		{"admin başkasını admin yapabilir", admin, worker, nil, roleTo(domain.RoleAdmin), false},
		{"değişiklik yoksa kendine dokunmak serbest", manager, manager, nil, domain.UserChange{}, false},
	}
	for _, c := range cases {
		err := domain.AuthorizeUserUpdate(c.actor, c.target, c.targetPerms, c.change)
		if c.denied && !apperr.IsForbidden(err) {
			t.Errorf("%s: KindForbidden beklendi: %v", c.name, err)
		}
		if !c.denied && err != nil {
			t.Errorf("%s: izin verilmeliydi: %v", c.name, err)
		}
	}
}

// ROL:     DOMAIN
//          User aggregate'in birim testleri (ADR-0029, 1. seviye).
// KALIP:   -

package domain_test

import (
	"testing"

	"fullentegre/modules/identity/internal/domain"
	"fullentegre/pkg/apperr"
)

func TestNewUserValid(t *testing.T) {
	u, err := domain.NewUser("u1", "Ahmet", "Yılmaz", domain.RoleWarehouse)
	if err != nil {
		t.Fatalf("geçerli kullanıcı oluşturulamadı: %v", err)
	}
	if u.ID() != "u1" || u.FirstName() != "Ahmet" || u.LastName() != "Yılmaz" {
		t.Error("alanlar yapıcıya verilen değerlerle dolmadı")
	}
	if u.Role() != domain.RoleWarehouse {
		t.Error("rol yanlış atandı")
	}
	if !u.IsActive() {
		t.Error("yeni kullanıcı aktif başlamalı")
	}
}

func TestNewUserRejectsEmptyFields(t *testing.T) {
	cases := []struct {
		name  string
		id    domain.UserID
		first string
		last  string
	}{
		{"boş id", "", "Ahmet", "Yılmaz"},
		{"boş ad", "u1", "", "Yılmaz"},
		{"boş soyad", "u1", "Ahmet", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := domain.NewUser(tc.id, tc.first, tc.last, domain.RoleWarehouse)
			if err == nil {
				t.Fatal("hata beklenirken nil döndü")
			}
			if !apperr.IsInvalid(err) {
				t.Errorf("KindInvalid beklenirken başka tür döndü: %v", err)
			}
		})
	}
}

func TestNewUserRejectsInvalidRole(t *testing.T) {
	_, err := domain.NewUser("u1", "Ahmet", "Yılmaz", domain.Role("mudur"))
	if !apperr.IsInvalid(err) {
		t.Errorf("geçersiz rol için KindInvalid beklendi: %v", err)
	}
}

func TestChangeRole(t *testing.T) {
	u, _ := domain.NewUser("u1", "Ahmet", "Yılmaz", domain.RoleWarehouse)

	if err := u.ChangeRole(domain.RoleMarketplace); err != nil {
		t.Fatalf("geçerli rol değişimi başarısız: %v", err)
	}
	if u.Role() != domain.RoleMarketplace {
		t.Error("rol değişmedi")
	}

	if err := u.ChangeRole(domain.Role("mudur")); !apperr.IsInvalid(err) {
		t.Errorf("geçersiz rol değişimi için KindInvalid beklendi: %v", err)
	}
	if u.Role() != domain.RoleMarketplace {
		t.Error("geçersiz değişim rolü bozmamalı")
	}
}

func TestDeactivateActivate(t *testing.T) {
	u, _ := domain.NewUser("u1", "Ahmet", "Yılmaz", domain.RoleWarehouse)

	u.Deactivate()
	if u.IsActive() {
		t.Error("Deactivate sonrası aktif kaldı")
	}

	u.Activate()
	if !u.IsActive() {
		t.Error("Activate sonrası pasif kaldı")
	}
}

func TestRehydrateUser(t *testing.T) {
	// Rehydrate doğrulama yapmaz; pasif bir kaydı olduğu gibi yükler.
	u := domain.RehydrateUser("u1", "Ahmet", "Yılmaz", domain.RoleFulfillment, false)
	if u.IsActive() {
		t.Error("pasif kayıt aktif yüklendi")
	}
	if u.Role() != domain.RoleFulfillment {
		t.Error("rol yüklenmedi")
	}
}

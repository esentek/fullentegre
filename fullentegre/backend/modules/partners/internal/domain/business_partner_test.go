// ROL:     DOMAIN
//          BusinessPartner aggregate'in birim testleri (ADR-0029, 1. seviye).
// KALIP:   -

package domain_test

import (
	"testing"

	"fullentegre/modules/partners/internal/domain"
	"fullentegre/pkg/apperr"
)

func TestNewBusinessPartnerWithValidInput(t *testing.T) {
	p, err := domain.NewBusinessPartner(
		"p1", domain.RoleCustomer, "Acme Ltd.",
		"İstanbul VD", "1234567890",
		"Ali Veli", "5551234567", "ali@acme.com", "İstanbul",
		"",
	)
	if err != nil {
		t.Fatalf("geçerli iş ortağı oluşturulamadı: %v", err)
	}
	if p.ID() != "p1" {
		t.Error("id yanlış")
	}
	if p.Role() != domain.RoleCustomer {
		t.Error("rol yanlış")
	}
	if p.Title() != "Acme Ltd." {
		t.Error("unvan yanlış")
	}
	if !p.IsActive() {
		t.Error("yeni iş ortağı aktif başlamalı")
	}
}

func TestNewBusinessPartnerRejectsEmptyTitle(t *testing.T) {
	_, err := domain.NewBusinessPartner(
		"p1", domain.RoleCustomer, "",
		"", "", "", "", "", "",
		"",
	)
	if err == nil {
		t.Fatal("boş unvan ile hata beklenirken nil döndü")
	}
	if !apperr.IsInvalid(err) {
		t.Errorf("KindInvalid beklenirken başka tür döndü: %v", err)
	}
}

func TestNewBusinessPartnerRejectsEmptyID(t *testing.T) {
	_, err := domain.NewBusinessPartner(
		"", domain.RoleCustomer, "Acme",
		"", "", "", "", "", "",
		"",
	)
	if !apperr.IsInvalid(err) {
		t.Errorf("boş id için KindInvalid beklendi: %v", err)
	}
}

func TestNewBusinessPartnerRejectsInvalidRole(t *testing.T) {
	_, err := domain.NewBusinessPartner(
		"p1", domain.BusinessPartnerRole("director"), "Acme",
		"", "", "", "", "", "",
		"",
	)
	if !apperr.IsInvalid(err) {
		t.Errorf("geçersiz rol için KindInvalid beklendi: %v", err)
	}
}

func TestOwnerRoleIsRecognized(t *testing.T) {
	p, err := domain.NewBusinessPartner(
		"p1", domain.RoleOwner, "Firma A.Ş.",
		"Ankara VD", "9876543210",
		"", "", "", "",
		"",
	)
	if err != nil {
		t.Fatalf("owner oluşturulamadı: %v", err)
	}
	if !p.Role().IsOwner() {
		t.Error("owner rolü IsOwner true dönmeli")
	}
}

func TestOwnerCannotBeDeactivated(t *testing.T) {
	p, _ := domain.NewBusinessPartner(
		"p1", domain.RoleOwner, "Firma A.Ş.",
		"", "", "", "", "", "",
		"",
	)
	err := p.Deactivate()
	if err == nil {
		t.Fatal("owner pasife alınabilmemeli")
	}
	if !apperr.IsInvalid(err) {
		t.Errorf("KindInvalid beklenirken başka tür döndü: %v", err)
	}
	if !p.IsActive() {
		t.Error("owner hâlâ aktif olmalı")
	}
}

func TestCustomerCanBeDeactivatedAndReactivated(t *testing.T) {
	p, _ := domain.NewBusinessPartner(
		"p1", domain.RoleCustomer, "Acme",
		"", "", "", "", "", "",
		"",
	)
	if err := p.Deactivate(); err != nil {
		t.Fatalf("müşteri pasife alınamadı: %v", err)
	}
	if p.IsActive() {
		t.Error("pasife alındıktan sonra aktif kaldı")
	}

	p.Activate()
	if !p.IsActive() {
		t.Error("tekrar aktif edilemedi")
	}
}

func TestUpdate(t *testing.T) {
	p, _ := domain.NewBusinessPartner(
		"p1", domain.RoleCustomer, "Eski Unvan",
		"", "", "", "", "", "",
		"",
	)
	err := p.Update("Yeni Unvan", "İstanbul VD", "111", "Veli", "555", "v@x.com", "Adres", "")
	if err != nil {
		t.Fatalf("güncelleme başarısız: %v", err)
	}
	if p.Title() != "Yeni Unvan" {
		t.Error("unvan güncellenmedi")
	}
	if p.TaxOffice() != "İstanbul VD" {
		t.Error("vergi dairesi güncellenmedi")
	}
}

func TestUpdateRejectsEmptyTitle(t *testing.T) {
	p, _ := domain.NewBusinessPartner(
		"p1", domain.RoleCustomer, "Acme",
		"", "", "", "", "", "",
		"",
	)
	err := p.Update("", "", "", "", "", "", "", "")
	if !apperr.IsInvalid(err) {
		t.Errorf("boş unvan güncellemesi için KindInvalid beklendi: %v", err)
	}
	if p.Title() != "Acme" {
		t.Error("başarısız güncelleme unvanı bozmamalı")
	}
}

func TestNewBusinessPartnerKeepsChannelSellerName(t *testing.T) {
	p, err := domain.NewBusinessPartner(
		"p1", domain.RoleCustomer, "Acme Ltd.",
		"", "", "", "", "", "",
		"Acme Mağaza",
	)
	if err != nil {
		t.Fatalf("iş ortağı oluşturulamadı: %v", err)
	}
	if p.ChannelSellerName() != "Acme Mağaza" {
		t.Errorf("kanal satıcı adı taşınmadı: %q", p.ChannelSellerName())
	}
}

func TestChannelSellerNameCanBeEmpty(t *testing.T) {
	// Kanalda mağazası olmayan ya da adı sonradan girilecek iş ortağı.
	p, err := domain.NewBusinessPartner(
		"p1", domain.RoleCustomer, "Acme Ltd.",
		"", "", "", "", "", "",
		"",
	)
	if err != nil {
		t.Fatalf("boş kanal satıcı adı reddedildi: %v", err)
	}
	if p.ChannelSellerName() != "" {
		t.Errorf("boş ad boş kalmalı: %q", p.ChannelSellerName())
	}
}

func TestChannelSellerNameCanBeUpdatedAndCleared(t *testing.T) {
	p, _ := domain.NewBusinessPartner(
		"p1", domain.RoleCustomer, "Acme Ltd.",
		"", "", "", "", "", "",
		"Eski Mağaza",
	)

	if err := p.Update("Acme Ltd.", "", "", "", "", "", "",
		"Yeni Mağaza"); err != nil {
		t.Fatalf("güncelleme başarısız: %v", err)
	}
	if p.ChannelSellerName() != "Yeni Mağaza" {
		t.Errorf("ad güncellenmedi: %q", p.ChannelSellerName())
	}

	// Kullanıcı adı silebilir; boşaltma geçerli bir güncelleme.
	if err := p.Update("Acme Ltd.", "", "", "", "", "", "", ""); err != nil {
		t.Fatalf("ad boşaltılamadı: %v", err)
	}
	if p.ChannelSellerName() != "" {
		t.Errorf("ad boşaltılmadı: %q", p.ChannelSellerName())
	}
}

func TestRehydrateChannelSellerName(t *testing.T) {
	p := domain.RehydrateBusinessPartner(
		"p1", domain.RoleCustomer, "Acme",
		"", "", "", "", "", "",
		true, "Acme Mağaza",
	)
	if p.ChannelSellerName() != "Acme Mağaza" {
		t.Errorf("veritabanından okunan ad taşınmadı: %q", p.ChannelSellerName())
	}
}

func TestRehydrateBusinessPartner(t *testing.T) {
	p := domain.RehydrateBusinessPartner(
		"p1", domain.RoleCustomer, "Acme",
		"İstanbul VD", "111",
		"Ali", "555", "a@b.com", "Adres",
		false, "",
	)
	if p.IsActive() {
		t.Error("pasif kayıt aktif yüklendi")
	}
	if p.ContactName() != "Ali" {
		t.Error("yetkili kişi yüklenmedi")
	}
}

// ROL:     DRIVEN ADAPTER
//          Infrastructure repository entegrasyon testleri. Gerçek PostgreSQL'e
//          karşı koşar (testcontainers); ADR-0029, 3. seviye.
// KALIP:   -

package infrastructure_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"fullentegre/modules/partners"
	"fullentegre/modules/partners/internal/domain"
	"fullentegre/modules/partners/internal/infrastructure"
	"fullentegre/pkg/apperr"
	"fullentegre/pkg/testdb"
)

const (
	testPID1 = "00000000-0000-0000-0000-000000000001"
	testPID2 = "00000000-0000-0000-0000-000000000002"
	testPID3 = "00000000-0000-0000-0000-000000000003"
)

func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	return testdb.Start(t, partners.Migrations()).Pool
}

func TestCreateAndFindBusinessPartner(t *testing.T) {
	p := testPool(t)
	repo := infrastructure.NewBusinessPartnerRepo(p)
	ctx := context.Background()

	partner, _ := domain.NewBusinessPartner(
		domain.BusinessPartnerID(testPID1), domain.RoleCustomer, "Acme Ltd.",
		"İstanbul VD", "1234567890",
		"Ali Veli", "5551234567", "ali@acme.com", "İstanbul",
		"",
	)

	if err := repo.Create(ctx, partner); err != nil {
		t.Fatalf("oluşturulamadı: %v", err)
	}

	found, err := repo.FindByID(ctx, domain.BusinessPartnerID(testPID1))
	if err != nil {
		t.Fatalf("bulunamadı: %v", err)
	}
	if found.Title() != "Acme Ltd." {
		t.Errorf("unvan yanlış: %s", found.Title())
	}
	if found.ContactName() != "Ali Veli" {
		t.Errorf("yetkili kişi yanlış: %s", found.ContactName())
	}
}

func TestFindOwnerAndRejectSecondOwner(t *testing.T) {
	p := testPool(t)
	repo := infrastructure.NewBusinessPartnerRepo(p)
	ctx := context.Background()

	owner, _ := domain.NewBusinessPartner(
		domain.BusinessPartnerID(testPID1), domain.RoleOwner, "Firma A.Ş.",
		"Ankara VD", "9876543210", "", "", "", "",
		"",
	)
	if err := repo.Create(ctx, owner); err != nil {
		t.Fatalf("sahip oluşturulamadı: %v", err)
	}

	found, err := repo.FindOwner(ctx)
	if err != nil {
		t.Fatalf("sahip bulunamadı: %v", err)
	}
	if !found.Role().IsOwner() {
		t.Error("bulunan iş ortağı owner değil")
	}

	owner2, _ := domain.NewBusinessPartner(
		domain.BusinessPartnerID(testPID2), domain.RoleOwner, "İkinci Firma",
		"", "", "", "", "", "",
		"",
	)
	err = repo.Create(ctx, owner2)
	if !apperr.IsConflict(err) {
		t.Errorf("ikinci sahip için Conflict beklendi, aldık: %v", err)
	}
}

func TestFindByIDReturnsNotFound(t *testing.T) {
	p := testPool(t)
	repo := infrastructure.NewBusinessPartnerRepo(p)
	ctx := context.Background()

	_, err := repo.FindByID(ctx, domain.BusinessPartnerID("yok-boyle-bir-id"))
	if !apperr.IsNotFound(err) {
		t.Errorf("bulunmayan iş ortağında NotFound beklendi, aldık: %v", err)
	}
}

func TestUpdateBusinessPartner(t *testing.T) {
	p := testPool(t)
	repo := infrastructure.NewBusinessPartnerRepo(p)
	ctx := context.Background()

	partner, _ := domain.NewBusinessPartner(
		domain.BusinessPartnerID(testPID1), domain.RoleCustomer, "Eski Unvan",
		"", "", "", "", "", "",
		"",
	)
	_ = repo.Create(ctx, partner)

	_ = partner.Update("Yeni Unvan", "İstanbul VD", "111", "Veli", "555", "v@x.com", "Adres", "")
	if err := repo.Update(ctx, partner); err != nil {
		t.Fatalf("güncellenemedi: %v", err)
	}

	found, _ := repo.FindByID(ctx, domain.BusinessPartnerID(testPID1))
	if found.Title() != "Yeni Unvan" {
		t.Errorf("unvan güncellenmedi: %s", found.Title())
	}
}

func TestTaxNumberIsUnique(t *testing.T) {
	p := testPool(t)
	repo := infrastructure.NewBusinessPartnerRepo(p)
	ctx := context.Background()

	t1, _ := domain.NewBusinessPartner(
		domain.BusinessPartnerID(testPID1), domain.RoleCustomer, "Müşteri A",
		"", "222", "", "", "", "",
		"",
	)
	_ = repo.Create(ctx, t1)

	t2, _ := domain.NewBusinessPartner(
		domain.BusinessPartnerID(testPID2), domain.RoleCustomer, "Müşteri B",
		"", "222", "", "", "", "",
		"",
	)
	err := repo.Create(ctx, t2)
	if !apperr.IsConflict(err) {
		t.Errorf("aynı vergi no'da Conflict beklendi, aldık: %v", err)
	}
}

func TestExistsByTaxNumber(t *testing.T) {
	p := testPool(t)
	repo := infrastructure.NewBusinessPartnerRepo(p)
	ctx := context.Background()

	t1, _ := domain.NewBusinessPartner(
		domain.BusinessPartnerID(testPID1), domain.RoleCustomer, "Müşteri",
		"", "333", "", "", "", "",
		"",
	)
	_ = repo.Create(ctx, t1)

	exists, err := repo.ExistsByTaxNumber(ctx, "333")
	if err != nil {
		t.Fatalf("sorgu hatası: %v", err)
	}
	if !exists {
		t.Error("mevcut vergi no bulunamadı")
	}

	exists2, _ := repo.ExistsByTaxNumber(ctx, "999")
	if exists2 {
		t.Error("olmayan vergi no mevcut görünüyor")
	}
}

func TestChannelSellerNameIsWrittenAndRead(t *testing.T) {
	p := testPool(t)
	repo := infrastructure.NewBusinessPartnerRepo(p)
	ctx := context.Background()

	partner, _ := domain.NewBusinessPartner(
		domain.BusinessPartnerID(testPID1), domain.RoleCustomer, "Acme Ltd.",
		"", "", "", "", "", "",
		"Acme Mağaza",
	)
	if err := repo.Create(ctx, partner); err != nil {
		t.Fatalf("oluşturulamadı: %v", err)
	}

	found, err := repo.FindByID(ctx, domain.BusinessPartnerID(testPID1))
	if err != nil {
		t.Fatalf("bulunamadı: %v", err)
	}
	if found.ChannelSellerName() != "Acme Mağaza" {
		t.Errorf("kanal satıcı adı okunamadı: %q", found.ChannelSellerName())
	}

	// Liste sorgusu da aynı kolonu okuyor.
	list, err := repo.List(ctx, domain.RoleCustomer)
	if err != nil {
		t.Fatalf("listelenemedi: %v", err)
	}
	if len(list) != 1 || list[0].ChannelSellerName() != "Acme Mağaza" {
		t.Error("liste sorgusunda kanal satıcı adı dönmedi")
	}
}

// Senaryo: boş dize veritabanına NULL olarak yazılıyor. Boş dize yazılsaydı
// ikinci boş kayıt benzersiz indekse çarpardı.
func TestEmptyChannelSellerNameStoredAsNull(t *testing.T) {
	p := testPool(t)
	repo := infrastructure.NewBusinessPartnerRepo(p)
	ctx := context.Background()

	p1, _ := domain.NewBusinessPartner(
		domain.BusinessPartnerID(testPID1), domain.RoleCustomer, "Müşteri A",
		"", "", "", "", "", "", "",
	)
	p2, _ := domain.NewBusinessPartner(
		domain.BusinessPartnerID(testPID2), domain.RoleCustomer, "Müşteri B",
		"", "", "", "", "", "", "",
	)
	if err := repo.Create(ctx, p1); err != nil {
		t.Fatalf("ilk kayıt oluşturulamadı: %v", err)
	}
	if err := repo.Create(ctx, p2); err != nil {
		t.Fatalf("ikinci boş ad reddedildi: %v", err)
	}

	var isNull bool
	err := p.QueryRow(ctx, `
		SELECT channel_seller_name IS NULL
		  FROM partners.business_partners WHERE id = $1`, testPID1).Scan(&isNull)
	if err != nil {
		t.Fatalf("kolon sorgulanamadı: %v", err)
	}
	if !isNull {
		t.Error("boş dize NULL olarak yazılmadı")
	}

	// Okurken boş dize olarak geri gelmeli; NULL üst katmana sızmamalı.
	found, _ := repo.FindByID(ctx, domain.BusinessPartnerID(testPID1))
	if found.ChannelSellerName() != "" {
		t.Errorf("NULL boş dize olarak okunmadı: %q", found.ChannelSellerName())
	}
}

// Senaryo: güncellemede alan boşaltılıyor. Dolu bir ad NULL'a dönebilmeli.
func TestChannelSellerNameCanBeCleared(t *testing.T) {
	p := testPool(t)
	repo := infrastructure.NewBusinessPartnerRepo(p)
	ctx := context.Background()

	partner, _ := domain.NewBusinessPartner(
		domain.BusinessPartnerID(testPID1), domain.RoleCustomer, "Acme",
		"", "", "", "", "", "",
		"Acme Mağaza",
	)
	_ = repo.Create(ctx, partner)

	_ = partner.Update("Acme", "", "", "", "", "", "", "")
	if err := repo.Update(ctx, partner); err != nil {
		t.Fatalf("güncellenemedi: %v", err)
	}

	found, _ := repo.FindByID(ctx, domain.BusinessPartnerID(testPID1))
	if found.ChannelSellerName() != "" {
		t.Errorf("ad boşaltılmadı: %q", found.ChannelSellerName())
	}
}

func TestExistsByChannelSellerName(t *testing.T) {
	p := testPool(t)
	repo := infrastructure.NewBusinessPartnerRepo(p)
	ctx := context.Background()

	partner, _ := domain.NewBusinessPartner(
		domain.BusinessPartnerID(testPID1), domain.RoleCustomer, "Acme",
		"", "", "", "", "", "",
		"Acme Mağaza",
	)
	_ = repo.Create(ctx, partner)

	// Başka bir kayıt aynı adı alamaz.
	exists, err := repo.ExistsByChannelSellerName(ctx, "Acme Mağaza", "")
	if err != nil {
		t.Fatalf("sorgu hatası: %v", err)
	}
	if !exists {
		t.Error("mevcut ad bulunamadı")
	}

	// Kayıt kendi adını sorduğunda çakışma sayılmamalı: kullanıcı adres
	// düzeltirken adı aynı bırakıyor.
	own, err := repo.ExistsByChannelSellerName(ctx, "Acme Mağaza",
		domain.BusinessPartnerID(testPID1))
	if err != nil {
		t.Fatalf("sorgu hatası: %v", err)
	}
	if own {
		t.Error("kayıt kendi adını çakışma olarak gördü")
	}

	// Kullanılmayan ad serbest.
	free, _ := repo.ExistsByChannelSellerName(ctx, "Başka Mağaza", "")
	if free {
		t.Error("kullanılmayan ad mevcut görünüyor")
	}

	// Boş ad hiçbir zaman çakışmaz.
	empty, _ := repo.ExistsByChannelSellerName(ctx, "", "")
	if empty {
		t.Error("boş ad çakışma olarak döndü")
	}
}

// Senaryo: handler kontrolü atlanırsa veritabanı indeksi ikinci savunma hattı
// olarak çakışmayı Conflict'e çeviriyor.
func TestDuplicateChannelSellerNameConflicts(t *testing.T) {
	p := testPool(t)
	repo := infrastructure.NewBusinessPartnerRepo(p)
	ctx := context.Background()

	p1, _ := domain.NewBusinessPartner(
		domain.BusinessPartnerID(testPID1), domain.RoleCustomer, "Müşteri A",
		"", "", "", "", "", "",
		"Acme Mağaza",
	)
	_ = repo.Create(ctx, p1)

	p2, _ := domain.NewBusinessPartner(
		domain.BusinessPartnerID(testPID2), domain.RoleCustomer, "Müşteri B",
		"", "", "", "", "", "",
		"Acme Mağaza",
	)
	err := repo.Create(ctx, p2)
	if !apperr.IsConflict(err) {
		t.Errorf("aynı kanal satıcı adında Conflict beklendi, aldık: %v", err)
	}
}

func TestListFiltersByRole(t *testing.T) {
	p := testPool(t)
	repo := infrastructure.NewBusinessPartnerRepo(p)
	ctx := context.Background()

	owner, _ := domain.NewBusinessPartner(domain.BusinessPartnerID(testPID1), domain.RoleOwner, "Firma", "", "", "", "", "", "", "")
	c1, _ := domain.NewBusinessPartner(domain.BusinessPartnerID(testPID2), domain.RoleCustomer, "Müşteri A", "", "", "", "", "", "", "")
	c2, _ := domain.NewBusinessPartner(domain.BusinessPartnerID(testPID3), domain.RoleCustomer, "Müşteri B", "", "", "", "", "", "", "")
	_ = repo.Create(ctx, owner)
	_ = repo.Create(ctx, c1)
	_ = repo.Create(ctx, c2)

	customers, err := repo.List(ctx, domain.RoleCustomer)
	if err != nil {
		t.Fatalf("listelenemedi: %v", err)
	}
	if len(customers) != 2 {
		t.Errorf("2 müşteri beklenirken %d döndü", len(customers))
	}
}

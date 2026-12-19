// ROL:     DRIVEN ADAPTER
//          Infrastructure repository entegrasyon testleri. Gerçek PostgreSQL'e
//          karşı koşar (testcontainers); ADR-0029, 3. seviye.
// KALIP:   -

package infrastructure_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"fullentegre/modules/account"
	"fullentegre/modules/account/internal/domain"
	"fullentegre/modules/account/internal/infrastructure"
	"fullentegre/pkg/apperr"
	"fullentegre/pkg/testdb"
)

const (
	testCID1 = "00000000-0000-0000-0000-000000000001"
	testCID2 = "00000000-0000-0000-0000-000000000002"
	testPID  = "00000000-0000-0000-0000-000000000099"
	otherPID = "00000000-0000-0000-0000-000000000098"
)

func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	return testdb.Start(t, account.Migrations()).Pool
}

func TestCreateAndFindConnection(t *testing.T) {
	p := testPool(t)
	repo := infrastructure.NewConnectionRepo(p)
	ctx := context.Background()

	conn := domain.RehydrateConnection(
		domain.ConnectionID(testCID1), testPID,
		domain.PlatformTrendyol, []byte("encrypted-creds"),
		domain.StatusUntested,
	)
	if err := repo.Create(ctx, conn); err != nil {
		t.Fatalf("oluşturulamadı: %v", err)
	}

	found, err := repo.FindByID(ctx, domain.ConnectionID(testCID1), testPID)
	if err != nil {
		t.Fatalf("bulunamadı: %v", err)
	}
	if found.Platform() != domain.PlatformTrendyol {
		t.Errorf("platform yanlış: %s", found.Platform())
	}
	if string(found.Credentials()) != "encrypted-creds" {
		t.Error("credentials yanlış")
	}
}

func TestBusinessPartnerAndPlatformIsUnique(t *testing.T) {
	p := testPool(t)
	repo := infrastructure.NewConnectionRepo(p)
	ctx := context.Background()

	c1 := domain.RehydrateConnection(
		domain.ConnectionID(testCID1), testPID,
		domain.PlatformN11, []byte("creds1"), domain.StatusUntested,
	)
	_ = repo.Create(ctx, c1)

	c2 := domain.RehydrateConnection(
		domain.ConnectionID(testCID2), testPID,
		domain.PlatformN11, []byte("creds2"), domain.StatusUntested,
	)
	err := repo.Create(ctx, c2)
	if !apperr.IsConflict(err) {
		t.Errorf("aynı iş ortağı×platform'da Conflict beklendi, aldık: %v", err)
	}
}

func TestFindMissingConnectionReturnsNotFound(t *testing.T) {
	p := testPool(t)
	repo := infrastructure.NewConnectionRepo(p)
	ctx := context.Background()

	_, err := repo.FindByID(ctx, domain.ConnectionID("yok"), testPID)
	if !apperr.IsNotFound(err) {
		t.Errorf("bulunmayan bağlantıda NotFound beklendi, aldık: %v", err)
	}
}

func TestUpdateStoredConnection(t *testing.T) {
	p := testPool(t)
	repo := infrastructure.NewConnectionRepo(p)
	ctx := context.Background()

	conn := domain.RehydrateConnection(
		domain.ConnectionID(testCID1), testPID,
		domain.PlatformPazarama, []byte("old"), domain.StatusUntested,
	)
	_ = repo.Create(ctx, conn)

	_ = conn.UpdateCredentials([]byte("new"))
	conn.MarkOK()
	if err := repo.Update(ctx, conn); err != nil {
		t.Fatalf("güncellenemedi: %v", err)
	}

	found, _ := repo.FindByID(ctx, domain.ConnectionID(testCID1), testPID)
	if string(found.Credentials()) != "new" {
		t.Error("credentials güncellenmedi")
	}
	if found.Status() != domain.StatusOK {
		t.Errorf("status güncellenmedi: %s", found.Status())
	}
}

func TestDeleteStoredConnection(t *testing.T) {
	p := testPool(t)
	repo := infrastructure.NewConnectionRepo(p)
	ctx := context.Background()

	conn := domain.RehydrateConnection(
		domain.ConnectionID(testCID1), testPID,
		domain.PlatformKargonomi, []byte("x"), domain.StatusUntested,
	)
	_ = repo.Create(ctx, conn)

	if err := repo.Delete(ctx, domain.ConnectionID(testCID1), testPID); err != nil {
		t.Fatalf("silinemedi: %v", err)
	}

	_, err := repo.FindByID(ctx, domain.ConnectionID(testCID1), testPID)
	if !apperr.IsNotFound(err) {
		t.Error("silinen bağlantı hâlâ bulunuyor")
	}
}

func TestListStoredConnectionsByBusinessPartner(t *testing.T) {
	p := testPool(t)
	repo := infrastructure.NewConnectionRepo(p)
	ctx := context.Background()

	c1 := domain.RehydrateConnection(
		domain.ConnectionID(testCID1), testPID,
		domain.PlatformTrendyol, []byte("a"), domain.StatusUntested,
	)
	c2 := domain.RehydrateConnection(
		domain.ConnectionID(testCID2), testPID,
		domain.PlatformHepsiburada, []byte("b"), domain.StatusUntested,
	)
	_ = repo.Create(ctx, c1)
	_ = repo.Create(ctx, c2)

	list, err := repo.FindByBusinessPartnerID(ctx, testPID)
	if err != nil {
		t.Fatalf("listelenemedi: %v", err)
	}
	if len(list) != 2 {
		t.Errorf("2 bağlantı beklenirken %d döndü", len(list))
	}
}

// Kayıt sahipliği (ADR-0036 kural 10): kimlik doğru ama iş ortağı farklıysa
// bulma, güncelleme ve silme NotFound döner; kayıt yerinde kalır.
func TestConnectionQueriesRequireOwner(t *testing.T) {
	p := testPool(t)
	repo := infrastructure.NewConnectionRepo(p)
	ctx := context.Background()

	conn := domain.RehydrateConnection(
		domain.ConnectionID(testCID1), testPID,
		domain.PlatformTrendyol, []byte("creds"), domain.StatusUntested,
	)
	if err := repo.Create(ctx, conn); err != nil {
		t.Fatalf("oluşturulamadı: %v", err)
	}

	if _, err := repo.FindByID(ctx, domain.ConnectionID(testCID1), otherPID); !apperr.IsNotFound(err) {
		t.Errorf("başka iş ortağıyla bulma NotFound olmalı: %v", err)
	}

	forged := domain.RehydrateConnection(
		domain.ConnectionID(testCID1), otherPID,
		domain.PlatformTrendyol, []byte("ele-gecirildi"), domain.StatusOK,
	)
	if err := repo.Update(ctx, forged); !apperr.IsNotFound(err) {
		t.Errorf("başka iş ortağıyla güncelleme NotFound olmalı: %v", err)
	}
	if err := repo.Delete(ctx, domain.ConnectionID(testCID1), otherPID); !apperr.IsNotFound(err) {
		t.Errorf("başka iş ortağıyla silme NotFound olmalı: %v", err)
	}

	found, err := repo.FindByID(ctx, domain.ConnectionID(testCID1), testPID)
	if err != nil {
		t.Fatalf("kayıt yerinde kalmalı: %v", err)
	}
	if string(found.Credentials()) != "creds" || found.Status() != domain.StatusUntested {
		t.Error("kayıt başka iş ortağı tarafından değiştirildi")
	}

	if _, err := repo.FindByID(ctx, domain.ConnectionID(testCID1), "uuid-degil"); !apperr.IsNotFound(err) {
		t.Errorf("geçersiz iş ortağı kimliği NotFound olmalı: %v", err)
	}
}

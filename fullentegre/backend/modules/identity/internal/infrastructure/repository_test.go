// ROL:     DRIVEN ADAPTER
//          Infrastructure repository entegrasyon testleri. Gerçek PostgreSQL'e
//          karşı koşar (testcontainers); ADR-0029, 3. seviye.
// KALIP:   -

package infrastructure_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"fullentegre/modules/identity"
	"fullentegre/modules/identity/internal/application"
	"fullentegre/modules/identity/internal/domain"
	"fullentegre/modules/identity/internal/infrastructure"
	"fullentegre/pkg/apperr"
	"fullentegre/pkg/testdb"
)

const (
	testUID1 = "00000000-0000-0000-0000-000000000001"
	testUID2 = "00000000-0000-0000-0000-000000000002"
)

func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	return testdb.Start(t, identity.Migrations()).Pool
}

// --- UserRepo testleri ---

func TestCreateAndFindUser(t *testing.T) {
	p := testPool(t)
	repo := infrastructure.NewUserRepo(p)

	u, _ := domain.NewUser(domain.UserID(testUID1), "Ali", "Yılmaz", domain.RoleWarehouse)
	cred := application.Credential{Salt: []byte("tuz"), Hash: []byte("ozut"), Iterations: 1}
	perms := []domain.Permission{domain.PanelCatalog, domain.PanelListings}

	ctx := context.Background()
	if err := repo.Create(ctx, u, cred, perms); err != nil {
		t.Fatalf("oluşturulamadı: %v", err)
	}

	// Ad-soyad ile bul.
	row, err := repo.FindByName(ctx, "Ali", "Yılmaz")
	if err != nil {
		t.Fatalf("bulunamadı: %v", err)
	}
	if row.User.FirstName() != "Ali" || row.User.LastName() != "Yılmaz" {
		t.Error("ad-soyad yanlış")
	}
	if row.User.Role() != domain.RoleWarehouse {
		t.Errorf("rol yanlış: %s", row.User.Role())
	}
	if len(row.Permissions) != 2 {
		t.Errorf("izin sayısı yanlış: %d", len(row.Permissions))
	}
	if len(row.Credential.Salt) == 0 || len(row.Credential.Hash) == 0 {
		t.Error("credential boş")
	}

	// ID ile bul.
	row2, err := repo.FindByID(ctx, domain.UserID(testUID1))
	if err != nil {
		t.Fatalf("ID ile bulunamadı: %v", err)
	}
	if string(row2.User.ID()) != testUID1 {
		t.Error("ID yanlış")
	}
}

func TestDuplicateUserConflict(t *testing.T) {
	p := testPool(t)
	repo := infrastructure.NewUserRepo(p)
	ctx := context.Background()

	u1, _ := domain.NewUser(domain.UserID(testUID1), "Ali", "Yılmaz", domain.RoleWarehouse)
	cred := application.Credential{Salt: []byte("t"), Hash: []byte("h"), Iterations: 1}
	_ = repo.Create(ctx, u1, cred, nil)

	u2, _ := domain.NewUser(domain.UserID(testUID2), "Ali", "Yılmaz", domain.RoleManager)
	err := repo.Create(ctx, u2, cred, nil)
	if !apperr.IsConflict(err) {
		t.Errorf("benzersizlik ihlalinde Conflict beklendi, aldık: %v", err)
	}
}

func TestFindMissingUserReturnsNotFound(t *testing.T) {
	p := testPool(t)
	repo := infrastructure.NewUserRepo(p)
	ctx := context.Background()

	_, err := repo.FindByName(ctx, "Yok", "Adam")
	if !apperr.IsNotFound(err) {
		t.Errorf("bulunmayan kullanıcıda NotFound beklendi, aldık: %v", err)
	}
}

func TestUpdateUser(t *testing.T) {
	p := testPool(t)
	repo := infrastructure.NewUserRepo(p)
	ctx := context.Background()

	u, _ := domain.NewUser(domain.UserID(testUID1), "Ali", "Yılmaz", domain.RoleWarehouse)
	cred := application.Credential{Salt: []byte("t"), Hash: []byte("h"), Iterations: 1}
	_ = repo.Create(ctx, u, cred, nil)

	_ = u.ChangeRole(domain.RoleManager)
	if err := repo.Update(ctx, u, nil); err != nil {
		t.Fatalf("güncellenemedi: %v", err)
	}

	row, _ := repo.FindByID(ctx, domain.UserID(testUID1))
	if row.User.Role() != domain.RoleManager {
		t.Errorf("rol güncellenmedi: %s", row.User.Role())
	}
}

func TestUpdatePermissions(t *testing.T) {
	p := testPool(t)
	repo := infrastructure.NewUserRepo(p)
	ctx := context.Background()

	u, _ := domain.NewUser(domain.UserID(testUID1), "Ali", "Yılmaz", domain.RoleWarehouse)
	cred := application.Credential{Salt: []byte("t"), Hash: []byte("h"), Iterations: 1}
	_ = repo.Create(ctx, u, cred, []domain.Permission{domain.PanelCatalog})

	// Rol ve izinler aynı çağrıda, tek işlemde yazılır.
	_ = u.ChangeRole(domain.RoleManager)
	newPerms := []domain.Permission{domain.PanelOrders, domain.PanelPartners}
	if err := repo.Update(ctx, u, newPerms); err != nil {
		t.Fatalf("izinler güncellenemedi: %v", err)
	}

	row, _ := repo.FindByID(ctx, domain.UserID(testUID1))
	if len(row.Permissions) != 2 {
		t.Errorf("izin sayısı yanlış: %d", len(row.Permissions))
	}
	if row.User.Role() != domain.RoleManager {
		t.Errorf("rol güncellenmedi: %s", row.User.Role())
	}
}

// İzin yazımı düşerse (tekrar eden anahtar, birincil anahtar ihlali) rol
// değişikliği de geri alınmalı: ikisi tek işlem.
func TestUpdateIsAtomic(t *testing.T) {
	p := testPool(t)
	repo := infrastructure.NewUserRepo(p)
	ctx := context.Background()

	u, _ := domain.NewUser(domain.UserID(testUID1), "Ali", "Yılmaz", domain.RoleWarehouse)
	cred := application.Credential{Salt: []byte("t"), Hash: []byte("h"), Iterations: 1}
	_ = repo.Create(ctx, u, cred, []domain.Permission{domain.PanelCatalog})

	_ = u.ChangeRole(domain.RoleManager)
	dup := []domain.Permission{domain.PanelOrders, domain.PanelOrders}
	if err := repo.Update(ctx, u, dup); err == nil {
		t.Fatal("tekrar eden izin hata vermeliydi")
	}

	row, _ := repo.FindByID(ctx, domain.UserID(testUID1))
	if row.User.Role() != domain.RoleWarehouse {
		t.Errorf("izin yazımı düştüğü hâlde rol değişti: %s", row.User.Role())
	}
	if len(row.Permissions) != 1 || row.Permissions[0] != domain.PanelCatalog {
		t.Errorf("izinler değişmemeliydi: %v", row.Permissions)
	}
}

func TestListUsers(t *testing.T) {
	p := testPool(t)
	repo := infrastructure.NewUserRepo(p)
	ctx := context.Background()

	cred := application.Credential{Salt: []byte("t"), Hash: []byte("h"), Iterations: 1}
	u1, _ := domain.NewUser(domain.UserID(testUID1), "Ali", "Yılmaz", domain.RoleWarehouse)
	u2, _ := domain.NewUser(domain.UserID(testUID2), "Veli", "Kara", domain.RoleManager)
	_ = repo.Create(ctx, u1, cred, nil)
	_ = repo.Create(ctx, u2, cred, nil)

	list, err := repo.List(ctx)
	if err != nil {
		t.Fatalf("listelenemedi: %v", err)
	}
	if len(list) != 2 {
		t.Errorf("liste uzunluğu yanlış: %d", len(list))
	}
}

// --- RevokedTokenRepo testleri ---

func TestRevokeAndCheckToken(t *testing.T) {
	p := testPool(t)
	repo := infrastructure.NewRevokedTokenRepo(p)
	ctx := context.Background()

	jti := "test-jti-1"
	exp := time.Now().Add(time.Hour)

	if err := repo.Revoke(ctx, jti, exp); err != nil {
		t.Fatalf("iptal yazılamadı: %v", err)
	}

	revoked, err := repo.IsRevoked(ctx, jti)
	if err != nil {
		t.Fatalf("iptal sorgulanamadı: %v", err)
	}
	if !revoked {
		t.Error("iptal edilmiş jeton bulunamadı")
	}

	revoked2, _ := repo.IsRevoked(ctx, "baska-jti")
	if revoked2 {
		t.Error("iptal edilmemiş jeton iptal görünüyor")
	}
}

// Consume yalnız ilk çağrıda true döner: refresh jetonunun tekrar kullanımı
// buradan yakalanır.
func TestConsumeTokenOnlyOnce(t *testing.T) {
	p := testPool(t)
	repo := infrastructure.NewRevokedTokenRepo(p)
	ctx := context.Background()
	exp := time.Now().Add(time.Hour)

	first, err := repo.Consume(ctx, "refresh-jti", exp)
	if err != nil || !first {
		t.Fatalf("ilk tüketim true dönmeliydi: %v %v", first, err)
	}
	again, err := repo.Consume(ctx, "refresh-jti", exp)
	if err != nil || again {
		t.Errorf("ikinci tüketim false dönmeliydi: %v %v", again, err)
	}
}

func TestDeleteExpiredRevocations(t *testing.T) {
	p := testPool(t)
	repo := infrastructure.NewRevokedTokenRepo(p)
	ctx := context.Background()

	// Süresi geçmiş bir iptal yaz.
	_ = repo.Revoke(ctx, "eski-jti", time.Now().Add(-time.Hour))
	// Süresi geçmemiş bir iptal yaz.
	_ = repo.Revoke(ctx, "yeni-jti", time.Now().Add(time.Hour))

	deleted, err := repo.DeleteExpired(ctx)
	if err != nil {
		t.Fatalf("temizlik başarısız: %v", err)
	}
	if deleted != 1 {
		t.Errorf("1 kayıt silinmeliydi, %d silindi", deleted)
	}

	// Yeni olan hâlâ duruyor olmalı.
	revoked, _ := repo.IsRevoked(ctx, "yeni-jti")
	if !revoked {
		t.Error("süresi dolmamış iptal silindi")
	}
}

// --- LoginAttemptRepo testleri ---

func TestRecordAndCountLoginAttempts(t *testing.T) {
	p := testPool(t)
	repo := infrastructure.NewLoginAttemptRepo(p)
	ctx := context.Background()

	const ip = "10.0.0.1"
	since := time.Now().Add(-time.Minute)

	// 3 başarısız deneme yaz.
	_ = repo.Record(ctx, "Ali", "Yılmaz", ip, false)
	_ = repo.Record(ctx, "Ali", "Yılmaz", ip, false)
	_ = repo.Record(ctx, "Ali", "Yılmaz", ip, false)

	fails, err := repo.RecentFailures(ctx, "Ali", "Yılmaz", ip, since)
	if err != nil {
		t.Fatalf("sayılamadı: %v", err)
	}
	if fails != 3 {
		t.Errorf("3 başarısız beklendi, %d bulundu", fails)
	}

	// Başka bir IP'den yapılan denemeler bu çiftin sayacına girmez.
	other, _ := repo.RecentFailures(ctx, "Ali", "Yılmaz", "10.0.0.2", since)
	if other != 0 {
		t.Errorf("başka IP için 0 beklendi, %d bulundu", other)
	}

	// Başarılı giriş sayacı sıfırlar; sonrasındaki başarısızlar yeniden sayılır.
	_ = repo.Record(ctx, "Ali", "Yılmaz", ip, true)
	afterSuccess, _ := repo.RecentFailures(ctx, "Ali", "Yılmaz", ip, since)
	if afterSuccess != 0 {
		t.Errorf("başarılı girişten sonra 0 beklendi, %d bulundu", afterSuccess)
	}
	_ = repo.Record(ctx, "Ali", "Yılmaz", ip, false)
	afterNewFail, _ := repo.RecentFailures(ctx, "Ali", "Yılmaz", ip, since)
	if afterNewFail != 1 {
		t.Errorf("yeni başarısızlıktan sonra 1 beklendi, %d bulundu", afterNewFail)
	}
}

// --- ActivityLogRepo testleri ---

func TestLogAndListActivity(t *testing.T) {
	p := testPool(t)

	// Etkinlik kaydında actor_id FK ile users'a bağlı; önce bir kullanıcı oluştur.
	userRepo := infrastructure.NewUserRepo(p)
	u, _ := domain.NewUser(domain.UserID(testUID1), "Ali", "Yılmaz", domain.RoleAdmin)
	cred := application.Credential{Salt: []byte("t"), Hash: []byte("h"), Iterations: 1}
	if err := userRepo.Create(context.Background(), u, cred, nil); err != nil {
		t.Fatalf("kullanıcı oluşturulamadı: %v", err)
	}

	logRepo := infrastructure.NewActivityLogRepo(p)
	ctx := context.Background()

	uid := domain.UserID(testUID1)
	if err := logRepo.Log(ctx, &uid, "login.success", "Ali Yılmaz giriş yaptı"); err != nil {
		t.Fatalf("etkinlik 1 yazılamadı: %v", err)
	}
	if err := logRepo.Log(ctx, nil, "login.failed", "Bilinmeyen kişi giriş denedi"); err != nil {
		t.Fatalf("etkinlik 2 yazılamadı: %v", err)
	}

	entries, err := logRepo.List(ctx, 10, 0)
	if err != nil {
		t.Fatalf("listelenemedi: %v", err)
	}
	if len(entries) != 2 {
		t.Errorf("2 kayıt beklendi, %d bulundu", len(entries))
	}
}

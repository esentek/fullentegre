// ROL:     DRIVEN ADAPTER
//          identity şema adımlarını gerçek PostgreSQL'e karşı doğrular
//          (ADR-0029, 3. seviye). Yalnız testtir.
// KALIP:   -

package identity_test

import (
	"context"
	stdsql "database/sql"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	migratepg "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/jackc/pgx/v5/stdlib"

	"fullentegre/modules/identity"
	"fullentegre/pkg/testdb"
)

// TestKimlikMigrationUygulaniyor, şema adımları temiz bir veritabanına
// uygulandığında tabloların oluştuğunu ve kısıtların çalıştığını doğrular.
func TestKimlikMigrationUygulaniyor(t *testing.T) {
	ctx := context.Background()
	pool := testdb.Start(t, identity.Migrations())

	// Beş tablonun da oluştuğunu kontrol et.
	tablolar := []string{
		"identity.users",
		"identity.user_permissions",
		"identity.revoked_tokens",
		"identity.login_attempts",
		"identity.activity_log",
	}
	for _, tablo := range tablolar {
		var varMi bool
		err := pool.QueryRow(ctx,
			"SELECT to_regclass($1) IS NOT NULL", tablo).Scan(&varMi)
		if err != nil {
			t.Fatalf("%s kontrol edilemedi: %v", tablo, err)
		}
		if !varMi {
			t.Errorf("%s tablosu oluşmadı", tablo)
		}
	}

	// Benzersizlik kısıtı: aynı ad-soyad ikinci kez eklenememeli.
	ekle := `INSERT INTO identity.users
	    (id, first_name, last_name, salt, password_hash, iterations, role)
	    VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $6)`
	if _, err := pool.Exec(ctx, ekle,
		"Ahmet", "Yılmaz", []byte("tuz"), []byte("ozut"), 600000, "admin"); err != nil {
		t.Fatalf("ilk kullanıcı eklenemedi: %v", err)
	}
	if _, err := pool.Exec(ctx, ekle,
		"Ahmet", "Yılmaz", []byte("tuz2"), []byte("ozut2"), 600000, "depo"); err == nil {
		t.Error("aynı ad-soyadla ikinci kullanıcı eklenebildi; benzersizlik kısıtı çalışmıyor")
	}

	// Yabancı anahtar cascade: kullanıcı silinince izinleri de silinmeli.
	var userID string
	if err := pool.QueryRow(ctx,
		"SELECT id FROM identity.users WHERE first_name=$1 AND last_name=$2",
		"Ahmet", "Yılmaz").Scan(&userID); err != nil {
		t.Fatalf("kullanıcı id okunamadı: %v", err)
	}
	if _, err := pool.Exec(ctx,
		"INSERT INTO identity.user_permissions (user_id, permission_key) VALUES ($1, $2)",
		userID, "panel.siparisler"); err != nil {
		t.Fatalf("izin eklenemedi: %v", err)
	}
	if _, err := pool.Exec(ctx,
		"DELETE FROM identity.users WHERE id=$1", userID); err != nil {
		t.Fatalf("kullanıcı silinemedi: %v", err)
	}
	var kalanIzin int
	if err := pool.QueryRow(ctx,
		"SELECT count(*) FROM identity.user_permissions WHERE user_id=$1",
		userID).Scan(&kalanIzin); err != nil {
		t.Fatalf("kalan izin sayılamadı: %v", err)
	}
	if kalanIzin != 0 {
		t.Errorf("kullanıcı silindi ama %d izin kaldı; cascade çalışmıyor", kalanIzin)
	}
}

// TestKimlikMigrationGeriAlinabiliyor, down adımının up'ı temizce geri aldığını
// doğrular: up sonrası tablo var, down sonrası yok.
func TestKimlikMigrationGeriAlinabiliyor(t *testing.T) {
	ctx := context.Background()
	url := testdb.StartBlank(t)

	mig := migrateKur(t, url)

	// Up: tablolar oluşmalı.
	if err := mig.Up(); err != nil {
		t.Fatalf("up uygulanamadı: %v", err)
	}
	if !tabloVar(t, ctx, url, "identity.users") {
		t.Fatal("up sonrası identity.users yok")
	}

	// Down: tablolar silinmeli.
	if err := mig.Down(); err != nil {
		t.Fatalf("down uygulanamadı: %v", err)
	}
	if tabloVar(t, ctx, url, "identity.users") {
		t.Error("down sonrası identity.users hâlâ duruyor; geri alma eksik")
	}
}

// migrateKur, identity şema adımları için doğrudan bir migrate örneği kurar.
// migrate.go'daki sarmalayıcı yalnız up koşuyor; burada down'ı da sınamak için
// alt seviyeye iniyoruz (yalnız test).
func migrateKur(t *testing.T, url string) *migrate.Migrate {
	t.Helper()

	src, err := iofs.New(identity.Migrations().Files, ".")
	if err != nil {
		t.Fatalf("şema adımları okunamadı: %v", err)
	}

	db, err := stdsql.Open("pgx", url)
	if err != nil {
		t.Fatalf("veritabanı bağlantısı açılamadı: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	driver, err := migratepg.WithInstance(db, &migratepg.Config{
		MigrationsTable: "schema_migrations_identity",
	})
	if err != nil {
		t.Fatalf("sürüm tablosu kurulamadı: %v", err)
	}

	mig, err := migrate.NewWithInstance("iofs", src, "identity", driver)
	if err != nil {
		t.Fatalf("şema yöneticisi kurulamadı: %v", err)
	}
	return mig
}

// tabloVar, verilen tablonun veritabanında olup olmadığını döndürür.
func tabloVar(t *testing.T, ctx context.Context, url, tablo string) bool {
	t.Helper()

	db, err := stdsql.Open("pgx", url)
	if err != nil {
		t.Fatalf("veritabanı bağlantısı açılamadı: %v", err)
	}
	defer func() { _ = db.Close() }()

	var varMi bool
	if err := db.QueryRowContext(ctx,
		"SELECT to_regclass($1) IS NOT NULL", tablo).Scan(&varMi); err != nil {
		t.Fatalf("%s kontrol edilemedi: %v", tablo, err)
	}
	return varMi
}

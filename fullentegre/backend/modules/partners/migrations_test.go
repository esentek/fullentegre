// ROL:     DRIVEN ADAPTER
//          partners şema adımlarını gerçek PostgreSQL'e karşı doğrular
//          (ADR-0029, 3. seviye). Yalnız testtir.
// KALIP:   -

package partners_test

import (
	"context"
	stdsql "database/sql"
	"fmt"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	migratepg "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/jackc/pgx/v5/stdlib"

	"fullentegre/modules/partners"
	"fullentegre/pkg/testdb"
)

// TestChannelSellerNameColumnAndIndexAreCreated, 002'nin sonucunu doğrular:
// kolon eklenmiş ve üzerinde benzersiz indeks var.
func TestChannelSellerNameColumnAndIndexAreCreated(t *testing.T) {
	ctx := context.Background()
	pool := testdb.Start(t, partners.Migrations())

	var columnExists bool
	err := pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM information_schema.columns
			 WHERE table_schema = 'partners'
			   AND table_name   = 'business_partners'
			   AND column_name  = 'channel_seller_name')`).Scan(&columnExists)
	if err != nil {
		t.Fatalf("kolon sorgulanamadı: %v", err)
	}
	if !columnExists {
		t.Fatal("channel_seller_name kolonu oluşmadı")
	}

	// Kolon NULL kabul etmeli: alan boş bırakılabiliyor.
	var nullable string
	err = pool.QueryRow(ctx, `
		SELECT is_nullable FROM information_schema.columns
		 WHERE table_schema = 'partners'
		   AND table_name   = 'business_partners'
		   AND column_name  = 'channel_seller_name'`).Scan(&nullable)
	if err != nil {
		t.Fatalf("NULL kabulü sorgulanamadı: %v", err)
	}
	if nullable != "YES" {
		t.Errorf("kolon NULL kabul etmeli, is_nullable=%q", nullable)
	}

	var indexExists bool
	err = pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM pg_indexes
			 WHERE schemaname = 'partners'
			   AND tablename  = 'business_partners'
			   AND indexname  = 'uq_business_partners_channel_seller_name')`).
		Scan(&indexExists)
	if err != nil {
		t.Fatalf("indeks sorgulanamadı: %v", err)
	}
	if !indexExists {
		t.Error("benzersiz indeks oluşmadı")
	}
}

// Senaryo: iki kayıt da adı boş bırakabiliyor. Boş değer NULL olarak yazıldığı
// için benzersiz indeks bunları çakıştırmıyor — kuralın işleyişi buna dayanıyor.
func TestTwoNullsDoNotConflict(t *testing.T) {
	ctx := context.Background()
	pool := testdb.Start(t, partners.Migrations())

	const insert = `
		INSERT INTO partners.business_partners
			(id, role, title, channel_seller_name)
		VALUES ($1, 'customer', $2, NULL)`

	if _, err := pool.Exec(ctx, insert, partnerUUID(1), "Müşteri A"); err != nil {
		t.Fatalf("ilk kayıt yazılamadı: %v", err)
	}
	if _, err := pool.Exec(ctx, insert, partnerUUID(2), "Müşteri B"); err != nil {
		t.Errorf("ikinci NULL reddedildi; boş ad birden fazla kayıtta olabilmeli: %v", err)
	}
}

// Senaryo: aynı ad ikinci kez yazılamıyor. Handler'daki kontrol atlanırsa ya da
// iki istek aynı anda gelirse veritabanı ikinci savunma hattı olarak duruyor.
func TestSameChannelSellerNameConflicts(t *testing.T) {
	ctx := context.Background()
	pool := testdb.Start(t, partners.Migrations())

	const insert = `
		INSERT INTO partners.business_partners
			(id, role, title, channel_seller_name)
		VALUES ($1, 'customer', $2, $3)`

	if _, err := pool.Exec(ctx, insert, partnerUUID(1), "Müşteri A", "Acme Mağaza"); err != nil {
		t.Fatalf("ilk kayıt yazılamadı: %v", err)
	}
	if _, err := pool.Exec(ctx, insert, partnerUUID(2), "Müşteri B", "Acme Mağaza"); err == nil {
		t.Error("aynı ad ikinci kez kabul edildi; benzersiz indeks çalışmıyor")
	}
}

// TestPartnersMigrationsCanBeRolledBack, her adımın geri alınabildiğini
// doğrular. Geri alınamayan bir adım, hatalı bir sürümden dönüşü imkânsız
// kılar (ADR-0017).
func TestPartnersMigrationsCanBeRolledBack(t *testing.T) {
	url := testdb.StartBlank(t)

	db, err := stdsql.Open("pgx", url)
	if err != nil {
		t.Fatalf("veritabanı açılamadı: %v", err)
	}
	defer func() { _ = db.Close() }()

	driver, err := migratepg.WithInstance(db, &migratepg.Config{
		MigrationsTable: "schema_migrations_partners_test",
	})
	if err != nil {
		t.Fatalf("migrate sürücüsü kurulamadı: %v", err)
	}

	src, err := iofs.New(partners.Migrations().Files, ".")
	if err != nil {
		t.Fatalf("migration kaynağı okunamadı: %v", err)
	}

	m, err := migrate.NewWithInstance("iofs", src, "postgres", driver)
	if err != nil {
		t.Fatalf("migrate kurulamadı: %v", err)
	}

	if err := m.Up(); err != nil {
		t.Fatalf("ileri alınamadı: %v", err)
	}
	if err := m.Down(); err != nil {
		t.Fatalf("geri alınamadı: %v", err)
	}

	var exists bool
	if err := db.QueryRow(
		"SELECT to_regclass('partners.business_partners') IS NOT NULL").Scan(&exists); err != nil {
		t.Fatalf("tablo sorgulanamadı: %v", err)
	}
	if exists {
		t.Error("geri alma sonrası tablo hâlâ duruyor")
	}
}

// partnerUUID, testte okunabilir ve çakışmayan UUID üretir.
func partnerUUID(n int) string {
	return fmt.Sprintf("00000000-0000-0000-0000-%012d", n)
}

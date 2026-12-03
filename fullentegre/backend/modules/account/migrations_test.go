// ROL:     DRIVEN ADAPTER
//          account şema adımlarını gerçek PostgreSQL'e karşı doğrular
//          (ADR-0029, 3. seviye). Yalnız testtir.
// KALIP:   -

package account_test

import (
	"context"
	stdsql "database/sql"
	"fmt"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	migratepg "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/jackc/pgx/v5/stdlib"

	"fullentegre/modules/account"
	"fullentegre/pkg/testdb"
)

// TestAccountMigrationUygulaniyor, şema adımları temiz bir veritabanına
// uygulandığında tablonun beklenen hâlde oluştuğunu doğrular.
//
// Üç adım birlikte sınanıyor: 001 tabloyu kurar, 002 kolon adını
// business_partner_id'ye çeker, 003 durum kısıtını ekler. Tek tek değil
// topluca bakılıyor çünkü önemli olan son hâl.
func TestAccountMigrationUygulaniyor(t *testing.T) {
	ctx := context.Background()
	pool := testdb.Start(t, account.Migrations())

	var varMi bool
	if err := pool.QueryRow(ctx,
		"SELECT to_regclass($1) IS NOT NULL",
		"account.platform_connections").Scan(&varMi); err != nil {
		t.Fatalf("tablo sorgulanamadı: %v", err)
	}
	if !varMi {
		t.Fatal("account.platform_connections oluşmadı")
	}

	// 002'nin sonucu: kolon adı business_partner_id olmalı, party_id
	// kalmamalı.
	for kolon, beklenen := range map[string]bool{
		"business_partner_id": true,
		"party_id":            false,
	} {
		var kolonVar bool
		err := pool.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM information_schema.columns
				 WHERE table_schema = 'account'
				   AND table_name   = 'platform_connections'
				   AND column_name  = $1)`, kolon).Scan(&kolonVar)
		if err != nil {
			t.Fatalf("kolon sorgulanamadı: %v", err)
		}
		if kolonVar != beklenen {
			t.Errorf("%s kolonu için %v beklenir, %v geldi", kolon, beklenen, kolonVar)
		}
	}
}

// Senaryo: 003'ün eklediği durum kısıtı tanımsız bir değeri reddediyor.
// Kısıt olmazsa koddaki bir yazım hatası veritabanına çöp yazar ve sorun
// ancak okunurken anlaşılır.
func TestAccountDurumKisitiCalisiyor(t *testing.T) {
	ctx := context.Background()
	pool := testdb.Start(t, account.Migrations())

	const ekle = `
		INSERT INTO account.platform_connections
			(id, business_partner_id, platform, credentials, status)
		VALUES ($1, $2, 'trendyol', '\x00'::bytea, $3)`

	// Dört geçerli durum kabul edilmeli.
	gecerli := []string{"untested", "ok", "failed", "disconnected"}
	for i, durum := range gecerli {
		id := uuid(i + 1)
		if _, err := pool.Exec(ctx, ekle, id, uuid(100+i), durum); err != nil {
			t.Errorf("%q durumu kabul edilmeliydi: %v", durum, err)
		}
	}

	// Tanımsız durum reddedilmeli.
	if _, err := pool.Exec(ctx, ekle, uuid(90), uuid(190), "uydurma"); err == nil {
		t.Error("tanımsız durum kabul edildi; CHECK kısıtı çalışmıyor")
	}
}

// TestAccountMigrationGeriAlinabiliyor, her adımın geri alınabildiğini
// doğrular. Geri alınamayan bir adım, hatalı bir sürümden dönüşü imkânsız
// kılar (ADR-0017).
func TestAccountMigrationGeriAlinabiliyor(t *testing.T) {
	url := testdb.StartBlank(t)

	db, err := stdsql.Open("pgx", url)
	if err != nil {
		t.Fatalf("veritabanı açılamadı: %v", err)
	}
	defer func() { _ = db.Close() }()

	driver, err := migratepg.WithInstance(db, &migratepg.Config{
		MigrationsTable: "schema_migrations_account_test",
	})
	if err != nil {
		t.Fatalf("migrate sürücüsü kurulamadı: %v", err)
	}

	src, err := iofs.New(account.Migrations().Files, ".")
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

	// Geri alındıktan sonra tablo kalmamalı.
	var varMi bool
	if err := db.QueryRow(
		"SELECT to_regclass('account.platform_connections') IS NOT NULL").Scan(&varMi); err != nil {
		t.Fatalf("tablo sorgulanamadı: %v", err)
	}
	if varMi {
		t.Error("geri alma sonrası tablo hâlâ duruyor")
	}
}

// uuid, testte okunabilir ve çakışmayan UUID üretir.
func uuid(n int) string {
	return fmt.Sprintf("00000000-0000-0000-0000-%012d", n)
}

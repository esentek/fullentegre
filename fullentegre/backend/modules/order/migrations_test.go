// ROL:     DRIVEN ADAPTER
//          order şema adımlarını gerçek PostgreSQL'e karşı doğrular
//          (ADR-0029, 3. seviye). Yalnız testtir.
// KALIP:   -

package order_test

import (
	"context"
	stdsql "database/sql"
	"fmt"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	migratepg "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/jackc/pgx/v5/stdlib"

	"fullentegre/modules/order"
	"fullentegre/pkg/testdb"
)

func TestCreatesSchema(t *testing.T) {
	ctx := context.Background()
	pool := testdb.Start(t, order.Migrations())

	for _, table := range []string{
		"orders.orders", "orders.packages",
		"orders.order_lines", "orders.sync_cursors",
	} {
		var exists bool
		if err := pool.QueryRow(ctx,
			"SELECT to_regclass($1) IS NOT NULL", table).Scan(&exists); err != nil {
			t.Fatalf("%s sorgulanamadı: %v", table, err)
		}
		if !exists {
			t.Errorf("%s oluşmadı", table)
		}
	}
}

// Senaryo: tanımsız bir kanal ya da durum veritabanına yazılamaz. Kısıt
// olmazsa koddaki bir yazım hatası çöp yazar ve sorun ancak okunurken
// anlaşılır.
func TestConstraintsRejectUnknownValues(t *testing.T) {
	ctx := context.Background()
	pool := testdb.Start(t, order.Migrations())

	const insertOrder = `
		INSERT INTO orders.orders
			(id, seller_id, channel, marketplace, marketplace_order_no, ordered_at)
		VALUES ($1, $2, $3, 'trendyol', $4, now())`

	if _, err := pool.Exec(ctx, insertOrder, uuid(1), uuid(90), "marketplace", "S1"); err != nil {
		t.Fatalf("geçerli kanal kabul edilmeliydi: %v", err)
	}
	if _, err := pool.Exec(ctx, insertOrder, uuid(2), uuid(90), "uydurma", "S2"); err == nil {
		t.Error("tanımsız kanal kabul edildi; CHECK kısıtı çalışmıyor")
	}

	const insertPackage = `
		INSERT INTO orders.packages (id, order_id, local_status)
		VALUES ($1, $2, $3)`

	if _, err := pool.Exec(ctx, insertPackage, uuid(10), uuid(1), "new"); err != nil {
		t.Fatalf("geçerli durum kabul edilmeliydi: %v", err)
	}
	if _, err := pool.Exec(ctx, insertPackage, uuid(11), uuid(1), "uydurma"); err == nil {
		t.Error("tanımsız durum kabul edildi; CHECK kısıtı çalışmıyor")
	}
}

// Senaryo: aynı sipariş ikinci kez çekilince çoğalmamalı. Benzersizlik
// satıcıyı da içeriyor — iki satıcının aynı pazaryerinde aynı numarayı
// taşıyan siparişi olabilir.
func TestOrderIsNotDuplicated(t *testing.T) {
	ctx := context.Background()
	pool := testdb.Start(t, order.Migrations())

	const insertOrder = `
		INSERT INTO orders.orders
			(id, seller_id, channel, marketplace, marketplace_order_no, ordered_at)
		VALUES ($1, $2, 'marketplace', 'trendyol', $3, now())`

	if _, err := pool.Exec(ctx, insertOrder, uuid(1), uuid(90), "SIP-1"); err != nil {
		t.Fatalf("ilk kayıt yazılamadı: %v", err)
	}
	if _, err := pool.Exec(ctx, insertOrder, uuid(2), uuid(90), "SIP-1"); err == nil {
		t.Error("aynı satıcının aynı sipariş numarası ikinci kez yazıldı")
	}
	if _, err := pool.Exec(ctx, insertOrder, uuid(3), uuid(91), "SIP-1"); err != nil {
		t.Errorf("başka satıcının aynı numarası kabul edilmeliydi: %v", err)
	}
}

// Senaryo: paketi olmayan sipariş geçerli. Hepsiburada'da paket ancak
// paketleme sonrası doğuyor; marketplace_package_id boş kalabilmeli ve iki
// boş değer benzersiz indekste çakışmamalı.
func TestPackageNumberCanBeEmpty(t *testing.T) {
	ctx := context.Background()
	pool := testdb.Start(t, order.Migrations())

	_, err := pool.Exec(ctx, `
		INSERT INTO orders.orders
			(id, seller_id, channel, marketplace, marketplace_order_no, ordered_at)
		VALUES ($1, $2, 'marketplace', 'hepsiburada', 'SIP-1', now())`,
		uuid(1), uuid(90))
	if err != nil {
		t.Fatalf("sipariş yazılamadı: %v", err)
	}

	const insertPackage = `
		INSERT INTO orders.packages (id, order_id, local_status)
		VALUES ($1, $2, 'new')`

	if _, err := pool.Exec(ctx, insertPackage, uuid(10), uuid(1)); err != nil {
		t.Fatalf("paket numarasız paket yazılamadı: %v", err)
	}
	if _, err := pool.Exec(ctx, insertPackage, uuid(11), uuid(1)); err != nil {
		t.Errorf("ikinci paket numarasız paket reddedildi: %v", err)
	}
}

// Senaryo: kalem adedi ve fiyatı kısıtlı. Sıfır adetli kalem panelde boş
// satır gösterir.
func TestConstrainsOrderLineQuantityAndPrice(t *testing.T) {
	ctx := context.Background()
	pool := testdb.Start(t, order.Migrations())

	_, _ = pool.Exec(ctx, `
		INSERT INTO orders.orders
			(id, seller_id, channel, marketplace, marketplace_order_no, ordered_at)
		VALUES ($1, $2, 'marketplace', 'trendyol', 'SIP-1', now())`, uuid(1), uuid(90))
	_, _ = pool.Exec(ctx, `
		INSERT INTO orders.packages (id, order_id, local_status)
		VALUES ($1, $2, 'new')`, uuid(10), uuid(1))

	const insertLine = `
		INSERT INTO orders.order_lines (id, package_id, quantity, unit_price)
		VALUES ($1, $2, $3, $4)`

	if _, err := pool.Exec(ctx, insertLine, uuid(20), uuid(10), 1, 1000); err != nil {
		t.Fatalf("geçerli kalem yazılamadı: %v", err)
	}
	if _, err := pool.Exec(ctx, insertLine, uuid(21), uuid(10), 0, 1000); err == nil {
		t.Error("sıfır adetli kalem kabul edildi")
	}
	if _, err := pool.Exec(ctx, insertLine, uuid(22), uuid(10), 1, -1); err == nil {
		t.Error("negatif fiyatlı kalem kabul edildi")
	}
}

// Senaryo: sipariş silinince paketleri ve kalemleri de gidiyor.
func TestDeletingOrderCascadesToChildren(t *testing.T) {
	ctx := context.Background()
	pool := testdb.Start(t, order.Migrations())

	_, _ = pool.Exec(ctx, `
		INSERT INTO orders.orders
			(id, seller_id, channel, marketplace, marketplace_order_no, ordered_at)
		VALUES ($1, $2, 'marketplace', 'trendyol', 'SIP-1', now())`, uuid(1), uuid(90))
	_, _ = pool.Exec(ctx, `
		INSERT INTO orders.packages (id, order_id, local_status)
		VALUES ($1, $2, 'new')`, uuid(10), uuid(1))
	_, _ = pool.Exec(ctx, `
		INSERT INTO orders.order_lines (id, package_id, quantity, unit_price)
		VALUES ($1, $2, 1, 1000)`, uuid(20), uuid(10))

	if _, err := pool.Exec(ctx, `DELETE FROM orders.orders WHERE id = $1`, uuid(1)); err != nil {
		t.Fatalf("silinemedi: %v", err)
	}

	var remaining int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM orders.order_lines`).Scan(&remaining)
	if remaining != 0 {
		t.Errorf("sipariş silindikten sonra %d kalem kaldı", remaining)
	}
}

// TestMigrationsRollBack, her adımın geri alınabildiğini doğrular
// (ADR-0017).
func TestMigrationsRollBack(t *testing.T) {
	url := testdb.StartBlank(t)

	db, err := stdsql.Open("pgx", url)
	if err != nil {
		t.Fatalf("veritabanı açılamadı: %v", err)
	}
	defer func() { _ = db.Close() }()

	driver, err := migratepg.WithInstance(db, &migratepg.Config{
		MigrationsTable: "schema_migrations_order_test",
	})
	if err != nil {
		t.Fatalf("migrate sürücüsü kurulamadı: %v", err)
	}

	src, err := iofs.New(order.Migrations().Files, ".")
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
	if err := db.QueryRow("SELECT to_regclass('orders.orders') IS NOT NULL").Scan(&exists); err != nil {
		t.Fatalf("tablo sorgulanamadı: %v", err)
	}
	if exists {
		t.Error("geri alma sonrası tablo hâlâ duruyor")
	}
}

func uuid(n int) string { return fmt.Sprintf("00000000-0000-0000-0000-%012d", n) }

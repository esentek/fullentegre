// ROL:     DRIVEN ADAPTER
//          Şema kısıtlarının testi. Domain kuralının bir kısmı veritabanında
//          da duruyor; buradaki testler o kısıtların gerçekten kestiğini
//          doğruluyor (ADR-0029, testcontainers).
// KALIP:   -

package catalog_test

import (
	"context"
	"strings"
	"testing"

	"fullentegre/modules/catalog"
	"fullentegre/pkg/database"
	"fullentegre/pkg/testdb"
)

// fixture, testlerin ortak zeminini kurar: bir satıcı, bir birim ve iki kalem.
type fixture struct {
	sellerID string
	unitID   string
	bag      string
	bagCode  string
	reel     string
	reelCode string
}

func insertFixture(t *testing.T, pool *database.Pool) fixture {
	t.Helper()
	ctx := context.Background()
	s := fixture{
		sellerID: "11111111-1111-1111-1111-111111111111",
		unitID:   "22222222-2222-2222-2222-222222222222",
		bag:      "33333333-3333-3333-3333-333333333333",
		bagCode:  "PST-3040",
		reel:     "44444444-4444-4444-4444-444444444444",
		reelCode: "BOB-030",
	}

	if _, err := pool.Exec(ctx,
		`INSERT INTO catalog.units (id, seller_id, name) VALUES ($1, $2, 'kg')`,
		s.unitID, s.sellerID); err != nil {
		t.Fatalf("birim eklenemedi: %v", err)
	}
	items := []struct{ id, name, code string }{
		{s.bag, "Şeffaf poşet 30x40", s.bagCode},
		{s.reel, "Şeffaf bobin 30 cm", s.reelCode},
	}
	for _, k := range items {
		if _, err := pool.Exec(ctx,
			`INSERT INTO catalog.items (id, seller_id, name, stock_code, unit_id, item_type)
			 VALUES ($1, $2, $3, $4, $5, 'production_component')`,
			k.id, s.sellerID, k.name, k.code, s.unitID); err != nil {
			t.Fatalf("%s eklenemedi: %v", k.name, err)
		}
	}
	return s
}

func expectErrorContains(t *testing.T, err error, substring, scenario string) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: kısıt kesmedi, kayıt kabul edildi", scenario)
	}
	if !strings.Contains(err.Error(), substring) {
		t.Errorf("%s: hata %q içermeliydi, gelen: %v", scenario, substring, err)
	}
}

// 2.1 · Aynı satıcıda aynı stok kodu iki kere olmaz; başka satıcıda olur.
func TestStockCodeUniquePerSeller(t *testing.T) {
	pool := testdb.Start(t, catalog.Migrations())
	ctx := context.Background()
	s := insertFixture(t, pool)

	_, err := pool.Exec(ctx,
		`INSERT INTO catalog.items (id, seller_id, name, stock_code, unit_id, item_type)
		 VALUES ('55555555-5555-5555-5555-555555555555', $1, 'Baska', $2, $3, 'production_component')`,
		s.sellerID, s.bagCode, s.unitID)
	expectErrorContains(t, err, "uq_items_stock_code", "aynı satıcıda yinelenen stok kodu")

	// Büyük/küçük harf ve baştaki boşluk farkı yeni kod sayılmıyor.
	_, err = pool.Exec(ctx,
		`INSERT INTO catalog.items (id, seller_id, name, stock_code, unit_id, item_type)
		 VALUES ('55555555-5555-5555-5555-555555555556', $1, 'Baska', $2, $3, 'production_component')`,
		s.sellerID, "  pst-3040 ", s.unitID)
	expectErrorContains(t, err, "uq_items_stock_code", "harf ve boşluk farkıyla yinelenen stok kodu")

	// Başka satıcı aynı kodu kullanabiliyor: birimi de kendi satıcısında olmalı.
	const otherSeller = "66666666-6666-6666-6666-666666666666"
	const otherUnitID = "77777777-7777-7777-7777-777777777777"
	if _, err := pool.Exec(ctx,
		`INSERT INTO catalog.units (id, seller_id, name) VALUES ($1, $2, 'kg')`,
		otherUnitID, otherSeller); err != nil {
		t.Fatalf("başka satıcının birimi eklenemedi: %v", err)
	}
	if _, err := pool.Exec(ctx,
		`INSERT INTO catalog.items (id, seller_id, name, stock_code, unit_id, item_type)
		 VALUES ('88888888-8888-8888-8888-888888888888', $1, 'Baska satici', $2, $3, 'production_component')`,
		otherSeller, s.bagCode, otherUnitID); err != nil {
		t.Errorf("başka satıcı aynı stok kodunu kullanamadı: %v", err)
	}
}

// 2.1 · Tanımsız kalem türü reddediliyor.
func TestRejectsUnknownItemType(t *testing.T) {
	pool := testdb.Start(t, catalog.Migrations())
	ctx := context.Background()
	s := insertFixture(t, pool)

	_, err := pool.Exec(ctx,
		`INSERT INTO catalog.items (id, seller_id, name, stock_code, unit_id, item_type)
		 VALUES ('99999999-9999-9999-9999-999999999999', $1, 'Yari mamul', 'YM-1', $2, 'semi_finished')`,
		s.sellerID, s.unitID)
	expectErrorContains(t, err, "ck_items_type", "tanımsız kalem türü")
}

// 2.1 · Aynı kalemde aynı özellik anahtarı iki kere olmaz.
func TestAttributeKeyUniquePerItem(t *testing.T) {
	pool := testdb.Start(t, catalog.Migrations())
	ctx := context.Background()
	s := insertFixture(t, pool)

	add := func(id, key string) error {
		_, err := pool.Exec(ctx,
			`INSERT INTO catalog.item_attributes (id, seller_id, item_id, attr_key, attr_value)
			 VALUES ($1, $2, $3, $4, '21 gr')`, id, s.sellerID, s.bag, key)
		return err
	}
	if err := add("aaaaaaaa-0000-0000-0000-000000000001", "gramaj"); err != nil {
		t.Fatalf("ilk özellik eklenemedi: %v", err)
	}
	// Büyük/küçük harf farkı yeni anahtar sayılmıyor.
	err := add("aaaaaaaa-0000-0000-0000-000000000002", "Gramaj")
	expectErrorContains(t, err, "uq_item_attributes_key", "yinelenen özellik anahtarı")
}

// 2.2 · Sıfır, eksi miktar ve kendine referans veritabanında kesiliyor.
func TestComponentLineConstraints(t *testing.T) {
	pool := testdb.Start(t, catalog.Migrations())
	ctx := context.Background()
	s := insertFixture(t, pool)

	row := func(id, parent, component, mustQuantity string) error {
		_, err := pool.Exec(ctx,
			`INSERT INTO catalog.component_lines (id, seller_id, item_id, component_item_id, quantity)
			 VALUES ($1, $2, $3, $4, $5)`, id, s.sellerID, parent, component, mustQuantity)
		return err
	}

	expectErrorContains(t, row("bbbbbbbb-0000-0000-0000-000000000001", s.bag, s.reel, "0"),
		"ck_component_lines_quantity", "sıfır miktar")
	expectErrorContains(t, row("bbbbbbbb-0000-0000-0000-000000000002", s.bag, s.reel, "-0.021"),
		"ck_component_lines_quantity", "eksi miktar")
	expectErrorContains(t, row("bbbbbbbb-0000-0000-0000-000000000003", s.bag, s.bag, "1"),
		"ck_component_lines_self", "kalem kendini bileşen olarak alıyor")

	// Geçerli satır kabul ediliyor ve kesir korunuyor.
	if err := row("bbbbbbbb-0000-0000-0000-000000000004", s.bag, s.reel, "0.000125"); err != nil {
		t.Fatalf("geçerli kesirli satır reddedildi: %v", err)
	}
	var parsed string
	if err := pool.QueryRow(ctx,
		`SELECT quantity::text FROM catalog.component_lines
		  WHERE id = 'bbbbbbbb-0000-0000-0000-000000000004'`).Scan(&parsed); err != nil {
		t.Fatalf("miktar okunamadı: %v", err)
	}
	if parsed != "0.000125" {
		t.Errorf("miktar = %s, 0.000125 bekleniyordu — numeric(18,6) altı haneyi tutmalı", parsed)
	}

	// Aynı bileşen ikinci satır olarak eklenemiyor.
	//
	// İNDEKSİN ADI 007 İLE DEĞİŞTİ. Reçete satırı artık kategoriyi de
	// gösterebiliyor ve NULL'lı kolonla tek indeks çalışmıyor; eski
	// uq_component_lines_pair iki kısmi indekse ayrıldı. Kalem satırını
	// koruyan artık uq_component_lines_item.
	expectErrorContains(t, row("bbbbbbbb-0000-0000-0000-000000000005", s.bag, s.reel, "1"),
		"uq_component_lines_item", "aynı bileşen iki satırda")
}

// 2.3 · Fiş türü, tedarikçi zorunluluğu ve ters fişin tekilliği.
func TestStockDocumentConstraints(t *testing.T) {
	pool := testdb.Start(t, catalog.Migrations())
	ctx := context.Background()
	s := insertFixture(t, pool)
	const supplierID = "cccccccc-0000-0000-0000-000000000001"

	document := func(id, kind, supplier, reversedID string) error {
		var supplierArg, reversed any
		if supplier != "" {
			supplierArg = supplier
		}
		if reversedID != "" {
			reversed = reversedID
		}
		_, err := pool.Exec(ctx,
			`INSERT INTO catalog.stock_documents
			   (id, seller_id, kind, document_date, supplier_id, reverses_document_id)
			 VALUES ($1, $2, $3, '2026-12-06', $4, $5)`, id, s.sellerID, kind, supplierArg, reversed)
		return err
	}

	expectErrorContains(t, document("dddddddd-0000-0000-0000-000000000001", "transfer", supplierID, ""),
		"ck_stock_documents_kind", "tanımsız fiş türü")
	// Tedarikçisiz mal girişi ŞEMADA serbest: bütün satırları üretim olan
	// fişin tedarikçisi yok. Zorunluluk satırlara bakıyor ve domain'de
	// (TestProductionDocumentNeedsNoSupplier).
	if err := document("dddddddd-0000-0000-0000-000000000002", "goods_receipt", "", ""); err != nil {
		t.Fatalf("tedarikçisiz mal girişi fişi reddedildi: %v", err)
	}
	expectErrorContains(t, document("dddddddd-0000-0000-0000-000000000003", "scrap", supplierID, ""),
		"ck_stock_documents_supplier", "tedarikçili fire fişi")

	if err := document("dddddddd-0000-0000-0000-000000000004", "goods_receipt", supplierID, ""); err != nil {
		t.Fatalf("geçerli mal girişi fişi reddedildi: %v", err)
	}
	if err := document("dddddddd-0000-0000-0000-000000000005", "goods_receipt", supplierID,
		"dddddddd-0000-0000-0000-000000000004"); err != nil {
		t.Fatalf("ters fiş reddedildi: %v", err)
	}
	// Aynı fiş ikinci kere kapatılamıyor.
	expectErrorContains(t, document("dddddddd-0000-0000-0000-000000000006", "goods_receipt", supplierID,
		"dddddddd-0000-0000-0000-000000000004"),
		"uq_stock_documents_reverses", "aynı fişi ikinci kez kapatma")
}

// 2.3 · Hareketin sıfır olamaması, sahibinin tek olması ve "other" notu.
func TestStockMovementConstraints(t *testing.T) {
	pool := testdb.Start(t, catalog.Migrations())
	ctx := context.Background()
	s := insertFixture(t, pool)
	const documentID = "eeeeeeee-0000-0000-0000-000000000001"

	if _, err := pool.Exec(ctx,
		`INSERT INTO catalog.stock_documents (id, seller_id, kind, document_date, supplier_id)
		 VALUES ($1, $2, 'goods_receipt', '2026-12-06', 'cccccccc-0000-0000-0000-000000000001')`,
		documentID, s.sellerID); err != nil {
		t.Fatalf("fiş eklenemedi: %v", err)
	}

	movement := func(id, kind, mustQuantity, reason, note string, document any) error {
		_, err := pool.Exec(ctx,
			`INSERT INTO catalog.stock_movements
			   (id, seller_id, document_id, item_id, kind, quantity, reason, reason_note)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
			id, s.sellerID, document, s.reel, kind, mustQuantity, reason, note)
		return err
	}

	expectErrorContains(t, movement("ffffffff-0000-0000-0000-000000000001", "goods_receipt", "0", "", "", documentID),
		"ck_stock_movements_quantity", "sıfır miktarlı hareket")
	expectErrorContains(t, movement("ffffffff-0000-0000-0000-000000000002", "teleport", "5", "", "", documentID),
		"ck_stock_movements_kind", "tanımsız hareket türü")
	expectErrorContains(t, movement("ffffffff-0000-0000-0000-000000000003", "scrap", "-5", "other", "", documentID),
		"ck_stock_movements_reason_note", "other sebebi notsuz")
	// Sahipsiz hareket: ne fiş ne üretim kaydı.
	expectErrorContains(t, movement("ffffffff-0000-0000-0000-000000000004", "goods_receipt", "5", "", "", nil),
		"ck_stock_movements_owner", "sahipsiz hareket")

	// Eksi miktar geçerli: çıkış ve fire eksi işaret taşıyor.
	if err := movement("ffffffff-0000-0000-0000-000000000005", "scrap", "-2.5", "torn", "", documentID); err != nil {
		t.Fatalf("eksi işaretli fire hareketi reddedildi: %v", err)
	}
	if err := movement("ffffffff-0000-0000-0000-000000000006", "goods_receipt", "138.4", "", "", documentID); err != nil {
		t.Fatalf("geçerli giriş hareketi reddedildi: %v", err)
	}

	// Bakiye işaretli toplamdan okunuyor: 138,4 - 2,5 = 135,9.
	var balance string
	if err := pool.QueryRow(ctx,
		`SELECT COALESCE(SUM(quantity), 0)::text FROM catalog.stock_movements
		  WHERE seller_id = $1 AND item_id = $2`, s.sellerID, s.reel).Scan(&balance); err != nil {
		t.Fatalf("bakiye okunamadı: %v", err)
	}
	if balance != "135.900000" {
		t.Errorf("bakiye = %s, 135.900000 bekleniyordu", balance)
	}
}

// 2.4 · Üretim kaydı silinince dondurulmuş kopya ve hareketleri de düşüyor.
func TestDeletingProductionRecordCascades(t *testing.T) {
	pool := testdb.Start(t, catalog.Migrations())
	ctx := context.Background()
	s := insertFixture(t, pool)
	const recordID = "a1a1a1a1-0000-0000-0000-000000000001"

	if _, err := pool.Exec(ctx,
		`INSERT INTO catalog.production_records
		   (id, seller_id, item_id, produced_quantity, record_date)
		 VALUES ($1, $2, $3, 18000, '2026-12-06')`, recordID, s.sellerID, s.bag); err != nil {
		t.Fatalf("üretim kaydı eklenemedi: %v", err)
	}
	if _, err := pool.Exec(ctx,
		`INSERT INTO catalog.production_components
		   (id, seller_id, record_id, component_item_id, unit_quantity, total_quantity, unit_name)
		 VALUES ('a2a2a2a2-0000-0000-0000-000000000001', $1, $2, $3, 0.0233, 419.4, 'kg')`,
		s.sellerID, recordID, s.reel); err != nil {
		t.Fatalf("reçete kopyası eklenemedi: %v", err)
	}
	if _, err := pool.Exec(ctx,
		`INSERT INTO catalog.stock_movements
		   (id, seller_id, production_record_id, item_id, kind, quantity)
		 VALUES ('a3a3a3a3-0000-0000-0000-000000000001', $1, $2, $3, 'production_consumption', -419.4)`,
		s.sellerID, recordID, s.reel); err != nil {
		t.Fatalf("üretim tüketim hareketi eklenemedi: %v", err)
	}

	if _, err := pool.Exec(ctx,
		`DELETE FROM catalog.production_records WHERE id = $1`, recordID); err != nil {
		t.Fatalf("üretim kaydı silinemedi: %v", err)
	}

	for _, q := range []struct{ name, sql string }{
		{"reçete kopyası", `SELECT count(*) FROM catalog.production_components WHERE record_id = $1`},
		{"hareket", `SELECT count(*) FROM catalog.stock_movements WHERE production_record_id = $1`},
	} {
		var n int
		if err := pool.QueryRow(ctx, q.sql, recordID).Scan(&n); err != nil {
			t.Fatalf("%s sayılamadı: %v", q.name, err)
		}
		if n != 0 {
			t.Errorf("üretim kaydı silindi ama %s kaldı (%d satır)", q.name, n)
		}
	}
}

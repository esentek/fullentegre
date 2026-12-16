// ROL:     DRIVEN ADAPTER
//          Katalog şema adımlarının testi. Gerçek PostgreSQL'de koşuyor
//          (ADR-0029, testcontainers); üretimde çalışan migration'ın aynısı
//          uygulanıyor, ikisi ayrışmıyor.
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

// expectedTables, 001 adımının kurduğu tabloların tamamı.
var expectedTables = []string{
	"units",
	"brands",
	"items",
	"item_attributes",
	"component_lines",
	"stock_documents",
	"stock_movements",
	"production_records",
	"production_components",
}

// Senaryo: şema adımı uygulanıyor -> dokuz tablo da doğuyor.
func TestMigrationCreatesSchema(t *testing.T) {
	pool := testdb.Start(t, catalog.Migrations())
	ctx := context.Background()

	for _, table := range expectedTables {
		var exists bool
		err := pool.QueryRow(ctx,
			`SELECT EXISTS (
			     SELECT 1 FROM information_schema.tables
			      WHERE table_schema = 'catalog' AND table_name = $1
			 )`, table).Scan(&exists)
		if err != nil {
			t.Fatalf("%s tablosu sorgulanamadı: %v", table, err)
		}
		if !exists {
			t.Errorf("catalog.%s tablosu kurulmadı", table)
		}
	}
}

// Senaryo: down.sql çalıştırılıyor -> şema tamamen kalkıyor.
//
// pkg/database geri alma fonksiyonu sunmadığı için down.sql burada doğrudan
// çalıştırılıyor. Amaç dosyanın gerçekten çalıştığını ve hiçbir tabloyu
// arkada bırakmadığını görmek: eksik bir DROP, geri alma denemesini bağımlılık
// hatasıyla düşürür.
func TestMigrationRollsBack(t *testing.T) {
	pool := testdb.Start(t, catalog.Migrations())
	ctx := context.Background()

	// BÜTÜN down dosyaları TERS SIRADA koşuyor, yalnız 001 değil.
	//
	// Önceden yalnız 001 çalıştırılıyordu ve test her yeni göçte kırılıyordu:
	// 005 item_groups tablosunu ekliyor, 001 onu bilmiyor ve DROP SCHEMA
	// "başka nesneler buna bağlı" diye düşüyor. Geri alma zinciri sondan
	// başa koşulduğunda her göç kendi tablosunu kendi kaldırıyor — asıl
	// sınanmak istenen de bu.
	downFiles, err := catalog.MigrationNames(".down.sql")
	if err != nil {
		t.Fatalf("down dosyaları listelenemedi: %v", err)
	}
	if len(downFiles) == 0 {
		t.Fatal("hiç down.sql bulunamadı; listeleme bozulmuş olabilir")
	}
	for i := len(downFiles) - 1; i >= 0; i-- {
		body, err := catalog.MigrationFile(downFiles[i])
		if err != nil {
			t.Fatalf("%s okunamadı: %v", downFiles[i], err)
		}
		if _, err := pool.Exec(ctx, string(body)); err != nil {
			t.Fatalf("%s çalışmadı: %v", downFiles[i], err)
		}
	}

	var schemaExists bool
	err = pool.QueryRow(ctx,
		`SELECT EXISTS (
		     SELECT 1 FROM information_schema.schemata WHERE schema_name = 'catalog'
		 )`).Scan(&schemaExists)
	if err != nil {
		t.Fatalf("şema sorgulanamadı: %v", err)
	}
	if schemaExists {
		t.Error("down.sql sonrası catalog şeması hâlâ duruyor")
	}
}

// Senaryo: aynı adım iki kere uygulanıyor -> ikincisi hiçbir şey yapmıyor.
func TestMigrationIsIdempotent(t *testing.T) {
	url := testdb.StartBlank(t)

	first, err := database.Migrate(url, []database.ModuleMigrations{catalog.Migrations()})
	if err != nil {
		t.Fatalf("ilk uygulama hata verdi: %v", err)
	}
	if first.Modules != 1 {
		t.Errorf("ilk uygulamada Modules = %d, 1 bekleniyordu", first.Modules)
	}

	if _, err := database.Migrate(url, []database.ModuleMigrations{catalog.Migrations()}); err != nil {
		t.Fatalf("ikinci uygulama hata verdi: %v", err)
	}
}

// Senaryo: 020 adımı uygulanıyor -> koşullu eşleşme kolonları, genişlemiş
// tekillik anahtarı ve uyarı tablosu doğuyor (ADR-0046).
//
// ŞEMA ADIMI SATIR YAZMIYOR: eşleşme kurulum verisi, dosyadan geliyor
// (ADR-0046 §6). Bu test tabloların BOŞ kurulduğunu da ölçüyor; migration'a
// veri gömülmüş olsaydı şema geçmişi veri geçmişine dönerdi.
func TestMigrationAddsConditionalMappingColumns(t *testing.T) {
	pool := testdb.Start(t, catalog.Migrations())
	ctx := context.Background()

	for _, column := range []string{
		"attribute_id", "attribute_name",
		"attribute_value_id", "attribute_value_name", "status",
	} {
		var exists bool
		err := pool.QueryRow(ctx,
			`SELECT EXISTS (
			     SELECT 1 FROM information_schema.columns
			      WHERE table_schema = 'catalog'
			        AND table_name = 'category_mappings'
			        AND column_name = $1
			 )`, column).Scan(&exists)
		if err != nil {
			t.Fatalf("%s kolonu sorgulanamadı: %v", column, err)
		}
		if !exists {
			t.Errorf("catalog.category_mappings.%s kolonu kurulmadı", column)
		}
	}

	// Uyarı tablosu ayrı: uyarı uç kategoriye ait, eşleşme satırına değil.
	var noteTable bool
	err := pool.QueryRow(ctx,
		`SELECT EXISTS (
		     SELECT 1 FROM information_schema.tables
		      WHERE table_schema = 'catalog'
		        AND table_name = 'category_mapping_notes'
		 )`).Scan(&noteTable)
	if err != nil {
		t.Fatalf("uyarı tablosu sorgulanamadı: %v", err)
	}
	if !noteTable {
		t.Errorf("catalog.category_mapping_notes tablosu kurulmadı")
	}

	// TEKİLLİK ANAHTARI ÖZNİTELİĞİ DE KAPSIYOR: aynı kategorinin aynı
	// pazaryerinde birden fazla satırı olabiliyor (ADR-0046 §1). Anahtar
	// genişlemeseydi koşullu satırlar birbirini ezerdi.
	var indexDef string
	err = pool.QueryRow(ctx,
		`SELECT indexdef FROM pg_indexes
		  WHERE schemaname = 'catalog'
		    AND indexname = 'uq_category_mappings_source_target'`).Scan(&indexDef)
	if err != nil {
		t.Fatalf("tekillik indeksi okunamadı: %v", err)
	}
	for _, part := range []string{"attribute_id", "attribute_value_id"} {
		if !strings.Contains(indexDef, part) {
			t.Errorf("tekillik anahtarı %s kolonunu kapsamıyor: %s",
				part, indexDef)
		}
	}

	// Şema adımı satır yazmıyor.
	for _, table := range []string{
		"category_mappings", "category_mapping_notes",
	} {
		var quantity int
		if err := pool.QueryRow(ctx,
			`SELECT count(*) FROM catalog.`+table).Scan(&quantity); err != nil {
			t.Fatalf("%s sayılamadı: %v", table, err)
		}
		if quantity != 0 {
			t.Errorf("şema adımı catalog.%s tablosuna %d satır yazdı",
				table, quantity)
		}
	}
}

// Senaryo: 022–025 uygulanıyor -> varyant, kanal yayını, şablon ve görsel
// tabloları doğuyor; ürün kaydından barkod ve fiyat düşüyor.
//
// Bu testin kırılması, ürün ekleme ekranının yazacağı yerin olmaması
// demek. Kolonun üründen düşmesi de ayrıca sınanıyor: barkod iki yerde
// kalırsa hangisinin doğru olduğu bilinemez.
func TestMigrationAddsVariantAndChannelTables(t *testing.T) {
	pool := testdb.Start(t, catalog.Migrations())
	ctx := context.Background()

	for _, table := range []string{
		"product_variants",
		"channel_publications",
		"product_channel_targets",
		"channel_attribute_values",
		"transfer_templates",
		"channel_warehouse_addresses",
		"channel_category_attributes",
		"channel_attribute_options",
		"product_images",
	} {
		var exists bool
		err := pool.QueryRow(ctx,
			`SELECT EXISTS (
			     SELECT 1 FROM information_schema.tables
			      WHERE table_schema = 'catalog' AND table_name = $1
			 )`, table).Scan(&exists)
		if err != nil {
			t.Fatalf("%s tablosu sorgulanamadı: %v", table, err)
		}
		if !exists {
			t.Errorf("catalog.%s tablosu kurulmadı", table)
		}
	}

	// ÜRÜNE SAHİP VE GRUP KODU GELDİ.
	for _, column := range []string{"owner_partner_id", "group_code"} {
		var exists bool
		err := pool.QueryRow(ctx, productColumnExists, column).Scan(&exists)
		if err != nil {
			t.Fatalf("%s kolonu sorgulanamadı: %v", column, err)
		}
		if !exists {
			t.Errorf("catalog.products.%s kolonu kurulmadı", column)
		}
	}

	// BARKOD, FİYAT VE KDV ÜRÜNDEN DÜŞTÜ: artık varyantın alanları.
	for _, column := range []string{"barcode", "sale_price", "vat_rate"} {
		var exists bool
		err := pool.QueryRow(ctx, productColumnExists, column).Scan(&exists)
		if err != nil {
			t.Fatalf("%s kolonu sorgulanamadı: %v", column, err)
		}
		if exists {
			t.Errorf("catalog.products.%s kolonu hâlâ duruyor", column)
		}
	}
}

// productColumnExists, ürün tablosunda bir kolonun varlığını soruyor.
const productColumnExists = `
	SELECT EXISTS (
	    SELECT 1 FROM information_schema.columns
	     WHERE table_schema = 'catalog'
	       AND table_name = 'products'
	       AND column_name = $1
	)`

// Senaryo: gönderim işleri tablosu ve ilan bağı alanları doğuyor
// (change 20 · 2.1, 2.2).
func TestMigrationAddsDispatchTables(t *testing.T) {
	pool := testdb.Start(t, catalog.Migrations())
	ctx := context.Background()

	var exists bool
	err := pool.QueryRow(ctx,
		`SELECT EXISTS (
		     SELECT 1 FROM information_schema.tables
		      WHERE table_schema = 'catalog'
		        AND table_name = 'product_dispatches'
		 )`).Scan(&exists)
	if err != nil {
		t.Fatalf("gönderim tablosu sorgulanamadı: %v", err)
	}
	if !exists {
		t.Fatal("catalog.product_dispatches tablosu kurulmadı")
	}

	// İLAN SATIRINA HEDEF SATICI VE HAM STATÜ ALANLARI GELDİ.
	for _, column := range []string{
		"target_partner_id", "external_id", "external_status",
		"external_status_at", "last_error", "raw_state",
	} {
		var has bool
		err := pool.QueryRow(ctx,
			`SELECT EXISTS (
			     SELECT 1 FROM information_schema.columns
			      WHERE table_schema = 'catalog'
			        AND table_name = 'channel_publications'
			        AND column_name = $1
			 )`, column).Scan(&has)
		if err != nil {
			t.Fatalf("%s kolonu sorgulanamadı: %v", column, err)
		}
		if !has {
			t.Errorf("catalog.channel_publications.%s kolonu kurulmadı",
				column)
		}
	}

	// ESKİ TEKİLLİK KALKTI: (varyant, kanal) artık tek başına tekil
	// değil; hedef satıcı anahtara girdi.
	var oldIndex bool
	err = pool.QueryRow(ctx,
		`SELECT EXISTS (
		     SELECT 1 FROM pg_indexes
		      WHERE schemaname = 'catalog'
		        AND indexname = 'ux_channel_publications_variant_channel'
		 )`).Scan(&oldIndex)
	if err != nil {
		t.Fatalf("eski tekillik sorgulanamadı: %v", err)
	}
	if oldIndex {
		t.Error("eski (varyant, kanal) tekilliği hâlâ duruyor")
	}
}

// Senaryo: İKİ SATICI AYNI VARYANT × KANAL İÇİN AYRI SATIR TUTABİLİYOR
// (change 20 · 2.3).
//
// ESKİ ŞEMANIN HATASI BUYDU: tekillik (varyant, kanal) idi ve satıcı
// yoktu. Aynı varyantı iki satıcı kendi mağazasında satıyorsa ikisi tek
// satırı paylaşıyordu; birinin pazaryeri kimliği ötekinin üstüne
// yazıyordu. Bu test o hatanın geri gelmesini engelliyor.
func TestTwoSellersKeepSeparatePublications(t *testing.T) {
	pool := testdb.Start(t, catalog.Migrations())
	ctx := context.Background()

	const (
		sellerID  = "11111111-1111-1111-1111-111111111111"
		productID = "aaaaaaaa-0000-0000-0000-000000000001"
		variantID = "bbbbbbbb-0000-0000-0000-000000000001"
		partnerA  = "cccccccc-0000-0000-0000-00000000000a"
		partnerB  = "cccccccc-0000-0000-0000-00000000000b"
	)

	if _, err := pool.Exec(ctx,
		`INSERT INTO catalog.products
		     (id, seller_id, title, owner_partner_id)
		 VALUES ($1, $2, 'Deneme ürünü', $3)`,
		productID, sellerID, partnerA); err != nil {
		t.Fatalf("ürün eklenemedi: %v", err)
	}
	if _, err := pool.Exec(ctx,
		`INSERT INTO catalog.product_variants
		     (id, seller_id, product_id, position, barcode)
		 VALUES ($1, $2, $3, 1, '8690000000001')`,
		variantID, sellerID, productID); err != nil {
		t.Fatalf("varyant eklenemedi: %v", err)
	}

	insert := `
		INSERT INTO catalog.channel_publications
		    (id, seller_id, variant_id, channel, target_partner_id,
		     external_id, external_status)
		VALUES ($1, $2, $3, 'trendyol', $4, $5, $6)`

	if _, err := pool.Exec(ctx, insert,
		"dddddddd-0000-0000-0000-00000000000a", sellerID, variantID,
		partnerA, "TY-A", "approved"); err != nil {
		t.Fatalf("birinci satıcının ilanı eklenemedi: %v", err)
	}
	// AYNI VARYANT, AYNI KANAL, FARKLI SATICI: kabul edilmeli.
	if _, err := pool.Exec(ctx, insert,
		"dddddddd-0000-0000-0000-00000000000b", sellerID, variantID,
		partnerB, "TY-B", "pendingApproval"); err != nil {
		t.Fatalf("ikinci satıcının ilanı eklenemedi: %v", err)
	}

	// AYNI SATICI İÇİN İKİNCİ SATIR KESİLMELİ.
	_, err := pool.Exec(ctx, insert,
		"dddddddd-0000-0000-0000-00000000000c", sellerID, variantID,
		partnerA, "TY-C", "approved")
	expectErrorContains(t, err, "ux_channel_publications_target",
		"aynı satıcı aynı varyantı aynı kanalda iki kez açtı")

	var sayi int
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FROM catalog.channel_publications
		  WHERE variant_id = $1 AND channel = 'trendyol'`,
		variantID).Scan(&sayi); err != nil {
		t.Fatalf("ilan sayısı okunamadı: %v", err)
	}
	if sayi != 2 {
		t.Errorf("%d ilan satırı var, 2 bekleniyordu", sayi)
	}
}

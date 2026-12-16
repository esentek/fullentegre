// ROL:     DRIVEN ADAPTER
//          Varyant, kanal kurulumu ve aktarım şablonu depolarının gerçek
//          PostgreSQL ile uçtan uca testi (change 19).
// KALIP:   -

package postgres_test

import (
	"context"
	"testing"

	"fullentegre/modules/catalog"
	"fullentegre/modules/listing"
	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/application/command"
	"fullentegre/modules/listing/internal/application/query"
	"fullentegre/modules/listing/internal/infrastructure/gateway"
	"fullentegre/modules/listing/internal/infrastructure/postgres"
	"fullentegre/pkg/database"
	"fullentegre/pkg/testdb"
)

// partnerA ve partnerB, iki ayrı satıcı.
//
// ŞABLON SATICI × KANAL BAŞINA: aynı ad iki satıcıda serbest, aynı
// satıcıda değil. İkinci satıcı o kuralı sınamak için duruyor.
const (
	partnerA = "22222222-2222-2222-2222-222222222222"
	partnerB = "33333333-3333-3333-3333-333333333333"
)

// channelScenario, kanal kurulumu testlerinin ortak kurulumu.
type channelScenario struct {
	pool *database.Pool

	// katalog, ürünü Katalog'un DIŞA AÇIK HTTP yüzünden açan koşum.
	//
	// Listeleme, Katalog'un `internal/`'ını göremiyor (ADR-0055 §2);
	// ürün gerçek yazma yolundan geçerek açılıyor.
	katalog katalogKosumu

	targets      *postgres.ChannelTargetRepo
	publications *postgres.ChannelPublicationRepo
	values       *postgres.ChannelAttributeValueRepo
	templates    *postgres.TransferTemplateRepo

	saveChannels *command.SaveChannelSetupHandler
	readChannels *query.GetChannelSetupHandler
	upsertTmpl   *command.UpsertTransferTemplateHandler

	ids      testIDGenerator
	quantity string
	category string
	brand    string
}

// testIDGenerator, veritabanının ürettiği kimliği kullanır.
//
// GERÇEK UUID: elle yazılmış kimlikler yabancı anahtarlarda tutmuyor ve
// tekillik kısıtlarını sınamıyor.
type testIDGenerator struct{ pool *database.Pool }

func (u testIDGenerator) NewID() string {
	var id string
	_ = u.pool.Pool.QueryRow(context.Background(),
		`SELECT gen_random_uuid()::text`).Scan(&id)
	return id
}

func setupChannelScenario(t *testing.T) channelScenario {
	t.Helper()

	// İKİ MODÜLÜN GÖÇÜ BİRLİKTE KOŞUYOR: Listeleme'nin ilk adımı
	// tabloları `catalog` şemasından `listing` şemasına taşıyor, o
	// yüzden Katalog'un adımları önce gelmek zorunda (ADR-0055 §4).
	pool := testdb.Start(t, catalog.Migrations(), listing.Migrations())

	targets := postgres.NewChannelTargetRepo(pool.Pool)
	publications := postgres.NewChannelPublicationRepo(pool.Pool)
	values := postgres.NewChannelAttributeValueRepo(pool.Pool)
	templates := postgres.NewTransferTemplateRepo(pool.Pool)
	ids := testIDGenerator{pool: pool}

	// KATALOG GERÇEK MODÜL OLARAK KURULUYOR: ürün onun kendi yazma
	// yolundan geçerek açılıyor. Taşıyıcı nil — bu testler dış dünyaya
	// dokunmuyor.
	katalog := newKatalogKosumu(t, pool, catalog.Deps{
		Pool:     pool.Pool,
		Partners: testPartners(t),
	})

	// ÜRÜN KÖPRÜSÜ: Listeleme ürünü Katalog'un dışa açık yüzünden
	// okuyor (ADR-0055 §2).
	products := gateway.NewCatalogProducts(katalog.module)

	s := channelScenario{
		pool:         pool,
		katalog:      katalog,
		targets:      targets,
		publications: publications,
		values:       values,
		templates:    templates,
		saveChannels: command.NewSaveChannelSetupHandler(products, targets,
			publications, values, templates, nil, nil, nil, nil, ids),
		readChannels: query.NewGetChannelSetupHandler(products, targets,
			publications, values),
		upsertTmpl: command.NewUpsertTransferTemplateHandler(templates,
			nil, ids),
		ids: ids,
	}
	s.quantity = s.insertUnit(t)
	s.category = s.insertCategory(t)
	s.brand = s.insertBrand(t)
	return s
}

// insertBrand, testin kullanacağı markayı açar.
//
// MARKA ZORUNLU (change 19) ve yabancı anahtarı var: kanalların hepsi
// marka istiyor, markasız ürün hiçbir kanala gönderilemiyor.
func (s channelScenario) insertBrand(t *testing.T) string {
	t.Helper()
	var id string
	err := s.pool.Pool.QueryRow(context.Background(), `
		INSERT INTO catalog.brands (id, seller_id, name)
		VALUES (gen_random_uuid(), $1, 'Deneme Marka')
		RETURNING id::text`, sellerID).Scan(&id)
	if err != nil {
		t.Fatalf("marka açılamadı: %v", err)
	}
	return id
}

// insertCategory, testin kullanacağı sistem kategorisini açar.
//
// KATEGORİ ZORUNLU (change 19): kanalların hepsi istiyor ve kategorisiz
// ürün hiçbir kanala gönderilemiyor.
func (s channelScenario) insertCategory(t *testing.T) string {
	t.Helper()
	var id string
	err := s.pool.Pool.QueryRow(context.Background(), `
		INSERT INTO catalog.product_categories (id, seller_id, name)
		VALUES (gen_random_uuid(), $1, 'Ayakkabı')
		RETURNING id::text`, sellerID).Scan(&id)
	if err != nil {
		t.Fatalf("kategori açılamadı: %v", err)
	}
	return id
}

// insertUnit, testin kullanacağı birimi açar.
func (s channelScenario) insertUnit(t *testing.T) string {
	t.Helper()
	var id string
	err := s.pool.Pool.QueryRow(context.Background(), `
		INSERT INTO catalog.units (id, seller_id, name)
		VALUES (gen_random_uuid(), $1, 'adet')
		RETURNING id::text`, sellerID).Scan(&id)
	if err != nil {
		t.Fatalf("birim açılamadı: %v", err)
	}
	return id
}

// threeVariantProduct, üç varyantlı bir ürün açar ve kimliğini verir.
//
// KATALOG'UN KENDİ UCUNDAN: Listeleme, Katalog'un `internal/`'ını
// göremiyor (ADR-0055 §2) ve ürün gerçek yazma yolundan geçiyor.
func (s channelScenario) threeVariantProduct(t *testing.T) string {
	t.Helper()
	return s.katalog.urunAc("Panduf", s.quantity, s.category, s.brand,
		[]string{"8690000000038", "8690000000039", "8690000000040"})
}

// template, bir satıcı–kanal şablonu açar ve kimliğini verir.
func (s channelScenario) template(t *testing.T, channel, partnerID string) string {
	t.Helper()

	v, err := s.upsertTmpl.Handle(context.Background(),
		&command.UpsertTransferTemplateRequest{
			SellerID: sellerID, TargetPartnerID: partnerID,
			Channel: channel, Name: "Standart " + channel,
			Fields: map[string]string{"cargo": "SURAT"},
		})
	if err != nil {
		t.Fatalf("şablon açılamadı: %v", err)
	}
	return v.ID
}

// ÜÇ VARYANT × İKİ KANAL = ALTI SATIR, HEPSİ AYRI SAKLANIYOR.
//
// Bu testin kırılması, çok varyantlı üründe kanal değerlerinin
// kaybolması demek. Daha önce kullanılan sistem satırı ürün düzeyinde
// tutuyor ve yalnız ilk varyantınkini saklıyordu.
func TestEndToEndChannelRowsAreStoredPerVariant(t *testing.T) {
	s := setupChannelScenario(t)
	ctx := context.Background()

	productID := s.threeVariantProduct(t)
	tyTemplate := s.template(t, "trendyol", partnerA)
	hbTemplate := s.template(t, "hepsiburada", partnerA)

	if _, err := s.saveChannels.Handle(ctx,
		&command.SaveChannelSetupRequest{
			ProductID: productID, SellerID: sellerID,
			Targets: []command.ChannelTargetInput{
				{Channel: "trendyol", TargetPartnerID: partnerA,
					TemplateID: tyTemplate, ChannelCategoryExternalID: "1"},
				{Channel: "hepsiburada", TargetPartnerID: partnerA,
					TemplateID: hbTemplate, ChannelCategoryExternalID: "2"},
			},
		}); err != nil {
		t.Fatalf("kanal kurulumu yazılamadı: %v", err)
	}

	rows, err := s.publications.ForProduct(ctx, sellerID, productID)
	if err != nil {
		t.Fatalf("kanal satırları okunamadı: %v", err)
	}
	if len(rows) != 6 {
		t.Fatalf("satır sayısı %d, 6 bekleniyordu", len(rows))
	}
}

// ELLE YAZILAN DEĞER VERİTABANINDAN DA KORUNARAK GERİ GELİYOR.
//
// Bu testin kırılması, kullanıcının düzeltmesinin kaydedildikten sonra
// kaybolması demek — ekranda doğru görünüp veritabanında yanlış durması
// en kötü hâli.
func TestEndToEndOverriddenValueSurvivesRoundTrip(t *testing.T) {
	s := setupChannelScenario(t)
	ctx := context.Background()

	productID := s.threeVariantProduct(t)
	tyTemplate := s.template(t, "trendyol", partnerA)

	elle := "0000000444554"
	if _, err := s.saveChannels.Handle(ctx,
		&command.SaveChannelSetupRequest{
			ProductID: productID, SellerID: sellerID,
			Targets: []command.ChannelTargetInput{
				{Channel: "trendyol", TargetPartnerID: partnerA,
					TemplateID: tyTemplate, ChannelCategoryExternalID: "1"},
			},
			Values: []command.ChannelValueInput{
				{VariantPosition: 2, Channel: "trendyol", Barcode: &elle},
			},
		}); err != nil {
		t.Fatalf("kanal kurulumu yazılamadı: %v", err)
	}

	setup, err := s.readChannels.Handle(ctx, &query.GetChannelSetupRequest{
		ProductID: productID, SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("kanal kurulumu okunamadı: %v", err)
	}

	found := false
	for _, v := range setup.Values {
		if v.VariantPosition != 2 || v.Channel != "trendyol" {
			continue
		}
		found = true
		if v.Barcode != elle {
			t.Fatalf("elle yazılan barkod korunmadı: %q", v.Barcode)
		}
		if !v.Overridden.Barcode {
			t.Fatalf("elle yazılmış işareti kaybolmuş")
		}
	}
	if !found {
		t.Fatalf("ikinci varyantın Trendyol satırı dönmedi")
	}
}

// VARYANT SİLİNİNCE KANAL SATIRI DA DÜŞÜYOR.
//
// Kullanıcı varyantı silerse o varyantın kanal değerlerinin kalması
// anlamsız; kalırsa bir sonraki gönderimde olmayan bir varyanta ait
// değerler gider.
func TestEndToEndDeletingVariantRemovesChannelRows(t *testing.T) {
	s := setupChannelScenario(t)
	ctx := context.Background()

	productID := s.threeVariantProduct(t)
	tyTemplate := s.template(t, "trendyol", partnerA)

	if _, err := s.saveChannels.Handle(ctx,
		&command.SaveChannelSetupRequest{
			ProductID: productID, SellerID: sellerID,
			Targets: []command.ChannelTargetInput{
				{Channel: "trendyol", TargetPartnerID: partnerA,
					TemplateID: tyTemplate, ChannelCategoryExternalID: "1"},
			},
		}); err != nil {
		t.Fatalf("kanal kurulumu yazılamadı: %v", err)
	}

	var before int
	if err := s.pool.Pool.QueryRow(ctx, `
		SELECT count(*) FROM listing.channel_publications`).
		Scan(&before); err != nil {
		t.Fatalf("satır sayılamadı: %v", err)
	}
	if before != 3 {
		t.Fatalf("başlangıçta %d satır, 3 bekleniyordu", before)
	}

	// ÜÇÜNCÜ VARYANT SİLİNİYOR.
	if _, err := s.pool.Pool.Exec(ctx, `
		DELETE FROM catalog.product_variants
		 WHERE product_id = $1 AND position = 3`, productID); err != nil {
		t.Fatalf("varyant silinemedi: %v", err)
	}

	var after int
	if err := s.pool.Pool.QueryRow(ctx, `
		SELECT count(*) FROM listing.channel_publications`).
		Scan(&after); err != nil {
		t.Fatalf("satır sayılamadı: %v", err)
	}
	if after != 2 {
		t.Fatalf("varyant silindikten sonra %d satır, 2 bekleniyordu", after)
	}
}

// ÜRÜN GÜNCELLENİNCE KANAL BİLGİLERİ DURUYOR (ADR-0052).
//
// Güncelleme varyantları silip yeniden yazıyor ve her seferinde yeni
// kimlik üretiyordu; kimliğe ON DELETE CASCADE ile bağlı olan kanal
// yayını ve öznitelik değerleri onunla birlikte uçuyordu. Kullanıcı
// yalnız ürün başlığını düzeltse bile pazaryeri bilgileri siliniyordu.
func TestEndToEndProductUpdateKeepsChannelRows(t *testing.T) {
	s := setupChannelScenario(t)
	ctx := context.Background()

	productID := s.threeVariantProduct(t)
	tyTemplate := s.template(t, "trendyol", partnerA)

	if _, err := s.saveChannels.Handle(ctx,
		&command.SaveChannelSetupRequest{
			ProductID: productID, SellerID: sellerID,
			Targets: []command.ChannelTargetInput{
				{Channel: "trendyol", TargetPartnerID: partnerA,
					TemplateID: tyTemplate, ChannelCategoryExternalID: "1"},
			},
		}); err != nil {
		t.Fatalf("kanal kurulumu yazılamadı: %v", err)
	}

	urun := s.katalog.urunuOku(productID)
	onceki := []string{}
	for _, v := range dizi(urun, "variants") {
		onceki = append(onceki, metin(v, "id"))
	}

	// EKRANIN YAPTIĞI: kimlikleri ve kalem bağlarını geri göndererek
	// yalnız başlığı değiştiriyor.
	s.katalog.urunuGuncelle(productID, "Panduf — düzeltilmiş", urun,
		varyantGovdeleri(urun))

	// KİMLİKLER DEĞİŞMEDİ.
	sonra := s.katalog.urunuOku(productID)
	for i, v := range dizi(sonra, "variants") {
		if metin(v, "id") != onceki[i] {
			t.Fatalf("%d. varyantın kimliği değişti: %s -> %s",
				i+1, onceki[i], metin(v, "id"))
		}
	}

	// KANAL YAYINLARI DURUYOR.
	var kalan int
	if err := s.pool.Pool.QueryRow(ctx, `
		SELECT count(*) FROM listing.channel_publications`).
		Scan(&kalan); err != nil {
		t.Fatalf("satır sayılamadı: %v", err)
	}
	if kalan != 3 {
		t.Fatalf("güncellemeden sonra %d kanal satırı, 3 bekleniyordu",
			kalan)
	}
}

// VARYANT ÇIKARILINCA YALNIZ ONUN SATIRI DÜŞÜYOR (ADR-0052).
func TestEndToEndUpdateDropsOnlyRemovedVariant(t *testing.T) {
	s := setupChannelScenario(t)
	ctx := context.Background()

	productID := s.threeVariantProduct(t)
	tyTemplate := s.template(t, "trendyol", partnerA)

	if _, err := s.saveChannels.Handle(ctx,
		&command.SaveChannelSetupRequest{
			ProductID: productID, SellerID: sellerID,
			Targets: []command.ChannelTargetInput{
				{Channel: "trendyol", TargetPartnerID: partnerA,
					TemplateID: tyTemplate, ChannelCategoryExternalID: "1"},
			},
		}); err != nil {
		t.Fatalf("kanal kurulumu yazılamadı: %v", err)
	}

	urun := s.katalog.urunuOku(productID)

	// ÜÇÜNCÜ VARYANT GÖNDERİLMİYOR: çıkarılan varyantın satırı düşmeli,
	// ötekilerinki durmalı (ADR-0052).
	govdeler := varyantGovdeleri(urun)
	s.katalog.urunuGuncelle(productID, "Panduf", urun, govdeler[:2])

	var kalan int
	if err := s.pool.Pool.QueryRow(ctx, `
		SELECT count(*) FROM listing.channel_publications`).
		Scan(&kalan); err != nil {
		t.Fatalf("satır sayılamadı: %v", err)
	}
	if kalan != 2 {
		t.Fatalf("%d kanal satırı kaldı, 2 bekleniyordu", kalan)
	}
}

// AYNI SATICININ AYNI KANALDA AYNI ADDA İKİ ŞABLONU OLAMIYOR.
func TestEndToEndTemplateNameIsUniquePerPartnerAndChannel(t *testing.T) {
	s := setupChannelScenario(t)
	ctx := context.Background()

	if _, err := s.upsertTmpl.Handle(ctx,
		&command.UpsertTransferTemplateRequest{
			SellerID: sellerID, TargetPartnerID: partnerA,
			Channel: "trendyol", Name: "Standart",
		}); err != nil {
		t.Fatalf("şablon açılamadı: %v", err)
	}

	_, err := s.upsertTmpl.Handle(ctx,
		&command.UpsertTransferTemplateRequest{
			SellerID: sellerID, TargetPartnerID: partnerA,
			Channel: "trendyol", Name: "Standart",
		})
	if err == nil {
		t.Fatalf("aynı adda ikinci şablon kabul edildi")
	}

	// BAŞKA SATICIDA AYNI AD SERBEST: şablon satıcıya ait.
	if _, err := s.upsertTmpl.Handle(ctx,
		&command.UpsertTransferTemplateRequest{
			SellerID: sellerID, TargetPartnerID: partnerB,
			Channel: "trendyol", Name: "Standart",
		}); err != nil {
		t.Fatalf("başka satıcıda aynı ad reddedildi: %v", err)
	}
}

// ÜRÜN SİLİNİNCE KANAL KURULUMU DA DÜŞÜYOR.
func TestEndToEndDeletingProductRemovesChannelSetup(t *testing.T) {
	s := setupChannelScenario(t)
	ctx := context.Background()

	productID := s.threeVariantProduct(t)
	tyTemplate := s.template(t, "trendyol", partnerA)

	if _, err := s.saveChannels.Handle(ctx,
		&command.SaveChannelSetupRequest{
			ProductID: productID, SellerID: sellerID,
			Targets: []command.ChannelTargetInput{
				{Channel: "trendyol", TargetPartnerID: partnerA,
					TemplateID: tyTemplate, ChannelCategoryExternalID: "1"},
			},
		}); err != nil {
		t.Fatalf("kanal kurulumu yazılamadı: %v", err)
	}

	if _, err := s.pool.Pool.Exec(ctx, `
		DELETE FROM catalog.products WHERE id = $1`, productID); err != nil {
		t.Fatalf("ürün silinemedi: %v", err)
	}

	for _, table := range []string{
		"catalog.product_variants",
		"listing.channel_publications",
		"listing.product_channel_targets",
		"catalog.product_images",
	} {
		var n int
		if err := s.pool.Pool.QueryRow(ctx,
			`SELECT count(*) FROM `+table).Scan(&n); err != nil {
			t.Fatalf("%s sayılamadı: %v", table, err)
		}
		if n != 0 {
			t.Errorf("%s içinde %d satır kaldı", table, n)
		}
	}
}

// ── 13.1 · Tam akış: üç varyant, iki kanal, bir elle değişiklik ───────────

// TestEndToEndFullFlowKeepsManualValueAcrossTwoChannels, 13.1'in tarif
// ettiği akışın tamamını tek testte koşturur: ürün açılıyor, üç varyant
// yazılıyor, iki kanal seçiliyor, altı kanal satırı üretiliyor, birinin
// bir alanı elle değiştiriliyor, kayıt okunuyor.
//
// ÜST TESTLERDEN FARKI: oradakiler parçaları ayrı ayrı sınıyor (satır
// sayısı bir testte, elle yazılanın korunması başka bir testte). Buradaki
// değer BİRLİKTE olması — elle yazılan değerin yalnız kendi varyantının
// kendi kanalına yazıldığı, komşu satırlara bulaşmadığı ancak iki kanal
// birden varken görülüyor.
func TestEndToEndFullFlowKeepsManualValueAcrossTwoChannels(t *testing.T) {
	s := setupChannelScenario(t)
	ctx := context.Background()

	productID := s.threeVariantProduct(t)
	tyTemplate := s.template(t, "trendyol", partnerA)
	hbTemplate := s.template(t, "hepsiburada", partnerA)

	elle := "ELLE-SKU-2"
	if _, err := s.saveChannels.Handle(ctx,
		&command.SaveChannelSetupRequest{
			ProductID: productID, SellerID: sellerID,
			Targets: []command.ChannelTargetInput{
				{Channel: "trendyol", TargetPartnerID: partnerA,
					TemplateID: tyTemplate, ChannelCategoryExternalID: "1"},
				{Channel: "hepsiburada", TargetPartnerID: partnerA,
					TemplateID: hbTemplate, ChannelCategoryExternalID: "2"},
			},
			Values: []command.ChannelValueInput{
				{VariantPosition: 2, Channel: "hepsiburada",
					MerchantSKU: &elle},
			},
		}); err != nil {
		t.Fatalf("kanal kurulumu yazılamadı: %v", err)
	}

	setup, err := s.readChannels.Handle(ctx, &query.GetChannelSetupRequest{
		ProductID: productID, SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("kanal kurulumu okunamadı: %v", err)
	}

	if len(setup.Targets) != 2 {
		t.Fatalf("hedef sayısı %d, 2 bekleniyordu", len(setup.Targets))
	}
	if len(setup.Values) != 6 {
		t.Fatalf("kanal satırı %d, 6 bekleniyordu", len(setup.Values))
	}

	seen := 0
	for _, v := range setup.Values {
		isTarget := v.VariantPosition == 2 && v.Channel == "hepsiburada"
		if isTarget {
			seen++
			if v.MerchantSKU != elle {
				t.Errorf("elle yazılan değer korunmadı: %q", v.MerchantSKU)
			}
			if !v.Overridden.MerchantSKU {
				t.Error("elle yazılmış işareti kaybolmuş")
			}
			continue
		}
		// KOMŞU SATIRLARA BULAŞMAMALI.
		if v.MerchantSKU == elle {
			t.Errorf("elle yazılan değer %d. varyantın %s satırına da yazıldı",
				v.VariantPosition, v.Channel)
		}
		if v.Overridden.MerchantSKU {
			t.Errorf("%d. varyantın %s satırı yanlışlıkla elle yazılmış "+
				"işaretlendi", v.VariantPosition, v.Channel)
		}
	}
	if seen != 1 {
		t.Fatalf("hedef satır %d kez bulundu, 1 bekleniyordu", seen)
	}
}

// ── 13.2 · Ortak değer değişince türetilmiş yenileniyor ──────────────────

// TestEndToEndCommonValueChangeRefreshesDerivedButKeepsManual, ortak
// değerin (varyantın kendi satış fiyatının) değişmesinin türetilmiş kanal
// değerini yenilediğini, elle yazılmış alanı ise YENİLEMEDİĞİNİ doğrular.
//
// Bu testin kırılması iki yönden de ağır:
//   - türetilmiş yenilenmezse kanala eski fiyat gider, kullanıcı ekranda
//     yeni fiyatı görür
//   - elle yazılan yenilenirse kullanıcının düzeltmesi sessizce geri alınır
func TestEndToEndCommonValueChangeRefreshesDerivedButKeepsManual(t *testing.T) {
	s := setupChannelScenario(t)
	ctx := context.Background()

	productID := s.threeVariantProduct(t)
	tyTemplate := s.template(t, "trendyol", partnerA)

	elle := "199"
	targets := []command.ChannelTargetInput{
		{Channel: "trendyol", TargetPartnerID: partnerA,
			TemplateID: tyTemplate, ChannelCategoryExternalID: "1"},
	}
	values := []command.ChannelValueInput{
		{VariantPosition: 2, Channel: "trendyol", SalePrice: &elle},
	}

	if _, err := s.saveChannels.Handle(ctx,
		&command.SaveChannelSetupRequest{
			ProductID: productID, SellerID: sellerID,
			Targets: targets, Values: values,
		}); err != nil {
		t.Fatalf("ilk kanal kurulumu yazılamadı: %v", err)
	}

	// ORTAK DEĞER DEĞİŞİYOR: birinci varyantın satış fiyatı 100'den
	// 150'ye çıkıyor, ikincininki 100'de kalıyor.
	urun := s.katalog.urunuOku(productID)
	govdeler := varyantGovdeleri(urun)
	govdeler[0]["sale_price"] = "150"
	s.katalog.urunuGuncelle(productID, "Panduf — düzeltilmiş", urun,
		govdeler)

	// Ekran aynı kurulumu yeniden kaydediyor: elle yazılan hâlâ
	// gönderiliyor, türetilmişler sunucuda baştan hesaplanıyor.
	if _, err := s.saveChannels.Handle(ctx,
		&command.SaveChannelSetupRequest{
			ProductID: productID, SellerID: sellerID,
			Targets: targets, Values: values,
		}); err != nil {
		t.Fatalf("ikinci kanal kurulumu yazılamadı: %v", err)
	}

	setup, err := s.readChannels.Handle(ctx, &query.GetChannelSetupRequest{
		ProductID: productID, SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("kanal kurulumu okunamadı: %v", err)
	}

	var birinci, ikinci *application.ChannelValueView
	for i := range setup.Values {
		switch setup.Values[i].VariantPosition {
		case 1:
			birinci = &setup.Values[i]
		case 2:
			ikinci = &setup.Values[i]
		}
	}
	if birinci == nil || ikinci == nil {
		t.Fatal("iki varyantın kanal satırı da dönmedi")
	}

	if birinci.SalePrice != "150" {
		t.Errorf("türetilmiş fiyat yenilenmedi: %q", birinci.SalePrice)
	}
	if birinci.Overridden.SalePrice {
		t.Error("türetilmiş alan elle yazılmış işaretlendi")
	}
	if ikinci.SalePrice != elle {
		t.Errorf("elle yazılan fiyat ortak değerle ezildi: %q",
			ikinci.SalePrice)
	}
	if !ikinci.Overridden.SalePrice {
		t.Error("elle yazılmış işareti kaybolmuş")
	}
}

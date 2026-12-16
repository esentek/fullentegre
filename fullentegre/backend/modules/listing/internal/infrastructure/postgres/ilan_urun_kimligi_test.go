// ROL:     DRIVEN ADAPTER
//          İlan satırının KENDİ ürün atfının gerçek PostgreSQL ile testi
//          (ADR-0055 §2).
// KALIP:   -

package postgres_test

import (
	"context"
	"strings"
	"testing"

	"fullentegre/modules/listing"
	"fullentegre/modules/listing/internal/application/command"
	"fullentegre/modules/listing/internal/domain"
)

// urunKimligiAdimi, bu dosyanın sınadığı şema adımı.
const urunKimligiAdimi = "002_ilan_urun_kimligi.up.sql"

// ÜRÜN KİMLİĞİ OLMAYAN İLAN SATIRI YAZILAMIYOR.
//
// Bu testin kırılması, atfı boş bir ilan satırının sessizce yazılması
// demek: satır hiçbir ürün sorgusuna girmez ve kullanıcı ürününün neden
// pazaryerinde görünmediğini günler sonra arar. Kısıt veritabanında
// duruyor — koddaki bir unutma yazma anında kesiliyor.
func TestIlanSatiriUrunKimligiOlmadanYazilamiyor(t *testing.T) {
	s := setupChannelScenario(t)
	ctx := context.Background()

	productID := s.threeVariantProduct(t)
	variantID := s.ilkVaryant(t, productID)

	pub, err := domain.NewChannelPublication(s.ids.NewID(), sellerID,
		variantID, "trendyol")
	if err != nil {
		t.Fatalf("ilan satırı kurulamadı: %v", err)
	}
	pub.TargetPartnerID = partnerA
	// ProductID BİLEREK BOŞ.

	err = s.publications.Replace(ctx, sellerID, productID,
		[]domain.ChannelPublication{*pub})
	if err == nil {
		t.Fatal("ürün kimliği olmayan ilan satırı kabul edildi")
	}
	if !strings.Contains(err.Error(), "product_id") {
		t.Errorf("hata product_id kısıtından gelmiyor: %v", err)
	}

	var n int
	if err := s.pool.Pool.QueryRow(ctx, `
		SELECT count(*) FROM listing.channel_publications`).
		Scan(&n); err != nil {
		t.Fatalf("satır sayılamadı: %v", err)
	}
	if n != 0 {
		t.Errorf("%d satır yazılmış, işlem geri alınmalıydı", n)
	}
}

// "BU ÜRÜNÜN İLANLARI" SORGUSU KATALOG'UN TABLOSUNA HİÇ BAKMIYOR.
//
// Sorgu eskiden `catalog.product_variants` ile birleşip ürünü oradan
// buluyordu. Test o bağı şöyle kesiyor: satırların ürün atfı İKİNCİ
// ürüne çevriliyor, varyantları ise BİRİNCİ ürüne bağlı kalıyor. İki
// kaynak bilerek çelişiyor ve sorgu satırın kendi atfını izliyorsa
// satırlar ikinci üründen dönüyor.
//
// JOIN geri gelirse bu test düşer: satırlar yine birinci üründen dönerdi.
func TestForProductKatalogaBakmadanSuzuyor(t *testing.T) {
	s := setupChannelScenario(t)
	ctx := context.Background()

	birinci := s.threeVariantProduct(t)
	ikinci := s.katalog.urunAc("Terlik", s.quantity, s.category, s.brand,
		[]string{"8690000000041"})

	tyTemplate := s.template(t, "trendyol", partnerA)
	if _, err := s.saveChannels.Handle(ctx,
		&command.SaveChannelSetupRequest{
			ProductID: birinci, SellerID: sellerID,
			Targets: []command.ChannelTargetInput{
				{Channel: "trendyol", TargetPartnerID: partnerA,
					TemplateID: tyTemplate, ChannelCategoryExternalID: "1"},
			},
		}); err != nil {
		t.Fatalf("kanal kurulumu yazılamadı: %v", err)
	}

	rows, err := s.publications.ForProduct(ctx, sellerID, birinci)
	if err != nil {
		t.Fatalf("ilanlar okunamadı: %v", err)
	}
	if len(rows) != 3 {
		t.Fatalf("%d ilan satırı var, 3 bekleniyordu", len(rows))
	}
	for _, row := range rows {
		if row.ProductID != birinci {
			t.Errorf("satırın ürün atfı %q, %q bekleniyordu",
				row.ProductID, birinci)
		}
	}

	// ATIF İKİNCİ ÜRÜNE ÇEVRİLİYOR, VARYANTLAR BİRİNCİDE KALIYOR.
	if _, err := s.pool.Pool.Exec(ctx, `
		UPDATE listing.channel_publications
		   SET product_id = $1
		 WHERE seller_id = $2 AND product_id = $3`,
		ikinci, sellerID, birinci); err != nil {
		t.Fatalf("ürün atfı değiştirilemedi: %v", err)
	}

	rows, err = s.publications.ForProduct(ctx, sellerID, ikinci)
	if err != nil {
		t.Fatalf("ikinci ürünün ilanları okunamadı: %v", err)
	}
	if len(rows) != 3 {
		t.Fatalf("ikinci üründe %d satır var, 3 bekleniyordu — sorgu hâlâ "+
			"Katalog'un varyant tablosundan süzüyor", len(rows))
	}

	rows, err = s.publications.ForProduct(ctx, sellerID, birinci)
	if err != nil {
		t.Fatalf("birinci ürünün ilanları okunamadı: %v", err)
	}
	if len(rows) != 0 {
		t.Errorf("birinci üründe %d satır kaldı, 0 bekleniyordu", len(rows))
	}
}

// GÖÇ VAR OLAN SATIRLARIN ÜRÜN KİMLİĞİNİ DOLDURUYOR.
//
// Kolon boş eklenseydi bütün eski ilanlar hiçbir ürün sorgusuna girmez,
// ekran kurulumu yapılmış ürünleri kurulumsuz gösterirdi. Test göç
// öncesi hâli kolonu düşürerek kuruyor ve adımı yeniden koşuyor.
func TestGocVarOlanIlanlaraUrunKimligiYaziyor(t *testing.T) {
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

	// GÖÇ ÖNCESİ HÂL: kolon yok, satırlar duruyor.
	if _, err := s.pool.Pool.Exec(ctx, `
		ALTER TABLE listing.channel_publications
		    DROP COLUMN product_id`); err != nil {
		t.Fatalf("kolon düşürülemedi: %v", err)
	}

	s.gocuKos(t, urunKimligiAdimi)

	var dolu int
	if err := s.pool.Pool.QueryRow(ctx, `
		SELECT count(*) FROM listing.channel_publications
		 WHERE product_id = $1`, productID).Scan(&dolu); err != nil {
		t.Fatalf("doldurulan satırlar sayılamadı: %v", err)
	}
	if dolu != 3 {
		t.Errorf("%d satırın ürün kimliği dolduruldu, 3 bekleniyordu", dolu)
	}

	// ADIM TEKRAR KOŞABİLİR: testler aynı adımı iki kez çalıştırıyor.
	s.gocuKos(t, urunKimligiAdimi)

	rows, err := s.publications.ForProduct(ctx, sellerID, productID)
	if err != nil {
		t.Fatalf("ilanlar okunamadı: %v", err)
	}
	if len(rows) != 3 {
		t.Errorf("göçten sonra %d satır okundu, 3 bekleniyordu", len(rows))
	}
}

// ÜRÜNÜ BULUNAMAYAN SATIR GÖÇÜ DÜŞÜRMÜYOR, SİLİNİYOR.
//
// Yetim satır zaten hiçbir işe girmiyor: gönderim, mutabakat ve ekran
// hepsi varyant üzerinden yürüyor. Göçü düşürmek, kullanılmayan bir satır
// yüzünden bütün kurulumu durdurmak olurdu.
func TestGocYetimIlanSatirlariniSiliyor(t *testing.T) {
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

	// GÖÇ ÖNCESİ HÂL + YETİM SATIR.
	//
	// Yabancı anahtarlar da düşürülüyor: duran şemada varyantı olmayan
	// satır zaten doğamıyor. Göçteki silme adımı, eski kurulumlardan
	// kalmış ya da elle bozulmuş veriye karşı duruyor.
	if _, err := s.pool.Pool.Exec(ctx, `
		ALTER TABLE listing.channel_publications
		    DROP COLUMN product_id`); err != nil {
		t.Fatalf("kolon düşürülemedi: %v", err)
	}
	if _, err := s.pool.Pool.Exec(ctx, `
		DO $$
		DECLARE kisit text;
		BEGIN
		    FOR kisit IN
		        SELECT conname FROM pg_constraint
		         WHERE conrelid = 'listing.channel_publications'::regclass
		           AND contype = 'f'
		    LOOP
		        EXECUTE format(
		            'ALTER TABLE listing.channel_publications '
		            'DROP CONSTRAINT %I', kisit);
		    END LOOP;
		END
		$$`); err != nil {
		t.Fatalf("yabancı anahtarlar düşürülemedi: %v", err)
	}
	if _, err := s.pool.Pool.Exec(ctx, `
		INSERT INTO listing.channel_publications
		    (id, seller_id, variant_id, channel, target_partner_id)
		VALUES (gen_random_uuid(), $1, gen_random_uuid(), 'trendyol', $2)`,
		sellerID, partnerA); err != nil {
		t.Fatalf("yetim satır yazılamadı: %v", err)
	}

	s.gocuKos(t, urunKimligiAdimi)

	var toplam int
	if err := s.pool.Pool.QueryRow(ctx, `
		SELECT count(*) FROM listing.channel_publications`).
		Scan(&toplam); err != nil {
		t.Fatalf("satırlar sayılamadı: %v", err)
	}
	if toplam != 3 {
		t.Errorf("göçten sonra %d satır kaldı, 3 bekleniyordu", toplam)
	}
}

// ── Koşum ─────────────────────────────────────────────────────────────

// ilkVaryant, ürünün ilk varyantının kimliğini Katalog'un ucundan okur.
func (s channelScenario) ilkVaryant(t *testing.T, productID string) string {
	t.Helper()

	varyantlar := dizi(s.katalog.urunuOku(productID), "variants")
	if len(varyantlar) == 0 {
		t.Fatalf("ürünün varyantı yok")
	}
	return metin(varyantlar[0], "id")
}

// gocuKos, bir şema adımının ileri yönünü elle çalıştırır.
//
// NEDEN ELLE: `pkg/database` göç defterini baştan koşuyor ve tek bir
// adımı yeniden çalıştırma yolu sunmuyor. Test adımın dosyasını okuyup
// aynı SQL'i çalıştırıyor — sınanan şey üretimde koşan dosyanın
// kendisi.
func (s channelScenario) gocuKos(t *testing.T, ad string) {
	t.Helper()

	sql, err := listing.MigrationFile(ad)
	if err != nil {
		t.Fatalf("%s okunamadı: %v", ad, err)
	}
	if _, err := s.pool.Pool.Exec(context.Background(),
		string(sql)); err != nil {
		t.Fatalf("%s koşulamadı: %v", ad, err)
	}
}

// ROL:     DRIVEN ADAPTER
//          Bağlanmamış ilanların gerçek PostgreSQL ile testi: NOT NULL
//          engelinin kalkması, bağlama ve kayıt sahipliği
//          (change 20 · 11.1, 11.4).
// KALIP:   -

package postgres_test

import (
	"context"
	"testing"

	"fullentegre/modules/listing/internal/application/command"
	"fullentegre/modules/listing/internal/application/query"
	"fullentegre/modules/listing/internal/domain"
	"fullentegre/modules/listing/internal/infrastructure/gateway"
	"fullentegre/modules/listing/internal/infrastructure/postgres"
)

// baslikliIlan, pazaryerinden çekilmiş bir ilan üretir.
func baslikliIlan(id, barkod, sku string) domain.UnlinkedListing {
	stok := int64(7)
	fiyat := domain.Money(129900)
	return domain.UnlinkedListing{
		ID:              id,
		SellerID:        sellerID,
		Channel:         "trendyol",
		TargetPartnerID: partnerA,
		ExternalKey:     barkod,
		ExternalID:      barkod,
		Barcode:         barkod,
		MerchantSKU:     sku,
		ListingTitle:    "Pazaryerindeki başlık",
		ExternalStatus:  "pendingApproval",
		StatusReason:    "Marka onayı bekleniyor",
		Stock:           &stok,
		SalePrice:       &fiyat,
		ImageURL:        "https://ornek/1.jpg",
		RawState:        []byte(`{"status":"pendingApproval"}`),
	}
}

// BİZDE KARŞILIĞI OLMAYAN İLAN SAKLANABİLİYOR.
//
// change 20 · 11'İN BÜTÜN SEBEBİ BU. Daha önce
// `listing.channel_publications` satırı `variant_id` ve `product_id`
// kolonlarını NOT NULL taşıyordu; pazaryerinde olup bizde karşılığı
// olmayan bir ilan HİÇBİR YERDE saklanamıyordu. Bu testin kırılması, o
// engelin geri gelmesi demek.
func TestBaglanmamisIlanSaklanabiliyor(t *testing.T) {
	s := setupChannelScenario(t)
	ctx := context.Background()
	kutu := postgres.NewUnlinkedListingRepo(s.pool.Pool)

	// VARYANTI VE ÜRÜNÜ YOK: tam da saklanamayan durum.
	if err := kutu.UpsertBatch(ctx, []domain.UnlinkedListing{
		baslikliIlan(s.ids.NewID(), "8690000000101", "SKU-101"),
	}); err != nil {
		t.Fatalf("bağlanmamış ilan yazılamadı: %v", err)
	}

	rows, total, err := kutu.List(ctx, sellerID, "", 50, 0)
	if err != nil {
		t.Fatalf("bağlanmamış ilanlar okunamadı: %v", err)
	}
	if total != 1 || len(rows) != 1 {
		t.Fatalf("satır %d (toplam %d), 1 bekleniyordu", len(rows), total)
	}

	u := rows[0]
	// HAM VERİ OLDUĞU GİBİ DÖNÜYOR (ADR-0054 §1, §4).
	if u.ExternalStatus != "pendingApproval" {
		t.Errorf("ham statü %q", u.ExternalStatus)
	}
	if u.StatusReason != "Marka onayı bekleniyor" {
		t.Errorf("sebep metni %q", u.StatusReason)
	}
	if u.ListingTitle != "Pazaryerindeki başlık" {
		t.Errorf("başlık %q", u.ListingTitle)
	}
	if u.ImageURL != "https://ornek/1.jpg" {
		t.Errorf("görsel %q", u.ImageURL)
	}
	// STOK VE FİYAT PAZARYERİNDEKİ DEĞERLER.
	if u.Stock == nil || *u.Stock != 7 {
		t.Errorf("stok %v, 7 bekleniyordu", u.Stock)
	}
	if u.SalePrice == nil || u.SalePrice.String() != "12.99" {
		t.Errorf("fiyat %v", u.SalePrice)
	}
	if len(u.RawState) == 0 {
		t.Error("ham gövde saklanmadı")
	}
}

// AYNI İLAN İKİNCİ TURDA İKİNCİ SATIR AÇMIYOR.
//
// Çekme işi her turda mağazanın tamamını yeniden okuyor. Tekillik
// anahtarı tutmasaydı tablo her saat bir kat daha şişerdi ve ekranda
// aynı ilan onlarca kez görünürdü.
func TestAyniIlanIkinciTurdaTazeleniyor(t *testing.T) {
	s := setupChannelScenario(t)
	ctx := context.Background()
	kutu := postgres.NewUnlinkedListingRepo(s.pool.Pool)

	ilk := baslikliIlan(s.ids.NewID(), "8690000000102", "SKU-102")
	if err := kutu.UpsertBatch(ctx,
		[]domain.UnlinkedListing{ilk}); err != nil {
		t.Fatalf("ilk tur yazılamadı: %v", err)
	}

	// İKİNCİ TUR: AYNI İLAN, YENİ KİMLİK VE DEĞİŞMİŞ STATÜ.
	ikinci := baslikliIlan(s.ids.NewID(), "8690000000102", "SKU-102")
	ikinci.ExternalStatus = "onSale"
	yeniStok := int64(0)
	ikinci.Stock = &yeniStok
	if err := kutu.UpsertBatch(ctx,
		[]domain.UnlinkedListing{ikinci}); err != nil {
		t.Fatalf("ikinci tur yazılamadı: %v", err)
	}

	rows, total, err := kutu.List(ctx, sellerID, "", 50, 0)
	if err != nil {
		t.Fatalf("liste okunamadı: %v", err)
	}
	if total != 1 || len(rows) != 1 {
		t.Fatalf("satır %d (toplam %d), 1 bekleniyordu — tekillik "+
			"anahtarı tutmuyor", len(rows), total)
	}
	// STATÜ TAZELENDİ: pazaryerinde değişen değer ekranda bayat
	// kalmamalı.
	if rows[0].ExternalStatus != "onSale" {
		t.Errorf("statü tazelenmedi: %q", rows[0].ExternalStatus)
	}
	if rows[0].Stock == nil || *rows[0].Stock != 0 {
		t.Errorf("stok tazelenmedi: %v", rows[0].Stock)
	}
}

// İKİ MAĞAZADAKİ AYNI BARKOD AYRI SATIR.
//
// Hedef satıcı anahtarda olmasaydı iki mağazanın aynı ürünü tek satırı
// paylaşır ve biri ötekinin statüsünü ezerdi (ADR-0048).
func TestIkiMagazadakiAyniBarkodAyriSatir(t *testing.T) {
	s := setupChannelScenario(t)
	ctx := context.Background()
	kutu := postgres.NewUnlinkedListingRepo(s.pool.Pool)

	a := baslikliIlan(s.ids.NewID(), "8690000000103", "SKU-103")
	b := baslikliIlan(s.ids.NewID(), "8690000000103", "SKU-103")
	b.TargetPartnerID = partnerB

	if err := kutu.UpsertBatch(ctx,
		[]domain.UnlinkedListing{a, b}); err != nil {
		t.Fatalf("yazılamadı: %v", err)
	}

	_, total, err := kutu.List(ctx, sellerID, "", 50, 0)
	if err != nil {
		t.Fatalf("liste okunamadı: %v", err)
	}
	if total != 2 {
		t.Errorf("satır %d, 2 bekleniyordu — hedef satıcı anahtarda "+
			"değil", total)
	}
}

// KANAL SÜZGECİ SUNUCUDA ÇALIŞIYOR.
func TestBaglanmamisIlanKanalaGoreSuzuluyor(t *testing.T) {
	s := setupChannelScenario(t)
	ctx := context.Background()
	kutu := postgres.NewUnlinkedListingRepo(s.pool.Pool)

	ty := baslikliIlan(s.ids.NewID(), "8690000000104", "SKU-104")
	hb := baslikliIlan(s.ids.NewID(), "8690000000105", "SKU-105")
	hb.Channel = "hepsiburada"

	if err := kutu.UpsertBatch(ctx,
		[]domain.UnlinkedListing{ty, hb}); err != nil {
		t.Fatalf("yazılamadı: %v", err)
	}

	rows, total, err := kutu.List(ctx, sellerID, "hepsiburada", 50, 0)
	if err != nil {
		t.Fatalf("liste okunamadı: %v", err)
	}
	if total != 1 || len(rows) != 1 {
		t.Fatalf("süzülen satır %d (toplam %d), 1 bekleniyordu",
			len(rows), total)
	}
	if rows[0].Channel != "hepsiburada" {
		t.Errorf("yanlış kanal döndü: %q", rows[0].Channel)
	}
}

// BAŞKA FİRMANIN BAĞLANMAMIŞ İLANI GÖRÜNMÜYOR (ADR-0036).
func TestBaglanmamisIlanBaskaFirmayaSizmiyor(t *testing.T) {
	s := setupChannelScenario(t)
	ctx := context.Background()
	kutu := postgres.NewUnlinkedListingRepo(s.pool.Pool)

	baskasi := baslikliIlan(s.ids.NewID(), "8690000000106", "SKU-106")
	baskasi.SellerID = partnerB

	if err := kutu.UpsertBatch(ctx,
		[]domain.UnlinkedListing{baskasi}); err != nil {
		t.Fatalf("yazılamadı: %v", err)
	}

	_, total, err := kutu.List(ctx, sellerID, "", 50, 0)
	if err != nil {
		t.Fatalf("liste okunamadı: %v", err)
	}
	if total != 0 {
		t.Errorf("başka firmanın ilanı listeye sızdı: %d satır", total)
	}
}

// ── Bağlama ───────────────────────────────────────────────────────────

// linkKurulumu, bağlama komutunu gerçek depolarla kurar.
func linkKurulumu(s channelScenario) (*command.LinkListingHandler,
	*postgres.UnlinkedListingRepo) {

	kutu := postgres.NewUnlinkedListingRepo(s.pool.Pool)
	products := gateway.NewCatalogProducts(s.katalog.module)
	return command.NewLinkListingHandler(products, kutu,
		s.publications, s.ids), kutu
}

// BAĞLAMA GELEN KUTUSU KAYDINI TÜKETİP YAYIN AÇIYOR.
//
// Bu testin kırılması, bağlanan ilanın iki listede birden görünmesi ya
// da hiçbirinde görünmemesi demek.
func TestBaglamaGelenKutusunuTuketipYayinAciyor(t *testing.T) {
	s := setupChannelScenario(t)
	ctx := context.Background()
	link, kutu := linkKurulumu(s)

	urunID := s.threeVariantProduct(t)
	urun, err := gateway.NewCatalogProducts(s.katalog.module).
		ForListing(ctx, sellerID, urunID)
	if err != nil {
		t.Fatalf("ürün okunamadı: %v", err)
	}
	varyantID := urun.Variants[0].ID

	ilanID := s.ids.NewID()
	if err := kutu.UpsertBatch(ctx, []domain.UnlinkedListing{
		baslikliIlan(ilanID, "8690000000107", "SKU-107"),
	}); err != nil {
		t.Fatalf("ilan yazılamadı: %v", err)
	}

	if _, err := link.Handle(ctx, &command.LinkListingRequest{
		UnlinkedID: ilanID, SellerID: sellerID,
		ProductID: urunID, VariantID: varyantID,
	}); err != nil {
		t.Fatalf("bağlama hatası: %v", err)
	}

	// GELEN KUTUSU BOŞ: kayıt tüketildi.
	_, total, err := kutu.List(ctx, sellerID, "", 50, 0)
	if err != nil {
		t.Fatalf("liste okunamadı: %v", err)
	}
	if total != 0 {
		t.Errorf("bağlanan ilan gelen kutusunda kaldı: %d satır", total)
	}

	// YAYIN AÇILDI ve pazaryerinin ham verisi taşındı.
	pubs, err := s.publications.ForProduct(ctx, sellerID, urunID)
	if err != nil {
		t.Fatalf("yayınlar okunamadı: %v", err)
	}
	if len(pubs) != 1 {
		t.Fatalf("yayın satırı %d, 1 bekleniyordu", len(pubs))
	}
	p := pubs[0]
	if p.VariantID != varyantID {
		t.Errorf("yayın yanlış varyanta bağlandı: %q", p.VariantID)
	}
	if p.TargetPartnerID != partnerA {
		t.Errorf("hedef satıcı %q, gelen kutusundan gelmeliydi",
			p.TargetPartnerID)
	}
	// HAM STATÜ VE BAŞLIK TAŞINDI: mutabakat döngüsünü beklemeden
	// ekran dolu geliyor.
	if p.ExternalStatus != "pendingApproval" {
		t.Errorf("ham statü taşınmadı: %q", p.ExternalStatus)
	}
	if p.ListingTitle != "Pazaryerindeki başlık" {
		t.Errorf("başlık taşınmadı: %q", p.ListingTitle)
	}
	// KODLAR TAŞINDI: mutabakat döngüsü ilanı bu kodlarla soracak ve
	// kodsuz satırı hiç almıyor.
	if p.Values.Barcode != "8690000000107" {
		t.Errorf("barkod taşınmadı: %q", p.Values.Barcode)
	}
	// FİYAT TAŞINMADI: gelen kutusundaki fiyat PAZARYERİNDEKİ değer,
	// yayın satırındaki ise BİZİM YAZMAK İSTEDİĞİMİZ değer. Kopyalansaydı
	// kullanıcının hiç girmediği bir hedef fiyat girilmiş görünürdü.
	if p.Values.SalePrice != nil {
		t.Errorf("pazaryeri fiyatı yayına kopyalandı: %v",
			p.Values.SalePrice)
	}
}

// BAŞKA SATICININ İLANI BAĞLANAMIYOR (ADR-0036).
//
// Bu testin kırılması, bir firmanın başka bir firmanın ilanını kendi
// ürününe bağlayabilmesi demek.
func TestBaskaSaticininIlaniBaglanamiyor(t *testing.T) {
	s := setupChannelScenario(t)
	ctx := context.Background()
	link, kutu := linkKurulumu(s)

	urunID := s.threeVariantProduct(t)
	urun, err := gateway.NewCatalogProducts(s.katalog.module).
		ForListing(ctx, sellerID, urunID)
	if err != nil {
		t.Fatalf("ürün okunamadı: %v", err)
	}

	// İLAN BAŞKA FİRMANIN.
	ilanID := s.ids.NewID()
	baskasi := baslikliIlan(ilanID, "8690000000108", "SKU-108")
	baskasi.SellerID = partnerB
	if err := kutu.UpsertBatch(ctx,
		[]domain.UnlinkedListing{baskasi}); err != nil {
		t.Fatalf("ilan yazılamadı: %v", err)
	}

	_, err = link.Handle(ctx, &command.LinkListingRequest{
		UnlinkedID: ilanID, SellerID: sellerID,
		ProductID: urunID, VariantID: urun.Variants[0].ID,
	})
	if err == nil {
		t.Fatal("başka satıcının ilanı bağlandı")
	}

	// İLAN YERİNDE: başka firmanın kaydı silinmedi.
	_, total, err := kutu.List(ctx, partnerB, "", 50, 0)
	if err != nil {
		t.Fatalf("liste okunamadı: %v", err)
	}
	if total != 1 {
		t.Errorf("başka firmanın ilanı silindi: %d satır", total)
	}
}

// BAŞKA ÜRÜNÜN VARYANTINA BAĞLANAMIYOR.
//
// Varyantın o ürüne ait olduğu Katalog'un dışa açık yüzünden
// doğrulanıyor; doğrulanmazsa ilan yanlış ürüne atfedilir ve "bu
// ürünün ilanları" sorgusu yanlış satır döndürür.
func TestBaskaUrununVaryantinaBaglanamiyor(t *testing.T) {
	s := setupChannelScenario(t)
	ctx := context.Background()
	link, kutu := linkKurulumu(s)

	birinci := s.threeVariantProduct(t)
	ikinci := s.katalog.urunAc("Sandalet", s.quantity, s.category,
		s.brand, []string{"8690000000109"})

	products := gateway.NewCatalogProducts(s.katalog.module)
	ikinciUrun, err := products.ForListing(ctx, sellerID, ikinci)
	if err != nil {
		t.Fatalf("ürün okunamadı: %v", err)
	}

	ilanID := s.ids.NewID()
	if err := kutu.UpsertBatch(ctx, []domain.UnlinkedListing{
		baslikliIlan(ilanID, "8690000000110", "SKU-110"),
	}); err != nil {
		t.Fatalf("ilan yazılamadı: %v", err)
	}

	// BİRİNCİ ÜRÜN + İKİNCİ ÜRÜNÜN VARYANTI.
	if _, err := link.Handle(ctx, &command.LinkListingRequest{
		UnlinkedID: ilanID, SellerID: sellerID,
		ProductID: birinci, VariantID: ikinciUrun.Variants[0].ID,
	}); err == nil {
		t.Fatal("başka ürünün varyantına bağlandı")
	}
}

// İSTEKTEKİ HEDEF SATICI SATIRDAKİNDEN FARKLIYSA REDDEDİLİYOR.
//
// Sessizce yok sayılsaydı kullanıcı seçtiği mağazanın yazıldığını
// sanırdı; istekteki değerle yazılsaydı ilan hiç bulunmadığı bir
// hesaba bağlanır ve stok güncellemesi her turda "ürün bulunamadı"
// alırdı.
func TestHedefSaticiUyusmazligiReddediliyor(t *testing.T) {
	s := setupChannelScenario(t)
	ctx := context.Background()
	link, kutu := linkKurulumu(s)

	urunID := s.threeVariantProduct(t)
	urun, err := gateway.NewCatalogProducts(s.katalog.module).
		ForListing(ctx, sellerID, urunID)
	if err != nil {
		t.Fatalf("ürün okunamadı: %v", err)
	}

	ilanID := s.ids.NewID()
	if err := kutu.UpsertBatch(ctx, []domain.UnlinkedListing{
		baslikliIlan(ilanID, "8690000000111", "SKU-111"),
	}); err != nil {
		t.Fatalf("ilan yazılamadı: %v", err)
	}

	// SATIRDAKİ HEDEF partnerA; istekte partnerB gidiyor.
	if _, err := link.Handle(ctx, &command.LinkListingRequest{
		UnlinkedID: ilanID, SellerID: sellerID,
		ProductID: urunID, VariantID: urun.Variants[0].ID,
		TargetPartnerID: partnerB,
	}); err == nil {
		t.Fatal("uyuşmayan hedef satıcı kabul edildi")
	}

	// İLAN YERİNDE: reddedilen bağlama kaydı tüketmedi.
	_, total, err := kutu.List(ctx, sellerID, "", 50, 0)
	if err != nil {
		t.Fatalf("liste okunamadı: %v", err)
	}
	if total != 1 {
		t.Errorf("reddedilen bağlamada kayıt tüketildi: %d satır", total)
	}
}

// ── Çekme turu kaydı ──────────────────────────────────────────────────

// BAŞARISIZ TUR İLANLARI SİLMİYOR VE HAM HATAYI SAKLIYOR.
//
// Silinseydi geçici bir jeton hatası kullanıcının bütün listesini
// süpürürdü.
func TestBasarisizTurIlanlariSilmiyor(t *testing.T) {
	s := setupChannelScenario(t)
	ctx := context.Background()
	kutu := postgres.NewUnlinkedListingRepo(s.pool.Pool)
	turlar := postgres.NewChannelPullRunRepo(s.pool.Pool)

	if err := kutu.UpsertBatch(ctx, []domain.UnlinkedListing{
		baslikliIlan(s.ids.NewID(), "8690000000112", "SKU-112"),
	}); err != nil {
		t.Fatalf("ilan yazılamadı: %v", err)
	}

	// BAŞARILI TUR.
	if err := turlar.Save(ctx, domain.ChannelPullRun{
		SellerID: sellerID, Channel: "trendyol",
		TargetPartnerID: partnerA, ListingCount: 1,
	}); err != nil {
		t.Fatalf("tur yazılamadı: %v", err)
	}

	// SONRA BAŞARISIZ TUR.
	const hamHata = "trendyol ilan listesi 401: yetki yok"
	if err := turlar.Save(ctx, domain.ChannelPullRun{
		SellerID: sellerID, Channel: "trendyol",
		TargetPartnerID: partnerA, LastError: hamHata,
	}); err != nil {
		t.Fatalf("tur yazılamadı: %v", err)
	}

	run, err := turlar.ForTarget(ctx, sellerID, "trendyol", partnerA)
	if err != nil {
		t.Fatalf("tur okunamadı: %v", err)
	}
	if run == nil {
		t.Fatal("tur kaydı bulunamadı")
	}
	if run.LastError != hamHata {
		t.Errorf("ham hata metni %q", run.LastError)
	}
	// BAŞARILI TURUN İZİ KORUNUYOR: listenin ne kadar bayat olduğu
	// ekranda buradan okunuyor.
	if run.LastSuccessAt == nil {
		t.Error("başarısız tur, son başarılı turun izini sildi")
	}
	if run.ListingCount != 1 {
		t.Errorf("ilan sayısı %d, 1 bekleniyordu — başarısız tur "+
			"sayıyı sıfırladı", run.ListingCount)
	}

	// İLANLAR YERİNDE.
	_, total, err := kutu.List(ctx, sellerID, "", 50, 0)
	if err != nil {
		t.Fatalf("liste okunamadı: %v", err)
	}
	if total != 1 {
		t.Errorf("başarısız tur ilanları sildi: %d satır", total)
	}
}

// HİÇ TUR KOŞMAMIŞSA nil DÖNÜYOR, hata değil.
func TestTurKaydiYoksaNilDonuyor(t *testing.T) {
	s := setupChannelScenario(t)
	turlar := postgres.NewChannelPullRunRepo(s.pool.Pool)

	run, err := turlar.ForTarget(context.Background(), sellerID,
		"trendyol", partnerA)
	if err != nil {
		t.Fatalf("tur okunamadı: %v", err)
	}
	if run != nil {
		t.Errorf("tur kaydı yokken satır döndü: %+v", run)
	}
}

// ── Mağaza sorgusunun deposu ──────────────────────────────────────────

// ForTarget BAĞLANMAMIŞ VE BAĞLI SATIRLARI AYRI AYRI VERİYOR.
func TestForTargetMagazaninSatirlariniVeriyor(t *testing.T) {
	s := setupChannelScenario(t)
	ctx := context.Background()
	kutu := postgres.NewUnlinkedListingRepo(s.pool.Pool)

	if err := kutu.UpsertBatch(ctx, []domain.UnlinkedListing{
		baslikliIlan(s.ids.NewID(), "8690000000113", "SKU-113"),
		baslikliIlan(s.ids.NewID(), "8690000000114", "ARAMA-114"),
	}); err != nil {
		t.Fatalf("ilan yazılamadı: %v", err)
	}

	rows, err := kutu.ForTarget(ctx, sellerID, "trendyol", partnerA, "")
	if err != nil {
		t.Fatalf("mağaza satırları okunamadı: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("satır %d, 2 bekleniyordu", len(rows))
	}

	// ARAMA SQL'DE: satıcı kodunda da geçiyor.
	arananlar, err := kutu.ForTarget(ctx, sellerID, "trendyol", partnerA,
		"ARAMA")
	if err != nil {
		t.Fatalf("arama hatası: %v", err)
	}
	if len(arananlar) != 1 {
		t.Errorf("arama sonucu %d, 1 bekleniyordu", len(arananlar))
	}
}

// PublishedCodes BAĞLI İLANLARIN KODLARINI VERİYOR.
//
// Çekme işi bununla "bu ilan zaten bizim mi" diye soruyor; yanlış
// cevap aynı ilanın iki listede birden görünmesi demek.
func TestPublishedCodesBagliKodlariVeriyor(t *testing.T) {
	s := setupChannelScenario(t)
	ctx := context.Background()

	urunID := s.threeVariantProduct(t)
	tyTemplate := s.template(t, "trendyol", partnerA)
	if _, err := s.saveChannels.Handle(ctx,
		&command.SaveChannelSetupRequest{
			ProductID: urunID, SellerID: sellerID,
			Targets: []command.ChannelTargetInput{
				{Channel: "trendyol", TargetPartnerID: partnerA,
					TemplateID:                tyTemplate,
					ChannelCategoryExternalID: "1"},
			},
		}); err != nil {
		t.Fatalf("kanal kurulumu yazılamadı: %v", err)
	}

	kodlar, err := s.publications.PublishedCodes(ctx, sellerID,
		"trendyol", partnerA)
	if err != nil {
		t.Fatalf("kodlar okunamadı: %v", err)
	}
	if len(kodlar) == 0 {
		t.Fatal("bağlı ilanların kodları boş döndü")
	}

	// BAŞKA HEDEFTE BOŞ: anahtar mağaza başına.
	digeri, err := s.publications.PublishedCodes(ctx, sellerID,
		"trendyol", partnerB)
	if err != nil {
		t.Fatalf("kodlar okunamadı: %v", err)
	}
	if len(digeri) != 0 {
		t.Errorf("başka mağazanın kodları döndü: %v", digeri)
	}
}

// ── Sorgu katmanı ─────────────────────────────────────────────────────

// SORGU SATICI KİMLİĞİ OLMADAN ÇALIŞMIYOR (ADR-0036).
func TestBaglanmamisIlanSorgusuSaticisizCalismiyor(t *testing.T) {
	s := setupChannelScenario(t)
	kutu := postgres.NewUnlinkedListingRepo(s.pool.Pool)
	h := query.NewListUnlinkedListingsHandler(kutu, nil)

	if _, err := h.Handle(context.Background(),
		&query.ListUnlinkedListingsRequest{}); err == nil {
		t.Fatal("satıcı kimliği olmadan sorgu çalıştı")
	}
}

// SORGU ADAY EŞLEŞMEYİ TAŞIYOR AMA BAĞ KURMUYOR (change 20 · 11.3).
func TestBaglanmamisIlanSorgusuAdayTasiyor(t *testing.T) {
	s := setupChannelScenario(t)
	ctx := context.Background()
	kutu := postgres.NewUnlinkedListingRepo(s.pool.Pool)

	urunID := s.threeVariantProduct(t)
	urun, err := gateway.NewCatalogProducts(s.katalog.module).
		ForListing(ctx, sellerID, urunID)
	if err != nil {
		t.Fatalf("ürün okunamadı: %v", err)
	}

	aday := baslikliIlan(s.ids.NewID(), "8690000000115", "SKU-115")
	aday.CandidateProductID = urunID
	aday.CandidateVariantID = urun.Variants[0].ID
	aday.CandidateSource = domain.CandidateByBarcode
	if err := kutu.UpsertBatch(ctx,
		[]domain.UnlinkedListing{aday}); err != nil {
		t.Fatalf("ilan yazılamadı: %v", err)
	}

	h := query.NewListUnlinkedListingsHandler(kutu, nil)
	out, err := h.Handle(ctx, &query.ListUnlinkedListingsRequest{
		SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("sorgu hatası: %v", err)
	}
	if len(out.Listings) != 1 {
		t.Fatalf("ilan %d, 1 bekleniyordu", len(out.Listings))
	}
	v := out.Listings[0]
	if v.CandidateProductID != urunID {
		t.Errorf("aday ürün %q", v.CandidateProductID)
	}
	if v.CandidateSource != domain.CandidateByBarcode {
		t.Errorf("aday kaynağı %q", v.CandidateSource)
	}
	// ⚠ İLAN HÂLÂ BAĞLANMAMIŞ: aday bağ değil.
	pubs, err := s.publications.ForProduct(ctx, sellerID, urunID)
	if err != nil {
		t.Fatalf("yayınlar okunamadı: %v", err)
	}
	if len(pubs) != 0 {
		t.Errorf("aday kendiliğinden bağlandı: %+v", pubs)
	}
}

// GÖÇ ADIMLARI TEKRAR KOŞABİLİYOR.
//
// Göç defteri bir kez koşuyor ama testler aynı adımı iki kez
// çalıştırıyor ve ikincisinde düşmemeli. Düşerse kurulum sırasında
// yarıda kalan bir göç bir daha hiç tamamlanamaz.
func TestBaglanmamisIlanGocuTekrarKosabiliyor(t *testing.T) {
	s := setupChannelScenario(t)

	for _, ad := range []string{
		"004_baglanmamis_ilanlar.up.sql",
		"005_ilan_cekme_turlari.up.sql",
	} {
		// İKİNCİ KEZ: ilki zaten setupChannelScenario içinde koştu.
		s.gocuKos(t, ad)
	}
}

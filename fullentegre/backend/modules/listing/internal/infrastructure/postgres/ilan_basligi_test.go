// ROL:     DRIVEN ADAPTER
//          İlan başlığının gerçek PostgreSQL ile testi: yazılıyor mu,
//          okunuyor mu, boş gelen değer var olanı eziyor mu
//          (ADR-0054 §1).
// KALIP:   -

package postgres_test

import (
	"context"
	"testing"
	"time"

	"fullentegre/modules/listing/internal/application/command"
	"fullentegre/modules/listing/internal/domain"
)

// ilanBasligiAdimi, bu dosyanın sınadığı şema adımı.
const ilanBasligiAdimi = "003_ilan_basligi.up.sql"

// PAZARYERİNDEN OKUNAN BAŞLIK YAZILIYOR VE GERİ OKUNUYOR.
//
// Bu testin kırılması, masaüstündeki "İLAN BAŞLIĞI" kolonunun her
// satırda boş kalması demek — kolon şemada yokken tam olarak bu
// yaşanıyordu: alan domain'de ve yanıt tipinde vardı, veritabanında
// yoktu ve depo ne yazıyor ne okuyordu.
//
// ÜÇ OKUMA YOLUNUN ÜÇÜ DE SINANIYOR: ekran `ForProduct`'tan, gönderim
// `ByTarget`'tan, mutabakat `DueForReconcile`'dan okuyor. Birinde kolonu
// unutmak, o yoldan geçen her satırı başlıksız getirirdi.
func TestIlanBasligiYazilipOkunuyor(t *testing.T) {
	s := setupChannelScenario(t)
	ctx := context.Background()

	productID := s.threeVariantProduct(t)
	s.ilanKurulumu(t, productID)

	rows, err := s.publications.ForProduct(ctx, sellerID, productID)
	if err != nil {
		t.Fatalf("ilanlar okunamadı: %v", err)
	}
	if len(rows) == 0 {
		t.Fatal("kurulumdan ilan satırı çıkmadı")
	}
	// KURULUMDAN ÇIKAN SATIRIN BAŞLIĞI BOŞ: başlık pazaryerinden
	// geliyor, ekranın kaydından değil.
	if rows[0].ListingTitle != "" {
		t.Errorf("yeni satırın başlığı %q, boş bekleniyordu",
			rows[0].ListingTitle)
	}

	simdi := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	pub := rows[0]
	pub.MarkExternalState("TY-1", "onSale", "Açık Gri T-", nil, nil,
		[]byte(`{"title":"Açık Gri T-"}`), simdi)
	if err := s.publications.SaveState(ctx, sellerID, pub); err != nil {
		t.Fatalf("ilan durumu yazılamadı: %v", err)
	}

	// 1 · EKRANIN YOLU.
	rows, err = s.publications.ForProduct(ctx, sellerID, productID)
	if err != nil {
		t.Fatalf("ilanlar yeniden okunamadı: %v", err)
	}
	bulundu := domain.FindPublication(rows, pub.Key())
	if bulundu == nil {
		t.Fatal("ilan satırı bulunamadı")
	}
	if bulundu.ListingTitle != "Açık Gri T-" {
		t.Errorf("ForProduct başlığı %q", bulundu.ListingTitle)
	}

	// 2 · GÖNDERİMİN YOLU.
	tek, err := s.publications.ByTarget(ctx, sellerID, pub.Key())
	if err != nil {
		t.Fatalf("ilan hedefiyle okunamadı: %v", err)
	}
	if tek == nil {
		t.Fatal("hedefe göre ilan bulunamadı")
	}
	if tek.ListingTitle != "Açık Gri T-" {
		t.Errorf("ByTarget başlığı %q", tek.ListingTitle)
	}

	// 3 · MUTABAKATIN YOLU.
	//
	// BU YOL EN KRİTİĞİ: başlığı yazan döngü satırı buradan okuyor.
	// Kolon burada okunmasaydı döngü her turda boş başlıkla gelir ve
	// kendi yazdığını silerdi.
	sirada, err := s.publications.DueForReconcile(ctx, 50)
	if err != nil {
		t.Fatalf("mutabakat sırası okunamadı: %v", err)
	}
	mutabakat := domain.FindPublication(sirada, pub.Key())
	if mutabakat == nil {
		t.Fatal("ilan mutabakat sırasında yok")
	}
	if mutabakat.ListingTitle != "Açık Gri T-" {
		t.Errorf("DueForReconcile başlığı %q", mutabakat.ListingTitle)
	}
}

// BOŞ GELEN BAŞLIK VAR OLANI EZMİYOR.
//
// Üç durum boş başlık üretiyor ve üçü de "başlık silindi" demek DEĞİL:
// gönderim sonucu okunuyor (o cevapta başlık hiç yok), ilan
// pazaryerinde bulunamıyor (cevap diye bir şey yok), pazaryeri o uçta
// başlığı döndürmüyor. Boş değer yazılsaydı ekrandaki kolon bir tur
// dolu bir tur boş görünürdü.
//
// İKİ KİLİT DE SINANIYOR: domain'deki kural ve deponun SQL'indeki
// `coalesce`. İkincisi, satırı `listing_title` kolonunu hiç okumayan
// bir sorguyla yükleyen çağırana karşı duruyor.
func TestBosBaslikVarOlaniEzmiyor(t *testing.T) {
	s := setupChannelScenario(t)
	ctx := context.Background()

	productID := s.threeVariantProduct(t)
	s.ilanKurulumu(t, productID)

	rows, err := s.publications.ForProduct(ctx, sellerID, productID)
	if err != nil {
		t.Fatalf("ilanlar okunamadı: %v", err)
	}
	if len(rows) == 0 {
		t.Fatal("kurulumdan ilan satırı çıkmadı")
	}

	simdi := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	pub := rows[0]
	pub.MarkExternalState("TY-1", "onSale", "Pazaryerindeki Başlık", nil,
		nil, nil, simdi)
	if err := s.publications.SaveState(ctx, sellerID, pub); err != nil {
		t.Fatalf("ilk durum yazılamadı: %v", err)
	}

	// 1 · DOMAIN KİLİDİ: boş başlıkla işaretlemek alanı değiştirmiyor.
	pub.MarkExternalState("", "archived", "", nil, nil, nil,
		simdi.Add(time.Hour))
	if pub.ListingTitle != "Pazaryerindeki Başlık" {
		t.Fatalf("domain boş başlıkla eziyor: %q", pub.ListingTitle)
	}

	// 2 · YALNIZCA BOŞLUKTAN İBARET BAŞLIK DA BOŞ SAYILIYOR.
	pub.MarkExternalState("", "archived", "   ", nil, nil, nil,
		simdi.Add(2*time.Hour))
	if pub.ListingTitle != "Pazaryerindeki Başlık" {
		t.Fatalf("boşluklu başlık eziyor: %q", pub.ListingTitle)
	}

	// 3 · DEPO KİLİDİ: başlığı BİLEREK boşaltılmış bir nesne yazılıyor.
	//
	// Bu, kolonu okumayan bir çağıranın yaptığı şeyin aynısı. Satır
	// veritabanındaki başlığı korumak zorunda.
	kolonsuz := pub
	kolonsuz.ListingTitle = ""
	kolonsuz.ExternalStatus = "pendingApproval"
	if err := s.publications.SaveState(ctx, sellerID,
		kolonsuz); err != nil {
		t.Fatalf("ikinci durum yazılamadı: %v", err)
	}

	tek, err := s.publications.ByTarget(ctx, sellerID, pub.Key())
	if err != nil {
		t.Fatalf("ilan okunamadı: %v", err)
	}
	if tek == nil {
		t.Fatal("ilan bulunamadı")
	}
	if tek.ListingTitle != "Pazaryerindeki Başlık" {
		t.Errorf("başlık %q, boş yazma onu ezdi", tek.ListingTitle)
	}
	// STATÜ İSE YAZILDI: boş başlık kuralı ötekileri dondurmuyor.
	if tek.ExternalStatus != "pendingApproval" {
		t.Errorf("statü %q, yazılması gerekiyordu", tek.ExternalStatus)
	}
}

// KURULUM KAYDI PAZARYERİNDEN OKUNAN BAŞLIĞI EZMİYOR.
//
// Ekran ürünü yeniden kaydettiğinde kanal satırları `Replace`'ten
// geçiyor. Başlık EKRANIN verisi değil, pazaryerinin verisi: çakışmada
// güncelleme listesinde yok. Bu kırılırsa kullanıcı ürününü her
// düzenlediğinde ilan başlığı siliniyor ve karşılaştırma yapacağı metin
// kayboluyor — aynı hata pazaryeri kimliğinde yaşanmıştı (ADR-0052).
func TestKurulumKaydiBasligiKorunuyor(t *testing.T) {
	s := setupChannelScenario(t)
	ctx := context.Background()

	productID := s.threeVariantProduct(t)
	tyTemplate := s.ilanKurulumu(t, productID)

	rows, err := s.publications.ForProduct(ctx, sellerID, productID)
	if err != nil {
		t.Fatalf("ilanlar okunamadı: %v", err)
	}
	simdi := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	for i := range rows {
		rows[i].MarkExternalState("TY-1", "onSale",
			"Pazaryerindeki Başlık", nil, nil, nil, simdi)
		if err := s.publications.SaveState(ctx, sellerID,
			rows[i]); err != nil {
			t.Fatalf("ilan durumu yazılamadı: %v", err)
		}
	}

	// EKRANIN YAPTIĞI: kurulumu yeniden kaydetmek.
	if _, err := s.saveChannels.Handle(ctx,
		&command.SaveChannelSetupRequest{
			ProductID: productID, SellerID: sellerID,
			Targets: []command.ChannelTargetInput{
				{Channel: "trendyol", TargetPartnerID: partnerA,
					TemplateID:                tyTemplate,
					ChannelCategoryExternalID: "1"},
			},
		}); err != nil {
		t.Fatalf("kurulum yeniden kaydedilemedi: %v", err)
	}

	rows, err = s.publications.ForProduct(ctx, sellerID, productID)
	if err != nil {
		t.Fatalf("ilanlar yeniden okunamadı: %v", err)
	}
	for _, row := range rows {
		if row.ListingTitle != "Pazaryerindeki Başlık" {
			t.Errorf("kurulum kaydından sonra başlık %q",
				row.ListingTitle)
		}
	}
}

// GÖÇ TEKRAR KOŞABİLİYOR VE VAR OLAN SATIRLARI BOZMUYOR.
//
// Göç defteri bir kez koşuyor ama testler aynı adımı iki kez
// çalıştırıyor; ikincisinde düşmemeli. Var olan satırlar kolonu boş
// alıyor ve bu doğru: başlık pazaryerinden okunan veri, Katalog'daki
// tarifin kopyası değil (ADR-0055 §2). Mutabakat döngüsü bir sonraki
// turda dolduruyor.
func TestIlanBasligiGocuTekrarKosabiliyor(t *testing.T) {
	s := setupChannelScenario(t)
	ctx := context.Background()

	productID := s.threeVariantProduct(t)
	s.ilanKurulumu(t, productID)

	// GÖÇ ÖNCESİ HÂL: kolon yok, satırlar duruyor.
	if _, err := s.pool.Pool.Exec(ctx, `
		ALTER TABLE listing.channel_publications
		    DROP COLUMN listing_title`); err != nil {
		t.Fatalf("kolon düşürülemedi: %v", err)
	}

	s.gocuKos(t, ilanBasligiAdimi)
	s.gocuKos(t, ilanBasligiAdimi)

	rows, err := s.publications.ForProduct(ctx, sellerID, productID)
	if err != nil {
		t.Fatalf("göçten sonra ilanlar okunamadı: %v", err)
	}
	if len(rows) != 3 {
		t.Fatalf("göçten sonra %d satır okundu, 3 bekleniyordu",
			len(rows))
	}
	for _, row := range rows {
		if row.ListingTitle != "" {
			t.Errorf("göç satıra başlık uydurdu: %q", row.ListingTitle)
		}
	}
}

// ── Koşum ─────────────────────────────────────────────────────────────

// ilanKurulumu, ürünü tek kanala kurar ve şablon kimliğini verir.
//
// ÜRÜNÜN İLAN SATIRLARI BÖYLE DOĞUYOR: kurulum kaydı varyant × kanal ×
// satıcı başına bir satır açıyor.
func (s channelScenario) ilanKurulumu(t *testing.T,
	productID string) string {

	t.Helper()

	tyTemplate := s.template(t, "trendyol", partnerA)
	if _, err := s.saveChannels.Handle(context.Background(),
		&command.SaveChannelSetupRequest{
			ProductID: productID, SellerID: sellerID,
			Targets: []command.ChannelTargetInput{
				{Channel: "trendyol", TargetPartnerID: partnerA,
					TemplateID:                tyTemplate,
					ChannelCategoryExternalID: "1"},
			},
		}); err != nil {
		t.Fatalf("kanal kurulumu yazılamadı: %v", err)
	}
	return tyTemplate
}

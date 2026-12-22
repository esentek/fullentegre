// ROL:     INBOUND PORT
//          "Satıcı / Pazaryeri Ürünleri" sorgusunun testleri: süzgeç
//          grupları, kova sayıları, sebep süzgeci ve bağlı/bağlanmamış
//          ayrımı (change 20 · 11).
//
//          GERÇEK KANAL ADAPTÖRLERİYLE KOŞUYOR: kova tanımı, izin
//          matrisi ve sınıflandırma kanalın kendi dosyasında ve testin
//          sınadığı şey tam olarak o tabloların ekrana nasıl
//          döndüğü.
// KALIP:   -

package query_test

import (
	"context"
	"testing"
	"time"

	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/application/query"
	"fullentegre/modules/listing/internal/domain"
	"fullentegre/modules/listing/internal/infrastructure/channel"
	"fullentegre/pkg/apperr"
)

const (
	magazaSatici = "11111111-1111-1111-1111-111111111111"
	magazaHedef  = "22222222-2222-2222-2222-222222222222"
)

// ── Sahte depolar ─────────────────────────────────────────────────────

type sahteYayinlar struct {
	application.ChannelPublicationRepository
	satirlar []domain.ChannelPublication
}

func (d *sahteYayinlar) ForTarget(_ context.Context, _, _, _, _ string) (
	[]domain.ChannelPublication, error) {
	return d.satirlar, nil
}

type sahteKutu struct {
	application.UnlinkedListingRepository
	satirlar []domain.UnlinkedListing
}

func (d *sahteKutu) ForTarget(_ context.Context, _, _, _, _ string) (
	[]domain.UnlinkedListing, error) {
	return d.satirlar, nil
}

type sahteTurlar struct{ run *domain.ChannelPullRun }

func (d *sahteTurlar) Save(context.Context, domain.ChannelPullRun) error {
	return nil
}

func (d *sahteTurlar) ForTarget(_ context.Context, _, _, _ string) (
	*domain.ChannelPullRun, error) {
	return d.run, nil
}

type sahteOzetler struct {
	ozetler []application.CatalogProductSummary
}

func (s *sahteOzetler) ByIDs(_ context.Context, _ string, _ []string) (
	[]application.CatalogProductSummary, error) {
	return s.ozetler, nil
}

// sahteMenseKararlari, elle verilmiş menşe kararlarını taklit eder.
type sahteMenseKararlari struct {
	kararlar []application.ListingOriginOverride
}

func (s *sahteMenseKararlari) Set(context.Context, string,
	application.ListingOriginOverride) error {
	return nil
}

func (s *sahteMenseKararlari) ForSeller(context.Context, string) (
	[]application.ListingOriginOverride, error) {
	return s.kararlar, nil
}

// magazaKurulumu, mağaza sorgusunu gerçek kanal adaptörleriyle kurar.
//
// MENŞE KARARLARI SON PARAMETRE, DEĞİŞKEN SAYIDA: çoğu test elle menşe
// kararı sınamıyor ve dördüncü argümandan sonra hiçbir şey vermeden
// çağırıyor; o durumda karar deposu nil kalıyor (menşe yalnız koddan
// türüyor).
func magazaKurulumu(yayinlar []domain.ChannelPublication,
	kutu []domain.UnlinkedListing, ozetler []application.CatalogProductSummary,
	run *domain.ChannelPullRun,
	kararlar ...application.ListingOriginOverrideRepository,
) *query.ListSellerListingsHandler {

	var origins application.ListingOriginOverrideRepository
	if len(kararlar) > 0 {
		origins = kararlar[0]
	}

	return query.NewListSellerListingsHandler(
		&sahteYayinlar{satirlar: yayinlar},
		&sahteKutu{satirlar: kutu},
		&sahteTurlar{run: run},
		&sahteOzetler{ozetler: ozetler},
		nil,
		// GERÇEK MATRİSLER: kova tanımı ve sınıflandırma kanalın kendi
		// dosyasında ve test tam olarak onu sınıyor.
		[]application.ChannelListingActions{
			channel.NewTrendyolListingActions(),
			channel.NewHepsiburadaListingActions(),
			channel.NewN11ListingActions(),
			channel.NewPazaramaListingActions(),
		},
		origins)
}

// yayin, bağlı bir ilan satırı üretir.
func yayin(kanal, hamStatu, barkod string,
	stok int64) domain.ChannelPublication {

	okundu := time.Now().Add(-time.Hour)
	miktar := domain.Quantity(stok) * domain.OneUnit
	fiyat := domain.Money(10000)
	return domain.ChannelPublication{
		ID:              "yayin-" + barkod,
		SellerID:        magazaSatici,
		ProductID:       "urun-1",
		VariantID:       "varyant-" + barkod,
		Channel:         kanal,
		TargetPartnerID: magazaHedef,
		ExternalStatus:  hamStatu,
		// STATÜ OKUNDU: Hepsiburada'nın adsız kovaları bu ayrıma
		// dayanıyor.
		ExternalStatusAt: &okundu,
		Values: domain.ChannelFieldValues{
			Barcode: barkod, Stock: &miktar, SalePrice: &fiyat,
		},
	}
}

// ── Süzgeç grupları ───────────────────────────────────────────────────

// TRENDYOL'UN KOVALARI İÇ İÇE GELİYOR VE ÜST KOVA ÇOCUKLARINI
// TOPLUYOR.
//
// Bu testin kırılması, ekranın yanlış sayı göstermesi demek: kullanıcı
// "Onay Sürecindeki Ürünler" rozetinde gördüğü sayıyla içeri girdiğinde
// başka bir sayı bulur.
func TestTrendyolKovalariUstKovayiTopluyor(t *testing.T) {
	h := magazaKurulumu([]domain.ChannelPublication{
		yayin("trendyol", "onSale", "BK-1", 5),
		yayin("trendyol", "pendingApproval", "BK-2", 3),
		yayin("trendyol", "pendingApproval", "BK-3", 3),
		yayin("trendyol", "rejected", "BK-4", 1),
	}, nil, nil, nil)

	out, err := h.Handle(context.Background(),
		&query.ListSellerListingsRequest{
			SellerID: magazaSatici, Channel: "trendyol",
			TargetPartnerID: magazaHedef,
		})
	if err != nil {
		t.Fatalf("sorgu hatası: %v", err)
	}

	if len(out.Filters) != 1 {
		t.Fatalf("grup sayısı %d, 1 bekleniyordu: %+v",
			len(out.Filters), out.Filters)
	}
	g := out.Filters[0]
	if g.Key != application.ListingFilterKeyStatus {
		t.Errorf("grup anahtarı %q", g.Key)
	}

	onay := kovaBul(t, g.Items, application.ListingGroupApproval)
	// ÜST KOVA = İKİ ÇOCUĞUN TOPLAMI (2 + 1).
	if onay.Count != 3 {
		t.Errorf("onay kovası %d, 3 bekleniyordu", onay.Count)
	}
	bekleyen := kovaBul(t, onay.Children,
		application.ListingDetailPendingApproval)
	if bekleyen.Count != 2 {
		t.Errorf("onay bekleyen %d, 2 bekleniyordu", bekleyen.Count)
	}
	revize := kovaBul(t, onay.Children,
		application.ListingDetailReviseRequired)
	if revize.Count != 1 {
		t.Errorf("revize %d, 1 bekleniyordu", revize.Count)
	}
	// RET ENGEL RENGİNDE: ekran renge kendi karar vermiyor.
	if revize.Tone != application.ListingToneBlocked {
		t.Errorf("revize rozeti %q, engel bekleniyordu", revize.Tone)
	}

	aktif := kovaBul(t, g.Items, application.ListingGroupActive)
	if aktif.Count != 1 {
		t.Errorf("aktif kovası %d, 1 bekleniyordu", aktif.Count)
	}
}

// TRENDYOL KOVA SAYILARI PAZARYERİNİN PANELİNDEN GELİYOR, YEREL
// SAYIMDAN DEĞİL.
//
// Yerel bayrak sayımı Trendyol'un iç kuralını tutturamıyordu: bir ilan
// aynı anda hem arşiv hem kara liste olabiliyor ve biz ham bayrakları
// sayınca panelden sapıyorduk (ham arşiv 6812 vs panel 6801). Çekme turu
// Trendyol'un `status` süzgecinden her kovanın totalElements'ini okuyup
// saklıyor; bu test o sayının yerel sayımı ezdiğini sınıyor. Kırılması,
// ekranın yine panelden sapan kendi sayısını göstermesi demek.
func TestTrendyolKovaSayisiPaneldenGeliyor(t *testing.T) {
	// YEREL SATIRLAR AZ: yerel sayım aktif=1, arşiv=1 verirdi. Panel
	// sayısı bambaşka — hangisinin kazandığı buradan belli.
	h := magazaKurulumu([]domain.ChannelPublication{
		yayin("trendyol", "onSale", "BK-1", 5),
		yayin("trendyol", "archived", "BK-2", 0),
	}, nil, nil, &domain.ChannelPullRun{
		SellerID: magazaSatici, Channel: "trendyol",
		TargetPartnerID: magazaHedef,
		StatusCounts: map[string]int{
			"onSale": 457, "notOnSale": 7229, "archived": 6801,
			"locked": 9, "blacklisted": 635, "unapproved": 8,
		},
	})

	out, err := h.Handle(context.Background(),
		&query.ListSellerListingsRequest{
			SellerID: magazaSatici, Channel: "trendyol",
			TargetPartnerID: magazaHedef,
		})
	if err != nil {
		t.Fatalf("sorgu hatası: %v", err)
	}

	g := out.Filters[0]
	// ÜST KOVALAR en üst düzeyde.
	ustKovalar := map[string]int{
		application.ListingGroupActive:   457,
		application.ListingGroupPassive:  7229,
		application.ListingGroupApproval: 8,
	}
	for kod, sayi := range ustKovalar {
		k := kovaBul(t, g.Items, kod)
		if k.Count != sayi {
			t.Errorf("%s üst kovası %d, panel sayısı %d bekleniyordu",
				kod, k.Count, sayi)
		}
	}

	// ALT KOVALAR Pasif'in çocukları.
	pasif := kovaBul(t, g.Items, application.ListingGroupPassive)
	altKovalar := map[string]int{
		application.ListingDetailArchived:   6801,
		application.ListingDetailLocked:     9,
		application.ListingDetailSaleClosed: 635,
	}
	for kod, sayi := range altKovalar {
		k := kovaBul(t, pasif.Children, kod)
		if k.Count != sayi {
			t.Errorf("%s alt kovası %d, panel sayısı %d bekleniyordu",
				kod, k.Count, sayi)
		}
	}
}

// N11 KOVA SAYILARI DA PAZARYERİNİN PANELİNDEN GELİYOR.
//
// n11 tek statü kullandığı için fazla-sayma yok; ama panel sayısı büyük
// katalogda eksik çekimden doğan sapmayı kapatıyor. Bu test n11'in
// productStatus/saleStatus sayılarının yerel sayımı ezdiğini sınıyor.
func TestN11KovaSayisiPaneldenGeliyor(t *testing.T) {
	h := magazaKurulumu([]domain.ChannelPublication{
		yayin("n11", "Active", "BK-1", 5),
		yayin("n11", "Suspended", "BK-2", 0),
	}, nil, nil, &domain.ChannelPullRun{
		SellerID: magazaSatici, Channel: "n11",
		TargetPartnerID: magazaHedef,
		StatusCounts: map[string]int{
			"Active:On_Sale": 1200, "Active:Out_Of_Stock": 45,
			"Suspended": 30, "InApproval": 8, "InCatalogApproval": 3,
			"CatalogRejected": 2, "Prohibited": 1, "Unlisted": 4,
		},
	})

	out, err := h.Handle(context.Background(),
		&query.ListSellerListingsRequest{
			SellerID: magazaSatici, Channel: "n11",
			TargetPartnerID: magazaHedef,
		})
	if err != nil {
		t.Fatalf("sorgu hatası: %v", err)
	}

	g := out.Filters[0]
	bekle := map[string]int{
		application.ListingGroupActive:      1200,
		application.ListingDetailOutOfStock: 45,
		"Suspended":                         30,
		"InApproval":                        8,
		"InCatalogApproval":                 3,
		"CatalogRejected":                   2,
		"Prohibited":                        1,
		"Unlisted":                          4,
	}
	for kod, sayi := range bekle {
		k := kovaBul(t, g.Items, kod)
		if k.Count != sayi {
			t.Errorf("%s kovası %d, panel sayısı %d bekleniyordu",
				kod, k.Count, sayi)
		}
	}
}

// HEPSİBURADA İKİ AYRI GRUP VERİYOR VE İKİNCİSİNDE ⓘ METNİ VAR.
//
// Sabit "aktif · onay · pasif" üçlüsü Hepsiburada'ya uymuyor: onay
// süreci panelde HİÇ GÖSTERİLMİYOR ve ayrı bir eksen. Bu testin
// kırılması, kullanıcının panelde bulamayacağı bir kovayı ana kovalar
// arasında görmesi demek.
func TestHepsiburadaIkiGrupVeIpucuDonuyor(t *testing.T) {
	h := magazaKurulumu([]domain.ChannelPublication{
		yayin("hepsiburada", "MATCHED", "BK-1", 5),
		yayin("hepsiburada", "MISSING_INFO", "BK-2", 0),
	}, nil, nil, nil)

	out, err := h.Handle(context.Background(),
		&query.ListSellerListingsRequest{
			SellerID: magazaSatici, Channel: "hepsiburada",
			TargetPartnerID: magazaHedef,
		})
	if err != nil {
		t.Fatalf("sorgu hatası: %v", err)
	}

	if len(out.Filters) != 2 {
		t.Fatalf("grup sayısı %d, 2 bekleniyordu", len(out.Filters))
	}

	panel := out.Filters[0]
	if panel.Key != application.ListingFilterKeyStatus {
		t.Errorf("birinci grup %q", panel.Key)
	}
	// PANEL EKSENİNDE ONAY KOVASI YOK: Hepsiburada panelinde
	// gösterilmiyor.
	for _, item := range panel.Items {
		if item.Code == application.ListingGroupApproval {
			t.Errorf("panel grubunda onay kovası var: %+v", item)
		}
	}

	api := out.Filters[1]
	if api.Key != application.ListingFilterKeyAPIStatus {
		t.Errorf("ikinci grup %q", api.Key)
	}
	if api.Label != "API STATÜSÜ" {
		t.Errorf("grup başlığı %q", api.Label)
	}
	// ⓘ METNİ DOLU: kullanıcı "bu kovayı panelde neden bulamıyorum"
	// diye soruyor ve cevabı tam o soruyu sorduğu yerde duruyor.
	if api.Hint == "" {
		t.Error("API statüsü grubunun ipucu metni boş")
	}

	// HAM KODLAR ÖĞE KODU, PANEL ADI ETİKET.
	hazir := kovaBul(t, api.Items, "MATCHED")
	if hazir.Label != "Satışa Hazır" {
		t.Errorf("MATCHED etiketi %q", hazir.Label)
	}
	if hazir.Count != 1 {
		t.Errorf("MATCHED sayısı %d, 1 bekleniyordu", hazir.Count)
	}
	eksik := kovaBul(t, api.Items, "MISSING_INFO")
	if eksik.Label != "Ürün bilgileri eksik" {
		t.Errorf("MISSING_INFO etiketi %q", eksik.Label)
	}
	if eksik.Tone != application.ListingToneWarning {
		t.Errorf("MISSING_INFO rozeti %q, uyarı bekleniyordu",
			eksik.Tone)
	}
}

// n11'İN SEKİZ KOVASI DÜZ GELİYOR, ALT KOVA YOK.
//
// Panelde kovalar yan yana duruyor; üç pasif kovayı tek başlık altında
// toplamak, panelde olmayan bir kırılım uydurmak olurdu.
func TestN11SekizDuzKovaVeriyor(t *testing.T) {
	h := magazaKurulumu([]domain.ChannelPublication{
		yayin("n11", "Active", "BK-1", 5),
		yayin("n11", "Suspended", "BK-2", 5),
		yayin("n11", "Prohibited", "BK-3", 5),
		yayin("n11", "Unlisted", "BK-4", 5),
	}, nil, nil, nil)

	out, err := h.Handle(context.Background(),
		&query.ListSellerListingsRequest{
			SellerID: magazaSatici, Channel: "n11",
			TargetPartnerID: magazaHedef,
		})
	if err != nil {
		t.Fatalf("sorgu hatası: %v", err)
	}

	g := out.Filters[0]
	if len(g.Items) != 8 {
		t.Fatalf("kova sayısı %d, 8 bekleniyordu", len(g.Items))
	}
	for _, item := range g.Items {
		if len(item.Children) > 0 {
			t.Errorf("n11 kovasının çocuğu var: %+v", item)
		}
	}

	// ÜÇ PASİF KOVA AYRI AYRI SAYILIYOR: alt durumumuz üçünü de
	// `satisa_kapali`ya indiriyor ve o koddan süzülemezlerdi.
	for _, kod := range []string{"Suspended", "Prohibited", "Unlisted"} {
		if k := kovaBul(t, g.Items, kod); k.Count != 1 {
			t.Errorf("%s kovası %d, 1 bekleniyordu", kod, k.Count)
		}
	}
	// PANEL ADLARI: kullanıcının panelde gördüğü kelimeler.
	if k := kovaBul(t, g.Items, "Unlisted"); k.Label != "Limit Dışı" {
		t.Errorf("Unlisted etiketi %q", k.Label)
	}
}

// ── Süzme ─────────────────────────────────────────────────────────────

// ÜST KOVAYLA SÜZMEK BÜTÜN ALTINI SÜZÜYOR.
//
// Kullanıcı "Onay Sürecindekiler"i seçtiğinde iki çocuğu da görüyor;
// yalnız en alt kodla eşleşseydi liste boş çıkardı.
func TestUstKovaSuzgeciCocuklariGetiriyor(t *testing.T) {
	h := magazaKurulumu([]domain.ChannelPublication{
		yayin("trendyol", "onSale", "BK-1", 5),
		yayin("trendyol", "pendingApproval", "BK-2", 3),
		yayin("trendyol", "rejected", "BK-3", 1),
	}, nil, nil, nil)

	out, err := h.Handle(context.Background(),
		&query.ListSellerListingsRequest{
			SellerID: magazaSatici, Channel: "trendyol",
			TargetPartnerID: magazaHedef,
			StatusFilter:    application.ListingGroupApproval,
		})
	if err != nil {
		t.Fatalf("sorgu hatası: %v", err)
	}
	if out.Page.Total != 2 {
		t.Errorf("süzülen ilan %d, 2 bekleniyordu", out.Page.Total)
	}

	// SAYILAR SÜZGEÇ UYGULANMADAN ÖNCE: aktif kovası hâlâ 1
	// gösteriyor, yoksa kullanıcı oraya geçemezdi.
	aktif := kovaBul(t, out.Filters[0].Items,
		application.ListingGroupActive)
	if aktif.Count != 1 {
		t.Errorf("süzgeçten sonra aktif kovası %d, 1 bekleniyordu",
			aktif.Count)
	}
}

// İKİ GRUP ARASINDA VE MANTIĞI.
func TestIkiGrupSuzgeciKesisiyor(t *testing.T) {
	h := magazaKurulumu([]domain.ChannelPublication{
		yayin("hepsiburada", "MATCHED", "BK-1", 5),
		yayin("hepsiburada", "WAITING", "BK-2", 5),
	}, nil, nil, nil)

	out, err := h.Handle(context.Background(),
		&query.ListSellerListingsRequest{
			SellerID: magazaSatici, Channel: "hepsiburada",
			TargetPartnerID: magazaHedef,
			APIStatusFilter: "MATCHED",
		})
	if err != nil {
		t.Fatalf("sorgu hatası: %v", err)
	}
	if out.Page.Total != 1 {
		t.Fatalf("süzülen ilan %d, 1 bekleniyordu", out.Page.Total)
	}
	if out.Listings[0].Barcode != "BK-1" {
		t.Errorf("yanlış ilan süzüldü: %q", out.Listings[0].Barcode)
	}
}

// ── Sebep süzgeci ─────────────────────────────────────────────────────

// KİLİTLİ KOVASINDA SEBEP DOLU GELİYOR VE SAYILIYOR.
//
// Pazaryeri kilidin sebebini her zaman vermiyor; kanal kendi yedek
// cümlesini yazıyor. Boş bırakılsaydı kullanıcı ilanın neden pasif
// olduğunu ekrandan okuyamazdı.
func TestKilitliKovasindaSebepDoluGeliyor(t *testing.T) {
	h := magazaKurulumu([]domain.ChannelPublication{
		yayin("trendyol", "locked", "BK-1", 5),
	}, nil, nil, nil)

	out, err := h.Handle(context.Background(),
		&query.ListSellerListingsRequest{
			SellerID: magazaSatici, Channel: "trendyol",
			TargetPartnerID: magazaHedef,
		})
	if err != nil {
		t.Fatalf("sorgu hatası: %v", err)
	}
	if len(out.Listings) != 1 {
		t.Fatalf("ilan sayısı %d", len(out.Listings))
	}
	if out.Listings[0].StatusReason == "" {
		t.Error("kilitli ilanın sebep metni boş")
	}
	if len(out.Reasons) == 0 {
		t.Fatal("sebep süzgeci listesi boş")
	}
	if out.Reasons[0].Count != 1 {
		t.Errorf("sebep sayısı %d, 1 bekleniyordu", out.Reasons[0].Count)
	}
	// TRENDYOL KOD VERMİYOR: süzme metinle yapılıyor.
	if out.Reasons[0].Code != "" {
		t.Errorf("Trendyol sebebinde kod var: %q", out.Reasons[0].Code)
	}
}

// HEPSİBURADA'NIN KODLU KİLİT SEBEBİ KODUYLA DÖNÜYOR.
//
// Dört pazaryeri içinde kodlu sebep yalnız burada. Kod kaybolsaydı
// süzgeç çeviri metnine bağlanır ve çeviri değiştiğinde sessizce
// bozulurdu.
func TestHepsiburadaKoduSebepKoduylaDonuyor(t *testing.T) {
	satir := yayin("hepsiburada", "IsLocked", "BK-1", 5)
	satir.LastError = "PriceIsLessThanThreshold"

	h := magazaKurulumu([]domain.ChannelPublication{satir}, nil, nil, nil)

	out, err := h.Handle(context.Background(),
		&query.ListSellerListingsRequest{
			SellerID: magazaSatici, Channel: "hepsiburada",
			TargetPartnerID: magazaHedef,
		})
	if err != nil {
		t.Fatalf("sorgu hatası: %v", err)
	}
	if len(out.Reasons) != 1 {
		t.Fatalf("sebep sayısı %d, 1 bekleniyordu: %+v",
			len(out.Reasons), out.Reasons)
	}
	if out.Reasons[0].Code != "PriceIsLessThanThreshold" {
		t.Errorf("sebep kodu %q", out.Reasons[0].Code)
	}
	// ETİKET TÜRKÇE: kod kullanıcının göreceği bir metin değil.
	if out.Reasons[0].Label == "PriceIsLessThanThreshold" {
		t.Error("kodlu sebep çevrilmemiş")
	}
}

// SEBEBE GÖRE SÜZME ÇALIŞIYOR VE SEÇİM ÖTEKİ SAYILARI SIFIRLAMIYOR.
func TestSebepSuzgeciCalisiyor(t *testing.T) {
	kilitli := yayin("trendyol", "locked", "BK-1", 5)
	arsiv := yayin("trendyol", "archived", "BK-2", 5)

	h := magazaKurulumu([]domain.ChannelPublication{kilitli, arsiv},
		nil, nil, nil)

	// ÖNCE SEBEPLERİ ÖĞREN.
	tumu, err := h.Handle(context.Background(),
		&query.ListSellerListingsRequest{
			SellerID: magazaSatici, Channel: "trendyol",
			TargetPartnerID: magazaHedef,
		})
	if err != nil {
		t.Fatalf("sorgu hatası: %v", err)
	}
	if len(tumu.Reasons) != 2 {
		t.Fatalf("sebep sayısı %d, 2 bekleniyordu: %+v",
			len(tumu.Reasons), tumu.Reasons)
	}

	// SONRA BİRİYLE SÜZ.
	secim := tumu.Reasons[0].Label
	suzulmus, err := h.Handle(context.Background(),
		&query.ListSellerListingsRequest{
			SellerID: magazaSatici, Channel: "trendyol",
			TargetPartnerID: magazaHedef,
			Reasons:         []string{secim},
		})
	if err != nil {
		t.Fatalf("sorgu hatası: %v", err)
	}
	if suzulmus.Page.Total != 1 {
		t.Errorf("süzülen ilan %d, 1 bekleniyordu", suzulmus.Page.Total)
	}
	// SEBEP LİSTESİ SÜZGEÇ UYGULANMADAN ÖNCE SAYILIYOR: seçilen sebep
	// ötekini listeden düşürmüyor, yoksa kullanıcı seçimini
	// değiştiremezdi.
	if len(suzulmus.Reasons) != 2 {
		t.Errorf("süzgeçten sonra sebep sayısı %d, 2 bekleniyordu: %+v",
			len(suzulmus.Reasons), suzulmus.Reasons)
	}
}

// ── Bağlı / bağlanmamış ───────────────────────────────────────────────

// BAĞLI VE BAĞLANMAMIŞ İLANLAR AYNI LİSTEDE, SAYILARI AYRI.
//
// Ayrı ekranlarda gösterilseydi kullanıcı mağazasının tamamını hiçbir
// yerde göremezdi.
func TestBagliVeBaglanmamisAyniListede(t *testing.T) {
	h := magazaKurulumu(
		[]domain.ChannelPublication{
			yayin("trendyol", "onSale", "BK-1", 5),
		},
		[]domain.UnlinkedListing{{
			ID:              "kutu-1",
			SellerID:        magazaSatici,
			Channel:         "trendyol",
			TargetPartnerID: magazaHedef,
			ExternalKey:     "BK-9",
			Barcode:         "BK-9",
			ListingTitle:    "Pazaryerinde duran ilan",
			ExternalStatus:  "onSale",
			ImageURL:        "https://ornek/9.jpg",
		}},
		[]application.CatalogProductSummary{{
			ID: "urun-1", Title: "Bizdeki ürün",
			ImageURL: "https://ornek/1.jpg", VariantCount: 3,
		}}, nil)

	out, err := h.Handle(context.Background(),
		&query.ListSellerListingsRequest{
			SellerID: magazaSatici, Channel: "trendyol",
			TargetPartnerID: magazaHedef,
		})
	if err != nil {
		t.Fatalf("sorgu hatası: %v", err)
	}

	if out.Page.Total != 2 {
		t.Fatalf("ilan sayısı %d, 2 bekleniyordu", out.Page.Total)
	}
	if out.LinkedCount != 1 || out.UnlinkedCount != 1 {
		t.Errorf("bağlı %d · bağlanmamış %d, 1 · 1 bekleniyordu",
			out.LinkedCount, out.UnlinkedCount)
	}
	// ÇOK VARYANTLI İLAN SAYISI: bağlı satırın ürünü üç varyantlı.
	if out.VariantCount != 1 {
		t.Errorf("çok varyantlı ilan %d, 1 bekleniyordu",
			out.VariantCount)
	}

	var bagli, baglanmamis application.SellerListingView
	for _, l := range out.Listings {
		if l.Linked {
			bagli = l
		} else {
			baglanmamis = l
		}
	}
	// BAĞLI SATIRDA ANA ÜRÜNÜN ADI VE GÖRSELİ.
	if bagli.ProductTitle != "Bizdeki ürün" {
		t.Errorf("bağlı satırın ürün adı %q", bagli.ProductTitle)
	}
	if bagli.ImageURL != "https://ornek/1.jpg" {
		t.Errorf("bağlı satırın görseli %q", bagli.ImageURL)
	}
	// BAĞLANMAMIŞ SATIRDA ÜRÜN YOK, GÖRSEL PAZARYERİNDEN.
	if baglanmamis.ProductID != "" || baglanmamis.ProductTitle != "" {
		t.Errorf("bağlanmamış satırda ürün var: %+v", baglanmamis)
	}
	if baglanmamis.ImageURL != "https://ornek/9.jpg" {
		t.Errorf("bağlanmamış satırın görseli %q", baglanmamis.ImageURL)
	}
	// BAĞLANMAMIŞ İLAN DA KOVADA SAYILIYOR: sayılmasaydı ekranın
	// üstündeki sayılar mağazanın yarısını gösterirdi.
	aktif := kovaBul(t, out.Filters[0].Items,
		application.ListingGroupActive)
	if aktif.Count != 2 {
		t.Errorf("aktif kovası %d, 2 bekleniyordu", aktif.Count)
	}
}

// ── Çekme hatası ──────────────────────────────────────────────────────

// ÇEKME BAŞARISIZSA HAM HATA METNİ YANITTA DÖNÜYOR.
//
// Boş listenin iki ayrı sebebi var ve ikisi kullanıcıya farklı şey
// söylüyor. Ayrım yapılmazsa kullanıcı pazaryerinde duran ilanları
// bizde yeniden açmaya kalkıyor.
func TestCekmeHatasiYanittaDonuyor(t *testing.T) {
	const hamHata = "pazarama ilan listesi 401: invalid_token · " +
		"Oturum bilgileriniz alınamadı."

	h := magazaKurulumu(nil, nil, nil, &domain.ChannelPullRun{
		SellerID: magazaSatici, Channel: "pazarama",
		TargetPartnerID: magazaHedef, LastError: hamHata,
	})

	out, err := h.Handle(context.Background(),
		&query.ListSellerListingsRequest{
			SellerID: magazaSatici, Channel: "pazarama",
			TargetPartnerID: magazaHedef,
		})
	if err != nil {
		t.Fatalf("sorgu hatası: %v", err)
	}
	// HATA LİSTEYİ DÜŞÜRMÜYOR: boş liste + hata metni dönüyor.
	if out.Error != hamHata {
		t.Errorf("hata metni %q, ham metin bekleniyordu", out.Error)
	}
	if len(out.Listings) != 0 {
		t.Errorf("hata durumunda ilan döndü: %+v", out.Listings)
	}
}

// SON ÇEKME TURUNUN ANI YANITTA DÖNÜYOR.
//
// Masaüstü "en son güncelleme" diye gösteriyor ve canlı yenilemeden
// önce/sonra karşılaştırıyor: değer ilerlediyse liste tazelendi demek.
func TestListeSonTurAniniDonuyor(t *testing.T) {
	an := time.Now().Add(-3 * time.Minute)
	h := magazaKurulumu(nil, nil, nil, &domain.ChannelPullRun{
		SellerID: magazaSatici, Channel: "trendyol",
		TargetPartnerID: magazaHedef, LastRunAt: an,
	})

	out, err := h.Handle(context.Background(),
		&query.ListSellerListingsRequest{
			SellerID: magazaSatici, Channel: "trendyol",
			TargetPartnerID: magazaHedef,
		})
	if err != nil {
		t.Fatalf("sorgu hatası: %v", err)
	}
	if out.LastRunAt == "" {
		t.Error("son tur anı yanıtta yok")
	}
}

// ── Kayıt sahipliği ───────────────────────────────────────────────────

// SATICI KİMLİĞİ OLMADAN SORGU ÇALIŞMIYOR (ADR-0036).
func TestMagazaSorgusuSaticisizCalismiyor(t *testing.T) {
	h := magazaKurulumu(nil, nil, nil, nil)

	if _, err := h.Handle(context.Background(),
		&query.ListSellerListingsRequest{Channel: "trendyol"}); err == nil {
		t.Fatal("satıcı kimliği olmadan sorgu çalıştı")
	}
}

// KANAL SEÇİLMEMİŞSE SÜZGEÇ GRUPLARI BOŞ.
//
// İki kanalın kovaları birleştirilseydi — Trendyol'un "Onay
// Sürecindeki Ürünler"i ile Hepsiburada'nın "Satışa Hazır"ı aynı
// kutuya düşerdi ve kullanıcı ikisini de panelinde bulamazdı.
func TestKanalsizSorguSuzgecGrubuVermiyor(t *testing.T) {
	h := magazaKurulumu([]domain.ChannelPublication{
		yayin("trendyol", "onSale", "BK-1", 5),
	}, nil, nil, nil)

	out, err := h.Handle(context.Background(),
		&query.ListSellerListingsRequest{SellerID: magazaSatici})
	if err != nil {
		t.Fatalf("sorgu hatası: %v", err)
	}
	if len(out.Filters) != 0 {
		t.Errorf("kanalsız sorguda süzgeç grubu döndü: %+v", out.Filters)
	}
	// İLANLAR YİNE DÖNÜYOR: liste kanalsız da çalışıyor.
	if len(out.Listings) != 1 {
		t.Errorf("ilan sayısı %d, 1 bekleniyordu", len(out.Listings))
	}
}

// ── Menşe (firma / dropshipping) ──────────────────────────────────────

// MENŞE SÜZGECİ KOVA SAYILARINI VE LİSTEYİ DARALTIYOR, MENŞE SAYILARINI
// DEĞİL.
//
// Kullanıcı "Firma"yı seçtiğinde kovalar yalnız firma ürünlerini
// saymalı; ama üç menşe düğmesinin sayısı tam dağılımı göstermeye devam
// etmeli, yoksa kullanıcı "Dropshipping"e geri dönemezdi.
func TestMenseSuzgeciKovalariDaraltiyor(t *testing.T) {
	h := magazaKurulumu([]domain.ChannelPublication{
		yayin("trendyol", "onSale", "yt_1", 5),  // dropshipping
		yayin("trendyol", "onSale", "ttt_2", 5), // dropshipping
		yayin("trendyol", "onSale", "KKP-3", 5), // firma
	}, nil, nil, nil)

	// MENŞE = FİRMA.
	firma, err := h.Handle(context.Background(),
		&query.ListSellerListingsRequest{
			SellerID: magazaSatici, Channel: "trendyol",
			TargetPartnerID: magazaHedef,
			Origin:          application.ListingOriginFirma,
		})
	if err != nil {
		t.Fatalf("sorgu hatası: %v", err)
	}
	if firma.Page.Total != 1 {
		t.Errorf("firma listesi %d, 1 bekleniyordu", firma.Page.Total)
	}
	aktif := kovaBul(t, firma.Filters[0].Items,
		application.ListingGroupActive)
	if aktif.Count != 1 {
		t.Errorf("firma menşesinde aktif kovası %d, 1 bekleniyordu",
			aktif.Count)
	}
	// MENŞE SAYILARI SÜZGEÇTEN ETKİLENMİYOR: tam dağılım.
	if firma.OriginCounts.All != 3 || firma.OriginCounts.Firma != 1 ||
		firma.OriginCounts.Dropshipping != 2 {
		t.Errorf("menşe sayıları %+v, {all:3 firma:1 dropshipping:2} "+
			"bekleniyordu", firma.OriginCounts)
	}

	// MENŞE = DROPSHIPPING.
	drop, err := h.Handle(context.Background(),
		&query.ListSellerListingsRequest{
			SellerID: magazaSatici, Channel: "trendyol",
			TargetPartnerID: magazaHedef,
			Origin:          application.ListingOriginDropshipping,
		})
	if err != nil {
		t.Fatalf("sorgu hatası: %v", err)
	}
	if drop.Page.Total != 2 {
		t.Errorf("dropshipping listesi %d, 2 bekleniyordu", drop.Page.Total)
	}
	if daktif := kovaBul(t, drop.Filters[0].Items,
		application.ListingGroupActive); daktif.Count != 2 {
		t.Errorf("dropshipping menşesinde aktif kovası %d, 2 bekleniyordu",
			daktif.Count)
	}
}

// ELLE VERİLEN MENŞE KARARI KODDAN GELEN MENŞEYİ EZİYOR: satıcı kodu
// işaret taşımadığı için kural "firma" diyordu; kullanıcı İşlemler
// menüsünden "dropshipping" dedi ve satır artık dropshipping sayılıyor.
// Menşe kuralının yanıldığı YCP-YT gibi ilanların tek çözümü bu.
func TestElleMenseKarariKoddanGelenMenseyiEziyor(t *testing.T) {
	// "KKP-3" kodunda dropshipping işareti yok → kural firma der.
	h := magazaKurulumu([]domain.ChannelPublication{
		yayin("trendyol", "onSale", "KKP-3", 5),
	}, nil, nil, nil, &sahteMenseKararlari{
		kararlar: []application.ListingOriginOverride{{
			Channel: "trendyol", Barcode: "KKP-3",
			Origin: application.ListingOriginDropshipping,
		}},
	})

	// KARAR OLMADAN firma; kararla dropshipping. DROPSHIPPING süzgecinde
	// görünmesi, kararın kuralı ezdiğini gösteriyor.
	drop, err := h.Handle(context.Background(),
		&query.ListSellerListingsRequest{
			SellerID: magazaSatici, Channel: "trendyol",
			TargetPartnerID: magazaHedef,
			Origin:          application.ListingOriginDropshipping,
		})
	if err != nil {
		t.Fatalf("sorgu hatası: %v", err)
	}
	if drop.Page.Total != 1 {
		t.Errorf("dropshipping listesi %d, 1 bekleniyordu (karar kuralı "+
			"ezmedi)", drop.Page.Total)
	}
	// MENŞE SAYILARI DA KARARI YANSITIYOR.
	if drop.OriginCounts.Dropshipping != 1 || drop.OriginCounts.Firma != 0 {
		t.Errorf("menşe sayıları %+v, {firma:0 dropshipping:1} "+
			"bekleniyordu", drop.OriginCounts)
	}

	// FİRMA SÜZGECİNDE ARTIK YOK.
	firma, err := h.Handle(context.Background(),
		&query.ListSellerListingsRequest{
			SellerID: magazaSatici, Channel: "trendyol",
			TargetPartnerID: magazaHedef,
			Origin:          application.ListingOriginFirma,
		})
	if err != nil {
		t.Fatalf("sorgu hatası: %v", err)
	}
	if firma.Page.Total != 0 {
		t.Errorf("firma listesi %d, 0 bekleniyordu", firma.Page.Total)
	}
}

// MENŞE SEÇİLİYKEN PANEL SAYISI KAPANIYOR: panel sayısı bütün mağazanın
// (firma + dropshipping); firma/dropshipping ayrımını pazaryeri bilmiyor.
// "Firma" seçiliyken o menşenin kendi satırları yerel sayılıyor ve üst
// kovaların toplamı firma toplamına eşit çıkıyor (yerel sayım partisyon,
// her ürün tek üst kovada). Hamile Meyveli mağazasında görülen "bir
// eksik" buydu: Trendyol'un notOnSale süzgeci bir ürünü eksik sayıyor,
// panel üst kovaları (27) mağaza toplamına (28) tutmuyordu; menşe
// seçilince yerel sayım tam tutuyor.
func TestMenseSeciliykenPanelSayisiKapaniyor(t *testing.T) {
	run := &domain.ChannelPullRun{
		SellerID: magazaSatici, Channel: "trendyol",
		TargetPartnerID: magazaHedef,
		// PANEL YEREL SAYIMLA BİLEREK ÇELİŞİYOR: panel ezmesi menşe
		// seçiliyken de çalışsaydı aktif 999 görünürdü.
		StatusCounts: map[string]int{
			"onSale": 999, "notOnSale": 888, "unapproved": 777,
		},
	}
	h := magazaKurulumu([]domain.ChannelPublication{
		yayin("trendyol", "onSale", "KKP-1", 5),   // firma · aktif
		yayin("trendyol", "onSale", "KKP-2", 5),   // firma · aktif
		yayin("trendyol", "archived", "KKP-3", 0), // firma · pasif
		yayin("trendyol", "rejected", "KKP-4", 0), // firma · onay
	}, nil, nil, run)

	// MENŞE = FİRMA → YEREL SAYIM.
	firma, err := h.Handle(context.Background(),
		&query.ListSellerListingsRequest{
			SellerID: magazaSatici, Channel: "trendyol",
			TargetPartnerID: magazaHedef,
			Origin:          application.ListingOriginFirma,
		})
	if err != nil {
		t.Fatalf("sorgu hatası: %v", err)
	}
	g := firma.Filters[0]
	aktif := kovaBul(t, g.Items, application.ListingGroupActive)
	onay := kovaBul(t, g.Items, application.ListingGroupApproval)
	pasif := kovaBul(t, g.Items, application.ListingGroupPassive)
	if aktif.Count != 2 || onay.Count != 1 || pasif.Count != 1 {
		t.Fatalf("firma kovaları aktif=%d onay=%d pasif=%d, 2/1/1 "+
			"bekleniyordu (panel ezmesi menşe seçiliyken kapanmalı)",
			aktif.Count, onay.Count, pasif.Count)
	}
	// ÜST KOVALARIN TOPLAMI FİRMA TOPLAMINA EŞİT.
	if toplam := aktif.Count + onay.Count + pasif.Count; toplam !=
		firma.OriginCounts.Firma {
		t.Errorf("üst kova toplamı %d, firma toplamı %d — tutmuyor",
			toplam, firma.OriginCounts.Firma)
	}

	// MENŞE = TOPLAM → PANEL SAYISI KAZANIYOR (karşıt kontrol).
	tumu, err := h.Handle(context.Background(),
		&query.ListSellerListingsRequest{
			SellerID: magazaSatici, Channel: "trendyol",
			TargetPartnerID: magazaHedef,
		})
	if err != nil {
		t.Fatalf("sorgu hatası: %v", err)
	}
	if k := kovaBul(t, tumu.Filters[0].Items,
		application.ListingGroupActive); k.Count != 999 {
		t.Errorf("toplamda aktif kovası %d, panel sayısı 999 bekleniyordu",
			k.Count)
	}
}

// VARSAYILAN MENŞE TÜMÜ: boş origin bütün ilanları getiriyor ve üç sayı
// tam dağılımı veriyor.
func TestMensesizSorguTumIlanlariGetiriyor(t *testing.T) {
	h := magazaKurulumu([]domain.ChannelPublication{
		yayin("trendyol", "onSale", "yt_1", 5),  // dropshipping
		yayin("trendyol", "onSale", "KKP-2", 5), // firma
	}, nil, nil, nil)

	out, err := h.Handle(context.Background(),
		&query.ListSellerListingsRequest{
			SellerID: magazaSatici, Channel: "trendyol",
			TargetPartnerID: magazaHedef,
		})
	if err != nil {
		t.Fatalf("sorgu hatası: %v", err)
	}
	if out.Page.Total != 2 {
		t.Errorf("ilan sayısı %d, 2 bekleniyordu", out.Page.Total)
	}
	if out.OriginCounts.All != 2 || out.OriginCounts.Firma != 1 ||
		out.OriginCounts.Dropshipping != 1 {
		t.Errorf("menşe sayıları %+v, {all:2 firma:1 dropshipping:1} "+
			"bekleniyordu", out.OriginCounts)
	}
}

// GEÇERSİZ MENŞE DEĞERİ 400 (apperr.Invalid).
func TestGecersizMenseDegeri(t *testing.T) {
	h := magazaKurulumu(nil, nil, nil, nil)

	_, err := h.Handle(context.Background(),
		&query.ListSellerListingsRequest{
			SellerID: magazaSatici, Channel: "trendyol",
			TargetPartnerID: magazaHedef, Origin: "baska",
		})
	if err == nil {
		t.Fatal("geçersiz menşe değeriyle sorgu çalıştı")
	}
	if apperr.CodeOf(err) != "listing.origin_invalid" {
		t.Errorf("hata kodu %q, listing.origin_invalid bekleniyordu",
			apperr.CodeOf(err))
	}
}

// kovaBul, kod ile süzgeç öğesini bulur.
func kovaBul(t *testing.T, items []application.ListingFilterItemView,
	kod string) application.ListingFilterItemView {

	t.Helper()
	for _, item := range items {
		if item.Code == kod {
			return item
		}
	}
	t.Fatalf("kova bulunamadı: %q (%+v)", kod, items)
	return application.ListingFilterItemView{}
}

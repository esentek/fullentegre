// ROL:     DRIVEN ADAPTER
//          Dört kanalın statü eşlemesi testleri: ham statünün hangi üst
//          kovaya ve alt duruma düştüğü, o durumda hangi alanların
//          güncellenebildiği ve tanınmayan statünün ne yaptığı
//          (change 20 · 13.19-13.25).
//
//          SUNUCUSUZ KOŞUYOR: eşleme tablosu veri, hiçbir istek
//          atılmıyor.
// KALIP:   -

package channel_test

import (
	"slices"
	"sort"
	"strings"
	"testing"

	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/domain"
	"fullentegre/modules/listing/internal/infrastructure/channel"
)

// adet, stoğu işaretçiye sarar. nil = "bilinmiyor", 0 = "kesin sıfır";
// ikisi ayrı şey.
func adet(n int64) *int64 { return &n }

// para, fiyatı işaretçiye sarar.
func para(lira int64) *domain.Money {
	m := domain.Money(lira * 10_000) // domain.MoneyScale = 4
	return &m
}

// statuBekleniyor, bir eşleme satırının beklenen hâli.
type statuBekleniyor struct {
	ad     string
	girdi  application.ListingStatusInput
	kova   string
	durum  string
	alan   []string
	iciyor []application.ListingAction
	disi   []application.ListingAction
}

// statuDogrula, beklentiyi tek tek karşılaştırır.
func statuDogrula(t *testing.T, kanal string,
	m application.ChannelListingActions, b statuBekleniyor) {

	t.Helper()

	got := m.Classify(b.girdi)
	if got.Group != b.kova {
		t.Errorf("%s · %s: üst kova %q, %q bekleniyordu",
			kanal, b.ad, got.Group, b.kova)
	}
	if got.Detail != b.durum {
		t.Errorf("%s · %s: alt durum %q, %q bekleniyordu",
			kanal, b.ad, got.Detail, b.durum)
	}
	if b.alan != nil {
		bulunan := append([]string{}, got.EditableFields...)
		beklenen := append([]string{}, b.alan...)
		sort.Strings(bulunan)
		sort.Strings(beklenen)
		if strings.Join(bulunan, ",") != strings.Join(beklenen, ",") {
			t.Errorf("%s · %s: değiştirilebilir alanlar %v, %v "+
				"bekleniyordu", kanal, b.ad, got.EditableFields, b.alan)
		}
	}
	for _, a := range b.iciyor {
		if !hasAction(got.Actions, a) {
			t.Errorf("%s · %s: %q işi kapalı, açık olmalıydı",
				kanal, b.ad, a)
		}
	}
	for _, a := range b.disi {
		if hasAction(got.Actions, a) {
			t.Errorf("%s · %s: %q işi açık, kapalı olmalıydı",
				kanal, b.ad, a)
		}
	}
}

// ── Trendyol ──────────────────────────────────────────────────────────

// TRENDYOL PANELİNDEKİ KIRILIM BİREBİR ÇIKIYOR.
//
// Belge kaynağı: pazaryeri_statu_islemleri.md §1 · "Üst kova ve alt
// durum nasıl türüyor" ve "Alan alan güncelleme izni".
func TestTrendyolStatusMapping(t *testing.T) {
	t.Parallel()

	ty := channel.NewTrendyolListingActions()

	onayli := []string{
		application.ListingFieldTitle,
		application.ListingFieldDescription,
		application.ListingFieldImages,
		application.ListingFieldAttributes,
		application.ListingFieldListPrice,
		application.ListingFieldSalePrice,
		application.ListingFieldStock,
		application.ListingFieldVATRate,
	}
	onaysiz := []string{
		application.ListingFieldTitle,
		application.ListingFieldDescription,
		application.ListingFieldImages,
		application.ListingFieldCategory,
		application.ListingFieldBrand,
		application.ListingFieldAttributes,
		application.ListingFieldVATRate,
	}

	durumlar := []statuBekleniyor{
		{
			ad: "satışta",
			girdi: application.ListingStatusInput{
				ExternalStatus: "onSale", StatusRead: true,
				Stock: adet(12), SalePrice: para(59),
			},
			kova: application.ListingGroupActive,
			alan: onayli,
			// KATEGORİ VE MARKA KAPALI: onaylı üründe değişmiyorlar.
			iciyor: []application.ListingAction{
				application.ListingActionStock,
				application.ListingActionCloseSale,
			},
		},
		{
			ad: "onay bekliyor",
			girdi: application.ListingStatusInput{
				ExternalStatus: "pendingApproval", StatusRead: true,
			},
			kova:  application.ListingGroupApproval,
			durum: application.ListingDetailPendingApproval,
			// FİYAT VE STOK YOK: resmi metin "aktarılan ve ONAYLANAN
			// ürünler" diyor.
			alan: onaysiz,
			iciyor: []application.ListingAction{
				application.ListingActionDelete,
			},
			disi: []application.ListingAction{
				application.ListingActionStock,
			},
		},
		{
			ad: "revize gerekli",
			girdi: application.ListingStatusInput{
				ExternalStatus: "rejected", StatusRead: true,
				Reason: "Hatalı Marka Bilgisi",
			},
			kova:  application.ListingGroupApproval,
			durum: application.ListingDetailReviseRequired,
			alan:  onaysiz,
			// REVİZE BURADA: ret sebebi düzeltilirse ürün yeniden onay
			// sürecine giriyor.
			iciyor: []application.ListingAction{
				application.ListingActionRevise,
			},
		},
		{
			ad: "tükendi",
			girdi: application.ListingStatusInput{
				ExternalStatus: "approved", StatusRead: true,
				Stock: adet(0), SalePrice: para(59),
			},
			kova:  application.ListingGroupPassive,
			durum: application.ListingDetailOutOfStock,
			alan:  onayli,
			iciyor: []application.ListingAction{
				application.ListingActionStock,
				application.ListingActionOpenSale,
			},
		},
		{
			ad: "fiyatı girilmesi gerekiyor",
			girdi: application.ListingStatusInput{
				ExternalStatus: "approved", StatusRead: true,
				Stock: adet(12), SalePrice: para(0),
			},
			kova:  application.ListingGroupPassive,
			durum: application.ListingDetailPriceRequired,
			alan:  onayli,
		},
		{
			ad: "satışa kapalı (stok ve fiyat dolu)",
			girdi: application.ListingStatusInput{
				ExternalStatus: "approved", StatusRead: true,
				Stock: adet(12), SalePrice: para(59),
			},
			kova:  application.ListingGroupPassive,
			durum: application.ListingDetailSaleClosed,
			alan:  onayli,
		},
		{
			ad: "arşivde",
			girdi: application.ListingStatusInput{
				ExternalStatus: "archived", StatusRead: true,
			},
			kova:  application.ListingGroupPassive,
			durum: application.ListingDetailArchived,
			// ALAN LİSTESİ BOŞ: izin tablosunun bu satırı baştan sona
			// `?` ve DOĞRULANMADI.
			alan: []string{},
			iciyor: []application.ListingAction{
				application.ListingActionUnarchive,
			},
			disi: []application.ListingAction{
				application.ListingActionArchive,
			},
		},
		{
			ad: "kilitli",
			girdi: application.ListingStatusInput{
				ExternalStatus: "locked", StatusRead: true,
				Reason: "Fiyat kritik seviyenin altında",
			},
			kova:  application.ListingGroupPassive,
			durum: application.ListingDetailLocked,
			alan:  []string{},
			// KİLİT AÇMA TEK AÇIK İŞ: daha önce bu satır boştu ve
			// ekran kilitli ilanda hiçbir düğme çizemiyordu.
			iciyor: []application.ListingAction{
				application.ListingActionUnlock,
			},
			disi: []application.ListingAction{
				application.ListingActionStock,
			},
		},
		{
			ad: "marka ihlali",
			girdi: application.ListingStatusInput{
				ExternalStatus: "blacklisted", StatusRead: true,
			},
			kova:  application.ListingGroupPassive,
			durum: application.ListingDetailSaleClosed,
			alan:  []string{},
			// KARA LİSTE KİLİT DEĞİL: kilit açma burada çalışmıyor.
			disi: []application.ListingAction{
				application.ListingActionUnlock,
			},
		},
	}

	for _, d := range durumlar {
		statuDogrula(t, "trendyol", ty, d)
	}
}

// TÜKENEN × FİYATI GİRİLMESİ GEREKEN KESİŞİMİ TEK ALT DURUMA DÜŞÜYOR.
//
// Trendyol paneli kesişimi her iki kovada birden sayıyor; bizim ekranda
// alt durum tek olmak zorunda. Belgedeki karar: `tukendi`, çünkü fiyatı
// stoksuz yazmak ürünü satışa döndürmüyor. Sebep metni yine iki eksiği
// de söylüyor ve iki kutu birden açık kalıyor.
// BİR İLAN BİRDEN ÇOK KOVADA SAYILIYOR.
//
// Trendyol tek bir statü alanı döndürmüyor: `archived`, `blacklisted`,
// `locked`, `onSale` ayrı bayraklar ve bir ilan birkaçını birden
// taşıyabiliyor. Biz `external_status` alanına BASKIN olanın adını
// yazıyoruz — izin matrisi tek anahtarla çalışıyor.
//
// Yaşanmış hata: kova sayıları da baskın ada göre sayılıyordu ve
// pazaryerinin kendi paneliyle tutmuyordu. Canlı ölçüm (Yazan
// Teknoloji · Trendyol): 6812 ilan arşivde, 633'ü kara listede, 578'i
// İKİSİ BİRDEN. Baskın ad kara listeyi seçtiği için "Arşivdekiler"
// 6234 görünüyordu, panelde 6801 yazıyordu.
func TestTrendyolIlanBirdenCokKovadaSayiliyor(t *testing.T) {
	a := channel.NewTrendyolListingActions()

	codes := a.FilterCodes(application.ListingStatusInput{
		ExternalStatus: "blacklisted",
		ExtraStatuses:  []string{"archived"},
		StatusRead:     true,
	})

	kovalar := codes[application.ListingFilterKeyStatus]
	for _, beklenen := range []string{
		application.ListingGroupPassive,     // üst kova, BİR KEZ
		application.ListingDetailSaleClosed, // kara liste
		application.ListingDetailArchived,   // arşiv
	} {
		if !slices.Contains(kovalar, beklenen) {
			t.Errorf("%q kovası eksik: %v", beklenen, kovalar)
		}
	}

	// ÜST KOVA BİR KEZ: iki kez sayılsaydı "Pasif Ürünler" gerçek ilan
	// sayısını aşardı.
	var ust int
	for _, k := range kovalar {
		if k == application.ListingGroupPassive {
			ust++
		}
	}
	if ust != 1 {
		t.Errorf("üst kova %d kez sayıldı, 1 bekleniyordu: %v",
			ust, kovalar)
	}
}

// EK BAYRAK YOKSA TEK KOVA.
//
// n11 ve Pazarama tek statü alanı döndürüyor; oralarda bu liste hiç
// dolmuyor ve davranış değişmemeli.
func TestTrendyolEkBayraksizTekKova(t *testing.T) {
	a := channel.NewTrendyolListingActions()

	codes := a.FilterCodes(application.ListingStatusInput{
		ExternalStatus: "archived",
		StatusRead:     true,
	})
	kovalar := codes[application.ListingFilterKeyStatus]
	if len(kovalar) != 2 {
		t.Fatalf("kova sayısı %d, 2 bekleniyordu (üst + arşiv): %v",
			len(kovalar), kovalar)
	}
}

func TestTrendyolOutOfStockAndPriceIntersection(t *testing.T) {
	t.Parallel()

	got := channel.NewTrendyolListingActions().Classify(
		application.ListingStatusInput{
			ExternalStatus: "approved", StatusRead: true,
			Stock: adet(0), SalePrice: para(0),
		})

	if got.Detail != application.ListingDetailOutOfStock {
		t.Errorf("kesişim alt durumu %q, %q bekleniyordu",
			got.Detail, application.ListingDetailOutOfStock)
	}
	// İKİ KUTU BİRDEN AÇIK: price-and-inventory tek istekte hem stoğu
	// hem fiyatı taşıyor, iki eksik tek çağrıda kapanıyor.
	if !hasField(got.EditableFields, application.ListingFieldStock) ||
		!hasField(got.EditableFields, application.ListingFieldSalePrice) {
		t.Errorf("kesişimde stok ve fiyat kutuları birlikte açık "+
			"değil: %v", got.EditableFields)
	}
	// SEBEP METNİ İKİ EKSİĞİ DE SÖYLÜYOR.
	if !strings.Contains(got.Reason, "stok") ||
		!strings.Contains(got.Reason, "fiyat") {
		t.Errorf("kesişim sebebi iki eksiği birden yazmıyor: %q",
			got.Reason)
	}
}

// KESİŞİMDE HER İKİ KOVA DA SAYIYOR (panelle birebir).
//
// Classify satırda tek alt durum (tukendi) gösteriyor; ama KOVA
// SAYILARI için stoksuz-ve-fiyatsız bir ilan hem "Tükenenler" hem
// "Fiyatı Girilmesi Gerekenler" kovasında görünmeli. Yaşanmış hata:
// baskın alt durum tukendi olduğu için fiyatsız 117 ilan "Fiyatı
// Girilmesi Gerekenler" kovasından düşüyordu — panel 117, bizde 0.
func TestTrendyolKesisimIkiKovayaDaSayiliyor(t *testing.T) {
	t.Parallel()

	codes := channel.NewTrendyolListingActions().FilterCodes(
		application.ListingStatusInput{
			ExternalStatus: "approved", StatusRead: true,
			Stock: adet(0), SalePrice: para(0),
		})
	kovalar := codes[application.ListingFilterKeyStatus]

	for _, beklenen := range []string{
		application.ListingGroupPassive,        // üst kova, bir kez
		application.ListingDetailOutOfStock,    // Tükenenler
		application.ListingDetailPriceRequired, // Fiyatı Girilmesi Gerekenler
	} {
		if !slices.Contains(kovalar, beklenen) {
			t.Errorf("%q kovası eksik: %v", beklenen, kovalar)
		}
	}

	// YALNIZ STOKSUZ (fiyatı var): yalnız Tükenenler, fiyat kovası YOK.
	yalnizStok := channel.NewTrendyolListingActions().FilterCodes(
		application.ListingStatusInput{
			ExternalStatus: "approved", StatusRead: true,
			Stock: adet(0), SalePrice: para(10),
		})[application.ListingFilterKeyStatus]
	if slices.Contains(yalnizStok, application.ListingDetailPriceRequired) {
		t.Errorf("fiyatı olan ilan Fiyat kovasına düştü: %v", yalnizStok)
	}

	// ARŞİVDEKİ STOKSUZ İLAN TÜKENENLER'E GİRMİYOR: alt durumu arşiv.
	arsiv := channel.NewTrendyolListingActions().FilterCodes(
		application.ListingStatusInput{
			ExternalStatus: "archived", StatusRead: true,
			Stock: adet(0), SalePrice: para(0),
		})[application.ListingFilterKeyStatus]
	if slices.Contains(arsiv, application.ListingDetailOutOfStock) ||
		slices.Contains(arsiv, application.ListingDetailPriceRequired) {
		t.Errorf("arşivdeki ilan tükendi/fiyat kovasına düştü: %v", arsiv)
	}
}

// PAZARYERİNİN KENDİ METNİ EZİLMİYOR.
//
// Sebep alanı dolu geldiğinde bizim ürettiğimiz cümle yazılmıyor
// (ADR-0054 §1, §4): kullanıcı pazaryeri panelinde aynı metni görüyor.
func TestMarketplaceReasonIsNotOverwritten(t *testing.T) {
	t.Parallel()

	const ham = "Ürün tedarik edilemediği için kilitlendi"

	got := channel.NewTrendyolListingActions().Classify(
		application.ListingStatusInput{
			ExternalStatus: "approved", StatusRead: true,
			Stock: adet(0), SalePrice: para(0), Reason: ham,
		})
	if got.Reason != ham {
		t.Errorf("sebep metni %q, pazaryerinin kendi metni %q olmalıydı",
			got.Reason, ham)
	}
}

// ── Hepsiburada ───────────────────────────────────────────────────────

// HEPSİBURADA'NIN İKİ EKSENİ DE TANINIYOR.
//
// Daha önce yalnız katalog ekseni (yedi `productStatus`) tanınıyordu;
// canlı bir ilanın statüsü hiçbir anahtara uymadığı için ekran
// Hepsiburada'da hiçbir düğme çizemiyordu.
func TestHepsiburadaStatusMapping(t *testing.T) {
	t.Parallel()

	hb := channel.NewHepsiburadaListingActions()

	envanter := []string{
		application.ListingFieldListPrice,
		application.ListingFieldSalePrice,
		application.ListingFieldStock,
	}

	durumlar := []statuBekleniyor{
		{
			ad: "satışta (listing ekseni)",
			girdi: application.ListingStatusInput{
				ExternalStatus: "IsSalable", StatusRead: true,
				Stock: adet(5),
			},
			kova: application.ListingGroupActive,
			// İÇERİK KAPALI: listing ekseninde içerik sütunlarının
			// hepsi ✘.
			alan: envanter,
			iciyor: []application.ListingAction{
				application.ListingActionStock,
				application.ListingActionCloseSale,
			},
			// SATIŞTAKİ LISTING SİLİNEMİYOR.
			disi: []application.ListingAction{
				application.ListingActionDelete,
			},
		},
		{
			ad: "kilitli",
			girdi: application.ListingStatusInput{
				ExternalStatus: "IsLocked", StatusRead: true,
				Reason: "PriceIsLessThanThreshold",
			},
			kova:  application.ListingGroupPassive,
			durum: application.ListingDetailLocked,
			alan:  []string{},
			iciyor: []application.ListingAction{
				application.ListingActionUnlock,
			},
		},
		{
			ad: "dondurulmuş",
			girdi: application.ListingStatusInput{
				ExternalStatus: "IsFrozen", StatusRead: true,
			},
			kova:  application.ListingGroupPassive,
			durum: application.ListingDetailLocked,
			alan:  []string{},
			// UNLOCK DONDURULMUŞU AÇMIYOR: düğme çizilmiyor.
			disi: []application.ListingAction{
				application.ListingActionUnlock,
			},
		},
		{
			ad: "ürün bilgileri eksik",
			girdi: application.ListingStatusInput{
				ExternalStatus: "MISSING_INFO", StatusRead: true,
			},
			kova:  application.ListingGroupApproval,
			durum: application.ListingDetailReviseRequired,
			// KATEGORİ VE MARKA YOK: o hücreler DOĞRULANMADI.
			alan: []string{
				application.ListingFieldTitle,
				application.ListingFieldDescription,
				application.ListingFieldImages,
				application.ListingFieldAttributes,
			},
			iciyor: []application.ListingAction{
				application.ListingActionRevise,
			},
		},
		{
			ad: "incelenecek",
			girdi: application.ListingStatusInput{
				ExternalStatus: "WAITING", StatusRead: true,
			},
			kova:  application.ListingGroupApproval,
			durum: application.ListingDetailPendingApproval,
			alan:  []string{},
		},
		{
			ad: "satışa hazır",
			girdi: application.ListingStatusInput{
				ExternalStatus: "MATCHED", StatusRead: true,
				Stock: adet(5),
			},
			kova:  application.ListingGroupApproval,
			durum: application.ListingDetailPendingApproval,
			alan: []string{
				application.ListingFieldTitle,
				application.ListingFieldDescription,
				application.ListingFieldImages,
				application.ListingFieldAttributes,
				application.ListingFieldListPrice,
				application.ListingFieldSalePrice,
				application.ListingFieldStock,
				application.ListingFieldVATRate,
			},
		},
	}

	for _, d := range durumlar {
		statuDogrula(t, "hepsiburada", hb, d)
	}
}

// HEPSİBURADA'NIN ADSIZ İKİ KOVASI SAYIDAN TÜRÜYOR.
//
// Hepsiburada "tükendi" ve "satışa kapalı" için metin statü
// döndürmüyor, yalnız bayrak ve sayı veriyor. Ad uydurmak ADR-0054
// §1'e aykırı; ham statü boş kalıyor ve kova `availableStock`'tan
// türüyor.
//
// BOŞ STATÜNÜN İKİ ANLAMI AYRILIYOR: hiç okunmamış ilan boş kova
// dönüyor, okunmuş ama adsız ilan sınıflandırılıyor.
func TestHepsiburadaNamelessBuckets(t *testing.T) {
	t.Parallel()

	hb := channel.NewHepsiburadaListingActions()

	tukendi := hb.Classify(application.ListingStatusInput{
		ExternalStatus: "", StatusRead: true, Stock: adet(0),
	})
	if tukendi.Group != application.ListingGroupPassive ||
		tukendi.Detail != application.ListingDetailOutOfStock {
		t.Errorf("stoğu sıfır ilan %q/%q kovasına düştü",
			tukendi.Group, tukendi.Detail)
	}
	// STOK SIFIRKEN SATIŞA AÇ ÇALIŞMIYOR: activate stok ve fiyatın
	// sıfırdan büyük olmasını şart koşuyor.
	if hasAction(tukendi.Actions, application.ListingActionOpenSale) {
		t.Error("stoğu sıfır ilanda satışa aç düğmesi açık")
	}

	kapali := hb.Classify(application.ListingStatusInput{
		ExternalStatus: "", StatusRead: true, Stock: adet(7),
	})
	if kapali.Group != application.ListingGroupPassive ||
		kapali.Detail != application.ListingDetailSaleClosed {
		t.Errorf("satışa kapalı ilan %q/%q kovasına düştü",
			kapali.Group, kapali.Detail)
	}
	if !hasAction(kapali.Actions, application.ListingActionOpenSale) {
		t.Error("satışa kapalı ilanda satışa aç düğmesi kapalı")
	}

	// HİÇ OKUNMAMIŞ İLAN: boş kova, uydurulmuş durum yok.
	okunmamis := hb.Classify(application.ListingStatusInput{
		ExternalStatus: "", StatusRead: false, Stock: adet(0),
	})
	if okunmamis.Group != "" || okunmamis.Detail != "" {
		t.Errorf("hiç okunmamış ilan %q/%q kovasına düştü",
			okunmamis.Group, okunmamis.Detail)
	}
}

// ── n11 ───────────────────────────────────────────────────────────────

// N11'İN İKİNCİ EKSENİ HAM STATÜYÜ DEĞİŞTİRMİYOR.
//
// `Out_Of_Stock` bir `saleStatus` değeri; ürün hâlâ `Active`. Bu yüzden
// `tukendi` alt durumu ham statüden değil ikinci eksenden türüyor ve
// izinler `Active`'inki kalıyor.
func TestN11StatusMapping(t *testing.T) {
	t.Parallel()

	n11 := channel.NewN11ListingActions()

	guncellenebilir := []string{
		application.ListingFieldDescription,
		application.ListingFieldListPrice,
		application.ListingFieldSalePrice,
		application.ListingFieldStock,
		application.ListingFieldVATRate,
	}

	durumlar := []statuBekleniyor{
		{
			ad: "satışta",
			girdi: application.ListingStatusInput{
				ExternalStatus: "Active", StatusRead: true,
				Stock: adet(9),
			},
			kova: application.ListingGroupActive,
			// BAŞLIK, GÖRSEL, KATEGORİ, MARKA YOK: n11'de hiçbir
			// statüde değişmiyorlar.
			alan: guncellenebilir,
			iciyor: []application.ListingAction{
				application.ListingActionCloseSale,
			},
		},
		{
			ad: "tükenen (ikinci eksen)",
			girdi: application.ListingStatusInput{
				ExternalStatus: "Active", StatusRead: true,
				Stock: adet(0),
			},
			kova:  application.ListingGroupPassive,
			durum: application.ListingDetailOutOfStock,
			// İZİNLER DEĞİŞMİYOR: ürün hâlâ Active.
			alan: guncellenebilir,
			iciyor: []application.ListingAction{
				application.ListingActionStock,
			},
		},
		{
			ad: "satışta olmayan",
			girdi: application.ListingStatusInput{
				ExternalStatus: "Suspended", StatusRead: true,
				Stock: adet(9),
			},
			kova:  application.ListingGroupPassive,
			durum: application.ListingDetailSaleClosed,
			alan:  guncellenebilir,
			iciyor: []application.ListingAction{
				application.ListingActionOpenSale,
			},
		},
		{
			ad: "katalog onayı bekleyen",
			girdi: application.ListingStatusInput{
				ExternalStatus: "InCatalogApproval", StatusRead: true,
			},
			kova:  application.ListingGroupApproval,
			durum: application.ListingDetailPendingApproval,
			alan:  []string{},
		},
		{
			ad: "katalogda reddedilen",
			girdi: application.ListingStatusInput{
				ExternalStatus: "CatalogRejected", StatusRead: true,
			},
			kova:  application.ListingGroupApproval,
			durum: application.ListingDetailReviseRequired,
			alan:  []string{},
			// API'DEN DÜZELTME YOLU YOK: revize düğmesi çizilmiyor.
			disi: []application.ListingAction{
				application.ListingActionRevise,
			},
		},
		{
			ad: "yasaklı",
			girdi: application.ListingStatusInput{
				ExternalStatus: "Prohibited", StatusRead: true,
			},
			kova:  application.ListingGroupPassive,
			durum: application.ListingDetailSaleClosed,
			alan:  []string{},
		},
	}

	for _, d := range durumlar {
		statuDogrula(t, "n11", n11, d)
	}
}

// ── Pazarama ──────────────────────────────────────────────────────────

// PAZARAMA'DA İÇERİK ALANI HİÇ AÇILMIYOR.
//
// İçerik güncelleme ucu yok: başlık, açıklama ve görsel yalnız
// `product/create` ile, yani ilk gönderimde giriyor.
func TestPazaramaStatusMapping(t *testing.T) {
	t.Parallel()

	pz := channel.NewPazaramaListingActions()

	guncellenebilir := []string{
		application.ListingFieldListPrice,
		application.ListingFieldSalePrice,
		application.ListingFieldStock,
		application.ListingFieldVATRate,
	}

	durumlar := []statuBekleniyor{
		{
			ad: "satıştaki",
			girdi: application.ListingStatusInput{
				ExternalStatus: "Onaylandı", StatusRead: true,
				Stock: adet(40),
			},
			kova: application.ListingGroupActive,
			alan: guncellenebilir,
			iciyor: []application.ListingAction{
				application.ListingActionStock,
				application.ListingActionCloseSale,
			},
			disi: []application.ListingAction{
				application.ListingActionContent,
				application.ListingActionDelete,
			},
		},
		{
			ad: "stoğu biten",
			girdi: application.ListingStatusInput{
				ExternalStatus: "Onaylandı", StatusRead: true,
				Stock: adet(0),
			},
			kova:  application.ListingGroupPassive,
			durum: application.ListingDetailOutOfStock,
			alan:  guncellenebilir,
		},
		{
			ad: "onay bekleyen",
			girdi: application.ListingStatusInput{
				ExternalStatus: "Onay Bekliyor", StatusRead: true,
				Reason: "Ürün görselleri kontrol ediliyor",
			},
			kova:  application.ListingGroupApproval,
			durum: application.ListingDetailPendingApproval,
			// CANLI API FİYAT VE STOĞU REDDEDİYOR.
			alan: []string{},
			disi: []application.ListingAction{
				application.ListingActionStock,
				application.ListingActionPrice,
			},
		},
	}

	for _, d := range durumlar {
		statuDogrula(t, "pazarama", pz, d)
	}
}

// ── Tanınmayan statü ──────────────────────────────────────────────────

// TANINMAYAN HAM STATÜ ÇÖKMÜYOR VE İLANI GİZLEMİYOR.
//
// Pazaryeri yarın yeni bir statü adı döndürdüğünde boş kova dönüyor:
// ekran satırı kovasız gösteriyor ve bütün düğmeleri kapatıyor.
// Uydurulmuş bir kova, kullanıcıyı ürünün olmadığı bir sekmede
// aratırdı; satırı hiç göstermemek ise ürünün silindiğini sandırırdı.
func TestUnknownStatusFallsToEmptyGroup(t *testing.T) {
	t.Parallel()

	matrisler := map[string]application.ChannelListingActions{
		"trendyol":    channel.NewTrendyolListingActions(),
		"hepsiburada": channel.NewHepsiburadaListingActions(),
		"n11":         channel.NewN11ListingActions(),
		"pazarama":    channel.NewPazaramaListingActions(),
	}

	const ham = "PazaryeriBizeYeniBirKelimeYolladi"

	for ad, m := range matrisler {
		got := m.Classify(application.ListingStatusInput{
			ExternalStatus: ham, StatusRead: true,
			Stock: adet(0), SalePrice: para(0),
			Reason: "pazaryerinin kendi metni",
		})

		if got.Group != "" {
			t.Errorf("%s: tanınmayan statüde üst kova %q üretildi",
				ad, got.Group)
		}
		if got.Detail != "" {
			t.Errorf("%s: tanınmayan statüde alt durum %q üretildi",
				ad, got.Detail)
		}
		if len(got.EditableFields) != 0 {
			t.Errorf("%s: tanınmayan statüde %d alan açık",
				ad, len(got.EditableFields))
		}
		if len(got.Actions) != 0 {
			t.Errorf("%s: tanınmayan statüde %d iş açık",
				ad, len(got.Actions))
		}
		// SEBEP METNİ YİNE TAŞINIYOR: pazaryeri ne yazdıysa ekranda
		// duruyor. Kovayı bilmemek, metni atmak için sebep değil.
		if got.Reason != "pazaryerinin kendi metni" {
			t.Errorf("%s: tanınmayan statüde sebep metni düştü", ad)
		}
	}
}

// HAM STATÜ YAZIMI AYIRT EDİLMİYOR.
//
// Aynı pazaryeri aynı statüyü iki ayrı uçta iki farklı yazımla
// döndürebiliyor. Yazım farkı yüzünden ilanı kovasız bırakmak
// kullanıcıyı sebepsiz durdururdu.
func TestStatusLookupIgnoresCase(t *testing.T) {
	t.Parallel()

	got := channel.NewN11ListingActions().Classify(
		application.ListingStatusInput{
			ExternalStatus: "  ACTIVE  ", StatusRead: true,
			Stock: adet(3),
		})
	if got.Group != application.ListingGroupActive {
		t.Errorf("büyük harfli statü %q kovasına düştü", got.Group)
	}
}

// hasField, alan listesinde o adın olup olmadığını söyler.
func hasField(list []string, want string) bool {
	for _, f := range list {
		if f == want {
			return true
		}
	}
	return false
}

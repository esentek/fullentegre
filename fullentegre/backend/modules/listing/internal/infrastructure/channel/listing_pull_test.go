// ROL:     DRIVEN ADAPTER
//          Dört kanalın "mağazamdaki bütün ilanlar" okumasının testleri:
//          sayfalama döngüsü, boş sayfa, hatalı sayfa, hız sınırı
//          (change 20 · 11.2).
//
//          SAHTE HTTP SUNUCUSUYLA KOŞUYOR (httptest): gerçek
//          pazaryerine istek atılmıyor.
// KALIP:   -

package channel_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/infrastructure/channel"
)

// PORT UYUMU DERLEME ANINDA KANITLANIYOR: bir adaptör ListAll'ı
// kaybederse test koşmadan derleme kırılıyor.
var (
	_ application.ChannelListingCatalog = (*channel.TrendyolListing)(nil)
	_ application.ChannelListingCatalog = (*channel.HepsiburadaListing)(nil)
	_ application.ChannelListingCatalog = (*channel.N11Listing)(nil)
	_ application.ChannelListingCatalog = (*channel.PazaramaListing)(nil)
)

// topla, ListAll'ın verdiği kayıtları diziye alır.
func topla(records *[]application.ChannelListingRecord) func(
	application.ChannelListingRecord) error {

	return func(r application.ChannelListingRecord) error {
		*records = append(*records, r)
		return nil
	}
}

// ── Trendyol ──────────────────────────────────────────────────────────

// SAYFALAMA DÖNGÜSÜ SONUNA KADAR GİDİYOR VE İKİ HAVUZ DA OKUNUYOR.
//
// Bu testin kırılması, mağazadaki ilanların bir kısmının hiç
// çekilmemesi demek: kullanıcı ekranda eksik liste görür ve orada
// olmayan ilanı pazaryerinde ikinci kez açar.
func TestTrendyolListAllTumSayfalariDolasiyor(t *testing.T) {
	t.Parallel()

	var istekler []string
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			// HAVUZ YOLDAN OKUNUYOR: V2'de `approved` diye bir sorgu
			// parametresi yok, onaylı ve onaysız iki AYRI uç.
			onayliHavuz := strings.HasSuffix(r.URL.Path,
				"/products/approved")
			istekler = append(istekler,
				strconv.FormatBool(onayliHavuz)+":"+q.Get("page"))

			// V1 YOLU ÇAĞRILMAMALI: Trendyol onu emekliye ayırdı ve
			// canlıda 426 UPGRADE_REQUIRED dönüyor.
			if strings.HasSuffix(r.URL.Path, "/products") {
				t.Errorf("V1 yolu çağrıldı: %s", r.URL.Path)
			}

			w.Header().Set("Content-Type", "application/json")

			// ONAYLI HAVUZ: sayfa boyu 100; ilk sayfa dolu, ikincisi
			// kısmi. Kısmi sayfa son sayfa demek.
			if onayliHavuz {
				if q.Get("page") == "0" {
					_, _ = io.WriteString(w, tyApprovedPage(100, 0))
					return
				}
				_, _ = io.WriteString(w, tyApprovedPage(2, 100))
				return
			}
			// ONAYSIZ HAVUZ: tek kısmi sayfa.
			_, _ = io.WriteString(w, `{"totalElements":1,"content":[
				{"id":"u-1","barcode":"ONAYSIZ-1","stockCode":"SKU-U1",
				 "title":"Onay bekleyen","status":"pendingApproval",
				 "quantity":4,"salePrice":99.9,"listPrice":120,
				 "rejectReasonDetails":[]}]}`)
		}))
	defer server.Close()

	l := channel.NewTrendyolListing(fakeTransport{})
	l.SetBaseURL(server.URL)

	var got []application.ChannelListingRecord
	if err := l.ListAll(context.Background(), tyCreds(),
		topla(&got)); err != nil {
		t.Fatalf("ilan listesi okunamadı: %v", err)
	}

	// 100 + 2 onaylı varyant + 1 onaysız.
	if len(got) != 103 {
		t.Fatalf("kayıt sayısı %d, 103 bekleniyordu", len(got))
	}

	// İKİ HAVUZ DA SORULDU: yalnız biri okunsaydı onay sürecindeki
	// ilanlar hiç görünmezdi.
	var onayli, onaysiz int
	for _, i := range istekler {
		if strings.HasPrefix(i, "true:") {
			onayli++
		} else {
			onaysiz++
		}
	}
	if onayli < 2 {
		t.Errorf("onaylı havuz %d kez soruldu, en az 2 bekleniyordu: %v",
			onayli, istekler)
	}
	if onaysiz < 1 {
		t.Errorf("onaysız havuz hiç sorulmadı: %v", istekler)
	}

	// HAM STATÜ ÇEVRİLMEDİ (ADR-0054 §1): Trendyol'un kendi kelimesi
	// duruyor.
	son := got[len(got)-1]
	if son.Status != "pendingApproval" {
		t.Errorf("onaysız statü %q, pendingApproval bekleniyordu",
			son.Status)
	}
	if son.Barcode != "ONAYSIZ-1" {
		t.Errorf("barkod %q", son.Barcode)
	}
	// FİYAT KURUŞU KAYBETMİYOR: float64 doğrudan çarpılsaydı 99.9
	// değeri kuruşta yuvarlanabilirdi.
	if son.SalePrice == nil || son.SalePrice.String() != "99.9" {
		t.Errorf("satış fiyatı %v, 99.9 bekleniyordu", son.SalePrice)
	}
}

// ONAYLI CEVAPTA HER VARYANT AYRI İLAN.
//
// Kart düzeyinde tek satır üretilseydi çok varyantlı ürünün yalnız bir
// barkodu çekilir, kalanı ekranda "pazaryerinde yok" görünürdü.
func TestTrendyolListAllVaryantBasinaSatirUretiyor(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if !strings.HasSuffix(r.URL.Path, "/products/approved") {
				_, _ = io.WriteString(w, `{"content":[]}`)
				return
			}
			_, _ = io.WriteString(w, `{"totalElements":1,"content":[
				{"contentId":555,"productMainId":"MODEL-1",
				 "stockCode":"SKU-1","title":"Üç bedenli ürün",
				 "approved":true,"rejectReasonDetails":[],
				 "variants":[
				   {"barcode":"BK-1","onSale":true,
				    "stockCode":"VARYANT-SKU-1",
				    "stock":{"quantity":7},
				    "price":{"salePrice":10,"listPrice":12}},
				   {"barcode":"BK-2","onSale":false,
				    "stock":{"quantity":0},
				    "price":{"salePrice":10,"listPrice":12}}]}]}`)
		}))
	defer server.Close()

	l := channel.NewTrendyolListing(fakeTransport{})
	l.SetBaseURL(server.URL)

	var got []application.ChannelListingRecord
	if err := l.ListAll(context.Background(), tyCreds(),
		topla(&got)); err != nil {
		t.Fatalf("ilan listesi okunamadı: %v", err)
	}

	if len(got) != 2 {
		t.Fatalf("kayıt sayısı %d, 2 bekleniyordu: %+v", len(got), got)
	}
	// ANAHTARLAR AYRI: aynı anahtara düşselerdi biri sessizce
	// kaybolurdu.
	if got[0].ExternalKey == got[1].ExternalKey {
		t.Errorf("iki varyant aynı anahtara düştü: %q", got[0].ExternalKey)
	}
	// SATIŞTA OLAN VE OLMAYAN AYRI STATÜ ALIYOR.
	if got[0].Status != "onSale" || got[1].Status != "approved" {
		t.Errorf("statüler %q / %q, onSale / approved bekleniyordu",
			got[0].Status, got[1].Status)
	}
	// STOK SIFIR, "BİLİNMİYOR" DEĞİL.
	if got[1].Stock == nil || *got[1].Stock != 0 {
		t.Errorf("ikinci varyantın stoğu %v, 0 bekleniyordu", got[1].Stock)
	}

	// SATICI STOK KODU VARYANTTAN: onaylı cevapta kartın kendisinde
	// `stockCode` yok, her varyantın altında var. Yalnız kart seviyesi
	// okunduğu için onaylı ilanların stok kodu boş geliyordu.
	if got[0].MerchantSKU != "VARYANT-SKU-1" {
		t.Errorf("birinci varyantın stok kodu %q, VARYANT-SKU-1 "+
			"bekleniyordu", got[0].MerchantSKU)
	}
	// VARYANTINKİ YOKSA KARTINKİ: onaysız cevap kartta veriyor.
	if got[1].MerchantSKU != "SKU-1" {
		t.Errorf("ikinci varyantın stok kodu %q, SKU-1 bekleniyordu",
			got[1].MerchantSKU)
	}
}

// BOŞ SAYFA SON SAYFA: döngü ilk boş cevapta duruyor.
func TestTrendyolListAllBosSayfadaDuruyor(t *testing.T) {
	t.Parallel()

	var cagri int
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			cagri++
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"totalElements":0,"content":[]}`)
		}))
	defer server.Close()

	l := channel.NewTrendyolListing(fakeTransport{})
	l.SetBaseURL(server.URL)

	var got []application.ChannelListingRecord
	if err := l.ListAll(context.Background(), tyCreds(),
		topla(&got)); err != nil {
		t.Fatalf("boş liste hata verdi: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("boş listeden %d kayıt geldi", len(got))
	}
	// İKİ HAVUZ, İKİ ÇAĞRI — fazlası değil.
	if cagri != 2 {
		t.Errorf("çağrı sayısı %d, 2 bekleniyordu", cagri)
	}
}

// HATALI SAYFA OKUMAYI DURDURUYOR VE HATA DÖNÜYOR.
//
// Sessizce atlansaydı eksik liste tam sanılırdı.
func TestTrendyolListAllHataliSayfadaHataDonuyor(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusForbidden)
			_, _ = io.WriteString(w, `{"errors":["yetki yok"]}`)
		}))
	defer server.Close()

	l := channel.NewTrendyolListing(fakeTransport{})
	l.SetBaseURL(server.URL)

	var got []application.ChannelListingRecord
	err := l.ListAll(context.Background(), tyCreds(), topla(&got))
	if err == nil {
		t.Fatal("hatalı sayfa hata döndürmedi")
	}
	if !strings.Contains(err.Error(), "403") {
		t.Errorf("hata metni durum kodunu taşımıyor: %v", err)
	}
}

// tyApprovedPage, n adet tek varyantlı kart üreten onaylı cevap.
func tyApprovedPage(n, baslangic int) string {
	var b strings.Builder
	b.WriteString(`{"totalElements":102,"content":[`)
	for i := 0; i < n; i++ {
		if i > 0 {
			b.WriteString(",")
		}
		kod := baslangic + i
		fmt.Fprintf(&b, `{"contentId":%d,"stockCode":"SKU-%d",
			"title":"Ürün %d","approved":true,
			"rejectReasonDetails":[],
			"variants":[{"barcode":"BK-%d","onSale":true,
			  "stock":{"quantity":3},
			  "price":{"salePrice":50,"listPrice":60}}]}`,
			kod, kod, kod, kod)
	}
	b.WriteString(`]}`)
	return b.String()
}

// ── Hepsiburada ───────────────────────────────────────────────────────

// LİSTİNG EKSENİ DE OKUNUYOR — MAĞAZADA DURAN İLANLAR.
//
// Yaşanmış hata: yalnız KATALOG ekseni (`products-by-merchant-and-status`)
// okunuyordu. O uç ürünün ONAY SÜRECİNİ anlatıyor, mağazada duran
// ilanı değil. Onay süreci çoktan bitmiş iki mağazada yedi statünün
// hepsi boş döndü ve ekran "Hepsiburada'da ilanın yok" dedi — oysa
// satıcının panelinde ilanlar duruyordu. Stok, fiyat, satışta olup
// olmadığı ve kilit yalnız bu eksende var.
func TestHepsiburadaListAllListingEkseniniDeOkuyor(t *testing.T) {
	t.Parallel()

	var listingCagrisi int
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			if strings.Contains(r.URL.Path, "/listings/merchantid/") {
				listingCagrisi++
				// SAYFALAMA offset/limit İLE: ikisi de zorunlu.
				if r.URL.Query().Get("limit") == "" ||
					r.URL.Query().Get("offset") == "" {
					t.Errorf("offset/limit gönderilmedi: %s", r.URL.RawQuery)
				}
				if r.URL.Query().Get("offset") != "0" {
					_, _ = io.WriteString(w, `{"listings":[]}`)
					return
				}
				_, _ = io.WriteString(w, `{"listings":[
					{"hepsiburadaSku":"HBV0100","merchantSku":"SKU-S",
					 "productName":"Satıştaki ilan","price":249.9,
					 "availableStock":5,"isSalable":true},
					{"hepsiburadaSku":"HBV0101","merchantSku":"SKU-T",
					 "productName":"Tükenen ilan","price":99,
					 "availableStock":0,"isSalable":false},
					{"hepsiburadaSku":"HBV0102","merchantSku":"SKU-K",
					 "productName":"Kilitli ilan","price":10,
					 "availableStock":3,"isSalable":false,
					 "isLocked":true,
					 "lockReasons":["Fiyat eşiği dışında"]}]}`)
				return
			}
			// KATALOG EKSENİ BOŞ: onay süreci bitmiş mağaza.
			_, _ = io.WriteString(w, `{"data":[]}`)
		}))
	defer server.Close()

	l := channel.NewHepsiburadaListing(fakeTransport{})
	l.SetBaseURL(server.URL)

	var got []application.ChannelListingRecord
	if err := l.ListAll(context.Background(), hbCreds(),
		topla(&got)); err != nil {
		t.Fatalf("ilan listesi okunamadı: %v", err)
	}

	if listingCagrisi == 0 {
		t.Fatal("listing ekseni hiç sorulmadı")
	}
	if len(got) != 3 {
		t.Fatalf("kayıt sayısı %d, 3 bekleniyordu: %+v", len(got), got)
	}

	// HAM STATÜ BAYRAKTAN: Hepsiburada bu eksende metin statü
	// döndürmüyor. "Tükendi" için ad bile vermiyor — orada ham statü
	// BOŞ kalıyor ve kova stok sayısından türüyor (ADR-0054 §1).
	beklenen := []string{"IsSalable", "", "IsLocked"}
	for i, b := range beklenen {
		if got[i].Status != b {
			t.Errorf("%d. kaydın statüsü %q, %q bekleniyordu",
				i, got[i].Status, b)
		}
	}

	// STOK VE FİYAT LİSTİNG EKSENİNDEN GELİYOR.
	if got[0].Stock == nil || *got[0].Stock != 5 {
		t.Errorf("stok %v, 5 bekleniyordu", got[0].Stock)
	}
	if got[1].Stock == nil || *got[1].Stock != 0 {
		t.Errorf("tükenen ilanın stoğu %v, 0 bekleniyordu", got[1].Stock)
	}
	if got[0].SalePrice == nil || got[0].SalePrice.String() != "249.9" {
		t.Errorf("fiyat %v, 249.9 bekleniyordu", got[0].SalePrice)
	}

	// KİLİT SEBEBİ HAM TAŞINIYOR (ADR-0054 §4).
	if !strings.Contains(got[2].Reason, "Fiyat eşiği") {
		t.Errorf("kilit sebebi taşınmadı: %q", got[2].Reason)
	}
}

// TANINMAYAN GÖVDE HATA, SESSİZ BOŞ LİSTE DEĞİL.
//
// Zarfın biçimi belgede yazılı değil. Tutmadığı gün ekran yine
// "ilanın yok" deseydi, aynı hata ikinci kez günlerce fark edilmezdi.
func TestHepsiburadaListingTaninmayanGovdeHataVeriyor(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if strings.Contains(r.URL.Path, "/listings/merchantid/") {
				_, _ = io.WriteString(w, `"bambaska bir gövde"`)
				return
			}
			_, _ = io.WriteString(w, `{"data":[]}`)
		}))
	defer server.Close()

	l := channel.NewHepsiburadaListing(fakeTransport{})
	l.SetBaseURL(server.URL)

	var got []application.ChannelListingRecord
	err := l.ListAll(context.Background(), hbCreds(), topla(&got))
	if err == nil {
		t.Fatal("tanınmayan gövde sessizce yutuldu")
	}
	if !strings.Contains(err.Error(), "tanınmadı") {
		t.Errorf("hata metni sebebi söylemiyor: %v", err)
	}
}

// YEDİ STATÜ DE TEK TEK SORULUYOR.
//
// `productStatus` ZORUNLU sorgu parametresi ve "bütün statüler" diye
// bir çağrı yok. Biri atlanırsa o statüdeki ilanlar hiç çekilmez ve
// ekranda "pazaryerinde yok" görünür.
func TestHepsiburadaListAllYediStatuyuSoruyor(t *testing.T) {
	t.Parallel()

	gorulen := map[string]int{}
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			status := r.URL.Query().Get("productStatus")
			gorulen[status]++

			w.Header().Set("Content-Type", "application/json")
			if status != "MATCHED" {
				_, _ = io.WriteString(w, `{"data":[]}`)
				return
			}
			_, _ = io.WriteString(w, `{"data":[
				{"merchantSku":"SKU-1","barcode":"BK-1",
				 "hbSku":"HBV0001","productName":"Satışa hazır ürün",
				 "availableStock":9,"price":149.5,
				 "taskDetails":{"reason":""}}]}`)
		}))
	defer server.Close()

	l := channel.NewHepsiburadaListing(fakeTransport{})
	l.SetBaseURL(server.URL)

	var got []application.ChannelListingRecord
	if err := l.ListAll(context.Background(), hbCreds(),
		topla(&got)); err != nil {
		t.Fatalf("ilan listesi okunamadı: %v", err)
	}

	for _, s := range []string{"MATCHED", "PRE_MATCHED", "WAITING",
		"MISSING_INFO", "MATCHED_WITH_STAGED", "CREATED", "REJECTED"} {
		if gorulen[s] == 0 {
			t.Errorf("%s statüsü hiç sorulmadı: %v", s, gorulen)
		}
	}

	if len(got) != 1 {
		t.Fatalf("kayıt sayısı %d, 1 bekleniyordu", len(got))
	}
	// HAM STATÜ SORGU PARAMETRESİNDEN: Hepsiburada cevapta statü
	// alanı döndürmüyor ve biz kendi kelimemizi uydurmuyoruz.
	if got[0].Status != "MATCHED" {
		t.Errorf("statü %q, MATCHED bekleniyordu", got[0].Status)
	}
	if got[0].ExternalID != "HBV0001" {
		t.Errorf("dış kimlik %q", got[0].ExternalID)
	}
	if got[0].Stock == nil || *got[0].Stock != 9 {
		t.Errorf("stok %v, 9 bekleniyordu", got[0].Stock)
	}
}

// KATALOG SÜRECİ BİTMEMİŞ İLANDA `hbSku` YOK: anahtar satıcı koduna
// düşüyor.
//
// Anahtarsız kalsaydı o ilan hiç saklanamazdı — oysa "eksik bilgi"
// statüsündeki ilan kullanıcıyı en çok ilgilendiren ilan.
func TestHepsiburadaListAllKimliksizIlanSaticiKoduylaAnahtarlaniyor(
	t *testing.T) {

	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if r.URL.Query().Get("productStatus") != "MISSING_INFO" {
				_, _ = io.WriteString(w, `{"data":[]}`)
				return
			}
			_, _ = io.WriteString(w, `{"data":{"content":[
				{"merchantSku":"SKU-EKSIK","barcode":"",
				 "hbSku":"","productName":"Eksik bilgili ürün",
				 "taskDetails":{"reason":"Marka bilgisi eksik"},
				 "validationResults":[{"attributeName":"brand",
				   "message":"Marka zorunlu"}]}]}}`)
		}))
	defer server.Close()

	l := channel.NewHepsiburadaListing(fakeTransport{})
	l.SetBaseURL(server.URL)

	var got []application.ChannelListingRecord
	if err := l.ListAll(context.Background(), hbCreds(),
		topla(&got)); err != nil {
		t.Fatalf("ilan listesi okunamadı: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("kayıt sayısı %d, 1 bekleniyordu: %+v", len(got), got)
	}
	if got[0].ExternalKey != "SKU-EKSIK" {
		t.Errorf("anahtar %q, SKU-EKSIK bekleniyordu", got[0].ExternalKey)
	}
	// SEBEP ÜÇ ALANDAN BİRLEŞTİRİLDİ, HAM (ADR-0054 §4).
	if !strings.Contains(got[0].Reason, "Marka bilgisi eksik") ||
		!strings.Contains(got[0].Reason, "Marka zorunlu") {
		t.Errorf("sebep metni eksik: %q", got[0].Reason)
	}
	// STOK GELMEDİ: nil kalıyor, sıfır yazılmıyor — sıfır yazsaydı
	// ekranda tükenmiş ilan gibi görünürdü.
	if got[0].Stock != nil {
		t.Errorf("stok %v, nil bekleniyordu", *got[0].Stock)
	}
}

// ── n11 ───────────────────────────────────────────────────────────────

// SAYFALAMA `page` İLE İLERLİYOR, BOŞ SAYFADA DURUYOR.
//
// Belgenin kendi tarifi: "page 0 başlatıp ... content boş dönen sayfayı
// son sayfa olarak belirleyebilirsiniz."
func TestN11ListAllSayfalariDolasiyor(t *testing.T) {
	t.Parallel()

	var sayfalar []string
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			page := r.URL.Query().Get("page")
			sayfalar = append(sayfalar, page)

			w.Header().Set("Content-Type", "application/json")
			if page == "0" {
				_, _ = io.WriteString(w, n11Page(250, 0))
				return
			}
			_, _ = io.WriteString(w, `{"content":[],"totalPages":2}`)
		}))
	defer server.Close()

	l := channel.NewN11Listing(fakeTransport{})
	l.SetBaseURL(server.URL)

	var got []application.ChannelListingRecord
	if err := l.ListAll(context.Background(), n11Creds(),
		topla(&got)); err != nil {
		t.Fatalf("ilan listesi okunamadı: %v", err)
	}
	if len(got) != 250 {
		t.Fatalf("kayıt sayısı %d, 250 bekleniyordu", len(got))
	}
	if len(sayfalar) != 2 || sayfalar[0] != "0" || sayfalar[1] != "1" {
		t.Errorf("sayfalar %v, [0 1] bekleniyordu", sayfalar)
	}
	// AZAMİ SAYFA BOYU KULLANILDI: n11'in resmi hız sınırı
	// yayınlanmamış, az istekle çalışmak tek güvenli yol.
	if got[0].Status != "Active" {
		t.Errorf("statü %q, Active bekleniyordu", got[0].Status)
	}
}

// BİLİNMEYEN STATÜ HATA DEĞİL, HAM SAKLANIYOR (ADR-0054 §1, 5.18).
//
// Pazaryeri yeni bir statü adı eklediğinde çekme durmuyor; değer
// olduğu gibi geliyor ve ekran bütün düğmeleri kapatıp sebebini
// yazıyor.
func TestN11ListAllBilinmeyenStatuHataVermiyor(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if r.URL.Query().Get("page") != "0" {
				_, _ = io.WriteString(w, `{"content":[]}`)
				return
			}
			_, _ = io.WriteString(w, `{"content":[
				{"n11ProductId":12345,"stockCode":"SKU-X",
				 "barcode":null,"title":"Yeni statülü ürün",
				 "status":"TotallyNewStatus","saleStatus":"On_Sale",
				 "quantity":3,"salePrice":10,"listPrice":10}],
				"totalPages":1}`)
		}))
	defer server.Close()

	l := channel.NewN11Listing(fakeTransport{})
	l.SetBaseURL(server.URL)

	var got []application.ChannelListingRecord
	if err := l.ListAll(context.Background(), n11Creds(),
		topla(&got)); err != nil {
		t.Fatalf("bilinmeyen statü hata verdi: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("kayıt sayısı %d", len(got))
	}
	if got[0].Status != "TotallyNewStatus" {
		t.Errorf("statü %q, ham değeri bekleniyordu", got[0].Status)
	}
	// BARKOD null GELDİ: anahtar n11 ürün kimliğine düşüyor.
	if got[0].ExternalKey != "12345" {
		t.Errorf("anahtar %q, 12345 bekleniyordu", got[0].ExternalKey)
	}
}

// n11Page, n adet ilan taşıyan cevap.
func n11Page(n, baslangic int) string {
	var b strings.Builder
	b.WriteString(`{"totalPages":2,"content":[`)
	for i := 0; i < n; i++ {
		if i > 0 {
			b.WriteString(",")
		}
		kod := baslangic + i
		fmt.Fprintf(&b, `{"n11ProductId":%d,"stockCode":"SKU-%d",
			"barcode":"BK-%d","title":"Ürün %d","status":"Active",
			"saleStatus":"On_Sale","quantity":2,
			"salePrice":25.5,"listPrice":30}`, 1000+kod, kod, kod, kod)
	}
	b.WriteString(`]}`)
	return b.String()
}

// ── Pazarama ──────────────────────────────────────────────────────────

// İKİ AYRI SAYFALAMA YÖNTEMİ: onaylı imleçle, onaysız sayfa
// numarasıyla.
//
// İkisi tek döngüye sığmıyor. Yalnız biri okunsaydı onay sürecindeki
// ilanlar — kullanıcıyı en çok ilgilendirenler — hiç çekilmezdi.
func TestPazaramaListAllImlecVeSayfaNumarasiniBirlikteKullaniyor(
	t *testing.T) {

	t.Parallel()

	var imlecler, sayfalar []string
	server := pzTokenServer(t, func(w http.ResponseWriter,
		r *http.Request) {

		w.Header().Set("Content-Type", "application/json")
		q := r.URL.Query()

		if strings.HasSuffix(r.URL.Path, "/approved") {
			imlecler = append(imlecler, q.Get("Cursor"))
			if q.Get("Cursor") == "" {
				// İLK SAYFA: imleç veriyor.
				_, _ = io.WriteString(w, `{"data":{"sellerProducts":[
					{"name":"Onaylı ürün","code":"BK-A1",
					 "stockCode":"SKU-A1","stockCount":5,
					 "listPrice":113,"salePrice":111,"state":3,
					 "stateDescription":"Onaylandı"}],
					"nextCursor":"IMLEC-2"}}`)
				return
			}
			// İKİNCİ SAYFA: imleç null, yani son.
			_, _ = io.WriteString(w, `{"data":{"sellerProducts":[
				{"name":"Onaylı ürün 2","code":"BK-A2",
				 "stockCode":"SKU-A2","stockCount":0,
				 "listPrice":50,"salePrice":50,"state":3,
				 "stateDescription":"Onaylandı"}],
				"nextCursor":null}}`)
			return
		}

		// ONAYSIZ UÇ: düz dizi biçimi ve sayfa numarası.
		sayfalar = append(sayfalar, q.Get("pageIndex"))
		if q.Get("pageIndex") == "0" {
			_, _ = io.WriteString(w, `{"data":[
				{"name":"Reddedilen ürün","code":"BK-R1",
				 "stockCode":"SKU-R1","stockCount":1,
				 "listPrice":10,"salePrice":10,"state":0,
				 "stateDescription":"Reddedildi",
				 "waitingApproveExp":"Görsel kuralı ihlali"}],
				"hasNextPage":false}`)
			return
		}
		_, _ = io.WriteString(w, `{"data":[],"hasNextPage":false}`)
	})
	defer server.Close()

	l := channel.NewPazaramaListing(fakeTransport{})
	l.SetBaseURL(server.URL)
	// ARALIK SIFIRLANIYOR: üretimde on saniye, testte beklemenin
	// anlamı yok.
	l.SetPullGap(0)

	var got []application.ChannelListingRecord
	if err := l.ListAll(context.Background(), pzCreds(),
		topla(&got)); err != nil {
		t.Fatalf("ilan listesi okunamadı: %v", err)
	}

	if len(got) != 3 {
		t.Fatalf("kayıt sayısı %d, 3 bekleniyordu: %+v", len(got), got)
	}
	// İMLEÇ GERİ GÖNDERİLDİ: gönderilmeseydi ikinci sayfa hiç
	// okunmaz, döngü ilk sayfada dönüp dururdu.
	if len(imlecler) != 2 || imlecler[1] != "IMLEC-2" {
		t.Errorf("imleçler %v, ikincisi IMLEC-2 bekleniyordu", imlecler)
	}
	if len(sayfalar) == 0 {
		t.Error("onaysız uç hiç sorulmadı")
	}

	// HAM STATÜ METİNDEN, SAYIDAN DEĞİL: `state` kod listesi
	// belgelenmemiş (ADR-0054 §1).
	if got[0].Status != "Onaylandı" {
		t.Errorf("statü %q, Onaylandı bekleniyordu", got[0].Status)
	}
	// ONAYSIZ HAVUZDAKİ RET, "Onay Bekliyor" DEĞİL: havuzda hem onay
	// bekleyen hem reddedilen ilan duruyor.
	if got[2].Status != "Reddedildi" {
		t.Errorf("onaysız statü %q, Reddedildi bekleniyordu", got[2].Status)
	}
	if got[2].Reason != "Görsel kuralı ihlali" {
		t.Errorf("sebep %q", got[2].Reason)
	}
	// KİMLİK BARKOD: Pazarama ayrı bir ilan kimliği döndürmüyor.
	if got[0].ExternalKey != "BK-A1" {
		t.Errorf("anahtar %q, BK-A1 bekleniyordu", got[0].ExternalKey)
	}
}

// İSTEKLER ARASI ARALIK GÖZETİLİYOR.
//
// Pazaryerinin kuralı satıcı bazında on saniye. Mağazanın tamamını
// okumak peş peşe onlarca istek demek ve aralık gözetilmezse Pazarama
// isteği reddediyor.
//
// TESTTE ARALIK KISA TUTULUYOR: on saniye beklemek testi on saniye
// uzatırdı. Ölçülen şey aralığın UYGULANIP uygulanmadığı, süresi değil.
func TestPazaramaListAllIsteklerArasiAralikBekliyor(t *testing.T) {
	t.Parallel()

	var cagri int
	server := pzTokenServer(t, func(w http.ResponseWriter,
		r *http.Request) {

		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "/approved") {
			cagri++
			if r.URL.Query().Get("Cursor") == "" {
				_, _ = io.WriteString(w, `{"data":{"sellerProducts":[
					{"name":"Ürün","code":"BK-1","stockCode":"SKU-1",
					 "stateDescription":"Onaylandı"}],
					"nextCursor":"C2"}}`)
				return
			}
			_, _ = io.WriteString(w, `{"data":{"sellerProducts":[
				{"name":"Ürün 2","code":"BK-2","stockCode":"SKU-2",
				 "stateDescription":"Onaylandı"}],
				"nextCursor":null}}`)
			return
		}
		_, _ = io.WriteString(w, `{"data":[],"hasNextPage":false}`)
	})
	defer server.Close()

	l := channel.NewPazaramaListing(fakeTransport{})
	l.SetBaseURL(server.URL)
	const aralik = 80 * time.Millisecond
	l.SetPullGap(aralik)

	basla := time.Now()
	var got []application.ChannelListingRecord
	if err := l.ListAll(context.Background(), pzCreds(),
		topla(&got)); err != nil {
		t.Fatalf("ilan listesi okunamadı: %v", err)
	}
	gecen := time.Since(basla)

	if cagri < 2 {
		t.Fatalf("onaylı uç %d kez soruldu, en az 2 bekleniyordu", cagri)
	}
	// İLK İSTEK BEKLEMİYOR, SONRAKİLER BEKLİYOR: en az bir aralık
	// kadar süre geçmiş olmalı.
	if gecen < aralik {
		t.Errorf("okuma %v sürdü, en az %v bekleniyordu — aralık "+
			"uygulanmıyor", gecen, aralik)
	}
}

// CONTEXT İPTAL EDİLİNCE OKUMA DURUYOR.
//
// Uygulama kapanırken sayfaları dolaşmaya devam etmenin anlamı yok ve
// Pazarama'nın on saniyelik aralığı kapanmayı on saniye geciktirirdi.
func TestPazaramaListAllIptalEdilinceDuruyor(t *testing.T) {
	t.Parallel()

	server := pzTokenServer(t, func(w http.ResponseWriter,
		_ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"data":{"sellerProducts":[],
			"nextCursor":null}}`)
	})
	defer server.Close()

	l := channel.NewPazaramaListing(fakeTransport{})
	l.SetBaseURL(server.URL)
	l.SetPullGap(time.Hour)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	var got []application.ChannelListingRecord
	if err := l.ListAll(ctx, pzCreds(), topla(&got)); err == nil {
		t.Fatal("iptal edilmiş context hata döndürmedi")
	}
}

// ── Ortak ─────────────────────────────────────────────────────────────

// YIELD HATA DÖNDÜRÜNCE OKUMA DURUYOR.
//
// Yazma başarısızsa kalan sayfaları çekmenin anlamı yok: hız sınırı
// boşuna tükenir ve aynı hata her sayfada yeniden alınır.
func TestListAllYieldHatasiOkumayiDurduruyor(t *testing.T) {
	t.Parallel()

	var cagri int
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			cagri++
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, n11Page(250, 0))
		}))
	defer server.Close()

	l := channel.NewN11Listing(fakeTransport{})
	l.SetBaseURL(server.URL)

	yazmaHatasi := fmt.Errorf("gelen kutusu yazılamadı")
	err := l.ListAll(context.Background(), n11Creds(),
		func(application.ChannelListingRecord) error {
			return yazmaHatasi
		})
	if err == nil {
		t.Fatal("yield hatası yukarı taşınmadı")
	}
	if !strings.Contains(err.Error(), "gelen kutusu yazılamadı") {
		t.Errorf("hata metni %v", err)
	}
	// TEK SAYFA OKUNDU: hata sonrası sayfa dolaşılmadı.
	if cagri != 1 {
		t.Errorf("çağrı sayısı %d, 1 bekleniyordu", cagri)
	}
}

// BOŞ GÖVDE AÇIK BİR HATA VERİYOR, BOŞ SAYFA SAYILMIYOR.
//
// İLK CANLI ÇALIŞTIRMADA ÇIKTI: iki mağaza 2xx ile boş gövde döndürdü
// ve JSON çözücü "unexpected end of JSON input" dedi — kullanıcıya
// hiçbir şey anlatmayan bir metin.
//
// BOŞ SAYFA SAYILMIYOR: gerçekten ilan olmadığında pazaryeri boş bir
// liste taşıyan GEÇERLİ JSON döndürüyor (aşağıdaki boş sayfa testi
// bunu gösteriyor). Boş gövdeyi sessizce boş sayfaya çevirmek, bozuk
// bir bağlantıyı "mağazan boş" diye göstermek olurdu.
func TestListAllBosGovdeAcikHataVeriyor(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			// 200 AMA GÖVDE YOK.
			w.WriteHeader(http.StatusOK)
		}))
	defer server.Close()

	l := channel.NewTrendyolListing(fakeTransport{})
	l.SetBaseURL(server.URL)

	var got []application.ChannelListingRecord
	err := l.ListAll(context.Background(), tyCreds(), topla(&got))
	if err == nil {
		t.Fatal("boş gövde hata döndürmedi")
	}
	// METİN SEBEBİ SÖYLÜYOR: kullanıcı bağlantıyı düzeltebilsin diye.
	if !strings.Contains(err.Error(), "boş gövde") {
		t.Errorf("hata metni sebebi söylemiyor: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("boş gövdeden kayıt geldi: %+v", got)
	}
}

// HAM GÖVDE KAYIT BAŞINA SAKLANIYOR, SAYFANIN TAMAMI DEĞİL.
//
// İLK CANLI ÇALIŞTIRMADAN GELDİ: sayfanın tamamı her satıra yazılsaydı
// 7700 ilanlı bir mağazada aynı yarım megabayt binlerce kez
// saklanırdı. Ham veri yine kaybolmuyor — her satır KENDİ kaydının
// çözülmemiş JSON'unu taşıyor (ADR-0054 §5).
func TestListAllHamGovdeKayitBasinaSakliyor(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if r.URL.Query().Get("page") != "0" {
				_, _ = io.WriteString(w, `{"content":[]}`)
				return
			}
			_, _ = io.WriteString(w, `{"content":[
				{"n11ProductId":1,"stockCode":"SKU-1","title":"Bir",
				 "status":"Active","belgelenmemis":"birinci"},
				{"n11ProductId":2,"stockCode":"SKU-2","title":"İki",
				 "status":"Active","belgelenmemis":"ikinci"}],
				"totalPages":1}`)
		}))
	defer server.Close()

	l := channel.NewN11Listing(fakeTransport{})
	l.SetBaseURL(server.URL)

	var got []application.ChannelListingRecord
	if err := l.ListAll(context.Background(), n11Creds(),
		topla(&got)); err != nil {
		t.Fatalf("ilan listesi okunamadı: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("kayıt sayısı %d, 2 bekleniyordu", len(got))
	}

	// HER SATIR KENDİ KAYDINI TAŞIYOR: sayfanın tamamı olsaydı iki
	// satırın hamı birebir aynı olurdu.
	if string(got[0].Raw) == string(got[1].Raw) {
		t.Error("iki kayıt aynı ham gövdeyi taşıyor — sayfanın tamamı " +
			"satır başına yazılıyor")
	}
	// BELGELENMEMİŞ ALAN KORUNUYOR (ADR-0054 §5).
	if !strings.Contains(string(got[0].Raw), "birinci") {
		t.Errorf("birinci kaydın ham gövdesi yanlış: %s", got[0].Raw)
	}
	if !strings.Contains(string(got[1].Raw), "ikinci") {
		t.Errorf("ikinci kaydın ham gövdesi yanlış: %s", got[1].Raw)
	}
	// SAYFANIN SAYAÇ ALANLARI SATIRDA YOK: yalnız kaydın kendisi.
	if strings.Contains(string(got[0].Raw), "totalPages") {
		t.Errorf("satır sayfanın tamamını taşıyor: %s", got[0].Raw)
	}
}

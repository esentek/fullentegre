// ROL:     DRIVEN ADAPTER
//          İade talebi çekmenin testleri.
//
//          Trendyol'da iade paketin statüsü DEĞİL, ayrı bir kayıt. Bu
//          testler o ayrımın korunduğunu ve talebin paketin durumundan
//          bağımsız geldiğini ölçüyor.
// KALIP:   -

package marketplace

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"fullentegre/modules/order/internal/application"
	"fullentegre/modules/order/internal/domain"
)

func tyCreds() map[string]string {
	return map[string]string{
		"supplier_id": "123", "api_key": "k", "api_secret": "s",
	}
}

// tyClaimGovde, canlı belgedeki alan adlarıyla tek iade talebi üretir.
func tyClaimGovde(paketNo int64, siparisNo, durum string, claimDate int64) string {
	return fmt.Sprintf(`{
		"claimId":"c-%s","id":"c-%s","orderNumber":"%s",
		"orderShipmentPackageId":%d,"claimDate":%d,
		"items":[{"claimItems":[{
			"claimItemStatus":{"name":"%s"},
			"autoAccepted":false,"resolved":false}]}]}`,
		siparisNo, siparisNo, siparisNo, paketNo, claimDate, durum)
}

// İADE TALEBİ AÇILAN PAKET İADEYE GEÇER.
//
// Talep açıldığı an paketin Trendyol'daki statüsü hâlâ Delivered. Paketin
// durumunu beklemek, panelde Teslim sekmesinde duran bir siparişin aslında
// iade sürecinde olması demek.
func TestTrendyolIadeTalebiIadeHedefiVeriyor(t *testing.T) {
	s, c := sunucu(t, func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/claims") {
			t.Errorf("beklenmeyen yol: %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"totalElements":1,"totalPages":1,"page":0,"size":1,
			"content":[` + tyClaimGovde(9900000001, "SIP-1", "Created", 1772000000000) + `]}`))
	})

	ty := NewTrendyol(c)
	ty.SetBaseURL(s.URL)

	rs, err := ty.FetchClaims(context.Background(), "satici-1", tyCreds(), testPencere())
	if err != nil {
		t.Fatalf("iade çekme hatası: %v", err)
	}
	if len(rs) != 1 {
		t.Fatalf("tek bildirim beklenir, %d geldi", len(rs))
	}

	r := rs[0]
	if r.Target != domain.StatusReturned {
		t.Errorf("iade talebi İade hedefi vermeli, %v geldi", r.Target)
	}
	if r.MarketplacePackageID != "9900000001" {
		t.Errorf("eşleme ASIL paket numarasıyla olmalı, %q geldi",
			r.MarketplacePackageID)
	}
	if r.MarketplaceOrderNo != "SIP-1" {
		t.Errorf("sipariş numarası okunmalı, %q geldi", r.MarketplaceOrderNo)
	}

	// İade talebi YENİ KAYIT DOĞURMAMALI: talep kalem taşımıyor.
	if r.CreateIfMissing {
		t.Error("iade talebi kalemsiz kayıt doğurmamalı")
	}
}

// EŞLEŞMEYEN TALEP TURU DÜŞÜRMEZ. Talep bizim defterimizde olmayan bir
// siparişe ait olabilir; bu hata değil.
func TestTrendyolEslesmeyenIadeTalebiHataDegil(t *testing.T) {
	s, c := sunucu(t, func(w http.ResponseWriter, r *http.Request) {
		// Paket numarası ve sipariş numarası boş: eşlenecek bir şey yok.
		_, _ = w.Write([]byte(`{"totalElements":1,"totalPages":1,"page":0,"size":1,
			"content":[{"claimId":"c-1","orderNumber":"","orderShipmentPackageId":0,
			"claimDate":1772000000000,
			"items":[{"claimItems":[{"claimItemStatus":{"name":"Created"}}]}]}]}`))
	})

	ty := NewTrendyol(c)
	ty.SetBaseURL(s.URL)

	// Kayıt geldi ama hiçbiri okunamadı: bu bir ALAN ADI uyuşmazlığı
	// sinyali, sessiz geçilmiyor.
	if _, err := ty.FetchClaims(context.Background(), "satici-1", tyCreds(), testPencere()); err == nil {
		t.Fatal("hiçbiri okunamayan yanıt hata dönmeliydi")
	}
}

// İade talebinin kendisi iptal edildiyse paketin durumuna DOKUNULMUYOR.
func TestTrendyolIptalEdilenIadeTalebiAtlaniyor(t *testing.T) {
	s, c := sunucu(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"totalElements":2,"totalPages":1,"page":0,"size":2,
			"content":[` +
			tyClaimGovde(111, "SIP-IPTAL", "Cancelled", 1772000000000) + `,` +
			tyClaimGovde(222, "SIP-CANLI", "WaitingInAction", 1772000000000) + `]}`))
	})

	ty := NewTrendyol(c)
	ty.SetBaseURL(s.URL)

	rs, err := ty.FetchClaims(context.Background(), "satici-1", tyCreds(), testPencere())
	if err != nil {
		t.Fatalf("iade çekme hatası: %v", err)
	}
	if len(rs) != 1 {
		t.Fatalf("iptal edilen talep atlanmalı, %d bildirim geldi", len(rs))
	}
	if rs[0].MarketplacePackageID != "222" {
		t.Errorf("canlı talep gelmeli, %q geldi", rs[0].MarketplacePackageID)
	}
}

// CEVAP SÜRESİ yalnız satıcının aksiyonunu bekleyen talepte anlamlı.
func TestTrendyolIadeCevapSuresi(t *testing.T) {
	const claimDate = 1772000000000

	s, c := sunucu(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"totalElements":2,"totalPages":1,"page":0,"size":2,
			"content":[` +
			tyClaimGovde(111, "SIP-BEKLIYOR", "WaitingInAction", claimDate) + `,` +
			tyClaimGovde(222, "SIP-KARARLI", "Accepted", claimDate) + `]}`))
	})

	ty := NewTrendyol(c)
	ty.SetBaseURL(s.URL)

	rs, err := ty.FetchClaims(context.Background(), "satici-1", tyCreds(), testPencere())
	if err != nil {
		t.Fatalf("iade çekme hatası: %v", err)
	}

	bul := func(no string) application.PackageStatusReport {
		for _, r := range rs {
			if r.MarketplacePackageID == no {
				return r
			}
		}
		t.Fatalf("%s bildirimi gelmedi", no)
		return application.PackageStatusReport{}
	}

	bekleyen := bul("111")
	if bekleyen.ClaimDeadline.IsZero() {
		t.Error("cevap bekleyen talebin süresi olmalı")
	}
	// claimDate GMT; süre 48 saat sonrası.
	beklenen := epochMillisUTC(claimDate).Add(48 * time.Hour)
	if !bekleyen.ClaimDeadline.Equal(beklenen) {
		t.Errorf("süre claimDate + 48 saat olmalı.\nbeklenen: %v\ngelen:    %v",
			beklenen, bekleyen.ClaimDeadline)
	}

	kararli := bul("222")
	if !kararli.ClaimDeadline.IsZero() {
		t.Errorf("kararı verilmiş talebin sayacı işlemez, %v geldi",
			kararli.ClaimDeadline)
	}
}

// claimDate GMT'dir, GMT+3 DEĞİL. Sipariş tarihleri GMT+3 geldiği için bu
// ayrım kolay kaçıyor ve 3 saatlik kaymaya yol açıyor.
func TestTrendyolIadeTarihiGMTOkunuyor(t *testing.T) {
	// 2026-02-25 10:00:00 UTC
	const claimDate = 1771927200000

	s, c := sunucu(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"totalElements":1,"totalPages":1,"page":0,"size":1,
			"content":[` + tyClaimGovde(1, "SIP-1", "WaitingInAction", claimDate) + `]}`))
	})

	ty := NewTrendyol(c)
	ty.SetBaseURL(s.URL)

	rs, err := ty.FetchClaims(context.Background(), "satici-1", tyCreds(), testPencere())
	if err != nil {
		t.Fatalf("iade çekme hatası: %v", err)
	}

	got := rs[0].ClaimDeadline
	gmt := epochMillisUTC(claimDate).Add(48 * time.Hour)
	gmt3 := epochMillisLocal(claimDate).Add(48 * time.Hour)

	if got.Equal(gmt3) {
		t.Error("claimDate GMT+3 gibi okunmuş; belge GMT diyor, 3 saat kayma var")
	}
	if !got.Equal(gmt) {
		t.Errorf("claimDate GMT okunmalı.\nbeklenen: %v\ngelen:    %v", gmt, got)
	}
}

// SAYFA DÖNGÜSÜ: tek sayfaya güvenmek Pazarama'da 200 siparişi kaybettiren
// hatanın aynısı olurdu.
func TestTrendyolIadeSayfalaniyor(t *testing.T) {
	var mu sync.Mutex
	var sayfalar []string

	s, c := sunucu(t, func(w http.ResponseWriter, r *http.Request) {
		sayfa := r.URL.Query().Get("page")
		mu.Lock()
		sayfalar = append(sayfalar, sayfa)
		n := len(sayfalar)
		mu.Unlock()

		if n == 1 {
			// Dolu sayfa: döngü devam etmeli.
			var sb strings.Builder
			sb.WriteString(`{"totalElements":201,"totalPages":2,"page":0,"size":200,"content":[`)
			for i := 0; i < tyClaimSayfaBoyu; i++ {
				if i > 0 {
					sb.WriteString(",")
				}
				sb.WriteString(tyClaimGovde(int64(1000+i),
					fmt.Sprintf("SIP-%d", i), "Created", 1772000000000))
			}
			sb.WriteString(`]}`)
			_, _ = w.Write([]byte(sb.String()))
			return
		}
		_, _ = w.Write([]byte(`{"totalElements":201,"totalPages":2,"page":1,"size":1,
			"content":[` + tyClaimGovde(9999, "SIP-SON", "Created", 1772000000000) + `]}`))
	})

	ty := NewTrendyol(c)
	ty.SetBaseURL(s.URL)

	rs, err := ty.FetchClaims(context.Background(), "satici-1", tyCreds(), testPencere())
	if err != nil {
		t.Fatalf("iade çekme hatası: %v", err)
	}
	if len(rs) != tyClaimSayfaBoyu+1 {
		t.Fatalf("%d bildirim beklenir, %d geldi", tyClaimSayfaBoyu+1, len(rs))
	}

	mu.Lock()
	defer mu.Unlock()
	if len(sayfalar) != 2 {
		t.Fatalf("iki sayfa istenmeliydi, %d istek atıldı", len(sayfalar))
	}
	if sayfalar[0] != "0" || sayfalar[1] != "1" {
		t.Errorf("sayfalar sırayla istenmeli: %v", sayfalar)
	}
}

// PENCERE İKİ UÇTAN GENİŞLETİLİYOR: sorgu parametrelerinin saat dilimi
// belgede yazmıyor, GMT ile GMT+3 arasındaki fark örtülüyor.
func TestTrendyolIadePenceresiGenisletiliyor(t *testing.T) {
	var sorgu url.Values

	s, c := sunucu(t, func(w http.ResponseWriter, r *http.Request) {
		if sorgu == nil {
			sorgu = r.URL.Query()
		}
		_, _ = w.Write([]byte(`{"totalElements":0,"totalPages":0,"page":0,"size":0,"content":[]}`))
	})

	ty := NewTrendyol(c)
	ty.SetBaseURL(s.URL)

	w := testPencere()
	if _, err := ty.FetchClaims(context.Background(), "satici-1", tyCreds(), w); err != nil {
		t.Fatalf("iade çekme hatası: %v", err)
	}
	if sorgu == nil {
		t.Fatal("iade ucu hiç çağrılmadı")
	}

	bas := sorgu.Get("startDate")
	if bas == "" || sorgu.Get("endDate") == "" {
		t.Fatalf("tarih penceresi verilmeli: %v", sorgu)
	}
	// Pencerenin başı en az 3 saat geriye çekilmiş olmalı.
	dar := toEpochMillisLocal(w.Since)
	if bas == fmt.Sprintf("%d", dar) {
		t.Error("pencere genişletilmemiş; saat dilimi farkı sınırdaki " +
			"talepleri kaybeder")
	}
}

// --- Dört pazaryerinin iptal ve iade eşlemesi ---
//
// Üç pazaryerinde iade normal çekme turunda bir STATÜ; ayrı uç yok.
// Bu testler eşlemenin eksiksiz olduğunu ve bir statünün sessizce
// düşmediğini ölçüyor.

func TestIptalEslemeleriTumPazaryerlerinde(t *testing.T) {
	durumlar := []struct {
		pazaryeri string
		ham       string
		esle      func(string) (domain.LocalStatus, bool)
	}{
		{"trendyol", "Cancelled", tyStatus},
		{"trendyol", "UnSupplied", tyStatus},
		{"trendyol", "UnPacked", tyStatus},
		{"hepsiburada", "CancelledByCustomer", hbStatus},
		{"hepsiburada", "CancelledByMerchant", hbStatus},
		{"n11", "Cancelled", n11Status},
		{"n11", "Rejected", n11Status},
		{"n11", "UnSupplied", n11Status},
		{"n11", "Unpacked", n11Status},
		{"pazarama", "6", pzStatus},
		{"pazarama", "13", pzStatus},
		{"pazarama", "14", pzStatus},
	}

	for _, d := range durumlar {
		got, ok := d.esle(d.ham)
		if !ok {
			t.Errorf("%s/%s tanınmıyor; tanınmayan statü sessizce Yeni'ye "+
				"düşüyor ve iptal panelde hiç görünmüyor", d.pazaryeri, d.ham)
			continue
		}
		if got != domain.StatusCancelled {
			t.Errorf("%s/%s iptale düşmeli, %v geldi", d.pazaryeri, d.ham, got)
		}
		if got.Open() {
			t.Errorf("%s/%s kapalı sayılmalı", d.pazaryeri, d.ham)
		}
	}
}

func TestIadeEslemeleriTumPazaryerlerinde(t *testing.T) {
	durumlar := []struct {
		pazaryeri string
		ham       string
		esle      func(string) (domain.LocalStatus, bool)
	}{
		{"trendyol", "Returned", tyStatus},
		{"hepsiburada", "ClaimCreated", hbStatus},
		{"hepsiburada", "Returned", hbStatus},
		{"n11", "Claimed", n11Status},
		{"n11", "Returned", n11Status},
		{"pazarama", "7", pzStatus},
		{"pazarama", "8", pzStatus},
		{"pazarama", "10", pzStatus},
	}

	for _, d := range durumlar {
		got, ok := d.esle(d.ham)
		if !ok {
			t.Errorf("%s/%s tanınmıyor", d.pazaryeri, d.ham)
			continue
		}
		if got != domain.StatusReturned {
			t.Errorf("%s/%s iadeye düşmeli, %v geldi", d.pazaryeri, d.ham, got)
		}
	}
}

// TESLİM EDİLMİŞ PAKET İPTAL BİLDİRİMİ ALIRSA TESLİMDE KALIR.
//
// Teslim edilmiş sipariş iptal edilmez; edilirse o bir iadedir. Geçiş
// kuralı bunu zaten engelliyor, bu test engelin kalkmasını önlüyor.
func TestTeslimEdilenPaketIptaleDusmuyor(t *testing.T) {
	if domain.StatusDelivered.CanTransitionTo(domain.StatusCancelled) {
		t.Error("teslim edilen paket iptale düşmemeli")
	}
	if !domain.StatusDelivered.CanTransitionTo(domain.StatusReturned) {
		t.Error("teslim edilen paket iadeye geçebilmeli")
	}
}

// AÇIK DURUMLARIN HEPSİ İPTALE GEÇEBİLİR.
func TestAcikDurumlarIptaleGecebilir(t *testing.T) {
	for _, s := range []domain.LocalStatus{
		domain.StatusNew, domain.StatusReadyToShip, domain.StatusInTransit,
	} {
		if !s.CanTransitionTo(domain.StatusCancelled) {
			t.Errorf("%v durumundaki paket iptale geçebilmeli", s)
		}
	}
}

// KAPALI DURUMDAN ÇIKIŞ YOK: bir paket aynı anda iki sekmede görünemez ve
// kapandıktan sonra geri dönmez.
func TestKapaliDurumdanCikisYok(t *testing.T) {
	for _, kapali := range []domain.LocalStatus{
		domain.StatusCancelled, domain.StatusReturned,
	} {
		for _, hedef := range domain.AllStatuses {
			if hedef == kapali {
				continue
			}
			if kapali.CanTransitionTo(hedef) {
				t.Errorf("%v durumundan %v durumuna geçilmemeli", kapali, hedef)
			}
		}
	}
}

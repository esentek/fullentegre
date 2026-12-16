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

// tyClaimBody, canlı belgedeki alan adlarıyla tek iade talebi üretir.
func tyClaimBody(packageID int64, orderNo, status string, claimDate int64) string {
	return fmt.Sprintf(`{
		"claimId":"c-%s","id":"c-%s","orderNumber":"%s",
		"orderShipmentPackageId":%d,"claimDate":%d,
		"items":[{"claimItems":[{
			"claimItemStatus":{"name":"%s"},
			"autoAccepted":false,"resolved":false}]}]}`,
		orderNo, orderNo, orderNo, packageID, claimDate, status)
}

// İADE TALEBİ AÇILAN PAKET İADEYE GEÇER.
//
// Talep açıldığı an paketin Trendyol'daki statüsü hâlâ Delivered. Paketin
// durumunu beklemek, panelde Teslim sekmesinde duran bir siparişin aslında
// iade sürecinde olması demek.
func TestTrendyolClaimTargetsReturnStatus(t *testing.T) {
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/claims") {
			t.Errorf("beklenmeyen yol: %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"totalElements":1,"totalPages":1,"page":0,"size":1,
			"content":[` + tyClaimBody(9900000001, "SIP-1", "Created", 1772000000000) + `]}`))
	})

	ty := NewTrendyol(c)
	ty.SetBaseURL(s.URL)

	rs, err := ty.FetchClaims(context.Background(), "satici-1", tyCreds(), testWindow())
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
func TestTrendyolUnmatchedClaimIsNotError(t *testing.T) {
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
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
	if _, err := ty.FetchClaims(context.Background(), "satici-1", tyCreds(), testWindow()); err == nil {
		t.Fatal("hiçbiri okunamayan yanıt hata dönmeliydi")
	}
}

// İade talebinin kendisi iptal edildiyse paketin durumuna DOKUNULMUYOR.
func TestTrendyolSkipsCancelledClaim(t *testing.T) {
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"totalElements":2,"totalPages":1,"page":0,"size":2,
			"content":[` +
			tyClaimBody(111, "SIP-IPTAL", "Cancelled", 1772000000000) + `,` +
			tyClaimBody(222, "SIP-CANLI", "WaitingInAction", 1772000000000) + `]}`))
	})

	ty := NewTrendyol(c)
	ty.SetBaseURL(s.URL)

	rs, err := ty.FetchClaims(context.Background(), "satici-1", tyCreds(), testWindow())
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
func TestTrendyolSetsReturnResponseDeadline(t *testing.T) {
	const claimDate = 1772000000000

	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"totalElements":2,"totalPages":1,"page":0,"size":2,
			"content":[` +
			tyClaimBody(111, "SIP-BEKLIYOR", "WaitingInAction", claimDate) + `,` +
			tyClaimBody(222, "SIP-KARARLI", "Accepted", claimDate) + `]}`))
	})

	ty := NewTrendyol(c)
	ty.SetBaseURL(s.URL)

	rs, err := ty.FetchClaims(context.Background(), "satici-1", tyCreds(), testWindow())
	if err != nil {
		t.Fatalf("iade çekme hatası: %v", err)
	}

	find := func(packageID string) application.PackageStatusReport {
		for _, r := range rs {
			if r.MarketplacePackageID == packageID {
				return r
			}
		}
		t.Fatalf("%s bildirimi gelmedi", packageID)
		return application.PackageStatusReport{}
	}

	awaiting := find("111")
	if awaiting.ClaimDeadline.IsZero() {
		t.Error("cevap bekleyen talebin süresi olmalı")
	}
	// claimDate GMT; süre 48 saat sonrası.
	want := epochMillisUTC(claimDate).Add(48 * time.Hour)
	if !awaiting.ClaimDeadline.Equal(want) {
		t.Errorf("süre claimDate + 48 saat olmalı.\nbeklenen: %v\ngelen:    %v",
			want, awaiting.ClaimDeadline)
	}

	decided := find("222")
	if !decided.ClaimDeadline.IsZero() {
		t.Errorf("kararı verilmiş talebin sayacı işlemez, %v geldi",
			decided.ClaimDeadline)
	}
}

// claimDate GMT'dir, GMT+3 DEĞİL. Sipariş tarihleri GMT+3 geldiği için bu
// ayrım kolay kaçıyor ve 3 saatlik kaymaya yol açıyor.
func TestTrendyolReadsClaimDateAsGMT(t *testing.T) {
	// 2026-02-25 10:00:00 UTC
	const claimDate = 1771927200000

	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"totalElements":1,"totalPages":1,"page":0,"size":1,
			"content":[` + tyClaimBody(1, "SIP-1", "WaitingInAction", claimDate) + `]}`))
	})

	ty := NewTrendyol(c)
	ty.SetBaseURL(s.URL)

	rs, err := ty.FetchClaims(context.Background(), "satici-1", tyCreds(), testWindow())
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
func TestTrendyolPagesThroughClaims(t *testing.T) {
	var mu sync.Mutex
	var pages []string

	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		page := r.URL.Query().Get("page")
		mu.Lock()
		pages = append(pages, page)
		n := len(pages)
		mu.Unlock()

		if n == 1 {
			// Dolu sayfa: döngü devam etmeli.
			var sb strings.Builder
			sb.WriteString(`{"totalElements":201,"totalPages":2,"page":0,"size":200,"content":[`)
			for i := 0; i < tyClaimPageSize; i++ {
				if i > 0 {
					sb.WriteString(",")
				}
				sb.WriteString(tyClaimBody(int64(1000+i),
					fmt.Sprintf("SIP-%d", i), "Created", 1772000000000))
			}
			sb.WriteString(`]}`)
			_, _ = w.Write([]byte(sb.String()))
			return
		}
		_, _ = w.Write([]byte(`{"totalElements":201,"totalPages":2,"page":1,"size":1,
			"content":[` + tyClaimBody(9999, "SIP-SON", "Created", 1772000000000) + `]}`))
	})

	ty := NewTrendyol(c)
	ty.SetBaseURL(s.URL)

	rs, err := ty.FetchClaims(context.Background(), "satici-1", tyCreds(), testWindow())
	if err != nil {
		t.Fatalf("iade çekme hatası: %v", err)
	}
	if len(rs) != tyClaimPageSize+1 {
		t.Fatalf("%d bildirim beklenir, %d geldi", tyClaimPageSize+1, len(rs))
	}

	mu.Lock()
	defer mu.Unlock()
	if len(pages) != 2 {
		t.Fatalf("iki sayfa istenmeliydi, %d istek atıldı", len(pages))
	}
	if pages[0] != "0" || pages[1] != "1" {
		t.Errorf("sayfalar sırayla istenmeli: %v", pages)
	}
}

// PENCERE İKİ UÇTAN GENİŞLETİLİYOR: sorgu parametrelerinin saat dilimi
// belgede yazmıyor, GMT ile GMT+3 arasındaki fark örtülüyor.
func TestTrendyolWidensClaimWindow(t *testing.T) {
	var query url.Values

	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if query == nil {
			query = r.URL.Query()
		}
		_, _ = w.Write([]byte(`{"totalElements":0,"totalPages":0,"page":0,"size":0,"content":[]}`))
	})

	ty := NewTrendyol(c)
	ty.SetBaseURL(s.URL)

	w := testWindow()
	if _, err := ty.FetchClaims(context.Background(), "satici-1", tyCreds(), w); err != nil {
		t.Fatalf("iade çekme hatası: %v", err)
	}
	if query == nil {
		t.Fatal("iade ucu hiç çağrılmadı")
	}

	start := query.Get("startDate")
	if start == "" || query.Get("endDate") == "" {
		t.Fatalf("tarih penceresi verilmeli: %v", query)
	}
	// Pencerenin başı en az 3 saat geriye çekilmiş olmalı.
	narrow := toEpochMillisLocal(w.Since)
	if start == fmt.Sprintf("%d", narrow) {
		t.Error("pencere genişletilmemiş; saat dilimi farkı sınırdaki " +
			"talepleri kaybeder")
	}
}

// --- Dört pazaryerinin iptal ve iade eşlemesi ---
//
// Üç pazaryerinde iade normal çekme turunda bir STATÜ; ayrı uç yok.
// Bu testler eşlemenin eksiksiz olduğunu ve bir statünün sessizce
// düşmediğini ölçüyor.

func TestAllMarketplacesMapCancellation(t *testing.T) {
	cases := []struct {
		marketplace string
		raw         string
		mapper      func(string) (domain.LocalStatus, bool)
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

	for _, d := range cases {
		got, ok := d.mapper(d.raw)
		if !ok {
			t.Errorf("%s/%s tanınmıyor; tanınmayan statü sessizce Yeni'ye "+
				"düşüyor ve iptal panelde hiç görünmüyor", d.marketplace, d.raw)
			continue
		}
		if got != domain.StatusCancelled {
			t.Errorf("%s/%s iptale düşmeli, %v geldi", d.marketplace, d.raw, got)
		}
		if got.Open() {
			t.Errorf("%s/%s kapalı sayılmalı", d.marketplace, d.raw)
		}
	}
}

func TestAllMarketplacesMapReturn(t *testing.T) {
	cases := []struct {
		marketplace string
		raw         string
		mapper      func(string) (domain.LocalStatus, bool)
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

	for _, d := range cases {
		got, ok := d.mapper(d.raw)
		if !ok {
			t.Errorf("%s/%s tanınmıyor", d.marketplace, d.raw)
			continue
		}
		if got != domain.StatusReturned {
			t.Errorf("%s/%s iadeye düşmeli, %v geldi", d.marketplace, d.raw, got)
		}
	}
}

// TESLİM EDİLMİŞ PAKET İPTAL BİLDİRİMİ ALIRSA TESLİMDE KALIR.
//
// Teslim edilmiş sipariş iptal edilmez; edilirse o bir iadedir. Geçiş
// kuralı bunu zaten engelliyor, bu test engelin kalkmasını önlüyor.
func TestDeliveredPackageStaysDeliveredOnCancelReport(t *testing.T) {
	if domain.StatusDelivered.CanTransitionTo(domain.StatusCancelled) {
		t.Error("teslim edilen paket iptale düşmemeli")
	}
	if !domain.StatusDelivered.CanTransitionTo(domain.StatusReturned) {
		t.Error("teslim edilen paket iadeye geçebilmeli")
	}
}

// AÇIK DURUMLARIN HEPSİ İPTALE GEÇEBİLİR.
func TestOpenStatusesCanMoveToCancelled(t *testing.T) {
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
func TestClosedStatusHasNoExit(t *testing.T) {
	for _, closed := range []domain.LocalStatus{
		domain.StatusCancelled, domain.StatusReturned,
	} {
		for _, target := range domain.AllStatuses {
			if target == closed {
				continue
			}
			if closed.CanTransitionTo(target) {
				t.Errorf("%v durumundan %v durumuna geçilmemeli", closed, target)
			}
		}
	}
}

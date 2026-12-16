// ROL:     DRIVEN ADAPTER
//          Çekme BÜTÜNLÜĞÜ testleri: sayfalama, dilimleme, imleç ilerlemesi.
//
//          Diğer testler "gelen veri doğru çevriliyor mu" diye sorarken
//          bunlar "veri GELİYOR MU" diye soruyor. Kaybolan sipariş hatalı
//          çevrilen siparişten daha pahalı: hiç görünmediği için kimse
//          şikâyet etmiyor.
// KALIP:   -

package marketplace

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"fullentegre/modules/order/internal/application"
	"fullentegre/modules/order/internal/domain"
)

// --- Dilimleme aritmetiği ---

func TestSlicingCoversWholeRange(t *testing.T) {
	end := time.Date(2026, 3, 30, 12, 0, 0, 0, time.UTC)
	w := application.SyncWindow{Since: end.Add(-10 * 24 * time.Hour), Until: end}

	parts := splitWindow(w, 24*time.Hour)
	if len(parts) != 10 {
		t.Fatalf("10 günlük pencere 24 saatlik dilimle 10 parça olmalı, %d oldu", len(parts))
	}
	if !parts[0].Since.Equal(w.Since) {
		t.Errorf("ilk parça pencerenin başından başlamalı: %v", parts[0].Since)
	}
	if !parts[len(parts)-1].Until.Equal(w.Until) {
		t.Errorf("son parça pencerenin sonunda bitmeli: %v", parts[len(parts)-1].Until)
	}

	// BOŞLUK OLMAMALI: bir parçanın sonu sonraki parçanın başı. Boşluk
	// bırakılsa aradaki sipariş hiç istenmemiş olurdu.
	for i := 1; i < len(parts); i++ {
		if !parts[i].Since.Equal(parts[i-1].Until) {
			t.Fatalf("%d. ve %d. parça arasında boşluk var: %v -> %v",
				i, i+1, parts[i-1].Until, parts[i].Since)
		}
	}
}

func TestSlicingLeavesNoRemainder(t *testing.T) {
	end := time.Date(2026, 3, 30, 12, 0, 0, 0, time.UTC)
	// 25 saat, 24 saatlik dilim: 24 + 1 saat.
	w := application.SyncWindow{Since: end.Add(-25 * time.Hour), Until: end}

	parts := splitWindow(w, 24*time.Hour)
	if len(parts) != 2 {
		t.Fatalf("25 saat 2 parça olmalı, %d oldu", len(parts))
	}
	if !parts[1].Until.Equal(end) {
		t.Errorf("artan 1 saat de istenmeli; son parça %v bitiyor", parts[1].Until)
	}
}

func TestSlicingKeepsShortWindowWhole(t *testing.T) {
	w := windowOf(5 * time.Minute)
	if parts := splitWindow(w, 24*time.Hour); len(parts) != 1 {
		t.Errorf("dilimden kısa pencere tek parça kalmalı, %d parça oldu", len(parts))
	}
}

// --- Pazarama: sayfalama döngüsü ---

// pzSayfaliSunucu, verilen sayıda sipariş döndüren sahte Pazarama.
// İstenen sayfaları ve tarih aralıklarını kaydediyor.
type pzRequest struct {
	page      int
	startDate string
	endDate   string
}

func pzServer(t *testing.T, total int) (*testing.T, []pzRequest, func() []pzRequest, string, directClient) {
	t.Helper()

	var mu sync.Mutex
	var requests []pzRequest

	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Page      int    `json:"page"`
			PageSize  int    `json:"pageSize"`
			StartDate string `json:"startDate"`
			EndDate   string `json:"endDate"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("gövde okunamadı: %v", err)
		}

		mu.Lock()
		requests = append(requests, pzRequest{
			page: body.Page, startDate: body.StartDate, endDate: body.EndDate,
		})
		mu.Unlock()

		start := body.Page * body.PageSize
		if start >= total {
			_, _ = w.Write([]byte(`{"success":true,"data":[]}`))
			return
		}
		end := start + body.PageSize
		if end > total {
			end = total
		}

		var sb strings.Builder
		sb.WriteString(`{"success":true,"data":[`)
		for i := start; i < end; i++ {
			if i > start {
				sb.WriteString(",")
			}
			fmt.Fprintf(&sb, `{"orderNumber":"SIP-%d",
				"orderDate":"2026-03-01 10:00",
				"customer":{"fullName":"Ali","city":"İstanbul"},
				"items":[{"orderItemId":"I%d","status":"3","quantity":1,
				  "salePrice":{"amount":100,"currency":"TRY"},
				  "packageNumber":%d,
				  "product":{"name":"Ürün","code":"B1","stockCode":"S1"}}]}`,
				i, i, 1000+i)
		}
		sb.WriteString(`]}`)
		_, _ = w.Write([]byte(sb.String()))
	})

	return t, requests, func() []pzRequest {
		mu.Lock()
		defer mu.Unlock()
		out := make([]pzRequest, len(requests))
		copy(out, requests)
		return out
	}, s.URL, c
}

// İKİNCİ SAYFADAKİ SİPARİŞ DE GELMELİ. Eskiden yalnız page=0 isteniyordu ve
// 200. siparişten sonrası sessizce kayboluyordu.
func TestPazaramaFetchesSecondPage(t *testing.T) {
	const total = pzPageSize + 7 // iki sayfa: 200 + 7

	_, _, requests, baseURL, c := pzServer(t, total)

	pz := NewPazarama(c)
	pz.SetBaseURL(baseURL)

	res, err := pz.Fetch(context.Background(), "satici-1", map[string]string{
		"client_id": "c", "client_secret": "s",
	}, testWindow())
	if err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}

	if len(res.Orders) != total {
		t.Fatalf("%d sipariş beklendi, %d geldi; sayfalama döngüsü eksik",
			total, len(res.Orders))
	}

	// Son sayfadaki sipariş gerçekten elimizde mi?
	lastNo := fmt.Sprintf("SIP-%d", total-1)
	found := false
	for _, o := range res.Orders {
		if o.MarketplaceOrderNo() == lastNo {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("ikinci sayfadaki %s siparişi gelmedi", lastNo)
	}

	pages := requests()
	if len(pages) < 2 {
		t.Fatalf("en az iki sayfa istenmeliydi, %d istek atıldı", len(pages))
	}
	if pages[0].page != 0 || pages[1].page != 1 {
		t.Errorf("sayfalar sırayla istenmeli: %v", pages)
	}
}

// Dolu olmayan ilk sayfadan sonra istek atılmamalı: boşa giden tur
// pazaryerinin hız sınırını yiyor.
func TestPazaramaStopsAtPartialPage(t *testing.T) {
	_, _, requests, baseURL, c := pzServer(t, 3)

	pz := NewPazarama(c)
	pz.SetBaseURL(baseURL)
	if _, err := pz.Fetch(context.Background(), "satici-1", map[string]string{
		"client_id": "c", "client_secret": "s",
	}, testWindow()); err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}

	if n := len(requests()); n != 1 {
		t.Errorf("tek sayfa yetmeliydi, %d istek atıldı", n)
	}
}

// Uzun pencere 1 aylık dilimlere bölünmeli ve HER DİLİM istenmeli.
func TestPazaramaSlicesLongWindow(t *testing.T) {
	_, _, requests, baseURL, c := pzServer(t, 2)

	pz := NewPazarama(c)
	pz.SetBaseURL(baseURL)

	// 75 gün: 30 + 30 + 15 = üç dilim.
	w := windowOf(75 * 24 * time.Hour)
	if _, err := pz.Fetch(context.Background(), "satici-1", map[string]string{
		"client_id": "c", "client_secret": "s",
	}, w); err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}

	got := requests()
	if len(got) != 3 {
		t.Fatalf("75 günlük pencere 3 dilim olmalı, %d istek atıldı", len(got))
	}

	// Aralıklar bitişik olmalı; boşluk kalan sipariş hiç istenmez.
	for i := 1; i < len(got); i++ {
		if got[i].startDate != got[i-1].endDate {
			t.Errorf("%d. dilim %s bitti, %d. dilim %s başladı — boşluk var",
				i, got[i-1].endDate, i+1, got[i].startDate)
		}
	}
}

// Sayfa tavanına çarpınca SESSİZ GEÇİLMEMELİ: hata dönmeli ki imleç
// ilerlemesin ve aralık yeniden istensin.
func TestPazaramaReturnsErrorAtPageLimit(t *testing.T) {
	// Her sayfada dolu yanıt veren sunucu: döngü kendiliğinden durmaz.
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		var sb strings.Builder
		sb.WriteString(`{"success":true,"data":[`)
		for i := 0; i < pzPageSize; i++ {
			if i > 0 {
				sb.WriteString(",")
			}
			fmt.Fprintf(&sb, `{"orderNumber":"SIP-%d","orderDate":"2026-03-01 10:00",
				"customer":{"fullName":"Ali"},
				"items":[{"orderItemId":"I%d","status":"3","quantity":1,
				  "salePrice":{"amount":1,"currency":"TRY"},"packageNumber":%d,
				  "product":{"name":"Ü","code":"B","stockCode":"S"}}]}`, i, i, 9000+i)
		}
		sb.WriteString(`]}`)
		_, _ = w.Write([]byte(sb.String()))
	})

	pz := NewPazarama(c)
	pz.SetBaseURL(s.URL)

	res, err := pz.Fetch(context.Background(), "satici-1", map[string]string{
		"client_id": "c", "client_secret": "s",
	}, testWindow())
	if err == nil {
		t.Fatal("sayfa tavanına çarpınca hata dönmeliydi; sessiz geçiş veri kaybı")
	}
	if !strings.Contains(err.Error(), "tavan") {
		t.Errorf("hata tavanı söylemeli: %v", err)
	}
	// İmleç İLERLEMEMELİ: dilim tamamlanmadı.
	if !res.Cursor.LastSynced.IsZero() {
		t.Errorf("tamamlanmayan dilimde imleç ilerlememeli: %v", res.Cursor.LastSynced)
	}
	if !res.HasMore {
		t.Error("yarıda kalan tur HasMore true dönmeli")
	}
}

// Üçüncü dilimde hata olursa imleç İKİNCİ dilimin sonunda kalmalı.
// Mutasyon kontrolü: imleç "şimdi" ile yazılırsa bu test düşer.
func TestPazaramaLeavesCursorAtLastCompletedSlice(t *testing.T) {
	var mu sync.Mutex
	calls := 0

	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		calls++
		n := calls
		mu.Unlock()

		// İlk iki dilim (her biri tek sayfa) başarılı, üçüncü patlıyor.
		if n >= 3 {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"success":false}`))
			return
		}
		_, _ = w.Write([]byte(`{"success":true,"data":[]}`))
	})

	pz := NewPazarama(c)
	pz.SetBaseURL(s.URL)

	w := windowOf(75 * 24 * time.Hour) // üç dilim
	parts := splitWindow(w, pzSliceSize)
	if len(parts) != 3 {
		t.Fatalf("test kurgusu 3 dilim bekliyor, %d", len(parts))
	}

	res, err := pz.Fetch(context.Background(), "satici-1", map[string]string{
		"client_id": "c", "client_secret": "s",
	}, w)
	if err == nil {
		t.Fatal("üçüncü dilim patladı, hata dönmeliydi")
	}
	if !res.HasMore {
		t.Error("kalan dilim var; HasMore true olmalı")
	}
	if !res.Cursor.LastSynced.Equal(parts[1].Until) {
		t.Errorf("imleç İKİNCİ dilimin sonunda kalmalı.\nbeklenen: %v\ngelen:    %v",
			parts[1].Until, res.Cursor.LastSynced)
	}
}

// --- Hepsiburada: kapalı durum uçları ---

// hbServer, paket uçlarını ayrı ayrı yanıtlayan sahte Hepsiburada.
// path -> paket numarası listesi.
func hbServer(t *testing.T, endpoints map[string][]string) (string, directClient, func() []string) {
	t.Helper()

	var mu sync.Mutex
	var paths []string

	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		mu.Lock()
		paths = append(paths, path)
		mu.Unlock()

		// Kalem ucu: her zaman boş.
		if strings.HasPrefix(path, "/orders/") {
			_, _ = w.Write([]byte(`{"items":[]}`))
			return
		}

		offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
		if offset > 0 {
			_, _ = w.Write([]byte(`[]`))
			return
		}

		// /packages/merchantid/{m}  ya da  .../shipped  gibi.
		suffix := strings.TrimPrefix(path, "/packages/merchantid/magaza-1")
		packages, ok := endpoints[suffix]
		if !ok {
			_, _ = w.Write([]byte(`[]`))
			return
		}

		var sb strings.Builder
		sb.WriteString("[")
		for i, pkgNo := range packages {
			if i > 0 {
				sb.WriteString(",")
			}
			fmt.Fprintf(&sb, `{"id":"ID-%s","packageNumber":"%s",
				"orderDate":"2026-03-01T10:00:00","dueDate":"2026-03-03T10:00:00",
				"barcode":"BRK-%s","cargoCompany":"Aras","customerName":"Ali",
				"shippingCity":"İstanbul",
				"items":[{"lineItemId":"L-%s","orderNumber":"SIP-%s",
				  "productName":"Ürün","merchantSku":"S1","hbSku":"H1",
				  "quantity":1,"price":{"amount":100,"currency":"TRY"}}]}`,
				pkgNo, pkgNo, pkgNo, pkgNo, pkgNo)
		}
		sb.WriteString("]")
		_, _ = w.Write([]byte(sb.String()))
	})

	return s.URL, c, func() []string {
		mu.Lock()
		defer mu.Unlock()
		out := make([]string, len(paths))
		copy(out, paths)
		return out
	}
}

func hbCreds() map[string]string {
	return map[string]string{
		"store_id": "magaza-1", "username": "u", "password": "p",
		"integrator": "test",
	}
}

// Alan adları beklenenden farklıysa SESSİZ KALMAMALI: belge bu uçların alan
// listesini vermiyor; varsayım yanlışsa panel boş kalmasın, hata görünsün.
func TestHepsiburadaReturnsErrorOnUnreadableResponse(t *testing.T) {
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/orders/") {
			_, _ = w.Write([]byte(`{"items":[]}`))
			return
		}
		if strings.HasSuffix(r.URL.Path, "/shipped") {
			// Kayıt var ama alan adları başka: sipariş numarası okunamıyor.
			_, _ = w.Write([]byte(`[{"paketNo":"PK-1","kalemler":[]}]`))
			return
		}
		_, _ = w.Write([]byte(`[]`))
	})

	hb := NewHepsiburada(c)
	hb.SetBaseURL(s.URL)

	_, err := hb.Fetch(context.Background(), "satici-1", hbCreds(), testWindow())
	if err == nil {
		t.Fatal("okunamayan yanıt hata dönmeliydi; sessiz kalırsa paket kaybolur")
	}
	if !strings.Contains(err.Error(), "alan") {
		t.Errorf("hata alan adlarını söylemeli: %v", err)
	}
}

// AÇIK uçlara timespan VERİLMELİ.
//
// Bu testin eskisi tam tersini savunuyordu: "timespan sonucu 7 güne kısıyor,
// verilmemeli." Canlı ölçüm tersini gösterdi — parametresiz çağrı son 24
// saati döndürüyor, parametre pencereyi GENİŞLETİYOR:
//
//	timespan yok  -> 4 kayit     timespan=48    -> 5
//	timespan=24   -> 4           timespan=4320  -> 5
//
// Eski varsayım yüzünden 25 saatlik açık bir paket listeden düştü ve kayıp
// tespiti onu iptal etti; pazaryerinde paket hâlâ açıktı.
func TestHepsiburadaSendsTimespanToOpenEndpoints(t *testing.T) {
	var mu sync.Mutex
	open := map[string]url.Values{}
	closed := map[string]url.Values{}

	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		switch {
		case strings.HasPrefix(r.URL.Path, "/orders/"):
			open["/orders"] = r.URL.Query()
		case r.URL.Path == "/packages/merchantid/magaza-1":
			open["/packages"] = r.URL.Query()
		default:
			closed[r.URL.Path] = r.URL.Query()
		}
		mu.Unlock()

		if strings.HasPrefix(r.URL.Path, "/orders/") {
			_, _ = w.Write([]byte(`{"items":[]}`))
			return
		}
		_, _ = w.Write([]byte(`[]`))
	})

	hb := NewHepsiburada(c)
	hb.SetBaseURL(s.URL)
	if _, err := hb.Fetch(context.Background(), "satici-1", hbCreds(), testWindow()); err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()

	if len(open) != 2 {
		t.Fatalf("iki açık uç beklenir (/packages, /orders), %d çağrıldı: %v",
			len(open), open)
	}
	for name, q := range open {
		ts := q.Get("timespan")
		if ts == "" {
			t.Errorf("%s ucunda timespan yok; parametresiz çağrı son 24 saati döndürür", name)
			continue
		}
		hours, err := strconv.Atoi(ts)
		if err != nil || hours < 24 {
			t.Errorf("%s ucunda timespan=%q geçersiz; asgari 24 olmalı", name, ts)
		}
		if q.Get("limit") == "" || q.Get("offset") == "" {
			t.Errorf("%s ucunda limit+offset ikilisi eksik: %v", name, q)
		}
	}

	// Kapalı uçlarda timespan YOK: üç değerde de aynı sayı döndüğü
	// ölçüldü, yani varsayılan pencere uygulamıyorlar.
	for path, q := range closed {
		if q.Get("timespan") != "" {
			t.Errorf("%s kapalı ucunda timespan var (%q); gereksiz",
				path, q.Get("timespan"))
		}
	}
}

// timespan değeri pencereden türüyor ve iki sınırın arasında kalıyor.
func TestHepsiburadaTimespanStaysWithinBounds(t *testing.T) {
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	minHours := int(hbMinWindow / time.Hour)
	maxHours := int(hbMaxHistory / time.Hour)

	cases := []struct {
		name  string
		since time.Time
		want  int
	}{
		{"pencere yok", time.Time{}, maxHours},
		{"bir saat once", now.Add(-1 * time.Hour), minHours},
		{"tam asgari", now.Add(-hbMinWindow), minHours},
		{"uc gun", now.Add(-3 * 24 * time.Hour), 72},
		{"iki hafta", now.Add(-14 * 24 * time.Hour), 336},
		{"azamiden eski", now.Add(-2 * hbMaxHistory), maxHours},
		{"gelecek tarih", now.Add(24 * time.Hour), maxHours},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			got := hbTimespan(application.SyncWindow{Since: tt.since, Until: now}, now)
			if got != tt.want {
				t.Errorf("timespan %d olmalı, %d oldu", tt.want, got)
			}
			if got < minHours || got > maxHours {
				t.Errorf("timespan=%d sınırların (%d-%d) dışında", got, minHours, maxHours)
			}
		})
	}
}

// Buçuklu pencere YUKARI yuvarlanıyor: aşağı yuvarlamak pencerenin
// başındaki siparişi dışarıda bırakırdı.
func TestHepsiburadaTimespanRoundsUp(t *testing.T) {
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	w := application.SyncWindow{Since: now.Add(-(72*time.Hour + time.Minute)), Until: now}

	if got := hbTimespan(w, now); got != 73 {
		t.Errorf("72 saat 1 dakika için 73 beklenir, %d oldu", got)
	}
}

// Tur, kapsadığı en eski tarihi bildiriyor. Kayıp tespitinin tabanı bu;
// sıfır kalırsa tespit hiç çalışmıyor.
func TestHepsiburadaReportsCoveredSince(t *testing.T) {
	baseURL, c, _ := hbServer(t, map[string][]string{})

	hb := NewHepsiburada(c)
	hb.SetBaseURL(baseURL)
	res, err := hb.Fetch(context.Background(), "satici-1", hbCreds(), testWindow())
	if err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}
	if res.CoveredSince.IsZero() {
		t.Fatal("tamamlanan tur CoveredSince bildirmeli; sıfır kalırsa kayıp tespiti atlanır")
	}
	if !res.CoveredSince.Before(time.Now().UTC()) {
		t.Errorf("CoveredSince geçmişte olmalı: %v", res.CoveredSince)
	}
}

// Yarım tur kapsanan tarih BİLDİRMİYOR: hiçbir aralık eksiksiz
// sorulmamıştır, kayıp tespiti çalışmamalı.
func TestHepsiburadaPartialRoundReportsNoCoveredSince(t *testing.T) {
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})

	hb := NewHepsiburada(c)
	hb.SetBaseURL(s.URL)
	res, err := hb.Fetch(context.Background(), "satici-1", hbCreds(), testWindow())
	if err == nil {
		t.Fatal("sunucu hata döndürdü, çekme de hata döndürmeli")
	}
	if !res.CoveredSince.IsZero() {
		t.Errorf("yarım turda CoveredSince sıfır kalmalı, %v oldu", res.CoveredSince)
	}
}

// Dört paket ucunun hepsi çağrılmalı.
func TestHepsiburadaCallsAllFourPackageEndpoints(t *testing.T) {
	baseURL, c, paths := hbServer(t, map[string][]string{})

	hb := NewHepsiburada(c)
	hb.SetBaseURL(baseURL)
	if _, err := hb.Fetch(context.Background(), "satici-1", hbCreds(), testWindow()); err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}

	got := paths()
	endpoints := append(append([]hbPackageEndpoint{}, hbPackageEndpoints...), hbStatusEndpoints...)
	if len(endpoints) != 4 {
		t.Fatalf("dört paket ucu beklenir, tabloda %d var", len(endpoints))
	}
	for _, endpoint := range endpoints {
		want := "/packages/merchantid/magaza-1" + endpoint.path
		found := false
		for _, path := range got {
			if path == want {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("%s ucu çağrılmadı", want)
		}
	}
}

// --- Kapalı durum uçları: KALEMSİZ BİLDİRİM ---
//
// CANLIDA ÖLÇÜLDÜ: bu üç uç paketin tamamını değil yalnız "şu paket teslim
// edildi" bilgisini döndürüyor. Kalem, müşteri, adres yok. Bu yüzden
// sipariş değil BİLDİRİM üretiyorlar; var olan kaydı güncelliyorlar.

// hbStatusServer, kapalı durum uçlarını canlıdaki şekille yanıtlayan sunucu.
func hbStatusServer(t *testing.T, endpoints map[string][]string) (string, directClient) {
	t.Helper()

	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/orders/") {
			_, _ = w.Write([]byte(`{"items":[]}`))
			return
		}
		if offset, _ := strconv.Atoi(r.URL.Query().Get("offset")); offset > 0 {
			_, _ = w.Write([]byte(`{"items":[],"totalCount":0}`))
			return
		}

		suffix := strings.TrimPrefix(r.URL.Path, "/packages/merchantid/magaza-1")
		packages, ok := endpoints[suffix]
		if !ok || len(packages) == 0 {
			_, _ = w.Write([]byte(`{"items":[],"totalCount":0}`))
			return
		}

		// ALAN ADLARI CANLI YANITTAN: PackageNumber, OrderNumber, Barcode,
		// DeliveredDate. Kalem dizisi YOK — uydurma eklenmiyor.
		var sb strings.Builder
		sb.WriteString(`{"items":[`)
		for i, pkgNo := range packages {
			if i > 0 {
				sb.WriteString(",")
			}
			fmt.Fprintf(&sb, `{"Id":%d,"MerchantId":"magaza-1",
				"PackageNumber":"%s","OrderNumber":"SIP-%s",
				"OrderNumbers":["SIP-%s"],"Barcode":"BRK-%s",
				"DeliveredDate":"2026-03-05T10:00:00","HasInvoice":true,
				"EtgbNo":null}`, i+1, pkgNo, pkgNo, pkgNo, pkgNo)
		}
		fmt.Fprintf(&sb, `],"limit":10,"offset":0,"pageCount":1,"totalCount":%d}`,
			len(packages))
		_, _ = w.Write([]byte(sb.String()))
	})
	return s.URL, c
}

func findReport(t *testing.T, rs []application.PackageStatusReport, packageNo string) application.PackageStatusReport {
	t.Helper()
	for _, r := range rs {
		if r.MarketplacePackageID == packageNo {
			return r
		}
	}
	t.Fatalf("%s paketi için bildirim gelmedi (%d bildirim var)", packageNo, len(rs))
	return application.PackageStatusReport{}
}

// KARGODAKİ PAKET BİLDİRİLMELİ. Bütün satıcılarda "Kargoda" sekmesinin 0
// görünmesinin sebebi bu ucun hiç çağrılmamasıydı.
func TestHepsiburadaShippedEndpointYieldsStatusReport(t *testing.T) {
	baseURL, c := hbStatusServer(t, map[string][]string{"/shipped": {"100"}})

	hb := NewHepsiburada(c)
	hb.SetBaseURL(baseURL)

	res, err := hb.Fetch(context.Background(), "satici-1", hbCreds(), testWindow())
	if err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}

	// Sipariş ÜRETİLMEMELİ: kalem yok, uydurulmamalı.
	if len(res.Orders) != 0 {
		t.Errorf("kalemsiz uçtan sipariş üretilmemeli, %d sipariş geldi", len(res.Orders))
	}

	r := findReport(t, res.Reports, "100")
	if r.Target != domain.StatusInTransit {
		t.Errorf("kargo ucu kargoda hedefi vermeli, %v geldi", r.Target)
	}
	if r.ChannelStatus != "Shipped" {
		t.Errorf("ham durum Shipped olmalı, %q geldi", r.ChannelStatus)
	}
	if r.MarketplaceOrderNo != "SIP-100" {
		t.Errorf("sipariş numarası okunmalı, %q geldi", r.MarketplaceOrderNo)
	}
}

func TestHepsiburadaDeliveredEndpointYieldsStatusReport(t *testing.T) {
	baseURL, c := hbStatusServer(t, map[string][]string{"/delivered": {"200"}})

	hb := NewHepsiburada(c)
	hb.SetBaseURL(baseURL)

	res, err := hb.Fetch(context.Background(), "satici-1", hbCreds(), testWindow())
	if err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}
	if r := findReport(t, res.Reports, "200"); r.Target != domain.StatusDelivered {
		t.Errorf("teslim ucu teslim hedefi vermeli, %v geldi", r.Target)
	}
}

func TestHepsiburadaUndeliveredEndpointYieldsStatusReport(t *testing.T) {
	baseURL, c := hbStatusServer(t, map[string][]string{"/undelivered": {"300"}})

	hb := NewHepsiburada(c)
	hb.SetBaseURL(baseURL)

	res, err := hb.Fetch(context.Background(), "satici-1", hbCreds(), testWindow())
	if err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}
	if r := findReport(t, res.Reports, "300"); r.Target != domain.StatusReturned {
		t.Errorf("teslim edilemeyen paket iade hedefi vermeli, %v geldi", r.Target)
	}
}

// AYNI PAKET İKİ UÇTAN DÖNERSE iki bildirim geliyor ve sıra ileri durumu
// sonda bırakıyor. Hangisinin uygulanacağına NextLocalStatus karar veriyor;
// adapter yalnız "pazaryeri şunu dedi" diyor.
func TestHepsiburadaYieldsTwoReportsForSamePackage(t *testing.T) {
	baseURL, c := hbStatusServer(t, map[string][]string{
		"/shipped":   {"400"},
		"/delivered": {"400"},
	})

	hb := NewHepsiburada(c)
	hb.SetBaseURL(baseURL)

	res, err := hb.Fetch(context.Background(), "satici-1", hbCreds(), testWindow())
	if err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}

	var targets []domain.LocalStatus
	for _, r := range res.Reports {
		if r.MarketplacePackageID == "400" {
			targets = append(targets, r.Target)
		}
	}
	if len(targets) != 2 {
		t.Fatalf("iki uçtan iki bildirim beklenir, %d geldi", len(targets))
	}
	if targets[len(targets)-1] != domain.StatusDelivered {
		t.Errorf("ileri durum sonda olmalı, son bildirim %v", targets[len(targets)-1])
	}

	// Geçiş kuralı: kargodaki paket teslim olabilir, tersi olamaz.
	if !domain.StatusInTransit.CanTransitionTo(domain.StatusDelivered) {
		t.Error("kargodaki paket teslim olabilmeli")
	}
	if domain.StatusDelivered.CanTransitionTo(domain.StatusInTransit) {
		t.Error("teslim edilmiş paket kargoya geri dönmemeli")
	}
}

// Paket numarası taşımayan kayıt eşlenemez: hata dönmeli, sessiz kalmamalı.
func TestHepsiburadaReturnsErrorForStatusRecordWithoutPackageNumber(t *testing.T) {
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/orders/") {
			_, _ = w.Write([]byte(`{"items":[]}`))
			return
		}
		if strings.HasSuffix(r.URL.Path, "/shipped") {
			// Alan adları değişmiş: paket numarası okunamıyor.
			_, _ = w.Write([]byte(`{"items":[{"paketNo":"PK-1"}],"totalCount":1}`))
			return
		}
		_, _ = w.Write([]byte(`{"items":[],"totalCount":0}`))
	})

	hb := NewHepsiburada(c)
	hb.SetBaseURL(s.URL)

	if _, err := hb.Fetch(context.Background(), "satici-1", hbCreds(), testWindow()); err == nil {
		t.Fatal("eşlenemeyen kayıtlar hata dönmeliydi; sessiz kalırsa durum hiç güncellenmez")
	}
}

// Tur tamamlanınca imleç yazılmalı. Hepsiburada eskiden imleci HİÇ
// yazmıyordu: kapalı kaldıktan sonra nereden devam edeceği bilinmiyordu.
func TestHepsiburadaWritesCursor(t *testing.T) {
	baseURL, c, _ := hbServer(t, map[string][]string{})

	hb := NewHepsiburada(c)
	hb.SetBaseURL(baseURL)

	w := testWindow()
	res, err := hb.Fetch(context.Background(), "satici-1", hbCreds(), w)
	if err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}
	if res.Cursor.LastSynced.IsZero() {
		t.Fatal("tamamlanan tur imleç yazmalı; yoksa kapalı kalma telafisi çalışmaz")
	}
	if !res.Cursor.LastSynced.Equal(w.Until) {
		t.Errorf("imleç pencerenin sonu olmalı.\nbeklenen: %v\ngelen:    %v",
			w.Until, res.Cursor.LastSynced)
	}
}

// Bir uç patlarsa imleç İLERLEMEMELİ.
func TestHepsiburadaPartialRoundKeepsCursor(t *testing.T) {
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/delivered") {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/orders/") {
			_, _ = w.Write([]byte(`{"items":[]}`))
			return
		}
		_, _ = w.Write([]byte(`[]`))
	})

	hb := NewHepsiburada(c)
	hb.SetBaseURL(s.URL)

	res, err := hb.Fetch(context.Background(), "satici-1", hbCreds(), testWindow())
	if err == nil {
		t.Fatal("uç patladı, hata dönmeliydi")
	}
	if !res.Cursor.LastSynced.IsZero() {
		t.Errorf("yarım turda imleç ilerlememeli: %v", res.Cursor.LastSynced)
	}
	if !res.HasMore {
		t.Error("yarım tur HasMore true dönmeli")
	}
}

// --- Trendyol: tarih penceresi ---

// HER ÇAĞRIYA TARİH PENCERESİ verilmeli. Eskiden verilmiyordu
// ve Trendyol kendiliğinden son 2 haftayla sınırlıyordu.
func TestTrendyolSendsDateWindowOnEveryCall(t *testing.T) {
	var mu sync.Mutex
	var queries []url.Values

	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		queries = append(queries, r.URL.Query())
		mu.Unlock()
		_, _ = w.Write([]byte(`{"content":[],"totalElements":0}`))
	})

	ty := NewTrendyol(c)
	ty.SetBaseURL(s.URL)
	if _, err := ty.Fetch(context.Background(), "satici-1", map[string]string{
		"supplier_id": "123", "api_key": "k", "api_secret": "s",
	}, testWindow()); err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()

	// HER ÇAĞRIDA pencere olmalı — statülü olsun olmasın. Parametre adları
	// iki uçta farklı: eski uç startDate/endDate, akış ucu
	// lastModifiedStartDate/lastModifiedEndDate.
	if len(queries) == 0 {
		t.Fatal("hiç çağrı yapılmadı")
	}
	for i, q := range queries {
		start, end := tyWindowParams(q)
		if start == "" || end == "" {
			t.Errorf("%d. çağrıda tarih penceresi yok: %v", i+1, q)
		}
	}

}

// tyWindowParams, iki ucun tarih parametrelerini tek yerden okur.
func tyWindowParams(q url.Values) (start, end string) {
	if v := q.Get("lastModifiedStartDate"); v != "" {
		return v, q.Get("lastModifiedEndDate")
	}
	return q.Get("startDate"), q.Get("endDate")
}

// STATÜ FİLTRESİ GÖNDERİLMEMELİ.
//
// Statü listesi tutulduğu sürece bir statüyü yazmayı unutmak sessiz veri
// kaybı demek: canlıda Cancelled, Returned ve UnDelivered listede yoktu ve
// yalnız statüsüz ikinci bir çağrı sayesinde geliyorlardı. O ikinci çağrı
// hatayı gizliyor, üstelik istek sayısını ikiye katlıyordu.
//
// Tek statüsüz çağrı her statüyü kapsıyor. Bu test filtrenin geri
// gelmesini engelliyor.
func TestTrendyolSendsNoStatusFilter(t *testing.T) {
	var mu sync.Mutex
	var queries []url.Values

	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		queries = append(queries, r.URL.Query())
		mu.Unlock()
		_, _ = w.Write([]byte(`{"hasMore":false,"size":0,"content":[]}`))
	})

	ty := NewTrendyol(c)
	ty.SetBaseURL(s.URL)
	if _, err := ty.Fetch(context.Background(), "satici-1", map[string]string{
		"supplier_id": "123", "api_key": "k", "api_secret": "s",
	}, testWindow()); err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(queries) != 1 {
		t.Fatalf("dilim başına TEK çağrı beklenir, %d atıldı", len(queries))
	}
	for _, name := range []string{"packageItemStatuses", "status"} {
		if queries[0].Get(name) != "" {
			t.Errorf("%s gönderilmiş (%q); unutulan statü sessizce kaybolur",
				name, queries[0].Get(name))
		}
	}
}

// Uzun pencere 14 günlük dilimlere bölünmeli.
func TestTrendyolSlicesLongWindow(t *testing.T) {
	var mu sync.Mutex
	ranges := map[string]bool{}

	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		start, end := tyWindowParams(r.URL.Query())
		mu.Lock()
		ranges[start+"-"+end] = true
		mu.Unlock()
		if strings.HasSuffix(r.URL.Path, "/orders/stream") {
			_, _ = w.Write([]byte(`{"hasMore":false,"size":0,"content":[]}`))
			return
		}
		_, _ = w.Write([]byte(`{"content":[],"totalElements":0}`))
	})

	ty := NewTrendyol(c)
	ty.SetBaseURL(s.URL)

	// 40 gün: 14 + 14 + 12 = üç dilim.
	w := windowOf(40 * 24 * time.Hour)
	if _, err := ty.Fetch(context.Background(), "satici-1", map[string]string{
		"supplier_id": "123", "api_key": "k", "api_secret": "s",
	}, w); err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(ranges) != 3 {
		t.Errorf("40 günlük pencere 3 ayrı aralık olmalı, %d aralık istendi: %v",
			len(ranges), ranges)
	}
}

// --- N11: yarım statü turunda imleç ---

// Statü turu bitmeden zaman imleci İLERLEMEMELİ: sorulmamış statüler atlanır.
func TestN11KeepsTimeCursorOnPartialRound(t *testing.T) {
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Type") == "text/xml" ||
			strings.Contains(r.URL.Path, "Service") {
			_, _ = w.Write([]byte(n11EmptySOAP))
			return
		}
		_, _ = w.Write([]byte(`{"content":[]}`))
	})

	n := NewN11(c)
	n.soapGap = 0
	n.SetBaseURL(s.URL)

	w := testWindow()
	res, err := n.Fetch(context.Background(), "satici-1",
		map[string]string{"app_key": "k", "app_secret": "s"}, w)
	if err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}

	if !res.HasMore {
		t.Fatal("ilk turda statü turu bitmedi; HasMore true olmalı")
	}
	if !res.Cursor.LastSynced.IsZero() {
		t.Errorf("yarım statü turunda zaman imleci ilerlememeli: %v",
			res.Cursor.LastSynced)
	}
	if res.Cursor.State == "" {
		t.Error("sıradaki statü imleçte taşınmalı")
	}
}

// --- Yardımcılar ---

func hbFindPackage(t *testing.T, orders []*domain.Order, packageNo string) *domain.Package {
	t.Helper()
	for _, o := range orders {
		for _, p := range o.Packages() {
			if p.MarketplacePackageID() == packageNo {
				return p
			}
		}
	}
	t.Fatalf("%s paketi gelmedi", packageNo)
	return nil
}

// n11EmptySOAP, boş ama geçerli bir DetailedOrderList yanıtı.
const n11EmptySOAP = `<?xml version="1.0"?><Envelope><Body>
	<DetailedOrderListResponse><result><status>success</status></result>
	<orderList></orderList><pagingData><pageCount>0</pageCount>
	<currentPage>0</currentPage></pagingData>
	</DetailedOrderListResponse></Body></Envelope>`

// --- Hepsiburada yanıt şekilleri ---
//
// Canlıda ölçüldü: /packages düz dizi, kapalı durum uçları sayfalama
// zarfıyla sarılmış nesne döndürüyor. Belge bunu yazmıyor.

func TestHepsiburadaReadsPlainArrayResponse(t *testing.T) {
	var l hbPackageList
	body := []byte(`[{"packageNumber":"PK-1",
		"items":[{"lineItemId":"L1","orderNumber":"SIP-1"}]}]`)
	if err := json.Unmarshal(body, &l); err != nil {
		t.Fatalf("düz dizi okunamadı: %v", err)
	}
	if len(l.Items) != 1 || l.Items[0].PackageNumber != "PK-1" {
		t.Errorf("paket okunamadı: %+v", l.Items)
	}
	if l.Enveloped {
		t.Error("düz dizi zarflı sayılmamalı")
	}
}

// ZARF ŞEKLİ: alan adları canlı yanıttan alındı (items, limit, offset,
// pageCount, totalCount). Uydurma ad yok.
func TestHepsiburadaReadsEnvelopedResponse(t *testing.T) {
	var l hbPackageList
	body := []byte(`{"items":[{"packageNumber":"PK-9",
		"items":[{"lineItemId":"L9","orderNumber":"SIP-9"}]}],
		"limit":10,"offset":0,"pageCount":1,"totalCount":1}`)
	if err := json.Unmarshal(body, &l); err != nil {
		t.Fatalf("zarflı yanıt okunamadı: %v", err)
	}
	if len(l.Items) != 1 || l.Items[0].PackageNumber != "PK-9" {
		t.Fatalf("zarf içindeki paket okunamadı: %+v", l.Items)
	}
	if !l.Enveloped {
		t.Error("zarf tanınmalı")
	}
	if l.TotalCount != 1 {
		t.Errorf("toplam sayı okunmalı, %d geldi", l.TotalCount)
	}
}

// Kapalı durum ucu ZARF döndürdüğünde de paket gelmeli. Bu, canlıda bütün
// turu düşüren hatanın testi.
func TestHepsiburadaReadsEnvelopedShippedEndpoint(t *testing.T) {
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/orders/") {
			_, _ = w.Write([]byte(`{"items":[]}`))
			return
		}
		offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
		if strings.HasSuffix(r.URL.Path, "/shipped") && offset == 0 {
			// Canlıdaki şekil: sayfalama zarfı, kalemsiz kayıt.
			_, _ = w.Write([]byte(`{"items":[{
				"Id":1,"MerchantId":"magaza-1","PackageNumber":"PK-500",
				"OrderNumber":"SIP-500","OrderNumbers":["SIP-500"],
				"Barcode":"BRK-1","DeliveredDate":"2026-03-05T10:00:00",
				"HasInvoice":true,"EtgbNo":null}],
				"limit":10,"offset":0,"pageCount":1,"totalCount":1}`))
			return
		}
		_, _ = w.Write([]byte(`[]`))
	})

	hb := NewHepsiburada(c)
	hb.SetBaseURL(s.URL)

	res, err := hb.Fetch(context.Background(), "satici-1", hbCreds(), testWindow())
	if err != nil {
		t.Fatalf("zarflı yanıt bütün turu düşürmemeli: %v", err)
	}

	r := findReport(t, res.Reports, "PK-500")
	if r.Target != domain.StatusInTransit {
		t.Errorf("zarf içinden gelen bildirim kargoda hedefi vermeli, %v geldi", r.Target)
	}
}

// --- Trendyol akış ucu ---

// hasMore FALSE OLANA KADAR imleçle devam edilmeli. Durma ölçütü dönen
// kayıt sayısı DEĞİL: akış ucu dolu olmayan sayfadan sonra da devam
// edebiliyor.
func TestTrendyolStreamStopsWhenHasMoreIsFalse(t *testing.T) {
	var mu sync.Mutex
	var cursors []string

	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/orders/stream") {
			// Teslimat noktası çağrısı eski uçta; boş dönüyor.
			_, _ = w.Write([]byte(`{"content":[],"totalElements":0}`))
			return
		}

		cursor := r.URL.Query().Get("nextCursor")
		mu.Lock()
		cursors = append(cursors, cursor)
		n := len(cursors)
		mu.Unlock()

		// Üç sayfa: ikisinde hasMore true, üçüncüde false. Sayfalar TEK
		// kayıt taşıyor — kayıt sayısına bakan bir döngü ilk sayfada
		// durur ve iki sayfa kaybolur.
		body := func(idx int, hasMore bool, next string) string {
			return fmt.Sprintf(`{"hasMore":%t,"size":1,"nextCursor":"%s",
				"content":[{"orderNumber":"SIP-%d","shipmentPackageId":%d,
				  "status":"Created","orderDate":1772000000000,
				  "shipmentAddress":{"city":"İstanbul"},
				  "customerFirstName":"Ali","customerLastName":"V",
				  "lines":[{"id":%d,"productName":"Ürün","barcode":"B",
				    "merchantSku":"S","quantity":1,"amount":100}]}]}`,
				hasMore, next, idx, 900+idx, 700+idx)
		}
		switch n {
		case 1:
			_, _ = w.Write([]byte(body(1, true, "CUR-2")))
		case 2:
			_, _ = w.Write([]byte(body(2, true, "CUR-3")))
		default:
			_, _ = w.Write([]byte(body(3, false, "")))
		}
	})

	ty := NewTrendyol(c)
	ty.SetBaseURL(s.URL)

	res, err := ty.Fetch(context.Background(), "satici-1", map[string]string{
		"supplier_id": "123", "api_key": "k", "api_secret": "s",
	}, testWindow())
	if err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}

	mu.Lock()
	got := append([]string{}, cursors...)
	mu.Unlock()

	if len(got) != 3 {
		t.Fatalf("hasMore false olana kadar 3 istek atılmalı, %d atıldı: %v",
			len(got), got)
	}
	if len(res.Orders) != 3 {
		t.Errorf("üç sayfanın siparişi de gelmeli, %d geldi", len(res.Orders))
	}
}

// İMLEÇ OLDUĞU GİBİ GERİ GÖNDERİLMELİ. Belge: "nextCursor opaque bir
// değerdir, parse edilmemeli, değiştirilmemelidir."
func TestTrendyolStreamSendsCursorUnchanged(t *testing.T) {
	const cursor = "eyJvZmZzZXQiOjEyM30=.OPAQUE/+value=="

	var mu sync.Mutex
	var seen []string

	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/orders/stream") {
			_, _ = w.Write([]byte(`{"content":[],"totalElements":0}`))
			return
		}
		if cur := r.URL.Query().Get("nextCursor"); cur != "" {
			mu.Lock()
			seen = append(seen, cur)
			mu.Unlock()
			_, _ = w.Write([]byte(`{"hasMore":false,"size":0,"content":[]}`))
			return
		}
		_, _ = w.Write([]byte(fmt.Sprintf(
			`{"hasMore":true,"size":0,"nextCursor":%q,"content":[]}`, cursor)))
	})

	ty := NewTrendyol(c)
	ty.SetBaseURL(s.URL)
	if _, err := ty.Fetch(context.Background(), "satici-1", map[string]string{
		"supplier_id": "123", "api_key": "k", "api_secret": "s",
	}, testWindow()); err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(seen) != 1 {
		t.Fatalf("imleçli tek istek beklenir, %d geldi: %v", len(seen), seen)
	}
	if seen[0] != cursor {
		t.Errorf("imleç değiştirilmemeli.\nbeklenen: %q\ngelen:    %q",
			cursor, seen[0])
	}
}

// İLK İSTEKTE nextCursor GÖNDERİLMEMELİ (belge kuralı).
func TestTrendyolStreamOmitsCursorOnFirstRequest(t *testing.T) {
	var firstQuery url.Values
	var mu sync.Mutex

	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/orders/stream") {
			mu.Lock()
			if firstQuery == nil {
				firstQuery = r.URL.Query()
			}
			mu.Unlock()
			_, _ = w.Write([]byte(`{"hasMore":false,"size":0,"content":[]}`))
			return
		}
		_, _ = w.Write([]byte(`{"content":[],"totalElements":0}`))
	})

	ty := NewTrendyol(c)
	ty.SetBaseURL(s.URL)
	if _, err := ty.Fetch(context.Background(), "satici-1", map[string]string{
		"supplier_id": "123", "api_key": "k", "api_secret": "s",
	}, testWindow()); err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if firstQuery == nil {
		t.Fatal("akış ucu hiç çağrılmadı")
	}
	if firstQuery.Has("nextCursor") {
		t.Error("ilk istekte nextCursor gönderilmemeli")
	}
	if firstQuery.Get("lastModifiedStartDate") == "" ||
		firstQuery.Get("lastModifiedEndDate") == "" {
		t.Errorf("akış ucuna tarih penceresi verilmeli: %v", firstQuery)
	}
}

// hasMore true ama nextCursor boşsa akış ilerletilemiyor: hata dönmeli,
// sessizce durulmamalı (sessiz durma veri kaybı).
func TestTrendyolStreamReturnsErrorOnEmptyCursor(t *testing.T) {
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/orders/stream") {
			_, _ = w.Write([]byte(`{"hasMore":true,"size":0,"nextCursor":"","content":[]}`))
			return
		}
		_, _ = w.Write([]byte(`{"content":[],"totalElements":0}`))
	})

	ty := NewTrendyol(c)
	ty.SetBaseURL(s.URL)
	if _, err := ty.Fetch(context.Background(), "satici-1", map[string]string{
		"supplier_id": "123", "api_key": "k", "api_secret": "s",
	}, testWindow()); err == nil {
		t.Fatal("ilerletilemeyen akış hata dönmeliydi")
	}
}

// Mikro ihracat siparişi İŞARETLENMELİ ve ülke kodu saklanmalı.
func TestTrendyolMarksMicroExport(t *testing.T) {
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/orders/stream") {
			_, _ = w.Write([]byte(`{"content":[],"totalElements":0}`))
			return
		}
		_, _ = w.Write([]byte(`{"hasMore":false,"size":2,"content":[
			{"orderNumber":"SIP-MICRO","shipmentPackageId":11,"status":"Created",
			 "orderDate":1772000000000,"micro":true,"countryCode":"AZ",
			 "shipmentAddress":{"city":"Baku"},
			 "customerFirstName":"A","customerLastName":"B",
			 "lines":[{"id":1,"productName":"Ü","barcode":"B","merchantSku":"S",
			   "quantity":1,"amount":100}]},
			{"orderNumber":"SIP-4P","shipmentPackageId":12,"status":"Created",
			 "orderDate":1772000000000,"is4P":true,"countryCode":"RO",
			 "shipmentAddress":{"city":"Bucharest"},
			 "customerFirstName":"C","customerLastName":"D",
			 "lines":[{"id":2,"productName":"Ü","barcode":"B","merchantSku":"S",
			   "quantity":1,"amount":100}]}]}`))
	})

	ty := NewTrendyol(c)
	ty.SetBaseURL(s.URL)

	res, err := ty.Fetch(context.Background(), "satici-1", map[string]string{
		"supplier_id": "123", "api_key": "k", "api_secret": "s",
	}, testWindow())
	if err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}

	find := func(orderNo string) *domain.Order {
		for _, o := range res.Orders {
			if o.MarketplaceOrderNo() == orderNo {
				return o
			}
		}
		t.Fatalf("%s siparişi gelmedi", orderNo)
		return nil
	}

	micro := find("SIP-MICRO")
	if micro.FulfillmentModel() != domain.ModelMicroExport {
		t.Errorf("micro bayrağı mikro ihracata eşlenmeli, %v geldi",
			micro.FulfillmentModel())
	}
	if micro.CountryCode() != "AZ" {
		t.Errorf("ülke kodu saklanmalı, %q geldi", micro.CountryCode())
	}
	if !micro.FulfillmentModel().Special() {
		t.Error("mikro ihracat yurt içi akıştan ayrılmalı")
	}

	brokered := find("SIP-4P")
	if brokered.FulfillmentModel() != domain.ModelBrokered {
		t.Errorf("is4P bayrağı aracılı satışa eşlenmeli, %v geldi",
			brokered.FulfillmentModel())
	}
	if brokered.CountryCode() != "RO" {
		t.Errorf("ülke kodu saklanmalı, %q geldi", brokered.CountryCode())
	}
}

// İki bayrak birden gelirse ARACILI kazanıyor: fatura kuralı daha
// kısıtlayıcı (fatura müşteriye değil pazaryerinin şirketine kesiliyor).
func TestTrendyolPrefersBrokeredSaleWhenBothFlagsSet(t *testing.T) {
	m := tyModel(tyPackage{Micro: true, Is4P: true})
	if m != domain.ModelBrokered {
		t.Errorf("iki bayrak birden gelince aracılı kazanmalı, %v geldi", m)
	}
}

// --- Teslim edilemeyen paket ---

// TRENDYOL'DA UnDelivered İADE DEĞİL, HÂLÂ KARGODA.
//
// Belge iki durumu ayırıyor: UnDelivered "müşteriye ulaştırılamadı",
// Returned "tedarikçiye GERİ DÖNDÜ, bu statüden sonra değişiklik yok".
// Yani teslim edilemeyen paket kargo ağında geri dönüyor; iade ancak
// satıcıya ulaşınca tamamlanıyor.
//
// İadeye düşürülürse Trendyol panelinde Kargoda görünen paket bizde İade
// sekmesine kayıyor ve sayılar tutmuyor — canlıda tam olarak bu oldu.
func TestTrendyolUnDeliveredStaysInTransit(t *testing.T) {
	s, ok := tyStatus("UnDelivered")
	if !ok {
		t.Fatal("UnDelivered tanınmalı")
	}
	if s != domain.StatusInTransit {
		t.Errorf("UnDelivered kargoda olmalı, %v geldi", s)
	}
	if !s.Open() {
		t.Error("teslim edilemeyen paket AÇIK kalmalı; kapanırsa akıbeti sorulmaz")
	}

	// Returned ise gerçekten son durum.
	r, ok := tyStatus("Returned")
	if !ok || r != domain.StatusReturned {
		t.Errorf("Returned iade olmalı, %v geldi", r)
	}
	if r.Open() {
		t.Error("satıcıya ulaşan iade kapalı olmalı")
	}
}

// AYNI KELİME, ZIT ANLAM. Pazarama'nın belgesi "dijital teslimat
// ürünlerinde kargo adımları atlanarak doğrudan 11 ya da 14'e alınır"
// diyor — yani 14 orada SON durum, Trendyol'daki gibi yol hâli değil.
//
// Ortak bir "teslim edilemedi" eşlemesi bu kararı süremez; eşleme
// adapter'a ait (marketplace.go'daki statusMapper notu).
func TestUndeliveredMapsPerMarketplace(t *testing.T) {
	ty, _ := tyStatus("UnDelivered")
	pz, _ := pzStatus("14")

	if ty == pz {
		t.Errorf("Trendyol ve Pazarama'da 'teslim edilemedi' aynı duruma "+
			"eşlenmiş (%v); belgeleri zıt akış tarif ediyor", ty)
	}
	if ty.Open() == pz.Open() {
		t.Error("birinde paket hâlâ yolda, diğerinde süreç bitmiş olmalı")
	}
}

// --- Trendyol: ödemesi onaylanmamış sipariş ---

// ÖDEMESİ BEKLEYEN SİPARİŞ PANELE GİRMEMELİ.
//
// Trendyol belgesi: "Awaiting, Verified ... ödeme onayından bekleyen
// siparişler. Bu statüdeki siparişler 'Created' statüsüne geçene kadar
// herhangi bir işlem yapmamanız gerekmektedir."
//
// Canlıda bu sipariş Yeni sekmesinde paket numarası 0, kargo kodu 0 ve
// taşıyıcı adı *** ile duruyordu; kullanıcı ödemesi tamamlanmamış siparişi
// paketleyebilirdi.
func TestTrendyolSkipsOrdersAwaitingPayment(t *testing.T) {
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		body := `{"hasMore":false,"size":2,"content":[
			{"orderNumber":"SIP-ODEME","shipmentPackageId":0,"id":0,
			 "status":"Awaiting","orderDate":1772000000000,
			 "cargoTrackingNumber":0,"cargoProviderName":"***",
			 "shipmentAddress":{"city":"Konya"},
			 "customerFirstName":"A","customerLastName":"B",
			 "lines":[{"id":1,"productName":"Ü","barcode":"B","merchantSku":"S",
			   "quantity":1,"price":100}]},
			{"orderNumber":"SIP-GERCEK","shipmentPackageId":5,"status":"Created",
			 "orderDate":1772000000000,"cargoTrackingNumber":77,
			 "cargoProviderName":"Sürat","shipmentAddress":{"city":"Bursa"},
			 "customerFirstName":"C","customerLastName":"D",
			 "lines":[{"id":2,"productName":"Ü","barcode":"B","merchantSku":"S",
			   "quantity":1,"price":100}]}]}`
		if !strings.HasSuffix(r.URL.Path, "/orders/stream") {
			// Teslimat noktası çağrısı STATÜSÜZ: ödemesi bekleyen sipariş
			// buradan giriyordu.
			_, _ = w.Write([]byte(`{"content":[` + `{"orderNumber":"SIP-ODEME",
				"shipmentPackageId":0,"id":0,"status":"Awaiting",
				"orderDate":1772000000000,"cargoTrackingNumber":0,
				"cargoProviderName":"***","shipmentAddress":{"city":"Konya"},
				"customerFirstName":"A","customerLastName":"B",
				"lines":[{"id":1,"productName":"Ü","barcode":"B",
				  "merchantSku":"S","quantity":1,"price":100}]}` +
				`],"totalElements":1}`))
			return
		}
		_, _ = w.Write([]byte(body))
	})

	ty := NewTrendyol(c)
	ty.SetBaseURL(s.URL)

	res, err := ty.Fetch(context.Background(), "satici-1", map[string]string{
		"supplier_id": "123", "api_key": "k", "api_secret": "s",
	}, testWindow())
	if err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}

	for _, o := range res.Orders {
		if o.MarketplaceOrderNo() == "SIP-ODEME" {
			t.Error("ödemesi bekleyen sipariş panele girmemeli")
		}
	}
	settled := false
	for _, o := range res.Orders {
		if o.MarketplaceOrderNo() == "SIP-GERCEK" {
			settled = true
		}
	}
	if !settled {
		t.Error("ödemesi tamamlanmış sipariş gelmeli; süzgeç fazla geniş")
	}
}

// --- Trendyol: termin süresi ---

// TERMİN, agreedDeliveryDate'ten gelir.
//
// estimatedDeliveryEndDate MÜŞTERİYE TESLİM tahmininin üst sınırı; termin
// değil ve her zaman daha geç. Yanlış alan yazılınca panel satıcıya
// olduğundan uzun süre gösteriyor, termin kaçıyor ve Trendyol ceza kesiyor.
func TestTrendyolDispatchDeadlineComesFromAgreedDeliveryDate(t *testing.T) {
	// Termin siparişten 1 gün sonra, teslim tahmini 6 gün sonra.
	const orderedAt = 1772000000000
	const deadline = orderedAt + 1*24*60*60*1000
	const deliveryEstimate = orderedAt + 6*24*60*60*1000

	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/orders/stream") {
			_, _ = w.Write([]byte(`{"content":[],"totalElements":0}`))
			return
		}
		_, _ = w.Write([]byte(fmt.Sprintf(`{"hasMore":false,"size":1,"content":[
			{"orderNumber":"SIP-1","shipmentPackageId":9,"status":"Created",
			 "orderDate":%d,"agreedDeliveryDate":%d,"estimatedDeliveryEndDate":%d,
			 "cargoTrackingNumber":77,"cargoProviderName":"Sürat",
			 "shipmentAddress":{"city":"Bursa"},
			 "customerFirstName":"A","customerLastName":"B",
			 "lines":[{"id":1,"productName":"Ü","barcode":"B","merchantSku":"S",
			   "quantity":1,"price":100}]}]}`, orderedAt, deadline, deliveryEstimate)))
	})

	ty := NewTrendyol(c)
	ty.SetBaseURL(s.URL)

	res, err := ty.Fetch(context.Background(), "satici-1", map[string]string{
		"supplier_id": "123", "api_key": "k", "api_secret": "s",
	}, testWindow())
	if err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}
	if len(res.Orders) != 1 || len(res.Orders[0].Packages()) != 1 {
		t.Fatalf("tek paket beklenir: %d sipariş", len(res.Orders))
	}

	got := res.Orders[0].Packages()[0].DispatchDeadline()
	want := epochMillisLocal(deadline)
	if !got.Equal(want) {
		t.Errorf("termin agreedDeliveryDate olmalı.\nbeklenen: %v\ngelen:    %v",
			want, got)
	}
	if got.Equal(epochMillisLocal(deliveryEstimate)) {
		t.Error("teslim tahmini termin olarak yazılmış; satıcıya fazladan " +
			"süre gösteriliyor ve termin kaçıyor")
	}
}

// agreedDeliveryDate yoksa teslim tahmini yedek olarak yazılıyor: yanlış
// bir süre, hiç süre göstermemekten iyi.
func TestTrendyolFallsBackToEstimatedDeliveryDate(t *testing.T) {
	const orderedAt = 1772000000000
	const deliveryEstimate = orderedAt + 6*24*60*60*1000

	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/orders/stream") {
			_, _ = w.Write([]byte(`{"content":[],"totalElements":0}`))
			return
		}
		_, _ = w.Write([]byte(fmt.Sprintf(`{"hasMore":false,"size":1,"content":[
			{"orderNumber":"SIP-2","shipmentPackageId":9,"status":"Created",
			 "orderDate":%d,"estimatedDeliveryEndDate":%d,
			 "cargoTrackingNumber":77,"cargoProviderName":"Sürat",
			 "shipmentAddress":{"city":"Bursa"},
			 "customerFirstName":"A","customerLastName":"B",
			 "lines":[{"id":1,"productName":"Ü","barcode":"B","merchantSku":"S",
			   "quantity":1,"price":100}]}]}`, orderedAt, deliveryEstimate)))
	})

	ty := NewTrendyol(c)
	ty.SetBaseURL(s.URL)
	res, err := ty.Fetch(context.Background(), "satici-1", map[string]string{
		"supplier_id": "123", "api_key": "k", "api_secret": "s",
	}, testWindow())
	if err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}
	if got := res.Orders[0].Packages()[0].DispatchDeadline(); got.IsZero() {
		t.Error("termin yoksa teslim tahmini yazılmalı; boş kalmamalı")
	}
}

// --- N11: termini geçmiş yeni sipariş ---

// LATE_SHIPMENT STATÜ TURUNDA OLMALI.
//
// N11'in belgesi SOAP arama durumlarını şöyle veriyor:
//
//	New · Approved · LATE_SHIPMENT · Rejected
//	Shipped · Delivered · Completed · Claimed
//
// LATE_SHIPMENT, termini geçmiş YENİ siparişin düştüğü statü. Listede
// olmadığı sürece o siparişler hiç sorulmuyor ve panelde görünmüyordu —
// hem de en acil olanlar.
func TestN11AsksForLateShipmentStatus(t *testing.T) {
	var found bool
	for _, s := range n11SearchStatuses {
		if s == "LATE_SHIPMENT" {
			found = true
		}
	}
	if !found {
		t.Error("LATE_SHIPMENT statü turunda yok; termini geçmiş yeni " +
			"siparişler panelde hiç görünmez")
	}

	// Ve bizde YENİ sayılmalı: gecikme ayrı bir aşama değil, hâlâ
	// gönderilmeyi bekliyor.
	s, ok := n11Status("LATE_SHIPMENT")
	if !ok {
		t.Fatal("LATE_SHIPMENT tanınmalı")
	}
	if s != domain.StatusNew {
		t.Errorf("termini geçmiş sipariş hâlâ Yeni olmalı, %v geldi", s)
	}
}

// Belgedeki SOAP arama durumlarının TAMAMI turda olmalı. Biri eksikse o
// kovadaki sipariş kaybolur.
func TestN11StatusRoundCoversAllDocumentedStatuses(t *testing.T) {
	// Kaynak: n11/siparis_entegrasyonu/uygulama_notlari.md, "Durumlar".
	documented := []string{
		"New", "Approved", "LATE_SHIPMENT", "Rejected",
		"Shipped", "Delivered", "Completed", "Claimed",
	}
	for _, b := range documented {
		var present bool
		for _, s := range n11SearchStatuses {
			if s == b {
				present = true
			}
		}
		if !present {
			t.Errorf("%s statü turunda yok; o kovadaki sipariş kaybolur", b)
		}
	}
}

// ROL:     DRIVEN ADAPTER
//          pkg/httpclient birim testleri (ADR-0029, 1. seviye). Gerçek dış
//          servis yok; httptest ile sahte sunucu kullanılıyor. Dört davranışın
//          her biri ayrı ayrı ölçülüyor: zaman aşımı, yeniden deneme, devre
//          kesici, hız sınırı.
// KALIP:   -

package httpclient

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"fullentegre/pkg/apperr"
)

// testKey, testlerde kullanılan anahtar. Her test kendi Client'ını kurduğu
// için anahtarlar birbirine karışmıyor.
var testKey = Key{Source: "testkaynak", Seller: "satici1"}

// fastDefaults, beklemeyi en aza indiren varsayılanlar. Testin saniyelerce
// sürmemesi için geri çekilme süreleri kısa.
func fastDefaults(retryMax int) Defaults {
	return Defaults{
		Timeout:      2 * time.Second,
		RetryMax:     retryMax,
		RetryWaitMin: time.Millisecond,
		RetryWaitMax: 5 * time.Millisecond,
	}
}

// newRequest, verilen adrese GET isteği hazırlar.
func newRequest(t *testing.T, url string) *http.Request {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		t.Fatalf("istek hazırlanamadı: %v", err)
	}
	return req
}

// --- Zaman aşımı ---

func TestTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		// Sunucu kasten geç yanıt veriyor.
		time.Sleep(300 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := New(Options{Defaults: Defaults{
		Timeout:      50 * time.Millisecond,
		RetryMax:     0,
		RetryWaitMin: time.Millisecond,
		RetryWaitMax: time.Millisecond,
	}})

	_, err := c.Do(context.Background(), testKey, newRequest(t, srv.URL))
	if err == nil {
		t.Fatal("zaman aşımında hata beklenir")
	}
	if !apperr.IsExternal(err) {
		t.Errorf("KindExternal beklenir: %v", err)
	}
}

func TestCanceledContextSendsNoRequest(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := New(Options{Defaults: fastDefaults(0)})

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // istek atılmadan iptal

	if _, err := c.Do(ctx, testKey, newRequest(t, srv.URL)); err == nil {
		t.Fatal("iptal edilmiş context'te hata beklenir")
	}
	if n := atomic.LoadInt32(&calls); n != 0 {
		t.Errorf("iptal edilmiş istek sunucuya gitmemeliydi, %d çağrı oldu", n)
	}
}

// --- Yeniden deneme ---

func TestSuccessfulRequestSentOnce(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := New(Options{Defaults: fastDefaults(3)})

	resp, err := c.Do(context.Background(), testKey, newRequest(t, srv.URL))
	if err != nil {
		t.Fatalf("istek başarısız: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("200 beklenir, %d geldi", resp.StatusCode)
	}
	if n := atomic.LoadInt32(&calls); n != 1 {
		t.Errorf("başarılı istek bir kez atılmalı, %d kez atıldı", n)
	}
}

func TestRetriesOnServerError(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	const retryMax = 2
	c := New(Options{Defaults: fastDefaults(retryMax)})

	_, err := c.Do(context.Background(), testKey, newRequest(t, srv.URL))
	if err == nil {
		t.Fatal("5xx sonrası hata beklenir")
	}

	// İlk deneme + retryMax kadar yeniden deneme.
	if n := atomic.LoadInt32(&calls); n != retryMax+1 {
		t.Errorf("%d çağrı beklenir, %d oldu", retryMax+1, n)
	}
}

// 4xx bir hata değil: istek ulaştı, karşı taraf cevap verdi. Yeniden
// denenmemesi gerekir — aynı yanlış istek on kez atılsa da sonuç değişmez.
func TestNoRetryOnClientError(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()

	c := New(Options{Defaults: fastDefaults(3)})

	resp, err := c.Do(context.Background(), testKey, newRequest(t, srv.URL))
	if err != nil {
		t.Fatalf("4xx hata olarak dönmemeli: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("401 beklenir, %d geldi", resp.StatusCode)
	}
	if n := atomic.LoadInt32(&calls); n != 1 {
		t.Errorf("4xx için yeniden denenmemeli, %d çağrı oldu", n)
	}
	if !IsAuthFailure(resp) {
		t.Error("401 yetki hatası sayılmalı")
	}
}

func TestUnreachableAddress(t *testing.T) {
	// Kapatılmış bir sunucunun adresi: bağlantı reddedilir.
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	addr := srv.URL
	srv.Close()

	c := New(Options{Defaults: fastDefaults(1)})

	_, err := c.Do(context.Background(), testKey, newRequest(t, addr))
	if err == nil {
		t.Fatal("ulaşılamayan adreste hata beklenir")
	}
	if !apperr.IsExternal(err) {
		t.Errorf("KindExternal beklenir: %v", err)
	}
}

// --- Devre kesici ---

func TestBreakerOpensAtThreshold(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	const threshold = 3
	c := New(Options{
		Defaults: fastDefaults(0), // yeniden deneme yok: sayım karışmasın
		Sources: map[string]SourceSettings{
			testKey.Source: {BreakerThreshold: threshold, BreakerTimeout: time.Hour},
		},
	})

	// Eşiğe kadar istekler sunucuya gider.
	for i := 0; i < threshold; i++ {
		if _, err := c.Do(context.Background(), testKey, newRequest(t, srv.URL)); err == nil {
			t.Fatalf("%d. istekte hata beklenir", i+1)
		}
	}
	if n := atomic.LoadInt32(&calls); n != threshold {
		t.Fatalf("eşiğe kadar %d çağrı beklenir, %d oldu", threshold, n)
	}

	// Devre açık: bundan sonraki istek sunucuya HİÇ gitmemeli.
	_, err := c.Do(context.Background(), testKey, newRequest(t, srv.URL))
	if err == nil {
		t.Fatal("devre açıkken hata beklenir")
	}
	var ae *apperr.Error
	if !errors.As(err, &ae) || ae.Code != CodeCircuitOpen {
		t.Errorf("kod %s beklenir: %v", CodeCircuitOpen, err)
	}
	if n := atomic.LoadInt32(&calls); n != threshold {
		t.Errorf("devre açıkken istek atılmamalı, çağrı %d'e çıktı", n)
	}
}

func TestBreakerRetriesAfterTimeout(t *testing.T) {
	var keepFailing atomic.Bool
	keepFailing.Store(true)

	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&calls, 1)
		if keepFailing.Load() {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := New(Options{
		Defaults: fastDefaults(0),
		Sources: map[string]SourceSettings{
			testKey.Source: {BreakerThreshold: 1, BreakerTimeout: 50 * time.Millisecond},
		},
	})

	// Devreyi aç.
	if _, err := c.Do(context.Background(), testKey, newRequest(t, srv.URL)); err == nil {
		t.Fatal("ilk istekte hata beklenir")
	}
	// Açıkken istek atılmıyor.
	if _, err := c.Do(context.Background(), testKey, newRequest(t, srv.URL)); err == nil {
		t.Fatal("devre açıkken hata beklenir")
	}

	// Süre dolsun ve sunucu düzelsin.
	keepFailing.Store(false)
	time.Sleep(80 * time.Millisecond)

	resp, err := c.Do(context.Background(), testKey, newRequest(t, srv.URL))
	if err != nil {
		t.Fatalf("süre sonunda yeniden denenmeliydi: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("200 beklenir, %d geldi", resp.StatusCode)
	}
}

// Bir anahtarın devresi açıldığında diğeri etkilenmemeli — ADR-0021'in
// anahtar başına tutma gerekçesi tam olarak bu.
func TestBreakerIsolatedPerKey(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/bozuk" {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := New(Options{
		Defaults: fastDefaults(0),
		Sources: map[string]SourceSettings{
			"kaynak": {BreakerThreshold: 1, BreakerTimeout: time.Hour},
		},
	})

	seller1 := Key{Source: "kaynak", Seller: "satici1"}
	seller2 := Key{Source: "kaynak", Seller: "satici2"}

	// seller1'in devresini aç.
	if _, err := c.Do(context.Background(), seller1, newRequest(t, srv.URL+"/bozuk")); err == nil {
		t.Fatal("hata beklenir")
	}
	if _, err := c.Do(context.Background(), seller1, newRequest(t, srv.URL+"/bozuk")); err == nil {
		t.Fatal("devre açık olmalı")
	}

	// seller2 hâlâ çalışmalı.
	resp, err := c.Do(context.Background(), seller2, newRequest(t, srv.URL+"/iyi"))
	if err != nil {
		t.Fatalf("başka satıcının devresi etkilenmemeliydi: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("200 beklenir, %d geldi", resp.StatusCode)
	}
}

// --- Hız sınırı ---

func TestRateLimitDelaysSecondRequest(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	// Saniyede 10 istek, ani istek payı 1: ikinci istek ~100 ms beklemeli.
	c := New(Options{
		Defaults: fastDefaults(0),
		Sources: map[string]SourceSettings{
			testKey.Source: {RequestsPerSecond: 10, Burst: 1},
		},
	})

	first, err := c.Do(context.Background(), testKey, newRequest(t, srv.URL))
	if err != nil {
		t.Fatalf("ilk istek başarısız: %v", err)
	}
	_ = first.Body.Close()

	start := time.Now()
	second, err := c.Do(context.Background(), testKey, newRequest(t, srv.URL))
	if err != nil {
		t.Fatalf("ikinci istek başarısız: %v", err)
	}
	_ = second.Body.Close()

	elapsed := time.Since(start)
	if elapsed < 50*time.Millisecond {
		t.Errorf("ikinci istek beklememiş, geçen süre %v", elapsed)
	}
}

func TestRateLimitIsolatedPerKey(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := New(Options{
		Defaults: fastDefaults(0),
		Sources: map[string]SourceSettings{
			"kaynak": {RequestsPerSecond: 2, Burst: 1},
		},
	})

	seller1 := Key{Source: "kaynak", Seller: "satici1"}
	seller2 := Key{Source: "kaynak", Seller: "satici2"}

	// Her satıcının kendi kovası dolu başlar; ikisi de beklemeden geçmeli.
	start := time.Now()
	for _, k := range []Key{seller1, seller2} {
		resp, err := c.Do(context.Background(), k, newRequest(t, srv.URL))
		if err != nil {
			t.Fatalf("%s isteği başarısız: %v", k, err)
		}
		_ = resp.Body.Close()
	}

	if elapsed := time.Since(start); elapsed > 200*time.Millisecond {
		t.Errorf("farklı satıcılar birbirini beklememeliydi, geçen süre %v", elapsed)
	}
}

func TestRateLimitCanceledWhileWaiting(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	// Saniyede 1 istek: ikinci istek uzun süre bekler.
	c := New(Options{
		Defaults: fastDefaults(0),
		Sources: map[string]SourceSettings{
			testKey.Source: {RequestsPerSecond: 1, Burst: 1},
		},
	})

	first, err := c.Do(context.Background(), testKey, newRequest(t, srv.URL))
	if err != nil {
		t.Fatalf("ilk istek başarısız: %v", err)
	}
	_ = first.Body.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	if _, err := c.Do(ctx, testKey, newRequest(t, srv.URL)); err == nil {
		t.Fatal("beklerken süre dolunca hata beklenir")
	} else if !apperr.IsExternal(err) {
		t.Errorf("KindExternal beklenir: %v", err)
	}
}

// --- Anahtar biçimi ---

func TestKeyString(t *testing.T) {
	if got := (Key{Source: "trendyol", Seller: "satici7"}).String(); got != "trendyol:satici7" {
		t.Errorf("anahtar biçimi yanlış: %s", got)
	}
	// Satıcı yoksa "-" yazılır ki iki anahtar aynı metne düşmesin.
	if got := (Key{Source: "tedarikci"}).String(); got != "tedarikci:-" {
		t.Errorf("satıcısız anahtar biçimi yanlış: %s", got)
	}
}

// Senaryo: gövde, Do döndükten SONRA ve PARÇA PARÇA okunuyor.
//
// Zaman aşımı context'i send'den dönerken kapatılırsa çağıran gövdeyi
// okurken "context canceled" alır. Küçük yanıt taşıma katmanında
// tamponlandığı için bu hata ancak AKAN bir gövdede görünür — gerçek
// pazaryeri trafiğinde de öyle ortaya çıktı: sipariş listesi hiç
// çözümlenemiyordu.
func TestBodyReadableAfterDoReturns(t *testing.T) {
	const head = `{"orders":[`
	const tail = `{"id":1}]}`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		// İlk parça gönderilip akış açık bırakılıyor; ikinci parça kısa bir
		// beklemeden sonra geliyor. Okuyucu beklemek zorunda kalıyor.
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(head))
		w.(http.Flusher).Flush()

		time.Sleep(150 * time.Millisecond)
		_, _ = w.Write([]byte(tail))
	}))
	defer srv.Close()

	c := New(Options{})
	req, _ := http.NewRequest(http.MethodGet, srv.URL, nil)

	resp, err := c.Do(context.Background(), Key{Source: "test"}, req)
	if err != nil {
		t.Fatalf("istek başarısız: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	// Do döndü; gövdenin GERİ KALANI şimdi okunuyor.
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("gövde okunamadı: %v — zaman aşımı context'i gövde "+
			"okunmadan kapanmış olabilir", err)
	}
	if string(body) != head+tail {
		t.Errorf("gövde eksik okundu: %q", string(body))
	}
}

// Gövde kapandıktan sonra context sızmamalı.
func TestBodyCloseReleasesResources(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	c := New(Options{})
	req, _ := http.NewRequest(http.MethodGet, srv.URL, nil)

	resp, err := c.Do(context.Background(), Key{Source: "test"}, req)
	if err != nil {
		t.Fatalf("istek başarısız: %v", err)
	}

	if err := resp.Body.Close(); err != nil {
		t.Errorf("gövde kapatılamadı: %v", err)
	}
	// İkinci kapatma panik üretmemeli (sync.Once koruyor).
	_ = resp.Body.Close()
}

// --- Yönlendirme ---

// Başka bir sunucuya yönlendirme izlenmemeli: kimlik başlıkları o sunucuya
// hiç ulaşmamalı ve yeniden deneme yapılmamalı.
func TestRefusesCrossHostRedirect(t *testing.T) {
	var leaked atomic.Int32
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("appSecret") != "" {
			leaked.Add(1)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer other.Close()

	var calls atomic.Int32
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		http.Redirect(w, r, other.URL+"/cal", http.StatusFound)
	}))
	defer origin.Close()

	c := New(Options{Defaults: fastDefaults(3)})
	req := newRequest(t, origin.URL)
	req.Header.Set("appKey", "anahtar")
	req.Header.Set("appSecret", "sir")

	resp, err := c.Do(context.Background(), testKey, req)
	if resp != nil {
		_ = resp.Body.Close()
	}
	if err == nil {
		t.Fatal("başka sunucuya yönlendirme reddedilmeliydi")
	}
	if !errors.Is(err, errCrossHostRedirect) {
		t.Errorf("yönlendirme hatası bekleniyordu, gelen: %v", err)
	}
	if leaked.Load() != 0 {
		t.Error("kimlik başlığı başka sunucuya gitti")
	}
	if calls.Load() != 1 {
		t.Errorf("reddedilen yönlendirme yeniden denenmemeli; istek sayısı %d", calls.Load())
	}
}

// Aynı sunucu içindeki yönlendirme izlenmeli.
func TestFollowsSameHostRedirect(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/eski" {
			http.Redirect(w, r, "/yeni", http.StatusMovedPermanently)
			return
		}
		_, _ = io.WriteString(w, "tamam")
	}))
	defer srv.Close()

	c := New(Options{Defaults: fastDefaults(0)})
	resp, err := c.Do(context.Background(), testKey, newRequest(t, srv.URL+"/eski"))
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK || string(body) != "tamam" {
		t.Errorf("yönlendirme izlenmedi: %d %q", resp.StatusCode, body)
	}
}

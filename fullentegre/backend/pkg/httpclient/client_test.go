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

// hizliAyar, beklemeyi en aza indiren varsayılanlar. Testin saniyelerce
// sürmemesi için geri çekilme süreleri kısa.
func hizliAyar(retryMax int) Defaults {
	return Defaults{
		Timeout:      2 * time.Second,
		RetryMax:     retryMax,
		RetryWaitMin: time.Millisecond,
		RetryWaitMax: 5 * time.Millisecond,
	}
}

// istek, verilen adrese GET isteği hazırlar.
func istek(t *testing.T, url string) *http.Request {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		t.Fatalf("istek hazırlanamadı: %v", err)
	}
	return req
}

// --- Zaman aşımı ---

func TestZamanAsimi(t *testing.T) {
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

	_, err := c.Do(context.Background(), testKey, istek(t, srv.URL))
	if err == nil {
		t.Fatal("zaman aşımında hata beklenir")
	}
	if !apperr.IsExternal(err) {
		t.Errorf("KindExternal beklenir: %v", err)
	}
}

func TestCagiranIptalEderseIstekAtilmaz(t *testing.T) {
	var cagri int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&cagri, 1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := New(Options{Defaults: hizliAyar(0)})

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // istek atılmadan iptal

	if _, err := c.Do(ctx, testKey, istek(t, srv.URL)); err == nil {
		t.Fatal("iptal edilmiş context'te hata beklenir")
	}
	if n := atomic.LoadInt32(&cagri); n != 0 {
		t.Errorf("iptal edilmiş istek sunucuya gitmemeliydi, %d çağrı oldu", n)
	}
}

// --- Yeniden deneme ---

func TestBasariliIstekTekSeferde(t *testing.T) {
	var cagri int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&cagri, 1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := New(Options{Defaults: hizliAyar(3)})

	resp, err := c.Do(context.Background(), testKey, istek(t, srv.URL))
	if err != nil {
		t.Fatalf("istek başarısız: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("200 beklenir, %d geldi", resp.StatusCode)
	}
	if n := atomic.LoadInt32(&cagri); n != 1 {
		t.Errorf("başarılı istek bir kez atılmalı, %d kez atıldı", n)
	}
}

func TestSunucuHatasindaYenidenDenenir(t *testing.T) {
	var cagri int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&cagri, 1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	const retryMax = 2
	c := New(Options{Defaults: hizliAyar(retryMax)})

	_, err := c.Do(context.Background(), testKey, istek(t, srv.URL))
	if err == nil {
		t.Fatal("5xx sonrası hata beklenir")
	}

	// İlk deneme + retryMax kadar yeniden deneme.
	if n := atomic.LoadInt32(&cagri); n != retryMax+1 {
		t.Errorf("%d çağrı beklenir, %d oldu", retryMax+1, n)
	}
}

// 4xx bir hata değil: istek ulaştı, karşı taraf cevap verdi. Yeniden
// denenmemesi gerekir — aynı yanlış istek on kez atılsa da sonuç değişmez.
func TestIstemciHatasindaYenidenDenenmez(t *testing.T) {
	var cagri int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&cagri, 1)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()

	c := New(Options{Defaults: hizliAyar(3)})

	resp, err := c.Do(context.Background(), testKey, istek(t, srv.URL))
	if err != nil {
		t.Fatalf("4xx hata olarak dönmemeli: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("401 beklenir, %d geldi", resp.StatusCode)
	}
	if n := atomic.LoadInt32(&cagri); n != 1 {
		t.Errorf("4xx için yeniden denenmemeli, %d çağrı oldu", n)
	}
	if !IsAuthFailure(resp) {
		t.Error("401 yetki hatası sayılmalı")
	}
}

func TestUlasilamayanAdres(t *testing.T) {
	// Kapatılmış bir sunucunun adresi: bağlantı reddedilir.
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	adres := srv.URL
	srv.Close()

	c := New(Options{Defaults: hizliAyar(1)})

	_, err := c.Do(context.Background(), testKey, istek(t, adres))
	if err == nil {
		t.Fatal("ulaşılamayan adreste hata beklenir")
	}
	if !apperr.IsExternal(err) {
		t.Errorf("KindExternal beklenir: %v", err)
	}
}

// --- Devre kesici ---

func TestDevreEsikteAcilir(t *testing.T) {
	var cagri int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&cagri, 1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	const esik = 3
	c := New(Options{
		Defaults: hizliAyar(0), // yeniden deneme yok: sayım karışmasın
		Sources: map[string]SourceSettings{
			testKey.Source: {BreakerThreshold: esik, BreakerTimeout: time.Hour},
		},
	})

	// Eşiğe kadar istekler sunucuya gider.
	for i := 0; i < esik; i++ {
		if _, err := c.Do(context.Background(), testKey, istek(t, srv.URL)); err == nil {
			t.Fatalf("%d. istekte hata beklenir", i+1)
		}
	}
	if n := atomic.LoadInt32(&cagri); n != esik {
		t.Fatalf("eşiğe kadar %d çağrı beklenir, %d oldu", esik, n)
	}

	// Devre açık: bundan sonraki istek sunucuya HİÇ gitmemeli.
	_, err := c.Do(context.Background(), testKey, istek(t, srv.URL))
	if err == nil {
		t.Fatal("devre açıkken hata beklenir")
	}
	var ae *apperr.Error
	if !errors.As(err, &ae) || ae.Code != CodeCircuitOpen {
		t.Errorf("kod %s beklenir: %v", CodeCircuitOpen, err)
	}
	if n := atomic.LoadInt32(&cagri); n != esik {
		t.Errorf("devre açıkken istek atılmamalı, çağrı %d'e çıktı", n)
	}
}

func TestDevreSureSonundaYenidenDener(t *testing.T) {
	var basarisizKalsin atomic.Bool
	basarisizKalsin.Store(true)

	var cagri int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&cagri, 1)
		if basarisizKalsin.Load() {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := New(Options{
		Defaults: hizliAyar(0),
		Sources: map[string]SourceSettings{
			testKey.Source: {BreakerThreshold: 1, BreakerTimeout: 50 * time.Millisecond},
		},
	})

	// Devreyi aç.
	if _, err := c.Do(context.Background(), testKey, istek(t, srv.URL)); err == nil {
		t.Fatal("ilk istekte hata beklenir")
	}
	// Açıkken istek atılmıyor.
	if _, err := c.Do(context.Background(), testKey, istek(t, srv.URL)); err == nil {
		t.Fatal("devre açıkken hata beklenir")
	}

	// Süre dolsun ve sunucu düzelsin.
	basarisizKalsin.Store(false)
	time.Sleep(80 * time.Millisecond)

	resp, err := c.Do(context.Background(), testKey, istek(t, srv.URL))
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
func TestDevreAnahtarBasinaAyri(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/bozuk" {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := New(Options{
		Defaults: hizliAyar(0),
		Sources: map[string]SourceSettings{
			"kaynak": {BreakerThreshold: 1, BreakerTimeout: time.Hour},
		},
	})

	satici1 := Key{Source: "kaynak", Seller: "satici1"}
	satici2 := Key{Source: "kaynak", Seller: "satici2"}

	// satici1'in devresini aç.
	if _, err := c.Do(context.Background(), satici1, istek(t, srv.URL+"/bozuk")); err == nil {
		t.Fatal("hata beklenir")
	}
	if _, err := c.Do(context.Background(), satici1, istek(t, srv.URL+"/bozuk")); err == nil {
		t.Fatal("devre açık olmalı")
	}

	// satici2 hâlâ çalışmalı.
	resp, err := c.Do(context.Background(), satici2, istek(t, srv.URL+"/iyi"))
	if err != nil {
		t.Fatalf("başka satıcının devresi etkilenmemeliydi: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("200 beklenir, %d geldi", resp.StatusCode)
	}
}

// --- Hız sınırı ---

func TestHizSiniriIkinciIstegiBekletir(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	// Saniyede 10 istek, ani istek payı 1: ikinci istek ~100 ms beklemeli.
	c := New(Options{
		Defaults: hizliAyar(0),
		Sources: map[string]SourceSettings{
			testKey.Source: {RequestsPerSecond: 10, Burst: 1},
		},
	})

	ilk, err := c.Do(context.Background(), testKey, istek(t, srv.URL))
	if err != nil {
		t.Fatalf("ilk istek başarısız: %v", err)
	}
	_ = ilk.Body.Close()

	basla := time.Now()
	ikinci, err := c.Do(context.Background(), testKey, istek(t, srv.URL))
	if err != nil {
		t.Fatalf("ikinci istek başarısız: %v", err)
	}
	_ = ikinci.Body.Close()

	gecen := time.Since(basla)
	if gecen < 50*time.Millisecond {
		t.Errorf("ikinci istek beklememiş, geçen süre %v", gecen)
	}
}

func TestHizSiniriAnahtarBasinaAyri(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := New(Options{
		Defaults: hizliAyar(0),
		Sources: map[string]SourceSettings{
			"kaynak": {RequestsPerSecond: 2, Burst: 1},
		},
	})

	satici1 := Key{Source: "kaynak", Seller: "satici1"}
	satici2 := Key{Source: "kaynak", Seller: "satici2"}

	// Her satıcının kendi kovası dolu başlar; ikisi de beklemeden geçmeli.
	basla := time.Now()
	for _, k := range []Key{satici1, satici2} {
		resp, err := c.Do(context.Background(), k, istek(t, srv.URL))
		if err != nil {
			t.Fatalf("%s isteği başarısız: %v", k, err)
		}
		_ = resp.Body.Close()
	}

	if gecen := time.Since(basla); gecen > 200*time.Millisecond {
		t.Errorf("farklı satıcılar birbirini beklememeliydi, geçen süre %v", gecen)
	}
}

func TestHizSiniriBeklerkenIptal(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	// Saniyede 1 istek: ikinci istek uzun süre bekler.
	c := New(Options{
		Defaults: hizliAyar(0),
		Sources: map[string]SourceSettings{
			testKey.Source: {RequestsPerSecond: 1, Burst: 1},
		},
	})

	ilk, err := c.Do(context.Background(), testKey, istek(t, srv.URL))
	if err != nil {
		t.Fatalf("ilk istek başarısız: %v", err)
	}
	_ = ilk.Body.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	if _, err := c.Do(ctx, testKey, istek(t, srv.URL)); err == nil {
		t.Fatal("beklerken süre dolunca hata beklenir")
	} else if !apperr.IsExternal(err) {
		t.Errorf("KindExternal beklenir: %v", err)
	}
}

// --- Anahtar biçimi ---

func TestAnahtarBicimi(t *testing.T) {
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
func TestGovdeDonusSonrasiOkunabiliyor(t *testing.T) {
	const bas = `{"orders":[`
	const son = `{"id":1}]}`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		// İlk parça gönderilip akış açık bırakılıyor; ikinci parça kısa bir
		// beklemeden sonra geliyor. Okuyucu beklemek zorunda kalıyor.
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(bas))
		w.(http.Flusher).Flush()

		time.Sleep(150 * time.Millisecond)
		_, _ = w.Write([]byte(son))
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
	if string(body) != bas+son {
		t.Errorf("gövde eksik okundu: %q", string(body))
	}
}

// Gövde kapandıktan sonra context sızmamalı.
func TestGovdeKapanincaKaynakBirakiliyor(t *testing.T) {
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

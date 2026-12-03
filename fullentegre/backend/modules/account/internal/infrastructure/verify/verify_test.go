// ROL:     DRIVEN ADAPTER
//          Pazaryeri doğrulama adapter'larının birim testleri (ADR-0029,
//          1. seviye). Gerçek pazaryerine istek atılmıyor; httptest ile sahte
//          sunucu kullanılıyor.
//
//          Testler isteğin BİÇİMİNİ de ölçüyor (başlıklar, yol, yöntem) çünkü
//          pazaryerinin reddettiği şey çoğu zaman eksik bir başlık oluyor —
//          Trendyol istemci kimliği başlığı olmayan isteği 403 ile geri
//          çeviriyor ve bunu ancak canlıda görmek pahalı.
// KALIP:   -

package verify

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fullentegre/modules/account/internal/application"
	"fullentegre/modules/account/internal/domain"
	"fullentegre/pkg/apperr"
	"fullentegre/pkg/httpclient"
)

// testClient, beklemesiz bir taşıma katmanı kurar.
func testClient() *httpclient.Client {
	return httpclient.New(httpclient.Options{Defaults: httpclient.Defaults{
		Timeout:      2 * time.Second,
		RetryMax:     0,
		RetryWaitMin: time.Millisecond,
		RetryWaitMax: time.Millisecond,
	}})
}

// kur, verilen işleyiciyle sahte sunucu açar ve platformu ona yönlendiren bir
// Verifier döndürür.
func kur(t *testing.T, p domain.Platform, h http.HandlerFunc) *Verifier {
	t.Helper()

	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)

	v := New(testClient())
	v.SetBaseURL(p, srv.URL)
	return v
}

// gecerliCreds, her platform için zorunlu alanları dolu bir harita döndürür.
func gecerliCreds(p domain.Platform) map[string]string {
	switch p {
	case domain.PlatformTrendyol:
		return map[string]string{"supplier_id": "1234", "api_key": "k", "api_secret": "s"}
	case domain.PlatformHepsiburada:
		return map[string]string{"store_id": "m1", "username": "u", "password": "p"}
	case domain.PlatformN11:
		return map[string]string{"app_key": "ak", "app_secret": "as"}
	case domain.PlatformPazarama:
		return map[string]string{"client_id": "ci", "client_secret": "cs"}
	case domain.PlatformKargonomi:
		return map[string]string{"token": "t"}
	}
	return nil
}

// desteklenen, doğrulaması yazılmış platformlar.
var desteklenen = []domain.Platform{
	domain.PlatformTrendyol,
	domain.PlatformHepsiburada,
	domain.PlatformN11,
	domain.PlatformPazarama,
	domain.PlatformKargonomi,
}

// --- Başarılı doğrulama ---

func TestHerPlatformBasariliDogrulama(t *testing.T) {
	for _, p := range desteklenen {
		t.Run(string(p), func(t *testing.T) {
			v := kur(t, p, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{}`))
			})

			res, err := v.Verify(context.Background(), p, "satici1", gecerliCreds(p))
			if err != nil {
				t.Fatalf("doğrulama hata döndürmemeliydi: %v", err)
			}
			if !res.Verified() {
				t.Errorf("doğrulanmalıydı, sonuç: %s (%s)", res.Outcome, res.Detail)
			}
		})
	}
}

// --- Yetki hatası ---

// Yetki hatası hiçbir platformda "doğrulandı" sayılmamalı ve kullanıcıya
// gösterilecek bir açıklama taşımalı. Hangi sonuca düştüğü platforma göre
// değişiyor; o ayrım aşağıdaki tabloda sınanıyor.
func TestHerPlatformYetkiHatasi(t *testing.T) {
	for _, p := range desteklenen {
		for _, kod := range []int{http.StatusUnauthorized, http.StatusForbidden} {
			t.Run(fmt.Sprintf("%s/%d", p, kod), func(t *testing.T) {
				v := kur(t, p, func(w http.ResponseWriter, _ *http.Request) {
					w.WriteHeader(kod)
				})

				res, err := v.Verify(context.Background(), p, "satici1", gecerliCreds(p))
				if err != nil {
					t.Fatalf("yetki hatası hata olarak dönmemeli: %v", err)
				}
				if res.Verified() {
					t.Fatal("doğrulanmamalıydı")
				}
				if res.Detail == "" {
					t.Error("kullanıcıya gösterilecek açıklama boş")
				}
			})
		}
	}
}

// Pazaryerleri aynı HTTP kodunu farklı anlamlarda kullanıyor; eşleme her
// platformun kendi belgesinden çıkarıldı. Tek bir ortak metin kullanıcıyı
// yanlış yere bakmaya gönderiyordu, bu yüzden tablo testle sabitleniyor.
func TestYetkiHatasiPlatformaGoreYorumlaniyor(t *testing.T) {
	durumlar := []struct {
		platform domain.Platform
		status   int
		beklenen application.VerifyOutcome
		neden    string
	}{
		// Trendyol belgesi: 401 "kimlik bilgileri yok veya yanlış".
		{domain.PlatformTrendyol, http.StatusUnauthorized,
			application.VerifyBadCredentials,
			"Trendyol 401'i kimlik hatası olarak tanımlıyor"},
		// Trendyol belgesi: 403 "hatalı endpoint veya servis parametresi".
		// Kullanıcının bilgileriyle ilgisi yok; ona bilgilerini kontrol
		// ettirmek boş uğraştırmak olur.
		{domain.PlatformTrendyol, http.StatusForbidden,
			application.VerifyUnreachable,
			"Trendyol 403'ü istek kurulumu hatası; kimlik hatası değil"},
		// Hepsiburada: 401 de 403 de hem yanlış bilgi hem bekleyen
		// yetkilendirme anlamına gelebiliyor; ikisi ayrılamıyor.
		{domain.PlatformHepsiburada, http.StatusUnauthorized,
			application.VerifyPendingAuthorization,
			"Hepsiburada'da yetkilendirme beklemesi ihtimali var"},
		{domain.PlatformHepsiburada, http.StatusForbidden,
			application.VerifyPendingAuthorization,
			"Hepsiburada'da yetkilendirme beklemesi ihtimali var"},
		// Belgeleri ayrı bir bekleme süreci tanımlamayan platformlar.
		{domain.PlatformN11, http.StatusUnauthorized,
			application.VerifyBadCredentials, "N11'de bekleme süreci yok"},
		{domain.PlatformPazarama, http.StatusUnauthorized,
			application.VerifyBadCredentials, "Pazarama'da bekleme süreci yok"},
		// Pazarama jeton ucu yanlış istemci bilgisini 400 ile reddediyor
		// (canlıda ölçüldü). 400'ü "bağlantı sorunu" saymak kullanıcıya
		// beklemesini söylerdi; oysa anahtarını düzeltmesi gerekiyor.
		{domain.PlatformPazarama, http.StatusBadRequest,
			application.VerifyBadCredentials,
			"Pazarama jeton ucu kimlik hatasını 400 ile bildiriyor"},
		// Diğer platformlarda 400 kimlik hatası değil: istek biçimi yanlış.
		{domain.PlatformTrendyol, http.StatusBadRequest,
			application.VerifyUnreachable,
			"Trendyol 400'ü istek biçimi hatası; kimlik hatası değil"},
		{domain.PlatformKargonomi, http.StatusUnauthorized,
			application.VerifyBadCredentials, "Kargonomi 401'i kimlik hatası"},
	}

	for _, d := range durumlar {
		t.Run(fmt.Sprintf("%s/%d", d.platform, d.status), func(t *testing.T) {
			v := kur(t, d.platform, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(d.status)
			})

			res, err := v.Verify(context.Background(), d.platform, "satici1",
				gecerliCreds(d.platform))
			if err != nil {
				t.Fatalf("hata dönmemeli: %v", err)
			}
			if res.Outcome != d.beklenen {
				t.Errorf("%s beklenir, %s geldi — %s",
					d.beklenen, res.Outcome, d.neden)
			}
		})
	}
}

// Açıklama metni hangi alanlara bakılacağını söylemeli: "bilgilerinizi
// kontrol edin" tek başına kullanıcıyı dokuz alan arasında bırakıyor.
func TestYetkiHatasiAciklamasiAlanAdiIceriyor(t *testing.T) {
	durumlar := []struct {
		platform domain.Platform
		status   int
		gecmeli  string
	}{
		{domain.PlatformTrendyol, http.StatusUnauthorized, "API Key"},
		{domain.PlatformHepsiburada, http.StatusUnauthorized, "Servis Anahtarı"},
		{domain.PlatformN11, http.StatusUnauthorized, "App Secret"},
		{domain.PlatformPazarama, http.StatusUnauthorized, "Client Secret"},
		{domain.PlatformKargonomi, http.StatusUnauthorized, "jeton"},
	}

	for _, d := range durumlar {
		t.Run(string(d.platform), func(t *testing.T) {
			v := kur(t, d.platform, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(d.status)
			})

			res, _ := v.Verify(context.Background(), d.platform, "satici1",
				gecerliCreds(d.platform))
			if !strings.Contains(res.Detail, d.gecmeli) {
				t.Errorf("açıklama %q geçmeli: %q", d.gecmeli, res.Detail)
			}
		})
	}
}

// --- Ulaşılamama ---

func TestUlasilamadiginda(t *testing.T) {
	// Kapatılmış sunucu: bağlantı reddedilir.
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	adres := srv.URL
	srv.Close()

	v := New(testClient())
	v.SetBaseURL(domain.PlatformTrendyol, adres)

	res, err := v.Verify(context.Background(), domain.PlatformTrendyol,
		"satici1", gecerliCreds(domain.PlatformTrendyol))
	if err != nil {
		t.Fatalf("ulaşılamama hata olarak dönmemeli, sonuç olarak dönmeli: %v", err)
	}
	if res.Outcome != application.VerifyUnreachable {
		t.Errorf("unreachable beklenir, %s geldi", res.Outcome)
	}
}

func TestZamanAsimindaUlasilamadi(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	v := New(httpclient.New(httpclient.Options{Defaults: httpclient.Defaults{
		Timeout:      20 * time.Millisecond,
		RetryMax:     0,
		RetryWaitMin: time.Millisecond,
		RetryWaitMax: time.Millisecond,
	}}))
	v.SetBaseURL(domain.PlatformN11, srv.URL)

	res, err := v.Verify(context.Background(), domain.PlatformN11,
		"satici1", gecerliCreds(domain.PlatformN11))
	if err != nil {
		t.Fatalf("hata dönmemeli: %v", err)
	}
	if res.Outcome != application.VerifyUnreachable {
		t.Errorf("unreachable beklenir, %s geldi", res.Outcome)
	}
}

func TestSunucuHatasindaUlasilamadi(t *testing.T) {
	v := kur(t, domain.PlatformKargonomi, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})

	res, err := v.Verify(context.Background(), domain.PlatformKargonomi,
		"satici1", gecerliCreds(domain.PlatformKargonomi))
	if err != nil {
		t.Fatalf("hata dönmemeli: %v", err)
	}
	// 5xx kimlik bilgisiyle ilgili değil; kullanıcıya "bilgileriniz yanlış"
	// denmemeli.
	if res.Outcome != application.VerifyUnreachable {
		t.Errorf("unreachable beklenir, %s geldi", res.Outcome)
	}
}

// --- Trendyol'un zorunlu istemci kimliği başlığı ---

func TestTrendyolIstemciKimligiBasligi(t *testing.T) {
	durumlar := []struct {
		ad         string
		integrator string
		beklenen   string
	}{
		{"entegratör adı boş", "", "1234 - SelfIntegration"},
		{"entegratör adı dolu", "YazanSoft", "1234 - YazanSoft"},
	}

	for _, d := range durumlar {
		t.Run(d.ad, func(t *testing.T) {
			var gorulen string
			var basicVar bool

			v := kur(t, domain.PlatformTrendyol, func(w http.ResponseWriter, r *http.Request) {
				gorulen = r.Header.Get("User-Agent")
				_, _, basicVar = r.BasicAuth()
				w.WriteHeader(http.StatusOK)
			})

			creds := gecerliCreds(domain.PlatformTrendyol)
			creds["integrator_name"] = d.integrator

			if _, err := v.Verify(context.Background(), domain.PlatformTrendyol, "satici1", creds); err != nil {
				t.Fatalf("doğrulama başarısız: %v", err)
			}

			if gorulen != d.beklenen {
				t.Errorf("istemci kimliği başlığı %q beklenir, %q geldi", d.beklenen, gorulen)
			}
			if !basicVar {
				t.Error("Basic kimlik gönderilmemiş")
			}
		})
	}
}

// Satıcı kimliği yoluna giriyor; yanlış satıcı için pazaryeri hata vermeli.
// Bu yüzden doğrulama ucunun satıcıya özel olması şart.
func TestTrendyolSaticiKimligiYoldaGidiyor(t *testing.T) {
	var yol string
	v := kur(t, domain.PlatformTrendyol, func(w http.ResponseWriter, r *http.Request) {
		yol = r.URL.Path
		w.WriteHeader(http.StatusOK)
	})

	creds := gecerliCreds(domain.PlatformTrendyol)
	creds["supplier_id"] = "99887"

	if _, err := v.Verify(context.Background(), domain.PlatformTrendyol, "satici1", creds); err != nil {
		t.Fatalf("doğrulama başarısız: %v", err)
	}
	if yol != "/integration/product/sellers/99887/products/approved" {
		t.Errorf("satıcı kimliği yola girmemiş: %s", yol)
	}
}

// --- Platform başına istek biçimi ---

func TestN11KimligiBasliklardaTasiyor(t *testing.T) {
	var appKey, appSecret string
	var basicVar bool

	v := kur(t, domain.PlatformN11, func(w http.ResponseWriter, r *http.Request) {
		appKey = r.Header.Get("appKey")
		appSecret = r.Header.Get("appSecret")
		_, _, basicVar = r.BasicAuth()
		w.WriteHeader(http.StatusOK)
	})

	if _, err := v.Verify(context.Background(), domain.PlatformN11,
		"satici1", gecerliCreds(domain.PlatformN11)); err != nil {
		t.Fatalf("doğrulama başarısız: %v", err)
	}

	if appKey != "ak" || appSecret != "as" {
		t.Errorf("kimlik başlıkları eksik: appKey=%q appSecret=%q", appKey, appSecret)
	}
	// Dokümanı "Authorization: No Auth" diyor.
	if basicVar {
		t.Error("N11 Basic kimlik beklemiyor")
	}
}

func TestPazaramaJetonIstegi(t *testing.T) {
	var yontem, yol, contentType string
	var basicVar bool

	v := kur(t, domain.PlatformPazarama, func(w http.ResponseWriter, r *http.Request) {
		yontem, yol = r.Method, r.URL.Path
		contentType = r.Header.Get("Content-Type")
		_, _, basicVar = r.BasicAuth()
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"access_token":"x"}`))
	})

	if _, err := v.Verify(context.Background(), domain.PlatformPazarama,
		"satici1", gecerliCreds(domain.PlatformPazarama)); err != nil {
		t.Fatalf("doğrulama başarısız: %v", err)
	}

	if yontem != http.MethodPost {
		t.Errorf("jeton isteği POST olmalı, %s geldi", yontem)
	}
	if yol != "/connect/token" {
		t.Errorf("jeton yolu yanlış: %s", yol)
	}
	if contentType != "application/x-www-form-urlencoded" {
		t.Errorf("gövde form kodlu olmalı, %q geldi", contentType)
	}
	if !basicVar {
		t.Error("jeton isteği Basic kimlik taşımalı")
	}
}

func TestKargonomiBearerJeton(t *testing.T) {
	var auth, yol string

	v := kur(t, domain.PlatformKargonomi, func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		yol = r.URL.Path
		w.WriteHeader(http.StatusOK)
	})

	if _, err := v.Verify(context.Background(), domain.PlatformKargonomi,
		"satici1", gecerliCreds(domain.PlatformKargonomi)); err != nil {
		t.Fatalf("doğrulama başarısız: %v", err)
	}

	if auth != "Bearer t" {
		t.Errorf("Bearer jeton beklenir, %q geldi", auth)
	}
	if yol != "/user/credit" {
		t.Errorf("bakiye yolu yanlış: %s", yol)
	}
}

func TestHepsiburadaMagazaKimligiYoldaGidiyor(t *testing.T) {
	var yol string
	v := kur(t, domain.PlatformHepsiburada, func(w http.ResponseWriter, r *http.Request) {
		yol = r.URL.Path
		w.WriteHeader(http.StatusOK)
	})

	creds := gecerliCreds(domain.PlatformHepsiburada)
	creds["store_id"] = "MAGAZA7"

	if _, err := v.Verify(context.Background(), domain.PlatformHepsiburada, "satici1", creds); err != nil {
		t.Fatalf("doğrulama başarısız: %v", err)
	}
	if yol != "/orders/merchantid/MAGAZA7" {
		t.Errorf("mağaza kimliği yola girmemiş: %s", yol)
	}
}

// Hepsiburada sipariş servisleri User-Agent başlığı olmadan 403 dönüyor ve
// bu 403 yetki hatasından ayırt edilemiyor — kullanıcı bilgilerini yanlış
// sanıyor. Başlık bir kez unutulduğu için testle sabitleniyor.
func TestHepsiburadaIstemciKimligiBasligi(t *testing.T) {
	durumlar := []struct {
		ad         string
		integrator string
		beklenen   string
	}{
		{"entegratör adı boş: kullanıcı adı gider", "", "u"},
		{"entegratör adı dolu: o ad gider", "YazanSoft", "YazanSoft"},
	}

	for _, d := range durumlar {
		t.Run(d.ad, func(t *testing.T) {
			var gorulen string
			var basicVar bool

			v := kur(t, domain.PlatformHepsiburada, func(w http.ResponseWriter, r *http.Request) {
				gorulen = r.Header.Get("User-Agent")
				_, _, basicVar = r.BasicAuth()
				w.WriteHeader(http.StatusOK)
			})

			creds := gecerliCreds(domain.PlatformHepsiburada)
			creds["integrator_name"] = d.integrator

			if _, err := v.Verify(context.Background(), domain.PlatformHepsiburada, "satici1", creds); err != nil {
				t.Fatalf("doğrulama başarısız: %v", err)
			}

			if gorulen != d.beklenen {
				t.Errorf("istemci kimliği başlığı %q beklenir, %q geldi", d.beklenen, gorulen)
			}
			if !basicVar {
				t.Error("Basic kimlik gönderilmemiş")
			}
		})
	}
}

// --- Eksik alan ---

// Zorunlu alan boşken pazaryerine istek atılmamalı: cevabı belli.
func TestEksikAlanIstekAtilmaz(t *testing.T) {
	var cagri int

	v := kur(t, domain.PlatformTrendyol, func(w http.ResponseWriter, _ *http.Request) {
		cagri++
		w.WriteHeader(http.StatusOK)
	})

	// api_secret eksik.
	creds := map[string]string{"supplier_id": "1234", "api_key": "k"}

	_, err := v.Verify(context.Background(), domain.PlatformTrendyol, "satici1", creds)
	if !apperr.IsInvalid(err) {
		t.Fatalf("eksik alan KindInvalid döndürmeli: %v", err)
	}
	if cagri != 0 {
		t.Errorf("eksik alanla istek atılmamalı, %d çağrı oldu", cagri)
	}
}

// --- Tanımsız platform ---

func TestDogrulamasiOlmayanPlatform(t *testing.T) {
	v := New(testClient())

	// IdeaSoft ertelendi, Amazon'un API'si yok: ikisinin de doğrulaması yok.
	for _, p := range []domain.Platform{domain.PlatformIdeaSoft, domain.PlatformAmazon} {
		if _, err := v.Verify(context.Background(), p, "satici1", map[string]string{"x": "y"}); !apperr.IsInvalid(err) {
			t.Errorf("%s için KindInvalid beklenir: %v", p, err)
		}
	}
}

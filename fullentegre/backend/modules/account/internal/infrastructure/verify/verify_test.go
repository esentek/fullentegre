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

// newVerifier, verilen işleyiciyle sahte sunucu açar ve platformu ona yönlendiren bir
// Verifier döndürür.
func newVerifier(t *testing.T, p domain.Platform, h http.HandlerFunc) *Verifier {
	t.Helper()

	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)

	v := New(testClient())
	v.SetBaseURL(p, srv.URL)
	return v
}

// validCreds, her platform için zorunlu alanları dolu bir harita döndürür.
func validCreds(p domain.Platform) map[string]string {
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

// supportedPlatforms, doğrulaması yazılmış platformlar.
var supportedPlatforms = []domain.Platform{
	domain.PlatformTrendyol,
	domain.PlatformHepsiburada,
	domain.PlatformN11,
	domain.PlatformPazarama,
	domain.PlatformKargonomi,
}

// --- Başarılı doğrulama ---

func TestVerifiesEveryPlatformOnSuccess(t *testing.T) {
	for _, p := range supportedPlatforms {
		t.Run(string(p), func(t *testing.T) {
			v := newVerifier(t, p, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{}`))
			})

			res, err := v.Verify(context.Background(), p, "satici1", validCreds(p))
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
func TestEveryPlatformFailsOnAuthError(t *testing.T) {
	for _, p := range supportedPlatforms {
		for _, statusCode := range []int{http.StatusUnauthorized, http.StatusForbidden} {
			t.Run(fmt.Sprintf("%s/%d", p, statusCode), func(t *testing.T) {
				v := newVerifier(t, p, func(w http.ResponseWriter, _ *http.Request) {
					w.WriteHeader(statusCode)
				})

				res, err := v.Verify(context.Background(), p, "satici1", validCreds(p))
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
func TestMapsAuthErrorPerPlatform(t *testing.T) {
	cases := []struct {
		platform domain.Platform
		status   int
		want     application.VerifyOutcome
		reason   string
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

	for _, d := range cases {
		t.Run(fmt.Sprintf("%s/%d", d.platform, d.status), func(t *testing.T) {
			v := newVerifier(t, d.platform, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(d.status)
			})

			res, err := v.Verify(context.Background(), d.platform, "satici1",
				validCreds(d.platform))
			if err != nil {
				t.Fatalf("hata dönmemeli: %v", err)
			}
			if res.Outcome != d.want {
				t.Errorf("%s beklenir, %s geldi — %s",
					d.want, res.Outcome, d.reason)
			}
		})
	}
}

// Açıklama metni hangi alanlara bakılacağını söylemeli: "bilgilerinizi
// kontrol edin" tek başına kullanıcıyı dokuz alan arasında bırakıyor.
func TestAuthErrorDetailNamesCredentialField(t *testing.T) {
	cases := []struct {
		platform   domain.Platform
		status     int
		wantDetail string
	}{
		{domain.PlatformTrendyol, http.StatusUnauthorized, "API Key"},
		{domain.PlatformHepsiburada, http.StatusUnauthorized, "Servis Anahtarı"},
		{domain.PlatformN11, http.StatusUnauthorized, "App Secret"},
		{domain.PlatformPazarama, http.StatusUnauthorized, "Client Secret"},
		{domain.PlatformKargonomi, http.StatusUnauthorized, "jeton"},
	}

	for _, d := range cases {
		t.Run(string(d.platform), func(t *testing.T) {
			v := newVerifier(t, d.platform, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(d.status)
			})

			res, _ := v.Verify(context.Background(), d.platform, "satici1",
				validCreds(d.platform))
			if !strings.Contains(res.Detail, d.wantDetail) {
				t.Errorf("açıklama %q geçmeli: %q", d.wantDetail, res.Detail)
			}
		})
	}
}

// --- Ulaşılamama ---

func TestReturnsUnreachableWhenConnectionRefused(t *testing.T) {
	// Kapatılmış sunucu: bağlantı reddedilir.
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	addr := srv.URL
	srv.Close()

	v := New(testClient())
	v.SetBaseURL(domain.PlatformTrendyol, addr)

	res, err := v.Verify(context.Background(), domain.PlatformTrendyol,
		"satici1", validCreds(domain.PlatformTrendyol))
	if err != nil {
		t.Fatalf("ulaşılamama hata olarak dönmemeli, sonuç olarak dönmeli: %v", err)
	}
	if res.Outcome != application.VerifyUnreachable {
		t.Errorf("unreachable beklenir, %s geldi", res.Outcome)
	}
}

func TestReturnsUnreachableOnTimeout(t *testing.T) {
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
		"satici1", validCreds(domain.PlatformN11))
	if err != nil {
		t.Fatalf("hata dönmemeli: %v", err)
	}
	if res.Outcome != application.VerifyUnreachable {
		t.Errorf("unreachable beklenir, %s geldi", res.Outcome)
	}
}

func TestReturnsUnreachableOnServerError(t *testing.T) {
	v := newVerifier(t, domain.PlatformKargonomi, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})

	res, err := v.Verify(context.Background(), domain.PlatformKargonomi,
		"satici1", validCreds(domain.PlatformKargonomi))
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

func TestTrendyolSendsClientIdentityHeader(t *testing.T) {
	cases := []struct {
		name       string
		integrator string
		want       string
	}{
		{"entegratör adı boş", "", "1234 - SelfIntegration"},
		{"entegratör adı dolu", "YazanSoft", "1234 - YazanSoft"},
	}

	for _, d := range cases {
		t.Run(d.name, func(t *testing.T) {
			var got string
			var hasBasicAuth bool

			v := newVerifier(t, domain.PlatformTrendyol, func(w http.ResponseWriter, r *http.Request) {
				got = r.Header.Get("User-Agent")
				_, _, hasBasicAuth = r.BasicAuth()
				w.WriteHeader(http.StatusOK)
			})

			creds := validCreds(domain.PlatformTrendyol)
			creds["integrator_name"] = d.integrator

			if _, err := v.Verify(context.Background(), domain.PlatformTrendyol, "satici1", creds); err != nil {
				t.Fatalf("doğrulama başarısız: %v", err)
			}

			if got != d.want {
				t.Errorf("istemci kimliği başlığı %q beklenir, %q geldi", d.want, got)
			}
			if !hasBasicAuth {
				t.Error("Basic kimlik gönderilmemiş")
			}
		})
	}
}

// Satıcı kimliği yoluna giriyor; yanlış satıcı için pazaryeri hata vermeli.
// Bu yüzden doğrulama ucunun satıcıya özel olması şart.
func TestTrendyolPutsSupplierIDInPath(t *testing.T) {
	var path string
	v := newVerifier(t, domain.PlatformTrendyol, func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		w.WriteHeader(http.StatusOK)
	})

	creds := validCreds(domain.PlatformTrendyol)
	creds["supplier_id"] = "99887"

	if _, err := v.Verify(context.Background(), domain.PlatformTrendyol, "satici1", creds); err != nil {
		t.Fatalf("doğrulama başarısız: %v", err)
	}
	if path != "/integration/product/sellers/99887/products/approved" {
		t.Errorf("satıcı kimliği yola girmemiş: %s", path)
	}
}

// Yola yazılan kullanıcı girdisi kaçışlanmalı: "/" ya da "?" isteği başka
// bir uca yöneltemez. Biçim domain'de denetleniyor; bu ikinci savunma hattı
// eski, denetimden önce kaydedilmiş değerler için.
func TestPathValuesAreEscaped(t *testing.T) {
	cases := []struct {
		platform domain.Platform
		key      string
		wantPath string
	}{
		{domain.PlatformTrendyol, "supplier_id",
			"/integration/product/sellers/1%2F..%2Fx%3Fy/products/approved"},
		{domain.PlatformHepsiburada, "store_id",
			"/orders/merchantid/1%2F..%2Fx%3Fy"},
	}
	for _, d := range cases {
		t.Run(string(d.platform), func(t *testing.T) {
			var raw, query string
			v := newVerifier(t, d.platform, func(w http.ResponseWriter, r *http.Request) {
				raw = r.URL.EscapedPath()
				query = r.URL.RawQuery
				w.WriteHeader(http.StatusOK)
			})
			creds := validCreds(d.platform)
			creds[d.key] = "1/../x?y"
			if _, err := v.Verify(context.Background(), d.platform, "satici1", creds); err != nil {
				t.Fatalf("doğrulama başarısız: %v", err)
			}
			if raw != d.wantPath {
				t.Errorf("yol kaçışlanmamış: %s", raw)
			}
			if strings.HasPrefix(query, "y") {
				t.Errorf("girdi sorgu dizisine taşmış: %s", query)
			}
		})
	}
}

// --- Platform başına istek biçimi ---

func TestN11SendsCredentialsInHeaders(t *testing.T) {
	var appKey, appSecret string
	var hasBasicAuth bool

	v := newVerifier(t, domain.PlatformN11, func(w http.ResponseWriter, r *http.Request) {
		appKey = r.Header.Get("appKey")
		appSecret = r.Header.Get("appSecret")
		_, _, hasBasicAuth = r.BasicAuth()
		w.WriteHeader(http.StatusOK)
	})

	if _, err := v.Verify(context.Background(), domain.PlatformN11,
		"satici1", validCreds(domain.PlatformN11)); err != nil {
		t.Fatalf("doğrulama başarısız: %v", err)
	}

	if appKey != "ak" || appSecret != "as" {
		t.Errorf("kimlik başlıkları eksik: appKey=%q appSecret=%q", appKey, appSecret)
	}
	// Dokümanı "Authorization: No Auth" diyor.
	if hasBasicAuth {
		t.Error("N11 Basic kimlik beklemiyor")
	}
}

func TestPazaramaSendsTokenRequest(t *testing.T) {
	var method, path, contentType string
	var hasBasicAuth bool

	v := newVerifier(t, domain.PlatformPazarama, func(w http.ResponseWriter, r *http.Request) {
		method, path = r.Method, r.URL.Path
		contentType = r.Header.Get("Content-Type")
		_, _, hasBasicAuth = r.BasicAuth()
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"access_token":"x"}`))
	})

	if _, err := v.Verify(context.Background(), domain.PlatformPazarama,
		"satici1", validCreds(domain.PlatformPazarama)); err != nil {
		t.Fatalf("doğrulama başarısız: %v", err)
	}

	if method != http.MethodPost {
		t.Errorf("jeton isteği POST olmalı, %s geldi", method)
	}
	if path != "/connect/token" {
		t.Errorf("jeton yolu yanlış: %s", path)
	}
	if contentType != "application/x-www-form-urlencoded" {
		t.Errorf("gövde form kodlu olmalı, %q geldi", contentType)
	}
	if !hasBasicAuth {
		t.Error("jeton isteği Basic kimlik taşımalı")
	}
}

func TestKargonomiSendsBearerToken(t *testing.T) {
	var auth, path string

	v := newVerifier(t, domain.PlatformKargonomi, func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		path = r.URL.Path
		w.WriteHeader(http.StatusOK)
	})

	if _, err := v.Verify(context.Background(), domain.PlatformKargonomi,
		"satici1", validCreds(domain.PlatformKargonomi)); err != nil {
		t.Fatalf("doğrulama başarısız: %v", err)
	}

	if auth != "Bearer t" {
		t.Errorf("Bearer jeton beklenir, %q geldi", auth)
	}
	if path != "/user/credit" {
		t.Errorf("bakiye yolu yanlış: %s", path)
	}
}

func TestHepsiburadaPutsStoreIDInPath(t *testing.T) {
	var path string
	v := newVerifier(t, domain.PlatformHepsiburada, func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		w.WriteHeader(http.StatusOK)
	})

	creds := validCreds(domain.PlatformHepsiburada)
	creds["store_id"] = "MAGAZA7"

	if _, err := v.Verify(context.Background(), domain.PlatformHepsiburada, "satici1", creds); err != nil {
		t.Fatalf("doğrulama başarısız: %v", err)
	}
	if path != "/orders/merchantid/MAGAZA7" {
		t.Errorf("mağaza kimliği yola girmemiş: %s", path)
	}
}

// Hepsiburada sipariş servisleri User-Agent başlığı olmadan 403 dönüyor ve
// bu 403 yetki hatasından ayırt edilemiyor — kullanıcı bilgilerini yanlış
// sanıyor. Başlık bir kez unutulduğu için testle sabitleniyor.
func TestHepsiburadaSendsClientIdentityHeader(t *testing.T) {
	cases := []struct {
		name       string
		integrator string
		want       string
	}{
		{"entegratör adı boş: kullanıcı adı gider", "", "u"},
		{"entegratör adı dolu: o ad gider", "YazanSoft", "YazanSoft"},
	}

	for _, d := range cases {
		t.Run(d.name, func(t *testing.T) {
			var got string
			var hasBasicAuth bool

			v := newVerifier(t, domain.PlatformHepsiburada, func(w http.ResponseWriter, r *http.Request) {
				got = r.Header.Get("User-Agent")
				_, _, hasBasicAuth = r.BasicAuth()
				w.WriteHeader(http.StatusOK)
			})

			creds := validCreds(domain.PlatformHepsiburada)
			creds["integrator_name"] = d.integrator

			if _, err := v.Verify(context.Background(), domain.PlatformHepsiburada, "satici1", creds); err != nil {
				t.Fatalf("doğrulama başarısız: %v", err)
			}

			if got != d.want {
				t.Errorf("istemci kimliği başlığı %q beklenir, %q geldi", d.want, got)
			}
			if !hasBasicAuth {
				t.Error("Basic kimlik gönderilmemiş")
			}
		})
	}
}

// --- Eksik alan ---

// Zorunlu alan boşken pazaryerine istek atılmamalı: cevabı belli.
func TestSkipsRequestWhenRequiredFieldMissing(t *testing.T) {
	var calls int

	v := newVerifier(t, domain.PlatformTrendyol, func(w http.ResponseWriter, _ *http.Request) {
		calls++
		w.WriteHeader(http.StatusOK)
	})

	// api_secret eksik.
	creds := map[string]string{"supplier_id": "1234", "api_key": "k"}

	_, err := v.Verify(context.Background(), domain.PlatformTrendyol, "satici1", creds)
	if !apperr.IsInvalid(err) {
		t.Fatalf("eksik alan KindInvalid döndürmeli: %v", err)
	}
	if calls != 0 {
		t.Errorf("eksik alanla istek atılmamalı, %d çağrı oldu", calls)
	}
}

// --- Tanımsız platform ---

func TestRejectsPlatformWithoutVerification(t *testing.T) {
	v := New(testClient())

	// IdeaSoft ertelendi, Amazon'un API'si yok: ikisinin de doğrulaması yok.
	for _, p := range []domain.Platform{domain.PlatformIdeaSoft, domain.PlatformAmazon} {
		if _, err := v.Verify(context.Background(), p, "satici1", map[string]string{"x": "y"}); !apperr.IsInvalid(err) {
			t.Errorf("%s için KindInvalid beklenir: %v", p, err)
		}
	}
}

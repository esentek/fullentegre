// ROL:     COMPOSITION
//          Identity modülünün uçtan uca testi (ADR-0029, 3. seviye): seed,
//          giriş, jeton yenileme ve çıkış.
//
//          Test modülün dışından, gerçek HTTP rota tablosu üzerinden çalışıyor:
//          böylece yalnız iş kuralı değil, module.go -> api/server.go ->
//          httpserver.Serve -> handler zincirinin tamamı sınanıyor.
//
//          Hepsi tek bir test fonksiyonu altında alt test (subtest) olarak
//          duruyor. Sebep: her alt test ayrı fonksiyon olsaydı her biri kendi
//          PostgreSQL konteynerini kaldırırdı. Repository testlerinde bu doğru
//          (her test temiz şema istiyor), burada değil — alt testler aynı
//          seed'lenmiş admini okuyor, birbirinin verisini bozmuyor.
// KALIP:   -

package identity_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"

	"fullentegre/modules/identity"
	"fullentegre/pkg/testdb"
	"fullentegre/pkg/token"
)

// doRequest, isteği uygulamaya gönderip durum kodunu ve gövdeyi döndürür.
func doRequest(t *testing.T, app *fiber.App, method, path string, body any, bearer string) (int, []byte) {
	t.Helper()

	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("istek gövdesi hazırlanamadı: %v", err)
		}
		reader = bytes.NewReader(raw)
	}

	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}

	resp, err := app.Test(req, 10_000)
	if err != nil {
		t.Fatalf("%s %s başarısız: %v", method, path, err)
	}
	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("yanıt okunamadı: %v", err)
	}
	return resp.StatusCode, raw
}

// loginAsAdmin, admin ile giriş yapıp jeton çiftini döndürür.
func loginAsAdmin(t *testing.T, app *fiber.App, password string) (access, refresh string) {
	t.Helper()
	return loginAs(t, app, "Admin", "Kullanıcı", password)
}

// loginAs, verilen kullanıcıyla giriş yapıp jeton çiftini döndürür.
func loginAs(t *testing.T, app *fiber.App, firstName, lastName, password string) (access, refresh string) {
	t.Helper()

	status, body := doRequest(t, app, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"first_name": firstName,
		"last_name":  lastName,
		"password":   password,
	}, "")
	if status != http.StatusOK {
		t.Fatalf("giriş 200 dönmeliydi, %d geldi: %s", status, body)
	}

	var res struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.Unmarshal(body, &res); err != nil {
		t.Fatalf("giriş yanıtı çözülemedi: %v", err)
	}
	return res.AccessToken, res.RefreshToken
}

const testPassword = "ilk-sifre-123"

func TestIdentityEndToEnd(t *testing.T) {
	pool := testdb.Start(t, identity.Migrations())

	tokenMgr, err := token.NewManager("test-secret-en-az-32-bayt-uzunlukta-olmali", 15*time.Minute, 168*time.Hour)
	if err != nil {
		t.Fatalf("jeton yöneticisi kurulamadı: %v", err)
	}

	mod := identity.New(identity.Deps{Pool: pool.Pool, Tokens: tokenMgr})

	app := fiber.New()
	mod.RegisterRoutes(app.Group("/api/v1"))

	ctx := context.Background()

	// Açılışta main.go da böyle çağırıyor. İkinci çağrı hiçbir şey yapmamalı.
	if err := mod.SeedAdmin(ctx, "Admin", "Kullanıcı", testPassword); err != nil {
		t.Fatalf("seed başarısız: %v", err)
	}
	if err := mod.SeedAdmin(ctx, "Admin", "Kullanıcı", "baska-uzun-sifre-456"); err != nil {
		t.Fatalf("tekrar seed hatası: %v", err)
	}

	t.Run("seed edilen admin giriş yapabilir", func(t *testing.T) {
		status, body := doRequest(t, app, http.MethodPost, "/api/v1/auth/login", map[string]string{
			"first_name": "Admin",
			"last_name":  "Kullanıcı",
			"password":   testPassword,
		}, "")
		if status != http.StatusOK {
			t.Fatalf("giriş 200 dönmeliydi, %d geldi: %s", status, body)
		}

		var login struct {
			AccessToken  string `json:"access_token"`
			RefreshToken string `json:"refresh_token"`
			Role         string `json:"role"`
		}
		if err := json.Unmarshal(body, &login); err != nil {
			t.Fatalf("giriş yanıtı çözülemedi: %v", err)
		}
		if login.Role != "admin" {
			t.Errorf("rol admin beklendi, %q geldi", login.Role)
		}
		if login.AccessToken == "" || login.RefreshToken == "" {
			t.Error("giriş yanıtında jeton çifti eksik")
		}
	})

	t.Run("iki seed çağrısına rağmen tek kullanıcı var", func(t *testing.T) {
		status, body := doRequest(t, app, http.MethodGet, "/api/v1/users/", nil, "")
		if status != http.StatusOK {
			t.Fatalf("kullanıcı listesi 200 dönmeliydi, %d geldi: %s", status, body)
		}

		var users []struct {
			FirstName string `json:"first_name"`
			Role      string `json:"role"`
			Active    bool   `json:"active"`
		}
		if err := json.Unmarshal(body, &users); err != nil {
			t.Fatalf("kullanıcı listesi çözülemedi: %v", err)
		}
		if len(users) != 1 {
			t.Fatalf("1 kullanıcı beklendi, %d bulundu", len(users))
		}
		if users[0].Role != "admin" || !users[0].Active {
			t.Errorf("seed edilen kullanıcı aktif admin olmalı: %+v", users[0])
		}
	})

	t.Run("yanlış şifre 401 ve sebep sızmıyor", func(t *testing.T) {
		status, body := doRequest(t, app, http.MethodPost, "/api/v1/auth/login", map[string]string{
			"first_name": "Admin",
			"last_name":  "Kullanıcı",
			"password":   "yanlis-sifre",
		}, "")
		if status != http.StatusUnauthorized {
			t.Fatalf("yanlış şifre 401 dönmeliydi, %d geldi: %s", status, body)
		}

		var e struct {
			Code string `json:"code"`
		}
		if err := json.Unmarshal(body, &e); err != nil {
			t.Fatalf("hata yanıtı çözülemedi: %v", err)
		}
		// Kullanıcının var olup olmadığı dışarı sızmamalı (ADR-0036 kural 2).
		if e.Code != "login.invalid" {
			t.Errorf("hata kodu login.invalid beklendi, %q geldi", e.Code)
		}
	})

	t.Run("eksik alanla giriş 400", func(t *testing.T) {
		status, body := doRequest(t, app, http.MethodPost, "/api/v1/auth/login", map[string]string{
			"first_name": "Admin",
		}, "")
		if status != http.StatusBadRequest {
			t.Fatalf("eksik alan 400 dönmeliydi, %d geldi: %s", status, body)
		}
	})

	t.Run("jeton yenileme yeni access jetonu verir", func(t *testing.T) {
		_, refresh := loginAsAdmin(t, app, testPassword)

		status, body := doRequest(t, app, http.MethodPost, "/api/v1/auth/refresh", map[string]string{
			"refresh_token": refresh,
		}, "")
		if status != http.StatusOK {
			t.Fatalf("yenileme 200 dönmeliydi, %d geldi: %s", status, body)
		}

		var res struct {
			AccessToken  string `json:"access_token"`
			RefreshToken string `json:"refresh_token"`
		}
		if err := json.Unmarshal(body, &res); err != nil {
			t.Fatalf("yenileme yanıtı çözülemedi: %v", err)
		}
		if res.AccessToken == "" {
			t.Error("yenilemede access jetonu dönmedi")
		}
		if res.RefreshToken == "" || res.RefreshToken == refresh {
			t.Error("yenilemede yeni refresh jetonu dönmedi")
		}

		// Kullanılmış refresh jetonu ikinci kez geçmemeli (tekrar kullanım).
		status, _ = doRequest(t, app, http.MethodPost, "/api/v1/auth/refresh", map[string]string{
			"refresh_token": refresh,
		}, "")
		if status != http.StatusUnauthorized {
			t.Errorf("tekrar kullanılan refresh jetonu 401 dönmeliydi, %d geldi", status)
		}

		// Yeni refresh jetonu çalışmalı.
		status, _ = doRequest(t, app, http.MethodPost, "/api/v1/auth/refresh", map[string]string{
			"refresh_token": res.RefreshToken,
		}, "")
		if status != http.StatusOK {
			t.Errorf("yeni refresh jetonu 200 dönmeliydi, %d geldi", status)
		}
	})

	t.Run("refresh jetonuyla çıkış ikisini de iptal eder", func(t *testing.T) {
		access, refresh := loginAsAdmin(t, app, testPassword)

		status, body := doRequest(t, app, http.MethodPost, "/api/v1/auth/logout", map[string]string{
			"refresh_token": refresh,
		}, access)
		if status != http.StatusNoContent {
			t.Fatalf("çıkış 204 dönmeliydi, %d geldi: %s", status, body)
		}

		status, _ = doRequest(t, app, http.MethodPost, "/api/v1/auth/refresh", map[string]string{
			"refresh_token": refresh,
		}, "")
		if status != http.StatusUnauthorized {
			t.Errorf("çıkıştan sonra refresh 401 dönmeliydi, %d geldi", status)
		}
	})

	t.Run("geçersiz refresh jetonu 401", func(t *testing.T) {
		status, body := doRequest(t, app, http.MethodPost, "/api/v1/auth/refresh", map[string]string{
			"refresh_token": "bu-gecerli-bir-jeton-degil",
		}, "")
		if status != http.StatusUnauthorized {
			t.Fatalf("geçersiz jeton 401 dönmeliydi, %d geldi: %s", status, body)
		}
	})

	t.Run("çıkış jetonu iptal listesine yazar", func(t *testing.T) {
		access, refresh := loginAsAdmin(t, app, testPassword)

		status, body := doRequest(t, app, http.MethodPost, "/api/v1/auth/logout", nil, access)
		if status != http.StatusNoContent {
			t.Fatalf("çıkış 204 dönmeliydi, %d geldi: %s", status, body)
		}

		// Gövdesiz çıkış (eski istemci) yalnız access jetonunu iptal ediyor;
		// refresh jetonu gönderilmediği için yenileme hâlâ çalışır. İptalin
		// asıl etkisi AuthMiddleware'de (middleware_test.go).
		status, _ = doRequest(t, app, http.MethodPost, "/api/v1/auth/refresh", map[string]string{
			"refresh_token": refresh,
		}, "")
		if status != http.StatusOK {
			t.Errorf("çıkış sonrası yenileme 200 dönmeliydi, %d geldi", status)
		}
	})

	t.Run("jetonsuz çıkış 401", func(t *testing.T) {
		status, body := doRequest(t, app, http.MethodPost, "/api/v1/auth/logout", nil, "")
		if status != http.StatusUnauthorized {
			t.Fatalf("jetonsuz çıkış 401 dönmeliydi, %d geldi: %s", status, body)
		}
	})

	// Kullanıcı yönetimi: /users jetonla korunuyor (main.go'daki gibi
	// AuthMiddleware önde), handler isteği yapanı context'ten okuyor.
	guarded := fiber.New()
	api := guarded.Group("/api/v1")
	api.Use("/users", mod.AuthMiddleware())
	mod.RegisterRoutes(api)

	t.Run("yönetici kendini admin yapamaz", func(t *testing.T) {
		adminAccess, _ := loginAs(t, guarded, "Admin", "Kullanıcı", testPassword)

		status, body := doRequest(t, guarded, http.MethodPost, "/api/v1/users/", map[string]any{
			"first_name": "Yonetici",
			"last_name":  "Kisi",
			"password":   "yonetici-sifre-123",
			"role":       "yonetici",
		}, adminAccess)
		if status != http.StatusCreated {
			t.Fatalf("admin yönetici açabilmeli, %d geldi: %s", status, body)
		}
		var created struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(body, &created); err != nil {
			t.Fatalf("yanıt çözülemedi: %v", err)
		}

		mgrAccess, _ := loginAs(t, guarded, "Yonetici", "Kisi", "yonetici-sifre-123")

		status, body = doRequest(t, guarded, http.MethodPut, "/api/v1/users/"+created.ID,
			map[string]any{"role": "admin"}, mgrAccess)
		if status != http.StatusForbidden {
			t.Errorf("yönetici kendini admin yapamamalı, %d geldi: %s", status, body)
		}

		status, body = doRequest(t, guarded, http.MethodPost, "/api/v1/users/", map[string]any{
			"first_name": "Sahte",
			"last_name":  "Admin",
			"password":   "sahte-admin-123",
			"role":       "admin",
		}, mgrAccess)
		if status != http.StatusForbidden {
			t.Errorf("yönetici admin açamamalı, %d geldi: %s", status, body)
		}

		status, body = doRequest(t, guarded, http.MethodPost, "/api/v1/users/", map[string]any{
			"first_name": "Kisa",
			"last_name":  "Sifre",
			"password":   "kisa",
			"role":       "depo",
		}, adminAccess)
		if status != http.StatusBadRequest {
			t.Errorf("kısa şifre 400 dönmeli, %d geldi: %s", status, body)
		}
	})
}

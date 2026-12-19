// ROL:     DRIVING ADAPTER
//          Middleware birim testleri (ADR-0029, 1. seviye). Sahte jeton
//          doğrulayıcı ve iptal kontrolcüsüyle test eder.
// KALIP:   -

package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"

	"fullentegre/modules/identity/internal/application"
	"fullentegre/modules/identity/internal/domain"
	"fullentegre/pkg/apperr"
	"fullentegre/pkg/token"
)

// --- Sahte bağımlılıklar ---

type stubVerifier struct {
	claims *token.Claims
	err    error
}

func (s *stubVerifier) Verify(_ string, _ token.Type) (*token.Claims, error) {
	return s.claims, s.err
}

type stubRevokeChecker struct {
	revoked bool
}

func (s *stubRevokeChecker) IsRevoked(_ context.Context, _ string) (bool, error) {
	return s.revoked, nil
}

type stubPermChecker struct {
	err error
}

func (s *stubPermChecker) CheckPermission(_ context.Context, _ domain.UserID, _ domain.Role, _ domain.Permission) error {
	return s.err
}

// grantingPermChecker, yalnız verilen izinlere "evet" der ve hangi izinlerin
// sorulduğunu sırayla kaydeder. RequireAnyPerm'in hem kararını hem kaç sorgu
// yaptığını ölçmek için.
type grantingPermChecker struct {
	granted map[domain.Permission]bool
	asked   []domain.Permission
}

func newGrantingPermChecker(perms ...domain.Permission) *grantingPermChecker {
	g := &grantingPermChecker{granted: make(map[domain.Permission]bool, len(perms))}
	for _, p := range perms {
		g.granted[p] = true
	}
	return g
}

func (g *grantingPermChecker) CheckPermission(_ context.Context, _ domain.UserID, _ domain.Role, want domain.Permission) error {
	g.asked = append(g.asked, want)
	if g.granted[want] {
		return nil
	}
	return apperr.Forbidden("perm.denied", "bu panele erişim yetkiniz yok")
}

// permTestApp, auth middleware'i simüle edip (locals'a kullanıcı koyar) verilen
// bekçiyi uygulayan küçük bir uygulama kurar.
func permTestApp(role string, guard fiber.Handler) *fiber.App {
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals(string(ctxUserID), "u1")
		c.Locals(string(ctxRole), role)
		return c.Next()
	})
	app.Use(guard)
	app.Get("/test", func(c *fiber.Ctx) error { return c.SendString("ok") })
	return app
}

// --- Testler ---

func TestAuthMiddlewareRejectsMissingToken(t *testing.T) {
	app := fiber.New()
	app.Use(AuthMiddleware(&stubVerifier{}, &stubRevokeChecker{}))
	app.Get("/test", func(c *fiber.Ctx) error { return c.SendString("ok") })

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	resp, _ := app.Test(req)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("jetonsuz istekte 401 beklendi, %d aldık", resp.StatusCode)
	}
}

func TestAuthMiddlewareRejectsRevokedToken(t *testing.T) {
	app := fiber.New()
	app.Use(AuthMiddleware(
		&stubVerifier{claims: &token.Claims{
			Tok:              token.TypeAccess,
			RegisteredClaims: jwt.RegisteredClaims{Subject: "u1", ID: "jti1"},
		}},
		&stubRevokeChecker{revoked: true},
	))
	app.Get("/test", func(c *fiber.Ctx) error { return c.SendString("ok") })

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer valid-token")
	resp, _ := app.Test(req)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("iptal edilmiş jetonda 401 beklendi, %d aldık", resp.StatusCode)
	}
}

func TestAuthMiddlewareAcceptsValidToken(t *testing.T) {
	app := fiber.New()
	app.Use(AuthMiddleware(
		&stubVerifier{claims: &token.Claims{
			Role:             "admin",
			Tok:              token.TypeAccess,
			RegisteredClaims: jwt.RegisteredClaims{Subject: "u1", ID: "jti1"},
		}},
		&stubRevokeChecker{revoked: false},
	))
	app.Get("/test", func(c *fiber.Ctx) error {
		uid, role := UserFromLocals(c)
		if uid != "u1" || role != "admin" {
			t.Errorf("locals yanlış: uid=%s role=%s", uid, role)
		}
		return c.SendString("ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer valid-token")
	resp, _ := app.Test(req)
	if resp.StatusCode != http.StatusOK {
		t.Errorf("geçerli jetonda 200 beklendi, %d aldık", resp.StatusCode)
	}
}

func TestRequirePermDeniesWithoutPermission(t *testing.T) {
	app := fiber.New()
	// Önce auth middleware'i simüle et: locals'a kullanıcı bilgisi koy.
	app.Use(func(c *fiber.Ctx) error {
		c.Locals(string(ctxUserID), "u1")
		c.Locals(string(ctxRole), "depo")
		return c.Next()
	})
	app.Use(RequirePerm(
		&stubPermChecker{err: apperr.Forbidden("perm.denied", "yok")},
		domain.PanelAdmin,
	))
	app.Get("/test", func(c *fiber.Ctx) error { return c.SendString("ok") })

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	resp, _ := app.Test(req)
	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("izinsiz panelde 403 beklendi, %d aldık", resp.StatusCode)
	}
}

func TestRequirePermAllowsAdminExemption(t *testing.T) {
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals(string(ctxUserID), "admin-id")
		c.Locals(string(ctxRole), "admin")
		return c.Next()
	})
	app.Use(RequirePerm(
		&stubPermChecker{err: nil},
		domain.PanelAdmin,
	))
	app.Get("/test", func(c *fiber.Ctx) error { return c.SendString("ok") })

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	resp, _ := app.Test(req)
	if resp.StatusCode != http.StatusOK {
		t.Errorf("admin muafiyetinde 200 beklendi, %d aldık", resp.StatusCode)
	}
}

// AuthMiddleware çalışmadıysa locals boş olur; izin kontrolü bunu 401 saymalı,
// 403 değil — sorun yetki değil kimliğin hiç kurulmamış olması.
func TestRequirePermRejectsWhenUserMissing(t *testing.T) {
	app := fiber.New()
	app.Use(RequirePerm(&stubPermChecker{}, domain.PanelAdmin))
	app.Get("/test", func(c *fiber.Ctx) error { return c.SendString("ok") })

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	resp, _ := app.Test(req)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("kimlik kurulmamışken 401 beklendi, %d aldık", resp.StatusCode)
	}
}

// --- RequireAnyPerm ---

// İki panelden erişilen uç: kullanıcının ikinci izni varsa geçmeli.
// /connections tam olarak bu durumda (panel.ayarlar veya panel.musteri).
func TestRequireAnyPermAllowsOnSecondPermission(t *testing.T) {
	checker := newGrantingPermChecker(domain.PanelPartners)
	app := permTestApp("kargo_hazirlama",
		RequireAnyPerm(checker, domain.PanelSettings, domain.PanelPartners))

	resp, _ := app.Test(httptest.NewRequest(http.MethodGet, "/test", nil))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("ikinci izinle 200 beklendi, %d aldık", resp.StatusCode)
	}
	if len(checker.asked) != 2 {
		t.Errorf("iki izin de sorulmalıydı, sorulan: %v", checker.asked)
	}
}

// İlk izin yeterliyse ikinciye hiç bakılmamalı: gereksiz veritabanı sorgusu
// yapılmaz.
func TestRequireAnyPermStopsAfterFirstGrantedPermission(t *testing.T) {
	checker := newGrantingPermChecker(domain.PanelSettings, domain.PanelPartners)
	app := permTestApp("yonetici",
		RequireAnyPerm(checker, domain.PanelSettings, domain.PanelPartners))

	resp, _ := app.Test(httptest.NewRequest(http.MethodGet, "/test", nil))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("200 beklendi, %d aldık", resp.StatusCode)
	}
	if len(checker.asked) != 1 || checker.asked[0] != domain.PanelSettings {
		t.Errorf("yalnız ilk izin sorulmalıydı, sorulan: %v", checker.asked)
	}
}

func TestRequireAnyPermDeniesWhenNoneGranted(t *testing.T) {
	checker := newGrantingPermChecker(domain.PanelCatalog)
	app := permTestApp("depo",
		RequireAnyPerm(checker, domain.PanelSettings, domain.PanelPartners))

	resp, _ := app.Test(httptest.NewRequest(http.MethodGet, "/test", nil))
	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("izinlerin hiçbiri yokken 403 beklendi, %d aldık", resp.StatusCode)
	}
}

// İzin listesi boş verilirse uç korumasız kalırdı; bu bir yapılandırma hatası
// ve sessizce geçirilmemeli.
func TestRequireAnyPermDeniesWhenPermissionListEmpty(t *testing.T) {
	checker := newGrantingPermChecker()
	app := permTestApp("admin", RequireAnyPerm(checker))

	resp, _ := app.Test(httptest.NewRequest(http.MethodGet, "/test", nil))
	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("izin tanımlanmamışken 403 beklendi, %d aldık", resp.StatusCode)
	}
	if len(checker.asked) != 0 {
		t.Errorf("hiç izin sorulmamalıydı, sorulan: %v", checker.asked)
	}
}

// Admin muafiyeti RequireAnyPerm üzerinden de geçerli: CheckPermission admin
// için hiç veritabanına gitmeden nil döner (ADR-0038).
func TestRequireAnyPermAllowsAdminExemption(t *testing.T) {
	app := permTestApp("admin",
		RequireAnyPerm(&stubPermChecker{err: nil}, domain.PanelAdmin, domain.PanelSettings))

	resp, _ := app.Test(httptest.NewRequest(http.MethodGet, "/test", nil))
	if resp.StatusCode != http.StatusOK {
		t.Errorf("admin muafiyetinde 200 beklendi, %d aldık", resp.StatusCode)
	}
}

// Kullanıcı yönetimi handler'ları isteği yapanı context'ten okur. Bu test,
// AuthMiddleware'in koyduğu actor'ın httpserver.Serve'ün handler'a verdiği
// c.Context() üzerinden gerçekten okunabildiğini doğrular. Fiber/fasthttp
// sürümü değişip bu bağ koparsa kullanıcı yönetimi kapalı başarısız olur
// (403) ve bu test düşer.
func TestAuthMiddlewarePutsActorIntoHandlerContext(t *testing.T) {
	app := fiber.New()
	app.Use(AuthMiddleware(
		&stubVerifier{claims: &token.Claims{
			Tok:              token.TypeAccess,
			RegisteredClaims: jwt.RegisteredClaims{Subject: "u1", ID: "jti1"},
		}},
		&stubRevokeChecker{},
	))
	var got application.Actor
	var ok bool
	app.Get("/test", func(c *fiber.Ctx) error {
		var ctx context.Context = c.Context()
		got, ok = application.ActorFrom(ctx)
		return c.SendString("ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer valid-token")
	if _, err := app.Test(req); err != nil {
		t.Fatalf("istek başarısız: %v", err)
	}
	if !ok || got.ID != "u1" || got.System {
		t.Errorf("actor context'ten okunamadı: ok=%v actor=%+v", ok, got)
	}
}

func TestWithClientIPPutsIPIntoHandlerContext(t *testing.T) {
	app := fiber.New()
	var ip string
	app.Get("/test", withClientIP, func(c *fiber.Ctx) error {
		var ctx context.Context = c.Context()
		ip = application.ClientIPFrom(ctx)
		return c.SendString("ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	if _, err := app.Test(req); err != nil {
		t.Fatalf("istek başarısız: %v", err)
	}
	if ip == "" {
		t.Error("istemci IP'si context'e konmadı")
	}
}

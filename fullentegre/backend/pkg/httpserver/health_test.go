// ROL:     DRIVING ADAPTER
//          Sağlık kontrolü uçlarının ve panik korumasının testi.
//          specs/platform/service-lifecycle senaryolarını karşılar.
// KALIP:   -

package httpserver

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

// closedDatabase, hazırlık kontrolünü her zaman başarısız kılar.
type closedDatabase struct{}

func (closedDatabase) Ready(context.Context) error {
	return errors.New("veritabanı cevap vermiyor")
}

// openDatabase, hazırlık kontrolünü her zaman başarılı kılar.
type openDatabase struct{}

func (openDatabase) Ready(context.Context) error { return nil }

func doGet(t *testing.T, s *Server, path string) *http.Response {
	t.Helper()
	res, err := s.Test(httptest.NewRequest(http.MethodGet, path, nil), 3000)
	if err != nil {
		t.Fatalf("%s isteği gönderilemedi: %v", path, err)
	}
	return res
}

func newServer(checker ReadinessChecker) *Server {
	return New(Options{
		Port:            0,
		ShutdownTimeout: time.Second,
		Logger:          zap.NewNop(),
		Health:          checker,
	})
}

// Senaryo: Süreç ayakta — canlılık ucu veritabanına bağımlı değil.
func TestLiveReturns200WhenDatabaseDown(t *testing.T) {
	s := newServer(closedDatabase{})

	res := doGet(t, s, "/health/live")
	if res.StatusCode != http.StatusOK {
		t.Errorf("/health/live durumu %d, 200 bekleniyordu", res.StatusCode)
	}
}

// Senaryo: Hazır.
func TestReadyReturns200WhenDatabaseUp(t *testing.T) {
	s := newServer(openDatabase{})

	res := doGet(t, s, "/health/ready")
	if res.StatusCode != http.StatusOK {
		t.Errorf("/health/ready durumu %d, 200 bekleniyordu", res.StatusCode)
	}
}

// Senaryo: Ayakta ama hazır değil.
func TestReadyReturns503WhenDatabaseDown(t *testing.T) {
	s := newServer(closedDatabase{})

	ready := doGet(t, s, "/health/ready")
	if ready.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("/health/ready durumu %d, 503 bekleniyordu", ready.StatusCode)
	}

	// Aynı anda canlılık ucu 200 dönmeye devam etmeli.
	live := doGet(t, s, "/health/live")
	if live.StatusCode != http.StatusOK {
		t.Errorf("/health/live durumu %d, 503 sırasında da 200 bekleniyordu", live.StatusCode)
	}
}

func TestReadyWithoutCheckerReturns200(t *testing.T) {
	s := newServer(nil)

	res := doGet(t, s, "/health/ready")
	if res.StatusCode != http.StatusOK {
		t.Errorf("kontrol verilmediğinde 200 bekleniyordu, aldığım %d", res.StatusCode)
	}
}

// Sağlık uçları /api/v1 öneki almaz (ADR-0027, ADR-0035).
func TestHealthEndpointsAreNotVersioned(t *testing.T) {
	s := newServer(openDatabase{})

	for _, path := range []string{"/api/v1/health/live", "/api/v1/health/ready"} {
		res := doGet(t, s, path)
		if res.StatusCode != http.StatusNotFound {
			t.Errorf("%s durumu %d, 404 bekleniyordu (sağlık uçları sürümlenmez)",
				path, res.StatusCode)
		}
	}
}

// Senaryo: HTTP isteği içinde çökme -> 500, süreç ayakta.
func TestPanicReturns500AndServerStaysUp(t *testing.T) {
	s := newServer(openDatabase{})
	s.API().Get("/panik", func(*fiber.Ctx) error {
		panic("kasıtlı panik")
	})

	res := doGet(t, s, "/api/v1/panik")
	if res.StatusCode != http.StatusInternalServerError {
		t.Fatalf("panikleyen uç durumu %d, 500 bekleniyordu", res.StatusCode)
	}

	// Sunucu ayakta mı: başka bir uç hâlâ cevap veriyor olmalı.
	after := doGet(t, s, "/health/live")
	if after.StatusCode != http.StatusOK {
		t.Errorf("panikten sonra /health/live durumu %d, 200 bekleniyordu", after.StatusCode)
	}
}

// Panik cevabı yığın izi sızdırmamalı (ADR-0036).
func TestPanicResponseHidesStackTrace(t *testing.T) {
	s := newServer(openDatabase{})
	s.API().Get("/panik", func(*fiber.Ctx) error {
		panic("gizli-detay-12345")
	})

	res := doGet(t, s, "/api/v1/panik")
	body := make([]byte, 4096)
	n, _ := res.Body.Read(body)
	text := string(body[:n])

	for _, leak := range []string{"gizli-detay-12345", "goroutine", ".go:"} {
		if strings.Contains(text, leak) {
			t.Errorf("cevap gövdesi %q sızdırıyor: %s", leak, text)
		}
	}
}

// RecoverLoop, arka plan turundaki paniği yutar ve süreci düşürmez.
func TestRecoverLoopSwallowsPanic(t *testing.T) {
	called := false

	RecoverLoop(zap.NewNop(), "test-isi", func() {
		called = true
		panic("arka plan paniği")
	})

	if !called {
		t.Error("tur fonksiyonu çağrılmadı")
	}
	// Buraya ulaşıldıysa panik yutulmuş demektir.
}

func TestRecoverLoopRunsNormally(t *testing.T) {
	counter := 0
	RecoverLoop(zap.NewNop(), "test-isi", func() { counter++ })

	if counter != 1 {
		t.Errorf("tur %d kez koştu, 1 bekleniyordu", counter)
	}
}

func TestPanicMessage(t *testing.T) {
	if got := panicMessage(errors.New("hata metni")); got != "hata metni" {
		t.Errorf("hata için %q döndü", got)
	}
	if got := panicMessage("düz metin"); got != "düz metin" {
		t.Errorf("metin için %q döndü", got)
	}
	if got := panicMessage(42); got != "42" {
		t.Errorf("sayı için %q döndü", got)
	}
}

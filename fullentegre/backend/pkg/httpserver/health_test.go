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

// kapaliVeritabani, hazırlık kontrolünü her zaman başarısız kılar.
type kapaliVeritabani struct{}

func (kapaliVeritabani) Ready(context.Context) error {
	return errors.New("veritabanı cevap vermiyor")
}

// acikVeritabani, hazırlık kontrolünü her zaman başarılı kılar.
type acikVeritabani struct{}

func (acikVeritabani) Ready(context.Context) error { return nil }

func istek(t *testing.T, s *Server, yol string) *http.Response {
	t.Helper()
	res, err := s.Test(httptest.NewRequest(http.MethodGet, yol, nil), 3000)
	if err != nil {
		t.Fatalf("%s isteği gönderilemedi: %v", yol, err)
	}
	return res
}

func sunucu(checker ReadinessChecker) *Server {
	return New(Options{
		Port:            0,
		ShutdownTimeout: time.Second,
		Logger:          zap.NewNop(),
		Health:          checker,
	})
}

// Senaryo: Süreç ayakta — canlılık ucu veritabanına bağımlı değil.
func TestCanlilikVeritabaniKapaliykenDe200(t *testing.T) {
	s := sunucu(kapaliVeritabani{})

	res := istek(t, s, "/health/live")
	if res.StatusCode != http.StatusOK {
		t.Errorf("/health/live durumu %d, 200 bekleniyordu", res.StatusCode)
	}
}

// Senaryo: Hazır.
func TestHazirlikVeritabaniAcikken200(t *testing.T) {
	s := sunucu(acikVeritabani{})

	res := istek(t, s, "/health/ready")
	if res.StatusCode != http.StatusOK {
		t.Errorf("/health/ready durumu %d, 200 bekleniyordu", res.StatusCode)
	}
}

// Senaryo: Ayakta ama hazır değil.
func TestHazirlikVeritabaniKapaliyken503(t *testing.T) {
	s := sunucu(kapaliVeritabani{})

	hazir := istek(t, s, "/health/ready")
	if hazir.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("/health/ready durumu %d, 503 bekleniyordu", hazir.StatusCode)
	}

	// Aynı anda canlılık ucu 200 dönmeye devam etmeli.
	canli := istek(t, s, "/health/live")
	if canli.StatusCode != http.StatusOK {
		t.Errorf("/health/live durumu %d, 503 sırasında da 200 bekleniyordu", canli.StatusCode)
	}
}

func TestHazirlikKontrolYokkenHazirSayilir(t *testing.T) {
	s := sunucu(nil)

	res := istek(t, s, "/health/ready")
	if res.StatusCode != http.StatusOK {
		t.Errorf("kontrol verilmediğinde 200 bekleniyordu, aldığım %d", res.StatusCode)
	}
}

// Sağlık uçları /api/v1 öneki almaz (ADR-0027, ADR-0035).
func TestSaglikUclariSurumlenmiyor(t *testing.T) {
	s := sunucu(acikVeritabani{})

	for _, yol := range []string{"/api/v1/health/live", "/api/v1/health/ready"} {
		res := istek(t, s, yol)
		if res.StatusCode != http.StatusNotFound {
			t.Errorf("%s durumu %d, 404 bekleniyordu (sağlık uçları sürümlenmez)",
				yol, res.StatusCode)
		}
	}
}

// Senaryo: HTTP isteği içinde çökme -> 500, süreç ayakta.
func TestPanikleyenUc500DonuyorVeSunucuAyaktaKaliyor(t *testing.T) {
	s := sunucu(acikVeritabani{})
	s.API().Get("/panik", func(*fiber.Ctx) error {
		panic("kasıtlı panik")
	})

	res := istek(t, s, "/api/v1/panik")
	if res.StatusCode != http.StatusInternalServerError {
		t.Fatalf("panikleyen uç durumu %d, 500 bekleniyordu", res.StatusCode)
	}

	// Sunucu ayakta mı: başka bir uç hâlâ cevap veriyor olmalı.
	sonra := istek(t, s, "/health/live")
	if sonra.StatusCode != http.StatusOK {
		t.Errorf("panikten sonra /health/live durumu %d, 200 bekleniyordu", sonra.StatusCode)
	}
}

// Panik cevabı yığın izi sızdırmamalı (ADR-0036).
func TestPanikCevabiYiginSizdirmiyor(t *testing.T) {
	s := sunucu(acikVeritabani{})
	s.API().Get("/panik", func(*fiber.Ctx) error {
		panic("gizli-detay-12345")
	})

	res := istek(t, s, "/api/v1/panik")
	govde := make([]byte, 4096)
	n, _ := res.Body.Read(govde)
	metin := string(govde[:n])

	for _, sizinti := range []string{"gizli-detay-12345", "goroutine", ".go:"} {
		if strings.Contains(metin, sizinti) {
			t.Errorf("cevap gövdesi %q sızdırıyor: %s", sizinti, metin)
		}
	}
}

// RecoverLoop, arka plan turundaki paniği yutar ve süreci düşürmez.
func TestRecoverLoopPanigiYutuyor(t *testing.T) {
	cagrildi := false

	RecoverLoop(zap.NewNop(), "test-isi", func() {
		cagrildi = true
		panic("arka plan paniği")
	})

	if !cagrildi {
		t.Error("tur fonksiyonu çağrılmadı")
	}
	// Buraya ulaşıldıysa panik yutulmuş demektir.
}

func TestRecoverLoopNormalCalisma(t *testing.T) {
	sayac := 0
	RecoverLoop(zap.NewNop(), "test-isi", func() { sayac++ })

	if sayac != 1 {
		t.Errorf("tur %d kez koştu, 1 bekleniyordu", sayac)
	}
}

func TestPanikMesaji(t *testing.T) {
	if got := panikMesaji(errors.New("hata metni")); got != "hata metni" {
		t.Errorf("hata için %q döndü", got)
	}
	if got := panikMesaji("düz metin"); got != "düz metin" {
		t.Errorf("metin için %q döndü", got)
	}
	if got := panikMesaji(42); got != "42" {
		t.Errorf("sayı için %q döndü", got)
	}
}

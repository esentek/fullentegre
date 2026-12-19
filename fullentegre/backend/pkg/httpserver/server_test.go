// ROL:     DRIVING ADAPTER
//          Sunucunun güvenlik başlıklarının ve gövde sınırının testi.
// KALIP:   -

package httpserver

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

// Her yanıtta güvenlik başlıkları olmalı.
func TestSecurityHeaders(t *testing.T) {
	s := newServer(openDatabase{})

	res := doGet(t, s, "/health/live")
	want := map[string]string{
		"X-Content-Type-Options":  "nosniff",
		"X-Frame-Options":         "DENY",
		"Content-Security-Policy": "default-src 'none'; frame-ancestors 'none'",
		"Referrer-Policy":         "no-referrer",
	}
	for h, v := range want {
		if got := res.Header.Get(h); got != v {
			t.Errorf("%s = %q, %q bekleniyordu", h, got, v)
		}
	}
}

// postBody, /api/v1/yanki ucuna verilen boyutta gövde gönderir. Sunucu
// gövdeyi sınırda kesip bağlantıyı kapatırsa app.Test yanıt yerine hata
// döndürüyor; o durum da ret sayılıyor ve 413 olarak bildiriliyor.
func postBody(t *testing.T, size int) int {
	t.Helper()
	s := newServer(openDatabase{})
	s.API().Post("/yanki", func(c *fiber.Ctx) error {
		return c.SendStatus(fiber.StatusNoContent)
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/yanki", bytes.NewReader(make([]byte, size)))
	req.Header.Set("Content-Type", "application/octet-stream")
	res, err := s.Test(req, 10000)
	if err != nil {
		if strings.Contains(err.Error(), "body size exceeds") {
			return fiber.StatusRequestEntityTooLarge
		}
		t.Fatalf("istek gönderilemedi: %v", err)
	}
	return res.StatusCode
}

// Fiber'in eski 4 MB varsayılanından büyük ama sınırın altındaki gövde
// (10 MB'lık görselin base64 hâli) kabul edilmeli.
func TestBodyLimitAcceptsLargeImage(t *testing.T) {
	if got := postBody(t, 14<<20); got != fiber.StatusNoContent {
		t.Errorf("14 MB gövde: durum %d, 204 bekleniyordu", got)
	}
}

// Sınırın üstündeki gövde 413 ile reddedilmeli.
func TestBodyLimitRejectsOversized(t *testing.T) {
	if got := postBody(t, BodyLimit+1); got != fiber.StatusRequestEntityTooLarge {
		t.Errorf("sınır üstü gövde: durum %d, 413 bekleniyordu", got)
	}
}

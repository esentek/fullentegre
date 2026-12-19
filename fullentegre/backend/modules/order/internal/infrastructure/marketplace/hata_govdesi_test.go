// ROL:     DRIVEN ADAPTER
//          Pazaryeri hata gövdesinin hataya ve log'a HAM girmediğini
//          sınar. Gövde gönderdiğimiz isteği yansıtıp müşteri verisi
//          taşıyabiliyor; yalnız durum kodu ve hata kodu / mesajı kalmalı.
// KALIP:   -

package marketplace

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

// secretEcho, hata gövdesinde geri yansıyan müşteri verisini temsil ediyor.
const secretEcho = "Ayşe Yılmaz, Atatürk Cad. No:5 Kadıköy 05551234567"

func TestRequestErrorDoesNotCarryRawBody(t *testing.T) {
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"errors":[{"key":"invalid.request","message":"Geçersiz istek"}],` +
			`"request":{"customer":"` + secretEcho + `"}}`))
	})
	req, _ := http.NewRequest(http.MethodGet, s.URL, nil)

	err := request(context.Background(), c, key("Trendyol", "s1"), req, nil)
	if err == nil {
		t.Fatal("400 hata olmalıydı")
	}
	msg := err.Error()
	if strings.Contains(msg, "Ayşe") || strings.Contains(msg, "Kadıköy") {
		t.Errorf("ham gövde hataya girmiş: %s", msg)
	}
	if !strings.Contains(msg, "400") || !strings.Contains(msg, "invalid.request") ||
		!strings.Contains(msg, "Geçersiz istek") {
		t.Errorf("durum kodu ve hata kodu/mesajı kalmalıydı: %s", msg)
	}
}

func TestRequestErrorWithNonJSONBodyKeepsOnlyStatus(t *testing.T) {
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte("<html>" + secretEcho + "</html>"))
	})
	req, _ := http.NewRequest(http.MethodGet, s.URL, nil)

	err := request(context.Background(), c, key("Trendyol", "s1"), req, nil)
	if err == nil {
		t.Fatal("422 hata olmalıydı")
	}
	if got := err.Error(); got != "pazaryeri 422 döndü" {
		t.Errorf("yalnız durum kodu kalmalıydı, %q geldi", got)
	}
}

func TestStatusErrorDoesNotCarryRawBody(t *testing.T) {
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"code":"RTE003","message":"too soon","echo":"` + secretEcho + `"}`))
	})
	req, _ := http.NewRequest(http.MethodPut, s.URL, nil)

	err := requestWithStatus(context.Background(), c, key("Trendyol", "s1"), req,
		func(body string) bool { return strings.Contains(body, "RTE003") })
	if err == nil {
		t.Fatal("409 hata olmalıydı")
	}
	se, ok := err.(*httpStatusError)
	if !ok {
		t.Fatalf("httpStatusError beklendi: %T", err)
	}
	if !se.tooSoon {
		t.Error("soğuma kodu gövdeden yine okunabilmeli")
	}
	if strings.Contains(err.Error(), "Ayşe") {
		t.Errorf("ham gövde hataya girmiş: %s", err.Error())
	}
	if !strings.Contains(err.Error(), "RTE003") {
		t.Errorf("hata kodu kalmalıydı: %s", err.Error())
	}
}

func TestErrorSummaryTruncatesLongMessage(t *testing.T) {
	long := strings.Repeat("x", 500)
	got := errorSummary([]byte(`{"message":"` + long + `"}`))
	if len([]rune(got)) > maxErrorField+20 {
		t.Errorf("mesaj kısaltılmalıydı, %d karakter geldi", len([]rune(got)))
	}
}

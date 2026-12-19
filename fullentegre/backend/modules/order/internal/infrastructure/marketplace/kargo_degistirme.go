// ROL:     DRIVEN ADAPTER
//          Taşıyıcı değiştirmenin pazaryerinden bağımsız parçaları: hata
//          sınıflandırması ve ortak yardımcılar. Pazaryerine özel uçlar
//          kendi dosyalarında.
// KALIP:   -

package marketplace

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"fullentegre/pkg/apperr"
	"fullentegre/pkg/httpclient"
)

// Taşıyıcı değiştirme hata kodları.
//
// ÜÇÜ AYRI ÇÜNKÜ KULLANICI FARKLI ŞEY YAPMALI:
//
//	reddedildi  -> baska firma sec
//	cok_sik     -> ayni secimle bekle
//	ulasilamadi -> sonra dene
//
// Tek mesaj verilirse kullanıcı yanlış şeyi yapar: beklemesi gerekirken
// firma değiştirir, ya da firma değiştirmesi gerekirken bekler.
const (
	carrierRejectedCode = "cargo.carrier_rejected"
	changeTooSoonCode   = "cargo.change_too_soon"
	unreachableCode     = "cargo.marketplace_unreachable"
)

// carrierChangeError, pazaryeri yanıtını kullanıcının anlayacağı hataya çevirir.
//
// marketplaceName: kullanıcıya gösterilecek ad.
// cooldown: pazaryerinin bildirdiği soğuma süresi; sıfırsa mesaja süre
// yazılmıyor.
func carrierChangeError(err error, marketplaceName string, cooldown time.Duration) error {
	if err == nil {
		return nil
	}

	var statusErr *httpStatusError
	if !errors.As(err, &statusErr) {
		// HTTP durumu okunamadı: ağ hatası, zaman aşımı, devre kesici.
		return apperr.Invalid(unreachableCode, fmt.Sprintf(
			"%s'e ulaşılamadı. Lütfen biraz sonra tekrar deneyin.", marketplaceName))
	}

	switch {
	case statusErr.status == http.StatusTooManyRequests || statusErr.tooSoon:
		return apperr.TooManyRequests(changeTooSoonCode, cooldownMessage(cooldown))
	case statusErr.status == http.StatusConflict || statusErr.status == http.StatusBadRequest:
		return apperr.Conflict(carrierRejectedCode, fmt.Sprintf(
			"Bu kargo firması %s tarafından kabul edilmedi. "+
				"Listeden başka bir firma seçebilirsiniz.", marketplaceName))
	default:
		return apperr.Invalid(unreachableCode, fmt.Sprintf(
			"%s isteği kabul etmedi (%d). Lütfen biraz sonra tekrar deneyin.",
			marketplaceName, statusErr.status))
	}
}

// cooldownMessage, soğuma süresini kullanıcı diline çevirir.
func cooldownMessage(cooldown time.Duration) string {
	if cooldown <= 0 {
		return "Çok sık denediniz. Lütfen biraz sonra tekrar deneyin."
	}
	minutes := int(cooldown.Minutes())
	if minutes < 1 {
		minutes = 1
	}
	return fmt.Sprintf(
		"Aynı paketin kargo firması %d dakikada bir değiştirilebiliyor. "+
			"Lütfen %d dakika sonra tekrar deneyin.", minutes, minutes)
}

// httpStatusError, pazaryerinin döndürdüğü HTTP durumunu taşır.
//
// Niçin gerekli: request() yardımcısı hatayı metne çeviriyor ve durum
// kodu kayboluyordu. Taşıyıcı değiştirmede 409 ile 429 arasındaki fark
// kullanıcıya gösterilecek mesajı belirliyor; kaybolamaz.
type httpStatusError struct {
	status int
	// tooSoon, pazaryeri soğuma süresini durum kodu yerine gövdedeki bir
	// kodla bildirdiğinde doğru olur. Trendyol 409 + RTE003 gönderiyor.
	tooSoon bool
	// summary, gövdeden çıkarılan hata kodu ve mesajı (errorSummary). HAM
	// GÖVDE SAKLANMIYOR: isteği yansıtıp müşteri verisi taşıyabiliyor ve
	// bu hata log'a düşüyor.
	summary string
}

func (e *httpStatusError) Error() string {
	return fmt.Sprintf("pazaryeri %d döndü%s", e.status, e.summary)
}

// requestWithStatus, isteği atar ve hata hâlinde HTTP DURUMUNU KORUYARAK
// döndürür.
//
// Niçin request()'ten ayrı: oradaki yardımcı hatayı metne çeviriyor ve
// durum kodu kayboluyor. Taşıyıcı değiştirmede 409 ile 429 arasındaki
// fark kullanıcıya gösterilecek mesajı belirliyor.
//
// tooSoon: gövdeye bakıp "soğuma süresi" hatası olup olmadığına karar
// veren işlev. Her pazaryeri bunu başka türlü bildiriyor; Trendyol 409 +
// RTE003 gönderiyor. nil verilebilir.
func requestWithStatus(
	ctx context.Context, c doer, k httpclient.Key, req *http.Request,
	tooSoon func(body string) bool,
) error {
	resp, err := c.Do(ctx, k, req)
	if resp != nil {
		defer func() { _, _ = io.Copy(io.Discard, resp.Body); _ = resp.Body.Close() }()
	}
	if err != nil {
		return err // ağ hatası: durum kodu yok
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
	text := strings.TrimSpace(string(body))

	return &httpStatusError{
		status:  resp.StatusCode,
		tooSoon: tooSoon != nil && tooSoon(text),
		summary: errorSummary(body),
	}
}

// requestWithStatusJSON, requestWithStatus'nun yanıt gövdesini de çözen hâli.
//
// Niçin gerekli: Pazarama taşıyıcı değiştirince PAKET NUMARASINI
// yeniliyor ve yenisini yanıtta veriyor. Okunmazsa bizim kaydımız ölü
// bir numarayla kalır ve sonraki işlemler eşleşmez.
func requestWithStatusJSON(
	ctx context.Context, c doer, k httpclient.Key, req *http.Request,
	tooSoon func(body string) bool, dest any,
) error {
	resp, err := c.Do(ctx, k, req)
	if resp != nil {
		defer func() { _, _ = io.Copy(io.Discard, resp.Body); _ = resp.Body.Close() }()
	}
	if err != nil {
		return err
	}

	body, _ := io.ReadAll(io.LimitReader(resp.Body, maxResponseSize))

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		text := strings.TrimSpace(string(body))
		return &httpStatusError{
			status:  resp.StatusCode,
			tooSoon: tooSoon != nil && tooSoon(text),
			summary: errorSummary(body),
		}
	}

	// Gövde boş ya da çözümlenemiyorsa işlem YİNE BAŞARILI: 204 dönen
	// uçlar var ve yanıt gövdesi işin sonucunu değiştirmiyor.
	if dest == nil || len(body) == 0 {
		return nil
	}
	_ = json.Unmarshal(body, dest)
	return nil
}

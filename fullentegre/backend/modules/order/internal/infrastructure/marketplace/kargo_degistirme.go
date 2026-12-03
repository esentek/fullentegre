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
	kargoReddedildi  = "cargo.carrier_rejected"
	kargoCokSik      = "cargo.change_too_soon"
	kargoUlasilamadi = "cargo.marketplace_unreachable"
)

// kargoHatasi, pazaryeri yanıtını kullanıcının anlayacağı hataya çevirir.
//
// pazaryeri: kullanıcıya gösterilecek ad.
// bekleme: pazaryerinin bildirdiği soğuma süresi; sıfırsa mesaja süre
// yazılmıyor.
func kargoHatasi(err error, pazaryeri string, bekleme time.Duration) error {
	if err == nil {
		return nil
	}

	var he *httpDurumHatasi
	if !errors.As(err, &he) {
		// HTTP durumu okunamadı: ağ hatası, zaman aşımı, devre kesici.
		return apperr.Invalid(kargoUlasilamadi, fmt.Sprintf(
			"%s'e ulaşılamadı. Lütfen biraz sonra tekrar deneyin.", pazaryeri))
	}

	switch {
	case he.durum == http.StatusTooManyRequests || he.cokSik:
		return apperr.TooManyRequests(kargoCokSik, kargoBeklemeMesaji(bekleme))
	case he.durum == http.StatusConflict || he.durum == http.StatusBadRequest:
		return apperr.Conflict(kargoReddedildi, fmt.Sprintf(
			"Bu kargo firması %s tarafından kabul edilmedi. "+
				"Listeden başka bir firma seçebilirsiniz.", pazaryeri))
	default:
		return apperr.Invalid(kargoUlasilamadi, fmt.Sprintf(
			"%s isteği kabul etmedi (%d). Lütfen biraz sonra tekrar deneyin.",
			pazaryeri, he.durum))
	}
}

// kargoBeklemeMesaji, soğuma süresini kullanıcı diline çevirir.
func kargoBeklemeMesaji(bekleme time.Duration) string {
	if bekleme <= 0 {
		return "Çok sık denediniz. Lütfen biraz sonra tekrar deneyin."
	}
	dk := int(bekleme.Minutes())
	if dk < 1 {
		dk = 1
	}
	return fmt.Sprintf(
		"Aynı paketin kargo firması %d dakikada bir değiştirilebiliyor. "+
			"Lütfen %d dakika sonra tekrar deneyin.", dk, dk)
}

// httpDurumHatasi, pazaryerinin döndürdüğü HTTP durumunu taşır.
//
// Niçin gerekli: request() yardımcısı hatayı metne çeviriyor ve durum
// kodu kayboluyordu. Taşıyıcı değiştirmede 409 ile 429 arasındaki fark
// kullanıcıya gösterilecek mesajı belirliyor; kaybolamaz.
type httpDurumHatasi struct {
	durum int
	// cokSik, pazaryeri soğuma süresini durum kodu yerine gövdedeki bir
	// kodla bildirdiğinde doğru olur. Trendyol 409 + RTE003 gönderiyor.
	cokSik bool
	govde  string
}

func (e *httpDurumHatasi) Error() string {
	return fmt.Sprintf("pazaryeri %d döndü: %s", e.durum, e.govde)
}

// requestDurumlu, isteği atar ve hata hâlinde HTTP DURUMUNU KORUYARAK
// döndürür.
//
// Niçin request()'ten ayrı: oradaki yardımcı hatayı metne çeviriyor ve
// durum kodu kayboluyor. Taşıyıcı değiştirmede 409 ile 429 arasındaki
// fark kullanıcıya gösterilecek mesajı belirliyor.
//
// cokSik: gövdeye bakıp "soğuma süresi" hatası olup olmadığına karar
// veren işlev. Her pazaryeri bunu başka türlü bildiriyor; Trendyol 409 +
// RTE003 gönderiyor. nil verilebilir.
func requestDurumlu(
	ctx context.Context, c doer, k httpclient.Key, req *http.Request,
	cokSik func(govde string) bool,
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

	govde, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
	metin := strings.TrimSpace(string(govde))

	return &httpDurumHatasi{
		durum:  resp.StatusCode,
		cokSik: cokSik != nil && cokSik(metin),
		govde:  metin,
	}
}

// requestDurumluJSON, requestDurumlu'nun yanıt gövdesini de çözen hâli.
//
// Niçin gerekli: Pazarama taşıyıcı değiştirince PAKET NUMARASINI
// yeniliyor ve yenisini yanıtta veriyor. Okunmazsa bizim kaydımız ölü
// bir numarayla kalır ve sonraki işlemler eşleşmez.
func requestDurumluJSON(
	ctx context.Context, c doer, k httpclient.Key, req *http.Request,
	cokSik func(govde string) bool, dest any,
) error {
	resp, err := c.Do(ctx, k, req)
	if resp != nil {
		defer func() { _, _ = io.Copy(io.Discard, resp.Body); _ = resp.Body.Close() }()
	}
	if err != nil {
		return err
	}

	govde, _ := io.ReadAll(io.LimitReader(resp.Body, maxYanitBoyu))

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		metin := strings.TrimSpace(string(govde))
		return &httpDurumHatasi{
			durum:  resp.StatusCode,
			cokSik: cokSik != nil && cokSik(metin),
			govde:  metin,
		}
	}

	// Gövde boş ya da çözümlenemiyorsa işlem YİNE BAŞARILI: 204 dönen
	// uçlar var ve yanıt gövdesi işin sonucunu değiştirmiyor.
	if dest == nil || len(govde) == 0 {
		return nil
	}
	_ = json.Unmarshal(govde, dest)
	return nil
}

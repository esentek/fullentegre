// ROL:     DRIVEN ADAPTER
//          Görsel barındırma adaptörünün hata kodları. Hata üretimi apperr
//          ile yapılıyor (ADR-0024); mesajlar kullanıcıya dönüyor, o yüzden
//          Türkçe (ADR-0037).
// KALIP:   -

package image

import (
	"strconv"
	"strings"

	"fullentegre/pkg/apperr"
)

// ── Yerel depo ────────────────────────────────────────────────────────────

// errImageFormatUnsupported, içerik tanıdığımız bir görsel imzası
// taşımadığında döner.
//
// UZANTI DEĞİL İÇERİK: dosyanın adı ".jpg" olsa bile içi görsel değilse
// buraya düşüyor.
func errImageFormatUnsupported() error {
	return apperr.Invalid("catalog.image_format_unsupported",
		"dosyanın içeriği görsel değil; yalnız JPEG, PNG, WEBP ve GIF kabul ediliyor")
}

// errImageEmpty, dosya boş ya da anlamlı olamayacak kadar küçük olduğunda
// döner.
func errImageEmpty(size int) error {
	return apperr.Invalid("catalog.image_empty",
		"görsel dosyası boş ("+strconv.Itoa(size)+" bayt)")
}

// errImageTooLarge, dosya azami boyutu aştığında döner.
func errImageTooLarge(size int) error {
	return apperr.Invalid("catalog.image_too_large",
		"görsel en fazla 10 MB olabilir; verilen dosya "+
			strconv.Itoa(size/(1<<20))+" MB")
}

// errImageWriteFailed, dosya diske yazılamadığında döner.
func errImageWriteFailed(err error) error {
	return apperr.External("catalog.image_write_failed",
		"görsel diske yazılamadı").Wrap(err)
}

// errImageLocalMissing, yereldeki asıl kaynak bulunamadığında döner.
//
// BU DURUM GÖNDERİMİ DURDURUR: yerel kopya yoksa ölü adres onarılamıyor.
func errImageLocalMissing(path string) error {
	return apperr.NotFound("catalog.image_local_missing",
		"görselin yereldeki kopyası bulunamadı: "+path)
}

// errImageLocalOutsideRoot, verilen yol görsel klasörünün dışına
// çıktığında döner (ADR-0036 §16).
func errImageLocalOutsideRoot(path string) error {
	return apperr.Invalid("catalog.image_path_invalid",
		"görsel yolu geçersiz: "+path)
}

// ── Herkese açık adres ────────────────────────────────────────────────────

// errPublicHostUnavailable, zincirdeki hiçbir host doğrulanabilir adres
// döndürmediğinde döner.
//
// SEBEP KULLANICIYA YAZILIYOR: her host'un neden elendiği mesajda duruyor,
// çünkü gönderim bu yüzden hazırlanmıyor.
func errPublicHostUnavailable(reasons []string) error {
	msg := "görsel herkese açık bir adrese yüklenemedi"
	if len(reasons) > 0 {
		msg += ": " + strings.Join(reasons, " | ")
	}
	return apperr.External("catalog.image_public_host_unavailable", msg)
}

// errPublicURLUnverified, üretilen adres indirildiğinde görsel
// döndürmediğinde döner.
func errPublicURLUnverified(url, reason string) error {
	return apperr.External("catalog.image_url_unverified",
		"görsel adresi doğrulanamadı ("+url+"): "+reason)
}

// ── Kanal kuralları ───────────────────────────────────────────────────────

// errImageRulesUnknownChannel, kuralı belgelenmemiş bir kanal
// sorulduğunda döner.
//
// BELGELENMEYEN SINIR KODA YAZILMIYOR: tanımadığımız kanal için kural
// uydurmak yerine çağıran uyarılıyor.
func errImageRulesUnknownChannel(channel string) error {
	return apperr.Invalid("catalog.image_rules_unknown_channel",
		"kanalın görsel kuralları tanımlı değil: "+channel)
}

// errHTTPStatus, host'un hata kodu döndürmesi.
func errHTTPStatus(status int, raw []byte) error {
	return apperr.External("catalog.image_host_http_error",
		"host HTTP "+strconv.Itoa(status)+" döndü: "+truncate(raw, 200))
}

// errUnexpectedBody, host'un yanıtından adres çıkarılamaması.
func errUnexpectedBody(raw []byte) error {
	return apperr.External("catalog.image_host_bad_response",
		"host beklenmeyen yanıt döndü: "+truncate(raw, 200))
}

// truncate, hata mesajına giren yanıt gövdesini kısaltır. Host'un döndüğü
// metin olduğu gibi gösteriliyor ama mesaj sayfayı doldurmuyor.
func truncate(raw []byte, n int) string {
	s := strings.TrimSpace(string(raw))
	if s == "" {
		return "(boş)"
	}
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

// errImageAtPosition, hatayı hangi görselin ürettiğini söyleyerek sarar.
func errImageAtPosition(position int, err error) error {
	return apperr.External("catalog.image_not_publishable",
		imagePositionLabel(position)+" gönderime hazırlanamadı: "+
			apperr.MessageOf(err)).Wrap(err)
}

// errImageNameInvalid, görsel kimliği yol ayracı taşıdığında ya da boş
// olduğunda döner.
//
// Kimlik dosya adı olmak zorunda: ayraç taşıyan bir ad "../" ile kökün
// dışına çıkmayı denemenin tek yolu olurdu.
func errImageNameInvalid(name string) error {
	return apperr.Invalid("catalog.image_name_invalid",
		"görsel kimliği geçersiz")
}

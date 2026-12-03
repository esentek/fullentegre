// ROL:     DOMAIN
//          Bütün katmanların paylaştığı tek hata tipi (ADR-0024). Dışa bağımlı
//          değil; Kind alanı HTTP kodunu, Code alanı istemcinin dallanacağı
//          sabit dizeyi taşır.
// KALIP:   -

// Bu dosya uygulamanın ortak hata tipini tanımlıyor.
//
// Bir hatanın üç ayrı okuyucusu var ve üçü farklı şey istiyor (ADR-0024):
//   - kullanıcı: "şifre yanlış" gibi anlaşılır bir mesaj (Message)
//   - api/ katmanı: doğru HTTP kodu — 400 mü, 404 mü, 401 mi (Kind)
//   - istemci kodu: değişmeyecek sabit bir dize, ona göre dallansın (Code)
//
// Go'nun error arayüzü yalnız Error() string sunuyor; bu üç ihtiyacı karşılamak
// için ek alanlar gerekiyor. apperr.Error o alanları taşıyor.

package apperr

import "errors"

// Kind, hatanın türü. api/ katmanı bu alandan HTTP kodunu üretiyor — eşleme tek
// yerde (ADR-0024). Yeni hata yazarken bir Kind seçmek zorunlu.
type Kind int

const (
	KindUnknown         Kind = iota // beklenmeyen hata        -> 500
	KindInvalid                     // kullanıcı girdisi hatalı -> 400
	KindNotFound                    // kayıt yok                -> 404
	KindUnauthorized                // kimlik doğrulanamadı     -> 401
	KindForbidden                   // kimlik var, yetki yok    -> 403
	KindConflict                    // aynı kayıt zaten var     -> 409
	KindExternal                    // pazaryeri/tedarikçi hatası -> 502
	KindTooManyRequests             // hız sınırı aşıldı        -> 429
)

// Error, ortak hata tipi.
//
//	Kind    — HTTP kodunu belirler.
//	Code    — "user.name_taken" gibi makine okuyan sabit dize.
//	Message — insan okuyan mesaj.
//	wrapped — alttaki hata (varsa); %w zinciri burada korunur.
type Error struct {
	Kind    Kind
	Code    string
	Message string
	wrapped error
}

// Error, error arayüzünü karşılar. Geliştiriciye yönelik: Code, Message ve varsa
// alttaki hata birlikte görünür. Kullanıcıya bu metin değil, Code+Message döner.
func (e *Error) Error() string {
	msg := e.Code + ": " + e.Message
	if e.wrapped != nil {
		msg += ": " + e.wrapped.Error()
	}
	return msg
}

// Unwrap, sarmalanmış hatayı açığa çıkarır; errors.Is / errors.As zinciri gezebilsin diye.
func (e *Error) Unwrap() error { return e.wrapped }

// Wrap, alttaki bir hatayı bu apperr'e bağlar ve yeni bir kopya döndürür.
// Kind ve Code korunur; zincir %w gibi gezer.
func (e *Error) Wrap(err error) *Error {
	kopya := *e
	kopya.wrapped = err
	return &kopya
}

// Yapıcılar. Her biri bir Kind sabitliyor; çağıran yalnız Code ve Message veriyor.

func Invalid(code, message string) *Error {
	return &Error{Kind: KindInvalid, Code: code, Message: message}
}
func NotFound(code, message string) *Error {
	return &Error{Kind: KindNotFound, Code: code, Message: message}
}
func Unauthorized(code, message string) *Error {
	return &Error{Kind: KindUnauthorized, Code: code, Message: message}
}
func Forbidden(code, message string) *Error {
	return &Error{Kind: KindForbidden, Code: code, Message: message}
}
func Conflict(code, message string) *Error {
	return &Error{Kind: KindConflict, Code: code, Message: message}
}
func External(code, message string) *Error {
	return &Error{Kind: KindExternal, Code: code, Message: message}
}

// TooManyRequests, hız sınırı aşıldığında kullanılır (ADR-0036 kural 4).
func TooManyRequests(code, message string) *Error {
	return &Error{Kind: KindTooManyRequests, Code: code, Message: message}
}

// MessageOf, hata zincirindeki ilk apperr.Error'ın kullanıcıya dönen
// mesajını döndürür. Zincirde apperr yoksa boş dize döner — ham hata metni
// kullanıcıya gösterilmiyor; içinde adres ve başlık geçebilir.
func MessageOf(err error) string {
	var ae *Error
	if errors.As(err, &ae) {
		return ae.Message
	}
	return ""
}

// CodeOf, hata zincirindeki ilk apperr.Error'ın KODUNU döndürür. Zincirde
// apperr yoksa boş dize döner.
//
// Niçin Kind yetmiyor: aynı türden iki hata farklı işlem gerektirebiliyor.
// Kargo firması değiştirmede "bu firma kabul edilmedi" ile "çok sık
// denediniz" ikisi de reddedilmiş istek ama birinde kullanıcı başka firma
// seçmeli, diğerinde beklemeli. Ayrımı yalnız kod taşıyor.
func CodeOf(err error) string {
	var ae *Error
	if errors.As(err, &ae) {
		return ae.Code
	}
	return ""
}

// KindOf, hata zincirindeki ilk apperr.Error'ın Kind'ını döndürür. Zincirde
// apperr yoksa KindUnknown döner (api/ katmanı bunu 500'e çeviriyor).
func KindOf(err error) Kind {
	var ae *Error
	if errors.As(err, &ae) {
		return ae.Kind
	}
	return KindUnknown
}

// Is* yardımcıları: hatanın türünü tek satırda sormak için (testlerde ve api/'de).

func IsInvalid(err error) bool      { return KindOf(err) == KindInvalid }
func IsNotFound(err error) bool     { return KindOf(err) == KindNotFound }
func IsUnauthorized(err error) bool { return KindOf(err) == KindUnauthorized }
func IsForbidden(err error) bool    { return KindOf(err) == KindForbidden }
func IsConflict(err error) bool     { return KindOf(err) == KindConflict }
func IsExternal(err error) bool     { return KindOf(err) == KindExternal }

func IsTooManyRequests(err error) bool { return KindOf(err) == KindTooManyRequests }

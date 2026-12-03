// ROL:     DOMAIN
//          Sipariş context'inin ortak hata kodları. Hata üretimi apperr ile
//          yapılıyor (ADR-0024); burada yalnız tekrar eden kodlar duruyor.
// KALIP:   -

package domain

import "fullentegre/pkg/apperr"

// ErrUnsupportedOperation, pazaryerinin desteklemediği bir işlem istendiğinde
// döner. Arayüz desteklenmeyen işlemi zaten göstermiyor; bu, API'ye doğrudan
// gelen isteğe karşı ikinci savunma hattı.
func ErrUnsupportedOperation(operation string) error {
	return apperr.Invalid("order.unsupported_operation",
		"bu pazaryeri "+operation+" işlemini desteklemiyor")
}

// ErrLabelNotReady, gönderime hazır olmayan paket için kargo etiketi
// istendiğinde döner. Pazaryeri kargo kodunu daha erken vermiş olsa bile
// etiket yalnız hazır pakete basılır.
func ErrLabelNotReady() error {
	return apperr.Invalid("order.label_not_ready",
		"kargo etiketi yalnız gönderime hazır paket için basılabilir")
}

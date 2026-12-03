// ROL:     DRIVEN ADAPTER
//          Dış istek hatalarının pkg/apperr türlerine eşlenmesi (ADR-0024).
//          Çağıran taraf ağ hatasıyla yetki hatasını ayırt edebilsin diye
//          sınıflandırma burada tek yerde yapılıyor.
// KALIP:   -

package httpclient

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"

	"github.com/sony/gobreaker/v2"

	"fullentegre/pkg/apperr"
)

// Hata kodları. Çağıran bunlara bakarak kullanıcıya ne söyleyeceğini seçer.
const (
	CodeUnreachable = "external.unreachable"  // ulaşılamadı
	CodeTimeout     = "external.timeout"      // zaman aşımı
	CodeCircuitOpen = "external.circuit_open" // devre kesici açık
	CodeServerError = "external.server_error" // karşı taraf 5xx döndü
	CodeCanceled    = "external.canceled"     // çağıran iptal etti
)

// serverError, karşı tarafın 5xx döndürdüğünü devre kesiciye bildirmek için
// kullanılan iç hata. Dışarıya classify üzerinden apperr olarak çıkar.
type serverError struct {
	status int
}

func (e *serverError) Error() string {
	return fmt.Sprintf("dış servis %d döndü", e.status)
}

// Status, karşı tarafın döndürdüğü HTTP kodu.
func (e *serverError) Status() int { return e.status }

// classify, taşıma katmanından çıkan hatayı apperr türüne çevirir.
//
// Hepsi KindExternal: bunların hiçbiri kullanıcının girdisiyle ilgili değil,
// karşı tarafla ya da ağla ilgili. Kullanıcıya "bilgileriniz yanlış" denmemesi
// gereken durumlar bunlar. Yetki hatası (401/403) buraya hiç gelmiyor — o bir
// yanıt, hata değil; çağıran yanıtın durum kodunu kendisi okuyor.
func classify(err error) error {
	if err == nil {
		return nil
	}

	// Devre kesici açık: istek hiç atılmadı.
	if errors.Is(err, gobreaker.ErrOpenState) || errors.Is(err, gobreaker.ErrTooManyRequests) {
		return apperr.External(CodeCircuitOpen,
			"dış servise art arda ulaşılamadı, bir süre beklenmesi gerekiyor").Wrap(err)
	}

	// Zaman aşımı ve iptal ayrı: biri süre doldu, diğeri çağıran vazgeçti.
	if errors.Is(err, context.DeadlineExceeded) {
		return apperr.External(CodeTimeout,
			"dış servis zamanında yanıt vermedi").Wrap(err)
	}
	if errors.Is(err, context.Canceled) {
		return apperr.External(CodeCanceled, "istek iptal edildi").Wrap(err)
	}

	// Karşı taraf ayakta ama hata döndürdü.
	var se *serverError
	if errors.As(err, &se) {
		return apperr.External(CodeServerError,
			"dış servis şu an hizmet veremiyor").Wrap(err)
	}

	// Ağ seviyesi: bağlantı kurulamadı, DNS çözülemedi, bağlantı düştü.
	var netErr net.Error
	if errors.As(err, &netErr) {
		if netErr.Timeout() {
			return apperr.External(CodeTimeout,
				"dış servis zamanında yanıt vermedi").Wrap(err)
		}
		return apperr.External(CodeUnreachable,
			"dış servise ulaşılamadı").Wrap(err)
	}

	return apperr.External(CodeUnreachable, "dış servise ulaşılamadı").Wrap(err)
}

// IsAuthFailure, yanıtın yetki hatası olup olmadığını söyler. Pazaryeri
// adapter'ları bunu kullanarak "bilgiler yanlış" ile "servis sorunlu"yu ayırt
// eder.
func IsAuthFailure(resp *http.Response) bool {
	if resp == nil {
		return false
	}
	return resp.StatusCode == http.StatusUnauthorized ||
		resp.StatusCode == http.StatusForbidden
}

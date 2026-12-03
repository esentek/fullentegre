// ROL:     DRIVEN ADAPTER
//          application/port.go'daki CredentialVerifier outbound port'unu
//          pazaryeri başına karşılar (ADR-0006). Her pazaryerinin kimlik
//          doğrulama biçimi farklı olduğu için her biri kendi dosyasında;
//          burada yalnız ortak iskelet ve yardımcılar var.
//
//          Doğrulama çağrıları SALT OKUMA. Pazaryerinde hiçbir şey
//          değiştirmiyorlar, bu yüzden canlı hesaba karşı atılmaları güvenli.
//          Uç seçilirken üç ölçüt arandı: satıcıya özel olması (yanlış satıcı
//          kimliği hata vermeli), salt okuma olması, ve istek sınırının bol
//          olması.
// KALIP:   Strategy (GoF, davranışsal) — platform başına doğrulama stratejisi

package verify

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"

	"fullentegre/modules/account/internal/application"
	"fullentegre/modules/account/internal/domain"
	"fullentegre/pkg/apperr"
	"fullentegre/pkg/httpclient"
)

// doer, isteği atan taraf. pkg/httpclient.Client bunu karşılıyor; testte
// sahtesi veriliyor.
//
// Arayüz burada tanımlı çünkü onu KULLANAN taraf burası (Go deyimi).
type doer interface {
	Do(ctx context.Context, key httpclient.Key, req *http.Request) (*http.Response, error)
}

// platformVerifier, tek bir platformun doğrulama stratejisi.
type platformVerifier interface {
	// baseURL, platformun canlı ortam adresi.
	baseURL() string
	// request, doğrulama isteğini kurar. Kimlik bilgisini başlığa ya da
	// gövdeye koymak bu metodun işi.
	request(ctx context.Context, base string, creds map[string]string) (*http.Request, error)
	// authFailure, pazaryerinden gelen bir 4xx kodunun kimlik/yetki hatası
	// olup olmadığına karar verir; öyleyse kullanıcıya gösterilecek sonucu
	// ve true döner.
	//
	// Karar platforma ait çünkü pazaryerleri aynı kodu farklı anlamlarda
	// kullanıyor:
	//
	//   Trendyol    403 "isteği yanlış kurdun" — kimlikle ilgisi yok
	//   Hepsiburada 401/403 hem yanlış bilgi hem bekleyen yetkilendirme
	//   Pazarama    400 jeton verilmedi — kimlik hatası (OAuth kalıbı)
	//
	// Tek bir ortak eşleme kullanıcıyı yanlış yere bakmaya gönderiyordu.
	authFailure(status int) (application.VerifyResult, bool)
}

// badCredentials, "bilgiler kabul edilmedi" sonucu. Yetki hatasının tek
// anlama geldiği pazaryerleri bunu kullanıyor.
func badCredentials(detail string) (application.VerifyResult, bool) {
	return application.VerifyResult{
		Outcome: application.VerifyBadCredentials,
		Detail:  detail,
	}, true
}

// notAuthFailure, "bu kod kimlik hatası değil" cevabı.
func notAuthFailure() (application.VerifyResult, bool) {
	return application.VerifyResult{}, false
}

// Verifier, bütün platformların doğrulamasını yapan tek giriş noktası.
type Verifier struct {
	client    doer
	verifiers map[domain.Platform]platformVerifier
	baseURLs  map[domain.Platform]string // testte sahte sunucuya yönlendirmek için
}

// New, bütün platform stratejilerini kurar.
func New(client doer) *Verifier {
	return &Verifier{
		client: client,
		verifiers: map[domain.Platform]platformVerifier{
			domain.PlatformTrendyol:    trendyol{},
			domain.PlatformHepsiburada: hepsiburada{},
			domain.PlatformN11:         n11{},
			domain.PlatformPazarama:    pazarama{},
			domain.PlatformKargonomi:   kargonomi{},
		},
		baseURLs: make(map[domain.Platform]string),
	}
}

// SetBaseURL, bir platformun adresini değiştirir. Yalnız testte kullanılır:
// sahte sunucuya yönlendirmek için. Üretimde çağrılmaz.
func (v *Verifier) SetBaseURL(p domain.Platform, url string) {
	v.baseURLs[p] = url
}

// Verify, platformun kimlik bilgilerini o platforma sorarak doğrular.
func (v *Verifier) Verify(
	ctx context.Context,
	platform domain.Platform,
	businessPartnerID string,
	creds map[string]string,
) (application.VerifyResult, error) {
	pv, ok := v.verifiers[platform]
	if !ok {
		// Bağlantı kurulamayan platformlar buraya gelmemeli; geldiyse
		// yapılandırma hatası.
		return application.VerifyResult{}, apperr.Invalid(
			"connection.verify_unsupported",
			fmt.Sprintf("%s için doğrulama tanımlı değil", platform))
	}

	base := pv.baseURL()
	if o, ok := v.baseURLs[platform]; ok && o != "" {
		base = o
	}

	req, err := pv.request(ctx, base, creds)
	if err != nil {
		return application.VerifyResult{}, err
	}

	key := httpclient.Key{Source: string(platform), Seller: businessPartnerID}

	resp, err := v.client.Do(ctx, key, req)
	if resp != nil {
		// Gövde okunmasa da kapatılmak zorunda; yoksa bağlantı havuzda
		// takılı kalır.
		defer func() { _, _ = io.Copy(io.Discard, resp.Body); _ = resp.Body.Close() }()
	}

	if err != nil {
		// Taşıma katmanı zaten sınıflandırdı: ulaşılamadı, zaman aşımı,
		// devre açık ya da 5xx. Hepsi "ulaşılamadı" olarak kullanıcıya
		// gidiyor; bilgilerin yanlış olduğu söylenmiyor.
		return application.VerifyResult{
			Outcome: application.VerifyUnreachable,
			Detail:  unreachableDetail(err),
		}, nil
	}

	// Kimlik/yetki hatası mı, kararı platformun. Hangi kodun ne anlama
	// geldiği pazaryerine göre değişiyor.
	if resp.StatusCode >= 400 {
		if res, isAuth := pv.authFailure(resp.StatusCode); isAuth {
			return res, nil
		}
	}

	if resp.StatusCode >= 400 {
		// 4xx ama yetki hatası değil: istek biçimi yanlış olabilir. Bu bizim
		// hatamız, kullanıcının değil — ama kullanıcıya da bir şey söylemek
		// gerekiyor.
		return application.VerifyResult{
			Outcome: application.VerifyUnreachable,
			Detail: fmt.Sprintf("Pazaryeri isteği kabul etmedi (%d). "+
				"Bu bir bağlantı sorunu olabilir, bir süre sonra tekrar deneyin.",
				resp.StatusCode),
		}, nil
	}

	return application.VerifyResult{
		Outcome: application.VerifyOK,
		Detail:  "Bağlantı doğrulandı.",
	}, nil
}

// unreachableDetail, taşıma hatasını kullanıcıya gösterilecek metne çevirir.
// Hata zincirinin ham metni gösterilmiyor: içinde adres ve başlık geçebilir.
func unreachableDetail(err error) string {
	var ae *apperr.Error
	if errors.As(err, &ae) {
		switch ae.Code {
		case httpclient.CodeCircuitOpen:
			return "Pazaryerine art arda ulaşılamadı. Bir süre bekleyip tekrar deneyin."
		case httpclient.CodeTimeout:
			return "Pazaryeri zamanında yanıt vermedi. Tekrar deneyin."
		case httpclient.CodeServerError:
			return "Pazaryeri şu an hizmet veremiyor. Daha sonra tekrar deneyin."
		}
	}
	return "Pazaryerine ulaşılamadı. İnternet bağlantınızı kontrol edip tekrar deneyin."
}

// missingFieldError, zorunlu bir alanın boş olduğunu bildiren hata üretir. Adapter'lar
// isteği kurmadan önce bunu kullanıyor; eksik alanla pazaryerine gitmenin
// anlamı yok.
func missingFieldError(label string) error {
	return apperr.Invalid("connection.field_required",
		fmt.Sprintf("%s alanı boş olamaz", label))
}

// requiredValue, haritadan değeri alır; boşsa hata döner.
func requiredValue(creds map[string]string, key, label string) (string, error) {
	v := creds[key]
	if v == "" {
		return "", missingFieldError(label)
	}
	return v, nil
}

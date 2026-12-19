// ROL:     DRIVEN ADAPTER
//          Hepsiburada kimlik doğrulaması. Basic kimlik.
// KALIP:   Strategy (GoF, davranışsal)

package verify

import (
	"context"
	"net/http"
	"net/url"

	"fullentegre/modules/account/internal/application"
)

// hepsiburada, Hepsiburada doğrulama stratejisi.
//
// "Şifre" alanı satıcı panelinden alınan servis anahtarı. Satıcı bizi önce
// entegratör olarak yetkilendirmek zorunda.
type hepsiburada struct{}

func (hepsiburada) baseURL() string { return "https://oms-external.hepsiburada.com" }

// authFailure: Hepsiburada 401 ve 403'ü birbirinden ayırt etmeye yetecek
// kadar ayırmıyor. Belgeye göre 403 "paket bu merchant'a ait değil ya da
// User-Agent eksik", 401 "yetkisiz"; ayrıca entegratör yetkilendirmesinin
// devreye girmesi ~2 saat sürüyor ve bu sürede de yetki hatası dönüyor.
//
// Üç ihtimal tek koda düştüğü için kullanıcıya ikisi de söyleniyor; birini
// seçip "bilgileriniz yanlış" demek, yetkilendirmeyi bekleyen kullanıcıyı
// doğru anahtarları değiştirmeye iter.
func (hepsiburada) authFailure(status int) (application.VerifyResult, bool) {
	if status != http.StatusUnauthorized && status != http.StatusForbidden {
		return notAuthFailure()
	}
	return application.VerifyResult{
		Outcome: application.VerifyPendingAuthorization,
		Detail: "Hepsiburada yetki vermedi. İki sebebi olabilir: " +
			"(1) Mağaza ID, Kullanıcı Adı ya da Servis Anahtarı yanlış olabilir; " +
			"(2) entegratör yetkilendirmesi henüz devreye girmemiş olabilir — " +
			"Hepsiburada bunun yaklaşık 2 saat sürdüğünü söylüyor. " +
			"Bilgilerinizi kontrol edin; doğruysa birkaç saat sonra tekrar deneyin.",
	}, true
}

func (hepsiburada) request(ctx context.Context, base string, creds map[string]string) (*http.Request, error) {
	storeID, err := requiredValue(creds, "store_id", "Mağaza ID")
	if err != nil {
		return nil, err
	}
	username, err := requiredValue(creds, "username", "Kullanıcı Adı")
	if err != nil {
		return nil, err
	}
	password, err := requiredValue(creds, "password", "Servis Anahtarı")
	if err != nil {
		return nil, err
	}

	// Mağazaya özel, salt okuma bir liste sorgusu; tek kayıt isteniyor.
	//
	// Mağaza ID'si kullanıcı girdisi ve URL YOLUNA yazılıyor: biçimi
	// domain'de denetleniyor (GUID), burada da kaçışlanıyor ki "/" ya da
	// "?" isteği başka bir uca yöneltemesin.
	target := base + "/orders/merchantid/" + url.PathEscape(storeID) + "?limit=1&offset=0"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth(username, password)
	req.Header.Set("Accept", "application/json")

	// User-Agent ZORUNLU: entegratörü tanımlıyor ve eksikse istek 403 alıyor
	// (sipariş entegrasyonu belgesi, hata eşlemesi). Değeri entegratörün
	// Hepsiburada'da kayıtlı "developer user" adı; boş bırakılırsa kullanıcı
	// adı gönderiliyor, çünkü kendi hesabına bağlanan satıcıda ikisi aynı.
	integrator := creds["integrator_name"]
	if integrator == "" {
		integrator = username
	}
	req.Header.Set("User-Agent", integrator)

	return req, nil
}

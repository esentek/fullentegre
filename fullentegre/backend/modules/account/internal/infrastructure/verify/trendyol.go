// ROL:     DRIVEN ADAPTER
//          Trendyol kimlik doğrulaması. Basic kimlik + zorunlu istemci kimliği
//          başlığı.
// KALIP:   Strategy (GoF, davranışsal)

package verify

import (
	"context"
	"net/http"
	"net/url"

	"fullentegre/modules/account/internal/application"
)

// trendyol, Trendyol doğrulama stratejisi.
//
// Doğrulama ucu olarak onaylı ürün listesi seçildi, tek kayıt istenerek.
// İlk aday iade ve sevkiyat adresleri sorgusuydu ama dokümanı o uca SAATTE 1
// İSTEK sınırı koyuyor; kullanıcı ikinci kez denediğinde yetki hatası değil
// sınır hatası alır ve bilgilerini yanlış sanardı. Ürün listesi satıcıya özel,
// salt okuma ve sınırı bol.
type trendyol struct{}

func (trendyol) baseURL() string { return "https://apigw.trendyol.com" }

// authFailure, Trendyol'un hata kodları belgesine göre eşleme yapıyor:
//
//	401 — "Gerekli kimlik doğrulama bilgileri istekte yok veya yanlış."
//	403 — "Hatalı bir endpoint veya servis parametresi ile istek yapılması"
//	      ya da User-Agent başlığının eksikliği.
//
// İkisi aynı şey değil: 403'te kabahat kullanıcının bilgilerinde değil bizim
// kurduğumuz istekte. Kullanıcıya "bilgilerinizi kontrol edin" demek onu
// doğru olan anahtarları tekrar tekrar girmeye uğraştırır.
func (trendyol) authFailure(status int) (application.VerifyResult, bool) {
	if status == http.StatusForbidden {
		return application.VerifyResult{
			Outcome: application.VerifyUnreachable,
			Detail: "Trendyol isteği reddetti. Bu genellikle kimlik bilgilerinizle " +
				"değil, isteğin kurulumuyla ilgili bir sorundan kaynaklanıyor. " +
				"Bilgilerinizi değiştirmeden bir süre sonra tekrar deneyin; " +
				"sorun sürerse bize bildirin.",
		}, true
	}
	if status != http.StatusUnauthorized {
		return notAuthFailure()
	}
	return badCredentials(
		"Trendyol kimlik bilgilerini kabul etmedi. Satıcı ID, API Key ve " +
			"API Secret bilgilerinizi kontrol edin. Bu bilgiler Trendyol Satıcı " +
			"Paneli'nde yalnızca yönetici (master user) hesabıyla görünür.")
}

func (trendyol) request(ctx context.Context, base string, creds map[string]string) (*http.Request, error) {
	supplierID, err := requiredValue(creds, "supplier_id", "Satıcı ID")
	if err != nil {
		return nil, err
	}
	apiKey, err := requiredValue(creds, "api_key", "API Key")
	if err != nil {
		return nil, err
	}
	apiSecret, err := requiredValue(creds, "api_secret", "API Secret")
	if err != nil {
		return nil, err
	}

	// Satıcı ID'si kullanıcı girdisi ve URL YOLUNA yazılıyor: domain'de
	// yalnız rakam kabul ediliyor, burada da kaçışlanıyor.
	target := base + "/integration/product/sellers/" + url.PathEscape(supplierID) +
		"/products/approved?size=1"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}

	// Basic kimlik: kullanıcı adı API Key, şifre API Secret.
	req.SetBasicAuth(apiKey, apiSecret)

	// İstemci kimliği başlığı ZORUNLU; olmadan istek 403 alıyor. Biçim
	// "<satıcı kimliği> - <entegratör adı>". Entegratör adı boşsa yazılım
	// firmaya ait demektir ve sabit değer gönderilir.
	integrator := creds["integrator_name"]
	if integrator == "" {
		integrator = "SelfIntegration"
	}
	req.Header.Set("User-Agent", supplierID+" - "+integrator)

	return req, nil
}

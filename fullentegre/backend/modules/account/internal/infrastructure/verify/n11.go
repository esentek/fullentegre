// ROL:     DRIVEN ADAPTER
//          N11 kimlik doğrulaması. Kimlik iki ayrı istek başlığında taşınıyor;
//          Basic kimlik kullanılmıyor.
// KALIP:   Strategy (GoF, davranışsal)

package verify

import (
	"context"
	"net/http"

	"fullentegre/modules/account/internal/application"
)

// n11, N11 doğrulama stratejisi.
//
// Dokümanı ayrı bir doğrulama ucu tanımlamıyor. Sevkiyat paketi listesi tek
// kayıtla sorularak doğrulanıyor: salt okuma ve sınırı bol (dakikada 1000).
// Pazaryeri daha ucuz bir uç eklerse burası değişir.
type n11 struct{}

func (n11) baseURL() string { return "https://api.n11.com" }

// authFailure: N11 belgesi yetki hatası için ayrı kod listesi vermiyor;
// kimlik iki başlıkta taşındığı için yetki hatası tek anlama geliyor.
// Entegratör yetkilendirmesi gibi bekleme süreci de yok.
func (n11) authFailure(status int) (application.VerifyResult, bool) {
	if status != http.StatusUnauthorized && status != http.StatusForbidden {
		return notAuthFailure()
	}
	return badCredentials(
		"N11 kimlik bilgilerini kabul etmedi. App Key ve App Secret " +
			"bilgilerinizi kontrol edin.")
}

func (n11) request(ctx context.Context, base string, creds map[string]string) (*http.Request, error) {
	appKey, err := requiredValue(creds, "app_key", "App Key")
	if err != nil {
		return nil, err
	}
	appSecret, err := requiredValue(creds, "app_secret", "App Secret")
	if err != nil {
		return nil, err
	}

	url := base + "/rest/delivery/v1/shipmentPackages?page=0&size=1"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	// Kimlik başlıklarda; dokümanı "Authorization: No Auth" diyor.
	req.Header.Set("appKey", appKey)
	req.Header.Set("appSecret", appSecret)
	req.Header.Set("Accept", "application/json")

	return req, nil
}

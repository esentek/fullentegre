// ROL:     DRIVEN ADAPTER
//          Pazarama kimlik doğrulaması. Diğerlerinden farklı: önce jeton
//          alınıyor, jetonun gelmesi doğrulama sayılıyor.
// KALIP:   Strategy (GoF, davranışsal)

package verify

import (
	"context"
	"net/http"
	"strings"

	"fullentegre/modules/account/internal/application"
)

// pazarama, Pazarama doğrulama stratejisi.
//
// Jeton alma ucu Basic kimlik + form gövdesi istiyor. Jeton dönerse kimlik
// bilgileri doğru demektir; ayrı bir sorgu atmaya gerek yok.
//
// Jeton ÖNBELLEĞE ALINMIYOR: doğrulama kullanıcı tetiklemeli ve seyrek.
// Sipariş çekmeye gelindiğinde önbellek gerekecek, o zaman eklenecek.
type pazarama struct{}

// Jeton alma ucu, API adresinden farklı bir alan adında.
func (pazarama) baseURL() string { return "https://isortagimgiris.pazarama.com" }

// authFailure: doğrulama jeton alma ucuna gidiyor ve jeton verilmemesi tek
// anlama geliyor — Client ID / Client Secret kabul edilmedi.
//
// 400 DE kimlik hatası sayılıyor: OAuth jeton uçları yanlış istemci
// bilgisini 401 değil 400 ile reddediyor ve Pazarama da öyle yapıyor
// (yanlış bilgiyle denendi, 400 döndü). 400'ü "bağlantı sorunu" saymak
// kullanıcıya bekle demek olurdu; oysa anahtarını düzeltmesi gerekiyor.
//
// Pazarama belgesi ayrı bir yetki bekleme süreci tanımlamıyor ama API
// Secret'ın 1 yıl sonra kendiliğinden geçersizleştiğini söylüyor; mesaj
// bunu da hatırlatıyor.
func (pazarama) authFailure(status int) (application.VerifyResult, bool) {
	if status != http.StatusBadRequest &&
		status != http.StatusUnauthorized &&
		status != http.StatusForbidden {
		return notAuthFailure()
	}
	return badCredentials(
		"Pazarama kimlik bilgilerini kabul etmedi. Client ID ve Client " +
			"Secret bilgilerinizi kontrol edin. Pazarama'da API Secret 1 yıl " +
			"geçerli; süresi dolmuşsa panelden yeni anahtar üretmeniz gerekir.")
}

func (pazarama) request(ctx context.Context, base string, creds map[string]string) (*http.Request, error) {
	clientID, err := requiredValue(creds, "client_id", "Client ID")
	if err != nil {
		return nil, err
	}
	clientSecret, err := requiredValue(creds, "client_secret", "Client Secret")
	if err != nil {
		return nil, err
	}

	// Gövde form kodlu; dokümanı iki parametre istiyor.
	body := strings.NewReader("grant_type=client_credentials&scope=merchantgatewayapi.fullaccess")

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/connect/token", body)
	if err != nil {
		return nil, err
	}

	req.SetBasicAuth(clientID, clientSecret)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	return req, nil
}

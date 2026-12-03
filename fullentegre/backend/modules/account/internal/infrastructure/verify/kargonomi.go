// ROL:     DRIVEN ADAPTER
//          Kargonomi kimlik doğrulaması. Tek bir erişim jetonu, Bearer olarak
//          taşınıyor.
// KALIP:   Strategy (GoF, davranışsal)

package verify

import (
	"context"
	"net/http"

	"fullentegre/modules/account/internal/application"
)

// kargonomi, Kargonomi doğrulama stratejisi.
//
// Doğrulama için bakiye sorgusu kullanılıyor: salt okuma, ucuz ve kimlik
// istiyor. Kargonomi bir pazaryeri değil kargo servisi; iki parçalı anahtar
// yerine tek jeton taşıyor.
type kargonomi struct{}

func (kargonomi) baseURL() string { return "https://app.kargonomi.com.tr/api/v1" }

// authFailure: Kargonomi'nin HTTP kodları belgesi 401'i "kimlik doğrulaması
// gereksinimleri karşılanmadı" diye tanımlıyor ve 403'ü hiç listelemiyor.
// Yetki hatası tek anlama geliyor: jeton kabul edilmedi.
func (kargonomi) authFailure(status int) (application.VerifyResult, bool) {
	if status != http.StatusUnauthorized && status != http.StatusForbidden {
		return notAuthFailure()
	}
	return badCredentials(
		"Kargonomi erişim jetonunu kabul etmedi. Jetonu kontrol edin; " +
			"süresi dolmuşsa panelden yenisini alın.")
}

func (kargonomi) request(ctx context.Context, base string, creds map[string]string) (*http.Request, error) {
	token, err := requiredValue(creds, "token", "Erişim Jetonu")
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/user/credit", nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")

	return req, nil
}

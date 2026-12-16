// ROL:     INBOUND PORT
//          Komut handler'larının paylaştığı küçük dönüşümler.
// KALIP:   -

package command

import (
	"strings"

	"fullentegre/modules/listing/internal/domain"
)

// parseMoneyOrNil, boş metni "değer yok" sayar.
//
// Satış fiyatı ve KDV BOŞ GEÇİLEBİLİYOR: fiyat sonra kararlaştırılabiliyor
// ve sıfır ile "henüz belli değil" aynı şey değil.
func parseMoneyOrNil(text string) (*domain.Money, error) {
	if strings.TrimSpace(text) == "" {
		return nil, nil
	}
	m, err := domain.ParseMoney(text)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// parseQuantityOrNil, boş metni "değer yok" sayar.
//
// Desi boş geçilebiliyor: kargo bedelini kanal kendi hesaplayabiliyor.
func parseQuantityOrNil(text string) (*domain.Quantity, error) {
	if strings.TrimSpace(text) == "" {
		return nil, nil
	}
	q, err := domain.ParseQuantity(text)
	if err != nil {
		return nil, err
	}
	return &q, nil
}

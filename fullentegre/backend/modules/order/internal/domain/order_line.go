// ROL:     DOMAIN
//          OrderLine value object. Paketin içindeki tek bir ürün ve adedi.
// KALIP:   -

package domain

import "fullentegre/pkg/apperr"

// OrderLine, bir pakete giren tek ürün satırı. Kendi başına kimliği olan bir
// varlık değil; paketin içinde yaşar ve paketle birlikte yazılır.
//
// Fiyat kuruş cinsinden tam sayı tutuluyor: ondalık kayan sayı para
// hesabında yuvarlama hatası üretiyor.
type OrderLine struct {
	// marketplaceLineID, pazaryerinin bu satıra verdiği kimlik. Pazarama
	// siparişleri OrderItemId bazlı takip edilmek zorunda olduğu için
	// saklanıyor; eşleştirme bununla yapılıyor.
	marketplaceLineID string

	productName string
	barcode     string
	sku         string
	quantity    int
	unitPrice   int64 // kuruş
	currency    string
	imageURL    string
}

// NewOrderLine, satırı doğrulayarak kurar.
func NewOrderLine(
	marketplaceLineID string,
	productName string,
	barcode string,
	sku string,
	quantity int,
	unitPrice int64,
	currency string,
	imageURL string,
) (OrderLine, error) {
	if quantity <= 0 {
		return OrderLine{}, apperr.Invalid("order_line.quantity_invalid",
			"sipariş kalemi adedi sıfırdan büyük olmalı")
	}
	if unitPrice < 0 {
		return OrderLine{}, apperr.Invalid("order_line.price_invalid",
			"sipariş kalemi fiyatı negatif olamaz")
	}
	if currency == "" {
		currency = "TRY"
	}
	return OrderLine{
		marketplaceLineID: marketplaceLineID,
		productName:       productName,
		barcode:           barcode,
		sku:               sku,
		quantity:          quantity,
		unitPrice:         unitPrice,
		currency:          currency,
		imageURL:          imageURL,
	}, nil
}

// RehydrateOrderLine, veritabanından okunan satırı doğrulama YAPMADAN kurar
// (ADR-0008). Yalnız infrastructure/ içinden çağrılır.
func RehydrateOrderLine(
	marketplaceLineID, productName, barcode, sku string,
	quantity int, unitPrice int64, currency, imageURL string,
) OrderLine {
	return OrderLine{
		marketplaceLineID: marketplaceLineID,
		productName:       productName,
		barcode:           barcode,
		sku:               sku,
		quantity:          quantity,
		unitPrice:         unitPrice,
		currency:          currency,
		imageURL:          imageURL,
	}
}

func (l OrderLine) MarketplaceLineID() string { return l.marketplaceLineID }
func (l OrderLine) ProductName() string       { return l.productName }
func (l OrderLine) Barcode() string           { return l.barcode }
func (l OrderLine) SKU() string               { return l.sku }
func (l OrderLine) Quantity() int             { return l.quantity }
func (l OrderLine) UnitPrice() int64          { return l.unitPrice }
func (l OrderLine) Currency() string          { return l.currency }
func (l OrderLine) ImageURL() string          { return l.imageURL }

// Total, satırın toplam tutarı (kuruş).
func (l OrderLine) Total() int64 { return l.unitPrice * int64(l.quantity) }

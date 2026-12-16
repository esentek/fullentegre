// ROL:     DOMAIN
//          MovementKind value object. Hareketin niçin doğduğu ve yönü.
// KALIP:   Value Object (DDD)

package domain

// MovementKind, hareketin niçin doğduğu.
//
// Yön ayrı bir alanda tutulmuyor; türden türetiliyor ve miktarın işaretine
// yansıyor. Sebebi: defterin tek işi toplamak. İşaretli miktarda bakiye tek
// bir toplam; işaretsiz miktarda her sorgu yönü hesaba katmak zorunda ve
// bir yerde atlanırsa bakiye sessizce yanlış çıkıyor.
type MovementKind string

const (
	// KindOpening, kalem açılırken girilen başlangıç miktarı.
	KindOpening MovementKind = "opening"
	// KindGoodsReceipt, mal girişi fişinin satırı.
	KindGoodsReceipt MovementKind = "goods_receipt"
	// KindIssue, çıkış fişinin satırı: numune, iç kullanım, hasar.
	KindIssue MovementKind = "issue"
	// KindScrap, fire fişinin satırı.
	KindScrap MovementKind = "scrap"
	// KindCountAdjustment, sayım fişinin satırı. İki yönde de olabiliyor:
	// sayımdan sonra bazı kalem fazla, bazısı eksik çıkıyor.
	KindCountAdjustment MovementKind = "count_adjustment"
	// KindProductionOutput, üretim kaydının ürettiği kalem girişi.
	KindProductionOutput MovementKind = "production_output"
	// KindProductionConsumption, üretim kaydının tükettiği bileşen çıkışı.
	KindProductionConsumption MovementKind = "production_consumption"
	// KindSale, satış. Elle girilmiyor; sipariş doğuruyor.
	KindSale MovementKind = "sale"
	// KindReversal, ters kayıt. Yönü kapattığı hareketin tersi.
	KindReversal MovementKind = "reversal"
)

// Direction, hareketin yönü.
type Direction int

const (
	// DirectionIn, eldeki miktarı artıran yön.
	DirectionIn Direction = 1
	// DirectionOut, eldeki miktarı azaltan yön.
	DirectionOut Direction = -1
	// DirectionEither, yönü satırın kendi işaretinden gelen türler.
	DirectionEither Direction = 0
)

// Valid, hareket türünün tanımlı olup olmadığını söyler.
func (k MovementKind) Valid() bool {
	switch k {
	case KindOpening, KindGoodsReceipt, KindIssue, KindScrap,
		KindCountAdjustment, KindProductionOutput, KindProductionConsumption,
		KindSale, KindReversal:
		return true
	default:
		return false
	}
}

// Direction, türün zorunlu kıldığı yönü söyler.
func (k MovementKind) Direction() Direction {
	switch k {
	case KindOpening, KindGoodsReceipt, KindProductionOutput:
		return DirectionIn
	case KindIssue, KindScrap, KindProductionConsumption, KindSale:
		return DirectionOut
	default:
		// Sayım farkı ve ters kayıt: işaret satırın kendisinden geliyor.
		return DirectionEither
	}
}

// ManualEntry, bu türün Hareket Girişi ekranından elle girilip
// girilemeyeceğini söyler.
//
// Hareketlerin ÇOĞU elle girilmiyor: satış sipariş gelince, üretim tüketimi
// üretim kaydından, sarf paket hazırlanınca kendiliğinden düşüyor. Ekran
// yalnız sol taraf için.
func (k MovementKind) ManualEntry() bool {
	switch k {
	case KindOpening, KindGoodsReceipt, KindIssue, KindScrap, KindCountAdjustment:
		return true
	default:
		return false
	}
}

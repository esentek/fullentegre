// ROL:     DOMAIN
//          Quantity ve Money value object'leri. Kesirli miktarın ve fiyatın
//          TAM tutulduğu tipler.
// KALIP:   Value Object (DDD)

package domain

import (
	"strconv"
	"strings"
)

// QuantityScale, miktarın kaç ondalık hane tuttuğu. Şemadaki
// numeric(18,6) ile birebir aynı (001_create_catalog_schema).
const QuantityScale = 6

// OneUnit, bir tam birim. Ölçü çevriminde "çevrim yok" demek.
const OneUnit Quantity = 1_000_000

// MoneyScale, fiyatın kaç ondalık hane tuttuğu. Şemadaki numeric(18,4).
const MoneyScale = 4

// Quantity, bir miktar. İçeride ondalık NOKTA yok: değer 10^-6 biriminde
// TAM SAYI olarak duruyor (0,021 kg -> 21000).
//
// float64 KULLANILMIYOR. Defterin tek işi toplamak ve kayan nokta toplamada
// sapıyor: üç yüz hareketin toplamı tam çıkmak zorunda. Tam sayıda toplama
// sapmıyor.
//
// Değer işaretli olabilir: giriş artı, çıkış ve fire eksi (ADR-0041 defteri).
type Quantity int64

// Money, bir birim fiyat. Aynı gerekçeyle 10^-4 biriminde tam sayı.
type Money int64

// ParseQuantity, metni Quantity'ye çevirir.
//
// Veritabanı numeric'i metin olarak veriyor ve kullanıcı da metin giriyor;
// ikisi de buradan geçiyor. Hem nokta hem virgül ondalık ayırıcı kabul
// ediliyor, çünkü kullanıcı Türkçe klavyede virgül yazıyor.
//
// Altı haneden fazla ondalık verilirse hata döner; sessizce yuvarlamıyor —
// yuvarlama kararı kullanıcıya ait, koda değil.
func ParseQuantity(s string) (Quantity, error) {
	v, err := parseScaled(s, QuantityScale)
	if err != nil {
		return 0, err
	}
	return Quantity(v), nil
}

// ParseMoney, metni Money'ye çevirir. ParseQuantity ile aynı kurallar, dört
// ondalık hane.
func ParseMoney(s string) (Money, error) {
	v, err := parseScaled(s, MoneyScale)
	if err != nil {
		return 0, err
	}
	return Money(v), nil
}

// String, Quantity'yi veritabanının ve ekranın okuyabileceği ondalık metne
// çevirir. Ayırıcı NOKTA: PostgreSQL numeric'i böyle bekliyor. Virgüle
// çevirme işi arayüzün.
func (q Quantity) String() string { return formatScaled(int64(q), QuantityScale) }

// String, Money'yi ondalık metne çevirir.
func (m Money) String() string { return formatScaled(int64(m), MoneyScale) }

// IsZero, miktarın sıfır olup olmadığını söyler. Sıfır hareket hiçbir şey
// anlatmıyor, sıfır bileşen satırı da tüketmiyor.
func (q Quantity) IsZero() bool { return q == 0 }

// IsNegative, miktarın eksi olup olmadığını söyler.
func (q Quantity) IsNegative() bool { return q < 0 }

// Negate, miktarın işaretini çevirir. Ters hareket bunu kullanıyor: aynı
// mutlak değer, karşı yön.
func (q Quantity) Negate() Quantity { return -q }

// Add, iki miktarı toplar. Bakiye bu işlemle çıkıyor.
func (q Quantity) Add(other Quantity) Quantity { return q + other }

// MulBy, bir birim miktarı üretilen adede çarpar ve sonucu Quantity
// ölçeğinde döndürür.
//
// Üretim kaydı bunu kullanıyor: reçetedeki 0,0233 kg/adet ile 18.000 adet
// çarpılıp 419,4 kg çıkıyor. Çarpımın ölçeği iki katına çıktığı için geri
// bölünüyor ve YUVARLANIYOR; yuvarlama kararı kayıt anında verilip
// dondurulan kopyaya yazılıyor, sonradan yeniden hesaplanmıyor.
func (q Quantity) MulBy(count Quantity) Quantity {
	const scale = int64(1_000_000) // 10^QuantityScale
	product := int64(q) * int64(count)
	// Yarıyı yukarı yuvarla, işareti koru.
	if product >= 0 {
		return Quantity((product + scale/2) / scale)
	}
	return Quantity((product - scale/2) / scale)
}

// parseScaled, ondalık metni verilen ölçekte tam sayıya çevirir.
func parseScaled(s string, scale int) (int64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, ErrQuantityUnreadable(s)
	}
	s = strings.ReplaceAll(s, ",", ".")

	sign := int64(1)
	if strings.HasPrefix(s, "-") {
		sign, s = -1, s[1:]
	} else if strings.HasPrefix(s, "+") {
		s = s[1:]
	}

	// Isaret ayiklandiktan sonra basamak kalmadiysa bu bir sayi degil:
	// "-" ve "+" tek basina sifir sayilmiyor.
	if s == "" {
		return 0, ErrQuantityUnreadable(s)
	}

	whole, fraction := s, ""
	if i := strings.IndexByte(s, '.'); i >= 0 {
		whole, fraction = s[:i], s[i+1:]
	}
	// Tam ve kesir kismi birden bosken de sayi yok: "." tek basina gecersiz.
	if whole == "" && fraction == "" {
		return 0, ErrQuantityUnreadable(s)
	}
	if whole == "" {
		whole = "0"
	}
	if len(fraction) > scale {
		// Fazla hane sessizce atılmıyor: atılırsa kullanıcı yazdığından
		// farklı bir miktar kaydedilmiş olur ve bunu hiçbir yerde görmez.
		return 0, ErrQuantityScaleExceeded(s, scale)
	}

	fraction += strings.Repeat("0", scale-len(fraction))
	digits := whole + fraction
	v, err := strconv.ParseInt(digits, 10, 64)
	if err != nil {
		return 0, ErrQuantityUnreadable(s)
	}
	return sign * v, nil
}

// formatScaled, ölçekli tam sayıyı ondalık metne çevirir.
func formatScaled(v int64, scale int) string {
	sign := ""
	if v < 0 {
		sign, v = "-", -v
	}
	digits := strconv.FormatInt(v, 10)
	if len(digits) <= scale {
		digits = strings.Repeat("0", scale-len(digits)+1) + digits
	}
	cut := len(digits) - scale
	fraction := strings.TrimRight(digits[cut:], "0")
	if fraction == "" {
		return sign + digits[:cut]
	}
	return sign + digits[:cut] + "." + fraction
}

// DivideMoney, ambalaj başına fiyatı içindeki miktara böler.
//
// Topa 180 TL ödeyen kullanıcı yaprak başına 1,80'i kendisi hesaplamıyor.
//
// Sonuç Money ölçeğine (10⁻⁴) YUVARLANIYOR ve yuvarlama kabul ediliyor:
// 180 ÷ 7 = 25,7142857... → 25,7143 ve geri çarpımda 180,0001 çıkıyor. Fark
// bir kuruşun on binde biri. Kullanıcı bölünmüş fiyatı kaydetmeden önce
// ekranda gördüğü için sürpriz olmuyor.
func DivideMoney(packPrice string, packSize Quantity) (Money, error) {
	price, err := ParseMoney(packPrice)
	if err != nil {
		return 0, err
	}
	if packSize <= 0 {
		return 0, ErrPackIncomplete()
	}
	// Bölen Quantity ölçeğinde (10⁻⁶); sadeleşmesi için numerator o ölçeğe
	// taşınıyor.
	const qScale = int64(1_000_000) // 10^QuantityScale
	numerator := int64(price) * qScale
	divisor := int64(packSize)
	// Yarıyı yukarı yuvarla, işareti koru.
	if numerator >= 0 {
		return Money((numerator + divisor/2) / divisor), nil
	}
	return Money((numerator - divisor/2) / divisor), nil
}

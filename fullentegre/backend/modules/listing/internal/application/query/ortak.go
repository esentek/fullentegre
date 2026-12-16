// ROL:     INBOUND PORT
//          Sorgu handler'larının paylaştığı küçük dönüşümler.
// KALIP:   -

package query

import (
	"strconv"
	"strings"

	"fullentegre/modules/listing/internal/domain"
)

// kVarsayilanSayfa ve kAzamiSayfa, sayfalama sınırları.
//
// SINIR VAR, çünkü satıcının binlerce ilanı olabiliyor ve tamamını tek
// yanıtta döndürmek ekranı açılmaz hâle getiriyor.
const (
	kVarsayilanSayfa = 50
	kAzamiSayfa      = 200
)

// pageSize, istenen sayfa boyunu sınırların içine çeker.
func pageSize(requested int) int {
	if requested <= 0 {
		return kVarsayilanSayfa
	}
	if requested > kAzamiSayfa {
		return kAzamiSayfa
	}
	return requested
}

// pageOffset, negatif kaydırmayı sıfıra çeker.
func pageOffset(requested int) int {
	if requested < 0 {
		return 0
	}
	return requested
}

// moneyText, para değerini metne çevirir. Boşsa boş metin.
//
// METİN OLARAK DÖNÜYOR, sayı olarak değil: JSON'da ondalık sayı
// yuvarlanıyor ve kuruş kayboluyor.
func moneyText(m *domain.Money) string {
	if m == nil {
		return ""
	}
	return m.String()
}

// quantityText, miktarı metne çevirir. Boşsa boş metin.
func quantityText(q *domain.Quantity) string {
	if q == nil {
		return ""
	}
	return q.String()
}

// stockAdedi, miktarı ADET olarak verir.
//
// Kanalların hepsi stoğu adet istiyor; ondalık stok diye bir şey yok.
// Miktar tipi ondalık taşıyor çünkü kalem defteri kilo ve metre de
// sayıyor, ama kanala giden sayı adet.
func stockAdedi(q *domain.Quantity) *int64 {
	if q == nil {
		return nil
	}
	n := int64(*q / domain.OneUnit)
	return &n
}

// trim, baştaki ve sondaki boşlukları atar.
func trim(s string) string { return strings.TrimSpace(s) }

// itoa, tam sayıyı metne çevirir.
func itoa(n int) string { return strconv.Itoa(n) }

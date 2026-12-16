// ROL:     INBOUND PORT
//          Kalem ve fiş listelerinin ortak sayfalama kuralları. Kalıp
//          order modülündeki list_packages_handler.go'dan geliyor; yeni bir
//          yol açılmıyor.
// KALIP:   -

package query

// DefaultPageSize, limit verilmediğinde uygulanan satır sayısı.
//
// Masaüstü 20/50/100 seçeneği sunuyor; 20 ilk açılış değeri. Tüm satırları
// tek istekte çekmek yasak: günde 500+ hareketi olan bir işletmede kalem
// listesi sayfa sayfa gelmek zorunda.
const DefaultPageSize = 20

// MaxPageSize, istemcinin isteyebileceği üst sınır. İstemci daha
// büyüğünü isterse buna kırpılıyor: yoksa "limit=100000" ile sayfalama
// baypas edilebiliyor.
const MaxPageSize = 100

// pageSize, istenen limiti sınırlar içine çeker.
func pageSize(requested int) int {
	switch {
	case requested <= 0:
		return DefaultPageSize
	case requested > MaxPageSize:
		return MaxPageSize
	default:
		return requested
	}
}

// pageOffset, eksi offset'i sıfıra çeker.
func pageOffset(requested int) int {
	if requested < 0 {
		return 0
	}
	return requested
}

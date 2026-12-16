// ROL:     DOMAIN
//          Hangi pazaryerinin ne zaman çekileceği kuralı (ADR-0047 §7).
// KALIP:   -

package domain

import "time"

// CategorySyncRun, bir pazaryerinin son çekim kaydı (ADR-0047 §3, §7).
//
// SON DENEME İLE SON BAŞARI AYRI TUTULUYOR: takvim kararı denemeye,
// "ağaç ne kadar bayat" sorusu başarıya bakıyor. Tek alan olsaydı sürekli
// düşen bir pazaryerinde ekran ağacın güncel olduğunu sanırdı.
type CategorySyncRun struct {
	Marketplace string

	LastAttemptAt time.Time
	LastSuccessAt time.Time

	CategoryCount int
	ChangeCount   int

	// Failure, son deneme başarısızsa sebebi; başarılıysa boş.
	Failure string
}

// Succeeded, son denemenin başarılı olup olmadığını söyler.
func (r CategorySyncRun) Succeeded() bool { return r.Failure == "" }

// CategorySyncWindow, bir pazaryerinin çekim takvimi.
type CategorySyncWindow struct {
	// Interval, iki çekim arasındaki en az süre.
	Interval time.Duration

	// NightOnly true ise çekim yalnız gece penceresinde yapılıyor.
	NightOnly bool
}

const (
	// DailyCategoryInterval, bütün pazaryerleri için: dördü de ağacı tek
	// ya da birkaç istekte veriyor (ADR-0047 §7).
	DailyCategoryInterval = 24 * time.Hour

	// NightWindowStart ve NightWindowEnd, gece penceresinin sınırları
	// (yerel saat).
	//
	// 02:00–06:00 SEÇİLDİ: sipariş senkronunun en sakin olduğu aralık.
	// Pencere dar tutulmadı; uygulama o saatlerde kapalıysa çekim bir
	// sonraki geceye kalıyor ve dar pencere o riski büyütüyordu.
	NightWindowStart = 2
	NightWindowEnd   = 6
)

// CategorySyncWindows, pazaryeri başına takvim.
//
// HEPSİ GECE ÇEKİLİYOR. Kategori ağacı gün içinde kullanılan bir veri:
// kullanıcı ürün eklerken ağaçta geziniyor ve eşleşmeye bakıyor. Çekim
// ağacı baştan yazdığı için gündüz koşan bir tur, kullanıcının elinin
// altındaki listeyi o sırada değiştiriyor. Gece penceresinde kimse
// ekranda değil.
//
// Aynı pencere pazaryerine de iyi geliyor: istek yoğunluğunun en düşük
// olduğu saatler ve hız sınırına takılma ihtimali en küçük orada.
//
// DÖRDÜ DE GÜNDE BİR. n11 bir dönem haftada bir çekiliyordu çünkü ağacı
// kategori kategori gezilerek çıkarılıyordu (ölçülen 668 çağrı). O
// varsayım yanlıştı: n11'in `GET /cdn/categories` ucu ağacın tamamını tek
// istekte veriyor. Çağrı maliyeti diğer üçüyle aynı olunca n11'i geri
// bırakmanın gerekçesi kalmadı (ADR-0047 §7).
var CategorySyncWindows = map[string]CategorySyncWindow{
	MarketplaceTrendyol:    {Interval: DailyCategoryInterval, NightOnly: true},
	MarketplaceHepsiburada: {Interval: DailyCategoryInterval, NightOnly: true},
	MarketplacePazarama:    {Interval: DailyCategoryInterval, NightOnly: true},
	MarketplaceN11:         {Interval: DailyCategoryInterval, NightOnly: true},
}

// CategorySyncWindowFor, pazaryerinin takvimini verir. Tanımsız pazaryeri
// günlük sayılıyor.
func CategorySyncWindowFor(marketplace string) CategorySyncWindow {
	if w, found := CategorySyncWindows[marketplace]; found {
		return w
	}
	// TANIMSIZ PAZARYERİ DE GECE: varsayılanın gündüz olması, takvime
	// eklenmeyi unutulan bir pazaryerinin kullanıcı ekrandayken ağacı
	// yeniden yazması demek olurdu.
	return CategorySyncWindow{Interval: DailyCategoryInterval, NightOnly: true}
}

// IsCategorySyncDue, pazaryerinin şu an çekilip çekilmeyeceğini söyler.
//
// lastAttempt SIFIRSA hiç denenmemiş demek ve çekim hemen yapılıyor —
// gece kuralı dahil. İlk kurulumda ağaçların geceyi beklemesi,
// kullanıcının eşleştirmeye hiç başlayamaması olurdu.
//
// SON DENEMEYE BAKILIYOR, son BAŞARIYA değil: sürekli düşen bir pazaryeri
// her turda yeniden denenirse hem ağ hem günlük boşa doluyor.
func IsCategorySyncDue(marketplace string, lastAttempt, now time.Time) bool {
	window := CategorySyncWindowFor(marketplace)

	if lastAttempt.IsZero() {
		return true
	}
	if now.Sub(lastAttempt) < window.Interval {
		return false
	}
	if window.NightOnly && !IsNightWindow(now) {
		return false
	}
	return true
}

// IsNightWindow, verilen anın gece penceresinde olup olmadığını söyler.
func IsNightWindow(at time.Time) bool {
	hour := at.Hour()
	return hour >= NightWindowStart && hour < NightWindowEnd
}

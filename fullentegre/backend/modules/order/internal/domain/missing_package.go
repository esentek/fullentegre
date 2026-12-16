// ROL:     DOMAIN
//          Kaybolan paketin iptal sayılma kuralı. Pazaryeri listelerinden
//          düşen paketin ne zaman kapatılacağına burası karar verir.
// KALIP:   -

package domain

import "time"

// MissingGracePeriod, bir paketin listelerden kaybolduktan sonra iptal
// sayılması için geçmesi gereken süre.
//
// NİÇİN HEMEN İPTAL EDİLMİYOR: pazaryerleri paketi geçici olarak bütün
// listelerden birden düşürebiliyor. Hepsiburada'da süresi dolan paket
// hem /orders hem /packages listesinden bir süreliğine kayboluyor. Süre
// tanınmazsa gerçek sipariş yanlışlıkla iptal edilir — bu, kaybolan
// siparişten daha kötü bir hata, çünkü kullanıcı hazırladığı paketi
// panelde bulamaz.
//
// NİÇİN TEK SABİT: pazaryerine göre ayrışması için bugün bir kanıt yok.
// Ayrışması gerekirse yetenek beyanına taşınır; beyanın yeri hazır.
const MissingGracePeriod = 3 * time.Minute

// MissingState, bir paketin kayıp adaylığının hangi aşamada olduğu.
type MissingState int

const (
	// NotMissing, paket son turda görüldü.
	NotMissing MissingState = iota
	// MissingCandidate, paket görünmüyor ama bekleme süresi dolmadı.
	MissingCandidate
	// MissingConfirmed, bekleme süresi doldu; paket iptal sayılır.
	MissingConfirmed
)

// MissingStage, paketin kayıp adaylığının aşamasını söyler.
//
// firstMissingAt: paketin ilk kez görünmediği an. Sıfırsa paket daha önce hiç
// kaybolmamış demektir.
//
// Zaman DIŞARIDAN veriliyor: domain saat okumaz, karar test edilebilir
// kalır.
func MissingStage(firstMissingAt, now time.Time) MissingState {
	if firstMissingAt.IsZero() {
		return NotMissing
	}
	if now.Sub(firstMissingAt) < MissingGracePeriod {
		return MissingCandidate
	}
	return MissingConfirmed
}

// CanBeMissing, paketin kayıp tespitine girip giremeyeceğini söyler.
//
// Yalnız AÇIK paketler aday olur: zaten kapanmış paketin listelerde
// görünmemesi normaldir, kapalı uçlar her şeyi döndürmüyor.
func (s LocalStatus) CanBeMissing() bool {
	return s.Open()
}

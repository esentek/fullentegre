// ROL:     DOMAIN
//          Kaybolan paketin iptal sayılma kuralı. Pazaryeri listelerinden
//          düşen paketin ne zaman kapatılacağına burası karar verir.
// KALIP:   -

package domain

import "time"

// KayipBeklemeSuresi, bir paketin listelerden kaybolduktan sonra iptal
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
const KayipBeklemeSuresi = 3 * time.Minute

// KayipDurumu, bir paketin kayıp adaylığının hangi aşamada olduğu.
type KayipDurumu int

const (
	// KayipDegil, paket son turda görüldü.
	KayipDegil KayipDurumu = iota
	// KayipAdayi, paket görünmüyor ama bekleme süresi dolmadı.
	KayipAdayi
	// KayipKesin, bekleme süresi doldu; paket iptal sayılır.
	KayipKesin
)

// KayipAsamasi, paketin kayıp adaylığının aşamasını söyler.
//
// ilkKayip: paketin ilk kez görünmediği an. Sıfırsa paket daha önce hiç
// kaybolmamış demektir.
//
// Zaman DIŞARIDAN veriliyor: domain saat okumaz, karar test edilebilir
// kalır.
func KayipAsamasi(ilkKayip, now time.Time) KayipDurumu {
	if ilkKayip.IsZero() {
		return KayipDegil
	}
	if now.Sub(ilkKayip) < KayipBeklemeSuresi {
		return KayipAdayi
	}
	return KayipKesin
}

// KayipSayilabilir, paketin kayıp tespitine girip giremeyeceğini söyler.
//
// Yalnız AÇIK paketler aday olur: zaten kapanmış paketin listelerde
// görünmemesi normaldir, kapalı uçlar her şeyi döndürmüyor.
func (s LocalStatus) KayipSayilabilir() bool {
	return s.Open()
}

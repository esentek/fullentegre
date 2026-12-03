// ROL:     DOMAIN
//          LocalStatus value object. Paketin BİZİM defterimizdeki durumu.
//          Pazaryerinin kendi durumundan ayrıdır ve onunla yan yana yaşar
//          (00-domain-vision §9 madde 5).
// KALIP:   -

package domain

// LocalStatus, paketin bizdeki durumu. Sipariş panelinin sekmelerini bu
// sürüyor.
//
// Pazaryerinin durumuyla karıştırılmamalı. İkisi ayrı soruya cevap veriyor:
//
//	lokal durum       "BENIM DEPOM ne yapti?"
//	pazaryeri durumu  "Pazaryeri ne saniyor?"
//
// Pazaryeri siparişi kendiliğinden paketlemiş olabilir; ürün hâlâ raftadır.
// Bu yüzden pazaryerinden gelen hiçbir sipariş doğrudan StatusReadyToShip
// olmaz — oraya yalnız kullanıcı "Paketi Hazırla" dediğinde geçilir.
type LocalStatus string

const (
	StatusNew         LocalStatus = "new"           // yeni — henüz hazırlanmadı
	StatusReadyToShip LocalStatus = "ready_to_ship" // gönderime hazır — YALNIZ elle
	StatusInTransit   LocalStatus = "in_transit"    // kargoda
	StatusDelivered   LocalStatus = "delivered"     // teslim edildi
	StatusCancelled   LocalStatus = "cancelled"     // iptal
	StatusReturned    LocalStatus = "returned"      // iade
)

// AllStatuses, panelin sekme sırası. Gösterim sırası burada tanımlı; arayüz
// kendi listesini tutmuyor.
var AllStatuses = []LocalStatus{
	StatusNew, StatusReadyToShip, StatusInTransit,
	StatusDelivered, StatusCancelled, StatusReturned,
}

// PendingShipmentStatuses, gönderilmeyi bekleyen lokal durumlar.
//
// Panelin pazaryeri sütunu ve sağ üst sayacı bunları sayıyor: ikisi de
// "ne kadar işim kaldı" sorusuna cevap veriyor, "bu sekmede kaç satır var"
// sorusuna değil. Liste tek yerde kuruluyor ki iki sayaç ayrışmasın.
func PendingShipmentStatuses() []LocalStatus {
	out := make([]LocalStatus, 0, len(AllStatuses))
	for _, s := range AllStatuses {
		if s.PendingShipment() {
			out = append(out, s)
		}
	}
	return out
}

// Valid, durumun tanımlı durumlardan biri olup olmadığını söyler.
func (s LocalStatus) Valid() bool {
	switch s {
	case StatusNew, StatusReadyToShip, StatusInTransit,
		StatusDelivered, StatusCancelled, StatusReturned:
		return true
	}
	return false
}

// Open, paketin durumunun daha değişip değişemeyeceğini söyler. Açık paket
// senkron turunda sorulmaya devam eder (ADR-0023).
//
// Kargoda olan paket AÇIK sayılıyor: teslim de olabilir, geri de dönebilir.
func (s LocalStatus) Open() bool {
	return s == StatusNew || s == StatusReadyToShip || s == StatusInTransit
}

// PendingShipment, paketin henüz kargoya verilmemiş olup olmadığını söyler.
// Panelin "gönderilmeyi bekleyen" sayacı bunu sayıyor.
func (s LocalStatus) PendingShipment() bool {
	return s == StatusNew || s == StatusReadyToShip
}

func (s LocalStatus) String() string { return string(s) }

// CanTransitionTo, bir durumdan diğerine geçilip geçilemeyeceğini söyler.
//
// İki tür geçiş var:
//
//   - ELLE: new <-> ready_to_ship. Kullanıcı hazırlar ve bozar; iki yön de
//     serbest.
//   - SENKRONLA: pazaryeri ne bildirirse o. Kargoya verilmiş bir paket
//     hazırlanmamış görünemez, bu yüzden geri dönüş yok.
//
// Kapalı durumlardan (teslim, iptal, iade) çıkış yok: bir paket teslim
// edildikten sonra yeniden hazırlanmaz; iade ayrı bir süreçtir.
func (s LocalStatus) CanTransitionTo(target LocalStatus) bool {
	if !s.Valid() || !target.Valid() {
		return false
	}
	if s == target {
		return true // aynı durum yeniden yazılabilir (senkron tekrarı zararsız)
	}

	switch s {
	case StatusNew:
		return target != StatusNew
	case StatusReadyToShip:
		return true // bozulabilir (new) ya da ileri gidebilir
	case StatusInTransit:
		// Kargodaki paket hazırlığa geri dönmez; yalnız kapanabilir.
		return target == StatusDelivered ||
			target == StatusCancelled ||
			target == StatusReturned
	case StatusDelivered:
		// Teslim edilen paket yalnız iade edilebilir.
		return target == StatusReturned
	case StatusCancelled, StatusReturned:
		return false
	}
	return false
}

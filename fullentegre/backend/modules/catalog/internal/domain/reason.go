// ROL:     DOMAIN
//          MovementReason value object. Fire ve çıkışın sebebi.
// KALIP:   Value Object (DDD)

package domain

import "strings"

// MovementReason, bir çıkış ya da fire hareketinin sebebi.
//
// Liste KAPALI, sonunda "diğer" var ve yanında serbest not. İki tarafı da
// gerekçeli:
//
//   - Tamamen açık liste olmaz: fire analizi "en çok hangi sebepten fire
//     veriyoruz" sorusuna cevap vermek zorunda. Serbest metinde aynı sebep
//     beş yazımla girilir ve gruplanamaz.
//   - Tamamen kapalı liste de olmaz: listede olmayan bir sebep kaydı
//     engellerse kullanıcı rastgele bir sebep seçer ve veri sessizce yanlış
//     olur.
type MovementReason string

const (
	// Fire sebepleri.
	ReasonTorn         MovementReason = "torn"          // yırtık
	ReasonDefective    MovementReason = "defective"     // bozuk
	ReasonMachineFault MovementReason = "machine_fault" // makine hatası
	ReasonExpired      MovementReason = "expired"       // son kullanma

	// Çıkış sebepleri.
	ReasonSample      MovementReason = "sample"       // numune
	ReasonInternalUse MovementReason = "internal_use" // iç kullanım
	ReasonDamaged     MovementReason = "damaged"      // hasar
	// ReasonSale, elle girilen satış çıkışı.
	//
	// Siparişten doğan satış ayrı bir HAREKET TÜRÜ (KindSale) ve elle
	// girilmiyor. Bu sebep, pazaryeri dışında yapılan satış için: toptan
	// gönderi, elden satış. Fiş türü yine çıkış fişi.
	ReasonSale MovementReason = "sale" // satış

	// Her iki listede var; serbest not zorunlu.
	ReasonOther MovementReason = "other" // diğer
)

// ScrapReasons, fire fişinde sorulan sebepler. Gösterim sırası burada.
var ScrapReasons = []MovementReason{
	ReasonTorn, ReasonDefective, ReasonMachineFault, ReasonExpired, ReasonOther,
}

// IssueReasons, çıkış fişinde sorulan sebepler.
var IssueReasons = []MovementReason{
	ReasonSale, ReasonSample, ReasonInternalUse, ReasonDamaged, ReasonOther,
}

// ReasonsFor, bir fiş türünün sebep listesini döndürür.
//
// Mal girişi ve sayımda sebep sorulmuyor: fişin türü sebebin kendisi.
func ReasonsFor(kind DocumentKind) []MovementReason {
	switch kind {
	case DocumentScrap:
		return ScrapReasons
	case DocumentIssue:
		return IssueReasons
	default:
		return nil
	}
}

// ValidateReason, verilen sebebin fiş türüne uyup uymadığını ve "diğer"
// notunun yazılıp yazılmadığını sınar.
func ValidateReason(kind DocumentKind, reason MovementReason, note string) error {
	allowed := ReasonsFor(kind)
	if len(allowed) == 0 {
		// Bu tür sebep istemiyor; verilmişse de yok sayılıyor, hata değil.
		return nil
	}
	if reason == "" {
		return ErrReasonInvalid("", kind.Turkish())
	}
	found := false
	for _, r := range allowed {
		if r == reason {
			found = true
			break
		}
	}
	if !found {
		return ErrReasonInvalid(string(reason), kind.Turkish())
	}
	if reason == ReasonOther && strings.TrimSpace(note) == "" {
		return ErrReasonNoteRequired()
	}
	return nil
}

// ScrapReason, sebebin FİRE listesine ait olup olmadığını söyler.
//
// Tek kalemlik stok çıkışı ekranı buna bakarak fiş türünü seçiyor: fire
// sebebi seçilmişse FİRE fişi, değilse çıkış fişi yazılıyor.
//
// NEDEN AYRI FİŞ: fire analizi fire fişlerini kendi sebepleriyle grupluyor.
// Fire'ı çıkış fişine yazmak o analizi kör ederdi.
//
// ReasonOther İKİ listede de var ve burada FİRE SAYILMIYOR: "diğer" tek
// başına fire olduğunu söylemiyor, kullanıcının hangi ekrandan geldiğini
// söylüyor ve o bilgi fiş türünden okunuyor.
func (r MovementReason) ScrapReason() bool {
	switch r {
	case ReasonTorn, ReasonDefective, ReasonMachineFault, ReasonExpired:
		return true
	default:
		return false
	}
}

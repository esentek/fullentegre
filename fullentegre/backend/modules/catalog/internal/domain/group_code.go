// ROL:     DOMAIN
//          Varyant grup kodunun üretimi (change 19).
// KALIP:   Value Object (DDD)

package domain

import "strings"

// GroupCodeLength, grup kodunun uzunluğu.
//
// ON KARAKTER çünkü en dar kanal sınırı bu. Diğer kanallar kırk karaktere
// kadar kabul ediyor ama hepsine aynı kodu göndermek istiyoruz: iki ayrı
// kod üretmek, hangi kartın hangisi olduğunu takip etmek demek olurdu.
const GroupCodeLength = 10

// groupCodeAlphabet, kodda kullanılan karakterler.
//
// KARIŞAN HARFLER YOK: I, O, l, 0, 1 dışarıda. Kod ekranda görünüyor ve
// kullanıcı pazaryeri panelinde arayabiliyor; "0 mı O mu" sorusu orada
// zaman kaybettiriyor.
//
// Küçük harf de yok: bir kanal kodları büyük harfe çeviriyor ve çevrilmiş
// kod ile bizdeki kod ayrışırdı.
const groupCodeAlphabet = "23456789ABCDEFGHJKMNPQRSTUVWXYZ"

// GenerateGroupCode, verilen tohumdan grup kodu üretir.
//
// GRUP KODU KANALDA ÜRÜN KARTININ KİMLİĞİ. Aynı kodu taşıyan varyantlar
// tek kartta toplanıyor.
//
// KULLANICININ YAZDIĞI KODDAN KESİLMİYOR. Daha önce kullanılan sistem
// uzun bir model kodunu ilk on karaktere kesiyordu; ilk on karakteri aynı
// olan iki ayrı ürün kanalda TEK KARTTA BİRLEŞİYORDU. Müşteri tek kart
// görüyor, içinde birbiriyle ilgisiz iki ürün seçenek olarak duruyor.
//
// Tohum ürünün kimliği: kimlik zaten tekil ve değişmiyor. Kod ondan
// türetildiği için iki ürün aynı kodu alamıyor.
//
// BİR KEZ ÜRETİLİR VE DEĞİŞMEZ. Değişirse kanal kartı bölünür ve eski
// karttaki yorumlar, puanlar, arama sıralaması kopar. Bu yüzden ürün
// güncellenirken yeniden üretilmiyor.
func GenerateGroupCode(seed string) string {
	cleaned := strings.TrimSpace(seed)
	if cleaned == "" {
		return ""
	}

	// FNV-1a: dağılımı iyi, bağımlılık istemiyor, aynı tohuma hep aynı
	// kodu veriyor. Şifreleme amacı yok — gizlenecek bir şey taşımıyor,
	// yalnız çakışmaması gerekiyor.
	const (
		offset64 uint64 = 14695981039346656037
		prime64  uint64 = 1099511628211
	)
	hash := offset64
	for i := 0; i < len(cleaned); i++ {
		hash ^= uint64(cleaned[i])
		hash *= prime64
	}

	base := uint64(len(groupCodeAlphabet))
	out := make([]byte, GroupCodeLength)
	for i := GroupCodeLength - 1; i >= 0; i-- {
		out[i] = groupCodeAlphabet[hash%base]
		hash /= base
		if hash == 0 {
			// Tohum kısa kaldıysa kalan haneler alfabenin ilk harfiyle
			// dolduruluyor; uzunluk sabit olmak zorunda.
			for j := i - 1; j >= 0; j-- {
				out[j] = groupCodeAlphabet[0]
			}
			break
		}
	}
	return string(out)
}

// IsValidGroupCode, kodun kanala gönderilebilir olup olmadığını söyler.
func IsValidGroupCode(code string) bool {
	if len(code) == 0 || len(code) > GroupCodeLength {
		return false
	}
	for i := 0; i < len(code); i++ {
		if !strings.ContainsRune(groupCodeAlphabet, rune(code[i])) {
			return false
		}
	}
	return true
}

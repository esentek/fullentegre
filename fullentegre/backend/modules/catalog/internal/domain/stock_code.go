// ROL:     DOMAIN
//          Otomatik stok kodunun biçimi.
// KALIP:   -

package domain

import (
	"fmt"
	"strconv"
	"strings"
)

// AutoStockCodePrefix, kullanıcı stok kodu yazmadığında üretilen kodun
// öneki. "AK" = ana kalem.
//
// Ön ek VAR çünkü kodu gören kişinin bunun elle yazılmadığını anlaması
// gerekiyor: elle yazılmış kodlar tedarikçinin ya da pazaryerinin kodu ve
// onlarla karışmamalı.
const AutoStockCodePrefix = "AK"

// autoStockCodeDigits, sıra numarasının kaç haneye tamamlanacağı.
//
// Sabit hane VAR çünkü kodlar listede metin olarak sıralanıyor: dolgusuz
// yazılsaydı "AK-10" ile "AK-9" arasında sıralama yanlış çıkardı.
const autoStockCodeDigits = 6

// FormatAutoStockCode, sıra numarasından stok kodu üretir.
//
//	1    -> AK-000001
//	4821 -> AK-004821
//
// Sıra numarası satıcı İÇİNDE artıyor: kodun tekilliği satıcı başına
// (ADR-0036). İki satıcının AK-000001'i olabiliyor ve olmalı.
func FormatAutoStockCode(sequence int64) string {
	return fmt.Sprintf("%s-%0*d", AutoStockCodePrefix, autoStockCodeDigits, sequence)
}

// ParseAutoStockCode, üretilmiş bir koddan sıra numarasını çıkarır.
//
// İkinci dönüş değeri false ise kod bu biçimde değil: elle yazılmış bir
// kod ya da başka bir şey. Sonraki numarayı bulurken elle yazılmış kodlar
// sayılmamak zorunda, yoksa "AK-ZZZ" gibi bir kod sayacı bozar.
func ParseAutoStockCode(code string) (int64, bool) {
	code = strings.ToUpper(strings.TrimSpace(code))
	prefix := AutoStockCodePrefix + "-"
	if !strings.HasPrefix(code, prefix) {
		return 0, false
	}
	remaining := code[len(prefix):]
	if len(remaining) != autoStockCodeDigits {
		return 0, false
	}
	sequence, err := strconv.ParseInt(remaining, 10, 64)
	if err != nil || sequence <= 0 {
		return 0, false
	}
	return sequence, true
}

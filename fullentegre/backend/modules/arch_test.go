// ROL:     COMPOSITION
//          Mimari kuralı gerçek ağaç üzerinde koşturur. Kuralın kendisi
//          pkg/archcheck içinde; burası yalnız onu modules/ ağacına uygular.
// KALIP:   -

package modules_test

import (
	"testing"

	"fullentegre/pkg/archcheck"
)

// TestKatmanKurallari, modules/ ağacındaki her dosyanın katman kurallarına
// uyduğunu doğrular (ADR-0004, ADR-0005, ADR-0006).
//
// Bu test ağaçta ne varsa onu denetler. Modül klasörü henüz açılmamışsa
// taranan dosya sayısı sıfır olur ve test boş geçer — bu yüzden sayı log'a
// yazılıyor, boş geçtiği görünür olsun diye. Kuralın kendisinin çalıştığı
// pkg/archcheck testlerinde kanıtlanıyor.
func TestKatmanKurallari(t *testing.T) {
	res, err := archcheck.ScanDir(".")
	if err != nil {
		t.Fatalf("modules/ ağacı taranamadı: %v", err)
	}

	t.Logf("%d dosya tarandı", res.ScannedFiles)

	for _, v := range res.Violations {
		t.Errorf("mimari kural ihlali — %s", v)
	}
}

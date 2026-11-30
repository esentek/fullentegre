// ROL:     DRIVEN ADAPTER
//          check.go'daki kuralı dosya sistemine bağlar: ağacı gezer,
//          her .go dosyasının import listesini çıkarır, kurala verir.
// KALIP:   -

package archcheck

import (
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
)

// Result, bir tarama turunun sonucudur.
type Result struct {
	// ScannedFiles, okunan .go dosyası sayısı. Sıfır olması tarama yapılmadığı
	// anlamına gelir — testin boş geçtiğini görünür kılar.
	ScannedFiles int
	// Violations, bulunan bütün ihlaller.
	Violations []Violation
}

// ImportsOf, tek bir Go dosyasının import yollarını döndürür.
//
// go/parser yalnız ayrıştırma yapar, tip çözümlemesi yapmaz. Bu kasıtlı:
// yarım yazılmış ya da derlenmeyen bir dosya da okunabiliyor. İskelet
// aşamasında bu gerekli.
func ImportsOf(path string) ([]string, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
	if err != nil {
		return nil, fmt.Errorf("%s ayrıştırılamadı: %w", path, err)
	}

	out := make([]string, 0, len(file.Imports))
	for _, spec := range file.Imports {
		p, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return nil, fmt.Errorf("%s: import yolu okunamadı (%s): %w",
				path, spec.Path.Value, err)
		}
		out = append(out, p)
	}
	return out, nil
}

// ScanDir, verilen klasörü özyinelemeli gezip bütün .go dosyalarını denetler.
//
// Atlananlar: test dosyaları (_test.go), `testdata` klasörleri ve nokta ile
// başlayan klasörler. Test dosyaları atlanıyor çünkü bir domain testinin
// yardımcı kütüphane kullanması kural ihlali değil.
//
// Klasör yoksa hata değil: boş sonuç döner. Henüz modül açılmamış olabilir.
func ScanDir(root string) (Result, error) {
	var res Result

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			name := d.Name()
			if name == "testdata" || (strings.HasPrefix(name, ".") && name != "." && name != "..") {
				return fs.SkipDir
			}
			return nil
		}

		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}

		imports, err := ImportsOf(path)
		if err != nil {
			return err
		}

		res.ScannedFiles++
		res.Violations = append(res.Violations, Check(path, imports)...)
		return nil
	})

	if err != nil {
		// Klasör hiç yoksa bu bir ihlal değil; henüz açılmamış demektir.
		if errors.Is(err, fs.ErrNotExist) {
			return Result{}, nil
		}
		return res, err
	}

	return res, nil
}

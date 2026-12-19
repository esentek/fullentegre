// ROL:     DOMAIN
//          Mimari kuralların kendisi. Dosya sistemine, derleyiciye ya da
//          test çatısına bağlı değil; verilen girdiyi kurala vurup ihlal
//          listesi döndürür.
// KALIP:   -

package archcheck

import (
	"fmt"
	"strings"
)

// ModulePrefix, projenin kendi import önekidir (go.mod'daki modül adı).
// Bu önekle başlayan import proje içidir, üçüncü parti değildir.
const ModulePrefix = "fullentegre"

// Layer, bir dosyanın hangi katmanda yaşadığını söyler.
type Layer string

const (
	LayerUnknown        Layer = ""
	LayerDomain         Layer = "domain"
	LayerApplication    Layer = "application"
	LayerAPI            Layer = "api"
	LayerInfrastructure Layer = "infrastructure"
)

// forbiddenInApplication, application/ katmanının import etmesi yasak olan
// üçüncü parti kütüphanelerdir (ADR-0005, ADR-0006).
//
// Liste tam import yolu değil, önek olarak eşleşir: "github.com/jackc/pgx"
// hem pgx/v5 hem pgx/v5/pgxpool'u yakalar.
var forbiddenInApplication = []string{
	"github.com/jackc/pgx",
	"github.com/gofiber/fiber",
	"go.uber.org/zap",
	"github.com/sony/gobreaker",
	"github.com/hashicorp/go-retryablehttp",
	"github.com/go-playground/validator",
	"github.com/prometheus/client_golang",
	"github.com/golang-migrate/migrate",
	"github.com/spf13/viper",
}

// Violation, tek bir kural ihlalidir.
type Violation struct {
	// File, ihlalin bulunduğu dosyanın yolu.
	File string
	// Import, kurala takılan import yolu.
	Import string
	// Reason, insanın okuyacağı gerekçe.
	Reason string
}

func (v Violation) String() string {
	return fmt.Sprintf("%s: %q — %s", v.File, v.Import, v.Reason)
}

// LayerOf, dosya yolundan katmanı çıkarır.
//
// Katman, yolda geçen "internal/<katman>/" parçasından okunur. Bu yüzden
// yol ayırıcısı ister "/" ister "\" olsun fark etmez.
func LayerOf(path string) Layer {
	// İKİ AYIRICI DA ELLE ÇEVRİLİYOR, filepath.ToSlash YETMİYOR.
	//
	// ToSlash yalnız ÇALIŞTIĞI işletim sisteminin ayırıcısını
	// çeviriyor. Windows'ta `\` ayırıcı ve çevriliyor; Linux'ta
	// dosya adının sıradan bir harfi ve olduğu gibi kalıyor. Yaşanmış
	// hata: Windows biçimindeki yol yerelde (Windows) doğru katmanı
	// buluyor, GitHub'daki CI'da (Linux) tek parça kalıp "katman yok"
	// dönüyordu — test yalnız orada, her yüklemede düşüyordu.
	parts := strings.Split(strings.ReplaceAll(path, `\`, "/"), "/")
	for i, p := range parts {
		if p != "internal" || i+1 >= len(parts) {
			continue
		}
		switch Layer(parts[i+1]) {
		case LayerDomain:
			return LayerDomain
		case LayerApplication:
			return LayerApplication
		case LayerAPI:
			return LayerAPI
		case LayerInfrastructure:
			return LayerInfrastructure
		}
	}
	return LayerUnknown
}

// IsThirdParty, import yolunun üçüncü parti olup olmadığını söyler.
//
// Ayrım, yolun ilk parçasına bakar: nokta içeriyorsa alan adıdır, yani dış
// bağımlılıktır (github.com/..., go.uber.org/...). Nokta yoksa standart
// kütüphanedir (fmt, net/http, crypto/aes). Projenin kendi öneki de üçüncü
// parti sayılmaz.
//
// Bu ayrım Go'nun kendi kuralıdır: modül yolunun ilk parçası, standart
// kütüphane olmadığı sürece nokta içermek zorundadır.
func IsThirdParty(importPath string) bool {
	if importPath == ModulePrefix || strings.HasPrefix(importPath, ModulePrefix+"/") {
		return false
	}
	first := importPath
	if i := strings.Index(importPath, "/"); i >= 0 {
		first = importPath[:i]
	}
	return strings.Contains(first, ".")
}

// layerOfImport, proje içi bir import yolunun hangi katmana ait olduğunu
// söyler. Proje dışı import için LayerUnknown döner.
func layerOfImport(importPath string) Layer {
	if !strings.HasPrefix(importPath, ModulePrefix+"/") {
		return LayerUnknown
	}
	return LayerOf(importPath)
}

// Check, tek bir dosyanın import listesini kurallara vurur.
//
// Kurallar (ADR-0005, ADR-0006):
//
//	domain/          üçüncü parti import edemez
//	domain/          application/ · api/ · infrastructure/ import edemez
//	application/     belirli üçüncü parti kütüphaneleri import edemez
//	application/     api/ · infrastructure/ import edemez
//	api/             infrastructure/ import edemez (veriye application/
//	                 port'ları üzerinden ulaşır)
//	infrastructure/  api/ import edemez (bağımlılık içe doğrudur)
//
// Katmanı tanınmayan dosya (pkg/ altındaki altyapı, cmd/ içindeki
// composition root) denetlenmez; oralarda kısıt yok.
func Check(path string, imports []string) []Violation {
	layer := LayerOf(path)
	if layer == LayerUnknown {
		return nil
	}

	var out []Violation
	for _, imp := range imports {
		if v, bad := checkOne(layer, path, imp); bad {
			out = append(out, v)
		}
	}
	return out
}

func checkOne(layer Layer, path, imp string) (Violation, bool) {
	third := IsThirdParty(imp)
	target := layerOfImport(imp)

	switch layer {
	case LayerDomain:
		if third {
			return Violation{
				File:   path,
				Import: imp,
				Reason: "domain/ üçüncü parti kütüphane import edemez (ADR-0005)",
			}, true
		}
		switch target {
		case LayerApplication, LayerAPI, LayerInfrastructure:
			return Violation{
				File:   path,
				Import: imp,
				Reason: "domain/ dışa doğru import edemez; bağımlılık içe doğrudur (ADR-0005)",
			}, true
		}

	case LayerApplication:
		if third {
			for _, f := range forbiddenInApplication {
				if strings.HasPrefix(imp, f) {
					return Violation{
						File:   path,
						Import: imp,
						Reason: "application/ altyapı kütüphanesi import edemez; bu iş infrastructure/'a ait (ADR-0006)",
					}, true
				}
			}
		}
		switch target {
		case LayerAPI, LayerInfrastructure:
			return Violation{
				File:   path,
				Import: imp,
				Reason: "application/ api/ ya da infrastructure/ import edemez; arayüzü onlar karşılar (ADR-0006)",
			}, true
		}

	case LayerAPI:
		if target == LayerInfrastructure {
			return Violation{
				File:   path,
				Import: imp,
				Reason: "api/ infrastructure/ import edemez; veriye application/ port'ları üzerinden ulaşır (ADR-0006)",
			}, true
		}

	case LayerInfrastructure:
		if target == LayerAPI {
			return Violation{
				File:   path,
				Import: imp,
				Reason: "infrastructure/ api/ import edemez; bağımlılık içe doğrudur (ADR-0005)",
			}, true
		}
	}

	return Violation{}, false
}

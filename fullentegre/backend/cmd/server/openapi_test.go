// ROL:     COMPOSITION
//          openapi.yaml ile kodun kayıtlı rota listesinin aynı olduğunu
//          doğrular (ADR-0035 uyum testi). Elle yazılan bir sözleşmenin en
//          büyük riski kodla ayrışması; bu test o ayrışmayı derleme/test
//          aşamasında yakalıyor.
//
//          Veritabanı gerekmiyor: rota tablosunu kurmak veriye dokunmadığı
//          için modüller havuzsuz (nil) kurulabiliyor.
// KALIP:   -

package main

import (
	"go.uber.org/zap"

	"bufio"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"

	"fullentegre/modules/identity"

	"fullentegre/pkg/httpclient"
	"fullentegre/pkg/token"
)

// openapiPath, sözleşme dosyasının bu test dosyasına göre konumu.
const openapiPath = "../../openapi.yaml"

// newTestApp, gerçek açılışla aynı rota kaydını yapan bir Fiber uygulaması
// kurar. run() ile aynı newModuleSet + registerRoutes çağrılarını kullanıyor;
// böylece rota listesi kopyalanmıyor ve ayrışamıyor.
func newTestApp(t *testing.T) *fiber.App {
	t.Helper()

	tokenMgr, err := token.NewManager("test-secret-anahtari-en-az-otuz-iki-bayt-uzunlukta", time.Minute, time.Hour)
	if err != nil {
		t.Fatalf("jeton yöneticisi kurulamadı: %v", err)
	}

	// AES-256 için 32 bayt; içeriği önemsiz, şifreleme çalıştırılmıyor.
	encKey := make([]byte, 32)

	// Rota tablosu kurulurken dış istek atılmıyor; istemci yalnız
	// bağımlılığı karşılamak için var.
	outbound := httpclient.New(httpclient.Options{})

	mods, err := newModuleSet(nil, tokenMgr, encKey, outbound, zap.NewNop())
	if err != nil {
		t.Fatalf("modüller kurulamadı: %v", err)
	}

	app := fiber.New()
	mods.registerRoutes(app.Group("/api/v1"))
	return app
}

// endpoint, tek bir HTTP ucu: yöntem + yol.
type endpoint struct {
	method string
	path   string
}

func (u endpoint) String() string { return u.method + " " + u.path }

// normalizePath, iki kaynağın yol yazımını aynı biçime getirir:
//
//	openapi.yaml  /api/v1/users/{id}
//	Fiber         /api/v1/users/:id
//
// Ayrıca sondaki eğik çizgi atılıyor: Fiber StrictRouting kapalı olduğu için
// /users ile /users/ aynı uca gidiyor, dolayısıyla ayrım anlamsız.
func normalizePath(path string) string {
	path = regexp.MustCompile(`\{([^}]+)\}`).ReplaceAllString(path, ":$1")
	if len(path) > 1 {
		path = strings.TrimSuffix(path, "/")
	}
	return path
}

// collectCodeEndpoints, Fiber'ın gerçekten kayıtlı rota listesini döndürür.
//
// GetRoutes(true): true, middleware kayıtlarını (Use ile eklenen bekçiler)
// listeden çıkarıyor. Onlar uç değil; ayrıca Use her yöntem için ayrı kayıt
// açtığı için filtrelenmezse tek bir bekçi beş uç gibi görünür.
//
// Ayrıca ayıklananlar:
//   - HEAD: Fiber her GET için otomatik ekliyor, sözleşmede yazılmaz.
//   - /api/v1 dışındaki her şey (sağlık uçları gibi; onlar ADR-0027'ye ait).
func collectCodeEndpoints(app *fiber.App) map[string]endpoint {
	out := make(map[string]endpoint)

	for _, r := range app.GetRoutes(true) {
		if r.Method == fiber.MethodHead {
			continue
		}
		if !strings.HasPrefix(r.Path, "/api/v1/") {
			continue
		}
		u := endpoint{method: r.Method, path: normalizePath(r.Path)}
		out[u.String()] = u
	}
	return out
}

var (
	pathLine   = regexp.MustCompile(`^  (/\S*?):\s*$`)
	methodLine = regexp.MustCompile(`^    (get|post|put|patch|delete|head|options):\s*$`)
)

// collectContractEndpoints, openapi.yaml içindeki path + yöntem çiftlerini döndürür.
//
// Tam bir YAML ayrıştırıcısı kullanılmıyor: dosya bizim ve biçimi düzenli,
// iki satır deseni yeterli. Böylece yalnız bu test için bir kütüphane
// bağımlılığı eklenmiyor (ADR-0035 "dış araç yok" maddesi).
func collectContractEndpoints(t *testing.T) map[string]endpoint {
	t.Helper()

	f, err := os.Open(openapiPath)
	if err != nil {
		t.Fatalf("%s açılamadı: %v", openapiPath, err)
	}
	defer func() { _ = f.Close() }()

	out := make(map[string]endpoint)
	var currentPath string

	s := bufio.NewScanner(f)
	for s.Scan() {
		line := s.Text()

		if m := pathLine.FindStringSubmatch(line); m != nil {
			currentPath = m[1]
			continue
		}
		// Girintisi 2 olan ve yol olmayan bir anahtar geldiyse paths bölümünden
		// çıkmış olabiliriz; path'i boşalt ki yöntem yanlış yola bağlanmasın.
		if strings.HasPrefix(line, "  ") && !strings.HasPrefix(line, "    ") &&
			strings.TrimSpace(line) != "" && !strings.HasPrefix(strings.TrimSpace(line), "/") {
			currentPath = ""
			continue
		}
		if currentPath == "" {
			continue
		}
		if m := methodLine.FindStringSubmatch(line); m != nil {
			u := endpoint{method: strings.ToUpper(m[1]), path: normalizePath(currentPath)}
			out[u.String()] = u
		}
	}
	if err := s.Err(); err != nil {
		t.Fatalf("%s okunamadı: %v", openapiPath, err)
	}
	return out
}

// findMissing, a'da olup b'de olmayan uçları sıralı biçimde döndürür.
func findMissing(a, b map[string]endpoint) []string {
	var out []string
	for k := range a {
		if _, ok := b[k]; !ok {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

// Senaryo: kodda kayıtlı her uç openapi.yaml'da yazılı olmalı ve tersi de
// doğru olmalı (ADR-0035).
//
// Bu test yoktu ve DELETE /business-partners/{id} ucu sözleşmeye yazılmadan
// aylarca öyle kaldı. Testin varlık sebebi tam olarak bu.
func TestOpenAPIEndpointsMatchCode(t *testing.T) {
	app := newTestApp(t)

	code := collectCodeEndpoints(app)
	contract := collectContractEndpoints(t)

	if len(code) == 0 {
		t.Fatal("kodda hiç uç bulunamadı; rota okuma bozulmuş olabilir")
	}
	if len(contract) == 0 {
		t.Fatalf("%s içinde hiç uç bulunamadı; ayrıştırma bozulmuş olabilir", openapiPath)
	}

	if codeOnly := findMissing(code, contract); len(codeOnly) > 0 {
		t.Errorf("kodda var, openapi.yaml'da YOK (%d):\n  %s",
			len(codeOnly), strings.Join(codeOnly, "\n  "))
	}
	if contractOnly := findMissing(contract, code); len(contractOnly) > 0 {
		t.Errorf("openapi.yaml'da var, kodda YOK (%d):\n  %s",
			len(contractOnly), strings.Join(contractOnly, "\n  "))
	}

	t.Logf("%d uç karşılaştırıldı", len(code))
}

// Senaryo: bekçi haritasındaki her önek gerçekten en az bir rotaya karşılık
// gelmeli. Yanlış yazılmış bir önek (örneğin "/user") sessizce hiçbir şeyi
// korumaz; bu test o yazım hatasını yakalıyor.
func TestGuardPrefixesMatchRealRoutes(t *testing.T) {
	app := newTestApp(t)
	code := collectCodeEndpoints(app)

	for _, g := range guards {
		prefix := "/api/v1" + g.prefix
		var found bool
		for _, u := range code {
			if strings.HasPrefix(u.path, prefix) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("%q bekçi öneki hiçbir rotaya denk gelmiyor; yazım hatası olabilir", g.prefix)
		}
		if len(g.perms) == 0 {
			t.Errorf("%q bekçisine izin tanımlanmamış; uç korumasız kalır", g.prefix)
		}
	}
}

// Senaryo: /api/v1 altındaki her uç ya bir bekçi önekinin arkasında olmalı ya
// da bilinçli olarak açık bırakılmış olmalı. Yeni bir modül eklenip bekçi
// haritasına satır eklenmezse bu test uyarıyor.
func TestUnprotectedEndpointsAreOnKnownList(t *testing.T) {
	app := newTestApp(t)
	code := collectCodeEndpoints(app)

	// Bilinçli açık uçlar: jeton buradan alınıyor, dolayısıyla jeton
	// istenemez (ADR-0038 "kimlik gerektirmeyen açık uçlar").
	openEndpoints := map[string]bool{
		"POST /api/v1/auth/login":   true,
		"POST /api/v1/auth/refresh": true,
		"POST /api/v1/auth/logout":  true,
	}

	var unprotected []string
	for name, u := range code {
		if openEndpoints[name] {
			continue
		}
		var guarded bool
		for _, g := range guards {
			if strings.HasPrefix(u.path, "/api/v1"+g.prefix) {
				guarded = true
				break
			}
		}
		if !guarded {
			unprotected = append(unprotected, name)
		}
	}

	sort.Strings(unprotected)
	if len(unprotected) > 0 {
		t.Errorf("ne bekçi arkasında ne de açık uç listesinde (%d):\n  %s\n"+
			"bekçi haritasına (guards) satır ekle ya da bilinçli açıksa listeye al",
			len(unprotected), strings.Join(unprotected, "\n  "))
	}
}

// Senaryo: Katalog uçlarının hepsi panel.urun izninin arkasında olmalı.
//
// TestUnprotectedEndpointsAreOnKnownList her ucun BİR bekçi arkasında olduğunu
// söylüyor ama hangisinin arkasında olduğunu söylemiyor. Kalem kaydı,
// reçete, hareket fişi ve üretim kaydı aynı panele ait; biri yanlış öneke
// düşerse başka bir panelin izni olan kullanıcı kalem defterine yazabilir.
func TestCatalogEndpointsRequirePanelCatalog(t *testing.T) {
	app := newTestApp(t)
	code := collectCodeEndpoints(app)

	const prefix = "/api/v1/catalog"
	count := 0
	for name, u := range code {
		if !strings.HasPrefix(u.path, prefix) {
			continue
		}
		count++

		var perms []identity.Permission
		for _, g := range guards {
			if strings.HasPrefix(u.path, "/api/v1"+g.prefix) {
				perms = g.perms
				break
			}
		}
		if len(perms) != 1 || perms[0] != identity.PanelCatalog {
			t.Errorf("%s izinleri %v, yalnız %q bekleniyordu",
				name, perms, identity.PanelCatalog)
		}
	}

	// Uç sayısı sıfır çıkarsa test hiçbir şey sınamamış olur; önek yazım
	// hatası bunu sessizce yapar.
	if count == 0 {
		t.Fatalf("%q önekinde hiç uç bulunamadı", prefix)
	}
}

// KATEGORİ EŞLEŞME ŞEMASI ÇÖZÜM DURUMUNU TAŞIYOR (ADR-0046 §3).
//
// Masaüstü status alanına göre dört ayrı durum çiziyor. Alan sözleşmeden
// düşerse ekran bütün durumları aynı gösterir ve varsayılan eşleşme kesin
// gibi görünür — ADR-0046'nın yazılma sebebi tam olarak bu.
//
// Şema metin olarak okunuyor: bu dosyanın geri kalanı da öyle yapıyor ve
// test yalnız alanların VARLIĞINI sınıyor, YAML ağacını değil.
func TestCategoryMatchSchemaCarriesStatus(t *testing.T) {
	raw, err := os.ReadFile(openapiPath)
	if err != nil {
		t.Fatalf("openapi.yaml okunamadı: %v", err)
	}
	text := string(raw)

	start := strings.Index(text, "    CatalogCategoryMatch:")
	if start < 0 {
		t.Fatalf("CatalogCategoryMatch şeması yok")
	}
	// Şemanın gövdesi bir sonraki aynı girintili tanıma kadar sürüyor.
	rest := text[start+len("    CatalogCategoryMatch:"):]
	if end := strings.Index(rest, "\n    Catalog"); end >= 0 {
		rest = rest[:end]
	}

	if !strings.Contains(rest, "required: [marketplace, matched, status]") {
		t.Errorf("status zorunlu alanlar arasında değil")
	}
	for _, field := range []string{
		"status:", "required_attribute:", "note:",
	} {
		if !strings.Contains(rest, field) {
			t.Errorf("%q alanı şemada yok", field)
		}
	}
	// BEŞ DEĞER: dördü ADR-0046 §3'ün durumları, beşincisi hiç eşleşme
	// satırı olmayan pazaryeri (§5).
	for _, value := range []string{
		"resolved", "default", "unavailable", "manual", "unmapped",
		"broken",
	} {
		if !strings.Contains(rest, value) {
			t.Errorf("status enum %q değerini taşımıyor", value)
		}
	}
}

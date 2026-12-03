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

	"fullentegre/pkg/httpclient"
	"fullentegre/pkg/token"
)

// openapiYolu, sözleşme dosyasının bu test dosyasına göre konumu.
const openapiYolu = "../../openapi.yaml"

// testUygulamasi, gerçek açılışla aynı rota kaydını yapan bir Fiber uygulaması
// kurar. run() ile aynı newModuleSet + registerRoutes çağrılarını kullanıyor;
// böylece rota listesi kopyalanmıyor ve ayrışamıyor.
func testUygulamasi(t *testing.T) *fiber.App {
	t.Helper()

	tokenMgr, err := token.NewManager("test-secret", time.Minute, time.Hour)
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

// uc, tek bir HTTP ucu: yöntem + yol.
type uc struct {
	yontem string
	yol    string
}

func (u uc) String() string { return u.yontem + " " + u.yol }

// yolunuNormalle, iki kaynağın yol yazımını aynı biçime getirir:
//
//	openapi.yaml  /api/v1/users/{id}
//	Fiber         /api/v1/users/:id
//
// Ayrıca sondaki eğik çizgi atılıyor: Fiber StrictRouting kapalı olduğu için
// /users ile /users/ aynı uca gidiyor, dolayısıyla ayrım anlamsız.
func yolunuNormalle(yol string) string {
	yol = regexp.MustCompile(`\{([^}]+)\}`).ReplaceAllString(yol, ":$1")
	if len(yol) > 1 {
		yol = strings.TrimSuffix(yol, "/")
	}
	return yol
}

// kodunUclari, Fiber'ın gerçekten kayıtlı rota listesini döndürür.
//
// GetRoutes(true): true, middleware kayıtlarını (Use ile eklenen bekçiler)
// listeden çıkarıyor. Onlar uç değil; ayrıca Use her yöntem için ayrı kayıt
// açtığı için filtrelenmezse tek bir bekçi beş uç gibi görünür.
//
// Ayrıca ayıklananlar:
//   - HEAD: Fiber her GET için otomatik ekliyor, sözleşmede yazılmaz.
//   - /api/v1 dışındaki her şey (sağlık uçları gibi; onlar ADR-0027'ye ait).
func kodunUclari(app *fiber.App) map[string]uc {
	out := make(map[string]uc)

	for _, r := range app.GetRoutes(true) {
		if r.Method == fiber.MethodHead {
			continue
		}
		if !strings.HasPrefix(r.Path, "/api/v1/") {
			continue
		}
		u := uc{yontem: r.Method, yol: yolunuNormalle(r.Path)}
		out[u.String()] = u
	}
	return out
}

var (
	pathSatiri   = regexp.MustCompile(`^  (/\S*?):\s*$`)
	yontemSatiri = regexp.MustCompile(`^    (get|post|put|patch|delete|head|options):\s*$`)
)

// sozlesmeninUclari, openapi.yaml içindeki path + yöntem çiftlerini döndürür.
//
// Tam bir YAML ayrıştırıcısı kullanılmıyor: dosya bizim ve biçimi düzenli,
// iki satır deseni yeterli. Böylece yalnız bu test için bir kütüphane
// bağımlılığı eklenmiyor (ADR-0035 "dış araç yok" maddesi).
func sozlesmeninUclari(t *testing.T) map[string]uc {
	t.Helper()

	f, err := os.Open(openapiYolu)
	if err != nil {
		t.Fatalf("%s açılamadı: %v", openapiYolu, err)
	}
	defer func() { _ = f.Close() }()

	out := make(map[string]uc)
	var mevcutPath string

	s := bufio.NewScanner(f)
	for s.Scan() {
		satir := s.Text()

		if m := pathSatiri.FindStringSubmatch(satir); m != nil {
			mevcutPath = m[1]
			continue
		}
		// Girintisi 2 olan ve yol olmayan bir anahtar geldiyse paths bölümünden
		// çıkmış olabiliriz; path'i boşalt ki yöntem yanlış yola bağlanmasın.
		if strings.HasPrefix(satir, "  ") && !strings.HasPrefix(satir, "    ") &&
			strings.TrimSpace(satir) != "" && !strings.HasPrefix(strings.TrimSpace(satir), "/") {
			mevcutPath = ""
			continue
		}
		if mevcutPath == "" {
			continue
		}
		if m := yontemSatiri.FindStringSubmatch(satir); m != nil {
			u := uc{yontem: strings.ToUpper(m[1]), yol: yolunuNormalle(mevcutPath)}
			out[u.String()] = u
		}
	}
	if err := s.Err(); err != nil {
		t.Fatalf("%s okunamadı: %v", openapiYolu, err)
	}
	return out
}

// eksikler, a'da olup b'de olmayan uçları sıralı biçimde döndürür.
func eksikler(a, b map[string]uc) []string {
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
func TestOpenAPIUclariKodlaAyni(t *testing.T) {
	app := testUygulamasi(t)

	kod := kodunUclari(app)
	sozlesme := sozlesmeninUclari(t)

	if len(kod) == 0 {
		t.Fatal("kodda hiç uç bulunamadı; rota okuma bozulmuş olabilir")
	}
	if len(sozlesme) == 0 {
		t.Fatalf("%s içinde hiç uç bulunamadı; ayrıştırma bozulmuş olabilir", openapiYolu)
	}

	if yalnizKodda := eksikler(kod, sozlesme); len(yalnizKodda) > 0 {
		t.Errorf("kodda var, openapi.yaml'da YOK (%d):\n  %s",
			len(yalnizKodda), strings.Join(yalnizKodda, "\n  "))
	}
	if yalnizSozlesmede := eksikler(sozlesme, kod); len(yalnizSozlesmede) > 0 {
		t.Errorf("openapi.yaml'da var, kodda YOK (%d):\n  %s",
			len(yalnizSozlesmede), strings.Join(yalnizSozlesmede, "\n  "))
	}

	t.Logf("%d uç karşılaştırıldı", len(kod))
}

// Senaryo: bekçi haritasındaki her önek gerçekten en az bir rotaya karşılık
// gelmeli. Yanlış yazılmış bir önek (örneğin "/user") sessizce hiçbir şeyi
// korumaz; bu test o yazım hatasını yakalıyor.
func TestBekciOnekleriGercekRotalaraDenkGeliyor(t *testing.T) {
	app := testUygulamasi(t)
	kod := kodunUclari(app)

	for _, g := range guards {
		onek := "/api/v1" + g.prefix
		var bulundu bool
		for _, u := range kod {
			if strings.HasPrefix(u.yol, onek) {
				bulundu = true
				break
			}
		}
		if !bulundu {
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
func TestKorunmayanUclarBilinenListede(t *testing.T) {
	app := testUygulamasi(t)
	kod := kodunUclari(app)

	// Bilinçli açık uçlar: jeton buradan alınıyor, dolayısıyla jeton
	// istenemez (ADR-0038 "kimlik gerektirmeyen açık uçlar").
	acik := map[string]bool{
		"POST /api/v1/auth/login":   true,
		"POST /api/v1/auth/refresh": true,
		"POST /api/v1/auth/logout":  true,
	}

	var korumasiz []string
	for ad, u := range kod {
		if acik[ad] {
			continue
		}
		var korunuyor bool
		for _, g := range guards {
			if strings.HasPrefix(u.yol, "/api/v1"+g.prefix) {
				korunuyor = true
				break
			}
		}
		if !korunuyor {
			korumasiz = append(korumasiz, ad)
		}
	}

	sort.Strings(korumasiz)
	if len(korumasiz) > 0 {
		t.Errorf("ne bekçi arkasında ne de açık uç listesinde (%d):\n  %s\n"+
			"bekçi haritasına (guards) satır ekle ya da bilinçli açıksa listeye al",
			len(korumasiz), strings.Join(korumasiz, "\n  "))
	}
}

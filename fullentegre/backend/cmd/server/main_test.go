// ROL:     COMPOSITION
//          Açılış sırasının testi. Veritabanına ulaşılamadığında HTTP
//          sunucusunun hiç başlamadığını doğrular
//          (specs/platform/service-lifecycle).
// KALIP:   -

package main

import (
	"net"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

// bosPort, kullanılmayan bir TCP portu bulur. Testin HTTP sunucusunun
// açılmadığını doğrulayabilmesi için gerçek bir port numarası gerekiyor.
func bosPort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("boş port bulunamadı: %v", err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	if err := l.Close(); err != nil {
		t.Fatalf("dinleyici kapatılamadı: %v", err)
	}
	return port
}

// ulasilamazVeritabaniIleKur, run()'ı ulaşılamayan bir veritabanına
// yönlendirir ve HTTP için verilen portu döndürür.
func ulasilamazVeritabaniIleKur(t *testing.T) int {
	t.Helper()

	dir := t.TempDir()
	port := bosPort(t)

	// Port 1'de hiçbir şey dinlemiyor; bağlantı anında reddedilir.
	cfg := `
server:
  port: ` + strconv.Itoa(port) + `
  shutdown_timeout: 1s
database:
  host: 127.0.0.1
  port: 1
  name: fullentegre
  user: fullentegre
  max_connections: 2
log:
  level: error
`
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(cfg), 0o644); err != nil {
		t.Fatalf("config.yaml yazılamadı: %v", err)
	}

	t.Setenv("CONFIG_DIR", dir)
	t.Setenv("DB_PASSWORD", "test-sifresi")
	t.Setenv("JWT_SECRET", "test-jwt")
	t.Setenv("ENCRYPTION_KEY", "test-anahtar")

	return port
}

// Senaryo: Şema adımı başarısız oluyor -> uygulama açılmaz, HTTP başlamaz.
//
// Burada veritabanına hiç ulaşılamıyor; açılış şema adımından önce, havuz
// açılırken başarısız oluyor. Sonuç aynı: HTTP sunucusu hiç başlamıyor.
func TestRunVeritabaniUlasilamazsaHTTPBaslamiyor(t *testing.T) {
	port := ulasilamazVeritabaniIleKur(t)

	err := run()
	if err == nil {
		t.Fatal("veritabanına ulaşılamazken run() hata döndürmeliydi")
	}

	// HTTP sunucusu hiç başlamamış olmalı: port boş kalmalı.
	l, dinleHatasi := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(port))
	if dinleHatasi != nil {
		t.Fatalf("port %d dolu; HTTP sunucusu başlamış olmamalıydı", port)
	}
	_ = l.Close()
}

// Zorunlu bir ayar eksikse uygulama açılmaz.
func TestRunZorunluSirEksikseAcilmiyor(t *testing.T) {
	dir := t.TempDir()
	cfg := `
database:
  host: 127.0.0.1
  port: 1
  name: fullentegre
  user: fullentegre
`
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(cfg), 0o644); err != nil {
		t.Fatalf("config.yaml yazılamadı: %v", err)
	}

	t.Setenv("CONFIG_DIR", dir)
	t.Setenv("DB_PASSWORD", "")

	basla := time.Now()
	if err := run(); err == nil {
		t.Fatal("DB_PASSWORD boşken run() hata döndürmeliydi")
	}

	// Yapılandırma hatası veritabanına hiç gitmeden dönmeli; bağlantı
	// denemesi yapılmadığı için hızlı olmalı.
	if gecen := time.Since(basla); gecen > 2*time.Second {
		t.Errorf("yapılandırma hatası %v sürdü; bağlantı denemesi yapılmış olabilir", gecen)
	}
}

func TestConfigDir(t *testing.T) {
	t.Setenv("CONFIG_DIR", "")
	if got := configDir(); got != "." {
		t.Errorf("CONFIG_DIR boşken %q döndü, \".\" bekleniyordu", got)
	}

	t.Setenv("CONFIG_DIR", "/ozel/yol")
	if got := configDir(); got != "/ozel/yol" {
		t.Errorf("configDir() = %q, \"/ozel/yol\" bekleniyordu", got)
	}
}

// Şema adımı listesi, açılan her modülün migration'larını taşır. Yeni bir
// modül eklenince bu listeye de eklenmesi gerekir; test bunu hatırlatır.
func TestModuleMigrations(t *testing.T) {
	got := moduleMigrations()

	bekleniyor := []string{"identity", "partners", "account", "order"}
	if len(got) != len(bekleniyor) {
		t.Fatalf("%d modül döndü, %d bekleniyordu", len(got), len(bekleniyor))
	}

	adlar := make(map[string]bool, len(got))
	for _, m := range got {
		if m.Module == "" {
			t.Error("modül adı boş olamaz")
		}
		if m.Files == nil {
			t.Errorf("%s modülünün migration dosyaları boş", m.Module)
		}
		if adlar[m.Module] {
			t.Errorf("%s modülü listede iki kez var", m.Module)
		}
		adlar[m.Module] = true
	}

	for _, ad := range bekleniyor {
		if !adlar[ad] {
			t.Errorf("%s modülü şema adımı listesinde yok", ad)
		}
	}
}

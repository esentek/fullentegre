// ROL:     DRIVEN ADAPTER
//          Yapılandırma okumanın testi. specs/platform/configuration
//          içindeki senaryoları karşılar.
// KALIP:   -

package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// yazConfig, geçici klasöre config.yaml yazar ve klasör yolunu döndürür.
func yazConfig(t *testing.T, icerik string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(icerik), 0o644); err != nil {
		t.Fatalf("config.yaml yazılamadı: %v", err)
	}
	return dir
}

// sirlariKur, zorunlu sır ortam değişkenlerini kurar. t.Setenv test bitince
// eski değeri geri koyuyor.
func sirlariKur(t *testing.T) {
	t.Helper()
	t.Setenv("DB_PASSWORD", "test-sifresi")
	t.Setenv("JWT_SECRET", "test-jwt")
	t.Setenv("ENCRYPTION_KEY", "test-anahtar")
}

const gecerliConfig = `
server:
  port: 8080
  shutdown_timeout: 15s
database:
  host: localhost
  port: 5432
  name: fullentegre
  user: fullentegre
  max_connections: 20
log:
  level: info
`

func TestLoadGecerliYapilandirma(t *testing.T) {
	sirlariKur(t)
	dir := yazConfig(t, gecerliConfig)

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	if cfg.Server.Port != 8080 {
		t.Errorf("server.port = %d, 8080 bekleniyordu", cfg.Server.Port)
	}
	if cfg.Server.ShutdownTimeout != 15*time.Second {
		t.Errorf("shutdown_timeout = %v, 15s bekleniyordu", cfg.Server.ShutdownTimeout)
	}
	if cfg.Database.Name != "fullentegre" {
		t.Errorf("database.name = %q, \"fullentegre\" bekleniyordu", cfg.Database.Name)
	}
	if cfg.Secrets.DatabasePassword != "test-sifresi" {
		t.Error("DB_PASSWORD ortam değişkeninden okunmadı")
	}
}

// Senaryo: Aynı ayar iki kaynakta -> ortam değişkeni kazanır.
func TestLoadOrtamDegiskeniDosyayiEziyor(t *testing.T) {
	sirlariKur(t)
	dir := yazConfig(t, gecerliConfig)
	t.Setenv("SERVER_PORT", "9999")

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if cfg.Server.Port != 9999 {
		t.Errorf("server.port = %d, 9999 bekleniyordu (ortam değişkeni kazanmalı)", cfg.Server.Port)
	}
}

// Senaryo: Ayar hiçbir kaynakta tanımlı değil -> varsayılan kullanılır.
func TestLoadVarsayilanlarUygulaniyor(t *testing.T) {
	sirlariKur(t)
	// Dosya yok, yalnız sırlar var.
	cfg, err := Load("")
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	if cfg.Server.Port != 8080 {
		t.Errorf("server.port = %d, varsayılan 8080 bekleniyordu", cfg.Server.Port)
	}
	if cfg.Log.Level != "info" {
		t.Errorf("log.level = %q, varsayılan \"info\" bekleniyordu", cfg.Log.Level)
	}
	if cfg.Database.MaxConnections != 20 {
		t.Errorf("max_connections = %d, varsayılan 20 bekleniyordu", cfg.Database.MaxConnections)
	}
}

func TestLoadOlmayanDosyaHataDegil(t *testing.T) {
	sirlariKur(t)
	// Boş klasör: config.yaml yok.
	if _, err := Load(t.TempDir()); err != nil {
		t.Fatalf("config.yaml bulunamaması hata olmamalı, oldu: %v", err)
	}
}

// Senaryo: Zorunlu ayar eksik -> açılmaz, ayar adı mesajda.
func TestLoadZorunluSirEksik(t *testing.T) {
	t.Setenv("DB_PASSWORD", "")
	dir := yazConfig(t, gecerliConfig)

	_, err := Load(dir)
	if err == nil {
		t.Fatal("DB_PASSWORD boşken hata beklenirdi, nil döndü")
	}
	if !errors.Is(err, ErrInvalid) {
		t.Errorf("hata ErrInvalid sarmalamalı, aldığım: %v", err)
	}
	if !strings.Contains(err.Error(), "DB_PASSWORD") {
		t.Errorf("hata mesajı eksik ayarın adını söylemeli, aldığım: %v", err)
	}
}

func TestLoadZorunluAlanEksik(t *testing.T) {
	sirlariKur(t)
	dir := yazConfig(t, `
database:
  host: ""
  name: ""
  user: ""
`)

	_, err := Load(dir)
	if err == nil {
		t.Fatal("zorunlu alanlar boşken hata beklenirdi")
	}
	for _, alan := range []string{"database.host", "database.name", "database.user"} {
		if !strings.Contains(err.Error(), alan) {
			t.Errorf("hata mesajı %q alanını saymalı, aldığım: %v", alan, err)
		}
	}
}

// Senaryo: Ayar yanlış biçimde -> açılmaz, beklenen biçim mesajda.
func TestLoadBicimsizSure(t *testing.T) {
	sirlariKur(t)
	dir := yazConfig(t, `
server:
  shutdown_timeout: "bu bir sure degil"
database:
  host: localhost
  name: fullentegre
  user: fullentegre
`)

	_, err := Load(dir)
	if err == nil {
		t.Fatal("biçimsiz süre değerinde hata beklenirdi")
	}
	if !errors.Is(err, ErrInvalid) {
		t.Errorf("hata ErrInvalid sarmalamalı, aldığım: %v", err)
	}
}

func TestLoadGecersizPort(t *testing.T) {
	sirlariKur(t)
	dir := yazConfig(t, `
server:
  port: 70000
  shutdown_timeout: 15s
database:
  host: localhost
  name: fullentegre
  user: fullentegre
  max_connections: 20
log:
  level: info
`)

	_, err := Load(dir)
	if err == nil {
		t.Fatal("port 70000 iken hata beklenirdi")
	}
	if !strings.Contains(err.Error(), "server.port") {
		t.Errorf("hata mesajı server.port demeli, aldığım: %v", err)
	}
}

func TestLoadGecersizLogSeviyesi(t *testing.T) {
	sirlariKur(t)
	dir := yazConfig(t, `
server:
  port: 8080
  shutdown_timeout: 15s
database:
  host: localhost
  name: fullentegre
  user: fullentegre
  max_connections: 20
log:
  level: gurultu
`)

	_, err := Load(dir)
	if err == nil {
		t.Fatal("geçersiz log seviyesinde hata beklenirdi")
	}
	if !strings.Contains(err.Error(), "log.level") {
		t.Errorf("hata mesajı log.level demeli, aldığım: %v", err)
	}
}

// Senaryo: Hata mesajı sır içermiyor.
func TestHataMesajiSirIcermiyor(t *testing.T) {
	const sir = "cok-gizli-sifre-12345"
	t.Setenv("DB_PASSWORD", sir)
	// Başka bir zorunlu alanı boş bırakıp hata ürettiriyoruz.
	dir := yazConfig(t, `
database:
  host: ""
  name: fullentegre
  user: fullentegre
`)

	_, err := Load(dir)
	if err == nil {
		t.Fatal("hata beklenirdi")
	}
	if strings.Contains(err.Error(), sir) {
		t.Errorf("hata mesajı sır DEĞERİNİ içeriyor: %v", err)
	}
}

// Sırlar yalnız ortam değişkeninden okunur; config.yaml'a yazılmış bir sır
// değeri yapılandırmaya GEÇMEZ.
func TestSirConfigDosyasindanOkunmuyor(t *testing.T) {
	sirlariKur(t)
	dir := yazConfig(t, gecerliConfig+`
secrets:
  databasepassword: dosyadan-gelen-sifre
`)

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if cfg.Secrets.DatabasePassword == "dosyadan-gelen-sifre" {
		t.Error("sır config.yaml'dan okundu; yalnız ortam değişkeninden gelmeliydi")
	}
}

func TestDatabaseURL(t *testing.T) {
	sirlariKur(t)
	dir := yazConfig(t, gecerliConfig)

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	url := cfg.DatabaseURL()
	for _, parca := range []string{"postgres://", "localhost", "5432", "fullentegre", "sslmode="} {
		if !strings.Contains(url, parca) {
			t.Errorf("bağlantı dizesi %q içermeli: %s", parca, url)
		}
	}
}

// --- Dış istek ayarları (ADR-0021) ---

func TestHTTPClientVarsayilanlariUygulaniyor(t *testing.T) {
	sirlariKur(t)
	dir := yazConfig(t, gecerliConfig)

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("yüklenemedi: %v", err)
	}

	// config.yaml'da http_client bölümü yok; varsayılanlar gelmeli.
	if cfg.HTTPClient.Defaults.Timeout != 30*time.Second {
		t.Errorf("varsayılan timeout 30s olmalı, %v geldi", cfg.HTTPClient.Defaults.Timeout)
	}
	if cfg.HTTPClient.Defaults.RetryMax != 3 {
		t.Errorf("varsayılan retry_max 3 olmalı, %d geldi", cfg.HTTPClient.Defaults.RetryMax)
	}
	if cfg.HTTPClient.Defaults.RetryWaitMin <= 0 || cfg.HTTPClient.Defaults.RetryWaitMax <= 0 {
		t.Error("geri çekilme aralığı varsayılanları sıfır")
	}
}

func TestHTTPClientKaynakAyarlariOkunuyor(t *testing.T) {
	sirlariKur(t)
	dir := yazConfig(t, gecerliConfig+`
http_client:
  defaults:
    timeout: 10s
    retry_max: 1
  sources:
    trendyol:
      requests_per_second: 5
      burst: 5
      breaker_threshold: 7
      breaker_timeout: 1m
`)

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("yüklenemedi: %v", err)
	}

	if cfg.HTTPClient.Defaults.Timeout != 10*time.Second {
		t.Errorf("timeout 10s olmalı, %v geldi", cfg.HTTPClient.Defaults.Timeout)
	}

	s, ok := cfg.HTTPClient.Sources["trendyol"]
	if !ok {
		t.Fatal("trendyol kaynağı okunamadı")
	}
	if s.RequestsPerSecond != 5 {
		t.Errorf("requests_per_second 5 olmalı, %v geldi", s.RequestsPerSecond)
	}
	if s.BreakerThreshold != 7 {
		t.Errorf("breaker_threshold 7 olmalı, %d geldi", s.BreakerThreshold)
	}
	if s.BreakerTimeout != time.Minute {
		t.Errorf("breaker_timeout 1m olmalı, %v geldi", s.BreakerTimeout)
	}
}

func TestHTTPClientGecersizAyarReddediliyor(t *testing.T) {
	durumlar := map[string]string{
		"sıfır timeout": `
http_client:
  defaults:
    timeout: 0s
`,
		"negatif retry_max": `
http_client:
  defaults:
    retry_max: -1
`,
		"ters geri çekilme aralığı": `
http_client:
  defaults:
    retry_wait_min: 5s
    retry_wait_max: 1s
`,
		"negatif istek sınırı": `
http_client:
  sources:
    trendyol:
      requests_per_second: -1
`,
	}

	for ad, ek := range durumlar {
		t.Run(ad, func(t *testing.T) {
			sirlariKur(t)
			dir := yazConfig(t, gecerliConfig+ek)

			if _, err := Load(dir); err == nil {
				t.Fatal("geçersiz ayar kabul edildi")
			} else if !errors.Is(err, ErrInvalid) {
				t.Errorf("ErrInvalid beklenir: %v", err)
			}
		})
	}
}

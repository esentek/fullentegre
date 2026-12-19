// ROL:     DRIVEN ADAPTER
//          Yapılandırma okumanın testi. specs/platform/configuration
//          içindeki senaryoları karşılar.
// KALIP:   -

package config

import (
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// writeConfig, geçici klasöre config.yaml yazar ve klasör yolunu döndürür.
func writeConfig(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(content), 0o644); err != nil {
		t.Fatalf("config.yaml yazılamadı: %v", err)
	}
	return dir
}

// testJWTSecret, en az 32 bayt olan sahte imza anahtarı.
const testJWTSecret = "test-jwt-anahtari-en-az-otuz-iki-bayt"

// setSecretEnv, zorunlu sır ortam değişkenlerini kurar. t.Setenv test bitince
// eski değeri geri koyuyor.
func setSecretEnv(t *testing.T) {
	t.Helper()
	t.Setenv("DB_PASSWORD", "test-sifresi")
	t.Setenv("JWT_SECRET", testJWTSecret)
	t.Setenv("ENCRYPTION_KEY", "test-anahtar")
}

const validConfig = `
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

func TestLoadValidConfig(t *testing.T) {
	setSecretEnv(t)
	dir := writeConfig(t, validConfig)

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
func TestLoadEnvOverridesFile(t *testing.T) {
	setSecretEnv(t)
	dir := writeConfig(t, validConfig)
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
func TestLoadAppliesDefaults(t *testing.T) {
	setSecretEnv(t)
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

func TestLoadMissingFileIsNotError(t *testing.T) {
	setSecretEnv(t)
	// Boş klasör: config.yaml yok.
	if _, err := Load(t.TempDir()); err != nil {
		t.Fatalf("config.yaml bulunamaması hata olmamalı, oldu: %v", err)
	}
}

// Senaryo: Zorunlu ayar eksik -> açılmaz, ayar adı mesajda.
func TestLoadRejectsMissingSecret(t *testing.T) {
	t.Setenv("DB_PASSWORD", "")
	dir := writeConfig(t, validConfig)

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

func TestLoadRejectsMissingRequiredFields(t *testing.T) {
	setSecretEnv(t)
	dir := writeConfig(t, `
database:
  host: ""
  name: ""
  user: ""
`)

	_, err := Load(dir)
	if err == nil {
		t.Fatal("zorunlu alanlar boşken hata beklenirdi")
	}
	for _, field := range []string{"database.host", "database.name", "database.user"} {
		if !strings.Contains(err.Error(), field) {
			t.Errorf("hata mesajı %q alanını saymalı, aldığım: %v", field, err)
		}
	}
}

// Senaryo: Ayar yanlış biçimde -> açılmaz, beklenen biçim mesajda.
func TestLoadRejectsMalformedDuration(t *testing.T) {
	setSecretEnv(t)
	dir := writeConfig(t, `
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

func TestLoadRejectsInvalidPort(t *testing.T) {
	setSecretEnv(t)
	dir := writeConfig(t, `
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

func TestLoadRejectsInvalidLogLevel(t *testing.T) {
	setSecretEnv(t)
	dir := writeConfig(t, `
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
func TestErrorMessageHidesSecret(t *testing.T) {
	const secret = "cok-gizli-sifre-12345"
	t.Setenv("DB_PASSWORD", secret)
	// Başka bir zorunlu alanı boş bırakıp hata ürettiriyoruz.
	dir := writeConfig(t, `
database:
  host: ""
  name: fullentegre
  user: fullentegre
`)

	_, err := Load(dir)
	if err == nil {
		t.Fatal("hata beklenirdi")
	}
	if strings.Contains(err.Error(), secret) {
		t.Errorf("hata mesajı sır DEĞERİNİ içeriyor: %v", err)
	}
}

// Sırlar yalnız ortam değişkeninden okunur; config.yaml'a yazılmış bir sır
// değeri yapılandırmaya GEÇMEZ.
func TestSecretNotReadFromConfigFile(t *testing.T) {
	setSecretEnv(t)
	dir := writeConfig(t, validConfig+`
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
	setSecretEnv(t)
	dir := writeConfig(t, validConfig)

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	url := cfg.DatabaseURL()
	for _, part := range []string{"postgres://", "localhost", "5432", "fullentegre", "sslmode="} {
		if !strings.Contains(url, part) {
			t.Errorf("bağlantı dizesi %q içermeli: %s", part, url)
		}
	}
}

// Şifrede adresin ayraç karakterleri olsa da bağlantı dizesi bozulmamalı:
// ayrıştırılınca aynı kullanıcı, şifre, sunucu ve veritabanı geri gelmeli.
func TestDatabaseURLEscapesPassword(t *testing.T) {
	setSecretEnv(t)
	const pass = "p@ss:w/rd?x#y%z"
	t.Setenv("DB_PASSWORD", pass)
	dir := writeConfig(t, validConfig)

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	u, err := url.Parse(cfg.DatabaseURL())
	if err != nil {
		t.Fatalf("bağlantı dizesi ayrıştırılamadı: %v", err)
	}
	if got, _ := u.User.Password(); got != pass {
		t.Errorf("şifre bozuldu: %q", got)
	}
	if u.User.Username() != "fullentegre" {
		t.Errorf("kullanıcı = %q", u.User.Username())
	}
	if u.Hostname() != "localhost" || u.Port() != "5432" {
		t.Errorf("sunucu = %q", u.Host)
	}
	if u.Path != "/fullentegre" {
		t.Errorf("veritabanı = %q", u.Path)
	}
	if u.Query().Get("sslmode") != "disable" {
		t.Errorf("sslmode = %q", u.Query().Get("sslmode"))
	}
}

// Kısa JWT anahtarıyla program açılmamalı; mesaj değişkenin adını söylemeli
// ama değerini yazmamalı.
func TestLoadRejectsShortJWTSecret(t *testing.T) {
	setSecretEnv(t)
	const short = "kisa-anahtar-31-bayt-xxxxxxxxxx"
	if len(short) != MinJWTSecretBytes-1 {
		t.Fatalf("test anahtarı %d bayt olmalı", MinJWTSecretBytes-1)
	}
	t.Setenv("JWT_SECRET", short)
	dir := writeConfig(t, validConfig)

	_, err := Load(dir)
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("ErrInvalid bekleniyordu, gelen: %v", err)
	}
	if !strings.Contains(err.Error(), "JWT_SECRET") {
		t.Errorf("mesaj değişkenin adını söylemeli: %v", err)
	}
	if strings.Contains(err.Error(), short) {
		t.Errorf("mesaj anahtarın değerini içeriyor: %v", err)
	}
}

// Şifresiz bağlantı yalnız aynı makinede ve Docker içinde kabul edilir.
func TestLoadSSLModeByHost(t *testing.T) {
	cases := []struct {
		host, mode string
		ok         bool
	}{
		{"localhost", "disable", true},
		{"127.0.0.1", "disable", true},
		{"::1", "disable", true},
		{"postgres", "disable", true},
		{"db.ornek.com", "disable", false},
		{"192.168.1.20", "disable", false},
		{"192.168.1.20", "allow", false},
		{"db.ornek.com", "require", true},
		{"db.ornek.com", "verify-full", true},
	}
	for _, tc := range cases {
		t.Run(tc.host+"_"+tc.mode, func(t *testing.T) {
			setSecretEnv(t)
			t.Setenv("DATABASE_HOST", tc.host)
			t.Setenv("DATABASE_SSL_MODE", tc.mode)
			dir := writeConfig(t, validConfig)

			_, err := Load(dir)
			if tc.ok && err != nil {
				t.Fatalf("kabul edilmeliydi: %v", err)
			}
			if !tc.ok && !errors.Is(err, ErrInvalid) {
				t.Fatalf("reddedilmeliydi, gelen: %v", err)
			}
		})
	}
}

// --- Dış istek ayarları (ADR-0021) ---

func TestHTTPClientAppliesDefaults(t *testing.T) {
	setSecretEnv(t)
	dir := writeConfig(t, validConfig)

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

func TestHTTPClientReadsSourceSettings(t *testing.T) {
	setSecretEnv(t)
	dir := writeConfig(t, validConfig+`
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

func TestHTTPClientRejectsInvalidSettings(t *testing.T) {
	cases := map[string]string{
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

	for name, extra := range cases {
		t.Run(name, func(t *testing.T) {
			setSecretEnv(t)
			dir := writeConfig(t, validConfig+extra)

			if _, err := Load(dir); err == nil {
				t.Fatal("geçersiz ayar kabul edildi")
			} else if !errors.Is(err, ErrInvalid) {
				t.Errorf("ErrInvalid beklenir: %v", err)
			}
		})
	}
}

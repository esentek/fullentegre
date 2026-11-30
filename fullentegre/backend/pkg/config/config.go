// ROL:     COMPOSITION
//          Yapılandırmayı dosyadan ve ortam değişkenlerinden okur.
//          main.go bunu bir kez çağırır; modüllere yalnız ihtiyaç duydukları
//          değer parametre olarak geçer (ADR-0015, ADR-0028).
// KALIP:   -

// Bu dosya programın ayar dosyasını (config.yaml) ve ortam değişkenlerini
// okuyup hepsini tek bir struct'a (Config) dolduruyor. main.go'daki
// config.Load(configDir()) çağrısı bu dosyadaki Load fonksiyonunu çalıştırıyor.
// Programın geri kalanı ayarlara hep bu struct üzerinden erişiyor.

package config

import (
	"errors"
	"fmt"
	"strings"
	"time"

	// viper: config.yaml gibi ayar dosyalarını okuyan, ortam değişkenlerini
	// dinleyen ve hepsini bir struct'a dolduran kütüphane.
	"github.com/spf13/viper"
)

// Config, programın bütün ayarlarını tutan ana struct.
// config.yaml'dan okunan her şey buraya doluyor.
//
// mapstructure etiketi (backtick içindeki `mapstructure:"server"` gibi)
// viper'a "yaml'daki 'server' bölümünü bu alana doldur" diyor.
// mapstructure:"-" ise "bu alanı yaml'dan okuma" demek — Secrets
// yalnız ortam değişkeninden geliyor.
type Config struct {
	Server   Server   `mapstructure:"server"`
	Database Database `mapstructure:"database"`
	Log      Log      `mapstructure:"log"`
	Secrets  Secrets  `mapstructure:"-"`
}

// Server, HTTP sunucusunun ayarları.
// Port: program hangi portu dinleyecek (varsayılan 8080).
// ShutdownTimeout: kapanma sinyali gelince açık isteklere kaç saniye süre ver.
type Server struct {
	Port            int           `mapstructure:"port"`
	ShutdownTimeout time.Duration `mapstructure:"shutdown_timeout"`
}

// Database, veritabanına bağlanmak için gereken ayarlar.
// Şifre burada yok — şifre gizli bilgi olduğu için Secrets struct'ında,
// yalnız ortam değişkeninden okunuyor (ADR-0022).
type Database struct {
	Host           string `mapstructure:"host"`
	Port           int    `mapstructure:"port"`
	Name           string `mapstructure:"name"`
	User           string `mapstructure:"user"`
	MaxConnections int    `mapstructure:"max_connections"`
	SSLMode        string `mapstructure:"ssl_mode"`
}

// Log, loglama ayarı. Level hangi seviyeden itibaren log yazılacağını belirliyor
// (debug, info, warn, error).
type Log struct {
	Level string `mapstructure:"level"`
}

// Secrets, şifreler ve anahtarlar gibi gizli bilgileri tutuyor.
// Bunlar config.yaml'dan OKUNMUYOR çünkü o dosya Git'e gidiyor.
// Gizli bilgi Git'e giderse herkes görür. Bu yüzden bunlar yalnız
// ortam değişkeninden (.env dosyasından) geliyor (ADR-0028).
type Secrets struct {
	DatabasePassword string
	JWTSecret        string
	EncryptionKey    string
}

// secretEnv, her gizli bilginin hangi ortam değişkeninden okunacağını tanımlıyor.
// Soldaki string ortam değişkeninin adı (mesela "DB_PASSWORD"),
// sağdaki fonksiyon okunan değeri Secrets struct'ının doğru alanına yazıyor.
var secretEnv = []struct {
	env    string
	assign func(*Secrets, string)
}{
	{"DB_PASSWORD", func(s *Secrets, v string) { s.DatabasePassword = v }},
	{"JWT_SECRET", func(s *Secrets, v string) { s.JWTSecret = v }},
	{"ENCRYPTION_KEY", func(s *Secrets, v string) { s.EncryptionKey = v }},
}

// ErrInvalid, ayarlarda bir sorun olduğunda döndürülen hata.
// validate() fonksiyonu eksik veya hatalı ayar bulursa bu hatayı kullanıyor.
var ErrInvalid = errors.New("yapılandırma geçersiz")

// Load, main.go'dan çağrılan ana fonksiyon. Şunları sırayla yapıyor:
//
//  1. Varsayılan değerleri yükle (setDefaults)
//  2. Ortam değişkenlerini dinlemeye başla
//  3. config.yaml dosyasını oku (dir parametresi hangi klasörde aranacağını söylüyor)
//  4. Okunan her şeyi Config struct'ına doldur (Unmarshal)
//  5. Gizli bilgileri ortam değişkenlerinden oku (loadSecrets)
//  6. Ayarları doğrula — eksik veya hatalı varsa hata döndür (validate)
//
// Bir ayar hem config.yaml'da hem ortam değişkeninde varsa ortam değişkeni
// kazanıyor. Ortam değişkeni adları yaml'daki yoldan türüyor:
// server.port → SERVER_PORT, database.host → DATABASE_HOST.
func Load(dir string) (Config, error) {
	// viper.New() yeni bir viper nesnesi oluşturuyor. Ayar okuma işini bu
	// nesne üzerinden yapıyoruz.
	v := viper.New()

	// Önce varsayılan değerleri yükle. config.yaml'da veya ortam değişkeninde
	// yazılmamış ayarlar bu değerleri kullanacak.
	setDefaults(v)

	// Ortam değişkenlerini dinlemeye başla. SetEnvPrefix("") önek kullanma
	// demek — SERVER_PORT'u direkt oku, başına bir şey ekleme.
	// SetEnvKeyReplacer noktayı alt çizgiye çeviriyor: server.port → SERVER_PORT.
	// AutomaticEnv, her ayar okunduğunda otomatik olarak ortam değişkenine de bak diyor.
	v.SetEnvPrefix("")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// dir boş değilse config.yaml dosyasını o klasörde ara ve oku.
	// Dosya bulunamazsa sorun yok — sadece ortam değişkenleri ve varsayılanlar
	// kullanılır. Ama dosya bulunup da okunamıyorsa (bozuk yaml gibi) hata döndür.
	if dir != "" {
		v.SetConfigName("config")
		v.SetConfigType("yaml")
		v.AddConfigPath(dir)

		if err := v.ReadInConfig(); err != nil {
			var notFound viper.ConfigFileNotFoundError
			if !errors.As(err, &notFound) {
				return Config{}, fmt.Errorf("%w: config.yaml okunamadı: %w", ErrInvalid, err)
			}
		}
	}

	// Unmarshal: viper'ın okuduğu bütün değerleri (yaml + ortam değişkeni +
	// varsayılan) Config struct'ına doldur. mapstructure etiketleri hangi
	// değerin nereye gideceğini söylüyor.
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return Config{}, fmt.Errorf("%w: alanlar çözümlenemedi: %w", ErrInvalid, err)
	}

	// Gizli bilgileri (şifre, JWT anahtarı, şifreleme anahtarı) ortam
	// değişkenlerinden oku ve cfg.Secrets'a yaz.
	cfg.Secrets = loadSecrets(v)

	// Bütün ayarlar doldu. Şimdi doğrula: zorunlu alanlar boş mu, değerler
	// mantıklı aralıkta mı? Sorun varsa hata döndür, program açılmasın.
	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// setDefaults, hiçbir yerden değer gelmezse kullanılacak varsayılanları tanımlıyor.
// Mesela config.yaml'da port yazmadıysan ve ortam değişkeninde de yoksa 8080 kullanılır.
func setDefaults(v *viper.Viper) {
	v.SetDefault("server.port", 8080)
	v.SetDefault("server.shutdown_timeout", 15*time.Second)

	v.SetDefault("database.host", "localhost")
	v.SetDefault("database.port", 5432)
	v.SetDefault("database.name", "fullentegre")
	v.SetDefault("database.user", "fullentegre")
	v.SetDefault("database.max_connections", 20)
	v.SetDefault("database.ssl_mode", "disable")

	v.SetDefault("log.level", "info")
}

// loadSecrets, gizli bilgileri yalnız ortam değişkenlerinden okuyor.
// secretEnv listesindeki her bir girdiyi döngüyle gezip ilgili ortam
// değişkenini okuyup Secrets struct'ının doğru alanına yazıyor.
func loadSecrets(v *viper.Viper) Secrets {
	var s Secrets
	for _, e := range secretEnv {
		if err := v.BindEnv(e.env, e.env); err != nil {
			continue
		}
		e.assign(&s, v.GetString(e.env))
	}
	return s
}

// validate, bütün ayarları kontrol ediyor. İki şeye bakıyor:
// 1) Zorunlu alanlar dolu mu? (database.host, database.name, DB_PASSWORD vs.)
// 2) Değerler mantıklı mı? (port 1-65535 arasında mı, timeout sıfırdan büyük mü)
//
// Hata mesajları ayarın ADI'nı söylüyor ama DEĞERİ'ni yazmıyor — şifre
// gibi gizli bir değer yanlışlıkla log'a düşmesin diye (ADR-0036).
func (c Config) validate() error {
	var missing []string

	if c.Database.Host == "" {
		missing = append(missing, "database.host")
	}
	if c.Database.Name == "" {
		missing = append(missing, "database.name")
	}
	if c.Database.User == "" {
		missing = append(missing, "database.user")
	}
	if c.Secrets.DatabasePassword == "" {
		missing = append(missing, "DB_PASSWORD (ortam değişkeni)")
	}

	if len(missing) > 0 {
		return fmt.Errorf("%w: şu zorunlu ayarlar boş: %s",
			ErrInvalid, strings.Join(missing, ", "))
	}

	if c.Server.Port < 1 || c.Server.Port > 65535 {
		return fmt.Errorf("%w: server.port 1-65535 aralığında olmalı", ErrInvalid)
	}
	if c.Database.Port < 1 || c.Database.Port > 65535 {
		return fmt.Errorf("%w: database.port 1-65535 aralığında olmalı", ErrInvalid)
	}
	if c.Database.MaxConnections < 1 {
		return fmt.Errorf("%w: database.max_connections en az 1 olmalı", ErrInvalid)
	}
	if c.Server.ShutdownTimeout <= 0 {
		return fmt.Errorf("%w: server.shutdown_timeout sıfırdan büyük bir süre olmalı (örnek: 15s)",
			ErrInvalid)
	}
	if !validLogLevel(c.Log.Level) {
		return fmt.Errorf("%w: log.level şunlardan biri olmalı: debug, info, warn, error",
			ErrInvalid)
	}

	return nil
}

// validLogLevel, verilen log seviyesinin kabul edilebilir olup olmadığına bakıyor.
// Sadece dört seviye var: debug, info, warn, error. Başka bir şey yazarsan hata.
func validLogLevel(s string) bool {
	switch s {
	case "debug", "info", "warn", "error":
		return true
	}
	return false
}

// DatabaseURL, veritabanına bağlanmak için gereken bağlantı dizesini üretiyor.
// Mesela: postgres://fullentegre:sifre123@localhost:5432/fullentegre?sslmode=disable
// Şifre bu dizenin içinde olduğu için bu değer asla log'a yazılmaz (ADR-0036).
func (c Config) DatabaseURL() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		c.Database.User,
		c.Secrets.DatabasePassword,
		c.Database.Host,
		c.Database.Port,
		c.Database.Name,
		c.Database.SSLMode,
	)
}

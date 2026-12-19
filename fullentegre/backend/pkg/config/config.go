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
	"net"
	"net/url"
	"strconv"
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
	Server     Server     `mapstructure:"server"`
	Database   Database   `mapstructure:"database"`
	Log        Log        `mapstructure:"log"`
	Token      Token      `mapstructure:"token"`
	HTTPClient HTTPClient `mapstructure:"http_client"`
	Sync       Sync       `mapstructure:"sync"`
	Category   Category   `mapstructure:"category"`
	Secrets    Secrets    `mapstructure:"-"`
}

// HTTPClient, dış servislere giden isteklerin dayanıklılık ayarları
// (ADR-0021). Kodda pazaryeri adı geçmiyor: her kaynak Sources haritasında
// kendi adıyla duruyor, böylece yeni bir pazaryeri eklendiğinde kod
// değişmiyor.
//
//	Defaults  kaynağa özel ayar verilmediğinde uygulanan değerler
//	Sources   kaynak adı -> o kaynağın ayarları ("trendyol", "hepsiburada", ...)
type HTTPClient struct {
	Defaults HTTPClientDefaults          `mapstructure:"defaults"`
	Sources  map[string]HTTPClientSource `mapstructure:"sources"`
}

// HTTPClientDefaults, bütün kaynaklar için geçerli taban ayarlar.
// Timeout: tek denemenin süre sınırı.
// RetryMax: ilk denemeden SONRAKİ deneme sayısı.
// RetryWaitMin / RetryWaitMax: geri çekilme aralığı.
type HTTPClientDefaults struct {
	Timeout      time.Duration `mapstructure:"timeout"`
	RetryMax     int           `mapstructure:"retry_max"`
	RetryWaitMin time.Duration `mapstructure:"retry_wait_min"`
	RetryWaitMax time.Duration `mapstructure:"retry_wait_max"`
}

// HTTPClientSource, tek bir kaynağın kendi ayarları. Sıfır bırakılan alan
// için varsayılan kullanılıyor.
//
// RequestsPerSecond ve Burst pazaryerinin kendi istek sınırından geliyor;
// BreakerThreshold devrenin açılması için gereken üst üste hata sayısı.
type HTTPClientSource struct {
	RequestsPerSecond float64       `mapstructure:"requests_per_second"`
	Burst             int           `mapstructure:"burst"`
	BreakerThreshold  uint32        `mapstructure:"breaker_threshold"`
	BreakerTimeout    time.Duration `mapstructure:"breaker_timeout"`
	Timeout           time.Duration `mapstructure:"timeout"`
}

// Token, JWT jetonlarının ömür ayarları (ADR-0036 kural 2).
// AccessTTL: access jetonu kaç süre geçerli (kısa — 15 dk).
// RefreshTTL: refresh jetonu kaç süre geçerli (uzun — 7 gün).
// İmza anahtarının kendisi gizli olduğu için burada değil, Secrets.JWTSecret'ta.
type Token struct {
	AccessTTL  time.Duration `mapstructure:"access_ttl"`
	RefreshTTL time.Duration `mapstructure:"refresh_ttl"`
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

// MinJWTSecretBytes, JWT imza anahtarının en kısa uzunluğu (bayt).
//
// HS256 anahtarı kısa olursa imza kaba kuvvetle bulunabiliyor ve saldırgan
// istediği kullanıcı adına jeton üretebiliyor. 32 bayt, HS256'nın kendi
// çıktı uzunluğu; RFC 7518 §3.2 de en az bu kadarını istiyor.
const MinJWTSecretBytes = 32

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

	// Senkron aralıkları (ADR-0023): açık sipariş 10 sn, kapalı 60 sn.
	v.SetDefault("sync.open_order_interval", 10*time.Second)
	v.SetDefault("sync.closed_order_interval", 60*time.Second)
	// Kategori ağacı sık değişmiyor: günde bir tur yetiyor.
	v.SetDefault("sync.category_tree_interval", 24*time.Hour)
	v.SetDefault("sync.product_dispatch_interval", 30*time.Second)
	v.SetDefault("sync.dispatch_result_interval", 60*time.Second)
	v.SetDefault("sync.listing_reconcile_interval", 5*time.Minute)
	// Mağazanın tamamı okunuyor: dört pazaryerinde onlarca istek.
	// Saatte bir tur yetiyor; pazaryerinde yeni ilan açılması
	// dakikalık bir olay değil.
	v.SetDefault("sync.listing_pull_interval", time.Hour)

	v.SetDefault("database.host", "localhost")
	v.SetDefault("database.port", 5432)
	v.SetDefault("database.name", "fullentegre")
	v.SetDefault("database.user", "fullentegre")
	v.SetDefault("database.max_connections", 20)
	v.SetDefault("database.ssl_mode", "disable")

	v.SetDefault("log.level", "info")

	v.SetDefault("token.access_ttl", 15*time.Minute)
	v.SetDefault("token.refresh_ttl", 168*time.Hour) // 7 gün

	// Dış istek ayarları (ADR-0021). Kaynak başına ayar config.yaml'dan
	// geliyor; burada yalnız taban değerler var çünkü kaynak listesi koda
	// gömülmüyor.
	v.SetDefault("http_client.defaults.timeout", 30*time.Second)
	v.SetDefault("http_client.defaults.retry_max", 3)
	v.SetDefault("http_client.defaults.retry_wait_min", 500*time.Millisecond)
	v.SetDefault("http_client.defaults.retry_wait_max", 5*time.Second)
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
	if c.Secrets.JWTSecret == "" {
		missing = append(missing, "JWT_SECRET (ortam değişkeni)")
	}
	if c.Secrets.EncryptionKey == "" {
		missing = append(missing, "ENCRYPTION_KEY (ortam değişkeni)")
	}

	if len(missing) > 0 {
		return fmt.Errorf("%w: şu zorunlu ayarlar boş: %s",
			ErrInvalid, strings.Join(missing, ", "))
	}

	// Değerin kendisi mesaja yazılmıyor; yalnız adı ve beklenen uzunluk.
	if len(c.Secrets.JWTSecret) < MinJWTSecretBytes {
		return fmt.Errorf("%w: JWT_SECRET (ortam değişkeni) en az %d bayt olmalı; "+
			"üretmek için: openssl rand -base64 48", ErrInvalid, MinJWTSecretBytes)
	}

	// ŞİFRESİZ BAĞLANTI YALNIZ AYNI MAKİNEDE.
	//
	// sslmode=disable iken veritabanı şifresi ve bütün veriler ağda düz metin
	// gidiyor. Aynı makinede (localhost) ya da Docker'ın iç ağında ("postgres"
	// servis adı) bu sorun değil; başka bir makineye bağlanırken ağı dinleyen
	// herkes şifreyi okur. Uyarı log'a yazılıp geçilseydi kimse görmezdi;
	// program açılmıyor ve ne yapılacağını söylüyor.
	if insecureSSLMode(c.Database.SSLMode) && !localDatabaseHost(c.Database.Host) {
		return fmt.Errorf("%w: database.ssl_mode %q iken veritabanı yalnız aynı makinede "+
			"(localhost, 127.0.0.1, ::1) ya da Docker içinde (postgres) olabilir; "+
			"başka bir makinedeki veritabanı için database.ssl_mode: require "+
			"(ya da verify-full) yazın", ErrInvalid, c.Database.SSLMode)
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
	// Sıfır ya da negatif aralık zamanlayıcıyı anında sonsuz döngüye sokar.
	if c.Sync.OpenOrderInterval <= 0 || c.Sync.ClosedOrderInterval <= 0 ||
		c.Sync.CategoryTreeInterval <= 0 ||
		c.Sync.ProductDispatchInterval <= 0 ||
		c.Sync.DispatchResultInterval <= 0 ||
		c.Sync.ListingReconcileInterval <= 0 ||
		c.Sync.ListingPullInterval <= 0 {
		return fmt.Errorf("sync aralıkları sıfırdan büyük olmalı")
	}
	if c.Token.AccessTTL <= 0 || c.Token.RefreshTTL <= 0 {
		return fmt.Errorf("%w: token.access_ttl ve token.refresh_ttl sıfırdan büyük olmalı", ErrInvalid)
	}
	if c.Token.RefreshTTL <= c.Token.AccessTTL {
		return fmt.Errorf("%w: token.refresh_ttl, access_ttl'den büyük olmalı", ErrInvalid)
	}
	if !validLogLevel(c.Log.Level) {
		return fmt.Errorf("%w: log.level şunlardan biri olmalı: debug, info, warn, error",
			ErrInvalid)
	}

	// Dış istek ayarları. Anlamsız bir değer sessizce kabul edilirse sorun
	// ancak üretimde, pazaryerine istek atılırken anlaşılır.
	if c.HTTPClient.Defaults.Timeout <= 0 {
		return fmt.Errorf("%w: http_client.defaults.timeout sıfırdan büyük bir süre olmalı (örnek: 30s)",
			ErrInvalid)
	}
	if c.HTTPClient.Defaults.RetryMax < 0 {
		return fmt.Errorf("%w: http_client.defaults.retry_max negatif olamaz", ErrInvalid)
	}
	if c.HTTPClient.Defaults.RetryWaitMin <= 0 || c.HTTPClient.Defaults.RetryWaitMax <= 0 {
		return fmt.Errorf("%w: http_client.defaults.retry_wait_min ve retry_wait_max sıfırdan büyük olmalı",
			ErrInvalid)
	}
	if c.HTTPClient.Defaults.RetryWaitMax < c.HTTPClient.Defaults.RetryWaitMin {
		return fmt.Errorf("%w: http_client.defaults.retry_wait_max, retry_wait_min'den küçük olamaz",
			ErrInvalid)
	}
	for name, s := range c.HTTPClient.Sources {
		if s.RequestsPerSecond < 0 {
			return fmt.Errorf("%w: http_client.sources.%s.requests_per_second negatif olamaz",
				ErrInvalid, name)
		}
		if s.Burst < 0 {
			return fmt.Errorf("%w: http_client.sources.%s.burst negatif olamaz", ErrInvalid, name)
		}
		if s.Timeout < 0 {
			return fmt.Errorf("%w: http_client.sources.%s.timeout negatif olamaz", ErrInvalid, name)
		}
		if s.BreakerTimeout < 0 {
			return fmt.Errorf("%w: http_client.sources.%s.breaker_timeout negatif olamaz",
				ErrInvalid, name)
		}
	}

	return nil
}

// insecureSSLMode, bağlantıyı şifrelemeyen sslmode değerlerini tanır.
// Boş değer pgx'te "prefer" sayılıyor; o da sunucu istemezse şifresiz
// bağlanıyor, ama varsayılan "disable" olduğu için boş buraya gelmez.
func insecureSSLMode(mode string) bool {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "disable", "allow":
		return true
	}
	return false
}

// localDatabaseHost, şifresiz bağlantının kabul edildiği adresler: aynı
// makine ve Docker Compose'daki veritabanı servisinin adı.
func localDatabaseHost(host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	switch h {
	case "localhost", "postgres":
		return true
	}
	if ip := net.ParseIP(h); ip != nil {
		return ip.IsLoopback()
	}
	return false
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
//
// DİZE ELLE BİRLEŞTİRİLMİYOR. Şifrede "@", ":", "/", "?" ya da "#" varsa
// fmt.Sprintf ile kurulan adres bozuluyordu: "@" şifreyi ikiye bölüp kalanı
// sunucu adı sanıyordu. url.URL her parçayı kendi kuralına göre kaçırıyor.
func (c Config) DatabaseURL() string {
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(c.Database.User, c.Secrets.DatabasePassword),
		Host:     net.JoinHostPort(c.Database.Host, strconv.Itoa(c.Database.Port)),
		Path:     "/" + c.Database.Name,
		RawQuery: url.Values{"sslmode": []string{c.Database.SSLMode}}.Encode(),
	}
	return u.String()
}

// Sync, senkronizasyon aralıkları (ADR-0023).
//
// Panelde gösterilmiyor; kullanıcının ilgilenmesi gereken bir şey değil.
// Tedarikçi aralığı aksine veritabanında ve panelden ayarlanıyor, çünkü
// tedarikçi başına gerçekten değişiyor.
type Sync struct {
	// OpenOrderInterval, durumu daha değişebilecek siparişlerin çekilme
	// aralığı. Kargocu paketi okuttuğunda panelin ne kadar sürede
	// güncelleneceğini bu belirliyor.
	OpenOrderInterval time.Duration `mapstructure:"open_order_interval"`

	// ClosedOrderInterval, kapanmış siparişlerin mutabakat aralığı. Kapalı
	// sipariş bir kez çekiliyor; bu tur yalnız kaçanı yakalamak için.
	ClosedOrderInterval time.Duration `mapstructure:"closed_order_interval"`

	// CategoryTreeInterval, pazaryeri kategori ağacının tazelenme aralığı
	// (ADR-0044). Ağaç günlerce değişmiyor; sık çekmenin karşılığı yok.
	CategoryTreeInterval time.Duration `mapstructure:"category_tree_interval"`

	// ProductDispatchInterval, bekleyen gönderim işlerinin kuyruktan
	// alınma aralığı (change 20). Kullanıcı "pazaryerine gönder"
	// dedikten sonra işin ne kadar sürede başlayacağını bu belirliyor.
	ProductDispatchInterval time.Duration `mapstructure:"product_dispatch_interval"`

	// DispatchResultInterval, takip anahtarıyla sonuç sorma aralığı
	// (change 20). Pazaryerleri işi saniyeler değil dakikalar içinde
	// bitiriyor; daha sık sormak boşuna istek.
	DispatchResultInterval time.Duration `mapstructure:"dispatch_result_interval"`

	// ListingReconcileInterval, ilanların ham statüsünün tazelenme
	// aralığı (change 20). Onay süreci dört pazaryerinde de
	// belgelenmemiş; bu tur hiç bitmiyor ve ilanın yaşına göre
	// kendi içinde seyreliyor.
	ListingReconcileInterval time.Duration `mapstructure:"listing_reconcile_interval"`

	// ListingPullInterval, pazaryerindeki ilanların çekilme aralığı
	// (change 20 · 11.2).
	//
	// MUTABAKATTAN SEYREK: mutabakat tek tek BİZDEKİ ilanları
	// soruyor, bu tur MAĞAZANIN TAMAMINI okuyor — Hepsiburada'da yedi
	// statü, Trendyol ve Pazarama'da iki havuz, her biri sayfa sayfa.
	// Sık koşmak hız sınırını o isteklerle doldurur ve gönderim sıra
	// bekler.
	ListingPullInterval time.Duration `mapstructure:"listing_pull_interval"`
}

// Category, kategori servisinin ayarları (ADR-0044).
type Category struct {
	// MappingFile, uç kategori eşleşme verisinin dosya yolu.
	//
	// BOŞ BIRAKILABİLİR: o zaman yükleme yapılmıyor ve servis eşleşmesiz
	// çalışıyor — ağaç gezilebiliyor, eşleşme kolonu boş görünüyor.
	// Biçim: modules/catalog/seed/README.md
	MappingFile string `mapstructure:"mapping_file"`

	// NoteFile, uç kategori uyarılarının okunacağı CSV dosyasının yolu.
	//
	// BOŞ BIRAKILABİLİR: uyarı dosyası zorunlu değil. Yol verilmezse uyarı
	// okunmuyor, eşleşme uyarısız yükleniyor (ADR-0046 §6).
	NoteFile string `mapstructure:"note_file"`
}

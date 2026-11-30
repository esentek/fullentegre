// ROL:     COMPOSITION
//          Composition root. Her şeyin kurulduğu ve birbirine bağlandığı tek
//          yer; container yok, bağlantılar elle yapılır (ADR-0015).
//          Açılış ve kapanış sırası ADR-0027.
// KALIP:   -

package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"

	"fullentegre/pkg/config"
	"fullentegre/pkg/database"
	"fullentegre/pkg/httpserver"
	"fullentegre/pkg/logger"
)

// Neden işi doğrudan main() içinde yapmıyoruz?
// Go kuralı: main() fonksiyonu hata döndüremez (return err yazamazsın).
// Hata olunca yapabileceğin tek şey os.Exit(1) ile programı öldürmek.
// Ama os.Exit, defer ile kayıtlı temizlik işlerini atlıyor — veritabanı
// bağlantısı açık kalır, loglar yazılmaz.
//
// Çözüm: işi run() fonksiyonuna taşı. run() hata döndürebildiği için
// defer'ler düzgün çalışıyor. main() sadece run()'ı çağırıyor, hata
// varsa ekrana yazıp çıkıyor. Go topluluğunun standart kalıbı
// (Mat Ryer, Bill Kennedy, Evrone, ThreeDotsLabs hepsi böyle yapıyor).
//
// run() içindeki açılış sırası (ADR-0027):
//
//	1  yapilandirma oku          eksik ayar varsa ACILMAZ
//	2  log kur
//	3  veritabani havuzunu ac
//	4  sema adimlarini uygula    basarisizsa ACILMAZ
//	5  HTTP sunucusunu baslat
//
// Her adım bir öncekine bağlı. Biri patlarsa alttakiler kurulmaz.
// Şema adımı HTTP'den önce: şema beklenen sürümde değilse istek kabul
// edilmiyor.

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "uygulama açılamadı: %v\n", err)
		os.Exit(1)
	}
}

func run() error {

	// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
	// 1 · YAPILANDIRMA
	// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
	// İlk adım yapılandırmayı okumak çünkü bundan sonra gelen her şey — log,
	// veritabanı, HTTP sunucusu — config dosyasındaki bilgilerle ayağa kalkıyor.
	// Yapılandırma olmadan hiçbiri ne yapacağını bilmiyor.
	//
	// Programın ayarlarını (veritabanı adresi, port, log seviyesi gibi)
	// config.yaml adlı bir dosyada tutuyoruz. config.Load o dosyayı okuyup
	// bütün ayarları cfg adlı tek bir struct'a dolduruyor. Programın geri
	// kalanı ayarlara hep cfg üzerinden erişiyor. configDir() ise config.yaml'ın
	// hangi klasörde aranacağını söylüyor (fonksiyonun kendisi aşağıda).
	// configDir()'i okuduktan sonra pkg/config/config.go dosyasını oku.
	cfg, err := config.Load(configDir())
	if err != nil {
		return err
	}

	// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
	// 2 · LOG
	// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
	// Program çalışırken olan her şeyi kayıt altına almak lazım — hangi
	// istek geldi, veritabanına bağlanıldı mı, bir hata oldu mu. Bu kayıtlara
	// "log" deniyor. Log sayesinde bir sorun olduğunda ne olduğunu geriye
	// dönük görebiliyoruz.
	//
	// logger.New bizim yazdığımız bir fonksiyon (pkg/logger/logger.go).
	// İçinde "zap" adlı bir kütüphaneyi kurup hazır bir logger döndürüyor.
	// cfg.Log.Level hangi seviyeden itibaren log yazılacağını söylüyor
	// (debug her şeyi yazar, error sadece hataları yazar).
	//
	// log değişkeni bundan sonra programın her yerinde log yazmak için kullanılıyor.
	log, err := logger.New(cfg.Log.Level)
	if err != nil {
		return err
	}
	// defer: bu fonksiyon (run) bittiğinde log.Sync() çağır.
	// Sync, bellekte bekleyen log satırlarını diske yazdırıyor — program
	// kapanırken son loglar kaybolmasın diye.
	defer func() { _ = log.Sync() }()

	// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
	// 3 · GRACEFUL SHUTDOWN (düzgün kapanma)
	// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
	// Program aniden ölmemeli — açık veritabanı bağlantılarını kapatmalı,
	// yarım kalan istekleri bitirmeli, logları diske yazmalı. Buna "graceful
	// shutdown" deniyor: "kapan ama önce işini topla".
	//
	// signal.NotifyContext Go'nun standart kütüphanesinden geliyor, biz yazmadık.
	// Birisi programa "kapat kendini" sinyali gönderdiğinde (Ctrl+C veya Docker
	// konteynırı durdurduğunda) bu fonksiyon o sinyali yakalayıp rootCtx'i
	// iptal ediyor. Programın geri kalanı rootCtx'i dinliyor — iptal olduğunu
	// görünce herkes düzgünce kapanıyor.
	rootCtx, cancel := signal.NotifyContext(context.Background(),
		os.Interrupt, syscall.SIGTERM)
	defer cancel()
	//
	// defer ne?
	// Go'da defer "cancel() fonksiyonunu şimdi değil, run() bittiğinde çalıştır" demek.
	// run() fonksiyonu bittiğinde (başarılı ya da hatalı fark etmez) defer ile
	// kayıtlı her şey sondan başa doğru çalışıyor. Bu dosyada üç tane var:
	//   defer cancel()           → sinyal dinleyicisini kapat
	//   defer pool.Close()       → veritabanı bağlantılarını kapat
	//   defer log.Sync()         → bellekteki logları diske yaz
	// Program nasıl kapanırsa kapansın temizlik işleri atlanamasın diye
	// defer kullanılıyor. defer olmasaydı her hata kontrolünden önce
	// elle kapatma kodu yazmamız gerekirdi.

	// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
	// 4 · VERİTABANI HAVUZU
	// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
	// log.Info bir log satırı yazıyor. zap.String ve zap.Int o satıra ek
	// bilgi ekliyor — hangi sunucuya bağlanıyoruz, hangi port, hangi veritabanı.
	// Ekrana değil log dosyasına (JSON formatında) yazılıyor.
	log.Info("veritabanı havuzu açılıyor",
		zap.String("host", cfg.Database.Host),
		zap.Int("port", cfg.Database.Port),
		zap.String("veritabani", cfg.Database.Name))

	// database.Open bizim yazdığımız fonksiyon (pkg/database/). Veritabanına
	// bir bağlantı havuzu açıyor — her istek geldiğinde yeni bağlantı açmak
	// yerine hazır bağlantılardan birini kullanıyor, iş bitince geri koyuyor.
	//
	// rootCtx neden gönderiliyor: kapanma sinyali gelirse bağlantı açma işini
	// yarıda bırakabilsin diye. rootCtx iptal olduğunda bu fonksiyon da duruyor.
	//
	// cfg.DatabaseURL() bağlantı adresini üretiyor (postgres://user:pass@host:port/db).
	// cfg.Database.MaxConnections aynı anda en fazla kaç bağlantı açık olabilir.
	// pkg/pool.go dosyasını oku.
	//    /migragate.go dosyaısnı oku.
	pool, err := database.Open(rootCtx, cfg.DatabaseURL(), cfg.Database.MaxConnections)
	if err != nil {
		return err
	}
	// run() bittiğinde bütün veritabanı bağlantılarını kapat.
	defer pool.Close()

	// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
	// 5 · ŞEMA ADIMLARI
	// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
	// Henüz hiçbir modül açılmadığı için liste boş; koşucu sıfır adımı
	// başarı sayıyor. İlk modül geldiğinde kendi migrations/ klasörünü
	// buraya veriyor (ADR-0017).
	migRes, err := database.Migrate(cfg.DatabaseURL(), moduleMigrations())
	if err != nil {
		return err
	}
	log.Info("şema adımları tamam",
		zap.Int("modul_sayisi", migRes.Modules),
		zap.Strings("guncellenen_moduller", migRes.AppliedModules))

	// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
	// 6 · HTTP SUNUCUSU
	// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
	// Buraya kadar her şey hazırlandı: ayarlar okundu, log kuruldu, veritabanı
	// açıldı, tablolar güncellendi. Şimdi dış dünyadan istek kabul edecek HTTP
	// sunucusunu başlatıyoruz. Masaüstü, web ve mobil arayüzler bu sunucuya
	// istek gönderiyor.
	//
	// httpserver.New bizim yazdığımız fonksiyon (pkg/httpserver/).
	// Options ile ayarları veriyoruz: hangi port, kapanma süresi, logger ve
	// sağlık kontrolü (readiness — veritabanı cevap veriyor mu).
	// srv bu sunucuyu temsil eden değişken — başlatma ve kapatma hep srv üzerinden.
	srv := httpserver.New(httpserver.Options{
		Port:            cfg.Server.Port,
		ShutdownTimeout: cfg.Server.ShutdownTimeout,
		Logger:          log,
		Health:          readiness{pool: pool}, // readiness ne? aşağıda açıklanıyor
	})

	// Modüller buraya kurulacak; şimdilik hiçbiri yok.
	// srv.API() sürümlenmiş grubu veriyor (ADR-0035).

	// srv.Run sunucuyu başlatıyor ve rootCtx iptal olana kadar (Ctrl+C veya
	// Docker durdurma) istek kabul ediyor. Kapanma sinyali gelince açık
	// isteklere ShutdownTimeout kadar süre verip düzgünce kapanıyor.
	// Detay için pkg/httpserver/ klasöründeki dosyaları sırayla oku:
	//   1. server.go   — sunucuyu kuran ve başlatan ana dosya
	//   2. health.go   — sağlık kontrolü uçları (/health/ready, /health/live)
	//   3. recover.go  — beklenmeyen hata (panic) olursa sunucuyu ayakta tutan koruma
	if err := srv.Run(rootCtx); err != nil {
		return err
	}

	log.Info("uygulama kapandı")
	return nil
}

// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
// YARDIMCI FONKSİYONLAR
// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

// configDir: config.yaml dosyasının hangi klasörde aranacağını döndürüyor.
// Bu fonksiyonun ne yaptığını ve CONFIG_DIR'ın ne olduğunu anlamak için
// önce Docker'ın çalışma mantığını öğrenmek lazım. Dockerfile dosyasına bak.
func configDir() string {
	if dir := os.Getenv("CONFIG_DIR"); dir != "" {
		return dir
	}
	return "."
}

// moduleMigrations: bütün modüllerin şema adımlarını (migration dosyalarını)
// topluyor. Her yeni modül geldiğinde kendi migrations/ klasörünü bu listeye
// ekleyecek. Şu an hiçbir modül olmadığı için nil dönüyor — bu hata değil,
// program şema adımı olmadan da açılabiliyor (ADR-0017).
func moduleMigrations() []database.ModuleMigrations {
	return nil
}

// readiness: veritabanının sağlıklı olup olmadığını kontrol eden yapı.
//
// Docker belirli aralıklarla /health/ready adresine istek atıyor. Atmasının
// sebebi veritabanının ayakta olup olmadığını öğrenmek. Bunun için veritabanı
// havuzunu (pool) HTTP sunucusunun ayarlarına göndermemiz gerekiyor ki Docker
// bu adrese istek attığında pool üzerinden veritabanına ping atılabilsin.
// Bu struct tam o işi yapıyor: pool'u sarmalıyor, yukarıda httpserver.New'in
// Health ayarına veriliyor (Health: readiness{pool: pool}).
type readiness struct {
	pool *database.Pool
}

// Bu fonksiyonun ne zaman ve nasıl tetiklendiği pkg/httpserver/health.go'da
// açıklanıyor. Kısaca: Docker /health/ready'ye istek atıyor → health.go
// içindeki checker.Ready() bu fonksiyonu çağırıyor → veritabanına ping atıyor.
func (r readiness) Ready(ctx context.Context) error {
	if r.pool == nil {
		return errors.New("veritabanı havuzu kurulmadı")
	}
	return r.pool.Health(ctx)
}

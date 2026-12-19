// ROL:     COMPOSITION
//          Composition root. Her şeyin kurulduğu ve birbirine bağlandığı tek
//          yer; container yok, bağlantılar elle yapılır (ADR-0015).
//          Açılış ve kapanış sırası ADR-0027.
// KALIP:   -

package main

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"fullentegre/modules/account"
	"fullentegre/modules/catalog"
	"fullentegre/modules/identity"
	"fullentegre/modules/listing"
	"fullentegre/modules/order"
	"fullentegre/modules/partners"
	"fullentegre/pkg/config"
	"fullentegre/pkg/database"
	"fullentegre/pkg/httpclient"
	"fullentegre/pkg/httpserver"
	"fullentegre/pkg/logger"
	"fullentegre/pkg/scheduler"
	"fullentegre/pkg/token"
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

	// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
	// 6.5 · MODÜLLER
	// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

	// Jeton yöneticisi: access ve refresh jetonlarını üretip doğrulayan nesne.
	tokenMgr, err := token.NewManager(
		cfg.Secrets.JWTSecret, cfg.Token.AccessTTL, cfg.Token.RefreshTTL)
	if err != nil {
		return fmt.Errorf("jeton yöneticisi kurulamadı: %w", err)
	}

	// SIFRELEME_ANAHTARI base64 kodlu 32 baytlık bir anahtardır (ADR-0022);
	// örneğin `openssl rand -base64 32` çıktısı 44 karakterdir. Ham string
	// değil, çözülmüş 32 bayt verilir.
	encKey, err := base64.StdEncoding.DecodeString(cfg.Secrets.EncryptionKey)
	if err != nil {
		return fmt.Errorf("ENCRYPTION_KEY base64 çözülemedi: %w", err)
	}

	// Dış servislere giden isteklerin ortak taşıma katmanı (ADR-0021). Tek bir
	// örnek kurulup paylaştırılıyor: devre kesici ve hız sınırı sayım
	// tuttuğu için her modülün ayrı istemci açması ikisini de işlevsiz
	// kılardı.
	outbound := httpclient.New(outboundOptions(cfg.HTTPClient))

	// Bütün modülleri kur, sonra rotalarını tek seferde kaydet.
	mods, err := newModuleSet(pool.Pool, tokenMgr, encKey, outbound, log)
	if err != nil {
		return err
	}
	mods.registerRoutes(srv.API())

	// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
	// 6.6 · İLK KURULUM (SEED)
	// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
	// Seed adımları veritabanına yazdığı için rota kaydından ayrı duruyor;
	// newModuleSet havuzsuz da çağrılabiliyor (openapi uyum testi böyle
	// yapıyor), ama seed çağrılamaz.

	// Sistemde hiç kullanıcı yoksa admin oluştur (ADR-0038). Admin bilgileri
	// ortam değişkenlerinden okunur. Üçü de doluysa seed çalışır; biri bile
	// boşsa atlanır — üretimde kontrollü oluşturulsun.
	if first, last, pass := os.Getenv("ADMIN_FIRST_NAME"),
		os.Getenv("ADMIN_LAST_NAME"),
		os.Getenv("ADMIN_PASSWORD"); first != "" && last != "" && pass != "" {
		if err := mods.identity.SeedAdmin(rootCtx, first, last, pass); err != nil {
			log.Error("admin seed başarısız", zap.Error(err))
		} else {
			log.Info("admin seed kontrol edildi")
		}
	}

	// Firma kaydı yoksa seed oluştur.
	if title := os.Getenv("OWNER_TITLE"); title != "" {
		taxOffice := os.Getenv("OWNER_TAX_OFFICE")
		taxNumber := os.Getenv("OWNER_TAX_NUMBER")
		if err := mods.partners.SeedOwner(rootCtx, title, taxOffice, taxNumber); err != nil {
			log.Error("firma seed başarısız", zap.Error(err))
		} else {
			log.Info("firma seed kontrol edildi")
		}
	}

	// KATEGORİ EŞLEŞME VERİSİ (ADR-0044 §7).
	//
	// Eşleşme servis çalışırken üretilmiyor, dosyadan yükleniyor. Yol
	// verilmezse yükleme atlanıyor ve servis eşleşmesiz çalışıyor: ağaç
	// gezilebiliyor, eşleşme kolonu boş görünüyor.
	//
	// YÜKLEME HATASI UYGULAMAYI DÜŞÜRMÜYOR. Eşleşme olmadan da ürün
	// eklenebiliyor; düşürmek, çalışan bir kurulumu bozuk bir veri
	// dosyası yüzünden kapatmak olurdu.
	if mappingPath := cfg.Category.MappingFile; mappingPath != "" {
		if f, err := os.Open(mappingPath); err != nil {
			log.Error("kategori eşleşme dosyası açılamadı",
				zap.String("yol", mappingPath), zap.Error(err))
		} else {
			// UYARI DOSYASI AYRI VE ZORUNLU DEĞİL (ADR-0046 §6). Yolu
			// verilmemişse ya da açılamıyorsa eşleşme yine yükleniyor;
			// uyarı olmadan da ağaç çalışıyor.
			var notes *os.File
			if notePath := cfg.Category.NoteFile; notePath != "" {
				notes, err = os.Open(notePath)
				if err != nil {
					log.Error("kategori uyarı dosyası açılamadı",
						zap.String("yol", notePath), zap.Error(err))
					notes = nil
				}
			}

			// nil *os.File, nil olmayan bir io.Reader arayüzü üretiyor;
			// değişken ancak dosya gerçekten açıldıysa arayüze konuyor.
			var noteReader io.Reader
			if notes != nil {
				noteReader = notes
			}

			res, err := mods.catalog.ImportCategoryMappings(rootCtx, f,
				noteReader)
			_ = f.Close()
			if notes != nil {
				_ = notes.Close()
			}
			if err != nil {
				log.Error("kategori eşleşmesi yüklenemedi", zap.Error(err))
			} else {
				log.Info("kategori eşleşmesi yüklendi",
					zap.Int("okunan", res.Written),
					zap.Int("toplam", res.Total),
					zap.Int("uyari_okunan", res.NotesWritten),
					zap.Int("uyari_toplam", res.NotesTotal))
			}
		}
	}

	// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
	// 6.7 · SİPARİŞ SENKRONU
	// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
	// Zamanlayıcı bir DRIVING ADAPTER: uygulamayı dışarıdan bir istek
	// beklemeden harekete geçiriyor (ADR-0023). Açık sipariş listesi 10
	// saniyede bir çekiliyor; kargocu paketi okuttuğunda ya da satıcı
	// pazaryerinin kendi panelinden durumu değiştirdiğinde panel bir tur
	// sonra güncelleniyor.
	//
	// Hedefler HER TURDA veritabanından okunuyor: panelden yeni satıcı ya da
	// yeni bağlantı eklenince yeniden başlatma gerekmiyor.
	// syncJobFor, bir tur işi kurar. İki tur aynı gövdeyi paylaşıyor; fark
	// yalnız hangi modül metodunun çağrıldığı.
	syncJobFor := func(roundName string, runRound func(context.Context, order.SyncTarget) (order.SyncOutcome, error)) func(context.Context) error {
		return func(ctx context.Context) error {
			targets, err := mods.order.SyncTargets(ctx)
			if err != nil {
				return err
			}
			for _, t := range targets {
				// Bir pazaryerindeki arıza diğerlerini durdurmuyor: hata
				// loglanıp sıradaki hedefe geçiliyor.
				res, err := runRound(ctx, t)
				if err != nil {
					// Hata olsa bile çekilenler yazılmış olabilir: handler
					// tamamlanan dilimleri koruyup hatayı birlikte
					// döndürüyor (ADR-0023 kural 3).
					log.Warn("sipariş çekilemedi",
						zap.String("tur", roundName),
						zap.String("satici", t.SellerID),
						zap.String("pazaryeri", string(t.Marketplace)),
						zap.Int("yazilan", res.Fetched),
						zap.Error(err))
					continue
				}
				if res.Skipped {
					continue // açık siparişimiz yok; sorulacak bir şey de yok
				}

				// Yazılamayan siparişler burada loglanıyor: application/
				// katmanı altyapı kütüphanesi import edemediği için
				// (ADR-0006) handler bunları veri olarak döndürüyor.
				if len(res.Failed) > 0 {
					log.Warn("bazı siparişler yazılamadı",
						zap.String("tur", roundName),
						zap.String("satici", t.SellerID),
						zap.String("pazaryeri", string(t.Marketplace)),
						zap.Strings("siparis_no", res.Failed))
				}

				// Kayıp tespiti atlandıysa sessiz geçilmiyor: adapter
				// kapsadığı aralığı bildirmiyor demektir ve düzeltilmesi
				// gereken bir eksiktir. Atlamanın kendisi doğru karar —
				// sınırsız tespit canlı siparişi iptal eder.
				if res.MissingSkipped {
					log.Warn("kayıp paket tespiti atlandı: tur kapsadığı aralığı bildirmedi",
						zap.String("tur", roundName),
						zap.String("satici", t.SellerID),
						zap.String("pazaryeri", string(t.Marketplace)))
				}
				if res.Fetched > 0 || res.HasMore {
					log.Debug("sipariş turu",
						zap.String("tur", roundName),
						zap.String("satici", t.SellerID),
						zap.String("pazaryeri", string(t.Marketplace)),
						zap.Int("cekilen", res.Fetched),
						zap.Bool("devam_var", res.HasMore))
				}
			}
			return nil
		}
	}

	orderSync := scheduler.New("siparis-senkronu", cfg.Sync.OpenOrderInterval,
		syncJobFor("acik", mods.order.SyncOnce), log)
	go orderSync.Run(rootCtx)

	// KAPALI SİPARİŞ TURU (ADR-0023). Açık turdan ayrı bir iş çünkü penceresi
	// ve sıklığı ayrı: bu tur kendi en eski açık siparişimize kadar inip
	// "kargoya mı verildi, iptal mi edildi" diye soruyor. 10 saniyede bir
	// sormak gereksiz yük; 60 saniye yeterli.
	//
	// Bu iş olmadan uzun bekleyen sipariş hiç kapanmıyordu: açık tur yalnız
	// son değişiklikleri alıyor.
	closedSync := scheduler.New("kapali-siparis-senkronu", cfg.Sync.ClosedOrderInterval,
		syncJobFor("kapali", mods.order.SyncClosedOnce), log)
	go closedSync.Run(rootCtx)

	// KATEGORİ AĞACI TURU (ADR-0044, ADR-0047). Günde bir: pazaryeri
	// kategori ağaçları günlerce değişmiyor ve sık çekmenin karşılığı yok.
	//
	// DÖRT PAZARYERİ DE ÇEKİLİYOR ve biri düşerse tur durmuyor: her
	// pazaryeri kendi satırını günlüğe yazıyor (ADR-0047 §6).
	//
	// İlk tur açılışta hemen koşuyor. Ağaç boşsa o tur ilk çekim sayılıyor
	// ve değişiklik defterine satır yazılmıyor: boş ağaç "hiçbiri yoktu"
	// demek değil.
	categorySync := scheduler.New("kategori-agaci-senkronu",
		cfg.Sync.CategoryTreeInterval,
		func(ctx context.Context) error {
			for _, res := range mods.catalog.SyncAllCategoryTrees(ctx) {
				if res.Failure != "" {
					// TUR DÜŞMÜYOR: hata günlüğe yazılıyor ve diğer
					// pazaryerleri çekilmeye devam ediyor.
					log.Warn("kategori agaci cekilemedi",
						zap.String("pazaryeri", res.Marketplace),
						zap.String("sebep", res.Failure))
					continue
				}
				log.Info("kategori agaci senkronlandi",
					zap.String("pazaryeri", res.Marketplace),
					zap.Int("kategori", res.CategoryCount),
					zap.Int("degisiklik", res.ChangeCount),
					zap.Bool("ilk_cekim", res.FirstRun))
			}
			return nil
		}, log)
	go categorySync.Run(rootCtx)

	// ── ÜRÜN GÖNDERİM BORU HATTI (change 20, ADR-0053, ADR-0054) ──
	//
	// DÖRT AYRI TUR, DÖRT AYRI SORU:
	//   1. gönderici    — "kuyrukta iş var mı, gönder"
	//   2. sonuç okuyan — "takip anahtarıyla istek işlendi mi"
	//   3. mutabakat    — "BİZDEKİ ilan pazaryerinde hangi statüde"
	//   4. ilan çekme   — "mağazada BİZDE OLMAYAN ne var"
	//
	// NEDEN TEK TUR DEĞİL: takip anahtarının ömrü saatler (Trendyol ve
	// Pazarama'da dört saat), onay süreci günler sürüyor ve dört
	// pazaryerinde de onay süresi BELGELENMEMİŞ. n11 belgesi ürün
	// onayının iş kaydından öğrenilemeyeceğini açıkça yazıyor. Tek
	// turda yapılsaydı gönderici cevabı beklerken kuyruğun geri kalanı
	// dururdu.
	dispatchSync := scheduler.New("urun-gonderimi",
		cfg.Sync.ProductDispatchInterval,
		mods.listing.DispatchProductsOnce, log)
	go dispatchSync.Run(rootCtx)

	resultSync := scheduler.New("gonderim-sonucu",
		cfg.Sync.DispatchResultInterval,
		mods.listing.ReadDispatchResultsOnce, log)
	go resultSync.Run(rootCtx)

	listingSync := scheduler.New("ilan-mutabakati",
		cfg.Sync.ListingReconcileInterval,
		mods.listing.ReconcileListingsOnce, log)
	go listingSync.Run(rootCtx)

	// 4 · İLAN ÇEKME — "mağazada BİZDE OLMAYAN ne var" (change 20 · 11).
	//
	// NEDEN MUTABAKAT YETMİYOR: mutabakat turu bizdeki ilan
	// satırlarını tek tek soruyor, yani bizde karşılığı olmayan bir
	// ilanı HİÇ göremiyor. Pazaryerinde ZATEN açılmış yüzlerce ilan
	// ancak bu turla bulunuyor; bulunan ilan "bağlanmamış ilanlar"
	// listesine düşüyor ve kullanıcı onu elle bir varyanta bağlıyor.
	//
	// ARALIK ÖTEKİLERDEN SEYREK: bu tur mağazanın TAMAMINI okuyor.
	pullSync := scheduler.New("ilan-cekme",
		cfg.Sync.ListingPullInterval,
		mods.listing.PullChannelListingsOnce, log)
	go pullSync.Run(rootCtx)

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
// MODÜLLER
// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

// moduleSet, açılışta kurulan modüllerin tamamı. Kurma (newModuleSet) ile rota
// kaydı (registerRoutes) ayrı tutuluyor; açılışta ikisi sırayla çağrılıyor.
type moduleSet struct {
	identity *identity.Module
	partners *partners.Module
	account  *account.Module
	order    *order.Module
	catalog  *catalog.Module
	listing  *listing.Module
}

// newModuleSet, bütün modülleri kurar (ADR-0015: elle bağlama, container yok).
//
// pool nil verilebilir: rota tablosunu kurmak veritabanına dokunmuyor, yalnız
// "hangi path hangi handler'a gider" eşlemesi yapılıyor. openapi uyum testi
// bundan faydalanıp modülleri veritabanı olmadan kurup rotaları sayıyor
// (openapi_test.go). Seed ve istek işleme gerçek bir havuz istiyor.
func newModuleSet(
	pool *pgxpool.Pool,
	tokens *token.Manager,
	encKey []byte,
	outbound *httpclient.Client,
	log *zap.Logger,
) (moduleSet, error) {
	accountMod, err := account.New(account.Deps{
		Pool:          pool,
		EncryptionKey: encKey,
		HTTPClient:    outbound,
	})
	if err != nil {
		return moduleSet{}, fmt.Errorf("account modülü kurulamadı: %w", err)
	}

	// İş ortağı silinmeden önce pazaryeri bağlantısı soruluyor (ADR-0012):
	// bağlantısı duran iş ortağı silinirse şifreli kimlik bilgisi sahipsiz
	// kalır. account bu yüzden partners'tan ÖNCE kuruluyor.
	partnersMod := partners.New(partners.Deps{Pool: pool, Connections: accountMod})

	orderMod, err := order.New(order.Deps{
		Pool:       pool,
		HTTPClient: outbound,
		Partners:   partnersMod,
		Accounts:   accountMod,
	})
	if err != nil {
		return moduleSet{}, fmt.Errorf("order modülü kurulamadı: %w", err)
	}

	// Katalog tedarikçi listesini partners modülünden okuyor (ADR-0012);
	// kendi tedarikçi tablosunu açmıyor (ADR-0016).
	//
	// PAZARYERİ KATEGORİ AĞACI DA KATALOG'UN İÇİNDE (ADR-0045): ağacın
	// tek müşterisi Katalog ve kendi iş kuralı olan bir alan değil.
	// Taşıyıcı nil verilebilir; ağaç senkronu çalıştırılmadıkça dış
	// dünyaya dokunulmuyor.
	catalogMod, err := catalog.New(catalog.Deps{
		Pool:     pool,
		Partners: partnersMod,
		HTTP:     outbound,
		// Pazaryeri bağlantıları: eşleşme çipleri yalnız bağlı
		// pazaryerlerini sayıyor (ADR-0044).
		Accounts: accountMod,
	})
	if err != nil {
		return moduleSet{}, fmt.Errorf("catalog modülü kurulamadı: %w", err)
	}

	// LİSTELEME KATALOG'DAN SONRA KURULUYOR: ilanlanacak ürünün tarifi
	// Katalog'un dışa açık yüzünden geliyor (ADR-0055 §2).
	listingMod, err := listing.New(listing.Deps{
		Pool:     pool,
		Catalog:  catalogMod,
		Partners: partnersMod,
		HTTP:     outbound,
		// İlan satıcıya ait (ADR-0048): gönderim hedef satıcının
		// anahtarıyla gidiyor.
		Accounts: accountMod,
	})
	if err != nil {
		return moduleSet{}, fmt.Errorf("listing modülü kurulamadı: %w", err)
	}

	return moduleSet{
		identity: identity.New(identity.Deps{Pool: pool, Tokens: tokens}),
		partners: partnersMod,
		account:  accountMod,
		order:    orderMod,
		catalog:  catalogMod,
		listing:  listingMod,
	}, nil
}

// outboundOptions, yapılandırmadaki dış istek ayarlarını taşıma katmanının
// beklediği biçime çevirir.
//
// İki tip ayrı duruyor çünkü biri yapılandırma dosyasının şekli (etiketli,
// viper'ın okuduğu), diğeri paketin kendi sözleşmesi. Ortada bu çeviri olmazsa
// pkg/httpclient yapılandırma kütüphanesine bağımlı hale gelirdi.
func outboundOptions(c config.HTTPClient) httpclient.Options {
	sources := make(map[string]httpclient.SourceSettings, len(c.Sources))
	for name, s := range c.Sources {
		sources[name] = httpclient.SourceSettings{
			RequestsPerSecond: s.RequestsPerSecond,
			Burst:             s.Burst,
			BreakerThreshold:  s.BreakerThreshold,
			BreakerTimeout:    s.BreakerTimeout,
			Timeout:           s.Timeout,
		}
	}

	return httpclient.Options{
		Defaults: httpclient.Defaults{
			Timeout:      c.Defaults.Timeout,
			RetryMax:     c.Defaults.RetryMax,
			RetryWaitMin: c.Defaults.RetryWaitMin,
			RetryWaitMax: c.Defaults.RetryWaitMax,
		},
		Sources: sources,
	}
}

// guards, korunan uç öneklerinin panel haritası (ADR-0036 kural 5, ADR-0038).
//
// Hangi uç hangi panele ait kararı burada duruyor, modüllerin içinde değil:
// harita uygulamanın tamamına ait bir karar ve tek yerden okunabilmesi
// gerekiyor. Ayrıca partners ve account modülleri identity'nin middleware'ini
// import etmek zorunda kalmıyor (ADR-0012).
//
// YENİ KORUNAN UÇ ÖNEKİ EKLENİNCE BURAYA DA SATIR EKLENİR; yoksa uç sessizce
// korumasız kalır.
var guards = []struct {
	prefix string
	perms  []identity.Permission
}{
	// Admin etkinlik ve sistem görünümü: hiçbir rolün varsayılanında
	// panel.admin yok, yani pratikte yalnız admin erişir.
	{"/activity", []identity.Permission{identity.PanelAdmin}},

	// Kullanıcı ve yetkilendirme yönetimi.
	{"/users", []identity.Permission{identity.PanelSettings}},

	// Müşteri ve tedarikçi yönetimi.
	{"/business-partners", []identity.Permission{identity.PanelPartners}},

	// API bağlantıları iki ekrandan yönetiliyor: "Firma Bilgileri"
	// (panel.ayarlar) ve "Müşteri Ekle" (panel.musteri). Tek izne bağlanırsa
	// ekranlardan biri çalışmaz.
	{"/connections", []identity.Permission{identity.PanelSettings, identity.PanelPartners}},

	// Sipariş paneli.
	{"/orders", []identity.Permission{identity.PanelOrders}},

	// Kalem ve Ürün Yönetimi: kalem kaydı, reçete, hareket fişi, üretim
	// kaydı. Birim, marka ve tedarikçi listeleri de bu önekin altında —
	// kalem formundan çağrılıyorlar.
	//
	// Ürün ekleme ekranının kanal uçları da BU ÖNEĞİN ALTINDA: kanal
	// kurulumu, öznitelik formu, barkod katalog sorgusu, aktarım
	// şablonları ve görsel yükleme (change 19). İlan listeleri, ilan
	// bağlama ve gönderim durumu uçları da öyle (change 20:
	// /catalog/products/:id/listings, /catalog/listings/unlinked,
	// /catalog/listings/:id/link).
	//
	// Hepsi /catalog altında kayıtlı, dolayısıyla ayrı bir bekçi satırı
	// gerekmiyor — yeni bir ÖNEK açılsaydı gerekirdi (ADR-0038).
	{"/catalog", []identity.Permission{identity.PanelCatalog}},

	// Listeleme: ürünün pazaryerine gönderilmesi ve orada yaşaması
	// (ADR-0055). Kanal kurulumu, ilan listeleri, aktarım şablonları ve
	// gönderim durumu bu önekin altında.
	//
	// AYNI İZİN: ekran grubu aynı — kullanıcı için bu "Ürün Yönetimi"
	// sayfalarının devamı. Ayrı bir panel izni, var olan rolleri
	// sessizce kırardı.
	//
	// YENİ ÖNEK OLDUĞU İÇİN BU SATIR ZORUNLU: olmazsa /listing altındaki
	// bütün uçlar korumasız kalırdı (ADR-0038).
	{"/listing", []identity.Permission{identity.PanelCatalog}},
}

// registerRoutes, bekçileri ve bütün modül rotalarını API grubuna kaydeder.
//
// Bekçiler rota kayıtlarından ÖNCE kuruluyor ki Fiber bu öneklerdeki bütün
// rotaları onların arkasına alsın. İkisinin sırası da önemli: izin kontrolü
// kullanıcıyı ve rolünü okur, onları context'e koyan AuthMiddleware'dir.
//
// /auth açık kalır — giriş ve yenileme jetonu oradan alınıyor.
func (m moduleSet) registerRoutes(apiGroup fiber.Router) {
	authMw := m.identity.AuthMiddleware()

	for _, g := range guards {
		apiGroup.Use(g.prefix, authMw)
		apiGroup.Use(g.prefix, m.identity.RequireAnyPerm(g.perms...))
	}

	m.identity.RegisterRoutes(apiGroup)
	m.partners.RegisterRoutes(apiGroup)
	m.account.RegisterRoutes(apiGroup)
	m.order.RegisterRoutes(apiGroup)
	m.catalog.RegisterRoutes(apiGroup)
	m.listing.RegisterRoutes(apiGroup)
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
// ekler. İlk modül identity; sıra modül eklendikçe uzayacak (ADR-0017).
func moduleMigrations() []database.ModuleMigrations {
	return []database.ModuleMigrations{
		identity.Migrations(),
		order.Migrations(),
		partners.Migrations(),
		account.Migrations(),
		catalog.Migrations(),
		// KATALOG'DAN SONRA: ilk adım tabloları catalog şemasından
		// listing şemasına taşıyor (ADR-0055 §4).
		listing.Migrations(),
	}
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

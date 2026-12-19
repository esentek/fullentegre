// ROL:     COMPOSITION
//          HTTP sunucusunu kurup başlatan paylaşılan altyapı.
//          (ADR-0003, ADR-0027, ADR-0035).
// KALIP:   -

// Bu dosya HTTP sunucusunu kurup başlatan ana dosya.
// main.go'daki httpserver.New(...) ve srv.Run(rootCtx) çağrıları buraya geliyor.
//
// Driving adapter ne demek: dış dünya (masaüstü, web, mobil) programa istek
// gönderiyor, bu sunucu o istekleri karşılıyor ve programı harekete geçiriyor.
// Driven adapter'ın tersi — orada program dışarı çıkıyordu (veritabanı gibi),
// burada dışarısı programa geliyor.
//
// Fiber: Go'nun en hızlı HTTP framework'lerinden biri. Express.js'e benzer
// bir yapısı var. İstekleri karşılama, yönlendirme (routing) ve middleware
// işlerini o yapıyor.

package httpserver

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/helmet"
	"go.uber.org/zap"
)

// BodyLimit, bir isteğin gövdesinin en büyük boyutu (bayt).
//
// AÇIKÇA YAZILIYOR: Fiber'in kendi varsayılanı 4 MB ve sessizce uygulanıyordu.
// Ürün görseli JSON içinde base64 olarak geliyor; base64 veriyi yaklaşık üçte
// bir büyütüyor ve 10 MB'lık bir görsel (n11'in sınırı) gövdede ~13,4 MB
// tutuyor. 4 MB'da bu görseller sunucuya hiç ulaşmadan reddediliyordu.
// 16 MB, en büyük görseli ve çevresindeki JSON'u taşıyor; bundan büyüğü
// 413 ile hemen reddediliyor ve belleği doldurmuyor.
const BodyLimit = 16 << 20

// Server, HTTP sunucusunu temsil eden struct.
// app: Fiber uygulaması (istekleri karşılayan motor).
// log: log yazıcı.
// port: hangi portu dinliyor (varsayılan 8080).
// shutdownTimeout: kapanma sinyali gelince açık isteklere kaç saniye süre ver.
type Server struct {
	app             *fiber.App
	log             *zap.Logger
	port            int
	shutdownTimeout time.Duration
}

// Options, sunucuyu kurarken main.go'dan gelen ayarlar.
type Options struct {
	Port            int
	ShutdownTimeout time.Duration
	Logger          *zap.Logger
	Health          ReadinessChecker
}

// New, sunucuyu kuruyor. main.go'daki httpserver.New(httpserver.Options{...})
// çağrısı buraya geliyor.
//
// Sunucuda iki tür adres (uç/endpoint) var:
//
//	/health/*   → Docker'ın "yaşıyor musun?" diye sorduğu sağlık kontrolü
//	/api/v1/*   → masaüstü, web ve mobil arayüzlerin istek gönderdiği yer
//
// /api/v1 grubu burada açılıyor ama içi boş — modüller gelince kendi
// uçlarını bu gruba kaydedecek.
func New(opts Options) *Server {

	// Logger verilmemişse sessiz bir logger kullan (test için).
	if opts.Logger == nil {
		opts.Logger = zap.NewNop()
	}
	if opts.ShutdownTimeout <= 0 {
		opts.ShutdownTimeout = 15 * time.Second
	}

	// Fiber uygulamasını oluştur.
	app := fiber.New(fiber.Config{
		// Bir hata olunca kullanıcıya ne döneceğini belirliyor (aşağıda).
		ErrorHandler:          errorHandler(opts.Logger),
		DisableStartupMessage: true,

		// 30 saniye içinde istek okunmazsa bağlantıyı kes.
		ReadTimeout: 30 * time.Second,

		// 30 saniye içinde cevap yazılamazsa bağlantıyı kes.
		WriteTimeout: 30 * time.Second,

		// Bağlantı 60 saniye hiç kullanılmazsa kapat — boş yere açık kalmasın.
		IdleTimeout: 60 * time.Second,

		// Gövde sınırı (yukarıdaki BodyLimit açıklaması).
		BodyLimit: BodyLimit,
	})

	// GÜVENLİK BAŞLIKLARI. Sunucu yalnız JSON dönüyor, HTML sayfa yok; ama
	// bir tarayıcı bu adresi açarsa yanıt sayfa gibi yorumlanmasın, başka
	// bir sitenin içine gömülemesin ve tür tahmini yapılmasın diye başlıklar
	// her yanıta ekleniyor. HSTS yalnız https bağlantıda gönderiliyor.
	app.Use(helmet.New(helmet.Config{
		ContentSecurityPolicy: "default-src 'none'; frame-ancestors 'none'",
		XFrameOptions:         "DENY",
		ReferrerPolicy:        "no-referrer",
		HSTSMaxAge:            31536000,
	}))

	// recoverMiddleware: beklenmeyen hata (panic) olursa sunucuyu ayakta tutar
	// (detay recover.go'da).
	app.Use(recoverMiddleware(opts.Logger))

	// Sağlık kontrolü uçlarını kaydet (detay health.go'da).
	registerHealth(app, opts.Health, opts.Logger)

	// Modüllerin uçlarını kaydedeceği API grubu.
	app.Group("/api/v1")

	return &Server{
		app:             app,
		log:             opts.Logger,
		port:            opts.Port,
		shutdownTimeout: opts.ShutdownTimeout,
	}
}

// API, modüllerin kendi uçlarını kaydedeceği /api/v1 grubunu döndürüyor.
func (s *Server) API() fiber.Router {
	return s.app.Group("/api/v1")
}

// Test, testlerde gerçek HTTP isteği göndermek için kullanılıyor.
func (s *Server) Test(req *http.Request, timeout ...int) (*http.Response, error) {
	return s.app.Test(req, timeout...)
}

// Run, sunucuyu başlatıyor ve kapanma sinyali gelene kadar istek kabul ediyor.
//
// İçeride iki şey paralel çalışıyor:
// 1. go func() ile sunucu arka planda dinlemeye başlıyor.
// 2. select ile ya sunucu hatasını ya da kapanma sinyalini bekliyoruz.
//
// Kapanma sinyali gelince (ctx.Done):
//   - Yeni istek kabul edilmiyor
//   - Açık isteklere shutdownTimeout kadar süre veriliyor
//   - Süre dolarsa zorla kapatılıyor
func (s *Server) Run(ctx context.Context) error {
	// errCh kanalı: arka plandaki sunucu hata döndürürse buraya yazıyor.
	errCh := make(chan error, 1)

	// Sunucuyu arka planda başlat. go func() yeni bir goroutine (hafif iş
	// parçacığı) açıyor — böylece Run fonksiyonu bloklanmıyor.
	go func() {
		addr := fmt.Sprintf(":%d", s.port)
		s.log.Info("HTTP sunucusu başlıyor", zap.String("adres", addr))
		if err := s.app.Listen(addr); err != nil {
			errCh <- err
			return
		}
		errCh <- nil
	}()

	// İki olaydan hangisi önce gelirse ona göre davran.
	select {
	// Sunucu kendi kendine hata verdiyse (port zaten kullanılıyorsa mesela):
	case err := <-errCh:
		if err != nil {
			return fmt.Errorf("HTTP sunucusu başlatılamadı: %w", err)
		}
		return nil

	// Kapanma sinyali geldiyse (Ctrl+C veya Docker durdurma):
	case <-ctx.Done():
		s.log.Info("kapanma sinyali alındı, çalışan istekler bekleniyor",
			zap.Duration("sure_siniri", s.shutdownTimeout))

		// ShutdownWithTimeout: açık isteklere verilen süreyi bekle, sonra kapat.
		if err := s.app.ShutdownWithTimeout(s.shutdownTimeout); err != nil {
			s.log.Warn("kapanma süre sınırı doldu, zorla kapatılıyor",
				zap.Error(err))
			return nil
		}

		s.log.Info("HTTP sunucusu temiz kapandı")
		return nil
	}
}

// errorHandler, bir istek hata döndürdüğünde kullanıcıya ne döneceğini
// belirliyor.
//
// BURAYA YALNIZ ÇERÇEVENİN kendi hataları düşüyor: olmayan bir yol (404),
// yanlış yöntem (405), çözülemeyen gövde (400) ve beklenmeyen çökmeler
// (500). Uygulamanın kendi hataları (apperr) buraya gelmiyor; onların
// kendi kodu ve Türkçe mesajı var.
//
// HEPSİ LOG'A YAZILIYOR, yalnız 500'ler değil. Önceden 4xx sessizce
// geçiyordu ve kullanıcı "beklenmeyen bir hata oluştu" görüp sunucuda
// hiçbir iz bulunamıyordu: olmayan bir uca yapılan istekle gerçek bir
// çökme ayırt edilemiyordu.
func errorHandler(log *zap.Logger) fiber.ErrorHandler {
	return func(c *fiber.Ctx, err error) error {
		status := fiber.StatusInternalServerError
		var fe *fiber.Error
		if errors.As(err, &fe) {
			status = fe.Code
		}

		fields := []zap.Field{
			zap.String("yol", c.Path()),
			zap.String("yontem", c.Method()),
			zap.Int("durum", status),
			zap.Error(err),
		}
		if status >= 500 {
			log.Error("istek başarısız", fields...)
		} else {
			// Uyarı seviyesi: sunucu çökmedi ama istek de işlenmedi.
			log.Warn("istek işlenemedi", fields...)
		}

		// MESAJ DURUMA GÖRE. "Beklenmeyen bir hata oluştu" yalnız gerçek
		// bir çökmede doğru; olmayan bir uca yapılan istekte kullanıcıyı
		// da bizi de yanlış yere bakmaya gönderiyordu.
		codeName, message := "internal_error", "beklenmeyen bir hata oluştu"
		switch status {
		case fiber.StatusNotFound:
			codeName, message = "not_found", "istenen uç bulunamadı"
		case fiber.StatusMethodNotAllowed:
			codeName, message = "method_not_allowed",
				"bu uç bu yöntemle çağrılamıyor"
		case fiber.StatusBadRequest:
			codeName, message = "bad_request", "istek okunamadı"
		case fiber.StatusRequestEntityTooLarge:
			codeName, message = "payload_too_large", "istek gövdesi çok büyük"
		}

		return c.Status(status).JSON(fiber.Map{
			"code":    codeName,
			"message": message,
		})
	}
}

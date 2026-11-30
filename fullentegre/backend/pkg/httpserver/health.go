// ROL:     COMPOSITION
//          İki sağlık kontrolü ucu. Dışarıdan "ayakta mısın" ve "hazır
//          mısın" sorularını cevaplar (ADR-0027).
// KALIP:   -

// Bu dosya sağlık kontrolü adreslerini tanımlıyor: /health/live ve /health/ready.
//
// Zincir nasıl çalışıyor (baştan sona):
//
// KURULUM (program açılırken, henüz istek yok):
//   main.go'da httpserver.New(...) deniyor
//     → New içinde registerHealth(app, checker, log) çağrılıyor
//       → registerHealth içinde app.Group("/health") ile Fiber'a kural kaydediliyor
//       → health.Get("/ready", func...) ile "bu adrese istek gelirse şu
//         fonksiyonu çalıştır" deniyor
//   Bu aşamada hiçbir şey çalışmıyor, sadece kurallar kaydediliyor.
//
// ÇALIŞMA (srv.Run çağrılınca):
//   app.Listen(":8080") ile Fiber 8080 portunu dinlemeye başlıyor.
//
// İSTEK GELİNCE:
//   Docker her 15 saniyede bir http://127.0.0.1:8080/health/ready'ye istek atıyor
//     → Fiber isteği alıyor, kayıtlı kurallara bakıyor: "/health/ready → şu
//       fonksiyonu çalıştır" diyor
//       → health.Get içindeki anonim fonksiyon (isimsiz fonksiyon) çalışıyor
//         → bu fonksiyon checker.Ready() çağırıyor
//           → checker = main.go'da Health: readiness{pool: pool} ile verdiğimiz
//             struct. Yani main.go'daki readiness.Ready() fonksiyonu çalışıyor
//             → Ready() veritabanına ping atıyor (pool.Health)
//               → cevap geldiyse 200 "ready", gelmediyse 503 "not_ready"

package httpserver

import (
	"context"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

// ReadinessChecker, "program istek alabilir durumda mı?" sorusunu cevaplayan
// arayüz. main.go'daki readiness struct'ı bu arayüzü karşılıyor çünkü
// Ready(ctx) error imzasına sahip bir fonksiyonu var.
type ReadinessChecker interface {
	Ready(ctx context.Context) error
}

// registerHealth, iki sağlık kontrolü adresini sunucuya bağlıyor.
// server.go'daki New fonksiyonu bu fonksiyonu çağırıyor.
func registerHealth(app *fiber.App, checker ReadinessChecker, log *zap.Logger) {

	health := app.Group("/health")

	// /health/live — "süreç ayakta mı?"
	// Her zaman 200 döndürüyor, hiçbir şeye bağlı değil. Program çalışıyorsa
	// cevap gelir. Veritabanı çökmüş olsa bile burası 200 döner.
	health.Get("/live", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "live"})
	})

	// /health/ready — "istek alabilir durumda mı?"
	// checker.Ready() çağırıyor — bu main.go'daki readiness.Ready() fonksiyonu.
	// Veritabanına ping atıyor. Cevap gelirse 200 "ready", gelmezse 503 "not_ready".
	//
	// Neden ikisi ayrı: program açılırken şema adımları koşuyor. O sırada
	// süreç ayakta (/live 200) ama henüz istek kabul etmemeli (/ready 503).
	health.Get("/ready", func(c *fiber.Ctx) error {
		if checker == nil {
			return c.JSON(fiber.Map{"status": "ready"})
		}

		// checker.Ready() burada yeni bir fonksiyon tanımlamıyor — main.go'da
		// kurulan readiness struct'ının Ready() fonksiyonunu ÇAĞIRIYOR.
		// checker = main.go'daki readiness{pool: pool}, o yüzden bu satır
		// aslında main.go'daki Ready()'i çalıştırıyor.
		if err := checker.Ready(c.UserContext()); err != nil {
			log.Warn("hazırlık kontrolü başarısız", zap.Error(err))
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"status":  "not_ready",
				"message": "uygulama henüz istek alabilir durumda değil",
			})
		}

		return c.JSON(fiber.Map{"status": "ready"})
	})
}

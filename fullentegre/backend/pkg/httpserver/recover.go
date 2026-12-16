// ROL:     COMPOSITION
//          İstek işlenirken oluşan beklenmedik çökmeyi yakalar; süreç ayakta
//          kalır, istemciye 500 döner (ADR-0027).
// KALIP:   Decorator (GoF, yapısal) — handler'ı sarıp davranış ekliyor.

// Bu dosya programın "koruma kalkanı".
//
// Go'da bir fonksiyon beklenmedik bir hatayla karşılaşırsa "panik" oluyor —
// program anında duruyor. Bizim programımız tek süreç olarak çalıştığı için
// (bir tane exe, bir tane process) bir istekteki panik bütün programı öldürüyor.
// Kullanıcı farketmeden arka uç kapanıyor, siparişler işlenmeden kalıyor.
//
// Bu dosyadaki fonksiyonlar o panikleri yakalıyor: program çökmek yerine
// hatayı log'a yazıyor ve çalışmaya devam ediyor. İstemciye (masaüstü, web,
// mobil) sadece "bir hata oluştu" deniyor, hatanın detayı dışarıya sızdırılmıyor.
//
// İki tür koruma var:
//   - recoverMiddleware: HTTP isteklerini koruyor (server.go'da kullanılıyor)
//   - RecoverLoop: arka plan işlerini koruyor (outbox işçisi gibi)

package httpserver

import (
	"fmt"
	"runtime/debug"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

// recoverMiddleware: HTTP isteklerini koruyan middleware.
// server.go'da app.Use(recoverMiddleware(opts.Logger)) ile kayıt ediliyor.
// Her istek bu fonksiyonun içinden geçiyor — panik olursa yakalıyor,
// olmazsa istek normal devam ediyor.
func recoverMiddleware(log *zap.Logger) fiber.Handler {

	// Fiber'a bir handler fonksiyonu döndürüyoruz. Her istek geldiğinde
	// Fiber bu fonksiyonu çağırıyor.
	return func(c *fiber.Ctx) (err error) {

		// defer + recover kalıbı: Go'da panikleri yakalamanın tek yolu.
		// defer "bu fonksiyon bitince çalıştır" demek, recover() ise
		// "panik olduysa yakala ve programı öldürme" demek.
		defer func() {
			r := recover()
			if r == nil {
				// Panik olmadı, her şey normal.
				return
			}

			// Panik olmuş — ne olduğunu log'a yaz.
			// debug.Stack() panikteki çağrı zincirini veriyor (hangi satırda patladı).
			log.Error("istek işlenirken panik",
				zap.String("yol", c.Path()),
				zap.String("yontem", c.Method()),
				zap.String("panik", panicMessage(r)),
				zap.ByteString("yigin", debug.Stack()))

			// İstemciye 500 (sunucu hatası) döndür.
			// Hatanın detayı (yığın izi, hata mesajı) dışarıya sızdırılmıyor —
			// saldırganın işine yarayabilecek bilgi verilmiyor.
			err = fiber.NewError(fiber.StatusInternalServerError)
		}()

		// c.Next(): isteği zincirdeki bir sonraki handler'a ilet.
		// Panik olmazsa normal dönüyor, olursa yukarıdaki defer yakalıyor.
		return c.Next()
	}
}

// RecoverLoop: arka plan işlerini koruyan fonksiyon.
// HTTP istekleri dışında da çalışan işler var — mesela outbox işçisi
// (siparişleri pazaryerine gönderen arka plan görevi). Bu işler döngü
// halinde çalışıyor: her turda bir iş yapıyor. Bir turdaki panik
// programı öldürmemeli — log'a yazılıp sonraki turda tekrar denenmeli.
//
// name: hangi işin paniklediğini log'da görmek için (mesela "outbox").
// fn: korunacak fonksiyon — bir turluk iş.
func RecoverLoop(log *zap.Logger, name string, fn func()) {
	defer func() {
		r := recover()
		if r == nil {
			return
		}
		log.Error("arka plan turu panik etti",
			zap.String("is", name),
			zap.String("panik", panicMessage(r)),
			zap.ByteString("yigin", debug.Stack()))
	}()

	// Korunan fonksiyonu çalıştır. Panik olursa yukarıdaki defer yakalıyor.
	fn()
}

// panicMessage: panik değerini okunabilir metne çevirir.
// Panik bazen error tipinde, bazen string tipinde olabiliyor —
// bu fonksiyon ikisini de düz metne dönüştürüyor.
func panicMessage(r any) string {
	if err, ok := r.(error); ok {
		return err.Error()
	}
	return fmt.Sprint(r)
}

// ROL:     COMPOSITION
//          zap'i kurar ve uygulamaya hazır bir logger verir. Seviyeyi
//          yapılandırmadan alır (ADR-0026, ADR-0028).
// KALIP:   -

// Bu dosya "zap" adlı log kütüphanesini kurup hazır bir logger döndürüyor.
// main.go'daki logger.New(cfg.Log.Level) çağrısı bu dosyadaki New fonksiyonunu
// çalıştırıyor. Kurulan logger programın her yerinde log yazmak için kullanılıyor.

package logger

import (
	"fmt"

	// zap: Uber'in geliştirdiği hızlı ve yapılandırılmış log kütüphanesi.
	// Logları JSON formatında yazıyor — hem insan hem araç okuyabiliyor.
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// New, verilen seviyeye göre bir logger kurup döndürüyor.
// Seviye config.yaml'dan geliyor (cfg.Log.Level). Dört seviye var:
//   - debug: her şeyi yaz (geliştirme sırasında)
//   - info: normal olayları yaz (varsayılan)
//   - warn: dikkat edilmesi gereken durumları yaz
//   - error: sadece hataları yaz (canlıda gürültü azaltmak için)
func New(level string) (*zap.Logger, error) {
	// Verilen seviye stringini zap'ın anlayacağı tipe çevir.
	lvl, err := parseLevel(level)
	if err != nil {
		return nil, err
	}

	// zap'ın production (canlı ortam) ayarlarını al ve üstüne bizim
	// tercihlerimizi yaz: seviye, zaman formatı, alan adları.
	cfg := zap.NewProductionConfig()
	cfg.Level = zap.NewAtomicLevelAt(lvl)
	cfg.EncoderConfig.TimeKey = "time"
	cfg.EncoderConfig.MessageKey = "message"
	cfg.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	// Ayarlardan logger'ı oluştur ve döndür.
	log, err := cfg.Build()
	if err != nil {
		return nil, fmt.Errorf("logger kurulamadı: %w", err)
	}
	return log, nil
}

// parseLevel, "debug" gibi bir stringi zap'ın anlayacağı seviye tipine çeviriyor.
// Geçersiz bir seviye gelirse hata döndürüyor.
func parseLevel(s string) (zapcore.Level, error) {
	switch s {
	case "debug":
		return zapcore.DebugLevel, nil
	case "info":
		return zapcore.InfoLevel, nil
	case "warn":
		return zapcore.WarnLevel, nil
	case "error":
		return zapcore.ErrorLevel, nil
	default:
		return 0, fmt.Errorf("bilinmeyen log seviyesi %q; debug, info, warn ya da error olmalı", s)
	}
}

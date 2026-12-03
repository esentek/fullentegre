// ROL:     COMPOSITION
//          Süresi dolmuş iptal kayıtlarını düzenli temizleyen arka plan görevi
//          (ADR-0036 kural 3). Temizlenmezse revoked_tokens tablosu süresiz
//          büyür; süresi dolanları silmek güvenlidir çünkü onlar zaten
//          doğrulamada reddedilir.
// KALIP:   -

package identity

import (
	"context"
	"time"

	"go.uber.org/zap"
)

// StartCleanup, süresi dolmuş iptal kayıtlarını düzenli aralıklarla silen
// arka plan görevini başlatır. ctx iptal edildiğinde durur.
func (m *Module) StartCleanup(ctx context.Context, interval time.Duration, log *zap.Logger) {
	go m.cleanupLoop(ctx, interval, log)
}

func (m *Module) cleanupLoop(ctx context.Context, interval time.Duration, log *zap.Logger) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			deleted, err := m.revoked.DeleteExpired(ctx)
			if err != nil {
				log.Warn("iptal kaydı temizleme hatası", zap.Error(err))
				continue
			}
			if deleted > 0 {
				log.Info("süresi dolmuş iptal kayıtları silindi",
					zap.Int64("silinen", deleted))
			}
		}
	}
}

// ROL:     DRIVING ADAPTER
//          Uygulamayı dışarıdan bir istek beklemeden harekete geçirir
//          (ADR-0023). Belirli aralıklarla verilen işi çalıştırır.
// KALIP:   -

package scheduler

import (
	"context"
	"go.uber.org/zap"
	"time"
)

// Job, zamanlayıcının çalıştırdığı iş.
//
// Hata döndürmek turu durdurmuyor: loglanıyor ve bir sonraki turda devam
// ediliyor. Bir pazaryerindeki arıza diğerlerini durdurmamalı.
type Job func(ctx context.Context) error

// Scheduler, bir işi belirli aralıkla tekrarlar.
type Scheduler struct {
	name     string
	interval time.Duration
	job      Job
	log      *zap.Logger
}

func New(name string, interval time.Duration, job Job, log *zap.Logger) *Scheduler {
	return &Scheduler{name: name, interval: interval, job: job, log: log}
}

// Run, zamanlayıcıyı çalıştırır ve ctx kapanana kadar döner.
//
// Açılışta BİR KEZ HEMEN çalışır, sonra aralıkla tekrarlar: uygulama
// açıldığında kullanıcı ilk turu beklemesin.
//
// Her tur recover ile sarılı: bir turdaki panik zamanlayıcıyı düşürmüyor.
// Düşerse sipariş çekme sessizce durur ve panel bayatlar.
func (s *Scheduler) Run(ctx context.Context) {
	s.log.Info("zamanlayıcı başladı",
		zap.String("is", s.name), zap.Duration("aralik", s.interval))

	s.runOnce(ctx)

	t := time.NewTicker(s.interval)
	defer t.Stop()

	for {
		select {
		case <-ctx.Done():
			s.log.Info("zamanlayıcı durdu", zap.String("is", s.name))
			return
		case <-t.C:
			s.runOnce(ctx)
		}
	}
}

// runOnce, tek turu panik korumasıyla çalıştırır.
func (s *Scheduler) runOnce(ctx context.Context) {
	defer func() {
		if r := recover(); r != nil {
			s.log.Error("zamanlayıcı turunda panik",
				zap.String("is", s.name), zap.Any("panik", r))
		}
	}()

	if err := s.job(ctx); err != nil {
		// Hata turu durdurmuyor; sonraki turda devam ediliyor.
		s.log.Warn("zamanlayıcı turu hata verdi",
			zap.String("is", s.name), zap.Error(err))
	}
}

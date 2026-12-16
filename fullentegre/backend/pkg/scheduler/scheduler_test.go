// ROL:     DRIVING ADAPTER
//          Zamanlayıcının birim testleri (ADR-0029, 1. seviye).
// KALIP:   -

package scheduler_test

import (
	"context"
	"errors"
	"go.uber.org/zap"
	"sync/atomic"
	"testing"
	"time"

	"fullentegre/pkg/scheduler"
)

func logger() *zap.Logger {
	return zap.NewNop()
}

// Açılışta bir kez hemen çalışmalı: kullanıcı ilk turu beklememeli.
func TestRunsImmediatelyOnStart(t *testing.T) {
	var n atomic.Int32
	ctx, cancel := context.WithCancel(context.Background())

	s := scheduler.New("test", time.Hour, func(context.Context) error {
		n.Add(1)
		cancel()
		return nil
	}, logger())

	s.Run(ctx)

	if n.Load() != 1 {
		t.Errorf("açılışta bir kez çalışmalıydı, %d kez çalıştı", n.Load())
	}
}

// Bir turdaki PANİK zamanlayıcıyı düşürmemeli; düşerse sipariş çekme
// sessizce durur ve panel bayatlar.
func TestPanicDoesNotStopScheduler(t *testing.T) {
	var n atomic.Int32
	ctx, cancel := context.WithCancel(context.Background())

	s := scheduler.New("test", 10*time.Millisecond, func(context.Context) error {
		if n.Add(1) == 1 {
			panic("ilk turda patla")
		}
		cancel()
		return nil
	}, logger())

	s.Run(ctx) // panik dışarı sızarsa test burada düşer

	if n.Load() < 2 {
		t.Errorf("panikten sonra devam etmeliydi, %d tur çalıştı", n.Load())
	}
}

// Hata turu durdurmamalı; sonraki turda devam edilmeli.
func TestErrorDoesNotStopScheduler(t *testing.T) {
	var n atomic.Int32
	ctx, cancel := context.WithCancel(context.Background())

	s := scheduler.New("test", 10*time.Millisecond, func(context.Context) error {
		if n.Add(1) < 3 {
			return errors.New("geçici hata")
		}
		cancel()
		return nil
	}, logger())

	s.Run(ctx)

	if n.Load() < 3 {
		t.Errorf("hatalardan sonra devam etmeliydi, %d tur çalıştı", n.Load())
	}
}

func TestStopsWhenContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // baştan kapalı

	done := make(chan struct{})
	s := scheduler.New("test", time.Millisecond, func(context.Context) error {
		return nil
	}, logger())

	go func() {
		s.Run(ctx)
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Error("context kapandığında zamanlayıcı durmalı")
	}
}

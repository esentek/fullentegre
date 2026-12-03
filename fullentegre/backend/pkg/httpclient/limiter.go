// ROL:     DRIVEN ADAPTER
//          Anahtar başına hız sınırı kaydı (ADR-0021). Pazaryerlerinin istek
//          sınırı satıcı başına uygulandığı için sınır da "<kaynak>:<satıcı>"
//          anahtarında tutulur.
// KALIP:   Registry — anahtara göre sınırlayıcı bulur, yoksa kurar

package httpclient

import (
	"context"
	"sync"

	"golang.org/x/time/rate"
)

const (
	// Kaynak için sınır verilmediğinde uygulanan değer. Sınırsız bırakmak
	// yerine makul bir üst sınır konuyor: yanlış yazılmış bir döngünün
	// pazaryerinin sınırını tüketmesi, sınırın hiç olmamasından daha kötü.
	defaultRequestsPerSecond = 5.0
	// Ani istek payı: sınırın altında kalındığı sürece bu kadar istek
	// beklemeden geçer.
	defaultBurst = 1
)

// limiterRegistry, anahtar başına hız sınırlayıcısını tutar.
//
// Sınırlayıcı da devre kesici gibi kalıcı olmak zorunda: her istekte yenisi
// kurulursa jeton kovası dolu başlar ve sınır hiç uygulanmaz.
type limiterRegistry struct {
	mu       sync.Mutex
	limiters map[string]*rate.Limiter
}

func newLimiterRegistry() *limiterRegistry {
	return &limiterRegistry{limiters: make(map[string]*rate.Limiter)}
}

// get, anahtarın sınırlayıcısını döndürür; ilk çağrıda kurar.
func (r *limiterRegistry) get(key Key, s SourceSettings) *rate.Limiter {
	name := key.String()

	r.mu.Lock()
	defer r.mu.Unlock()

	if l, ok := r.limiters[name]; ok {
		return l
	}

	rps := s.RequestsPerSecond
	if rps <= 0 {
		rps = defaultRequestsPerSecond
	}
	burst := s.Burst
	if burst <= 0 {
		burst = defaultBurst
	}

	l := rate.NewLimiter(rate.Limit(rps), burst)
	r.limiters[name] = l
	return l
}

// wait, sıra gelene kadar bekler. ctx iptal edilirse ya da süresi dolarsa
// beklemeyi bırakıp hata döner — istek hiç atılmaz.
func (r *limiterRegistry) wait(ctx context.Context, key Key, s SourceSettings) error {
	if err := r.get(key, s).Wait(ctx); err != nil {
		return classify(err)
	}
	return nil
}

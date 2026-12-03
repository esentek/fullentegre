// ROL:     DRIVEN ADAPTER
//          Anahtar başına devre kesici kaydı (ADR-0021). Her
//          "<kaynak>:<satıcı>" çifti kendi devresini taşır; bir satıcının
//          hesabı kısıtlandığında diğerinin çağrıları engellenmez.
// KALIP:   Registry — anahtara göre devre kesici bulur, yoksa kurar

package httpclient

import (
	"net/http"
	"sync"
	"time"

	"github.com/sony/gobreaker/v2"
)

const (
	// Varsayılan eşik: üst üste bu kadar hatadan sonra devre açılır.
	defaultBreakerThreshold uint32 = 5
	// Devre açıldıktan sonra tek bir deneme isteğine izin verilene kadar geçen
	// süre.
	defaultBreakerTimeout = 30 * time.Second
)

// breakerRegistry, anahtar başına devre kesiciyi tutar.
//
// Devre kesiciler çalışma anında sayım tuttuğu için kalıcı olmak zorunda: her
// istekte yenisini kurmak sayacı sıfırlar ve devre hiç açılmaz. Bu yüzden
// kayıt tutuluyor.
type breakerRegistry struct {
	mu       sync.Mutex
	breakers map[string]*gobreaker.CircuitBreaker[*http.Response]
}

func newBreakerRegistry() *breakerRegistry {
	return &breakerRegistry{
		breakers: make(map[string]*gobreaker.CircuitBreaker[*http.Response]),
	}
}

// get, anahtarın devre kesicisini döndürür; ilk çağrıda kurar.
func (r *breakerRegistry) get(key Key, s SourceSettings) *gobreaker.CircuitBreaker[*http.Response] {
	name := key.String()

	r.mu.Lock()
	defer r.mu.Unlock()

	if b, ok := r.breakers[name]; ok {
		return b
	}

	threshold := s.BreakerThreshold
	if threshold == 0 {
		threshold = defaultBreakerThreshold
	}
	timeout := s.BreakerTimeout
	if timeout <= 0 {
		timeout = defaultBreakerTimeout
	}

	b := gobreaker.NewCircuitBreaker[*http.Response](gobreaker.Settings{
		Name: name,
		// MaxRequests: devre yarı açıkken kaç deneme isteğine izin verilir.
		// Bir tane yeterli — servis ayaktaysa o istek başarılı olur ve devre
		// kapanır.
		MaxRequests: 1,
		Timeout:     timeout,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			return counts.ConsecutiveFailures >= threshold
		},
	})

	r.breakers[name] = b
	return b
}

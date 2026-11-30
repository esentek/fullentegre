// ROL:     DRIVEN ADAPTER
//          Logger kurulumunun testi.
// KALIP:   -

package logger

import (
	"strings"
	"testing"
)

func TestNewGecerliSeviyeler(t *testing.T) {
	for _, lvl := range []string{"debug", "info", "warn", "error"} {
		log, err := New(lvl)
		if err != nil {
			t.Errorf("New(%q) hata verdi: %v", lvl, err)
			continue
		}
		if log == nil {
			t.Errorf("New(%q) nil logger döndürdü", lvl)
			continue
		}
		log.Debug("kurulum denemesi")
		_ = log.Sync()
	}
}

func TestNewGecersizSeviye(t *testing.T) {
	_, err := New("gurultu")
	if err == nil {
		t.Fatal("geçersiz seviyede hata beklenirdi")
	}
	if !strings.Contains(err.Error(), "gurultu") {
		t.Errorf("hata mesajı geçersiz değeri söylemeli, aldığım: %v", err)
	}
}

func TestNewBosSeviye(t *testing.T) {
	if _, err := New(""); err == nil {
		t.Fatal("boş seviyede hata beklenirdi")
	}
}

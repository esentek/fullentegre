// ROL:     DRIVEN ADAPTER
//          pkg/token birim testleri (ADR-0029, 1. seviye).
// KALIP:   -

package token

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"fullentegre/pkg/apperr"
)

func yeniManager(t *testing.T) *Manager {
	t.Helper()
	m, err := NewManager("test-gizli-anahtar", 15*time.Minute, 168*time.Hour)
	if err != nil {
		t.Fatalf("manager kurulamadı: %v", err)
	}
	return m
}

func TestNewManagerBosAnahtar(t *testing.T) {
	if _, err := NewManager("", time.Minute, time.Hour); err == nil {
		t.Error("boş anahtarla hata beklendi")
	}
}

func TestGecerliAccessDogrulama(t *testing.T) {
	m := yeniManager(t)

	iss, err := m.IssueAccess("u1", "admin")
	if err != nil {
		t.Fatalf("access üretilemedi: %v", err)
	}
	if iss.Token == "" || iss.JTI == "" {
		t.Fatal("token veya jti boş")
	}

	claims, err := m.Verify(iss.Token, TypeAccess)
	if err != nil {
		t.Fatalf("geçerli access doğrulanamadı: %v", err)
	}
	if claims.Subject != "u1" || claims.Role != "admin" || claims.Tok != TypeAccess {
		t.Errorf("claim'ler yanlış: %+v", claims)
	}
	if claims.ID != iss.JTI {
		t.Error("jti claim ile Issued arasında uyuşmuyor")
	}
}

func TestRefreshRolTasimaz(t *testing.T) {
	m := yeniManager(t)
	iss, _ := m.IssueRefresh("u1")
	claims, err := m.Verify(iss.Token, TypeRefresh)
	if err != nil {
		t.Fatalf("refresh doğrulanamadı: %v", err)
	}
	if claims.Role != "" {
		t.Error("refresh jetonu rol taşımamalı")
	}
}

func TestYanlisTurReddi(t *testing.T) {
	m := yeniManager(t)

	// Access üretip refresh olarak doğrulamaya çalış: reddedilmeli.
	acc, _ := m.IssueAccess("u1", "depo")
	if _, err := m.Verify(acc.Token, TypeRefresh); !apperr.IsUnauthorized(err) {
		t.Errorf("access'i refresh olarak kabul etti: %v", err)
	}

	// Refresh üretip access olarak doğrulamaya çalış: reddedilmeli.
	ref, _ := m.IssueRefresh("u1")
	if _, err := m.Verify(ref.Token, TypeAccess); !apperr.IsUnauthorized(err) {
		t.Errorf("refresh'i access olarak kabul etti: %v", err)
	}
}

func TestBozukImzaReddi(t *testing.T) {
	m := yeniManager(t)
	iss, _ := m.IssueAccess("u1", "admin")

	// Son karakteri değiştirerek imzayı boz.
	bozuk := iss.Token[:len(iss.Token)-1] + "X"
	if _, err := m.Verify(bozuk, TypeAccess); !apperr.IsUnauthorized(err) {
		t.Errorf("bozuk imzalı jeton kabul edildi: %v", err)
	}

	// Başka anahtarla imzalanmış jeton da reddedilmeli.
	baska, _ := NewManager("baska-anahtar", time.Minute, time.Hour)
	yabanci, _ := baska.IssueAccess("u1", "admin")
	if _, err := m.Verify(yabanci.Token, TypeAccess); !apperr.IsUnauthorized(err) {
		t.Errorf("yabancı anahtarla imzalanmış jeton kabul edildi: %v", err)
	}
}

func TestSuresiDolmusReddi(t *testing.T) {
	m := yeniManager(t)

	// Jetonu 2 saat önce üretilmiş gibi göster: access 15 dk ömürlü, dolmuş olur.
	m.now = func() time.Time { return time.Now().Add(-2 * time.Hour) }
	iss, _ := m.IssueAccess("u1", "admin")

	// Şimdi gerçek zamanla doğrula: süresi dolmuş olmalı.
	m.now = time.Now
	if _, err := m.Verify(iss.Token, TypeAccess); !apperr.IsUnauthorized(err) {
		t.Errorf("süresi dolmuş jeton kabul edildi: %v", err)
	}
}

// HS256 dışı algoritma reddi: "none" algoritmasıyla imzasız bir jeton üretip
// doğrulamaya çalış. Kütüphane yalnız HS256'ya izin verdiği için reddetmeli
// (algoritma karışması savunması, ADR-0039).
func TestHS256DisiAlgoritmaReddi(t *testing.T) {
	m := yeniManager(t)

	claims := Claims{
		Tok: TypeAccess,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "saldirgan",
			ID:        "x",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	// "none" ile imzasız jeton. jwt.UnsafeAllowNoneSignatureType, kütüphanenin
	// bilerek imzasız üretim için istediği özel değer.
	imzasiz, err := jwt.NewWithClaims(jwt.SigningMethodNone, claims).
		SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("test jetonu üretilemedi: %v", err)
	}

	if _, err := m.Verify(imzasiz, TypeAccess); !apperr.IsUnauthorized(err) {
		t.Errorf("imzasız (alg=none) jeton kabul edildi: %v", err)
	}
}

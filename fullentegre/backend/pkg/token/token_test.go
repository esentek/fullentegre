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

func newTestManager(t *testing.T) *Manager {
	t.Helper()
	m, err := NewManager("test-gizli-anahtar-en-az-32-bayt-uzunlukta", 15*time.Minute, 168*time.Hour)
	if err != nil {
		t.Fatalf("manager kurulamadı: %v", err)
	}
	return m
}

func TestNewManagerRejectsEmptySecret(t *testing.T) {
	if _, err := NewManager("", time.Minute, time.Hour); err == nil {
		t.Error("boş anahtarla hata beklendi")
	}
}

// HS256 anahtarı 32 bayttan kısaysa kaba kuvvetle tahmin edilebilir;
// kurucu reddetmeli. 32 bayt tam sınırdır ve kabul edilir.
func TestNewManagerRejectsShortSecret(t *testing.T) {
	if _, err := NewManager("kisa-anahtar", time.Minute, time.Hour); err == nil {
		t.Error("kısa anahtarla hata beklendi")
	}
	if _, err := NewManager("0123456789abcdef0123456789abcde", time.Minute, time.Hour); err == nil {
		t.Error("31 baytlık anahtarla hata beklendi")
	}
	if _, err := NewManager("0123456789abcdef0123456789abcdef", time.Minute, time.Hour); err != nil {
		t.Errorf("32 baytlık anahtar kabul edilmeli: %v", err)
	}
}

func TestVerifiesValidAccessToken(t *testing.T) {
	m := newTestManager(t)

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

func TestRefreshTokenCarriesNoRole(t *testing.T) {
	m := newTestManager(t)
	iss, _ := m.IssueRefresh("u1")
	claims, err := m.Verify(iss.Token, TypeRefresh)
	if err != nil {
		t.Fatalf("refresh doğrulanamadı: %v", err)
	}
	if claims.Role != "" {
		t.Error("refresh jetonu rol taşımamalı")
	}
}

func TestRejectsWrongTokenType(t *testing.T) {
	m := newTestManager(t)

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

func TestRejectsTamperedSignature(t *testing.T) {
	m := newTestManager(t)
	iss, _ := m.IssueAccess("u1", "admin")

	// Son karakteri BAŞKA BİR karakterle değiştirerek imzayı boz.
	//
	// SABİT HARF YETMİYOR: son karakterin kendisi 'X' olabiliyor
	// (base64url alfabesinde var) ve o koşularda jeton hiç bozulmuyor,
	// doğrulama haklı olarak geçiyor, test "bozuk imzalı jeton kabul
	// edildi" diye düşüyordu. Altmış dörtte bir ihtimalle düşen bir
	// test, gerçek bir imza açığıyla karışıyor.
	son := iss.Token[len(iss.Token)-1]
	yeni := byte('X')
	if son == yeni {
		yeni = 'Y'
	}
	tampered := iss.Token[:len(iss.Token)-1] + string(yeni)
	if _, err := m.Verify(tampered, TypeAccess); !apperr.IsUnauthorized(err) {
		t.Errorf("bozuk imzalı jeton kabul edildi: %v", err)
	}

	// Başka anahtarla imzalanmış jeton da reddedilmeli.
	otherManager, _ := NewManager("baska-anahtar-o-da-en-az-32-bayt-uzunlukta", time.Minute, time.Hour)
	foreign, _ := otherManager.IssueAccess("u1", "admin")
	if _, err := m.Verify(foreign.Token, TypeAccess); !apperr.IsUnauthorized(err) {
		t.Errorf("yabancı anahtarla imzalanmış jeton kabul edildi: %v", err)
	}
}

func TestRejectsExpiredToken(t *testing.T) {
	m := newTestManager(t)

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
func TestRejectsNonHS256Algorithm(t *testing.T) {
	m := newTestManager(t)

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
	unsigned, err := jwt.NewWithClaims(jwt.SigningMethodNone, claims).
		SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("test jetonu üretilemedi: %v", err)
	}

	if _, err := m.Verify(unsigned, TypeAccess); !apperr.IsUnauthorized(err) {
		t.Errorf("imzasız (alg=none) jeton kabul edildi: %v", err)
	}
}

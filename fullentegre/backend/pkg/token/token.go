// ROL:     DRIVEN ADAPTER
//          JWT jetonlarını üretir ve doğrular (ADR-0022, ADR-0039). Durumsuz:
//          imza ve süreyi kontrol eder, iptal listesini bilmez — onu çağıran
//          katman kontrol eder. golang-jwt ile, yalnız HS256.
// KALIP:   -

// Bu dosya JWT jetonlarını üretip doğruluyor.
//
// JWT (JSON Web Token) imzalı bir kimlik kartı: içinde kullanıcının kimliği ve
// rolü yazılı, sonunda bir imza var. İmzayı yalnız gizli anahtarı bilen üretebilir,
// bu yüzden içerik okunabilir ama değiştirilemez.
//
// İki tür jeton var:
//   - access:  kısa ömürlü (15 dk), her isteğe gider, rolü taşır
//   - refresh: uzun ömürlü (7 gün), yalnız yeni access almak için
//
// Doğrulamada YALNIZ HS256 kabul edilir; başka algoritma taşıyan jeton reddedilir
// (algoritma karışması saldırısına karşı, ADR-0039).

package token

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"fullentegre/pkg/apperr"
)

// Type, jetonun türü. Claim içine yazılır; doğrularken beklenen türle
// karşılaştırılır ki refresh jetonu access yerine kullanılamasın.
type Type string

const (
	TypeAccess  Type = "access"
	TypeRefresh Type = "refresh"
)

// Claims, jetonun içindeki bilgiler. RegisteredClaims standart alanları taşır
// (Subject = kullanıcı id, ID = jti, IssuedAt, ExpiresAt). Role ve Tok bizim
// eklediğimiz alanlar.
type Claims struct {
	Role string `json:"role,omitempty"`
	Tok  Type   `json:"tok"`
	jwt.RegisteredClaims
}

// Issued, üretilen bir jetonu ve çağıranın ihtiyaç duyduğu yan bilgileri döndürür.
// JTI iptal listesine yazmak için, ExpiresAt iptal kaydının ne zaman
// temizleneceğini bilmek için.
type Issued struct {
	Token     string
	JTI       string
	ExpiresAt time.Time
}

// Manager, jeton üretip doğrulayan nesne. Gizli anahtarı ve ömürleri tutar.
// now alanı testte zamanı sahte kılmak için; üretimde time.Now.
type Manager struct {
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
	now        func() time.Time
}

// MinSecretLength, imza anahtarının en az bayt sayısı. HS256 SHA-256 ile
// imzalar; anahtar 32 bayttan (256 bit) kısaysa kaba kuvvetle tahmin edilip
// sahte jeton üretilebilir.
const MinSecretLength = 32

// NewManager, bir Manager kurar. secret boşsa ya da 32 bayttan kısaysa hata
// döner — zayıf anahtarla jeton üretilmez (ADR-0036 kural 28, imza anahtarı
// .env'de).
func NewManager(secret string, accessTTL, refreshTTL time.Duration) (*Manager, error) {
	if secret == "" {
		return nil, errors.New("jeton imza anahtarı boş olamaz")
	}
	if len(secret) < MinSecretLength {
		return nil, fmt.Errorf("jeton imza anahtarı en az %d bayt olmalı", MinSecretLength)
	}
	if accessTTL <= 0 || refreshTTL <= 0 {
		return nil, errors.New("jeton ömürleri sıfırdan büyük olmalı")
	}
	return &Manager{
		secret:     []byte(secret),
		accessTTL:  accessTTL,
		refreshTTL: refreshTTL,
		now:        time.Now,
	}, nil
}

// IssueAccess, bir access jetonu üretir. Kullanıcı kimliğini ve rolünü taşır;
// her istekte gönderilir. Rol bilgi amaçlıdır: yetki kararı veritabanındaki
// güncel role göre verilir, çünkü rol jetonun 15 dakikalık ömrü içinde
// değişebilir (ADR-0038).
func (m *Manager) IssueAccess(userID, role string) (Issued, error) {
	return m.issue(userID, role, TypeAccess, m.accessTTL)
}

// IssueRefresh, bir refresh jetonu üretir. Rol taşımaz; yalnız yeni access
// almak için kullanılır.
func (m *Manager) IssueRefresh(userID string) (Issued, error) {
	return m.issue(userID, "", TypeRefresh, m.refreshTTL)
}

// issue, ortak üretim mantığı: jti üret, claim'leri doldur, HS256 ile imzala.
func (m *Manager) issue(userID, role string, tok Type, ttl time.Duration) (Issued, error) {
	if userID == "" {
		return Issued{}, errors.New("jeton için kullanıcı kimliği boş olamaz")
	}

	jti, err := newJTI()
	if err != nil {
		return Issued{}, fmt.Errorf("jti üretilemedi: %w", err)
	}

	now := m.now()
	exp := now.Add(ttl)

	claims := Claims{
		Role: role,
		Tok:  tok,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			ID:        jti,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
		},
	}

	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
	if err != nil {
		return Issued{}, fmt.Errorf("jeton imzalanamadı: %w", err)
	}

	return Issued{Token: signed, JTI: jti, ExpiresAt: exp}, nil
}

// Verify, bir jetonu doğrular: imza doğru mu, süresi dolmuş mu, beklenen türde
// mi. Geçerliyse claim'leri döndürür. Geçersizse apperr.Unauthorized (401).
//
// İptal kontrolü BURADA yapılmaz (durumsuz); çağıran katman jti'yi iptal
// listesine karşı ayrıca kontrol eder.
func (m *Manager) Verify(tokenStr string, want Type) (*Claims, error) {
	claims := &Claims{}

	// jwt.WithValidMethods: yalnız HS256 kabul et. Başka algoritma (ya da
	// "none") taşıyan jeton daha ayrıştırılırken reddedilir (ADR-0039).
	_, err := jwt.ParseWithClaims(tokenStr, claims,
		func(t *jwt.Token) (any, error) { return m.secret, nil },
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithTimeFunc(m.now),
	)
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, apperr.Unauthorized("token.expired", "oturum süresi doldu")
		}
		return nil, apperr.Unauthorized("token.invalid", "geçersiz oturum")
	}

	// Tür kontrolü: refresh jetonu access yerine (ya da tersi) kullanılamaz.
	if claims.Tok != want {
		return nil, apperr.Unauthorized("token.wrong_type", "jeton türü beklenenle uyuşmuyor")
	}

	return claims, nil
}

// newJTI, jeton için benzersiz bir kimlik üretir (16 rastgele bayt, hex).
// Her jetonun ayrı jti'si var ki çıkışta tek tek iptal edilebilsin.
func newJTI() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

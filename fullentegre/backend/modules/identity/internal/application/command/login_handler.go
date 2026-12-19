// ROL:     INBOUND PORT
//          "Giriş yap" komutu ve handler'ı (ADR-0022, ADR-0036 kural 2).
//          Jeton ürettiği ve giriş denemesi yazdığı için command (ADR-0040).
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"
	"fmt"
	"sync"
	"time"

	"fullentegre/modules/identity/internal/application"
	"fullentegre/pkg/apperr"
)

const (
	// Hesap kilidi: aynı (ad-soyad, IP) çiftinden 15 dakikada 5 başarısız
	// denemeden sonra o çift kilitlenir. Başarılı giriş sayacı sıfırlar.
	lockoutWindow   = 15 * time.Minute
	lockoutMaxFails = 5

	// dummyPassword, kullanıcı bulunamadığında doğrulanan sahte özütün düz
	// metni. Gizli değil: amaç yalnız aynı özütleme maliyetini ödemek.
	dummyPassword = "fullentegre-sahte-dogrulama" //nolint:gosec // G101: kimlik bilgisi değil, süre eşitleme için sahte değer
)

// LoginRequest, giriş komutu.
type LoginRequest struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Password  string `json:"password"`
}

// LoginHandler, bağımlılıklarını port arayüzü olarak alır; hangi veritabanı
// ya da özütleme algoritması kullanıldığını bilmez.
type LoginHandler struct {
	users    application.UserRepository
	attempts application.LoginAttemptStore
	activity application.ActivityLogger
	hasher   application.PasswordHasher
	tokens   application.TokenIssuer
	now      func() time.Time

	// dummyCred, kullanıcı yokken Verify'a verilen sahte özüt. İlk ihtiyaçta
	// bir kez üretilir (gerçek özütleyiciyle, aynı tur sayısıyla), sonra
	// yeniden kullanılır.
	dummyOnce sync.Once
	dummyCred *application.Credential
}

func NewLoginHandler(
	users application.UserRepository,
	attempts application.LoginAttemptStore,
	activity application.ActivityLogger,
	hasher application.PasswordHasher,
	tokens application.TokenIssuer,
) *LoginHandler {
	return &LoginHandler{
		users:    users,
		attempts: attempts,
		activity: activity,
		hasher:   hasher,
		tokens:   tokens,
		now:      time.Now,
	}
}

// Handle akışı:
//
//  1. (Ad-soyad, IP) çifti kilitli mi (son başarılı girişten sonra, son 15 dk
//     içinde 5+ başarısız deneme).
//  2. Ad-soyad ile kullanıcıyı bul. Yoksa SAHTE bir özütle yine şifre
//     doğrulaması yapılır, sonra başarısız deneme yazılır.
//  3. Şifreyi doğrula (pasif kullanıcı için de — süre farkı oluşmasın).
//  4. Pasifse ya da şifre yanlışsa başarısız deneme yaz, genel hata dön.
//  5. Başarılı: access + refresh jeton üret, denemeyi ve etkinliği kaydet.
//
// Güvenlik: kullanıcı var/yok ayrımı dışarı sızmaz — ne yanıt mesajından ne
// de yanıt süresinden. Her yolda bir kez pbkdf2 özütlemesi yapılır.
func (h *LoginHandler) Handle(ctx context.Context, req *LoginRequest) (*application.LoginResponse, error) {
	if req.FirstName == "" || req.LastName == "" || req.Password == "" {
		return nil, apperr.Invalid("login.fields_required", "ad, soyad ve şifre boş olamaz")
	}
	ip := application.ClientIPFrom(ctx)

	// 1. Hesap kilidi kontrolü.
	fails, err := h.attempts.RecentFailures(ctx, req.FirstName, req.LastName, ip, h.now().Add(-lockoutWindow))
	if err != nil {
		return nil, fmt.Errorf("giriş denemesi sorgulanamadı: %w", err)
	}
	if fails >= lockoutMaxFails {
		_ = h.activity.Log(ctx, nil, "login.locked",
			fmt.Sprintf("%s %s (%s) — hesap kilitli", req.FirstName, req.LastName, ip))
		return nil, apperr.Unauthorized("login.locked", "çok fazla başarısız deneme, lütfen bekleyiniz")
	}

	// 2. Kullanıcıyı bul.
	row, err := h.users.FindByName(ctx, req.FirstName, req.LastName)
	if err != nil {
		if apperr.IsNotFound(err) {
			h.verifyDummy(req.Password)
			return nil, h.reject(ctx, req, ip, "login.failed", "kullanıcı bulunamadı")
		}
		return nil, fmt.Errorf("kullanıcı sorgulanamadı: %w", err)
	}

	// 3. Şifre doğrula — pasif kullanıcıda da, ki süre farkı oluşmasın.
	passwordOK := h.hasher.Verify(req.Password, row.Credential)

	// 4. Pasif kullanıcı ya da yanlış şifre.
	if !row.User.IsActive() {
		return nil, h.reject(ctx, req, ip, "login.inactive", "hesap pasif")
	}
	if !passwordOK {
		return nil, h.reject(ctx, req, ip, "login.failed", "yanlış şifre")
	}

	// 5. Başarılı giriş: jeton üret.
	userID := row.User.ID()

	access, err := h.tokens.IssueAccess(string(userID), string(row.User.Role()))
	if err != nil {
		return nil, fmt.Errorf("access jeton üretilemedi: %w", err)
	}
	refresh, err := h.tokens.IssueRefresh(string(userID))
	if err != nil {
		return nil, fmt.Errorf("refresh jeton üretilemedi: %w", err)
	}

	// Başarılı deneme kaydı, bu çiftin başarısızlık sayacını sıfırlar.
	_ = h.attempts.Record(ctx, req.FirstName, req.LastName, ip, true)
	_ = h.activity.Log(ctx, &userID, "login.success",
		fmt.Sprintf("%s %s giriş yaptı", req.FirstName, req.LastName))

	return &application.LoginResponse{
		AccessToken:  access.Token,
		RefreshToken: refresh.Token,
		Role:         string(row.User.Role()),
	}, nil
}

// verifyDummy, kullanıcı bulunamadığında sahte bir özüte karşı doğrulama
// yapar. Sonuç kullanılmaz; amaç "kullanıcı yok" yolunun da "şifre yanlış"
// yolu kadar sürmesi. Sahte özüt üretilemezse sessizce geçilir.
func (h *LoginHandler) verifyDummy(password string) {
	h.dummyOnce.Do(func() {
		if c, err := h.hasher.Hash(dummyPassword); err == nil {
			h.dummyCred = &c
		}
	})
	if h.dummyCred != nil {
		_ = h.hasher.Verify(password, *h.dummyCred)
	}
}

// reject, başarısız denemeyi ve etkinliği kaydedip dışarıya tek tip hata
// döner. Sebep yalnız etkinlik kaydına yazılır, yanıta geçmez.
func (h *LoginHandler) reject(ctx context.Context, req *LoginRequest, ip, action, reason string) error {
	_ = h.attempts.Record(ctx, req.FirstName, req.LastName, ip, false)
	_ = h.activity.Log(ctx, nil, action,
		fmt.Sprintf("%s %s (%s) — %s", req.FirstName, req.LastName, ip, reason))
	return apperr.Unauthorized("login.invalid", "ad, soyad veya şifre hatalı")
}

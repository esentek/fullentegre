// ROL:     INBOUND PORT
//          "Giriş yap" komutu ve handler'ı (ADR-0022, ADR-0036 kural 2).
//          Jeton ürettiği ve giriş denemesi yazdığı için command (ADR-0040).
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"
	"fmt"
	"time"

	"fullentegre/modules/identity/internal/application"
	"fullentegre/pkg/apperr"
)

const (
	// Hesap kilidi: 15 dakikada 5 başarısız denemeden sonra hesap kilitlenir.
	lockoutWindow   = 15 * time.Minute
	lockoutMaxFails = 5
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
//  1. Hesap kilitli mi (son 15 dk'da 5+ başarısız deneme).
//  2. Ad-soyad ile kullanıcıyı bul; yoksa başarısız deneme yaz, genel hata dön.
//  3. Kullanıcı pasif mi.
//  4. Şifreyi doğrula; yanlışsa başarısız deneme yaz, genel hata dön.
//  5. Başarılı: access + refresh jeton üret, denemeyi ve etkinliği kaydet.
//
// Güvenlik: kullanıcı var/yok ayrımı dışarı sızmaz — 2, 3 ve 4. adımların
// hepsi aynı mesajı döner.
func (h *LoginHandler) Handle(ctx context.Context, req *LoginRequest) (*application.LoginResponse, error) {
	if req.FirstName == "" || req.LastName == "" || req.Password == "" {
		return nil, apperr.Invalid("login.fields_required", "ad, soyad ve şifre boş olamaz")
	}

	// 1. Hesap kilidi kontrolü.
	fails, err := h.attempts.RecentFailures(ctx, req.FirstName, req.LastName, h.now().Add(-lockoutWindow))
	if err != nil {
		return nil, fmt.Errorf("giriş denemesi sorgulanamadı: %w", err)
	}
	if fails >= lockoutMaxFails {
		_ = h.activity.Log(ctx, nil, "login.locked",
			fmt.Sprintf("%s %s — hesap kilitli", req.FirstName, req.LastName))
		return nil, apperr.Unauthorized("login.locked", "çok fazla başarısız deneme, lütfen bekleyiniz")
	}

	// 2. Kullanıcıyı bul.
	row, err := h.users.FindByName(ctx, req.FirstName, req.LastName)
	if err != nil {
		if apperr.IsNotFound(err) {
			return nil, h.reject(ctx, req, "login.failed", "kullanıcı bulunamadı")
		}
		return nil, fmt.Errorf("kullanıcı sorgulanamadı: %w", err)
	}

	// 3. Pasif kullanıcı kontrolü.
	if !row.User.IsActive() {
		return nil, h.reject(ctx, req, "login.inactive", "hesap pasif")
	}

	// 4. Şifre doğrula.
	if !h.hasher.Verify(req.Password, row.Credential) {
		return nil, h.reject(ctx, req, "login.failed", "yanlış şifre")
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

	_ = h.attempts.Record(ctx, req.FirstName, req.LastName, true)
	_ = h.activity.Log(ctx, &userID, "login.success",
		fmt.Sprintf("%s %s giriş yaptı", req.FirstName, req.LastName))

	return &application.LoginResponse{
		AccessToken:  access.Token,
		RefreshToken: refresh.Token,
		Role:         string(row.User.Role()),
	}, nil
}

// reject, başarısız denemeyi ve etkinliği kaydedip dışarıya tek tip hata
// döner. Sebep yalnız etkinlik kaydına yazılır, yanıta geçmez.
func (h *LoginHandler) reject(ctx context.Context, req *LoginRequest, action, reason string) error {
	_ = h.attempts.Record(ctx, req.FirstName, req.LastName, false)
	_ = h.activity.Log(ctx, nil, action,
		fmt.Sprintf("%s %s — %s", req.FirstName, req.LastName, reason))
	return apperr.Unauthorized("login.invalid", "ad, soyad veya şifre hatalı")
}

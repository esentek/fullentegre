// ROL:     OUTBOUND PORT
//          identity modülünün infrastructure'dan beklediği depo, özütleme ve
//          jeton sözleşmeleri (ADR-0006). command/ ve query/ alt paketleri
//          yalnız bu arayüzleri çağırır; somut PostgreSQL, pbkdf2 ve JWT
//          kodunu görmezler.
// KALIP:   Repository (DDD) + Strategy (GoF, davranışsal)

package application

import (
	"context"
	"time"

	"fullentegre/modules/identity/internal/domain"
	"fullentegre/pkg/token"
)

// UserRow, depodan dönen kullanıcı satırı. Domain User + şifre bilgileri
// bir arada: şifre doğrulamayı application yapar (domain şifreyi bilmez,
// infrastructure doğrulamayı bilmez).
type UserRow struct {
	User        *domain.User
	Credential  Credential
	Permissions []domain.Permission
}

// UserRepository, kullanıcı deposu sözleşmesi.
type UserRepository interface {
	FindByName(ctx context.Context, firstName, lastName string) (*UserRow, error)
	FindByID(ctx context.Context, id domain.UserID) (*UserRow, error)
	Create(ctx context.Context, u *domain.User, cred Credential, perms []domain.Permission) error
	Update(ctx context.Context, u *domain.User) error
	UpdatePermissions(ctx context.Context, id domain.UserID, perms []domain.Permission) error
	List(ctx context.Context) ([]*domain.User, error)
}

// RevokedTokenStore, iptal edilmiş jetonların deposu sözleşmesi.
type RevokedTokenStore interface {
	Revoke(ctx context.Context, jti string, expiresAt time.Time) error
	IsRevoked(ctx context.Context, jti string) (bool, error)
	DeleteExpired(ctx context.Context) (int64, error)
}

// LoginAttemptStore, giriş denemeleri deposu sözleşmesi.
// Hesap kilidi ve hız sınırı bu depodan hesaplanır (ADR-0036 kural 4).
type LoginAttemptStore interface {
	Record(ctx context.Context, firstName, lastName string, succeeded bool) error
	RecentFailures(ctx context.Context, firstName, lastName string, since time.Time) (int, error)
}

// ActivityLogger, admin etkinlik kaydı sözleşmesi (ADR-0036 kural 27).
type ActivityLogger interface {
	Log(ctx context.Context, actorID *domain.UserID, action, detail string) error
	List(ctx context.Context, limit, offset int) ([]ActivityEntry, error)
}

// ActivityEntry, etkinlik kayıt satırı.
type ActivityEntry struct {
	ID      int64
	At      time.Time
	ActorID *domain.UserID
	Action  string
	Detail  string
}

// TokenIssuer, jeton üretme ve doğrulama sözleşmesi. application pkg/token'ı
// doğrudan çağırmaz — bu arayüz araya girer ki test kolay olsun.
type TokenIssuer interface {
	IssueAccess(userID, role string) (token.Issued, error)
	IssueRefresh(userID string) (token.Issued, error)
	Verify(tokenStr string, want token.Type) (*token.Claims, error)
}

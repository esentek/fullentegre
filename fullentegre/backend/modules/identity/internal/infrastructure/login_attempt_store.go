// ROL:     DRIVEN ADAPTER
//          application/ports.go'daki LoginAttemptStore port'unu PostgreSQL ile
//          karşılar (ADR-0036 kural 4). Giriş denemeleri kaydedilir; hesap
//          kilidi ve hız sınırı bu tablodaki verilere dayanır.
// KALIP:   Repository (DDD) + Adapter (GoF, yapısal)

package infrastructure

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type LoginAttemptRepo struct {
	pool *pgxpool.Pool
}

func NewLoginAttemptRepo(pool *pgxpool.Pool) *LoginAttemptRepo {
	return &LoginAttemptRepo{pool: pool}
}

func (r *LoginAttemptRepo) Record(ctx context.Context, firstName, lastName, clientIP string, succeeded bool) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO identity.login_attempts (first_name, last_name, client_ip, succeeded)
		VALUES ($1, $2, $3, $4)`,
		firstName, lastName, clientIP, succeeded)
	return err
}

// RecentFailures, (ad-soyad, IP) çiftinin since'ten sonraki başarısız
// denemelerini sayar. Aynı çiftin son başarılı girişinden önceki denemeler
// sayılmaz: başarılı giriş sayacı sıfırlar.
func (r *LoginAttemptRepo) RecentFailures(ctx context.Context, firstName, lastName, clientIP string, since time.Time) (int, error) {
	var count int
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*)
		  FROM identity.login_attempts
		 WHERE first_name = $1
		   AND last_name  = $2
		   AND client_ip  = $3
		   AND succeeded  = false
		   AND attempted_at >= $4
		   AND attempted_at > COALESCE((
		         SELECT max(attempted_at)
		           FROM identity.login_attempts
		          WHERE first_name = $1
		            AND last_name  = $2
		            AND client_ip  = $3
		            AND succeeded  = true
		       ), '-infinity'::timestamptz)`,
		firstName, lastName, clientIP, since).Scan(&count)
	return count, err
}

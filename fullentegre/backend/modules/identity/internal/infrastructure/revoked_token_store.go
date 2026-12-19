// ROL:     DRIVEN ADAPTER
//          application/ports.go'daki RevokedTokenStore port'unu PostgreSQL ile
//          karşılar (ADR-0036 kural 3). İptal edilen jetonların jti değeri
//          bu tabloda saklanır; authMiddleware her istekte kontrol eder.
// KALIP:   Repository (DDD) + Adapter (GoF, yapısal)

package infrastructure

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type RevokedTokenRepo struct {
	pool *pgxpool.Pool
}

func NewRevokedTokenRepo(pool *pgxpool.Pool) *RevokedTokenRepo {
	return &RevokedTokenRepo{pool: pool}
}

func (r *RevokedTokenRepo) Revoke(ctx context.Context, jti string, expiresAt time.Time) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO identity.revoked_tokens (jti, expires_at)
		VALUES ($1, $2)
		ON CONFLICT (jti) DO NOTHING`,
		jti, expiresAt)
	return err
}

// Consume, jti'yi iptal listesine yazar; satır gerçekten eklendiyse (jti daha
// önce iptal edilmemişse) true döner. ON CONFLICT DO NOTHING ile kontrol ve
// yazma tek sorguda: eşzamanlı iki istekten yalnız biri true alır.
func (r *RevokedTokenRepo) Consume(ctx context.Context, jti string, expiresAt time.Time) (bool, error) {
	tag, err := r.pool.Exec(ctx, `
		INSERT INTO identity.revoked_tokens (jti, expires_at)
		VALUES ($1, $2)
		ON CONFLICT (jti) DO NOTHING`,
		jti, expiresAt)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

func (r *RevokedTokenRepo) IsRevoked(ctx context.Context, jti string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM identity.revoked_tokens WHERE jti = $1)`,
		jti).Scan(&exists)
	return exists, err
}

func (r *RevokedTokenRepo) DeleteExpired(ctx context.Context) (int64, error) {
	tag, err := r.pool.Exec(ctx, `
		DELETE FROM identity.revoked_tokens WHERE expires_at < now()`)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

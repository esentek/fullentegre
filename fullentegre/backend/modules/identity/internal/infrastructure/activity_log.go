// ROL:     DRIVEN ADAPTER
//          application/ports.go'daki ActivityLogger port'unu PostgreSQL ile
//          karşılar (ADR-0036 kural 27). Başarısız girişler ve kullanıcı
//          işlemleri buraya yazılır; admin etkinlik ekranında listelenir.
// KALIP:   Repository (DDD) + Adapter (GoF, yapısal)

package infrastructure

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"fullentegre/modules/identity/internal/application"
	"fullentegre/modules/identity/internal/domain"
)

type ActivityLogRepo struct {
	pool *pgxpool.Pool
}

func NewActivityLogRepo(pool *pgxpool.Pool) *ActivityLogRepo {
	return &ActivityLogRepo{pool: pool}
}

func (r *ActivityLogRepo) Log(ctx context.Context, actorID *domain.UserID, action, detail string) error {
	var actor *string
	if actorID != nil {
		s := string(*actorID)
		actor = &s
	}
	_, err := r.pool.Exec(ctx, `
		INSERT INTO identity.activity_log (actor_id, action, detail)
		VALUES ($1, $2, $3)`,
		actor, action, detail)
	return err
}

func (r *ActivityLogRepo) List(ctx context.Context, limit, offset int) ([]application.ActivityEntry, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, at, actor_id, action, detail
		  FROM identity.activity_log
		 ORDER BY at DESC
		 LIMIT $1 OFFSET $2`,
		limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []application.ActivityEntry
	for rows.Next() {
		var (
			e      application.ActivityEntry
			actor  *string
			detail *string
		)
		if err := rows.Scan(&e.ID, &e.At, &actor, &e.Action, &detail); err != nil {
			return nil, err
		}
		if actor != nil {
			uid := domain.UserID(*actor)
			e.ActorID = &uid
		}
		if detail != nil {
			e.Detail = *detail
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

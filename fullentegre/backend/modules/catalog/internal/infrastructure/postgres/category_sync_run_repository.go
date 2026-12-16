// ROL:     DRIVEN ADAPTER
//          application/port.go'daki CategorySyncRunRepository port'unu
//          PostgreSQL ile karşılar (ADR-0006, ADR-0016, ADR-0047 §7).
// KALIP:   Repository (DDD) + Adapter (GoF, yapısal)

package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"fullentegre/modules/catalog/internal/domain"
)

// CategorySyncRunRepo, pazaryeri çekim kayıtlarının deposu.
type CategorySyncRunRepo struct {
	pool *pgxpool.Pool
}

func NewCategorySyncRunRepo(pool *pgxpool.Pool) *CategorySyncRunRepo {
	return &CategorySyncRunRepo{pool: pool}
}

// All, bütün pazaryerlerinin son çekim kaydını verir.
//
// TEK SORGU: dört satırlık bir tablo için pazaryeri başına sorgu açmanın
// karşılığı yok ve çağıran zaten hepsini birden istiyor.
func (r *CategorySyncRunRepo) All(ctx context.Context) (
	map[string]domain.CategorySyncRun, error) {

	rows, err := r.pool.Query(ctx, `
		SELECT marketplace, last_attempt_at, last_success_at,
		       category_count, change_count, failure
		  FROM catalog.category_sync_runs`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := map[string]domain.CategorySyncRun{}
	for rows.Next() {
		var (
			run       domain.CategorySyncRun
			succeeded *time.Time
		)
		if err := rows.Scan(&run.Marketplace, &run.LastAttemptAt, &succeeded,
			&run.CategoryCount, &run.ChangeCount, &run.Failure); err != nil {
			return nil, err
		}
		if succeeded != nil {
			run.LastSuccessAt = *succeeded
		}
		out[run.Marketplace] = run
	}
	return out, rows.Err()
}

// Record, bir çekim denemesinin sonucunu yazar.
//
// DENEME HER HÂLDE YAZILIYOR, başarısız olsa bile: "haftası doldu mu"
// sorusu son denemeye bakıyor. Yalnız başarılar yazılsaydı sürekli düşen
// bir pazaryeri her turda yeniden denenirdi (ADR-0047 §7).
//
// BAŞARILI ÇEKİM ZAMANI SAKLANIYOR: ekran "ağaç ne kadar bayat" sorusunu
// onunla cevaplıyor ve o soru son denemeyle cevaplanamaz.
func (r *CategorySyncRunRepo) Record(ctx context.Context,
	run domain.CategorySyncRun) error {

	var succeeded *time.Time
	if !run.LastSuccessAt.IsZero() {
		succeeded = &run.LastSuccessAt
	}

	_, err := r.pool.Exec(ctx, `
		INSERT INTO catalog.category_sync_runs (
			marketplace, last_attempt_at, last_success_at,
			category_count, change_count, failure, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, now())
		ON CONFLICT (marketplace) DO UPDATE SET
			last_attempt_at = EXCLUDED.last_attempt_at,
			-- BAŞARISIZ DENEME ESKİ BAŞARIYI SİLMİYOR: coalesce ile
			-- eldeki başarı zamanı korunuyor. Silinseydi ekran "hiç
			-- çekilmemiş" derdi, oysa ağaç duruyor, yalnız bayat.
			last_success_at = coalesce(EXCLUDED.last_success_at,
			                           catalog.category_sync_runs.last_success_at),
			category_count  = CASE WHEN EXCLUDED.failure = ''
			                       THEN EXCLUDED.category_count
			                       ELSE catalog.category_sync_runs.category_count END,
			change_count    = CASE WHEN EXCLUDED.failure = ''
			                       THEN EXCLUDED.change_count
			                       ELSE catalog.category_sync_runs.change_count END,
			failure         = EXCLUDED.failure,
			updated_at      = now()`,
		run.Marketplace, run.LastAttemptAt, succeeded,
		run.CategoryCount, run.ChangeCount, run.Failure)
	return err
}

// ROL:     DRIVEN ADAPTER
//          application/port.go'daki ProductDispatchRepository outbound
//          port'unu PostgreSQL ile karşılar (change 20).
// KALIP:   Repository (DDD) + Adapter (GoF, yapısal)

package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fullentegre/modules/listing/internal/domain"
)

// ProductDispatchRepo, gönderim işleri deposu.
//
// KUYRUK VERİTABANINDA: ayrı bir kuyruk servisi kurulmadı. Tek binary ve
// tek kurulum için fazladan bir servis, bakımı olan ama karşılığı olmayan
// bir parça olurdu (ADR-0005).
type ProductDispatchRepo struct {
	pool *pgxpool.Pool
}

func NewProductDispatchRepo(pool *pgxpool.Pool) *ProductDispatchRepo {
	return &ProductDispatchRepo{pool: pool}
}

// dispatchColumns, okuma sorgularının ortak kolon listesi.
const dispatchColumns = `
	id::text, seller_id::text, product_id::text, channel,
	coalesce(target_partner_id::text, ''), status,
	tracking_key, tracking_taken_at, attempt_count, next_attempt_at,
	last_error, raw_result, created_at, updated_at`

// scanDispatch, bir satırı gönderim işine çevirir.
func scanDispatch(row pgx.Row) (domain.ProductDispatch, error) {
	var (
		d      domain.ProductDispatch
		status string
	)
	err := row.Scan(&d.ID, &d.SellerID, &d.ProductID, &d.Channel,
		&d.TargetPartnerID, &status, &d.TrackingKey, &d.TrackingTakenAt,
		&d.AttemptCount, &d.NextAttemptAt, &d.LastError, &d.RawResult,
		&d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		return d, err
	}
	// STATÜ METİNDEN OKUNUYOR, DOĞRULANMIYOR: veritabanındaki kısıt
	// zaten kabul edilen değerleri sınırlıyor. Burada ikinci bir
	// doğrulama, aynı kuralı iki yerde tutmak olurdu.
	d.Status = domain.DispatchStatus(status)
	return d, nil
}

// ForProduct, bir ürünün gönderim işlerini verir.
//
// KAYIT SAHİPLİĞİ (ADR-0036): sorgu satıcı kimliğiyle birlikte
// çalışıyor.
func (r *ProductDispatchRepo) ForProduct(ctx context.Context,
	sellerID, productID string) ([]domain.ProductDispatch, error) {

	if sellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	rows, err := r.pool.Query(ctx, `
		SELECT `+dispatchColumns+`
		  FROM listing.product_dispatches
		 WHERE seller_id = $1 AND product_id = $2::uuid
		 ORDER BY channel, target_partner_id`, sellerID, productID)
	if err != nil {
		if isInvalidUUIDText(err) {
			return []domain.ProductDispatch{}, nil
		}
		return nil, err
	}
	defer rows.Close()

	out := []domain.ProductDispatch{}
	for rows.Next() {
		d, err := scanDispatch(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// Claim, sırası gelmiş işleri KİLİTLEYEREK alır.
//
// `FOR UPDATE SKIP LOCKED` GEREKİYOR: iki arka plan işi aynı anda
// koşarsa aynı ürünü iki kez göndermeleri gerekir. Pazaryerinde ikinci
// gönderim ya ikinci ilan açıyor ya da hata dönüyor; ikisi de
// istenmiyor. `SKIP LOCKED` ikinci işçiyi bekletmiyor, bir sonraki işe
// geçiriyor.
//
// SATICI SÜZGECİ YOK ve bu bilerek böyle: arka plan işi bütün
// satıcıların kuyruğunu işliyor, bir kullanıcının isteğiyle
// çalışmıyor. Sahiplik kontrolü işin kendi satırındaki satıcı
// kimliğiyle, gönderim anında yapılıyor.
func (r *ProductDispatchRepo) Claim(ctx context.Context,
	status domain.DispatchStatus, now time.Time, limit int) (
	[]domain.ProductDispatch, error) {

	if limit <= 0 {
		return []domain.ProductDispatch{}, nil
	}

	rows, err := r.pool.Query(ctx, `
		SELECT `+dispatchColumns+`
		  FROM listing.product_dispatches
		 WHERE status = $1
		   AND (next_attempt_at IS NULL OR next_attempt_at <= $2)
		 ORDER BY next_attempt_at NULLS FIRST, created_at
		 LIMIT $3
		   FOR UPDATE SKIP LOCKED`, string(status), now, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []domain.ProductDispatch{}
	for rows.Next() {
		d, err := scanDispatch(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// Save, bir işin durumunu yazar.
func (r *ProductDispatchRepo) Save(ctx context.Context,
	job domain.ProductDispatch) error {

	if job.SellerID == "" {
		return domain.ErrOwnerRequired()
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := writeDispatch(ctx, tx, job); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// writeDispatch, bir gönderim işini yazar.
//
// AYRI FONKSİYON, çünkü iki yerden çağrılıyor: kayıt sırasında ilan
// satırlarıyla AYNI İŞLEMDE (change 20 · 6.1) ve arka plan işinden tek
// başına.
//
// HEDEF BAŞINA TEK İŞ: anahtar (ürün, kanal, hedef satıcı). Aynı hedefe
// ikinci bir iş açılsaydı iki arka plan işi aynı ürünü iki kez
// gönderirdi.
func writeDispatch(ctx context.Context, tx pgx.Tx,
	job domain.ProductDispatch) error {

	_, err := tx.Exec(ctx, `
		INSERT INTO listing.product_dispatches
		    (id, seller_id, product_id, channel, target_partner_id,
		     status, tracking_key, tracking_taken_at, attempt_count,
		     next_attempt_at, last_error, raw_result)
		VALUES ($1, $2, $3::uuid, $4, $5::uuid, $6, $7, $8, $9, $10,
		        $11, $12)
		ON CONFLICT (product_id, channel, target_partner_id)
		DO UPDATE SET
		    status = EXCLUDED.status,
		    tracking_key = EXCLUDED.tracking_key,
		    tracking_taken_at = EXCLUDED.tracking_taken_at,
		    attempt_count = EXCLUDED.attempt_count,
		    next_attempt_at = EXCLUDED.next_attempt_at,
		    last_error = EXCLUDED.last_error,
		    raw_result = EXCLUDED.raw_result,
		    updated_at = now()`,
		job.ID, job.SellerID, job.ProductID, job.Channel,
		job.TargetPartnerID, string(job.Status), job.TrackingKey,
		job.TrackingTakenAt, job.AttemptCount, job.NextAttemptAt,
		job.LastError, job.RawResult)
	if isInvalidUUIDText(err) {
		return domain.ErrItemNotFound()
	}
	return err
}

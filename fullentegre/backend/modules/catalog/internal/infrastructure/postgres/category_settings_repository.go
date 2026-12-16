// ROL:     DRIVEN ADAPTER
//          application/port.go'daki CategorySettingsRepository port'unu
//          PostgreSQL ile karşılar (ADR-0006, ADR-0016).
// KALIP:   Repository (DDD) + Adapter (GoF, yapısal)

package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fullentegre/modules/catalog/internal/domain"
)

// CategorySettingsRepo, kategori kaynağı ayarının deposu.
type CategorySettingsRepo struct {
	pool *pgxpool.Pool
}

func NewCategorySettingsRepo(pool *pgxpool.Pool) *CategorySettingsRepo {
	return &CategorySettingsRepo{pool: pool}
}

// Mode, satıcının açık kategori kaynağını döner.
//
// KAYIT YOKSA VARSAYILAN DÖNÜYOR, hata değil: ayar kaydı ilk değiştirmede
// açılıyor ve o ana kadar kurulum varsayılanla çalışıyor.
func (r *CategorySettingsRepo) Mode(ctx context.Context, sellerID string) (
	domain.CategorySourceMode, error) {

	if sellerID == "" {
		return "", domain.ErrOwnerRequired()
	}

	var mode string
	err := r.pool.QueryRow(ctx, `
		SELECT source_mode FROM catalog.category_settings
		WHERE seller_id = $1`, sellerID).Scan(&mode)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.DefaultCategorySourceMode, nil
	}
	if err != nil {
		return "", err
	}
	return domain.CategorySourceMode(mode), nil
}

// SetMode, açık kaynağı değiştirir.
//
// Kayıt yoksa açılıyor. Var olan kaydın seen_sequence'ı KORUNUYOR: mod
// değiştirmek "okudum" bilgisini sıfırlamamalı, yoksa kullanıcı daha önce
// kapattığı değişiklik şeridini yeniden görür.
func (r *CategorySettingsRepo) SetMode(ctx context.Context, sellerID string,
	mode domain.CategorySourceMode) error {

	if sellerID == "" {
		return domain.ErrOwnerRequired()
	}
	if !mode.Valid() {
		return domain.ErrInvalidCategorySource(string(mode))
	}

	_, err := r.pool.Exec(ctx, `
		INSERT INTO catalog.category_settings (seller_id, source_mode)
		VALUES ($1, $2)
		ON CONFLICT (seller_id) DO UPDATE SET
			source_mode = EXCLUDED.source_mode,
			updated_at  = now()`, sellerID, string(mode))
	return err
}

// SeenSequence, kurulumun değişiklik defterinde en son gördüğü sırayı döner.
func (r *CategorySettingsRepo) SeenSequence(ctx context.Context,
	sellerID string) (int64, error) {

	if sellerID == "" {
		return 0, domain.ErrOwnerRequired()
	}

	var sequence int64
	err := r.pool.QueryRow(ctx, `
		SELECT seen_sequence FROM catalog.category_settings
		WHERE seller_id = $1`, sellerID).Scan(&sequence)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return sequence, nil
}

// MarkSeen, görülen sırayı ilerletir.
//
// GERİYE GİTMİYOR (GREATEST): iki ekran aynı anda "okudum" derse eski olanı
// yeni olanı geri almamalı; kullanıcı kapattığı şeridi yeniden görürdü.
func (r *CategorySettingsRepo) MarkSeen(ctx context.Context, sellerID string,
	sequence int64) error {

	if sellerID == "" {
		return domain.ErrOwnerRequired()
	}
	if sequence < 0 {
		return nil
	}

	_, err := r.pool.Exec(ctx, `
		INSERT INTO catalog.category_settings (seller_id, seen_sequence)
		VALUES ($1, $2)
		ON CONFLICT (seller_id) DO UPDATE SET
			seen_sequence = GREATEST(catalog.category_settings.seen_sequence,
			                         EXCLUDED.seen_sequence),
			updated_at    = now()`, sellerID, sequence)
	return err
}

// CreatedAt, kurulumun ayar kaydının açılış anını döner.
//
// KAYIT YOKSA SIFIR ZAMAN dönüyor: kurulum henüz hiçbir ayar yapmamış ve
// defterin tamamı okunuyor. Yanlış bir an uydurmak, kullanıcıya hiç
// görmediği değişiklikleri gizlerdi.
func (r *CategorySettingsRepo) CreatedAt(ctx context.Context,
	sellerID string) (time.Time, error) {

	if sellerID == "" {
		return time.Time{}, domain.ErrOwnerRequired()
	}

	var writtenAt time.Time
	err := r.pool.QueryRow(ctx, `
		SELECT created_at FROM catalog.category_settings
		WHERE seller_id = $1`, sellerID).Scan(&writtenAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, nil
	}
	if err != nil {
		return time.Time{}, err
	}
	return writtenAt, nil
}

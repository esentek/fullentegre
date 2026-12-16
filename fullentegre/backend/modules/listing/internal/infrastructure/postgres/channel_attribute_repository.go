// ROL:     DRIVEN ADAPTER
//          application/port.go'daki ChannelAttributeRepository outbound
//          port'unu PostgreSQL ile karşılar (ADR-0006, ADR-0016).
// KALIP:   Repository (DDD) + Adapter (GoF, yapısal)

package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fullentegre/modules/listing/internal/domain"
)

// ChannelAttributeRepo, kanal öznitelik şeması deposu.
//
// ŞEMA ÖNBELLEKLENİYOR: kullanıcı kategoriyi seçtiği anda form dolmak
// zorunda. Her seçimde dört kanala gitmek hem yavaş hem hız sınırını
// yiyor — bir kanalda kategori servisleri dakikada elli istekle sınırlı.
type ChannelAttributeRepo struct {
	pool *pgxpool.Pool
}

func NewChannelAttributeRepo(pool *pgxpool.Pool) *ChannelAttributeRepo {
	return &ChannelAttributeRepo{pool: pool}
}

// ForCategory, bir kanal kategorisinin özniteliklerini verir.
//
// SIRA ZORUNLULAR ÜSTTE: bir kanalın opsiyonel listesi otuzdan fazla alan
// olabiliyor ve zorunlular aşağı düşerse kullanıcı neyin eksik olduğunu
// göremiyor.
func (r *ChannelAttributeRepo) ForCategory(ctx context.Context,
	channel, categoryExternalID string) ([]domain.ChannelAttribute, error) {

	rows, err := r.pool.Query(ctx, `
		SELECT attribute_external_id, name, required, variant_axis,
		       splits_card, allows_custom_value, allows_multiple_values,
		       supplied_by_product, display_order
		  FROM listing.channel_category_attributes
		 WHERE channel = $1 AND category_external_id = $2
		 ORDER BY required DESC, display_order, name`,
		channel, categoryExternalID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []domain.ChannelAttribute{}
	for rows.Next() {
		a := domain.ChannelAttribute{
			Channel:            channel,
			CategoryExternalID: categoryExternalID,
		}
		if err := rows.Scan(&a.AttributeExternalID, &a.Name, &a.Required,
			&a.VariantAxis, &a.SplitsCard, &a.AllowsCustomValue,
			&a.AllowsMultipleValues, &a.SuppliedByProduct,
			&a.DisplayOrder); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// OptionsFor, bir özniteliğin seçilebilir değerlerini verir.
//
// AYRI SORGU: bir özniteliğin binlerce değeri olabiliyor (renk, beden,
// marka). Şema okunurken hepsini taşımak, formu açmak için megabaytlarca
// veri okumak olurdu.
func (r *ChannelAttributeRepo) OptionsFor(ctx context.Context,
	channel, categoryExternalID, attributeExternalID string) (
	[]domain.ChannelAttributeOption, error) {

	rows, err := r.pool.Query(ctx, `
		SELECT value_external_id, value_label
		  FROM listing.channel_attribute_options
		 WHERE channel = $1 AND category_external_id = $2
		   AND attribute_external_id = $3
		 ORDER BY value_label`,
		channel, categoryExternalID, attributeExternalID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []domain.ChannelAttributeOption{}
	for rows.Next() {
		var o domain.ChannelAttributeOption
		if err := rows.Scan(&o.ValueExternalID, &o.ValueLabel); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// Replace, bir kanal kategorisinin şemasını BAŞTAN yazar.
//
// Kanal öznitelik ekleyip çıkarıyor; bayat şema geçersiz değer
// gönderilmesine yol açıyor. Fark hesaplamak yerine silip yazmak, o
// hesabın hatasını tamamen kaldırıyor.
func (r *ChannelAttributeRepo) Replace(ctx context.Context,
	channel, categoryExternalID string, attrs []domain.ChannelAttribute,
	options map[string][]domain.ChannelAttributeOption) error {

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `
		DELETE FROM listing.channel_attribute_options
		 WHERE channel = $1 AND category_external_id = $2`,
		channel, categoryExternalID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		DELETE FROM listing.channel_category_attributes
		 WHERE channel = $1 AND category_external_id = $2`,
		channel, categoryExternalID); err != nil {
		return err
	}

	now := time.Now()
	for _, a := range attrs {
		if _, err := tx.Exec(ctx, `
			INSERT INTO listing.channel_category_attributes
			    (id, channel, category_external_id, attribute_external_id,
			     name, required, variant_axis, splits_card,
			     allows_custom_value, allows_multiple_values,
			     supplied_by_product, display_order, fetched_at)
			VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $6, $7, $8,
			        $9, $10, $11, $12)`,
			channel, categoryExternalID, a.AttributeExternalID, a.Name,
			a.Required, a.VariantAxis, a.SplitsCard, a.AllowsCustomValue,
			a.AllowsMultipleValues, a.SuppliedByProduct, a.DisplayOrder,
			now); err != nil {
			return err
		}

		for _, o := range options[a.AttributeExternalID] {
			if _, err := tx.Exec(ctx, `
				INSERT INTO listing.channel_attribute_options
				    (id, channel, category_external_id,
				     attribute_external_id, value_external_id,
				     value_label, fetched_at)
				VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $6)`,
				channel, categoryExternalID, a.AttributeExternalID,
				o.ValueExternalID, o.ValueLabel, now); err != nil {
				return err
			}
		}
	}
	return tx.Commit(ctx)
}

// FetchedAt, şemanın en son ne zaman tazelendiğini verir.
//
// Hiç çekilmemişse sıfır zaman dönüyor ve çağıran çekimi tetikliyor.
func (r *ChannelAttributeRepo) FetchedAt(ctx context.Context,
	channel, categoryExternalID string) (time.Time, error) {

	var at time.Time
	err := r.pool.QueryRow(ctx, `
		SELECT max(fetched_at)
		  FROM listing.channel_category_attributes
		 WHERE channel = $1 AND category_external_id = $2`,
		channel, categoryExternalID).Scan(&at)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return time.Time{}, nil
		}
		// max() boş kümede NULL döndürüyor; tarama hatası "hiç çekilmemiş"
		// demek.
		return time.Time{}, nil
	}
	return at, nil
}

// ROL:     DRIVEN ADAPTER
//          application/port.go'daki TransferTemplateRepository outbound
//          port'unu PostgreSQL ile karşılar (ADR-0006, ADR-0016).
// KALIP:   Repository (DDD) + Adapter (GoF, yapısal)

package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fullentegre/modules/listing/internal/domain"
)

// TransferTemplateRepo, aktarım şablonu deposu.
type TransferTemplateRepo struct {
	pool *pgxpool.Pool
}

func NewTransferTemplateRepo(pool *pgxpool.Pool) *TransferTemplateRepo {
	return &TransferTemplateRepo{pool: pool}
}

// ForChannel, bir kanalın şablonlarını verir.
//
// partnerID boşsa kanaldaki BÜTÜN satıcıların şablonları dönüyor: şablon
// listesi ekranı böyle çalışıyor, satıcı kolonu listede görünüyor.
func (r *TransferTemplateRepo) ForChannel(ctx context.Context,
	sellerID, channel, partnerID string) ([]domain.TransferTemplate, error) {

	if sellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	rows, err := r.pool.Query(ctx, `
		SELECT id::text, target_partner_id::text, channel, name, fields
		  FROM listing.transfer_templates
		 WHERE seller_id = $1
		   AND channel = $2
		   AND ($3 = '' OR target_partner_id = NULLIF($3, '')::uuid)
		 ORDER BY target_partner_id, name`, sellerID, channel, partnerID)
	if err != nil {
		if isInvalidUUIDText(err) {
			return []domain.TransferTemplate{}, nil
		}
		return nil, err
	}
	defer rows.Close()

	out := []domain.TransferTemplate{}
	for rows.Next() {
		t, err := scanTemplate(rows)
		if err != nil {
			return nil, err
		}
		t.SellerID = sellerID
		out = append(out, t)
	}
	return out, rows.Err()
}

// FindByID, şablonu satıcı kimliğiyle arar.
func (r *TransferTemplateRepo) FindByID(ctx context.Context,
	sellerID, templateID string) (*domain.TransferTemplate, error) {

	if sellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	row := r.pool.QueryRow(ctx, `
		SELECT id::text, target_partner_id::text, channel, name, fields
		  FROM listing.transfer_templates
		 WHERE id = $1 AND seller_id = $2`, templateID, sellerID)

	t, err := scanTemplate(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) || isInvalidUUIDText(err) {
			return nil, domain.ErrItemNotFound()
		}
		return nil, err
	}
	t.SellerID = sellerID
	return &t, nil
}

// Upsert, şablonu yazar ya da günceller.
func (r *TransferTemplateRepo) Upsert(ctx context.Context,
	t *domain.TransferTemplate) error {

	if t.SellerID == "" {
		return domain.ErrOwnerRequired()
	}

	fields, err := json.Marshal(t.Fields)
	if err != nil {
		return err
	}

	_, err = r.pool.Exec(ctx, `
		INSERT INTO listing.transfer_templates
		    (id, seller_id, target_partner_id, channel, name, fields)
		VALUES ($1, $2, $3::uuid, $4, $5, $6::jsonb)
		ON CONFLICT (id) DO UPDATE
		   SET name = EXCLUDED.name,
		       fields = EXCLUDED.fields,
		       updated_at = now()`,
		t.ID, t.SellerID, t.TargetPartnerID, t.Channel, t.Name, fields)
	if err != nil {
		if isUniqueViolation(err) {
			return domain.ErrTransferTemplateNameTaken(t.Name)
		}
		if isInvalidUUIDText(err) {
			return domain.ErrItemNotFound()
		}
		return err
	}
	return nil
}

// Delete, şablonu siler.
//
// ŞABLONU KULLANAN ÜRÜN SEÇİMİ SİLİNMİYOR, yalnız şablonsuz kalıyor
// (şemada ON DELETE SET NULL). Seçimi silmek, kullanıcının kurduğu hedefi
// habersiz kaldırmak olurdu; ekran "şablon tanımlı değil" diyor.
func (r *TransferTemplateRepo) Delete(ctx context.Context,
	sellerID, templateID string) error {

	if sellerID == "" {
		return domain.ErrOwnerRequired()
	}

	tag, err := r.pool.Exec(ctx, `
		DELETE FROM listing.transfer_templates
		 WHERE id = $1 AND seller_id = $2`, templateID, sellerID)
	if err != nil {
		if isInvalidUUIDText(err) {
			return domain.ErrItemNotFound()
		}
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrItemNotFound()
	}
	return nil
}

// scanTemplate, bir şablon satırını okur.
func scanTemplate(row pgx.Row) (domain.TransferTemplate, error) {
	var (
		t   domain.TransferTemplate
		raw []byte
	)
	if err := row.Scan(&t.ID, &t.TargetPartnerID, &t.Channel,
		&t.Name, &raw); err != nil {
		return domain.TransferTemplate{}, err
	}
	t.Fields = map[string]string{}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &t.Fields); err != nil {
			return domain.TransferTemplate{}, err
		}
	}
	return t, nil
}

// ── Kanaldan okunan depo adresleri ────────────────────────────────────────

// ChannelWarehouseAddress, kanalın verdiği depo adresi.
type ChannelWarehouseAddress struct {
	ExternalID string
	Label      string
	Kind       string
}

// WarehouseAddresses, bir satıcının bir kanaldaki depo adreslerini verir.
//
// SAKLANIYOR ÇÜNKÜ ÇEKİMİ PAHALI: bir kanalda bu uç SAATTE BİR İSTEKLE
// sınırlı. Şablon formu her açıldığında çağrılsaydı ikinci açılışta liste
// boş gelirdi.
func (r *TransferTemplateRepo) WarehouseAddresses(ctx context.Context,
	sellerID, channel, partnerID string) ([]ChannelWarehouseAddress, error) {

	if sellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	rows, err := r.pool.Query(ctx, `
		SELECT external_id, label, kind
		  FROM listing.channel_warehouse_addresses
		 WHERE seller_id = $1 AND channel = $2
		   AND target_partner_id = $3::uuid
		 ORDER BY kind, label`, sellerID, channel, partnerID)
	if err != nil {
		if isInvalidUUIDText(err) {
			return []ChannelWarehouseAddress{}, nil
		}
		return nil, err
	}
	defer rows.Close()

	out := []ChannelWarehouseAddress{}
	for rows.Next() {
		var a ChannelWarehouseAddress
		if err := rows.Scan(&a.ExternalID, &a.Label, &a.Kind); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// ReplaceWarehouseAddresses, kanaldan çekilen adres listesini saklar.
func (r *TransferTemplateRepo) ReplaceWarehouseAddresses(ctx context.Context,
	sellerID, channel, partnerID string,
	addresses []ChannelWarehouseAddress) error {

	if sellerID == "" {
		return domain.ErrOwnerRequired()
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `
		DELETE FROM listing.channel_warehouse_addresses
		 WHERE seller_id = $1 AND channel = $2
		   AND target_partner_id = $3::uuid`,
		sellerID, channel, partnerID); err != nil {
		if isInvalidUUIDText(err) {
			return domain.ErrItemNotFound()
		}
		return err
	}

	for _, a := range addresses {
		if _, err := tx.Exec(ctx, `
			INSERT INTO listing.channel_warehouse_addresses
			    (id, seller_id, target_partner_id, channel,
			     external_id, label, kind)
			VALUES (gen_random_uuid(), $1, $2::uuid, $3, $4, $5, $6)`,
			sellerID, partnerID, channel,
			a.ExternalID, a.Label, a.Kind); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

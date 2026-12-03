// ROL:     DRIVEN ADAPTER
//          application/ports.go'daki BusinessPartnerRepository port'unu PostgreSQL ile
//          karşılar (ADR-0006, ADR-0016). Her modül kendi şemasında yaşar.
// KALIP:   Repository (DDD) + Adapter (GoF, yapısal)

package infrastructure

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"fullentegre/modules/partners/internal/domain"
	"fullentegre/pkg/apperr"
)

// BusinessPartnerRepo, iş ortağı deposunun PostgreSQL uygulaması.
type BusinessPartnerRepo struct {
	pool *pgxpool.Pool
}

func NewBusinessPartnerRepo(pool *pgxpool.Pool) *BusinessPartnerRepo {
	return &BusinessPartnerRepo{pool: pool}
}

func (r *BusinessPartnerRepo) Create(ctx context.Context, p *domain.BusinessPartner) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO partners.business_partners
			(id, role, title, tax_office, tax_number,
			 contact_name, contact_phone, contact_email, address, active,
			 channel_seller_name)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
		string(p.ID()), string(p.Role()), p.Title(),
		p.TaxOffice(), p.TaxNumber(),
		p.ContactName(), p.ContactPhone(), p.ContactEmail(),
		p.Address(), p.IsActive(),
		nullIfEmpty(p.ChannelSellerName()))
	if err != nil {
		if isUniqueViolation(err) {
			return apperr.Conflict("business_partner.duplicate", "bu kayıt zaten mevcut")
		}
		return err
	}
	return nil
}

func (r *BusinessPartnerRepo) FindByID(ctx context.Context, id domain.BusinessPartnerID) (*domain.BusinessPartner, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, role, title, tax_office, tax_number,
		       contact_name, contact_phone, contact_email, address, active,
		       channel_seller_name
		  FROM partners.business_partners
		 WHERE id = $1`,
		string(id))

	return scanBusinessPartner(row)
}

func (r *BusinessPartnerRepo) FindOwner(ctx context.Context) (*domain.BusinessPartner, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, role, title, tax_office, tax_number,
		       contact_name, contact_phone, contact_email, address, active,
		       channel_seller_name
		  FROM partners.business_partners
		 WHERE role = 'owner'`)

	return scanBusinessPartner(row)
}

func (r *BusinessPartnerRepo) List(ctx context.Context, role domain.BusinessPartnerRole) ([]*domain.BusinessPartner, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, role, title, tax_office, tax_number,
		       contact_name, contact_phone, contact_email, address, active,
		       channel_seller_name
		  FROM partners.business_partners
		 WHERE role = $1
		 ORDER BY created_at`,
		string(role))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var partners []*domain.BusinessPartner
	for rows.Next() {
		var (
			id, rl, title, taxOff, taxNo string
			cName, cPhone, cEmail, addr  string
			active                       bool
			sellerName                   *string // NULL olabilir
		)
		if err := rows.Scan(&id, &rl, &title, &taxOff, &taxNo,
			&cName, &cPhone, &cEmail, &addr, &active, &sellerName); err != nil {
			return nil, err
		}
		partners = append(partners, domain.RehydrateBusinessPartner(
			domain.BusinessPartnerID(id), domain.BusinessPartnerRole(rl), title,
			taxOff, taxNo, cName, cPhone, cEmail, addr, active,
			emptyIfNull(sellerName)))
	}
	return partners, rows.Err()
}

func (r *BusinessPartnerRepo) Update(ctx context.Context, p *domain.BusinessPartner) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE partners.business_partners
		   SET title = $2, tax_office = $3, tax_number = $4,
		       contact_name = $5, contact_phone = $6, contact_email = $7,
		       address = $8, active = $9, channel_seller_name = $10,
		       updated_at = now()
		 WHERE id = $1`,
		string(p.ID()), p.Title(), p.TaxOffice(), p.TaxNumber(),
		p.ContactName(), p.ContactPhone(), p.ContactEmail(),
		p.Address(), p.IsActive(),
		nullIfEmpty(p.ChannelSellerName()))
	if err != nil {
		if isUniqueViolation(err) {
			return apperr.Conflict("business_partner.duplicate_unique_field",
				"girilen bilgilerden biri başka bir kayıtta kullanılıyor")
		}
		return err
	}
	return nil
}

func (r *BusinessPartnerRepo) Delete(ctx context.Context, id domain.BusinessPartnerID) error {
	_, err := r.pool.Exec(ctx,
		`DELETE FROM partners.business_partners WHERE id = $1`, string(id))
	return err
}

func (r *BusinessPartnerRepo) ExistsByTaxNumber(ctx context.Context, taxNumber string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM partners.business_partners
			 WHERE tax_number = $1 AND tax_number != ''
		)`, taxNumber).Scan(&exists)
	return exists, err
}

// ExistsByChannelSellerName, verilen kanal satıcı adının başka bir kayıtta
// kullanılıp kullanılmadığını söyler.
//
// excludeID güncelleme için: kaydın kendi adı çakışma sayılmamalı, yoksa
// kullanıcı adres değiştirirken "bu ad kullanılıyor" hatası alırdı.
// Oluşturmada boş geçilir.
//
// Boş ad hiç sorgulanmıyor: boş bırakmak serbest ve birden fazla kayıt boş
// olabilir.
func (r *BusinessPartnerRepo) ExistsByChannelSellerName(
	ctx context.Context,
	name string,
	excludeID domain.BusinessPartnerID,
) (bool, error) {
	if name == "" {
		return false, nil
	}

	var exists bool
	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM partners.business_partners
			 WHERE channel_seller_name = $1
			   AND ($2 = '' OR id::text <> $2)
		)`, name, string(excludeID)).Scan(&exists)
	if err != nil {
		// Geçersiz UUID metni gelirse (hariç tutulan kimlik bozuksa) sorgu
		// patlıyor; böyle bir kayıt zaten yok, çakışma da yok sayılır.
		if isInvalidUUIDText(err) {
			return false, nil
		}
		return false, err
	}
	return exists, nil
}

func scanBusinessPartner(row pgx.Row) (*domain.BusinessPartner, error) {
	var (
		id, rl, title, taxOff, taxNo string
		cName, cPhone, cEmail, addr  string
		active                       bool
		sellerName                   *string // NULL olabilir
	)
	if err := row.Scan(&id, &rl, &title, &taxOff, &taxNo,
		&cName, &cPhone, &cEmail, &addr, &active, &sellerName); err != nil {
		if errors.Is(err, pgx.ErrNoRows) || isInvalidUUIDText(err) {
			return nil, apperr.NotFound("business_partner.not_found", "iş ortağı bulunamadı")
		}
		return nil, err
	}
	return domain.RehydrateBusinessPartner(
		domain.BusinessPartnerID(id), domain.BusinessPartnerRole(rl), title,
		taxOff, taxNo, cName, cPhone, cEmail, addr, active,
		emptyIfNull(sellerName)), nil
}

// nullIfEmpty, boş dizeyi NULL'a çevirir.
//
// Kanal satıcı adı boş bırakılabiliyor ama dolduruldu ise benzersiz olmak
// zorunda. Boş dize olarak yazılsaydı ikinci boş kayıt benzersizlik indeksine
// takılırdı; PostgreSQL NULL değerleri çakıştırmadığı için boşlar NULL
// yazılıyor. Dönüşüm yalnız burada: domain ve application boş dize görüyor.
func nullIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// emptyIfNull, NULL'u boş dizeye çevirir. nullIfEmpty'nin tersi.
func emptyIfNull(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// isInvalidUUIDText, verilen kimlik geçerli bir UUID metni olmadığında
// PostgreSQL'in döndürdüğü 22P02 hatasını yakalar. Böyle bir kimlikle kayıt
// zaten var olamaz, bu yüzden "bulunamadı" sayılır; aksi halde API 404 yerine
// 500 dönerdi.
func isInvalidUUIDText(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "22P02"
}

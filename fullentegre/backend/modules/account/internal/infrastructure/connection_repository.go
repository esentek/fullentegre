// ROL:     DRIVEN ADAPTER
//          application/port.go'daki ConnectionRepository port'unu PostgreSQL
//          ile karşılar (ADR-0006, ADR-0016). Kimlik bilgileri BYTEA olarak
//          şifreli yazılır.
// KALIP:   Repository (DDD) + Adapter (GoF, yapısal)

package infrastructure

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"fullentegre/modules/account/internal/domain"
	"fullentegre/pkg/apperr"
)

// ConnectionRepo, bağlantı deposunun PostgreSQL uygulaması.
type ConnectionRepo struct {
	pool *pgxpool.Pool
}

func NewConnectionRepo(pool *pgxpool.Pool) *ConnectionRepo {
	return &ConnectionRepo{pool: pool}
}

func (r *ConnectionRepo) Create(ctx context.Context, c *domain.PlatformConnection) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO account.platform_connections
			(id, business_partner_id, platform, credentials, status)
		VALUES ($1,$2,$3,$4,$5)`,
		string(c.ID()), c.BusinessPartnerID(), string(c.Platform()),
		c.Credentials(), string(c.Status()))
	if err != nil {
		if isUniqueViolation(err) {
			return apperr.Conflict("connection.duplicate", "bu iş ortağı×platform bağlantısı zaten mevcut")
		}
		return err
	}
	return nil
}

// FindByID, bağlantıyı SAHİBİYLE birlikte arar (ADR-0036 kural 10). Kimlik
// doğru ama iş ortağı farklıysa kayıt yokmuş gibi NotFound döner; başka bir
// satıcının bağlantısının varlığı bile sızdırılmaz.
func (r *ConnectionRepo) FindByID(ctx context.Context, id domain.ConnectionID,
	businessPartnerID string) (*domain.PlatformConnection, error) {

	row := r.pool.QueryRow(ctx, `
		SELECT id, business_partner_id, platform, credentials, status
		  FROM account.platform_connections
		 WHERE id = $1 AND business_partner_id = $2`,
		string(id), businessPartnerID)

	return scanConnection(row)
}

func (r *ConnectionRepo) FindByBusinessPartnerID(ctx context.Context, businessPartnerID string) ([]*domain.PlatformConnection, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, business_partner_id, platform, credentials, status
		  FROM account.platform_connections
		 WHERE business_partner_id = $1
		 ORDER BY created_at`,
		businessPartnerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var conns []*domain.PlatformConnection
	for rows.Next() {
		var (
			id, pid, plat, status string
			creds                 []byte
		)
		if err := rows.Scan(&id, &pid, &plat, &creds, &status); err != nil {
			return nil, err
		}
		conns = append(conns, domain.RehydrateConnection(
			domain.ConnectionID(id), pid,
			domain.Platform(plat), creds,
			domain.ConnectionStatus(status)))
	}
	return conns, rows.Err()
}

// FindConnectedByPlatform, bir pazaryerine bağlı ve DOĞRULANMIŞ
// bağlantıları verir.
//
// SATICIYA GÖRE SÜZÜLMÜYOR ve bu bilinçli: kategori ağacı gibi kurulum
// geneli referans verileri çekilirken hangi satıcının kimliğiyle gidildiği
// sonucu değiştirmiyor (ADR-0047 §2). Satıcıya AİT kayıtların kuralı
// değişmedi; ADR-0036 onlar için yürürlükte.
//
// YALNIZ DOĞRULANMIŞ BAĞLANTI: doğrulanmamış kimlikle pazaryerine gitmek
// zaten yetkisiz dönecek bir istek atmak demek.
func (r *ConnectionRepo) FindConnectedByPlatform(ctx context.Context,
	platform string) ([]*domain.PlatformConnection, error) {

	rows, err := r.pool.Query(ctx, `
		SELECT id, business_partner_id, platform, credentials, status
		  FROM account.platform_connections
		 WHERE platform = $1 AND status = $2
		 ORDER BY created_at`,
		platform, string(domain.StatusOK))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var conns []*domain.PlatformConnection
	for rows.Next() {
		var (
			id, pid, plat, status string
			creds                 []byte
		)
		if err := rows.Scan(&id, &pid, &plat, &creds, &status); err != nil {
			return nil, err
		}
		conns = append(conns, domain.RehydrateConnection(
			domain.ConnectionID(id), pid,
			domain.Platform(plat), creds,
			domain.ConnectionStatus(status)))
	}
	return conns, rows.Err()
}

// Update, kaydı kendi iş ortağı kimliğiyle birlikte günceller. Eşleşen satır
// yoksa NotFound döner; sessizce hiçbir şey yazmamış olmak başarı sayılmaz.
func (r *ConnectionRepo) Update(ctx context.Context, c *domain.PlatformConnection) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE account.platform_connections
		   SET credentials = $3, status = $4, updated_at = now()
		 WHERE id = $1 AND business_partner_id = $2`,
		string(c.ID()), c.BusinessPartnerID(), c.Credentials(), string(c.Status()))
	if err != nil {
		if isInvalidUUIDText(err) {
			return apperr.NotFound("connection.not_found", "bağlantı bulunamadı")
		}
		return err
	}
	if tag.RowsAffected() == 0 {
		return apperr.NotFound("connection.not_found", "bağlantı bulunamadı")
	}
	return nil
}

func (r *ConnectionRepo) Delete(ctx context.Context, id domain.ConnectionID,
	businessPartnerID string) error {

	tag, err := r.pool.Exec(ctx, `
		DELETE FROM account.platform_connections
		 WHERE id = $1 AND business_partner_id = $2`,
		string(id), businessPartnerID)
	if err != nil {
		if isInvalidUUIDText(err) {
			return apperr.NotFound("connection.not_found", "bağlantı bulunamadı")
		}
		return err
	}
	if tag.RowsAffected() == 0 {
		return apperr.NotFound("connection.not_found", "bağlantı bulunamadı")
	}
	return nil
}

func scanConnection(row pgx.Row) (*domain.PlatformConnection, error) {
	var (
		id, pid, plat, status string
		creds                 []byte
	)
	if err := row.Scan(&id, &pid, &plat, &creds, &status); err != nil {
		if errors.Is(err, pgx.ErrNoRows) || isInvalidUUIDText(err) {
			return nil, apperr.NotFound("connection.not_found", "bağlantı bulunamadı")
		}
		return nil, err
	}
	return domain.RehydrateConnection(
		domain.ConnectionID(id), pid,
		domain.Platform(plat), creds,
		domain.ConnectionStatus(status)), nil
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

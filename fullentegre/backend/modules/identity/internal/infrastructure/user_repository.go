// ROL:     DRIVEN ADAPTER
//          application/ports.go'daki UserRepository port'unu PostgreSQL ile
//          karşılar (ADR-0006, ADR-0016). Her sorgu satıcıya bağlı değil —
//          identity modülünde satıcı yok (tek kurulumun kendi çalışanları).
// KALIP:   Repository (DDD) + Adapter (GoF, yapısal)

package infrastructure

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"fullentegre/modules/identity/internal/application"
	"fullentegre/modules/identity/internal/domain"
	"fullentegre/pkg/apperr"
)

// UserRepo, kullanıcı deposunun PostgreSQL uygulaması.
type UserRepo struct {
	pool *pgxpool.Pool
}

func NewUserRepo(pool *pgxpool.Pool) *UserRepo {
	return &UserRepo{pool: pool}
}

func (r *UserRepo) FindByName(ctx context.Context, firstName, lastName string) (*application.UserRow, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, first_name, last_name, salt, password_hash, iterations,
		       role, is_active
		  FROM identity.users
		 WHERE first_name = $1 AND last_name = $2`,
		firstName, lastName)

	return r.scanUserRow(ctx, row)
}

func (r *UserRepo) FindByID(ctx context.Context, id domain.UserID) (*application.UserRow, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, first_name, last_name, salt, password_hash, iterations,
		       role, is_active
		  FROM identity.users
		 WHERE id = $1`,
		string(id))

	return r.scanUserRow(ctx, row)
}

func (r *UserRepo) scanUserRow(ctx context.Context, row pgx.Row) (*application.UserRow, error) {
	var (
		id        string
		firstName string
		lastName  string
		salt      []byte
		hash      []byte
		iter      int
		role      string
		active    bool
	)
	if err := row.Scan(&id, &firstName, &lastName, &salt, &hash, &iter, &role, &active); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperr.NotFound("user.not_found", "kullanıcı bulunamadı")
		}
		return nil, err
	}

	u := domain.RehydrateUser(domain.UserID(id), firstName, lastName, domain.Role(role), active)

	perms, err := r.loadPermissions(ctx, id)
	if err != nil {
		return nil, err
	}

	return &application.UserRow{
		User:        u,
		Credential:  application.Credential{Salt: salt, Hash: hash, Iterations: iter},
		Permissions: perms,
	}, nil
}

func (r *UserRepo) loadPermissions(ctx context.Context, userID string) ([]domain.Permission, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT permission_key FROM identity.user_permissions WHERE user_id = $1`,
		userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var perms []domain.Permission
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			return nil, err
		}
		perms = append(perms, domain.Permission(key))
	}
	return perms, rows.Err()
}

func (r *UserRepo) Create(ctx context.Context, u *domain.User, cred application.Credential, perms []domain.Permission) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
		INSERT INTO identity.users (id, first_name, last_name, salt, password_hash, iterations, role, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		string(u.ID()), u.FirstName(), u.LastName(),
		cred.Salt, cred.Hash, cred.Iterations,
		string(u.Role()), u.IsActive())
	if err != nil {
		if isUniqueViolation(err) {
			return apperr.Conflict("user.name_taken", "bu ad-soyad zaten kayıtlı")
		}
		return err
	}

	for _, p := range perms {
		_, err = tx.Exec(ctx, `
			INSERT INTO identity.user_permissions (user_id, permission_key) VALUES ($1, $2)`,
			string(u.ID()), string(p))
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

// Update, rol ve aktifliği yazar; perms nil değilse izinleri de aynı işlem
// içinde değiştirir. Herhangi bir adım düşerse hiçbir şey yazılmaz.
func (r *UserRepo) Update(ctx context.Context, u *domain.User, perms []domain.Permission) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx, `
		UPDATE identity.users
		   SET role = $2, is_active = $3
		 WHERE id = $1`,
		string(u.ID()), string(u.Role()), u.IsActive())
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return apperr.NotFound("user.not_found", "kullanıcı bulunamadı")
	}

	if perms != nil {
		_, err = tx.Exec(ctx, `DELETE FROM identity.user_permissions WHERE user_id = $1`, string(u.ID()))
		if err != nil {
			return err
		}

		for _, p := range perms {
			_, err = tx.Exec(ctx, `
				INSERT INTO identity.user_permissions (user_id, permission_key) VALUES ($1, $2)`,
				string(u.ID()), string(p))
			if err != nil {
				return err
			}
		}
	}

	return tx.Commit(ctx)
}

func (r *UserRepo) List(ctx context.Context) ([]*domain.User, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, first_name, last_name, role, is_active
		  FROM identity.users
		 ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*domain.User
	for rows.Next() {
		var (
			id, firstName, lastName, role string
			active                        bool
		)
		if err := rows.Scan(&id, &firstName, &lastName, &role, &active); err != nil {
			return nil, err
		}
		users = append(users, domain.RehydrateUser(
			domain.UserID(id), firstName, lastName, domain.Role(role), active))
	}
	return users, rows.Err()
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

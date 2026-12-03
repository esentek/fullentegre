// ROL:     INBOUND PORT
//          "Kullanıcı oluştur" komutu ve handler'ı (ADR-0038). Şifre düz metin
//          olarak hiçbir yere yazılmaz; yalnız özütü saklanır (ADR-0022).
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"fullentegre/modules/identity/internal/application"
	"fullentegre/modules/identity/internal/domain"
	"fullentegre/pkg/apperr"
)

// CreateUserRequest, kullanıcı oluşturma komutu.
type CreateUserRequest struct {
	FirstName   string              `json:"first_name"`
	LastName    string              `json:"last_name"`
	Password    string              `json:"password"`
	Role        domain.Role         `json:"role"`
	Permissions []domain.Permission `json:"permissions"`
}

type CreateUserHandler struct {
	users  application.UserRepository
	hasher application.PasswordHasher
}

func NewCreateUserHandler(users application.UserRepository, hasher application.PasswordHasher) *CreateUserHandler {
	return &CreateUserHandler{users: users, hasher: hasher}
}

func (h *CreateUserHandler) Handle(ctx context.Context, req *CreateUserRequest) (*application.UserResponse, error) {
	if req.FirstName == "" || req.LastName == "" || req.Password == "" {
		return nil, apperr.Invalid("user.fields_required", "ad, soyad ve şifre boş olamaz")
	}
	if !req.Role.Valid() {
		return nil, apperr.Invalid("user.invalid_role", "tanımsız rol")
	}

	id, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("kullanıcı kimliği üretilemedi: %w", err)
	}

	u, err := domain.NewUser(domain.UserID(id.String()), req.FirstName, req.LastName, req.Role)
	if err != nil {
		return nil, err
	}

	cred, err := h.hasher.Hash(req.Password)
	if err != nil {
		return nil, err
	}

	// İzin verilmediyse rolün varsayılan izinleri uygulanır (ADR-0038).
	perms := req.Permissions
	if len(perms) == 0 {
		perms = domain.DefaultPermissions(req.Role)
	}

	if err := h.users.Create(ctx, u, cred, perms); err != nil {
		return nil, err
	}

	out := application.ToUserResponse(u)
	out.Permissions = perms
	return out, nil
}

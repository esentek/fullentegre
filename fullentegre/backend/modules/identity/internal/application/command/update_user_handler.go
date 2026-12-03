// ROL:     INBOUND PORT
//          "Kullanıcıyı güncelle" komutu ve handler'ı (ADR-0038). Rol, aktiflik
//          ve izinler değiştirilebilir; şifre bu uçtan değişmez.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"

	"fullentegre/modules/identity/internal/application"
	"fullentegre/modules/identity/internal/domain"
)

// UpdateUserRequest, güncelleme komutu. ID yol parametresinden gelir.
//
// Role boş bırakılırsa rol değişmez. Active bir işaretçi (*bool): nil ise
// aktiflik değişmez, böylece "false gönderilmedi" ile "false gönderildi"
// ayrılabiliyor. Permissions nil ise izinlere dokunulmaz; boş dizi ise
// kullanıcının bütün izinleri kaldırılır.
type UpdateUserRequest struct {
	ID          string              `json:"-" params:"id"`
	Role        domain.Role         `json:"role"`
	Active      *bool               `json:"active"`
	Permissions []domain.Permission `json:"permissions"`
}

type UpdateUserHandler struct {
	users application.UserRepository
}

func NewUpdateUserHandler(users application.UserRepository) *UpdateUserHandler {
	return &UpdateUserHandler{users: users}
}

func (h *UpdateUserHandler) Handle(ctx context.Context, req *UpdateUserRequest) (*application.Empty, error) {
	id := domain.UserID(req.ID)

	row, err := h.users.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Role != "" && req.Role != row.User.Role() {
		if err := row.User.ChangeRole(req.Role); err != nil {
			return nil, err
		}
	}
	if req.Active != nil {
		if *req.Active {
			row.User.Activate()
		} else {
			row.User.Deactivate()
		}
	}

	if err := h.users.Update(ctx, row.User); err != nil {
		return nil, err
	}

	if req.Permissions != nil {
		if err := h.users.UpdatePermissions(ctx, id, req.Permissions); err != nil {
			return nil, err
		}
	}
	return nil, nil
}

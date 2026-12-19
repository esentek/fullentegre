// ROL:     INBOUND PORT
//          "Kullanıcıyı güncelle" komutu ve handler'ı (ADR-0038). Rol, aktiflik
//          ve izinler değiştirilebilir; şifre bu uçtan değişmez.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"

	"fullentegre/modules/identity/internal/application"
	"fullentegre/modules/identity/internal/domain"
	"fullentegre/pkg/apperr"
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

// Handle akışı:
//
//  1. İzin anahtarlarını doğrula.
//  2. İsteği yapan kullanıcıyı (actor) ve hedefi veritabanından yükle.
//  3. İstek hedefte gerçekte neyi değiştiriyor, hesapla.
//  4. Yetki kuralı (domain.AuthorizeUserUpdate): kendine dokunamaz, admin
//     hesabına ve admin yetkisine yalnız admin dokunur.
//  5. Rol, aktiflik ve izinleri TEK işlemde yaz.
func (h *UpdateUserHandler) Handle(ctx context.Context, req *UpdateUserRequest) (*application.Empty, error) {
	id := domain.UserID(req.ID)

	if req.Permissions != nil {
		if err := domain.ValidatePermissions(req.Permissions); err != nil {
			return nil, err
		}
	}
	if req.Role != "" && !req.Role.Valid() {
		return nil, apperr.Invalid("user.invalid_role", "tanımsız rol")
	}

	actor, err := application.ResolveActor(ctx, h.users)
	if err != nil {
		return nil, err
	}

	row, err := h.users.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	change := domain.UserChange{
		RoleChanged:        req.Role != "" && req.Role != row.User.Role(),
		NewRole:            req.Role,
		ActiveChanged:      req.Active != nil && *req.Active != row.User.IsActive(),
		PermissionsChanged: req.Permissions != nil && !domain.SamePermissions(req.Permissions, row.Permissions),
		NewPermissions:     req.Permissions,
	}

	if actor != nil { // nil: sistem actor'ı
		if err := domain.AuthorizeUserUpdate(actor.User, row.User, row.Permissions, change); err != nil {
			return nil, err
		}
	}

	if change.RoleChanged {
		if err := row.User.ChangeRole(req.Role); err != nil {
			return nil, err
		}
	}
	if change.ActiveChanged {
		if *req.Active {
			row.User.Activate()
		} else {
			row.User.Deactivate()
		}
	}

	if err := h.users.Update(ctx, row.User, req.Permissions); err != nil {
		return nil, err
	}
	return nil, nil
}

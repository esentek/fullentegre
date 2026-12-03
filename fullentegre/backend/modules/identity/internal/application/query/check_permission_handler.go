// ROL:     INBOUND PORT
//          "Bu kullanıcı bu panele girebilir mi" sorgusu ve handler'ı
//          (ADR-0038). HTTP ucu yok; RequirePerm middleware'i modülün gateway
//          metodu üzerinden çağırıyor (ADR-0012, ADR-0040).
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"

	"fullentegre/modules/identity/internal/application"
	"fullentegre/modules/identity/internal/domain"
	"fullentegre/pkg/apperr"
)

// CheckPermissionRequest, izin kontrolü sorgusu. Kullanıcı kimliği ve rol
// doğrulanmış jetondan geliyor, istek gövdesinden değil.
type CheckPermissionRequest struct {
	UserID domain.UserID
	Role   domain.Role
	Want   domain.Permission
}

type CheckPermissionHandler struct {
	users application.UserRepository
}

func NewCheckPermissionHandler(users application.UserRepository) *CheckPermissionHandler {
	return &CheckPermissionHandler{users: users}
}

// Handle, izin varsa nil hata döner. Admin hiç veritabanına gitmez (ADR-0038
// admin muafiyeti); diğer roller için kullanıcının etkin izinlerine bakılır.
func (h *CheckPermissionHandler) Handle(ctx context.Context, req *CheckPermissionRequest) (*application.Empty, error) {
	if req.Role.IsAdmin() {
		return nil, nil
	}

	row, err := h.users.FindByID(ctx, req.UserID)
	if err != nil {
		return nil, apperr.Forbidden("perm.user_gone", "kullanıcı bulunamadı")
	}

	if !domain.HasPermission(req.Role, row.Permissions, req.Want) {
		return nil, apperr.Forbidden("perm.denied", "bu panele erişim yetkiniz yok")
	}
	return nil, nil
}

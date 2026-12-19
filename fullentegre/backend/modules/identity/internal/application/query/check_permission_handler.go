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

// CheckPermissionRequest, izin kontrolü sorgusu. Kullanıcı kimliği doğrulanmış
// jetondan geliyor, istek gövdesinden değil.
//
// Jetondaki rol burada KULLANILMAZ: rol düşürülmüş ya da hesap pasife alınmış
// olabilir ve access jetonu 15 dakika geçerli kalır. Karar her istekte
// veritabanındaki güncel kayda göre verilir.
type CheckPermissionRequest struct {
	UserID domain.UserID
	Want   domain.Permission
}

type CheckPermissionHandler struct {
	users application.UserRepository
}

func NewCheckPermissionHandler(users application.UserRepository) *CheckPermissionHandler {
	return &CheckPermissionHandler{users: users}
}

// Handle, izin varsa nil hata döner. Kullanıcı her istekte depodan okunur
// (admin dahil): bulunamazsa ya da pasifse erişim reddedilir. Admin muafiyeti
// (ADR-0038) depodaki GÜNCEL role göre uygulanır.
func (h *CheckPermissionHandler) Handle(ctx context.Context, req *CheckPermissionRequest) (*application.Empty, error) {
	row, err := h.users.FindByID(ctx, req.UserID)
	if err != nil {
		if apperr.IsNotFound(err) {
			return nil, apperr.Forbidden("perm.user_gone", "kullanıcı bulunamadı")
		}
		return nil, err
	}
	if !row.User.IsActive() {
		return nil, apperr.Forbidden("perm.inactive", "hesabınız pasif")
	}

	if !domain.HasPermission(row.User.Role(), row.Permissions, req.Want) {
		return nil, apperr.Forbidden("perm.denied", "bu panele erişim yetkiniz yok")
	}
	return nil, nil
}

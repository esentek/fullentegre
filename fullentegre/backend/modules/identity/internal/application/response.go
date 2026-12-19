// ROL:     INBOUND PORT
//          Handler'ların döndürdüğü ortak yanıt tipleri ve domain -> yanıt
//          dönüşümü (ADR-0040). Düz Go struct'ları; dış dünyaya (HTTP/JSON)
//          taşınır. command/ ve query/ ikisi de kullandığı için application/
//          kökünde duruyor.
// KALIP:   DTO (Data Transfer Object)

package application

import "fullentegre/modules/identity/internal/domain"

// LoginResponse, başarılı girişte dönen jeton çifti ve rol.
type LoginResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	Role         string `json:"role"`
}

// RefreshResponse, yenilenmiş jeton çifti. Refresh jetonu tek kullanımlık:
// istemci yanıttaki yeni refresh_token'ı saklar, gönderdiği eskisi artık
// geçmez (refresh jetonu döndürme).
type RefreshResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

// UserResponse, bir kullanıcının dışa dönen gösterimi. Şifre özütü taşımaz
// (ADR-0022).
type UserResponse struct {
	ID          string              `json:"id"`
	FirstName   string              `json:"first_name"`
	LastName    string              `json:"last_name"`
	Role        string              `json:"role"`
	Active      bool                `json:"active"`
	Permissions []domain.Permission `json:"permissions,omitempty"`
}

// UserList, kullanıcı listesi yanıtı. JSON'da düz dizi olarak döner.
type UserList []UserResponse

// ActivityResponse, bir etkinlik kaydının dışa dönen gösterimi.
type ActivityResponse struct {
	ID      int64   `json:"id"`
	At      string  `json:"at"`
	ActorID *string `json:"actor_id,omitempty"`
	Action  string  `json:"action"`
	Detail  string  `json:"detail,omitempty"`
}

// ActivityList, etkinlik listesi yanıtı.
type ActivityList []ActivityResponse

// Empty, gövdesi olmayan (204) yanıtlar için.
type Empty struct{}

// ToUserResponse, domain nesnesini dışa dönen yanıta çevirir. command/ ve
// query/ alt paketleri kullandığı için dışa açık.
func ToUserResponse(u *domain.User) *UserResponse {
	return &UserResponse{
		ID:        string(u.ID()),
		FirstName: u.FirstName(),
		LastName:  u.LastName(),
		Role:      string(u.Role()),
		Active:    u.IsActive(),
	}
}

// ActivityTimeLayout, etkinlik zamanının dışa dönen biçimi (RFC 3339).
const ActivityTimeLayout = "2006-01-02T15:04:05Z07:00"

// ToActivityResponse, etkinlik satırını dışa dönen yanıta çevirir.
func ToActivityResponse(e ActivityEntry) ActivityResponse {
	out := ActivityResponse{
		ID:     e.ID,
		At:     e.At.Format(ActivityTimeLayout),
		Action: e.Action,
		Detail: e.Detail,
	}
	if e.ActorID != nil {
		s := string(*e.ActorID)
		out.ActorID = &s
	}
	return out
}

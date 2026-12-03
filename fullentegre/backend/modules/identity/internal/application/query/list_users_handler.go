// ROL:     INBOUND PORT
//          "Kullanıcıları listele" sorgusu ve handler'ı. Şifre özütü
//          döndürmez (ADR-0022).
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"

	"fullentegre/modules/identity/internal/application"
)

// ListUsersRequest, girdi gerektirmez.
type ListUsersRequest struct{}

type ListUsersHandler struct {
	users application.UserRepository
}

func NewListUsersHandler(users application.UserRepository) *ListUsersHandler {
	return &ListUsersHandler{users: users}
}

func (h *ListUsersHandler) Handle(ctx context.Context, _ *ListUsersRequest) (*application.UserList, error) {
	users, err := h.users.List(ctx)
	if err != nil {
		return nil, err
	}

	out := make(application.UserList, len(users))
	for i, u := range users {
		out[i] = *application.ToUserResponse(u)
	}
	return &out, nil
}

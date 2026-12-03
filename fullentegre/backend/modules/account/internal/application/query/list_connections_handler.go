// ROL:     INBOUND PORT
//          "Bir iş ortağının bağlantılarını listele" sorgusu ve handler'ı.
//          Kimlik bilgisi döndürmez.
//
//          İş ortağı kimliği zorunlu: kayıt sahipliği kuralı gereği hiçbir
//          sorgu sahip bilgisi olmadan çalışmaz (ADR-0036).
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"

	"fullentegre/modules/account/internal/application"
	"fullentegre/pkg/apperr"
)

// ListConnectionsRequest, sorgu dizisinden gelir: ?business_partner_id=...
type ListConnectionsRequest struct {
	BusinessPartnerID string `query:"business_partner_id"`
}

type ListConnectionsHandler struct {
	repo application.ConnectionRepository
}

func NewListConnectionsHandler(repo application.ConnectionRepository) *ListConnectionsHandler {
	return &ListConnectionsHandler{repo: repo}
}

func (h *ListConnectionsHandler) Handle(ctx context.Context, req *ListConnectionsRequest) (*application.ConnectionList, error) {
	if req.BusinessPartnerID == "" {
		return nil, apperr.Invalid("connection.business_partner_required",
			"business_partner_id sorgu parametresi gerekli")
	}

	conns, err := h.repo.FindByBusinessPartnerID(ctx, req.BusinessPartnerID)
	if err != nil {
		return nil, err
	}

	out := make(application.ConnectionList, len(conns))
	for i, c := range conns {
		out[i] = *application.ToResponse(c)
	}
	return &out, nil
}

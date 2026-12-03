// ROL:     INBOUND PORT
//          "Etkinlik kaydını listele" sorgusu ve handler'ı (ADR-0036 kural 27).
//          Admin ekranı bu uçtan besleniyor.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"

	"fullentegre/modules/identity/internal/application"
)

const (
	// Sayfa boyutu istemci göndermezse kullanılan varsayılan ve üst sınır.
	// Üst sınır var çünkü sınırsız bir limit tek istekle bütün tabloyu
	// çekebilir. İkisi de openapi.yaml'daki değerlerle aynı olmak zorunda
	// (ADR-0035).
	defaultActivityLimit = 50
	maxActivityLimit     = 200
)

// ListActivityRequest, sorgu dizisinden gelir: ?limit=50&offset=0
type ListActivityRequest struct {
	Limit  int `query:"limit"`
	Offset int `query:"offset"`
}

type ListActivityHandler struct {
	activity application.ActivityLogger
}

func NewListActivityHandler(activity application.ActivityLogger) *ListActivityHandler {
	return &ListActivityHandler{activity: activity}
}

func (h *ListActivityHandler) Handle(ctx context.Context, req *ListActivityRequest) (*application.ActivityList, error) {
	limit, offset := normalizePaging(req.Limit, req.Offset)

	entries, err := h.activity.List(ctx, limit, offset)
	if err != nil {
		return nil, err
	}

	out := make(application.ActivityList, len(entries))
	for i, e := range entries {
		out[i] = application.ToActivityResponse(e)
	}
	return &out, nil
}

// normalizePaging, eksik ya da anlamsız sayfalama değerlerini düzeltir.
// Hata döndürmek yerine düzeltiyor: liste ucu için makul varsayılan,
// istemciyi kırmaktan iyi.
func normalizePaging(limit, offset int) (int, int) {
	if limit <= 0 {
		limit = defaultActivityLimit
	}
	if limit > maxActivityLimit {
		limit = maxActivityLimit
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}

// ROL:     INBOUND PORT
//          "Gönderilmeyi bekleyen paket sayısı" sorgusu ve handler'ı.
//          Panelin sağ üst sayacı.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"

	"fullentegre/modules/order/internal/application"
)

type PendingShipmentCountRequest struct{}

type PendingShipmentCountHandler struct {
	repo application.OrderRepository
}

func NewPendingShipmentCountHandler(repo application.OrderRepository) *PendingShipmentCountHandler {
	return &PendingShipmentCountHandler{repo: repo}
}

// Handle, BÜTÜN satıcıların yeni ve gönderime hazır paketlerinin toplamını
// verir.
//
// Satıcı ve pazaryeri seçiminden BAĞIMSIZ: kullanıcı o gün ne kadar iş
// kaldığını tek bakışta görüyor. Bu yüzden süzgeç almıyor.
func (h *PendingShipmentCountHandler) Handle(ctx context.Context, _ *PendingShipmentCountRequest) (*application.PendingShipmentResponse, error) {
	n, err := h.repo.CountPendingShipment(ctx)
	if err != nil {
		return nil, err
	}
	return &application.PendingShipmentResponse{Count: n}, nil
}

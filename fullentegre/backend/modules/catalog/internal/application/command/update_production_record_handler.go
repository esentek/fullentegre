// ROL:     INBOUND PORT
//          "Üretim kaydının maliyetini düzelt" komutu ve handler'ı.
//
//          YALNIZ MALİYET VE NOT. Miktar buradan değişmiyor: miktar
//          defterdeki hareketin konusu ve burada değiştirilse kayıt ile
//          hareketler ayrışır, bakiye sessizce yanlış kalır. Miktar
//          düzeltmesi hareket defterindeki Düzelt ile yapılıyor.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"
	"strings"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// UpdateProductionRecordRequest, üretim kaydı düzeltme isteği.
type UpdateProductionRecordRequest struct {
	RecordID string `params:"id"`
	SellerID string `json:"seller_id"`

	// UnitCost, bu üretimin birim maliyeti. Boş gönderilirse maliyet
	// temizleniyor: kullanıcı yanlış girdiği fiyatı silebilmek zorunda.
	UnitCost string `json:"unit_cost"`

	Note string `json:"note"`
}

// UpdateProductionRecordHandler, maliyeti ve notu yazar.
type UpdateProductionRecordHandler struct {
	production application.ProductionRepository
}

func NewUpdateProductionRecordHandler(
	production application.ProductionRepository,
) *UpdateProductionRecordHandler {
	return &UpdateProductionRecordHandler{production: production}
}

func (h *UpdateProductionRecordHandler) Handle(ctx context.Context,
	req *UpdateProductionRecordRequest) (*application.Empty, error) {

	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	var cost *domain.Money
	if strings.TrimSpace(req.UnitCost) != "" {
		m, err := domain.ParseMoney(req.UnitCost)
		if err != nil {
			return nil, err
		}
		cost = &m
	}

	if err := h.production.UpdateProductionCost(ctx, req.SellerID,
		req.RecordID, cost, strings.TrimSpace(req.Note)); err != nil {
		return nil, err
	}
	return &application.Empty{}, nil
}

// ROL:     INBOUND PORT
//          "Bu kalemden üretimlerde temsilen ne kadar gitti" sorgusu ve
//          handler'ı.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// GetRepresentativeUseRequest, temsilî tüketim isteği.
type GetRepresentativeUseRequest struct {
	ItemID   string `params:"id"`
	SellerID string `query:"seller_id"`
}

// GetRepresentativeUseHandler, kalemin temsilî tüketimini döner.
//
// NİÇİN VAR: kalemin stoğu üretimde DÜŞMÜYOR — sipariş geldikçe düşüyor,
// çünkü üretim her zaman olmuyor ve mal çoğu zaman sipariş geldikçe
// hazırlanıyor. İkisinde birden düşürülse aynı tüketim iki kez sayılırdı.
//
// Ama kullanıcının "ürettiklerim de hesaba katılırsa elimde ne kalır"
// sorusu meşru. Bu uç o soruyu cevaplıyor ve HİÇBİR ŞEY YAZMIYOR.
type GetRepresentativeUseHandler struct {
	items      application.ItemRepository
	production application.ProductionRepository
	movements  application.MovementRepository
	units      application.UnitRepository
}

func NewGetRepresentativeUseHandler(
	items application.ItemRepository,
	production application.ProductionRepository,
	movements application.MovementRepository,
	units application.UnitRepository,
) *GetRepresentativeUseHandler {
	return &GetRepresentativeUseHandler{
		items: items, production: production,
		movements: movements, units: units,
	}
}

// Handle, listeyi, bugünkü stoğu ve temsilî kalanı döner.
func (h *GetRepresentativeUseHandler) Handle(ctx context.Context,
	req *GetRepresentativeUseRequest) (*application.RepresentativeUseResponse, error) {

	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}
	// Kalem SATICI KİMLİĞİYLE okunuyor (ADR-0036): başka satıcının
	// kaleminin tüketimi sızmıyor.
	item, err := h.items.FindByID(ctx, req.SellerID, req.ItemID)
	if err != nil {
		return nil, err
	}

	rows, total, err := h.production.RepresentativeUse(ctx,
		req.SellerID, req.ItemID)
	if err != nil {
		return nil, err
	}

	balances, err := h.movements.OnHand(ctx, req.SellerID,
		[]string{req.ItemID})
	if err != nil {
		return nil, err
	}
	onHand := balances[req.ItemID]

	unitNames, err := h.units.Names(ctx, req.SellerID, []string{item.UnitID})
	if err != nil {
		return nil, err
	}

	return &application.RepresentativeUseResponse{
		OnHand: onHand.String(),
		Total:  total.String(),
		// TEMSİLÎ KALAN: hiçbir yere yazılmıyor, yalnız gösterim.
		Remaining: onHand.Add(total.Negate()).String(),
		UnitName:  unitNames[item.UnitID],
		Rows:      rows,
	}, nil
}

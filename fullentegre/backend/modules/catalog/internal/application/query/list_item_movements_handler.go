// ROL:     INBOUND PORT
//          "Kalemin hareketlerini listele" sorgusu ve handler'ı. Kalem
//          ekranındaki hareket ve tedarikçi geçmişini dolduruyor.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// ListItemMovementsRequest, bir kalemin hareket geçmişi isteği.
type ListItemMovementsRequest struct {
	ItemID   string `params:"id"`
	SellerID string `query:"seller_id"`

	// IncludeClosed, kapanmış hareketlerin de listelenip listelenmeyeceği.
	//
	// VARSAYILANI KAPALI ve bilerek öyle: bir düzeltme üç satır ediyor
	// (asıl · tersi · doğrusu) ve kullanıcı günlük işte yalnız yaşayan
	// hareketi görmek istiyor. Kapanmış satırlar silinmiyor, yalnız
	// gizleniyor; bakiye hesabı da değişmiyor çünkü kapanmış hareket ve
	// tersi birbirini sıfırlıyor.
	IncludeClosed bool `query:"include_closed"`

	Limit  int `query:"limit"`
	Offset int `query:"offset"`
}

// ListItemMovementsHandler, kalemin hareketlerini döner.
type ListItemMovementsHandler struct {
	items     application.ItemRepository
	movements application.MovementRepository
	suppliers application.SupplierDirectory
}

func NewListItemMovementsHandler(
	items application.ItemRepository,
	movements application.MovementRepository,
	suppliers application.SupplierDirectory,
) *ListItemMovementsHandler {
	return &ListItemMovementsHandler{
		items: items, movements: movements, suppliers: suppliers,
	}
}

// Handle, hareketleri yeniden eskiye döner.
//
// Bu liste aynı zamanda kalemin TEDARİKÇİ GEÇMİŞİ: aynı kalem üç ayrı
// tedarikçiden girdiyse üçü de burada, tarihleriyle ve fiyatlarıyla.
// Kalemin "sabit tedarikçisi" olmadığı için geçmiş ancak buradan okunuyor
// (ADR-0041: tedarikçi hareketin alanı).
func (h *ListItemMovementsHandler) Handle(ctx context.Context, req *ListItemMovementsRequest) (*application.MovementListResponse, error) {
	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}
	if _, err := h.items.FindByID(ctx, req.SellerID, req.ItemID); err != nil {
		return nil, err
	}

	limit := pageSize(req.Limit)
	offset := pageOffset(req.Offset)
	movements, total, err := h.movements.ItemMovements(ctx, req.SellerID, req.ItemID,
		req.IncludeClosed, limit, offset)
	if err != nil {
		return nil, err
	}
	if movements == nil {
		movements = []application.MovementView{}
	}

	// Tedarikçi ADLARI tek istekte çözülüyor: hareket başına ayrı sorgu
	// atılmıyor. Ad hareketin üstünde tutulmuyor, kimliği tutuluyor —
	// tedarikçi kaydı İş ortakları modülünde (ADR-0012, ADR-0016).
	ids := make([]string, 0, len(movements))
	seen := map[string]bool{}
	for _, m := range movements {
		if m.SupplierID != "" && !seen[m.SupplierID] {
			seen[m.SupplierID] = true
			ids = append(ids, m.SupplierID)
		}
	}
	if len(ids) > 0 {
		names, err := h.suppliers.Names(ctx, ids)
		if err != nil {
			return nil, err
		}
		for i := range movements {
			movements[i].SupplierName = names[movements[i].SupplierID]
		}
	}
	return &application.MovementListResponse{
		Movements: movements,
		Page:      application.Page{Total: total, Limit: limit, Offset: offset},
	}, nil
}

// ROL:     INBOUND PORT
//          "Ana kalemi getir" sorgusu. Ana kalem düzeltme sayfasını
//          dolduruyor: kategorinin adı, türü ve altındaki asıl kalemler.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// GetItemGroupRequest, ana kalem detay isteği.
type GetItemGroupRequest struct {
	GroupID  string `params:"id"`
	SellerID string `query:"seller_id"`
}

// GetItemGroupHandler, bir ana kalemi altındaki kalemlerle verir.
type GetItemGroupHandler struct {
	items application.ItemRepository
}

func NewGetItemGroupHandler(items application.ItemRepository) *GetItemGroupHandler {
	return &GetItemGroupHandler{items: items}
}

// Handle, ana kalemi ve altındaki kalemleri döner.
//
// TÜR kategorinin kendi alanı DEĞİL: tür kalemin alanı. Burada gösterilen
// "altındakilerin ortak türü" ve kalemler farklı türlerdeyse boş kalıyor.
// Ayrı bir kolon açılmadı — aynı gerçeği iki yerde tutmak ikisinin
// ayrışmasıyla biter.
func (h *GetItemGroupHandler) Handle(ctx context.Context, req *GetItemGroupRequest) (*application.ItemGroupDetail, error) {
	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	g, err := h.items.GroupDetail(ctx, req.SellerID, req.GroupID)
	if err != nil {
		return nil, err
	}

	// Formüller başka kayıtları çağırabiliyor: toplamlar hesaplanmadan
	// önce onlar çözülüyor.
	var formulas [][]domain.Token
	for _, it := range g.Items {
		formulas = append(formulas, application.FormulasOf(it.Attrs)...)
	}
	outside, err := application.ResolveOutside(ctx, h.items, req.SellerID, formulas)
	if err != nil {
		return nil, err
	}

	out := &application.ItemGroupDetail{
		ID: g.ID, Name: g.Name,
		Items: make([]application.GroupItemRow, 0, len(g.Items)),
	}
	if total, created := application.GroupTotal(g.Items, outside); created {
		out.Total = total.String()
	}

	commonKind := ""
	differentKind := false
	for i, it := range g.Items {
		row := application.GroupItemRow{
			ID: it.ID, Name: it.Name, StockCode: it.StockCode,
			Barcode: it.Barcode, UnitName: it.UnitName,
			ItemType: it.ItemType, ItemTypeText: application.ItemTypeText(domain.ItemType(it.ItemType)),
			Balance: it.Balance.String(),
		}
		for _, a := range it.Attrs {
			if a.ValueType == domain.AttributeFormula {
				row.HasFormula = true
				break
			}
		}
		resolved, err := domain.ResolveAttributes(it.Attrs, it.Fields(), outside)
		if err == nil {
			for _, a := range resolved {
				if a.Key == domain.GroupTotalAttributeKey {
					row.Total = a.Value
				}
			}
		}
		out.Items = append(out.Items, row)

		if i == 0 {
			commonKind = it.ItemType
		} else if it.ItemType != commonKind {
			differentKind = true
		}
	}
	if !differentKind && commonKind != "" {
		out.ItemType = commonKind
		out.ItemTypeText = application.ItemTypeText(domain.ItemType(commonKind))
	}
	return out, nil
}

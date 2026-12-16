// ROL:     INBOUND PORT
//          "Ana kalemleri listele" sorgusu ve handler'ı. Ana Kalemler
//          sayfasını dolduruyor.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// ListItemGroupsRequest, ana kalem listesi isteği.
type ListItemGroupsRequest struct {
	SellerID string `query:"seller_id"`
	Search   string `query:"search"`
	// ItemType boşsa bütün ana kalemler. Doluyken altında o türden en az
	// bir kalem bulunanlar listeleniyor.
	ItemType string `query:"item_type"`
	Limit    int    `query:"limit"`
	Offset   int    `query:"offset"`
}

// ListItemGroupsHandler, ana kalemleri toplamlarıyla döner.
type ListItemGroupsHandler struct {
	items application.ItemRepository
}

func NewListItemGroupsHandler(items application.ItemRepository) *ListItemGroupsHandler {
	return &ListItemGroupsHandler{items: items}
}

// Handle, ana kalemleri ve her birinin toplamını döner.
//
// TOPLAM NE: her asıl kalemde kullanıcının kurduğu "Ana Kalem Cinsinden
// Toplam Miktar" formülünün sonucu. Kategorinin toplamı o sonuçların
// toplamı.
//
//	Lutex 1 Top      formül: Başlangıç Miktarı × A4 Adedi =  500
//	CopyMaster 1 Top formül: Başlangıç Miktarı × A4 Adedi = 2500
//	-----------------------------------------------------------
//	A4 Kağıt / TOPLAM                                     = 3000
//
// Kalemin diğer sayısal özellikleri toplanMIYOR: "A4 Adedi : 100" bir topta
// kaç yaprak olduğunu söylüyor, kategoride kaç yaprak olduğunu değil.
//
// Hesap SQL'de değil burada: formülün değeri önce çözülmek zorunda ve o
// çözüm domain'in işi. Veritabanı formül bilmiyor.
func (h *ListItemGroupsHandler) Handle(ctx context.Context, req *ListItemGroupsRequest) (*application.ItemGroupList, error) {
	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	kind := domain.ItemType(req.ItemType)
	if req.ItemType != "" && !kind.Valid() {
		return nil, domain.ErrItemTypeInvalid(req.ItemType)
	}

	limit, offset := pageSize(req.Limit), pageOffset(req.Offset)

	groups, total, err := h.items.GroupsWithItems(ctx, req.SellerID,
		req.Search, kind, limit, offset)
	if err != nil {
		return nil, err
	}

	// Kalemlerin formülleri BAŞKA kayıtları çağırabiliyor: o kayıtlar
	// hesaptan önce yükleniyor. Tek seferde, kalem başına sorgu açmadan.
	var formulas [][]domain.Token
	for _, g := range groups {
		for _, it := range g.Items {
			formulas = append(formulas, application.FormulasOf(it.Attrs)...)
		}
	}
	outside, err := application.ResolveOutside(ctx, h.items, req.SellerID, formulas)
	if err != nil {
		return nil, err
	}

	out := make([]application.ItemGroupRow, 0, len(groups))
	for _, g := range groups {
		out = append(out, groupRow(g, outside))
	}

	return &application.ItemGroupList{
		Groups: out,
		Page:   application.Page{Total: total, Limit: limit, Offset: offset},
	}, nil
}

// groupRow, bir ana kalemin satırını kurar.
//
// Hesap application.GroupTotal'da: aynı toplamı formül çözümleyicisi de
// hesaplıyor (bir formül kategorinin toplamını çağırabiliyor) ve iki yerde
// iki ayrı hesap olsa aynı kategori iki ayrı sayı verirdi.
func groupRow(g application.GroupWithItems,
	outside map[string]domain.Quantity) application.ItemGroupRow {

	row := application.ItemGroupRow{
		ID: g.ID, Name: g.Name, ItemCount: len(g.Items),
	}
	if total, created := application.GroupTotal(g.Items, outside); created {
		row.Total = total.String()
	}
	return row
}

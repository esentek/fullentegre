// ROL:     INBOUND PORT
//          "Kalemleri listele" sorgusu ve handler'ı. Kalemler ekranının
//          tablosunu dolduruyor.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"
	"strings"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// ListItemsRequest, kalem listesi isteği.
type ListItemsRequest struct {
	// SellerID jetondan değil istemciden geliyor; kayıt sahipliği depo
	// katmanında zorlanıyor (ADR-0036). Boşsa istek reddediliyor.
	SellerID string `query:"seller_id"`

	// Search kalem adı, stok kodu ve barkod üzerinden arıyor.
	Search string `query:"search"`
	// ItemType boşsa bütün türler.
	ItemType string `query:"item_type"`
	// NegativeOnly, "eksideki kalemler" süzgeci. Eksi bakiye bir hata değil,
	// girilmemiş bir giriş hareketinin işareti; görünür olduğu sürece işe
	// yarıyor, o yüzden ayrı bir süzgeci var.
	NegativeOnly bool `query:"negative_only"`
	// GroupID, ANA KALEM süzgeci. Boşsa bütün kategoriler.
	GroupID string `query:"group_id"`

	// Limit verilmezse öntanımlı uygulanıyor; üst sınır aşılamıyor.
	Limit  int `query:"limit"`
	Offset int `query:"offset"`
}

// ListItemsHandler, kalem listesini döner.
type ListItemsHandler struct {
	items application.ItemRepository
}

func NewListItemsHandler(items application.ItemRepository) *ListItemsHandler {
	return &ListItemsHandler{items: items}
}

// Handle, süzülmüş ve sayfalanmış listeyi, süzgece uyan TOPLAM kayıt
// sayısıyla birlikte döner.
//
// Toplam sayı yanıtta zorunlu: masaüstü sayfa sayısını ve "kaç kayıttan
// kaçı" bilgisini bundan hesaplıyor. Sayı dönmezse arayüz ya hepsini
// çekmek ya da sayfa sayısını tahmin etmek zorunda kalıyor.
func (h *ListItemsHandler) Handle(ctx context.Context, req *ListItemsRequest) (*application.ItemListResponse, error) {
	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	kind := domain.ItemType(req.ItemType)
	if req.ItemType != "" && !kind.Valid() {
		return nil, domain.ErrItemTypeInvalid(req.ItemType)
	}

	f := application.ItemFilter{
		SellerID:     req.SellerID,
		Search:       req.Search,
		Type:         kind,
		NegativeOnly: req.NegativeOnly,
		GroupID:      strings.TrimSpace(req.GroupID),
		Limit:        pageSize(req.Limit),
		Offset:       pageOffset(req.Offset),
	}

	items, total, err := h.items.List(ctx, f)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []application.ItemWithBalance{}
	}
	return &application.ItemListResponse{
		Items: items,
		Page:  application.Page{Total: total, Limit: f.Limit, Offset: f.Offset},
	}, nil
}

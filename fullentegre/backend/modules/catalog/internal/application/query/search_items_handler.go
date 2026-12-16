// ROL:     INBOUND PORT
//          "Kalem ara" sorgusu ve handler'ı. Reçete satırının ve fiş
//          satırının arama kutusunu besliyor.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// SearchResultLimit, arama kutusuna dönen en fazla satır sayısı.
//
// Arama kutusu listeleme değil: kullanıcı yazarken açılan küçük bir liste.
// Yüzlerce satır dönerse kutu okunmaz hâle geliyor ve her tuş vuruşunda
// gereksiz veri taşınıyor.
const SearchResultLimit = 20

// SearchItemsRequest, kalem arama isteği.
//
// Bileşen ve fiş satırının kalemi serbest metin olarak YAZILAMIYOR; var
// olan kalemler arasından aranıp seçiliyor. Bu uç o seçimi besliyor.
type SearchItemsRequest struct {
	SellerID string `query:"seller_id"`
	// Kalem adı, stok kodu ya da barkodun bir parçası.
	Search string `query:"search"`
}

// SearchItemsHandler, arama sonuçlarını döner.
type SearchItemsHandler struct {
	items application.ItemRepository
}

func NewSearchItemsHandler(items application.ItemRepository) *SearchItemsHandler {
	return &SearchItemsHandler{items: items}
}

// Handle, eşleşen kalemleri döner.
//
// Her satırda ad, stok kodu ve BİRİM var: bileşen seçilince satırın birimi
// bileşenin kendi biriminden gelmek zorunda ve ekran bunu seçim anında
// bilmeli.
//
// Sonuçlar satıcıya daraltılıyor (ADR-0036): başka satıcının kalemi arama
// kutusunda görünmüyor.
func (h *SearchItemsHandler) Handle(ctx context.Context, req *SearchItemsRequest) (*application.ItemListResponse, error) {
	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	f := application.ItemFilter{
		SellerID: req.SellerID,
		Search:   req.Search,
		Limit:    SearchResultLimit,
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
		Page:  application.Page{Total: total, Limit: f.Limit},
	}, nil
}

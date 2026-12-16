// ROL:     INBOUND PORT
//          "Bileşenin alt bileşenlerini listele" sorgusu ve handler'ı.
//          Reçete ağacının TEK SEVİYE açılışı.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// ListComponentChildrenRequest, bir bileşenin alt satırları isteği.
//
// Ayrı bir use case olmasının sebebi: ağaç KAPALI geliyor ve satıra
// tıklanınca tek seviye isteniyor. Tüm ağacı tek seferde getirmek sınırsız
// derinlikte büyük reçetelerde ekranı kilitler.
type ListComponentChildrenRequest struct {
	ItemID   string `params:"id"`
	SellerID string `query:"seller_id"`
}

// ListComponentChildrenHandler, tek seviye alt bileşenleri döner.
type ListComponentChildrenHandler struct {
	items       application.ItemRepository
	composition application.CompositionRepository
}

func NewListComponentChildrenHandler(
	items application.ItemRepository,
	composition application.CompositionRepository,
) *ListComponentChildrenHandler {
	return &ListComponentChildrenHandler{items: items, composition: composition}
}

// Handle, verilen kalemin birinci seviye bileşenlerini döner.
//
// Her satır "açılabilir mi" bilgisini taşıyor: ekran hangi satırın
// tıklanınca açılacağını bilmek zorunda, yoksa reçetesi olmayan satıra da
// açılma işareti koyar.
//
// Dönen satırlar SALT OKUNUR olarak kullanılıyor. Alt seviyeyi bulunduğu
// ekrandan düzenlemek başka bir kalemin reçetesini değiştirmek demek ve o
// kalem başka ürünlerde de kullanılıyor olabilir; düzeltme o kalemin kendi
// ekranından yapılıyor.
func (h *ListComponentChildrenHandler) Handle(ctx context.Context, req *ListComponentChildrenRequest) (*application.ComponentLineList, error) {
	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}
	if _, err := h.items.FindByID(ctx, req.SellerID, req.ItemID); err != nil {
		return nil, err
	}

	rows, err := h.composition.Lines(ctx, req.SellerID, req.ItemID)
	if err != nil {
		return nil, err
	}
	out := application.ComponentLineList(rows)
	if out == nil {
		out = application.ComponentLineList{}
	}
	return &out, nil
}

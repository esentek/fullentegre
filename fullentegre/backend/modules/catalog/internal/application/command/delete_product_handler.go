// ROL:     INBOUND PORT
//          "Ürünü sil" use case'i.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"
	"strings"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// DeleteProductRequest, ürün silme isteği.
type DeleteProductRequest struct {
	ProductID string `params:"id"`
	SellerID  string `query:"seller_id"`
}

// DeleteProductHandler, ürünü siler.
//
// BAĞLI KALEM VE DEFTERİ ETKİLENMİYOR. Silinen şey satış yüzü; depodaki
// mal yerinde duruyor ve eldeki miktarı değişmiyor (ADR-0043).
//
// Kalem silme komutunun aksine burada ENGEL YOK: ürün kaydı hiçbir
// bakiyenin dayanağı değil. Kalemin silinmesi geçmişi siler, ürününki
// silmez.
type DeleteProductHandler struct {
	products application.ProductRepository
}

func NewDeleteProductHandler(
	products application.ProductRepository,
) *DeleteProductHandler {
	return &DeleteProductHandler{products: products}
}

// Handle, ürünü siler. Yanıt gövdesi yok.
func (h *DeleteProductHandler) Handle(ctx context.Context,
	req *DeleteProductRequest) (*application.Empty, error) {

	if strings.TrimSpace(req.SellerID) == "" {
		return nil, domain.ErrOwnerRequired()
	}
	// Sahiplik: başka satıcının ürünü silinemiyor. Bulunamadı dönüyor;
	// var olup olmadığı sızmıyor.
	if _, err := h.products.FindByID(ctx, req.SellerID, req.ProductID); err != nil {
		return nil, err
	}
	if err := h.products.Delete(ctx, req.SellerID, req.ProductID); err != nil {
		return nil, err
	}
	return &application.Empty{}, nil
}

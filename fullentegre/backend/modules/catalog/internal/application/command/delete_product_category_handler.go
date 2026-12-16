// ROL:     INBOUND PORT
//          "Ürün kategorisini sil" use case'i.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"
	"strings"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// DeleteProductCategoryRequest, kategori silme isteği.
type DeleteProductCategoryRequest struct {
	CategoryID string `params:"id"`
	SellerID   string `query:"seller_id"`
}

// DeleteProductCategoryResponse, silmenin neyi etkilediğini söyler.
type DeleteProductCategoryResponse struct {
	// OrphanedProducts, kategorisiz kalan ürün sayısı. Ekran onay
	// kutusunda bu sayıyı yazıyor; "üç ürün kategorisiz kalacak" demek,
	// "silinecek" demekten bambaşka.
	OrphanedProducts int `json:"orphaned_products"`
}

// DeleteProductCategoryHandler, kategoriyi siler.
//
// ÜRÜNLER SİLİNMİYOR, kategorisiz kalıyor. Alt kategoriler de silinmiyor;
// köke çıkıyorlar. Sessizce üst kategoriye taşınmıyorlar — kullanıcı
// taşındığını görmeden ağacın şekli değişmiş olurdu.
type DeleteProductCategoryHandler struct {
	categories application.ProductCategoryRepository
}

func NewDeleteProductCategoryHandler(
	categories application.ProductCategoryRepository,
) *DeleteProductCategoryHandler {
	return &DeleteProductCategoryHandler{categories: categories}
}

// Handle, kategoriyi siler.
func (h *DeleteProductCategoryHandler) Handle(ctx context.Context,
	req *DeleteProductCategoryRequest) (*DeleteProductCategoryResponse, error) {

	if strings.TrimSpace(req.SellerID) == "" {
		return nil, domain.ErrOwnerRequired()
	}
	// Sahiplik denetimi: başka satıcının kategorisi silinemiyor.
	if _, err := h.categories.FindByID(ctx, req.SellerID, req.CategoryID); err != nil {
		return nil, err
	}

	uncategorizedCount, err := h.categories.Delete(ctx, req.SellerID, req.CategoryID)
	if err != nil {
		return nil, err
	}
	return &DeleteProductCategoryResponse{OrphanedProducts: uncategorizedCount}, nil
}

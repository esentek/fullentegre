// ROL:     INBOUND PORT
//          "Ürün kategorisini güncelle" use case'i: adını değiştirir ya da
//          başka bir üstün altına taşır.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"
	"strings"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// UpdateProductCategoryRequest, kategori düzeltme isteği.
type UpdateProductCategoryRequest struct {
	CategoryID string `params:"id"`
	SellerID   string `json:"seller_id"`

	Name string `json:"name"`

	// ParentID boş gelirse kategori KÖKE taşınıyor. Alan hiç
	// gönderilmediğinde de aynı sonuç doğuyor; "dokunma" diye bir hâl
	// yok, çünkü ağaçta yeri her kaydetmede belli olmak zorunda.
	ParentID string `json:"parent_id"`
}

// UpdateProductCategoryHandler, kategoriyi günceller.
type UpdateProductCategoryHandler struct {
	categories application.ProductCategoryRepository
}

func NewUpdateProductCategoryHandler(
	categories application.ProductCategoryRepository,
) *UpdateProductCategoryHandler {
	return &UpdateProductCategoryHandler{categories: categories}
}

// Handle, kategoriyi günceller.
func (h *UpdateProductCategoryHandler) Handle(ctx context.Context,
	req *UpdateProductCategoryRequest) (*application.ProductCategoryView, error) {

	if strings.TrimSpace(req.SellerID) == "" {
		return nil, domain.ErrOwnerRequired()
	}

	c, err := h.categories.FindByID(ctx, req.SellerID, req.CategoryID)
	if err != nil {
		return nil, err
	}
	if err := c.Rename(req.Name); err != nil {
		return nil, err
	}

	parent := strings.TrimSpace(req.ParentID)
	if parent != "" {
		// SAHİPLİK: başka satıcının kategorisi üst seçilemiyor.
		if _, err := h.categories.FindByID(ctx, req.SellerID, parent); err != nil {
			return nil, err
		}

		// DOLAYLI DÖNGÜ DENETİMİ BURADA.
		//
		// Domain bunu yapamıyor: alt ağacı bilmek gerekiyor ve o bilgi
		// depoda. Döngü kurulursa ağaç okunamaz hâle geliyor — kök
		// arayan sorgu sonsuza kadar dönüyor.
		subtree, err := h.categories.Descendants(ctx, req.SellerID, c.ID)
		if err != nil {
			return nil, err
		}
		for _, id := range subtree {
			if id == parent {
				return nil, domain.ErrProductCategoryCycle(c.Name)
			}
		}
	}
	if err := c.Reparent(parent); err != nil {
		return nil, err
	}

	if err := h.categories.Update(ctx, c); err != nil {
		return nil, err
	}
	return &application.ProductCategoryView{
		ID: c.ID, Name: c.Name, ParentID: c.ParentID,
		Children: []application.ProductCategoryView{},
	}, nil
}

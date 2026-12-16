// ROL:     INBOUND PORT
//          "Ürün kategorisi aç" use case'i.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"
	"strings"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// CreateProductCategoryRequest, kategori açma isteği.
type CreateProductCategoryRequest struct {
	SellerID string `json:"seller_id"`
	Name     string `json:"name"`

	// ParentID boşsa kategori ağacın kökünde.
	ParentID string `json:"parent_id"`
}

// CreateProductCategoryHandler, ürün kategorisi açar.
//
// ANA KALEMDEN AYRI BİR AĞAÇ (ADR-0043): ana kalem depodaki kalemleri
// gruplar ve stok toplamı taşır; bu ağaç sattığımız ürünleri sınıflar.
type CreateProductCategoryHandler struct {
	categories application.ProductCategoryRepository
	ids        application.IDGenerator
}

func NewCreateProductCategoryHandler(
	categories application.ProductCategoryRepository,
	ids application.IDGenerator,
) *CreateProductCategoryHandler {
	return &CreateProductCategoryHandler{categories: categories, ids: ids}
}

// Handle, kategoriyi açar.
func (h *CreateProductCategoryHandler) Handle(ctx context.Context,
	req *CreateProductCategoryRequest) (*application.ProductCategoryView, error) {

	if strings.TrimSpace(req.SellerID) == "" {
		return nil, domain.ErrOwnerRequired()
	}

	// ÜST KATEGORİ SAHİPLİK DENETİMİ: başka satıcının kategorisi üst
	// seçilemiyor (ADR-0036). Bulunamadı dönüyor; var olup olmadığı
	// sızmıyor.
	parent := strings.TrimSpace(req.ParentID)
	if parent != "" {
		if _, err := h.categories.FindByID(ctx, req.SellerID, parent); err != nil {
			return nil, err
		}
	}

	c, err := domain.NewProductCategory(domain.NewProductCategoryRequest{
		ID:       h.ids.NewID(),
		SellerID: req.SellerID,
		Name:     req.Name,
		ParentID: parent,
	})
	if err != nil {
		return nil, err
	}
	if err := h.categories.Create(ctx, c); err != nil {
		return nil, err
	}

	return &application.ProductCategoryView{
		ID: c.ID, Name: c.Name, ParentID: c.ParentID,
		Children: []application.ProductCategoryView{},
	}, nil
}

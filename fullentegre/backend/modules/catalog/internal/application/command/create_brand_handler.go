// ROL:     INBOUND PORT
//          "Yeni marka ekle" komutu ve handler'ı. Marka kalemin özniteliği,
//          bir iş ortağı değil; o yüzden Katalog'da.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"
	"strings"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// CreateBrandRequest, yeni marka isteği. Yalnız ad soruluyor.
type CreateBrandRequest struct {
	SellerID string `json:"seller_id"`
	Name     string `json:"name"`
}

// CreateBrandHandler, marka açar.
type CreateBrandHandler struct {
	brands application.BrandRepository
	ids    application.IDGenerator
}

func NewCreateBrandHandler(brands application.BrandRepository, ids application.IDGenerator) *CreateBrandHandler {
	return &CreateBrandHandler{brands: brands, ids: ids}
}

func (h *CreateBrandHandler) Handle(ctx context.Context, req *CreateBrandRequest) (*application.NamedRecord, error) {
	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, domain.ErrItemNameRequired()
	}

	// Var olanı döndürüyoruz: kullanıcı zaten o markayı seçmek istiyordu.
	if existingID, err := h.brands.FindByName(ctx, req.SellerID, name); err != nil {
		return nil, err
	} else if existingID != "" {
		return &application.NamedRecord{ID: existingID, Name: name}, nil
	}

	id := h.ids.NewID()
	if err := h.brands.Create(ctx, req.SellerID, id, name); err != nil {
		return nil, err
	}
	return &application.NamedRecord{ID: id, Name: name}, nil
}

// ROL:     INBOUND PORT
//          "Kategori kaynağını değiştir" komutu ve handler'ı. Kategori
//          Ayarları penceresindeki seçim bunu çağırıyor.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// SetCategorySourceRequest, kaynak değiştirme isteği.
type SetCategorySourceRequest struct {
	SellerID string `json:"seller_id"`
	Mode     string `json:"mode"`
}

// SetCategorySourceHandler, açık kategori kaynağını değiştirir.
type SetCategorySourceHandler struct {
	settings application.CategorySettingsRepository
}

func NewSetCategorySourceHandler(s application.CategorySettingsRepository) *SetCategorySourceHandler {
	return &SetCategorySourceHandler{settings: s}
}

// Handle, kaynağı değiştirir ve yeni ayarı döner.
//
// VAR OLAN ÜRÜN KATEGORİLERİ SİLİNMİYOR (ADR-0044 §8). Üründe iki ayrı
// kategori alanı duruyor; mod yalnız hangisinin sorulduğunu ve
// gösterildiğini belirliyor. Eski moda dönüldüğünde o kategoriler yine
// görünüyor.
func (h *SetCategorySourceHandler) Handle(ctx context.Context,
	req *SetCategorySourceRequest) (*application.CategorySourceSettings, error) {

	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	mode := domain.CategorySourceMode(req.Mode)
	if !mode.Valid() {
		return nil, domain.ErrInvalidCategorySource(req.Mode)
	}

	if err := h.settings.SetMode(ctx, req.SellerID, mode); err != nil {
		return nil, err
	}

	options := make([]application.CategorySourceOption, 0,
		len(domain.AllCategorySourceModes))
	for _, m := range domain.AllCategorySourceModes {
		options = append(options, application.CategorySourceOption{
			Mode:        string(m),
			Title:       application.CategorySourceTitle(m),
			Description: application.CategorySourceDescription(m),
			Editable:    m.Editable(),
		})
	}

	return &application.CategorySourceSettings{
		Mode:     string(mode),
		Editable: mode.Editable(),
		Options:  options,
	}, nil
}

// ROL:     INBOUND PORT
//          "Kategori kaynağı ayarını getir" sorgusu ve handler'ı. Kategori
//          Ayarları penceresini dolduruyor.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// GetCategorySourceRequest, ayar isteği.
type GetCategorySourceRequest struct {
	SellerID string `query:"seller_id"`
}

// GetCategorySourceHandler, açık kaynağı ve seçenekleri döner.
type GetCategorySourceHandler struct {
	settings application.CategorySettingsRepository
}

func NewGetCategorySourceHandler(s application.CategorySettingsRepository) *GetCategorySourceHandler {
	return &GetCategorySourceHandler{settings: s}
}

// Handle, açık kaynağı seçeneklerle birlikte döner.
//
// SEÇENEKLER SUNUCUDAN GELİYOR, ekran kendi listesini tutmuyor: üçüncü bir
// kaynak eklenirse ekran değişmeden listeye giriyor.
func (h *GetCategorySourceHandler) Handle(ctx context.Context,
	req *GetCategorySourceRequest) (*application.CategorySourceSettings, error) {

	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	mode, err := h.settings.Mode(ctx, req.SellerID)
	if err != nil {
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

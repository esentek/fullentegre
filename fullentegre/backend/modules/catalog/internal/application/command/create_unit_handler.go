// ROL:     INBOUND PORT
//          "Yeni birim ekle" komutu ve handler'ı. Birim listesi kapalı
//          değil: tükettiğin birim satın aldığından farklıysa kendi birimini
//          açıyorsun (ADR-0041 §4).
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// CreateUnitRequest, yeni birim isteği. Yalnız ad soruluyor: amaç ekran
// değiştirmeden kalem formuna dönebilmek.
type CreateUnitRequest struct {
	SellerID string `json:"seller_id"`
	Name     string `json:"name"`
}

// CreateUnitHandler, birim açar.
type CreateUnitHandler struct {
	units application.UnitRepository
	ids   application.IDGenerator
}

func NewCreateUnitHandler(units application.UnitRepository, ids application.IDGenerator) *CreateUnitHandler {
	return &CreateUnitHandler{units: units, ids: ids}
}

func (h *CreateUnitHandler) Handle(ctx context.Context, req *CreateUnitRequest) (*application.NamedRecord, error) {
	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	// Aynı satıcıda iki kere "kg" olmaz. Var olanı döndürüyoruz, hata
	// vermiyoruz: kullanıcı zaten o birimi seçmek istiyordu.
	if existing, err := h.units.FindByName(ctx, req.SellerID, req.Name); err != nil {
		return nil, err
	} else if existing != nil {
		return &application.NamedRecord{ID: existing.ID, Name: existing.Name}, nil
	}

	u, err := domain.NewUnitOfMeasure(h.ids.NewID(), req.SellerID, req.Name)
	if err != nil {
		return nil, err
	}
	if err := h.units.Create(ctx, u); err != nil {
		return nil, err
	}
	return &application.NamedRecord{ID: u.ID, Name: u.Name}, nil
}

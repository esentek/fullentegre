// ROL:     INBOUND PORT
//          "Varsayılan birimleri kur" komutu ve handler'ı. Bir satıcının
//          birim listesi boşken kalem formu açılamıyor; bu uç listeyi
//          hazırlıyor (ADR-0041 §4).
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// SeedDefaultUnitsRequest, varsayılan birim kurulumu isteği.
//
// Yalnız satıcı soruluyor: hangi birimlerin kurulacağı domain'de yazılı
// (domain.DefaultUnitNames), istemci seçmiyor. Seçtirilseydi her istemci
// kendi listesini gönderir ve iki kurulumun birimleri birbirini tutmazdı.
type SeedDefaultUnitsRequest struct {
	SellerID string `json:"seller_id"`
}

// SeedDefaultUnitsHandler, satıcının eksik varsayılan birimlerini açar.
type SeedDefaultUnitsHandler struct {
	units application.UnitRepository
	ids   application.IDGenerator
}

func NewSeedDefaultUnitsHandler(units application.UnitRepository, ids application.IDGenerator) *SeedDefaultUnitsHandler {
	return &SeedDefaultUnitsHandler{units: units, ids: ids}
}

// Handle, eksik olanları açar ve satıcının TÜM birimlerini döner.
//
// TEKRAR ÇAĞRILABİLİR: var olan birim atlanıyor, ikinci kopyası açılmıyor.
// İstemci listeyi boş görünce çağırıyor ve ağ koptuğunda tekrar deniyor;
// her denemede yeni kayıt doğsaydı liste şişerdi.
//
// Dönen liste satıcıya ait (ADR-0036): başka satıcının birimi görünmüyor.
func (h *SeedDefaultUnitsHandler) Handle(ctx context.Context, req *SeedDefaultUnitsRequest) (*application.NamedRecordList, error) {
	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	for _, name := range domain.DefaultUnitNames() {
		existing, err := h.units.FindByName(ctx, req.SellerID, name)
		if err != nil {
			return nil, err
		}
		if existing != nil {
			// Birim zaten var ama yazımı farklı olabilir: daha önceki bir
			// sürüm "adet" diye açmış olabiliyor. Arama büyük küçük harfe
			// bakmadığı için yeni kayıt doğmuyor, eski yazım kalıyordu.
			// Kimlik değişmediğinden o birimi kullanan kalemler etkilenmiyor.
			if existing.Name != name {
				if err := h.units.Rename(ctx, req.SellerID, existing.ID, name); err != nil {
					return nil, err
				}
			}
			continue
		}
		u, err := domain.NewUnitOfMeasure(h.ids.NewID(), req.SellerID, name)
		if err != nil {
			return nil, err
		}
		if err := h.units.Create(ctx, u); err != nil {
			return nil, err
		}
	}

	records, err := h.units.List(ctx, req.SellerID)
	if err != nil {
		return nil, err
	}
	out := make(application.NamedRecordList, 0, len(records))
	for _, u := range records {
		out = append(out, application.NamedRecord{ID: u.ID, Name: u.Name})
	}
	return &out, nil
}

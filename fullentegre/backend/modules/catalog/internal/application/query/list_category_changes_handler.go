// ROL:     INBOUND PORT
//          "Görmediğim kategori değişikliklerini getir" sorgusu ve
//          handler'ı. Kategoriler ekranının üstündeki şeridi dolduruyor.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"
	"time"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// maxCategoryChanges, bir istekte dönen en fazla kayıt.
const maxCategoryChanges = 100

// ListCategoryChangesRequest, değişiklik şeridi isteği.
type ListCategoryChangesRequest struct {
	SellerID string `query:"seller_id"`
	Limit    int    `query:"limit"`
}

// ListCategoryChangesHandler, görülmemiş değişiklikleri etkileriyle döner.
type ListCategoryChangesHandler struct {
	settings application.CategorySettingsRepository
	changes  application.CategoryChangeRepository
	products application.ProductRepository
}

func NewListCategoryChangesHandler(
	settings application.CategorySettingsRepository,
	changes application.CategoryChangeRepository,
	products application.ProductRepository,
) *ListCategoryChangesHandler {
	return &ListCategoryChangesHandler{
		settings: settings, changes: changes, products: products,
	}
}

// Handle, kullanıcının görmediği değişiklikleri döner.
//
// SİSTEM MODUNDA ŞERİT YOK: kurulumun kendi ağacı pazaryerinden
// değişmiyor, değişiklik diye bir şey olmuyor.
//
// ETKİLENEN ÜRÜN SAYISI BURADA HESAPLANIYOR. Kaynak kimin hangi ürünü
// olduğunu bilmiyor ve bilmemeli (ADR-0044). Asıl bilgi de bu: "Bebek
// Diş Macunu silindi" tek başına bilgi, "senin 3 ürünün oradaydı" eyleme
// çağrı.
func (h *ListCategoryChangesHandler) Handle(ctx context.Context,
	req *ListCategoryChangesRequest) (*application.CategoryChangeListResponse, error) {

	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	mode, err := h.settings.Mode(ctx, req.SellerID)
	if err != nil {
		return nil, err
	}
	if mode != domain.SourceSmart {
		return &application.CategoryChangeListResponse{
			Changes: []application.CategoryChangeView{},
		}, nil
	}

	limit := req.Limit
	if limit <= 0 || limit > maxCategoryChanges {
		limit = maxCategoryChanges
	}

	sequence, err := h.settings.SeenSequence(ctx, req.SellerID)
	if err != nil {
		return nil, err
	}
	// Hiç okumamış kurulum kendi açılış anından sonrasını istiyor;
	// defterin tamamı dönseydi kurulumdan önceki, onu hiç ilgilendirmeyen
	// değişiklikler de gelirdi.
	setupTime, err := h.settings.CreatedAt(ctx, req.SellerID)
	if err != nil {
		return nil, err
	}

	// HİÇ OKUMAMIŞ KURULUM TARİHE GÖRE OKUYOR: sıra işareti sıfırken
	// defterin tamamı dönseydi kurulumdan önceki, onu hiç ilgilendirmeyen
	// değişiklikler de gelirdi.
	var raw []domain.CategoryChange
	if sequence > 0 {
		raw, err = h.changes.Since(ctx, sequence, limit)
	} else {
		raw, err = h.changes.SinceTime(ctx, setupTime, limit)
	}
	if err != nil {
		return nil, application.CategorySourceError(err)
	}
	if len(raw) == 0 {
		return &application.CategoryChangeListResponse{
			Changes: []application.CategoryChangeView{},
		}, nil
	}

	// Etkilenen ürün sayıları PAZARYERİ BAŞINA TEK SORGUDA.
	idsByMarketplace := map[string][]string{}
	for _, c := range raw {
		idsByMarketplace[c.Marketplace] =
			append(idsByMarketplace[c.Marketplace], c.ExternalID)
	}
	numbers := map[string]map[string]int{}
	for marketplace, ids := range idsByMarketplace {
		quantities, err := h.products.CountBySourceCategory(ctx, req.SellerID,
			marketplace, ids)
		if err != nil {
			return nil, err
		}
		numbers[marketplace] = quantities
	}

	// LatestSequence DÖNEN KAYITLARIN EN BÜYÜĞÜ, defterin sonu değil:
	// kullanıcı ekranda gördüğü kadarını okumuş sayılıyor.
	var lastSequence int64
	out := make([]application.CategoryChangeView, 0, len(raw))
	for _, c := range raw {
		if c.Sequence > lastSequence {
			lastSequence = c.Sequence
		}
		out = append(out, application.CategoryChangeView{
			Sequence:         c.Sequence,
			Marketplace:      c.Marketplace,
			ExternalID:       c.ExternalID,
			Kind:             string(c.Kind),
			CategoryPath:     c.CategoryPath,
			OldName:          c.OldName,
			NewName:          c.NewName,
			DetectedAt:       c.DetectedAt.Format(time.RFC3339),
			AffectedProducts: numbers[c.Marketplace][c.ExternalID],
		})
	}

	return &application.CategoryChangeListResponse{
		Changes:        out,
		LatestSequence: lastSequence,
	}, nil
}

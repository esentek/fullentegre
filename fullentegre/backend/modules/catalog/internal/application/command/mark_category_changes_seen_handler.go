// ROL:     INBOUND PORT
//          "Kategori değişikliklerini okudum" komutu ve handler'ı.
//          Şeritteki "Okudum, kapat" düğmesi bunu çağırıyor.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// MarkCategoryChangesSeenRequest, okundu bildirimi.
type MarkCategoryChangesSeenRequest struct {
	SellerID string `json:"seller_id"`

	// Sequence, şeritte gösterilen kayıtların en büyük sırası.
	Sequence int64 `json:"sequence"`
}

// MarkCategoryChangesSeenHandler, görülen sırayı ilerletir.
type MarkCategoryChangesSeenHandler struct {
	settings application.CategorySettingsRepository
}

func NewMarkCategoryChangesSeenHandler(
	s application.CategorySettingsRepository) *MarkCategoryChangesSeenHandler {
	return &MarkCategoryChangesSeenHandler{settings: s}
}

// Handle, okundu işaretini ilerletir.
//
// İŞARET KURULUM TARAFINDA DURUYOR, serviste değil: "okudum" bilgisi
// kurulumun kendi verisi ve her kurulum defterin farklı yerinde kalmış
// olabilir (ADR-0044).
//
// GERİYE GİTMİYOR: iki ekran aynı anda "okudum" derse eski olanı yeni
// olanı geri almamalı, yoksa kullanıcı kapattığı şeridi yeniden görür.
// Kuralı depo uyguluyor.
func (h *MarkCategoryChangesSeenHandler) Handle(ctx context.Context,
	req *MarkCategoryChangesSeenRequest) (*application.CategorySourceSettings, error) {

	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	if err := h.settings.MarkSeen(ctx, req.SellerID, req.Sequence); err != nil {
		return nil, err
	}

	mode, err := h.settings.Mode(ctx, req.SellerID)
	if err != nil {
		return nil, err
	}

	return &application.CategorySourceSettings{
		Mode:     string(mode),
		Editable: mode.Editable(),
	}, nil
}

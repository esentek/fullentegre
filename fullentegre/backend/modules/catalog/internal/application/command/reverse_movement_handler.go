// ROL:     INBOUND PORT
//          "Hareketi ters hareketle kapat" komutu ve handler'ı.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// ReverseMovementRequest, tek hareketi kapatma isteği.
//
// Kaydedilmiş hareket DÜZENLENMİYOR ve silinmiyor. Düzeltme, aynı miktarı
// karşı yönde taşıyan yeni bir satır; iki satır da defterde duruyor ve
// "dün bakiye kaçtı" sorusunun cevabı sabit kalıyor.
type ReverseMovementRequest struct {
	MovementID string `params:"id"`
	SellerID   string `json:"seller_id"`
}

// ReverseMovementHandler, ters hareketi yazar.
type ReverseMovementHandler struct {
	movements application.MovementRepository
	ids       application.IDGenerator
}

func NewReverseMovementHandler(
	movements application.MovementRepository,
	ids application.IDGenerator,
) *ReverseMovementHandler {
	return &ReverseMovementHandler{movements: movements, ids: ids}
}

func (h *ReverseMovementHandler) Handle(ctx context.Context, req *ReverseMovementRequest) (*application.MovementView, error) {
	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}
	m, err := h.movements.FindOpenMovement(ctx, req.SellerID, req.MovementID)
	if err != nil {
		return nil, err
	}

	// AÇILIŞ GERİ ALINMIYOR. Defterin başlangıç noktası: geri alınırsa
	// kalemin nereden başladığı kayboluyor ve bütün bakiye dayanaksız
	// kalıyor. Miktarı yanlışsa kalem ekranındaki eldeki miktar kutusundan
	// düzeltiliyor.
	if m.Kind == domain.KindOpening {
		return nil, domain.ErrOpeningNotReversible()
	}

	reversal, err := m.Reverse(h.ids.NewID())
	if err != nil {
		return nil, err
	}
	if err := reversal.Validate(); err != nil {
		return nil, err
	}
	if err := h.movements.CreateMovement(ctx, reversal); err != nil {
		return nil, err
	}

	absolute := reversal.Quantity
	if absolute.IsNegative() {
		absolute = absolute.Negate()
	}
	return &application.MovementView{
		ID: reversal.ID, Kind: string(reversal.Kind),
		KindText: application.MovementKindText(reversal.Kind),
		Inbound:  !reversal.Quantity.IsNegative(),
		Quantity: absolute.String(),
	}, nil
}

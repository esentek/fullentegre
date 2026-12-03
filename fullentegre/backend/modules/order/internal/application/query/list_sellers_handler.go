// ROL:     INBOUND PORT
//          "Satıcıları listele" sorgusu ve handler'ı. Panelin üst
//          sekmelerini dolduruyor.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"

	"fullentegre/modules/order/internal/application"
)

type ListSellersRequest struct{}

type ListSellersHandler struct {
	sellers application.SellerDirectory
}

func NewListSellersHandler(s application.SellerDirectory) *ListSellersHandler {
	return &ListSellersHandler{sellers: s}
}

// Handle, pazaryeri bağlantısı olan iş ortaklarını döner.
//
// Liste İKİ MODÜLÜN KESİŞİMİ: partners kanal satıcı adını, account
// doğrulanmış bağlantıyı veriyor. İkisi de gateway ile okunuyor (ADR-0012);
// order modülü başka modülün tablosuna bakmıyor (ADR-0016).
func (h *ListSellersHandler) Handle(ctx context.Context, _ *ListSellersRequest) (*application.SellerListResponse, error) {
	sellers, err := h.sellers.ListSellers(ctx)
	if err != nil {
		return nil, err
	}

	out := make(application.SellerListResponse, 0, len(sellers))
	for _, s := range sellers {
		// Sekmede kanal satıcı adı yazıyor; girilmemişse unvana düşülüyor
		// ki sekme adsız kalmasın.
		name := s.ChannelName
		if name == "" {
			name = s.Title
		}

		mps := make([]string, 0, len(s.Marketplaces))
		for _, m := range s.Marketplaces {
			mps = append(mps, string(m))
		}

		out = append(out, application.SellerResponse{
			ID: s.ID, Name: name, IsOwner: s.IsOwner, Marketplaces: mps,
		})
	}
	return &out, nil
}

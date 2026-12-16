// ROL:     INBOUND PORT
//          "Satıcıları listele" sorgusu ve handler'ı. Kalemler ve Hareket
//          Girişi ekranlarının satıcı seçimini dolduruyor.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"

	"fullentegre/modules/catalog/internal/application"
)

// ListSellersRequest, satıcı listesi isteği.
//
// SATICI KİMLİĞİ YOK: sorunun kendisi "hangi satıcılar var". Kalem ekranı
// işe bu listeyle başlıyor; bir satıcı kimliği olmadan çağrılmak zorunda.
type ListSellersRequest struct{}

// ListSellersHandler, satıcı hesaplarını döner.
type ListSellersHandler struct {
	sellers application.SellerDirectory
}

func NewListSellersHandler(s application.SellerDirectory) *ListSellersHandler {
	return &ListSellersHandler{sellers: s}
}

// Handle, satıcı hesaplarını döner.
//
// Liste İş ortakları'ndan gateway ile geliyor (ADR-0012); Katalog kendi
// satıcı tablosunu açmıyor ve başka modülün tablosuna bakmıyor (ADR-0016).
func (h *ListSellersHandler) Handle(ctx context.Context, _ *ListSellersRequest) (*application.NamedRecordList, error) {
	records, err := h.sellers.List(ctx)
	if err != nil {
		return nil, err
	}
	out := application.NamedRecordList(records)
	return &out, nil
}

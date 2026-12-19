// ROL:     INBOUND PORT
//          "Toplu kargo firması değiştir" komutu. Biri reddedilince
//          diğerleri devam ediyor; kullanıcı hangisinin neden olmadığını
//          görüyor.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"

	"fullentegre/modules/order/internal/application"
	"fullentegre/pkg/apperr"
)

// CarrierSelection, bir paket ve ona uygulanacak taşıyıcı.
//
// NİÇİN PAKET BAŞINA: seçimdeki paketler farklı pazaryerlerine ait
// olabiliyor ve her pazaryerinin kodları başka. Tek bir kod bütün
// seçime uygulanırsa bir pazaryerinin firması diğerinin paketine
// gönderilir ve reddedilir.
type CarrierSelection struct {
	PackageID   string `json:"package_id"`
	CarrierCode string `json:"carrier_code"`
	CarrierName string `json:"carrier_name"`
}

type ChangeCarriersRequest struct {
	SellerID   string             `json:"seller_id"`
	Selections []CarrierSelection `json:"selections"`
}

type ChangeCarriersHandler struct {
	single *ChangeCarrierHandler
}

func NewChangeCarriersHandler(single *ChangeCarrierHandler) *ChangeCarriersHandler {
	return &ChangeCarriersHandler{single: single}
}

// Handle, seçimleri sırayla uygular.
//
// Sırayla, paralel değil: pazaryerlerinin hız sınırı var. Trendyol aynı
// paket için 5 dakikada bir değişikliğe izin veriyor; paralel istek
// gereksiz yere devre kesiciyi açar.
func (h *ChangeCarriersHandler) Handle(ctx context.Context, req *ChangeCarriersRequest) (*application.CarrierChangeBatchResponse, error) {
	if req.SellerID == "" {
		return nil, apperr.Invalid("package.seller_required", "satıcı kimliği boş olamaz")
	}
	if len(req.Selections) == 0 {
		return nil, apperr.Invalid("package.selection_required", "hiç paket seçilmedi")
	}
	if err := checkBatchSize(len(req.Selections)); err != nil {
		return nil, err
	}

	out := &application.CarrierChangeBatchResponse{
		Results: make([]application.CarrierChangeResultResponse, 0, len(req.Selections)),
	}

	for _, s := range req.Selections {
		resp, err := h.single.Handle(ctx, &ChangeCarrierRequest{
			PackageID:   s.PackageID,
			SellerID:    req.SellerID,
			CarrierCode: s.CarrierCode,
			CarrierName: s.CarrierName,
		})

		r := application.CarrierChangeResultResponse{PackageID: s.PackageID}
		if err != nil {
			// Hata mesajı adapter'da kullanıcı diline çevrildi; burada
			// olduğu gibi taşınıyor ki "kabul edilmedi" ile "çok sık
			// denediniz" ayrı kalsın.
			r.Message = apperr.MessageOf(err)
		} else {
			r.OK = true
			r.Carrier = resp.CargoCarrier
		}
		out.Results = append(out.Results, r)
	}
	return out, nil
}

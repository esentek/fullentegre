// ROL:     INBOUND PORT
//          "Toplu paketi boz" komutu ve handler'ı. Toplu hazırlamanın
//          aynadaki eşi: biri başarısız olunca diğerleri devam ediyor,
//          kullanıcı hangilerinin olmadığını görüyor.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"

	"fullentegre/modules/order/internal/application"
	"fullentegre/pkg/apperr"
)

type UnpackPackagesRequest struct {
	SellerID   string   `json:"seller_id"`
	PackageIDs []string `json:"package_ids"`
}

type UnpackPackagesHandler struct {
	single *UnpackPackageHandler
}

func NewUnpackPackagesHandler(single *UnpackPackageHandler) *UnpackPackagesHandler {
	return &UnpackPackagesHandler{single: single}
}

// Handle, seçili paketleri sırayla bozar.
//
// Sırayla yapılıyor, paralel değil: pazaryerlerinin hız sınırı var ve
// paralel istek gereksiz yere devre kesiciyi açabilir.
func (h *UnpackPackagesHandler) Handle(ctx context.Context, req *UnpackPackagesRequest) (*application.PrepareBatchResponse, error) {
	if req.SellerID == "" {
		return nil, apperr.Invalid("package.seller_required", "satıcı kimliği boş olamaz")
	}
	if len(req.PackageIDs) == 0 {
		return nil, apperr.Invalid("package.selection_required", "hiç paket seçilmedi")
	}
	if err := checkBatchSize(len(req.PackageIDs)); err != nil {
		return nil, err
	}

	out := &application.PrepareBatchResponse{
		Results: make([]application.PrepareResultResponse, 0, len(req.PackageIDs)),
	}

	for _, pid := range req.PackageIDs {
		_, err := h.single.Handle(ctx, &UnpackPackageRequest{
			PackageID: pid, SellerID: req.SellerID,
		})
		if err != nil {
			out.Results = append(out.Results, application.PrepareResultResponse{
				PackageID: pid, OK: false, Message: unpackMessage(err),
			})
			continue
		}
		out.Results = append(out.Results, application.PrepareResultResponse{
			PackageID: pid, OK: true,
		})
	}
	return out, nil
}

// unpackMessage, hatayı kullanıcıya gösterilecek metne çevirir. Ham hata
// zinciri gösterilmiyor: içinde adres ve başlık geçebilir.
func unpackMessage(err error) string {
	if msg := apperr.MessageOf(err); msg != "" {
		return msg
	}
	return "Paket bozulamadı."
}

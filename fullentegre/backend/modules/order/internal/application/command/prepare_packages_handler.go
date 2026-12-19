// ROL:     INBOUND PORT
//          "Toplu paket hazırla" komutu ve handler'ı. Biri başarısız olunca
//          diğerleri devam ediyor; kullanıcı hangilerinin olmadığını görüyor.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"
	"fmt"

	"fullentegre/modules/order/internal/application"
	"fullentegre/pkg/apperr"
)

type PreparePackagesRequest struct {
	SellerID   string   `json:"seller_id"`
	PackageIDs []string `json:"package_ids"`
}

type PreparePackagesHandler struct {
	single *PreparePackageHandler
}

func NewPreparePackagesHandler(single *PreparePackageHandler) *PreparePackagesHandler {
	return &PreparePackagesHandler{single: single}
}

// Handle, seçili paketleri sırayla hazırlar.
//
// Sırayla yapılıyor, paralel değil: pazaryerlerinin hız sınırı var ve
// paralel istek gereksiz yere devre kesiciyi açabilir.
func (h *PreparePackagesHandler) Handle(ctx context.Context, req *PreparePackagesRequest) (*application.PrepareBatchResponse, error) {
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
		_, err := h.single.Handle(ctx, &PreparePackageRequest{
			PackageID: pid, SellerID: req.SellerID,
		})
		if err != nil {
			out.Results = append(out.Results, application.PrepareResultResponse{
				PackageID: pid, OK: false, Message: userMessage(err),
			})
			continue
		}
		out.Results = append(out.Results, application.PrepareResultResponse{
			PackageID: pid, OK: true,
		})
	}
	return out, nil
}

// MaxBatchSize, toplu bir istekte en çok kaç paket işlenebileceği.
//
// Niçin sınır var: her paket sırayla pazaryerine gidiyor. Sınırsız liste
// tek bir isteği dakikalarca açık tutar, satıcının pazaryeri hız sınırını
// tüketir ve sunucuyu meşgul eder. Panelin bir sayfası bu sayının altında
// kalıyor; daha fazlası birkaç parçada gönderilir.
const MaxBatchSize = 200

// checkBatchSize, toplu istek sınırını üç toplu komut için tek yerde sınar.
func checkBatchSize(n int) error {
	if n > MaxBatchSize {
		return apperr.Invalid("package.batch_too_large", fmt.Sprintf(
			"tek seferde en çok %d paket seçilebilir; %d paket seçildi",
			MaxBatchSize, n))
	}
	return nil
}

// userMessage, hatayı kullanıcıya gösterilecek metne çevirir. Ham hata
// zinciri gösterilmiyor: içinde adres ve başlık geçebilir.
func userMessage(err error) string {
	if msg := apperr.MessageOf(err); msg != "" {
		return msg
	}
	return "Paket hazırlanamadı."
}

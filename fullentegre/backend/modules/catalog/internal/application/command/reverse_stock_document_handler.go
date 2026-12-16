// ROL:     INBOUND PORT
//          "Fişi ters fişle kapat" komutu ve handler'ı.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// ReverseStockDocumentRequest, fişi kapatma isteği.
//
// Yanlış girilmiş fiş satır satır düzeltilmiyor: on satırlı fiş tek bir
// ters fişle kapanıyor. Eski fiş yerinde duruyor ve iki fişin toplamı
// sıfır çıkıyor — bakiye kendiliğinden düzeliyor.
type ReverseStockDocumentRequest struct {
	DocumentID string `params:"id"`
	SellerID   string `json:"seller_id"`
}

// ReverseStockDocumentHandler, ters fişi yazar.
//
// Fişten doğan üretim kayıtları da bu fişle geri alınıyor: onların
// hareketleri fişe bağlı olduğu için ters fişin satırları arasında
// geliyorlar. Kayıtların kendisi yerinde duruyor — o gün ne üretildiği ve
// hangi reçeteyle üretildiği siliniyor değil, etkisi sıfırlanıyor.
type ReverseStockDocumentHandler struct {
	movements application.MovementRepository
	ids       application.IDGenerator
}

func NewReverseStockDocumentHandler(
	movements application.MovementRepository,
	ids application.IDGenerator,
) *ReverseStockDocumentHandler {
	return &ReverseStockDocumentHandler{movements: movements, ids: ids}
}

func (h *ReverseStockDocumentHandler) Handle(ctx context.Context, req *ReverseStockDocumentRequest) (*application.DocumentSaveResult, error) {
	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}
	doc, err := h.movements.FindDocument(ctx, req.SellerID, req.DocumentID)
	if err != nil {
		return nil, err
	}

	reversal, err := doc.Reverse(h.ids.NewID())
	if err != nil {
		return nil, err
	}
	// TERS HAREKETLER FİŞİN SATIRLARINDAN DEĞİL, GERÇEK HAREKETLERİNDEN
	// üretiliyor ve her biri kapattığı hareketi YAZIYOR.
	//
	// Satırlardan üretildiğinde iki şey bozuluyordu:
	//
	//   1. Üretim satırının bileşen çıkışları satırlar arasında yok;
	//      ters fiş onları hiç kapatmıyordu.
	//   2. Ters hareket hangi hareketi iptal ettiğini yazmadığı için
	//      kapatılan satır defterde AÇIK görünüyordu: ekran +100 u
	//      gösteriyor, bakiye onu saymıyordu.
	movements, err := h.movements.DocumentMovements(ctx, req.SellerID,
		req.DocumentID)
	if err != nil {
		return nil, err
	}
	reverseMovements := make([]domain.StockMovement, 0, len(movements))
	for i := range movements {
		reverseMovement, err := movements[i].Reverse(h.ids.NewID())
		if err != nil {
			return nil, err
		}
		// Ters hareket YENİ fişe bağlanıyor: eski fiş kapandı, bu onun
		// karşılığı.
		reverseMovement.DocumentID = reversal.ID
		// Üretim kaydı bağı TAŞINMIYOR: ters hareket yeni bir üretim
		// değil, eskisinin iptali. Kayıt yerinde duruyor.
		reverseMovement.ProductionRecordID = ""
		if err := reverseMovement.Validate(); err != nil {
			return nil, err
		}
		reverseMovements = append(reverseMovements, *reverseMovement)
	}

	// Üretim kaydı listesi geçmiyor: ters fiş yeni üretim doğurmuyor. Eski
	// fişin üretim hareketleri de bu fişe bağlıydı, bu yüzden ters fişin
	// satırları arasında geliyor ve birlikte geri alınıyor.
	if err := h.movements.CreateDocument(ctx, reversal, reverseMovements, nil, nil); err != nil {
		return nil, err
	}
	return &application.DocumentSaveResult{DocumentID: reversal.ID}, nil
}

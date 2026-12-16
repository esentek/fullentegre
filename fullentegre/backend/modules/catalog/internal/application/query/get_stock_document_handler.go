// ROL:     INBOUND PORT
//          "Fişi getir" sorgusu ve handler'ı. Kaydedilmiş bir fişin
//          tamamını satırlarıyla döner.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// GetStockDocumentRequest, tek fiş isteği.
type GetStockDocumentRequest struct {
	DocumentID string `params:"id"`
	SellerID   string `query:"seller_id"`
}

// GetStockDocumentHandler, fişi satırlarıyla döner.
type GetStockDocumentHandler struct {
	movements application.MovementRepository
	items     application.ItemRepository
	units     application.UnitRepository
	suppliers application.SupplierDirectory
}

func NewGetStockDocumentHandler(
	movements application.MovementRepository,
	items application.ItemRepository,
	units application.UnitRepository,
	suppliers application.SupplierDirectory,
) *GetStockDocumentHandler {
	return &GetStockDocumentHandler{
		movements: movements, items: items, units: units, suppliers: suppliers,
	}
}

// Handle, fişin tamamını döner.
//
// Satırların miktarı MUTLAK değer olarak taşınıyor ve yön ayrı bir alanda:
// kullanıcı ekranda eksi sayı görmüyor (defterde işaretli duruyor, bu
// görünümün işi).
func (h *GetStockDocumentHandler) Handle(ctx context.Context, req *GetStockDocumentRequest) (*application.DocumentDetail, error) {
	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}
	doc, err := h.movements.FindDocument(ctx, req.SellerID, req.DocumentID)
	if err != nil {
		return nil, err
	}

	itemIDs := make([]string, 0, len(doc.Lines))
	supplierIDs := make([]string, 0, len(doc.Lines)+1)
	if doc.SupplierID != "" {
		supplierIDs = append(supplierIDs, doc.SupplierID)
	}
	for _, l := range doc.Lines {
		itemIDs = append(itemIDs, l.ItemID)
		if l.SupplierID != "" {
			supplierIDs = append(supplierIDs, l.SupplierID)
		}
	}

	supplierNames := map[string]string{}
	if len(supplierIDs) > 0 {
		supplierNames, err = h.suppliers.Names(ctx, supplierIDs)
		if err != nil {
			return nil, err
		}
	}

	// TERS KAYITLAR SATIR DEĞİL. Tek hareket geri alınınca ters satır
	// AYNI FİŞE yazılıyor (StockMovement.Reverse fiş kimliğini
	// kopyalıyor) ve defter açısından doğrusu bu — ters kayıt o
	// sevkiyatın olayı. Ama fiş detayı onu ikinci bir kalem gibi
	// gösteriyordu: "2 kalem geldi" diyen sevkiyat üç satır
	// listeliyordu ve üçüncüsü ikincinin aynısı görünüyordu.
	reversed := 0
	rows := make([]application.DocumentLineView, 0, len(doc.Lines))
	for _, l := range doc.Lines {
		if l.MovementKind == domain.KindReversal {
			reversed++
			continue
		}
		it, err := h.items.FindByID(ctx, req.SellerID, l.ItemID)
		if err != nil {
			return nil, err
		}
		unitNames, err := h.units.Names(ctx, req.SellerID, []string{it.UnitID})
		if err != nil {
			return nil, err
		}
		absolute := l.Quantity
		if absolute.IsNegative() {
			absolute = absolute.Negate()
		}
		row := application.DocumentLineView{
			ItemID: it.ID, ItemName: it.Name, StockCode: it.StockCode,
			Quantity: absolute.String(), UnitName: unitNames[it.UnitID],
			Inbound:      !l.Quantity.IsNegative(),
			SupplierID:   l.SupplierID,
			SupplierName: supplierNames[l.SupplierID],
			Reason:       string(l.Reason),
			ReasonNote:   l.ReasonNote,
			Note:         l.Note,
			Kind:         string(l.MovementKind),
			KindText:     application.MovementKindText(l.MovementKind),
		}
		if l.UnitPrice != nil {
			row.UnitPrice = l.UnitPrice.String()
		}
		if l.Reason != "" {
			row.ReasonText = application.ReasonText(l.Reason)
		}
		rows = append(rows, row)
	}

	return &application.DocumentDetail{
		DocumentSummary: application.DocumentSummary{
			ID: doc.ID, Kind: string(doc.Kind), KindText: doc.Kind.Turkish(),
			Date: doc.Date, SupplierID: doc.SupplierID,
			SupplierName: supplierNames[doc.SupplierID],
			WaybillNo:    doc.WaybillNo, LineCount: len(doc.Lines),
			ReversesDocumentID: doc.ReversesDocumentID,
		},
		CountedBy:         doc.CountedBy,
		Lines:             rows,
		ReversedLineCount: reversed,
	}, nil
}

// ROL:     INBOUND PORT
//          "Tedarik raporu" sorgusu ve handler'ı.
//
//          Dışarıdan alınan mal: "kimden, ne zaman, kaça aldık". Üretimden
//          doğan girişler BURADA YOK — onlar üretim raporunda.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// ListSupplyReportRequest, tedarik raporu isteği.
type ListSupplyReportRequest struct {
	SellerID string `query:"seller_id"`

	ItemID string `query:"item_id"`
	Query  string `query:"q"`

	DateFrom string `query:"date_from"`
	DateTo   string `query:"date_to"`

	// IncludeClosed, GERİ ALINMIŞ satırların da listeleneceği.
	//
	// Varsayılan KAPALI: geri alınan kayıt olmamış sayılıyor. Hareket
	// defterindeki kutuyla aynı iş.
	IncludeClosed bool `query:"include_closed"`

	// ShipmentKind boşsa bütün sevkiyatlar: "single" tek kalemlik stok
	// girişleri, "bulk" toplu sevkiyat ekranından girilenler.
	ShipmentKind string `query:"shipment_kind"`

	Limit  int `query:"limit"`
	Offset int `query:"offset"`
}

// ListSupplyReportHandler, tedarik raporunu döner.
type ListSupplyReportHandler struct {
	movements application.MovementRepository
	suppliers application.SupplierDirectory
}

func NewListSupplyReportHandler(
	movements application.MovementRepository,
	suppliers application.SupplierDirectory,
) *ListSupplyReportHandler {
	return &ListSupplyReportHandler{
		movements: movements, suppliers: suppliers,
	}
}

func (h *ListSupplyReportHandler) Handle(ctx context.Context,
	req *ListSupplyReportRequest) (*application.SupplyReportResponse, error) {

	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}
	if err := validateDateRange(req.DateFrom, req.DateTo); err != nil {
		return nil, err
	}

	limit := pageSize(req.Limit)
	offset := pageOffset(req.Offset)

	rows, total, totals, err := h.movements.SupplyReport(ctx,
		application.ReportFilter{
			SellerID: req.SellerID, ItemID: req.ItemID, Query: req.Query,
			DateFrom: req.DateFrom, DateTo: req.DateTo,
			IncludeClosed: req.IncludeClosed,
			ShipmentKind:  req.ShipmentKind,
			Limit:         limit, Offset: offset,
		})
	if err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []application.SupplyReportRow{}
	}

	// Tedarikçi ADLARI tek istekte çözülüyor: satır başına ayrı sorgu
	// atılmıyor. Ad hareketin üstünde tutulmuyor, kimliği tutuluyor —
	// tedarikçi kaydı İş ortakları modülünde (ADR-0012, ADR-0016).
	ids := make([]string, 0, len(rows))
	seen := map[string]bool{}
	for _, s := range rows {
		if s.SupplierID != "" && !seen[s.SupplierID] {
			seen[s.SupplierID] = true
			ids = append(ids, s.SupplierID)
		}
	}
	if len(ids) > 0 {
		names, err := h.suppliers.Names(ctx, ids)
		if err != nil {
			return nil, err
		}
		for i := range rows {
			rows[i].SupplierName = names[rows[i].SupplierID]
		}
	}

	return &application.SupplyReportResponse{
		Rows:          rows,
		Page:          application.Page{Total: total, Limit: limit, Offset: offset},
		TotalQuantity: totals.Quantity.String(),
		TotalCost:     totals.Cost.String(),
	}, nil
}

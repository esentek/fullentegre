// ROL:     INBOUND PORT
//          "Üretim raporu" sorgusu ve handler'ı.
//
//          "Ne ürettik, kaça mal oldu" sorusunun cevabı. Tedarik girişleri
//          BURADA YOK: onlar dışarıdan alındı, üretilmedi — kendi
//          raporlarında.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// ListProductionReportRequest, üretim raporu isteği.
type ListProductionReportRequest struct {
	SellerID string `query:"seller_id"`

	// ItemID boşsa bütün kalemler.
	ItemID string `query:"item_id"`
	// OperatorID boşsa bütün personel.
	OperatorID string `query:"operator_id"`
	// Query kalem adında, stok kodunda ve barkodda aranıyor.
	Query string `query:"q"`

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

// ListProductionReportHandler, üretim raporunu döner.
type ListProductionReportHandler struct {
	production application.ProductionRepository
}

func NewListProductionReportHandler(
	production application.ProductionRepository,
) *ListProductionReportHandler {
	return &ListProductionReportHandler{production: production}
}

// Handle, süzülmüş üretim raporunu ve toplamını döner.
func (h *ListProductionReportHandler) Handle(ctx context.Context,
	req *ListProductionReportRequest) (*application.ProductionReportResponse, error) {

	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}
	if err := validateDateRange(req.DateFrom, req.DateTo); err != nil {
		return nil, err
	}

	limit := pageSize(req.Limit)
	offset := pageOffset(req.Offset)

	rows, total, totals, err := h.production.ProductionReport(ctx,
		application.ReportFilter{
			SellerID: req.SellerID, ItemID: req.ItemID,
			OperatorID: req.OperatorID, Query: req.Query,
			DateFrom: req.DateFrom, DateTo: req.DateTo,
			IncludeClosed: req.IncludeClosed,
			ShipmentKind:  req.ShipmentKind,
			Limit:         limit, Offset: offset,
		})
	if err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []application.ProductionReportRow{}
	}

	return &application.ProductionReportResponse{
		Rows: rows,
		Page: application.Page{Total: total, Limit: limit, Offset: offset},
		// Toplamlar SÜZGECİN toplamı, sayfanın değil: kullanıcı "bu ay ne
		// kadar ürettik" sorusunu sayfa çevirmeden okuyor.
		TotalQuantity: totals.Quantity.String(),
		TotalCost:     totals.Cost.String(),
	}, nil
}

// validateDateRange, rapor süzgecindeki tarihleri sınar.
//
// Boş tarih GEÇERLİ: süzgeç isteğe bağlı. Dolu olan biçimine uymak zorunda —
// bozuk tarih doğrudan SQL'e gidip "beklenmeyen hata" olarak dönüyordu.
func validateDateRange(from, to string) error {
	for _, t := range []string{from, to} {
		if t == "" {
			continue
		}
		if err := domain.ValidateDocumentDate(t); err != nil {
			return err
		}
	}
	return nil
}

// ROL:     INBOUND PORT
//          "Fişleri listele" sorgusu ve handler'ı. Hareket Girişi
//          ekranının fiş listesini dolduruyor.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// ListStockDocumentsRequest, fiş listesi isteği.
type ListStockDocumentsRequest struct {
	SellerID string `query:"seller_id"`

	// Kind boşsa bütün fiş türleri.
	Kind string `query:"kind"`
	// SupplierID, "bu tedarikçiden hangi kalemler gelmiş" sorusunun süzgeci.
	// Fiş kaydının saklanmasının asıl sebebi bu soru: on bağımsız hareketle
	// cevaplanamıyor, çünkü onları bir arada tutan şey olmuyor.
	SupplierID string `query:"supplier_id"`
	WaybillNo  string `query:"waybill_no"`

	// EntrySource boşsa bütün fişler; "bulk" verilince yalnız toplu
	// sevkiyat ekranından girilenler.
	EntrySource string `query:"entry_source"`
	DateFrom    string `query:"date_from"`
	DateTo      string `query:"date_to"`

	Limit  int `query:"limit"`
	Offset int `query:"offset"`
}

// ListStockDocumentsHandler, fiş listesini döner.
//
// Tedarikçi dizini BURADA DA gerekiyor: defter fişin üstünde yalnız
// tedarikçi KİMLİĞİNİ tutuyor, liste ekranı ise adı gösteriyor. Adı fiş
// tablosuna kopyalamak yanlış olurdu — tedarikçi yeniden adlandırıldığında
// liste eski adı göstermeye devam ederdi.
type ListStockDocumentsHandler struct {
	movements application.MovementRepository
	suppliers application.SupplierDirectory
}

func NewListStockDocumentsHandler(movements application.MovementRepository,
	suppliers application.SupplierDirectory) *ListStockDocumentsHandler {

	return &ListStockDocumentsHandler{movements: movements, suppliers: suppliers}
}

func (h *ListStockDocumentsHandler) Handle(ctx context.Context, req *ListStockDocumentsRequest) (*application.DocumentListResponse, error) {
	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	kind := domain.DocumentKind(req.Kind)
	if req.Kind != "" && !kind.Valid() {
		return nil, domain.ErrDocumentKindInvalid(req.Kind)
	}

	f := application.DocumentFilter{
		SellerID:    req.SellerID,
		Kind:        kind,
		SupplierID:  req.SupplierID,
		WaybillNo:   req.WaybillNo,
		EntrySource: req.EntrySource,
		DateFrom:    req.DateFrom,
		DateTo:      req.DateTo,
		Limit:       pageSize(req.Limit),
		Offset:      pageOffset(req.Offset),
	}
	docs, total, err := h.movements.ListDocuments(ctx, f)
	if err != nil {
		return nil, err
	}
	if docs == nil {
		docs = []application.DocumentSummary{}
	}

	// Tedarikçi adları TEK sorguda çözülüyor: sayfadaki her fiş için ayrı
	// sorgu atılsa elli fişlik sayfa elli sorgu ederdi.
	ids := make([]string, 0, len(docs))
	for _, d := range docs {
		if d.SupplierID != "" {
			ids = append(ids, d.SupplierID)
		}
	}
	if len(ids) > 0 {
		names, err := h.suppliers.Names(ctx, ids)
		if err != nil {
			return nil, err
		}
		for i := range docs {
			docs[i].SupplierName = names[docs[i].SupplierID]
		}
	}
	return &application.DocumentListResponse{
		Documents: docs,
		Page:      application.Page{Total: total, Limit: f.Limit, Offset: f.Offset},
	}, nil
}

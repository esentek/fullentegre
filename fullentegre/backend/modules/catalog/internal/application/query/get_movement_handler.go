// ROL:     INBOUND PORT
//          "Hareketin detayını getir" sorgusu ve handler'ı. Hareket
//          defterindeki `Detayı Gör` düğmesinin arkasındaki sorgu.
//
//          Yanıt İKİ BÖLÜM: hareketin DONDURDUĞU alanlar ve kalemin
//          BUGÜNKÜ hâli. Ayrı durmaları şart — kullanıcı hangi bilginin o
//          günden donduğunu, hangisinin bugünün değeri olduğunu okumak
//          zorunda.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
	"fullentegre/pkg/apperr"
)

// GetMovementRequest, tek hareket detayı isteği.
type GetMovementRequest struct {
	MovementID string `params:"id"`
	SellerID   string `query:"seller_id"`
}

// GetMovementHandler, hareketin detayını döner.
//
// Kalemin güncel hâlini KENDİ SORGUSUYLA kurmuyor: "Kalemi getir" sorgusunu
// çağırıyor. Özellikler, reçete ve ana kalem cinsinden toplam miktar
// hesabı orada duruyor ve iki yerde durursa zamanla ayrışır.
type GetMovementHandler struct {
	movements application.MovementRepository
	suppliers application.SupplierDirectory
	item      *GetItemHandler
}

func NewGetMovementHandler(
	movements application.MovementRepository,
	suppliers application.SupplierDirectory,
	item *GetItemHandler,
) *GetMovementHandler {
	return &GetMovementHandler{
		movements: movements, suppliers: suppliers, item: item,
	}
}

// Handle, hareketin dondurulmuş alanlarını ve kalemin güncel hâlini döner.
//
// KAPANMIŞ hareketin detayı da açılıyor: "kapanmış hareketleri göster"
// işaretlendiğinde o satırların detayı açılmazsa kullanıcı düzeltmenin neyi
// değiştirdiğini okuyamaz.
func (h *GetMovementHandler) Handle(ctx context.Context, req *GetMovementRequest) (*application.MovementDetail, error) {
	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	// Kayıt sahipliği: hareket satıcı kimliğiyle aranıyor (ADR-0036).
	m, err := h.movements.FindMovement(ctx, req.SellerID, req.MovementID)
	if err != nil {
		return nil, err
	}

	// Kalemin güncel hâli. Aynı sorgu kalemin kendi ekranını da dolduruyor;
	// kayıt sahipliği kontrolü orada da yapılıyor.
	current, err := h.item.Handle(ctx, &GetItemRequest{
		ItemID: m.ItemID, SellerID: req.SellerID,
	})
	if err != nil {
		return nil, err
	}

	// Ekrana MUTLAK değer ve yön gidiyor: kullanıcı eksi sayı görmüyor.
	absolute := m.Quantity
	if absolute.IsNegative() {
		absolute = absolute.Negate()
	}

	v := application.MovementView{
		ID:       m.ID,
		Kind:     string(m.Kind),
		KindText: application.MovementKindText(m.Kind),
		Inbound:  !m.Quantity.IsNegative(),
		Quantity: absolute.String(),
		UnitName: current.UnitName,

		SupplierID: m.SupplierID,

		Reason:     string(m.Reason),
		ReasonNote: m.ReasonNote,

		DocumentID:         m.DocumentID,
		ProductionRecordID: m.ProductionRecordID,

		ReversesMovementID: m.ReversesMovementID,
		CorrectsMovementID: m.CorrectsMovementID,

		// Kaydın deftere yazıldığı an: sevkiyat tarihiyle aynı şey değil.
		CreatedAt: m.CreatedAt,

		ItemName:  current.Name,
		StockCode: current.StockCode,
		Barcode:   current.Barcode,

		// Dondurulmuş alanlar. Göç öncesi hareketlerde boş; kalemin
		// bugünkü değeri buraya KOPYALANMIYOR — kopyalamak olmayan bir
		// geçmiş uydurmak olurdu.
		SupplierBrand:   m.SupplierBrand,
		SupplierBarcode: m.SupplierBarcode,
		PurchaseURL:     m.PurchaseURL,
		Description:     m.Description,
	}
	if m.UnitPrice != nil {
		v.UnitPrice = m.UnitPrice.String()
	}
	if m.VATRate != nil {
		v.VATRate = m.VATRate.String()
	}
	if m.Reason != "" {
		v.ReasonText = application.ReasonText(m.Reason)
	}

	// Tedarikçi ADI hareketin üstünde tutulmuyor, kimliği tutuluyor:
	// tedarikçi kaydı İş ortakları modülünde ve adı oradan okunuyor
	// (ADR-0012, ADR-0016).
	if m.SupplierID != "" {
		names, err := h.suppliers.Names(ctx, []string{m.SupplierID})
		if err != nil {
			return nil, err
		}
		v.SupplierName = names[m.SupplierID]
	}

	// Kapanmış mı: bu hareketi KAPATAN başka bir hareket var mı. Hareketin
	// kendi ReversesMovementID'si bu soruya cevap VERMİYOR — o alan "bu
	// satır bir ters harekettir" demek, başka bir şey.
	//
	// Ayrı bir port metodu açılmıyor: FindOpenMovement bu soruyu zaten
	// soruyor ve kapanmış hareket için belirli bir hata döndürüyor.
	if _, err := h.movements.FindOpenMovement(ctx, req.SellerID, req.MovementID); err != nil {
		if apperr.CodeOf(err) != "catalog.already_reversed" {
			return nil, err
		}
		v.Reversed = true
	}

	return &application.MovementDetail{MovementView: v, Current: current}, nil
}

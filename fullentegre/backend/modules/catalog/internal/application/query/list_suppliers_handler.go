// ROL:     INBOUND PORT
//          "Tedarikçileri listele" sorgusu ve handler'ı. Liste İŞ
//          ORTAKLARI modülünden geliyor; Katalog'un tedarikçi tablosu yok.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// ListSuppliersRequest, tedarikçi listesi isteği.
type ListSuppliersRequest struct {
	SellerID string `query:"seller_id"`
}

// ListSuppliersHandler, tedarikçileri döner.
type ListSuppliersHandler struct {
	suppliers application.SupplierDirectory
}

func NewListSuppliersHandler(suppliers application.SupplierDirectory) *ListSuppliersHandler {
	return &ListSuppliersHandler{suppliers: suppliers}
}

// Handle, tedarikçileri döner.
//
// Kaynak Katalog'un şeması DEĞİL: tedarikçi İş ortakları context'ine ait
// (context map: "müşteri, tedarikçi, cari tanımı"). Erişim gateway ile
// yapılıyor, başka şemaya SELECT ile değil (ADR-0012, ADR-0016).
//
// Katalog kendi tedarikçi tablosunu açsaydı aynı firma iki yerde iki ayrı
// kayıt olurdu ve her hareket satırı yanlış olana işaret ederdi; geri almak
// her hareket satırına dokunmak demek.
//
// Dönen liste FİRMA ÇAPINDA, satıcı başına süzülmüş değil: iş ortağı
// kaydının satıcısı yok. İstekteki satıcı kimliği yine zorunlu — bu uç
// satıcı bağlamında çalışan bir ekrandan çağrılıyor ve korunan uç önekinin
// altında (ADR-0036, ADR-0038); ama tedarikçi TANIMI satıcıya ait değil.
func (h *ListSuppliersHandler) Handle(ctx context.Context, req *ListSuppliersRequest) (*application.NamedRecordList, error) {
	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}
	suppliers, err := h.suppliers.List(ctx)
	if err != nil {
		return nil, err
	}
	out := application.NamedRecordList(suppliers)
	if out == nil {
		out = application.NamedRecordList{}
	}
	return &out, nil
}

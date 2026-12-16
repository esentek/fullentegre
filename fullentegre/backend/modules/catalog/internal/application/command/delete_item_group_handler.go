// ROL:     INBOUND PORT
//          "Ana kalemi sil" use case'i.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// DeleteItemGroupRequest, ana kalem silme isteği.
type DeleteItemGroupRequest struct {
	GroupID  string `params:"id"`
	SellerID string `query:"seller_id"`
}

// DeleteItemGroupHandler, ana kalemi siler.
type DeleteItemGroupHandler struct {
	items application.ItemRepository
}

func NewDeleteItemGroupHandler(items application.ItemRepository) *DeleteItemGroupHandler {
	return &DeleteItemGroupHandler{items: items}
}

// Handle, ana kalemi siler; altındaki kalemler KALIYOR.
//
// Kategori bir AD, kalemler ise stok taşıyor. Bir adı silmek stoğu silmek
// olamaz: kalemler kategorisiz kalıyor ve Asıl Kalemler listesinde
// durmaya devam ediyor. Kullanıcı onlara yeni bir kategori verebiliyor.
//
// Onay EKRANDA soruluyor, burada değil: silmenin ne yapacağını kullanıcı
// basmadan önce okumak zorunda ve o metin ekranın işi.
func (h *DeleteItemGroupHandler) Handle(ctx context.Context, req *DeleteItemGroupRequest) (*application.DeletedCount, error) {
	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}
	broken, err := h.items.DeleteGroup(ctx, req.SellerID, req.GroupID)
	if err != nil {
		return nil, err
	}
	return &application.DeletedCount{Orphaned: broken}, nil
}

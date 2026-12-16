// ROL:     INBOUND PORT
//          "Ana kalemi güncelle" use case'i: adını değiştirir, istenirse
//          altındaki bütün kalemlerin türünü de değiştirir.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"
	"strings"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// UpdateItemGroupRequest, ana kalem düzeltme isteği.
type UpdateItemGroupRequest struct {
	GroupID  string `params:"id"`
	SellerID string `json:"seller_id"`

	Name string `json:"name"`

	// ItemType BOŞ BIRAKILABİLİR: o zaman kalemlerin türüne
	// dokunulmuyor. Dolu verilirse ALTINDAKİ BÜTÜN kalemlerin türü
	// değişiyor — kategorinin kendi türü yok, tür kalemin alanı.
	ItemType string `json:"item_type"`
}

// UpdateItemGroupHandler, ana kalemi günceller.
type UpdateItemGroupHandler struct {
	items application.ItemRepository
}

func NewUpdateItemGroupHandler(items application.ItemRepository) *UpdateItemGroupHandler {
	return &UpdateItemGroupHandler{items: items}
}

func (h *UpdateItemGroupHandler) Handle(ctx context.Context, req *UpdateItemGroupRequest) (*application.NamedRecord, error) {
	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, domain.ErrItemGroupNameRequired()
	}

	// Ad ÖNCE yazılıyor: tür değişikliği başarısız olursa ad da
	// yazılmamış olmuyor ama ters sırada olsaydı türü değişmiş ama adı
	// eski kalan bir kategori kalırdı. Kullanıcının asıl beklediği ad.
	if err := h.items.RenameGroup(ctx, req.SellerID, req.GroupID, name); err != nil {
		return nil, err
	}

	if kind := strings.TrimSpace(req.ItemType); kind != "" {
		if _, err := h.items.SetGroupItemType(ctx, req.SellerID,
			req.GroupID, kind); err != nil {
			return nil, err
		}
	}
	return &application.NamedRecord{ID: req.GroupID, Name: name}, nil
}

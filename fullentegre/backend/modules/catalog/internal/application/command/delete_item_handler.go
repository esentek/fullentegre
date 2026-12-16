// ROL:     INBOUND PORT
//          "Kalemi sil" komutu ve handler'ı.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// DeleteItemRequest, kalem silme isteği.
//
// Gövde YOK: silme isteği adresin kendisi. Satıcı kimliği sorgu dizesinden
// geliyor ve zorunlu (ADR-0036).
type DeleteItemRequest struct {
	ItemID   string `params:"id"`
	SellerID string `query:"seller_id"`

	// Force, hareket geçmişinin de silinmesini ONAYLIYOR.
	//
	// Varsayılan false: hareketi olan kalem kazayla silinmesin diye önce
	// reddediliyor. Ekran o reddi alıp kullanıcıya "eldeki miktarın
	// geçmişi kaybolur, onaylıyor musunuz" diye soruyor ve onay gelirse
	// aynı isteği bu bayrakla tekrarlıyor.
	Force bool `query:"force"`
}

// DeleteItemHandler, kalemi siler.
//
// Silme KOŞULLU ve koşulu iş kuralı olduğu için burada sorulyor, depoda
// değil. İki engel var ve sırası önemli: önce hareket, sonra bileşen
// kullanımı. Hareket engeli daha ağır — stok geçmişini koruyor — ve
// kullanıcıya önce o söyleniyor.
type DeleteItemHandler struct {
	items       application.ItemRepository
	composition application.CompositionRepository
	production  application.ProductionRepository
	products    application.ProductRepository
}

func NewDeleteItemHandler(
	items application.ItemRepository,
	composition application.CompositionRepository,
	production application.ProductionRepository,
	products application.ProductRepository,
) *DeleteItemHandler {
	return &DeleteItemHandler{
		items: items, composition: composition, production: production,
		products: products,
	}
}

// Handle, kalemi siler. Yanıt gövdesi yok.
func (h *DeleteItemHandler) Handle(ctx context.Context, req *DeleteItemRequest) (*application.Empty, error) {
	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	// Kayıt sahipliği: kalem satıcı kimliğiyle aranıyor. Başka satıcının
	// kalemi için "bulunamadı" dönüyor; var olup olmadığı sızmıyor.
	item, err := h.items.FindByID(ctx, req.SellerID, req.ItemID)
	if err != nil {
		return nil, err
	}

	// Birinci engel: hareket. ONAYLANABILIR bir engel — kullanıcı
	// geçmişin gideceğini bilerek silmek isteyebilir. O yüzden Force
	// geldiğinde atlanıyor.
	if !req.Force {
		hasMovements, err := h.items.HasMovements(ctx, req.SellerID, item.ID)
		if err != nil {
			return nil, err
		}
		if hasMovements {
			return nil, domain.ErrItemHasMovements(item.Name)
		}
	}

	// İkinci engel: başka bir kalemin içeriğinde geçmek. O satırlar üst
	// kalemin ne tükettiğini anlatıyor; bileşen silinirse reçete eksiliyor.
	parents, err := h.composition.ParentNames(ctx, req.SellerID, item.ID)
	if err != nil {
		return nil, err
	}
	if len(parents) > 0 {
		return nil, domain.ErrItemInUseAsComponent(item.Name, parents)
	}

	// Üçüncü engel: BAŞKA bir kalemin geçmiş üretim kaydında dondurulmuş
	// bileşen olmak. Onaylanamıyor — canlı reçete satırı düzeltilebilir
	// ama olmuş bir üretimin kaydı düzeltilemez; kalem silinirse o kayıt
	// "bilinmeyen bir şeyden şu kadar gitti" demeye başlıyor.
	//
	// ENGEL OLMADAN ÖNCE 500 DÖNÜYORDU: silme doğrudan veritabanına
	// gidiyor, yabancı anahtar patlıyor ve kullanıcı "beklenmeyen bir
	// hata oluştu" görüyordu.
	producedItems, err := h.production.FrozenInOthers(ctx, req.SellerID, item.ID)
	if err != nil {
		return nil, err
	}
	if len(producedItems) > 0 {
		return nil, domain.ErrItemFrozenInProduction(item.Name, producedItems)
	}

	// Dördüncü engel: ÜRÜNE BAĞLI olmak (ADR-0043). Kalem silinirse
	// ürün "bilinmeyen bir maldan satılıyor" demeye başlıyor ve stoğu
	// okunamaz hâle geliyor.
	//
	// Onay bayrağı bu engeli KALDIRMIYOR: Force hareket geçmişinin
	// gitmesini onaylıyor, başka bir kaydın bozulmasını değil. Ürün
	// önce silinir ya da başka bir kaleme bağlanır.
	products, err := h.products.BoundProductNames(ctx, req.SellerID, item.ID)
	if err != nil {
		return nil, err
	}
	if len(products) > 0 {
		return nil, domain.ErrItemBoundToProduct(item.Name, products)
	}

	if err := h.items.Delete(ctx, req.SellerID, item.ID); err != nil {
		return nil, err
	}
	return &application.Empty{}, nil
}

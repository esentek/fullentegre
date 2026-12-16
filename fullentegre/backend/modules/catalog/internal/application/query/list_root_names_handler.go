// ROL:     INBOUND PORT
//          "Ana kalem adlarını listele" sorgusu ve handler'ı. Ana Kalem Adı
//          kutusunun açılır listesini besliyor.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// DefaultNameLimit, istek sınır vermediğinde dönen ad sayısı.
//
// On: kutunun altına sığan satır sayısı. Daha fazlası listeyi ekranın
// yarısına çıkarıyor ve seçim kolaylaştırmak yerine zorlaşıyor.
const DefaultNameLimit = 10

// MaxNameLimit, "Tüm Ana Kalemleri Gör" ile istenen listenin tavanı.
//
// Sınırsız değil: on binlik bir katalogda açılır listeye on bin satır
// koymak ekranı kilitler.
const MaxNameLimit = 500

// ListRootNamesRequest, ana kalem adı isteği.
type ListRootNamesRequest struct {
	SellerID string `query:"seller_id"`
	// Search boşsa bütün ana kalem adları dönüyor. Kutu daha hiçbir şey
	// yazılmadan açıldığında böyle çağrılıyor.
	Search string `query:"search"`
	// Limit boşsa DefaultNameLimit uygulanıyor.
	Limit int `query:"limit"`
}

// ListRootNamesHandler, ana kalem adlarını döner.
type ListRootNamesHandler struct {
	items application.ItemRepository
}

func NewListRootNamesHandler(items application.ItemRepository) *ListRootNamesHandler {
	return &ListRootNamesHandler{items: items}
}

// Handle, eşleşen ana kalem adlarını ve toplam sayıyı döner.
//
// Sonuçlar satıcıya daraltılıyor (ADR-0036): başka satıcının ana kalemi
// açılır listede görünmüyor.
func (h *ListRootNamesHandler) Handle(ctx context.Context, req *ListRootNamesRequest) (*application.RootNameList, error) {
	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	limit := req.Limit
	if limit <= 0 {
		limit = DefaultNameLimit
	}
	if limit > MaxNameLimit {
		limit = MaxNameLimit
	}

	names, total, err := h.items.RootNames(ctx, req.SellerID, req.Search, limit)
	if err != nil {
		return nil, err
	}
	if names == nil {
		names = []string{}
	}
	return &application.RootNameList{Names: names, Total: total}, nil
}

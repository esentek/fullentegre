// ROL:     INBOUND PORT
//          "Kalem ağacını listele" sorgusu. Reçetedeki bileşen seçicisini
//          dolduruyor: ANA KALEM → ASIL KALEM.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// ListItemTreeRequest, bileşen seçicisi isteği.
type ListItemTreeRequest struct {
	SellerID string `query:"seller_id"`
	Search   string `query:"search"`
	// ExcludeItemID, listeden çıkarılacak kalem: kalemin kendisi kendi
	// reçetesine giremez.
	ExcludeItemID string `query:"exclude_item_id"`
}

// ListItemTreeHandler, ana kalem → asıl kalem ağacını verir.
type ListItemTreeHandler struct {
	items application.ItemRepository
}

func NewListItemTreeHandler(items application.ItemRepository) *ListItemTreeHandler {
	return &ListItemTreeHandler{items: items}
}

// Handle, kategorileri ve altlarındaki kalemleri bakiyeleriyle döner.
//
// NEDEN AĞAÇ: kullanıcı reçeteye "A4 Kağıt" yazmak istiyor, "Lutex 1 Top
// 250 A4" değil. Kategoride üç marka varsa üçünü ayrı ayrı seçmek hem
// yanlış (üçü birden gitmiyor) hem de marka değişince reçeteyi elle
// düzeltmek demek. Düz listede kategori seçilemiyordu.
//
// Kategorinin bakiyesi altındaki kalemlerin TOPLAMI: reçeteye kategori
// yazıldığında tüketim bu havuzdan FIFO ile düşüyor.
func (h *ListItemTreeHandler) Handle(ctx context.Context, req *ListItemTreeRequest) (*application.ItemTreeList, error) {
	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	groups, _, err := h.items.GroupsWithItems(ctx, req.SellerID, req.Search,
		// Tür süzgeci YOK: bu seçici bütün kalemleri gösteriyor.
		"", MaxSourceGroups, 0)
	if err != nil {
		return nil, err
	}

	// Kategorinin miktarı ANA KALEM CİNSİNDEN TOPLAM: kalemlerin
	// bakiyelerinin toplamı değil. "15 top + 10 top + 5 top = 30" diye bir
	// sayı kullanıcıya hiçbir şey söylemiyor; "5500 yaprak" söylüyor ve
	// reçetede kategori seçildiğinde tüketim de o havuzdan düşüyor.
	//
	// Toplam formül türünde ve formül başka kayıtları çağırabiliyor:
	// onlar önce çözülüyor.
	var formulas [][]domain.Token
	for _, g := range groups {
		for _, it := range g.Items {
			formulas = append(formulas, application.FormulasOf(it.Attrs)...)
		}
	}
	outside, err := application.ResolveOutside(ctx, h.items, req.SellerID, formulas)
	if err != nil {
		return nil, err
	}

	out := &application.ItemTreeList{
		Groups: make([]application.ItemTreeGroup, 0, len(groups)),
	}
	for _, g := range groups {
		row := application.ItemTreeGroup{
			ID: g.ID, Name: g.Name,
			Items: make([]application.ItemTreeItem, 0, len(g.Items)),
		}
		// Hariç tutulan kalem toplamdan da çıkıyor: reçeteye giremeyecek
		// bir kalemin stoğunu havuzda göstermek yanlış olurdu.
		remainders := make([]application.FormulaItem, 0, len(g.Items))
		for _, it := range g.Items {
			// Kalemin kendisi kendi reçetesine giremiyor: listeden erken
			// çıkarmak kullanıcıyı hata mesajına düşürmekten iyi.
			if it.ID == req.ExcludeItemID {
				continue
			}
			remainders = append(remainders, it)

			// MEVCUT STOK kolonu ANA KALEM CİNSİNDEN: kalemin kendi
			// bakiyesi değil, toplam formülünün sonucu. Böylece
			// satırların toplamı üstteki kategori sayısını veriyor —
			// "5 + 15 + 10 = 30" ile "5500" yan yana durduğunda hangi
			// sayının ne olduğu okunamıyordu.
			//
			// Kendi bakiyesi kayboluyor değil: ipucunda duruyor.
			item := application.ItemTreeItem{
				ID: it.ID, Name: it.Name, StockCode: it.StockCode,
				Barcode: it.Barcode, UnitName: it.UnitName,
				OwnBalance: it.Balance.String(),
			}
			resolved, err := domain.ResolveAttributes(it.Attrs, it.Fields(), outside)
			if err == nil {
				for _, a := range resolved {
					if a.Key == domain.GroupTotalAttributeKey {
						item.Balance = a.Value
					}
				}
			}
			row.Items = append(row.Items, item)
		}
		if total, created := application.GroupTotal(remainders, outside); created {
			row.Balance = total.String()
		}
		out.Groups = append(out.Groups, row)
	}
	return out, nil
}

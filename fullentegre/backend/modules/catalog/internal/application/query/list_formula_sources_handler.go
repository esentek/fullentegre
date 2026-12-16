// ROL:     INBOUND PORT
//          "Formülde seçilebilen değerleri listele" sorgusu. Kalem
//          özelliği formülünün değer seçicisini dolduruyor.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// MaxSourceGroups, değer seçicisine kaç kategori gireceği.
//
// Seçici bir listede okunmak zorunda; iki yüz kategori zaten elle
// seçilemez. Sınır, ekranın okunurluğu için değil sorgunun ağırlığı için
// de var: her kategori kalemleriyle birlikte geliyor.
const MaxSourceGroups = 200

// ListFormulaSourcesRequest, değer seçicisi isteği.
type ListFormulaSourcesRequest struct {
	SellerID string `query:"seller_id"`
	Search   string `query:"search"`
}

// ListFormulaSourcesHandler, formülde seçilebilen bütün değerleri verir.
type ListFormulaSourcesHandler struct {
	items application.ItemRepository
}

func NewListFormulaSourcesHandler(items application.ItemRepository) *ListFormulaSourcesHandler {
	return &ListFormulaSourcesHandler{items: items}
}

// Handle, ana kalem → asıl kalem → değer ağacını döner.
//
// NEDEN AYRI UÇ: kalem listesi uçları bu ağacı veremiyor. Burada her
// kalemin FORMÜL özellikleri de çözülmüş hâlde lazım — kullanıcı "Ana
// Kalem Cinsinden Toplam Miktar"ı da seçebiliyor ve seçerken o sayının
// kaç olduğunu görmek zorunda.
func (h *ListFormulaSourcesHandler) Handle(ctx context.Context, req *ListFormulaSourcesRequest) (*application.FormulaSourceList, error) {
	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	groups, _, err := h.items.GroupsWithItems(ctx, req.SellerID, req.Search,
		// Tür süzgeci YOK: bu seçici bütün kalemleri gösteriyor.
		"", MaxSourceGroups, 0)
	if err != nil {
		return nil, err
	}

	// Kalemlerin formülleri başka kayıtları çağırabiliyor: seçicide
	// gösterilen sayı da o çağrılar çözüldükten sonra doğru oluyor.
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

	out := &application.FormulaSourceList{
		Groups: make([]application.FormulaSourceGroup, 0, len(groups)),
	}
	for _, g := range groups {
		row := application.FormulaSourceGroup{
			ID: g.ID, Name: g.Name,
			Items: make([]application.FormulaSourceItem, 0, len(g.Items)),
		}
		if total, created := application.GroupTotal(g.Items, outside); created {
			row.Total = total.String()
		}
		for _, it := range g.Items {
			row.Items = append(row.Items, itemValues(it, outside))
		}
		out.Groups = append(out.Groups, row)
	}
	return out, nil
}

// itemValues, bir kalemin seçilebilen değerlerini sıralar.
//
// Sıra sabit ve bilerek: önce miktar alanları, sonra kalemin kendi
// özellikleri. Harita sırası her çağrıda değişiyor ve liste ekranda yer
// değiştiriyordu.
func itemValues(it application.FormulaItem,
	outside map[string]domain.Quantity) application.FormulaSourceItem {

	out := application.FormulaSourceItem{
		ID: it.ID, Name: it.Name,
		Values: []application.FormulaValue{},
	}

	fields := it.Fields()
	// Alan sırası domain'deki haritadan okunmuyor: harita sırasız.
	for _, key := range []string{"opening_quantity", "balance",
		"vat_rate", "low_stock_threshold"} {
		v, exists := fields[key]
		if !exists {
			// Girilmemiş alan seçiciye girmiyor: seçilse sonuç hiç
			// çıkmazdı.
			continue
		}
		out.Values = append(out.Values, application.FormulaValue{
			Kind: string(domain.TokenField), Key: key,
			Label: domain.FormulaFields[key], Amount: v.String(),
		})
	}

	resolved, err := domain.ResolveAttributes(it.Attrs, fields, outside)
	if err != nil {
		// Bozuk formülü olan kalemin yalnız alanları seçilebiliyor;
		// kalem seçiciden tamamen düşmüyor.
		return out
	}
	for _, a := range resolved {
		out.Values = append(out.Values, application.FormulaValue{
			Kind: string(domain.TokenAttr), Key: a.Key,
			Label: a.Key, Amount: a.Value,
		})
	}
	return out
}

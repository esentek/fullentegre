// ROL:     INBOUND PORT
//          "Bu bileşen hangi ölçüden düşebilir" sorgusu ve handler'ı.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"
	"sort"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// ListComponentBasesRequest, bir bileşenin ölçü seçeneklerini ister.
//
// ItemID ya da GroupID veriliyor; ikisi birden değil.
type ListComponentBasesRequest struct {
	SellerID string `query:"seller_id"`
	ItemID   string `query:"item_id"`
	GroupID  string `query:"group_id"`
}

// ListComponentBasesHandler, seçenekleri kalemin KENDİ verisinden çıkarır.
//
// Hiçbir ölçü adı kodda yazmıyor. "A4 Kağıdı Adedi" bu sistemde bir
// özellik adı; başka bir firmada "Kutudaki Çift" olacak. Liste kalemin
// özelliklerinden doluyor ki her sektörde çalışsın.
type ListComponentBasesHandler struct {
	items application.ItemRepository
}

func NewListComponentBasesHandler(
	items application.ItemRepository,
) *ListComponentBasesHandler {
	return &ListComponentBasesHandler{items: items}
}

// Handle, seçenekleri döner.
//
// ANA KALEMDE ORTAK KÜME: kategorinin altındaki kalemlerden hangisinin
// tüketileceği FIFO ile üretim anında belli oluyor. Yalnız birinde olan
// bir özellik ölçü olarak seçilirse öteki kalem sırası gelince ölçüyü
// okuyamaz ve üretim hata verir. Bu yüzden hepsinde olan özellikler
// listeleniyor.
func (h *ListComponentBasesHandler) Handle(ctx context.Context,
	req *ListComponentBasesRequest) (*application.ComponentBasisList, error) {

	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}
	if req.ItemID == "" && req.GroupID == "" {
		return nil, domain.ErrItemNotFound()
	}

	var itemIDs, groupIDs []string
	if req.ItemID != "" {
		itemIDs = []string{req.ItemID}
	} else {
		groupIDs = []string{req.GroupID}
	}
	items, err := h.items.FormulaSources(ctx, req.SellerID,
		itemIDs, groupIDs)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, domain.ErrItemNotFound()
	}

	// Formüller çözülüyor: "Ana Kalem Cinsinden Toplam" bir formül ve
	// değeri okuma anında hesaplanıyor.
	var formulas [][]domain.Token
	for _, k := range items {
		formulas = append(formulas, application.FormulasOf(k.Attrs)...)
	}
	outside, err := application.ResolveOutside(ctx, h.items, req.SellerID, formulas)
	if err != nil {
		return nil, err
	}

	// ANA KALEM Mİ: seçenek bir kategori için soruluyorsa örnek değer
	// KATEGORİNİN TOPLAMI oluyor, altındaki ilk kalemin değeri değil.
	// Kullanıcı ana kalemi seçtiğinde gördüğü sayı ana kalemin sayısı
	// olmak zorunda; tek kalemin sayısını görünce "ben ana kalemi
	// seçmiştim" diyor ve haklı.
	category := req.GroupID != ""

	// sayac, özelliğin kaç kalemde SAYI olarak okunabildiği.
	counter := map[string]int{}
	sample := map[string]string{}
	totals := map[string]domain.Quantity{}
	units := map[string]bool{}
	for _, k := range items {
		units[k.UnitName] = true
		resolved, err := domain.ResolveAttributes(k.Attrs, k.Fields(), outside)
		if err != nil {
			continue
		}
		for _, a := range resolved {
			if a.Value == "" || a.Number <= 0 {
				continue
			}
			counter[a.Key]++
			totals[a.Key] = totals[a.Key].Add(a.Number)
			if _, exists := sample[a.Key]; !exists {
				sample[a.Key] = a.Number.String()
			}
		}
	}

	out := application.ComponentBasisList{}

	// Kalemin kendi birimi HER ZAMAN seçilebiliyor: çevrim gerektirmeyen
	// tek ölçü o. Kategoride birimler farklıysa ad genel kalıyor.
	ownUnit := application.ComponentBasisOption{
		Kind:  string(domain.BasisItemUnit),
		Label: "Kalemin kendi birimi",
	}
	if len(units) == 1 {
		for b := range units {
			if b != "" {
				ownUnit.Label = "Kalemin kendi birimi (" + b + ")"
			}
		}
	}
	out = append(out, ownUnit)

	for name, quantity := range counter {
		if quantity != len(items) {
			continue // Hepsinde yok: ortak küme dışında.
		}
		kind := string(domain.BasisAttribute)
		key := name
		if name == domain.GroupTotalAttributeKey {
			// Ana kalem toplamının kendi türü var: değeri formülden
			// geliyor ve adı sabit.
			kind = string(domain.BasisGroupTotal)
			key = ""
		}
		value := sample[name]
		if category {
			if name == domain.GroupTotalAttributeKey {
				// Ana kalem toplamı TOPLANABİLİR: hepsi aynı birimde,
				// formülün işi zaten bu.
				value = totals[name].String()
			} else {
				// Öteki özellikler kalemden kaleme değişiyor (bir
				// markanın topunda 150, ötekinde 250 yaprak var).
				// Tek bir sayı göstermek yanlış olurdu.
				value = ""
			}
		}
		out = append(out, application.ComponentBasisOption{
			Kind: kind, Key: key, Label: name, SampleValue: value,
		})
	}

	// Sıra sabit: aynı liste her açılışta aynı sırada gelsin.
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Kind == string(domain.BasisItemUnit) {
			return true
		}
		if out[j].Kind == string(domain.BasisItemUnit) {
			return false
		}
		return out[i].Label < out[j].Label
	})
	return &out, nil
}

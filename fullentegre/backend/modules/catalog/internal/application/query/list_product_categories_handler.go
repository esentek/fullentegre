// ROL:     INBOUND PORT
//          "Ürün kategorilerini listele" sorgusu ve handler'ı.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"
	"sort"
	"strings"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// ListProductCategoriesRequest, kategori ağacı isteği.
type ListProductCategoriesRequest struct {
	SellerID string `query:"seller_id"`
}

// ListProductCategoriesHandler, kategori ağacını döner.
//
// AĞACI UYGULAMA KURUYOR, depo düz liste veriyor. Kategori sayısı küçük;
// özyinelemeli sorgu açmak yerine tek sorgunun sonucu bellekte ağaca
// çevriliyor.
type ListProductCategoriesHandler struct {
	categories application.ProductCategoryRepository
}

func NewListProductCategoriesHandler(
	categories application.ProductCategoryRepository,
) *ListProductCategoriesHandler {
	return &ListProductCategoriesHandler{categories: categories}
}

// Handle, ağacı döner.
func (h *ListProductCategoriesHandler) Handle(ctx context.Context,
	req *ListProductCategoriesRequest) (*application.ProductCategoryList, error) {

	if strings.TrimSpace(req.SellerID) == "" {
		return nil, domain.ErrOwnerRequired()
	}

	rows, err := h.categories.List(ctx, req.SellerID)
	if err != nil {
		return nil, err
	}

	// Önce bütün düğümler kuruluyor, sonra çocuklar üstlerine bağlanıyor.
	// Tek geçişte bağlanamıyor: üst, listede çocuğundan sonra gelebiliyor.
	nodes := make(map[string]*application.ProductCategoryView, len(rows))
	for _, s := range rows {
		nodes[s.ID] = &application.ProductCategoryView{
			ID: s.ID, Name: s.Name, ParentID: s.ParentID,
			ProductCount: s.ProductCount,
			Children:     []application.ProductCategoryView{},
		}
	}

	roots := []*application.ProductCategoryView{}
	children := map[string][]*application.ProductCategoryView{}
	for _, s := range rows {
		d := nodes[s.ID]
		// ÜSTÜ SİLİNMİŞ KATEGORİ KÖKE ÇIKIYOR: kayıp bir kimliğe
		// bağlanırsa ağaçta hiç görünmez ve kullanıcı kategorisini
		// kaybettiğini sanar.
		if s.ParentID == "" || nodes[s.ParentID] == nil {
			roots = append(roots, d)
			continue
		}
		children[s.ParentID] = append(children[s.ParentID], d)
	}

	var connect func(d *application.ProductCategoryView)
	connect = func(d *application.ProductCategoryView) {
		list := children[d.ID]
		sort.Slice(list, func(i, j int) bool {
			return strings.ToLower(list[i].Name) < strings.ToLower(list[j].Name)
		})
		for _, c := range list {
			connect(c)
			d.Children = append(d.Children, *c)
		}
	}

	sort.Slice(roots, func(i, j int) bool {
		return strings.ToLower(roots[i].Name) < strings.ToLower(roots[j].Name)
	})
	out := make([]application.ProductCategoryView, 0, len(roots))
	for _, k := range roots {
		connect(k)
		out = append(out, *k)
	}

	return &application.ProductCategoryList{Categories: out}, nil
}

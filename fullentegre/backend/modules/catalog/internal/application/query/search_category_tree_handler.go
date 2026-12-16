// ROL:     INBOUND PORT
//          "Kategori ara" sorgusu ve handler'ı. Kategoriler ekranındaki
//          arama kutusunu besliyor.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"
	"strings"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// minSearchLetters, aramanın kabul edildiği en kısa metin.
const minSearchLetters = 2

// maxSearchResults, bir aramada dönen en fazla satır.
const maxSearchResults = 100

// SearchCategoryTreeRequest, arama isteği.
type SearchCategoryTreeRequest struct {
	SellerID    string `query:"seller_id"`
	Query       string `query:"q"`
	Marketplace string `query:"marketplace"`
	Limit       int    `query:"limit"`
}

// SearchCategoryTreeHandler, aktif kaynakta arama yapar.
type SearchCategoryTreeHandler struct {
	settings   application.CategorySettingsRepository
	tree       application.SourceCategoryRepository
	categories application.ProductCategoryRepository
	products   application.ProductRepository
}

func NewSearchCategoryTreeHandler(
	settings application.CategorySettingsRepository,
	tree application.SourceCategoryRepository,
	categories application.ProductCategoryRepository,
	products application.ProductRepository,
) *SearchCategoryTreeHandler {
	return &SearchCategoryTreeHandler{
		settings: settings, tree: tree,
		categories: categories, products: products,
	}
}

// Handle, arama sonuçlarını tam yoluyla döner.
//
// SONUÇLAR YOLUYLA GELİYOR: kullanıcı "Çanta" satırını görünce hangi
// ağaçta durduğunu anlamak zorunda — "Aksesuar › Çanta" ile "Bebek ›
// Çanta" ayrı kategoriler.
//
// Arama sonucunda YOL ŞERİDİ YOK: sonuçlar farklı seviyelerden geliyor ve
// tek bir "bulunduğumuz yer" yok.
func (h *SearchCategoryTreeHandler) Handle(ctx context.Context,
	req *SearchCategoryTreeRequest) (*application.CategoryLevelResponse, error) {

	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	mode, err := h.settings.Mode(ctx, req.SellerID)
	if err != nil {
		return nil, err
	}

	response := &application.CategoryLevelResponse{
		Mode:       string(mode),
		Editable:   mode.Editable(),
		Categories: []application.CategoryNodeView{},
		Breadcrumb: []application.CategoryStepView{},
	}

	text := strings.TrimSpace(req.Query)
	if text == "" {
		return response, nil
	}

	if mode != domain.SourceSmart {
		rows, err := h.searchSystemTree(ctx, req.SellerID, text)
		if err != nil {
			return nil, err
		}
		response.Categories = rows
		return response, nil
	}

	marketplace, err := resolveCategoryMarketplace(req.Marketplace)
	if err != nil {
		return nil, err
	}
	if len(text) < minSearchLetters {
		// KISA ARAMA REDDEDİLİYOR: tek harf ağacın yarısını döndürür ve
		// kullanıcıya liste değil gürültü gösterir.
		return nil, domain.ErrCategorySearchTooShort(minSearchLetters)
	}

	limit := req.Limit
	if limit <= 0 || limit > maxSearchResults {
		limit = maxSearchResults
	}

	byMarketplace, err := h.tree.Search(ctx, marketplace, text, limit)
	if err != nil {
		return nil, application.CategorySourceError(err)
	}

	ids := make([]string, 0, len(byMarketplace))
	for _, c := range byMarketplace {
		ids = append(ids, c.ExternalID)
	}
	numbers, err := h.products.CountBySourceCategory(ctx, req.SellerID,
		marketplace, ids)
	if err != nil {
		return nil, err
	}

	for _, c := range byMarketplace {
		response.Categories = append(response.Categories, application.CategoryNodeView{
			ExternalID:       c.ExternalID,
			Marketplace:      c.Marketplace,
			Name:             c.Name,
			Path:             c.Path,
			ParentExternalID: c.ParentExternalID,
			Leaf:             c.Leaf,
			ProductCount:     numbers[c.ExternalID],
		})
	}
	response.Marketplace = marketplace
	return response, nil
}

// searchSystemTree, kurulumun kendi ağacında arar.
//
// AĞAÇ KÜÇÜK olduğu için tamamı okunup burada süzülüyor; kaynak tarafında
// bu mümkün değil ve orada arama kaynağın işi.
func (h *SearchCategoryTreeHandler) searchSystemTree(ctx context.Context,
	sellerID, text string) ([]application.CategoryNodeView, error) {

	all, err := h.categories.List(ctx, sellerID)
	if err != nil {
		return nil, err
	}

	hasChildren := make(map[string]bool, len(all))
	names := make(map[string]string, len(all))
	parents := make(map[string]string, len(all))
	for _, c := range all {
		names[c.ID] = c.Name
		parents[c.ID] = c.ParentID
		if c.ParentID != "" {
			hasChildren[c.ParentID] = true
		}
	}

	wanted := strings.ToLower(text)
	out := []application.CategoryNodeView{}
	for _, c := range all {
		if !strings.Contains(strings.ToLower(c.Name), wanted) {
			continue
		}
		out = append(out, application.CategoryNodeView{
			ExternalID:       c.ID,
			Name:             c.Name,
			Path:             systemPathText(names, parents, c.ID),
			ParentExternalID: c.ParentID,
			Leaf:             !hasChildren[c.ID],
			ProductCount:     c.ProductCount,
		})
	}
	return out, nil
}

// systemPathText, sistem ağacında kökten kategoriye kadar olan yolu kurar.
func systemPathText(names, parents map[string]string, externalID string) string {
	var reversal []string
	current := externalID
	for step := 0; step < 32 && current != ""; step++ {
		name, found := names[current]
		if !found {
			break
		}
		reversal = append(reversal, name)
		current = parents[current]
	}

	segments := make([]string, 0, len(reversal))
	for i := len(reversal) - 1; i >= 0; i-- {
		segments = append(segments, reversal[i])
	}
	return strings.Join(segments, " > ")
}

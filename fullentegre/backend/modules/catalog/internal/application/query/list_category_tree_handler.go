// ROL:     INBOUND PORT
//          "Kategori ağacının bir seviyesini listele" sorgusu ve handler'ı.
//          Kategoriler ekranının her adımını dolduruyor.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// maxCategoryDepth, yol kurulurken tırmanılacak en fazla basamak.
//
// Pazaryeri ağaçları beş altı seviye. Sınır bir güvenlik ağı: veri
// bozulup döngü oluşursa döngü sonsuza gitmesin.
const maxCategoryDepth = 32

// ListCategoryTreeRequest, bir seviyenin isteği.
type ListCategoryTreeRequest struct {
	SellerID string `query:"seller_id"`

	// ParentExternalID boşsa ağacın kökü isteniyor.
	//
	// SİSTEM MODUNDA da aynı alan kullanılıyor; orada değer kendi
	// kategorimizin UUID'si, akıllı modda pazaryerinin kimliği.
	ParentExternalID string `query:"parent_external_id"`

	// Marketplace yalnız akıllı modda anlamlı. Boşsa kaynak ağaç.
	Marketplace string `query:"marketplace"`
}

// ListCategoryTreeHandler, aktif kaynağın bir seviyesini döner.
type ListCategoryTreeHandler struct {
	settings   application.CategorySettingsRepository
	tree       application.SourceCategoryRepository
	mappings   application.CategoryMappingRepository
	categories application.ProductCategoryRepository
	products   application.ProductRepository
	markets    application.MarketplaceDirectory
}

func NewListCategoryTreeHandler(
	settings application.CategorySettingsRepository,
	tree application.SourceCategoryRepository,
	mappings application.CategoryMappingRepository,
	categories application.ProductCategoryRepository,
	products application.ProductRepository,
	markets application.MarketplaceDirectory,
) *ListCategoryTreeHandler {
	return &ListCategoryTreeHandler{
		settings: settings, tree: tree, mappings: mappings,
		categories: categories, products: products, markets: markets,
	}
}

// Handle, aktif kaynağa göre seviyeyi döner.
//
// EKRAN HANGİ MODDA OLDUĞUNU SORMUYOR, cevapta öğreniyor: Mode ve Editable
// alanları düğmeleri açıp kapatıyor. İki ekran yazmak yerine tek ekranın
// iki hâli var.
func (h *ListCategoryTreeHandler) Handle(ctx context.Context,
	req *ListCategoryTreeRequest) (*application.CategoryLevelResponse, error) {

	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	mode, err := h.settings.Mode(ctx, req.SellerID)
	if err != nil {
		return nil, err
	}

	if mode == domain.SourceSmart {
		return h.smartLevel(ctx, req, mode)
	}
	return h.systemLevel(ctx, req, mode)
}

// smartLevel, pazaryeri ağacından seviyeyi kurar.
func (h *ListCategoryTreeHandler) smartLevel(ctx context.Context,
	req *ListCategoryTreeRequest, mode domain.CategorySourceMode) (
	*application.CategoryLevelResponse, error) {

	marketplace, err := resolveCategoryMarketplace(req.Marketplace)
	if err != nil {
		return nil, err
	}

	var categories []domain.SourceCategory
	if req.ParentExternalID == "" {
		categories, err = h.tree.Roots(ctx, marketplace)
	} else {
		categories, err = h.tree.Children(ctx, marketplace, req.ParentExternalID)
	}
	if err != nil {
		return nil, application.CategorySourceError(err)
	}

	// Alt kategori sayıları TEK SORGUDA: ekranın "ALT KATEGORİLER" kolonu
	// bunu yazıyor ve satır başına sorgu açmak elli satırda elli sorgu
	// ederdi. Uç kategoriler hiç sorulmuyor; çocuğu tanım gereği yok.
	var askForChildren []string
	ids := make([]string, 0, len(categories))
	for _, c := range categories {
		ids = append(ids, c.ExternalID)
		if !c.Leaf {
			askForChildren = append(askForChildren, c.ExternalID)
		}
	}
	childCounts := map[string]int{}
	if len(askForChildren) > 0 {
		childCounts, err = h.tree.ChildCounts(ctx, marketplace, askForChildren)
		if err != nil {
			return nil, application.CategorySourceError(err)
		}
	}

	// Ürün sayıları da TEK SORGUDA.
	productCounts, err := h.products.CountBySourceCategory(ctx, req.SellerID,
		marketplace, ids)
	if err != nil {
		return nil, err
	}

	// Eşleşme YALNIZ UÇ KATEGORİDE sorulan bir şey (ADR-0044 §6). Üst
	// seviyede hiç sorulmuyor: "Aksesuar"ın Hepsiburada karşılığı diye
	// bir şey yok.
	var targets []string
	hasLeaf := false
	for _, c := range categories {
		if c.Leaf {
			hasLeaf = true
			break
		}
	}
	if hasLeaf {
		targets, err = h.connectedMarketplaces(ctx, req.SellerID, marketplace)
		if err != nil {
			return nil, err
		}
	}

	// Eşleşmeler ve uyarılar TEK SORGUDA: satır başına sorgu açmak elli
	// satırlık bir seviyede yüz sorgu ederdi. ChildCounts ve
	// CountBySourceCategory ile aynı kalıp.
	mappingsByCategory := map[string][]domain.CategoryMapping{}
	notesByCategory := map[string]string{}
	if len(targets) > 0 {
		var leafIDs []string
		for _, c := range categories {
			if c.Leaf {
				leafIDs = append(leafIDs, c.ExternalID)
			}
		}
		mappingsByCategory, err = h.mappings.ForMany(ctx, marketplace, leafIDs)
		if err != nil {
			return nil, application.CategorySourceError(err)
		}
		notesByCategory, err = h.mappings.NotesFor(ctx, marketplace, leafIDs)
		if err != nil {
			return nil, application.CategorySourceError(err)
		}
	}

	// HEDEFLERİN AĞAÇTA DURUP DURMADIĞI TEK TURDA soruluyor: önce
	// bütün satırların eşleşmeleri çözülüyor, hedefleri toplanıyor,
	// sonra hedef pazaryeri başına tek sorgu atılıyor (ADR-0047 §4).
	// AĞACI ÇEKİLMİŞ PAZARYERLERİ önce soruluyor: ağacı olmayan bir
	// pazaryeri için "hedef ağaçta yok" sorusu anlamsız, çünkü ağacın
	// kendisi yok. Orada doğru cevap "silinmiş" değil "bilinmiyor"
	// (ADR-0047 §3).
	verifiedMarketplaces := map[string]bool{}
	knownTargets := map[string]bool{}
	if len(targets) > 0 {
		var err error
		verifiedMarketplaces, err = h.tree.MarketplacesWithTree(ctx)
		if err != nil {
			return nil, application.CategorySourceError(err)
		}
	}
	if len(targets) > 0 {
		var allViews []domain.CategoryMappingView
		for _, c := range categories {
			if !c.Leaf {
				continue
			}
			views, err := domain.ResolveCategoryMappings(targets,
				mappingsByCategory[c.ExternalID], nil, "")
			if err != nil {
				return nil, application.CategorySourceError(err)
			}
			allViews = append(allViews, views...)
		}
		for marketplace, ids := range domain.TargetsOf(allViews) {
			if !verifiedMarketplaces[marketplace] {
				continue
			}
			found, err := h.tree.ExistingExternalIDs(ctx, marketplace, ids)
			if err != nil {
				return nil, application.CategorySourceError(err)
			}
			for id := range found {
				knownTargets[domain.TargetKey(marketplace, id)] = true
			}
		}
	}

	rows := make([]application.CategoryNodeView, 0, len(categories))
	for _, c := range categories {
		row := application.CategoryNodeView{
			ExternalID:       c.ExternalID,
			Marketplace:      c.Marketplace,
			Name:             c.Name,
			Path:             c.Path,
			ParentExternalID: c.ParentExternalID,
			Leaf:             c.Leaf,
			ChildCount:       childCounts[c.ExternalID],
			ProductCount:     productCounts[c.ExternalID],
		}
		if c.Leaf && len(targets) > 0 {
			// ÖZNİTELİK DEĞERİ VERİLMİYOR: seviye listesi bir ürüne değil
			// kategoriye bakıyor. Koşullu kategoriler varsayılanla dönüyor
			// ve ekran hangi özniteliğin beklendiğini yazıyor
			// (ADR-0046 §2).
			views, err := domain.ResolveCategoryMappings(targets,
				mappingsByCategory[c.ExternalID], nil,
				notesByCategory[c.ExternalID])
			if err != nil {
				return nil, application.CategorySourceError(err)
			}
			// KIRIK EŞLEŞME İŞARETLENİYOR (ADR-0047 §4): hedefi hedef
			// ağaçta bulunmayan eşleşme kendi durumuyla dönüyor, eşleşme
			// SİLİNMİYOR.
			row.Matches = toMappingViews(domain.MarkBrokenTargets(
				views, knownTargets, verifiedMarketplaces))
		}
		rows = append(rows, row)
	}

	path, err := h.smartPath(ctx, marketplace, req.ParentExternalID)
	if err != nil {
		return nil, err
	}

	return &application.CategoryLevelResponse{
		Mode:        string(mode),
		Editable:    mode.Editable(),
		Marketplace: marketplace,
		Categories:  rows,
		Breadcrumb:  path,
	}, nil
}

// smartPath, bulunulan kategoriden köke tırmanıp yol şeridini kurar.
//
// SAKLANAN `path` KULLANILMIYOR çünkü o yalnız adları taşıyor. Şeritteki
// her basamak tıklanabilir olmak zorunda ve tıklama kimlik istiyor.
// Tırmanış derinlik kadar sorgu açıyor; ağaç beş altı seviye olduğu için
// bu kabul edilen bedel.
func (h *ListCategoryTreeHandler) smartPath(ctx context.Context,
	marketplace, externalID string) ([]application.CategoryStepView, error) {

	if externalID == "" {
		return []application.CategoryStepView{}, nil
	}

	var reversal []application.CategoryStepView
	current := externalID
	for step := 0; step < maxCategoryDepth && current != ""; step++ {
		c, found, err := h.tree.Find(ctx, marketplace, current)
		if err != nil {
			return nil, application.CategorySourceError(err)
		}
		if !found {
			// YOL YARIM KALABİLİR ve bu hata değil: senkronda silinen bir
			// kategoriye hâlâ bağlı olan kullanıcı o seviyeye girebiliyor.
			// Yolun bulunabilen kısmı gösteriliyor.
			break
		}
		reversal = append(reversal, application.CategoryStepView{
			ExternalID: c.ExternalID, Name: c.Name,
		})
		current = c.ParentExternalID
	}

	// Tırmanış kökten değil yapraktan başladı: sıra ters çevriliyor.
	path := make([]application.CategoryStepView, 0, len(reversal))
	for i := len(reversal) - 1; i >= 0; i-- {
		path = append(path, reversal[i])
	}
	return path, nil
}

// systemLevel, kurulumun kendi ağacından seviyeyi kurar.
//
// AĞAÇ KÜÇÜK: kurulumun kendi kurduğu ağaç on binlerce satır olmuyor,
// tamamı okunup seviye burada ayrılıyor. Pazaryeri ağacında bu mümkün
// değil ve orada seviye depodan isteniyor.
func (h *ListCategoryTreeHandler) systemLevel(ctx context.Context,
	req *ListCategoryTreeRequest, mode domain.CategorySourceMode) (
	*application.CategoryLevelResponse, error) {

	all, err := h.categories.List(ctx, req.SellerID)
	if err != nil {
		return nil, err
	}

	// Çocuk sayıları: uç kategori çocuğu olmayan.
	childCount := make(map[string]int, len(all))
	for _, c := range all {
		if c.ParentID != "" {
			childCount[c.ParentID]++
		}
	}

	rows := []application.CategoryNodeView{}
	for _, c := range all {
		if c.ParentID != req.ParentExternalID {
			continue
		}
		rows = append(rows, application.CategoryNodeView{
			ExternalID:       c.ID,
			Name:             c.Name,
			Path:             c.Name,
			ParentExternalID: c.ParentID,
			Leaf:             childCount[c.ID] == 0,
			ChildCount:       childCount[c.ID],
			ProductCount:     c.ProductCount,
		})
	}

	return &application.CategoryLevelResponse{
		Mode:       string(mode),
		Editable:   mode.Editable(),
		Categories: rows,
		Breadcrumb: systemPath(all, req.ParentExternalID),
	}, nil
}

// connectedMarketplaces, satıcının doğrulanmış bağlantılarını verir.
//
// EŞLEŞME ÇİPLERİ YALNIZ BAĞLI PAZARYERLERİNİ SAYIYOR: bağlı olmadığı bir
// pazaryerinin kategorisini göstermek kullanıcıya gürültü.
//
// HİÇ BAĞLANTI YOKSA BOŞ DÖNÜYOR ve eşleşme kolonu hiç çizilmiyor —
// "eşleşme yok" demek yanlış olurdu, soru henüz anlamsız.
//
// KAYNAK PAZARYERİ LİSTEDEN ÇIKARILIYOR. Satıcının Trendyol bağlantısı da
// var ve Connected onu da sayıyor; çıkarılmazsa Trendyol ağacını gezerken
// her uç kategoride "trendyol: eşleşme yok" satırı çiziliyordu. Kategori
// kendi pazaryerine eşlenmiyor (ADR-0044).
//
// TANIMADIĞIMIZ PAZARYERİ DE ELENİYOR: bağlantı listesi ilerde kategori
// ağacı olmayan bir pazaryeri taşıyabilir, onun için eşleşme sorulmaz.
func (h *ListCategoryTreeHandler) connectedMarketplaces(ctx context.Context,
	sellerID, source string) ([]string, error) {

	if h.markets == nil {
		return nil, nil
	}
	connected, err := h.markets.Connected(ctx, sellerID)
	if err != nil {
		return nil, err
	}

	targets := make([]string, 0, len(connected))
	for _, p := range connected {
		if p == source || !domain.IsValidMarketplace(p) {
			continue
		}
		targets = append(targets, p)
	}
	return targets, nil
}

// toMappingViews, domain eşleşme görünümünü ekran satırına çevirir.
func toMappingViews(
	inner []domain.CategoryMappingView) []application.CategoryMatchView {

	out := make([]application.CategoryMatchView, 0, len(inner))
	for _, m := range inner {
		out = append(out, application.CategoryMatchView{
			Marketplace:       m.Marketplace,
			Matched:           m.Matched,
			Status:            string(m.Status),
			ExternalID:        m.ExternalID,
			Name:              m.Name,
			Path:              m.Path,
			RequiredAttribute: m.RequiredAttribute,
			Note:              m.Note,
		})
	}
	return out
}

// resolveCategoryMarketplace, istekte gelen pazaryerini doğrular; boşsa kaynağı
// verir.
func resolveCategoryMarketplace(requested string) (string, error) {
	if requested == "" {
		return domain.SourceMarketplace, nil
	}
	if !domain.IsValidMarketplace(requested) {
		return "", domain.ErrInvalidMarketplace(requested)
	}
	return requested, nil
}

// systemPath, sistem ağacında kökten bulunulan seviyeye kadar yolu kurar.
func systemPath(all []application.ProductCategoryRow,
	externalID string) []application.CategoryStepView {

	if externalID == "" {
		return []application.CategoryStepView{}
	}

	index := make(map[string]application.ProductCategoryRow, len(all))
	for _, c := range all {
		index[c.ID] = c
	}

	var reversal []application.CategoryStepView
	current := externalID
	for step := 0; step < maxCategoryDepth && current != ""; step++ {
		c, found := index[current]
		if !found {
			break
		}
		reversal = append(reversal, application.CategoryStepView{
			ExternalID: c.ID, Name: c.Name,
		})
		current = c.ParentID
	}

	path := make([]application.CategoryStepView, 0, len(reversal))
	for i := len(reversal) - 1; i >= 0; i-- {
		path = append(path, reversal[i])
	}
	return path
}

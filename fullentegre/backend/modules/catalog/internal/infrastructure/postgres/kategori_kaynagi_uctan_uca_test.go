// ROL:     DRIVEN ADAPTER
//          Kategori kaynağının uçtan uca senaryoları (ADR-0044). GERÇEK
//          PostgreSQL'de, gerçek use case handler'larıyla ve KATALOG İLE
//          KATEGORİ ŞEMALARI BİR ARADA koşuyor.
//
//          Ağaç, eşleşme ve defter Katalog'un kendi tabloları
//          (ADR-0045); bu testte gerçek depolar ve gerçek handler'lar
//          kullanılıyor, taklit yok.
//
//          AĞAÇ ÇEKİMİ KAPSAM DIŞI: çekim pazaryerine HTTP isteği
//          demek. Çekicinin kendisi sahte sunucuyla
//          infrastructure/marketplace altında sınanıyor; burada ağaç,
//          kaynağın verdiği veri olarak kabul edilip doğrudan yazılıyor.
// KALIP:   -

package postgres_test

import (
	"context"
	"strings"
	"testing"

	"fullentegre/modules/catalog"
	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/application/command"
	"fullentegre/modules/catalog/internal/application/query"
	"fullentegre/modules/catalog/internal/domain"
	"fullentegre/modules/catalog/internal/infrastructure/postgres"
	"fullentegre/modules/catalog/internal/infrastructure/seed"
	"fullentegre/pkg/database"
	"fullentegre/pkg/testdb"
)

// connectedMarketplaces, application.MarketplaceDirectory port'unu karşılar.
//
// Bağlantılar İş ortakları modülünde yaşıyor ve bu testin sorusu değil:
// burada sınanan şey eşleşmenin hangi pazaryerleri için sorulduğu.
type connectedMarketplaces []string

func (b connectedMarketplaces) Connected(context.Context, string) ([]string, error) {
	return b, nil
}

// closedTree, kategori deposunun OKUNAMADIĞI hâlini taklit eder.
//
// Taklit edilen şey yalnız depo; komut handler'ı, kategori denetimi ve
// ürün deposu gerçeğin kendisi. Böylece "kategori okunamazsa ürün
// kaydedilmiyor" kuralı gerçek kodla sınanıyor (ADR-0044 §9).
type closedTree struct{}

func (closedTree) Roots(context.Context, string) (
	[]domain.SourceCategory, error) {
	return nil, errTreeUnreadable
}

func (closedTree) Children(context.Context, string, string) (
	[]domain.SourceCategory, error) {
	return nil, errTreeUnreadable
}

func (closedTree) MarketplacesWithTree(context.Context) (
	map[string]bool, error) {
	return nil, errTreeUnreadable
}

func (closedTree) ExistingExternalIDs(context.Context, string, []string) (
	map[string]bool, error) {
	return nil, errTreeUnreadable
}

func (closedTree) ChildCounts(context.Context, string, []string) (
	map[string]int, error) {
	return nil, errTreeUnreadable
}

func (closedTree) Find(context.Context, string, string) (
	domain.SourceCategory, bool, error) {
	return domain.SourceCategory{}, false, errTreeUnreadable
}

func (closedTree) Search(context.Context, string, string, int) (
	[]domain.SourceCategory, error) {
	return nil, errTreeUnreadable
}

func (closedTree) All(context.Context, string) (
	[]domain.SourceCategory, error) {
	return nil, errTreeUnreadable
}

func (closedTree) Replace(context.Context, string,
	[]domain.SourceCategory) error {
	return errTreeUnreadable
}

var errTreeUnreadable = &databaseDown{}

type databaseDown struct{}

func (*databaseDown) Error() string { return "bağlantı kurulamadı" }

// categoryScenario, bir kategori kaynağı testinin kullandığı her şeyi
// bir arada tutar.
type categoryScenario struct {
	pool *database.Pool

	products   *postgres.ProductRepo
	categories *postgres.ProductCategoryRepo
	settings   *postgres.CategorySettingsRepo
	tree       *postgres.SourceCategoryRepo
	mappings   *postgres.CategoryMappingRepo

	createItem    *command.CreateItemHandler
	createProduct *command.CreateProductHandler
	updateProduct *command.UpdateProductHandler
	writeSource   *command.SetCategorySourceHandler
	markSeen      *command.MarkCategoryChangesSeenHandler
	writeMapping  *command.ImportCategoryMappingsHandler

	readProduct *query.GetProductHandler
	readSource  *query.GetCategorySourceHandler
	level       *query.ListCategoryTreeHandler
	searchQuery *query.SearchCategoryTreeHandler
	change      *query.ListCategoryChangesHandler

	quantity string
}

// setupCategoryScenario, iki modülün şemasını tek veritabanında kurar.
// scenarioBrandID, uçtan uca testlerin kullandığı markanın kimliği.
//
// PAKET DÜZEYİNDE: withProductDefaults senaryo nesnesini görmüyor ve her
// çağrıya marka parametresi eklemek on beş çağrı yerini değiştirmek
// olurdu.
var scenarioBrandID string

func setupCategoryScenario(t *testing.T) categoryScenario {
	t.Helper()

	// TEK ŞEMA: ağaç, eşleşme ve defter Katalog'un tabloları (ADR-0045).
	pool := testdb.Start(t, catalog.Migrations())

	items := postgres.NewItemRepo(pool.Pool)
	units := postgres.NewUnitRepo(pool.Pool)
	products := postgres.NewProductRepo(pool.Pool)
	categories := postgres.NewProductCategoryRepo(pool.Pool)
	settings := postgres.NewCategorySettingsRepo(pool.Pool)
	tree := postgres.NewSourceCategoryRepo(pool.Pool)
	mappings := postgres.NewCategoryMappingRepo(pool.Pool)
	ledger := postgres.NewCategoryChangeRepo(pool.Pool)
	ids := categoryIDGenerator{pool: pool}

	marketplaces := connectedMarketplaces{"hepsiburada", "n11"}

	list := query.NewListProductsHandler(products, items,
		postgres.NewMovementRepo(pool.Pool), units)

	s := categoryScenario{
		pool:       pool,
		products:   products,
		categories: categories,
		settings:   settings,
		tree:       tree,
		mappings:   mappings,
		createItem: command.NewCreateItemHandler(items, units, ids),
		createProduct: command.NewCreateProductHandler(products, items, categories,
			settings, tree, nil, ids),
		updateProduct: command.NewUpdateProductHandler(products, items, categories,
			settings, tree, nil, ids),
		writeSource:  command.NewSetCategorySourceHandler(settings),
		markSeen:     command.NewMarkCategoryChangesSeenHandler(settings),
		writeMapping: command.NewImportCategoryMappingsHandler(mappings),
		readProduct:  query.NewGetProductHandler(list, tree),
		readSource:   query.NewGetCategorySourceHandler(settings),
		level: query.NewListCategoryTreeHandler(settings, tree, mappings,
			categories, products, marketplaces),
		searchQuery: query.NewSearchCategoryTreeHandler(settings, tree,
			categories, products),
		change: query.NewListCategoryChangesHandler(settings, ledger,
			products),
	}
	s.quantity = s.insertUnit(t, "adet")
	scenarioBrandID = s.insertBrand(t)
	return s
}

// insertBrand, testlerin kullanacağı markayı açar.
//
// MARKA ZORUNLU (change 19): kanalların hepsi istiyor ve markasız ürün
// hiçbir kanala gönderilemiyor. Yabancı anahtarı olduğu için gerçek
// kayıt gerekiyor.
func (s categoryScenario) insertBrand(t *testing.T) string {
	t.Helper()
	var id string
	err := s.pool.Pool.QueryRow(context.Background(), `
		INSERT INTO catalog.brands (id, seller_id, name)
		VALUES (gen_random_uuid(), $1, 'Deneme Marka')
		RETURNING id::text`, sellerID).Scan(&id)
	if err != nil {
		t.Fatalf("marka açılamadı: %v", err)
	}
	return id
}

// categoryIDGenerator, application.IDGenerator port'unu karşılar.
type categoryIDGenerator struct{ pool *database.Pool }

func (u categoryIDGenerator) NewID() string {
	var id string
	_ = u.pool.Pool.QueryRow(context.Background(),
		`SELECT gen_random_uuid()::text`).Scan(&id)
	return id
}

func (s categoryScenario) insertUnit(t *testing.T, name string) string {
	t.Helper()
	var id string
	err := s.pool.Pool.QueryRow(context.Background(),
		`INSERT INTO catalog.units (id, seller_id, name)
		 VALUES (gen_random_uuid(), $1, $2) RETURNING id::text`,
		sellerID, name).Scan(&id)
	if err != nil {
		t.Fatalf("birim eklenemedi: %v", err)
	}
	return id
}

// writeTree, kaynağın verdiği ağacı doğrudan yazar.
//
//	Temizlik (40)
//	  Çöp Poşeti (411)         uç
//	  Bulaşık Süngeri (412)    uç
func (s categoryScenario) writeTree(t *testing.T) {
	t.Helper()
	_, err := s.pool.Pool.Exec(context.Background(), `
		INSERT INTO catalog.marketplace_categories
			(id, marketplace, external_id, parent_external_id, name, path, is_leaf)
		VALUES
			(gen_random_uuid(), 'trendyol', '40', NULL, 'Temizlik',
			 'Temizlik', false),
			(gen_random_uuid(), 'trendyol', '411', '40', 'Çöp Poşeti',
			 'Temizlik > Çöp Poşeti', true),
			(gen_random_uuid(), 'trendyol', '412', '40', 'Bulaşık Süngeri',
			 'Temizlik > Bulaşık Süngeri', true)`)
	if err != nil {
		t.Fatalf("ağaç yazılamadı: %v", err)
	}
}

// loadMappings, eşleşme verisini GERÇEK CSV OKUYUCUSUYLA yükler.
func (s categoryScenario) loadMappings(t *testing.T) {
	t.Helper()
	// 411'in iki pazaryerinde karşılığı var, 412'nin yalnız birinde:
	// eşleşmeyen pazaryerinin ekranda ayrı işaretlenmesi buna dayanıyor.
	const csv = `source_marketplace,source_external_id,target_marketplace,target_external_id,target_name,target_path
trendyol,411,hepsiburada,1234,Çöp Poşeti,Ev & Yaşam > Çöp Poşeti
trendyol,411,n11,5678,Çöp Torbası,Temizlik > Çöp Torbası
trendyol,412,hepsiburada,9999,Sünger,Ev & Yaşam > Sünger
`
	// GERÇEK CSV OKUYUCUSU: biçim çözümlemesi infrastructure'ın işi ve
	// yüklemenin yarısı o çözümleme.
	parsed, err := seed.ReadCategoryMappings(strings.NewReader(csv))
	if err != nil {
		t.Fatalf("eşleşme dosyası okunamadı: %v", err)
	}
	result, err := s.writeMapping.Handle(context.Background(),
		&command.ImportCategoryMappingsRequest{Mappings: parsed})
	if err != nil {
		t.Fatalf("eşleşme yüklenemedi: %v", err)
	}
	if result.Written != 3 || result.Total != 3 {
		t.Fatalf("eşleşme sayısı beklenenden farklı: %#v", result)
	}
}

// insertProduct, akıllı moda bağlı bir ürün açar ve kimliğini verir.
func (s categoryScenario) insertProduct(t *testing.T, title, leafExternalID string) string {
	t.Helper()
	item := s.createItem
	categoryResponse, err := item.Handle(context.Background(), &command.CreateItemRequest{
		SellerID: sellerID, Name: title + " kalemi", StockCode: title + "-K",
		UnitID: s.quantity, ItemType: string(domain.TypeResaleGood),
	})
	if err != nil {
		t.Fatalf("kalem açılamadı: %v", err)
	}

	resp, err := s.createProduct.Handle(context.Background(), withProductDefaults(command.CreateProductRequest{
		SellerID: sellerID, Title: title,
		SourceCategoryMarketplace: "trendyol",
		SourceCategoryExternalID:  leafExternalID,
		Variants: []command.ProductVariantInput{{
			Items: []command.ProductItemInput{
				{ItemID: categoryResponse.ID, Quantity: "1"}},
		}},
	}))
	if err != nil {
		t.Fatalf("ürün açılamadı: %v", err)
	}
	return resp.ID
}

// 13.1 ── Şema kurulduktan sonra ağaç geziliyor ve eşleşme dönüyor.
func TestEndToEndCategoryTreeBrowsedAndMappingReturned(t *testing.T) {
	s := setupCategoryScenario(t)
	ctx := context.Background()
	s.writeTree(t)
	s.loadMappings(t)

	// Akıllı moda geçiliyor.
	if _, err := s.writeSource.Handle(ctx, &command.SetCategorySourceRequest{
		SellerID: sellerID, Mode: "smart"}); err != nil {
		t.Fatalf("kaynak değiştirilemedi: %v", err)
	}
	settings, err := s.readSource.Handle(ctx, &query.GetCategorySourceRequest{
		SellerID: sellerID})
	if err != nil {
		t.Fatalf("kaynak okunamadı: %v", err)
	}
	if settings.Mode != "smart" || settings.Editable {
		t.Fatalf("akıllı mod düzenlenebilir göründü: %#v", settings)
	}

	// KÖK SEVİYE: tek üst kategori, iki çocuğu var ve eşleşme sorulmuyor.
	root, err := s.level.Handle(ctx, &query.ListCategoryTreeRequest{
		SellerID: sellerID})
	if err != nil {
		t.Fatalf("kök seviye alınamadı: %v", err)
	}
	if len(root.Categories) != 1 || root.Categories[0].Name != "Temizlik" {
		t.Fatalf("kök seviye beklenenden farklı: %#v", root.Categories)
	}
	if root.Categories[0].ChildCount != 2 {
		t.Fatalf("alt kategori sayısı 2 bekleniyordu: %#v", root.Categories[0])
	}
	if len(root.Categories[0].Matches) != 0 {
		t.Fatalf("üst kategoride eşleşme sorulmuş: %#v", root.Categories[0])
	}
	if len(root.Breadcrumb) != 0 {
		t.Fatalf("kökte yol dolu geldi: %#v", root.Breadcrumb)
	}

	// UÇ SEVİYE: eşleşme dolu ve eşleşmeyen pazaryeri de listede.
	leaf, err := s.level.Handle(ctx, &query.ListCategoryTreeRequest{
		SellerID: sellerID, ParentExternalID: "40"})
	if err != nil {
		t.Fatalf("uç seviye alınamadı: %v", err)
	}
	if len(leaf.Categories) != 2 {
		t.Fatalf("iki uç kategori bekleniyordu: %#v", leaf.Categories)
	}
	if len(leaf.Breadcrumb) != 1 || leaf.Breadcrumb[0].Name != "Temizlik" {
		t.Fatalf("yol kökten gelmedi: %#v", leaf.Breadcrumb)
	}

	mapping := map[string]map[string]bool{}
	for _, c := range leaf.Categories {
		mapping[c.ExternalID] = map[string]bool{}
		for _, m := range c.Matches {
			mapping[c.ExternalID][m.Marketplace] = m.Matched
		}
	}
	// 411 iki pazaryerinde de eşleşiyor.
	if !mapping["411"]["hepsiburada"] || !mapping["411"]["n11"] {
		t.Fatalf("411 eşleşmesi eksik: %#v", mapping["411"])
	}
	// 412'nin n11 karşılığı YOK ve satır buna rağmen dönüyor: eksiklik
	// ekranda ayrı işaretlenebilmek için bildirilmek zorunda.
	if !mapping["412"]["hepsiburada"] {
		t.Fatalf("412 hepsiburada eşleşmesi kayıp: %#v", mapping["412"])
	}
	if _, exists := mapping["412"]["n11"]; !exists {
		t.Fatalf("eşleşmeyen pazaryeri hiç bildirilmedi: %#v", mapping["412"])
	}
	if mapping["412"]["n11"] {
		t.Fatalf("olmayan eşleşme var göründü: %#v", mapping["412"])
	}

	// ARAMA: uç kategoriler yoluyla dönüyor.
	searchText, err := s.searchQuery.Handle(ctx, &query.SearchCategoryTreeRequest{
		SellerID: sellerID, Query: "poşet"})
	if err != nil {
		t.Fatalf("arama yapılamadı: %v", err)
	}
	if len(searchText.Categories) != 1 ||
		!strings.Contains(searchText.Categories[0].Path, " > ") {
		t.Fatalf("arama sonucu yolsuz döndü: %#v", searchText.Categories)
	}
}

// 13.2 ── Mod değişince diğer kaynağın kategorisi kaybolmuyor.
func TestEndToEndModeChangeKeepsBothCategories(t *testing.T) {
	s := setupCategoryScenario(t)
	ctx := context.Background()
	s.writeTree(t)

	// AKILLI MODDA ürün açılıyor.
	if _, err := s.writeSource.Handle(ctx, &command.SetCategorySourceRequest{
		SellerID: sellerID, Mode: "smart"}); err != nil {
		t.Fatalf("akıllı moda geçilemedi: %v", err)
	}
	productID := s.insertProduct(t, "Çöp Poşeti 10'lu", "411")

	parsed, err := s.readProduct.Handle(ctx, &query.GetProductRequest{
		ProductID: productID, SellerID: sellerID})
	if err != nil {
		t.Fatalf("ürün okunamadı: %v", err)
	}
	if parsed.SourceCategoryExternalID != "411" {
		t.Fatalf("akıllı kategori yazılmamış: %#v", parsed)
	}
	// AD VE YOL KAYNAKTAN ÇÖZÜLÜYOR: depo yalnız kimliği taşıyor.
	if parsed.SourceCategoryName != "Çöp Poşeti" {
		t.Fatalf("kategori adı kaynaktan çözülmedi: %#v", parsed)
	}

	// SİSTEM MODUNA geçiliyor ve kendi kategorimiz veriliyor.
	if _, err := s.writeSource.Handle(ctx, &command.SetCategorySourceRequest{
		SellerID: sellerID, Mode: "system"}); err != nil {
		t.Fatalf("sistem moduna geçilemedi: %v", err)
	}

	category, err := domain.NewProductCategory(domain.NewProductCategoryRequest{
		ID: categoryIDGenerator{pool: s.pool}.NewID(), SellerID: sellerID,
		Name: "Ev Temizliği"})
	if err != nil {
		t.Fatalf("kategori kurulamadı: %v", err)
	}
	if err := s.categories.Create(ctx, category); err != nil {
		t.Fatalf("kategori yazılamadı: %v", err)
	}

	// KALEM BAĞI VARYANTLA BİRLİKTE GERİ YAZILIYOR (ADR-0049 §1).
	variants := []command.ProductVariantInput{}
	for _, v := range parsed.Variants {
		items := []command.ProductItemInput{}
		for _, b := range v.Items {
			items = append(items, command.ProductItemInput{
				ItemID: b.ItemID, Quantity: b.Quantity})
		}
		variants = append(variants, command.ProductVariantInput{
			Barcode: v.Barcode, Items: items})
	}
	// AKILLI ALANLAR BOŞ GİDİYOR: ekran kapalı modun alanını göndermiyor
	// ve sunucunun onu kayıttan koruması gerekiyor.
	if _, err := s.updateProduct.Handle(ctx, withProductUpdateDefaults(command.UpdateProductRequest{
		ProductID: productID, SellerID: sellerID, Title: parsed.Title,
		CategoryID: category.ID, Variants: variants})); err != nil {
		t.Fatalf("ürün güncellenemedi: %v", err)
	}

	after, err := s.readProduct.Handle(ctx, &query.GetProductRequest{
		ProductID: productID, SellerID: sellerID})
	if err != nil {
		t.Fatalf("ürün okunamadı: %v", err)
	}
	if after.CategoryID != category.ID {
		t.Fatalf("sistem kategorisi yazılmamış: %#v", after)
	}
	if after.SourceCategoryExternalID != "411" {
		t.Fatalf("akıllı kategori mod değişince silindi: %#v", after)
	}

	// AKILLI MODA GERİ DÖNÜLÜYOR: bu kez sistem alanı boş gidiyor.
	if _, err := s.writeSource.Handle(ctx, &command.SetCategorySourceRequest{
		SellerID: sellerID, Mode: "smart"}); err != nil {
		t.Fatalf("akıllı moda dönülemedi: %v", err)
	}
	if _, err := s.updateProduct.Handle(ctx, withProductUpdateDefaults(command.UpdateProductRequest{
		ProductID: productID, SellerID: sellerID, Title: parsed.Title,
		SourceCategoryMarketplace: "trendyol",
		SourceCategoryExternalID:  "412",
		Variants:                  variants})); err != nil {
		t.Fatalf("ürün güncellenemedi: %v", err)
	}

	last, err := s.readProduct.Handle(ctx, &query.GetProductRequest{
		ProductID: productID, SellerID: sellerID})
	if err != nil {
		t.Fatalf("ürün okunamadı: %v", err)
	}
	if last.SourceCategoryExternalID != "412" {
		t.Fatalf("yeni akıllı kategori yazılmadı: %#v", last)
	}
	if last.CategoryID != category.ID {
		t.Fatalf("sistem kategorisi akıllı moda dönünce silindi: %#v", last)
	}
}

// 13.3 ── Silinen kategori şeritte etkilenen ürün sayısıyla çıkıyor ve
// okununca bir daha gelmiyor.
func TestEndToEndChangeFeedCountsImpactAndQuietsAfterRead(t *testing.T) {
	s := setupCategoryScenario(t)
	ctx := context.Background()
	s.writeTree(t)

	if _, err := s.writeSource.Handle(ctx, &command.SetCategorySourceRequest{
		SellerID: sellerID, Mode: "smart"}); err != nil {
		t.Fatalf("akıllı moda geçilemedi: %v", err)
	}
	s.insertProduct(t, "Çöp Poşeti 10'lu", "411")
	s.insertProduct(t, "Çöp Poşeti 20'li", "411")
	s.insertProduct(t, "Bulaşık Süngeri", "412")

	// KATEGORİ SİLİNİYOR ve defterde iz bırakıyor. Senkronun farkı
	// bulma adımı domain testinde; burada sınanan şey defterin ekrana
	// nasıl döndüğü.
	if _, err := s.pool.Pool.Exec(ctx, `
		DELETE FROM catalog.marketplace_categories
		WHERE marketplace = 'trendyol' AND external_id = '411'`); err != nil {
		t.Fatalf("kategori silinemedi: %v", err)
	}
	if _, err := s.pool.Pool.Exec(ctx, `
		INSERT INTO catalog.category_changes
			(marketplace, external_id, change_kind, category_path)
		VALUES ('trendyol', '411', 'removed', 'Temizlik > Çöp Poşeti')`,
	); err != nil {
		t.Fatalf("defter kaydı yazılamadı: %v", err)
	}

	list, err := s.change.Handle(ctx, &query.ListCategoryChangesRequest{
		SellerID: sellerID})
	if err != nil {
		t.Fatalf("değişiklikler alınamadı: %v", err)
	}
	if len(list.Changes) != 1 {
		t.Fatalf("bir değişiklik bekleniyordu: %#v", list.Changes)
	}
	// ETKİLENEN ÜRÜN SAYISI ASIL BİLGİ: 411'e bağlı iki ürün var,
	// 412'ye bağlı olan sayılmıyor.
	if list.Changes[0].AffectedProducts != 2 {
		t.Fatalf("etkilenen ürün sayısı 2 bekleniyordu: %#v", list.Changes[0])
	}
	if list.LatestSequence != list.Changes[0].Sequence {
		t.Fatalf("okunacak sıra yanlış: %#v", list)
	}

	// OKUNDU: şerit kapanıyor.
	if _, err := s.markSeen.Handle(ctx, &command.MarkCategoryChangesSeenRequest{
		SellerID: sellerID, Sequence: list.LatestSequence}); err != nil {
		t.Fatalf("okundu yazılamadı: %v", err)
	}
	after, err := s.change.Handle(ctx, &query.ListCategoryChangesRequest{
		SellerID: sellerID})
	if err != nil {
		t.Fatalf("değişiklikler alınamadı: %v", err)
	}
	if len(after.Changes) != 0 {
		t.Fatalf("okunan değişiklik geri geldi: %#v", after.Changes)
	}

	// GERİYE GİTMİYOR: daha küçük bir sıra gönderilse de okunan sınır
	// düşmüyor.
	if _, err := s.markSeen.Handle(ctx, &command.MarkCategoryChangesSeenRequest{
		SellerID: sellerID, Sequence: 1}); err != nil {
		t.Fatalf("okundu yazılamadı: %v", err)
	}
	again, err := s.change.Handle(ctx, &query.ListCategoryChangesRequest{
		SellerID: sellerID})
	if err != nil {
		t.Fatalf("değişiklikler alınamadı: %v", err)
	}
	if len(again.Changes) != 0 {
		t.Fatalf("okunan sınır geriye gitti: %#v", again.Changes)
	}
}

// 13.4 ── Kaynak kapalıyken akıllı modda ürün kaydedilemiyor.
func TestEndToEndProductRejectedWhenSourceDown(t *testing.T) {
	s := setupCategoryScenario(t)
	ctx := context.Background()
	s.writeTree(t)

	if _, err := s.writeSource.Handle(ctx, &command.SetCategorySourceRequest{
		SellerID: sellerID, Mode: "smart"}); err != nil {
		t.Fatalf("akıllı moda geçilemedi: %v", err)
	}

	// Ağacı okunamayan ayrı bir handler: komut ve ürün deposu gerçeğin
	// kendisi, yalnız ağaç deposu cevap vermiyor.
	closed := closedTree{}
	items := postgres.NewItemRepo(s.pool.Pool)
	ids := categoryIDGenerator{pool: s.pool}
	createProductClosed := command.NewCreateProductHandler(s.products, items,
		s.categories, s.settings, closed, nil, ids)

	categoryResponse, err := s.createItem.Handle(ctx, &command.CreateItemRequest{
		SellerID: sellerID, Name: "Poşet", StockCode: "POSET-1",
		UnitID: s.quantity, ItemType: string(domain.TypeResaleGood),
	})
	if err != nil {
		t.Fatalf("kalem açılamadı: %v", err)
	}

	_, err = createProductClosed.Handle(ctx, withProductDefaults(command.CreateProductRequest{
		SellerID: sellerID, Title: "Çöp Poşeti 10'lu",
		SourceCategoryMarketplace: "trendyol",
		SourceCategoryExternalID:  "411",
		Variants: []command.ProductVariantInput{{
			Items: []command.ProductItemInput{
				{ItemID: categoryResponse.ID, Quantity: "1"}},
		}},
	}))
	if err == nil {
		t.Fatal("kaynak kapalıyken ürün kaydedildi")
	}
	// SEBEBİ YAZILI: "kaydedilemedi" tek başına kullanıcıya ne yapacağını
	// söylemiyor.
	if !strings.Contains(err.Error(), "ulaş") {
		t.Fatalf("hata sebebi söylemiyor: %v", err)
	}

	// KATEGORİSİZ ÜRÜN DE YAZILMIYOR: yarım kayıt bırakmak, kategorisi
	// olmayan ürünün sessizce listede durması demek.
	var quantity int
	if err := s.pool.Pool.QueryRow(ctx,
		`SELECT count(*) FROM catalog.products WHERE seller_id = $1`,
		sellerID).Scan(&quantity); err != nil {
		t.Fatalf("ürün sayısı okunamadı: %v", err)
	}
	if quantity != 0 {
		t.Fatalf("reddedilen kayıt veritabanına yazıldı: %d ürün", quantity)
	}
}

// KOŞULLU EŞLEŞME UÇTAN UCA (ADR-0046).
//
// Gerçek veritabanı, gerçek depo, gerçek yükleme handler'ı ve gerçek seviye
// sorgusu. Koşullu satırlar yazılıyor, okunuyor ve çözüm kuralı
// uygulanıyor.
func TestConditionalMappingEndToEnd(t *testing.T) {
	s := setupCategoryScenario(t)
	ctx := context.Background()
	s.writeTree(t)

	if _, err := s.writeSource.Handle(ctx,
		&command.SetCategorySourceRequest{
			SellerID: sellerID, Mode: string(domain.SourceSmart),
		}); err != nil {
		t.Fatalf("kaynak ayarlanamadı: %v", err)
	}

	// Dosyadan okunuyor: biçim çözümlemesi de gerçek kodla sınanıyor.
	const data = "source_marketplace,source_external_id,target_marketplace," +
		"target_external_id,target_name,target_path," +
		"attribute_id,attribute_name,attribute_value_id," +
		"attribute_value_name,status\n" +
		"trendyol,411,hepsiburada,varsayilan,Çöp Poşeti,Ev > Çöp,0,,0,,resolved\n" +
		"trendyol,411,hepsiburada,kucuk,Küçük Çöp Poşeti,Ev > Küçük,91,Boyut,7,Küçük,resolved\n" +
		"trendyol,411,hepsiburada,,,,91,Boyut,9,Devasa,unavailable\n" +
		"trendyol,412,hepsiburada,1301,Sünger,Ev > Sünger,0,,0,,resolved\n"
	mappings, err := seed.ReadCategoryMappings(strings.NewReader(data))
	if err != nil {
		t.Fatalf("eşleşme dosyası okunamadı: %v", err)
	}

	const noteData = "source_marketplace,source_external_id,note\n" +
		"trendyol,412,Hedef pazaryeri süngeri malzemeye göre bölüyor.\n"
	notes, err := seed.ReadCategoryNotes(strings.NewReader(noteData))
	if err != nil {
		t.Fatalf("uyarı dosyası okunamadı: %v", err)
	}

	imported, err := s.writeMapping.Handle(ctx,
		&command.ImportCategoryMappingsRequest{Mappings: mappings, Notes: notes})
	if err != nil {
		t.Fatalf("yükleme: %v", err)
	}
	if imported.Total != 4 {
		t.Fatalf("dört eşleşme bekleniyordu, %d var", imported.Total)
	}
	if imported.NotesTotal != 1 {
		t.Fatalf("bir uyarı bekleniyordu, %d var", imported.NotesTotal)
	}

	level, err := s.level.Handle(ctx, &query.ListCategoryTreeRequest{
		SellerID: sellerID, ParentExternalID: "40",
	})
	if err != nil {
		t.Fatalf("seviye okunamadı: %v", err)
	}
	if len(level.Categories) != 2 {
		t.Fatalf("iki uç bekleniyordu: %#v", level.Categories)
	}

	byCategory := map[string]map[string]application.CategoryMatchView{}
	for _, c := range level.Categories {
		byCategory[c.ExternalID] = map[string]application.CategoryMatchView{}
		for _, m := range c.Matches {
			byCategory[c.ExternalID][m.Marketplace] = m
		}
	}

	// 411 KOŞULLU: öznitelik değeri verilmediği için varsayılan dönüyor ve
	// hangi özniteliğin beklendiği yazılıyor.
	conditional := byCategory["411"]["hepsiburada"]
	if conditional.Status != string(domain.MappingDefault) {
		t.Fatalf("koşullu kategori varsayılan işaretlenmedi: %s",
			conditional.Status)
	}
	if conditional.ExternalID != "varsayilan" {
		t.Fatalf("varsayılan hedef dönmedi: %#v", conditional)
	}
	if conditional.RequiredAttribute != "Boyut" {
		t.Fatalf("beklenen öznitelik yazılmadı: %q",
			conditional.RequiredAttribute)
	}

	// 412 KOŞULSUZ: cevap kesin, ama uyarısı var ve uyarı geliyor.
	plain := byCategory["412"]["hepsiburada"]
	if plain.Status != string(domain.MappingResolved) {
		t.Fatalf("koşulsuz kategori kesin değil: %s", plain.Status)
	}
	if plain.Note == "" {
		t.Fatalf("uyarı satıra iliştirilmedi: %#v", plain)
	}

	// n11 BAĞLI ama hiç satırı yok: unmapped, "karşılığı yok"tan ayrı.
	if got := byCategory["411"]["n11"].Status; got != string(domain.MappingUnmapped) {
		t.Fatalf("satırsız pazaryeri unmapped değil: %s", got)
	}

	// DEĞER BİLİNDİĞİNDE koşullu satır kazanıyor; depodan okunan satırlar
	// üzerinde domain kuralı çalışıyor.
	rows, err := s.mappings.For(ctx, "trendyol", "411")
	if err != nil {
		t.Fatalf("eşleşme okunamadı: %v", err)
	}
	resolved, err := domain.ResolveCategoryMappings([]string{"hepsiburada"},
		rows, map[int64]int64{91: 7}, "")
	if err != nil {
		t.Fatalf("çözüm: %v", err)
	}
	if resolved[0].ExternalID != "kucuk" {
		t.Fatalf("değere uyan satır kazanmadı: %#v", resolved[0])
	}

	// KARŞILIĞI OLMAYAN DEĞER: hedef boş, durum unavailable.
	resolved, err = domain.ResolveCategoryMappings([]string{"hepsiburada"},
		rows, map[int64]int64{91: 9}, "")
	if err != nil {
		t.Fatalf("çözüm: %v", err)
	}
	if resolved[0].Status != domain.MappingUnavailable {
		t.Fatalf("karşılığı olmayan değer: %s", resolved[0].Status)
	}
	if resolved[0].Matched {
		t.Fatalf("hedefsiz satır eşleşmiş sayıldı")
	}

	// KAYNAĞIN SUNMADIĞI DEĞER hata veriyor; varsayılana düşülmüyor.
	if _, err := domain.ResolveCategoryMappings([]string{"hepsiburada"},
		rows, map[int64]int64{91: 999}, ""); err == nil {
		t.Fatalf("sunulmayan değer kabul edildi")
	}
}

// KOŞULLU KATEGORİ SEÇİLEN ÜRÜN REDDEDİLMİYOR (ADR-0046 §5).
//
// Öznitelik değeri girilmemiş olsa bile ürün kaydediliyor: üründe saklanan
// şey kategori kimliği, çözülmüş hedef değil.
func TestProductWithConditionalCategoryIsAccepted(t *testing.T) {
	s := setupCategoryScenario(t)
	ctx := context.Background()
	s.writeTree(t)

	if _, err := s.writeSource.Handle(ctx,
		&command.SetCategorySourceRequest{
			SellerID: sellerID, Mode: string(domain.SourceSmart),
		}); err != nil {
		t.Fatalf("kaynak ayarlanamadı: %v", err)
	}

	rows := []domain.CategoryMapping{
		{SourceMarketplace: "trendyol", SourceExternalID: "411",
			TargetMarketplace: "hepsiburada",
			AttributeID:       91, AttributeName: "Boyut",
			AttributeValueID: 7, AttributeValueName: "Küçük",
			Status:           domain.MappingResolved,
			TargetExternalID: "kucuk", TargetName: "Küçük",
			TargetPath: "Ev > Küçük"},
	}
	if _, err := s.writeMapping.Handle(ctx,
		&command.ImportCategoryMappingsRequest{Mappings: rows}); err != nil {
		t.Fatalf("yükleme: %v", err)
	}

	// Ürün en az bir kaleme bağlanmak zorunda (ADR-0043); bu testin sorusu
	// kategori, o yüzden kalem en kısa yoldan açılıyor.
	item, err := s.createItem.Handle(ctx, &command.CreateItemRequest{
		SellerID: sellerID, Name: "Koşullu kalem", StockCode: "KOS-1",
		UnitID: s.quantity, ItemType: string(domain.TypeResaleGood),
	})
	if err != nil {
		t.Fatalf("kalem açılamadı: %v", err)
	}

	created, err := s.createProduct.Handle(ctx, withProductDefaults(command.CreateProductRequest{
		SellerID:                  sellerID,
		Title:                     "Koşullu kategorili ürün",
		SourceCategoryMarketplace: "trendyol",
		SourceCategoryExternalID:  "411",
		Variants: []command.ProductVariantInput{{
			Items: []command.ProductItemInput{
				{ItemID: item.ID, Quantity: "1"}},
		}},
	}))
	if err != nil {
		t.Fatalf("koşullu kategorili ürün reddedildi: %v", err)
	}
	// KATEGORİ OKUMADAN DOĞRULANIYOR: yaratma yanıtı kategori alanlarını
	// taşımıyor, kaydın gerçekten yazıldığını okuma sorgusu söylüyor.
	saved, err := s.readProduct.Handle(ctx, &query.GetProductRequest{
		ProductID: created.ID, SellerID: sellerID})
	if err != nil {
		t.Fatalf("ürün okunamadı: %v", err)
	}
	if saved.SourceCategoryExternalID != "411" {
		t.Fatalf("kategori kaydedilmedi: %#v", saved)
	}
}

// 11.5 ── HEDEF AĞAÇTAN KATEGORİ SİLİNİNCE EŞLEŞME KIRIK GÖRÜNÜYOR
// (ADR-0047 §4).
//
// Bu testin kırılması, hedef pazaryerinden kaldırılmış bir kategoriye
// hâlâ kesin eşleşme gibi bakılması demek. Hata ancak ilan açılırken,
// sebebinden günler sonra çıkardı.
//
// Aynı test §3'ü de kapsıyor: n11 ağacı HİÇ çekilmemiş ve n11 eşleşmesi
// kırık SAYILMIYOR. "Yok" ile "bilinmiyor" aynı şey değil.
func TestEndToEndDeletedTargetBecomesBroken(t *testing.T) {
	s := setupCategoryScenario(t)
	ctx := context.Background()
	s.writeTree(t)
	s.loadMappings(t)

	if _, err := s.writeSource.Handle(ctx, &command.SetCategorySourceRequest{
		SellerID: sellerID, Mode: "smart"}); err != nil {
		t.Fatalf("kaynak değiştirilemedi: %v", err)
	}

	// HEDEF AĞAÇ ÇEKİLİYOR: iki eşleşmenin de hedefi Hepsiburada
	// ağacında duruyor. n11 ağacı bilerek çekilmiyor.
	_, err := s.pool.Pool.Exec(ctx, `
		INSERT INTO catalog.marketplace_categories
			(id, marketplace, external_id, parent_external_id, name, path,
			 is_leaf)
		VALUES
			(gen_random_uuid(), 'hepsiburada', '1234', NULL, 'Çöp Poşeti',
			 'Ev & Yaşam > Çöp Poşeti', true),
			(gen_random_uuid(), 'hepsiburada', '9999', NULL, 'Sünger',
			 'Ev & Yaşam > Sünger', true)`)
	if err != nil {
		t.Fatalf("hedef ağaç yazılamadı: %v", err)
	}

	durum := func(externalID, marketplace string) string {
		t.Helper()
		leaf, err := s.level.Handle(ctx, &query.ListCategoryTreeRequest{
			SellerID: sellerID, ParentExternalID: "40"})
		if err != nil {
			t.Fatalf("uç seviye alınamadı: %v", err)
		}
		for _, c := range leaf.Categories {
			if c.ExternalID != externalID {
				continue
			}
			for _, m := range c.Matches {
				if m.Marketplace == marketplace {
					return m.Status
				}
			}
		}
		t.Fatalf("eşleşme bulunamadı: %s / %s", externalID, marketplace)
		return ""
	}

	// SİLMEDEN ÖNCE: iki eşleşme de çözülmüş.
	if got := durum("411", "hepsiburada"); got != "resolved" {
		t.Fatalf("duran hedef çözülmüş görünmedi: %s", got)
	}
	if got := durum("412", "hepsiburada"); got != "resolved" {
		t.Fatalf("duran hedef çözülmüş görünmedi: %s", got)
	}

	// HEPSİBURADA 9999'U KALDIRIYOR.
	if _, err := s.pool.Pool.Exec(ctx, `
		DELETE FROM catalog.marketplace_categories
		WHERE marketplace = 'hepsiburada' AND external_id = '9999'`); err != nil {
		t.Fatalf("hedef kategori silinemedi: %v", err)
	}

	if got := durum("412", "hepsiburada"); got != "broken" {
		t.Fatalf("silinen hedef kırık görünmedi: %s", got)
	}
	// KOMŞU EŞLEŞME ETKİLENMİYOR.
	if got := durum("411", "hepsiburada"); got != "resolved" {
		t.Fatalf("duran hedef silmeden etkilendi: %s", got)
	}

	// EŞLEŞME SİLİNMİYOR: satır tabloda duruyor, hedef kimliği korunuyor.
	var kalan string
	err = s.pool.Pool.QueryRow(ctx, `
		SELECT target_external_id FROM catalog.category_mappings
		WHERE source_external_id = '412' AND target_marketplace = 'hepsiburada'`).
		Scan(&kalan)
	if err != nil {
		t.Fatalf("kırık eşleşme tablodan silinmiş: %v", err)
	}
	if kalan != "9999" {
		t.Fatalf("kırık eşleşmenin hedefi değişti: %s", kalan)
	}

	// AĞACI HİÇ ÇEKİLMEMİŞ PAZARYERİ KIRIK SAYILMIYOR (ADR-0047 §3).
	if got := durum("411", "n11"); got != "resolved" {
		t.Fatalf("ağacı çekilmemiş pazaryeri kırık sayıldı: %s", got)
	}
}

// withProductDefaults, ürün açma isteğinin ZORUNLU alanlarını doldurur.
//
// Beş alan zorunlu: sahip, açıklama, marka, kategori ve en az bir görsel;
// ayrıca en az bir varyant. Uçtan uca testler bunları sınamıyor, o yüzden
// burada bir kez dolduruluyor.
//
// MARKA VE SAHİP GERÇEK KAYIT İSTEMİYOR: ikisi de yabancı anahtarsız
// kimlik alanı, uygulama katmanı doğruluyor.
func withProductDefaults(r command.CreateProductRequest) *command.CreateProductRequest {
	if r.OwnerPartnerID == "" {
		r.OwnerPartnerID = r.SellerID
	}
	if r.Description == "" {
		r.Description = "Deneme açıklaması"
	}
	if r.BrandID == "" {
		// MARKA GERÇEK KAYIT OLMAK ZORUNDA: yabancı anahtarı var.
		r.BrandID = scenarioBrandID
	}
	if len(r.Variants) == 0 {
		r.Variants = []command.ProductVariantInput{{}}
	}
	if len(r.Images) == 0 {
		r.Images = []command.ProductImageInput{{
			Source: "url", OriginalURL: "https://a/b.jpg",
		}}
	}
	return &r
}

// withProductUpdateDefaults, güncelleme isteğinin zorunlu alanlarını
// doldurur.
func withProductUpdateDefaults(r command.UpdateProductRequest) *command.UpdateProductRequest {
	if r.OwnerPartnerID == "" {
		r.OwnerPartnerID = r.SellerID
	}
	if r.Description == "" {
		r.Description = "Deneme açıklaması"
	}
	if r.BrandID == "" {
		// MARKA GERÇEK KAYIT OLMAK ZORUNDA: yabancı anahtarı var.
		r.BrandID = scenarioBrandID
	}
	if len(r.Variants) == 0 {
		r.Variants = []command.ProductVariantInput{{}}
	}
	if len(r.Images) == 0 {
		r.Images = []command.ProductImageInput{{
			Source: "url", OriginalURL: "https://a/b.jpg",
		}}
	}
	return &r
}

// ROL:     DRIVING ADAPTER
//          Katalog modülünün HTTP rota tablosu. Her use case'i
//          pkg/httpserver.Serve ile bir uca bağlar; tekrar eden controller
//          kodu Serve'dedir (ADR-0025, ADR-0035, ADR-0040).
// KALIP:   Adapter (GoF, yapısal)

package api

import (
	"github.com/gofiber/fiber/v2"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/application/command"
	"fullentegre/modules/catalog/internal/application/query"
	"fullentegre/pkg/httpserver"
)

// Handlers, bu modülün HTTP'ye bağlanacak use case'leri. Durum değiştirenler
// Commands, yalnız okuyanlar Queries altında (ADR-0040).
type Handlers struct {
	Commands Commands
	Queries  Queries
}

type Commands struct {
	CreateItem             *command.CreateItemHandler
	UpdateItem             *command.UpdateItemHandler
	DeleteItem             *command.DeleteItemHandler
	UpdateItemGroup        *command.UpdateItemGroupHandler
	DeleteItemGroup        *command.DeleteItemGroupHandler
	SetItemAttributes      *command.SetItemAttributesHandler
	SetComponentLines      *command.SetComponentLinesHandler
	CreateUnit             *command.CreateUnitHandler
	SeedDefaultUnits       *command.SeedDefaultUnitsHandler
	CreateBrand            *command.CreateBrandHandler
	CreateStockDocument    *command.CreateStockDocumentHandler
	ReverseStockDocument   *command.ReverseStockDocumentHandler
	ReverseMovement        *command.ReverseMovementHandler
	CreateItemMovement     *command.CreateItemMovementHandler
	CorrectMovement        *command.CorrectMovementHandler
	UpdateProductionRecord *command.UpdateProductionRecordHandler

	// ── Ürün (ADR-0043) ──
	CreateProduct *command.CreateProductHandler
	UpdateProduct *command.UpdateProductHandler
	DeleteProduct *command.DeleteProductHandler

	UploadProductImage *command.UploadProductImageHandler

	CreateProductCategory *command.CreateProductCategoryHandler
	UpdateProductCategory *command.UpdateProductCategoryHandler
	DeleteProductCategory *command.DeleteProductCategoryHandler

	// ── Kategori kaynağı (ADR-0044) ──
	SetCategorySource       *command.SetCategorySourceHandler
	MarkCategoryChangesSeen *command.MarkCategoryChangesSeenHandler

	// Aşağıdaki ikisinin ROTASI YOK ve olmaması bilinçli.
	//
	// SyncSourceCategories zamanlanmış işin çağırdığı komut; uca açılsa
	// pazaryerine istek atmayı dışarıdan tetiklemek mümkün olurdu.
	// ImportCategoryMappings eşleşme tablosunu baştan yazıyor; uca
	// açılsa o tabloyu dışarıdan değiştirmenin yolu açılırdı. İkisi de
	// modülün dışa açık metotlarından çağrılıyor.
	SyncSourceCategories   *command.SyncSourceCategoriesHandler
	ImportCategoryMappings *command.ImportCategoryMappingsHandler
}

type Queries struct {
	ListItems             *query.ListItemsHandler
	GetItem               *query.GetItemHandler
	ListComponentChildren *query.ListComponentChildrenHandler
	ListComponentBases    *query.ListComponentBasesHandler
	GetRepresentativeUse  *query.GetRepresentativeUseHandler
	SearchItems           *query.SearchItemsHandler
	ListRootNames         *query.ListRootNamesHandler
	ListItemGroups        *query.ListItemGroupsHandler
	ListFormulaSources    *query.ListFormulaSourcesHandler
	ListItemTree          *query.ListItemTreeHandler
	GetItemGroup          *query.GetItemGroupHandler
	ListStockDocuments    *query.ListStockDocumentsHandler
	GetStockDocument      *query.GetStockDocumentHandler
	ListItemMovements     *query.ListItemMovementsHandler
	GetMovement           *query.GetMovementHandler
	ListProductionReport  *query.ListProductionReportHandler
	ListSupplyReport      *query.ListSupplyReportHandler
	ListProductionRecords *query.ListProductionRecordsHandler
	GetProductionRecord   *query.GetProductionRecordHandler
	ListUnits             *query.ListUnitsHandler
	ListBrands            *query.ListBrandsHandler
	ListSuppliers         *query.ListSuppliersHandler
	ListSellers           *query.ListSellersHandler

	// ── Ürün (ADR-0043) ──
	ListProducts          *query.ListProductsHandler
	GetProduct            *query.GetProductHandler
	ListProductCategories *query.ListProductCategoriesHandler

	// ── Kategori kaynağı (ADR-0044) ──
	GetCategorySource   *query.GetCategorySourceHandler
	ListCategoryTree    *query.ListCategoryTreeHandler
	SearchCategories    *query.SearchCategoryTreeHandler
	ListCategoryChanges *query.ListCategoryChangesHandler

	// MarketplaceCategoryReport, pazaryeri kategori bildirimi penceresi.
	MarketplaceCategoryReport *query.ListMarketplaceCategoryReportHandler
}

// Register, katalog uçlarını /api/v1 grubuna kaydeder.
//
// SIRA ÖNEMLİ: sabit yollar (/search, /units, /brands, /suppliers)
// parametreli yoldan (/items/:id) ÖNCE kaydediliyor; yoksa Fiber "search"
// kelimesini kalem kimliği sanar. Aynı hata order modülünde de not edilmiş.
func Register(router fiber.Router, h Handlers) {
	g := router.Group("/catalog")

	// ── Sabit yollar: listeden seçilen kayıtlar ──
	//
	// Üçü de aynı kalıpta: kalem formunda listeden seçiliyor, listede yoksa
	// yerinde ekleniyor. Tedarikçi listesi Katalog şemasından değil
	// İş ortakları'ndan geliyor (ADR-0012).
	g.Get("/units", httpserver.Serve[query.ListUnitsRequest,
		application.NamedRecordList](h.Queries.ListUnits, fiber.StatusOK))
	g.Post("/units", httpserver.Serve[command.CreateUnitRequest,
		application.NamedRecord](h.Commands.CreateUnit, fiber.StatusCreated))

	// Varsayılan birimler. Birim listesi boşken kalem kaydedilemiyor; bu uç
	// listeyi hazırlıyor ve TÜM birimleri geri veriyor. Tekrar çağrılabilir:
	// var olan birim atlanıyor, ikinci kopyası açılmıyor.
	g.Post("/units/defaults", httpserver.Serve[command.SeedDefaultUnitsRequest,
		application.NamedRecordList](h.Commands.SeedDefaultUnits, fiber.StatusOK))

	g.Get("/brands", httpserver.Serve[query.ListBrandsRequest,
		application.NamedRecordList](h.Queries.ListBrands, fiber.StatusOK))
	g.Post("/brands", httpserver.Serve[command.CreateBrandRequest,
		application.NamedRecord](h.Commands.CreateBrand, fiber.StatusCreated))

	g.Get("/suppliers", httpserver.Serve[query.ListSuppliersRequest,
		application.NamedRecordList](h.Queries.ListSuppliers, fiber.StatusOK))

	// Satıcı listesi: kalem bir satıcıya ait ve ekran işe bu listeyle
	// başlıyor. Sipariş modülünün ucu kullanılamıyor — o uç
	// panel.siparisler izninin arkasında ve yalnız pazaryeri bağlantısı
	// olan satıcıları veriyor.
	g.Get("/sellers", httpserver.Serve[query.ListSellersRequest,
		application.NamedRecordList](h.Queries.ListSellers, fiber.StatusOK))

	// ── Kalem arama ──
	//
	// Listeden ayrı bir uç: reçete ve fiş satırının arama kutusunu besliyor
	// ve sabit bir üst sınırla çalışıyor. Liste ucuyla birleştirilse arama
	// kutusu sayfalama parametreleri taşımak zorunda kalırdı.
	g.Get("/items/search", httpserver.Serve[query.SearchItemsRequest,
		application.ItemListResponse](h.Queries.SearchItems, fiber.StatusOK))

	// Ana kalem ADLARI. "/items/:id" ile çakışmasın diye ondan ÖNCE
	// kaydediliyor: fiber rotaları kayıt sırasına göre eşleştiriyor ve
	// "root-names" aksi hâlde kimlik sanılırdı.
	g.Get("/items/root-names", httpserver.Serve[query.ListRootNamesRequest,
		application.RootNameList](h.Queries.ListRootNames, fiber.StatusOK))

	// Ana Kalemler sayfası: kategoriler, kalem sayıları ve toplamlar.
	g.Get("/item-groups", httpserver.Serve[query.ListItemGroupsRequest,
		application.ItemGroupList](h.Queries.ListItemGroups, fiber.StatusOK))

	// Ana kalem düzeltme sayfası: kategorinin adı, türü ve altındaki
	// kalemler. Tür kategorinin kendi alanı değil — altındakilerin ortak
	// türü; değiştirmek hepsini birden değiştiriyor.
	g.Get("/item-groups/:id", httpserver.Serve[query.GetItemGroupRequest,
		application.ItemGroupDetail](h.Queries.GetItemGroup, fiber.StatusOK))
	g.Put("/item-groups/:id", httpserver.Serve[command.UpdateItemGroupRequest,
		application.NamedRecord](h.Commands.UpdateItemGroup, fiber.StatusOK))
	g.Delete("/item-groups/:id", httpserver.Serve[command.DeleteItemGroupRequest,
		application.DeletedCount](h.Commands.DeleteItemGroup, fiber.StatusOK))

	// Bileşen seçicisi: ana kalem → asıl kalem ağacı. Reçeteye kategori
	// de yazılabiliyor; düz kalem listesinde kategori seçilemiyordu.
	g.Get("/item-tree", httpserver.Serve[query.ListItemTreeRequest,
		application.ItemTreeList](h.Queries.ListItemTree, fiber.StatusOK))

	// Formül değer seçicisi: ana kalem → asıl kalem → değer ağacı.
	// Kalem özelliği formülü başka kalemlerin değerlerini çağırabiliyor ve
	// kullanıcı seçtiği değerin o anki sayısını görmek zorunda.
	g.Get("/formula-sources", httpserver.Serve[query.ListFormulaSourcesRequest,
		application.FormulaSourceList](h.Queries.ListFormulaSources, fiber.StatusOK))

	// ── Kalem ──
	g.Get("/items", httpserver.Serve[query.ListItemsRequest,
		application.ItemListResponse](h.Queries.ListItems, fiber.StatusOK))
	g.Post("/items", httpserver.Serve[command.CreateItemRequest,
		application.ItemWithBalance](h.Commands.CreateItem, fiber.StatusCreated))

	g.Get("/items/:id", httpserver.Serve[query.GetItemRequest,
		application.ItemDetail](h.Queries.GetItem, fiber.StatusOK))
	g.Put("/items/:id", httpserver.Serve[command.UpdateItemRequest,
		application.ItemWithBalance](h.Commands.UpdateItem, fiber.StatusOK))

	// Kalem silme GERÇEKTEN siliyor ve bu ters fişle çelişmiyor: ters fiş
	// HAREKETİ geri alıyor, hareket silinmiyor. Burada silinen kalemin ise
	// hiç hareketi yok — handler hareketi olan kalemi reddediyor. Stok
	// defterinden hiçbir satır kaybolmuyor (ADR-0041).
	g.Delete("/items/:id", httpserver.Serve[command.DeleteItemRequest,
		application.Empty](h.Commands.DeleteItem, fiber.StatusNoContent))

	g.Put("/items/:id/attributes", httpserver.Serve[command.SetItemAttributesRequest,
		application.AttributeList](h.Commands.SetItemAttributes, fiber.StatusOK))

	// Reçete: yazma bütün kümeyi değiştiriyor, okuma TEK SEVİYE veriyor.
	// Ağaç kapalı geldiği için her açılış ayrı bir istek.
	g.Put("/items/:id/components", httpserver.Serve[command.SetComponentLinesRequest,
		application.ComponentLineList](h.Commands.SetComponentLines, fiber.StatusOK))
	g.Get("/items/:id/components", httpserver.Serve[query.ListComponentChildrenRequest,
		application.ComponentLineList](h.Queries.ListComponentChildren, fiber.StatusOK))

	// Bir bileşenin hangi ölçüden düşebileceği. Kalem ya da ana kalem
	// için soruluyor; seçenekler o kaydın kendi verisinden çıkıyor.
	g.Get("/component-bases", httpserver.Serve[query.ListComponentBasesRequest,
		application.ComponentBasisList](h.Queries.ListComponentBases, fiber.StatusOK))

	// Kalemin ÜRETİMLERDE temsilen tükettiği miktar. Hiçbir şey yazmıyor:
	// stok sipariş geldikçe düşüyor.
	g.Get("/items/:id/representative-use",
		httpserver.Serve[query.GetRepresentativeUseRequest,
			application.RepresentativeUseResponse](h.Queries.GetRepresentativeUse, fiber.StatusOK))

	// Kalemin hareket ve tedarikçi geçmişi.
	g.Get("/items/:id/movements", httpserver.Serve[query.ListItemMovementsRequest,
		application.MovementListResponse](h.Queries.ListItemMovements, fiber.StatusOK))

	// TEK KALEMLİK stok hareketi: kalem listesindeki satırdan açılan
	// ekranın ucu. Toplu fiş ucunun yerine geçmiyor, onun üstünde duruyor —
	// tek satırlık bir fiş kurup aynı yola veriyor.
	//
	// Yanıt fiş ucuyla AYNI tipte: eksiye düşme onayı burada da sorulmak
	// zorunda ve ekran aynı cevabı okuyor.
	g.Post("/items/:id/movements", httpserver.Serve[command.CreateItemMovementRequest,
		application.DocumentSaveResult](h.Commands.CreateItemMovement, fiber.StatusCreated))

	// ── Fiş ──
	//
	// POST'un yanıtı iki sonuç birden taşıyor: kayıt yazıldı ya da eksiye
	// düşme onayı bekleniyor. Onay bekleyen yanıt da 201 dönüyor çünkü
	// istek geçerli; eksik olan kullanıcının onayı, verinin kendisi değil.
	g.Get("/documents", httpserver.Serve[query.ListStockDocumentsRequest,
		application.DocumentListResponse](h.Queries.ListStockDocuments, fiber.StatusOK))
	g.Post("/documents", httpserver.Serve[command.CreateStockDocumentRequest,
		application.DocumentSaveResult](h.Commands.CreateStockDocument, fiber.StatusCreated))

	g.Get("/documents/:id", httpserver.Serve[query.GetStockDocumentRequest,
		application.DocumentDetail](h.Queries.GetStockDocument, fiber.StatusOK))

	// Ters fiş ve ters hareket POST: ikisi de YENİ kayıt yazıyor. DELETE
	// olmamalarının sebebi bu — hiçbir şey silinmiyor (ADR-0041).
	g.Post("/documents/:id/reverse", httpserver.Serve[command.ReverseStockDocumentRequest,
		application.DocumentSaveResult](h.Commands.ReverseStockDocument, fiber.StatusCreated))
	g.Post("/movements/:id/reverse", httpserver.Serve[command.ReverseMovementRequest,
		application.MovementView](h.Commands.ReverseMovement, fiber.StatusCreated))

	// Hareket detayı: defterdeki satırın dondurulmuş alanları ve kalemin
	// güncel hâli.
	g.Get("/movements/:id", httpserver.Serve[query.GetMovementRequest,
		application.MovementDetail](h.Queries.GetMovement, fiber.StatusOK))

	// DÜZELTME de POST: ters hareketi ve yeni doğrusunu YAZIYOR. PUT
	// olmamasının sebebi bu — var olan satır değişmiyor, iki yeni satır
	// doğuyor (ADR-0041).
	g.Post("/movements/:id/correct", httpserver.Serve[command.CorrectMovementRequest,
		application.MovementListResponse](h.Commands.CorrectMovement, fiber.StatusCreated))

	// ── Üretim kaydı ──
	//
	// YALNIZ OKUMA. Üretim kaydının kendi yazma ucu yok: reçetesi olan
	// kaleme mal girişi yapılınca fişin içinden doğuyor ve fiş ters fişle
	// kapatılınca birlikte geri alınıyor. İptal ucu da bu yüzden yok.
	g.Get("/production", httpserver.Serve[query.ListProductionRecordsRequest,
		application.ProductionListResponse](h.Queries.ListProductionRecords, fiber.StatusOK))

	g.Get("/production/:id", httpserver.Serve[query.GetProductionRecordRequest,
		application.ProductionDetail](h.Queries.GetProductionRecord, fiber.StatusOK))

	// Üretim kaydının MALİYETİ düzeltilebiliyor; miktarı değil.
	//
	// Miktar defterdeki hareketin konusu ve düzeltmesi ters kayıtla
	// yapılıyor. Maliyet yalnız para: hiçbir bakiyeye dokunmuyor.
	g.Put("/production/:id", httpserver.Serve[command.UpdateProductionRecordRequest,
		application.Empty](h.Commands.UpdateProductionRecord, fiber.StatusOK))

	// ── Raporlar ──
	//
	// İkisi AYRI uç: "ne ürettik" ile "ne aldık" ayrı sorular ve ayrı
	// kolonlar istiyorlar. Tek uca süzgeç koymak ikisinin de kolonlarını
	// ötekine taşımak olurdu.
	//
	// SABİT YOLLAR, parametreli /production/:id'den SONRA geliyor ama
	// çakışmıyorlar: önekleri farklı.
	g.Get("/reports/production", httpserver.Serve[query.ListProductionReportRequest,
		application.ProductionReportResponse](h.Queries.ListProductionReport, fiber.StatusOK))
	g.Get("/reports/supply", httpserver.Serve[query.ListSupplyReportRequest,
		application.SupplyReportResponse](h.Queries.ListSupplyReport, fiber.StatusOK))

	// ── Ürün kategorileri (ADR-0043) ──
	//
	// ANA KALEMDEN AYRI UÇLAR: /item-groups depodaki kalemleri gruplar,
	// bu ağaç sattığımız ürünleri sınıflar. İkisi karışmasın diye
	// önekleri de ayrı.
	g.Get("/product-categories", httpserver.Serve[query.ListProductCategoriesRequest,
		application.ProductCategoryList](h.Queries.ListProductCategories, fiber.StatusOK))
	g.Post("/product-categories", httpserver.Serve[command.CreateProductCategoryRequest,
		application.ProductCategoryView](h.Commands.CreateProductCategory, fiber.StatusCreated))
	g.Put("/product-categories/:id", httpserver.Serve[command.UpdateProductCategoryRequest,
		application.ProductCategoryView](h.Commands.UpdateProductCategory, fiber.StatusOK))
	g.Delete("/product-categories/:id", httpserver.Serve[command.DeleteProductCategoryRequest,
		command.DeleteProductCategoryResponse](h.Commands.DeleteProductCategory, fiber.StatusOK))

	// ── Ürünler ──
	g.Get("/products", httpserver.Serve[query.ListProductsRequest,
		application.ProductListResponse](h.Queries.ListProducts, fiber.StatusOK))
	g.Post("/products", httpserver.Serve[command.CreateProductRequest,
		application.ProductRowView](h.Commands.CreateProduct, fiber.StatusCreated))
	g.Get("/products/:id", httpserver.Serve[query.GetProductRequest,
		application.ProductRowView](h.Queries.GetProduct, fiber.StatusOK))
	g.Put("/products/:id", httpserver.Serve[command.UpdateProductRequest,
		application.ProductRowView](h.Commands.UpdateProduct, fiber.StatusOK))
	g.Delete("/products/:id", httpserver.Serve[command.DeleteProductRequest,
		application.Empty](h.Commands.DeleteProduct, fiber.StatusNoContent))

	// Görsel yükleme.
	g.Post("/product-images", httpserver.Serve[command.UploadProductImageRequest,
		application.ProductImageView](h.Commands.UploadProductImage,
		fiber.StatusCreated))

	// ── Kategori kaynağı (ADR-0044) ──
	//
	// SIRA ÖNEMLİ: sabit yollar (/search, /changes) parametreli yoldan
	// önce; Fiber yoksa "search" kelimesini kategori kimliği sanar.
	//
	// AĞACIN KENDİSİ /product-categories'ten AYRI UÇTA: orası sistem
	// ağacının ekle/düzelt/sil uçları, burası aktif kaynağın seviye
	// seviye gezilen hâli. İkisi tek uca sığdırılsa akıllı modda
	// anlamsız alanlar dönerdi.
	g.Get("/category-source", httpserver.Serve[query.GetCategorySourceRequest,
		application.CategorySourceSettings](h.Queries.GetCategorySource, fiber.StatusOK))
	g.Put("/category-source", httpserver.Serve[command.SetCategorySourceRequest,
		application.CategorySourceSettings](h.Commands.SetCategorySource, fiber.StatusOK))

	g.Get("/category-tree/search", httpserver.Serve[query.SearchCategoryTreeRequest,
		application.CategoryLevelResponse](h.Queries.SearchCategories, fiber.StatusOK))
	g.Get("/category-tree/changes", httpserver.Serve[query.ListCategoryChangesRequest,
		application.CategoryChangeListResponse](h.Queries.ListCategoryChanges, fiber.StatusOK))
	// PAZARYERİ BİLDİRİMİ: şeritten ayrı bir uç. Şerit yalnız GÖRÜLMEMİŞ
	// değişikliği, bu uç her pazaryerinde NE OLDUĞUNU gösteriyor
	// (ADR-0047 §5).
	g.Get("/category-tree/marketplace-report",
		httpserver.Serve[query.ListMarketplaceCategoryReportRequest,
			application.MarketplaceCategoryReportResponse](
			h.Queries.MarketplaceCategoryReport, fiber.StatusOK))
	g.Post("/category-tree/changes/seen",
		httpserver.Serve[command.MarkCategoryChangesSeenRequest,
			application.CategorySourceSettings](h.Commands.MarkCategoryChangesSeen,
			fiber.StatusOK))
	g.Get("/category-tree", httpserver.Serve[query.ListCategoryTreeRequest,
		application.CategoryLevelResponse](h.Queries.ListCategoryTree, fiber.StatusOK))
}

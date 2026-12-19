// ROL:     COMPOSITION
//          Katalog modülünün dışa açık tek yüzü (ADR-0004). Depolar,
//          gateway ve use case handler'ları burada kurulur; rotalar api/
//          katmanına bağlanır. main.go yalnız bu paketi import eder,
//          internal/ paketlerini görmez.
// KALIP:   Facade (GoF, yapısal)

package catalog

import (
	"context"
	"embed"
	"fmt"
	"io"
	"io/fs"
	"sort"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"fullentegre/modules/account"
	"fullentegre/modules/catalog/internal/api"
	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/application/command"
	"fullentegre/modules/catalog/internal/application/query"
	"fullentegre/modules/catalog/internal/domain"
	"fullentegre/modules/catalog/internal/infrastructure/gateway"
	"fullentegre/modules/catalog/internal/infrastructure/image"
	"fullentegre/modules/catalog/internal/infrastructure/marketplace"
	"fullentegre/modules/catalog/internal/infrastructure/postgres"
	"fullentegre/modules/catalog/internal/infrastructure/seed"
	"fullentegre/modules/partners"
	"fullentegre/pkg/database"
	"fullentegre/pkg/httpclient"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// Migrations, modülün şema adımlarını döndürür (ADR-0017: modül başına şema).
func Migrations() database.ModuleMigrations {
	sub, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		panic("catalog: migration klasörü okunamadı: " + err.Error())
	}
	return database.ModuleMigrations{Module: "catalog", Files: sub}
}

// MigrationFile, bir şema adımının ham içeriğini döndürür.
//
// Yalnız migration testi için var: pkg/database ileri yönü koşuyor ama geri
// alma fonksiyonu sunmuyor, test de down.sql'i kendisi çalıştırmak zorunda.
// Üretim kodunda kullanılmıyor.
func MigrationFile(name string) ([]byte, error) {
	return migrationsFS.ReadFile("migrations/" + name)
}

// Deps, katalog modülünün dışarıdan aldığı bağımlılıklar.
//
// Partners ZORUNLU: tedarikçi listesi İş ortakları'ndan geliyor ve Katalog
// kendi tedarikçi tablosunu açmıyor (ADR-0012, ADR-0016).
type Deps struct {
	Pool     *pgxpool.Pool
	Partners *partners.Module

	// HTTP, pazaryerine giden isteklerin taşıyıcısı (ADR-0021).
	//
	// NİL VERİLEBİLİR: rota tablosunu kurmak dış dünyaya dokunmuyor ve
	// openapi uyum testi modülü taşıyıcısız kuruyor. Kategori ağacı
	// senkronu çağrılırsa eksiklik o aşamada söyleniyor.
	HTTP *httpclient.Client

	// Accounts, pazaryeri bağlantıları. Eşleşme çipleri yalnız satıcının
	// BAĞLI olduğu pazaryerlerini sayıyor. Nil verilebilir.
	Accounts *account.Module
}

// Module, katalog modülünün çalışma anındaki hali.
type Module struct {
	handlers api.Handlers

	// syncRuns, pazaryeri çekim kayıtlarının deposu. Takvim kararı ve
	// bildirim ekranı buna bakıyor (ADR-0047 §7).
	syncRuns application.CategorySyncRunRepository

	// products ve images, Listeleme'ye açılan ürün tarifi için duruyor
	// (ADR-0055 §2). Dışa açık yüz `listing_product.go` içinde.
	products application.ProductRepository
	images   application.ImageStore
}

// uuidGenerator, application.IDGenerator port'unu uuid kütüphanesiyle
// karşılar.
//
// Ayrı bir tip var çünkü application katmanı üçüncü parti görmüyor
// (ADR-0005): handler'lar uuid.NewString()'i doğrudan çağırsa bağımlılık
// yönü kırılırdı.
type uuidGenerator struct{}

func (uuidGenerator) NewID() string { return uuid.NewString() }

// systemClock, command.Clock port'unu gerçek saatle karşılar.
//
// Ayrı bir tip var çünkü application katmanı zamanı PORT olarak
// istiyor: testler saati kendileri ilerletiyor ve dakikalarla ölçülen
// yeniden deneme aralığını beklemeden sınıyor.
type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now() }

// New, depoları, gateway'i ve her use case handler'ını kurar.
//
// Ayrım ADR-0040: veritabanına yazan command, yalnız okuyan query.
func New(d Deps) (*Module, error) {
	// Pool NIL VERİLEBİLİR ve bu bilerek böyle: rota tablosunu kurmak
	// veritabanına dokunmuyor. openapi uyum testi modülleri havuz olmadan
	// kurup rotaları sayıyor (cmd/server/openapi_test.go). İstek işleme
	// gerçek bir havuz istiyor; o aşamada eksiklik zaten hata veriyor.
	if d.Partners == nil {
		return nil, fmt.Errorf("catalog: partners modülü gerekli (tedarikçi listesi oradan geliyor)")
	}

	items := postgres.NewItemRepo(d.Pool)
	comp := postgres.NewCompositionRepo(d.Pool)
	movements := postgres.NewMovementRepo(d.Pool)
	production := postgres.NewProductionRepo(d.Pool)
	units := postgres.NewUnitRepo(d.Pool)
	brands := postgres.NewBrandRepo(d.Pool)
	suppliers := gateway.NewSupplierDirectory(d.Partners)
	sellers := gateway.NewSellerDirectory(d.Partners)
	// ÜRÜN TARAFI (ADR-0043): kalemden ayrı kayıt, aynı modülde.
	products := postgres.NewProductRepo(d.Pool)
	productCategories := postgres.NewProductCategoryRepo(d.Pool)

	// PAZARYERİ KATEGORİ AĞACI (ADR-0044, ADR-0045). Ağaç Katalog'un
	// kendi verisi: üç depo, bir de pazaryerinden çeken istemci. Ayrı bir
	// servis port'u yok — sınırı depo port'ları çiziyor.
	categorySettings := postgres.NewCategorySettingsRepo(d.Pool)
	sourceCategories := postgres.NewSourceCategoryRepo(d.Pool)
	categoryMappings := postgres.NewCategoryMappingRepo(d.Pool)
	categoryChanges := postgres.NewCategoryChangeRepo(d.Pool)

	// Kategori çekicileri. Bugün yalnız kaynak ağacın istemcisi var;
	// hedef pazaryerlerinin ağacı tutulmuyor, eşleşmeden geliyor.
	// DÖRT PAZARYERİNİN DE İSTEMCİSİ KURULUYOR (ADR-0047 §1). Trendyol
	// seçim ağacı olmaya devam ediyor; diğer üçü doğrulama ve eşleştirme
	// için çekiliyor.
	var categoryClients []application.MarketplaceCategoryClient
	if d.HTTP != nil {
		categoryClients = append(categoryClients,
			marketplace.NewCategoryClient(d.HTTP),
			marketplace.NewHepsiburadaCategoryClient(d.HTTP),
			marketplace.NewPazaramaCategoryClient(d.HTTP),
			marketplace.NewN11CategoryClient(d.HTTP))
	}

	// KİMLİK KÖPRÜSÜ yalnız Hesap modülü bağlıysa kuruluyor. Yoksa
	// kimlik isteyen pazaryerleri "bağlantı yok" diyerek atlanıyor,
	// Trendyol yine çekiliyor.
	syncRuns := postgres.NewCategorySyncRunRepo(d.Pool)

	// GÖRSEL DEPOSU: yerel disk ASIL KAYNAK, herkese açık adres tek
	// kullanımlık. Kanal bizden dosya kabul etmiyor, adres istiyor
	// (change 19, 9. karar).
	//
	// Yalnız HTTP istemcisi varken kuruluyor: adres üretimi dış servise
	// gidiyor ve istemcisiz bir kurulumda görsel yüklenemiyor.
	var imageStore application.ImageStore
	if d.HTTP != nil {
		imageStore = image.NewStore(
			image.NewLocalStore(image.DefaultRoot()),
			image.NewPublicHost(d.HTTP))
	}

	var categoryCredentials application.MarketplaceCredentials
	if d.Accounts != nil {
		categoryCredentials = gateway.NewMarketplaceCredentials(d.Accounts)
	}
	var marketplaces application.MarketplaceDirectory
	if d.Accounts != nil {
		marketplaces = gateway.NewMarketplaceDirectory(d.Accounts)
	}
	ids := uuidGenerator{}

	// Kalem sorgusu ayrı değişkende: hareket DETAYI kalemin güncel hâlini
	// bu sorgudan okuyor. Özellik, reçete ve toplam miktar hesabı iki
	// yerde durursa zamanla ayrışır.
	getItem := query.NewGetItemHandler(items, comp, movements, units, suppliers)

	// Ürün listesi ayrı değişkende: tek ürün sorgusu stok hesabını ve
	// alan çevirisini bu handler'dan okuyor.
	listProducts := query.NewListProductsHandler(products, items, movements, units)

	// Fiş kaydetme ayrı değişkende: tek kalemlik stok hareketi onu
	// çağırıyor ve böylece reçete tüketimi ile FIFO dağıtımı aynı kodda
	// kalıyor.
	createDocument := command.NewCreateStockDocumentHandler(
		items, comp, movements, units, brands, ids)

	return &Module{
		syncRuns: syncRuns,
		products: products,
		images:   imageStore,
		handlers: api.Handlers{
			Commands: api.Commands{
				CreateItem:        command.NewCreateItemHandler(items, units, ids),
				UpdateItem:        command.NewUpdateItemHandler(items, units, movements, ids),
				DeleteItem:        command.NewDeleteItemHandler(items, comp, production, products),
				UpdateItemGroup:   command.NewUpdateItemGroupHandler(items),
				DeleteItemGroup:   command.NewDeleteItemGroupHandler(items),
				SetItemAttributes: command.NewSetItemAttributesHandler(items),
				SetComponentLines: command.NewSetComponentLinesHandler(items, comp),
				CreateUnit:        command.NewCreateUnitHandler(units, ids),
				SeedDefaultUnits:  command.NewSeedDefaultUnitsHandler(units, ids),
				CreateBrand:       command.NewCreateBrandHandler(brands, ids),
				// Fiş kaydetme reçeteye BAKIYOR: reçetesi olan satır üretim
				// satırı sayılıyor ve bileşenleri düşülüyor. O yüzden
				// reçete deposu da bağlanıyor.
				CreateStockDocument:  createDocument,
				ReverseStockDocument: command.NewReverseStockDocumentHandler(movements, ids),
				ReverseMovement:      command.NewReverseMovementHandler(movements, ids),
				CreateItemMovement:   command.NewCreateItemMovementHandler(createDocument),
				CorrectMovement: command.NewCorrectMovementHandler(
					items, movements, brands, ids),
				UpdateProductionRecord: command.NewUpdateProductionRecordHandler(production),

				// ── Ürün (ADR-0043) ──
				CreateProduct: command.NewCreateProductHandler(
					products, items, productCategories, categorySettings,
					sourceCategories, imageStore, ids),
				UpdateProduct: command.NewUpdateProductHandler(
					products, items, productCategories, categorySettings,
					sourceCategories, imageStore, ids),
				UploadProductImage: command.NewUploadProductImageHandler(
					imageStore, products),

				// ── Kategori kaynağı (ADR-0044) ──
				SetCategorySource: command.NewSetCategorySourceHandler(
					categorySettings),
				MarkCategoryChangesSeen: command.NewMarkCategoryChangesSeenHandler(
					categorySettings),
				SyncSourceCategories: command.NewSyncSourceCategoriesHandler(
					sourceCategories, categoryChanges, categoryClients,
					categoryCredentials),
				ImportCategoryMappings: command.NewImportCategoryMappingsHandler(
					categoryMappings),
				DeleteProduct: command.NewDeleteProductHandler(products, imageStore),

				CreateProductCategory: command.NewCreateProductCategoryHandler(
					productCategories, ids),
				UpdateProductCategory: command.NewUpdateProductCategoryHandler(
					productCategories),
				DeleteProductCategory: command.NewDeleteProductCategoryHandler(
					productCategories),
			},
			Queries: api.Queries{
				ListItems:             query.NewListItemsHandler(items),
				GetItem:               getItem,
				ListComponentChildren: query.NewListComponentChildrenHandler(items, comp),
				ListComponentBases:    query.NewListComponentBasesHandler(items),
				GetRepresentativeUse:  query.NewGetRepresentativeUseHandler(items, production, movements, units),
				SearchItems:           query.NewSearchItemsHandler(items),
				ListRootNames:         query.NewListRootNamesHandler(items),
				ListItemGroups:        query.NewListItemGroupsHandler(items),
				ListFormulaSources:    query.NewListFormulaSourcesHandler(items),
				ListItemTree:          query.NewListItemTreeHandler(items),
				GetItemGroup:          query.NewGetItemGroupHandler(items),
				ListStockDocuments:    query.NewListStockDocumentsHandler(movements, suppliers),
				GetStockDocument:      query.NewGetStockDocumentHandler(movements, items, units, suppliers),
				ListItemMovements:     query.NewListItemMovementsHandler(items, movements, suppliers),
				GetMovement:           query.NewGetMovementHandler(movements, suppliers, getItem),
				ListProductionReport:  query.NewListProductionReportHandler(production),
				ListSupplyReport:      query.NewListSupplyReportHandler(movements, suppliers),
				ListProductionRecords: query.NewListProductionRecordsHandler(production),
				GetProductionRecord:   query.NewGetProductionRecordHandler(production, items, units, movements),
				ListUnits:             query.NewListUnitsHandler(units),
				ListBrands:            query.NewListBrandsHandler(brands),
				ListSuppliers:         query.NewListSuppliersHandler(suppliers),
				ListSellers:           query.NewListSellersHandler(sellers),

				// ── Ürün (ADR-0043) ──
				//
				// Tek ürün sorgusu LİSTE handler'ını yeniden kullanıyor:
				// stok hesabı ve alan çevirisi iki yerde yazılsa biri
				// düzeltilip öteki unutulurdu.
				ListProducts:          listProducts,
				GetProduct:            query.NewGetProductHandler(listProducts, sourceCategories),
				ListProductCategories: query.NewListProductCategoriesHandler(productCategories),

				// ── Kategori kaynağı (ADR-0044) ──
				GetCategorySource: query.NewGetCategorySourceHandler(
					categorySettings),
				ListCategoryTree: query.NewListCategoryTreeHandler(
					categorySettings, sourceCategories, categoryMappings,
					productCategories, products, marketplaces),
				SearchCategories: query.NewSearchCategoryTreeHandler(
					categorySettings, sourceCategories, productCategories,
					products),
				ListCategoryChanges: query.NewListCategoryChangesHandler(
					categorySettings, categoryChanges, products),
				MarketplaceCategoryReport: query.NewListMarketplaceCategoryReportHandler(
					categoryChanges, syncRuns, products),
			},
		},
	}, nil
}

// SyncSourceCategories, pazaryeri kategori ağacını tazeler.
//
// ROTASI YOK: zamanlanmış iş bu metodu doğrudan çağırıyor. Uca açılsa
// pazaryerine istek atmayı dışarıdan tetiklemek mümkün olurdu.
func (m *Module) SyncSourceCategories(ctx context.Context,
	marketplace string) (SyncResult, error) {

	response, err := m.handlers.Commands.SyncSourceCategories.Handle(ctx,
		&command.SyncSourceCategoriesRequest{Marketplace: marketplace})
	if err != nil {
		return SyncResult{}, err
	}
	return SyncResult{
		Marketplace:   response.Marketplace,
		CategoryCount: response.CategoryCount,
		ChangeCount:   response.ChangeCount,
		FirstRun:      response.FirstRun,
	}, nil
}

// SyncAllCategoryTrees, istemcisi kurulu BÜTÜN pazaryerlerinin ağacını
// tazeler ve her birinin sonucunu ayrı ayrı döner (ADR-0047 §6).
//
// BİRİ DÜŞERSE DİĞERLERİ DEVAM EDİYOR. Toplu başarısızlık, bir
// pazaryerinin geçici arızasında bütün ağaçların bayat kalması demek
// olurdu; oysa üç ağaç tazelenebilirken dördünü de bırakmanın karşılığı
// yok.
//
// HATA DÖNDÜRMÜYOR: her pazaryerinin sonucu listede, hatası kendi
// satırında. Tek bir hata döndürülseydi çağıran "hangisi düştü, diğerleri
// ne oldu" sorusunu cevaplayamazdı.
func (m *Module) SyncAllCategoryTrees(ctx context.Context) []SyncResult {
	marketplaces := m.handlers.Commands.SyncSourceCategories.Marketplaces()
	results := make([]SyncResult, 0, len(marketplaces))

	// SON ÇEKİM KAYITLARI TEK SORGUDA okunuyor; takvim kararı bunlara
	// bakıyor (ADR-0047 §7).
	runs := map[string]domain.CategorySyncRun{}
	if m.syncRuns != nil {
		if stored, err := m.syncRuns.All(ctx); err == nil {
			runs = stored
		}
		// OKUMA HATASI TURU DÜŞÜRMÜYOR: kayıt okunamazsa her pazaryeri
		// "hiç denenmemiş" sayılıyor ve çekiliyor. Bayat ağaçla
		// yaşamaktansa fazladan bir çekim yapmak iyi.
	}

	now := time.Now()
	for _, mp := range marketplaces {
		if !domain.IsCategorySyncDue(mp, runs[mp].LastAttemptAt, now) {
			// SIRASI GELMEYEN PAZARYERİ SONUÇ LİSTESİNE GİRMİYOR:
			// girseydi günlükte her turda "atlandı" satırı birikirdi.
			continue
		}

		result, err := m.SyncSourceCategories(ctx, mp)
		if err != nil {
			result = SyncResult{Marketplace: mp, Failure: err.Error()}
		}
		results = append(results, result)

		if m.syncRuns == nil {
			continue
		}
		run := domain.CategorySyncRun{
			Marketplace:   mp,
			LastAttemptAt: now,
			CategoryCount: result.CategoryCount,
			ChangeCount:   result.ChangeCount,
			Failure:       result.Failure,
		}
		if result.Failure == "" {
			run.LastSuccessAt = now
		}
		// KAYIT HATASI SONUCU DEĞİŞTİRMİYOR: ağaç zaten yazıldı, kayıt
		// yalnız takvim ve ekran için.
		_ = m.syncRuns.Record(ctx, run)
	}
	return results
}

// CategorySyncRuns, pazaryerlerinin son çekim kayıtlarını verir.
//
// Bildirim ekranı "en son ne zaman çekildi, sonuç neydi" sorusunu bununla
// cevaplıyor (ADR-0047 §3).
func (m *Module) CategorySyncRuns(ctx context.Context) (
	map[string]domain.CategorySyncRun, error) {

	if m.syncRuns == nil {
		return map[string]domain.CategorySyncRun{}, nil
	}
	return m.syncRuns.All(ctx)
}

// ImportCategoryMappings, eşleşme verisini okuyup tabloya yazar.
//
// BİÇİM ÇÖZÜMLEMESİ INFRASTRUCTURE'DA: dosyanın CSV olduğunu yalnız
// seed paketi biliyor, application katmanı satırları alıyor (ADR-0005).
//
// notes NIL BIRAKILABİLİR: uyarı dosyası zorunlu değil, yolu verilmezse
// uyarı okunmuyor ve eşleşme uyarısız yükleniyor (ADR-0046 §6).
func (m *Module) ImportCategoryMappings(ctx context.Context,
	r io.Reader, notes io.Reader) (ImportResult, error) {

	mappings, err := seed.ReadCategoryMappings(r)
	if err != nil {
		return ImportResult{}, err
	}

	var noteRows []domain.CategoryMappingNote
	if notes != nil {
		noteRows, err = seed.ReadCategoryNotes(notes)
		if err != nil {
			return ImportResult{}, err
		}
	}

	response, err := m.handlers.Commands.ImportCategoryMappings.Handle(ctx,
		&command.ImportCategoryMappingsRequest{
			Mappings: mappings,
			Notes:    noteRows,
		})
	if err != nil {
		return ImportResult{}, err
	}
	return ImportResult{
		Written:      response.Written,
		Total:        response.Total,
		NotesWritten: response.NotesWritten,
		NotesTotal:   response.NotesTotal,
	}, nil
}

// SyncResult, ağaç senkronunun sonucu. main.go bunu loglıyor.
type SyncResult struct {
	Marketplace   string
	CategoryCount int
	ChangeCount   int

	// Failure, çekim başarısızsa sebebi; başarılıysa boş.
	//
	// HATA METNİ SONUÇTA TAŞINIYOR çünkü ekran "bağlantı yok" ile
	// "çekilemedi"yi ayrı yazmak zorunda (ADR-0047 §3).
	Failure string

	// FirstRun true ise bu ilk çekimdi ve defter yazılmadı.
	FirstRun bool
}

// ImportResult, eşleşme yüklemesinin sonucu.
type ImportResult struct {
	Written int
	Total   int

	// Uyarılar ayrı sayılıyor: uyarı dosyası boş bırakılabiliyor ve
	// günlükte "eşleşme geldi ama uyarı gelmedi" durumunun görünmesi
	// gerekiyor.
	NotesWritten int
	NotesTotal   int
}

func (m *Module) RegisterRoutes(router fiber.Router) {
	api.Register(router, m.handlers)
}

// MigrationNames, uzantıya uyan şema adımlarının adlarını SIRALI döndürür.
//
// Yalnız migration testi için var: geri alma zincirini sondan başa koşmak
// için dosya listesi gerekiyor ve liste elle yazılırsa yeni göç eklendiğinde
// test sessizce eksik kalıyor.
func MigrationNames(extension string) ([]string, error) {
	entries, err := fs.ReadDir(migrationsFS, "migrations")
	if err != nil {
		return nil, err
	}
	var out []string
	for _, g := range entries {
		if !g.IsDir() && strings.HasSuffix(g.Name(), extension) {
			out = append(out, g.Name())
		}
	}
	sort.Strings(out)
	return out, nil
}

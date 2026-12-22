// ROL:     COMPOSITION
//          Listeleme modülünün composition root'u — dışa açık tek dosya
//          (ADR-0004, ADR-0055).
//
//          Ürünün pazaryerine gönderilmesi ve orada yaşaması bu modülün
//          işi: kanal hedefleri, kanal değerleri, aktarım şablonları,
//          öznitelik şeması, gönderim kuyruğu ve ilanın pazaryerindeki
//          durumu.
// KALIP:   Composite Root

package listing

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"

	"fullentegre/modules/account"
	"fullentegre/modules/catalog"
	"fullentegre/modules/listing/internal/api"
	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/application/command"
	"fullentegre/modules/listing/internal/application/query"
	"fullentegre/modules/listing/internal/infrastructure/channel"
	"fullentegre/modules/listing/internal/infrastructure/gateway"
	"fullentegre/modules/listing/internal/infrastructure/postgres"
	"fullentegre/modules/partners"
	"fullentegre/pkg/database"
	"fullentegre/pkg/httpclient"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// Migrations, modülün şema adımlarını döndürür (ADR-0017: modül başına
// şema).
//
// KATALOG'DAN SONRA KOŞMALI: ilk adım tabloları `catalog` şemasından
// `listing` şemasına taşıyor ve taşınacak tabloların önce var olması
// gerekiyor (ADR-0055 §4). Sıra `cmd/server/main.go` içinde kurulu.
func Migrations() database.ModuleMigrations {
	sub, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		panic("listing: migration klasörü okunamadı: " + err.Error())
	}
	return database.ModuleMigrations{Module: "listing", Files: sub}
}

// MigrationFile, bir şema adımının ham içeriğini döndürür.
//
// Yalnız migration testi için var: pkg/database ileri yönü koşuyor ama
// geri alma fonksiyonu sunmuyor, test de down.sql'i kendisi çalıştırmak
// zorunda. Üretim kodunda kullanılmıyor.
func MigrationFile(name string) ([]byte, error) {
	return migrationsFS.ReadFile("migrations/" + name)
}

// Deps, Listeleme modülünün dışarıdan aldığı bağımlılıklar.
//
// ÜÇ MODÜLÜN DIŞA AÇIK YÜZÜ: ürün Katalog'dan, kimlik bilgisi Hesap
// Bağlantıları'ndan, satıcı adı İş ortakları'ndan geliyor. Hiçbirinin
// `internal/`'ı görünmüyor; aradaki çeviriyi gateway yapıyor (ADR-0012,
// ADR-0016).
type Deps struct {
	Pool *pgxpool.Pool

	// Catalog ZORUNLU: ilanlanacak ürünün tarifi oradan geliyor ve
	// Listeleme kendi ürün tablosunu açmıyor (ADR-0055 §1).
	Catalog *catalog.Module

	// Partners, satıcı adlarının kaynağı. Nil verilebilir: ad
	// bulunamazsa ekran kimliği gösteriyor.
	Partners *partners.Module

	// HTTP, pazaryerine giden isteklerin taşıyıcısı (ADR-0021).
	//
	// NİL VERİLEBİLİR: rota tablosunu kurmak dış dünyaya dokunmuyor ve
	// openapi uyum testi modülü taşıyıcısız kuruyor. Gönderim
	// çağrılırsa eksiklik o aşamada söyleniyor.
	HTTP *httpclient.Client

	// Accounts, pazaryeri bağlantıları. Gönderim HEDEF SATICININ
	// anahtarıyla gidiyor (ADR-0048); bağlantı yoksa iş durduruluyor.
	// Nil verilebilir.
	Accounts *account.Module
}

// Module, Listeleme modülünün çalışma anındaki hali.
type Module struct {
	handlers api.Handlers

	// GÖNDERİM BORU HATTININ ARKA PLAN İŞLERİ.
	//
	// MODÜLDE DURUYOR, main.go'da değil: main.go `internal/`'ı import
	// edemiyor (ADR-0004). Takvimi main.go kuruyor, işi modül veriyor.
	dispatchProducts *command.DispatchProductsHandler
	readResults      *command.ReadDispatchResultsHandler
	reconcileListing *command.ReconcileListingsHandler

	// pullListings, pazaryerindeki ilanları çeken tur
	// (change 20 · 11.2).
	//
	// DÖRDÜNCÜ TUR VE ÖTEKİ ÜÇÜNDEN AYRI SORU: gönderici "kuyrukta iş
	// var mı", sonuç okuyan "istek işlendi mi", mutabakat "BİZDEKİ
	// ilan hangi statüde" diye soruyor. Bu tur ise "mağazada BİZDE
	// OLMAYAN ne var" diye soruyor — öteki üçü o soruyu hiç
	// soramıyor.
	pullListings *command.PullChannelListingsHandler
}

// uuidGenerator, application.IDGenerator port'unu uuid kütüphanesiyle
// karşılar.
//
// Ayrı bir tip var çünkü application katmanı üçüncü parti görmüyor
// (ADR-0005).
type uuidGenerator struct{}

func (uuidGenerator) NewID() string { return newUUID() }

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
	// veritabanına dokunmuyor. openapi uyum testi modülleri havuz
	// olmadan kurup rotaları sayıyor.
	if d.Catalog == nil {
		return nil, fmt.Errorf(
			"listing: catalog modülü gerekli (ilanlanacak ürünün tarifi " +
				"oradan geliyor)")
	}

	// ── Depolar ──
	targets := postgres.NewChannelTargetRepo(d.Pool)
	publications := postgres.NewChannelPublicationRepo(d.Pool)
	attributeValues := postgres.NewChannelAttributeValueRepo(d.Pool)
	templates := postgres.NewTransferTemplateRepo(d.Pool)
	attributes := postgres.NewChannelAttributeRepo(d.Pool)
	dispatches := postgres.NewProductDispatchRepo(d.Pool)
	unlinked := postgres.NewUnlinkedListingRepo(d.Pool)
	pullRuns := postgres.NewChannelPullRunRepo(d.Pool)
	originOverrides := postgres.NewListingOriginOverrideRepo(d.Pool)

	// ── Köprüler ──
	products := gateway.NewCatalogProducts(d.Catalog)
	variantCodes := gateway.NewCatalogVariantCodes(d.Catalog)
	productSummaries := gateway.NewCatalogProductSummaries(d.Catalog)

	var sellers application.SellerDirectory
	if d.Partners != nil {
		sellers = gateway.NewSellerDirectory(d.Partners)
	}
	// İKİ AYRI KİMLİK PORT'U, çünkü iki ayrı soru var (ADR-0055 §1):
	//
	//   - Pazaryerinin ORTAK verisi (kategori şeması, marka listesi)
	//     herkeste aynı; "bağlı olan herhangi bir hesap" yetiyor.
	//   - İLAN SATICIYA AİT (ADR-0048); gönderim hedef satıcının
	//     anahtarıyla gitmek zorunda, yoksa ürün başka bir mağazada
	//     açılıyor ve bu sessiz bir hata.
	var (
		anyCredentials     application.MarketplaceCredentials
		partnerCredentials application.PartnerMarketplaceCredentials
	)
	if d.Accounts != nil {
		anyCredentials = gateway.NewMarketplaceCredentials(d.Accounts)
		partnerCredentials =
			gateway.NewPartnerMarketplaceCredentials(d.Accounts)
	}

	// ÇEKME İŞİNİN KAPSAMI: hangi mağazalardan ilan okunacağı iki
	// modülün kesişiminden çıkıyor — hangi iş ortakları var (İş
	// ortakları) ve hangilerinin doğrulanmış bağlantısı var (Hesap
	// Bağlantıları). İkisi de yoksa çekilecek mağaza yok.
	var connections application.MarketplaceConnections
	if d.Accounts != nil && d.Partners != nil {
		connections = gateway.NewMarketplaceConnections(d.Partners,
			d.Accounts)
	}

	// ── Kanal kuralları ──
	//
	// KURALLAR HTTP İSTEMCİSİ İSTEMİYOR: dönüşüm saf hesap. Öznitelik
	// şeması, katalog sorgusu ve gönderim ise dış servise gidiyor;
	// onlar istemci varken kuruluyor.
	channelRules := []application.ChannelFieldRules{
		channel.NewTrendyolRules(),
		channel.NewHepsiburadaRules(),
		channel.NewN11Rules(),
		channel.NewPazaramaRules(),
	}

	// İZİN MATRİSLERİ DE AĞ İSTEMİYOR: tablo veri olarak duruyor
	// (ADR-0054 §3).
	listingActions := []application.ChannelListingActions{
		channel.NewTrendyolListingActions(),
		channel.NewHepsiburadaListingActions(),
		channel.NewN11ListingActions(),
		channel.NewPazaramaListingActions(),
	}

	var (
		attributeSources []application.ChannelAttributeSource
		catalogQueries   []application.ChannelCatalogQuery
		brandResolvers   []application.ChannelBrandResolver
		publishers       []application.ChannelProductPublisher
		resultReaders    []application.ChannelDispatchResultReader
		listingReaders   []application.ChannelListingReader
		listingCatalogs  []application.ChannelListingCatalog
	)
	if d.HTTP != nil {
		attributeSources = []application.ChannelAttributeSource{
			channel.NewTrendyolAttributeSource(d.HTTP),
			channel.NewHepsiburadaAttributeSource(d.HTTP),
			channel.NewN11AttributeSource(d.HTTP),
			channel.NewPazaramaAttributeSource(d.HTTP),
		}
		brandResolvers = []application.ChannelBrandResolver{
			channel.NewTrendyolBrandResolver(d.HTTP),
			channel.NewPazaramaBrandResolver(d.HTTP),
			channel.NewHepsiburadaBrandResolver(),
			channel.NewN11BrandResolver(
				channel.NewN11AttributeSource(d.HTTP)),
		}
		catalogQueries = []application.ChannelCatalogQuery{
			channel.NewTrendyolCatalogQuery(d.HTTP),
			channel.NewHepsiburadaCatalogQuery(),
			channel.NewN11CatalogQuery(),
			channel.NewPazaramaCatalogQuery(d.HTTP),
		}
		publishers = []application.ChannelProductPublisher{
			channel.NewTrendyolPublisher(d.HTTP),
			channel.NewHepsiburadaPublisher(d.HTTP),
			channel.NewN11Publisher(d.HTTP),
			channel.NewPazaramaPublisher(d.HTTP),
		}
		resultReaders = []application.ChannelDispatchResultReader{
			channel.NewTrendyolDispatchResult(d.HTTP),
			channel.NewHepsiburadaDispatchResult(d.HTTP),
			channel.NewN11DispatchResult(d.HTTP),
			channel.NewPazaramaDispatchResult(d.HTTP),
		}
		// İLAN OKUYUCULARI İKİ PORT'U BİRDEN KARŞILIYOR: aynı tip
		// hem "bizdeki şu kodun ilanı var mı" (ChannelListingReader)
		// hem "mağazada ne varsa söyle" (ChannelListingCatalog)
		// sorusunu cevaplıyor. İki ayrı tip kurulsaydı aynı taban
		// adres, aynı kimlik kontrolü ve aynı sayfa çözücü iki kez
		// yazılırdı.
		tyListing := channel.NewTrendyolListing(d.HTTP)
		hbListing := channel.NewHepsiburadaListing(d.HTTP)
		n11Listing := channel.NewN11Listing(d.HTTP)
		pzListing := channel.NewPazaramaListing(d.HTTP)

		listingReaders = []application.ChannelListingReader{
			tyListing, hbListing, n11Listing, pzListing,
		}
		listingCatalogs = []application.ChannelListingCatalog{
			tyListing, hbListing, n11Listing, pzListing,
		}
	}

	ids := uuidGenerator{}

	// ── ARKA PLAN İŞLERİ ──
	//
	// Adaptörler ya da bağlantı yoksa nil kalıyor ve takvim onları
	// çağırmıyor: taşıyıcısız bir kurulumda gönderilecek bir şey yok.
	var (
		dispatchProducts *command.DispatchProductsHandler
		readResults      *command.ReadDispatchResultsHandler
		reconcileListing *command.ReconcileListingsHandler
		pullListings     *command.PullChannelListingsHandler
	)
	if len(publishers) > 0 && partnerCredentials != nil {
		dispatchProducts = command.NewDispatchProductsHandler(
			dispatches, products, publications, targets, attributeValues,
			templates, partnerCredentials, publishers, listingReaders,
			brandResolvers, systemClock{})
		readResults = command.NewReadDispatchResultsHandler(
			dispatches, publications, partnerCredentials, resultReaders,
			systemClock{})
		reconcileListing = command.NewReconcileListingsHandler(
			publications, partnerCredentials, listingReaders,
			systemClock{})
	}

	// ÇEKME TURU AYRI KOŞULLA KURULUYOR: gönderim için yayıncı
	// yetiyor, çekme için BAĞLANTI LİSTESİ de gerekiyor — hangi
	// mağazadan okunacağı oradan çıkıyor. İş ortakları modülü
	// verilmemiş bir kurulumda çekilecek mağaza yok.
	if len(listingCatalogs) > 0 && partnerCredentials != nil &&
		connections != nil {

		pullListings = command.NewPullChannelListingsHandler(
			connections, partnerCredentials, listingCatalogs,
			publications, unlinked, pullRuns, variantCodes, ids)
	}

	// ── CANLI YENİLEME (hibrit tazeleme) ──
	//
	// Ekran açıldığında önbellekteki liste hemen görünüyor; bu komut o
	// mağazanın TEK seferlik canlı çekimini arka planda başlatıyor ve
	// durum sorgusu "güncelleniyor…" göstergesini besliyor. Zamanlayıcı
	// turu artık seyrek koşan bir güvenlik ağı (config.yaml: 8h).
	//
	// KÜME BELLEKTE VE TEK: yenileme komutu işaretliyor, durum sorgusu
	// okuyor — ikisi aynı RefreshRegistry'yi paylaşıyor.
	//
	// ÇEKİM PullOne ÜZERİNDEN: zamanlayıcı turuyla aynı tek-mağaza çekme
	// + tur kaydı mantığı. Çekme kurulamadıysa (pullListings nil) kanal
	// kümesi boş kalıyor ve her yenileme "adaptör yok" diye 404 dönüyor.
	refreshRegistry := command.NewRefreshRegistry()
	var (
		storePull       command.StorePull
		refreshChannels []string
	)
	if pullListings != nil {
		storePull = pullListings.PullOne
		for _, c := range listingCatalogs {
			refreshChannels = append(refreshChannels, c.Channel())
		}
	}
	refreshStoreListings := command.NewRefreshStoreListingsHandler(
		connections, pullRuns, refreshRegistry, refreshChannels,
		storePull, systemClock{})
	storeRefreshStatus := query.NewStoreRefreshStatusHandler(
		connections, pullRuns, refreshRegistry)

	return &Module{
		dispatchProducts: dispatchProducts,
		readResults:      readResults,
		reconcileListing: reconcileListing,
		pullListings:     pullListings,
		handlers: api.Handlers{
			Commands: api.Commands{
				SaveChannelSetup: command.NewSaveChannelSetupHandler(
					products, targets, publications, attributeValues,
					templates, attributes, channelRules, brandResolvers,
					anyCredentials, ids),
				LinkListing: command.NewLinkListingHandler(
					products, unlinked, publications, ids),
				SetListingOrigin: command.NewSetListingOriginHandler(
					originOverrides),
				RefreshStoreListings: refreshStoreListings,
				UpsertTransferTemplate: command.NewUpsertTransferTemplateHandler(
					templates, channelRules, ids),
				DeleteTransferTemplate: command.NewDeleteTransferTemplateHandler(
					templates),
			},
			Queries: api.Queries{
				GetChannelSetup: query.NewGetChannelSetupHandler(
					products, targets, publications, attributeValues),
				GetProductListings: query.NewGetProductListingsHandler(
					products, publications, dispatches, sellers,
					listingActions),
				ListListingCounts: query.NewListListingCountsHandler(
					publications),
				ListUnlinkedListings: query.NewListUnlinkedListingsHandler(
					unlinked, sellers),
				// İKİ EKRAN AYNI SINIFLANDIRMAYI PAYLAŞIYOR:
				// GetProductListings ürüne göre, ListSellerListings
				// mağazaya göre süzüyor ama kova, sebep ve izin
				// hesabı tek yerde (query/listing_status.go).
				ListSellerListings: query.NewListSellerListingsHandler(
					publications, unlinked, pullRuns, productSummaries,
					sellers, listingActions, originOverrides),
				StoreRefreshStatus: storeRefreshStatus,
				ListChannelStores: query.NewListChannelStoresHandler(
					connections, sellers, listingCatalogs),
				ListChannelAttributes: query.NewListChannelAttributesHandler(
					attributes, attributeSources, anyCredentials),
				ListChannelRules: query.NewListChannelRulesHandler(
					channelRules),
				PreviewChannelValues: query.NewChannelPreviewHandler(
					channelRules),
				CheckBarcodeCatalogs: query.NewCheckBarcodeCatalogsHandler(
					catalogQueries, anyCredentials),
				ListTransferTemplates: query.NewListTransferTemplatesHandler(
					templates, channelRules),
			},
		},
	}, nil
}

// DispatchProductsOnce, bekleyen gönderim işlerinin bir turunu koşar.
//
// İŞ MODÜLDEN GELİYOR, TAKVİM main.go'DAN: main.go `internal/`'ı import
// edemiyor (ADR-0004), modül de kendi takvimini kurmuyor — aralık
// yapılandırmada duruyor.
func (m *Module) DispatchProductsOnce(ctx context.Context) error {
	if m.dispatchProducts == nil {
		return nil
	}
	return m.dispatchProducts.Handle(ctx)
}

// ReadDispatchResultsOnce, gönderilmiş işlerin sonucunu bir tur okur.
//
// GÖNDERİCİDEN AYRI TUR (ADR-0054 §2): gönderici anahtarı alıp
// bırakıyor, bu tur anahtarı soruyor. Tek turda yapılsaydı gönderici
// cevabı beklerken kuyruğun geri kalanı dururdu.
func (m *Module) ReadDispatchResultsOnce(ctx context.Context) error {
	if m.readResults == nil {
		return nil
	}
	return m.readResults.Handle(ctx)
}

// ReconcileListingsOnce, ilanların ham statüsünü bir tur tazeler.
//
// BU TUR HİÇ BİTMİYOR: onay süreci dört pazaryerinde de belgelenmemiş
// ve ilan sonradan yayından kalkabiliyor, kilitlenebiliyor ya da kara
// listeye düşebiliyor. Haber yalnız buradan geliyor.
func (m *Module) ReconcileListingsOnce(ctx context.Context) error {
	if m.reconcileListing == nil {
		return nil
	}
	return m.reconcileListing.Handle(ctx)
}

// PullChannelListingsOnce, pazaryerindeki ilanların bir turunu çeker.
//
// MUTABAKAT TURUNDAN AYRI (change 20 · 11): mutabakat yalnız BİZDE
// ZATEN SATIRI OLAN ilanları tazeliyor. Pazaryerinde olup bizde
// karşılığı olmayan ilan ancak bu turla bulunuyor — onu bulmanın başka
// yolu yok.
//
// ARALIK MUTABAKATTAN SEYREK: mağazanın tamamı okunuyor ve bu dört
// pazaryerinde onlarca istek demek. Sık koşmak hız sınırını yiyor ve
// pazaryerinde yeni ilan açılması zaten dakikalık bir olay değil.
func (m *Module) PullChannelListingsOnce(ctx context.Context) error {
	if m.pullListings == nil {
		return nil
	}
	return m.pullListings.Handle(ctx)
}

// RegisterRoutes, modülün uçlarını API grubuna bağlar.
func (m *Module) RegisterRoutes(router fiber.Router) {
	api.RegisterRoutes(router, m.handlers)
}

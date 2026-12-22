// ROL:     DRIVING ADAPTER
//          Listeleme'nin rota tablosu. Her uç pkg/httpserver.Serve ile
//          bağlanıyor; tekrar eden controller kodu yok (ADR-0006,
//          ADR-0025).
// KALIP:   -

package api

import (
	"github.com/gofiber/fiber/v2"

	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/application/command"
	"fullentegre/modules/listing/internal/application/query"
	"fullentegre/pkg/httpserver"
)

// Handlers, modülün use case'leri. Durum değiştirenler Commands,
// yalnız okuyanlar Queries altında (ADR-0040).
type Handlers struct {
	Commands Commands
	Queries  Queries
}

// Commands, DURUM DEĞİŞTİREN use case'ler.
type Commands struct {
	// SaveChannelSetup, ürünün kanal kurulumunu yazar ve istenirse
	// gönderim işini AYNI İŞLEMDE açar.
	SaveChannelSetup *command.SaveChannelSetupHandler

	// LinkListing, bağlanmamış bir ilanı varyanta bağlar.
	LinkListing *command.LinkListingHandler

	// SetListingOrigin, bir ilanın menşesini (firma / dropshipping)
	// ELLE tanımlar. Menşe kuralının yanıldığı ilanlarda kullanıcının
	// kararını yazıyor.
	SetListingOrigin *command.SetListingOriginHandler

	// RefreshStoreListings, bir mağazanın ilanlarını ARKA PLANDA canlı
	// çeker (hibrit tazeleme). Ekran açılışta çağırıyor.
	RefreshStoreListings *command.RefreshStoreListingsHandler

	UpsertTransferTemplate *command.UpsertTransferTemplateHandler
	DeleteTransferTemplate *command.DeleteTransferTemplateHandler
}

// Queries, YALNIZ OKUYAN use case'ler.
type Queries struct {
	GetChannelSetup      *query.GetChannelSetupHandler
	GetProductListings   *query.GetProductListingsHandler
	ListListingCounts    *query.ListListingCountsHandler
	ListUnlinkedListings *query.ListUnlinkedListingsHandler

	// ListSellerListings, "Satıcı / Pazaryeri Ürünleri" ekranının
	// sorgusu: bir mağazanın ilanları, süzgeç grupları ve sayıları.
	ListSellerListings *query.ListSellerListingsHandler

	// ListChannelStores, ekranın sol kenarı ve üst şeridi: ilan
	// çekilebilen pazaryerleri ve oradaki satıcı hesapları.
	ListChannelStores *query.ListChannelStoresHandler

	// StoreRefreshStatus, canlı yenileme göstergesinin ucuz yoklama ucu.
	StoreRefreshStatus *query.StoreRefreshStatusHandler

	ListChannelAttributes *query.ListChannelAttributesHandler
	ListChannelRules      *query.ListChannelRulesHandler
	PreviewChannelValues  *query.ChannelPreviewHandler
	CheckBarcodeCatalogs  *query.CheckBarcodeCatalogsHandler
	ListTransferTemplates *query.ListTransferTemplatesHandler
}

// RegisterRoutes, Listeleme'nin uçlarını API grubuna bağlar.
//
// ÖNEK `/listing` ve bu bilerek böyle: uç adresi hangi context'in
// sorumluluğunda olduğunu söylüyor. Katalog'un altında kalsaydı sınır
// koddan görünür, adresten görünmezdi (ADR-0055).
//
// ÖNEK YENİ OLDUĞU İÇİN `cmd/server/main.go` içindeki `guards` tablosuna
// da satır eklendi — yoksa uç sessizce korumasız kalırdı (ADR-0038).
func RegisterRoutes(router fiber.Router, h Handlers) {
	g := router.Group("/listing")

	// ── Kanal kurulumu ──
	//
	// ÜRÜN KAYDINDAN AYRI UÇ: ekrandaki iki düğmeye birebir karşılık
	// geliyor. "Sadece Sisteme Ekle" Katalog'a, "Sisteme ve
	// Pazaryerlerine Ekle" ikisine gidiyor.
	g.Get("/products/:id/channels",
		httpserver.Serve[query.GetChannelSetupRequest,
			application.ChannelSetupResponse](
			h.Queries.GetChannelSetup, fiber.StatusOK))
	g.Put("/products/:id/channels",
		httpserver.Serve[command.SaveChannelSetupRequest,
			application.ChannelSetupResponse](
			h.Commands.SaveChannelSetup, fiber.StatusOK))

	// ── İlanlar ve gönderim durumu ──
	//
	// KANAL KURULUMUNDAN AYRI UÇ: kurulum bizim YAZDIĞIMIZ değerler,
	// ilan pazaryerinin DÖNDÜRDÜĞÜ durum. İkisini aynı uçtan vermek,
	// kullanıcının girdiği değerle pazaryerinin söylediği değeri aynı
	// satırda karıştırmak olurdu.
	g.Get("/products/:id/listings",
		httpserver.Serve[query.GetProductListingsRequest,
			application.ProductListingsResponse](
			h.Queries.GetProductListings, fiber.StatusOK))

	// Ürün listesindeki İLAN kolonu: ürün başına ilan sayısı ve ham
	// statü özeti.
	//
	// AYRI UÇ VE AYRI ÇAĞRI: ürün listesi Katalog'dan geliyor, sayılar
	// bu context'in tablosundan (ADR-0055 §2). Ekran önce satırları
	// çiziyor, sonra bu ucu çağırıp kolonu dolduruyor; liste sayım
	// bitene kadar beklemiyor.
	//
	// ÜRÜN KİMLİKLERİ SORGU DİZİSİNDE, yolda değil: tek çağrıda bir
	// sayfa dolusu ürün soruluyor.
	g.Get("/products/listing-counts",
		httpserver.Serve[query.ListListingCountsRequest,
			application.ListingCountsResponse](
			h.Queries.ListListingCounts, fiber.StatusOK))

	// Pazaryerinde var olan ama bizde karşılığı kurulmamış ilanlar.
	g.Get("/listings/unlinked",
		httpserver.Serve[query.ListUnlinkedListingsRequest,
			application.UnlinkedListingsResponse](
			h.Queries.ListUnlinkedListings, fiber.StatusOK))

	// ── Satıcı / Pazaryeri Ürünleri ekranı (change 20 · 11) ──
	//
	// AYRI UÇ, ÜRÜN İLANLARINDAN FARKLI SORU: `/products/:id/listings`
	// "bu ÜRÜNÜN ilanları hangileri" diye soruyor, bu uç "bu
	// MAĞAZADA ne var" diye. İkincisinin cevabında bizde karşılığı
	// OLMAYAN ilanlar da var ve ürün ekseninde onlara hiç
	// ulaşılamıyor.
	//
	// SINIFLANDIRMA İKİSİNDE DE AYNI KOD: kova, sebep ve izin hesabı
	// query/listing_status.go içinde paylaşılıyor.
	g.Get("/seller-listings",
		httpserver.Serve[query.ListSellerListingsRequest,
			application.SellerListingsPageResponse](
			h.Queries.ListSellerListings, fiber.StatusOK))

	// Ekran açıldığında TEK mağazanın ilanlarını ARKA PLANDA canlı çeker
	// (hibrit tazeleme): önbellekteki liste hemen görünüyor, sayılar
	// pazaryerinin güncel değerine bu çekimle yaklaşıyor.
	//
	// POST AMA ASENKRON: çekim bir goroutine'de başlıyor ve uç HEMEN
	// dönüyor — büyük bir mağazanın canlı okunması HTTP yazma zaman
	// aşımından uzun sürebiliyor. Yanıt yalnız "başladı / atlandı /
	// sürüyor" diyor; 202 Accepted.
	g.Post("/seller-listings/refresh",
		httpserver.Serve[command.RefreshStoreListingsRequest,
			application.StoreRefreshResponse](
			h.Commands.RefreshStoreListings, fiber.StatusAccepted))

	// Canlı yenileme göstergesinin ucuz yoklaması: masaüstü ~3 saniyede
	// bir soruyor, "güncelleniyor…" bu uçtan okunuyor.
	g.Get("/seller-listings/refresh-status",
		httpserver.Serve[query.StoreRefreshStatusRequest,
			application.StoreRefreshStatusResponse](
			h.Queries.StoreRefreshStatus, fiber.StatusOK))

	// Ekranın sol kenarı: API bağlantısı DOĞRULANMIŞ pazaryerleri ve
	// her birinde hesabı olan satıcılar.
	//
	// NEDEN HESAP MODÜLÜNÜN UCU DEĞİL: `/connections` satıcı başına
	// soruluyor ve ekranın her satıcı için ayrı çağrı atması
	// gerekirdi; üstelik o uç "bu pazaryerinin ilan okuma adaptörü
	// var mı" sorusunu cevaplayamıyor — o bilgi bu modülde.
	g.Get("/channel-stores",
		httpserver.Serve[query.ListChannelStoresRequest,
			application.ChannelStoresResponse](
			h.Queries.ListChannelStores, fiber.StatusOK))

	// Bağlanmamış ilanı varyanta bağlama.
	//
	// PUT: aynı ilan aynı varyanta iki kez bağlanırsa sonuç değişmiyor.
	g.Put("/listings/:id/link",
		httpserver.Serve[command.LinkListingRequest,
			application.Empty](h.Commands.LinkListing, fiber.StatusOK))

	// İlanın menşesini ELLE tanımlama (firma / dropshipping).
	//
	// SATIR KİMLİĞİ YOK, KODLAR GÖVDEDE: menşe kararı (kanal, barkod,
	// stok kodu) ile eşleşiyor — aynı ilan bağlanınca kimliği değişiyor
	// ama kodları değişmiyor. PUT: aynı kararı iki kez vermek sonucu
	// değiştirmiyor.
	g.Put("/seller-listings/origin",
		httpserver.Serve[command.SetListingOriginRequest,
			application.Empty](h.Commands.SetListingOrigin, fiber.StatusOK))

	// Ortak değerin pazaryeri kuralından geçmiş hâlinin ÖNİZLEMESİ.
	//
	// POST ama hiçbir şey yazmıyor: gövdeyle sorulan bir soru, sorgu
	// tarafında duruyor (ADR-0040). Ürün henüz kaydedilmemiş olabiliyor.
	g.Post("/channel-preview",
		httpserver.Serve[query.ChannelPreviewRequest,
			application.ChannelPreviewResponse](
			h.Queries.PreviewChannelValues, fiber.StatusOK))

	// Pazaryerlerinin alan kuralları. Ekranda her alanın yanındaki ⓘ
	// buradan doluyor; masaüstünde kanal adı geçen koşul yok.
	g.Get("/channel-rules",
		httpserver.Serve[query.ChannelRulesRequest,
			application.ChannelRuleListResponse](
			h.Queries.ListChannelRules, fiber.StatusOK))

	// Kanal kategorisinin öznitelik formu.
	g.Get("/channel-attributes",
		httpserver.Serve[query.ChannelAttributeFormRequest,
			application.ChannelAttributeFormResponse](
			h.Queries.ListChannelAttributes, fiber.StatusOK))

	// Barkodun pazaryeri kataloglarında aranması.
	g.Get("/barcode-catalog",
		httpserver.Serve[query.CheckBarcodeCatalogsRequest,
			application.BarcodeCatalogResponse](
			h.Queries.CheckBarcodeCatalogs, fiber.StatusOK))

	// ── Aktarım şablonları ──
	g.Get("/transfer-templates",
		httpserver.Serve[query.ListTransferTemplatesRequest,
			application.TransferTemplateListResponse](
			h.Queries.ListTransferTemplates, fiber.StatusOK))
	g.Post("/transfer-templates",
		httpserver.Serve[command.UpsertTransferTemplateRequest,
			application.TransferTemplateView](
			h.Commands.UpsertTransferTemplate, fiber.StatusCreated))
	g.Put("/transfer-templates/:id",
		httpserver.Serve[command.UpsertTransferTemplateRequest,
			application.TransferTemplateView](
			h.Commands.UpsertTransferTemplate, fiber.StatusOK))
	g.Delete("/transfer-templates/:id",
		httpserver.Serve[command.DeleteTransferTemplateRequest,
			application.Empty](
			h.Commands.DeleteTransferTemplate, fiber.StatusNoContent))
}

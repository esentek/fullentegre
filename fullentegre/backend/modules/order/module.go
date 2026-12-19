// ROL:     COMPOSITION
//          Sipariş modülünün dışa açık tek yüzü (ADR-0004). Depo, pazaryeri
//          adapter'ları ve use case handler'ları burada kurulur; rotalar api/
//          katmanına bağlanır. main.go yalnız bu paketi import eder,
//          internal/ paketlerini görmez.
// KALIP:   Facade (GoF, yapısal)

package order

import (
	"context"
	"embed"
	"fmt"

	"io/fs"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"

	"fullentegre/modules/account"
	"fullentegre/modules/order/internal/api"
	"fullentegre/modules/order/internal/application"
	"fullentegre/modules/order/internal/application/command"
	"fullentegre/modules/order/internal/application/query"
	"fullentegre/modules/order/internal/domain"
	"fullentegre/modules/order/internal/infrastructure/gateway"
	"fullentegre/modules/order/internal/infrastructure/marketplace"
	"fullentegre/modules/order/internal/infrastructure/postgres"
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
		panic("order: migration klasörü okunamadı: " + err.Error())
	}
	return database.ModuleMigrations{Module: "order", Files: sub}
}

// Deps, sipariş modülünün dışarıdan aldığı bağımlılıklar.
type Deps struct {
	Pool       *pgxpool.Pool
	HTTPClient *httpclient.Client
	Partners   *partners.Module
	Accounts   *account.Module
}

// Module, sipariş modülünün çalışma anındaki hali.
type Module struct {
	repo     *postgres.OrderRepo
	fetchers map[domain.Marketplace]application.OrderFetcher
	sync     *command.SyncOrdersHandler
	sellers  application.SellerDirectory
	handlers api.Handlers
}

// New, depoyu, pazaryeri adapter'larını ve use case handler'larını kurar.
//
// ADAPTER TABLOSU BURADA. Adapter'lar birbirini tanımıyor; hangisinin
// kullanılacağına bu tablo karar veriyor. Yeni pazaryeri eklemek = yeni
// dosya + buraya bir satır.
func New(d Deps) (*Module, error) {
	if d.HTTPClient == nil {
		return nil, fmt.Errorf("order: HTTP istemcisi verilmedi")
	}
	if d.Partners == nil || d.Accounts == nil {
		return nil, fmt.Errorf("order: partners ve account modülleri gerekli")
	}

	repo := postgres.NewOrderRepo(d.Pool)
	sellers := gateway.NewSellerDirectory(d.Partners, d.Accounts)

	ty := marketplace.NewTrendyol(d.HTTPClient)
	hb := marketplace.NewHepsiburada(d.HTTPClient)
	n11 := marketplace.NewN11(d.HTTPClient)
	pz := marketplace.NewPazarama(d.HTTPClient)

	fetchers := map[domain.Marketplace]application.OrderFetcher{
		domain.Trendyol:    ty,
		domain.Hepsiburada: hb,
		domain.N11:         n11,
		domain.Pazarama:    pz,
	}

	// DAVRANIŞ BEYANI, sipariş çekmekten AYRI bir sözleşme.
	//
	// Aynı adapter'lar ikisini de karşılıyor; tablo ayrı çünkü beyanı
	// okuyanların çoğu sipariş çekmiyor. Sorgu handler'ları bu tabloyu
	// alıyor ve ellerinde ağa çıkma yetkisi olmuyor (arayüz ayrımı
	// ilkesi — port.go'daki CapabilityRegistry notuna bakılır).
	caps := map[domain.Marketplace]application.CapabilityRegistry{
		domain.Trendyol:    ty,
		domain.Hepsiburada: hb,
		domain.N11:         n11,
		domain.Pazarama:    pz,
	}

	// Hazırlık bildirimi OPSİYONEL port: yalnız gerektiren pazaryerleri
	// uyguluyor. Trendyol tabloda yok çünkü orada hazırlık tamamen bizim
	// kaydımız.
	preparers := map[domain.Marketplace]application.PackagePreparer{
		domain.Hepsiburada: hb,
		domain.N11:         n11,
		domain.Pazarama:    pz,
	}

	// Kalem tamamlama OPSİYONEL port: yalnız durum uçlarından KALEMSİZ
	// kayıt doğuran pazaryeri uyguluyor. Trendyol, N11 ve Pazarama'da
	// paketler zaten kalemleriyle geliyor.
	//
	// Tablo burada duruyor ki handler "bu adapter şunu da yapabiliyor
	// mu" diye tipe bakmak zorunda kalmasın; kararı composition root
	// açıkça veriyor.
	fillers := map[domain.Marketplace]application.LineFiller{
		domain.Hepsiburada: hb,
	}

	// İade AYRI KAYNAKTAN gelen pazaryerleri. OPSİYONEL port.
	//
	// Yalnız Trendyol: orada iade paketin statüsü değil, kendi kimliği ve
	// yaşam döngüsü olan ayrı bir kayıt. Hepsiburada, N11 ve Pazarama'da
	// iade normal çekme turunda bir statü olarak geliyor; o üç adapter'a
	// boş metot yazdırmanın anlamı yok.
	claimFetchers := map[domain.Marketplace]application.ClaimFetcher{
		domain.Trendyol: ty,
	}

	// Tasiyici degistirme OPSIYONEL port.
	//
	// N11 yok: orada kargo firmasi ayri bir islem degil, toplama
	// talebinin bir alani ve yalniz uc lojistik firma kisa kodu kabul
	// ediliyor. Bos metot yazdirmanin anlami yok.
	carrierChangers := map[domain.Marketplace]application.CargoCarrierChanger{
		domain.Trendyol:    ty,
		domain.Hepsiburada: hb,
		domain.Pazarama:    pz,
	}

	prepare := command.NewPreparePackageHandler(repo, caps, preparers, sellers)
	unpack := command.NewUnpackPackageHandler(repo, caps, preparers, sellers)
	changeCarrier := command.NewChangeCarrierHandler(repo, caps, carrierChangers, sellers)

	return &Module{
		repo:     repo,
		fetchers: fetchers,
		sellers:  sellers,
		sync:     command.NewSyncOrdersHandler(repo, fetchers, fillers, claimFetchers, sellers),
		handlers: api.Handlers{
			Commands: api.Commands{
				PreparePackage:  prepare,
				UnpackPackage:   unpack,
				PreparePackages: command.NewPreparePackagesHandler(prepare),
				UnpackPackages:  command.NewUnpackPackagesHandler(unpack),
				ChangeCarrier:   changeCarrier,
				ChangeCarriers:  command.NewChangeCarriersHandler(changeCarrier),
			},
			Queries: api.Queries{
				ListPackages:     query.NewListPackagesHandler(repo, caps),
				GetPackage:       query.NewGetPackageHandler(repo, caps),
				ListSellers:      query.NewListSellersHandler(sellers),
				PendingShipments: query.NewPendingShipmentCountHandler(repo),
				ListCapabilities: query.NewListCapabilitiesHandler(caps),
				ListCarriers:     query.NewListCarriersHandler(repo, caps, carrierChangers, sellers),
			},
		},
	}, nil
}

// RegisterRoutes, modülün HTTP uçlarını API grubuna kaydeder.
func (m *Module) RegisterRoutes(router fiber.Router) {
	api.Register(router, m.handlers)
}

// SyncTargets, zamanlayıcının bu turda dolaşacağı satıcı × pazaryeri
// çiftlerini verir.
//
// HER TURDA VERİTABANINDAN OKUNUYOR (ADR-0023): panelden yeni satıcı ya da
// yeni bağlantı eklenince yeniden başlatma gerekmiyor.
func (m *Module) SyncTargets(ctx context.Context) ([]SyncTarget, error) {
	sellers, err := m.sellers.ListSellers(ctx)
	if err != nil {
		return nil, err
	}
	var out []SyncTarget
	for _, s := range sellers {
		// PASİF İŞ ORTAĞI ATLANIYOR. Pasife alınan satıcının bağlantısı
		// hâlâ kayıtlı olabiliyor; atlanmazsa her turda onun kimlik
		// bilgileriyle pazaryerine istek atılmaya devam ediyordu.
		if !s.Active {
			continue
		}
		for _, mp := range s.Marketplaces {
			if _, ok := m.fetchers[mp]; !ok {
				continue // sipariş çekmesi yazılmamış pazaryeri atlanıyor
			}
			out = append(out, SyncTarget{SellerID: s.ID, Marketplace: mp})
		}
	}
	return out, nil
}

// SyncTarget, bir çekme turunun hedefi.
type SyncTarget struct {
	SellerID    string
	Marketplace domain.Marketplace
}

// SyncOnce, tek bir hedef için AÇIK sipariş turu yürütür.
//
// Dönen hasMore true ise o hedefin turu bitmemiştir (N11 statü başına tur
// atıyor, uzun pencere dilimlere bölünüyor); zamanlayıcı sıradaki turda
// aynı hedefle devam ediyor.
//
// Failed, yazılamayan siparişlerin numaraları. Log application/ katmanında
// yapılamadığı için (ADR-0006) burada da yapılmıyor; composition root
// logluyor.
func (m *Module) SyncOnce(ctx context.Context, t SyncTarget) (SyncOutcome, error) {
	return m.syncOnce(ctx, t, false)
}

// SyncClosedOnce, KAPALI sipariş turunu yürütür (ADR-0023, 60 saniyelik iş).
//
// Açık turdan tek farkı pencerede: bu tur kendi en eski AÇIK siparişimize
// kadar iniyor ve "bu arada kargoya mı verildi, iptal mi edildi" diye
// soruyor. Açık siparişimiz yoksa HİÇ istek atmıyor — Skipped true dönüyor.
//
// Aynı handler çağrılıyor, ikinci bir çekme yolu yazılmıyor: iki tur
// arasındaki fark bir karar, bir kod dalı değil.
func (m *Module) SyncClosedOnce(ctx context.Context, t SyncTarget) (SyncOutcome, error) {
	return m.syncOnce(ctx, t, true)
}

func (m *Module) syncOnce(ctx context.Context, t SyncTarget, closedOnly bool) (SyncOutcome, error) {
	res, err := m.sync.Handle(ctx, &command.SyncOrdersRequest{
		SellerID: t.SellerID, Marketplace: t.Marketplace, ClosedOnly: closedOnly,
	})
	if err != nil {
		return SyncOutcome{}, err
	}
	return SyncOutcome{
		Fetched: res.Fetched, Failed: res.Failed,
		HasMore: res.HasMore, Skipped: res.Skipped,
		MissingSkipped: res.MissingSkipped,
	}, nil
}

// SyncOutcome, bir çekme turunun sonucu.
type SyncOutcome struct {
	Fetched int
	Failed  []string
	HasMore bool
	// Skipped, turun hiç istek atmadan döndüğü. Kapalı sipariş turu açık
	// siparişimiz yokken böyle dönüyor.
	Skipped bool
	// MissingSkipped, kayıp paket tespitinin çalıştırılamadığı. Adapter
	// kapsadığı aralığı bildirmemiş demektir; çağıran log'a yazıyor.
	MissingSkipped bool
}

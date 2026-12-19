// ROL:     COMPOSITION
//          BusinessPartner modülünün dışarıya açık tek yüzü (ADR-0004). Repo ve use case
//          handler'ları burada kurulur, rotalar api/ katmanına bağlanır,
//          seed ve gateway metotları sunulur. main.go yalnız bu paketi import
//          eder; internal/ paketlerini görmez.
// KALIP:   Facade (GoF, yapısal)

package partners

import (
	"context"
	"embed"
	"fmt"
	"io/fs"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"

	"fullentegre/modules/partners/internal/api"
	"fullentegre/modules/partners/internal/application"
	"fullentegre/modules/partners/internal/application/command"
	"fullentegre/modules/partners/internal/application/query"
	"fullentegre/modules/partners/internal/domain"
	"fullentegre/modules/partners/internal/infrastructure"
	"fullentegre/pkg/apperr"
	"fullentegre/pkg/database"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

func Migrations() database.ModuleMigrations {
	sub, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		panic("partners: migration klasörü okunamadı: " + err.Error())
	}
	return database.ModuleMigrations{Module: "partners", Files: sub}
}

// ConnectionChecker, iş ortağının pazaryeri bağlantısı olup olmadığını
// söyleyen sözleşme. account modülünün *Module tipi karşılıyor; main.go onu
// verir. partners account'u import etmez.
type ConnectionChecker = application.ConnectionChecker

// Deps, partners modülünün dışarıdan aldığı bağımlılıklar.
//
// Connections verilmezse iş ortağı silme reddedilir: bağlantısı olup
// olmadığı bilinmeden silmek sahipsiz şifreli kimlik bilgisi bırakabilir.
type Deps struct {
	Pool        *pgxpool.Pool
	Connections ConnectionChecker
}

// Module, partners modülünün çalışma anındaki hali: repo + use case handler'ları.
type Module struct {
	repo     *infrastructure.BusinessPartnerRepo
	handlers api.Handlers
}

// New, repo'yu ve her use case handler'ını kurar (command / query ayrı).
func New(d Deps) *Module {
	repo := infrastructure.NewBusinessPartnerRepo(d.Pool)
	return &Module{
		repo: repo,
		handlers: api.Handlers{
			Commands: api.Commands{
				CreateBusinessPartner:     command.NewCreateBusinessPartnerHandler(repo),
				UpdateBusinessPartner:     command.NewUpdateBusinessPartnerHandler(repo),
				DeactivateBusinessPartner: command.NewDeactivateBusinessPartnerHandler(repo),
				DeleteBusinessPartner:     command.NewDeleteBusinessPartnerHandler(repo, d.Connections),
			},
			Queries: api.Queries{
				GetOwner:           query.NewGetOwnerHandler(repo),
				GetBusinessPartner: query.NewGetBusinessPartnerHandler(repo),
				ListCustomers:      query.NewListCustomersHandler(repo),
				ListSuppliers:      query.NewListSuppliersHandler(repo),
			},
		},
	}
}

// RegisterRoutes, modülün HTTP uçlarını API grubuna kaydeder.
func (m *Module) RegisterRoutes(router fiber.Router) {
	api.Register(router, m.handlers)
}

// SeedOwner, ilk kurulumda firma (owner) kaydı oluşturur. Owner zaten varsa
// hiçbir şey yapmaz.
func (m *Module) SeedOwner(ctx context.Context, title, taxOffice, taxNumber string) error {
	if _, err := m.handlers.Queries.GetOwner.Handle(ctx, &query.GetOwnerRequest{}); err == nil {
		return nil
	}
	_, err := m.handlers.Commands.CreateBusinessPartner.Handle(ctx, &command.CreateBusinessPartnerRequest{
		Role:      "owner",
		Title:     title,
		TaxOffice: taxOffice,
		TaxNumber: taxNumber,
	})
	if err != nil {
		return fmt.Errorf("firma kaydı oluşturulamadı: %w", err)
	}
	return nil
}

// FindByID, diğer modüllerin (account gibi) iş ortağı bilgisine erişmesi için
// gateway metodu (ADR-0012).
func (m *Module) FindByID(ctx context.Context, id string) (*application.BusinessPartnerResponse, error) {
	return m.handlers.Queries.GetBusinessPartner.Handle(ctx, &query.GetBusinessPartnerRequest{ID: id})
}

// ListSuppliers, tedarikçi rolündeki iş ortaklarını döner.
//
// Katalog modülü fiş girerken tedarikçi listesini buradan okuyor (ADR-0012
// gateway); Katalog kendi tedarikçi tablosunu açmıyor ve bu modülün
// tablosuna da bakmıyor (ADR-0016).
//
// Satıcı kimliği parametresi YOK: iş ortağı kaydı firma çapında, satıcı
// başına değil. Tedarikçiden mal firma alıyor; hangi satıcı hesabının o malı
// sattığı ayrı bir soru.
func (m *Module) ListSuppliers(ctx context.Context) ([]*application.BusinessPartnerResponse, error) {
	return m.handlers.Queries.ListSuppliers.Handle(ctx, &query.ListSuppliersRequest{})
}

// CreateSupplier, YALNIZ ad ile tedarikçi açar.
//
// Katalog'un fiş ekranı bunu çağırıyor: teslimat gelmiş, tedarikçi listede
// yok ve kullanıcının akışı kesmeden devam etmesi gerekiyor. Vergi dairesi,
// adres ve iletişim bilgileri kendi yönetim ekranından tamamlanıyor.
//
// Ayrı bir command yazılmıyor: işlem CreateBusinessPartner'ın rolü sabitlenmiş
// hâli. İki ayrı yol olsa iki ayrı doğrulama kümesi doğar ve ayrışırlar.
func (m *Module) CreateSupplier(ctx context.Context, title string) (*application.BusinessPartnerResponse, error) {
	return m.handlers.Commands.CreateBusinessPartner.Handle(ctx,
		&command.CreateBusinessPartnerRequest{
			Role:  string(domain.RoleSupplier),
			Title: title,
		})
}

// ListAllPartners, bütün iş ortaklarını döner. Sipariş modülü satıcı
// sekmelerini kurarken kanal satıcı adlarını buradan okuyor (ADR-0012
// gateway); başka modül bu modülün tablosuna bakmıyor (ADR-0016).
func (m *Module) ListAllPartners(ctx context.Context) ([]*application.BusinessPartnerResponse, error) {
	owner, err := m.handlers.Queries.GetOwner.Handle(ctx, &query.GetOwnerRequest{})
	if err != nil && !apperr.IsNotFound(err) {
		return nil, err
	}

	customers, err := m.handlers.Queries.ListCustomers.Handle(ctx, &query.ListCustomersRequest{})
	if err != nil {
		return nil, err
	}

	// Firma kaydı HER ZAMAN ilk sırada: sipariş panelinin ilk satıcı sekmesi
	// firmanın kendisi olmak zorunda.
	out := make([]*application.BusinessPartnerResponse, 0, len(*customers)+1)
	if owner != nil {
		out = append(out, owner)
	}
	for i := range *customers {
		out = append(out, &(*customers)[i])
	}
	return out, nil
}

// ROL:     COMPOSITION
//          Identity modülünün dışarıya açık tek yüzü (ADR-0004) ve kendi
//          composition root'u (ADR-0040): depolar, özütleyici ve use case
//          handler'ları burada kurulur, rotalar api/ katmanına bağlanır.
//          main.go yalnız bu paketi import eder; internal/ paketlerini görmez.
//
//          İş mantığı burada DEĞİL: her use case application/command ya da
//          application/query altında kendi handler'ında yaşıyor. Bu dosya
//          yalnız kurar, bağlar ve dışa iki gateway metodu açar.
// KALIP:   Facade (GoF, yapısal)

package identity

import (
	"context"
	"embed"
	"fmt"
	"io/fs"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"

	"fullentegre/modules/identity/internal/api"
	"fullentegre/modules/identity/internal/application"
	"fullentegre/modules/identity/internal/application/command"
	"fullentegre/modules/identity/internal/application/query"
	"fullentegre/modules/identity/internal/domain"
	"fullentegre/modules/identity/internal/infrastructure"
	"fullentegre/pkg/database"
	"fullentegre/pkg/token"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

func Migrations() database.ModuleMigrations {
	sub, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		panic("identity: migration klasörü okunamadı: " + err.Error())
	}
	return database.ModuleMigrations{Module: "identity", Files: sub}
}

// Permission, panel izni anahtarı. domain tipinin takma adı (type alias):
// main.go `internal/` altındaki domain paketini import edemez (Go kuralı,
// ADR-0004), ama bu takma ad modülün dışa açık yüzünde durduğu için
// kullanabilir. Takma ad olduğu için tip dönüşümü de gerekmiyor.
type Permission = domain.Permission

// Panel izin anahtarları. Hangi ucun hangi panele ait olduğu kararı
// composition root'ta (main.go) veriliyor; o karar için bu sabitler gerekiyor
// (ADR-0038).
const (
	PanelOrders   = domain.PanelOrders
	PanelPartners = domain.PanelPartners
	PanelCatalog  = domain.PanelCatalog
	PanelListings = domain.PanelListings
	PanelBrands   = domain.PanelBrands
	PanelSettings = domain.PanelSettings
	PanelAdmin    = domain.PanelAdmin
)

// Deps, identity modülünün dışarıdan aldığı bağımlılıklar. main.go bunları
// kurup Module'e veriyor.
type Deps struct {
	Pool   *pgxpool.Pool
	Tokens *token.Manager
}

// Module, identity modülünün çalışma anındaki hali.
//
// checkPermission demetin içinde değil, çünkü HTTP ucu yok: onu RequirePerm
// middleware'i gateway metodu üzerinden çağırıyor.
type Module struct {
	handlers        api.Handlers
	checkPermission *query.CheckPermissionHandler
	revoked         *infrastructure.RevokedTokenRepo
	tokens          *token.Manager
}

// New, depoları ve her use case handler'ını kurar (command / query ayrı).
func New(d Deps) *Module {
	userRepo := infrastructure.NewUserRepo(d.Pool)
	revokedRepo := infrastructure.NewRevokedTokenRepo(d.Pool)
	attemptRepo := infrastructure.NewLoginAttemptRepo(d.Pool)
	activityRepo := infrastructure.NewActivityLogRepo(d.Pool)
	hasher := infrastructure.Pbkdf2Hasher{}

	return &Module{
		handlers: api.Handlers{
			Commands: api.Commands{
				Login:        command.NewLoginHandler(userRepo, attemptRepo, activityRepo, hasher, d.Tokens),
				RefreshToken: command.NewRefreshTokenHandler(userRepo, revokedRepo, d.Tokens),
				Logout:       command.NewLogoutHandler(revokedRepo, activityRepo, d.Tokens),
				CreateUser:   command.NewCreateUserHandler(userRepo, hasher),
				UpdateUser:   command.NewUpdateUserHandler(userRepo),
			},
			Queries: api.Queries{
				ListUsers:    query.NewListUsersHandler(userRepo),
				ListActivity: query.NewListActivityHandler(activityRepo),
			},
		},
		checkPermission: query.NewCheckPermissionHandler(userRepo),
		revoked:         revokedRepo,
		tokens:          d.Tokens,
	}
}

// RegisterRoutes, modülün HTTP uçlarını API grubuna kaydeder.
func (m *Module) RegisterRoutes(router fiber.Router) {
	api.Register(router, m.handlers)
}

// AuthMiddleware, diğer modüllerin korunan rotalarına ekleyebileceği jeton
// doğrulama middleware'i. main.go bunu alıp belirli öneklere uyguluyor.
func (m *Module) AuthMiddleware() fiber.Handler {
	return api.AuthMiddleware(m.tokens, m.revoked)
}

// RequirePerm, belirli bir panel iznini kontrol eden middleware üretir.
// AuthMiddleware'den SONRA uygulanmak zorunda: kullanıcı ve rolü oraya koyan
// AuthMiddleware'dir.
func (m *Module) RequirePerm(perm Permission) fiber.Handler {
	return api.RequirePerm(m, perm)
}

// RequireAnyPerm, verilen izinlerden en az birine sahip olmayı şart koşan
// middleware üretir. Birden fazla panelden erişilen uçlar için.
func (m *Module) RequireAnyPerm(perms ...Permission) fiber.Handler {
	return api.RequireAnyPerm(m, perms...)
}

// CheckPermission, api.PermChecker arayüzünü karşılayan gateway metodu
// (ADR-0012). İşi yapan query handler'ı; bu metot yalnız imza uyarlıyor.
//
// role parametresi jetondan geliyor ve bilerek kullanılmıyor: karar
// veritabanındaki güncel rol ve aktifliğe göre verilir (query handler'ı).
func (m *Module) CheckPermission(ctx context.Context, userID domain.UserID, _ domain.Role, want domain.Permission) error {
	_, err := m.checkPermission.Handle(ctx, &query.CheckPermissionRequest{
		UserID: userID,
		Want:   want,
	})
	return err
}

// SeedAdmin, ilk kurulumda admin hesabı oluşturur. Sistemde hiç kullanıcı
// yoksa varsayılan bir admin ekler; varsa hiçbir şey yapmaz.
//
// İlk girişte şifre belirleme akışı henüz yok — başlangıç şifresi seed'de
// belirleniyor, admin giriş yapıp şifresini değiştirecek (gelecek görev).
func (m *Module) SeedAdmin(ctx context.Context, firstName, lastName, password string) error {
	users, err := m.handlers.Queries.ListUsers.Handle(ctx, &query.ListUsersRequest{})
	if err != nil {
		return fmt.Errorf("kullanıcı listesi okunamadı: %w", err)
	}
	if len(*users) > 0 {
		return nil
	}

	// Seed bir kullanıcı isteği değil, uygulamanın kendisi: sistem actor'ı
	// ile çağrılır. Şifre politikası (en az 12 karakter) burada da geçerli.
	_, err = m.handlers.Commands.CreateUser.Handle(application.WithSystemActor(ctx), &command.CreateUserRequest{
		FirstName: firstName,
		LastName:  lastName,
		Password:  password,
		Role:      domain.RoleAdmin,
	})
	if err != nil {
		return fmt.Errorf("admin kaydı oluşturulamadı: %w", err)
	}
	return nil
}

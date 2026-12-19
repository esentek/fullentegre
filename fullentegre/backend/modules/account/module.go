// ROL:     COMPOSITION
//          Account modülünün dışarıya açık tek yüzü (ADR-0004) ve kendi
//          composition root'u (ADR-0040): şifreleyici, repo ve use case
//          handler'ları burada kurulur, rotalar api/ katmanına bağlanır.
//          main.go yalnız bu paketi import eder; internal/ paketlerini görmez.
// KALIP:   Facade (GoF, yapısal)

package account

import (
	"embed"
	"fmt"
	"io/fs"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"

	"context"
	"fullentegre/modules/account/internal/api"
	"fullentegre/modules/account/internal/application/command"
	"fullentegre/modules/account/internal/application/query"
	"fullentegre/modules/account/internal/infrastructure"
	"fullentegre/modules/account/internal/infrastructure/verify"

	"fullentegre/modules/account/internal/application"
	"fullentegre/pkg/apperr"
	"fullentegre/pkg/database"
	"fullentegre/pkg/httpclient"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

func Migrations() database.ModuleMigrations {
	sub, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		panic("account: migration klasörü okunamadı: " + err.Error())
	}
	return database.ModuleMigrations{Module: "account", Files: sub}
}

// Deps, account modülünün dışarıdan aldığı bağımlılıklar.
//
// HTTPClient dış isteklerin ortak taşıma katmanı (ADR-0021). main.go onu bir
// kez kurup paylaştırıyor; her modülün ayrı istemci açması devre kesici ve
// hız sınırı sayımlarını böler ve ikisini de işlevsiz kılar.
type Deps struct {
	Pool          *pgxpool.Pool
	EncryptionKey []byte // 32 bayt, ENCRYPTION_KEY'den base64 çözülmüş hali
	HTTPClient    *httpclient.Client
}

// Module, account modülünün çalışma anındaki hali: repo + use case handler'ları.
type Module struct {
	repo      *infrastructure.ConnectionRepo
	encryptor application.Encryptor
	handlers  api.Handlers
}

// New, şifreleyiciyi, repo'yu ve pazaryeri doğrulayıcısını kurar, her use case
// handler'ına enjekte eder (command / query ayrı).
func New(d Deps) (*Module, error) {
	enc, err := infrastructure.NewAESEncryptor(d.EncryptionKey)
	if err != nil {
		return nil, fmt.Errorf("account: şifreleyici oluşturulamadı: %w", err)
	}
	if d.HTTPClient == nil {
		return nil, fmt.Errorf("account: HTTP istemcisi verilmedi")
	}

	repo := infrastructure.NewConnectionRepo(d.Pool)

	// Doğrulayıcı somut tip olarak kurulup port arayüzü olarak enjekte
	// ediliyor: handler pazaryeri istemcisini değil arayüzü tanıyor (ADR-0006).
	verifier := verify.New(d.HTTPClient)

	return &Module{
		repo:      repo,
		encryptor: enc,
		handlers: api.Handlers{
			Commands: api.Commands{
				CreateConnection:     command.NewCreateConnectionHandler(repo, enc),
				UpdateConnection:     command.NewUpdateConnectionHandler(repo, enc),
				DeleteConnection:     command.NewDeleteConnectionHandler(repo),
				TestConnection:       command.NewTestConnectionHandler(repo, enc, verifier),
				DisconnectConnection: command.NewDisconnectConnectionHandler(repo, enc),
			},
			Queries: api.Queries{
				GetConnection:   query.NewGetConnectionHandler(repo, enc),
				ListConnections: query.NewListConnectionsHandler(repo),
				ListPlatforms:   query.NewListPlatformsHandler(),
			},
		},
	}, nil
}

// RegisterRoutes, modülün HTTP uçlarını API grubuna kaydeder.
func (m *Module) RegisterRoutes(router fiber.Router) {
	api.Register(router, m.handlers)
}

// ConnectedPlatform, bir iş ortağının doğrulanmış bir pazaryeri bağlantısı.
// Sipariş modülü satıcı sekmelerini kurarken kullanıyor.
type ConnectedPlatform struct {
	BusinessPartnerID string
	Platform          string
}

// ListConnectedPlatforms, DOĞRULANMIŞ bütün bağlantıları döner (ADR-0012
// gateway). Doğrulanmamış bağlantıdan sipariş çekilmiyor: anahtar yanlışsa
// her turda hata üretir.
func (m *Module) ListConnectedPlatforms(ctx context.Context, businessPartnerIDs []string) ([]ConnectedPlatform, error) {
	var out []ConnectedPlatform
	for _, id := range businessPartnerIDs {
		conns, err := m.repo.FindByBusinessPartnerID(ctx, id)
		if err != nil {
			return nil, err
		}
		for _, c := range conns {
			if !c.IsConnected() {
				continue
			}
			out = append(out, ConnectedPlatform{
				BusinessPartnerID: c.BusinessPartnerID(),
				Platform:          string(c.Platform()),
			})
		}
	}
	return out, nil
}

// ResolveCredentials, bir iş ortağının bir pazaryerindeki kimlik bilgilerini
// ÇÖZÜLMÜŞ olarak döner (ADR-0012 gateway).
//
// Düz metin yalnız bu çağrının dönüşünde var olur; hiçbir yere yazılmaz,
// loglanmaz (ADR-0036). Sipariş modülü onu pazaryerine istek atmak için
// kullanıp bırakıyor.
// AnyConnectedCredentials, bir pazaryerine bağlı HERHANGİ bir doğrulanmış
// hesabın kimlik bilgilerini çözülmüş olarak döner (ADR-0047 §2).
//
// HANGİ SATICI OLDUĞU SONUCU DEĞİŞTİRMİYOR: bu çağrı kategori ağacı gibi
// kurulum geneli referans verileri çekmek için var ve o ağaç pazaryerinin
// kendi ağacı, satıcıya göre farklılaşmıyor.
//
// HİÇ BAĞLANTI YOKSA AYRI HATA DÖNÜYOR. "Bağlantı yok" ile "çekilemedi"
// kullanıcıya söylenecek iki ayrı şey; tek hataya indirilirse ekran
// hangisi olduğunu söyleyemiyor (ADR-0047 §3).
//
// Düz metin yalnız bu çağrının dönüşünde var olur; hiçbir yere yazılmaz,
// loglanmaz (ADR-0036).
func (m *Module) AnyConnectedCredentials(ctx context.Context,
	platform string) (map[string]string, error) {

	conns, err := m.repo.FindConnectedByPlatform(ctx, platform)
	if err != nil {
		return nil, err
	}
	if len(conns) == 0 {
		return nil, apperr.NotFound("connection.none_for_platform",
			"bu pazaryeri için doğrulanmış bağlantı yok: "+platform)
	}

	// İLK BAĞLANTI YETİYOR: hepsi aynı ağacı veriyor. Birden fazlasını
	// denemek, ilki geçici olarak düşse bile ikincinin çalışacağı
	// varsayımına dayanırdı; o varsayımın karşılığı yok çünkü düşen şey
	// genelde pazaryerinin kendisi.
	creds, _, err := application.OpenCredentials(m.encryptor, conns[0])
	if err != nil {
		return nil, err
	}
	return creds, nil
}

// HasConnections, bir iş ortağının herhangi bir pazaryeri bağlantısı (durumu
// ne olursa olsun) olup olmadığını söyler (ADR-0012 gateway).
//
// Partners modülü iş ortağını silmeden önce soruyor: bağlantısı duran bir iş
// ortağı silinirse şifreli kimlik bilgileri sahipsiz kalır.
func (m *Module) HasConnections(ctx context.Context, businessPartnerID string) (bool, error) {
	conns, err := m.repo.FindByBusinessPartnerID(ctx, businessPartnerID)
	if err != nil {
		return false, err
	}
	return len(conns) > 0, nil
}

func (m *Module) ResolveCredentials(ctx context.Context, businessPartnerID, platform string) (map[string]string, error) {
	conns, err := m.repo.FindByBusinessPartnerID(ctx, businessPartnerID)
	if err != nil {
		return nil, err
	}
	for _, c := range conns {
		if string(c.Platform()) != platform {
			continue
		}
		if !c.IsConnected() {
			return nil, apperr.Invalid("connection.not_verified",
				"bu pazaryeri bağlantısı henüz doğrulanmadı")
		}
		// Okuma yazmaz: eski (AAD'siz) biçimdeki kayıt bir sonraki
		// yazımda (doğrulama, kesme, güncelleme) yeni biçime geçer.
		creds, _, err := application.OpenCredentials(m.encryptor, c)
		if err != nil {
			return nil, fmt.Errorf("kimlik bilgisi çözülemedi: %w", err)
		}
		return creds, nil
	}
	return nil, apperr.NotFound("connection.not_found",
		"bu satıcının bu pazaryerinde bağlantısı yok")
}

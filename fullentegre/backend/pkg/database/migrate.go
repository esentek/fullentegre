// ROL:     DRIVEN ADAPTER
//          Şema adımlarını uygular. Modül başına bir klasör, hepsi binary'ye
//          gömülü (ADR-0017). Açılışta koşar, başarısızsa uygulama açılmaz
//          (ADR-0027).
// KALIP:   -

// Migration (şema adımı) ne?
//
// SELECT, INSERT gibi SQL'ler tablodaki VERİYLE çalışıyor. Ama o tablonun
// kendisi nereden geldi? Birisi CREATE TABLE yazdı. Program geliştikçe
// tablolar da değişiyor — yeni sütun ekleniyor, tip değişiyor. Bu değişiklikleri
// elle yapmak tehlikeli: bir sunucuda yaptın, diğerinde unuttun.
//
// Migration sistemi her tablo değişikliğini numaralı SQL dosyalarına yazıyor:
//   001_create_orders.sql
//   002_add_status_column.sql
//
// Program her açılışta "en son hangi adımı uyguladım?" diye bakıyor ve sadece
// yeni adımları çalıştırıyor. Hangi sunucuya gidersen git şema aynı, sıra
// garantili, kim ne zaman ne değiştirdi belli.
//
// Bu dosya o adımları çalıştıran kodu içeriyor. main.go'daki
// database.Migrate(cfg.DatabaseURL(), moduleMigrations()) çağrısı buraya geliyor.

package database

import (
	stdsql "database/sql"
	"errors"
	"fmt"
	"io/fs"
	"sort"

	// golang-migrate: migration dosyalarını sırayla çalıştıran kütüphane.
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"

	// pgx'in database/sql sürücüsünü "pgx" adıyla kaydeder.
	_ "github.com/jackc/pgx/v5/stdlib"
)

// ModuleMigrations, bir modülün şema adımlarını tutuyor.
// Module: modülün adı (mesela "order", "catalog").
// Files: o modülün migrations/ klasöründeki SQL dosyaları.
// Her modül kendi şema adımlarını kendi taşıyor (ADR-0016).
type ModuleMigrations struct {
	Module string
	Files  fs.FS
}

// MigrateResult, koşma sonucunu döndürüyor.
// Modules: toplam kaç modül denendi.
// AppliedModules: hangilerinde yeni adım uygulandı.
type MigrateResult struct {
	AppliedModules []string
	Modules        int
}

// Migrate, bütün modüllerin şema adımlarını sırayla uyguluyor.
// Modüller ada göre sıralanıyor — her çalıştırmada aynı sıra.
// Uygulanacak adım yoksa hata değil, başarı — tablo zaten güncel demek.
// Sıfır modül verilmesi de başarı — henüz hiçbir modül yok demek.
func Migrate(url string, modules []ModuleMigrations) (MigrateResult, error) {
	res := MigrateResult{Modules: len(modules)}
	if len(modules) == 0 {
		return res, nil
	}

	// Modülleri ada göre sırala.
	sorted := make([]ModuleMigrations, len(modules))
	copy(sorted, modules)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Module < sorted[j].Module })

	// Her modülün adımlarını tek tek uygula.
	for _, m := range sorted {
		applied, err := migrateModule(url, m)
		if err != nil {
			return res, fmt.Errorf("%s modülünün şema adımları uygulanamadı: %w", m.Module, err)
		}
		if applied {
			res.AppliedModules = append(res.AppliedModules, m.Module)
		}
	}

	return res, nil
}

// migrateModule, tek bir modülün adımlarını uyguluyor.
// Yeni adım uygulandıysa true, zaten güncelse false döndürüyor.
func migrateModule(url string, m ModuleMigrations) (bool, error) {
	if m.Module == "" {
		return false, errors.New("modül adı boş")
	}
	if m.Files == nil {
		return false, errors.New("şema adımı dosya sistemi nil")
	}

	// Migration SQL dosyalarını oku.
	src, err := iofs.New(m.Files, ".")
	if err != nil {
		return false, fmt.Errorf("şema adımları okunamadı: %w", err)
	}

	// Veritabanına bağlan. golang-migrate kendi bağlantısını istiyor,
	// pool.go'daki havuzdan ayrı.
	db, err := stdsql.Open("pgx", url)
	if err != nil {
		return false, fmt.Errorf("veritabanı bağlantısı açılamadı: %w", redact(err, url))
	}
	defer func() { _ = db.Close() }()

	// Her modülün kendi sürüm tablosu var (schema_migrations_order,
	// schema_migrations_catalog gibi). Bu tablo "en son hangi adımı
	// uyguladım?" sorusunun cevabını tutuyor. Modüller birbirinin
	// sürümünü görmüyor (ADR-0016).
	driver, err := postgres.WithInstance(db, &postgres.Config{
		MigrationsTable: "schema_migrations_" + m.Module,
	})
	if err != nil {
		return false, fmt.Errorf("sürüm tablosu kurulamadı: %w", redact(err, url))
	}

	// Migration yöneticisini kur ve çalıştır.
	mig, err := migrate.NewWithInstance("iofs", src, m.Module, driver)
	if err != nil {
		return false, fmt.Errorf("şema yöneticisi kurulamadı: %w", redact(err, url))
	}

	// Up(): bekleyen adımları çalıştır.
	// ErrNoChange: uygulanacak adım yok, tablo zaten güncel — bu hata değil.
	err = mig.Up()
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, migrate.ErrNoChange):
		return false, nil
	default:
		return false, redact(err, url)
	}
}

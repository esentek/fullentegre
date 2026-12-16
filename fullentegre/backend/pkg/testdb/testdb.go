// ROL:     DRIVEN ADAPTER
//          Test için geçici bir PostgreSQL konteyneri başlatır, verilen modül
//          şema adımlarını koşar ve bağlı bir havuz döndürür (ADR-0029).
//          Yalnız testlerde kullanılır; üretim binary'sine girmez.
// KALIP:   -

// Bu dosya testlerin gerçek bir PostgreSQL'e karşı koşmasını sağlıyor.
//
// Sahte bir veritabanıyla test edilen SQL hiçbir şey kanıtlamıyor: şema ayrımı,
// benzersizlik kısıtı ve indeks davranışı yalnız gerçek PostgreSQL'de görülüyor
// (ADR-0029, 3. seviye). Bu yüzden her repository/migration testi, Docker içinde
// kısa ömürlü bir PostgreSQL konteyneri başlatıyor.
//
// testcontainers-go konteyneri test kodunun kendisi başlatıp siliyor; elle
// "docker compose up" gibi unutulacak bir adım yok. İlk koşuda PostgreSQL imajı
// iniyor (~1 dk), sonra önbellekte.

package testdb

import (
	"context"
	"os"
	"sync"
	"testing"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"fullentegre/pkg/database"
)

// disableRyuk, testcontainers'ın "ryuk" temizlik konteynerini devre dışı bırakır.
// Ryuk, test süreci çökerse artık konteynerleri silen bir güvenlik ağı; ama bazı
// Docker kurulumlarında (Docker Desktop) ayağa kalkamıyor ve testi düşürüyor.
// Biz zaten her konteyneri testcontainers.CleanupContainer ile kendimiz
// siliyoruz, bu yüzden ryuk olmadan da sızıntı olmuyor.
var disableRyuk sync.Once

// StartBlank, boş bir PostgreSQL konteyneri başlatır ve şema adımı UYGULAMADAN
// bağlantı adresini döndürür. Migration'ın kendisini test etmek gibi düşük
// seviyeli ihtiyaçlar içindir; çoğu test Start'ı kullanır.
//
// Konteyner test bittiğinde (t.Cleanup) otomatik silinir.
func StartBlank(t *testing.T) string {
	t.Helper()
	ctx := context.Background()

	disableRyuk.Do(func() {
		_ = os.Setenv("TESTCONTAINERS_RYUK_DISABLED", "true")
	})

	// Konteyneri başlat. BasicWaitStrategies, PostgreSQL "bağlantı kabul
	// etmeye hazır" olana kadar bekliyor — erken bağlanıp hata almayalım diye.
	container, err := postgres.Run(ctx, "postgres:16-alpine",
		postgres.WithDatabase("fullentegre_test"),
		postgres.WithUsername("test"),
		postgres.WithPassword("test"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		t.Fatalf("test veritabanı konteyneri başlatılamadı: %v", err)
	}
	// Test bitince konteyneri sil (başarılı ya da hatalı fark etmez).
	testcontainers.CleanupContainer(t, container)

	// Bağlantı adresini al. sslmode=disable: yerel test konteynerinde TLS yok.
	url, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("test veritabanı adresi alınamadı: %v", err)
	}
	return url
}

// Start, geçici bir PostgreSQL konteyneri başlatır, verilen modül şema
// adımlarını uygular ve bağlı bir havuz döndürür.
//
// modules: koşulacak şema adımları. Test kendi modülünün Migrations()'ını geçer;
// mesela identity testi identity.Migrations() verir. Böylece pkg/testdb hiçbir
// modüle bağımlı kalmıyor (bağımlılık yönü korunuyor, ADR-0004).
//
// Konteyner ve havuz test bittiğinde (t.Cleanup) otomatik kapatılır; çağıran
// taraf temizlik yapmaz.
func Start(t *testing.T, modules ...database.ModuleMigrations) *database.Pool {
	t.Helper()

	url := StartBlank(t)

	// Şema adımlarını uygula — test şeması üretim migration'larıyla kurulur,
	// ikisi aynı olur (ADR-0017, ADR-0029).
	if _, err := database.Migrate(url, modules); err != nil {
		t.Fatalf("test veritabanında şema adımları uygulanamadı: %v", err)
	}

	// Havuzu aç ve test sonunda kapanacak şekilde kaydet.
	pool, err := database.Open(context.Background(), url, 4)
	if err != nil {
		t.Fatalf("test veritabanı havuzu açılamadı: %v", err)
	}
	t.Cleanup(pool.Close)

	return pool
}

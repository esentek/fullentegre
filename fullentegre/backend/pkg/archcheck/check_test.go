// ROL:     DOMAIN
//          Kural mantığının kendi testi. Gerçek ağaç boş olsa bile
//          kuralların çalıştığını burada kanıtlıyoruz.
// KALIP:   -

package archcheck

import "testing"

func TestLayerOf(t *testing.T) {
	cases := []struct {
		path string
		want Layer
	}{
		{"modules/order/internal/domain/order.go", LayerDomain},
		{"modules/order/internal/application/fetch.go", LayerApplication},
		{"modules/order/internal/api/handler.go", LayerAPI},
		{"modules/order/internal/infrastructure/postgres/repo.go", LayerInfrastructure},
		{`modules\order\internal\domain\order.go`, LayerDomain},
		{"modules/order/module.go", LayerUnknown},
		{"pkg/config/config.go", LayerUnknown},
		{"cmd/server/main.go", LayerUnknown},
		// "domain" kelimesi internal/ altında değilse katman değildir
		{"pkg/domain/helper.go", LayerUnknown},
	}

	for _, c := range cases {
		if got := LayerOf(c.path); got != c.want {
			t.Errorf("LayerOf(%q) = %q, beklenen %q", c.path, got, c.want)
		}
	}
}

func TestIsThirdParty(t *testing.T) {
	cases := []struct {
		imp  string
		want bool
	}{
		// standart kütüphane — ilk parçada nokta yok
		{"fmt", false},
		{"net/http", false},
		{"crypto/aes", false},
		{"go/parser", false},
		// proje içi
		{"fullentegre", false},
		{"fullentegre/pkg/config", false},
		{"fullentegre/modules/order/internal/domain", false},
		// üçüncü parti — ilk parçada nokta var
		{"github.com/gofiber/fiber/v2", true},
		{"github.com/jackc/pgx/v5/pgxpool", true},
		{"go.uber.org/zap", true},
		{"golang.org/x/time/rate", true},
		// tuzak: proje önekiyle başlayan ama farklı bir modül
		{"fullentegrex/pkg", false},
	}

	for _, c := range cases {
		if got := IsThirdParty(c.imp); got != c.want {
			t.Errorf("IsThirdParty(%q) = %v, beklenen %v", c.imp, got, c.want)
		}
	}
}

func TestCheck(t *testing.T) {
	cases := []struct {
		name    string
		path    string
		imports []string
		// wantCount, beklenen ihlal sayısı
		wantCount int
	}{
		{
			name:      "domain temiz: yalnız standart kütüphane",
			path:      "modules/order/internal/domain/order.go",
			imports:   []string{"errors", "time"},
			wantCount: 0,
		},
		{
			name:      "domain ihlal: üçüncü parti import",
			path:      "modules/order/internal/domain/order.go",
			imports:   []string{"time", "github.com/google/uuid"},
			wantCount: 1,
		},
		{
			name:      "domain ihlal: application import",
			path:      "modules/order/internal/domain/order.go",
			imports:   []string{"fullentegre/modules/order/internal/application"},
			wantCount: 1,
		},
		{
			name:      "domain ihlal: infrastructure import",
			path:      "modules/order/internal/domain/order.go",
			imports:   []string{"fullentegre/modules/order/internal/infrastructure/postgres"},
			wantCount: 1,
		},
		{
			name:      "domain ihlal: iki ayrı ihlal ayrı ayrı sayılır",
			path:      "modules/order/internal/domain/order.go",
			imports:   []string{"github.com/google/uuid", "fullentegre/modules/order/internal/api"},
			wantCount: 2,
		},
		{
			name:      "application temiz: domain ve standart kütüphane",
			path:      "modules/order/internal/application/fetch.go",
			imports:   []string{"context", "fullentegre/modules/order/internal/domain"},
			wantCount: 0,
		},
		{
			name:      "application ihlal: pgx",
			path:      "modules/order/internal/application/fetch.go",
			imports:   []string{"context", "github.com/jackc/pgx/v5"},
			wantCount: 1,
		},
		{
			name:      "application ihlal: pgxpool (önek eşleşmesi)",
			path:      "modules/order/internal/application/fetch.go",
			imports:   []string{"github.com/jackc/pgx/v5/pgxpool"},
			wantCount: 1,
		},
		{
			name:      "application ihlal: fiber",
			path:      "modules/order/internal/application/fetch.go",
			imports:   []string{"github.com/gofiber/fiber/v2"},
			wantCount: 1,
		},
		{
			name:      "application ihlal: zap",
			path:      "modules/order/internal/application/fetch.go",
			imports:   []string{"go.uber.org/zap"},
			wantCount: 1,
		},
		{
			name:      "application ihlal: infrastructure import",
			path:      "modules/order/internal/application/fetch.go",
			imports:   []string{"fullentegre/modules/order/internal/infrastructure/postgres"},
			wantCount: 1,
		},
		{
			name:      "application ihlal: api import",
			path:      "modules/order/internal/application/fetch.go",
			imports:   []string{"fullentegre/modules/order/internal/api"},
			wantCount: 1,
		},
		{
			name:      "application temiz: yasak listede olmayan üçüncü parti serbest",
			path:      "modules/order/internal/application/fetch.go",
			imports:   []string{"github.com/google/uuid"},
			wantCount: 0,
		},
		{
			name:      "infrastructure serbest: pgx import edebilir",
			path:      "modules/order/internal/infrastructure/postgres/repo.go",
			imports:   []string{"github.com/jackc/pgx/v5", "fullentegre/modules/order/internal/domain"},
			wantCount: 0,
		},
		{
			name:      "api serbest: fiber import edebilir",
			path:      "modules/order/internal/api/handler.go",
			imports:   []string{"github.com/gofiber/fiber/v2", "fullentegre/modules/order/internal/application"},
			wantCount: 0,
		},
		{
			name:      "katmansiz dosya denetlenmez",
			path:      "pkg/httpserver/server.go",
			imports:   []string{"github.com/gofiber/fiber/v2", "go.uber.org/zap"},
			wantCount: 0,
		},
		{
			name:      "module.go denetlenmez",
			path:      "modules/order/module.go",
			imports:   []string{"github.com/jackc/pgx/v5/pgxpool", "go.uber.org/zap"},
			wantCount: 0,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := Check(c.path, c.imports)
			if len(got) != c.wantCount {
				t.Fatalf("%d ihlal bulundu, %d bekleniyordu: %v", len(got), c.wantCount, got)
			}
			for _, v := range got {
				if v.File == "" || v.Import == "" || v.Reason == "" {
					t.Errorf("ihlal eksik alan taşıyor: %+v", v)
				}
			}
		})
	}
}

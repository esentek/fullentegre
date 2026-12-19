// ROL:     DRIVEN ADAPTER
//          Komut yazma yolunun (ClaimStatus, SavePackageIf) ve LIKE
//          kaçışının entegrasyon testleri. Gerçek PostgreSQL'e karşı koşar
//          (testcontainers); ADR-0029, 3. seviye.
// KALIP:   -

package postgres_test

import (
	"context"
	"sync"
	"testing"

	"fullentegre/modules/order/internal/application"
	"fullentegre/modules/order/internal/domain"
	"fullentegre/modules/order/internal/infrastructure/postgres"
	"fullentegre/pkg/apperr"
)

// Aynı pakete aynı anda gelen iki hazırlık isteğinden YALNIZ BİRİ durumu
// sahiplenebilmeli; öteki Conflict almalı ve pazaryerine gitmemeli.
func TestClaimStatusLetsOnlyOneConcurrentRequestThrough(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	if err := repo.Upsert(ctx, newOrder(t, 1, 10, seller1, domain.Trendyol, "SIP-1", domain.StatusNew)); err != nil {
		t.Fatalf("yazılamadı: %v", err)
	}

	const n = 8
	var wg sync.WaitGroup
	errs := make([]error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			errs[i] = repo.ClaimStatus(ctx, seller1, domain.PackageID(id(10)),
				domain.StatusNew, domain.StatusReadyToShip)
		}(i)
	}
	wg.Wait()

	ok, conflicts := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
			ok++
		case apperr.IsConflict(err):
			conflicts++
		default:
			t.Errorf("beklenmeyen hata: %v", err)
		}
	}
	if ok != 1 || conflicts != n-1 {
		t.Errorf("1 başarı ve %d çakışma beklendi; %d başarı, %d çakışma", n-1, ok, conflicts)
	}
}

// Başka satıcının paketi sahiplenilemez; var olmayan paket gibi davranılır.
func TestClaimStatusEnforcesOwnership(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	_ = repo.Upsert(ctx, newOrder(t, 1, 10, seller1, domain.Trendyol, "SIP-1", domain.StatusNew))

	err := repo.ClaimStatus(ctx, seller2, domain.PackageID(id(10)),
		domain.StatusNew, domain.StatusReadyToShip)
	if !apperr.IsNotFound(err) {
		t.Errorf("başka satıcının paketi NotFound olmalı: %v", err)
	}
	if p := readPackage(t, repo, id(10)); p.LocalStatus() != domain.StatusNew {
		t.Errorf("durum değişmemeliydi, %s geldi", p.LocalStatus())
	}
}

// Yavaş komut dönene kadar senkron turu paketi ilerletti: komutun sonucu
// yazılmamalı, senkronun yazdığı korunmalı.
func TestSavePackageIfKeepsNewerSyncStatus(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	_ = repo.Upsert(ctx, newOrder(t, 1, 10, seller1, domain.Trendyol, "SIP-1", domain.StatusNew))

	// Komut okuyor ve sahipleniyor.
	o, err := repo.FindOrderByPackage(ctx, seller1, domain.PackageID(id(10)))
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	p := o.Packages()[0]
	channelBefore := p.ChannelStatus()
	if err := p.MarkReadyToShip(); err != nil {
		t.Fatalf("hazırlanamadı: %v", err)
	}
	if err := repo.ClaimStatus(ctx, seller1, p.ID(), domain.StatusNew, domain.StatusReadyToShip); err != nil {
		t.Fatalf("sahiplenilemedi: %v", err)
	}

	// Komut pazaryerindeyken senkron turu paketi kargoya çıkarıyor.
	if _, err := pool.Exec(ctx, `UPDATE orders.packages
		SET local_status = 'in_transit', channel_status = 'Shipped' WHERE id = $1`, id(10)); err != nil {
		t.Fatalf("senkron taklidi: %v", err)
	}

	p.AssignCargo("PKT-ESKI", "KRG-ESKI", "Aras", "")
	saved, err := repo.SavePackageIf(ctx, seller1, p, application.PackageGuard{
		LocalStatus: domain.StatusReadyToShip, ChannelStatus: channelBefore,
	})
	if err != nil {
		t.Fatalf("yazma hatası: %v", err)
	}
	if saved {
		t.Error("eskimiş komut sonucu yazılmamalıydı")
	}
	got := readPackage(t, repo, id(10))
	if got.LocalStatus() != domain.StatusInTransit || got.ChannelStatus() != "Shipped" {
		t.Errorf("senkronun durumu korunmalıydı: %s / %s", got.LocalStatus(), got.ChannelStatus())
	}
	if got.CargoCode() == "KRG-ESKI" {
		t.Error("eskimiş kargo kodu yazılmamalıydı")
	}
}

// Koşul tutuyorsa komutun sonucu yazılıyor.
func TestSavePackageIfWritesWhenUnchanged(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	_ = repo.Upsert(ctx, newOrder(t, 1, 10, seller1, domain.Trendyol, "SIP-1", domain.StatusNew))

	o, _ := repo.FindOrderByPackage(ctx, seller1, domain.PackageID(id(10)))
	p := o.Packages()[0]
	channelBefore := p.ChannelStatus()
	_ = p.MarkReadyToShip()
	if err := repo.ClaimStatus(ctx, seller1, p.ID(), domain.StatusNew, domain.StatusReadyToShip); err != nil {
		t.Fatalf("sahiplenilemedi: %v", err)
	}
	p.AssignCargo("PKT-1", "KRG-1", "Aras", "TRK-1")

	saved, err := repo.SavePackageIf(ctx, seller1, p, application.PackageGuard{
		LocalStatus: domain.StatusReadyToShip, ChannelStatus: channelBefore,
	})
	if err != nil || !saved {
		t.Fatalf("yazılmalıydı: saved=%v err=%v", saved, err)
	}
	got := readPackage(t, repo, id(10))
	if got.LocalStatus() != domain.StatusReadyToShip || got.CargoCode() != "KRG-1" ||
		got.MarketplacePackageID() != "PKT-1" {
		t.Errorf("komut sonucu yazılmadı: %s %q %q",
			got.LocalStatus(), got.CargoCode(), got.MarketplacePackageID())
	}

	// Başka satıcı adına yazma hiçbir satıra dokunmuyor.
	saved, err = repo.SavePackageIf(ctx, seller2, p, application.PackageGuard{
		LocalStatus: domain.StatusReadyToShip, ChannelStatus: channelBefore,
	})
	if err != nil || saved {
		t.Errorf("başka satıcı adına yazılmamalıydı: saved=%v err=%v", saved, err)
	}
}

// Arama metnindeki % ve _ joker değil, harfi harfine aranmalı.
func TestSearchEscapesLikeWildcards(t *testing.T) {
	pool := testPool(t)
	repo := postgres.NewOrderRepo(pool)
	ctx := context.Background()

	_ = repo.Upsert(ctx, newOrder(t, 1, 10, seller1, domain.Trendyol, "SIP_1", domain.StatusNew))
	_ = repo.Upsert(ctx, newOrder(t, 2, 11, seller1, domain.Trendyol, "SIPX1", domain.StatusNew))
	_ = repo.Upsert(ctx, newOrder(t, 3, 12, seller1, domain.Trendyol, "SIP%2", domain.StatusNew))

	cases := []struct {
		name string
		f    application.PackageFilter
		want int
	}{
		{"alt çizgi harfi harfine", application.PackageFilter{
			SellerID: seller1, MarketplaceOrderNo: "SIP_1"}, 1},
		{"yüzde harfi harfine", application.PackageFilter{
			SellerID: seller1, MarketplaceOrderNo: "%"}, 1},
		{"yalnız yüzde müşteri adında", application.PackageFilter{
			SellerID: seller1, CustomerName: "%"}, 0},
		{"yalnız alt çizgi ürün adında", application.PackageFilter{
			SellerID: seller1, ProductName: "_"}, 0},
		{"ters bölü", application.PackageFilter{
			SellerID: seller1, CustomerName: `\`}, 0},
		{"normal arama çalışıyor", application.PackageFilter{
			SellerID: seller1, CustomerName: "Ali"}, 3},
	}
	for _, d := range cases {
		t.Run(d.name, func(t *testing.T) {
			got, err := repo.ListPackages(ctx, d.f)
			if err != nil {
				t.Fatalf("sorgu hatası: %v", err)
			}
			n := 0
			for _, o := range got {
				n += len(o.Packages())
			}
			if n != d.want {
				t.Errorf("%d paket beklendi, %d geldi", d.want, n)
			}
		})
	}
}

// ROL:     COMPOSITION
//          SyncTargets'ın birim testi: pasife alınmış iş ortağı adına
//          senkron turu kurulmadığını sınar.
// KALIP:   -

package order

import (
	"context"
	"testing"

	"fullentegre/modules/order/internal/application"
	"fullentegre/modules/order/internal/domain"
)

type fakeSellerDirectory struct{ list []application.Seller }

func (f fakeSellerDirectory) ListSellers(context.Context) ([]application.Seller, error) {
	return f.list, nil
}

func (f fakeSellerDirectory) Credentials(context.Context, string, domain.Marketplace) (map[string]string, error) {
	return map[string]string{}, nil
}

func TestSyncTargetsSkipsInactiveSellers(t *testing.T) {
	m := &Module{
		fetchers: map[domain.Marketplace]application.OrderFetcher{
			domain.Trendyol: nil,
		},
		sellers: fakeSellerDirectory{list: []application.Seller{
			{ID: "aktif", Active: true, Marketplaces: []domain.Marketplace{domain.Trendyol}},
			{ID: "pasif", Active: false, Marketplaces: []domain.Marketplace{domain.Trendyol}},
		}},
	}

	targets, err := m.SyncTargets(context.Background())
	if err != nil {
		t.Fatalf("hedefler okunamadı: %v", err)
	}
	if len(targets) != 1 || targets[0].SellerID != "aktif" {
		t.Errorf("yalnız aktif satıcı hedef olmalıydı, %+v geldi", targets)
	}
}

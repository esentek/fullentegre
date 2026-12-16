// ROL:     DRIVEN ADAPTER
//          application/port.go'daki MarketplaceDirectory port'unu, Hesap
//          Bağlantıları modülünün gateway metoduyla karşılar (ADR-0012).
//
//          Katalog bağlantı TABLOSUNA bakmıyor (ADR-0016); yalnız o
//          modülün dışa açık yüzünü çağırıyor.
// KALIP:   Adapter (GoF, yapısal) + Facade

package gateway

import (
	"context"
	"sort"

	"fullentegre/modules/account"
)

// MarketplaceDirectory, satıcının bağlı pazaryerlerini Hesap Bağlantıları
// modülünden alır.
type MarketplaceDirectory struct {
	accounts *account.Module
}

func NewMarketplaceDirectory(a *account.Module) *MarketplaceDirectory {
	return &MarketplaceDirectory{accounts: a}
}

// Connected, satıcının doğrulanmış pazaryeri bağlantılarını verir.
//
// SIRALI DÖNÜYOR: eşleşme çiplerinin sırası ekranda sabit kalsın. Sırasız
// dönse aynı kategori iki açılışta iki farklı sırada görünürdü.
func (d *MarketplaceDirectory) Connected(ctx context.Context,
	sellerID string) ([]string, error) {

	if d.accounts == nil || sellerID == "" {
		return nil, nil
	}

	connections, err := d.accounts.ListConnectedPlatforms(ctx, []string{sellerID})
	if err != nil {
		return nil, err
	}

	// Aynı pazaryeri iki kez dönmüyor: bir satıcının bir pazaryerinde
	// birden çok bağlantısı olabiliyor.
	seen := make(map[string]bool, len(connections))
	out := make([]string, 0, len(connections))
	for _, b := range connections {
		if seen[b.Platform] {
			continue
		}
		seen[b.Platform] = true
		out = append(out, b.Platform)
	}

	sort.Strings(out)
	return out, nil
}

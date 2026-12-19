// ROL:     DRIVEN ADAPTER
//          application/port.go'daki SellerDirectory port'unu, partners ve
//          account modüllerinin gateway metotlarıyla karşılar (ADR-0012).
//
//          Sipariş modülü başka modülün TABLOSUNA bakmıyor (ADR-0016);
//          yalnız o modülün dışa açık yüzünü çağırıyor.
// KALIP:   Adapter (GoF, yapısal) + Facade

package gateway

import (
	"context"

	"fullentegre/modules/account"
	"fullentegre/modules/order/internal/application"
	"fullentegre/modules/order/internal/domain"
	"fullentegre/modules/partners"
)

// SellerDirectory, satıcı listesini İKİ MODÜLÜN KESİŞİMİNDEN kurar:
//
//	partners  ->  kanal satici adi olan is ortaklari
//	account   ->  dogrulanmis pazaryeri baglantisi olanlar
//
// Bir iş ortağı sipariş panelinde ancak ikisi de varsa görünüyor: adı
// olmayan sekmede yazılamaz, bağlantısı olmayanın siparişi çekilemez.
type SellerDirectory struct {
	partners *partners.Module
	accounts *account.Module
}

func NewSellerDirectory(p *partners.Module, a *account.Module) *SellerDirectory {
	return &SellerDirectory{partners: p, accounts: a}
}

func (d *SellerDirectory) ListSellers(ctx context.Context) ([]application.Seller, error) {
	all, err := d.partners.ListAllPartners(ctx)
	if err != nil {
		return nil, err
	}

	ids := make([]string, 0, len(all))
	for _, p := range all {
		ids = append(ids, p.ID)
	}

	connected, err := d.accounts.ListConnectedPlatforms(ctx, ids)
	if err != nil {
		return nil, err
	}

	byPartner := map[string][]domain.Marketplace{}
	for _, c := range connected {
		byPartner[c.BusinessPartnerID] = append(byPartner[c.BusinessPartnerID],
			domain.Marketplace(c.Platform))
	}

	// Sıra partners'tan geliyor: firma kaydı orada ilk sırada.
	out := make([]application.Seller, 0, len(all))
	for _, p := range all {
		mps, ok := byPartner[p.ID]
		if !ok {
			continue // bağlantısı yok; sipariş paneli sekmesi de yok
		}
		out = append(out, application.Seller{
			ID:           p.ID,
			ChannelName:  p.ChannelSellerName,
			Title:        p.Title,
			IsOwner:      p.Role == "owner",
			Marketplaces: mps,
			Active:       p.Active,
		})
	}
	return out, nil
}

func (d *SellerDirectory) Credentials(ctx context.Context, sellerID string, mp domain.Marketplace) (map[string]string, error) {
	return d.accounts.ResolveCredentials(ctx, sellerID, string(mp))
}

var _ application.SellerDirectory = (*SellerDirectory)(nil)

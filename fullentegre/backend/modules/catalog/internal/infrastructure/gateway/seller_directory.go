// ROL:     DRIVEN ADAPTER
//          application/port.go'daki SellerDirectory port'unu, partners
//          modülünün gateway metotlarıyla karşılar (ADR-0012).
// KALIP:   Adapter (GoF, yapısal) + Facade

package gateway

import (
	"context"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/partners"
)

// SellerDirectory, satıcı hesaplarının listesini İş ortakları modülünden
// alır.
//
// NEDEN KATALOG'UN KENDİ UCU VAR: kalem bir satıcıya ait (ADR-0036) ve
// Kalemler ekranı işe başlamak için satıcı listesine ihtiyaç duyuyor. Sipariş
// modülünün `/orders/sellers` ucu bu işi göremiyor, iki sebepten:
//
//  1. O uç `panel.siparisler` izninin arkasında. Yalnız `panel.urun` izni
//     olan kullanıcı listeyi alamaz ve Kalemler ekranı boş açılır.
//  2. O uç yalnız DOĞRULANMIŞ PAZARYERİ BAĞLANTISI olan satıcıları veriyor —
//     sipariş sekmeleri için doğru ölçüt. Kalem için değil: pazaryerine hiç
//     bağlanmamış bir satıcının da kalemi olur.
//
// Liste firmanın kendisi ve kanal satıcılarından oluşuyor; sırada firma
// kaydı önce geliyor (partners.ListAllPartners böyle veriyor).
type SellerDirectory struct {
	partners *partners.Module
}

func NewSellerDirectory(p *partners.Module) *SellerDirectory {
	return &SellerDirectory{partners: p}
}

// List, satıcı hesaplarını döndürür.
//
// Kanal satıcı adı varsa o yazılıyor, yoksa unvana düşülüyor: liste adsız
// satır göstermemek zorunda.
func (d *SellerDirectory) List(ctx context.Context) ([]application.NamedRecord, error) {
	records, err := d.partners.ListAllPartners(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]application.NamedRecord, 0, len(records))
	for _, k := range records {
		name := k.ChannelSellerName
		if name == "" {
			name = k.Title
		}
		out = append(out, application.NamedRecord{ID: k.ID, Name: name})
	}
	return out, nil
}

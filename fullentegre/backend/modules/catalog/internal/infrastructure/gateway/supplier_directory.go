// ROL:     DRIVEN ADAPTER
//          application/port.go'daki SupplierDirectory port'unu, partners
//          modülünün gateway metotlarıyla karşılar (ADR-0012).
//
//          Katalog başka modülün TABLOSUNA bakmıyor (ADR-0016); yalnız o
//          modülün dışa açık yüzünü çağırıyor. Kalıp
//          order/.../gateway/seller_directory.go'dan geliyor.
// KALIP:   Adapter (GoF, yapısal) + Facade

package gateway

import (
	"context"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/partners"
)

// SupplierDirectory, tedarikçi listesini İş ortakları modülünden alır.
//
// Katalog kendi tedarikçi tablosunu AÇMIYOR. Sebebi context map'te yazılı:
// tedarikçi İş ortakları'na ait ("müşteri, tedarikçi, cari tanımı"). Katalog
// kendi kaydını açarsa aynı firma iki yerde iki ayrı kayıt olur ve her
// hareket satırı yanlış olana işaret eder; geri almak her hareket satırına
// dokunmak demek.
type SupplierDirectory struct {
	partners *partners.Module
}

func NewSupplierDirectory(p *partners.Module) *SupplierDirectory {
	return &SupplierDirectory{partners: p}
}

// List, FİRMANIN tedarikçilerini döndürür.
//
// Satıcı başına değil: iş ortağı kaydı firma çapında (partners şemasında
// seller_id yok). Her kurulum tek bir firmaya ait.
func (d *SupplierDirectory) List(ctx context.Context) ([]application.NamedRecord, error) {
	records, err := d.partners.ListSuppliers(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]application.NamedRecord, 0, len(records))
	for _, k := range records {
		out = append(out, application.NamedRecord{ID: k.ID, Name: k.Title})
	}
	return out, nil
}

// Create, yalnız ad ile tedarikçi açar.
//
// Diğer bilgiler (vergi dairesi, adres, iletişim) kendi yönetim ekranından
// tamamlanıyor. Amaç ekran değiştirmeden fiş girebilmek: teslimat gelmiş,
// tedarikçi listede yok ve kullanıcı akışı kesmeden devam etmek zorunda.
func (d *SupplierDirectory) Create(ctx context.Context, name string) (application.NamedRecord, error) {
	record, err := d.partners.CreateSupplier(ctx, name)
	if err != nil {
		return application.NamedRecord{}, err
	}
	return application.NamedRecord{ID: record.ID, Name: record.Title}, nil
}

// Names, verilen tedarikçilerin adlarını döndürür.
func (d *SupplierDirectory) Names(ctx context.Context, supplierIDs []string) (map[string]string, error) {
	out := map[string]string{}
	if len(supplierIDs) == 0 {
		return out, nil
	}

	// Liste tek çağrıyla alınıp eşleniyor: kimlik başına ayrı gateway
	// çağrısı atmak on satırlı fişte on çağrı demek.
	records, err := d.partners.ListSuppliers(ctx)
	if err != nil {
		return nil, err
	}
	requested := make(map[string]struct{}, len(supplierIDs))
	for _, id := range supplierIDs {
		requested[id] = struct{}{}
	}
	for _, k := range records {
		if _, exists := requested[k.ID]; exists {
			out[k.ID] = k.Title
		}
	}
	return out, nil
}

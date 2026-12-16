// ROL:     COMPOSITION
//          Katalog'un Listeleme'ye açtığı yüz: ilan için ürün tarifi
//          (ADR-0012, ADR-0016, ADR-0055 §2).
// KALIP:   Facade (GoF, yapısal)

package catalog

import (
	"context"

	"fullentegre/modules/catalog/internal/domain"
)

// ListingProduct, ilan için gereken ürün tarifi.
//
// KATALOG'UN DOMAIN TİPİ DEĞİL, DIŞA AÇIK BİR KOPYA. İki sebeple:
//
//   - `internal/` dışarıdan görünmüyor; Listeleme o tipi import
//     edemezdi (ADR-0004).
//   - Görünse bile ETMEMELİ: Katalog'un ürününde Listeleme'yi hiç
//     ilgilendirmeyen alanlar var — kalem bağı, reçete, üretim kaydı.
//     Onları taşımak, bir context'in bilmemesi gerekeni bilmesi demek.
//
// PARA VE MİKTAR METİN: iki context aynı değer nesnesini paylaşmıyor
// (ADR-0055 §2). Metin, kuruşu kaybetmeyen ortak dil.
type ListingProduct struct {
	ID       string
	SellerID string

	// OwnerPartnerID, ürünün sahibi firma (ADR-0048).
	OwnerPartnerID string

	Title       string
	Description string

	// BrandName, markanın BİZDEKİ adı. Pazaryerindeki karşılığını
	// Listeleme'nin marka çözücüsü buluyor.
	BrandName string

	// GroupCode, varyantları pazaryerinde tek ilan kartında toplayan
	// model kodu. Katalog üretiyor ve bir daha değiştirmiyor; değişirse
	// kanal kartı bölünüyor ve eski karttaki yorumlar, puanlar, arama
	// sıralaması kopuyor.
	GroupCode  string
	SystemCode string

	CategoryID string

	// ImageURLs, HERKESE AÇIK ADRESE ÇEVRİLMİŞ görseller.
	//
	// ADRESİ KATALOG ÇÖZÜYOR ve bu bilerek böyle: görsel Katalog'un
	// verisi, yerel dosya asıl kaynak ve adres tek kullanımlık
	// (change 19 · 9. karar). Listeleme o dosyaya hiç dokunmuyor.
	//
	// ÇEVRİLEMEYEN GÖRSEL ATLANIYOR: bir adresin üretilememesi bütün
	// tarifi durdurmaz. Hiç görsel gitmezse pazaryeri bunu kendi hata
	// metniyle söylüyor.
	ImageURLs []string

	Variants []ListingVariant
}

// ListingVariant, ilanlanacak varyantın dışa açık hâli.
type ListingVariant struct {
	ID       string
	Position int

	// Label, kullanıcının yazdığı etiket. Hiçbir pazaryerine gitmiyor
	// (ADR-0049); Listeleme onu yalnız ekranda gösteriyor.
	Label string

	Barcode     string
	MerchantSKU string

	// Fiyatlar ve stok METİN: boş metin "değer yok" demek.
	ListPrice string
	SalePrice string
	VATRate   string

	// Stock, varyantın ELLE GİRİLMİŞ stoğu (ADR-0050): pazaryerine
	// bildirilecek adet, depodaki miktar değil.
	Stock string
}

// ProductForListing, ürünün ilan için gereken tarifini verir.
//
// KAYIT SAHİPLİĞİ (ADR-0036): sorgu satıcı kimliğiyle birlikte
// çalışıyor. Başka firmanın ürünü istenirse Katalog'un kendi hatası
// dönüyor ve "yok" ile "senin değil" ayrımı bozulmuyor.
func (m *Module) ProductForListing(ctx context.Context,
	sellerID, productID string) (*ListingProduct, error) {

	p, err := m.products.FindByID(ctx, sellerID, productID)
	if err != nil {
		return nil, err
	}

	out := &ListingProduct{
		ID:             p.ID,
		SellerID:       p.SellerID,
		OwnerPartnerID: p.OwnerPartnerID,
		Title:          p.Title,
		Description:    p.Description,
		// MARKA ADI: `BrandID` alanı markanın adını taşıyor.
		BrandName:  p.BrandID,
		GroupCode:  p.GroupCode,
		SystemCode: p.SystemCode,
		CategoryID: p.CategoryID,
		ImageURLs:  m.listingImageURLs(ctx, p),
		Variants:   make([]ListingVariant, 0, len(p.Variants)),
	}

	for _, v := range p.Variants {
		out.Variants = append(out.Variants, ListingVariant{
			ID:          v.ID,
			Position:    v.Position,
			Label:       v.Label,
			Barcode:     v.Barcode,
			MerchantSKU: v.MerchantSKU,
			ListPrice:   paraMetni(v.ListPrice),
			SalePrice:   paraMetni(v.SalePrice),
			VATRate:     paraMetni(v.VATRate),
			Stock:       miktarMetni(v.Stock),
		})
	}
	return out, nil
}

// listingImageURLs, ürün görsellerini herkese açık adrese çevirir.
//
// GÖRSEL DEPOSU YOKSA BOŞ DÖNÜYOR: taşıyıcısız bir kurulumda adres
// üretilemiyor ve bu gönderimi durdurmak için sebep değil.
func (m *Module) listingImageURLs(ctx context.Context,
	p *domain.Product) []string {

	if m.images == nil {
		return nil
	}
	out := make([]string, 0, len(p.Images))
	for _, img := range p.Images {
		url, err := m.images.PublicURL(ctx, img.LocalPath)
		if err != nil || url == "" {
			continue
		}
		out = append(out, url)
	}
	return out
}

// paraMetni, para değerini metne çevirir. Boşsa boş metin.
func paraMetni(m *domain.Money) string {
	if m == nil {
		return ""
	}
	return m.String()
}

// miktarMetni, miktarı metne çevirir. Boşsa boş metin.
func miktarMetni(q *domain.Quantity) string {
	if q == nil {
		return ""
	}
	return q.String()
}

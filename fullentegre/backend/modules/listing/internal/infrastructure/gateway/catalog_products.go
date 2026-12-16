// ROL:     DRIVEN ADAPTER
//          application/port.go'daki CatalogProducts outbound port'unu
//          Katalog modülünün dışa açık yüzüyle karşılar (ADR-0012,
//          ADR-0016, ADR-0055 §2).
// KALIP:   Adapter (GoF, yapısal) + Anti-Corruption Layer (DDD)
//
//          ÇEVİRİ BURADA OLUYOR: Katalog'un ürün tarifi bu katmanda
//          Listeleme'nin kendi tipine dönüşüyor. Çeviri olmasaydı
//          Katalog'un modeli Listeleme'nin içine sızardı ve bir
//          tarafta yapılan değişiklik ötekini kırardı.

package gateway

import (
	"context"

	"fullentegre/modules/catalog"
	"fullentegre/modules/listing/internal/domain"
)

// catalogReader, Katalog modülünün bu gateway'in kullandığı tek metodu.
//
// MODÜLÜN TAMAMINA BAĞLANILMIYOR: burada istenen tek şey ilan için ürün
// tarifi. Dar arayüz, testte taklit etmeyi de kolaylaştırıyor.
type catalogReader interface {
	ProductForListing(ctx context.Context, sellerID, productID string) (
		*catalog.ListingProduct, error)
}

// CatalogProducts, ilanlanacak ürünün tarifini Katalog'dan okur.
type CatalogProducts struct {
	catalog catalogReader
}

func NewCatalogProducts(c catalogReader) *CatalogProducts {
	return &CatalogProducts{catalog: c}
}

// ForListing, ürünün ilan için gereken tarifini verir.
//
// ÜRÜN BULUNAMAZSA KATALOG'UN HATASI OLDUĞU GİBİ GEÇİYOR: "başka
// firmanın ürünü" ile "ürün yok" ayrımını Katalog yapıyor ve o ayrım
// burada bozulmamalı (ADR-0036).
func (g *CatalogProducts) ForListing(ctx context.Context,
	sellerID, productID string) (*domain.ListedProduct, error) {

	p, err := g.catalog.ProductForListing(ctx, sellerID, productID)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, domain.ErrItemNotFound()
	}

	out := &domain.ListedProduct{
		ID:             p.ID,
		SellerID:       p.SellerID,
		OwnerPartnerID: p.OwnerPartnerID,
		Title:          p.Title,
		Description:    p.Description,
		BrandName:      p.BrandName,
		GroupCode:      p.GroupCode,
		SystemCode:     p.SystemCode,
		CategoryID:     p.CategoryID,
		ImageURLs:      p.ImageURLs,
		Variants:       make([]domain.ListedVariant, 0, len(p.Variants)),
	}

	for _, v := range p.Variants {
		out.Variants = append(out.Variants, domain.ListedVariant{
			ID:          v.ID,
			Position:    v.Position,
			Label:       v.Label,
			Barcode:     v.Barcode,
			MerchantSKU: v.MerchantSKU,
			// PARA VE MİKTAR YENİDEN KURULUYOR: Katalog metin olarak
			// veriyor, Listeleme kendi değer nesnesine çeviriyor.
			// İki context aynı tipi paylaşmıyor (ADR-0055 §2).
			ListPrice: paraCevir(v.ListPrice),
			SalePrice: paraCevir(v.SalePrice),
			VATRate:   paraCevir(v.VATRate),
			Stock:     miktarCevir(v.Stock),
		})
	}
	return out, nil
}

// paraCevir, metin hâlindeki parayı Listeleme'nin değer nesnesine
// çevirir.
//
// ÇEVRİLEMEYEN DEĞER BOŞ DÖNÜYOR, hata değil: alan Katalog'da zaten
// doğrulanmış. Burada hata döndürmek, aynı kuralı iki context'te iki kez
// işletmek olurdu.
func paraCevir(text string) *domain.Money {
	if text == "" {
		return nil
	}
	m, err := domain.ParseMoney(text)
	if err != nil {
		return nil
	}
	return &m
}

// miktarCevir, metin hâlindeki miktarı değer nesnesine çevirir.
func miktarCevir(text string) *domain.Quantity {
	if text == "" {
		return nil
	}
	q, err := domain.ParseQuantity(text)
	if err != nil {
		return nil
	}
	return &q
}

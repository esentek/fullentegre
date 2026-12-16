// ROL:     COMPOSITION
//          Katalog'un Listeleme'ye açtığı ikinci yüz: bir kodun hangi
//          varyant olduğu (ADR-0012, ADR-0016, ADR-0055 §2).
// KALIP:   Facade (GoF, yapısal)

package catalog

import (
	"context"
)

// ListingVariantMatch, bir barkod ya da satıcı kodunun bizdeki
// karşılığı.
//
// KATALOG'UN DOMAIN TİPİ DEĞİL, DIŞA AÇIK BİR KOPYA: `internal/`
// dışarıdan görünmüyor (ADR-0004) ve görünse bile Listeleme'nin
// varyantın kalem bağını, reçetesini ya da stok defterini bilmesi
// gerekmiyor.
type ListingVariantMatch struct {
	ProductID string
	VariantID string

	// Barcode ve MerchantSKU, varyantın BİZDEKİ kodları.
	//
	// İKİSİ DE DÖNÜYOR: çağıran hangi alanın tuttuğunu ekrana yazıyor.
	// "Neden bu ürün öneriliyor" sorusunun cevabı o alan.
	Barcode     string
	MerchantSKU string
}

// VariantsByCodes, verilen kodların hangi varyanta karşılık geldiğini
// verir (change 20 · 11.3).
//
// NEDEN BU METOT VAR: pazaryerinden çekilen ilanın bizde karşılığı olup
// olmadığı yalnız koddan anlaşılıyor. Listeleme kodu biliyor, o kodun
// hangi varyant olduğunu bilmiyor — varyant Katalog'un verisi ve iki
// context birbirinin tablosunu okumuyor (ADR-0055 §2).
//
// ProductForListing'DEN AYRI: öteki "şu ürünü tarif et" diyor, bu "şu
// kod bizde var mı" diye soruyor. İkisi tek metotta toplansaydı, yalnız
// tarif isteyen çağıran kod aramasını da taşımak zorunda kalırdı.
//
// KAYIT SAHİPLİĞİ (ADR-0036): sorgu satıcı kimliğiyle birlikte
// çalışıyor; başka firmanın varyantı dönmüyor.
//
// BULUNAMAYAN KOD SONUÇTA YOK, hata değil: pazaryerindeki ilanın bizde
// karşılığı olmaması zaten beklenen durum — bu işin bütün sebebi o.
func (m *Module) VariantsByCodes(ctx context.Context, sellerID string,
	codes []string) ([]ListingVariantMatch, error) {

	rows, err := m.products.VariantsByCodes(ctx, sellerID, codes)
	if err != nil {
		return nil, err
	}

	out := make([]ListingVariantMatch, 0, len(rows))
	for _, v := range rows {
		out = append(out, ListingVariantMatch{
			ProductID:   v.ProductID,
			VariantID:   v.VariantID,
			Barcode:     v.Barcode,
			MerchantSKU: v.MerchantSKU,
		})
	}
	return out, nil
}

// ListingProductSummary, bağlı ana ürünün listede gösterilen özeti.
//
// `ListingProduct`'TAN AYRI VE BİLEREK DAR: ilan listesi satır başına
// yalnız "bağlı ana ürün" sütununu dolduruyor. Tam tarif
// döndürülseydi her satır için varyantlar, görseller ve çözülmüş
// adresler taşınırdı — yüz satırlık bir sayfada yüz kat gereksiz iş.
type ListingProductSummary struct {
	ID    string
	Title string

	// ImageURL, ilk görselin GÖSTERİLEBİLİR adresi. Boş olabilir:
	// hazır adres yoksa yenisi ÜRETİLMİYOR (herkese açık adres tek
	// kullanımlık ve onu üretmek gönderim akışının işi).
	ImageURL string

	// VariantCount, ürünün kaç varyantı olduğu.
	VariantCount int
}

// ProductSummariesByIDs, verilen ürünlerin özetini verir
// (change 20 · "Satıcı / Pazaryeri Ürünleri" ekranı).
//
// NEDEN BU METOT VAR: ilan satırının yanında "bağlı ana ürün" yazıyor
// ve ürün Katalog'un verisi — iki context birbirinin tablosunu
// okumuyor (ADR-0055 §2). Listeleme ürün kimliğini biliyor, adını
// bilmiyor.
//
// KAYIT SAHİPLİĞİ (ADR-0036): sorgu satıcı kimliğiyle birlikte
// çalışıyor.
//
// BULUNAMAYAN ÜRÜN SONUÇTA YOK, hata değil: çağıran onu boş başlık
// sayıyor ve ekran kimliği gösteriyor. Hata döndürmek, silinmiş tek
// bir ürün yüzünden bütün listeyi kapatmak olurdu.
func (m *Module) ProductSummariesByIDs(ctx context.Context,
	sellerID string, productIDs []string) (
	[]ListingProductSummary, error) {

	rows, err := m.products.SummariesByIDs(ctx, sellerID, productIDs)
	if err != nil {
		return nil, err
	}

	out := make([]ListingProductSummary, 0, len(rows))
	for _, p := range rows {
		out = append(out, ListingProductSummary{
			ID:           p.ID,
			Title:        p.Title,
			ImageURL:     p.ImageURL,
			VariantCount: p.VariantCount,
		})
	}
	return out, nil
}

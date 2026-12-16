// ROL:     DOMAIN
//          Varyant, grup kodu, kanal yayını ve öznitelik kurallarının
//          testi (change 19). Veritabanı ve üçüncü parti kullanmıyor.
// KALIP:   -

package domain_test

import (
	"testing"

	"fullentegre/modules/catalog/internal/domain"
)

// ── Varyant ───────────────────────────────────────────────────────────────

// VARYANTSIZ ÜRÜN YOK.
//
// Bu testin kırılması, satılacak bir şeyi olmayan ürünün kaydedilebilmesi
// demek. Kanaldaki ilan varyanta bağlanıyor; varyantı olmayan ürün hiçbir
// kanala gönderilemiyor ve kullanıcı bunu ancak gönderim anında fark
// ediyor.
// birKalemBagi, testlerin zorunlu kalem bağını doldurur (ADR-0049 §1).
func birKalemBagi() []domain.ProductItemLink {
	q, _ := domain.ParseQuantity("1")
	return []domain.ProductItemLink{
		{ID: "bag-1", ItemID: "kalem-1", Quantity: q},
	}
}

func TestVariantSetRejectsEmpty(t *testing.T) {
	t.Parallel()

	if err := domain.ValidateVariantSet(nil); err == nil {
		t.Fatalf("varyantsız ürün kabul edildi")
	}
}

// AYNI ÜRÜNDE AYNI BARKOD İKİ KEZ OLAMAZ.
//
// Bu testin kırılması, sipariş geldiğinde hangi varyantın çıkacağının
// bilinememesi demek: kanal bize barkodu gönderiyor ve biz varyantı ondan
// buluyoruz.
func TestVariantSetRejectsDuplicateBarcode(t *testing.T) {
	t.Parallel()

	variants := []domain.ProductVariant{
		{ID: "v1", Position: 1, Barcode: "8690000000001",
			Items: birKalemBagi()},
		{ID: "v2", Position: 2, Barcode: "8690000000001",
			Items: birKalemBagi()},
	}
	if err := domain.ValidateVariantSet(variants); err == nil {
		t.Fatalf("aynı barkod iki varyantta kabul edildi")
	}
}

// BOŞ BARKOD ÇAKIŞMA SAYILMIYOR.
//
// Barkod bir kanalda zorunlu değil; iki varyantın da barkodu boş
// bırakılabiliyor ve bu bir çakışma değil.
func TestVariantSetAllowsEmptyBarcodeTwice(t *testing.T) {
	t.Parallel()

	variants := []domain.ProductVariant{
		{ID: "v1", Position: 1, Items: birKalemBagi()},
		{ID: "v2", Position: 2, Items: birKalemBagi()},
	}
	if err := domain.ValidateVariantSet(variants); err != nil {
		t.Fatalf("boş barkodlu iki varyant reddedildi: %v", err)
	}
}

// İNDİRİMSİZ FİYAT İNDİRİMLİDEN KÜÇÜK OLAMAZ.
//
// Üç kanal bunu kuralla zorluyor, dördüncüsü de pratikte kabul etmiyor.
// Burada reddetmek, gönderimde reddedilmekten iyi: kullanıcı yazarken
// görüyor, günler sonra kanal panelinde değil.
func TestVariantRejectsListPriceBelowSale(t *testing.T) {
	t.Parallel()

	list, _ := domain.ParseMoney("50")
	sale, _ := domain.ParseMoney("100")

	_, err := domain.NewProductVariant(domain.NewVariantRequest{
		SellerID: sellerID, Position: 1,
		ListPrice: &list, SalePrice: &sale,
		Items: birKalemBagi(),
	})
	if err == nil {
		t.Fatalf("indirimsiz fiyat indirimliden küçükken kabul edildi")
	}
}

// BARKODUN ORTASINDAKİ BOŞLUK TEMİZLENİYOR.
//
// Bir kanal boşluklu barkodu sessizce birleştirip kaydediyor. Biz
// temizlemezsek bizdeki barkod ile kanaldaki ayrışır ve sonraki stok ve
// fiyat güncellemeleri o ürünü bulamaz.
func TestVariantStripsSpacesFromBarcode(t *testing.T) {
	t.Parallel()

	v, err := domain.NewProductVariant(domain.NewVariantRequest{
		SellerID: sellerID, Position: 1, Barcode: "869 000 0000 001",
		Items: birKalemBagi(),
	})
	if err != nil {
		t.Fatalf("varyant kurulamadı: %v", err)
	}
	if v.Barcode != "8690000000001" {
		t.Fatalf("barkod temizlenmedi: %q", v.Barcode)
	}
}

// SİLME SONRASI SIRA YENİDEN NUMARALANIYOR.
//
// Üç varyanttan ortadaki silinince kalanlar 1 ve 3 olurdu; ekranda
// "Varyant 3" diye iki numaralı bir şey görünürdü.
func TestRenumberVariantsClosesGaps(t *testing.T) {
	t.Parallel()

	renumbered := domain.RenumberVariants([]domain.ProductVariant{
		{ID: "v1", Position: 1},
		{ID: "v3", Position: 3},
	})
	if renumbered[0].Position != 1 || renumbered[1].Position != 2 {
		t.Fatalf("sıra kapanmadı: %d, %d",
			renumbered[0].Position, renumbered[1].Position)
	}
}

// ── Grup kodu ─────────────────────────────────────────────────────────────

// İKİ AYRI ÜRÜN AYNI GRUP KODUNU ALMIYOR.
//
// Bu testin kırılması, kanalda iki ayrı ürünün TEK KARTTA BİRLEŞMESİ
// demek. Müşteri tek kart görür, içinde birbiriyle ilgisiz iki ürün
// seçenek olarak durur. Daha önce kullanılan sistem uzun bir kodu ilk on
// karaktere kestiği için tam bunu yaşıyordu.
func TestGroupCodeDiffersForDifferentProducts(t *testing.T) {
	t.Parallel()

	a := domain.GenerateGroupCode("01a23064-48e9-7687-885d-de3ea9a0894f")
	b := domain.GenerateGroupCode("01a23064-48e9-7687-885d-de3ea9a0894e")
	if a == b {
		t.Fatalf("iki ürün aynı grup kodunu aldı: %q", a)
	}
}

// GRUP KODU AYNI TOHUMA HEP AYNI SONUCU VERİYOR.
//
// Kod kanal kartının kimliği; ürün her kaydedildiğinde değişseydi kart
// bölünür ve eski karttaki yorumlar kopardı.
func TestGroupCodeIsStable(t *testing.T) {
	t.Parallel()

	seed := "01a23064-48e9-7687-885d-de3ea9a0894f"
	if domain.GenerateGroupCode(seed) != domain.GenerateGroupCode(seed) {
		t.Fatalf("aynı tohum iki farklı kod üretti")
	}
}

// GRUP KODU EN DAR KANAL SINIRINA SIĞIYOR.
func TestGroupCodeFitsChannelLimit(t *testing.T) {
	t.Parallel()

	code := domain.GenerateGroupCode("herhangi-bir-urun-kimligi")
	if len(code) != domain.GroupCodeLength {
		t.Fatalf("grup kodu uzunluğu %d, %d bekleniyordu",
			len(code), domain.GroupCodeLength)
	}
	if !domain.IsValidGroupCode(code) {
		t.Fatalf("üretilen kod geçersiz: %q", code)
	}
}

// KARIŞAN HARFLER KULLANILMIYOR.
//
// Kod ekranda görünüyor ve kullanıcı kanal panelinde arayabiliyor;
// "0 mı O mu" sorusu orada zaman kaybettiriyor.
func TestGroupCodeAvoidsAmbiguousCharacters(t *testing.T) {
	t.Parallel()

	for _, seed := range []string{"a", "bb", "ccc", "urun-1", "urun-2"} {
		code := domain.GenerateGroupCode(seed)
		for _, r := range code {
			switch r {
			case '0', '1', 'I', 'O', 'l':
				t.Fatalf("karışan harf kullanıldı: %q (%q)", string(r), code)
			}
		}
	}
}

// ROL:     DRIVEN ADAPTER
//          Kanal adaptörlerinin testleri: alan kuralları, öznitelik
//          şeması çözümlemesi, katalog barkod sorgusu ve marka
//          çözümlemesi.
//
//          SAHTE HTTP SUNUCUSUYLA KOŞUYOR (httptest): gerçek pazaryerine
//          istek atılmıyor. Kural testlerinin ağ ile hiç işi yok; onlar
//          sunucusuz koşuyor.
// KALIP:   -

package channel_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/domain"
	"fullentegre/modules/listing/internal/infrastructure/channel"
	"fullentegre/pkg/httpclient"
)

// ── Yardımcılar ───────────────────────────────────────────────────────

// fakeTransport, httpclient yerine geçiyor: devre kesici ve hız sınırı
// testte gereksiz.
type fakeTransport struct{}

func (fakeTransport) Do(_ context.Context, _ httpclient.Key,
	req *http.Request) (*http.Response, error) {
	return http.DefaultClient.Do(req)
}

// PORT UYUMU DERLEME ANINDA KANITLANIYOR: adaptör port'un bir metodunu
// kaybederse test koşmadan derleme kırılıyor.
var (
	_ application.ChannelFieldRules = (*channel.TrendyolRules)(nil)
	_ application.ChannelFieldRules = (*channel.HepsiburadaRules)(nil)
	_ application.ChannelFieldRules = (*channel.N11Rules)(nil)
	_ application.ChannelFieldRules = (*channel.PazaramaRules)(nil)

	_ application.ChannelAttributeSource = (*channel.TrendyolAttributeSource)(nil)
	_ application.ChannelAttributeSource = (*channel.HepsiburadaAttributeSource)(nil)
	_ application.ChannelAttributeSource = (*channel.N11AttributeSource)(nil)
	_ application.ChannelAttributeSource = (*channel.PazaramaAttributeSource)(nil)

	_ application.ChannelCatalogQuery = (*channel.TrendyolCatalogQuery)(nil)
	_ application.ChannelCatalogQuery = (*channel.HepsiburadaCatalogQuery)(nil)
	_ application.ChannelCatalogQuery = (*channel.N11CatalogQuery)(nil)
	_ application.ChannelCatalogQuery = (*channel.PazaramaCatalogQuery)(nil)

	_ channel.BrandResolver = (*channel.TrendyolBrandResolver)(nil)
	_ channel.BrandResolver = (*channel.HepsiburadaBrandResolver)(nil)
	_ channel.BrandResolver = (*channel.N11BrandResolver)(nil)
	_ channel.BrandResolver = (*channel.PazaramaBrandResolver)(nil)
)

func money(t *testing.T, s string) *domain.Money {
	t.Helper()
	m, err := domain.ParseMoney(s)
	if err != nil {
		t.Fatalf("fiyat okunamadı (%s): %v", s, err)
	}
	return &m
}

func quantity(t *testing.T, s string) *domain.Quantity {
	t.Helper()
	q, err := domain.ParseQuantity(s)
	if err != nil {
		t.Fatalf("miktar okunamadı (%s): %v", s, err)
	}
	return &q
}

// ── Trendyol kuralları ────────────────────────────────────────────────

// BARKODUN ORTASINDAKİ BOŞLUK SİLİNİYOR. Trendyol boşluğu kendisi
// birleştirip ürünü öyle alıyor; biz silmezsek sonraki güncellemeler
// ürünü bulamaz.
func TestTrendyolStripsSpacesInsideBarcode(t *testing.T) {
	t.Parallel()

	rules := channel.NewTrendyolRules()
	out, reasons := rules.Apply(domain.ChannelFieldValues{
		Barcode: "868 0000 123",
	}, false)

	if out.Barcode != "8680000123" {
		t.Fatalf("barkod boşlukları silinmedi: %q", out.Barcode)
	}
	if reasons[domain.ChannelFieldBarcode] == "" {
		t.Fatal("boşluk silinmesi için sebep yazılmadı")
	}
}

// BARKOD KIRK KARAKTERE KIRPILIYOR.
func TestTrendyolTruncatesBarcodeAtFourty(t *testing.T) {
	t.Parallel()

	long := strings.Repeat("A", 45)
	out, reasons := channel.NewTrendyolRules().Apply(
		domain.ChannelFieldValues{Barcode: long}, false)

	if len([]rune(out.Barcode)) != 40 {
		t.Fatalf("barkod kırk karaktere inmedi: %d",
			len([]rune(out.Barcode)))
	}
	if reasons[domain.ChannelFieldBarcode] == "" {
		t.Fatal("kırpma için sebep yazılmadı")
	}
}

// BAŞLIK RUNE BAZINDA KIRPILIYOR: bayttan kesmek Türkçe harfi ortadan
// bölüp bozuk karakter üretirdi.
func TestTrendyolTruncatesTitleByRunes(t *testing.T) {
	t.Parallel()

	// Her harf UTF-8'de iki bayt; bayttan kesilseydi son harf bozulurdu.
	title := strings.Repeat("ş", 120)
	applied, reason := channel.NewTrendyolRules().ApplyTitle(title)

	if got := len([]rune(applied)); got != 100 {
		t.Fatalf("başlık yüz karaktere inmedi: %d karakter", got)
	}
	if !strings.HasSuffix(applied, "ş") {
		t.Fatalf("başlık karakterin ortasından bölünmüş: %q", applied)
	}
	if reason == "" {
		t.Fatal("başlık kırpıldı ama sebep yazılmadı")
	}
}

// MODEL KODU (productMainId) KIRK KARAKTER.
func TestTrendyolTruncatesGroupCodeAtFourty(t *testing.T) {
	t.Parallel()

	applied, reason := channel.NewTrendyolRules().ApplyGroupCode(
		strings.Repeat("K", 50))
	if len(applied) != 40 {
		t.Fatalf("model kodu kırk karaktere inmedi: %d", len(applied))
	}
	if reason == "" {
		t.Fatal("model kodu kırpıldı ama sebep yazılmadı")
	}
}

// LİSTE FİYATI SATIŞTAN KÜÇÜKSE SATIŞA YÜKSELTİLİYOR.
func TestTrendyolRaisesListPriceToSalePrice(t *testing.T) {
	t.Parallel()

	out, reasons := channel.NewTrendyolRules().Apply(
		domain.ChannelFieldValues{
			ListPrice: money(t, "100.00"),
			SalePrice: money(t, "150.00"),
		}, false)

	if out.ListPrice == nil || out.ListPrice.String() != "150" {
		t.Fatalf("liste fiyatı satışa yükseltilmedi: %v", out.ListPrice)
	}
	if reasons[domain.ChannelFieldListPrice] == "" {
		t.Fatal("liste fiyatı değişti ama sebep yazılmadı")
	}
}

// STOK YİRMİ BİNE ÇEKİLİYOR.
func TestTrendyolCapsStockAtTwentyThousand(t *testing.T) {
	t.Parallel()

	out, reasons := channel.NewTrendyolRules().Apply(
		domain.ChannelFieldValues{Stock: quantity(t, "25000")}, false)

	if out.Stock == nil || out.Stock.String() != "20000" {
		t.Fatalf("stok tavana çekilmedi: %v", out.Stock)
	}
	if reasons[domain.ChannelFieldStock] == "" {
		t.Fatal("stok tavana çekildi ama sebep yazılmadı")
	}
}

// LİSTE DIŞI KDV ORANI UYARILIYOR, DEĞER DEĞİŞTİRİLMİYOR.
func TestTrendyolWarnsOnUnlistedVATRate(t *testing.T) {
	t.Parallel()

	out, reasons := channel.NewTrendyolRules().Apply(
		domain.ChannelFieldValues{VATRate: money(t, "18")}, false)

	if out.VATRate == nil || out.VATRate.String() != "18" {
		t.Fatalf("KDV oranı değiştirilmiş: %v", out.VATRate)
	}
	reason := reasons[domain.ChannelFieldVATRate]
	if !strings.Contains(reason, "0, 1, 10, 20") {
		t.Fatalf("kabul edilen oranlar yazılmadı: %q", reason)
	}
}

// FİYAT BİÇİMİ: NOKTA ONDALIK.
func TestTrendyolFormatsPriceWithDot(t *testing.T) {
	t.Parallel()

	got := channel.NewTrendyolRules().FormatPrice(*money(t, "130.50"))
	if got != "130.5" {
		t.Fatalf("fiyat nokta ondalıkla biçimlenmedi: %q", got)
	}
}

// SATICI STOK KODU YÜZ KARAKTER.
func TestTrendyolTruncatesMerchantSKUAtHundred(t *testing.T) {
	t.Parallel()

	out, reasons := channel.NewTrendyolRules().Apply(
		domain.ChannelFieldValues{MerchantSKU: strings.Repeat("S", 120)},
		false)

	if len(out.MerchantSKU) != 100 {
		t.Fatalf("stok kodu yüz karaktere inmedi: %d", len(out.MerchantSKU))
	}
	if reasons[domain.ChannelFieldMerchantSKU] == "" {
		t.Fatal("stok kodu kırpıldı ama sebep yazılmadı")
	}
}

// ── Hepsiburada kuralları ─────────────────────────────────────────────

// BARKOD ON ÜÇ HANEYE TAMAMLANIYOR — SOLA SIFIR DOLDURARAK.
//
// 7.10'DA BOZULAN TEST BU: normalleştirme kaldırılınca kırmızıya dönüyor.
func TestHepsiburadaPadsBarcodeToThirteen(t *testing.T) {
	t.Parallel()

	out, reasons := channel.NewHepsiburadaRules().Apply(
		domain.ChannelFieldValues{Barcode: "86800001"}, false)

	if out.Barcode != "0000086800001" {
		t.Fatalf("barkod on üç haneye tamamlanmadı: %q", out.Barcode)
	}
	if len(out.Barcode) != 13 {
		t.Fatalf("barkod on üç hane değil: %d", len(out.Barcode))
	}
	// SEBEP KULLANICIYA DÖNÜYOR: bu bizim kuralımız, kanalın değil.
	if !strings.Contains(reasons[domain.ChannelFieldBarcode], "sıfır") {
		t.Fatalf("sıfır doldurmanın sebebi yazılmadı: %q",
			reasons[domain.ChannelFieldBarcode])
	}
}

// UZUN BARKOD ON ÜÇ HANEYE KIRPILIYOR VE SEBEBİ YAZILIYOR.
func TestHepsiburadaTruncatesLongBarcode(t *testing.T) {
	t.Parallel()

	out, reasons := channel.NewHepsiburadaRules().Apply(
		domain.ChannelFieldValues{Barcode: "86800001234567890"}, false)

	if out.Barcode != "8680000123456" {
		t.Fatalf("barkod on üç haneye kırpılmadı: %q", out.Barcode)
	}
	if reasons[domain.ChannelFieldBarcode] == "" {
		t.Fatal("kırpma için sebep yazılmadı")
	}
}

// RAKAM DIŞI KARAKTER VARSA DEĞER DEĞİŞTİRİLMİYOR, UYARILIYOR.
func TestHepsiburadaLeavesNonNumericBarcodeAlone(t *testing.T) {
	t.Parallel()

	out, reasons := channel.NewHepsiburadaRules().Apply(
		domain.ChannelFieldValues{Barcode: "ABC-123"}, false)

	if out.Barcode != "ABC-123" {
		t.Fatalf("rakam dışı barkod değiştirildi: %q", out.Barcode)
	}
	if reasons[domain.ChannelFieldBarcode] == "" {
		t.Fatal("uyarı yazılmadı")
	}
}

// SATICI STOK KODU BÜYÜK HARFE ÇEVRİLİP BOŞLUKLARI SİLİNİYOR.
func TestHepsiburadaUppercasesMerchantSKU(t *testing.T) {
	t.Parallel()

	out, reasons := channel.NewHepsiburadaRules().Apply(
		domain.ChannelFieldValues{MerchantSKU: "abc 123 x"}, false)

	if out.MerchantSKU != "ABC123X" {
		t.Fatalf("stok kodu büyük harfe çevrilmedi: %q", out.MerchantSKU)
	}
	if reasons[domain.ChannelFieldMerchantSKU] == "" {
		t.Fatal("çevirme için sebep yazılmadı")
	}
}

// LİSTE FİYATI KAVRAMI YOK: ALAN BOŞALTILIYOR VE SEBEBİ YAZILIYOR.
func TestHepsiburadaClearsListPrice(t *testing.T) {
	t.Parallel()

	out, reasons := channel.NewHepsiburadaRules().Apply(
		domain.ChannelFieldValues{
			ListPrice: money(t, "200.00"),
			SalePrice: money(t, "150.00"),
		}, false)

	if out.ListPrice != nil {
		t.Fatalf("liste fiyatı boşaltılmadı: %v", out.ListPrice)
	}
	if !strings.Contains(reasons[domain.ChannelFieldListPrice], "kavram") {
		t.Fatalf("sebep yazılmadı: %q",
			reasons[domain.ChannelFieldListPrice])
	}
}

// FİYAT VİRGÜLLÜ METİN, TAM İKİ ONDALIK HANE.
func TestHepsiburadaFormatsPriceWithComma(t *testing.T) {
	t.Parallel()

	rules := channel.NewHepsiburadaRules()
	if got := rules.FormatPrice(*money(t, "130.50")); got != "130,50" {
		t.Fatalf("fiyat virgüllü iki haneyle biçimlenmedi: %q", got)
	}
	// Sondaki sıfır ATILMIYOR: "130,5" kanalın biçim kontrolünden
	// geçmiyor ve ürün sıfır fiyatla açılıyor.
	if got := rules.FormatPrice(*money(t, "130.5")); got != "130,50" {
		t.Fatalf("eksik hane tamamlanmadı: %q", got)
	}
}

// İKİ HANEDEN FAZLA ONDALIK YUVARLANIYOR VE SEBEBİ YAZILIYOR.
func TestHepsiburadaRoundsPriceToTwoDigits(t *testing.T) {
	t.Parallel()

	out, reasons := channel.NewHepsiburadaRules().Apply(
		domain.ChannelFieldValues{SalePrice: money(t, "130.5678")}, false)

	if out.SalePrice == nil || out.SalePrice.String() != "130.57" {
		t.Fatalf("fiyat iki haneye yuvarlanmadı: %v", out.SalePrice)
	}
	if reasons[domain.ChannelFieldSalePrice] == "" {
		t.Fatal("yuvarlama için sebep yazılmadı")
	}
}

// BAŞLIK SINIRI BELGELENMEMİŞ: KIRPILMIYOR.
func TestHepsiburadaDoesNotTruncateTitle(t *testing.T) {
	t.Parallel()

	title := strings.Repeat("A", 300)
	applied, reason := channel.NewHepsiburadaRules().ApplyTitle(title)
	if applied != title {
		t.Fatal("belgelenmemiş sınırla başlık kırpılmış")
	}
	if reason != "" {
		t.Fatalf("olmayan sınır için sebep yazılmış: %q", reason)
	}
}

// ── n11 kuralları ─────────────────────────────────────────────────────

// BAŞLIK EN AZ ON BEŞ KARAKTER: KISA BAŞLIK KIRPILMIYOR, SEBEP DÖNÜYOR.
func TestN11ReportsShortTitle(t *testing.T) {
	t.Parallel()

	applied, reason := channel.NewN11Rules().ApplyTitle("Kısa ad")
	if applied != "Kısa ad" {
		t.Fatalf("kısa başlık değiştirilmiş: %q", applied)
	}
	if !strings.Contains(reason, "15") {
		t.Fatalf("asgari uzunluk sebebi yazılmadı: %q", reason)
	}

	_, ok := channel.NewN11Rules().ApplyTitle("Yeterince uzun bir ürün adı")
	if ok != "" {
		t.Fatalf("uzun başlık için gereksiz sebep: %q", ok)
	}
}

// KDV YALNIZ 0/1/10/20: BAŞKA DEĞER REDDEDİLİYOR.
func TestN11RejectsUnlistedVATRate(t *testing.T) {
	t.Parallel()

	_, reasons := channel.NewN11Rules().Apply(
		domain.ChannelFieldValues{VATRate: money(t, "8")}, false)

	if !strings.Contains(reasons[domain.ChannelFieldVATRate],
		"0, 1, 10, 20") {
		t.Fatalf("red sebebi yazılmadı: %q",
			reasons[domain.ChannelFieldVATRate])
	}

	_, ok := channel.NewN11Rules().Apply(
		domain.ChannelFieldValues{VATRate: money(t, "20")}, false)
	if ok[domain.ChannelFieldVATRate] != "" {
		t.Fatalf("geçerli oran için uyarı yazılmış: %q",
			ok[domain.ChannelFieldVATRate])
	}
}

// FİYAT NOKTA VE TAM İKİ HANE.
func TestN11FormatsPriceWithTwoDigits(t *testing.T) {
	t.Parallel()

	got := channel.NewN11Rules().FormatPrice(*money(t, "99.5"))
	if got != "99.50" {
		t.Fatalf("fiyat iki haneyle biçimlenmedi: %q", got)
	}
}

// LİSTE FİYATI SATIŞTAN KÜÇÜK OLAMAZ.
func TestN11RaisesListPrice(t *testing.T) {
	t.Parallel()

	out, reasons := channel.NewN11Rules().Apply(
		domain.ChannelFieldValues{
			ListPrice: money(t, "80.00"),
			SalePrice: money(t, "120.00"),
		}, false)

	if out.ListPrice == nil || out.ListPrice.String() != "120" {
		t.Fatalf("liste fiyatı yükseltilmedi: %v", out.ListPrice)
	}
	if reasons[domain.ChannelFieldListPrice] == "" {
		t.Fatal("sebep yazılmadı")
	}
}

// STOK AZAMİ 999.999.
func TestN11CapsStock(t *testing.T) {
	t.Parallel()

	out, reasons := channel.NewN11Rules().Apply(
		domain.ChannelFieldValues{Stock: quantity(t, "1500000")}, false)

	if out.Stock == nil || out.Stock.String() != "999999" {
		t.Fatalf("stok tavana çekilmedi: %v", out.Stock)
	}
	if reasons[domain.ChannelFieldStock] == "" {
		t.Fatal("sebep yazılmadı")
	}
}

// SATICI STOK KODU 255 KARAKTER.
func TestN11TruncatesStockCode(t *testing.T) {
	t.Parallel()

	out, _ := channel.NewN11Rules().Apply(
		domain.ChannelFieldValues{MerchantSKU: strings.Repeat("S", 300)},
		false)

	if len(out.MerchantSKU) != 255 {
		t.Fatalf("stok kodu 255 karaktere inmedi: %d",
			len(out.MerchantSKU))
	}
}

// GEÇERSİZ BARKOD SESSİZCE DÜŞÜYOR: UYARI YAZILIYOR, DEĞER DEĞİŞMİYOR.
func TestN11WarnsOnNonNationalBarcode(t *testing.T) {
	t.Parallel()

	out, reasons := channel.NewN11Rules().Apply(
		domain.ChannelFieldValues{Barcode: "URUN-123"}, false)

	if out.Barcode != "URUN-123" {
		t.Fatalf("barkod değiştirildi: %q", out.Barcode)
	}
	if !strings.Contains(reasons[domain.ChannelFieldBarcode], "düşür") {
		t.Fatalf("sessiz düşme uyarısı yazılmadı: %q",
			reasons[domain.ChannelFieldBarcode])
	}

	_, clean := channel.NewN11Rules().Apply(
		domain.ChannelFieldValues{Barcode: "8680000123456"}, false)
	if clean[domain.ChannelFieldBarcode] != "" {
		t.Fatalf("geçerli barkod için uyarı yazılmış: %q",
			clean[domain.ChannelFieldBarcode])
	}
}

// ── Pazarama kuralları ────────────────────────────────────────────────

// BAŞLIK İKİ ALANA BÖLÜNÜYOR: Name 100, DisplayName 250.
func TestPazaramaSplitsTitleIntoTwoFields(t *testing.T) {
	t.Parallel()

	title := strings.Repeat("ü", 300)
	applied, reasons := channel.NewPazaramaRules().ApplyTitle(title)

	if got := len([]rune(applied.Name)); got != 100 {
		t.Fatalf("Name yüz karaktere inmedi: %d", got)
	}
	if got := len([]rune(applied.DisplayName)); got != 250 {
		t.Fatalf("DisplayName iki yüz elli karaktere inmedi: %d", got)
	}
	if reasons["Name"] == "" || reasons["DisplayName"] == "" {
		t.Fatalf("iki alan için de sebep bekleniyordu: %v", reasons)
	}
}

// GRUP KODU ON KARAKTER: KIRPILMIYOR, DOĞRULANIYOR.
func TestPazaramaValidatesGroupCodeLength(t *testing.T) {
	t.Parallel()

	rules := channel.NewPazaramaRules()

	// KATALOG'UN ÜRETTİĞİ KOD SINIRA SIĞIYOR.
	//
	// Kodu Katalog üretiyor ve ürüne yazıyor (ADR-0055 §1): ürün
	// açılırken bir kez üretilip bir daha değişmiyor. Listeleme onu
	// yalnız DOĞRULUYOR — üreticiyi buraya kopyalamak, kodun iki ayrı
	// yerde türemesi ve zamanla ayrışması demek olurdu.
	//
	// Buradaki değer o üreticinin çıktı biçimi: on karakter, büyük harf
	// ve rakam.
	const uretilen = "K7QM2X9BTZ"
	if err := rules.ValidateGroupCode(uretilen); err != nil {
		t.Fatalf("üretilen grup kodu reddedildi (%q): %v", uretilen, err)
	}

	if err := rules.ValidateGroupCode("360MamaKabi"); err == nil {
		t.Fatal("on karakterden uzun grup kodu kabul edildi")
	}
}

// DESİ YUKARI YUVARLANIYOR: aşağı yuvarlamak kargo bedelini eksik
// hesaplatıyor.
func TestPazaramaRoundsDesiUp(t *testing.T) {
	t.Parallel()

	rules := channel.NewPazaramaRules()

	desi, reason := rules.ApplyDesi(*quantity(t, "1.2"))
	if desi != 2 {
		t.Fatalf("desi yukarı yuvarlanmadı: %d", desi)
	}
	if reason == "" {
		t.Fatal("yuvarlama için sebep yazılmadı")
	}

	whole, none := rules.ApplyDesi(*quantity(t, "3"))
	if whole != 3 || none != "" {
		t.Fatalf("tam desi değişmemeliydi: %d %q", whole, none)
	}
}

// LİSTE FİYATI SATIŞA EŞİTLENİYOR.
func TestPazaramaEqualizesListPrice(t *testing.T) {
	t.Parallel()

	out, reasons := channel.NewPazaramaRules().Apply(
		domain.ChannelFieldValues{
			ListPrice: money(t, "90.00"),
			SalePrice: money(t, "99.90"),
		}, false)

	if out.ListPrice == nil || out.ListPrice.String() != "99.9" {
		t.Fatalf("liste fiyatı eşitlenmedi: %v", out.ListPrice)
	}
	if reasons[domain.ChannelFieldListPrice] == "" {
		t.Fatal("sebep yazılmadı")
	}
}

// FİYAT NOKTA VE İKİ ONDALIK.
func TestPazaramaFormatsPriceWithDot(t *testing.T) {
	t.Parallel()

	got := channel.NewPazaramaRules().FormatPrice(*money(t, "458.8"))
	if got != "458.80" {
		t.Fatalf("fiyat iki haneyle biçimlenmedi: %q", got)
	}
}

// BARKOD 500, STOK KODU 100 KARAKTER.
func TestPazaramaTruncatesBarcodeAndStockCode(t *testing.T) {
	t.Parallel()

	out, reasons := channel.NewPazaramaRules().Apply(
		domain.ChannelFieldValues{
			Barcode:     strings.Repeat("B", 600),
			MerchantSKU: strings.Repeat("S", 150),
		}, false)

	if len(out.Barcode) != 500 {
		t.Fatalf("barkod beş yüz karaktere inmedi: %d", len(out.Barcode))
	}
	if len(out.MerchantSKU) != 100 {
		t.Fatalf("stok kodu yüz karaktere inmedi: %d",
			len(out.MerchantSKU))
	}
	if reasons[domain.ChannelFieldBarcode] == "" ||
		reasons[domain.ChannelFieldMerchantSKU] == "" {
		t.Fatalf("iki alan için de sebep bekleniyordu: %v", reasons)
	}
}

// ── Kanal son eki ─────────────────────────────────────────────────────

// SON EK TÜRETİLMİŞ VARSAYILAN; Hepsiburada'da hane sayısını bozduğu için
// uygulanmıyor ve sebebi yazılıyor.
func TestChannelSuffixBehaviour(t *testing.T) {
	t.Parallel()

	ty, _ := channel.NewTrendyolRules().Apply(
		domain.ChannelFieldValues{
			Barcode: "8680000123456", MerchantSKU: "KORBELL-3"}, true)
	if ty.Barcode != "8680000123456_ty" {
		t.Fatalf("Trendyol son eki eklenmedi: %q", ty.Barcode)
	}
	// SON EK SATICI KODUNA DA GİDİYOR: sipariş geldiğinde hangi
	// pazaryerinden geldiği stok kodundan okunuyor.
	if ty.MerchantSKU != "KORBELL-3_ty" {
		t.Fatalf("Trendyol satıcı kodu son eki eklenmedi: %q",
			ty.MerchantSKU)
	}

	n11, _ := channel.NewN11Rules().Apply(
		domain.ChannelFieldValues{
			Barcode: "8680000123456", MerchantSKU: "KORBELL-3"}, true)
	if n11.Barcode != "8680000123456_n11" ||
		n11.MerchantSKU != "KORBELL-3_n11" {
		t.Fatalf("n11 son eki eklenmedi: %q / %q",
			n11.Barcode, n11.MerchantSKU)
	}

	pz, _ := channel.NewPazaramaRules().Apply(
		domain.ChannelFieldValues{
			Barcode: "8680000123456", MerchantSKU: "KORBELL-3"}, true)
	if pz.Barcode != "8680000123456_pa" ||
		pz.MerchantSKU != "KORBELL-3_pa" {
		t.Fatalf("Pazarama son eki eklenmedi: %q / %q",
			pz.Barcode, pz.MerchantSKU)
	}

	hb, reasons := channel.NewHepsiburadaRules().Apply(
		domain.ChannelFieldValues{
			Barcode: "8680000123456", MerchantSKU: "KORBELL-3"}, true)
	if hb.Barcode != "8680000123456" {
		t.Fatalf("Hepsiburada'da son ek eklenmemeliydi: %q", hb.Barcode)
	}
	// BARKODA GİTMİYOR AMA SATICI KODUNA GİDİYOR: hane sayısını
	// bozmuyor ve sipariş kaynağını yine söylüyor.
	if hb.MerchantSKU != "KORBELL-3_HB" {
		t.Fatalf("Hepsiburada satıcı kodu son eki eklenmedi: %q",
			hb.MerchantSKU)
	}
	if !strings.Contains(reasons[domain.ChannelFieldBarcode], "son ek") {
		t.Fatalf("son ekin neden eklenmediği yazılmadı: %q",
			reasons[domain.ChannelFieldBarcode])
	}
}

// ── Aktarım şablonu ───────────────────────────────────────────────────

// ŞABLON ALANLARI KANALDAN GELİYOR ve tanınmayan anahtar reddediliyor.
func TestTemplateValidation(t *testing.T) {
	t.Parallel()

	rules := channel.NewTrendyolRules()
	if len(rules.TemplateFields()) == 0 {
		t.Fatal("Trendyol şablon alanları boş")
	}

	if err := rules.ValidateTemplate(map[string]string{
		"cargo_provider":       "ARAS",
		"shipment_address_id":  "1",
		"returning_address_id": "2",
	}); err != nil {
		t.Fatalf("geçerli şablon reddedildi: %v", err)
	}

	if err := rules.ValidateTemplate(map[string]string{
		"bilinmeyen": "x",
	}); err == nil {
		t.Fatal("tanınmayan şablon alanı kabul edildi")
	}

	if err := rules.ValidateTemplate(map[string]string{
		"cargo_provider":       "ARAS",
		"shipment_address_id":  "metin",
		"returning_address_id": "2",
	}); err == nil {
		t.Fatal("sayı beklenen alana yazılan metin kabul edildi")
	}

	if err := channel.NewPazaramaRules().ValidateTemplate(
		map[string]string{}); err == nil {
		t.Fatal("zorunlu desi alanı boşken şablon kabul edildi")
	}
}

// HER KANAL KENDİ ALANINI SORUYOR, SIRASI DA KANALDAN GELİYOR.
//
// Liste ekranın kolonlarını da üretiyor: sıra bozulursa kolonlar
// kullanıcının beklediği düzenden çıkıyor. Bu yüzden anahtarlar SIRALI
// karşılaştırılıyor.
//
// Kaynak iki yerden doğrulandı: pazaryeri belgelerindeki gönderim
// gövdesi ve kullanıcının gerçek panelde çalışmış eski uygulaması.
func TestTemplateFieldsPerChannel(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		rules    application.ChannelFieldRules
		keys     []string
		required []string
	}{
		{
			name:  "trendyol",
			rules: channel.NewTrendyolRules(),
			keys: []string{
				"cargo_provider", "shipment_address_id",
				"returning_address_id", "delivery_duration", "desi",
			},
			required: []string{"cargo_provider"},
		},
		{
			name:  "hepsiburada",
			rules: channel.NewHepsiburadaRules(),
			keys: []string{
				"cargo_company_1", "cargo_company_2", "cargo_company_3",
				"shipping_address_label", "claim_address_label",
				"warranty_period", "dispatch_time", "desi",
			},
			required: []string{
				"cargo_company_1", "shipping_address_label",
				"warranty_period", "dispatch_time", "desi",
			},
		},
		{
			name:  "n11",
			rules: channel.NewN11Rules(),
			keys:  []string{"shipment_template", "preparing_day"},
			required: []string{
				"shipment_template", "preparing_day",
			},
		},
		{
			name:     "pazarama",
			rules:    channel.NewPazaramaRules(),
			keys:     []string{"desi"},
			required: []string{"desi"},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fields := c.rules.TemplateFields()
			got := make([]string, 0, len(fields))
			zorunlu := make([]string, 0, len(fields))
			for _, f := range fields {
				got = append(got, f.Key)
				if f.Required {
					zorunlu = append(zorunlu, f.Key)
				}
				// HER ALANIN ETİKETİ VE AÇIKLAMASI VAR: ekran formu
				// bunlardan çiziyor, boş olan alan kullanıcıya
				// anahtarıyla görünürdü.
				if f.Label == "" {
					t.Errorf("%s alanının etiketi boş", f.Key)
				}
				if f.Hint == "" {
					t.Errorf("%s alanının açıklaması boş", f.Key)
				}
			}
			if strings.Join(got, ",") != strings.Join(c.keys, ",") {
				t.Fatalf("alanlar %v, beklenen %v", got, c.keys)
			}
			if strings.Join(zorunlu, ",") !=
				strings.Join(c.required, ",") {
				t.Fatalf("zorunlular %v, beklenen %v", zorunlu, c.required)
			}
		})
	}
}

// ŞABLONDAKİ DEPO ADRESİ ANAHTARI EKRANIN UYDURDUĞU AD DEĞİL.
//
// Ekran bir ara `warehouse_address_id` diye kendi anahtarını
// ekliyordu; hiçbir kanal onu tanımadığı için şablon hiç
// kaydedilemiyordu. Kanalın tanımadığı anahtar REDDEDİLİYOR ve bu
// bilerek böyle.
func TestTemplateRejectsScreenInventedKey(t *testing.T) {
	t.Parallel()

	rules := []application.ChannelFieldRules{
		channel.NewTrendyolRules(), channel.NewHepsiburadaRules(),
		channel.NewN11Rules(), channel.NewPazaramaRules(),
	}
	for _, r := range rules {
		err := r.ValidateTemplate(map[string]string{
			"warehouse_address_id": "1",
		})
		if err == nil {
			t.Fatalf("%s: uydurma anahtar kabul edildi", r.Channel())
		}
		if !strings.Contains(err.Error(), "warehouse_address_id") {
			t.Fatalf("%s: hangi anahtarın tanınmadığı yazılmadı: %v",
				r.Channel(), err)
		}
	}
}

// ── Öznitelik şeması ──────────────────────────────────────────────────

const tyAttributesJSON = `{
  "id": 14609, "name": "Muay Thai Kaskı",
  "categoryAttributes": [
    {"allowCustom": false, "attribute": {"id": 293, "name": "Beden"},
     "required": true, "varianter": true, "slicer": false,
     "allowMultipleAttributeValues": false},
    {"allowCustom": true, "attribute": {"id": 47, "name": "Renk"},
     "required": true, "varianter": false, "slicer": true,
     "allowMultipleAttributeValues": false}
  ]
}`

const tyValuesJSON = `{"totalPages":1,"page":0,"size":10,"content":[
  {"attributeValueId": 4872, "attributeValue": "Tek Ebat"},
  {"attributeValueId": 4873, "attributeValue": "S"}
]}`

// TRENDYOL BAYRAKLARI DOĞRU EŞLENİYOR: required/varianter/slicer/
// allowCustom.
func TestTrendyolAttributeSourceMapsFlags(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if _, _, ok := r.BasicAuth(); !ok {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			if strings.Contains(r.URL.Path, "/values") {
				_, _ = w.Write([]byte(tyValuesJSON))
				return
			}
			_, _ = w.Write([]byte(tyAttributesJSON))
		}))
	defer server.Close()

	source := channel.NewTrendyolAttributeSource(fakeTransport{})
	source.SetBaseURL(server.URL)

	attrs, options, err := source.FetchAttributes(context.Background(),
		map[string]string{
			"api_key": "k", "api_secret": "s", "supplier_id": "1",
		}, "14609")
	if err != nil {
		t.Fatalf("öznitelik çekilemedi: %v", err)
	}
	if len(attrs) != 2 {
		t.Fatalf("iki öznitelik bekleniyordu, %d geldi", len(attrs))
	}

	beden := attrs[0]
	if beden.Name != "Beden" || !beden.Required || !beden.VariantAxis ||
		beden.SplitsCard || beden.AllowsCustomValue {
		t.Fatalf("Beden bayrakları yanlış eşlendi: %+v", beden)
	}

	renk := attrs[1]
	if !renk.SplitsCard || !renk.AllowsCustomValue || renk.VariantAxis {
		t.Fatalf("Renk bayrakları yanlış eşlendi: %+v", renk)
	}

	if len(options["293"]) != 2 {
		t.Fatalf("Beden değerleri çekilmedi: %v", options["293"])
	}
}

const hbAttributesJSON = `{"success":true,"code":0,"version":2,"data":{
  "baseAttributes":[
    {"id":"GarantiSuresi","name":"Garanti Süresi","mandatory":true,
     "type":"String","multiValue":false}
  ],
  "variantAttributes":[
    {"id":"renk","name":"Renk","mandatory":true,"type":"Enum",
     "multiValue":false}
  ]
}}`

const hbValuesJSON = `[{"id":"1","value":"Siyah"},{"id":"2","value":"Beyaz"}]`

// HEPSİBURADA VARYANT EKSENİ variantAttributes GRUBUNDAN GELİYOR.
func TestHepsiburadaAttributeSourceMarksVariantGroup(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("User-Agent") == "" {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			if strings.Contains(r.URL.Path, "/values") {
				_, _ = w.Write([]byte(
					`{"success":true,"code":0,"data":` + hbValuesJSON + `}`))
				return
			}
			_, _ = w.Write([]byte(hbAttributesJSON))
		}))
	defer server.Close()

	source := channel.NewHepsiburadaAttributeSource(fakeTransport{})
	source.SetBaseURL(server.URL)

	attrs, options, err := source.FetchAttributes(context.Background(),
		map[string]string{"username": "u", "password": "p"}, "18021982")
	if err != nil {
		t.Fatalf("öznitelik çekilemedi: %v", err)
	}
	if len(attrs) != 2 {
		t.Fatalf("iki öznitelik bekleniyordu, %d geldi", len(attrs))
	}

	var garanti, renk domain.ChannelAttribute
	for _, a := range attrs {
		switch a.AttributeExternalID {
		case "GarantiSuresi":
			garanti = a
		case "renk":
			renk = a
		}
	}
	// String tipi serbest metin; değer listesi çekilmiyor.
	if !garanti.AllowsCustomValue || garanti.VariantAxis {
		t.Fatalf("Garanti Süresi yanlış eşlendi: %+v", garanti)
	}
	if !renk.VariantAxis || renk.AllowsCustomValue {
		t.Fatalf("Renk varyant ekseni olarak eşlenmedi: %+v", renk)
	}
	if len(options["renk"]) != 2 {
		t.Fatalf("enum değerleri çekilmedi: %v", options["renk"])
	}
	if len(options["GarantiSuresi"]) != 0 {
		t.Fatal("serbest metin özniteliği için değer listesi çekilmiş")
	}
}

const n11AttributesJSON = `{"id":1002571,"name":"Makyaj Çantası",
 "categoryAttributes":[
  {"attributeId":1,"attributeName":"Marka","isMandatory":true,
   "isVariant":false,"isSlicer":false,"isCustomValue":true,
   "attributeOrder":1000,
   "attributeValues":[{"id":8372688,"value":"Abay"}]},
  {"attributeId":429,"attributeName":"Renk","isMandatory":true,
   "isVariant":true,"isSlicer":true,"isCustomValue":true,
   "attributeOrder":102,
   "attributeValues":[{"id":8773717,"value":"Ahşap Rengi"}]}
 ]}`

// N11 BAYRAKLARI: isMandatory/isVariant/isSlicer/isCustomValue.
func TestN11AttributeSourceMapsFlags(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			// KİMLİK GERÇEKTEN GİDİYOR MU.
			if r.Header.Get("appKey") == "" ||
				r.Header.Get("appSecret") == "" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(n11AttributesJSON))
		}))
	defer server.Close()

	source := channel.NewN11AttributeSource(fakeTransport{})
	source.SetBaseURL(server.URL)

	attrs, options, err := source.FetchAttributes(context.Background(),
		map[string]string{"app_key": "k", "app_secret": "s"}, "1002571")
	if err != nil {
		t.Fatalf("öznitelik çekilemedi: %v", err)
	}
	if len(attrs) != 2 {
		t.Fatalf("iki öznitelik bekleniyordu, %d geldi", len(attrs))
	}
	if attrs[0].DisplayOrder != 1000 {
		t.Fatalf("sıra kanalın alanından okunmadı: %d",
			attrs[0].DisplayOrder)
	}
	renk := attrs[1]
	if !renk.VariantAxis || !renk.SplitsCard || !renk.AllowsCustomValue {
		t.Fatalf("Renk bayrakları yanlış eşlendi: %+v", renk)
	}
	if len(options["429"]) != 1 {
		t.Fatalf("değer listesi çözülmedi: %v", options["429"])
	}
}

const pzAttributesJSON = `{"data":{"id":"a0fdcfde","name":"Adımsayar",
 "attributes":[
  {"id":"08b2020b","name":"Renk","isVariantable":true,"isRequired":true,
   "attributeValues":[{"id":"2ddb5aeb","value":"Siyah"},
                      {"id":"6e4deed0","value":"Kahverengi"}]}
 ]},"success":true}`

// PAZARAMA: isRequired/isVariantable eşleniyor, SERBEST METİN HİÇ YOK.
func TestPazaramaAttributeSourceHasNoCustomValue(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if strings.HasSuffix(r.URL.Path, "/connect/token") {
				_, _ = w.Write([]byte(`{"access_token":"jeton"}`))
				return
			}
			if r.Header.Get("Authorization") != "Bearer jeton" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(pzAttributesJSON))
		}))
	defer server.Close()

	source := channel.NewPazaramaAttributeSource(fakeTransport{})
	source.SetBaseURL(server.URL)

	attrs, options, err := source.FetchAttributes(context.Background(),
		map[string]string{"client_id": "i", "client_secret": "s"},
		"a0fdcfde")
	if err != nil {
		t.Fatalf("öznitelik çekilemedi: %v", err)
	}
	if len(attrs) != 1 {
		t.Fatalf("bir öznitelik bekleniyordu, %d geldi", len(attrs))
	}
	renk := attrs[0]
	if !renk.Required || !renk.VariantAxis {
		t.Fatalf("bayraklar yanlış eşlendi: %+v", renk)
	}
	// SERBEST METİN KAÇIŞI YOK: değer listede yoksa ürün gönderilemiyor.
	if renk.AllowsCustomValue {
		t.Fatal("Pazarama'da serbest metin açılmış")
	}
	if len(options["08b2020b"]) != 2 {
		t.Fatalf("değer listesi çözülmedi: %v", options["08b2020b"])
	}
}

// KİMLİK EKSİKSE ANLAMLI HATA DÖNÜYOR — istek atılmıyor.
func TestAttributeSourcesRejectMissingCredentials(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		source application.ChannelAttributeSource
		want   string
	}{
		{"trendyol", channel.NewTrendyolAttributeSource(fakeTransport{}),
			"api_key"},
		{"hepsiburada",
			channel.NewHepsiburadaAttributeSource(fakeTransport{}),
			"username"},
		{"n11", channel.NewN11AttributeSource(fakeTransport{}), "app_key"},
		{"pazarama",
			channel.NewPazaramaAttributeSource(fakeTransport{}),
			"client_id"},
	}

	for _, c := range cases {
		_, _, err := c.source.FetchAttributes(context.Background(),
			map[string]string{}, "1")
		if err == nil {
			t.Fatalf("%s: kimliksiz çağrı hata vermedi", c.name)
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%s: eksik anahtar adı hatada yok: %v", c.name, err)
		}
		if !strings.Contains(err.Error(), "kimlik eksik") {
			t.Fatalf("%s: hata anlaşılır değil: %v", c.name, err)
		}
	}
}

// RAKAM DIŞI KATEGORİ KİMLİĞİ ADRESE YAZILMIYOR — istek atılmadan
// reddediliyor. Kimlik sorgu dizesinden geliyor ve adresin yoluna
// giriyor; "../" ya da "?" ile başka bir uca yönlenmesin.
func TestAttributeSourcesRejectNonNumericCategory(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		source interface {
			SetBaseURL(string)
			application.ChannelAttributeSource
		}
		creds map[string]string
	}{
		{"trendyol", channel.NewTrendyolAttributeSource(fakeTransport{}),
			map[string]string{"api_key": "k", "api_secret": "s", "supplier_id": "1"}},
		{"hepsiburada", channel.NewHepsiburadaAttributeSource(fakeTransport{}),
			map[string]string{"username": "u", "password": "p"}},
		{"n11", channel.NewN11AttributeSource(fakeTransport{}),
			map[string]string{"app_key": "k", "app_secret": "s"}},
	}

	var calls int32
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&calls, 1)
			w.WriteHeader(http.StatusTeapot)
		}))
	defer server.Close()

	for _, c := range cases {
		c.source.SetBaseURL(server.URL)
		for _, bad := range []string{"../../admin", "12?x=1", "12/values", "1a"} {
			_, _, err := c.source.FetchAttributes(context.Background(), c.creds, bad)
			if err == nil {
				t.Fatalf("%s: %q kabul edildi", c.name, bad)
			}
		}
	}
	if n := atomic.LoadInt32(&calls); n != 0 {
		t.Fatalf("geçersiz kategori için %d istek atıldı", n)
	}
}

// ── Katalog barkod sorgusu ────────────────────────────────────────────

// TRENDYOL: BULUNAN BARKOD İÇİN İÇERİK KİMLİĞİ VE KAPSAM NOTU DÖNÜYOR.
func TestTrendyolCatalogQueryFindsBarcode(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if strings.HasSuffix(r.URL.Path, "/yok") {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			_, _ = w.Write([]byte(
				`{"barcode":"8680000123456","approved":true,` +
					`"contentId":9511264}`))
		}))
	defer server.Close()

	query := channel.NewTrendyolCatalogQuery(fakeTransport{})
	query.SetBaseURL(server.URL)

	found, err := query.LookupBarcodes(context.Background(),
		map[string]string{
			"api_key": "k", "api_secret": "s", "supplier_id": "7",
		}, []string{"8680000123456", "yok"})
	if err != nil {
		t.Fatalf("katalog sorgusu başarısız: %v", err)
	}

	hit := found["8680000123456"]
	if !hit.Found {
		t.Fatal("var olan barkod bulunamadı sayıldı")
	}
	if !strings.Contains(hit.Note, "9511264") {
		t.Fatalf("içerik kimliği nota yazılmadı: %q", hit.Note)
	}
	// SATICI SAYISI UYDURULMUYOR.
	if hit.SellerCount != 0 {
		t.Fatalf("belgelenmemiş satıcı sayısı dolduruldu: %d",
			hit.SellerCount)
	}

	miss := found["yok"]
	if miss.Found {
		t.Fatal("404 bulundu sayıldı")
	}
	if miss.Note == "" {
		t.Fatal("kapsam notu yazılmadı")
	}
}

// PAZARAMA: GERÇEK KATALOG SORGUSU; "zaten sizde" cevabı da bulundu
// sayılıyor.
func TestPazaramaCatalogQuery(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if strings.HasSuffix(r.URL.Path, "/connect/token") {
				_, _ = w.Write([]byte(`{"access_token":"jeton"}`))
				return
			}
			body, _ := io.ReadAll(r.Body)
			var request struct {
				Code string `json:"code"`
			}
			_ = json.Unmarshal(body, &request)

			switch request.Code {
			case "9786257220897":
				_, _ = w.Write([]byte(`{"data":{"products":[{
				 "productId":"37c5e1c1","name":"Mutlu Çocuklar",
				 "code":"9786257220897","brandName":"Mona Kitap"}]},
				 "success":true}`))
			case "8680000000001":
				_, _ = w.Write([]byte(`{"data":null,"success":false,
				 "messageCode":"CAT_133",
				 "userMessage":"Aradığınız Ürün Kodu (Barkod) ürünleriniz arasında bulunmaktadır."}`))
			default:
				_, _ = w.Write([]byte(
					`{"data":{"products":[]},"success":true}`))
			}
		}))
	defer server.Close()

	query := channel.NewPazaramaCatalogQuery(fakeTransport{})
	query.SetBaseURL(server.URL)

	result, err := query.LookupBarcodes(context.Background(),
		map[string]string{"client_id": "i", "client_secret": "s"},
		[]string{"9786257220897", "8680000000001", "0000000000000"})
	if err != nil {
		t.Fatalf("katalog sorgusu başarısız: %v", err)
	}

	if hit := result["9786257220897"]; !hit.Found ||
		!strings.Contains(hit.Note, "Mutlu Çocuklar") {
		t.Fatalf("katalogdaki ürün doğru okunmadı: %+v", hit)
	}
	if own := result["8680000000001"]; !own.Found ||
		!strings.Contains(own.Note, "ürünleriniz arasında") {
		t.Fatalf("kendi ürünümüz olan barkod doğru okunmadı: %+v", own)
	}
	if miss := result["0000000000000"]; miss.Found {
		t.Fatalf("boş sonuç bulundu sayıldı: %+v", miss)
	}
}

// HEPSİBURADA VE N11: UÇ YOK — UYDURULMUYOR, SEBEP YAZILIYOR.
func TestCatalogQueriesWithoutEndpointExplainThemselves(t *testing.T) {
	t.Parallel()

	queries := []application.ChannelCatalogQuery{
		channel.NewHepsiburadaCatalogQuery(),
		channel.NewN11CatalogQuery(),
	}

	for _, q := range queries {
		result, err := q.LookupBarcodes(context.Background(), nil,
			[]string{"8680000123456"})
		if err != nil {
			t.Fatalf("%s: hata döndü: %v", q.Channel(), err)
		}
		match := result["8680000123456"]
		if match.Found {
			t.Fatalf("%s: olmayan uçtan bulundu cevabı geldi", q.Channel())
		}
		if !strings.Contains(match.Note, "belgelenmiş") {
			t.Fatalf("%s: sebep yazılmadı: %q", q.Channel(), match.Note)
		}
		if q.NeedsCredentials() {
			t.Fatalf("%s: çağrı yapılmıyorken kimlik isteniyor",
				q.Channel())
		}
	}
}

// KATALOG SORGUSU KİMLİKSİZ ÇAĞRILAMAZ.
func TestTrendyolCatalogQueryRejectsMissingCredentials(t *testing.T) {
	t.Parallel()

	query := channel.NewTrendyolCatalogQuery(fakeTransport{})
	_, err := query.LookupBarcodes(context.Background(),
		map[string]string{}, []string{"123"})
	if err == nil || !strings.Contains(err.Error(), "kimlik eksik") {
		t.Fatalf("anlamlı hata bekleniyordu: %v", err)
	}
}

// ── Marka çözümleme ───────────────────────────────────────────────────

// TRENDYOL: MARKA ADI KİMLİĞE ÇEVRİLİYOR; bulunamazsa UYARI.
// SONU GELMEYEN CEVAP BELLEĞİ DOLDURMUYOR: gövde sınırda kesiliyor ve
// çözümleme hata veriyor. Sunucu 4 MiB'tan uzun, kapanmayan bir dizi
// gönderiyor.
func TestBrandResolverStopsReadingOversizedBody(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("["))
			chunk := []byte(strings.Repeat(" ", 64<<10))
			for i := 0; i < 80; i++ { // 5 MiB boşluk, dizi hiç kapanmıyor
				if _, err := w.Write(chunk); err != nil {
					return
				}
			}
		}))
	defer server.Close()

	resolver := channel.NewTrendyolBrandResolver(fakeTransport{})
	resolver.SetBaseURL(server.URL)
	_, err := resolver.Resolve(context.Background(), map[string]string{
		"api_key": "k", "api_secret": "s", "supplier_id": "7",
	}, channel.BrandRequest{Name: "Marka"})
	if err == nil {
		t.Fatal("sınırı aşan gövde hata vermedi")
	}
}

func TestTrendyolBrandResolver(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Query().Get("name") == "Yok Marka" {
				_, _ = w.Write([]byte(`[]`))
				return
			}
			_, _ = w.Write([]byte(
				`[{"id":40,"name":"TRENDYOLMİLLA","luxe":false}]`))
		}))
	defer server.Close()

	resolver := channel.NewTrendyolBrandResolver(fakeTransport{})
	resolver.SetBaseURL(server.URL)
	creds := map[string]string{
		"api_key": "k", "api_secret": "s", "supplier_id": "7",
	}

	hit, err := resolver.Resolve(context.Background(), creds,
		channel.BrandRequest{Name: "TRENDYOLMİLLA"})
	if err != nil {
		t.Fatalf("marka çözümlenemedi: %v", err)
	}
	if !hit.Resolved || hit.Value != "40" ||
		hit.Kind != channel.BrandValueID {
		t.Fatalf("marka kimliği çözülmedi: %+v", hit)
	}

	miss, err := resolver.Resolve(context.Background(), creds,
		channel.BrandRequest{Name: "Yok Marka"})
	if err != nil {
		t.Fatalf("marka sorgusu hata verdi: %v", err)
	}
	// ÇÖZÜLEMEYEN MARKA SESSİZCE GEÇİLMİYOR.
	if miss.Resolved || miss.Warning == "" {
		t.Fatalf("çözülemeyen marka için uyarı yok: %+v", miss)
	}
}

// PAZARAMA: MARKA GUID'E ÇEVRİLİYOR.
func TestPazaramaBrandResolver(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if strings.HasSuffix(r.URL.Path, "/connect/token") {
				_, _ = w.Write([]byte(`{"access_token":"jeton"}`))
				return
			}
			_, _ = w.Write([]byte(`{"data":[{
			 "id":"1cea1866-b916-4f4f-bdbe-08db68d6a026",
			 "name":"Tat-bi Makarna"}],"success":true}`))
		}))
	defer server.Close()

	resolver := channel.NewPazaramaBrandResolver(fakeTransport{})
	resolver.SetBaseURL(server.URL)

	out, err := resolver.Resolve(context.Background(),
		map[string]string{"client_id": "i", "client_secret": "s"},
		channel.BrandRequest{Name: "tat-bi makarna"})
	if err != nil {
		t.Fatalf("marka çözümlenemedi: %v", err)
	}
	if !out.Resolved || out.Kind != channel.BrandValueGUID ||
		out.Value != "1cea1866-b916-4f4f-bdbe-08db68d6a026" {
		t.Fatalf("marka guid'i çözülmedi: %+v", out)
	}
}

// HEPSİBURADA: ÇEVİRİ YOK, METİN OLDUĞU GİBİ GİDİYOR.
func TestHepsiburadaBrandResolverPassesTextThrough(t *testing.T) {
	t.Parallel()

	out, err := channel.NewHepsiburadaBrandResolver().Resolve(
		context.Background(), nil, channel.BrandRequest{Name: "Nike"})
	if err != nil {
		t.Fatalf("hata döndü: %v", err)
	}
	if out.Kind != channel.BrandValueText || out.Value != "Nike" ||
		!out.Resolved {
		t.Fatalf("marka metni değişti: %+v", out)
	}
}

// N11: MARKA ÖZNİTELİK LİSTESİNDEN ÇÖZÜLÜYOR (kimlik 1).
func TestN11BrandResolverUsesAttributeOne(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(n11AttributesJSON))
		}))
	defer server.Close()

	source := channel.NewN11AttributeSource(fakeTransport{})
	source.SetBaseURL(server.URL)
	resolver := channel.NewN11BrandResolver(source)
	creds := map[string]string{"app_key": "k", "app_secret": "s"}

	hit, err := resolver.Resolve(context.Background(), creds,
		channel.BrandRequest{Name: "Abay", CategoryExternalID: "1002571"})
	if err != nil {
		t.Fatalf("marka çözümlenemedi: %v", err)
	}
	if hit.AttributeExternalID != "1" || hit.Value != "8372688" ||
		hit.CustomValue {
		t.Fatalf("listeden seçilen marka yanlış: %+v", hit)
	}

	// LİSTEDE YOK AMA SERBEST METİN AÇIK: customValue olarak gidiyor.
	custom, err := resolver.Resolve(context.Background(), creds,
		channel.BrandRequest{Name: "Bilinmeyen",
			CategoryExternalID: "1002571"})
	if err != nil {
		t.Fatalf("marka çözümlenemedi: %v", err)
	}
	if !custom.Resolved || !custom.CustomValue ||
		custom.Value != "Bilinmeyen" {
		t.Fatalf("serbest metin marka yanlış: %+v", custom)
	}

	// KATEGORİ SEÇİLMEDEN ÇÖZÜLEMİYOR ve bu uyarı olarak dönüyor.
	none, err := resolver.Resolve(context.Background(), creds,
		channel.BrandRequest{Name: "Abay"})
	if err != nil {
		t.Fatalf("hata döndü: %v", err)
	}
	if none.Resolved || none.Warning == "" {
		t.Fatalf("kategori yokken uyarı bekleniyordu: %+v", none)
	}
}

// ── Kanal adları ──────────────────────────────────────────────────────

// HER ADAPTÖR KENDİ KANALINI SÖYLÜYOR: masaüstü kanal adını veriden
// okuyor, koda yazılmıyor.
func TestAdaptersReportTheirChannel(t *testing.T) {
	t.Parallel()

	rules := []application.ChannelFieldRules{
		channel.NewTrendyolRules(),
		channel.NewHepsiburadaRules(),
		channel.NewN11Rules(),
		channel.NewPazaramaRules(),
	}
	want := []string{
		domain.MarketplaceTrendyol, domain.MarketplaceHepsiburada,
		domain.MarketplaceN11, domain.MarketplacePazarama,
	}
	for i, r := range rules {
		if r.Channel() != want[i] {
			t.Fatalf("kanal adı yanlış: %q, beklenen %q",
				r.Channel(), want[i])
		}
	}
}

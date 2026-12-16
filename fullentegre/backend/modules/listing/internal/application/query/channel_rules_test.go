// ROL:     INBOUND PORT
//          Kanal kuralı ve önizleme sorgularının testleri
//          (ADR-0055 ile Katalog'dan taşındı).
// KALIP:   -

package query_test

import (
	"context"
	"testing"

	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/application/query"
	"fullentegre/modules/listing/internal/domain"
)

// sahteKanalKurali, bir kanalın kural anlatımını taklit eder.
type sahteKanalKurali struct {
	kanal string
	metin string
}

func (r sahteKanalKurali) Channel() string { return r.kanal }

func (r sahteKanalKurali) Apply(c domain.ChannelFieldValues, suffix bool) (
	domain.ChannelFieldValues, map[domain.ChannelField]string) {

	out := c
	if suffix && c.Barcode != "" {
		out.Barcode = c.Barcode + "_ty"
	}
	return out, map[domain.ChannelField]string{
		domain.ChannelFieldBarcode: "kanal son eki eklendi",
	}
}

func (r sahteKanalKurali) ValidateTemplate(map[string]string) error {
	return nil
}

func (r sahteKanalKurali) TemplateFields() []application.ChannelTemplateField {
	return nil
}

func (r sahteKanalKurali) Describe() map[domain.ChannelField]string {
	return map[domain.ChannelField]string{
		domain.ChannelFieldBarcode: r.metin,
	}
}

// KURAL ANLATIMI KANALDAN GELİYOR, EKRANDAN DEĞİL.
//
// Bu testin kırılması, ürün formundaki ⓘ simgelerinin boş kalması ya da
// kural metninin masaüstüne gömülmesi demek. Beşinci kanal eklendiğinde
// ekranda tek satır değişmemeli.
func TestListChannelRulesReturnsEveryChannel(t *testing.T) {
	h := query.NewListChannelRulesHandler([]application.ChannelFieldRules{
		sahteKanalKurali{kanal: "trendyol", metin: "trendyol kuralı"},
		sahteKanalKurali{kanal: "hepsiburada", metin: "hepsiburada kuralı"},
		nil,
	})

	out, err := h.Handle(context.Background(), &query.ChannelRulesRequest{})
	if err != nil {
		t.Fatalf("kurallar okunamadı: %v", err)
	}
	if len(out.Rules) != 2 {
		t.Fatalf("kural sayısı %d, 2 bekleniyordu", len(out.Rules))
	}

	// SIRA SABİT: eşleme gezintisi her koşuda başka sıra veriyor.
	if out.Rules[0].Channel != "hepsiburada" ||
		out.Rules[1].Channel != "trendyol" {
		t.Fatalf("sıra sabit değil: %+v", out.Rules)
	}
	if out.Rules[1].Field != "barcode" ||
		out.Rules[1].Text != "trendyol kuralı" {
		t.Errorf("kural metni kanaldan gelmiyor: %+v", out.Rules[1])
	}
}

// ── Pazaryeri önizlemesi (change 19) ────────────────────────────────

// ÖNİZLEME KANAL KURALINI UYGULUYOR ve hiçbir şey kaydetmiyor.
//
// Bu testin kırılması, kullanıcının varyantı doldurup "Ekle" dediğinde
// pazaryeri satırlarının HAM değerle açılması demek: ekranda barkod
// "ASADA" görünürken kanala "ASADA_ty" gider ve ikisi ayrışır.
func TestChannelPreviewAppliesRules(t *testing.T) {
	h := query.NewChannelPreviewHandler([]application.ChannelFieldRules{
		sahteKanalKurali{kanal: "trendyol", metin: "kural"},
	})

	out, err := h.Handle(context.Background(), &query.ChannelPreviewRequest{
		SellerID: "11111111-1111-1111-1111-111111111111",
		Barcode:  "ASADA", SalePrice: "22", VariantPosition: 2,
	})
	if err != nil {
		t.Fatalf("önizleme alınamadı: %v", err)
	}
	if len(out.Values) != 1 {
		t.Fatalf("satır sayısı %d, 1 bekleniyordu", len(out.Values))
	}
	v := out.Values[0]
	if v.VariantPosition != 2 {
		t.Errorf("varyant sırası dönmedi: %d", v.VariantPosition)
	}
	if v.Barcode != "ASADA_ty" {
		t.Errorf("kanal kuralı uygulanmadı: %q", v.Barcode)
	}
	if v.SalePrice != "22" {
		t.Errorf("fiyat taşınmadı: %q", v.SalePrice)
	}
}

// SATICI KİMLİĞİ ZORUNLU: kimliksiz istek reddediliyor.
func TestChannelPreviewRequiresSeller(t *testing.T) {
	h := query.NewChannelPreviewHandler(nil)
	if _, err := h.Handle(context.Background(),
		&query.ChannelPreviewRequest{Barcode: "A"}); err == nil {
		t.Fatal("kimliksiz istek kabul edildi")
	}
}

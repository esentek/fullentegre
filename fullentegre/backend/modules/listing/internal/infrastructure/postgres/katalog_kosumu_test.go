// ROL:     DRIVEN ADAPTER
//          Uçtan uca testlerin Katalog koşumu: ürünü Katalog'un DIŞA
//          AÇIK HTTP yüzünden açıyor (ADR-0055 §2).
//
//          NEDEN HTTP: Listeleme, Katalog'un `internal/`'ını göremiyor
//          ve görmemeli. Ürünü SQL ile elle kurmak ise Katalog'un yazma
//          mantığını (varyant sırası, kalem bağı, tekillik) testte
//          ikinci kez yazmak olurdu; o kopya zamanla asıl koddan
//          ayrışır ve test yanlış şeyi doğrulamaya başlardı.
//
//          Bu koşum gerçek yazma yolundan geçiyor: ekran hangi uca
//          gidiyorsa test de oraya gidiyor.
// KALIP:   Test Harness

package postgres_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"

	"fullentegre/modules/catalog"
	"fullentegre/modules/partners"
	"fullentegre/pkg/database"
)

// sellerID, testlerin ortak firma kimliği.
//
// KAYIT SAHİPLİĞİ TESTLERDE DE ZORUNLU (ADR-0036): hiçbir sorgu satıcı
// kimliği olmadan çalışmıyor.
const sellerID = "11111111-1111-1111-1111-111111111111"

// katalogKosumu, Katalog'un uçlarını taşıyan sahte sunucu.
//
// BEKÇİ YOK: yetkilendirme `cmd/server/main.go` içindeki `guards`
// tablosunda kuruluyor ve onun testi ayrı (ADR-0038). Burada sınanan şey
// veri akışı.
type katalogKosumu struct {
	app *fiber.App
	t   *testing.T

	// module, Katalog'un kendisi. Listeleme'nin ürün köprüsü buna
	// bağlanıyor: köprü de üretimdeki yolu kullanıyor, ayrı bir taklit
	// değil.
	module *catalog.Module
}

// newKatalogKosumu, havuzun üstüne Katalog modülünü ve rotalarını kurar.
func newKatalogKosumu(t *testing.T, pool *database.Pool,
	deps catalog.Deps) katalogKosumu {
	t.Helper()

	mod, err := catalog.New(deps)
	if err != nil {
		t.Fatalf("katalog modülü kurulamadı: %v", err)
	}

	app := fiber.New()
	mod.RegisterRoutes(app.Group("/api/v1"))
	return katalogKosumu{app: app, t: t, module: mod}
}

// istek, gövdeli bir istek atar ve yanıtı çözer.
//
// DURUM KODU KONTROL EDİLİYOR: 2xx dışındaki her cevapta test gövdeyle
// birlikte düşüyor. Sessizce devam etmek, sonraki iddiaların anlamsız
// hata vermesine yol açardı.
func (k katalogKosumu) istek(method, yol string, govde any) map[string]any {
	k.t.Helper()

	var okuyucu io.Reader
	if govde != nil {
		b, err := json.Marshal(govde)
		if err != nil {
			k.t.Fatalf("istek gövdesi kurulamadı: %v", err)
		}
		okuyucu = bytes.NewReader(b)
	}

	req := httptest.NewRequest(method, "/api/v1"+yol, okuyucu)
	if govde != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := k.app.Test(req, -1)
	if err != nil {
		k.t.Fatalf("%s %s çağrısı düştü: %v", method, yol, err)
	}
	defer func() { _ = resp.Body.Close() }()

	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		k.t.Fatalf("%s %s -> %d: %s", method, yol, resp.StatusCode,
			string(raw))
	}

	out := map[string]any{}
	if len(bytes.TrimSpace(raw)) > 0 {
		if err := json.Unmarshal(raw, &out); err != nil {
			k.t.Fatalf("%s %s yanıtı çözülemedi: %s", method, yol,
				string(raw))
		}
	}
	return out
}

// post, kayıt açar ve kimliğini verir.
func (k katalogKosumu) post(yol string, govde any) map[string]any {
	return k.istek(http.MethodPost, yol, govde)
}

// put, kaydı günceller.
func (k katalogKosumu) put(yol string, govde any) map[string]any {
	return k.istek(http.MethodPut, yol, govde)
}

// get, kaydı okur.
func (k katalogKosumu) get(yol string) map[string]any {
	return k.istek(http.MethodGet, yol, nil)
}

// metin, yanıttaki bir alanı metin olarak verir.
func metin(m map[string]any, alan string) string {
	if v, ok := m[alan].(string); ok {
		return v
	}
	return ""
}

// dizi, yanıttaki bir alanı nesne listesi olarak verir.
func dizi(m map[string]any, alan string) []map[string]any {
	raw, _ := m[alan].([]any)
	out := make([]map[string]any, 0, len(raw))
	for _, v := range raw {
		if o, ok := v.(map[string]any); ok {
			out = append(out, o)
		}
	}
	return out
}

// testPartners, İş ortakları modülünün test kurulumu.
//
// KATALOG ONU ZORUNLU İSTİYOR: tedarikçi listesi oradan geliyor ve
// Katalog kendi tedarikçi tablosunu açmıyor (ADR-0012, ADR-0016).
func testPartners(t *testing.T) *partners.Module {
	t.Helper()
	return partners.New(partners.Deps{})
}

// ── Ürün koşumu ───────────────────────────────────────────────────────

// urunAc, kalemi ve ürünü Katalog'un uçlarından açar ve ürün kimliğini
// verir.
//
// GERÇEK YAZMA YOLU: varyant sırası, kalem bağı ve tekillik kuralları
// Katalog'un kendi kodundan geçiyor. SQL ile elle kurulsaydı o kurallar
// testte ikinci kez yazılır ve zamanla asıl koddan ayrışırdı.
func (k katalogKosumu) urunAc(baslik, birimID, kategoriID, markaID string,
	barkodlar []string) string {

	k.t.Helper()

	kalem := k.post("/catalog/items", map[string]any{
		"seller_id":  sellerID,
		"name":       baslik + " kalemi",
		"stock_code": "KLM-" + barkodlar[0],
		"unit_id":    birimID,
		// TÜR SABİTİ KATALOG'UN DİLİNDE: HTTP gövdesi ham değer
		// taşıyor, Go sabiti değil (ADR-0055 §2 — iki context
		// birbirinin tipini görmüyor).
		"item_type": "resale_good",
	})
	kalemID := metin(kalem, "id")

	varyantlar := make([]map[string]any, 0, len(barkodlar))
	for _, b := range barkodlar {
		varyantlar = append(varyantlar, map[string]any{
			"barcode":    b,
			"sale_price": "100",
			// KALEM BAĞI VARYANT BAŞINA (ADR-0049 §1).
			"items": []map[string]any{
				{"item_id": kalemID, "quantity": "1"},
			},
		})
	}

	urun := k.post("/catalog/products", map[string]any{
		"seller_id":        sellerID,
		"owner_partner_id": sellerID,
		"title":            baslik,
		"description":      "Deneme açıklaması",
		"brand_id":         markaID,
		"category_id":      kategoriID,
		"variants":         varyantlar,
		"images": []map[string]any{
			{"source": "url", "original_url": "https://a/b.jpg"},
		},
	})
	return metin(urun, "id")
}

// urunuOku, ürünü Katalog'un ucundan okur.
func (k katalogKosumu) urunuOku(productID string) map[string]any {
	k.t.Helper()
	return k.get("/catalog/products/" + productID + "?seller_id=" + sellerID)
}

// varyantGovdeleri, okunan üründen güncelleme gövdesini kurar.
//
// EKRANIN YAPTIĞI: kimlikleri VE kalem bağlarını geri gönderiyor.
// Gönderilmezse varyant kimliği değişiyor ve ona bağlı ilan satırları
// kayboluyor (ADR-0052); kalem bağı gönderilmezse ürün kalemsiz kalıyor.
func varyantGovdeleri(urun map[string]any) []map[string]any {
	out := []map[string]any{}
	for _, v := range dizi(urun, "variants") {
		kalemler := []map[string]any{}
		for _, b := range dizi(v, "items") {
			kalemler = append(kalemler, map[string]any{
				"item_id":  metin(b, "item_id"),
				"quantity": metin(b, "quantity"),
			})
		}
		// FİYAT VE STOK DA TAŞINIYOR: gönderilmezse güncelleme onları
		// boşaltıyor ve kanala giden türetilmiş değer boş kalıyor.
		out = append(out, map[string]any{
			"id":           metin(v, "id"),
			"barcode":      metin(v, "barcode"),
			"merchant_sku": metin(v, "merchant_sku"),
			"list_price":   metin(v, "list_price"),
			"sale_price":   metin(v, "sale_price"),
			"vat_rate":     metin(v, "vat_rate"),
			"items":        kalemler,
		})
	}
	return out
}

// urunuGuncelle, ürünü verilen başlık ve varyant listesiyle günceller.
func (k katalogKosumu) urunuGuncelle(productID, baslik string,
	urun map[string]any, varyantlar []map[string]any) {

	k.t.Helper()
	k.put("/catalog/products/"+productID, map[string]any{
		"seller_id":        sellerID,
		"owner_partner_id": sellerID,
		"title":            baslik,
		"description":      metin(urun, "description"),
		"brand_id":         metin(urun, "brand_id"),
		"category_id":      metin(urun, "category_id"),
		"variants":         varyantlar,
		"images": []map[string]any{
			{"source": "url", "original_url": "https://a/b.jpg"},
		},
	})
}

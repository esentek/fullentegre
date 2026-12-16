// ROL:     DRIVEN ADAPTER
//          application/port.go'daki ChannelProductPublisher,
//          ChannelDispatchResultReader, ChannelListingReader ve
//          ChannelListingActions port'larını karşılayan kanal
//          adaptörlerinin ORTAK YARDIMCILARI (change 20).
//
//          KURAL BURADA DEĞİL, KANAL DOSYASINDA — rules.go ile aynı
//          ayrım. Burada yalnız "izin matrisini tablodan oku", "gövdeyi
//          JSON olarak gönder" gibi mekanik var; hangi pazaryerinin
//          hangi statüde neye izin verdiği o pazaryerinin kendi
//          dosyasında duruyor.
// KALIP:   Template Method (GoF, davranışsal)

package channel

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/domain"
)

// resultBodyLimit, sonuç cevabından ham saklanacak azami bayt.
//
// SINIRLI OKUNUYOR: bin kalemlik bir gönderimin cevabı megabaytlarca
// olabiliyor ve tamamını veritabanına yazmanın faydası yok. Sınıra
// dayanan cevap kesilmiş olarak saklanıyor; şemayı sabitlemek için
// gereken alanlar cevabın başında duruyor.
const resultBodyLimit = 256 * 1024

// readRawBody, cevabı sınırlı okur ve ham hâlini geri verir.
//
// HAM GÖVDE SAKLANIYOR (ADR-0054 §5): dört pazaryerinde de şeması
// belgelenmemiş alanlar var. Tipe bağlanmayan her şey burada duruyor ve
// ilk canlı gönderimlerden sonra şema buradan sabitleniyor.
func readRawBody(r io.Reader) ([]byte, error) {
	return io.ReadAll(io.LimitReader(r, resultBodyLimit))
}

// decodeRaw, ham gövdeyi hem çözer hem geri verir.
//
// İKİSİ BİRDEN GEREKİYOR: çözülen alanlardan ilan güncelleniyor, ham
// gövdeden belgelenmemiş alanlar okunuyor. Gövde bir kez okunabildiği
// için ikisi aynı yerde yapılıyor.
func decodeRaw(r io.Reader, into any) ([]byte, error) {
	raw, err := readRawBody(r)
	if err != nil {
		return nil, fmt.Errorf("cevap okunamadı: %w", err)
	}
	if err := json.Unmarshal(raw, into); err != nil {
		return raw, fmt.Errorf("cevap çözülemedi: %w", err)
	}
	return raw, nil
}

// jsonBody, isteğin gövdesini JSON olarak hazırlar.
func jsonBody(v any) (*bytes.Reader, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("istek gövdesi kurulamadı: %w", err)
	}
	return bytes.NewReader(b), nil
}

// actionMatrix, HAM STATÜDEN izin verilen işlere eşleme.
//
// VERİ, KOD DEĞİL (ADR-0054 §3). Dört pazaryeri × sekiz statü × yedi iş
// bir if zinciriyle yazıldığında okunmaz oluyor ve beşinci pazaryeri
// eklenince her ekran tek tek açılıyor. Kanal dosyası tabloyu yazıyor,
// ekran bu tabloya soruyor.
type actionMatrix struct {
	// allowed, ham statü adından izin verilen işlere.
	//
	// ANAHTAR PAZARYERİNİN KENDİ KELİMESİ, bizim ortak sözlüğümüz
	// değil: kullanıcı pazaryeri panelinde o kelimeyi görüyor.
	allowed map[string][]application.ListingAction

	// reasons, statü başına "bu statüde neden yapılamıyor" metni.
	//
	// STATÜ BAŞINA, İŞ BAŞINA DEĞİL: sebep neredeyse her zaman statünün
	// kendisi ("ürün onay sürecinde"). İş başına ayrı metin gerekirse
	// actionReasons dolduruluyor.
	reasons map[string]string

	// actionReasons, statü + iş çiftine özel metin. Boşsa reasons
	// kullanılıyor.
	actionReasons map[string]map[application.ListingAction]string

	// unknownReason, tanınmayan statüde yazılacak metin.
	unknownReason string
}

// lookupStatus, ham statüyü tabloda arar.
//
// BÜYÜK-KÜÇÜK HARF AYIRT EDİLMİYOR: aynı pazaryeri aynı statüyü iki
// farklı uçta iki farklı yazımla döndürebiliyor (n11'de `Active` ile
// `ACTIVE`). Yazım farkı yüzünden bütün düğmeleri kapatmak kullanıcıyı
// sebepsiz durdururdu.
func (m actionMatrix) lookupStatus(status string) (
	[]application.ListingAction, bool) {

	key := strings.ToLower(strings.TrimSpace(status))
	for name, actions := range m.allowed {
		if strings.ToLower(name) == key {
			return actions, true
		}
	}
	return nil, false
}

// allowedActions, o statüde açık olan işleri verir.
//
// TANINMAYAN STATÜ HATA DEĞİL, BOŞ LİSTE: pazaryeri yeni bir statü adı
// döndürdüğünde ekran bütün düğmeleri kapatıp sebebini yazıyor.
// Uydurulmuş izin, kullanıcıyı pazaryerinin reddedeceği bir işe
// yollardı.
func (m actionMatrix) allowedActions(status string) []application.ListingAction {
	actions, ok := m.lookupStatus(status)
	if !ok {
		return nil
	}
	// KOPYA DÖNÜYOR: çağıran diziyi sıralarsa ya da eklerse tablo
	// bozulurdu ve bozulma başka bir satıcının ekranında görünürdü.
	out := make([]application.ListingAction, len(actions))
	copy(out, actions)
	return out
}

// actionReason, izin verilmeyen işin neden kapalı olduğunu söyler.
func (m actionMatrix) actionReason(status string,
	action application.ListingAction) string {

	key := strings.ToLower(strings.TrimSpace(status))
	for name, byAction := range m.actionReasons {
		if strings.ToLower(name) != key {
			continue
		}
		if text, ok := byAction[action]; ok {
			return text
		}
	}
	for name, text := range m.reasons {
		if strings.ToLower(name) == key {
			return text
		}
	}
	return m.unknownReason
}

// ── Ham statü → ekranın okuduğu alanlar ───────────────────────────────

// statusRow, bir ham statünün ekrandaki karşılığı.
//
// TEK SATIR = BELGEDEKİ TEK SATIR. Her kanal dosyası bu satırları
// `pazaryeri_statu_islemleri.md`'nin "Üst kova ve alt durum nasıl
// türüyor" ve "Alan alan güncelleme izni" tablolarından birebir
// yazıyor; belgede olmayan durum için satır yazılmıyor.
type statusRow struct {
	// group, üst kova. BOŞ BIRAKILMIYOR: satır varsa kovası var.
	group string

	// detail, alt durum. `aktif` kovasında boş.
	detail string

	// fields, pazaryerinin o statüde güncellemeyi kabul ettiği alanlar.
	// Boş dizi = hiçbir alan güncellenmiyor.
	fields []string

	// reason, pazaryeri HİÇ METİN VERMEDİĞİNDE yazılacak cümle.
	//
	// PAZARYERİNİN METNİ HER ZAMAN ÖNCELİKLİ (ADR-0054 §1, §4): bu
	// alan onun yerine geçmiyor, yalnız boşluğunu dolduruyor.
	//
	// NEDEN GEREKİYOR: "Kilitliler" ve "Satışa Kapananlar" kovalarında
	// ekran her satırın yanına sebep yazıyor. Trendyol kilidin
	// sebebini `lockReason` alanında veriyor ama arşiv ve satışa
	// kapalı için HİÇBİR metin döndürmüyor — orada sebep bayrağın
	// kendisi. Boş bırakılsaydı kullanıcı ilanın neden pasif
	// olduğunu ekrandan okuyamaz, pazaryeri paneline gitmek zorunda
	// kalırdı.
	//
	// BOŞ BIRAKILABİLİR: pazaryerinin metin verdiği statülerde
	// (ret, revize) uydurma bir cümle yazmanın anlamı yok.
	reason string
}

// statusTable, ham statü adından ekran karşılığına eşleme.
//
// VERİ, KOD DEĞİL (ADR-0054 §3) — izin matrisiyle aynı gerekçe. Tablo
// kanalın kendi dosyasında, izin matrisinin yanında duruyor; ortak olan
// yalnız arama mekaniği.
type statusTable struct {
	rows map[string]statusRow
}

// lookup, ham statüyü tabloda arar.
//
// BÜYÜK-KÜÇÜK HARF AYIRT EDİLMİYOR: izin matrisindeki lookupStatus ile
// aynı gerekçe — aynı pazaryeri aynı statüyü iki uçta iki ayrı yazımla
// döndürebiliyor.
func (t statusTable) lookup(status string) (statusRow, bool) {
	key := strings.ToLower(strings.TrimSpace(status))
	if key == "" {
		return statusRow{}, false
	}
	for name, row := range t.rows {
		if strings.ToLower(name) == key {
			return row, true
		}
	}
	return statusRow{}, false
}

// statuses, tabloda tanınan statüleri sıralı verir.
func (t statusTable) statuses() []string {
	out := make([]string, 0, len(t.rows))
	for name := range t.rows {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// copyFields, alan listesinin kopyasını verir.
//
// KOPYA ZORUNLU: çağıran diziye eklerse tablo bozulur ve bozulma başka
// bir satıcının ekranında görünür.
func copyFields(fields []string) []string {
	if len(fields) == 0 {
		return nil
	}
	out := make([]string, len(fields))
	copy(out, fields)
	return out
}

// positiveStock, stoğun sıfırdan büyük olup olmadığını söyler.
//
// nil = BİLİNMİYOR ve bilinmeyen sıfır sayılmıyor: stoğu hiç okunmamış
// bir ilanı "tükendi" diye göstermek, kullanıcıyı olmayan bir eksiği
// kapatmaya yollardı.
func positiveStock(stock *int64) bool {
	return stock != nil && *stock > 0
}

// zeroStock, stoğun KESİN sıfır olduğunu söyler.
func zeroStock(stock *int64) bool {
	return stock != nil && *stock <= 0
}

// zeroPrice, satış fiyatının KESİN sıfır olduğunu söyler.
func zeroPrice(price *domain.Money) bool {
	return price != nil && int64(*price) <= 0
}

// statuses, tabloda tanınan statüleri sıralı verir. Testte ve
// belgelemede kullanılıyor.
func (m actionMatrix) statuses() []string {
	out := make([]string, 0, len(m.allowed))
	for name := range m.allowed {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// uniqueReasons, aynı metni iki kez saklamayı engeller.
//
// GEREKİYOR, çünkü bazı pazaryerleri aynı sebebi iki ayrı dizide
// döndürüyor (n11 hem `sku.reasons` hem `skus.content[].reasons`).
// Kullanıcıya aynı cümleyi iki kez göstermenin anlamı yok; sebebin
// KENDİSİ yine de hiç seçilmiyor, yalnız tekrarı atılıyor.
func uniqueReasons(groups ...[]string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, 4)
	for _, g := range groups {
		for _, raw := range g {
			text := strings.TrimSpace(raw)
			if text == "" || seen[text] {
				continue
			}
			seen[text] = true
			out = append(out, text)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// postJSON, kimlikli bir JSON POST isteği kurar.
//
// İSTEK KURMA KANALDA KALIYOR: başlıklar pazaryerine göre değiştiği
// için istek kurucu parametre olarak geliyor. Burada yalnız gövdenin
// JSON'a çevrilmesi ve içerik başlığı ortak.
func postJSON(ctx context.Context, url string, payload any,
	build func(ctx context.Context, method, url string,
		body io.Reader) (*http.Request, error)) (*http.Request, error) {

	body, err := jsonBody(payload)
	if err != nil {
		return nil, err
	}
	req, err := build(ctx, http.MethodPost, url, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	return req, nil
}

// parseInt64, metni tam sayıya çevirir; çevrilemezse sıfır.
//
// HATA DÖNMÜYOR: bu alanlar kayıt anında zaten doğrulanıyor. Gönderim
// anında boş ya da bozuk bir değer, o alanın gönderilmemesi demek —
// pazaryeri eksik alanı kendi hata metniyle söylüyor ve o metin
// kullanıcıya olduğu gibi gösteriliyor. Burada hata döndürmek, aynı
// bilgiyi bizim kelimelerimizle ikinci kez söylemek olurdu.
func parseInt64(s string) int64 {
	n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil {
		return 0
	}
	return n
}

// parseFloat, metni ondalık sayıya çevirir; çevrilemezse sıfır.
//
// VİRGÜL NOKTAYA ÇEVRİLİYOR: fiyat alanları kullanıcıdan Türkçe
// biçimde ("129,90") gelebiliyor, dört pazaryeri de nokta bekliyor.
func parseFloat(s string) float64 {
	t := strings.ReplaceAll(strings.TrimSpace(s), ",", ".")
	f, err := strconv.ParseFloat(t, 64)
	if err != nil {
		return 0
	}
	return f
}

// ── Sebep metninin ayrıştırılması ──────────────────────────────────────

// reasonSeparator, birleştirilmiş sebep metinlerini ayıran işaret.
//
// ADAPTÖRLERİN HEPSİ BU İŞARETLE BİRLEŞTİRİYOR: `uniqueReasons`
// sonucunu " · " ile yan yana koyuyorlar. Ayırma işlemi de aynı
// işarete bakıyor; ikisi ayrışırsa süzgeç tek bir dev sebep görür.
const reasonSeparator = " · "

// splitPlainReasons, kodsuz sebep metnini ayrı sebeplere böler.
//
// ÜÇ KANALIN ORTAK DAVRANIŞI: Trendyol, n11 ve Pazarama hata KODU
// vermiyor, serbest metin veriyor (ADR-0054 §4). Metin olduğu gibi
// taşınıyor, çevrilmiyor (ADR-0054 §1) ve `Code` boş kalıyor — ekran
// süzgeci o sebebi metniyle süzüyor.
//
// BOŞ METİN BOŞ LİSTE: sebebi olmayan ilan süzgeç listesinde
// görünmüyor.
func splitPlainReasons(raw string) []application.ListingReason {
	parts := strings.Split(raw, reasonSeparator)
	out := make([]application.ListingReason, 0, len(parts))
	for _, p := range parts {
		text := normalizeReason(p)
		if text == "" {
			continue
		}
		out = append(out, application.ListingReason{Label: text})
	}
	return out
}

// normalizeReason, sebep metnini sadeleştirir.
//
// NEDEN GEREKİYOR: metinler serbest ve pazaryerinin elinde. Aynı sebep
// iki ilanda bir satır sonu ya da çift boşluk farkıyla gelebiliyor;
// sadeleştirilmezse süzgeç listesinde aynı sebep iki kez görünür ve
// kullanıcı hangisini seçeceğini bilemez.
//
// YALNIZ BOŞLUK SADELEŞTİRİLİYOR: harf, noktalama ve büyük-küçük
// durumu olduğu gibi kalıyor. Fazlasına dokunmak pazaryerinin metnini
// değiştirmek olurdu (ADR-0054 §1).
func normalizeReason(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// statusFilterCodes, sınıflandırma sonucunu süzgeç koduna çevirir.
//
// DÖRT KANALIN ORTAK DAVRANIŞI: panel kovası `Classify`'ın ürettiği
// `status_group` / `status_detail` değerleriyle anlatılıyor ve süzgeç
// kodları da o değerler. Ayrı bir kod kümesi uydurulsaydı iki yerde
// iki ayrı eşleme tutmak gerekir, biri ötekinden sessizce ayrışırdı.
//
// EN ALT KOD DÖNÜYOR: alt durum varsa o, yoksa üst kova. Üst kovanın
// sayısı çocuklarının toplamından çıkıyor; satır iki yerde sayılmıyor.
//
// TANINMAYAN STATÜ HİÇ ANAHTAR DÖNDÜRMÜYOR (ADR-0054 §5): o satır
// hiçbir kovada sayılmıyor. Uydurulmuş bir kovaya koymak, kullanıcıyı
// yanlış sayıya baktırmak olurdu.
func statusFilterCodes(
	view application.ListingStatusView) map[string][]string {

	if view.Group == "" {
		return map[string][]string{}
	}

	// ÜST KOVA KODU HER ZAMAN, ALT KOVA VARSA O DA.
	//
	// Üst kovanın sayısı çocuklarının toplamından ÇIKARILMIYOR: aynı
	// ilan iki çocuğa birden düşebiliyor (Trendyol'da arşivde + kara
	// liste) ve toplam gerçek ilan sayısını aşardı. Üst kova satırı
	// bir kez sayıyor, çocuklar kendi bayraklarını sayıyor —
	// pazaryerinin kendi panelindeki davranış da bu.
	codes := []string{view.Group}
	if view.Detail != "" {
		codes = append(codes, view.Detail)
	}
	return map[string][]string{application.ListingFilterKeyStatus: codes}
}

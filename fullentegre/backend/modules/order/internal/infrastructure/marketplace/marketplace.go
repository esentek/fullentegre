// ROL:     DRIVEN ADAPTER
//          application/port.go'daki OrderFetcher ve PackagePreparer
//          port'larını pazaryeri başına karşılayan adapter'ların ortak
//          iskeleti (ADR-0006). Pazaryerine özgü her şey kendi dosyasında;
//          burada yalnız paylaşılan yardımcılar var.
//
//          ADAPTER'LAR BİRBİRİNİ İMPORT ETMEZ. Her biri yalnız portu
//          karşılar; hangisinin kullanılacağına module.go'daki tablo karar
//          verir.
// KALIP:   Strategy (GoF, davranışsal) — pazaryeri başına çekme stratejisi

package marketplace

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
	"time"

	"github.com/google/uuid"

	"fullentegre/modules/order/internal/application"
	"fullentegre/modules/order/internal/domain"
	"fullentegre/pkg/apperr"
	"fullentegre/pkg/httpclient"
)

// doer, isteği atan taraf. pkg/httpclient.Client bunu karşılıyor; testte
// sahtesi veriliyor.
//
// Arayüz burada tanımlı çünkü onu KULLANAN taraf burası (Go deyimi).
type doer interface {
	Do(ctx context.Context, key httpclient.Key, req *http.Request) (*http.Response, error)
}

// istanbul, kullanıcıya gösterim ve saat dilimsiz tarihleri çözme için.
// Saklama her zaman UTC; bu yalnız çevirmek için kullanılıyor.
var istanbul = time.FixedZone("Europe/Istanbul", 3*60*60)

// --- Zaman çevirme ---
//
// Pazaryerleri tarihi dört ayrı biçimde gönderiyor ve İKİSİ TUZAK:
//
//	Trendyol     epoch ms — orderDate GMT+3, createdDate GMT (AYNI yanitta!)
//	N11          epoch ms, GMT+3
//	Hepsiburada  "2018-12-21T09:34:47" — SAAT DILIMI YOK
//	Pazarama     "2026-02-18T19:00:00+03:00" — offsetli, guvenli
//
// Bu yüzden tek bir "tarih çevir" yardımcısı yok: her adapter kendi alanını
// kendi dilimiyle çözüyor. Saat dilimsiz bir metni yerel saat sanmak üç
// saatlik kaymaya yol açıyor.

// epochMillisUTC, UTC kabul edilen epoch milisaniyeyi zamana çevirir.
// Trendyol'un createdDate alanı böyle geliyor.
func epochMillisUTC(ms int64) time.Time {
	if ms == 0 {
		return time.Time{}
	}
	return time.UnixMilli(ms).UTC()
}

// epochMillisLocal, GMT+3 kabul edilen epoch milisaniyeyi UTC'ye çevirir.
//
// Trendyol ve N11 "Timestamp (milliseconds) ve GMT +3" diyor. Epoch zaten
// mutlak bir an; buradaki "GMT+3" ifadesi pazaryerinin sayıyı yerel saatten
// üretmesinden geliyor, yani üç saatlik kayma içeriyor.
func epochMillisLocal(ms int64) time.Time {
	if ms == 0 {
		return time.Time{}
	}
	return time.UnixMilli(ms).Add(-3 * time.Hour).UTC()
}

// toEpochMillisLocal, epochMillisLocal'in tersi: istek parametresi kurarken.
func toEpochMillisLocal(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.Add(3 * time.Hour).UnixMilli()
}

// isoNoZone, saat dilimi TAŞIMAYAN tarih metnini çözer ve Türkiye yerel
// saati varsayarak UTC'ye çevirir.
//
// BİÇİM LİSTESİ BELGELERDEN GELİYOR, uydurulmuyor. Pazaryerleri aynı
// yanıtta bile farklı biçim kullanabiliyor:
//
//	Hepsiburada  "2018-12-21T09:34:47"        saniyeli, T ayraçlı
//	Pazarama     "2026-02-17 17:23"           SANİYESİZ, boşluk ayraçlı
//	             "2026-02-18T19:00:00+03:00"  aynı yanıtta, offsetli
//	N11 SOAP     "22/08/2016 14:40"           gün/ay/yıl
//	N11 REST     "1731312671000"              epoch milisaniye, GMT+3
//
// Tanınmayan biçim HATA döndürüyor; çağıran sıfır zaman saklıyor ve panelde
// tarih "—" görünüyor. Uydurma bir tarih yazmaktan iyidir: yanlış tarih
// sessizce doğru sanılır, boş tarih fark edilir.
func isoNoZone(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, nil
	}

	// Epoch milisaniye düz sayı olarak gelebiliyor (N11 REST). Belge "GMT +3"
	// diyor: sayı yerel saatten üretildiği için üç saat kayma içeriyor.
	if ms, err := strconv.ParseInt(s, 10, 64); err == nil && len(s) >= 10 {
		return epochMillisLocal(ms), nil
	}

	for _, layout := range []string{
		"2006-01-02T15:04:05.999999999",
		"2006-01-02T15:04:05",
		"2006-01-02T15:04",
		"2006-01-02 15:04:05.999999999",
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
		"2006-01-02",
		"02/01/2006 15:04:05",
		"02/01/2006 15:04",
		"02/01/2006",
	} {
		if t, err := time.ParseInLocation(layout, s, istanbul); err == nil {
			return t.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf("tarih çözümlenemedi: %q", s)
}

// isoWithZone, saat dilimi taşıyabilen tarih metnini çözer.
//
// Offset varsa varsayım gerekmiyor. Offsetsiz geldiyse isoNoZone'a
// düşüyor — Pazarama sipariş tarihini offsetsiz, termin tarihini offsetli
// gönderiyor, ikisi de bu fonksiyondan geçiyor.
func isoWithZone(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, nil
	}
	for _, layout := range []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02T15:04:05.999999999Z07:00",
	} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC(), nil
		}
	}
	// Offsetsiz geldiyse yerel saat varsayılıyor.
	return isoNoZone(s)
}

// --- Para ---

// toMinorUnits, ondalık tutarı kuruşa çevirir. Para kayan sayıyla taşınmıyor;
// yuvarlama hatası birikiyor.
func toMinorUnits(v float64) int64 {
	return int64(v*100 + 0.5)
}

// --- HTTP ---

// request, pazaryerine istek atar ve JSON yanıtı çözer.
//
// Hata sınıflandırması taşıma katmanında yapılıyor (pkg/httpclient):
// ulaşılamadı, zaman aşımı, devre açık ve 5xx oradan geliyor. Burada yalnız
// 4xx ve gövde çözümleme ele alınıyor.
func request(ctx context.Context, c doer, key httpclient.Key, req *http.Request, dest any) error {
	resp, err := c.Do(ctx, key, req)
	if resp != nil {
		defer func() { _, _ = io.Copy(io.Discard, resp.Body); _ = resp.Body.Close() }()
	}
	if err != nil {
		return err
	}

	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return apperr.Invalid("marketplace.unauthorized",
			"pazaryeri kimlik bilgilerini kabul etmedi")
	}
	if resp.StatusCode >= 400 {
		// HAM GÖVDE HATAYA YAZILMIYOR: pazaryeri hata gövdesinde
		// gönderdiğimiz isteği (müşteri adı, adres) geri yansıtabiliyor ve
		// bu hata log'a düşüyor. Yalnız durum kodu ve pazaryerinin kendi
		// hata kodu / mesajı taşınıyor (errorSummary).
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return fmt.Errorf("pazaryeri %d döndü%s", resp.StatusCode, errorSummary(body))
	}

	if dest == nil {
		return nil
	}

	// Gövde önce okunuyor, sonra çözümleniyor: çözümleme patlarsa yanıtın
	// ŞEKLİNİ söyleyebilmek için. "cannot unmarshal object into []X"
	// hatası tek başına hangi alan adının beklendiğini söylemiyor ve
	// pazaryeri belgesi her ucun alan listesini vermiyor.
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseSize))
	if err != nil {
		return fmt.Errorf("pazaryeri yanıtı okunamadı: %w", err)
	}
	if err := json.Unmarshal(body, dest); err != nil {
		return fmt.Errorf("pazaryeri yanıtı çözümlenemedi: %w%s", err, responseShape(body))
	}
	return nil
}

// maxResponseSize, okunacak en büyük yanıt. Sayfa başına en çok 200 kayıt
// geliyor; 32 MB bunun fazlasıyla üstünde ve kötü niyetli bir yanıtın
// belleği doldurmasını engelliyor.
const maxResponseSize = 32 << 20

// responseShape, çözümlenemeyen yanıtın ÜST DÜZEY ALAN ADLARINI verir.
//
// Niçin yalnız adlar: değerler müşteri adı, adres, telefon taşıyor; log'a
// yazılmaz. Alan adları ise tam olarak eksik olan bilgi — hangi anahtarın
// altına sarıldığını söylüyor ve tahmin etmeye gerek bırakmıyor.
func responseShape(body []byte) string {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(body, &obj); err != nil || len(obj) == 0 {
		return ""
	}
	names := make([]string, 0, len(obj))
	for k := range obj {
		names = append(names, k)
	}
	sort.Strings(names)
	return " (yanıttaki alanlar: " + strings.Join(names, ", ") + ")"
}

// errorSummary, pazaryerinin hata gövdesinden YALNIZ hata kodunu ve hata
// mesajını çıkarır; ham gövde hiçbir zaman döndürülmez.
//
// Niçin: hata gövdesi gönderdiğimiz isteği yansıtabiliyor (müşteri adı,
// adres, telefon). Hata metni log'a düşüyor; ham gövde orada kişisel veri
// demek. Pazaryerlerinin hata biçimleri farklı ama alan adları ortak bir
// kümeden geliyor (code, errorCode, key, messageCode / message,
// userMessage, detail, title); bu adlardaki ilk dolu değer alınıyor.
// "errors" dizisi varsa ilk elemanına bakılıyor.
//
// Gövde JSON değilse ya da bu alanlar yoksa boş döner: durum kodu tek
// başına kalır.
func errorSummary(body []byte) string {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(body, &obj); err != nil || len(obj) == 0 {
		return ""
	}
	// Trendyol hatayı "errors" dizisinde veriyor.
	if raw, ok := obj["errors"]; ok {
		var list []map[string]json.RawMessage
		if json.Unmarshal(raw, &list) == nil && len(list) > 0 {
			for k, v := range list[0] {
				if _, exists := obj[k]; !exists {
					obj[k] = v
				}
			}
		}
	}

	code := firstStringField(obj, "code", "errorCode", "messageCode", "key", "error")
	msg := firstStringField(obj, "message", "userMessage", "errorMessage", "detail", "title")
	parts := make([]string, 0, 2)
	if code != "" {
		parts = append(parts, "kod="+code)
	}
	if msg != "" {
		parts = append(parts, "mesaj="+msg)
	}
	if len(parts) == 0 {
		return ""
	}
	return " (" + strings.Join(parts, ", ") + ")"
}

// maxErrorField, hata özetine alınan tek alanın en uzun hâli. Mesaj alanı
// da isteği yansıtabildiği için kısa tutuluyor.
const maxErrorField = 160

// firstStringField, verilen adlardan ilk DOLU metin ya da sayı alanını verir.
func firstStringField(obj map[string]json.RawMessage, names ...string) string {
	for _, n := range names {
		raw, ok := obj[n]
		if !ok {
			continue
		}
		var s string
		if json.Unmarshal(raw, &s) != nil {
			var num json.Number
			if json.Unmarshal(raw, &num) != nil {
				continue
			}
			s = num.String()
		}
		s = strings.Join(strings.Fields(s), " ")
		if s == "" {
			continue
		}
		if r := []rune(s); len(r) > maxErrorField {
			s = string(r[:maxErrorField]) + "…"
		}
		return s
	}
	return ""
}

// key, hız sınırı ve devre kesicinin anahtarı: pazaryeri × satıcı.
func key(mp domain.Marketplace, sellerID string) httpclient.Key {
	return httpclient.Key{Source: string(mp), Seller: sellerID}
}

// requiredCred, zorunlu kimlik alanını okur; boşsa hata döner.
func requiredCred(creds map[string]string, field, label string) (string, error) {
	v := strings.TrimSpace(creds[field])
	if v == "" {
		return "", apperr.Invalid("marketplace.credential_missing",
			label+" alanı boş olamaz")
	}
	return v, nil
}

// --- Kimlik üretimi ---
//
// Pazaryerinden gelen kayıtlara bizim kimliğimizi burada veriyoruz. Kimlik
// üretimi domain'in işi değil (ADR-0009).

// newID, yeni bir kimlik üretir. Sıralı UUID (v7) kullanılıyor: kayıtlar
// zamana göre sıralı yazıldığı için indeks parçalanması azalıyor.
func newID() string {
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.NewString() // v7 üretilemezse v4 yeterli
	}
	return id.String()
}

// itoa, sayısal kimlikleri metne çevirir (Pazarama paket numarası gibi).
func itoa(n int64) string { return strconv.FormatInt(n, 10) }

// --- Beyan yardımcıları ---

// statusMapper, bir pazaryerinin ham durum adını bizim durumumuza çeviren
// işlev. Her adapter kendi tablosunu veriyor.
//
// AÇIK/KAPALI KARARI DA BURADA: aynı ad iki pazaryerinde zıt anlama
// gelebiliyor (Hepsiburada'da bozulan paket canlı, Trendyol ve N11'de ölü).
// Ortak bir canonical set bu kararı süremez.
type statusMapper func(raw string) (domain.LocalStatus, bool)

var _ = application.Capabilities{} // port'a bağlılık burada görünsün

// --- Pencere dilimleme (ADR-0023 kural 6) ---

// splitWindow, pencereyi en çok boy uzunluğunda parçalara böler.
//
// Niçin ortak: dilimleme ARİTMETİK, pazaryeri kuralı değil. Dilim BOYU
// pazaryerine ait ve her adapter kendi sabitini veriyor; bölme işleminin
// dört yerde tekrarlanmasının bir faydası yok.
//
// Parçalar erkenden geçe sıralı ve bitişik: bir parçanın Until'i sonraki
// parçanın Since'i. Boşluk bırakılmıyor — bırakılsa aradaki sipariş hiç
// istenmemiş olurdu.
//
// Pencere sağlam değilse (sıfır değer ya da ters sıra) tek parça olarak
// olduğu gibi dönüyor: adapter yine bir istek atıyor, sessizce hiçbir şey
// yapmadan dönmüyor.
func splitWindow(w application.SyncWindow, size time.Duration) []application.SyncWindow {
	if size <= 0 || w.Span() == 0 || w.Span() <= size {
		return []application.SyncWindow{w}
	}

	parts := make([]application.SyncWindow, 0, int(w.Span()/size)+1)
	for start := w.Since; start.Before(w.Until); start = start.Add(size) {
		end := start.Add(size)
		if end.After(w.Until) {
			end = w.Until
		}
		parts = append(parts, application.SyncWindow{
			Since: start, Until: end, State: w.State,
		})
	}
	return parts
}

// uniqueOrders, sipariş numarasına göre tekilleştirme defteri.
//
// Dilim sınırları çakışma paylı olduğu için aynı sipariş iki dilimden
// dönebiliyor. Depo bunu zaten çoğaltmıyor ama aynı turda iki kez yazmanın
// da faydası yok.
type uniqueOrders struct {
	list  []*domain.Order
	index map[string]int
}

func newUniqueOrders() *uniqueOrders {
	return &uniqueOrders{index: map[string]int{}}
}

// add, siparişi deftere koyar. Aynı numara ikinci kez gelirse SONRAKİ
// kazanıyor: dilimler erkenden geçe gidiyor, yani sonraki her zaman daha
// güncel durumu taşıyor.
func (t *uniqueOrders) add(o *domain.Order) {
	if o == nil {
		return
	}
	orderNo := o.MarketplaceOrderNo()
	if i, ok := t.index[orderNo]; ok {
		t.list[i] = o
		return
	}
	t.index[orderNo] = len(t.list)
	t.list = append(t.list, o)
}

func (t *uniqueOrders) all() []*domain.Order { return t.list }

// jsonRequest, JSON gövdeli istek kurar.
func jsonRequest(ctx context.Context, method, u string, body any) (*http.Request, error) {
	data, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("istek gövdesi hazırlanamadı: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	return req, nil
}

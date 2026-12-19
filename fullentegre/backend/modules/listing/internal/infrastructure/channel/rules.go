// ROL:     DRIVEN ADAPTER
//          application/port.go'daki ChannelFieldRules, ChannelAttributeSource
//          ve ChannelCatalogQuery port'larını karşılayan kanal
//          adaptörlerinin ORTAK YARDIMCILARI (ADR-0006, change 19 · 4.
//          karar).
//
//          KURAL BURADA DEĞİL, KANAL DOSYASINDA. Burada yalnız "kırp",
//          "boşluğu sil", "sola sıfır doldur" gibi alan alan dönüşümün
//          mekaniği var; hangi kanalın hangi sınırı koyduğu her kanalın
//          kendi dosyasında duruyor. Mekaniği ortaklamak iki kanalın aynı
//          işi iki ayrı yazmasını engelliyor; kuralı ortaklamak ise
//          kanalların birbirine karışması demek olurdu.
//
//          PAZARYERİ KATEGORİ İSTEMCİLERİNDEN AYRI (marketplace/): bu paket
//          onu import etmiyor, o da bunu. Ortak olan yalnız pkg/httpclient.
// KALIP:   -

package channel

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"unicode"

	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/domain"
	"fullentegre/pkg/httpclient"
)

// doer, httpclient.Client'ın bu paketin kullandığı yüzü.
//
// ARAYÜZ OLARAK DURUYOR ki test sahte bir taşıyıcı verebilsin. Kategori
// istemcilerindeki aynı adlı arayüzden AYRI bir tanım: iki adaptör
// birbirini import etmesin diye (ADR-0044).
type doer interface {
	Do(ctx context.Context, key httpclient.Key, req *http.Request) (
		*http.Response, error)
}

// errorBodyLimit, hata gövdesinden okunacak azami bayt.
//
// SINIRLI OKUNUYOR: hata gövdesi beklenmedik biçimde büyük olabiliyor ve
// tamamını belleğe almanın faydası yok.
const errorBodyLimit = 2048

// Pazaryeri cevaplarının BAŞARILI gövdesinden okunacak azami bayt.
//
// SINIRSIZ OKUNMUYOR: bozuk ya da kötü niyetli bir cevap sonu gelmeyen bir
// gövde gönderebilir ve tamamı belleğe alınırsa süreç düşer. Sınırlar
// gerçek cevapların çok üstünde tutuldu; aşılırsa çözümleme hata veriyor.
const (
	// schemaBodyLimit, kategori öznitelik şeması gibi büyük listeler için.
	schemaBodyLimit = 32 << 20

	// smallBodyLimit, marka, jeton ve barkod sorgusu gibi küçük cevaplar.
	smallBodyLimit = 4 << 20
)

// readErrorBody, hata cevabının gövdesini sınırlı okur.
func readErrorBody(r io.Reader) string {
	body, _ := io.ReadAll(io.LimitReader(r, errorBodyLimit))
	return strings.TrimSpace(string(body))
}

// maxOptionPages, bir özniteliğin değer listesi için gezilecek azami sayfa.
//
// BU KANALIN SINIRI DEĞİL, DÖNGÜ KORUMASI. Uç bozulup her sayfada aynı
// veriyi döndürürse döngü hiç bitmez. Bine kadar değer dönen bir uçta beş
// sayfa beş bin değer demek; sınıra dayanmak verinin bozuk olduğunu
// söylüyor.
const maxOptionPages = 5

// truncateRunes, metni KARAKTER (rune) bazında kırpar.
//
// BAYT BAZINDA KESİLMİYOR. Türkçe harfler UTF-8'de iki bayt tutuyor;
// bayttan kesmek "ş" harfinin ortasından bölüp bozuk karakter üretiyor ve
// kanal o başlığı ya reddediyor ya da ekranında soru işaretiyle
// gösteriyor.
//
// İkinci dönüş değeri kırpmanın gerçekten olup olmadığı: çağıran buna
// bakıp kullanıcıya sebep yazıyor.
func truncateRunes(s string, max int) (string, bool) {
	if max <= 0 {
		return s, false
	}
	runes := []rune(s)
	if len(runes) <= max {
		return s, false
	}
	return string(runes[:max]), true
}

// runeLen, metnin karakter sayısı. Uzunluk kontrolleri bayt değil karakter
// sayıyor.
func runeLen(s string) int { return len([]rune(s)) }

// stripAllSpaces, metindeki BÜTÜN boşlukları siler.
//
// Baştaki ve sondaki değil, ORTADAKİ de gidiyor. Bir kanal barkodun
// ortasındaki boşluğu kendisi silip ürünü öyle içeri alıyor; biz
// silmezsek bizdeki barkod ile kanaldaki ayrışır ve sonraki stok/fiyat
// güncellemeleri hiçbir ürünü bulamaz.
func stripAllSpaces(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if unicode.IsSpace(r) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// upperNoSpace, metni büyük harfe çevirip boşluklarını siler.
//
// BİR KANAL BUNU ZATEN YAPIYOR: satıcı stok kodunu büyük harfe çevirip
// boşluklarını atarak kaydediyor. Biz de çevirmezsek bizdeki kod ile
// kanaldaki kod ayrışır ve sonraki güncellemeler ürünü bulamaz.
//
// TÜRKÇEYE ÖZEL EŞLEME YOK (i -> İ değil i -> I): kanal çevirmeyi
// kültürden bağımsız yapıyor ve stok kodları zaten harf-rakam. Türkçe
// eşleme yapsaydık bizdeki kod yine kanaldakinden farklı çıkardı.
func upperNoSpace(s string) string {
	return strings.ToUpper(stripAllSpaces(s))
}

// padLeftZeros, metni istenen uzunluğa SOLA SIFIR DOLDURARAK tamamlar.
//
// Zaten uzun ya da tam uzunluktaysa dokunmuyor; kırpma işi çağıranın.
func padLeftZeros(s string, length int) string {
	if len(s) >= length {
		return s
	}
	return strings.Repeat("0", length-len(s)) + s
}

// allDigits, metnin yalnız rakamlardan oluşup oluşmadığını söyler.
func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// roundMoney, parayı istenen ondalık haneye yuvarlar.
//
// Money içeride dört ondalık hane tutuyor (domain.MoneyScale). Kanal iki
// hane istiyorsa ekranda gösterilen değer ile gönderilen değer aynı olmak
// zorunda; bu yüzden yuvarlama gönderim anında değil BURADA yapılıyor ve
// kullanıcıya fark olarak gösteriliyor.
//
// Yarı yukarı yuvarlanıyor, işaret korunuyor.
func roundMoney(m domain.Money, digits int) domain.Money {
	if digits >= domain.MoneyScale {
		return m
	}
	step := int64(1)
	for i := 0; i < domain.MoneyScale-digits; i++ {
		step *= 10
	}
	v := int64(m)
	if v >= 0 {
		return domain.Money(((v + step/2) / step) * step)
	}
	return domain.Money(((v - step/2) / step) * step)
}

// formatMoney, parayı kanalın istediği ondalık ayırıcıyla ve TAM `digits`
// haneyle metne çevirir.
//
// NEDEN domain'in String'i YETMİYOR: o sondaki sıfırları atıyor ve hep
// nokta kullanıyor. Bir kanal virgül istiyor ve "130,5" değil "130,50"
// bekliyor; eksik hane "uygun formatta değildir" uyarısıyla ürünü sıfır
// fiyat sıfır stokla açtırıyor.
func formatMoney(m domain.Money, digits int, separator string) string {
	rounded := int64(roundMoney(m, digits))

	sign := ""
	if rounded < 0 {
		sign, rounded = "-", -rounded
	}

	scale := int64(1)
	for i := 0; i < domain.MoneyScale; i++ {
		scale *= 10
	}
	whole := rounded / scale
	fraction := rounded % scale

	if digits <= 0 {
		return sign + strconv.FormatInt(whole, 10)
	}
	// Kesir dört haneye tamamlanıp istenen hane kadarı alınıyor.
	fractionText := fmt.Sprintf("%0*d", domain.MoneyScale, fraction)[:digits]
	return sign + strconv.FormatInt(whole, 10) + separator + fractionText
}

// wholePercent, KDV oranını tam yüzdeye çevirir.
//
// İkinci dönüş değeri "tam mıydı": oran 18,5 gibi kesirliyse kanalların
// hiçbiri kabul etmiyor ve bunu kullanıcıya söylemek gerekiyor.
func wholePercent(m domain.Money) (int64, bool) {
	scale := int64(1)
	for i := 0; i < domain.MoneyScale; i++ {
		scale *= 10
	}
	v := int64(m)
	if v%scale != 0 {
		return 0, false
	}
	return v / scale, true
}

// percentAllowed, oranın kanalın listesinde olup olmadığını söyler.
func percentAllowed(percent int64, allowed []int64) bool {
	for _, a := range allowed {
		if a == percent {
			return true
		}
	}
	return false
}

// percentListText, kabul edilen oranları kullanıcıya yazılacak metne
// çevirir.
func percentListText(allowed []int64) string {
	parts := make([]string, 0, len(allowed))
	for _, a := range allowed {
		parts = append(parts, strconv.FormatInt(a, 10))
	}
	return strings.Join(parts, ", ")
}

// floorUnits, miktarı AŞAĞI yuvarlayarak tam sayı adede çevirir.
//
// Kanalların hepsi stoğu tam sayı istiyor. AŞAĞI yuvarlanıyor çünkü
// yukarı yuvarlamak elde olmayan malı satışa açmak demek: 2,6 adet stok
// 3 gönderilirse üçüncü sipariş karşılıksız kalır.
func floorUnits(q domain.Quantity) int64 {
	const scale = int64(1_000_000) // 10^domain.QuantityScale
	v := int64(q)
	if v >= 0 {
		return v / scale
	}
	// Eksi tarafta Go'nun bölmesi sıfıra doğru kırpıyor; aşağı yuvarlama
	// için bir eksiltmek gerekiyor.
	if v%scale == 0 {
		return v / scale
	}
	return v/scale - 1
}

// ceilUnits, miktarı YUKARI yuvarlayarak tam sayıya çevirir.
//
// Desi bunu kullanıyor. AŞAĞI yuvarlamak kargo bedelini eksik
// hesaplatıyor: 1,2 desi 1 gönderilirse kanal bir desilik ücret
// hesaplıyor, kargo firması iki desilik kesiyor ve aradaki fark satıcıda
// kalıyor.
func ceilUnits(q domain.Quantity) int64 {
	const scale = int64(1_000_000)
	v := int64(q)
	if v <= 0 {
		return 0
	}
	if v%scale == 0 {
		return v / scale
	}
	return v/scale + 1
}

// unitsToQuantity, tam sayı adedi Quantity'ye çevirir.
func unitsToQuantity(units int64) domain.Quantity {
	return domain.Quantity(units * 1_000_000)
}

// clampStock, stoğu kanalın tavanına çeker ve tam sayıya indirir.
//
// Dönenler: uygulanacak miktar, tam sayıya indirildi mi, tavana çekildi mi.
func clampStock(q domain.Quantity, maxUnits int64) (
	domain.Quantity, bool, bool) {

	units := floorUnits(q)
	floored := unitsToQuantity(units) != q

	capped := false
	if maxUnits > 0 && units > maxUnits {
		units, capped = maxUnits, true
	}
	return unitsToQuantity(units), floored, capped
}

// moneyPtr, parayı işaretçiye sarar. Kanal satırındaki alanlar boş
// olabildiği için işaretçi taşıyor.
func moneyPtr(m domain.Money) *domain.Money { return &m }

// quantityPtr, miktarı işaretçiye sarar.
func quantityPtr(q domain.Quantity) *domain.Quantity { return &q }

// withSuffix, barkoda kanal son ekini ekler.
//
// SON EK KULLANICININ SEÇİMİ, kuralın değil (change 19 · 6. karar). Ortak
// katalog üzerinden çalışan kanallarda son ek var olan ürün sayfasıyla
// eşleşmeyi bozuyor; ortak katalogda olmayan ürün için zararsız. Bu
// yüzden varsayılan olarak türetiliyor, kullanıcı silebiliyor.
func withSuffix(barcode, suffix string, apply bool) string {
	if !apply || strings.TrimSpace(barcode) == "" || suffix == "" {
		return barcode
	}
	return barcode + suffix
}

// httpsOnly, adresin https olup olmadığını söyler.
//
// Üç kanal görselin SSL sertifikalı adresten gelmesini şart koşuyor; http
// adres sessizce atlanıyor ve ürün görselsiz açılıyor.
func httpsOnly(url string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(url)), "https://")
}

// imageExtensionAllowed, görsel uzantısının izin verilenler arasında olup
// olmadığını söyler.
func imageExtensionAllowed(url string, allowed []string) bool {
	lowered := strings.ToLower(strings.TrimSpace(url))
	// Sorgu dizesi uzantıyı gizliyor; önce atılıyor.
	if i := strings.IndexByte(lowered, '?'); i >= 0 {
		lowered = lowered[:i]
	}
	for _, ext := range allowed {
		if strings.HasSuffix(lowered, ext) {
			return true
		}
	}
	return false
}

// requireCreds, istenen kimlik anahtarlarının dolu olduğunu sınar.
//
// ANAHTAR ADLARI HESAP MODÜLÜNDEKİ ADLARLA AYNI (account/domain/
// platform.go). İki yerde iki ayrı ad olsaydı kimlik bir adaptörde
// çalışıp diğerinde çalışmazdı.
func requireCreds(channelName string, creds map[string]string,
	keys ...string) error {

	missing := make([]string, 0, len(keys))
	for _, k := range keys {
		if strings.TrimSpace(creds[k]) == "" {
			missing = append(missing, k)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("%s: kimlik eksik (%s)", channelName,
			strings.Join(missing, ", "))
	}
	return nil
}

// numericCategoryID, adrese girecek kategori kimliğini doğrular.
//
// KİMLİK SORGU DİZESİNDEN GELİYOR ve pazaryeri adresinin YOLUNA
// yazılıyor. Dört pazaryerinde de kategori kimliği yalnız rakam. Rakam
// dışı bir değer ("../", "?", "#") adresi başka bir uca çevirebilirdi;
// öyle bir değer istek atılmadan reddediliyor.
func numericCategoryID(channelName, raw string) (string, error) {
	category := strings.TrimSpace(raw)
	if category == "" {
		return "", fmt.Errorf("%s: kategori boş", channelName)
	}
	if len(category) > 20 {
		return "", fmt.Errorf("%s: kategori kimliği geçersiz", channelName)
	}
	for _, r := range category {
		if r < '0' || r > '9' {
			return "", fmt.Errorf("%s: kategori kimliği yalnız rakam olabilir",
				channelName)
		}
	}
	return category, nil
}

// firstNonEmpty, dolu olan ilk değeri verir.
func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

// unsupportedTemplateKeys, şablonda tanınmayan anahtarları bulur.
//
// SERBEST TORBA DEĞİL: hangi anahtarın geçerli olduğunu kanal söylüyor.
// Tanınmayan anahtar sessizce yutulsaydı kullanıcı doldurduğu alanın
// gönderildiğini sanırdı.
func unsupportedTemplateKeys(fields map[string]string,
	known []string) []string {

	allowed := make(map[string]bool, len(known))
	for _, k := range known {
		allowed[k] = true
	}
	var unknown []string
	for k := range fields {
		if !allowed[strings.TrimSpace(k)] {
			unknown = append(unknown, strings.TrimSpace(k))
		}
	}
	return unknown
}

// validateTemplate, şablon alanlarını kanalın alan tanımına karşı sınar.
//
// ÜÇ KONTROL: tanınmayan anahtar, boş bırakılmış zorunlu alan, sayı
// beklenen alana yazılmış metin.
func validateTemplate(channelName string, fields map[string]string,
	definitions []application.ChannelTemplateField) error {

	known := make([]string, 0, len(definitions))
	for _, d := range definitions {
		known = append(known, d.Key)
	}
	if unknown := unsupportedTemplateKeys(fields, known); len(unknown) > 0 {
		return fmt.Errorf("%s şablonu: tanınmayan alan (%s)", channelName,
			strings.Join(unknown, ", "))
	}

	for _, d := range definitions {
		value := strings.TrimSpace(fields[d.Key])
		if d.Required && value == "" {
			return fmt.Errorf("%s şablonu: %s alanı zorunlu",
				channelName, d.Label)
		}
		if value == "" {
			continue
		}
		if d.Kind == templateKindNumber {
			if _, err := strconv.ParseInt(value, 10, 64); err != nil {
				return fmt.Errorf("%s şablonu: %s alanı tam sayı olmalı",
					channelName, d.Label)
			}
		}
	}
	return nil
}

// Şablon alanının türü. Masaüstü hangi kutuyu çizeceğini buradan okuyor.
const (
	templateKindText   = "text"
	templateKindNumber = "number"
	templateKindSelect = "select"
)

// ensureContext, nil context'i kullanılabilir hâle getirir.
//
// Adaptör doğrudan çağrılabiliyor (ekran "bu değer ne gider" diye
// soruyor); nil context ile istek kurmak panikletir.
func ensureContext(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	return ctx
}

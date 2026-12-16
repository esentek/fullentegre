// ROL:     DRIVEN ADAPTER
//          application/port.go'daki ImageStore port'unun HERKESE AÇIK ADRES
//          yarısını karşılar: yerel dosyayı ücretsiz bir barındırma
//          servisine yükler ve adresi doğrular (change 19, 9. karar).
//
//          KANAL BİZDEN DOSYA KABUL ETMİYOR: adres istiyor ve o adrese
//          kendisi gidip indiriyor. Uygulama müşterinin kendi makinesinde
//          çalıştığı için o makine internetten erişilebilir değil; dosyanın
//          dışarıda bir adresi olmak zorunda.
// KALIP:   Chain of Responsibility (GoF, davranışsal) — host'lar sırayla
//          deneniyor, ilk doğrulanan adres kazanıyor

package image

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"math"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"
	"time"

	"fullentegre/pkg/apperr"
	"fullentegre/pkg/httpclient"
)

// doer, httpclient.Client'ın bu paketin kullandığı yüzü.
//
// Arayüz olarak duruyor ki test sahte bir taşıyıcı verebilsin; gerçek
// catbox/uguu adreslerine test sırasında gidilmiyor.
type doer interface {
	Do(ctx context.Context, key httpclient.Key, req *http.Request) (
		*http.Response, error)
}

const (
	// hostSource, dayanıklılık ayarlarının okunduğu kaynak adı (ADR-0021).
	hostSource = "image_host"

	// verifyReadBytes, doğrulamada indirilen gövde başı. İmzayı görmek için
	// bu kadarı yetiyor; dosyanın tamamını indirmenin anlamı yok.
	verifyReadBytes = 4096

	// userAgent, bazı host'ların boş tarayıcı kimliğini reddetmesi için.
	// Kişiye ya da kuruluma dair hiçbir bilgi taşımıyor.
	userAgent = "FullEntegre-ImageUpload/1.0"

	// lifetimeForever, dosyayı süresiz tutan host'un ömrü.
	lifetimeForever = time.Duration(math.MaxInt64)
)

// hostOption, zincirdeki tek bir barındırma servisi.
type hostOption struct {
	// name, hata mesajında görünen ad.
	name string

	// lifetime, host'un dosyayı ne kadar tuttuğu. SIRALAMA ÖLÇÜTÜ BU.
	lifetime time.Duration

	endpoint  string
	fileField string
	fields    map[string]string

	// parse, host'un yanıtından adresi çıkarır. Çoğu düz metin döndürüyor,
	// uguu JSON döndürüyor.
	parse func(raw []byte) (string, error)
}

// defaultHosts, zincirin ÖMRE GÖRE sıralanmış hâli.
//
// SIRA BİLİNÇLİ VE ÖNEMLİ: kanalın onay süreci 36-48 saat sürebiliyor. O
// pencerede kanal görseli yeniden isterse adres ayakta olmak zorunda. En
// uzun ömürlü host önce deneniyor.
//
// DAHA ÖNCE KULLANILAN SİSTEMİN SIRASI TAM TERSTİ (uguu → pomf → 0x0 →
// litterbox → catbox), yani ilk denenen dosyayı en çabuk silen host. Ürün
// onay beklerken görsel ölüyor ve "görsel hatalı" diye reddediliyordu.
//
// CATBOX'IN BİLİNEN KUSURU: sık sık 0 bayt döndürüyor. Eski sistem bu
// yüzden onu sona atmıştı; burada sona atmak yerine her yüklemeden sonra
// adres DOĞRULANIYOR — boş dönerse zaten bir sonraki host'a düşüyor.
func defaultHosts() []hostOption {
	return []hostOption{
		{
			name:      "catbox",
			lifetime:  lifetimeForever,
			endpoint:  "https://catbox.moe/user/api.php",
			fileField: "fileToUpload",
			fields:    map[string]string{"reqtype": "fileupload"},
			parse:     parsePlainURL,
		},
		{
			name:      "0x0",
			lifetime:  30 * 24 * time.Hour,
			endpoint:  "https://0x0.st",
			fileField: "file",
			parse:     parsePlainURL,
		},
		{
			name:      "litterbox",
			lifetime:  72 * time.Hour,
			endpoint:  "https://litterbox.catbox.moe/resources/internals/api.php",
			fileField: "fileToUpload",
			fields:    map[string]string{"reqtype": "fileupload", "time": "72h"},
			parse:     parsePlainURL,
		},
		{
			name:      "uguu",
			lifetime:  3 * time.Hour,
			endpoint:  "https://uguu.se/upload",
			fileField: "files[]",
			parse:     parseUguuURL,
		},
	}
}

// PublicHost, ücretsiz barındırma zinciri.
type PublicHost struct {
	client doer
	hosts  []hostOption
}

// NewPublicHost, varsayılan zinciri kurar.
func NewPublicHost(c doer) *PublicHost {
	return &PublicHost{client: c, hosts: defaultHosts()}
}

// Upload, dosyayı zincirdeki ilk doğrulanabilir adrese yükler.
//
// HER YÜKLEMEDEN SONRA DOĞRULAMA: host "başarılı" dese de adresin gerçekten
// görsel döndürdüğü sınanıyor. Doğrulanmayan adres kullanılmıyor, sıradaki
// host deneniyor.
//
// HİÇBİRİ TUTMAZSA HATA: gönderim hazırlanmıyor ve her host'un neden
// elendiği mesajda yazıyor.
func (h *PublicHost) Upload(ctx context.Context, filename string, content []byte) (
	string, error) {
	reasons := make([]string, 0, len(h.hosts))

	for _, host := range h.hosts {
		url, err := h.upload(ctx, host, filename, content)
		if err != nil {
			reasons = append(reasons, host.name+": "+err.Error())
			continue
		}
		if err := h.Verify(ctx, url); err != nil {
			reasons = append(reasons, host.name+": "+apperr.MessageOf(err))
			continue
		}
		return url, nil
	}
	return "", errPublicHostUnavailable(reasons)
}

// upload, tek bir host'a çok parçalı istek atar ve adresi çıkarır.
func (h *PublicHost) upload(ctx context.Context, host hostOption,
	filename string, content []byte) (string, error) {
	body, contentType, err := multipartBody(host, filename, content)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		host.endpoint, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("User-Agent", userAgent)

	resp, err := h.client.Do(ctx, httpclient.Key{Source: hostSource}, req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if resp.StatusCode >= 400 {
		return "", errHTTPStatus(resp.StatusCode, raw)
	}

	url, err := host.parse(raw)
	if err != nil {
		return "", err
	}
	return url, nil
}

// Verify, adresin gerçekten görsel döndürdüğünü sınar.
//
// ÜÇ BAŞARISIZLIK BİÇİMİ VAR ve üçü de "başarılı" görünüyor:
//
//	boş gövde      host dosyayı sildi ya da hiç yazmadı (catbox'ın kusuru)
//	HTML sayfası   adres bir hata/indirme sayfasına yönleniyor
//	yanlış içerik  gövde görsel imzası taşımıyor
//
// Kanal da görseli indirmeye çalışacak; indiremezse ürünü reddediyor ve
// sebebini söylemiyor. Burada sınamak o sessiz reddi önlüyor.
func (h *PublicHost) Verify(ctx context.Context, url string) error {
	url = strings.TrimSpace(url)
	if url == "" {
		return errPublicURLUnverified(url, "adres boş")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return errPublicURLUnverified(url, "adres okunamadı")
	}
	req.Header.Set("User-Agent", userAgent)

	resp, err := h.client.Do(ctx, httpclient.Key{Source: hostSource}, req)
	if err != nil {
		return errPublicURLUnverified(url, "adrese erişilemedi")
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return errPublicURLUnverified(url,
			"HTTP "+strconv.Itoa(resp.StatusCode))
	}

	head := make([]byte, verifyReadBytes)
	n, _ := io.ReadFull(resp.Body, head)
	head = head[:n]

	if n < minImageBytes {
		return errPublicURLUnverified(url,
			"gövde boş ("+strconv.Itoa(n)+" bayt)")
	}

	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	if ct != "" && !strings.Contains(ct, "image") &&
		!strings.Contains(ct, "octet-stream") {
		return errPublicURLUnverified(url, "içerik tipi görsel değil: "+ct)
	}

	trimmed := bytes.TrimSpace(head)
	if bytes.HasPrefix(trimmed, []byte("<!")) ||
		bytes.HasPrefix(bytes.ToLower(trimmed), []byte("<html")) {
		return errPublicURLUnverified(url,
			"adres görsel değil, bir web sayfası döndürüyor")
	}

	if !looksLikeImage(head) {
		return errPublicURLUnverified(url,
			"gövde JPEG/PNG/WEBP/GIF imzası taşımıyor")
	}
	return nil
}

// multipartBody, host'un beklediği çok parçalı gövdeyi kurar.
func multipartBody(host hostOption, filename string, content []byte) (
	[]byte, string, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)

	for k, v := range host.fields {
		if err := w.WriteField(k, v); err != nil {
			return nil, "", err
		}
	}

	part, err := w.CreateFormFile(host.fileField, filename)
	if err != nil {
		return nil, "", err
	}
	if _, err := part.Write(content); err != nil {
		return nil, "", err
	}
	if err := w.Close(); err != nil {
		return nil, "", err
	}
	return buf.Bytes(), w.FormDataContentType(), nil
}

// parsePlainURL, gövdesi düz adres olan host'ların yanıtını okur.
func parsePlainURL(raw []byte) (string, error) {
	url := strings.TrimSpace(string(raw))
	if i := strings.IndexAny(url, "\r\n"); i >= 0 {
		url = strings.TrimSpace(url[:i])
	}
	return normalizeURL(url)
}

// parseUguuURL, uguu'nun JSON yanıtını okur.
func parseUguuURL(raw []byte) (string, error) {
	var parsed struct {
		Files []struct {
			URL string `json:"url"`
		} `json:"files"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", errUnexpectedBody(raw)
	}
	if len(parsed.Files) == 0 {
		return "", errUnexpectedBody(raw)
	}
	return normalizeURL(parsed.Files[0].URL)
}

// normalizeURL, adresi https'e çeker.
//
// HTTPS ZORUNLU: Trendyol ve n11 güvensiz bağlantıdaki görseli indirmiyor.
// Host http döndürürse adres https'e çevriliyor; dördü de https destekliyor.
func normalizeURL(url string) (string, error) {
	url = strings.TrimSpace(url)
	lower := strings.ToLower(url)

	switch {
	case strings.HasPrefix(lower, "https://"):
		return url, nil
	case strings.HasPrefix(lower, "http://"):
		return "https://" + url[len("http://"):], nil
	default:
		return "", errUnexpectedBody([]byte(url))
	}
}

// ROL:     DRIVEN ADAPTER
//          application/port.go'daki ImageStore port'unun HERKESE AÇIK ADRES
//          yarısını karşılar: yerel dosyayı ücretsiz bir barındırma
//          servisine yükler ve adresi doğrular (change 19, 9. karar).
//
//          KANAL BİZDEN DOSYA KABUL ETMİYOR: adres istiyor ve o adrese
//          kendisi gidip indiriyor. Uygulama müşterinin kendi makinesinde
//          çalıştığı için o makine internetten erişilebilir değil; dosyanın
//          dışarıda bir adresi olmak zorunda.
//
//          YALNIZ SİLİNEBİLİR YA DA KENDİLİĞİNDEN SİLİNEN HOST: kalıcı ve
//          silinemeyen anonim yükleme (catbox) zincirden çıkarıldı. Ürün
//          görseli dışarıda sahibinin silemeyeceği bir kopya bırakmıyor.
// KALIP:   Chain of Responsibility (GoF, davranışsal) — host'lar sırayla
//          deneniyor, ilk doğrulanan adres kazanıyor

package image

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"fullentegre/pkg/apperr"
	"fullentegre/pkg/httpclient"
)

// doer, httpclient.Client'ın bu paketin kullandığı yüzü.
//
// Arayüz olarak duruyor ki test sahte bir taşıyıcı verebilsin; gerçek
// host adreslerine test sırasında gidilmiyor.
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

	// servedFrom, host'un dosyaları sunduğu alan adları. Alt alan adı da
	// sayılıyor ("uguu.se" → "h.uguu.se").
	//
	// DOĞRULAMA YALNIZ BU ADLARA İSTEK ATIYOR: sunucunun istek attığı adres
	// her zaman bizim yüklediğimiz bir host'un adresi. Başka bir adres
	// istek atılmadan reddediliyor.
	servedFrom []string

	// tokenHeader, yükleme cevabında SİLME ANAHTARINI taşıyan başlık.
	// Boşsa host silmeyi desteklemiyor; dosyanın süresi kendiliğinden
	// doluyor.
	tokenHeader string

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
// HER HOST YA SİLİNEBİLİR YA DA KENDİLİĞİNDEN SİLİNİYOR:
//
//	0x0.st     yüklemede X-Token başlığıyla silme anahtarı veriyor; görsel
//	           üründen çıkarılınca ya da ürün silinince kopya siliniyor.
//	           Anahtar olmasa da dosya boyutuna göre 30 gün – 1 yıl içinde
//	           kendiliğinden siliniyor.
//	litterbox  geçici host: dosya en fazla 72 saat duruyor, sonra
//	           kendiliğinden siliniyor. En uzun süre (72h) seçildi.
//	uguu       geçici host: dosya birkaç saat içinde kendiliğinden
//	           siliniyor.
//
// CATBOX ÇIKARILDI: anonim catbox yüklemesi kalıcı ve silinemiyor. Ürün
// görseli dışarıda sahibinin silemeyeceği bir kopya bırakmamalı.
//
// ADRES ÖLÜRSE SORUN DEĞİL: gönderimden önce adres sınanıyor ve ölmüşse
// görsel yerel kopyadan yeniden yükleniyor.
func defaultHosts() []hostOption {
	return []hostOption{
		{
			name:        "0x0",
			lifetime:    30 * 24 * time.Hour,
			endpoint:    "https://0x0.st",
			fileField:   "file",
			parse:       parsePlainURL,
			servedFrom:  []string{"0x0.st"},
			tokenHeader: "X-Token",
		},
		{
			name:       "litterbox",
			lifetime:   72 * time.Hour,
			endpoint:   "https://litterbox.catbox.moe/resources/internals/api.php",
			fileField:  "fileToUpload",
			fields:     map[string]string{"reqtype": "fileupload", "time": "72h"},
			parse:      parsePlainURL,
			servedFrom: []string{"litter.catbox.moe"},
		},
		{
			name:       "uguu",
			lifetime:   3 * time.Hour,
			endpoint:   "https://uguu.se/upload",
			fileField:  "files[]",
			parse:      parseUguuURL,
			servedFrom: []string{"uguu.se"},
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
//
// İKİNCİ DÖNÜŞ SİLME ANAHTARI: host silmeyi desteklemiyorsa boş.
//
// DOĞRULANAMAYAN YÜKLEME SİLİNİYOR: host dosyayı kabul edip bozuk
// sunuyorsa o kopya dışarıda bırakılmıyor (anahtar varsa).
func (h *PublicHost) Upload(ctx context.Context, filename string, content []byte) (
	string, string, error) {
	reasons := make([]string, 0, len(h.hosts))

	for _, host := range h.hosts {
		url, token, err := h.upload(ctx, host, filename, content)
		if err != nil {
			reasons = append(reasons, host.name+": "+err.Error())
			continue
		}
		if err := h.Verify(ctx, url); err != nil {
			reasons = append(reasons, host.name+": "+apperr.MessageOf(err))
			_ = h.Delete(ctx, url, token)
			continue
		}
		return url, token, nil
	}
	return "", "", errPublicHostUnavailable(reasons)
}

// Delete, silinebilir host'taki kopyayı anahtarıyla siler.
//
// YALNIZ ANAHTAR VEREN HOST'A İSTEK ATILIYOR: adres zincirdeki silinebilir
// bir host'un adı değilse hiçbir şey yapılmıyor. Süresi kendiliğinden
// dolan host'larda silinecek bir şey yok.
//
// 0x0.st'nin silme biçimi: dosya adresine POST, form alanları
// "token=<anahtar>" ve "delete".
func (h *PublicHost) Delete(ctx context.Context, rawURL, token string) error {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil
	}
	parsed, host, ok := h.hostFor(rawURL)
	if !ok || host.tokenHeader == "" {
		return nil
	}

	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	if err := w.WriteField("token", token); err != nil {
		return err
	}
	if err := w.WriteField("delete", ""); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		parsed.String(), bytes.NewReader(buf.Bytes()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("User-Agent", userAgent)

	resp, err := h.client.Do(ctx, httpclient.Key{Source: hostSource}, req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
	if resp.StatusCode >= 400 {
		return errHTTPStatus(resp.StatusCode, raw)
	}
	return nil
}

// hostFor, adresin zincirdeki hangi host'a ait olduğunu bulur.
//
// HTTPS ZORUNLU ve ad, host'un servedFrom listesindeki bir adla birebir ya
// da onun alt alanı olarak eşleşmeli. Kullanıcı adı/şifre taşıyan adres
// ("https://0x0.st@baska.example") reddediliyor.
func (h *PublicHost) hostFor(rawURL string) (*url.URL, hostOption, bool) {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || parsed.Scheme != "https" || parsed.User != nil {
		return nil, hostOption{}, false
	}
	name := strings.ToLower(parsed.Hostname())
	if name == "" {
		return nil, hostOption{}, false
	}
	for _, host := range h.hosts {
		for _, d := range host.servedFrom {
			d = strings.ToLower(d)
			if name == d || strings.HasSuffix(name, "."+d) {
				return parsed, host, true
			}
		}
	}
	return nil, hostOption{}, false
}

// upload, tek bir host'a çok parçalı istek atar ve adresi çıkarır.
func (h *PublicHost) upload(ctx context.Context, host hostOption,
	filename string, content []byte) (string, string, error) {
	body, contentType, err := multipartBody(host, filename, content)
	if err != nil {
		return "", "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		host.endpoint, bytes.NewReader(body))
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("User-Agent", userAgent)

	resp, err := h.client.Do(ctx, httpclient.Key{Source: hostSource}, req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if resp.StatusCode >= 400 {
		return "", "", errHTTPStatus(resp.StatusCode, raw)
	}

	url, err := host.parse(raw)
	if err != nil {
		return "", "", err
	}
	token := ""
	if host.tokenHeader != "" {
		token = strings.TrimSpace(resp.Header.Get(host.tokenHeader))
	}
	return url, token, nil
}

// Verify, adresin gerçekten görsel döndürdüğünü sınar.
//
// ÜÇ BAŞARISIZLIK BİÇİMİ VAR ve üçü de "başarılı" görünüyor:
//
//	boş gövde      host dosyayı sildi ya da hiç yazmadı
//	HTML sayfası   adres bir hata/indirme sayfasına yönleniyor
//	yanlış içerik  gövde görsel imzası taşımıyor
//
// Kanal da görseli indirmeye çalışacak; indiremezse ürünü reddediyor ve
// sebebini söylemiyor. Burada sınamak o sessiz reddi önlüyor.
//
// YALNIZ ZİNCİRDEKİ HOST'LARIN ADRESİ: sunucu yalnız kendi yüklediği
// host'lara istek atıyor. Başka bir adres (yerel ağ, iç servis, rastgele
// site) istek atılmadan reddediliyor.
func (h *PublicHost) Verify(ctx context.Context, url string) error {
	url = strings.TrimSpace(url)
	if url == "" {
		return errPublicURLUnverified(url, "adres boş")
	}
	if _, _, ok := h.hostFor(url); !ok {
		return errPublicURLUnverified(url,
			"adres görsel yüklediğimiz host'lardan birine ait değil")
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

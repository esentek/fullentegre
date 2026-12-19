// ROL:     DRIVEN ADAPTER
//          Dış servislere giden HTTP isteklerinin ortak taşıma katmanı
//          (ADR-0021): zaman aşımı, yeniden deneme, devre kesici ve hız
//          sınırı. Pazaryeri istemcileri (infrastructure/) bu paketi kullanır;
//          application/ katmanı onu hiç görmez, yalnız port'u bilir
//          (ADR-0006).
//
//          Bu paket PAZARYERİ ADI BİLMEZ. Hangi kaynağa istek atıldığını
//          çağıran anahtarla söyler, ayarlar da o kaynak adıyla okunur. Böylece
//          yeni bir pazaryeri eklendiğinde burada tek satır değişmez.
// KALIP:   Decorator (GoF, yapısal) — http.Client'ı dört davranışla sarmalar

package httpclient

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/hashicorp/go-retryablehttp"
)

// Key, devre kesici ve hız sınırının ayrı ayrı tutulduğu birim (ADR-0021).
//
//	anahtar = "<kaynak>:<satici>"      ornek: "trendyol:satici7"
//
// Satıcının anahtara girmesi bilinçli: bir pazaryerinin bir satıcıya uyguladığı
// kısıt diğer satıcıyı etkilemiyor. Yalnız kaynak bazlı tek anahtar, bir
// satıcının hesabı kısıtlandığında diğerinin çağrılarını da keserdi.
type Key struct {
	Source string // "trendyol", "hepsiburada", ... — ayar adı da budur
	Seller string // satıcı kimliği; yoksa boş bırakılır
}

// String, anahtarın metin hâli. Satıcı boşsa "-" yazılır ki iki farklı anahtar
// yanlışlıkla aynı metne düşmesin.
func (k Key) String() string {
	seller := k.Seller
	if seller == "" {
		seller = "-"
	}
	return k.Source + ":" + seller
}

// Defaults, kaynak başına ayar verilmediğinde uygulanan değerler.
type Defaults struct {
	Timeout      time.Duration // tek denemenin süre sınırı
	RetryMax     int           // ilk denemeden SONRAKİ deneme sayısı
	RetryWaitMin time.Duration // geri çekilmenin alt sınırı
	RetryWaitMax time.Duration // geri çekilmenin üst sınırı
}

// SourceSettings, tek bir kaynağın (pazaryeri, tedarikçi) kendi ayarları.
// Sıfır bırakılan alanlar için varsayılan kullanılır.
type SourceSettings struct {
	RequestsPerSecond float64       // saniyedeki istek sınırı
	Burst             int           // sınır aşılmadan atılabilen ani istek
	BreakerThreshold  uint32        // devrenin açılması için üst üste hata
	BreakerTimeout    time.Duration // devre açık kaldıktan sonra deneme aralığı
	Timeout           time.Duration // kaynağa özel süre sınırı
}

// Options, Client kurulurken verilen ayarların tamamı.
type Options struct {
	Defaults Defaults
	Sources  map[string]SourceSettings
}

// Client, dış isteklerin tek kapısı.
type Client struct {
	defaults Defaults
	sources  map[string]SourceSettings
	breakers *breakerRegistry
	limiters *limiterRegistry
}

// New, verilen ayarlarla bir Client kurar. Ayar eksikse makul varsayılanlar
// uygulanır; eksik ayar yüzünden istek atılamaması istenmeyen bir davranış.
func New(opts Options) *Client {
	d := opts.Defaults
	if d.Timeout <= 0 {
		d.Timeout = 30 * time.Second
	}
	if d.RetryMax < 0 {
		d.RetryMax = 0
	}
	if d.RetryWaitMin <= 0 {
		d.RetryWaitMin = 500 * time.Millisecond
	}
	if d.RetryWaitMax <= 0 {
		d.RetryWaitMax = 5 * time.Second
	}

	sources := make(map[string]SourceSettings, len(opts.Sources))
	for k, v := range opts.Sources {
		sources[k] = v
	}

	return &Client{
		defaults: d,
		sources:  sources,
		breakers: newBreakerRegistry(),
		limiters: newLimiterRegistry(),
	}
}

// settingsFor, kaynağın ayarlarını varsayılanlarla birleştirir. Yalnız süre
// sınırı kaynağa göre değişiyor; deneme sayısı bütün kaynaklarda aynı.
func (c *Client) settingsFor(source string) (timeout time.Duration, retryMax int, s SourceSettings) {
	s = c.sources[source]

	timeout = c.defaults.Timeout
	if s.Timeout > 0 {
		timeout = s.Timeout
	}

	return timeout, c.defaults.RetryMax, s
}

// Do, isteği verilen anahtar için atar ve dört davranışı sırayla uygular:
//
//	1  HIZ SINIRI    sıra gelene kadar bekler (ctx iptal edilirse bırakır)
//	2  DEVRE KESİCİ  açıksa isteği hiç atmaz
//	3  ZAMAN AŞIMI   her denemeye ayrı süre sınırı
//	4  YENİDEN DENE  bağlantı hatası ve 5xx için; 4xx için DENEMEZ
//
// Sıra bilinçli: hız sınırı en dışta, çünkü devre kesici açıkken bile sıraya
// girmenin anlamı yok — ama devre kesiciyi en dışa alsak, sınır dolduğu için
// bekleyen istekler devreyi boş yere hata sayardı.
//
// 4xx yanıtlar hata DEĞİL: istek ulaşmış, karşı taraf cevap vermiş. Çağıran
// yanıtı okuyup kendi anlamını çıkarır (401 yetki hatası gibi). Devre kesici de
// 4xx'i başarı sayar, çünkü servis ayakta.
func (c *Client) Do(ctx context.Context, key Key, req *http.Request) (*http.Response, error) {
	if req == nil {
		return nil, fmt.Errorf("httpclient: istek nil")
	}

	timeout, retryMax, s := c.settingsFor(key.Source)

	// 1 · Hız sınırı.
	if err := c.limiters.wait(ctx, key, s); err != nil {
		return nil, err
	}

	// 2 · Devre kesici.
	breaker := c.breakers.get(key, s)
	resp, err := breaker.Execute(func() (*http.Response, error) {
		return c.send(ctx, timeout, retryMax, req)
	})
	if err != nil {
		return resp, classify(err)
	}
	return resp, nil
}

// send, zaman aşımı ve yeniden deneme uygulayarak isteği gönderir.
func (c *Client) send(ctx context.Context, timeout time.Duration, retryMax int, req *http.Request) (*http.Response, error) {
	// 3 · Zaman aşımı. ADR-0021 bunu context ile istiyor; retryablehttp'nin
	// kendi süre sınırı yerine context kullanmak iptalin bütün zincirde
	// işlemesini sağlıyor.
	reqCtx, cancel := context.WithTimeout(ctx, timeout)

	rr, err := retryablehttp.FromRequest(req.WithContext(reqCtx))
	if err != nil {
		cancel()
		return nil, fmt.Errorf("httpclient: istek hazırlanamadı: %w", err)
	}

	// 4 · Yeniden deneme. retryablehttp varsayılan olarak bağlantı hatası ve
	// 5xx için yeniden deniyor, 4xx için denemiyor — istediğimiz davranış bu.
	rc := retryablehttp.NewClient()
	rc.RetryMax = retryMax
	rc.RetryWaitMin = c.defaults.RetryWaitMin
	rc.RetryWaitMax = c.defaults.RetryWaitMax
	rc.HTTPClient = &http.Client{CheckRedirect: sameHostRedirect}
	rc.CheckRetry = noRetryOnRedirectRefusal
	rc.Logger = nil // log yalnız api/ katmanında (ADR-0024)

	resp, err := rc.Do(rr)
	if err != nil {
		cancel()
		return nil, err
	}

	// ZAMAN AŞIMI GÖVDE OKUNANA KADAR SÜRMELİ.
	//
	// Burada `defer cancel()` yazılamaz: context send'den dönerken kapanır,
	// çağıran gövdeyi okumaya başladığında "context canceled" alır. Gövde
	// henüz okunmamış bir akış; isteğin ömrü onunla birlikte bitiyor.
	//
	// Bu yüzden iptal gövdenin kapanmasına bağlanıyor. Çağıran gövdeyi
	// kapatmak zorunda — zaten bağlantıyı havuza geri vermek için de
	// kapatması gerekiyor.
	resp.Body = &cancelOnClose{ReadCloser: resp.Body, cancel: cancel}

	// 5xx'i devre kesiciye hata olarak bildiriyoruz ama yanıtı da taşıyoruz:
	// çağıran gövdeyi okumak isteyebilir.
	if resp.StatusCode >= 500 {
		return resp, &serverError{status: resp.StatusCode}
	}
	return resp, nil
}

// errCrossHostRedirect, başka bir sunucuya yönlendirme reddedildiğinde dönen
// hata.
var errCrossHostRedirect = errors.New("httpclient: başka bir sunucuya yönlendirme reddedildi")

// maxRedirects, aynı sunucu içinde izlenen en fazla yönlendirme. Go'nun kendi
// varsayılanıyla aynı.
const maxRedirects = 10

// sameHostRedirect, yönlendirmeyi yalnız aynı sunucu ve aynı ya da daha
// güvenli şema içindeyse izler.
//
// NEDEN: Go başka sunucuya yönlendirmede yalnız Authorization ve Cookie
// başlıklarını siliyor. Pazaryerlerinin kendi kimlik başlıkları (n11'in
// appKey / appSecret'i gibi) olduğu gibi yeni adrese taşınıyordu; karşı
// taraf ya da araya giren biri bir 302 ile satıcının anahtarını başka bir
// sunucuya gönderttirebilirdi. https'ten http'ye inişte de anahtar ağda düz
// metin giderdi.
func sameHostRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= maxRedirects {
		return fmt.Errorf("httpclient: %d yönlendirmeden sonra durduruldu", maxRedirects)
	}
	first := via[0].URL
	if !strings.EqualFold(req.URL.Host, first.Host) {
		return errCrossHostRedirect
	}
	if first.Scheme == "https" && req.URL.Scheme != "https" {
		return errCrossHostRedirect
	}
	return nil
}

// noRetryOnRedirectRefusal, reddedilen yönlendirmeyi yeniden denemez: aynı
// istek aynı yönlendirmeyi alacak, denemek yalnız zaman kaybı. Geri kalan
// her durumda retryablehttp'nin varsayılan kararı geçerli.
func noRetryOnRedirectRefusal(ctx context.Context, resp *http.Response, err error) (bool, error) {
	if errors.Is(err, errCrossHostRedirect) {
		return false, err
	}
	return retryablehttp.DefaultRetryPolicy(ctx, resp, err)
}

// cancelOnClose, gövde kapandığında isteğin context'ini iptal eder.
//
// Böylece zaman aşımı gövde okunurken de geçerli kalıyor ama context sızmıyor:
// gövde kapandığı an kaynak bırakılıyor.
type cancelOnClose struct {
	io.ReadCloser
	cancel context.CancelFunc
	once   sync.Once
}

func (c *cancelOnClose) Close() error {
	err := c.ReadCloser.Close()
	c.once.Do(c.cancel)
	return err
}

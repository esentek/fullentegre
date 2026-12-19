// ROL:     DRIVEN ADAPTER
//          Görsel barındırma adaptörünün testleri. Hepsi httptest ile
//          YERELDE koşuyor: gerçek host adreslerine test sırasında
//          gidilmiyor.
// KALIP:   -

package image

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fullentegre/modules/catalog/internal/domain"
	"fullentegre/pkg/httpclient"
)

// ── Yardımcılar ───────────────────────────────────────────────────────────

// testDoer, httptest sunucusuna giden sahte taşıyıcı.
//
// İSTEK SAYIYOR: "yapıştırılan adres yeniden yüklenmiyor" ancak hiç istek
// atılmadığı görülerek kanıtlanıyor.
type testDoer struct {
	client *http.Client
	calls  int
}

func (d *testDoer) Do(ctx context.Context, key httpclient.Key,
	req *http.Request) (*http.Response, error) {
	d.calls++
	return d.client.Do(req.WithContext(ctx))
}

// jpegBytes, geçerli JPEG imzasıyla başlayan yeterince uzun bir gövde.
func jpegBytes() []byte {
	b := []byte{0xFF, 0xD8, 0xFF, 0xE0}
	return append(b, make([]byte, 400)...)
}

// pngBytes, geçerli PNG imzasıyla başlayan gövde.
func pngBytes() []byte {
	b := []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}
	return append(b, make([]byte, 400)...)
}

// newFakeHostServer, dört davranışı tek sunucuda toplayan sahte host.
//
// TEK SUNUCU BİLİNÇLİ: httptest'in TLS sertifikasına yalnız kendi istemcisi
// güveniyor. Bütün uçlar aynı sunucuda olunca tek istemci yetiyor ve
// adresler gerçek hayattaki gibi https oluyor.
func newFakeHostServer(t *testing.T) (*httptest.Server, *testDoer) {
	t.Helper()

	mux := http.NewServeMux()
	srv := httptest.NewTLSServer(mux)
	t.Cleanup(srv.Close)

	mux.HandleFunc("/up/ok", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(srv.URL + "/img/good.jpg\n"))
	})
	mux.HandleFunc("/up/ok2", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(srv.URL + "/img/second.jpg"))
	})
	mux.HandleFunc("/up/fail", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("host çöktü"))
	})
	mux.HandleFunc("/up/empty", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(srv.URL + "/img/empty.jpg"))
	})
	mux.HandleFunc("/up/html", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(srv.URL + "/img/html.jpg"))
	})

	mux.HandleFunc("/img/good.jpg", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/jpeg")
		_, _ = w.Write(jpegBytes())
	})
	mux.HandleFunc("/img/second.jpg", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/jpeg")
		_, _ = w.Write(jpegBytes())
	})
	// Boş gövde: catbox'ın bilinen kusuru.
	mux.HandleFunc("/img/empty.jpg", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/jpeg")
	})
	// Görsel yerine web sayfası.
	mux.HandleFunc("/img/html.jpg", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<!DOCTYPE html><html><body>" +
			strings.Repeat("dosya bulunamadı ", 20) + "</body></html>"))
	})

	return srv, &testDoer{client: srv.Client()}
}

// longLife, testlerde "en uzun ömürlü" host'un ömrü.
const longLife = 365 * 24 * time.Hour

// fakeHost, sahte sunucunun bir ucunu zincire takar.
//
// servedFrom sahte sunucunun adı: doğrulama yalnız zincirdeki host'ların
// adresine istek atıyor.
func fakeHost(name, endpoint string, lifetime time.Duration) hostOption {
	u, _ := url.Parse(endpoint)
	return hostOption{
		name:       name,
		lifetime:   lifetime,
		endpoint:   endpoint,
		fileField:  "file",
		parse:      parsePlainURL,
		servedFrom: []string{u.Hostname()},
	}
}

// ── 8.1 · İçerikten biçim doğrulaması ─────────────────────────────────────

// TestUzantisiYalanSoyleyenDosyaReddediliyor, uzantıya güvenilmediğini
// doğrular: ".jpg" adıyla gelen HTML diske yazılmıyor.
func TestUzantisiYalanSoyleyenDosyaReddediliyor(t *testing.T) {
	store := NewLocalStore(t.TempDir())

	content := []byte("<!DOCTYPE html><html>" +
		strings.Repeat("bu bir görsel değil ", 20) + "</html>")

	_, _, err := store.Save(context.Background(), "urun.jpg", content)
	if err == nil {
		t.Fatal("içeriği görsel olmayan dosya kabul edildi")
	}
	if !strings.Contains(err.Error(), "görsel değil") {
		t.Errorf("sebep anlaşılmıyor: %v", err)
	}
}

// TestGecerliGorselDiskeYaziliyor, dosya adını BİZİM ürettiğimizi ve
// uzantının içerikten geldiğini doğrular (ADR-0036 §16).
func TestGecerliGorselDiskeYaziliyor(t *testing.T) {
	root := t.TempDir()
	store := NewLocalStore(root)

	path, contentType, err := store.Save(context.Background(),
		"../../../etc/passwd.jpg", pngBytes())
	if err != nil {
		t.Fatalf("geçerli PNG reddedildi: %v", err)
	}

	if contentType != "image/png" {
		t.Errorf("içerik tipi içerikten okunmadı: %s", contentType)
	}
	if filepath.Ext(path) != ".png" {
		t.Errorf("uzantı içerikten gelmedi: %s", path)
	}
	if strings.Contains(path, "passwd") || strings.Contains(path, "..") {
		t.Errorf("kullanıcının verdiği ad kullanıldı: %s", path)
	}
	if filepath.Dir(path) != store.Root() {
		t.Errorf("dosya kök dizinin dışına yazıldı: %s", path)
	}

	content, _, err := store.Read(path)
	if err != nil {
		t.Fatalf("yerel kopya okunamadı: %v", err)
	}
	if len(content) != len(pngBytes()) {
		t.Errorf("yerel kopya bozuk: %d bayt", len(content))
	}
}

// TestBosDosyaReddediliyor, 0 bayt dosyanın kabul edilmediğini doğrular.
func TestBosDosyaReddediliyor(t *testing.T) {
	store := NewLocalStore(t.TempDir())

	if _, _, err := store.Save(context.Background(), "bos.png", nil); err == nil {
		t.Fatal("boş dosya kabul edildi")
	}
}

// TestKokDizinDisindakiYolOkunmuyor, veritabanından gelen bozuk bir yolun
// deponun dışına çıkamadığını doğrular.
func TestKokDizinDisindakiYolOkunmuyor(t *testing.T) {
	root := t.TempDir()
	store := NewLocalStore(root)

	outside := filepath.Join(filepath.Dir(root), "disarida.png")
	if _, _, err := store.Read(outside); err == nil {
		t.Fatal("kök dizinin dışındaki dosya okundu")
	}
}

// ── 8.2 · Zincir sırası ───────────────────────────────────────────────────

// TestZincirSirasiOmreGore, host sırasının ÖMRE GÖRE dizildiğini doğrular.
//
// BU TEST BİR DÜZELTMEYİ KORUYOR: daha önce kullanılan sistem sırayı tam
// ters kurmuştu (uguu → pomf → 0x0 → litterbox → catbox), yani ilk denenen
// dosyayı en çabuk silen host. Kanalın onay süreci 36-48 saat sürebildiği
// için o pencerede adres ölüyordu. Sıra yeniden bozulursa burası kırmızıya
// döner.
func TestZincirSirasiOmreGore(t *testing.T) {
	hosts := defaultHosts()

	want := []string{"0x0", "litterbox", "uguu"}
	if len(hosts) != len(want) {
		t.Fatalf("zincirde %d host var, %d bekleniyordu", len(hosts), len(want))
	}
	for i, name := range want {
		if hosts[i].name != name {
			t.Errorf("%d. sıradaki host %q, %q bekleniyordu",
				i+1, hosts[i].name, name)
		}
	}

	for i := 1; i < len(hosts); i++ {
		if hosts[i].lifetime >= hosts[i-1].lifetime {
			t.Errorf("sıra ömre göre değil: %s (%v) %s'ten (%v) sonra geliyor",
				hosts[i].name, hosts[i].lifetime,
				hosts[i-1].name, hosts[i-1].lifetime)
		}
	}
}

// TestIlkHostBasarisizsaIkinciDeneniyor, zincirin düştüğünü doğrular.
func TestIlkHostBasarisizsaIkinciDeneniyor(t *testing.T) {
	srv, doer := newFakeHostServer(t)

	host := &PublicHost{client: doer, hosts: []hostOption{
		fakeHost("birinci", srv.URL+"/up/fail", longLife),
		fakeHost("ikinci", srv.URL+"/up/ok", time.Hour),
	}}

	url, _, err := host.Upload(context.Background(), "a.jpg", jpegBytes())
	if err != nil {
		t.Fatalf("ikinci host'a düşülmedi: %v", err)
	}
	if !strings.HasSuffix(url, "/img/good.jpg") {
		t.Errorf("beklenmeyen adres: %s", url)
	}
}

// ── 8.3 · Doğrulama ───────────────────────────────────────────────────────

// TestBosGovdeDondurenAdresAtlaniyor, host "başarılı" dese de boş dosya
// döndürdüğünde adresin kullanılmadığını doğrular.
func TestBosGovdeDondurenAdresAtlaniyor(t *testing.T) {
	srv, doer := newFakeHostServer(t)

	host := &PublicHost{client: doer, hosts: []hostOption{
		fakeHost("bos-donen", srv.URL+"/up/empty", longLife),
		fakeHost("saglam", srv.URL+"/up/ok2", time.Hour),
	}}

	url, _, err := host.Upload(context.Background(), "a.jpg", jpegBytes())
	if err != nil {
		t.Fatalf("sıradaki seçeneğe geçilmedi: %v", err)
	}
	if !strings.HasSuffix(url, "/img/second.jpg") {
		t.Errorf("boş dönen adres kullanıldı: %s", url)
	}
}

// TestWebSayfasinaYonlendirenAdresAtlaniyor, görsel yerine HTML döndüren
// adresin kullanılmadığını doğrular.
func TestWebSayfasinaYonlendirenAdresAtlaniyor(t *testing.T) {
	srv, doer := newFakeHostServer(t)

	host := &PublicHost{client: doer, hosts: []hostOption{
		fakeHost("html-donen", srv.URL+"/up/html", longLife),
		fakeHost("saglam", srv.URL+"/up/ok", time.Hour),
	}}

	url, _, err := host.Upload(context.Background(), "a.jpg", jpegBytes())
	if err != nil {
		t.Fatalf("sıradaki seçeneğe geçilmedi: %v", err)
	}
	if !strings.HasSuffix(url, "/img/good.jpg") {
		t.Errorf("HTML döndüren adres kullanıldı: %s", url)
	}
}

// TestHicAdresUretilemezseHata, hiçbir seçenek doğrulanabilir adres
// döndürmediğinde gönderimin hazırlanmadığını doğrular.
func TestHicAdresUretilemezseHata(t *testing.T) {
	srv, doer := newFakeHostServer(t)

	host := &PublicHost{client: doer, hosts: []hostOption{
		fakeHost("coken", srv.URL+"/up/fail", longLife),
		fakeHost("bos-donen", srv.URL+"/up/empty", time.Hour),
	}}

	_, _, err := host.Upload(context.Background(), "a.jpg", jpegBytes())
	if err == nil {
		t.Fatal("hiç adres üretilemediği hâlde hata dönmedi")
	}
	for _, want := range []string{"coken", "bos-donen"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("sebep %q host'unu söylemiyor: %v", want, err)
		}
	}
}

// TestOluAdresYereldenYenidenYukleniyor, gönderim öncesi ölü adres
// bulunduğunda görselin yerelden yeniden yüklendiğini doğrular.
func TestOluAdresYereldenYenidenYukleniyor(t *testing.T) {
	srv, doer := newFakeHostServer(t)

	local := NewLocalStore(t.TempDir())
	path, _, err := local.Save(context.Background(), "x.jpg", jpegBytes())
	if err != nil {
		t.Fatalf("yerel kayıt başarısız: %v", err)
	}

	host := &PublicHost{client: doer, hosts: []hostOption{
		fakeHost("saglam", srv.URL+"/up/ok", longLife),
	}}
	store := NewStore(local, host)

	images := []domain.ProductImage{{
		Position:  1,
		Source:    domain.ImageFromFile,
		LocalPath: path,
		// Artık erişilemeyen adres: boş gövde döndürüyor.
		PublicURL: srv.URL + "/img/empty.jpg",
	}}

	out, err := store.EnsurePublicURLs(context.Background(), images)
	if err != nil {
		t.Fatalf("yeniden yükleme başarısız: %v", err)
	}
	if !strings.HasSuffix(out[0].PublicURL, "/img/good.jpg") {
		t.Errorf("ölü adres korundu: %s", out[0].PublicURL)
	}
	if out[0].ContentType != "image/jpeg" {
		t.Errorf("içerik tipi yerelden okunmadı: %s", out[0].ContentType)
	}
}

// TestYerelKopyaYoksaGonderimHazirlanmiyor, asıl kaynak kaybolduğunda
// hatanın hangi görsele ait olduğunun yazıldığını doğrular.
func TestYerelKopyaYoksaGonderimHazirlanmiyor(t *testing.T) {
	srv, doer := newFakeHostServer(t)

	local := NewLocalStore(t.TempDir())
	host := &PublicHost{client: doer, hosts: []hostOption{
		fakeHost("saglam", srv.URL+"/up/ok", longLife),
	}}
	store := NewStore(local, host)

	images := []domain.ProductImage{{
		Position:  2,
		Source:    domain.ImageFromFile,
		LocalPath: filepath.Join(local.Root(), "yok.jpg"),
	}}

	_, err := store.EnsurePublicURLs(context.Background(), images)
	if err == nil {
		t.Fatal("yerel kopya yokken gönderim hazırlandı")
	}
	if !strings.Contains(err.Error(), "2. görsel") {
		t.Errorf("hata hangi görsele ait olduğunu söylemiyor: %v", err)
	}
}

// ── 8.5 · Yapıştırılan adres ──────────────────────────────────────────────

// TestYapistirilanAdresYenidenYuklenmiyor, tedarikçi adresine hiç
// dokunulmadığını doğrular: tek bir HTTP isteği bile atılmıyor.
func TestYapistirilanAdresYenidenYuklenmiyor(t *testing.T) {
	srv, doer := newFakeHostServer(t)

	host := &PublicHost{client: doer, hosts: []hostOption{
		fakeHost("saglam", srv.URL+"/up/ok", longLife),
	}}
	store := NewStore(NewLocalStore(t.TempDir()), host)

	images := []domain.ProductImage{{
		Position:    1,
		Source:      domain.ImageFromURL,
		OriginalURL: "https://tedarikci.example.com/urun/1.jpg",
	}}

	out, err := store.EnsurePublicURLs(context.Background(), images)
	if err != nil {
		t.Fatalf("yapıştırılan adres reddedildi: %v", err)
	}
	if out[0].OriginalURL != images[0].OriginalURL {
		t.Errorf("yapıştırılan adres değişti: %s", out[0].OriginalURL)
	}
	if out[0].PublicURL != "" {
		t.Errorf("yapıştırılan adres yeniden yüklendi: %s", out[0].PublicURL)
	}
	if doer.calls != 0 {
		t.Errorf("yapıştırılan adres için %d istek atıldı; hiç atılmamalıydı",
			doer.calls)
	}
}

// ── 8.4 · Kanal görsel kuralları ──────────────────────────────────────────

// TestSayiSinirininAsilmasiSessizDegil, sınırı aşan görsellerin listede
// sebebiyle durduğunu doğrular.
func TestSayiSinirininAsilmasiSessizDegil(t *testing.T) {
	images := make([]domain.ProductImage, 0, 10)
	for i := 1; i <= 10; i++ {
		images = append(images, domain.ProductImage{
			Position:    i,
			Source:      domain.ImageFromURL,
			OriginalURL: "https://ornek.example.com/" + string(rune('a'+i)) + ".jpg",
		})
	}

	report, err := CheckChannelImages(domain.MarketplaceTrendyol, images)
	if err != nil {
		t.Fatalf("denetim başarısız: %v", err)
	}

	if len(report.Decisions) != 10 {
		t.Fatalf("%d görsel denetlendi, 10 bekleniyordu — sessiz kırpma var",
			len(report.Decisions))
	}
	if got := len(report.AcceptedURLs()); got != 8 {
		t.Errorf("%d görsel gidiyor, 8 bekleniyordu", got)
	}

	rejected := report.Rejections()
	if len(rejected) != 2 {
		t.Fatalf("%d görsel elendi, 2 bekleniyordu", len(rejected))
	}
	for _, d := range rejected {
		if d.Reason == "" {
			t.Errorf("%d. görsel sebepsiz elendi", d.Position)
		}
		if !strings.Contains(d.Reason, "8") {
			t.Errorf("sebep sınırı söylemiyor: %s", d.Reason)
		}
	}
}

// TestKabulEdilmeyenBicimUyariliyor, Hepsiburada'nın yalnız png/jpg
// kabul ettiğinin söylendiğini doğrular.
func TestKabulEdilmeyenBicimUyariliyor(t *testing.T) {
	images := []domain.ProductImage{
		{Position: 1, Source: domain.ImageFromFile,
			LocalPath: "a.png", PublicURL: "https://o.example.com/a.png",
			ContentType: "image/png"},
		{Position: 2, Source: domain.ImageFromFile,
			LocalPath: "b.webp", PublicURL: "https://o.example.com/b.webp",
			ContentType: "image/webp"},
	}

	report, err := CheckChannelImages(domain.MarketplaceHepsiburada, images)
	if err != nil {
		t.Fatalf("denetim başarısız: %v", err)
	}

	if report.Decisions[0].Accepted != true {
		t.Errorf("png reddedildi: %s", report.Decisions[0].Reason)
	}
	if report.Decisions[1].Accepted {
		t.Fatal("webp Hepsiburada'ya gidiyor görünüyor")
	}
	if !strings.Contains(report.Decisions[1].Reason, "image/webp") {
		t.Errorf("sebep biçimi söylemiyor: %s", report.Decisions[1].Reason)
	}
}

// TestHTTPSZorunluluguDenetleniyor, güvensiz adresin Trendyol'a
// gitmediğini doğrular.
func TestHTTPSZorunluluguDenetleniyor(t *testing.T) {
	images := []domain.ProductImage{
		{Position: 1, Source: domain.ImageFromURL,
			OriginalURL: "http://tedarikci.example.com/1.jpg"},
		{Position: 2, Source: domain.ImageFromURL,
			OriginalURL: "https://tedarikci.example.com/2.jpg"},
	}

	report, err := CheckChannelImages(domain.MarketplaceTrendyol, images)
	if err != nil {
		t.Fatalf("denetim başarısız: %v", err)
	}

	if report.Decisions[0].Accepted {
		t.Fatal("http adres Trendyol'a gidiyor görünüyor")
	}
	if !strings.Contains(report.Decisions[0].Reason, "https") {
		t.Errorf("sebep https'i söylemiyor: %s", report.Decisions[0].Reason)
	}

	// VİTRİN KAYMIYOR AMA SIRA KORUNUYOR: ilk GİDEN görsel vitrin oluyor.
	if !report.Decisions[1].Showcase {
		t.Error("giden ilk görsel vitrin sayılmadı")
	}
	if report.ShowcaseURL() != images[1].OriginalURL {
		t.Errorf("vitrin görseli yanlış: %s", report.ShowcaseURL())
	}
}

// TestVitrinGorseliSirininBasindaKaliyor, sıranın korunduğunu doğrular.
func TestVitrinGorseliSirininBasindaKaliyor(t *testing.T) {
	images := []domain.ProductImage{
		{Position: 1, Source: domain.ImageFromURL,
			OriginalURL: "https://o.example.com/vitrin.jpg"},
		{Position: 2, Source: domain.ImageFromURL,
			OriginalURL: "https://o.example.com/ikinci.jpg"},
	}

	report, err := CheckChannelImages(domain.MarketplaceN11, images)
	if err != nil {
		t.Fatalf("denetim başarısız: %v", err)
	}

	urls := report.AcceptedURLs()
	if len(urls) != 2 || urls[0] != images[0].OriginalURL {
		t.Errorf("sıra korunmadı: %v", urls)
	}
	if !report.Publishable() {
		t.Error("gönderilebilir görsel yok sayıldı")
	}
}

// TestN11BoyutSiniri, görsel başına 10 MB sınırının denetlendiğini
// doğrular.
func TestN11BoyutSiniri(t *testing.T) {
	images := []domain.ProductImage{{
		Position: 1, Source: domain.ImageFromFile,
		LocalPath: "a.jpg", PublicURL: "https://o.example.com/a.jpg",
		ContentType: "image/jpeg", ByteSize: 11 << 20,
	}}

	report, err := CheckChannelImages(domain.MarketplaceN11, images)
	if err != nil {
		t.Fatalf("denetim başarısız: %v", err)
	}
	if report.Decisions[0].Accepted {
		t.Fatal("10 MB üstü görsel n11'e gidiyor görünüyor")
	}
	if !strings.Contains(report.Decisions[0].Reason, "10 MB") {
		t.Errorf("sebep sınırı söylemiyor: %s", report.Decisions[0].Reason)
	}
}

// TestPazaramaAdresUzunlugu, 500 karakterlik adres sınırının
// denetlendiğini doğrular.
func TestPazaramaAdresUzunlugu(t *testing.T) {
	long := "https://o.example.com/" + strings.Repeat("u", 500) + ".jpg"

	images := []domain.ProductImage{
		{Position: 1, Source: domain.ImageFromURL, OriginalURL: long},
		{Position: 2, Source: domain.ImageFromURL,
			OriginalURL: "https://o.example.com/kisa.jpg"},
	}

	report, err := CheckChannelImages(domain.MarketplacePazarama, images)
	if err != nil {
		t.Fatalf("denetim başarısız: %v", err)
	}
	if report.Decisions[0].Accepted {
		t.Fatal("500 karakteri aşan adres Pazarama'ya gidiyor görünüyor")
	}
	if !strings.Contains(report.Decisions[0].Reason, "500") {
		t.Errorf("sebep sınırı söylemiyor: %s", report.Decisions[0].Reason)
	}
	if !report.Decisions[1].Accepted {
		t.Error("kısa adres de elendi")
	}
}

// TestAdresiUretilmemisGorselSessizGecmiyor, herkese açık adresi olmayan
// görselin sebebiyle elendiğini doğrular.
func TestAdresiUretilmemisGorselSessizGecmiyor(t *testing.T) {
	images := []domain.ProductImage{{
		Position: 1, Source: domain.ImageFromFile, LocalPath: "a.jpg",
	}}

	report, err := CheckChannelImages(domain.MarketplaceTrendyol, images)
	if err != nil {
		t.Fatalf("denetim başarısız: %v", err)
	}
	if report.Decisions[0].Accepted {
		t.Fatal("adresi olmayan görsel gidiyor görünüyor")
	}
	if report.Publishable() {
		t.Error("gönderilebilir görsel yokken gönderim hazırlanıyor")
	}
}

// TestTanimsizKanalKuralUydurmuyor, belgelenmemiş bir kanal için kural
// uydurulmadığını doğrular.
func TestTanimsizKanalKuralUydurmuyor(t *testing.T) {
	_, err := CheckChannelImages("bilinmeyen", nil)
	if err == nil {
		t.Fatal("tanımsız kanal için kural uyduruldu")
	}
}

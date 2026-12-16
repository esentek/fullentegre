// ROL:     DRIVEN ADAPTER
//          Dört kanalın "mağazamdaki bütün ilanlar" okumasının
//          paylaştığı yardımcılar (change 20 · 11.2).
// KALIP:   -

package channel

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"fullentegre/modules/listing/internal/domain"
)

// maxPullPages, tek bir okumada dolaşılacak azami sayfa.
//
// BÜTÜN SAYFALAR DOLAŞILIYOR — bu sınır sayfa atlamak için değil,
// SONSUZ DÖNGÜYÜ kesmek için var.
//
// NEDEN GEREKİYOR: döngünün bitiş koşulu pazaryerinin cevabından
// geliyor (`totalPages`, boş sayfa, `nextCursor` null). Pazaryeri
// yanlış bir imleç ya da hep dolu bir sayfa döndürürse döngü hiç
// bitmez ve hız sınırı sonsuza kadar tüketilir. Dördünün de sayfa
// boyutu yüz ile bin arasında; bin sayfa en kötü durumda yüz bin
// ilan demek ve hiçbir mağazada bu kadarı yok.
//
// SINIRA TAKILMAK HATA: sessizce kesilseydi liste eksik çekilir,
// ekranda "bu ilan pazaryerinde yok" görünürdü.
const maxPullPages = 1000

// errTooManyPages, sayfa sınırına takılan okumanın hatası.
func errTooManyPages(channelName string) error {
	return fmt.Errorf("%s ilan listesi %d sayfadan uzun: okuma "+
		"durduruldu, pazaryerinin sayfalaması beklendiği gibi "+
		"bitmiyor", channelName, maxPullPages)
}

// pullKey, bir ilanın tekillik anahtarını seçer.
//
// SIRA: önce pazaryerinin verdiği kimlik, yoksa barkod, o da yoksa
// satıcı kodu.
//
// NEDEN SIRA BÖYLE: dış kimlik pazaryerinin kendi kaydının kimliği ve
// değişmiyor. Barkod ve satıcı kodu ise satıcı tarafından
// değiştirilebiliyor; kimlik olarak kullanıldıklarında satıcı kodu
// değişen ilan ikinci bir satır açıyor. Pazarama ayrı bir ilan kimliği
// hiç döndürmediği için orada barkoda düşülüyor — Pazarama'nın kendi
// kimliği zaten barkod.
//
// ÜÇÜ DE BOŞSA BOŞ DÖNÜYOR: çağıran o ilanı atlıyor. Kimliksiz ilan
// her turda bir kez daha eklenirdi.
func pullKey(externalID, barcode, merchantSKU string) string {
	for _, c := range []string{externalID, barcode, merchantSKU} {
		if t := strings.TrimSpace(c); t != "" {
			return t
		}
	}
	return ""
}

// moneyFromFloat, pazaryerinin ondalık sayı olarak verdiği fiyatı
// değer nesnesine çevirir.
//
// METİNDEN GEÇİYOR, DOĞRUDAN ÇARPILMIYOR: float64 çarpımı kuruşta
// yuvarlama hatası üretiyor (örnek: 111.1 * 10000 tam sayıya
// çevrildiğinde 1110999 çıkabiliyor). `strconv` ondalık basamağı
// olduğu gibi yazıyor ve ayrıştırıcı onu tam sayıya kendisi
// oturtuyor.
//
// SIFIR DA DEĞER: "fiyatı sıfır" ile "fiyat gelmedi" ayrı şeyler ve
// ayrımı çağıran yapıyor — bu fonksiyon sıfırı da çeviriyor.
//
// ÇEVRİLEMEYEN DEĞER nil DÖNÜYOR, hata değil: fiyat ekranda
// gösterilen bir alan, okunamaması bütün çekmeyi durdurmaz.
func moneyFromFloat(v float64) *domain.Money {
	m, err := domain.ParseMoney(strconv.FormatFloat(v, 'f', -1, 64))
	if err != nil {
		return nil
	}
	return &m
}

// stockPtr, tam sayı stoğu işaretçiye çevirir.
//
// İŞARETÇİ, çünkü nil "pazaryeri bu alanı döndürmedi" demek ve sıfır
// stokla aynı şey değil: biri tükenmiş ilan, öteki durumu bilinmeyen
// ilan.
func stockPtr(v int64) *int64 { return &v }

// requestGap, iki istek arasında asgari aralık bekleten kapı.
//
// NEDEN HIZ SINIRI YETMİYOR: pkg/httpclient'ın sınırı saniyedeki istek
// sayısıyla çalışıyor (`requests_per_second`) ve Pazarama'nın kuralı
// "istekler arası 10 saniye, satıcı bazında"
// (pazaryeri_statu_islemleri.md §0 · Hız sınırı). Saniyede 0.1 istek
// yazmak aynı şey değil: token bucket bir süre sessiz kaldıktan sonra
// biriken jetonları peş peşe harcıyor ve on saniyelik aralık bozuluyor.
//
// AYNI KALIP PazaramaPublisher İÇİNDE DE VAR ve oradan kopyalanmadı;
// orası gönderim, burası okuma ve ikisinin son istek zamanı ayrı
// sayılıyor — pazaryerinin kuralı istek türüne göre ayrışmıyor ama
// gönderim ile okumayı tek sayaçta toplamak, okuma yüzünden gönderimin
// beklemesi demek olurdu.
type requestGap struct {
	mu       sync.Mutex
	gap      time.Duration
	lastCall time.Time
}

// wait, önceki istekten bu yana aralığın dolmasını bekler.
//
// CONTEXT İPTAL EDİLİRSE BEKLEME KESİLİYOR: uygulama kapanırken on
// saniye beklemenin anlamı yok.
func (g *requestGap) wait(ctx context.Context) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	if g.gap <= 0 || g.lastCall.IsZero() {
		g.lastCall = time.Now()
		return nil
	}
	kalan := g.gap - time.Since(g.lastCall)
	if kalan > 0 {
		timer := time.NewTimer(kalan)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
		}
	}
	g.lastCall = time.Now()
	return nil
}

// firstImage, görsel listesinden ilkini seçer.
//
// YALNIZ BİRİ: ekran satırda tek küçük resim gösteriyor ve bir ilanın
// on görseli olabiliyor. Tamamını saklamak, hiç okunmayacak veriyi
// taşımak olurdu.
//
// BOŞ ADRES ATLANIYOR: pazaryeri listede boş eleman döndürebiliyor ve
// boş adres ekranda kırık resim olurdu.
func firstImage(urls []string) string {
	for _, u := range urls {
		if t := strings.TrimSpace(u); t != "" {
			return t
		}
	}
	return ""
}

// readPullBody, ilan listesi cevabının gövdesini okur.
//
// DÖRT KANALIN ORTAK ADIMLARI: durum kodu kontrolü, gövdenin okunması
// ve BOŞ GÖVDE ayrımı. Çözme işini çağıran yapıyor, çünkü dört kanalın
// gövde şekli ayrı — biri düz sayfa, biri zarf, biri iki ayrı biçim.
//
// 404 BOŞ SAYFA SAYILIYOR (nil, nil): mağazada o eksende hiç ilan
// olmaması beklenen durum.
//
// BOŞ GÖVDE AYRI HATA VE BU ÖNEMLİ. İlk canlı çalıştırmada iki mağaza
// 2xx ile BOŞ gövde döndürdü ve JSON çözücü "unexpected end of JSON
// input" dedi. O metin kullanıcıya hiçbir şey anlatmıyor: ne hangi uç
// olduğunu, ne de sorunun cevabın boşluğu olduğunu söylüyor.
//
// BOŞ SAYFA SAYILMIYOR, HATA SAYILIYOR: boş gövde "mağazada ilan yok"
// demek DEĞİL — gerçekten ilan olmadığında pazaryeri boş bir liste
// taşıyan geçerli JSON döndürüyor. Boş gövdeyi sessizce boş sayfaya
// çevirmek, bozuk bir bağlantıyı "mağazan boş" diye göstermek olurdu
// ve çekme turu kaydının bütün amacı tam o ayrımı korumak.
func readPullBody(channelName string, resp *http.Response) ([]byte, error) {
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("%s ilan listesi %d: %s", channelName,
			resp.StatusCode, readErrorBody(resp.Body))
	}

	// SAYFA TAMAMEN OKUNUYOR, `resultBodyLimit` İLE DEĞİL.
	//
	// İLK CANLI ÇALIŞTIRMADA ÇIKTI: Trendyol'un 100 ürünlük sayfası
	// 256 KiB'yi aşıyor (öznitelikler ve görsel adresleri de geliyor)
	// ve kesilen gövde GEÇERLİ JSON OLMUYOR — "unexpected end of JSON
	// input". Gönderim SONUCU için o sınır doğru: cevap yalnız ham
	// saklanıyor, çözülmesi gereken alanlar başta duruyor. Burada ise
	// sayfanın TAMAMI çözülmek zorunda; kesilen sayfa hiç
	// okunamıyor ve mağazanın ilanları hiç gelmiyor.
	raw, err := io.ReadAll(io.LimitReader(resp.Body, pullBodyLimit))
	if err != nil {
		return nil, fmt.Errorf("%s ilan listesi okunamadı: %w",
			channelName, err)
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, fmt.Errorf("%s ilan listesi boş gövde döndürdü "+
			"(HTTP %d): pazaryeri cevap göndermedi. Hesabın bu uca "+
			"yetkisi olmayabilir ya da bağlantı anahtarı geçersiz "+
			"olabilir", channelName, resp.StatusCode)
	}
	return raw, nil
}

// pullDecodeError, çözülemeyen sayfa cevabının hatasını kurar.
//
// GÖVDENİN BAŞI DA HATAYA GİRİYOR ve bu ilk canlı çalıştırmadan
// geliyor: iki mağaza çözülemeyen bir cevap döndürdü ve "unexpected
// end of JSON input" metni kullanıcıya hiçbir şey anlatmadı — ne
// pazaryerinin ne söylediğini, ne de sorunun nerede olduğunu.
//
// HAM GÖVDE OLDUĞU GİBİ (ADR-0054 §4): pazaryerinin cevabı
// çevrilmiyor, yalnız kısaltılıyor. Kullanıcı sebebi görmeden
// bağlantıyı düzeltemiyor.
//
// KISALTILIYOR: hata metni ekranda bir satırda duruyor ve bozuk bir
// cevap megabaytlarca olabiliyor.
//
// CEVAP GÖVDESİ GİZLİ BİLGİ TAŞIMIYOR: istek değil cevap; bizim
// anahtarlarımız burada geçmiyor (ADR-0036).
func pullDecodeError(channelName string, raw []byte, err error) error {
	onek := strings.TrimSpace(string(raw))
	if len(onek) > pullErrorBodyLimit {
		onek = onek[:pullErrorBodyLimit] + "…"
	}
	if onek == "" {
		onek = "(boş)"
	}
	return fmt.Errorf("%s ilan listesi çözülemedi: %w — pazaryerinin "+
		"cevabı: %s", channelName, err, onek)
}

// pullBodyLimit, tek bir sayfa cevabından okunacak azami bayt.
//
// GÖNDERİM SONUCUNUNKİNDEN (resultBodyLimit, 256 KiB) ÇOK DAHA BÜYÜK
// ve gerekçesi farklı: orada cevap yalnız ham saklanıyor, burada
// TAMAMEN ÇÖZÜLMEK zorunda. Kesilen sayfa geçerli JSON olmuyor ve
// mağazanın ilanları hiç gelmiyor.
//
// SINIR YİNE DE VAR: bozuk ya da sonsuz bir cevap belleği doldurmasın
// diye. Trendyol'un azami sayfası 100 ürün, Pazarama'nın 100, n11'in
// 250, Hepsiburada'nın 1000; en büyüğü bile bu sınırın çok altında.
const pullBodyLimit = 32 * 1024 * 1024

// pullErrorBodyLimit, hata metnine girecek gövde uzunluğu.
//
// KISA TUTULUYOR: metin ekranda tek satırda duruyor. Cevabın tamamı
// zaten `raw_state` kolonunda saklanıyor (ADR-0054 §5).
const pullErrorBodyLimit = 200

// pullItemRaws, sayfadaki her kaydın KENDİ ham baytlarını çıkarır.
//
// NEDEN SAYFANIN TAMAMI SAKLANMIYOR: `raw_state` kolonu kayıt başına
// yazılıyor. Sayfanın tamamı her satıra konsaydı 100 ürünlük bir sayfa
// aynı yarım megabaytı 100 kez yazardı; 7700 ilanlı bir mağazada bu
// gigabaytlarca ölü veri demek.
//
// HAM VERİ YİNE DE KAYBOLMUYOR (ADR-0054 §5): her satır kendi
// kaydının çözülmemiş JSON'unu taşıyor ve belgelenmemiş alanlar tam
// olarak orada duruyor.
//
// ALAN ADI PARAMETRE: dört kanal listeyi ayrı adlarla veriyor
// (`content`, `data`, `data.sellerProducts`). Bulunamazsa boş dilim
// dönüyor ve çağıran satır başına nil raw yazıyor — sayfanın tamamını
// yazmaktan iyi.
func pullItemRaws(raw []byte, path ...string) []json.RawMessage {
	gecerli := raw
	for _, alan := range path {
		var nesne map[string]json.RawMessage
		if err := json.Unmarshal(gecerli, &nesne); err != nil {
			return nil
		}
		next, varsa := nesne[alan]
		if !varsa {
			return nil
		}
		gecerli = next
	}

	var items []json.RawMessage
	if err := json.Unmarshal(gecerli, &items); err != nil {
		return nil
	}
	return items
}

// pullItemRaw, dizideki i'inci kaydın ham baytlarını verir.
//
// SINIR DIŞINDA nil: çözülen kayıt sayısıyla ham dizi uzunluğu
// ayrışırsa satır hamsız yazılıyor, panik atmıyor.
func pullItemRaw(raws []json.RawMessage, i int) []byte {
	if i < 0 || i >= len(raws) {
		return nil
	}
	return raws[i]
}

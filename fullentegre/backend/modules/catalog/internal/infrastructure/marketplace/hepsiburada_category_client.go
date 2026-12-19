// ROL:     DRIVEN ADAPTER
//          application/port.go'daki MarketplaceCategoryClient port'unu
//          Hepsiburada kategori ucuyla karşılar (ADR-0006, ADR-0021,
//          ADR-0047 §1).
//
//          SİPARİŞ MODÜLÜNDEKİ HEPSİBURADA KARŞILAYICISINDAN AYRI: o
//          satıcının siparişlerini çekiyor, bu kurulum geneli kategori
//          ağacını. Karşılayıcılar birbirini import etmiyor; ortak olan
//          yalnız pkg/httpclient.
// KALIP:   Adapter (GoF, yapısal)

package marketplace

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"fullentegre/modules/catalog/internal/domain"
	"fullentegre/pkg/httpclient"
)

// hbCategoryBase, Hepsiburada ürün yönetimi adresi.
const hbCategoryBase = "https://mpop.hepsiburada.com"

// hbCategoryPath, bütün kategorileri sayfalı döndüren uç.
const hbCategoryPath = "/product/api/categories/get-all-categories"

// hbCategoryPageSize, tek sayfada istenen kategori sayısı.
//
// 2000 bu uç için izin verilen istisnai büyük sayfa; küçük tutulursa dört
// binden fazla kategori için onlarca istek atılıyor.
const hbCategoryPageSize = 2000

// hbMaxCategoryPages, sayfalama döngüsünün üst sınırı.
//
// SINIR VAR ÇÜNKÜ SONSUZ DÖNGÜ RİSKİ VAR: uç bozulup her sayfada aynı
// veriyi döndürürse döngü hiç bitmez. Dört binlik bir ağaç için otuz sayfa
// fazlasıyla yeter; sınıra dayanmak verinin bozuk olduğunu söylüyor.
const hbMaxCategoryPages = 30

// HepsiburadaCategoryClient, Hepsiburada kategori ağacı istemcisi.
type HepsiburadaCategoryClient struct {
	client  doer
	baseURL string
}

func NewHepsiburadaCategoryClient(c doer) *HepsiburadaCategoryClient {
	return &HepsiburadaCategoryClient{client: c, baseURL: hbCategoryBase}
}

// SetBaseURL, testte sahte sunucuya yönlendirmek için. Üretimde çağrılmaz.
func (c *HepsiburadaCategoryClient) SetBaseURL(u string) { c.baseURL = u }

// Marketplace, istemcinin hangi pazaryerini konuştuğunu söyler.
func (c *HepsiburadaCategoryClient) Marketplace() string {
	return domain.MarketplaceHepsiburada
}

// NeedsCredentials, Hepsiburada kategori ucu kimlik istediği için true.
func (c *HepsiburadaCategoryClient) NeedsCredentials() bool { return true }

// hbCategoryItem, cevaptaki tek kategori kaydı.
//
// YOL DİZİ OLARAK GELİYOR: kökten kendisine kadar adlar. Üst kimlik ayrı
// alanda; ikisi birlikte ağacı kurmaya yetiyor.
type hbCategoryItem struct {
	CategoryID int64    `json:"categoryId"`
	ParentID   *int64   `json:"parentCategoryId"`
	Name       string   `json:"name"`
	Leaf       bool     `json:"leaf"`
	Paths      []string `json:"paths"`
}

// hbCategoryPage, sayfalı cevabın sarmalayıcısı.
type hbCategoryPage struct {
	Data       []hbCategoryItem `json:"data"`
	TotalCount int              `json:"totalCount"`
}

// FetchTree, bütün sayfaları gezip düz listeye çevirir.
//
// SAYFALAMA DÖNGÜSÜ EKSİKSİZ: boş sayfa gelene kadar devam ediyor. Tek
// sayfayla yetinilseydi ikinci sayfadan sonrası sessizce kaybolurdu ve
// eksik olduğu hiçbir yerde görünmezdi.
func (c *HepsiburadaCategoryClient) FetchTree(ctx context.Context,
	creds map[string]string) ([]domain.SourceCategory, error) {

	username := strings.TrimSpace(creds["username"])
	password := creds["password"]
	if username == "" || password == "" {
		return nil, fmt.Errorf(
			"hepsiburada kategori: kimlik eksik (username, password)")
	}

	// USER-AGENT ZORUNLU ve entegratörü tanımlıyor; eksikse Hepsiburada
	// 403 dönüyor. Anahtar adı integrator_name — hesap doğrulayıcısı da
	// aynısını kullanıyor, iki yerde iki ayrı ad olsaydı kimlik bir yerde
	// çalışıp diğerinde çalışmazdı.
	//
	// BOŞSA KULLANICI ADI GÖNDERİLİYOR: kendi hesabına bağlanan satıcıda
	// ikisi aynı.
	userAgent := strings.TrimSpace(creds["integrator_name"])
	if userAgent == "" {
		userAgent = username
	}

	var out []domain.SourceCategory
	seen := map[int64]bool{}

	for page := 0; page < hbMaxCategoryPages; page++ {
		items, err := c.fetchPage(ctx, username, password, userAgent, page)
		if err != nil {
			return nil, err
		}
		if len(items) == 0 {
			break
		}

		for _, item := range items {
			if item.CategoryID == 0 || strings.TrimSpace(item.Name) == "" {
				continue
			}
			// AYNI KATEGORİ İKİ SAYFADA GELİRSE BİR KEZ YAZILIYOR: uç
			// sayfalama sırasında kayarsa tekrar dönebiliyor ve ağaçta
			// çift kayıt tekillik kısıtını düşürürdü.
			if seen[item.CategoryID] {
				continue
			}
			seen[item.CategoryID] = true

			parent := ""
			if item.ParentID != nil && *item.ParentID != 0 {
				parent = strconv.FormatInt(*item.ParentID, 10)
			}

			// YOL DİZİDEN KURULUYOR. Dizi boşsa kategorinin kendi adı
			// yol oluyor; yolsuz kategori ekranda nereye düştüğünü
			// söyleyemezdi.
			path := strings.Join(item.Paths, domain.CategoryPathSeparator)
			if strings.TrimSpace(path) == "" {
				path = item.Name
			}

			category, err := domain.NewSourceCategory(
				domain.MarketplaceHepsiburada,
				strconv.FormatInt(item.CategoryID, 10),
				parent, item.Name, path, item.Leaf)
			if err != nil {
				return nil, err
			}
			out = append(out, category)
		}

		if len(items) < hbCategoryPageSize {
			break
		}
	}

	if len(out) == 0 {
		return nil, fmt.Errorf("hepsiburada kategori: ağaç boş döndü")
	}
	return out, nil
}

// fetchPage, tek bir sayfayı çeker.
func (c *HepsiburadaCategoryClient) fetchPage(ctx context.Context,
	username, password, userAgent string, page int) (
	[]hbCategoryItem, error) {

	q := url.Values{}
	q.Set("status", "ACTIVE")
	q.Set("available", "true")
	q.Set("page", strconv.Itoa(page))
	q.Set("size", strconv.Itoa(hbCategoryPageSize))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		c.baseURL+hbCategoryPath+"?"+q.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("hepsiburada kategori isteği kurulamadı: %w", err)
	}
	req.SetBasicAuth(username, password)
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := c.client.Do(ctx, httpclient.Key{
		// Satıcı boş: ağaç satıcıdan bağımsız, devre kesici ve hız
		// sınırı pazaryeri bazında tutuluyor (ADR-0047 §2).
		Source: domain.MarketplaceHepsiburada,
	}, req)
	if err != nil {
		return nil, fmt.Errorf("hepsiburada kategori çağrısı: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 400 {
		// GÖVDE SINIRLI OKUNUYOR: hata gövdesi beklenmedik biçimde büyük
		// olabiliyor ve tamamını belleğe almanın faydası yok.
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return nil, fmt.Errorf("hepsiburada kategori %d: %s",
			resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var decoded hbCategoryPage
	if err := json.NewDecoder(io.LimitReader(resp.Body, categoryBodyLimit)).Decode(&decoded); err != nil {
		return nil, fmt.Errorf("hepsiburada kategori cevabı çözülemedi: %w", err)
	}
	return decoded.Data, nil
}

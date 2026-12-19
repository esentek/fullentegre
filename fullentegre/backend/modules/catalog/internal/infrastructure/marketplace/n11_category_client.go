// ROL:     DRIVEN ADAPTER
//          application/port.go'daki MarketplaceCategoryClient port'unu
//          n11'in REST kategori ucuyla karşılar (ADR-0006, ADR-0021,
//          ADR-0047 §1, §7).
//
//          AĞAÇ TEK İSTEKTE GELİYOR. n11 `GET /cdn/categories` ile ağacın
//          tamamını iç içe döndürüyor; kategori kategori gezilmiyor.
//
//          SOAP KULLANILMIYOR: n11 ürün ve kategori SOAP servislerini
//          25 Ocak 2025'te kapattı. Eski istemci `CategoryService` ile
//          konuşuyordu ve canlıda "category bulunamadı" alıyordu.
//
//          SİPARİŞ MODÜLÜNDEKİ n11 KARŞILAYICISINDAN AYRI: o siparişleri
//          çekiyor. Karşılayıcılar birbirini import etmiyor; ortak olan
//          yalnız pkg/httpclient.
// KALIP:   Adapter (GoF, yapısal)

package marketplace

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"fullentegre/modules/catalog/internal/domain"
	"fullentegre/pkg/httpclient"
)

const (
	// n11CategoryBase, n11 servis adresi.
	n11CategoryBase = "https://api.n11.com"

	// n11CategoryPath, bütün kategori ağacını tek istekte döndüren uç.
	n11CategoryPath = "/cdn/categories"
)

// N11CategoryClient, n11 kategori ağacı istemcisi.
type N11CategoryClient struct {
	client  doer
	baseURL string
}

func NewN11CategoryClient(c doer) *N11CategoryClient {
	return &N11CategoryClient{client: c, baseURL: n11CategoryBase}
}

// SetBaseURL, testte sahte sunucuya yönlendirmek için. Üretimde çağrılmaz.
func (c *N11CategoryClient) SetBaseURL(u string) { c.baseURL = u }

// Marketplace, istemcinin hangi pazaryerini konuştuğunu söyler.
func (c *N11CategoryClient) Marketplace() string {
	return domain.MarketplaceN11
}

// NeedsCredentials, n11 appKey/appSecret istediği için true.
func (c *N11CategoryClient) NeedsCredentials() bool { return true }

// n11CategoryNode, cevaptaki tek kategori kaydı.
//
// AĞAÇ İÇ İÇE GELİYOR: her düğüm çocuklarını kendi içinde taşıyor.
// `subCategories` null ise o kategori en alt kırılım, yani uç kategori.
type n11CategoryNode struct {
	ID            int64             `json:"id"`
	ParentID      *int64            `json:"parentId"`
	Name          string            `json:"name"`
	SubCategories []n11CategoryNode `json:"subCategories"`
}

// n11CategoryResponse, ucun sarmalayıcısı.
type n11CategoryResponse struct {
	Categories []n11CategoryNode `json:"categories"`
}

// FetchTree, ağacın tamamını çeker ve düz listeye çevirir.
func (c *N11CategoryClient) FetchTree(ctx context.Context,
	creds map[string]string) ([]domain.SourceCategory, error) {

	// KİMLİK ANAHTARLARI HESAP MODÜLÜNDEKİ ADLARLA OKUNUYOR: bağlantı
	// alanları app_key / app_secret olarak saklanıyor (platform.go).
	appKey := strings.TrimSpace(creds["app_key"])
	appSecret := strings.TrimSpace(creds["app_secret"])
	if appKey == "" || appSecret == "" {
		return nil, fmt.Errorf("n11 kategori: kimlik eksik (app_key, app_secret)")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		c.baseURL+n11CategoryPath, nil)
	if err != nil {
		return nil, fmt.Errorf("n11 kategori isteği kurulamadı: %w", err)
	}

	// KİMLİK BAŞLIKLARDA, Basic kimlik değil; dokümanı "Authorization:
	// No Auth" diyor. Kategori ucu eskiden yalnız appKey istiyordu,
	// 15 Ağustos 2025'ten beri appSecret de isteniyor — ikisi de gidiyor.
	req.Header.Set("appKey", appKey)
	req.Header.Set("appSecret", appSecret)
	req.Header.Set("Accept", "application/json")

	resp, err := c.client.Do(ctx, httpclient.Key{
		// Satıcı boş: ağaç satıcıdan bağımsız, devre kesici ve hız
		// sınırı pazaryeri bazında tutuluyor (ADR-0047 §2).
		Source: domain.MarketplaceN11,
	}, req)
	if err != nil {
		return nil, fmt.Errorf("n11 kategori çağrısı: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 400 {
		// GÖVDE SINIRLI OKUNUYOR: hata gövdesi beklenmedik biçimde büyük
		// olabiliyor ve tamamını belleğe almanın faydası yok.
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return nil, fmt.Errorf("n11 kategori %d: %s", resp.StatusCode,
			strings.TrimSpace(string(body)))
	}

	var decoded n11CategoryResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, categoryBodyLimit)).Decode(&decoded); err != nil {
		return nil, fmt.Errorf("n11 kategori cevabı çözülemedi: %w", err)
	}

	var out []domain.SourceCategory
	for _, node := range decoded.Categories {
		if err := n11Flatten(node, "", "", &out); err != nil {
			return nil, err
		}
	}

	if len(out) == 0 {
		// BOŞ AĞAÇ HATA SAYILIYOR. Sessizce kabul edilse senkron var olan
		// ağacın tamamını siler ve her kategori "silindi" diye deftere
		// yazılırdı.
		return nil, fmt.Errorf("n11 kategori: ağaç boş döndü")
	}
	return out, nil
}

// n11Flatten, iç içe ağacı düz listeye çevirir.
//
// UÇ KATEGORİ = ÇOCUĞU OLMAYAN DÜĞÜM. n11 ayrı bir "leaf" alanı vermiyor;
// `subCategories` null geliyor ve dokümanı bunu "en alt kırılım" diye
// tanımlıyor. Boş dizi de aynı anlama geldiği için çocuk sayısına
// bakılıyor.
//
// ÜST KİMLİK CEVAPTAKİ parentId'den DEĞİL, gezinme sırasında taşınan
// kimlikten kuruluyor: ikisi aynı şeyi söylüyor ama gezinme sırası yolu
// zaten taşıdığı için tek kaynak kullanmak iki kaynağın çelişmesini
// imkânsız kılıyor.
func n11Flatten(node n11CategoryNode, parentExternalID, parentPath string,
	out *[]domain.SourceCategory) error {

	if node.ID == 0 || strings.TrimSpace(node.Name) == "" {
		return nil
	}

	externalID := strconv.FormatInt(node.ID, 10)
	path := domain.BuildCategoryPath(parentPath, node.Name)

	category, err := domain.NewSourceCategory(domain.MarketplaceN11,
		externalID, parentExternalID, node.Name, path,
		len(node.SubCategories) == 0)
	if err != nil {
		return fmt.Errorf("n11 kategorisi %s okunamadı: %w", externalID, err)
	}
	*out = append(*out, category)

	for _, child := range node.SubCategories {
		if err := n11Flatten(child, externalID, path, out); err != nil {
			return err
		}
	}
	return nil
}

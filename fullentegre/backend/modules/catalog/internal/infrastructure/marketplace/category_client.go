// ROL:     DRIVEN ADAPTER
//          application/port.go'daki MarketplaceCategoryClient port'unu
//          Trendyol kategori ucuyla karşılar (ADR-0006, ADR-0021).
//
//          SİPARİŞ MODÜLÜNDEKİ TRENDYOL KARŞILAYICISINDAN AYRI (ADR-0044).
//          O satıcı kimlik bilgileriyle çalışıyor ve sipariş uçlarını
//          konuşuyor; kategori ağacı satıcıdan bağımsız. Karşılayıcılar
//          birbirini import etmiyor; ortak olan yalnız pkg/httpclient.
// KALIP:   Adapter (GoF, yapısal)

package marketplace

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"fullentegre/modules/catalog/internal/domain"
	"fullentegre/pkg/httpclient"
)

// doer, httpclient.Client'ın bu paketin kullandığı yüzü.
//
// Arayüz olarak duruyor ki test sahte bir taşıyıcı verebilsin.
type doer interface {
	Do(ctx context.Context, key httpclient.Key, req *http.Request) (
		*http.Response, error)
}

// defaultBase, Trendyol'un genel API adresi.
// Pazaryeri cevaplarından okunacak azami bayt.
//
// SINIRSIZ OKUNMUYOR: bozuk ya da kötü niyetli bir cevap sonu gelmeyen bir
// gövde gönderebilir ve tamamı belleğe alınırsa süreç düşer. Kategori
// ağacı büyük (on binlerce düğüm); sınır gerçek ağacın çok üstünde.
const (
	categoryBodyLimit = 32 << 20
	smallBodyLimit    = 4 << 20
)

const defaultBase = "https://apigw.trendyol.com"

// categoryPath, bütün kategori ağacını döndüren uç.
//
// SATICI KİMLİĞİ İSTEMİYOR: ağaç bütün satıcılar için aynı.
const categoryPath = "/integration/product/product-categories"

// CategoryClient, Trendyol kategori ağacı istemcisi.
type CategoryClient struct {
	client  doer
	baseURL string
}

func NewCategoryClient(c doer) *CategoryClient {
	return &CategoryClient{client: c, baseURL: defaultBase}
}

// SetBaseURL, testte sahte sunucuya yönlendirmek için. Üretimde çağrılmaz.
func (c *CategoryClient) SetBaseURL(u string) { c.baseURL = u }

// Marketplace, istemcinin hangi pazaryerini konuştuğunu söyler.
func (c *CategoryClient) Marketplace() string {
	return domain.MarketplaceTrendyol
}

// externalCategory, Trendyol'un döndürdüğü ağaç düğümü.
//
// Ağaç İÇ İÇE geliyor: her düğüm çocuklarını kendi içinde taşıyor. Biz onu
// düz listeye çeviriyoruz çünkü seviye sorgusu düz tabloda tek index'le
// cevaplanıyor.
type externalCategory struct {
	ID            int64              `json:"id"`
	Name          string             `json:"name"`
	ParentID      *int64             `json:"parentId"`
	SubCategories []externalCategory `json:"subCategories"`
}

type externalResponse struct {
	Categories []externalCategory `json:"categories"`
}

// FetchTree, ağacın tamamını çeker ve düz listeye çevirir.
//
// AĞAÇ TEK İSTEKTE GELİYOR ve bu sorun değil: çekim senkronun işi, ekranın
// değil. Ekran hiçbir zaman bu metodu çağırmıyor.
// NeedsCredentials, Trendyol kategori ucu herkese açık olduğu için false.
func (c *CategoryClient) NeedsCredentials() bool { return false }

func (c *CategoryClient) FetchTree(ctx context.Context,
	_ map[string]string) ([]domain.SourceCategory, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		c.baseURL+categoryPath, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")

	// Satıcı boş: ağaç satıcıdan bağımsız, devre kesici ve hız sınırı da
	// pazaryeri bazında tutuluyor.
	res, err := c.client.Do(ctx, httpclient.Key{
		Source: domain.MarketplaceTrendyol,
	}, req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"trendyol kategori ağacı alınamadı: HTTP %d", res.StatusCode)
	}

	var response externalResponse
	if err := json.NewDecoder(io.LimitReader(res.Body, categoryBodyLimit)).Decode(&response); err != nil {
		return nil, fmt.Errorf("trendyol kategori ağacı çözülemedi: %w", err)
	}
	if len(response.Categories) == 0 {
		// BOŞ AĞAÇ HATA SAYILIYOR. Sessizce kabul edilse senkron var olan
		// ağacın tamamını siler ve her kategori "silindi" diye deftere
		// yazılırdı.
		return nil, fmt.Errorf("trendyol kategori ağacı boş döndü")
	}

	var flat []domain.SourceCategory
	for _, k := range response.Categories {
		if err := flatten(k, "", "", &flat); err != nil {
			return nil, err
		}
	}
	return flat, nil
}

// flatten, iç içe ağacı düz listeye çevirir.
//
// Uç kategori = çocuğu olmayan düğüm. Trendyol ayrı bir "leaf" alanı
// vermiyor; çocuk listesinin boşluğundan okunuyor.
func flatten(k externalCategory, parentExternalID, parentPath string,
	out *[]domain.SourceCategory) error {

	externalID := fmt.Sprintf("%d", k.ID)
	path := domain.BuildCategoryPath(parentPath, k.Name)

	category, err := domain.NewSourceCategory(domain.MarketplaceTrendyol, externalID,
		parentExternalID, k.Name, path, len(k.SubCategories) == 0)
	if err != nil {
		return fmt.Errorf("trendyol kategorisi %s okunamadı: %w", externalID, err)
	}
	*out = append(*out, category)

	for _, child := range k.SubCategories {
		if err := flatten(child, externalID, path, out); err != nil {
			return err
		}
	}
	return nil
}

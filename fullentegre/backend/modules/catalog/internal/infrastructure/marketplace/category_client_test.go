// ROL:     DRIVEN ADAPTER
//          Trendyol kategori ağacı istemcisinin testi. Sahte HTTP
//          sunucusuyla koşuyor; gerçek pazaryerine istek atılmıyor.
// KALIP:   -

package marketplace_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"fullentegre/modules/catalog/internal/domain"
	"fullentegre/modules/catalog/internal/infrastructure/marketplace"
	"fullentegre/pkg/httpclient"
)

// fakeTransport, httpclient yerine geçiyor: devre kesici ve hız sınırı
// testte gereksiz.
type fakeTransport struct{}

func (fakeTransport) Do(_ context.Context, _ httpclient.Key,
	req *http.Request) (*http.Response, error) {
	return http.DefaultClient.Do(req)
}

const sampleTreeJSON = `{
  "categories": [
    {
      "id": 40, "name": "Temizlik", "parentId": null,
      "subCategories": [
        {"id": 411, "name": "Çöp Poşeti", "parentId": 40, "subCategories": []},
        {"id": 412, "name": "Sünger", "parentId": 40,
         "subCategories": [
           {"id": 4121, "name": "Bulaşık Süngeri", "parentId": 412, "subCategories": []}
         ]}
      ]
    },
    {"id": 50, "name": "Bebek", "parentId": null, "subCategories": []}
  ]
}`

func startServer(t *testing.T, body string, state int) *marketplace.CategoryClient {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(state)
			_, _ = w.Write([]byte(body))
		}))
	t.Cleanup(srv.Close)

	c := marketplace.NewCategoryClient(fakeTransport{})
	c.SetBaseURL(srv.URL)
	return c
}

// İÇ İÇE AĞAÇ DÜZ LİSTEYE ÇEVRİLİYOR ve uçlar doğru işaretleniyor.
func TestFlattensTreeAndMarksLeaves(t *testing.T) {
	t.Parallel()
	c := startServer(t, sampleTreeJSON, http.StatusOK)

	tree, err := c.FetchTree(context.Background(), nil)
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if len(tree) != 5 {
		t.Fatalf("beş düğüm bekleniyordu, %d geldi", len(tree))
	}

	find := func(externalID string) domain.SourceCategory {
		t.Helper()
		for _, k := range tree {
			if k.ExternalID == externalID {
				return k
			}
		}
		t.Fatalf("%s bulunamadı", externalID)
		return domain.SourceCategory{}
	}

	// Kök: üstü boş, uç değil.
	root := find("40")
	if root.ParentExternalID != "" || root.Leaf {
		t.Fatalf("kök yanlış okundu: %#v", root)
	}
	if root.Path != "Temizlik" {
		t.Fatalf("kök yolu yanlış: %q", root.Path)
	}

	// Çocuğu olmayan düğüm UÇ.
	leaf := find("411")
	if !leaf.Leaf || leaf.ParentExternalID != "40" {
		t.Fatalf("uç kategori yanlış okundu: %#v", leaf)
	}
	if leaf.Path != "Temizlik > Çöp Poşeti" {
		t.Fatalf("uç yolu yanlış: %q", leaf.Path)
	}

	// Çocuğu olan ara düğüm UÇ DEĞİL.
	search := find("412")
	if search.Leaf {
		t.Fatalf("çocuğu olan düğüm uç sayıldı: %#v", search)
	}

	// Torun: yol üç basamak.
	grandchild := find("4121")
	if !grandchild.Leaf || grandchild.ParentExternalID != "412" {
		t.Fatalf("torun yanlış okundu: %#v", grandchild)
	}
	if grandchild.Path != "Temizlik > Sünger > Bulaşık Süngeri" {
		t.Fatalf("torun yolu yanlış: %q", grandchild.Path)
	}

	// Çocuksuz kök hem kök hem uç.
	baby := find("50")
	if baby.ParentExternalID != "" || !baby.Leaf {
		t.Fatalf("çocuksuz kök yanlış okundu: %#v", baby)
	}

	for _, k := range tree {
		if k.Marketplace != domain.MarketplaceTrendyol {
			t.Fatalf("pazaryeri yazılmadı: %#v", k)
		}
	}
}

// BOŞ AĞAÇ HATA SAYILIYOR.
//
// Sessizce kabul edilse senkron var olan ağacın tamamını siler ve her
// kategori "silindi" diye deftere yazılırdı.
func TestRejectsEmptyTree(t *testing.T) {
	t.Parallel()
	c := startServer(t, `{"categories": []}`, http.StatusOK)

	_, err := c.FetchTree(context.Background(), nil)
	if err == nil {
		t.Fatalf("boş ağaç kabul edildi")
	}
	if !strings.Contains(err.Error(), "boş") {
		t.Fatalf("hata sebebini söylemiyor: %v", err)
	}
}

// Hatalı HTTP durumu ve bozuk gövde açık hata veriyor.
func TestReturnsErrorOnBadResponses(t *testing.T) {
	t.Parallel()

	t.Run("http hatası", func(t *testing.T) {
		c := startServer(t, `{}`, http.StatusInternalServerError)
		if _, err := c.FetchTree(context.Background(), nil); err == nil {
			t.Fatalf("500 yanıtı kabul edildi")
		}
	})

	t.Run("bozuk gövde", func(t *testing.T) {
		c := startServer(t, `{ bu json degil`, http.StatusOK)
		_, err := c.FetchTree(context.Background(), nil)
		if err == nil {
			t.Fatalf("bozuk gövde kabul edildi")
		}
		if !strings.Contains(err.Error(), "çözülemedi") {
			t.Fatalf("hata sebebini söylemiyor: %v", err)
		}
	})

	t.Run("adsız kategori", func(t *testing.T) {
		c := startServer(t,
			`{"categories":[{"id":40,"name":"  ","subCategories":[]}]}`,
			http.StatusOK)
		if _, err := c.FetchTree(context.Background(), nil); err == nil {
			t.Fatalf("adsız kategori kabul edildi")
		}
	})
}

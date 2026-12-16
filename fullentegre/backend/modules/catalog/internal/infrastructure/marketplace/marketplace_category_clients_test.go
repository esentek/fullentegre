// ROL:     DRIVEN ADAPTER
//          Hepsiburada, Pazarama ve n11 kategori istemcilerinin testleri.
//          Sahte HTTP sunucusuyla koşuyor; gerçek pazaryerine istek
//          atılmıyor (ADR-0047 §1).
// KALIP:   -

package marketplace_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"fullentegre/modules/catalog/internal/domain"
	"fullentegre/modules/catalog/internal/infrastructure/marketplace"
)

// ── Hepsiburada ───────────────────────────────────────────────────────────

const hbPage0 = `{"data":[
 {"categoryId":1,"parentCategoryId":null,"name":"Giyim","leaf":false,
  "paths":["Giyim"]},
 {"categoryId":2,"parentCategoryId":1,"name":"Şapka","leaf":true,
  "paths":["Giyim","Şapka"]}
],"totalCount":2}`

// hbServer, verilen sayfaları sırayla döndüren sahte sunucu.
func hbServer(t *testing.T, pages []string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			// KİMLİK GERÇEKTEN GİDİYOR MU: Basic auth başlığı yoksa
			// istemci kimliği taşımıyor demektir.
			if _, _, ok := r.BasicAuth(); !ok {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			if r.Header.Get("User-Agent") == "" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			page := r.URL.Query().Get("page")
			index := 0
			_, _ = fmt.Sscanf(page, "%d", &index)
			if index >= len(pages) {
				_, _ = w.Write([]byte(`{"data":[],"totalCount":0}`))
				return
			}
			_, _ = w.Write([]byte(pages[index]))
		}))
}

func hbCreds() map[string]string {
	return map[string]string{
		"username": "u", "password": "p", "integrator_name": "FullEntegre",
	}
}

// Hepsiburada ağacı çözülüyor; yol dizisinden kuruluyor.
func TestHepsiburadaParsesCategoryTree(t *testing.T) {
	t.Parallel()

	server := hbServer(t, []string{hbPage0})
	defer server.Close()

	client := marketplace.NewHepsiburadaCategoryClient(fakeTransport{})
	client.SetBaseURL(server.URL)

	tree, err := client.FetchTree(context.Background(), hbCreds())
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if len(tree) != 2 {
		t.Fatalf("iki kategori bekleniyordu: %#v", tree)
	}
	if tree[0].Marketplace != domain.MarketplaceHepsiburada {
		t.Fatalf("pazaryeri yanlış: %s", tree[0].Marketplace)
	}
	// KÖKÜN ÜST KİMLİĞİ BOŞ: null gelen üst kimlik sıfır değil boş olmalı.
	if tree[0].ParentExternalID != "" {
		t.Fatalf("kökün üstü dolu: %q", tree[0].ParentExternalID)
	}
	if tree[1].ParentExternalID != "1" {
		t.Fatalf("alt kategorinin üstü yanlış: %q", tree[1].ParentExternalID)
	}
	if tree[1].Path != "Giyim > Şapka" {
		t.Fatalf("yol dizisinden kurulmadı: %q", tree[1].Path)
	}
	if !tree[1].Leaf {
		t.Fatalf("uç kategori yaprak sayılmadı")
	}
}

// SAYFALAMA DÖNGÜSÜ EKSİKSİZ: ikinci sayfa sessizce düşmüyor.
func TestHepsiburadaWalksAllPages(t *testing.T) {
	t.Parallel()

	// İlk sayfa tam dolu olmadığı için döngü normalde orada biterdi;
	// burada sayfa boyutu kadar satır üretip ikinci sayfayı zorluyoruz.
	var first strings.Builder
	first.WriteString(`{"data":[`)
	for i := 1; i <= 2000; i++ {
		if i > 1 {
			first.WriteString(",")
		}
		fmt.Fprintf(&first,
			`{"categoryId":%d,"parentCategoryId":null,"name":"K%d","leaf":true,"paths":["K%d"]}`,
			i, i, i)
	}
	first.WriteString(`],"totalCount":2001}`)

	second := `{"data":[{"categoryId":9001,"parentCategoryId":null,
	            "name":"Son","leaf":true,"paths":["Son"]}],"totalCount":2001}`

	server := hbServer(t, []string{first.String(), second})
	defer server.Close()

	client := marketplace.NewHepsiburadaCategoryClient(fakeTransport{})
	client.SetBaseURL(server.URL)

	tree, err := client.FetchTree(context.Background(), hbCreds())
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if len(tree) != 2001 {
		t.Fatalf("ikinci sayfa düştü: %d kategori geldi", len(tree))
	}
}

// KİMLİK EKSİKSE İSTEK HİÇ ATILMIYOR.
func TestHepsiburadaRejectsMissingCredentials(t *testing.T) {
	t.Parallel()

	calls := 0
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			calls++
			_, _ = w.Write([]byte(hbPage0))
		}))
	defer server.Close()

	client := marketplace.NewHepsiburadaCategoryClient(fakeTransport{})
	client.SetBaseURL(server.URL)

	if _, err := client.FetchTree(context.Background(),
		map[string]string{"username": "u"}); err == nil {
		t.Fatalf("eksik kimlik kabul edildi")
	}
	if calls != 0 {
		t.Fatalf("eksik kimlikle istek atıldı: %d", calls)
	}
}

// YETKİSİZ CEVAP HATA VERİYOR, boş ağaç değil.
func TestHepsiburadaReportsUnauthorized(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"message":"yetkisiz"}`))
		}))
	defer server.Close()

	client := marketplace.NewHepsiburadaCategoryClient(fakeTransport{})
	client.SetBaseURL(server.URL)

	if _, err := client.FetchTree(context.Background(), hbCreds()); err == nil {
		t.Fatalf("yetkisiz cevap başarı sayıldı")
	}
}

// ── Pazarama ──────────────────────────────────────────────────────────────

func pzServer(t *testing.T, tree string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if strings.HasSuffix(r.URL.Path, "/connect/token") {
				if _, _, ok := r.BasicAuth(); !ok {
					w.WriteHeader(http.StatusUnauthorized)
					return
				}
				_, _ = w.Write([]byte(`{"access_token":"jeton"}`))
				return
			}
			// JETON GERÇEKTEN TAŞINIYOR MU.
			if r.Header.Get("Authorization") != "Bearer jeton" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(tree))
		}))
}

const pzTree = `{"success":true,"data":[
 {"id":"a1","parentId":"00000000-0000-0000-0000-000000000000",
  "name":"Ev","leaf":false,"parentCategories":[]},
 {"id":"b2","parentId":"a1","name":"Temizlik","leaf":true,
  "parentCategories":["Ev"]}
]}`

// Pazarama ağacı çözülüyor; sıfır UUID üst kimliği boşa çevriliyor.
func TestPazaramaParsesCategoryTree(t *testing.T) {
	t.Parallel()

	server := pzServer(t, pzTree)
	defer server.Close()

	client := marketplace.NewPazaramaCategoryClient(fakeTransport{})
	client.SetBaseURL(server.URL)

	tree, err := client.FetchTree(context.Background(),
		map[string]string{"apiKey": "k", "apiSecret": "s"})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if len(tree) != 2 {
		t.Fatalf("iki kategori bekleniyordu: %#v", tree)
	}
	// SIFIR UUID "üstü yok" demek; olduğu gibi yazılsaydı ağaçta var
	// olmayan bir üste işaret eden kök olurdu.
	if tree[0].ParentExternalID != "" {
		t.Fatalf("sıfır UUID boşa çevrilmedi: %q", tree[0].ParentExternalID)
	}
	if tree[1].Path != "Ev > Temizlik" {
		t.Fatalf("yol üst adlardan kurulmadı: %q", tree[1].Path)
	}
}

// KİMLİK EKSİKSE JETON İSTENMİYOR.
func TestPazaramaRejectsMissingCredentials(t *testing.T) {
	t.Parallel()

	client := marketplace.NewPazaramaCategoryClient(fakeTransport{})
	client.SetBaseURL("http://127.0.0.1:1")

	if _, err := client.FetchTree(context.Background(),
		map[string]string{}); err == nil {
		t.Fatalf("eksik kimlik kabul edildi")
	}
}

// ── n11 ───────────────────────────────────────────────────────────────────

// n11Tree, dokümandaki örnek cevabın kısaltılmışı.
//
// AĞAÇ: Banyo & Tuvalet (1000001) iki çocuk taşıyor — Banyo Gereçleri ve
// Setler (1000002) uç, Küvet Ürünleri (1000152) ise Küvet'i (1000153)
// taşıyor. Uç olanların `subCategories` alanı null.
const n11Tree = `{"categories":[
 {"id":1000001,"parentId":null,"name":"Banyo & Tuvalet","subCategories":[
   {"id":1000002,"parentId":1000001,"name":"Banyo Gereçleri ve Setler",
    "subCategories":null},
   {"id":1000152,"parentId":1000001,"name":"Küvet Ürünleri","subCategories":[
     {"id":1000153,"parentId":1000152,"name":"Küvet","subCategories":null}
   ]}
 ]}
]}`

// n11Server, kategori ucunu karşılayan sahte servis.
//
// KİMLİK GERÇEKTEN GİDİYOR MU: n11 kimliği iki ayrı başlıkta istiyor,
// Basic kimlik kullanmıyor. Başlıklardan biri eksikse yetkisiz dönüyor.
func n11Server(t *testing.T, calls *int, body string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			*calls++
			if r.Header.Get("appKey") == "" ||
				r.Header.Get("appSecret") == "" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			// AĞAÇ TEK İSTEKTE: uç kategori kategori gezilmiyor.
			if !strings.HasSuffix(r.URL.Path, "/cdn/categories") {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(body))
		}))
}

func n11Creds() map[string]string {
	return map[string]string{"app_key": "k", "app_secret": "s"}
}

// İÇ İÇE AĞAÇ DÜZ LİSTEYE ÇEVRİLİYOR ve ağacın tamamı TEK istekte geliyor.
func TestN11ParsesCategoryTree(t *testing.T) {
	t.Parallel()

	calls := 0
	server := n11Server(t, &calls, n11Tree)
	defer server.Close()

	client := marketplace.NewN11CategoryClient(fakeTransport{})
	client.SetBaseURL(server.URL)

	tree, err := client.FetchTree(context.Background(), n11Creds())
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if len(tree) != 4 {
		t.Fatalf("dört kategori bekleniyordu: %#v", tree)
	}

	// TEK ÇAĞRI: SOAP döneminde bir tur 668 çağrıydı, REST ucu ağacın
	// tamamını veriyor (ADR-0047 §7).
	if calls != 1 {
		t.Fatalf("beklenen çağrı sayısı 1, atılan %d", calls)
	}

	byID := map[string]domain.SourceCategory{}
	for _, c := range tree {
		byID[c.ExternalID] = c
	}

	if byID["1000001"].Marketplace != domain.MarketplaceN11 {
		t.Fatalf("pazaryeri yanlış: %s", byID["1000001"].Marketplace)
	}
	// KÖKÜN ÜST KİMLİĞİ BOŞ: parentId null gelen düğüm ağacın kökünde.
	if byID["1000001"].ParentExternalID != "" {
		t.Fatalf("kökün üstü dolu: %q", byID["1000001"].ParentExternalID)
	}
	// ÜST KİMLİK İÇ İÇE YAPIDAN KURULUYOR, iki seviye aşağıda da doğru.
	if byID["1000152"].ParentExternalID != "1000001" {
		t.Fatalf("ara kategorinin üstü yanlış: %q",
			byID["1000152"].ParentExternalID)
	}
	if byID["1000153"].ParentExternalID != "1000152" {
		t.Fatalf("uç kategorinin üstü yanlış: %q",
			byID["1000153"].ParentExternalID)
	}

	// YOL ÜST KATEGORİLERİ İÇERİYOR: kökten kendisine kadar bütün adlar.
	if byID["1000153"].Path != "Banyo & Tuvalet > Küvet Ürünleri > Küvet" {
		t.Fatalf("yol üst kategorilerden kurulmadı: %q",
			byID["1000153"].Path)
	}
	if byID["1000001"].Path != "Banyo & Tuvalet" {
		t.Fatalf("kökün yolu kendi adı değil: %q", byID["1000001"].Path)
	}
}

// subCategories NULL İSE KATEGORİ UÇ: dokümanı bunu "en alt kırılım" diye
// tanımlıyor ve ilan ancak uç kategoriye açılabiliyor.
//
// Çocuğu olan düğüm uç sayılsaydı kullanıcı ilan açılamayan bir kategoriyi
// seçebilir, hata ilan açılırken çıkardı.
func TestN11MarksNullSubCategoriesAsLeaf(t *testing.T) {
	t.Parallel()

	calls := 0
	server := n11Server(t, &calls, n11Tree)
	defer server.Close()

	client := marketplace.NewN11CategoryClient(fakeTransport{})
	client.SetBaseURL(server.URL)

	tree, err := client.FetchTree(context.Background(), n11Creds())
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	leaf := map[string]bool{}
	for _, c := range tree {
		leaf[c.ExternalID] = c.Leaf
	}

	for _, id := range []string{"1000002", "1000153"} {
		if !leaf[id] {
			t.Fatalf("subCategories null olan %s uç sayılmadı", id)
		}
	}
	for _, id := range []string{"1000001", "1000152"} {
		if leaf[id] {
			t.Fatalf("çocuğu olan %s uç sayıldı", id)
		}
	}
}

// KİMLİK EKSİKSE İSTEK HİÇ ATILMIYOR.
func TestN11RejectsMissingCredentials(t *testing.T) {
	t.Parallel()

	calls := 0
	server := n11Server(t, &calls, n11Tree)
	defer server.Close()

	client := marketplace.NewN11CategoryClient(fakeTransport{})
	client.SetBaseURL(server.URL)

	_, err := client.FetchTree(context.Background(),
		map[string]string{"app_key": "k"})
	if err == nil {
		t.Fatalf("eksik kimlik kabul edildi")
	}
	if !strings.Contains(err.Error(), "kimlik eksik") {
		t.Fatalf("hata sebebi anlaşılmıyor: %v", err)
	}
	if calls != 0 {
		t.Fatalf("eksik kimlikle istek atıldı: %d", calls)
	}
}

// SERVİS HATA DÖNERSE AĞAÇ YAZILMIYOR.
//
// Hata sessizce yutulsaydı senkron boş ağaç yazar, eldeki bütün n11
// kategorileri "silindi" diye deftere girerdi.
func TestN11ReportsServiceFailure(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"message":"yetkisiz"}`))
		}))
	defer server.Close()

	client := marketplace.NewN11CategoryClient(fakeTransport{})
	client.SetBaseURL(server.URL)

	tree, err := client.FetchTree(context.Background(), n11Creds())
	if err == nil {
		t.Fatalf("hata cevabı başarı sayıldı")
	}
	if tree != nil {
		t.Fatalf("hata cevabında ağaç döndü: %#v", tree)
	}
	if !strings.Contains(err.Error(), "yetkisiz") {
		t.Fatalf("hata gövdesi taşınmadı: %v", err)
	}
}

// BOŞ AĞAÇ HATA SAYILIYOR, başarı değil.
func TestN11RejectsEmptyTree(t *testing.T) {
	t.Parallel()

	calls := 0
	server := n11Server(t, &calls, `{"categories":[]}`)
	defer server.Close()

	client := marketplace.NewN11CategoryClient(fakeTransport{})
	client.SetBaseURL(server.URL)

	if _, err := client.FetchTree(context.Background(),
		n11Creds()); err == nil {
		t.Fatalf("boş ağaç kabul edildi")
	}
}

// ROL:     DRIVEN ADAPTER
//          application/port.go'daki MarketplaceCategoryClient port'unu
//          Pazarama kategori ucuyla karşılar (ADR-0006, ADR-0021,
//          ADR-0047 §1).
// KALIP:   Adapter (GoF, yapısal)

package marketplace

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"fullentegre/modules/catalog/internal/domain"
	"fullentegre/pkg/httpclient"
)

const (
	// pzCategoryBase, Pazarama iş ortağı API adresi.
	pzCategoryBase = "https://isortagimapi.pazarama.com"

	// pzTokenBase, jeton alınan adres. API adresinden AYRI bir alan adı.
	pzTokenBase = "https://isortagimgiris.pazarama.com"

	pzTokenPath    = "/connect/token"
	pzCategoryPath = "/category/getCategoryTree"

	// pzEmptyParent, Pazarama'nın kök kategorilerde döndürdüğü boş kimlik.
	//
	// SIFIR UUID "üstü yok" demek, geçerli bir kimlik değil. Olduğu gibi
	// yazılsaydı ağaçta var olmayan bir üste işaret eden kökler olurdu.
	pzEmptyParent = "00000000-0000-0000-0000-000000000000"
)

// PazaramaCategoryClient, Pazarama kategori ağacı istemcisi.
type PazaramaCategoryClient struct {
	client   doer
	baseURL  string
	tokenURL string
}

func NewPazaramaCategoryClient(c doer) *PazaramaCategoryClient {
	return &PazaramaCategoryClient{
		client:   c,
		baseURL:  pzCategoryBase,
		tokenURL: pzTokenBase,
	}
}

// SetBaseURL, testte sahte sunucuya yönlendirmek için. Üretimde çağrılmaz.
func (c *PazaramaCategoryClient) SetBaseURL(u string) {
	c.baseURL = u
	c.tokenURL = u
}

// Marketplace, istemcinin hangi pazaryerini konuştuğunu söyler.
func (c *PazaramaCategoryClient) Marketplace() string {
	return domain.MarketplacePazarama
}

// NeedsCredentials, Pazarama jeton istediği için true.
func (c *PazaramaCategoryClient) NeedsCredentials() bool { return true }

// pzCategoryNode, cevaptaki tek kategori kaydı.
type pzCategoryNode struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	ParentID         string   `json:"parentId"`
	Leaf             bool     `json:"leaf"`
	ParentCategories []string `json:"parentCategories"`
}

type pzCategoryResponse struct {
	Data    []pzCategoryNode `json:"data"`
	Success bool             `json:"success"`
	Message string           `json:"message"`
}

type pzTokenResponse struct {
	AccessToken string `json:"access_token"`
}

// FetchTree, jeton alıp ağacı çeker ve düz listeye çevirir.
func (c *PazaramaCategoryClient) FetchTree(ctx context.Context,
	creds map[string]string) ([]domain.SourceCategory, error) {

	token, err := c.token(ctx, creds)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		c.baseURL+pzCategoryPath, nil)
	if err != nil {
		return nil, fmt.Errorf("pazarama kategori isteği kurulamadı: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")

	resp, err := c.client.Do(ctx, httpclient.Key{
		// Satıcı boş: ağaç satıcıdan bağımsız, devre kesici ve hız
		// sınırı pazaryeri bazında tutuluyor (ADR-0047 §2).
		Source: domain.MarketplacePazarama,
	}, req)
	if err != nil {
		return nil, fmt.Errorf("pazarama kategori çağrısı: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return nil, fmt.Errorf("pazarama kategori %d: %s",
			resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var decoded pzCategoryResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, categoryBodyLimit)).Decode(&decoded); err != nil {
		return nil, fmt.Errorf("pazarama kategori cevabı çözülemedi: %w", err)
	}

	var out []domain.SourceCategory
	for _, n := range decoded.Data {
		id := strings.TrimSpace(n.ID)
		name := strings.TrimSpace(n.Name)
		if id == "" || name == "" {
			continue
		}

		parent := strings.TrimSpace(n.ParentID)
		if parent == pzEmptyParent {
			parent = ""
		}

		// YOL ÜST ADLARDAN KURULUYOR, sonuna kendi adı ekleniyor.
		parts := make([]string, 0, len(n.ParentCategories)+1)
		for _, p := range n.ParentCategories {
			if strings.TrimSpace(p) != "" {
				parts = append(parts, strings.TrimSpace(p))
			}
		}
		parts = append(parts, name)
		path := strings.Join(parts, domain.CategoryPathSeparator)

		category, err := domain.NewSourceCategory(domain.MarketplacePazarama,
			id, parent, name, path, n.Leaf)
		if err != nil {
			return nil, err
		}
		out = append(out, category)
	}

	if len(out) == 0 {
		return nil, fmt.Errorf("pazarama kategori: ağaç boş döndü")
	}
	return out, nil
}

// token, kimlik bilgileriyle erişim jetonu alır.
//
// JETON SAKLANMIYOR: kategori çekimi günde bir çalışıyor ve jetonun ömrü
// o aralıktan kısa. Saklamak, süresi dolmuş jetonu yönetmek demek olurdu.
func (c *PazaramaCategoryClient) token(ctx context.Context,
	creds map[string]string) (string, error) {

	id := strings.TrimSpace(creds["apiKey"])
	secret := creds["apiSecret"]
	if id == "" {
		id = strings.TrimSpace(creds["clientId"])
	}
	if secret == "" {
		secret = creds["clientSecret"]
	}
	if id == "" || secret == "" {
		return "", fmt.Errorf(
			"pazarama kategori: kimlik eksik (apiKey, apiSecret)")
	}

	form := url.Values{}
	form.Set("grant_type", "client_credentials")
	form.Set("scope", "merchantgatewayapi.fullaccess")

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.tokenURL+pzTokenPath, strings.NewReader(form.Encode()))
	if err != nil {
		return "", fmt.Errorf("pazarama jeton isteği kurulamadı: %w", err)
	}
	req.SetBasicAuth(id, secret)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.client.Do(ctx, httpclient.Key{
		// Satıcı boş: ağaç satıcıdan bağımsız, devre kesici ve hız
		// sınırı pazaryeri bazında tutuluyor (ADR-0047 §2).
		Source: domain.MarketplacePazarama,
	}, req)
	if err != nil {
		return "", fmt.Errorf("pazarama jeton çağrısı: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return "", fmt.Errorf("pazarama jeton %d: %s",
			resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var decoded pzTokenResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, smallBodyLimit)).Decode(&decoded); err != nil {
		return "", fmt.Errorf("pazarama jeton cevabı çözülemedi: %w", err)
	}
	if decoded.AccessToken == "" {
		return "", fmt.Errorf("pazarama jeton boş döndü")
	}
	return decoded.AccessToken, nil
}

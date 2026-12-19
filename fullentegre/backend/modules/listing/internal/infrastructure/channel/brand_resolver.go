// ROL:     DRIVEN ADAPTER
//          Ortak marka adını her kanalın istediği biçime çevirir
//          (change 19 · 4. karar; kanal kuralı yalnız adaptörde).
//
//          DÖRT KANAL MARKAYI DÖRT FARKLI ŞEY OLARAK İSTİYOR: biri tam
//          sayı kimlik, biri guid, biri serbest metin, biri öznitelik
//          listesinde 1 numaralı değer. Ortak bir marka modeli kurup
//          kanallara çevirmek yerine her kanal kendi çevirisini kendisi
//          yapıyor.
// KALIP:   Strategy (GoF, davranışsal) — kanal başına bir çözümleme
//          stratejisi, ortak arayüz

package channel

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"fullentegre/modules/listing/internal/application"

	"fullentegre/modules/listing/internal/domain"
	"fullentegre/pkg/httpclient"
)

// Marka değerinin kanalda ne anlama geldiği.
//
// Gönderim adaptörü değeri hangi alana koyacağını buradan okuyor: kimlik
// `brandId`'ye, metin `Marka`ya, öznitelik değeri `attributes` listesine
// gidiyor.
const (
	// TANIM PORT'TA (application/port.go): uygulama katmanı da bu
	// değerlere bakıyor ve infrastructure'ı import edemiyor. Burada
	// yalnız takma ad duruyor.
	BrandValueID        = application.BrandValueID        // tam sayı kimlik (Trendyol)
	BrandValueGUID      = application.BrandValueGUID      // guid (Pazarama)
	BrandValueText      = application.BrandValueText      // serbest metin (Hepsiburada)
	BrandValueAttribute = application.BrandValueAttribute // öznitelik değeri (n11)
)

// BrandRequest, marka çözümleme isteği.
//
// KATEGORİ DE GEREKİYOR: n11'de marka kategoriye bağlı öznitelik
// listesinden geliyor, kanal geneli bir marka listesi yok.
// BrandRequest, application port'undaki istek tipinin yerel adı.
//
// TİP APPLICATION'DA TANIMLI: adaptör port'un tipini kullanıyor, kendi
// tipini tanımlayıp çevirmiyor. İki tip olsaydı aralarındaki çeviri
// zamanla ayrışırdı.
type BrandRequest = application.BrandRequest

// BrandResolution, çözümlemenin sonucu.
//
// ÇÖZÜLEMEYEN MARKA SESSİZCE GEÇİLMİYOR: Resolved false dönüyor ve
// Warning gönderim öncesi ekranda görünüyor. Bir kanalda marka
// gönderilmeden ürün hiç açılmıyor; sessiz geçilseydi kullanıcı ürünün
// neden açılmadığını ancak kanal panelinde arardı.
// BrandResolution, application port'undaki sonuç tipinin yerel adı.
type BrandResolution = application.BrandResolution

// BrandResolver, bir kanalın marka çözümleyicisi.
type BrandResolver interface {
	Channel() string

	// NeedsCredentials, çözümlemenin kimlik gerektirip gerektirmediği.
	NeedsCredentials() bool

	Resolve(ctx context.Context, creds map[string]string, req BrandRequest) (
		BrandResolution, error)
}

// ── Trendyol ──────────────────────────────────────────────────────────

// tyBrandByNamePath, marka adına göre arama ucu.
const tyBrandByNamePath = "/integration/product/brands/by-name"

// TrendyolBrandResolver, marka adını Trendyol marka kimliğine çevirir.
//
// ADA GÖRE ARAMA UCU KULLANILIYOR, bütün marka listesi çekilmiyor: liste
// ucu bir sayfada en az bin marka döndürüyor ve tek bir marka için
// sayfalarca veri indirmek hız sınırını yiyordu.
type TrendyolBrandResolver struct {
	client  doer
	baseURL string
}

func NewTrendyolBrandResolver(c doer) *TrendyolBrandResolver {
	return &TrendyolBrandResolver{client: c, baseURL: tyBase}
}

// SetBaseURL, testte sahte sunucuya yönlendirmek için. Üretimde çağrılmaz.
func (r *TrendyolBrandResolver) SetBaseURL(u string) { r.baseURL = u }

func (r *TrendyolBrandResolver) Channel() string {
	return domain.MarketplaceTrendyol
}

func (r *TrendyolBrandResolver) NeedsCredentials() bool { return true }

// tyBrand, marka kaydı.
type tyBrand struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// Resolve, marka adını kimliğe çevirir.
//
// BÜYÜK/KÜÇÜK HARF AYRIMI VAR: Trendyol belgesi arama ucunda harf
// ayrımına dikkat edilmesini söylüyor. Bu yüzden dönen listede önce
// birebir eşleşme, sonra harf ayrımı gözetmeyen eşleşme aranıyor; ikisi
// de yoksa marka ÇÖZÜLEMEDİ sayılıyor ve ilk benzer adlar uyarıda
// yazılıyor.
func (r *TrendyolBrandResolver) Resolve(ctx context.Context,
	creds map[string]string, req BrandRequest) (BrandResolution, error) {

	ctx = ensureContext(ctx)
	name := strings.TrimSpace(req.Name)
	out := BrandResolution{
		Channel: domain.MarketplaceTrendyol,
		Name:    name,
		Kind:    BrandValueID,
	}
	if name == "" {
		out.Warning = "Trendyol marka bilgisini zorunlu tutuyor; marka adı boş."
		return out, nil
	}
	if err := requireCreds("trendyol marka", creds,
		"api_key", "api_secret", "supplier_id"); err != nil {
		return out, err
	}

	address := r.baseURL + tyBrandByNamePath + "?name=" + url.QueryEscape(name)
	request, err := tyRequest(ctx, http.MethodGet, address, creds)
	if err != nil {
		return out, err
	}

	resp, err := r.client.Do(ctx, httpclient.Key{
		Source: domain.MarketplaceTrendyol,
		Seller: strings.TrimSpace(creds["supplier_id"]),
	}, request)
	if err != nil {
		return out, fmt.Errorf("trendyol marka çağrısı: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 400 {
		return out, fmt.Errorf("trendyol marka %d: %s", resp.StatusCode,
			readErrorBody(resp.Body))
	}

	var brands []tyBrand
	if err := json.NewDecoder(io.LimitReader(resp.Body, smallBodyLimit)).Decode(&brands); err != nil {
		return out, fmt.Errorf("trendyol marka cevabı çözülemedi: %w", err)
	}

	for _, b := range brands {
		if b.Name == name && b.ID != 0 {
			out.Value, out.Resolved = strconv.FormatInt(b.ID, 10), true
			return out, nil
		}
	}
	for _, b := range brands {
		if strings.EqualFold(strings.TrimSpace(b.Name), name) && b.ID != 0 {
			out.Value, out.Resolved = strconv.FormatInt(b.ID, 10), true
			return out, nil
		}
	}

	out.Warning = fmt.Sprintf(
		"\"%s\" markası Trendyol marka listesinde bulunamadı. Trendyol "+
			"marka kimliği zorunlu; marka çözülmeden ürün gönderilemez. "+
			"Arama büyük/küçük harf ayrımına duyarlı.%s",
		name, tyBrandSuggestions(brands))
	return out, nil
}

// tyBrandSuggestions, benzer adları uyarıya ekler.
//
// BENZER AD GÖSTERİLİYOR çünkü eşleşmeme sebebi çoğu zaman yazım:
// "TRENDYOLMİLLA" ile "TrendyolMilla" iki ayrı kayıt.
func tyBrandSuggestions(brands []tyBrand) string {
	if len(brands) == 0 {
		return ""
	}
	limit := len(brands)
	if limit > 3 {
		limit = 3
	}
	names := make([]string, 0, limit)
	for _, b := range brands[:limit] {
		names = append(names, strings.TrimSpace(b.Name))
	}
	return " Benzer kayıtlar: " + strings.Join(names, ", ") + "."
}

// ── Pazarama ──────────────────────────────────────────────────────────

// pzBrandPath, marka listesi ucu.
const pzBrandPath = "/brand/getBrands"

// pzBrandPageSize, ada göre süzülmüş aramada istenen kayıt sayısı.
const pzBrandPageSize = 100

// PazaramaBrandResolver, marka adını Pazarama marka guid'ine çevirir.
//
// MARKA GUID'SİZ GÖNDERİLEMİYOR: Pazarama serbest metin kabul etmiyor ve
// marka yaratma ucu vermiyor. Çözülemeyen marka o kanala gönderimi
// tamamen engelliyor; bu yüzden uyarı sert yazılıyor.
type PazaramaBrandResolver struct {
	client   doer
	baseURL  string
	tokenURL string
}

func NewPazaramaBrandResolver(c doer) *PazaramaBrandResolver {
	return &PazaramaBrandResolver{
		client:   c,
		baseURL:  pzBase,
		tokenURL: pzTokenBase,
	}
}

// SetBaseURL, testte sahte sunucuya yönlendirmek için. Üretimde çağrılmaz.
func (r *PazaramaBrandResolver) SetBaseURL(u string) {
	r.baseURL = u
	r.tokenURL = u
}

func (r *PazaramaBrandResolver) Channel() string {
	return domain.MarketplacePazarama
}

func (r *PazaramaBrandResolver) NeedsCredentials() bool { return true }

// pzBrandResponse, marka listesi cevabı.
type pzBrandResponse struct {
	Data []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"data"`
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// Resolve, marka adını guid'e çevirir.
func (r *PazaramaBrandResolver) Resolve(ctx context.Context,
	creds map[string]string, req BrandRequest) (BrandResolution, error) {

	ctx = ensureContext(ctx)
	name := strings.TrimSpace(req.Name)
	out := BrandResolution{
		Channel: domain.MarketplacePazarama,
		Name:    name,
		Kind:    BrandValueGUID,
	}
	if name == "" {
		out.Warning = "Pazarama marka kimliğini zorunlu tutuyor; marka adı boş."
		return out, nil
	}

	token, err := pzToken(ctx, r.client, r.tokenURL, creds)
	if err != nil {
		return out, err
	}

	address := fmt.Sprintf("%s%s?Page=1&Size=%d&name=%s", r.baseURL,
		pzBrandPath, pzBrandPageSize, url.QueryEscape(name))
	request, err := http.NewRequestWithContext(ctx, http.MethodGet,
		address, nil)
	if err != nil {
		return out, fmt.Errorf("pazarama marka isteği kurulamadı: %w", err)
	}
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Accept", "application/json")

	resp, err := r.client.Do(ctx, httpclient.Key{
		Source: domain.MarketplacePazarama,
	}, request)
	if err != nil {
		return out, fmt.Errorf("pazarama marka çağrısı: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 400 {
		return out, fmt.Errorf("pazarama marka %d: %s", resp.StatusCode,
			readErrorBody(resp.Body))
	}

	var decoded pzBrandResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, smallBodyLimit)).Decode(&decoded); err != nil {
		return out, fmt.Errorf("pazarama marka cevabı çözülemedi: %w", err)
	}

	for _, b := range decoded.Data {
		id := strings.TrimSpace(b.ID)
		if id == "" || id == pzEmptyGUID {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(b.Name), name) {
			out.Value, out.Resolved = id, true
			return out, nil
		}
	}

	out.Warning = fmt.Sprintf(
		"\"%s\" markası Pazarama marka listesinde bulunamadı. Pazarama "+
			"markayı yalnız kimlikle kabul ediyor ve serbest metne izin "+
			"vermiyor; marka çözülmeden bu ürün Pazarama'ya gönderilemez.",
		name)
	return out, nil
}

// ── Hepsiburada ───────────────────────────────────────────────────────

// HepsiburadaBrandResolver, markayı olduğu gibi bırakır.
//
// ÇEVİRİ YOK: Hepsiburada markayı `Marka` alanında SERBEST METİN olarak
// alıyor ve marka listesi ucu vermiyor. Çevirecek bir kimlik olmadığı
// için istek de atılmıyor — atılsaydı her ürün gönderiminde boşuna bir
// çağrı yapılırdı.
type HepsiburadaBrandResolver struct{}

func NewHepsiburadaBrandResolver() *HepsiburadaBrandResolver {
	return &HepsiburadaBrandResolver{}
}

func (r *HepsiburadaBrandResolver) Channel() string {
	return domain.MarketplaceHepsiburada
}

func (r *HepsiburadaBrandResolver) NeedsCredentials() bool { return false }

// Resolve, marka adını metin olarak verir.
func (r *HepsiburadaBrandResolver) Resolve(_ context.Context,
	_ map[string]string, req BrandRequest) (BrandResolution, error) {

	name := strings.TrimSpace(req.Name)
	out := BrandResolution{
		Channel:  domain.MarketplaceHepsiburada,
		Name:     name,
		Kind:     BrandValueText,
		Value:    name,
		Resolved: name != "",
	}
	if name == "" {
		out.Warning = "Hepsiburada marka alanını zorunlu tutuyor; marka adı boş."
		return out, nil
	}
	// MARKA KISITI SESSİZ DEĞİL AMA SONRADAN GELİYOR: Hepsiburada bazı
	// markalara kategori bazlı kısıt uyguluyor ve bunu gönderimden sonra
	// restrictedProductBrand koduyla bildiriyor. Burada önceden
	// bilinemiyor; o mesaj kullanıcıya olduğu gibi gösterilecek.
	return out, nil
}

// ── n11 ───────────────────────────────────────────────────────────────

// N11BrandResolver, markayı n11'in öznitelik listesinden çözer.
//
// MARKA AYRI ALAN DEĞİL: n11'de marka `attributes` listesinde 1 numaralı
// öznitelik olarak gidiyor. Değer kategorinin kendi marka listesinden
// seçiliyor; liste serbest metne açıksa (isCustomValue) listede olmayan
// marka adı customValue olarak gönderilebiliyor.
type N11BrandResolver struct {
	source *N11AttributeSource
}

func NewN11BrandResolver(source *N11AttributeSource) *N11BrandResolver {
	return &N11BrandResolver{source: source}
}

func (r *N11BrandResolver) Channel() string { return domain.MarketplaceN11 }

func (r *N11BrandResolver) NeedsCredentials() bool { return true }

// Resolve, marka adını öznitelik değerine çevirir.
//
// ÜÇ SONUÇ:
//   - listede birebir var        -> değer kimliği gidiyor
//   - listede yok, serbest açık  -> marka adı customValue olarak gidiyor
//   - listede yok, serbest kapalı-> ÇÖZÜLEMEDİ, uyarı dönüyor
func (r *N11BrandResolver) Resolve(ctx context.Context,
	creds map[string]string, req BrandRequest) (BrandResolution, error) {

	ctx = ensureContext(ctx)
	name := strings.TrimSpace(req.Name)
	out := BrandResolution{
		Channel:             domain.MarketplaceN11,
		Name:                name,
		Kind:                BrandValueAttribute,
		AttributeExternalID: n11BrandAttributeID,
	}
	if name == "" {
		out.Warning = "n11 marka özniteliğini zorunlu tutuyor; marka adı boş."
		return out, nil
	}
	if strings.TrimSpace(req.CategoryExternalID) == "" {
		out.Warning = "n11 markayı kategorinin öznitelik listesinden " +
			"çözüyor; önce kategori seçilmeli."
		return out, nil
	}

	attrs, options, err := r.source.FetchAttributes(ctx, creds,
		req.CategoryExternalID)
	if err != nil {
		return out, err
	}

	var brandAttr *domain.ChannelAttribute
	for i := range attrs {
		if attrs[i].AttributeExternalID == n11BrandAttributeID {
			brandAttr = &attrs[i]
			break
		}
	}
	if brandAttr == nil {
		out.Warning = fmt.Sprintf(
			"n11'in bu kategorisinde %s numaralı marka özniteliği yok; "+
				"marka gönderilemiyor.", n11BrandAttributeID)
		return out, nil
	}

	for _, o := range options[n11BrandAttributeID] {
		if strings.EqualFold(strings.TrimSpace(o.ValueLabel), name) {
			out.Value, out.Resolved = o.ValueExternalID, true
			return out, nil
		}
	}

	if brandAttr.AllowsCustomValue {
		// SERBEST METİN KABUL EDİLİYOR ama bu bir uyarı sebebi değil:
		// n11 bu kategoride listede olmayan markayı customValue olarak
		// alıyor.
		out.Value, out.CustomValue, out.Resolved = name, true, true
		return out, nil
	}

	out.Warning = fmt.Sprintf(
		"\"%s\" markası n11'in bu kategorideki marka listesinde yok ve bu "+
			"öznitelik serbest metne kapalı; marka çözülmeden ürün "+
			"gönderilemez.", name)
	return out, nil
}

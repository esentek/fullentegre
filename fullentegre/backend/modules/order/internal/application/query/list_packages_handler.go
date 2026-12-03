// ROL:     INBOUND PORT
//          "Paketleri listele" sorgusu ve handler'ı. Yalnız okuyor.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"
	"time"

	"fullentegre/modules/order/internal/application"
	"fullentegre/modules/order/internal/domain"
	"fullentegre/pkg/apperr"
)

// ListPackagesRequest, panelin liste isteği.
//
// Sorgu parametreleri olarak geliyor; sekme, satıcı ve pazaryeri seçimi ile
// süzgeç alanları aynı istekte taşınıyor.
type ListPackagesRequest struct {
	SellerID    string `query:"seller_id"`
	Marketplace string `query:"marketplace"`
	Status      string `query:"status"`

	CustomerName       string `query:"customer_name"`
	ProductName        string `query:"product_name"`
	Barcode            string `query:"barcode"`
	SKU                string `query:"sku"`
	MarketplaceOrderNo string `query:"order_no"`
	DateFrom           string `query:"date_from"` // YYYY-MM-DD
	DateTo             string `query:"date_to"`

	// Limit, sayfa başına satır. Verilmezse öntanımlı uygulanıyor; üst
	// sınırı aşan değer sınıra çekiliyor.
	Limit  int `query:"limit"`
	Offset int `query:"offset"`
}

// Sayfa boyu sınırları.
const (
	// VarsayilanSayfaBoyu, limit verilmediğinde kullanılan değer.
	//
	// Niçin sınırsız değil: 500 siparişlik bir günde bütün satırları tek
	// yanıtta göndermek hem sorguyu hem arayüzü kilitliyor. Masaüstü
	// 20/50/100 seçeneği sunuyor; öntanımlı ortadaki.
	VarsayilanSayfaBoyu = 50

	// EnFazlaSayfaBoyu, istemcinin isteyebileceği en büyük sayfa.
	//
	// Niçin tavan var: limit=999999 gönderen bir istemci sayfalamayı
	// baypas eder ve sunucuyu kendi isteğiyle yorar. Tavanı AŞAN değer
	// hata değil, tavana çekiliyor — istemciyi kırmanın faydası yok.
	EnFazlaSayfaBoyu = 200
)

type ListPackagesHandler struct {
	repo     application.OrderRepository
	fetchers map[domain.Marketplace]application.CapabilityRegistry
}

func NewListPackagesHandler(
	repo application.OrderRepository,
	fetchers map[domain.Marketplace]application.CapabilityRegistry,
) *ListPackagesHandler {
	return &ListPackagesHandler{repo: repo, fetchers: fetchers}
}

func (h *ListPackagesHandler) Handle(ctx context.Context, req *ListPackagesRequest) (*application.PackageListResponse, error) {
	f, err := toFilter(req)
	if err != nil {
		return nil, err
	}

	orders, err := h.repo.ListPackages(ctx, f)
	if err != nil {
		return nil, err
	}

	// Toplam sayı AYRI sorguyla geliyor: sayfa gezinme şeridi "kaç sayfa
	// var" diye soruyor, dönen satır sayısı bunu söylemiyor.
	total, err := h.repo.CountPackages(ctx, f)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	out := &application.PackageListResponse{
		Packages: []application.PackageResponse{},
		Total:    total,
		Limit:    f.Limit,
		Offset:   f.Offset,
	}

	for _, o := range orders {
		caps := h.caps(o.Marketplace())
		for _, p := range o.Packages() {
			out.Packages = append(out.Packages, application.ToPackageResponse(o, p, caps, now))
		}
	}

	// Sayaçlar aynı istekte dönüyor: panel sekmeleri ve kenar çubuğunu
	// ayrı çağrı yapmadan dolduruyor.
	statusCounts, err := h.repo.CountByStatus(ctx, f)
	if err != nil {
		return nil, err
	}
	for _, c := range statusCounts {
		out.StatusCounts = append(out.StatusCounts, application.StatusCountResponse{
			Status: string(c.Status), Count: c.Count,
		})
	}

	mpCounts, err := h.repo.CountByMarketplace(ctx, f)
	if err != nil {
		return nil, err
	}
	for _, c := range mpCounts {
		out.MarketplaceCounts = append(out.MarketplaceCounts, application.MarketplaceCountResp{
			Marketplace: string(c.Marketplace), Count: c.Count,
		})
	}

	return out, nil
}

// caps, pazaryerinin yetenek beyanını verir. Beyanı olmayan pazaryerinde boş
// beyan dönüyor ve arayüz durum değiştiren işlem göstermiyor.
func (h *ListPackagesHandler) caps(mp domain.Marketplace) application.Capabilities {
	if f, ok := h.fetchers[mp]; ok {
		return f.Capabilities()
	}
	return application.Capabilities{}
}

// toFilter, istek alanlarını depo süzgecine çevirir.
func toFilter(req *ListPackagesRequest) (application.PackageFilter, error) {
	f := application.PackageFilter{
		SellerID:           req.SellerID,
		Marketplace:        domain.Marketplace(req.Marketplace),
		Status:             domain.LocalStatus(req.Status),
		Channel:            domain.ChannelMarketplace, // sipariş paneli yalnız bu kanalı gösteriyor
		CustomerName:       req.CustomerName,
		ProductName:        req.ProductName,
		Barcode:            req.Barcode,
		SKU:                req.SKU,
		MarketplaceOrderNo: req.MarketplaceOrderNo,
		Limit:              sayfaBoyu(req.Limit),
		Offset:             max(req.Offset, 0),
	}

	if req.Status != "" && !domain.LocalStatus(req.Status).Valid() {
		return f, apperr.Invalid("order.invalid_status", "tanımsız durum")
	}

	var err error
	if f.OrderedFrom, err = parseDate(req.DateFrom, false); err != nil {
		return f, err
	}
	if f.OrderedTo, err = parseDate(req.DateTo, true); err != nil {
		return f, err
	}
	return f, nil
}

// sayfaBoyu, istenen limiti sınırlar içine çeker.
//
// Sıfır ve negatif "belirtilmemiş" sayılıyor; tavanı aşan değer hata değil,
// tavana çekiliyor. İstemciyi kırmanın faydası yok — önemli olan sunucunun
// sınırsız sorgu çalıştırmaması.
func sayfaBoyu(istenen int) int {
	switch {
	case istenen <= 0:
		return VarsayilanSayfaBoyu
	case istenen > EnFazlaSayfaBoyu:
		return EnFazlaSayfaBoyu
	default:
		return istenen
	}
}

// parseDate, YYYY-MM-DD biçimindeki tarihi UTC'ye çevirir.
//
// Kullanıcı yerel tarih giriyor; gün sınırları Türkiye saatine göre
// hesaplanıyor ki "bugünün siparişleri" beklenen kümeyi versin.
func parseDate(s string, endOfDay bool) (time.Time, error) {
	if s == "" {
		return time.Time{}, nil
	}
	loc := time.FixedZone("Europe/Istanbul", 3*60*60)
	t, err := time.ParseInLocation("2006-01-02", s, loc)
	if err != nil {
		return time.Time{}, apperr.Invalid("order.invalid_date",
			"tarih biçimi geçersiz (YYYY-AA-GG bekleniyor)")
	}
	if endOfDay {
		t = t.Add(24*time.Hour - time.Nanosecond)
	}
	return t.UTC(), nil
}

// ROL:     DRIVEN ADAPTER
//          Trendyol sipariş çekme. Hazırlık BİLDİRİLMEZ: kargo kodu sipariş
//          düşer düşmez geliyor, onay da gerekmiyor. Bu yüzden lokal durum
//          Trendyol'a BAĞIMSIZ.
// KALIP:   Strategy (GoF, davranışsal)

package marketplace

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"fullentegre/modules/order/internal/application"
	"fullentegre/modules/order/internal/domain"
	"fullentegre/pkg/apperr"
)

// Trendyol, Trendyol sipariş adapter'ı.
type Trendyol struct {
	client  doer
	baseURL string
}

func NewTrendyol(c doer) *Trendyol {
	return &Trendyol{client: c, baseURL: "https://apigw.trendyol.com"}
}

// SetBaseURL, testte sahte sunucuya yönlendirmek için. Üretimde çağrılmaz.
func (t *Trendyol) SetBaseURL(u string) { t.baseURL = u }

func (t *Trendyol) Capabilities() application.Capabilities {
	return application.Capabilities{
		Marketplace: domain.Trendyol,

		// Kargo kodu sipariş "yeni"yken zaten var ve çıkış için onay
		// gerekmiyor; hazırlık tamamen bizim kaydımız kalabiliyor.
		PreparePushes: false,

		UnpackSupported:      true,
		UnpackPushes:         false,
		UnpackLosesCargoCode: false,

		CargoCodeAtNew: true,
		SplitSupported: true,

		// Trendyol 14 günlük dilimlerle geriye inilebiliyor; tavan
		// akış ucuyla birlikte uzatılabilir.
		MaxHistory: tyMaxHistory,

		// Taşıyıcı değiştirme: Trendyol kargoya verilmemiş pakette izin
		// veriyor. Kargoda olan paketin taşıyıcısı değiştirilemiyor —
		// paket çoktan o firmada.
		CarrierChangeSupported: true,
		CarrierChangeStatuses: []domain.LocalStatus{
			domain.StatusNew, domain.StatusReadyToShip,
		},
		// Belge: "This operation can only be done once in 5 minutes
		// for a package."
		CarrierChangeCooldown: tyCarrierCooldown,

		// Ham durumun Türkçe karşılığı; masaüstü bunu gösteriyor.
		StatusLabels: map[string]string{
			"Awaiting":          "Ödeme Bekleniyor",
			"Created":           "Yeni",
			"Picking":           "İşlem Alındı",
			"Invoiced":          "Faturalandı",
			"Shipped":           "Kargoda",
			"AtCollectionPoint": "Teslimat Noktasında",
			"Delivered":         "Teslim Edildi",
			"UnDelivered":       "Teslim Edilemedi",
			"Cancelled":         "İptal",
			"UnSupplied":        "Tedarik Edilemedi",
			"Returned":          "İade",
			"UnPacked":          "Paketi Bozuldu",
		},
	}
}

// tyStatus, Trendyol'un durum adını bizimkine çevirir.
//
// Created, Picking ve Invoiced kargodan önceki aşamalar; üçü de bizde Yeni.
// Pazaryeri "ReadyToShip" dese bile bizde Yeni kalıyor — gönderime hazır
// BİZİM kaydımız (SyncFromMarketplace bunu zaten reddediyor, burada da
// açıkça Yeni'ye eşleniyor).
func tyStatus(raw string) (domain.LocalStatus, bool) {
	switch raw {
	case "Created", "Picking", "Invoiced", "ReadyToShip", "Awaiting", "Verified":
		return domain.StatusNew, true
	case "Shipped", "AtCollectionPoint", "UnDelivered":
		// UnDelivered İADE DEĞİL, HÂLÂ KARGODA.
		//
		// Trendyol'un belgesi iki durumu ayırıyor:
		//
		//	UnDelivered  "siparis musteriye ulastirilamadigi zaman donen bilgi"
		//	Returned     "...tedarikciye GERI DONDUGU bilgisidir. Bu statuden
		//	              sonra herhangi bir statu degisikligi yapilamaz"
		//
		// Yani teslim edilemeyen paket kargo ağında geri dönüyor; iade
		// ancak satıcıya ulaşınca tamamlanıyor. İadeye düşürmek paketi
		// erkenden kapatıyordu: Trendyol panelinde Kargoda görünen paket
		// bizde İade sekmesinde kayboluyordu ve sayılar tutmuyordu.
		//
		// AtCollectionPoint da burada: paket teslimat noktasında, müşteri
		// henüz almadı.
		return domain.StatusInTransit, true
	case "Delivered":
		return domain.StatusDelivered, true
	case "Cancelled", "UnSupplied":
		return domain.StatusCancelled, true
	case "Returned":
		// Paket satıcıya geri ulaştı: iade tamamlandı, son durum.
		return domain.StatusReturned, true
	case "UnPacked":
		// Trendyol'da UnPacked = BÖLÜNMÜŞ ESKİ PAKET. Yerine yeni
		// shipmentPackageId'ler doğdu; bu paket gerçekten ölü.
		// Hepsiburada'da aynı ad CANLI anlamına geliyor — bu yüzden
		// açık/kapalı kararı ortak bir sete değil adapter'a ait.
		return domain.StatusCancelled, true
	}
	return "", false
}

// --- Yanıt şekli ---

type tyResponse struct {
	Page          int         `json:"page"`
	Size          int         `json:"size"`
	TotalPages    int         `json:"totalPages"`
	TotalElements int         `json:"totalElements"`
	Content       []tyPackage `json:"content"`
}

// tyStreamResponse, AKIŞ ucunun yanıtı.
//
// Gövde şekli eski uçla aynı; fark yalnız sayfalama alanlarında. Belge:
// "totalElements, totalPages ve page DÖNMÜYOR; yerine hasMore, nextCursor
// ve size kullanılır." Bu yüzden ayrı tip — eski tipi kullanmak sayfalama
// alanlarının sessizce sıfır okunmasına ve döngünün ilk sayfada durmasına
// yol açardı.
type tyStreamResponse struct {
	HasMore bool        `json:"hasMore"`
	Size    int         `json:"size"`
	Content []tyPackage `json:"content"`
	// NextCursor OPAQUE: parse edilmiyor, değiştirilmiyor, olduğu gibi
	// geri gönderiliyor (belge kuralı).
	NextCursor string `json:"nextCursor"`
}

type tyPackage struct {
	ID                  int64  `json:"id"`
	OrderNumber         string `json:"orderNumber"`
	ShipmentPackageID   int64  `json:"shipmentPackageId"`
	CargoTrackingNumber int64  `json:"cargoTrackingNumber"`
	CargoProviderName   string `json:"cargoProviderName"`
	Status              string `json:"status"`
	// orderDate GMT+3, agreedDeliveryDate GMT+3 (belge: "Timestamp
	// (milliseconds) ve GMT +3"). createdDate ise GMT — aynı yanıtta iki
	// ayrı dilim, Trendyol'un belgesi bunu açıkça yazıyor.
	OrderDate            int64 `json:"orderDate"`
	LastModifiedDate     int64 `json:"lastModifiedDate"`
	EstimatedDeliveryEnd int64 `json:"estimatedDeliveryEndDate"`
	// AgreedDeliveryDate, TERMİN: paketin kargoya verilmesi gereken son
	// an. estimatedDeliveryEndDate ile karıştırılmamalı — o müşteriye
	// teslim tahmini ve her zaman daha geç.
	AgreedDeliveryDate  int64     `json:"agreedDeliveryDate"`
	ShipmentAddress     tyAddress `json:"shipmentAddress"`
	CustomerFirstName   string    `json:"customerFirstName"`
	CustomerLastName    string    `json:"customerLastName"`
	Lines               []tyLine  `json:"lines"`
	DeliveryAddressType string    `json:"deliveryAddressType"`

	// --- İş modeli bayrakları ---
	//
	// Micro, mikro ihracat siparişi (KDV %0, fatura kesilmeden etiket
	// yazdırılamıyor). Is4P, Trendyol Yurt Dışı Aracılığı: fatura
	// müşteriye değil DSM Grup Danışmanlık'a kesiliyor.
	//
	// Belge açıkça uyarıyor: micro, CountryCode'dan BAĞIMSIZ bir alan.
	// İkisini eşleştirmek yanlış — yurt içi görünen siparişin ülke kodu
	// farklı olabiliyor, mikro ihracat olmayan siparişin de.
	Micro       bool   `json:"micro"`
	Is4P        bool   `json:"is4P"`
	CountryCode string `json:"countryCode"`
}

// tyModel, Trendyol bayraklarını bizim iş modelimize çevirir.
//
// Aracılı satış önce bakılıyor: fatura kuralı daha kısıtlayıcı (fatura
// müşteriye değil pazaryerinin şirketine kesiliyor). İki bayrak birden
// gelirse o kural kazanmalı.
func tyModel(p tyPackage) domain.FulfillmentModel {
	switch {
	case p.Is4P:
		return domain.ModelBrokered
	case p.Micro:
		return domain.ModelMicroExport
	default:
		return domain.ModelDomestic
	}
}

type tyAddress struct {
	City        string `json:"city"`
	District    string `json:"district"`
	FullAddress string `json:"fullAddress"`
	FullName    string `json:"fullName"`
}

type tyLine struct {
	ID           int64   `json:"id"`
	ProductName  string  `json:"productName"`
	Barcode      string  `json:"barcode"`
	MerchantSKU  string  `json:"merchantSku"`
	Quantity     int     `json:"quantity"`
	Price        float64 `json:"price"`
	CurrencyCode string  `json:"currencyCode"`
	ProductImage string  `json:"productImage"`
}

// Trendyol çekme sınırları.
const (
	// tySliceSize, tek istekte sorulabilen en uzun tarih aralığı. Belge kuralı:
	// startDate–endDate arası 2 haftayı geçemiyor.
	tySliceSize = 14 * 24 * time.Hour

	// tyMaxHistory, pencerenin inebileceği en eski nokta. Dilimleme
	// olduğu için tek isteğin 2 haftalık sınırından bağımsız.
	tyMaxHistory = 180 * 24 * time.Hour
)

// Fetch, Trendyol'dan verilen aralıktaki siparişleri çeker.
//
// HER DİLİMDE İKİ ÇAĞRI YAPILIYOR:
//
//	1  statu filtreli cagri
//	2  ayni pencerenin STATUSUZ hali
//
// İkincisi teslimat noktası (PUDO) siparişleri için. Resmi belge bunların
// status=Created ile döneceğini yazmıyor ve saha gözleminde panelde "Yeni"de
// görünen PUDO siparişleri statü filtresinden gelmiyor. Yalnız birincisi
// yapılırsa o siparişler hiç görünmez.
//
// Birinci çağrıya ARTIK TARİH PENCERESİ VERİLİYOR. Eskiden verilmiyordu ve
// Trendyol kendiliğinden son 2 haftayla sınırlıyordu: bir hafta kapalı kalan
// sunucu açılışta daha eski değişikliği hiç görmüyordu.
func (t *Trendyol) Fetch(
	ctx context.Context, sellerID string, creds map[string]string,
	w application.SyncWindow,
) (application.FetchResult, error) {
	supplierID, err := requiredCred(creds, "supplier_id", "Satıcı ID")
	if err != nil {
		return application.FetchResult{}, err
	}

	seen := map[string]*domain.Order{}
	var completed time.Time

	// Yarıda kalan turun sonucu: eldekiler + tamamlanan dilimin sonu.
	partial := func(index int, total int, err error) (application.FetchResult, error) {
		return application.FetchResult{
			Orders:  tyOrders(seen),
			Cursor:  application.SyncCursor{LastSynced: completed, State: w.State},
			HasMore: true,
		}, fmt.Errorf("trendyol: %d/%d. dilim: %w", index, total, err)
	}

	parts := splitWindow(w, tySliceSize)
	for i, d := range parts {
		start := strconv.FormatInt(toEpochMillisLocal(d.Since), 10)
		end := strconv.FormatInt(toEpochMillisLocal(d.Until), 10)

		// TEK ÇAĞRI, STATÜ FİLTRESİ YOK.
		//
		// Eskiden iki çağrı vardı: biri statü filtreli, biri statüsüz.
		// İkincisinin gerekçesi "teslimat noktası siparişleri statü
		// filtresinden gelmiyor" diye yazılmıştı. Canlı veri bunun yanlış
		// teşhis olduğunu gösterdi: AtCollectionPoint zaten geçerli bir
		// statü ve listede duruyordu.
		//
		// Statüsüz çağrının gerçekte topladığı şey LİSTEDE OLMAYAN HER
		// STATÜYDÜ — Cancelled, Returned ve UnDelivered yalnız oradan
		// geliyordu. Yani statü listesi eksikti ve eksikliği fark
		// edilmiyordu; statüsüz çağrı hatayı gizliyordu.
		//
		// Statüsüz çağrı, filtrelinin döndürdüğü her şeyi zaten kapsıyor.
		// İkisini birden yapmak isteği ikiye katlıyordu. Filtre kaldırıldı:
		// bir statüyü listeye yazmayı unuttuğu için sipariş kaybetmek artık
		// mümkün değil.
		//
		// Ödemesi onaylanmamış siparişler (Awaiting, Verified) bu yüzden
		// SORGUDAN değil KODDAN eleniyor — merge'deki nota bakılır.
		if err := t.fetchStream(ctx, sellerID, creds, supplierID, url.Values{
			"lastModifiedStartDate": {start},
			"lastModifiedEndDate":   {end},
		}, seen); err != nil {
			return partial(i+1, len(parts), err)
		}

		completed = d.Until
	}

	return application.FetchResult{
		Orders: tyOrders(seen),
		Cursor: application.SyncCursor{LastSynced: completed, State: w.State},
	}, nil
}

// tyOrders, defteri listeye çevirir.
func tyOrders(seen map[string]*domain.Order) []*domain.Order {
	out := make([]*domain.Order, 0, len(seen))
	for _, o := range seen {
		out = append(out, o)
	}
	return out
}

// fetchStream, AKIŞ ucunu imleçle sonuna kadar gezer.
//
// NİÇİN AYRI UÇ: eski getShipmentPackages ucu azami 10.000 kayda
// erişebiliyor ve Trendyol'un belgesi büyük veri taramada onu
// önermiyor. Akış ucu (orders/stream) imleç tabanlı ve sınırsız.
//
// İMLEÇ TUR İÇİNDE TÜKETİLİYOR, SyncCursor.State'e yazılmıyor. Sebebi
// belgenin açık kuralı: imleç başlatıldığı FİLTREYE bağlı, "aynı imleçle
// filtre değiştirilirse 400 Bad Request" alınıyor. Pencerenin üst sınırı
// her turda değiştiği için imleci tura taşımak her seferinde 400 demekti.
//
// Tur yarıda kalırsa imleç kaybolur ama dilim de tamamlanmış sayılmaz;
// sonraki tur o dilimi baştan ister. Tekrar işlemek zararsız (ADR-0019).
func (t *Trendyol) fetchStream(
	ctx context.Context, sellerID string, creds map[string]string,
	supplierID string, q url.Values, out map[string]*domain.Order,
) error {
	const pageSize = 200 // belge: azami 200
	const maxPages = 5000

	q.Set("size", strconv.Itoa(pageSize))

	cursor := ""
	for page := 0; ; page++ {
		if page >= maxPages {
			return fmt.Errorf("trendyol akış: sayfa tavanı (%d) aşıldı; "+
				"akış beklenenden çok kayıt döndürüyor", maxPages)
		}

		// İlk istekte nextCursor GÖNDERİLMİYOR (belge kuralı).
		if cursor != "" {
			q.Set("nextCursor", cursor)
		}

		u := fmt.Sprintf("%s/integration/order/sellers/%s/orders/stream?%s",
			t.baseURL, supplierID, q.Encode())
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			return err
		}
		if err := tyAuth(req, creds, supplierID); err != nil {
			return err
		}

		var resp tyStreamResponse
		if err := request(ctx, t.client, key(domain.Trendyol, sellerID), req, &resp); err != nil {
			return err
		}

		for _, p := range resp.Content {
			t.merge(out, sellerID, p)
		}

		// Durma ölçütü hasMore; dönen kayıt sayısı DEĞİL. Akış ucu dolu
		// olmayan sayfadan sonra da devam edebiliyor.
		if !resp.HasMore {
			return nil
		}
		// İmleç OLDUĞU GİBİ geri gönderiliyor: belge "opaque değer,
		// parse edilmemeli, değiştirilmemeli" diyor.
		if resp.NextCursor == "" {
			return fmt.Errorf("trendyol akış: hasMore true ama nextCursor boş; " +
				"akış ilerletilemiyor")
		}
		cursor = resp.NextCursor
	}
}

// tyAuth, Basic kimlik ve ZORUNLU User-Agent başlığını ekler. Başlıksız
// istek 403 alıyor; biçim "<satıcı kimliği> - <entegratör adı>".
func tyAuth(req *http.Request, creds map[string]string, supplierID string) error {
	apiKey, err := requiredCred(creds, "api_key", "API Key")
	if err != nil {
		return err
	}
	apiSecret, err := requiredCred(creds, "api_secret", "API Secret")
	if err != nil {
		return err
	}
	req.SetBasicAuth(apiKey, apiSecret)

	integrator := creds["integrator_name"]
	if integrator == "" {
		integrator = "SelfIntegration"
	}
	req.Header.Set("User-Agent", supplierID+" - "+integrator)
	req.Header.Set("Accept", "application/json")
	return nil
}

// merge, Trendyol paketini bizim modelimize çevirir ve haritaya ekler.
// İki çağrı aynı paketi getirebiliyor; sipariş numarası + paket numarası
// ikilisi tekilleştiriyor.
func (t *Trendyol) merge(out map[string]*domain.Order, sellerID string, p tyPackage) {
	// ÖDEMESİ ONAYLANMAMIŞ SİPARİŞ ALINMIYOR.
	//
	// Trendyol'un belgesi açık: "Awaiting, Verified — müşterinin siparişi
	// oluşturduktan sonra ödeme onayından bekleyen siparişler. Bu
	// statüdeki siparişler 'Created' statüsüne geçene kadar herhangi bir
	// işlem yapmamanız gerekmektedir."
	//
	// Alınırsa panelde Yeni sekmesinde işlem yapılabilir bir satır olarak
	// duruyor ve kullanıcı ödemesi tamamlanmamış siparişi paketliyor.
	// Üstelik Trendyol bu aşamada paket numarası, kargo kodu ve taşıyıcı
	// adı göndermiyor; satır "0 / 0 / ***" diye görünüyor.
	//
	// Statü filtreli çağrı bunları zaten istemiyor; buraya teslimat
	// noktası için atılan STATÜSÜZ çağrıdan giriyorlar. Süzgeç bu yüzden
	// sorguda değil burada.
	//
	// Ödeme onaylanınca Trendyol durumu "Created" yapıyor ve sipariş
	// normal yoldan geliyor; kayıp yok.
	if p.Status == "Awaiting" || p.Status == "Verified" {
		return
	}

	status, ok := tyStatus(p.Status)
	if !ok {
		status = domain.StatusNew // tanımadığımız durum: ham hâli yine saklanıyor
	}

	o, exists := out[p.OrderNumber]
	if !exists {
		var err error
		o, err = domain.NewOrder(
			domain.OrderID(newID()), sellerID, domain.ChannelMarketplace,
			domain.Trendyol, p.OrderNumber,
			domain.Customer{
				FullName: customerName(p),
				City:     p.ShipmentAddress.City,
				District: p.ShipmentAddress.District,
				Address:  p.ShipmentAddress.FullAddress,
			},
			epochMillisLocal(p.OrderDate), // GMT+3
		)
		if err != nil {
			return // geçersiz sipariş atlanıyor; tur devam ediyor
		}
		out[p.OrderNumber] = o
	}

	// İş modeli ve ülke kodu HER paket için yeniden yazılıyor, yalnız
	// sipariş kurulurken değil: aynı sipariş iki çağrıdan gelebiliyor ve
	// bayrağı taşıyan yanıt ikincisi olabilir. SetFulfillment boş değeri
	// yok sayıyor, yani yazılı bilgi silinmiyor.
	o.SetFulfillment(tyModel(p), p.CountryCode)

	pkgID := itoa(p.ShipmentPackageID)
	if pkgID == "0" {
		pkgID = itoa(p.ID)
	}
	for _, existing := range o.Packages() {
		if existing.MarketplacePackageID() == pkgID {
			return // ikinci çağrıdan gelen aynı paket
		}
	}

	lines := make([]domain.OrderLine, 0, len(p.Lines))
	for _, l := range p.Lines {
		line, err := domain.NewOrderLine(
			itoa(l.ID), l.ProductName, l.Barcode, l.MerchantSKU,
			l.Quantity, toMinorUnits(l.Price), l.CurrencyCode, l.ProductImage)
		if err != nil {
			continue
		}
		lines = append(lines, line)
	}
	if len(lines) == 0 {
		return
	}

	pkg, err := domain.NewPackage(domain.PackageID(newID()), o.ID(), status, lines)
	if err != nil {
		return
	}
	pkg.AssignCargo(pkgID, itoa(p.CargoTrackingNumber), p.CargoProviderName,
		itoa(p.CargoTrackingNumber))
	pkg.SyncFromMarketplace(p.Status, status, false) // Trendyol BAĞIMSIZ

	// TERMİN SÜRESİ: "kargoya vermem gereken son an".
	//
	// agreedDeliveryDate bu; estimatedDeliveryEndDate ise MÜŞTERİYE
	// TESLİM tahmininin üst sınırı — bambaşka bir şey. Eskiden ikincisi
	// yazılıyordu ve panel satıcıya olduğundan çok daha uzun süre
	// gösteriyordu: canlı veride Hepsiburada'nın termin farkı ortalama 1
	// gün çıkarken Trendyol'unki 2,6 gün (en çok 6 gün) çıkıyordu.
	// Termin aşılınca Trendyol ceza kesiyor; yanlış tarih doğrudan para
	// kaybı.
	//
	// agreedDeliveryDate gelmezse teslim tahmini yedek olarak yazılıyor:
	// yanlış bir süre, hiç süre göstermemekten iyi.
	switch {
	case p.AgreedDeliveryDate > 0:
		pkg.SetDispatchDeadline(epochMillisLocal(p.AgreedDeliveryDate))
	case p.EstimatedDeliveryEnd > 0:
		pkg.SetDispatchDeadline(epochMillisLocal(p.EstimatedDeliveryEnd))
	}
	_ = o.AddPackage(pkg)
}

func customerName(p tyPackage) string {
	if p.ShipmentAddress.FullName != "" {
		return p.ShipmentAddress.FullName
	}
	return p.CustomerFirstName + " " + p.CustomerLastName
}

var _ application.OrderFetcher = (*Trendyol)(nil)

// --- İade talepleri ---

// Trendyol iade çekme sınırları.
const (
	// tyClaimPageSize, sayfa başına istenen kayıt.
	tyClaimPageSize = 200

	// tyClaimMaxPages, sonsuz döngü koruması.
	tyClaimMaxPages = 500

	// tyClaimResponseWindow, iade talebine cevap verilmezse Trendyol'un
	// talebi kendiliğinden kabul ettiği süre.
	//
	// Belge: "48 saat boyunca aksiyon alınmayan iadeler otomatik kabul
	// edilir (autoAccepted alanı)."
	//
	// Uç bu süreyi bir alan olarak VERMİYOR; talebin tarihinden
	// hesaplanıyor. Sayacın hangi andan başladığı (talep açılışı mı,
	// pakete ulaşma mı) belgede yazmıyor; canlı doğrulamada ölçülecek.
	tyClaimResponseWindow = 48 * time.Hour

	// tyClaimTimezoneMargin, iade penceresinin iki ucundan da genişletildiği
	// pay. Sorgu parametrelerinin saat dilimi belgede yazmadığı için
	// GMT ile GMT+3 arasındaki farkı örtüyor.
	tyClaimTimezoneMargin = 3 * time.Hour
)

// tyClaimResponse, iade çekme ucunun yanıtı. Sayfalama alanları sipariş
// ucuyla aynı adlarda.
type tyClaimResponse struct {
	TotalElements int       `json:"totalElements"`
	TotalPages    int       `json:"totalPages"`
	Page          int       `json:"page"`
	Size          int       `json:"size"`
	Content       []tyClaim `json:"content"`
}

// tyClaim, tek bir iade talebi.
//
// AYRI TİP: iade paketin gövdesi değil, kendi kaydı. Ortak alan yalnız
// sipariş numarası ve paket kimliği.
type tyClaim struct {
	ClaimID     string `json:"claimId"`
	OrderNumber string `json:"orderNumber"`
	// OrderShipmentPackageID, iadenin bağlı olduğu ASIL sipariş paketi.
	// Eşleme bunun üzerinden yapılıyor; sipariş numarası ikinci dayanak.
	OrderShipmentPackageID int64 `json:"orderShipmentPackageId"`
	// ClaimDate GMT epoch milisaniye. Belge: "claimDate GMT formatındadır;
	// satıcı paneli ile eşlemek için GMT+3 olarak işlem yapılmalıdır."
	ClaimDate int64         `json:"claimDate"`
	Items     []tyClaimItem `json:"items"`
}

type tyClaimItem struct {
	ClaimItems []tyClaimLine `json:"claimItems"`
}

type tyClaimLine struct {
	ClaimItemStatus tyClaimStatus `json:"claimItemStatus"`
	AutoAccepted    bool          `json:"autoAccepted"`
	Resolved        bool          `json:"resolved"`
}

type tyClaimStatus struct {
	Name string `json:"name"`
}

// status, talebin ham statüsünü verir. Bir talepte birden çok kalem
// olabiliyor; ilk okunabilen statü alınıyor çünkü panelde satır paket
// başına, kalem başına değil.
func (c tyClaim) status() string {
	for _, it := range c.Items {
		for _, l := range it.ClaimItems {
			if l.ClaimItemStatus.Name != "" {
				return l.ClaimItemStatus.Name
			}
		}
	}
	return ""
}

// awaitingAction, talebin hâlâ satıcının aksiyonunu bekleyip beklemediği.
// Yalnız bekleyen talebin cevap süresi anlamlı.
func (c tyClaim) awaitingAction() bool {
	return c.status() == tyClaimWaiting
}

// Trendyol iade statüleri.
const (
	tyClaimCreated  = "Created"
	tyClaimWaiting  = "WaitingInAction"
	tyClaimAccepted = "Accepted"
	tyClaimRejected = "Rejected"
)

// tyClaimStatusMap, iade talebinin statüsünü bizim duruma çevirir.
//
// NİÇİN Created DE İADE: müşteri iade butonuna bastığı an bu statü
// doğuyor ve sipariş artık satıcının elinde değil. Beklenirse panelde
// Teslim sekmesinde duran bir sipariş aslında iade sürecinde olur;
// kullanıcı yanlış bilgiyle çalışır.
//
// Rejected İADE KALIYOR, teslime geri DÖNMÜYOR: reddedilen talep
// Trendyol'da itiraza açık ve paket çoğu zaman satıcıya ulaşmış oluyor.
// Üstelik bizim geçiş kuralımızda iade son durum — geri dönüş zaten yok.
func tyClaimStatusMap(raw string) (domain.LocalStatus, bool) {
	switch raw {
	case tyClaimCreated, tyClaimWaiting, tyClaimAccepted, tyClaimRejected,
		"WaitingFraudCheck", "Unresolved", "InAnalysis":
		return domain.StatusReturned, true
	case "Cancelled":
		// İade talebinin kendisi iptal edildi: sipariş iade sürecinden
		// çıktı. Paketin durumuna dokunulmuyor.
		return "", false
	}
	return "", false
}

// FetchClaims, Trendyol'dan verilen aralıktaki iade taleplerini çeker.
//
// Pencere dilimlenmiyor: iade ucu startDate/endDate için paket ucundaki
// 2 haftalık sınırı belgede taşımıyor ve iade hacmi sipariş hacminin
// yanında küçük. Sayfa döngüsü yine de var — tek sayfaya güvenmek
// Pazarama'da 200 siparişi kaybettiren hatanın aynısı olurdu.
func (t *Trendyol) FetchClaims(
	ctx context.Context, sellerID string, creds map[string]string,
	w application.SyncWindow,
) ([]application.PackageStatusReport, error) {
	supplierID, err := requiredCred(creds, "supplier_id", "Satıcı ID")
	if err != nil {
		return nil, err
	}

	var out []application.PackageStatusReport
	received := 0

	for page := 0; ; page++ {
		if page >= tyClaimMaxPages {
			return out, fmt.Errorf("trendyol iade: sayfa tavanı (%d) aşıldı; "+
				"talep kalmış olabilir", tyClaimMaxPages)
		}

		q := url.Values{
			"size": {strconv.Itoa(tyClaimPageSize)},
			"page": {strconv.Itoa(page)},
		}
		// Belge: startDate/endDate iade paketinin lastModifiedDate
		// tarihine göre çalışıyor.
		//
		// SAAT DİLİMİ BELİRSİZ, PENCERE GENİŞLETİLİYOR. Trendyol'un genel
		// kuralı tarih parametrelerinin GMT+3 olması; ama bu ucun kendi
		// alanı claimDate için belge açıkça "GMT" diyor. Parametrelerin
		// hangi kurala uyduğu yazılı değil.
		//
		// Yanlış tahmin 3 saatlik bir kayma demek ve 5 dakikalık çakışma
		// payı onu kapatmaz — sınırdaki talepler kaybolur. Pencerenin başı
		// bu yüzden 3 saat geriye çekiliyor: iki yorumdan hangisi doğru
		// olursa olsun aralık kapsanıyor. Fazla çekmek zararsız
		// (ADR-0019); eksik çekmek sessiz kayıp.
		if !w.Since.IsZero() {
			start := w.Since.Add(-tyClaimTimezoneMargin)
			q.Set("startDate", strconv.FormatInt(toEpochMillisLocal(start), 10))
		}
		if !w.Until.IsZero() {
			end := w.Until.Add(tyClaimTimezoneMargin)
			q.Set("endDate", strconv.FormatInt(toEpochMillisLocal(end), 10))
		}

		u := fmt.Sprintf("%s/integration/order/sellers/%s/claims?%s",
			t.baseURL, supplierID, q.Encode())
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			return out, err
		}
		if err := tyAuth(req, creds, supplierID); err != nil {
			return out, err
		}

		var resp tyClaimResponse
		if err := request(ctx, t.client, key(domain.Trendyol, sellerID), req, &resp); err != nil {
			return out, err
		}

		received += len(resp.Content)
		for _, c := range resp.Content {
			if r, ok := t.claimReport(c); ok {
				out = append(out, r)
			}
		}

		if len(resp.Content) < tyClaimPageSize {
			break
		}
	}

	// SESSİZ ALAN ADI UYUŞMAZLIĞINA KARŞI: kayıt geldi ama hiçbiri
	// okunamadıysa yanıt şekli beklediğimizden farklı demektir.
	if received > 0 && len(out) == 0 {
		return out, fmt.Errorf(
			"trendyol iade: %d talep döndü ama hiçbiri okunamadı; "+
				"yanıt alan adları değişmiş olabilir", received)
	}
	return out, nil
}

// claimReport, iade talebini durum bildirimine çevirir.
func (t *Trendyol) claimReport(c tyClaim) (application.PackageStatusReport, bool) {
	raw := c.status()
	target, ok := tyClaimStatusMap(raw)
	if !ok {
		return application.PackageStatusReport{}, false
	}
	if c.OrderShipmentPackageID == 0 && c.OrderNumber == "" {
		return application.PackageStatusReport{}, false // eşlenecek bir şey yok
	}

	r := application.PackageStatusReport{
		MarketplaceOrderNo:   c.OrderNumber,
		MarketplacePackageID: itoa(c.OrderShipmentPackageID),
		ChannelStatus:        raw,
		Target:               target,
		// İade talebi YENİ KAYIT DOĞURMUYOR: talep paketin kalemlerini
		// taşımıyor ve bizde olmayan bir sipariş için kalemsiz iade satırı
		// açmanın faydası yok.
		CreateIfMissing: false,
	}

	// Cevap süresi yalnız satıcının aksiyonunu bekleyen talepte anlamlı.
	// Karar verilmiş talebin sayacı işlemiyor.
	if c.awaitingAction() && c.ClaimDate > 0 {
		r.ClaimDeadline = epochMillisUTC(c.ClaimDate).Add(tyClaimResponseWindow)
	}
	return r, true
}

var _ application.ClaimFetcher = (*Trendyol)(nil)

// --- Taşıyıcı değiştirme ---

// tyCarrierCooldown, aynı paket için iki değişiklik arasındaki bekleme.
//
// Belge: "This operation can only be done once in 5 minutes for a
// package." Üst üste denenirse 409 RTE003 dönüyor.
const tyCarrierCooldown = 5 * time.Minute

// tyCarriers, changeCargoProvider'ın kabul ettiği kodlar.
//
// NİÇİN SABİT LİSTE: Trendyol, Hepsiburada'nın aksine "bu pakete hangi
// firmalar olur" diyen bir uç sunmuyor. Ürün tarafındaki genel arama ucu
// (/integration/product/lookup/cargo-providers) var ama Trendyol Express'i
// çoğu hesapta döndürmüyor ve pakete özel değil.
//
// Seçimin kabul edilip edilmeyeceği ancak değiştirme denendiğinde belli
// oluyor; kabul edilmeyen seçim 409 ile dönüyor ve kullanıcıya red mesajı
// gösteriliyor.
//
// Sıra kasıtlı: Trendyol Express başta, kullanıcı en çok onu arıyor.
func tyCarriers() []application.CargoCarrier {
	return []application.CargoCarrier{
		{Code: "TEXMP", Name: "Trendyol Express"},
		{Code: "YKMP", Name: "Yurtiçi Kargo"},
		{Code: "ARASMP", Name: "Aras Kargo"},
		{Code: "SURATMP", Name: "Sürat Kargo"},
		{Code: "HOROZMP", Name: "Horoz Lojistik"},
		{Code: "PTTMP", Name: "PTT Kargo"},
		{Code: "CEVAMP", Name: "Ceva Lojistik"},
		{Code: "UPSMP", Name: "UPS"},
		{Code: "KOLAYGELSINMP", Name: "Kolay Gelsin"},
		{Code: "DHLECOMMP", Name: "DHL eCommerce"},
	}
}

// AvailableCarriers, paket için seçilebilecek taşıyıcıları verir.
//
// Pazaryerine istek ATILMIYOR: Trendyol pakete özel liste sunmuyor.
// Paketin şu anki taşıyıcısı listede işaretleniyor ki kullanıcı aynı
// firmayı yeniden seçip boşuna soğuma süresi harcamasın.
func (t *Trendyol) AvailableCarriers(
	_ context.Context, _ map[string]string,
	_ *domain.Order, p *domain.Package,
) ([]application.CargoCarrier, error) {
	current := strings.TrimSpace(p.CargoCarrier())
	out := tyCarriers()
	for i := range out {
		if tySameCarrier(out[i].Name, current) {
			out[i].Current = true
		}
	}
	return out, nil
}

// tySameCarrier, paketteki taşıyıcı adının listedeki firmayla aynı olup
// olmadığını söyler.
//
// Niçin tam eşleşme değil: Trendyol çekme yanıtında "Sürat Kargo
// Marketplace", "Trendyol Express Marketplace" gibi son ekli adlar
// döndürüyor. Tam eşleşme arayınca hiçbir firma mevcut işaretlenmiyordu.
func tySameCarrier(listed, assigned string) bool {
	if assigned == "" {
		return false
	}
	l := strings.ToLower(listed)
	p := strings.ToLower(assigned)
	return strings.Contains(p, l) || strings.Contains(l, p)
}

// ChangeCarrier, paketin taşıyıcısını değiştirir.
func (t *Trendyol) ChangeCarrier(
	ctx context.Context, creds map[string]string,
	o *domain.Order, p *domain.Package, carrier application.CargoCarrier,
) error {
	supplierID, err := requiredCred(creds, "supplier_id", "Satıcı ID")
	if err != nil {
		return err
	}
	pkgID := strings.TrimSpace(p.MarketplacePackageID())
	if pkgID == "" {
		return apperr.Invalid("cargo.package_id_required",
			"paketin Trendyol paket numarası yok")
	}
	if strings.TrimSpace(carrier.Code) == "" {
		return apperr.Invalid("cargo.carrier_required", "kargo firması seçilmedi")
	}

	u := fmt.Sprintf("%s/integration/order/sellers/%s/shipment-packages/%s/cargo-providers",
		t.baseURL, supplierID, pkgID)
	req, err := jsonRequest(ctx, http.MethodPut, u,
		map[string]string{"cargoProvider": carrier.Code})
	if err != nil {
		return err
	}
	if err := tyAuth(req, creds, supplierID); err != nil {
		return err
	}

	if err := requestWithStatus(ctx, t.client, key(domain.Trendyol, o.SellerID()),
		req, tyCarrierTooSoon); err != nil {
		return carrierChangeError(err, "Trendyol", tyCarrierCooldown)
	}
	return nil
}

// tyCarrierTooSoon, gövdedeki hata kodunun SOĞUMA SÜRESİ anlamına gelip
// gelmediğini söyler.
//
// Trendyol soğuma süresini 429 ile değil, 409 + RTE003 ile bildiriyor.
// Durum koduna bakmak yetmiyor; diğer 409'lar "bu firma kabul edilmedi"
// demek ve kullanıcı başka firma seçmeli.
func tyCarrierTooSoon(body string) bool {
	return strings.Contains(body, "RTE003")
}

var _ application.CargoCarrierChanger = (*Trendyol)(nil)

// ROL:     DRIVEN ADAPTER
//          Hepsiburada sipariş çekme ve hazırlık bildirimi. Kargo kodu ancak
//          paketleme sonrası oluştuğu için hazırlık BİLDİRİLMEK ZORUNDA; bu
//          yüzden lokal durum Hepsiburada'ya BAĞLI.
// KALIP:   Strategy (GoF, davranışsal)

package marketplace

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"fullentegre/modules/order/internal/application"
	"fullentegre/modules/order/internal/domain"
	"fullentegre/pkg/apperr"
)

// Hepsiburada, Hepsiburada sipariş adapter'ı.
//
// YAPI FARKI — iki ayrı kavram, iki ayrı uç:
//
//	/orders/merchantid/{m}    kalem bazli, statu Open = PAKETLENEBILIR
//	/packages/merchantid/{m}  paket bazli, statu Open = GONDERIME HAZIR
//
// "Open" kelimesi iki uçta zıt anlama geliyor. Paket ancak paketleme
// işleminden SONRA doğuyor; o ana kadar ortada yalnız kalemler var. Bu
// yüzden kalem ucundan gelen siparişler için paket numarasız bir Package
// kuruluyor ve numara hazırlık sonrası dolduruluyor.
type Hepsiburada struct {
	client  doer
	baseURL string
}

func NewHepsiburada(c doer) *Hepsiburada {
	return &Hepsiburada{client: c, baseURL: "https://oms-external.hepsiburada.com"}
}

func (h *Hepsiburada) SetBaseURL(u string) { h.baseURL = u }

func (h *Hepsiburada) Capabilities() application.Capabilities {
	return application.Capabilities{
		Marketplace: domain.Hepsiburada,

		// Kargo kodu paketleme öncesi YOK. Etiket basabilmek için önce
		// Hepsiburada'ya "paketlendi" demek gerekiyor.
		PreparePushes: true,

		UnpackSupported:      true,
		UnpackPushes:         true,
		UnpackLosesCargoCode: true,

		// Paketleme isteği gidince Hepsiburada paketi "Packaged" yapıyor,
		// bozma isteği gidince "Unpacked". Zaten paketlenmiş bir pakete
		// yeniden paketleme isteği gönderilmiyor.
		PreparedChannelStatus:   hbPackaged,
		AlreadyPreparedStatuses: []string{hbPackaged, "ReadyToShip"},
		UnpackedChannelStatus:   hbUnpacked,
		CargoCodeAtNew:          false,
		SplitSupported:          true,

		// Açık uçlar limit+offset ile BAŞTAN SONA geziliyor; tarih
		// penceresi yok, yani liste eksiksiz. Kayıp tespiti bu yüzden
		// yalnız burada güvenli.
		FullOpenListing: true,

		// Taşıyıcı değiştirme: paketlenecek ve gönderime hazır
		// durumlarda mümkün. Paket numarası ve barkod DEĞİŞMİYOR
		// (belge kuralı).
		CarrierChangeSupported: true,
		CarrierChangeStatuses: []domain.LocalStatus{
			domain.StatusNew, domain.StatusReadyToShip,
		},

		// Hepsiburada 24 saatlik dilimlerle geriye inilebiliyor.
		MaxHistory: hbMaxHistory,

		// Ham durumun Türkçe karşılığı; masaüstü bunu gösteriyor.
		StatusLabels: map[string]string{
			"Open":                "Paketlenecek",
			"Packaged":            "Gönderime Hazır",
			"ReadyToShip":         "Gönderime Hazır",
			"Unpacked":            "Paketi Bozuldu",
			"UnDelivered":         "Teslim Edilemedi",
			"InTransit":           "Kargoda",
			"Shipped":             "Kargoda",
			"Delivered":           "Teslim Edildi",
			"CancelledByMerchant": "Satıcı İptali",
			"CancelledByCustomer": "Müşteri İptali",
			"CancelledBySap":      "Hepsiburada İptali",
			"Cancelled":           "İptal",
			"ClaimCreated":        "İade Talebi",
			"Returned":            "İade",
		},
	}
}

// hbStatus, Hepsiburada'nın durum adını bizimkine çevirir.
// hbPackaged, /packages ucundan gelen paketin durum adı.
//
// Eskiden burada "uç bir durum alanı taşımıyor" yazıyordu. YANLIŞTI: uç
// `"status":"Open"` döndürüyor (canlıda ölçüldü). Ama sonuç değişmiyor,
// çünkü o "Open" bizim "Open"ımız değil:
//
//	Open (orders)              -> siparis yeni, PAKETLENMEMIS
//	Open / Packaged (packages) -> paketlenmis, GONDERIME HAZIR
//
// Belge bunu açıkça yazıyor (paketleme.md 5. bölüm): "Paketlerin Open
// statüsü vardır; Open statüsündeki paket gönderime hazır anlamına gelir."
//
// Bu yüzden ham ad yanıttan değil TABLODAN geliyor. Yanıttaki "Open"
// olduğu gibi yazılsa panel onu "Paketlenecek" diye gösterir ve
// pazaryerinin söylediği bilgi kaybolur. Ayrıntı hbPackage.Status'ta.
const hbPackaged = "Packaged"

// hbMinWindow, açık uçlara gönderilen en küçük timespan.
//
// Niçin var: SyncWindow.Since sıfır ya da "şimdi"ye çok yakın olabilir (ilk
// bağlantı, bozuk imleç). O durumda timespan=0 ya da 1 gidip liste neredeyse
// boş döner ve kayıp tespiti yine yanlış çalışır. 24 saat ucun kendi
// varsayılanı; altına inmek daraltma olur.
const hbMinWindow = 24 * time.Hour

// hbTimespan, açık uçlara gönderilecek timespan değerini SAAT olarak verir.
//
// HANGİ ARALIK sorusu application'ın: w.Since en eski açık siparişten türüyor
// (ADR-0023). O ARALIĞI NASIL İSTERİM sorusu adapter'ın: "timespan" ve saat
// birimi Hepsiburada'ya özgü, bu yüzden burada kalıyor (ADR-0006).
//
// Yukarı yuvarlanıyor: aşağı yuvarlamak pencerenin başındaki siparişi
// dışarıda bırakırdı. Fazla istemenin bedeli yok, tekrar çekmek çoğaltmıyor
// (ADR-0019).
func hbTimespan(w application.SyncWindow, now time.Time) int {
	window := hbMaxHistory
	if !w.Since.IsZero() && w.Since.Before(now) {
		window = now.Sub(w.Since)
	}
	if window < hbMinWindow {
		window = hbMinWindow
	}
	if window > hbMaxHistory {
		window = hbMaxHistory
	}
	hours := int(window / time.Hour)
	if window%time.Hour != 0 {
		hours++
	}
	return hours
}

// hbUnpacked, Hepsiburada paketlemeyi GERİ ALDIĞINI bu adla söylüyor. Tek
// "paketleme bozuldu" sinyali bu; "Open" yalnız "henüz paketlenmedi"dir.
const hbUnpacked = "Unpacked"

func hbStatus(raw string) (domain.LocalStatus, bool) {
	switch raw {
	case "Open", "Packaged", "ReadyToShip":
		return domain.StatusNew, true
	case "Unpacked":
		// BURASI KRİTİK. Hepsiburada'da paket bozulunca kalemler tekrar
		// "Ödemesi Tamamlanmış Siparişler" ucunda listelenmeye başlıyor —
		// yani sipariş CANLI, yeniden hazırlanmayı bekliyor.
		//
		// Trendyol ve N11'de aynı ad ÖLÜ paketi anlatıyor. Ortak bir
		// canonical set bu kararı süremez; bu yüzden açık/kapalı adapter'a
		// ait.
		return domain.StatusNew, true
	case "InTransit", "Shipped":
		return domain.StatusInTransit, true
	case "Delivered":
		return domain.StatusDelivered, true
	case "CancelledByMerchant", "CancelledByCustomer", "Cancelled":
		return domain.StatusCancelled, true
	case "ClaimCreated", "Returned", "UnDelivered":
		// UnDelivered BURADA İADE, Trendyol'da DEĞİL. Aynı kelime iki
		// pazaryerinde başka şey anlatıyor:
		//
		//	Hepsiburada  /undelivered KAPALI bir uç; belge onu /shipped ve
		//	             /delivered ile aynı grupta sayıyor. Paket teslim
		//	             edilemedi ve satıcıya dönüyor.
		//	Trendyol     UnDelivered teslim DENEMESİ başarısız; paket hâlâ
		//	             kargo ağında, iade ancak Returned ile tamamlanıyor.
		//
		// İki eşlemeyi "tutarlılık" adına birbirine benzetmek ikisinden
		// birini bozuyor. Karar adapter'a ait — yukarıdaki Unpacked notu
		// aynı sebeple yazıldı.
		return domain.StatusReturned, true
	case "CancelledBySap":
		// Hepsiburada'nın iç sistemi iptal etti; satıcı ya da müşteri kararı
		// değil. Lokal duruma dokunulmuyor, ham değer geçiriliyor.
		return "", false
	}
	return "", false
}

// --- /orders (kalem bazlı) yanıt şekli ---

type hbOrdersResponse struct {
	Items []hbOrderItem `json:"items"`
}

// ALAN ADLARI İKİ UÇTA FARKLI. Aynı kavramın adı /orders ile /packages
// arasında değişiyor: ürün adı burada "name", pakette "productName"; satıcı
// stok kodu burada "merchantSKU" (büyük harfli), pakette "merchantSku". Tek
// ortak tip kullanmak kalemleri sessizce boş bırakıyor — iki ayrı tip var.
type hbOrderItem struct {
	ID              string    `json:"id"`
	OrderNumber     string    `json:"orderNumber"`
	OrderDate       string    `json:"orderDate"` // SAAT DİLİMSİZ ISO
	DueDate         string    `json:"dueDate"`
	Status          string    `json:"status"`
	Quantity        int       `json:"quantity"`
	UnitPrice       hbMoney   `json:"unitPrice"`
	MerchantSKU     string    `json:"merchantSKU"` // satıcı stok kodu
	HBSKU           string    `json:"sku"`         // Hepsiburada stok kodu
	Name            string    `json:"name"`        // ürün adı
	CustomerName    string    `json:"customerName"`
	ShippingAddress hbAddress `json:"shippingAddress"`
	// CargoCompanyModel, siparişe tanımlı kargo firması.
	//
	// PAKETLENMEDEN ÖNCE DE DOLU: Hepsiburada kargo firmasını sipariş
	// düşer düşmez belirliyor, kargo KODU ise ancak paketlenince
	// oluşuyor. İkisi ayrı şey; firma okunmazsa panelde "henüz
	// atanmamış" görünüyordu ve kargo değiştirme kutusu boş açılıyordu.
	//
	// ShortName değiştirme ucunun kabul ettiği kod.
	CargoCompanyModel hbCargoCompany `json:"cargoCompanyModel"`
	// CargoCompany, listeye tanımlı firmanın düz adı. Model gelmezse
	// yedek.
	CargoCompany string `json:"cargoCompany"`
}

type hbMoney struct {
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
}

type hbAddress struct {
	City     string `json:"city"`
	Town     string `json:"town"`
	District string `json:"district"`
	Address  string `json:"address"`
}

// --- /packages (paket bazlı) yanıt şekli ---

// hbPackage, /packages ucundan gelen paket.
//
// İKİ FARK: adres iç içe bir nesne değil, düz alanlar hâlinde geliyor; ve
// pakette SİPARİŞ NUMARASI YOK — numara kalemlerin üzerinde taşınıyor.
type hbPackage struct {
	ID            string `json:"id"`
	PackageNumber string `json:"packageNumber"`
	OrderDate     string `json:"orderDate"`
	DueDate       string `json:"dueDate"`
	Barcode       string `json:"barcode"` // kargo barkod numarası
	CargoCompany  string `json:"cargoCompany"`
	CustomerName  string `json:"customerName"`

	// Status, yanıtta DURAN ama BİLEREK KULLANILMAYAN alan.
	//
	// Canlıda ölçüldü: /packages ucu `"status":"Open"` döndürüyor. Buna
	// rağmen channel_status'a endpoint.raw ("Packaged") yazılıyor, çünkü ham
	// değer tek başına yanlış okunuyor:
	//
	//	Open (orders)             -> siparis yeni, PAKETLENMEMIS
	//	Open / Packaged (packages) -> paketlenmis, GONDERIME HAZIR
	//
	// Kaynak: docs/04-api/.../hepsiburada/siparis_entegrasyonu/
	// uygulama_notlari.md "Statü değerleri" tablosu ve paketleme.md
	// 5. bölüm ("Paketlerin Open statüsü vardır; Open statüsündeki paket
	// gönderime hazır anlamına gelir").
	//
	// Yani kelimenin anlamını ÇAĞRILAN UÇ belirliyor. Yanıttaki adı
	// olduğu gibi yazmak paneli bozuyor: "Gönderime Hazır" olan paket
	// "Paketlenecek" görünüyor ve pazaryerinin söylediği bilgi kayboluyor.
	//
	// Alan burada DURUYOR çünkü varlığı ölçülmüş bir olgu; eskiden
	// "bu uç durum alanı taşımıyor" yazıyordu ve yanlıştı. İleride
	// Unpacked gibi ucun adından çıkarılamayan bir değer gelirse
	// kullanılacak yer burası.
	Status string `json:"status"`

	ShippingCity          string `json:"shippingCity"`
	ShippingTown          string `json:"shippingTown"`
	ShippingDistrict      string `json:"shippingDistrict"`
	ShippingAddressDetail string `json:"shippingAddressDetail"`

	Items []hbPackageItem `json:"items"`
}

// hbPackageList, paket uçlarının yanıtı.
//
// İKİ ŞEKİL VAR, canlıda ölçüldü:
//
//	/packages                  ->  duz dizi:   [ {...}, {...} ]
//	/shipped /delivered        ->  zarf:       { "items": [...], "limit": 10,
//	/undelivered                              "offset": 0, "pageCount": 3,
//	                                          "totalCount": 25 }
//
// Belge bu üç ucun yanıt şeklini yazmıyor. Tek şekil varsaymak bütün turu
// "cannot unmarshal object into []hbPackage" ile düşürüyordu — Hepsiburada
// hiç sipariş vermiyor hâline geliyordu, kargoda sekmesi değil.
//
// İkisini birden karşılamak için kendi çözümleyicisi var; tahmin edilen
// alan adı yok, yalnız ölçülen "items".
type hbPackageList struct {
	Items []hbPackage
	// TotalCount, zarf geldiğinde dolu. Sayfalama döngüsü dönen kayıt
	// sayısına bakıyor, buna değil — ama sağlama için taşınıyor.
	TotalCount int
	// Enveloped, yanıtın sarılmış gelip gelmediği.
	Enveloped bool
	// Raw, kayıtların çözümlenmemiş hâli. Alan adı uyuşmazlığı
	// yakalandığında şeklin SÖYLENEBİLMESİ için saklanıyor; tahmin
	// etmeye gerek bırakmıyor.
	Raw []json.RawMessage
}

func (l *hbPackageList) UnmarshalJSON(b []byte) error {
	// Düz dizi: /packages ucunun şekli.
	var arr []json.RawMessage
	if err := json.Unmarshal(b, &arr); err == nil {
		l.Raw, l.Enveloped = arr, false
		l.TotalCount = len(arr)
		return l.decode()
	}

	// Zarf: kapalı durum uçlarının şekli.
	var envelope struct {
		Items      []json.RawMessage `json:"items"`
		TotalCount int               `json:"totalCount"`
	}
	if err := json.Unmarshal(b, &envelope); err != nil {
		return err
	}
	l.Raw, l.TotalCount, l.Enveloped = envelope.Items, envelope.TotalCount, true
	return l.decode()
}

func (l *hbPackageList) decode() error {
	l.Items = make([]hbPackage, 0, len(l.Raw))
	for _, raw := range l.Raw {
		var p hbPackage
		if err := json.Unmarshal(raw, &p); err != nil {
			return err
		}
		l.Items = append(l.Items, p)
	}
	return nil
}

// Shape, ilk kaydın ALAN ADLARINI verir; kalem dizisi varsa onun da.
//
// Niçin yalnız adlar: değerler müşteri adı, adres, telefon taşıyor ve
// log'a yazılmaz. Adlar ise tam olarak eksik olan bilgi.
func (l *hbPackageList) Shape() string {
	if len(l.Raw) == 0 {
		return ""
	}
	var first map[string]json.RawMessage
	if err := json.Unmarshal(l.Raw[0], &first); err != nil {
		return ""
	}

	names := make([]string, 0, len(first))
	for k := range first {
		names = append(names, k)
	}
	sort.Strings(names)
	out := " (kayıt alanları: " + strings.Join(names, ", ") + ")"

	// Kalem dizisi hangi adın altındaysa onun alanları da yazılıyor:
	// sipariş numarası kalemin üzerinde taşınıyor ve eksik olan genelde o.
	for _, name := range names {
		var items []map[string]json.RawMessage
		if err := json.Unmarshal(first[name], &items); err != nil || len(items) == 0 {
			continue
		}
		itemNames := make([]string, 0, len(items[0]))
		for k := range items[0] {
			itemNames = append(itemNames, k)
		}
		sort.Strings(itemNames)
		out += " (" + name + " alanları: " + strings.Join(itemNames, ", ") + ")"
		break
	}
	return out
}

// hbPackageItem, paketin içindeki kalem. Alan adları /orders ucundakinden
// farklı; ayrıntı hbOrderItem başındaki nota bakılır.
type hbPackageItem struct {
	LineItemID  string  `json:"lineItemId"`
	OrderNumber string  `json:"orderNumber"`
	ProductName string  `json:"productName"`
	MerchantSKU string  `json:"merchantSku"`
	HBSKU       string  `json:"hbSku"`
	Quantity    int     `json:"quantity"`
	Price       hbMoney `json:"price"`
}

// hbMaxHistory, pencerenin inebileceği en eski nokta.
//
// Paket uçları limit+offset ile BAŞTAN SONA geziliyor, yani tarih sınırı
// isteğin kendisinden gelmiyor. Bu değer yalnız ilk bağlantıda ne kadar
// geriye gidileceğini söylüyor.
const hbMaxHistory = 180 * 24 * time.Hour

// hbPackageEndpoint, paket listeleyen bir uç ve döndürdüğü paketlerin ANLAMI.
//
// Hepsiburada'da paketin durumu gövdede bir alan olarak gelmiyor; ÇAĞRILAN
// UÇ söylüyor. "/shipped" ucundan dönen paket kargoda, "/delivered"
// ucundan dönen teslim edilmiş. Bu yüzden durum tablonun kendisinde.
type hbPackageEndpoint struct {
	// path, /packages/merchantid/{m} sonrasına eklenen parça. Boş olan
	// ucun kendisi.
	path string
	// raw, panelde gösterilecek durum adı (StatusLabels'taki anahtar).
	//
	// Yanıttaki "status" alanına BAKILMIYOR, bilerek: aynı ham değer iki
	// uçta zıt anlama geliyor, anlamı belirleyen çağrılan uç. Ayrıntı
	// hbPackaged ve hbPackage.Status yorumlarında.
	raw string
	// target, bu ucun ima ettiği lokal durum. GEÇERSİZ bırakılırsa lokal
	// duruma dokunulmuyor, yalnız ham ad yazılıyor.
	target domain.LocalStatus
}

// hbPackageEndpoints, PAKETİN TAMAMINI döndüren uçlar.
//
// Şu an tek üye var. Tablo yine de duruyor: kapalı uçların kalemsiz
// döndüğü canlıda ölçüldü ve o ayrım hbStatusEndpoints'nda yaşıyor; ileride
// tam gövde döndüren başka bir uç eklenirse yeri burası.
var hbPackageEndpoints = []hbPackageEndpoint{
	// Gönderime hazır paketler. hedef GEÇERSİZ bırakılıyor: Hepsiburada'da
	// paketlenmiş olmak bizim "gönderime hazır" kaydımız değil; o kayıt
	// yalnız kullanıcı "Paketi Hazırla" dediğinde doğuyor.
	{path: "", raw: hbPackaged},
}

// hbStatusEndpoints, YALNIZ DURUM döndüren uçlar.
//
// CANLIDA ÖLÇÜLEN FARK: bu üç uç /packages ile aynı gövdeyi döndürmüyor.
// Dönen kayıt şu alanları taşıyor ve kalem dizisi YOK:
//
//	Id, MerchantId, OrderNumber, OrderNumbers, PackageNumber,
//	Barcode, DeliveredDate, EtgbNo, HasInvoice
//
// Yani bu uçlar "şu paket teslim edildi" diyor, "şu paket şu ürünlerden
// oluşuyor" demiyor. Buradan sipariş kurmak kalem uydurmak olurdu; bu
// yüzden bildirim üretiliyor ve var olan kayıt güncelleniyor.
//
// SIRA ÖNEMLİ: kargoya verildi önce, teslim sonra. Aynı paket iki uçtan
// dönerse ileri durum son sözü söylüyor — kararı yine NextLocalStatus
// veriyor, bu sıra değil.
//
// /undelivered İADE'ye eşleniyor: belge bu ucu kapalı statüler arasında
// sayıyor, yani paket müşteriye ulaşmadı ve satıcıya dönüyor. Trendyol'un
// aynı adlı durumu KARGODA kalıyor; sebebi hbStatus içinde yazılı.
var hbStatusEndpoints = []hbPackageEndpoint{
	{path: "/shipped", raw: "Shipped", target: domain.StatusInTransit},
	{path: "/delivered", raw: "Delivered", target: domain.StatusDelivered},
	{path: "/undelivered", raw: "UnDelivered", target: domain.StatusReturned},
}

// hbStatusRecord, durum uçlarından dönen kayıt.
//
// AYRI TİP: /packages ucunun hbPackage tipiyle ortak alanı yalnız paket
// numarası. Tek tip kullanmak 107 kaydın hiçbirinin okunamamasına yol
// açıyordu — alanlar eşleşmediği için hepsi boş çıkıyordu.
//
// Go'nun JSON çözümleyicisi alan adında büyük-küçük harf ayırmıyor; uç
// PascalCase gönderiyor, etiketler camelCase yazılı ve eşleşme çalışıyor.
type hbStatusRecord struct {
	PackageNumber string `json:"packageNumber"`
	OrderNumber   string `json:"orderNumber"`
	// OrderNumbers, paket birden çok siparişin kalemlerini taşıyorsa dolu.
	// OrderNumber boş kalırsa buradaki ilk numara kullanılıyor.
	OrderNumbers []string `json:"orderNumbers"`
	Barcode      string   `json:"barcode"`
}

// hbStatusList, durum uçlarının yanıtı. Zarf ya da düz dizi gelebiliyor;
// hbPackageList ile aynı ikilik.
type hbStatusList struct {
	Items      []hbStatusRecord
	TotalCount int
}

func (l *hbStatusList) UnmarshalJSON(b []byte) error {
	var arr []hbStatusRecord
	if err := json.Unmarshal(b, &arr); err == nil {
		l.Items, l.TotalCount = arr, len(arr)
		return nil
	}
	var envelope struct {
		Items      []hbStatusRecord `json:"items"`
		TotalCount int              `json:"totalCount"`
	}
	if err := json.Unmarshal(b, &envelope); err != nil {
		return err
	}
	l.Items, l.TotalCount = envelope.Items, envelope.TotalCount
	return nil
}

// orderNo, kaydın sipariş numarasını verir.
func (k hbStatusRecord) orderNo() string {
	if k.OrderNumber != "" {
		return k.OrderNumber
	}
	if len(k.OrderNumbers) > 0 {
		return k.OrderNumbers[0]
	}
	return ""
}

// Fetch, paket uçlarını ve kalem ucunu çağırıp sipariş numarasına göre
// birleştirir.
//
// NİÇİN DÖRT PAKET UCU: Hepsiburada kargoya verilen ve teslim edilen
// paketleri /packages ucunda DÖNDÜRMÜYOR; o uç yalnız gönderime hazır
// olanları veriyor. Üç kapalı uç çağrılmadığı sürece panelin "Kargoda"
// sekmesi bütün satıcılarda boş kalıyordu.
//
// SIRA ÖNEMLİ: önce paketler, sonra kalem ucu. Kalem ucu, biz paketleme
// isteği attıktan sonra aynı kalemleri bir süre daha "paketlenmemiş" diye
// listeliyor. Paketli hâl elde olunca o kopyalar eleniyor.
func (h *Hepsiburada) Fetch(
	ctx context.Context, sellerID string, creds map[string]string,
	w application.SyncWindow,
) (application.FetchResult, error) {
	storeID, err := requiredCred(creds, "store_id", "Mağaza ID")
	if err != nil {
		return application.FetchResult{}, err
	}

	seen := map[string]*domain.Order{}
	var reports []application.PackageStatusReport

	// Hata hâlinde: eldekiler dönüyor ama imleç İLERLEMİYOR (LastSynced
	// sıfır = "var olanı koru"). Eksik tur imleci ilerletirse atlanan
	// değişiklik bir daha hiç sorulmaz.
	//
	// CoveredSince de SIFIR kalıyor: yarım tur hiçbir aralığı eksiksiz
	// sormuş sayılmaz, bu yüzden kayıp tespiti hiç çalışmamalı.
	partial := func(err error) (application.FetchResult, error) {
		return application.FetchResult{
			Orders: hbOrders(seen), Reports: reports, HasMore: true,
		}, err
	}

	for _, endpoint := range hbPackageEndpoints {
		if err := h.fetchPackages(ctx, sellerID, creds, storeID, endpoint, w, seen); err != nil {
			return partial(err)
		}
	}
	if err := h.fetchOpen(ctx, sellerID, creds, storeID, w, seen); err != nil {
		return partial(err)
	}

	// Kapalı durum uçları: kalemsiz bildirim üretiyorlar.
	for _, endpoint := range hbStatusEndpoints {
		r, err := h.fetchStatuses(ctx, sellerID, creds, storeID, endpoint)
		reports = append(reports, r...) // hata olsa bile eldekiler
		if err != nil {
			return partial(err)
		}
	}

	// Tur tamamlandı: imleç pencerenin sonuna taşınıyor.
	//
	// CoveredSince, w.Since'den DEĞİL gönderilen timespan'den geri
	// hesaplanıyor. İkisi ayrışabilir (asgari ve azami sınırlar) ve kayıp
	// tespitinin dayanması gereken şey gerçekten sorulan aralık.
	now := time.Now().UTC()
	return application.FetchResult{
		Orders:       hbOrders(seen),
		Reports:      reports,
		Cursor:       application.SyncCursor{LastSynced: w.Until, State: w.State},
		CoveredSince: now.Add(-time.Duration(hbTimespan(w, now)) * time.Hour),
	}, nil
}

// fetchStatuses, bir durum ucunu baştan sona sayfalayıp bildirim üretir.
//
// TIMESPAN GÖNDERİLMİYOR, ölçülerek karar verildi. Açık uçtan farklı olarak
// kapalı uçlar parametresiz de tam listeyi veriyor:
//
//	uc             ts yok   ts=168   ts=4320
//	/shipped            5        5         5
//	/delivered        258      258       258
//	/undelivered        0        0         0
//
// Üç değerde de aynı sayı dönüyor, yani bu uçlarda varsayılan pencere yok.
// Yine de eklenmesi gerekirse yeri burası; kural değişirse aynı ölçüm
// tekrarlanır.
func (h *Hepsiburada) fetchStatuses(
	ctx context.Context, sellerID string, creds map[string]string,
	storeID string, endpoint hbPackageEndpoint,
) ([]application.PackageStatusReport, error) {
	const pageSize = 10 // HB sınırı
	const maxPages = 1000

	var out []application.PackageStatusReport
	received := 0

	for offset, page := 0, 0; ; page++ {
		if page >= maxPages {
			return out, fmt.Errorf(
				"hepsiburada%s: sayfa tavanı (%d) aşıldı; kayıt kalmış olabilir",
				endpoint.path, maxPages)
		}

		q := url.Values{
			"limit":  {strconv.Itoa(pageSize)},
			"offset": {strconv.Itoa(offset)},
		}
		u := fmt.Sprintf("%s/packages/merchantid/%s%s?%s",
			h.baseURL, storeID, endpoint.path, q.Encode())
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			return out, err
		}
		if err := hbAuth(req, creds); err != nil {
			return out, err
		}

		var list hbStatusList
		if err := request(ctx, h.client, key(domain.Hepsiburada, sellerID), req, &list); err != nil {
			return out, err
		}

		received += len(list.Items)
		for _, k := range list.Items {
			if k.PackageNumber == "" {
				continue // eşlenecek bir şey yok
			}
			out = append(out, application.PackageStatusReport{
				MarketplaceOrderNo:   k.orderNo(),
				MarketplacePackageID: k.PackageNumber,
				ChannelStatus:        endpoint.raw,
				Target:               endpoint.target,
				CargoCode:            k.Barcode,

				// KAYIT YOKSA KURULUYOR. Bu paketler /packages ucunda
				// görünmüyor (o uç yalnız gönderime hazır olanları
				// döndürüyor) ve bizim sistemimizden geçmemiş olabilirler
				// — eski sistemde paketlenmiş sipariş gibi. Kurulmazsa
				// panelin "Kargoda" sekmesi bütün satıcılarda boş
				// kalıyor, oysa sipariş var.
				//
				// Kurulan paket KALEMSİZ: uç kalem döndürmüyor ve
				// uydurulmuyor.
				CreateIfMissing: true,
			})
		}

		if len(list.Items) < pageSize {
			break
		}
		offset += pageSize
	}

	// Alan adı uyuşmazlığına karşı aynı koruma: kayıt geldi ama hiçbirinde
	// paket numarası yoksa yanıt şekli değişmiş demektir.
	if received > 0 && len(out) == 0 {
		return out, fmt.Errorf(
			"hepsiburada%s: %d kayıt döndü ama hiçbirinde paket numarası yok; "+
				"yanıt alan adları değişmiş olabilir", endpoint.path, received)
	}
	return out, nil
}

// hbOrders, defteri listeye çevirir.
func hbOrders(seen map[string]*domain.Order) []*domain.Order {
	out := make([]*domain.Order, 0, len(seen))
	for _, o := range seen {
		out = append(out, o)
	}
	return out
}

// fetchOpen, /orders ucunu çağırır: henüz paketlenmemiş kalemler.
//
// Kalemler sipariş numarasına göre gruplanıp TEK paket kuruluyor — pazaryerinde
// henüz paket yok, bizdeki kayıt numarasız duruyor.
func (h *Hepsiburada) fetchOpen(
	ctx context.Context, sellerID string, creds map[string]string,
	storeID string, w application.SyncWindow, out map[string]*domain.Order,
) error {
	// Belge: /orders ucunda limit AZAMİ 50; offset ile birlikte zorunlu.
	// Eskiden 10 isteniyordu — sonuç aynı ama beş kat fazla istek.
	const pageSize = 50
	const maxPages = 1000

	for offset, page := 0, 0; ; page++ {
		if page >= maxPages {
			return fmt.Errorf(
				"hepsiburada: sipariş sayfa tavanı (%d) aşıldı; kayıt kalmış olabilir",
				maxPages)
		}

		// timespan BURADA DA gönderiliyor. Bu uçta bugün kayıt olmadığı
		// için parametrenin sonucu değiştirip değiştirmediği ÖLÇÜLEMEDİ;
		// uç parametreyi reddetmiyor (HTTP 200). Aynı sunucudaki kardeş
		// uç sessizce daraltıyorsa bunun da daralttığını varsaymak,
		// varsaymamaktan güvenli: yanlış taraf bir sipariş kaybı.
		q := url.Values{
			"limit":    {strconv.Itoa(pageSize)},
			"offset":   {strconv.Itoa(offset)},
			"timespan": {strconv.Itoa(hbTimespan(w, time.Now().UTC()))},
		}
		u := fmt.Sprintf("%s/orders/merchantid/%s?%s", h.baseURL, storeID, q.Encode())
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			return err
		}
		if err := hbAuth(req, creds); err != nil {
			return err
		}

		var resp hbOrdersResponse
		if err := request(ctx, h.client, key(domain.Hepsiburada, sellerID), req, &resp); err != nil {
			return err
		}

		grouped := map[string][]hbOrderItem{}
		for _, it := range resp.Items {
			grouped[it.OrderNumber] = append(grouped[it.OrderNumber], it)
		}
		for orderNo, items := range grouped {
			h.mergeItems(out, sellerID, orderNo, items)
		}

		if len(resp.Items) < pageSize {
			return nil
		}
		offset += pageSize
	}
}

// fetchPackages, bir paket ucunu BAŞTAN SONA sayfalayarak gezer.
//
// SAYFALAMA PENCEREYİ GENİŞLETMİYOR — canlıda ölçüldü:
//
//	timespan yok    ->  4 kayit   (ucun varsayilani 24 saat gibi davraniyor)
//	timespan=12     ->  1
//	timespan=24     ->  4
//	timespan=48     ->  5   <-- 25 saatlik acik paket burada ortaya cikti
//	timespan=168    ->  5
//	timespan=4320   ->  5
//	timespan=99999  ->  5   HTTP 200, tavan hatasi yok
//
// Belge "limit + offset YA DA beginDate + endDate" diyor ve üçüncü seçeneğin,
// yani hiçbir tarih parametresi vermemenin, ne anlama geldiğini YAZMIYOR.
// Yazmadığı şey şu: parametresizlik "sınır yok" değil, "son 24 saat".
//
// Bu yüzden bir kez sipariş kaybedildi. timespan eski kodda vardı, change
// 07'de "sonucu son 7 güne kısıyor" gerekçesiyle kaldırıldı. Gerekçe tersti:
// parametre pencereyi daraltmıyor, GENİŞLETİYOR. limit+offset tarih
// penceresini kaldırmıyor, yalnız o pencerenin içinde geziyor. 24 saati geçen
// açık paket listeden düştü, kayıp tespiti onu iptal etti, pazaryerinde paket
// hâlâ açıktı.
//
// beginDate/endDate yolu yine seçilmedi: o ikili 24 saatten uzun aralığı
// sessizce kırpıyor (endDate'i yok sayıp beginDate'e 24 saat ekliyor).
// timespan tek istekte geniş pencere veren tek parametre.
func (h *Hepsiburada) fetchPackages(
	ctx context.Context, sellerID string, creds map[string]string,
	storeID string, endpoint hbPackageEndpoint, w application.SyncWindow,
	out map[string]*domain.Order,
) error {
	const pageSize = 10 // HB sınırı: limit azami 10
	const maxPages = 1000

	received, matched := 0, 0
	var shape string

	for offset, page := 0, 0; ; page++ {
		if page >= maxPages {
			return fmt.Errorf(
				"hepsiburada%s: sayfa tavanı (%d) aşıldı; paket kalmış olabilir",
				endpoint.path, maxPages)
		}

		q := url.Values{
			"limit":    {strconv.Itoa(pageSize)},
			"offset":   {strconv.Itoa(offset)},
			"timespan": {strconv.Itoa(hbTimespan(w, time.Now().UTC()))},
		}
		u := fmt.Sprintf("%s/packages/merchantid/%s%s?%s",
			h.baseURL, storeID, endpoint.path, q.Encode())
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			return err
		}
		if err := hbAuth(req, creds); err != nil {
			return err
		}

		var list hbPackageList
		if err := request(ctx, h.client, key(domain.Hepsiburada, sellerID), req, &list); err != nil {
			return err
		}

		received += len(list.Items)
		if shape == "" {
			shape = list.Shape()
		}
		for _, p := range list.Items {
			if h.mergePackage(out, sellerID, p, endpoint) {
				matched++
			}
		}

		if len(list.Items) < pageSize {
			break
		}
		offset += pageSize
	}

	// SESSİZ ALAN ADI UYUŞMAZLIĞINA KARŞI: kayıt geldi ama hiçbiri
	// eşlenemediyse yanıt şekli beklediğimizden farklı demektir. Belge bu üç
	// ucun alan listesini vermiyor; /packages ile aynı olduğu varsayımıyla
	// okunuyor. Varsayım yanlışsa panel boş kalmasın, hata görünsün.
	if received > 0 && matched == 0 {
		return fmt.Errorf(
			"hepsiburada%s: %d kayıt döndü ama hiçbiri okunamadı; "+
				"yanıt alan adları /packages ucundan farklı olabilir%s",
			endpoint.path, received, shape)
	}
	return nil
}

// FillLines, kalemsiz paketlerin ürün bilgisini ayrıntı ucundan tamamlar.
//
// NİÇİN GEREKLİ: /shipped ve /delivered uçları ürün göndermiyor, /packages
// ucu ise yalnız gönderime hazır paketleri döndürüyor. Bizim sistemimizden
// geçmemiş bir sipariş (eski sistemde paketlenmiş) bu yüzden panelde
// ürünsüz görünüyor. Ayrıntı ucu sipariş numarasıyla çalışıyor ve statü
// tablosunda InTransit ile Delivered da var — yani kargodaki siparişin
// kalemlerini de veriyor.
//
// BULUNAMAYAN SİPARİŞ HATA DEĞİL: ödemesi tamamlanmamış sipariş için uç
// hata döndürüyor ve bu normal. Tek sipariş yüzünden tur düşmüyor; ilk
// hata yine de döndürülüyor ki uç adresi yanlışsa sessiz kalmasın.
func (h *Hepsiburada) FillLines(
	ctx context.Context, sellerID string, creds map[string]string,
	orderNos []string,
) ([]application.LineFill, error) {
	storeID, err := requiredCred(creds, "store_id", "Mağaza ID")
	if err != nil {
		return nil, err
	}

	var out []application.LineFill
	var firstErr error

	for _, orderNo := range orderNos {
		if orderNo == "" {
			continue
		}
		u := fmt.Sprintf("%s/orders/merchantid/%s/ordernumber/%s",
			h.baseURL, storeID, url.PathEscape(orderNo))
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			continue
		}
		if err := hbAuth(req, creds); err != nil {
			return nil, err
		}

		var resp hbOrderDetailResponse
		if err := request(ctx, h.client, key(domain.Hepsiburada, sellerID), req, &resp); err != nil {
			if firstErr == nil {
				firstErr = fmt.Errorf("hepsiburada ayrıntı ucu (%s): %w", orderNo, err)
			}
			continue
		}
		if len(resp.Items) == 0 {
			// SESSİZ GEÇİLMİYOR: uç 200 dönüp boş liste veriyorsa ya
			// sipariş yok ya da yanıt şekli beklediğimizden farklı. İkisi
			// ayırt edilebilsin diye gövdenin alan adları bildiriliyor.
			if firstErr == nil && len(resp.Raw) > 0 {
				firstErr = fmt.Errorf(
					"hepsiburada ayrıntı ucu (%s): kalem okunamadı%s",
					orderNo, resp.Shape())
			}
			continue
		}

		lines := make([]domain.OrderLine, 0, len(resp.Items))
		for _, it := range resp.Items {
			l, err := domain.NewOrderLine(it.ID, it.Name, "",
				hbSKU(it.MerchantSKU, it.HBSKU), it.Quantity,
				toMinorUnits(it.UnitPrice.Amount), it.UnitPrice.Currency, "")
			if err != nil {
				continue
			}
			lines = append(lines, l)
		}
		if len(lines) == 0 {
			// Kayıt geldi ama tek satır kurulamadı: alan adları
			// beklediğimizden farklı demektir. Sessiz geçilirse panelde
			// ürün sonsuza kadar boş kalır ve sebebi hiç anlaşılmaz.
			if firstErr == nil {
				firstErr = fmt.Errorf(
					"hepsiburada ayrıntı ucu (%s): %d kalem döndü ama hiçbiri "+
						"okunamadı%s", orderNo, len(resp.Items), resp.ItemShape())
			}
			continue
		}

		first := resp.Items[0]
		// Sipariş tarihi SAAT DİLİMSİZ ISO geliyor; isoNoZone Türkiye
		// saatine göre çözüp UTC'ye çeviriyor. Tarih zarfta da olabiliyor,
		// kalemde de.
		at, _ := isoNoZone(resp.OrderedAt())
		if at.IsZero() && firstErr == nil {
			// Tarih bulunamazsa sipariş "tarihi bilinmiyor" kuyruğunda
			// takılı kalıyor ve sıradakiler hiç sıra alamıyor. Sessiz
			// kalınmıyor: hangi alanların geldiği bildiriliyor.
			firstErr = fmt.Errorf(
				"hepsiburada ayrıntı ucu (%s): sipariş tarihi okunamadı%s",
				orderNo, resp.Shape())
		}

		out = append(out, application.LineFill{
			MarketplaceOrderNo: orderNo,
			Lines:              lines,
			OrderedAt:          at,
			Customer: domain.Customer{
				FullName: first.CustomerName,
				City:     first.ShippingAddress.City,
				District: first.ShippingAddress.Town,
				Address:  first.ShippingAddress.Address,
			},
		})
	}

	return out, firstErr
}

// hbOrderDetailResponse, ayrıntı ucunun yanıtı.
//
// Şekli belgede yok; kapalı durum uçlarında olduğu gibi burada da düz dizi
// ya da zarf gelebiliyor. İkisi de karşılanıyor ve çözümlenemeyen gövdenin
// ALAN ADLARI bildiriliyor — tahmin etmeye gerek kalmasın.
type hbOrderDetailResponse struct {
	Items []hbOrderItem
	// OrderDate, ZARFIN üstündeki sipariş tarihi.
	//
	// Niçin iki yerde aranıyor: /orders ucunda tarih her KALEMİN üzerinde
	// geliyor, ayrıntı ucunda zarfta olabiliyor. Yalnız kalemde aranırsa
	// tarih boş kalıyor ve sipariş "tarihi bilinmiyor" diye kuyrukta
	// sonsuza kadar bekliyor.
	OrderDate string
	// Raw, gövdenin çözümlenmemiş hâli. Yalnız şekil bildirmek için.
	Raw json.RawMessage
}

// OrderedAt, zarftan ya da ilk kalemden sipariş tarihini verir.
func (a *hbOrderDetailResponse) OrderedAt() string {
	if a.OrderDate != "" {
		return a.OrderDate
	}
	if len(a.Items) > 0 {
		return a.Items[0].OrderDate
	}
	return ""
}

func (a *hbOrderDetailResponse) UnmarshalJSON(b []byte) error {
	a.Raw = append(a.Raw[:0], b...)

	// Düz dizi.
	var arr []hbOrderItem
	if err := json.Unmarshal(b, &arr); err == nil {
		a.Items = arr
		return nil
	}
	// Zarf: items ya da orderDetails.
	var envelope struct {
		Items        []hbOrderItem `json:"items"`
		OrderDetails []hbOrderItem `json:"orderDetails"`
		OrderDate    string        `json:"orderDate"`
		CreatedDate  string        `json:"createdDate"`
	}
	if err := json.Unmarshal(b, &envelope); err != nil {
		return err
	}
	a.Items = envelope.Items
	if len(a.Items) == 0 {
		a.Items = envelope.OrderDetails
	}
	a.OrderDate = envelope.OrderDate
	if a.OrderDate == "" {
		a.OrderDate = envelope.CreatedDate
	}
	return nil
}

// ItemShape, ilk KALEMİN alan adlarını verir. Kalem okunamadığında hangi
// adın beklendiğiyle ne geldiğini ayırt etmeye yarıyor.
func (a *hbOrderDetailResponse) ItemShape() string {
	var arr []map[string]json.RawMessage
	if err := json.Unmarshal(a.Raw, &arr); err != nil || len(arr) == 0 {
		var envelope map[string]json.RawMessage
		if err := json.Unmarshal(a.Raw, &envelope); err != nil {
			return ""
		}
		for _, raw := range envelope {
			if err := json.Unmarshal(raw, &arr); err == nil && len(arr) > 0 {
				break
			}
		}
		if len(arr) == 0 {
			return ""
		}
	}
	names := make([]string, 0, len(arr[0]))
	for k := range arr[0] {
		names = append(names, k)
	}
	sort.Strings(names)
	return " (kalem alanları: " + strings.Join(names, ", ") + ")"
}

// Shape, gövdenin üst düzey alan adlarını verir. Değerler yazılmıyor:
// müşteri adı ve adres taşıyorlar.
func (a *hbOrderDetailResponse) Shape() string {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(a.Raw, &obj); err != nil || len(obj) == 0 {
		// Dizi olabilir: ilk öğenin alanları bildiriliyor.
		var arr []map[string]json.RawMessage
		if err := json.Unmarshal(a.Raw, &arr); err != nil || len(arr) == 0 {
			return " (gövde boş ya da tanınmayan biçimde)"
		}
		obj = arr[0]
	}
	names := make([]string, 0, len(obj))
	for k := range obj {
		names = append(names, k)
	}
	sort.Strings(names)
	return " (yanıttaki alanlar: " + strings.Join(names, ", ") + ")"
}

// hbAuth, Basic kimlik ve ZORUNLU User-Agent başlığını ekler. Başlık
// entegratörü tanıtıyor; eksikse istek 403 alıyor.
func hbAuth(req *http.Request, creds map[string]string) error {
	username, err := requiredCred(creds, "username", "Kullanıcı Adı")
	if err != nil {
		return err
	}
	password, err := requiredCred(creds, "password", "Servis Anahtarı")
	if err != nil {
		return err
	}
	req.SetBasicAuth(username, password)

	integrator := creds["integrator_name"]
	if integrator == "" {
		integrator = username
	}
	req.Header.Set("User-Agent", integrator)
	req.Header.Set("Accept", "application/json")
	return nil
}

// mergeItems, paketlenmemiş kalemleri tek bir numarasız pakete toplar.
func (h *Hepsiburada) mergeItems(
	out map[string]*domain.Order, sellerID, orderNo string, items []hbOrderItem,
) {
	if len(items) == 0 {
		return
	}
	first := items[0]

	o := h.ensureOrder(out, sellerID, orderNo, first.OrderDate, first.ShippingAddress, first.CustomerName)
	if o == nil {
		return
	}

	// Bu turda /packages ucundan gelen kalemler eleniyor. Kalem ucu, biz
	// paketleme isteği attıktan sonra aynı kalemleri bir süre daha
	// listelemeye devam ediyor; elenmezlerse aynı paket panelde iki satır
	// olur. Eleme KALEM bazlı: bölünmüş siparişin paketlenmiş yarısı
	// düşerken paketlenmemiş yarısı kayda girmeye devam ediyor.
	packaged := map[string]bool{}
	for _, pk := range o.Packages() {
		if pk.MarketplacePackageID() == "" {
			continue
		}
		for _, l := range pk.Lines() {
			packaged[l.MarketplaceLineID()] = true
		}
	}

	lines := make([]domain.OrderLine, 0, len(items))
	for _, it := range items {
		if packaged[it.ID] {
			continue
		}
		l, err := domain.NewOrderLine(it.ID, it.Name, "",
			hbSKU(it.MerchantSKU, it.HBSKU), it.Quantity,
			toMinorUnits(it.UnitPrice.Amount), it.UnitPrice.Currency, "")
		if err != nil {
			continue
		}
		lines = append(lines, l)
	}
	if len(lines) == 0 {
		return
	}

	// PAKET NUMARASI YOK: pazaryerinde paket henüz doğmadı.
	pkg, err := domain.NewPackage(domain.PackageID(newID()), o.ID(), domain.StatusNew, lines)
	if err != nil {
		return
	}

	// Ham durumun bizdeki karşılığı. Eşlemesi olmayan durumda yalnız ham
	// değer saklanıyor, lokal duruma dokunulmuyor.
	//
	// BAĞLILIK HAM DURUMA GÖRE. Hepsiburada paketlemeyi geri aldığını yalnız
	// "Unpacked" diyerek söylüyor; o zaman bizim hazırlık kaydımız da
	// düşüyor. "Open" ise "henüz paketlenmedi" demek — kendi panelimizdeki
	// hazırlık kaydını bozmaz, yoksa paketleme isteğimizden saniyeler sonra
	// satır kendiliğinden Yeni'ye geri dönerdi.
	target, _ := hbStatus(first.Status)
	pkg.SyncFromMarketplace(first.Status, target, first.Status == hbUnpacked)
	if d, err := isoNoZone(first.DueDate); err == nil && !d.IsZero() {
		pkg.SetDispatchDeadline(d)
	}

	// KARGO FİRMASI PAKETLENMEDEN ÖNCE DE BELLİ.
	//
	// Hepsiburada firmayı sipariş düşer düşmez atıyor; kargo KODU ise
	// ancak paketlenince oluşuyor. İkisi ayrı şey. Firma okunmazsa
	// panelde taşıyıcı sütunu boş kalıyor ve kargo değiştirme kutusu
	// "henüz atanmamış" diye açılıyordu — oysa pazaryerinde yazılı.
	if name := hbCarrierName(first); name != "" {
		pkg.SetCarrier(name)
	}

	_ = o.AddPackage(pkg)
}

// hbCarrierName, kalemden kargo firmasının adını çıkarır.
//
// İki kaynak var: yapılandırılmış model ve düz ad alanı. Model boşsa düz
// ad yedek; ikisi de boşsa firma gerçekten atanmamış.
func hbCarrierName(it hbOrderItem) string {
	if n := it.CargoCompanyModel.displayName(); n != "" {
		return n
	}
	return strings.TrimSpace(it.CargoCompany)
}

// mergePackage, paketlenmiş bir paketi kayda çevirir.
//
// LOKAL DURUMA DOKUNULMUYOR. Bu uç yalnız paketlenmiş paketleri döndürüyor,
// yani pazaryerindeki durum "gönderime hazır". Ama Gönderime Hazır BİZİM
// kaydımız: satıcı pazaryerinin kendi panelinden paketlemiş olabilir ve bu,
// bizim panelimizde onu hazırlanmış saymaz — iki panel birbirini bloke
// etmiyor. Ham durum yazılıyor, lokal durum olduğu gibi kalıyor.
// mergePackage, bir paketi deftere işler. Paketin DURUMU çağrılan uçtan
// geliyor (hbPackageEndpoint); gövdede durum alanı yok.
//
// Dönen değer: paket okunabildi mi. Çağıran bunu "alan adları uyuşuyor mu"
// denetiminde kullanıyor.
func (h *Hepsiburada) mergePackage(
	out map[string]*domain.Order, sellerID string, p hbPackage, endpoint hbPackageEndpoint,
) bool {
	// Pakette sipariş numarası yok; kalemlerin üzerinde taşınıyor.
	orderNo := ""
	for _, it := range p.Items {
		if it.OrderNumber != "" {
			orderNo = it.OrderNumber
			break
		}
	}
	if orderNo == "" {
		return false
	}

	// Adres düz alanlar hâlinde geliyor; ortak tipe burada toplanıyor.
	addr := hbAddress{
		Address:  p.ShippingAddressDetail,
		City:     p.ShippingCity,
		Town:     p.ShippingTown,
		District: p.ShippingDistrict,
	}
	o := h.ensureOrder(out, sellerID, orderNo, p.OrderDate, addr, p.CustomerName)
	if o == nil {
		return false
	}

	// AYNI PAKET İKİ UÇTAN DÖNEBİLİR: kargoya verilen paket bir süre
	// /packages ucunda da görünebiliyor. Var olan satır ÇOĞALTILMIYOR,
	// durumu güncelleniyor — ileri durum geriye çekilmiyor, kararı
	// NextLocalStatus veriyor.
	for _, existing := range o.Packages() {
		if existing.MarketplacePackageID() == p.PackageNumber {
			existing.SyncFromMarketplace(endpoint.raw, endpoint.target, false)
			return true
		}
	}

	lines := make([]domain.OrderLine, 0, len(p.Items))
	for _, it := range p.Items {
		l, err := domain.NewOrderLine(it.LineItemID, it.ProductName, "",
			hbSKU(it.MerchantSKU, it.HBSKU), it.Quantity,
			toMinorUnits(it.Price.Amount), it.Price.Currency, "")
		if err != nil {
			continue
		}
		lines = append(lines, l)
	}
	if len(lines) == 0 {
		return false
	}

	pkg, err := domain.NewPackage(domain.PackageID(newID()), o.ID(), domain.StatusNew, lines)
	if err != nil {
		return false
	}
	pkg.AssignCargo(p.PackageNumber, p.Barcode, p.CargoCompany, p.Barcode)

	// Durum ÇAĞRILAN UÇTAN geliyor. Gönderime hazır ucunda hedef geçersiz
	// bırakılmış: eşleme yapılmasın, yalnız ham ad yazılsın (hbPackageEndpoints
	// tablosundaki nota bakılır).
	pkg.SyncFromMarketplace(endpoint.raw, endpoint.target, false)
	if d, err := isoNoZone(p.DueDate); err == nil && !d.IsZero() {
		pkg.SetDispatchDeadline(d)
	}
	_ = o.AddPackage(pkg)
	return true
}

func (h *Hepsiburada) ensureOrder(
	out map[string]*domain.Order, sellerID, orderNo, orderDate string,
	addr hbAddress, customerName string,
) *domain.Order {
	if o, ok := out[orderNo]; ok {
		return o
	}
	at, _ := isoNoZone(orderDate) // saat dilimsiz; GMT+3 varsayılıyor

	name := customerName
	district := addr.District
	if district == "" {
		district = addr.Town
	}

	o, err := domain.NewOrder(
		domain.OrderID(newID()), sellerID, domain.ChannelMarketplace,
		domain.Hepsiburada, orderNo,
		domain.Customer{
			FullName: name, City: addr.City,
			District: district, Address: addr.Address,
		}, at)
	if err != nil {
		return nil
	}
	out[orderNo] = o
	return o
}

// hbSKU, panelde gösterilecek stok kodu. Satıcının kendi kodu varsa o
// tercih ediliyor; satıcı ürünü o kodla tanıyor.
func hbSKU(merchantSKU, hbSKU string) string {
	if merchantSKU != "" {
		return merchantSKU
	}
	return hbSKU
}

var _ application.OrderFetcher = (*Hepsiburada)(nil)

// --- Hazırlık bildirimi (PackagePreparer) ---

// Prepare, kalemleri Hepsiburada'da paketler ve oluşan kargo kodunu döndürür.
//
// NİÇİN GEREKLİ: Hepsiburada'da sipariş "Paketlenecek" durumundayken kargo
// kodu YOK. Etiket basabilmek için önce paketleme isteği atıp paketi
// oluşturmak, sonra oluşan kodu almak gerekiyor.
//
// İDEMPOTENT: paket zaten oluşmuşsa yeniden paketlemeye çalışmıyor, mevcut
// bilgiyi döndürüyor.
// hbPackRequest, paketleme istek gövdesi.
//
// ALAN ADI "lineItemRequests" — "items" DEĞİL. Yanlış adla gönderilen gövdeyi
// Hepsiburada boş sanıyor ve isteği reddediyor.
type hbPackRequest struct {
	LineItemRequests []hbPackLine `json:"lineItemRequests"`
}

type hbPackLine struct {
	ID       string `json:"id"` // kalemin lineItemId değeri
	Quantity int    `json:"quantity"`
}

// hbPackResponse, paketleme yanıtı. Hepsiburada kargo kodunu bazen
// "barcode", bazen "trackingNumber" adıyla gönderiyor; ikisi de okunuyor.
type hbPackResponse struct {
	PackageNumber  string `json:"packageNumber"`
	Barcode        string `json:"barcode"`
	TrackingNumber string `json:"trackingNumber"`
	CargoCompany   string `json:"cargoCompany"`
}

func (h *Hepsiburada) Prepare(
	ctx context.Context, creds map[string]string,
	o *domain.Order, p *domain.Package,
) (application.PreparedPackage, error) {
	storeID, err := requiredCred(creds, "store_id", "Mağaza ID")
	if err != nil {
		return application.PreparedPackage{}, err
	}

	// Zaten paketlenmişse tekrar paketleme.
	if p.MarketplacePackageID() != "" {
		return application.PreparedPackage{
			MarketplacePackageID: p.MarketplacePackageID(),
			CargoCode:            p.CargoCode(),
			Carrier:              p.CargoCarrier(),
			TrackingNo:           p.TrackingNo(),
		}, nil
	}

	var body hbPackRequest
	for _, l := range p.Lines() {
		body.LineItemRequests = append(body.LineItemRequests, hbPackLine{
			ID: l.MarketplaceLineID(), Quantity: l.Quantity(),
		})
	}
	if len(body.LineItemRequests) == 0 {
		return application.PreparedPackage{}, apperr.Invalid(
			"marketplace.empty_package", "pakette kalem yok")
	}

	u := fmt.Sprintf("%s/packages/merchantid/%s", h.baseURL, storeID)
	req, err := jsonRequest(ctx, http.MethodPost, u, body)
	if err != nil {
		return application.PreparedPackage{}, err
	}
	if err := hbAuth(req, creds); err != nil {
		return application.PreparedPackage{}, err
	}

	var created hbPackResponse
	if err := request(ctx, h.client, key(domain.Hepsiburada, o.SellerID()), req, &created); err != nil {
		return application.PreparedPackage{}, err
	}

	cargo := created.Barcode
	if cargo == "" {
		cargo = created.TrackingNumber
	}

	// POST başarılı olsa bile paket numarası yanıtta gelmeyebiliyor. Bu bir
	// hata değil: paket oluştu, listeye henüz yansımadı. Numara bir sonraki
	// senkron turunda sipariş numarasından eşleşerek doluyor — bu yüzden
	// burada boş dönmek, çift paket açmaktan güvenli.
	return application.PreparedPackage{
		MarketplacePackageID: created.PackageNumber,
		CargoCode:            cargo,
		Carrier:              created.CargoCompany,
		TrackingNo:           cargo,
	}, nil
}

// Unpack, Hepsiburada'daki paketi bozar.
//
// Paket bozulduktan sonra kalemler tekrar "Ödemesi Tamamlanmış Siparişler"
// ucunda listelenmeye başlıyor (durum Unpacked) — yani sipariş CANLI kalıyor.
// Kargo kodu geçersizleşiyor; kullanıcıya onay kutusunda söyleniyor.
func (h *Hepsiburada) Unpack(
	ctx context.Context, creds map[string]string,
	o *domain.Order, p *domain.Package,
) error {
	storeID, err := requiredCred(creds, "store_id", "Mağaza ID")
	if err != nil {
		return err
	}
	if p.MarketplacePackageID() == "" {
		return nil // pazaryerinde paket yok; bozacak bir şey de yok
	}

	u := fmt.Sprintf("%s/packages/merchantid/%s/packagenumber/%s/unpack",
		h.baseURL, storeID, url.PathEscape(p.MarketplacePackageID()))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, nil)
	if err != nil {
		return err
	}
	if err := hbAuth(req, creds); err != nil {
		return err
	}
	return request(ctx, h.client, key(domain.Hepsiburada, o.SellerID()), req, nil)
}

var _ application.PackagePreparer = (*Hepsiburada)(nil)

// --- Taşıyıcı değiştirme ---

// hbCarrier, değiştirilebilir kargo firmaları ucunun kaydı.
//
// Belge alan adını "ShortName" diye veriyor; Go'nun çözümleyicisi
// büyük-küçük harf ayırmadığı için etiket camelCase yazılı.
type hbCarrier struct {
	ShortName string `json:"shortName"`
	Name      string `json:"name"`
}

// AvailableCarriers, paket için PAZARYERİNDEN izin verilen taşıyıcıları
// alır.
//
// İKİ AYRI SERVİS VAR, paketin durumuna göre biri seçiliyor:
//
//	paketlenmis (paket numarasi var)  -> /packages/.../packagenumber/{p}/...
//	paketlenecek (numara yok)         -> /delivery/.../orderlineid/{id}
//
// Başta yalnız birincisi yazılmıştı ve paketlenmemiş siparişte "paket
// numarası yok" hatası veriyordu. Oysa Hepsiburada paketlenmemiş
// siparişin de kargo firmasını değiştirmeye izin veriyor; anahtar paket
// numarası değil KALEM kimliği.
//
// Liste iki durumda da pazaryerinden soruluyor, uydurulmuyor.
func (h *Hepsiburada) AvailableCarriers(
	ctx context.Context, creds map[string]string,
	o *domain.Order, p *domain.Package,
) ([]application.CargoCarrier, error) {
	storeID, err := requiredCred(creds, "store_id", "Mağaza ID")
	if err != nil {
		return nil, err
	}
	u, err := hbCarrierListURL(h.baseURL, storeID, p)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	if err := hbAuth(req, creds); err != nil {
		return nil, err
	}

	var list hbCarrierList
	if err := request(ctx, h.client, key(domain.Hepsiburada, o.SellerID()), req, &list); err != nil {
		return nil, err
	}

	current := strings.TrimSpace(p.CargoCarrier())
	out := make([]application.CargoCarrier, 0, len(list.Items))
	for _, f := range list.Items {
		code := strings.TrimSpace(f.ShortName)
		if code == "" {
			continue
		}
		name := strings.TrimSpace(f.Name)
		if name == "" {
			name = code
		}
		out = append(out, application.CargoCarrier{
			Code: code, Name: name,
			Current: current != "" && strings.EqualFold(name, current),
		})
	}
	return out, nil
}

// hbCarrierList, kargo firmaları ucunun yanıtı. Paket uçlarındaki
// ikiliğin aynısı: düz dizi ya da sayfalama zarfı gelebiliyor.
type hbCarrierList struct {
	Items []hbCarrier
}

func (l *hbCarrierList) UnmarshalJSON(b []byte) error {
	var arr []hbCarrier
	if err := json.Unmarshal(b, &arr); err == nil {
		l.Items = arr
		return nil
	}
	var envelope struct {
		Items []hbCarrier `json:"items"`
	}
	if err := json.Unmarshal(b, &envelope); err != nil {
		return err
	}
	l.Items = envelope.Items
	return nil
}

// ChangeCarrier, paketin taşıyıcısını değiştirir.
//
// Belge uyarıyor: "Kargo değişikliğinde paket numarası ve barkod
// değişmez — aynı barkod kullanılmalıdır." Bu yüzden burada kargo kodu
// ve paket numarası ellenmiyor.
func (h *Hepsiburada) ChangeCarrier(
	ctx context.Context, creds map[string]string,
	o *domain.Order, p *domain.Package, carrier application.CargoCarrier,
) error {
	storeID, err := requiredCred(creds, "store_id", "Mağaza ID")
	if err != nil {
		return err
	}
	if strings.TrimSpace(carrier.Code) == "" {
		return apperr.Invalid("cargo.carrier_required", "kargo firması seçilmedi")
	}

	u, err := hbCarrierChangeURL(h.baseURL, storeID, p)
	if err != nil {
		return err
	}
	req, err := jsonRequest(ctx, http.MethodPut, u,
		map[string]string{"CargoCompanyShortName": carrier.Code})
	if err != nil {
		return err
	}
	if err := hbAuth(req, creds); err != nil {
		return err
	}

	// Hepsiburada soğuma süresi bildirmiyor; 409 "statü uygun değil"
	// demek ve kullanıcı başka firma seçmeli.
	if err := requestWithStatus(ctx, h.client, key(domain.Hepsiburada, o.SellerID()),
		req, nil); err != nil {
		return carrierChangeError(err, "Hepsiburada", 0)
	}
	return nil
}

var _ application.CargoCarrierChanger = (*Hepsiburada)(nil)

// hbCarrierKey, kargo firması uçlarının hangi kimliği kullanacağını
// seçer.
//
// Hepsiburada'da paket, ancak paketleme yapıldıktan sonra VAR OLUYOR.
// Paketlenmemiş siparişin paket numarası yok — ama kargo firması yine de
// değiştirilebiliyor, bu kez KALEM kimliğiyle.
//
// Dönen değerler: paket numarası (varsa) ve kalem kimliği (yoksa).
// İkisi de boşsa işlem yapılamıyor.
func hbCarrierKey(p *domain.Package) (pkgNo, lineID string) {
	pkgNo = strings.TrimSpace(p.MarketplacePackageID())
	if pkgNo != "" {
		return pkgNo, ""
	}
	for _, l := range p.Lines() {
		if id := strings.TrimSpace(l.MarketplaceLineID()); id != "" {
			return "", id
		}
	}
	return "", ""
}

// hbCarrierListURL, değiştirilebilir kargo firmalarını listeleyen ucun
// adresini verir.
func hbCarrierListURL(baseURL, storeID string, p *domain.Package) (string, error) {
	pkgNo, lineID := hbCarrierKey(p)
	switch {
	case pkgNo != "":
		return fmt.Sprintf(
			"%s/packages/merchantid/%s/packagenumber/%s/changablecargocompanies",
			baseURL, storeID, url.PathEscape(pkgNo)), nil
	case lineID != "":
		return fmt.Sprintf(
			"%s/delivery/changeablecargocompanies/merchantid/%s/orderlineid/%s",
			baseURL, storeID, url.PathEscape(lineID)), nil
	default:
		return "", apperr.Invalid("cargo.package_id_required",
			"paketin Hepsiburada paket numarası da kalem kimliği de yok")
	}
}

// hbCarrierChangeURL, kargo firmasını değiştiren ucun adresini verir.
//
// Gövde iki uçta da aynı: {"CargoCompanyShortName": "..."} → 204.
func hbCarrierChangeURL(baseURL, storeID string, p *domain.Package) (string, error) {
	pkgNo, lineID := hbCarrierKey(p)
	switch {
	case pkgNo != "":
		return fmt.Sprintf(
			"%s/packages/merchantid/%s/packagenumber/%s/changecargocompany",
			baseURL, storeID, url.PathEscape(pkgNo)), nil
	case lineID != "":
		return fmt.Sprintf(
			"%s/lineitems/merchantid/%s/orderlineid/%s/cargocompany",
			baseURL, storeID, url.PathEscape(lineID)), nil
	default:
		return "", apperr.Invalid("cargo.package_id_required",
			"paketin Hepsiburada paket numarası da kalem kimliği de yok")
	}
}

// hbCargoCompany, siparişe tanımlı kargo firması.
type hbCargoCompany struct {
	Name      string `json:"name"`
	ShortName string `json:"shortName"`
}

// displayName, firmanın gösterilecek adını verir.
func (c hbCargoCompany) displayName() string { return strings.TrimSpace(c.Name) }

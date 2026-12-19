// ROL:     OUTBOUND PORT
//          Sipariş modülünün infrastructure'dan beklediği sözleşmeler.
//          Handler'lar yalnız bu arayüzleri çağırır; somut veritabanını ve
//          somut pazaryerini bilmezler (ADR-0006).
// KALIP:   Repository (DDD) + Strategy (GoF)

package application

import (
	"context"
	"time"

	"fullentegre/modules/order/internal/domain"
)

// --- Depo ---

// PackageFilter, liste sorgusunun daraltma ölçütleri.
//
// SellerID ZORUNLU: kayıt sahipliği gereği hiçbir sorgu yalnız kimlikle
// çalışmaz (ADR-0036). Boş bırakılırsa depo hata döner.
type PackageFilter struct {
	SellerID string

	// Marketplace boşsa bütün pazaryerleri.
	Marketplace domain.Marketplace
	// Status boşsa bütün durumlar.
	Status domain.LocalStatus
	// Channel boşsa bütün kanallar; panel pazaryeri kanalını veriyor.
	Channel domain.Channel

	CustomerName       string
	ProductName        string
	Barcode            string
	SKU                string
	MarketplaceOrderNo string

	// OrderedFrom / OrderedTo, sipariş tarihine göre aralık. Sıfır değer
	// "sınır yok" demek. İkisi de UTC.
	OrderedFrom time.Time
	OrderedTo   time.Time

	Limit  int
	Offset int
}

// StatusCount, bir lokal durumdaki paket sayısı. Panelin sekme sayaçları.
type StatusCount struct {
	Status domain.LocalStatus
	Count  int
}

// MarketplaceCount, bir pazaryerinde gönderilmeyi bekleyen paket sayısı.
// Panelin kenar çubuğu.
type MarketplaceCount struct {
	Marketplace domain.Marketplace
	Count       int
}

// OrderRepository, sipariş deposu sözleşmesi.
type OrderRepository interface {
	// Upsert, siparişi paketleri ve kalemleriyle birlikte tek işlemde yazar.
	// Aynı sipariş ikinci kez geldiğinde ÇOĞALTMAZ; var olanı günceller.
	//
	// Lokal durum burada korunuyor: senkron, kullanıcının hazırlık kaydını
	// silmemeli. Hangi paketin durumunun değişeceğine domain karar verdi.
	Upsert(ctx context.Context, o *domain.Order) error

	// FindOrderByPackage, paketi içeren siparişi bütün paketleriyle getirir.
	// sellerID zorunlu.
	FindOrderByPackage(ctx context.Context, sellerID string, id domain.PackageID) (*domain.Order, error)

	// --- Kullanıcı komutlarının yazma yolu ---
	//
	// Komutlar (hazırla / boz / kargo değiştir) Upsert'i KULLANMIYOR. Upsert
	// satırı koşulsuz eziyor; komut ise pazaryerine gidip dönene kadar
	// saniyeler geçiyor ve bu arada iki şey olabiliyor:
	//
	//	ayni pakete ikinci bir komut  -> iki istek de "yeni" okur, iki
	//	                                 kez pazaryerine gider
	//	senkron turu daha yeni durum  -> yavas komut onu eski haliyle ezer
	//	yazar
	//
	// İkisi de iki adımla kapanıyor: önce durum ATOMİK olarak sahiplenilir
	// (ClaimStatus), pazaryerine ancak ondan sonra gidilir; sonuç da yalnız
	// satır hâlâ sahiplenilen durumdaysa yazılır (SavePackageIf).

	// ClaimStatus, paketin lokal durumunu TEK KOŞULLU YAZMAYLA from'dan
	// to'ya geçirir. Paket artık from durumunda değilse (başka bir istek
	// ya da senkron turu önce davrandı) apperr.Conflict döner ve hiçbir
	// şey yazılmaz; paket yoksa NotFound. sellerID zorunlu (ADR-0036).
	ClaimStatus(ctx context.Context, sellerID string, id domain.PackageID,
		from, to domain.LocalStatus) error

	// SavePackageIf, komutun sonucunu (paket numarası, kargo bilgisi,
	// lokal ve pazaryeri durumu) YALNIZ satır hâlâ expect'te yazılan
	// durumdaysa yazar. false dönerse arada senkron turu daha yeni bir
	// durum yazmıştır; o durum korunur ve hiçbir şey yazılmaz. Kalemlere
	// ve siparişe dokunmaz. sellerID zorunlu (ADR-0036).
	SavePackageIf(ctx context.Context, sellerID string, p *domain.Package,
		expect PackageGuard) (bool, error)

	// ListPackages, süzgece uyan paketleri siparişleriyle birlikte getirir.
	ListPackages(ctx context.Context, f PackageFilter) ([]*domain.Order, error)

	// CountByStatus, süzgecin durum alanı YOK SAYILARAK her durumdaki paket
	// sayısını verir. Sekme sayaçları bunu kullanıyor.
	CountByStatus(ctx context.Context, f PackageFilter) ([]StatusCount, error)

	// CountByMarketplace, her pazaryerinde GÖNDERİLMEYİ BEKLEYEN paket
	// sayısını verir. Kenar çubuğu bunu kullanıyor.
	//
	// Süzgecin pazaryeri VE durum alanları yok sayılıyor: sol sütun "bu
	// pazaryerinde kaç işim kaldı" sorusuna cevap veriyor, "seçili sekmede
	// kaç satır var" sorusuna değil. Teslim sekmesine geçmek sayıları
	// değiştirmiyor.
	CountByMarketplace(ctx context.Context, f PackageFilter) ([]MarketplaceCount, error)

	// CountPendingShipment, BÜTÜN satıcıların gönderilmeyi bekleyen paket
	// sayısını verir. Panelin sağ üst sayacı; seçimden bağımsız olduğu için
	// süzgeç almıyor.
	CountPendingShipment(ctx context.Context) (int, error)

	// CountPackages, süzgece uyan paketlerin TOPLAM sayısını verir.
	//
	// Süzgecin Limit ve Offset alanları YOK SAYILIYOR: sayfa gezinme
	// şeridi "kaç sayfa var" sorusuna cevap arıyor, "bu sayfada kaç satır
	// var" sorusuna değil. Durum ve pazaryeri alanları ise UYGULANIYOR —
	// sekme sayaçlarının aksine bu sayı seçili listenin uzunluğu.
	CountPackages(ctx context.Context, f PackageFilter) (int, error)

	// --- Senkron turu (ADR-0023) ---

	// OldestOpenOrderedAt, satıcı × pazaryeri için en eski AÇIK siparişin
	// tarihini verir. Kapalı sipariş penceresi bundan türüyor; açık
	// siparişimiz yoksa sıfır döner ve istek atılmaz.
	OldestOpenOrderedAt(ctx context.Context, sellerID string, mp domain.Marketplace) (time.Time, error)

	// MarkMissing, bir çekme turunda GÖRÜLMEYEN açık paketleri kayıp
	// adayı olarak işaretler ve bekleme süresi dolanları iptale geçirir.
	//
	// seen: o turda pazaryerinden dönen paket numaraları. Turda görülen
	// paketin adaylığı silinir.
	//
	// coveredSince: turun GERÇEKTEN sorduğu en eski sipariş tarihi,
	// yani FetchResult.CoveredSince. Bundan önce sipariş edilmiş paket
	// kayıp sayılmaz; tur onu hiç sormadığı için listede olmaması bir
	// şey kanıtlamıyor. Sınır imzada çünkü bu bir güvenlik koşulu:
	// çağıran atlayabiliyorsa bir gün atlanır.
	//
	// ÇAĞIRAN SORUMLULUĞU: tur hatayla bittiyse bu metot ÇAĞRILMAZ.
	// Eksik liste ile çağrılırsa bütün siparişler kayıp sayılır. Kural
	// burada değil çağıranda, çünkü turun eksik bitip bitmediğini yalnız
	// o biliyor. Aynı sebeple coveredSince SIFIR ise de çağrılmaz —
	// sıfır "sınır yok" demek olur ve koşul işlevsiz kalır.
	//
	// Dönen sayı: iptale geçirilen paket adedi. sellerID zorunlu
	// (ADR-0036).
	MarkMissing(ctx context.Context, sellerID string, mp domain.Marketplace,
		seen []string, coveredSince, now time.Time) (int, error)

	// LineLessOrderNos, kalemi olmayan paketlerin SİPARİŞ NUMARALARINI
	// verir.
	//
	// Niçin var: durum uçlarından kurulan paketler kalemsiz doğuyor
	// (pazaryeri o uçta ürün göndermiyor). Panelde satır görünüyor ama
	// ürün sütunu boş kalıyor. Adapter bu numaralarla ayrıntı ucuna gidip
	// kalemleri tamamlayabiliyor.
	//
	// limit, tur başına kaç siparişin tamamlanacağı. Hepsini tek turda
	// denemek yüzlerce ek istek demek; eksik kayıtlar turlara yayılarak
	// kapanıyor ve tamamlananlar bir daha sorulmuyor.
	LineLessOrderNos(ctx context.Context, sellerID string,
		mp domain.Marketplace, limit int) ([]string, error)

	// FillPackageLines, ayrıntı ucundan gelen kalemleri KALEMSİZ paketlere
	// yazar ve kaç paketin dolduğunu döner.
	//
	// Yalnız kalemsiz paketlere dokunuyor: kalemi olan paketin içeriği
	// ayrıntı ucuyla ezilmiyor. Eşleşmeyen sipariş sessizce atlanıyor.
	FillPackageLines(ctx context.Context, sellerID string,
		mp domain.Marketplace, fills []LineFill) (int, error)

	// ApplyStatusReports, kalemsiz durum bildirimlerini var olan paketlere
	// işler ve kaç paketin durumunun değiştiğini döner.
	//
	// Eşleşmeyen bildirim HATA DEĞİL: o paket bizim defterimizde yok
	// (bağlantı kurulmadan önceki sipariş olabilir). Sayıya girmiyor.
	//
	// Geçiş kuralı domain'de uygulanıyor; depo "ne denildiğini" taşıyor,
	// "ne olacağına" karar vermiyor. sellerID zorunlu (ADR-0036).
	ApplyStatusReports(ctx context.Context, sellerID string,
		mp domain.Marketplace, reports []PackageStatusReport) (int, error)

	// LoadCursor / SaveCursor, turun nerede kaldığını okur ve yazar.
	// İlerleme SAYFA SAYFA yazılıyor, tur sonunda değil.
	LoadCursor(ctx context.Context, sellerID string, mp domain.Marketplace, job string) (SyncCursor, error)
	SaveCursor(ctx context.Context, sellerID string, mp domain.Marketplace, job string, c SyncCursor) error
}

// PackageGuard, SavePackageIf'in "satır hâlâ böyle mi" koşulu.
//
// İki alan birlikte sınanıyor: senkron turu lokal durumu değiştirmeden
// yalnız pazaryeri durumunu da ilerletebiliyor (örneğin "paketlendi" ->
// "kargoda"). İkisinden biri değiştiyse elimizdeki paket eskimiştir.
type PackageGuard struct {
	LocalStatus   domain.LocalStatus
	ChannelStatus string
}

// SyncCursor, bir çekme turunun ilerlemesi. Veritabanında saklanan biçim.
type SyncCursor struct {
	// LastSynced, bu işin en son nereye kadar geldiği. Sıfırsa hiç
	// çalışmamış.
	//
	// YALNIZ TAMAMLANAN DİLİMİN SONUNA kadar ilerler. Tur yarıda kalırsa
	// burada kalır ve sonraki tur kalan aralığı yeniden ister; tekrar
	// işlemek zararsız (ADR-0019). "Şimdi"ye atlatılırsa atlanan aralık bir
	// daha hiç istenmez — ADR-0023'ün 6. kuralının ihlali olur.
	LastSynced time.Time
	// State, adapter'a özel serbest alan. N11 SOAP'ta her turda tek statü
	// sorulabildiği için hangi statüde kalındığı burada tutuluyor; Trendyol
	// akış ucunun imlecini burada taşıyor.
	State string
}

// SyncWindow, bir çekme turunun KAPSAMASI GEREKEN aralık.
//
// Niçin imleç değil aralık: iki bilgi iki ayrı yere ait ve tek yere
// toplanması katman kirliliği olur.
//
//	"hangi aralik kapanmali"   ->  application  (imlec + en eski acik siparis)
//	"bu aralik nasil gezilir"  ->  adapter      (dilim boyu, uclar, sayfalama)
//
// Application pazaryerinin "en çok 14 gün" sınırını bilmez; adapter
// veritabanını göremez. Handler aralığı verir, adapter kendi dilim boyuna
// böler (ADR-0023 kural 6).
type SyncWindow struct {
	// Since, kapanması gereken aralığın başı. UTC.
	Since time.Time
	// Until, üst sınır. UTC.
	Until time.Time
	// State, imleçten gelen adapter'a özel alan; olduğu gibi taşınıyor.
	State string
}

// Span, pencerenin uzunluğu. Sağlam olmayan pencerede sıfır döner.
func (w SyncWindow) Span() time.Duration {
	if w.Since.IsZero() || w.Until.IsZero() || !w.Until.After(w.Since) {
		return 0
	}
	return w.Until.Sub(w.Since)
}

// --- Pazaryeri ---

// Capabilities, bir pazaryerinin sipariş işlemlerindeki davranışı.
//
// Bu beyan İKİ ŞEYİ BİRDEN sürüyor:
//
//   - Arayüz: hangi düğme görünür, hangisi hiç çizilmez.
//   - Senkron: lokal durum pazaryerine bağlı mı, bağımsız mı.
//
// İkisi aynı bayraktan türüyor, ayrı iki ayar değil.
type Capabilities struct {
	Marketplace domain.Marketplace

	// PreparePushes, "Paketi Hazırla" pazaryerine bildiriliyor mu.
	//
	// true  -> lokal durum pazaryerine BAĞLI; pazaryeri hazırlığı geri
	//          alırsa biz de geri alırız.
	// false -> lokal durum BAĞIMSIZ; pazaryerinin durumu bizim hazırlık
	//          kaydımızı etkilemez.
	PreparePushes bool

	// UnpackSupported, paket bozma bu pazaryerinde mümkün mü. Değilse düğme
	// hiç gösterilmez.
	UnpackSupported bool
	// UnpackPushes, bozma pazaryerine bildiriliyor mu.
	UnpackPushes bool
	// UnpackLosesCargoCode, bozma kargo kodunu geçersizleştiriyor mu. Onay
	// kutusu bunu söylüyor.
	UnpackLosesCargoCode bool

	// --- Pazaryerinin kendi durumu, işlemden hemen sonra ---
	//
	// Bu üç alan "işlem pazaryerinde neyi değiştirdi" sorusuna cevap veriyor.
	// Olmadıklarında iki şey bozuluyordu: panelde bizde gönderime hazır,
	// pazaryerinde "paketlenecek" yazan imkânsız satırlar kalıyordu; ve
	// pazaryerinin ZATEN hazırladığı pakete "Paketi Hazırla" denince
	// değişmeyecek bir şey için onay soruluyordu.

	// PreparedChannelStatus, hazırlık bildirimi başarıyla gittiğinde
	// pazaryerinin durumunun aldığı HAM ad. Bir sonraki senkron turu
	// beklenmeden yazılıyor.
	PreparedChannelStatus string

	// AlreadyPreparedStatuses, pazaryerinin bu paketi ZATEN hazırlamış
	// olduğunu gösteren ham durum adları. Bu durumdaki pakete hazırlık
	// bildirimi GÖNDERİLMİYOR; orada değişecek bir şey yok.
	AlreadyPreparedStatuses []string

	// UnpackedChannelStatus, bozma bildirimi gittiğinde pazaryerinin
	// durumunun aldığı HAM ad.
	UnpackedChannelStatus string
	// CargoCodeAtNew, kargo kodu sipariş daha "yeni"yken geliyor mu.
	// BİLGİ AMAÇLI: etiket basma izni buna değil lokal duruma bağlı.
	CargoCodeAtNew bool

	// SplitSupported, paket bölme mümkün mü. Bu aşamada işlem yazılmıyor;
	// tablo için beyan ediliyor.
	SplitSupported bool

	// CarrierChangeSupported, taşıyıcı değiştirme bu pazaryerinde mümkün
	// mü. Değilse düğme hiç çizilmiyor.
	CarrierChangeSupported bool

	// CarrierChangeStatuses, taşıyıcının hangi YEREL durumlarda
	// değiştirilebileceği.
	//
	// Niçin yerel durum: arayüzde pazaryeri adı geçen koşul yazılmıyor.
	// Her adapter kendi kuralını bu listeye çeviriyor.
	//
	// Boşsa işlem hiç sunulmuyor.
	CarrierChangeStatuses []domain.LocalStatus

	// CarrierChangeCooldown, aynı paket için iki değişiklik arasında
	// geçmesi gereken süre.
	//
	// Trendyol belgesi açıkça yazıyor: "This operation can only be done
	// once in 5 minutes for a package." Kullanıcıya gösterilen "biraz
	// sonra tekrar deneyin" mesajı bu süreyi söylüyor; sabit bir metin
	// yazmak yanlış süre göstermek olurdu.
	//
	// Sıfırsa pazaryeri böyle bir sınır bildirmiyor.
	CarrierChangeCooldown time.Duration

	// FullOpenListing, çekme turunun AÇIK PAKETLERİN TAMAMINI döndürüp
	// döndürmediği.
	//
	// BU BAYRAK OLMADAN KAYIP TESPİTİ TEHLİKELİ. Tespit şu varsayıma
	// dayanıyor: "listede yoksa pazaryerinde de yok." Varsayım yalnız
	// liste EKSİKSİZ ise doğru.
	//
	// Pencereli sorguda yokluk "pazaryerinde yok" değil, "o pencerede
	// DEĞİŞMEDİ" demek. Üç gündür değişmemiş açık bir paket pencereye
	// girmiyor ama pazaryerinde duruyor; onu kayıp sayıp iptal etmek
	// kullanıcının hazırladığı paketi yok etmek olurdu.
	//
	// BU BAYRAK TEK BAŞINA YETMİYOR. Bir kez yanlış beyan edildi ve canlı
	// bir sipariş iptal edildi: Hepsiburada'nın açık paket ucu timespan
	// verilmeyince sessizce son 24 saati döndürüyordu, bayrak yine true
	// duruyordu. "limit+offset ile baştan sona geziyorum, demek ki liste
	// eksiksiz" çıkarımı yanlış — sayfalama pencereyi kaldırmıyor, yalnız
	// o pencerenin İÇİNDE geziyor.
	//
	// Bu yüzden tespitin ikinci bir sınırı var ve bayraktan bağımsız
	// çalışıyor: FetchResult.CoveredSince. Bayrak "liste eksiksiz" der,
	// CoveredSince "hangi tarihe kadar eksiksiz" der. İkincisi ölçülmüş
	// bir değer, birincisi bir iddia.
	//
	// Bugün yalnız Hepsiburada true, çünkü iptali ayrı bir uçta sunmayan
	// tek pazaryeri o; diğer üçünde iptal normal turda statü olarak
	// geliyor ve kayıp tespitine hiç gerek yok.
	FullOpenListing bool

	// MaxHistory, pazaryerinin geriye dönük sorgulanmasına izin verdiği en
	// uzun süre.
	//
	// İKİ İŞE YARIYOR:
	//   - İlk bağlantıda pencerenin başı buradan türüyor; imleç de yok,
	//     açık siparişimiz de yoksa başka dayanak kalmıyor.
	//   - Uzun kapalı kalmadan sonra pencere buradan büyük çıkamaz;
	//     pazaryerinin kabul etmeyeceği aralık istenmiyor.
	//
	// Beyan adapter'da çünkü sınır pazaryerine ait. Sıfır bırakılırsa
	// handler güvenli bir öntanımlı kullanıyor.
	MaxHistory time.Duration

	// StatusLabels, pazaryerinin HAM durum adının Türkçe karşılığı.
	//
	// Sözlük burada çünkü kelimeler pazaryerine ait: "Open" Hepsiburada'da
	// "paketlenecek", N11'de böyle bir durum yok. Masaüstü bu tabloyu
	// okuyup gösteriyor; hiçbir pazaryeri adı arayüz koşuluna girmiyor.
	// Tabloda olmayan ham değer olduğu gibi gösterilir — bilgi kaybolmaz.
	StatusLabels map[string]string

	// PrepareWarning, hazırlık onayında kullanıcıya gösterilecek ek uyarı.
	// Boşsa genel metin kullanılır. Pazarama'da hazırlık kargoya verilmezse
	// otomatik iade başlatıyor; bu alan onu söylüyor.
	PrepareWarning string
}

// PackageStatusReport, KALEMSİZ durum bildirimi.
//
// Niçin siparişten ayrı bir tip: bazı uçlar paketin tamamını değil yalnız
// "şu paket teslim edildi" bilgisini döndürüyor. Hepsiburada'nın
// /shipped, /delivered ve /undelivered uçları böyle — canlıda ölçüldü,
// dönen kayıtta sipariş numarası ve paket numarası var ama kalem, müşteri,
// adres YOK.
//
// Bunu *domain.Order gibi davranmaya zorlamak kalem uydurmak demekti.
// Uydurulan kalem panelde yanlış ürün, yanlış tutar olarak görünür. Bu
// yüzden bildirim kendi tipinde duruyor ve var olan kaydı GÜNCELLİYOR,
// yeni kayıt doğurmuyor.
type PackageStatusReport struct {
	// MarketplaceOrderNo, siparişin pazaryerindeki numarası.
	MarketplaceOrderNo string
	// MarketplacePackageID, paketin pazaryerindeki numarası. Eşleme
	// öncelikle buna göre yapılıyor.
	MarketplacePackageID string

	// ChannelStatus, panelde gösterilecek HAM durum adı.
	ChannelStatus string
	// Target, bu bildirimin ima ettiği lokal durum. Geçiş izni yine
	// domain.NextLocalStatus'ta sınanıyor; bildirim "şu duruma geç" diye
	// emir vermiyor, "pazaryeri şunu söylüyor" diyor.
	Target domain.LocalStatus
	// Coupled, pazaryerinin hazırlığı GERİ ALDIĞINI söyleyip söylemediği.
	Coupled bool

	// CargoCode, pazaryerinin pakete verdiği kod. Bildirimle birlikte
	// geliyorsa yazılıyor; boşsa var olan korunuyor.
	CargoCode string

	// CreateIfMissing, eşleşen paket yoksa KALEMSİZ bir kayıt kurulup
	// kurulmayacağı.
	//
	// Niçin seçimli: her bildirim kayıt doğurmamalı. Hepsiburada'nın
	// kargo ve teslim uçları doğurmak ZORUNDA, çünkü o paketler başka
	// hiçbir uçta görünmüyor; bizim sistemimizden geçmemiş sipariş
	// (eski sistemde paketlenmiş) aksi hâlde panelde hiç çıkmıyor.
	//
	// Kurulan paket kalemsiz olur ve panelde paket numarasıyla görünür.
	// Kalem uydurmak yanlış ürün ve yanlış tutar demekti.
	CreateIfMissing bool

	// ClaimDeadline, iade talebine cevap verilmesi gereken son an.
	//
	// Niçin burada: iade talebi de bir durum bildirimi — "bu paket artık
	// iade" diyor. Tek farkı yanında bir saat getirmesi. Ayrı bir tip
	// yazmak depo tarafında üçüncü bir yazma yolu açardı; aynı yoldan
	// geçiyorlar.
	//
	// Sıfırsa süre yok. Her pazaryeri süre bildirmiyor; bildirmeyende
	// panelde alan boş kalıyor ve satır "süresi geçmiş" sayılmıyor.
	ClaimDeadline time.Time
}

// FetchResult, bir çekme turunun sonucu.
type FetchResult struct {
	Orders []*domain.Order

	// Reports, kalemsiz durum bildirimleri. Var olan paketlerin durumunu
	// günceller; eşleşmeyen bildirim SESSİZCE ATLANIR çünkü o paket
	// bizim defterimizde hiç yok (örneğin bağlantıdan önceki sipariş).
	Reports []PackageStatusReport

	// Cursor, turun nereye kadar geldiği.
	//
	// SÖZLEŞME — Cursor.LastSynced SIFIR ise "zamanda ilerlemedim, var
	// olanı koru" demek. Handler o zaman imlecin zaman alanına dokunmuyor.
	// İki yerde gerekiyor:
	//
	//	hata  -> hic dilim tamamlanmadiysa imlec yerinde kalmali
	//	N11   -> statu turu bitmeden zaman imleci ilerlemez
	//
	// Sıfır olmayan değer YALNIZ tamamlanan dilimin sonu olabilir; "şimdi"
	// yazmak ADR-0023 kural 6'yı ihlal eder.
	//
	// Cursor.State her zaman olduğu gibi yazılıyor: adapter'ın kendi
	// defteri, boş olması da bir anlam taşıyor ("baştan başla").
	Cursor SyncCursor

	// HasMore, aynı iş için hemen devam edilmesi gerekip gerekmediği.
	// İki sebebi var: N11 statü başına tur atıyor, ve uzun pencere
	// dilimlere bölündüğünde bir turda hepsi bitmiyor.
	HasMore bool

	// CoveredSince, turun GERÇEKTEN sorduğu en eski sipariş tarihi.
	//
	// SyncWindow.Since ile aynı şey DEĞİL: Since "sorulması gereken",
	// bu "sorulan". Pazaryeri parametreyi kırpıyorsa ikisi ayrışır ve
	// karar vermesi gereken buradaki değerdir.
	//
	// Kayıp tespitinin tabanı bu (MarkMissing). Bundan eski bir açık
	// paket listede görünmediği için kayıp sayılamaz.
	//
	// SIFIR ise "eksiksiz bir aralık sormadım" demek: tur yarım bitmiş
	// ya da adapter pencere bildirmiyor. Kayıp tespiti o zaman hiç
	// çalıştırılmaz.
	//
	// NİÇİN Cursor'ın içinde değil: imleç turlar arasında saklanıyor, bu
	// değer tek turluk. İkisi aynı yapıda dururken biri diğerinin
	// ömrünü alır.
	CoveredSince time.Time
}

// CapabilityRegistry, bir pazaryerinin DAVRANIŞ BEYANINI veren kaynak.
//
// Niçin OrderFetcher'dan ayrı: beyanı okuyanların çoğu sipariş çekmiyor.
// Liste sorgusu, paket detayı, hazırlık ve bozma handler'ları yalnız
// "bu pazaryerinde bozma var mı, hazırlık bildiriliyor mu" diye soruyor.
// Onlara sipariş çekebilen bir nesne vermek üç şeyi bozuyordu:
//
//   - Sorgu handler'ının elinde ağa çıkma yetkisi oluyordu; bir gün biri
//     okuma yolundan Fetch çağırsa kimse fark etmezdi.
//   - Liste testleri, konusu olmayan bir Fetch'i taklit etmek zorundaydı.
//   - Dosyayı açan "burası pazaryerinden veri çekiyor" sanıyordu.
//
// Arayüz ayrımı ilkesi (SOLID'in I'si): kimse kullanmadığı metodu
// uygulamak zorunda kalmasın. Adapter'lar değişmiyor — ikisini de zaten
// karşılıyorlar; değişen, çağıranın NE GÖREBİLDİĞİ.
type CapabilityRegistry interface {
	Capabilities() Capabilities
}

// OrderFetcher, bir pazaryerinden sipariş çeken adapter.
//
// Her pazaryeri kendi dosyasında bu arayüzü karşılar; adapter'lar birbirini
// import etmez. Hangisinin kullanılacağına module.go'daki tablo karar verir.
type OrderFetcher interface {
	// Capabilities, bu pazaryerinin davranış beyanı.
	Capabilities() Capabilities

	// Fetch, verilen satıcı için siparişleri çeker.
	//
	// creds: o satıcının bu pazaryerindeki kimlik bilgileri (account
	// modülünden çözülüyor). sellerID kayıt sahipliği için taşınıyor.
	// w: kapanması gereken tarih aralığı. Adapter bunu kendi dilim boyuna
	// bölüp gezer ve imleci YALNIZ tamamladığı dilimin sonuna taşır.
	Fetch(ctx context.Context, sellerID string, creds map[string]string, w SyncWindow) (FetchResult, error)
}

// CargoCarrier, bir kargo firması seçeneği.
type CargoCarrier struct {
	// Code, pazaryerine gönderilen değer. Her pazaryerinde başka biçim:
	// Trendyol "SURATMP", Hepsiburada kısa ad, Pazarama kimlik.
	Code string
	// Name, kullanıcıya gösterilen ad.
	Name string
	// Current, paketin ŞU ANKİ taşıyıcısı mı. Seçilemez olarak çizilir.
	Current bool
}

// CargoCarrierChanger, bir paketin taşıyıcısını pazaryeri üzerinden
// değiştiren adapter.
//
// OPSİYONEL port: N11 uygulamıyor — orada kargo firması ayrı bir işlem
// değil, toplama talebi gövdesinin bir alanı ve yalnız üç lojistik firma
// kısa kodu kabul ediliyor. Boş metot yazdırmanın anlamı yok.
//
// İki metot tek arayüzde çünkü ikisi AYNI soruya hizmet ediyor: listeleme
// olmadan değiştirme anlamsız, hangi değerin kabul edileceğini yalnız
// pazaryeri biliyor.
type CargoCarrierChanger interface {
	// AvailableCarriers, bu paket için seçilebilecek taşıyıcıları verir.
	//
	// KESİNLİK PAZARYERİNE GÖRE DEĞİŞİYOR. Hepsiburada pakete özel bir
	// uç sunuyor ("bu pakete hangi firmalar olur"); Trendyol ve Pazarama
	// sunmuyor, orada liste adapter'ın bildiği sabit kümeden geliyor ve
	// seçimin kabul edilip edilmeyeceği ancak Change denendiğinde belli
	// oluyor. Arayüz bunu red mesajıyla karşılıyor.
	AvailableCarriers(ctx context.Context, creds map[string]string,
		o *domain.Order, p *domain.Package) ([]CargoCarrier, error)

	// ChangeCarrier, paketin taşıyıcısını değiştirir.
	//
	// HATA SINIFLANDIRMASI ADAPTER'IN İŞİ: HTTP kodunu yalnız o görüyor.
	// Yukarı apperr ile çıkıyor ve çağıran üç durumu ayırt edebiliyor:
	// pazaryeri kabul etmedi, çok sık denendi, ulaşılamadı. Ayrılması
	// şart — birinde kullanıcı başka firma seçmeli, diğerinde beklemeli.
	ChangeCarrier(ctx context.Context, creds map[string]string,
		o *domain.Order, p *domain.Package, carrier CargoCarrier) error
}

// ClaimFetcher, iade taleplerini AYRI BİR KAYNAKTAN okuyan adapter.
//
// OPSİYONEL port: yalnız iadeyi paketin durumundan ayrı tutan pazaryerleri
// uyguluyor. Hepsiburada, N11 ve Pazarama uygulamıyor — onlarda iade
// normal çekme turunda bir statü olarak geliyor ve ek uç gerekmiyor.
//
// Niçin gerekli: Trendyol'da iade paketin statüsü değil, kendi kimliği ve
// kendi yaşam döngüsü olan ayrı bir kayıt. Müşteri iade butonuna bastığı
// an paketin durumu hâlâ "teslim edildi"; paket "iade" olduğunda iş çoktan
// bitmiş oluyor. Kullanıcının "bu sipariş hâlâ bende mi" sorusuna cevap
// alması talebin açıldığı an başlıyor, paketin fiziksel dönüşünde değil.
//
// Dönen tip PackageStatusReport: iade talebi de bir durum bildirimi, tek
// farkı yanında bir cevap süresi getirmesi.
type ClaimFetcher interface {
	// FetchClaims, verilen aralıkta değişen iade taleplerini verir.
	//
	// Bulunamayan paket HATA DEĞİL: talep bizim defterimizde olmayan bir
	// siparişe ait olabilir (bağlantıdan önceki sipariş).
	FetchClaims(ctx context.Context, sellerID string, creds map[string]string,
		w SyncWindow) ([]PackageStatusReport, error)
}

// LineFiller, KALEMSİZ paketlerin ürün bilgisini tamamlayan adapter.
//
// OPSİYONEL port: yalnız durum uçlarından kalemsiz kayıt doğuran
// pazaryerleri uyguluyor. Trendyol ve Pazarama uygulamıyor — oralarda
// paketler zaten kalemleriyle geliyor.
//
// Niçin OrderFetcher'a eklenmedi: o arayüzü uygulayan dört adapter'ın
// üçünün bu metoda ihtiyacı yok. Arayüz ayrımı ilkesi (SOLID'in I'si):
// kimse kullanmadığı metodu uygulamak zorunda kalmasın.
type LineFiller interface {
	// FillLines, verilen sipariş numaralarının kalemlerini getirir.
	//
	// Niçin *domain.Order DEĞİL: Upsert yolu paketi PAZARYERİ PAKET
	// NUMARASIYLA eşliyor. Ayrıntı ucu paket numarası taşımıyor, bu
	// yüzden Upsert eşleşme bulamayıp var olanın YANINA ikinci bir paket
	// ekliyordu — kalemsiz satır duruyor, bir de kalemli kopyası
	// çıkıyordu. Kalemler bu yüzden sipariş numarasına bağlı dönüyor ve
	// depo onları var olan kalemsiz pakete yazıyor.
	//
	// Bulunamayan numara HATA DEĞİL: sipariş pazaryerinde de olmayabilir.
	FillLines(ctx context.Context, sellerID string, creds map[string]string,
		orderNos []string) ([]LineFill, error)
}

// LineFill, bir siparişin ayrıntı ucundan gelen bilgisi.
type LineFill struct {
	MarketplaceOrderNo string
	Lines              []domain.OrderLine
	// Customer, ayrıntı ucu müşteriyi de veriyorsa dolu. Durum ucundan
	// doğan sipariş müşterisiz kurulmuştu; burada tamamlanıyor.
	Customer domain.Customer

	// OrderedAt, siparişin GERÇEK tarihi.
	//
	// Niçin burada: durum uçları sipariş tarihi taşımıyor, bu yüzden o
	// uçlardan kurulan sipariş "şimdi" tarihiyle doğuyor ve panelde
	// bugün verilmiş gibi görünüyor. Ayrıntı ucu gerçek tarihi veriyor;
	// kalemlerle birlikte o da düzeltiliyor.
	OrderedAt time.Time
}

// PreparedPackage, hazırlık sonrası pazaryerinden dönen bilgi.
type PreparedPackage struct {
	MarketplacePackageID string
	CargoCode            string
	Carrier              string
	TrackingNo           string
}

// PackagePreparer, hazırlığı pazaryerine bildiren adapter.
//
// OPSİYONEL port: yalnız bunu gerektiren pazaryerleri uygular. Trendyol
// uygulamaz — orada hazırlık tamamen bizim kaydımızdır.
type PackagePreparer interface {
	// Prepare, paketi pazaryerinde gönderime hazır hâle getirir.
	// İDEMPOTENT olmalı: paket zaten hazırsa hata vermeyip mevcut bilgiyi
	// döndürür.
	Prepare(ctx context.Context, creds map[string]string, o *domain.Order, p *domain.Package) (PreparedPackage, error)

	// Unpack, pazaryerindeki paketi bozar. Zaten bozuksa idempotent olmalı.
	Unpack(ctx context.Context, creds map[string]string, o *domain.Order, p *domain.Package) error
}

// --- Diğer modüller (ADR-0012 gateway) ---

// Seller, sipariş panelinin satıcı sekmesi.
type Seller struct {
	ID           string
	ChannelName  string // kanal satıcı adı; sekmede yazan ad
	Title        string // unvan; kanal satıcı adı boşsa kullanılır
	IsOwner      bool
	Marketplaces []domain.Marketplace
	// Active, iş ortağının pasife alınmamış olduğu. Pasif iş ortağı panelde
	// görünmeye devam ediyor (eski siparişleri okunabilsin) ama senkron
	// turu onun adına pazaryerine GİTMİYOR.
	Active bool
}

// SellerDirectory, satıcı listesini iki modülün kesişiminden kuran gateway.
// partners kanal satıcı adını, account doğrulanmış bağlantıyı veriyor.
type SellerDirectory interface {
	// ListSellers, pazaryeri bağlantısı olan iş ortaklarını döner. Firma
	// kaydı her zaman ilk sırada.
	ListSellers(ctx context.Context) ([]Seller, error)

	// Credentials, bir satıcının bir pazaryerindeki kimlik bilgilerini
	// çözer. Bağlantı yoksa NotFound döner.
	Credentials(ctx context.Context, sellerID string, mp domain.Marketplace) (map[string]string, error)
}

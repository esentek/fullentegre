// ROL:     INBOUND PORT
//          "Siparişleri çek" komutu ve handler'ı. Zamanlayıcı bunu çağırıyor
//          (ADR-0023); kullanıcı tetiklemiyor.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"
	"fmt"
	"time"

	"fullentegre/modules/order/internal/application"
	"fullentegre/modules/order/internal/domain"
	"fullentegre/pkg/apperr"
)

// SyncOrdersRequest, bir satıcı–pazaryeri çiftinin çekme turu.
type SyncOrdersRequest struct {
	SellerID    string
	Marketplace domain.Marketplace

	// ClosedOnly, turun KAPALI siparişleri mi kovaladığı.
	//
	// İki tur var ve ikisi aynı handler'ı çağırıyor; fark yalnız pencerede
	// (ADR-0023). Açık tur 10 saniyede bir son değişiklikleri alıyor;
	// kapalı tur 60 saniyede bir, en eski AÇIK siparişimize kadar inip
	// "bu arada kargoya mı verildi, iptal mi edildi" diye soruyor.
	//
	// Kapalı tur açık siparişimiz yoksa HİÇ istek atmıyor: sorulacak bir
	// şey yok (ADR-0023, kural 5).
	ClosedOnly bool
}

// SyncOrdersResult, turun özeti. Zamanlayıcı bunu loglayıp devam ediyor.
type SyncOrdersResult struct {
	Fetched int
	// Failed, yazılamayan siparişlerin numaraları. Tur bir siparişte
	// takılıp durmuyor; çağıran (composition root) bunları loglayıp devam
	// ediyor. Log application/ katmanında yapılamaz: altyapı kütüphanesi
	// import etmek bu katmanın kuralına aykırı (ADR-0006).
	Failed []string

	// HasMore, aynı çift için hemen devam edilmesi gerekip gerekmediği.
	// İki sebebi var: N11 statü başına tur atıyor, ve uzun pencere
	// dilimlere bölündüğünde bir turda hepsi bitmiyor.
	HasMore bool

	// Skipped, turun hiç istek atmadan döndüğü. Kapalı sipariş turu açık
	// siparişimiz yokken böyle dönüyor.
	Skipped bool

	// MissingSkipped, kayıp paket tespitinin ÇALIŞTIRILAMADIĞI.
	//
	// Tespit açıkken (FullOpenListing) ama adapter kapsadığı aralığı
	// bildirmemişken oluyor. Atlamak doğru karar — sınırsız tespit canlı
	// siparişi iptal eder — ama sessiz kalmamalı: adapter'da düzeltilmesi
	// gereken bir eksik var demektir. Çağıran bunu log'a yazıyor;
	// application/ katmanı log kütüphanesi import edemez (ADR-0006).
	MissingSkipped bool
}

// firstConnectWindow, pazaryeri geçmiş sınırını beyan etmediğinde
// kullanılan öntanımlı. Kısa tutuluyor: beyan etmeyen adapter'da geniş
// pencere istemek ilk açılışta gereksiz yük.
const firstConnectWindow = 7 * 24 * time.Hour

// overlapMargin, pencere başının geriye çekildiği pay.
//
// Niçin var: imleç yazıldığı an ile pazaryerinin o siparişi listeye
// koyduğu an aynı değil. Pay olmazsa tam sınırda duran sipariş iki turun
// arasına düşüp hiç görünmüyor. Tekrar işlemek zararsız (ADR-0019).
const overlapMargin = 5 * time.Minute

// SyncOrdersHandler, bir çekme turunu yürütür.
type SyncOrdersHandler struct {
	repo     application.OrderRepository
	fetchers map[domain.Marketplace]application.OrderFetcher
	// fillers, kalemsiz paketlerin ürününü tamamlayabilen pazaryerleri.
	// OPSİYONEL: tablonun dışında kalan pazaryeri tamamlama yapmıyor.
	fillers map[domain.Marketplace]application.LineFiller
	// claims, iadeyi AYRI BİR KAYNAKTAN bildiren pazaryerleri.
	// OPSİYONEL: diğerlerinde iade normal çekme turunda statü olarak
	// geliyor ve ek uç gerekmiyor.
	claims  map[domain.Marketplace]application.ClaimFetcher
	sellers application.SellerDirectory
}

func NewSyncOrdersHandler(
	repo application.OrderRepository,
	fetchers map[domain.Marketplace]application.OrderFetcher,
	fillers map[domain.Marketplace]application.LineFiller,
	claims map[domain.Marketplace]application.ClaimFetcher,
	sellers application.SellerDirectory,
) *SyncOrdersHandler {
	return &SyncOrdersHandler{
		repo: repo, fetchers: fetchers, fillers: fillers,
		claims: claims, sellers: sellers,
	}
}

// Handle, bir turu yürütür.
//
// ADR-0023'ün kuralları:
//
//	3  Ilerleme SAYFA SAYFA yazilir, tur sonunda degil
//	   -> imlec adapter'in TAMAMLADIGI dilimin sonunda duruyor;
//	      yarida kalan tur sonraki turda kaldigi yerden devam ediyor
//	5  Kapali siparis penceresi KENDI en eski acik siparisimize bagli
//	   -> OldestOpenOrderedAt; acik siparis yoksa istek atilmiyor
//	6  Boslugu telafi
//	   -> handler aralgi veriyor, adapter dilimliyor
//
// Bir pazaryerindeki arıza diğerlerini durdurmuyor: hata döndürülüyor,
// zamanlayıcı loglayıp sıradaki çifte geçiyor.
func (h *SyncOrdersHandler) Handle(ctx context.Context, req *SyncOrdersRequest) (*SyncOrdersResult, error) {
	if req.SellerID == "" {
		return nil, apperr.Invalid("sync.seller_required", "satıcı kimliği boş olamaz")
	}

	fetcher, ok := h.fetchers[req.Marketplace]
	if !ok {
		return nil, apperr.Invalid("sync.unsupported_marketplace",
			fmt.Sprintf("%s için sipariş çekme tanımlı değil", req.Marketplace))
	}

	job := "orders"
	if req.ClosedOnly {
		job = "closed-orders"
	}

	cursor, err := h.repo.LoadCursor(ctx, req.SellerID, req.Marketplace, job)
	if err != nil {
		return nil, err
	}

	// En eski açık sipariş: kapanması gereken aralığın gerçek dibi.
	oldest, err := h.repo.OldestOpenOrderedAt(ctx, req.SellerID, req.Marketplace)
	if err != nil {
		return nil, err
	}

	// Kapalı SİPARİŞ listesi yalnız açık siparişimiz varken soruluyor;
	// yoksa sorulacak bir şey yok.
	fetchOrders := !req.ClosedOnly || !oldest.IsZero()

	// İADE TALEBİ AÇIK SİPARİŞTEN BAĞIMSIZ.
	//
	// İade talepleri TESLİM EDİLMİŞ siparişlere ait. Satıcı işini bitirip
	// açık siparişi sıfırlandığında da müşteri iade açabiliyor; "açık
	// siparişin yoksa sorma" kuralı buraya uygulanırsa o talepler hiç
	// görünmez. Bu yüzden iadenin kendi imleci ve kendi penceresi var
	// (design.md bölüm 8).
	_, hasClaimFetcher := h.claims[req.Marketplace]
	fetchClaims := hasClaimFetcher && req.ClosedOnly

	if !fetchOrders && !fetchClaims {
		// Hiçbir iş yok; kimlik bilgisi bile çözülmüyor.
		return &SyncOrdersResult{Skipped: true}, nil
	}

	creds, err := h.sellers.Credentials(ctx, req.SellerID, req.Marketplace)
	if err != nil {
		return nil, err
	}

	var claimErr error
	var claimsApplied int
	if fetchClaims {
		claimsApplied, claimErr = h.syncClaims(ctx, req, creds)
	}

	if !fetchOrders {
		// Yalnız iade soruldu; sipariş listesi için sorulacak bir şey yok.
		return &SyncOrdersResult{Fetched: claimsApplied, Skipped: true}, claimErr
	}

	caps := fetcher.Capabilities()
	w := h.window(caps, cursor, oldest, time.Now().UTC())

	// HATA HEMEN DÖNDÜRÜLMÜYOR: adapter uzun pencereyi dilimlere bölüyor ve
	// üçüncü dilimde patlasa bile ilk ikisinin siparişlerini elinde
	// döndürüyor. Burada erken çıkılsa o siparişler ve tamamlanan dilimlerin
	// ilerlemesi çöpe giderdi; her turda baştan başlanırdı.
	res, fetchErr := fetcher.Fetch(ctx, req.SellerID, creds, w)

	// Siparişler tek tek yazılıyor: biri patlarsa diğerleri yazılmış kalsın.
	// Aynı sipariş tekrar geldiğinde çoğalmıyor (depo idempotent).
	saved := 0
	var failed []string
	for _, o := range res.Orders {
		if err := h.repo.Upsert(ctx, o); err != nil {
			// Bir siparişin yazılamaması turu durdurmuyor.
			failed = append(failed, o.MarketplaceOrderNo())
			continue
		}
		saved++
	}

	// KAYIP PAKET TESPİTİ — yalnız TUR TEMİZ BİTTİYSE.
	//
	// Bazı pazaryerleri iptal edilen siparişi hiçbir uçta döndürmüyor;
	// paket yalnız listelerden kayboluyor (Hepsiburada'nın belgesi:
	// "/packages/.../cancelled uç noktası yoktur"). O paket bizde son
	// görüldüğü durumda sonsuza kadar kalıyordu.
	//
	// HATALI TURDA ÇAĞRILMIYOR: tur yarıda kaldıysa elimizdeki liste
	// eksiktir ve görülmeyen her paket kayıp sayılırdı. Bir ağ hatası
	// yüzünden bütün siparişleri iptal etmek, kaybolan siparişten çok
	// daha kötü.
	//
	// Kapalı turda da çalışmıyor: o tur yalnız kapalı listeleri soruyor,
	// açık paketlerin orada görünmemesi normal.
	//
	// VE YALNIZ LİSTESİ EKSİKSİZ OLAN PAZARYERİNDE. Tespit "listede
	// yoksa pazaryerinde de yok" varsayımına dayanıyor; tarih
	// penceresiyle sorulan uçta yokluk "son pencerede değişmedi"
	// demek. Üç gündür değişmemiş açık bir paket pencereye girmiyor ama
	// pazaryerinde duruyor — onu iptal etmek kullanıcının hazırladığı
	// paketi yok etmek olurdu. Kararı yetenek beyanı veriyor.
	//
	// VE YALNIZ TURUN SORDUĞU ARALIKTA. Beyan tek başına yetmiyor: bir
	// kez yanlış beyan edildi ve canlı bir sipariş iptal edildi. İkinci
	// koşul ölçülmüş bir değere dayanıyor — adapter'ın gerçekten
	// sorduğu en eski tarihe. CoveredSince sıfırsa tespit hiç
	// çalıştırılmıyor ve atlandığı yazılıyor; sessiz atlama, hatanın
	// bir daha fark edilmemesi demek olurdu.
	missingSkipped := false
	if fetchErr == nil && !req.ClosedOnly && caps.FullOpenListing {
		if res.CoveredSince.IsZero() {
			missingSkipped = true
		} else if _, err := h.repo.MarkMissing(ctx, req.SellerID, req.Marketplace,
			seenPackages(res.Orders, res.Reports),
			res.CoveredSince, time.Now().UTC()); err != nil {
			return nil, err
		}
	}

	// İade talepleri yukarıda, kendi penceresiyle çekildi. Hatası burada
	// birleşiyor: sipariş turu başarılı olsa bile iade ucu patladıysa
	// çağıran bunu görmeli.
	if claimErr != nil && fetchErr == nil {
		fetchErr = claimErr
	}
	saved += claimsApplied

	// Kalemsiz durum bildirimleri siparişlerden SONRA uygulanıyor: aynı
	// turda hem yeni paket gelip hem onun durumu bildirilmiş olabilir ve
	// bildirimin var olan kaydı bulması gerekiyor.
	if len(res.Reports) > 0 {
		changed, err := h.repo.ApplyStatusReports(ctx,
			req.SellerID, req.Marketplace, res.Reports)
		if err != nil {
			return nil, err
		}
		saved += changed
	}

	// Kalemsiz paketlerin ürün bilgisi tamamlanıyor.
	//
	// Durum uçlarından doğan paketler kalemsiz oluyor; panelde satır var
	// ama ürün sütunu boş. Pazaryeri ayrıntı ucu sunuyorsa eksikler tur
	// başına birkaç tane kapatılıyor. Tamamlanan bir daha sorulmuyor
	// (sorgu yalnız kalemsizleri veriyor), yani iş kendiliğinden bitiyor.
	//
	// Hata turu DÜŞÜRMÜYOR: bu bir tamamlama, çekmenin kendisi değil.
	//
	// Hangi pazaryerinin tamamlama yaptığına BEYAN karar veriyor; eskiden
	// adapter'ın tipine bakılıyordu (fetcher.(LineFiller)). Tipe bakmak
	// "bu nesne şunu da yapabiliyor mu" sorusunu kodun kendisine
	// sordurmaktı; artık composition root açıkça söylüyor.
	if filler, ok := h.fillers[req.Marketplace]; ok {
		if err := h.fillMissingLines(ctx, req, creds, filler); err != nil && fetchErr == nil {
			fetchErr = err
		}
	}

	// İmleç EN SON yazılıyor. Yazma yarıda kalırsa imleç ilerlemiyor ve
	// sonraki tur aynı pencereyi yeniden istiyor — tekrar işlemek zararsız
	// (ADR-0019).
	//
	// LastSynced sıfırsa zamanda ilerleme yok demektir (FetchResult'taki
	// sözleşme): var olan korunuyor, "şimdi"ye atlatılmıyor.
	next := cursor
	if !res.Cursor.LastSynced.IsZero() {
		next.LastSynced = res.Cursor.LastSynced
	}
	next.State = res.Cursor.State
	if err := h.repo.SaveCursor(ctx, req.SellerID, req.Marketplace, job, next); err != nil {
		return nil, err
	}

	out := &SyncOrdersResult{
		Fetched: saved, Failed: failed, HasMore: res.HasMore,
		MissingSkipped: missingSkipped,
	}
	if fetchErr != nil {
		// Yazılanlar ve ilerleme saklandı; hata şimdi bildiriliyor. Kalan
		// dilim var, bu yüzden devam edilmesi gerekiyor.
		out.HasMore = true
		return out, fetchErr
	}
	return out, nil
}

// seenPackages, bir turda pazaryerinden DÖNEN paket numaralarını
// toplar.
//
// İki kaynaktan: tam gövdeli siparişlerin paketleri ve kalemsiz durum
// bildirimleri. İkisi de "bu paket pazaryerinde hâlâ var" demek.
//
// Numarası olmayan paket listeye girmiyor; kayıp tespiti zaten onları
// aday saymıyor.
func seenPackages(orders []*domain.Order,
	reports []application.PackageStatusReport) []string {
	out := make([]string, 0, len(orders)+len(reports))
	for _, o := range orders {
		for _, p := range o.Packages() {
			if pkgNo := p.MarketplacePackageID(); pkgNo != "" {
				out = append(out, pkgNo)
			}
		}
	}
	for _, r := range reports {
		if r.MarketplacePackageID != "" {
			out = append(out, r.MarketplacePackageID)
		}
	}
	return out
}

// claimsJob, iade talebi turunun imleç defterindeki adı. Kapalı sipariş
// turundan AYRI bir defter: ikisi aynı imleci paylaşsa, sipariş turunun
// ilerlemesi iadenin penceresini kapatırdı.
const claimsJob = "claims"

// claimsFirstWindow, iade imleci hiç yazılmamışken geriye bakılan süre.
//
// Niçin sipariş turundan kısa: iade talebinin ömrü günlerle ölçülüyor
// (Trendyol'da 48 saatte otomatik kabul). Aylar öncesine bakmanın faydası
// yok; ilk bağlantıda bir aylık geçmiş yeterli.
const claimsFirstWindow = 30 * 24 * time.Hour

// syncClaims, iade taleplerini KENDİ penceresiyle çeker ve uygular.
//
// Açık sipariş şartı YOK: iade talepleri teslim edilmiş siparişlere ait
// ve satıcının açık siparişi kalmadığında da gelebiliyor (design.md
// bölüm 8).
//
// Dönen sayı: durumu değişen paket adedi.
func (h *SyncOrdersHandler) syncClaims(
	ctx context.Context, req *SyncOrdersRequest, creds map[string]string,
) (int, error) {
	cf, ok := h.claims[req.Marketplace]
	if !ok {
		return 0, nil
	}

	cursor, err := h.repo.LoadCursor(ctx, req.SellerID, req.Marketplace, claimsJob)
	if err != nil {
		return 0, err
	}

	now := time.Now().UTC()
	since := cursor.LastSynced
	if since.IsZero() {
		since = now.Add(-claimsFirstWindow)
	} else {
		since = since.Add(-overlapMargin)
	}

	reports, fetchErr := cf.FetchClaims(ctx, req.SellerID, creds,
		application.SyncWindow{Since: since, Until: now, State: cursor.State})

	// Hata olsa bile eldeki bildirimler uygulanıyor: uç sayfaların bir
	// kısmını vermiş olabilir.
	changed := 0
	if len(reports) > 0 {
		changed, err = h.repo.ApplyStatusReports(ctx,
			req.SellerID, req.Marketplace, reports)
		if err != nil {
			return 0, err
		}
	}

	// İmleç YALNIZ tur tamamlandıysa ilerliyor. Yarıda kalan tur imleci
	// ilerletirse atlanan talepler bir daha hiç sorulmaz (ADR-0023).
	if fetchErr == nil {
		if err := h.repo.SaveCursor(ctx, req.SellerID, req.Marketplace, claimsJob,
			application.SyncCursor{LastSynced: now}); err != nil {
			return changed, err
		}
	}
	return changed, fetchErr
}

// lineFillBatchSize, bir turda kalemi tamamlanmaya çalışılan sipariş
// sayısı.
//
// Niçin sınırlı: her eksik sipariş AYRI bir istek. Yüzlerce eksik varsa
// hepsini tek turda denemek pazaryerinin hız sınırını yiyor ve asıl çekme
// turunu geciktiriyor. Eksikler turlara yayılıyor; tamamlanan bir daha
// sorulmadığı için iş kendiliğinden bitiyor.
const lineFillBatchSize = 10

// fillMissingLines, kalemsiz paketlerin ürün bilgisini tamamlar.
func (h *SyncOrdersHandler) fillMissingLines(
	ctx context.Context, req *SyncOrdersRequest,
	creds map[string]string, filler application.LineFiller,
) error {
	missing, err := h.repo.LineLessOrderNos(ctx,
		req.SellerID, req.Marketplace, lineFillBatchSize)
	if err != nil || len(missing) == 0 {
		return err
	}

	fills, fillErr := filler.FillLines(ctx, req.SellerID, creds, missing)

	// Hata olsa bile gelenler yazılıyor: uçların bir kısmı cevap vermiş
	// olabilir.
	if len(fills) > 0 {
		if _, err := h.repo.FillPackageLines(ctx,
			req.SellerID, req.Marketplace, fills); err != nil {
			return err
		}
	}
	return fillErr
}

// window, kapanması gereken aralığı kurar.
//
// Aralığın başı ÜÇ dayanaktan en erkeni:
//
//	imlec        -> "en son buraya kadar gelmistim"
//	en eski acik -> "bu siparisin akibetini hala bilmiyorum"
//	ilk baglanti -> ikisi de yoksa pazaryerinin izin verdigi gecmis
//
// İmleçle yetinilmiyor: imleç dün akşama kadar gelmiş olabilir ama üç
// haftalık açık siparişimiz hâlâ duruyorsa onun durumu sorulmadan tur
// tamamlanmış sayılmaz. En eskisini almak bu yüzden.
//
// Üst sınır pazaryerinin beyanı: daha eskisi istenemez, çünkü pazaryeri
// zaten reddediyor.
func (h *SyncOrdersHandler) window(
	caps application.Capabilities, cursor application.SyncCursor,
	oldest, now time.Time,
) application.SyncWindow {
	since := cursor.LastSynced
	if !oldest.IsZero() && (since.IsZero() || oldest.Before(since)) {
		since = oldest
	}

	history := caps.MaxHistory
	if history <= 0 {
		history = firstConnectWindow
	}
	floor := now.Add(-history)

	switch {
	case since.IsZero():
		// İlk bağlantı: ne imleç ne açık sipariş var.
		since = floor
	case since.Before(floor):
		// Pazaryerinin izin verdiğinden eski istenemez.
		since = floor
	default:
		since = since.Add(-overlapMargin)
	}

	return application.SyncWindow{Since: since, Until: now, State: cursor.State}
}

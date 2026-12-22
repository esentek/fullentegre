// ROL:     INBOUND PORT
//          İlanın pazaryerindeki durumunu BİZİM kodumuzla sorar ve ham
//          statüyü yazar (change 20 · 6.6).
// KALIP:   Command Handler (CQRS) — DURUM DEĞİŞTİRİYOR

package command

import (
	"context"
	"time"

	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/domain"
)

// reconcileBatchSize, tek turda bakılacak azami ilan.
const reconcileBatchSize = 25

// reconcileTier, ilanın yaşına göre sorgu aralığı.
//
// ARALIK İLANIN YAŞINA GÖRE SEYRELİYOR (change 20 · 6.6). Gerekçe:
// hiçbir pazaryeri onay süresini belgelemiyor, bu yüzden ilk günlerde
// sık bakmaktan başka yol yok. Aylardır duran bir ilanı aynı sıklıkta
// sormak ise boşuna istek — hız sınırı o isteklerle doluyor ve gerçekten
// yeni olan ilan sıra bekliyor.
type reconcileTier struct {
	// olderThan, ilanın bu yaştan büyük olması.
	olderThan time.Duration

	// interval, o yaştaki ilanın ne sıklıkta sorulacağı.
	interval time.Duration
}

// reconcileTiers, yaş eşikleri. BÜYÜKTEN KÜÇÜĞE sıralı; ilk uyan eşik
// kazanıyor.
var reconcileTiers = []reconcileTier{
	{olderThan: 30 * 24 * time.Hour, interval: 24 * time.Hour},
	{olderThan: 7 * 24 * time.Hour, interval: 6 * time.Hour},
	{olderThan: 24 * time.Hour, interval: time.Hour},
	{olderThan: 0, interval: 15 * time.Minute},
}

// reconcileInterval, ilanın yaşına düşen sorgu aralığını verir.
func reconcileInterval(created, now time.Time) time.Duration {
	age := now.Sub(created)
	for _, t := range reconcileTiers {
		if age >= t.olderThan {
			return t.interval
		}
	}
	return reconcileTiers[len(reconcileTiers)-1].interval
}

// reconcileDue, ilanın şimdi sorulup sorulmayacağını söyler.
//
// HİÇ OKUNMAMIŞ İLAN HER ZAMAN SIRADA: statüsü bilinmeyen bir ilan
// ekranda boş görünüyor.
func reconcileDue(p domain.ChannelPublication, now time.Time) bool {
	if p.ExternalStatusAt == nil {
		return true
	}
	return now.Sub(*p.ExternalStatusAt) >=
		reconcileInterval(p.CreatedAt, now)
}

// ReconcileListingsHandler, ilanların ham statüsünü tazeler.
//
// İKİNCİ DÖNGÜ (ADR-0054 §2 · design.md kararı 2). Takip anahtarı
// saatler yaşıyor, onay süreci günler sürüyor ve dört pazaryerinde de
// onay süresi belgelenmemiş. Ürünün onaylanıp onaylanmadığı anahtardan
// ÖĞRENİLEMİYOR; n11 belgesi bunu açıkça yazıyor.
//
// BU DÖNGÜ HİÇ BİTMİYOR: ilan yayından kalktığında, kilitlendiğinde ya
// da kara listeye düştüğünde de haber buradan geliyor.
type ReconcileListingsHandler struct {
	publications application.ChannelPublicationRepository

	// credentials, İLANIN SAHİBİ SATICININ kimliğini veriyor: ilan o
	// satıcının mağazasında duruyor ve başka bir hesapla sorulduğunda
	// "ürün bulunamadı" dönüyor — bu da ekranda ilanın silindiği gibi
	// görünürdü.
	credentials application.PartnerMarketplaceCredentials

	readers map[string]application.ChannelListingReader

	clock Clock
}

func NewReconcileListingsHandler(
	publications application.ChannelPublicationRepository,
	credentials application.PartnerMarketplaceCredentials,
	readers []application.ChannelListingReader,
	clock Clock,
) *ReconcileListingsHandler {

	byChannel := make(map[string]application.ChannelListingReader,
		len(readers))
	for _, r := range readers {
		if r != nil {
			byChannel[r.Channel()] = r
		}
	}
	return &ReconcileListingsHandler{
		publications: publications, credentials: credentials,
		readers: byChannel, clock: clock,
	}
}

// Handle, bir tur mutabakat yapar.
//
// BİR İLANIN HATASI TURU DURDURMUYOR: kalan ilanlara bakılmaya devam
// ediliyor. Durdursaydı tek bir bozuk kayıt bütün mutabakatı kilitlerdi
// ve hiçbir ilanın durumu tazelenmezdi.
func (h *ReconcileListingsHandler) Handle(ctx context.Context) error {
	now := h.clock.Now()

	rows, err := h.publications.DueForReconcile(ctx, reconcileBatchSize)
	if err != nil {
		return err
	}

	// KİMLİK BİLGİSİ SATICI × KANAL BAŞINA BİR KEZ OKUNUYOR.
	//
	// SATICI DA ANAHTARIN PARÇASI: ilan o satıcının mağazasında
	// duruyor ve başka bir hesapla sorulduğunda "ürün bulunamadı"
	// dönüyor — ekranda ilanın silindiği gibi görünürdü (ADR-0048).
	//
	// ÖNBELLEK, çünkü şifre çözmeyi yirmi beş kez yapmanın anlamı yok.
	credsByTarget := map[string]map[string]string{}

	for i := range rows {
		if err := ctx.Err(); err != nil {
			return err
		}
		p := rows[i]
		if !reconcileDue(p, now) {
			continue
		}
		reader, known := h.readers[p.Channel]
		if !known {
			continue
		}

		anahtar := p.TargetPartnerID + "|" + p.Channel
		creds, cached := credsByTarget[anahtar]
		if !cached {
			c, err := h.credentials.ForPartner(ctx, p.TargetPartnerID,
				p.Channel)
			if err != nil {
				// BAĞLANTI YOKSA O HEDEF ATLANILIYOR: kullanıcı
				// bağlantıyı silmiş olabilir. Hata yazmak, ilanın
				// pazaryerindeki durumunu "hata" göstermek olurdu.
				credsByTarget[anahtar] = nil
				continue
			}
			creds = c
			credsByTarget[anahtar] = c
		}
		if creds == nil {
			continue
		}

		state, err := reader.ReadByCode(ctx, creds, p.Values.Barcode,
			p.Values.MerchantSKU)
		if err != nil {
			// SORGULANAMADI: statü OLDUĞU GİBİ BIRAKILIYOR, hata
			// metnine yazılıyor. Statüyü silmek, çalışan bir ilanı
			// ekranda durumsuz göstermek olurdu.
			p.LastError = err.Error()
			stamp := now
			p.ExternalStatusAt = &stamp
			_ = h.publications.SaveState(ctx, p.SellerID, p)
			continue
		}
		if state == nil {
			// İLAN PAZARYERİNDE YOK.
			//
			// Statü BOŞALTILIYOR ve sebep yazılıyor: ilan silinmiş ya
			// da hiç açılmamış olabilir. Eski statüyü bırakmak,
			// olmayan bir ilanı "satışta" göstermek olurdu.
			//
			// BAŞLIK BOŞ GEÇİLİYOR VE ESKİSİ KALIYOR: cevap yok, o
			// yüzden okunmuş bir başlık da yok. Silmek, kullanıcının
			// "pazaryerinde ne yazıyordu" sorusunun cevabını atmak
			// olurdu — oysa ilanın kaybolduğunu anlamak için tam
			// olarak o metne bakıyor.
			p.MarkExternalState("", "", "", []string{
				"İlan pazaryerinde bulunamadı.",
			}, nil, nil, now)
			_ = h.publications.SaveState(ctx, p.SellerID, p)
			continue
		}

		// BAŞLIK BURADAN GELİYOR: ilan zaten soruldu ve pazaryerinin
		// kendi başlığı o cevabın içindeydi. Ayrı bir çağrı yok.
		p.MarkExternalState(state.ExternalID, state.Status, state.Title,
			state.Reasons, state.ExtraStatuses, state.Raw, now)
		_ = h.publications.SaveState(ctx, p.SellerID, p)
	}
	return nil
}

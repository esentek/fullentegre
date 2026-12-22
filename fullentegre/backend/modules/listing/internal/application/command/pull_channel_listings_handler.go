// ROL:     INBOUND PORT
//          Pazaryerindeki ilanları çekip bizde karşılığı olmayanları
//          kaydeder ve aday eşleşme dener
//          (change 20 · 11.2, 11.3).
// KALIP:   Command Handler (CQRS) — DURUM DEĞİŞTİRİYOR

package command

import (
	"context"
	"strings"

	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/domain"
)

// pullWriteBatch, tek seferde yazılacak azami ilan.
//
// TOPLU YAZILIYOR ama sayfa sayfa: bir mağazada on binlerce ilan
// olabiliyor ve hepsini belleğe toplayıp tek işlemde yazmak hem
// belleği hem işlem süresini şişirir. Yüz satırlık öbek, gidiş dönüş
// sayısı ile işlem boyu arasında makul bir orta yer.
const pullWriteBatch = 100

// PullChannelListingsHandler, pazaryerlerindeki ilanları çeker.
//
// NEDEN BU İŞ VAR (change 20 · 11): 6.9, 6.10 ve 8.6 bağlanmamış
// ilanların TÜKETİCİSİNİ yazdı — sorgu, elle bağlama komutu, uç,
// ekran. ÜRETİCİSİ yoktu: pazaryerinden ilan çekip kaydeden hiçbir kod
// yolu bulunmuyordu. Mutabakat döngüsü yalnız bizde ZATEN satırı olan
// ilanları tazeliyor, yani bizde karşılığı olmayan bir ilanı hiç
// göremiyor.
//
// KULLANICININ AKIŞI: pazaryerinde yüzlerce ilan var, bizde hiçbiri
// yok. Önce ilanlar çekiliyor, sonra kullanıcı sistemde elle ürün
// açıyor ve ilanı o ürüne bağlıyor. Bağlandığı anda Ana Ürünler ve
// ürün detayı ekranları gerçek veriyle çalışmaya başlıyor.
//
// BU İŞ GÖNDERİM KUYRUĞUNA DOKUNMUYOR: tek satır bile
// `listing.product_dispatches` tablosuna yazmıyor. Yazsaydı otuz
// saniyede bir çalışan gönderim işçisi, pazaryerinde ZATEN duran
// ilanları bir kez daha göndermeye kalkardı.
type PullChannelListingsHandler struct {
	// connections, hangi mağazalardan okunacağını söylüyor.
	connections application.MarketplaceConnections

	// credentials, HEDEF SATICININ kimliğini veriyor: ilan o satıcının
	// mağazasında duruyor ve başka bir hesapla sorulduğunda o mağaza
	// hiç görünmüyor (ADR-0048).
	credentials application.PartnerMarketplaceCredentials

	catalogs map[string]application.ChannelListingCatalog

	// publications, "bu kod zaten bağlı mı" sorusunun kaynağı.
	publications application.ChannelPublicationRepository

	unlinked application.UnlinkedListingRepository

	// pullRuns, turun sonucunu saklıyor.
	//
	// NEDEN GEREKİYOR: ekranda boş listenin iki ayrı sebebi olabiliyor
	// — mağazada gerçekten ilan yok, ya da ilanlar çekilemedi (jeton
	// geçersiz, hesap kısıtlı). Ayrım yapılmazsa kullanıcı
	// pazaryerinde duran ilanları bizde yeniden açmaya kalkıyor.
	pullRuns application.ChannelPullRunRepository

	// variants, aday eşleşmenin kaynağı: kod bizde hangi varyant
	// (change 20 · 11.3).
	variants application.CatalogVariantCodes

	ids application.IDGenerator
}

func NewPullChannelListingsHandler(
	connections application.MarketplaceConnections,
	credentials application.PartnerMarketplaceCredentials,
	catalogs []application.ChannelListingCatalog,
	publications application.ChannelPublicationRepository,
	unlinked application.UnlinkedListingRepository,
	pullRuns application.ChannelPullRunRepository,
	variants application.CatalogVariantCodes,
	ids application.IDGenerator,
) *PullChannelListingsHandler {

	byChannel := make(map[string]application.ChannelListingCatalog,
		len(catalogs))
	for _, c := range catalogs {
		if c != nil {
			byChannel[c.Channel()] = c
		}
	}
	return &PullChannelListingsHandler{
		connections: connections, credentials: credentials,
		catalogs: byChannel, publications: publications,
		unlinked: unlinked, pullRuns: pullRuns,
		variants: variants, ids: ids,
	}
}

// Handle, bir tur çekme yapar.
//
// BİR MAĞAZANIN HATASI TURU DURDURMUYOR: kalan mağazalara bakılmaya
// devam ediliyor. Durdursaydı tek bir bozuk bağlantı bütün çekmeyi
// kilitlerdi ve hiçbir mağazanın ilanları gelmezdi.
//
// SON HATA GERİ DÖNÜYOR: zamanlayıcı onu log'a yazıyor (ADR-0024).
// Hiç dönmeseydi bütün mağazalar başarısız olsa bile tur "temiz"
// görünürdü.
func (h *PullChannelListingsHandler) Handle(ctx context.Context) error {
	sellerID, err := h.connections.OwnerPartnerID(ctx)
	if err != nil {
		return err
	}
	if strings.TrimSpace(sellerID) == "" {
		return domain.ErrOwnerRequired()
	}

	conns, err := h.connections.List(ctx)
	if err != nil {
		return err
	}

	var sonHata error
	for _, conn := range conns {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := h.PullOne(ctx, sellerID, conn); err != nil {
			sonHata = err
		}
	}
	return sonHata
}

// PullOne, TEK bir mağazanın ilanlarını çeker ve tur sonucunu yazar.
//
// HEM ZAMANLAYICI HEM CANLI YENİLEME BUNU ÇAĞIRIYOR: tur döngüsü mağaza
// mağaza bunu işletiyor, ekranın "güncelle" isteği ise tek bir mağaza
// için arka planda (RefreshStoreListingsHandler). Çekme + kayıt mantığı
// iki yolda da aynı olsun diye tek yerde.
//
// ADAPTÖRÜ OLMAYAN KANAL ATLANIYOR: bağlantı var ama o pazaryerinin ilan
// okuma kodu henüz yazılmamış olabilir. Hata yazmak, kullanıcıya
// düzeltemeyeceği bir şey söylemek olurdu; tur kaydı da yazılmıyor.
func (h *PullChannelListingsHandler) PullOne(ctx context.Context,
	sellerID string, conn application.MarketplaceConnection) error {

	catalog, known := h.catalogs[conn.Channel]
	if !known {
		return nil
	}

	okunan, counts, err := h.pullStore(ctx, sellerID, conn, catalog)

	// TURUN SONUCU HER DURUMDA YAZILIYOR, başarıda da hatada da: ekran
	// "en son ne zaman okuduk" ve "neden okuyamadık" sorularını buradan
	// cevaplıyor.
	//
	// HATA METNİ HAM (ADR-0054 §1, §4): pazaryerinin kendi cevabı olduğu
	// gibi saklanıyor — kullanıcı sebebi görmeden bağlantıyı
	// düzeltemiyor.
	h.saveRun(ctx, sellerID, conn, okunan, counts, err)
	return err
}

// saveRun, turun sonucunu kaydeder.
//
// HATA YUTULUYOR: tur kaydı yazılamazsa çekilen ilanlar yine
// duruyor. İkisi ayrı bilgi; kayıt tutulamadı diye ilanları atmanın
// karşılığı yok.
func (h *PullChannelListingsHandler) saveRun(ctx context.Context,
	sellerID string, conn application.MarketplaceConnection,
	okunan int, counts map[string]int, turHatasi error) {

	if h.pullRuns == nil {
		return
	}
	run := domain.ChannelPullRun{
		SellerID:        sellerID,
		Channel:         conn.Channel,
		TargetPartnerID: conn.PartnerID,
		ListingCount:    okunan,
		StatusCounts:    counts,
	}
	if turHatasi != nil {
		run.LastError = turHatasi.Error()
	}
	_ = h.pullRuns.Save(ctx, run)
}

// pullStore, tek bir mağazanın ilanlarını çeker ve yazar.
func (h *PullChannelListingsHandler) pullStore(ctx context.Context,
	sellerID string, conn application.MarketplaceConnection,
	catalog application.ChannelListingCatalog) (int, map[string]int, error) {

	creds, err := h.credentials.ForPartner(ctx, conn.PartnerID,
		conn.Channel)
	if err != nil {
		return 0, nil, err
	}

	// ZATEN BAĞLI OLANLARIN KODLARI BİR KEZ OKUNUYOR.
	//
	// İLAN BAŞINA SORULSAYDI on bin ilan on bin sorgu ederdi. Küme
	// tur başlamadan alınıyor; tur sürerken kullanıcı yeni bir ilan
	// bağlarsa o ilan bu turda gelen kutusuna yazılır ve BİR SONRAKİ
	// turda düşer — hatalı değil, yalnız bir tur gecikmeli.
	published, err := h.publications.PublishedCodes(ctx, sellerID,
		conn.Channel, conn.PartnerID)
	if err != nil {
		return 0, nil, err
	}

	// okunan, MAĞAZADA GÖRÜLEN ilan sayısı — gelen kutusuna yazılan
	// değil. Bizde karşılığı olanlar da sayılıyor: ekranda görünen
	// sayı mağazanın tamamı.
	okunan := 0
	obek := make([]application.ChannelListingRecord, 0, pullWriteBatch)
	bosalt := func() error {
		if len(obek) == 0 {
			return nil
		}
		if err := h.write(ctx, sellerID, conn, obek); err != nil {
			return err
		}
		obek = obek[:0]
		return nil
	}

	if err := catalog.ListAll(ctx, creds,
		func(rec application.ChannelListingRecord) error {
			okunan++
			if zatenBagli(rec, published) {
				// BİZDE KARŞILIĞI VAR: gelen kutusuna yazılmıyor. O
				// satırı mutabakat döngüsü tazeliyor ve aynı ilan iki
				// listede birden görünmüyor.
				return nil
			}
			obek = append(obek, rec)
			if len(obek) < pullWriteBatch {
				return nil
			}
			return bosalt()
		}); err != nil {

		// SAYFALAMA YARIDA KALDI AMA OKUNANLAR YAZILIYOR: ilk üç
		// sayfası gelip dördüncüsü düşen bir mağazada o üç sayfanın
		// atılmasının karşılığı yok. Eksik olan sayfa bir sonraki
		// turda zaten yeniden okunuyor.
		_ = bosalt()
		return okunan, nil, err
	}
	if err := bosalt(); err != nil {
		return okunan, nil, err
	}

	// KOVA SAYILARI: pazaryeri veriyorsa panel sayısını oku. Alınamazsa
	// liste yine duruyor; ekran yerel sayıma düşüyor, tur başarısız
	// sayılmıyor.
	return okunan, h.statusCounts(ctx, creds, catalog), nil
}

// statusCounts, pazaryerinin panel kova sayılarını BEST-EFFORT okur.
//
// KANAL BU PORTU KARŞILAMIYORSA nil: tip doğrulaması tutmazsa (örneğin
// henüz yazılmamış bir pazaryeri) ekran yerel sayıma düşüyor. Hata da
// nil döndürüyor — kova sayısı okunamadı diye çekilen ilanları atmanın
// karşılığı yok.
func (h *PullChannelListingsHandler) statusCounts(ctx context.Context,
	creds map[string]string,
	catalog application.ChannelListingCatalog) map[string]int {

	sc, ok := catalog.(application.ChannelStatusCounts)
	if !ok {
		return nil
	}
	counts, err := sc.StatusCounts(ctx, creds)
	if err != nil {
		return nil
	}
	return counts
}

// zatenBagli, ilanın bizde karşılığı olup olmadığını söyler.
//
// BARKOD YA DA SATICI KODU: ikisinden biri tutuyorsa ilan zaten bizim.
// Yalnız barkoda bakılsaydı, barkodsuz açılmış (yalnız satıcı kodu
// olan) ilanlar her turda yeniden gelen kutusuna yazılırdı.
func zatenBagli(rec application.ChannelListingRecord,
	published map[string]struct{}) bool {

	for _, code := range []string{rec.Barcode, rec.MerchantSKU} {
		if c := strings.TrimSpace(code); c != "" {
			if _, ok := published[c]; ok {
				return true
			}
		}
	}
	return false
}

// write, bir öbek ilanı aday eşleşmesiyle birlikte yazar.
func (h *PullChannelListingsHandler) write(ctx context.Context,
	sellerID string, conn application.MarketplaceConnection,
	records []application.ChannelListingRecord) error {

	rows := make([]domain.UnlinkedListing, 0, len(records))
	for _, rec := range records {
		rows = append(rows, domain.UnlinkedListing{
			ID:              h.ids.NewID(),
			SellerID:        sellerID,
			Channel:         conn.Channel,
			TargetPartnerID: conn.PartnerID,
			ExternalKey:     strings.TrimSpace(rec.ExternalKey),
			ExternalID:      strings.TrimSpace(rec.ExternalID),
			Barcode:         strings.TrimSpace(rec.Barcode),
			MerchantSKU:     strings.TrimSpace(rec.MerchantSKU),
			// HAM VERİ ÇEVRİLMİYOR (ADR-0054 §1, §4): başlık, statü
			// ve sebep pazaryerinin kendi kelimesiyle yazılıyor.
			ListingTitle:   strings.TrimSpace(rec.Title),
			ExternalStatus: strings.TrimSpace(rec.Status),
			// BASKIN AD DIŞINDAKİ BAYRAKLAR: kova sayılarının
			// pazaryerinin kendi paneliyle tutması buna bağlı.
			ExtraStatuses: rec.ExtraStatuses,
			StatusReason:  strings.TrimSpace(rec.Reason),
			Stock:         rec.Stock,
			ListPrice:     rec.ListPrice,
			SalePrice:     rec.SalePrice,
			// GÖRSEL PAZARYERİNDEN: bağlanmamış ilanın bizde ürünü
			// yok, yani Katalog'dan çözülecek bir görsel de yok.
			ImageURL: strings.TrimSpace(rec.ImageURL),
			RawState: rec.Raw,
		})
	}

	if err := h.markCandidates(ctx, sellerID, rows); err != nil {
		return err
	}
	return h.unlinked.UpsertBatch(ctx, rows)
}

// markCandidates, öbekteki ilanlara ADAY eşleşme işaretler
// (change 20 · 11.3).
//
// ADAY, BAĞ DEĞİL. Ekran bu ürünü önceden seçili gösteriyor; bağı
// kullanıcı onaylıyor.
//
// NEDEN OTOMATİK BAĞLANMIYOR: yanlış bağlanan ilan, yanlış ürünün
// stoğunu pazaryerine yazıyor. Barkod başka bir entegratörle açılmış
// ilanlarda bizdekinden farklı olabiliyor; üstelik barkod bizde
// yalnız ÜRÜN İÇİNDE tekil, kurulum genelinde değil — aynı malı iki
// ayrı adla satan iki ürün aynı barkodu taşıyabiliyor. Hatanın bedeli,
// elle onayın bedelinden büyük.
//
// KOD BİRDEN FAZLA VARYANTA DÜŞERSE ADAY GÖSTERİLMİYOR: hangisinin
// doğru olduğunu bilmiyoruz ve rastgele birini önermek, kullanıcıyı
// yanlış onaya yönlendirmek olurdu. O ilan elle bağlanmak üzere
// listede bekliyor.
//
// TEK SORGUDA BÜTÜN ÖBEK: ilan başına sorgu açılsaydı yüz satırlık bir
// öbek iki yüz sorgu ederdi.
func (h *PullChannelListingsHandler) markCandidates(ctx context.Context,
	sellerID string, rows []domain.UnlinkedListing) error {

	if h.variants == nil || len(rows) == 0 {
		return nil
	}

	kodlar := make([]string, 0, len(rows)*2)
	for _, u := range rows {
		kodlar = append(kodlar, u.Codes()...)
	}
	if len(kodlar) == 0 {
		return nil
	}

	matches, err := h.variants.FindByCodes(ctx, sellerID, kodlar)
	if err != nil {
		// ADAY BULUNAMADI DİYE ÇEKME DURMUYOR mu? DURUYOR.
		//
		// Katalog'a hiç ulaşılamadıysa bütün öbek adaysız yazılırdı ve
		// kullanıcı "hiçbiri eşleşmemiş" diye okurdu — oysa eşleşme
		// denenmedi bile. Sessiz yanlış bilgi, bir turun gecikmesinden
		// kötü.
		return err
	}

	// KOD → VARYANT eşlemesi. Aynı kod birden fazla varyanta düşerse
	// değer "belirsiz" olarak işaretleniyor ve o kod aday üretmiyor.
	type aday struct {
		productID string
		variantID string
		belirsiz  bool
	}
	byCode := map[string]aday{}
	ekle := func(code, productID, variantID string) {
		code = strings.TrimSpace(code)
		if code == "" {
			return
		}
		mevcut, varsa := byCode[code]
		if !varsa {
			byCode[code] = aday{productID: productID, variantID: variantID}
			return
		}
		if mevcut.variantID != variantID {
			mevcut.belirsiz = true
			byCode[code] = mevcut
		}
	}
	for _, m := range matches {
		ekle(m.Barcode, m.ProductID, m.VariantID)
		ekle(m.MerchantSKU, m.ProductID, m.VariantID)
	}

	ara := func(code string) (string, string, bool) {
		a, varsa := byCode[code]
		if !varsa || a.belirsiz {
			return "", "", false
		}
		return a.productID, a.variantID, true
	}

	for i := range rows {
		// SIRA BARKOD ÖNCE: barkod ürünün evrensel kimliği, satıcı
		// kodu bizim kendi kodumuz. Kural domain'de.
		rows[i].MatchCandidate(ara, ara)
	}
	return nil
}

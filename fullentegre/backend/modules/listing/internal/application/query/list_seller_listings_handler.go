// ROL:     INBOUND PORT
//          "Satıcı / Pazaryeri Ürünleri" ekranının sorgusu: bir
//          mağazanın ilanları, süzgeç grupları ve sayıları
//          (change 20 · 11).
// KALIP:   Query Handler (CQRS) — YALNIZ OKUYOR

package query

import (
	"context"
	"sort"
	"strings"
	"time"

	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/domain"
)

// ListSellerListingsRequest, bir mağazanın ilanlarını isteme.
type ListSellerListingsRequest struct {
	// SellerID ZORUNLU (ADR-0036): hiçbir sorgu yalnız kanalla
	// çalışmıyor.
	SellerID string `query:"seller_id"`

	// TargetPartnerID, hangi satıcı hesabı. Boşsa bütün hesaplar.
	TargetPartnerID string `query:"target_partner_id"`

	// Channel, hangi pazaryeri. Boşsa bütün pazaryerleri.
	//
	// SÜZGEÇ GRUPLARI KANALA BAĞLI: kanal seçilmemişse gruplar boş
	// dönüyor, çünkü hangi kanalın kova tanımının çizileceği belli
	// değil. Ekran zaten sol kenarda tek pazaryeri seçili çalışıyor.
	Channel string `query:"channel"`

	// StatusFilter, PANEL kovası süzgeci (`&durum=...`).
	//
	// ÜST KOVAYLA SÜZMEK BÜTÜN ALTINI SÜZÜYOR: kullanıcı "Onay
	// Sürecindekiler" seçtiğinde iki çocuğu da görüyor.
	StatusFilter string `query:"durum"`

	// APIStatusFilter, YALNIZ API'DEN dönen eksenin süzgeci
	// (`&api_statu=...`).
	//
	// İKİ GRUP ARASINDA VE MANTIĞI: ikisi birden verilirse ilan
	// ikisine de uymak zorunda. Gruplar birbirinden bağımsız eksenler
	// (Hepsiburada'da bir ilan hem "Satışa Kapalı" hem "Satışa Hazır"
	// olabiliyor) ve kullanıcı kesişimi arıyor.
	APIStatusFilter string `query:"api_statu"`

	// Reasons, SEBEBE göre süzgeç (`&reason=...`, tekrarlanabilir).
	//
	// ARALARINDA VEYA MANTIĞI: kullanıcı onay kutulu listeden birden
	// çok sebep seçiyor ve hepsini birden görmek istiyor.
	//
	// KODU OLAN SEBEP KODUYLA, OLMAYAN METNİYLE süzülüyor; hangisi
	// olduğu yanıttaki `reasons[].code` boş olup olmamasından belli.
	Reasons []string `query:"reason"`

	// Search, ilan başlığında, satıcı kodunda ve barkodda arama.
	Search string `query:"search"`

	// Origin, MENŞE süzgeci (`&origin=...`): "" (tümü) · "firma" ·
	// "dropshipping".
	//
	// SÜZGEÇ GRUPLARINDAN BAĞIMSIZ YENİ BİR EKSEN: kullanıcı önce
	// menşeyi seçiyor, sonra kovalar, sebepler, satır listesi ve sayfa
	// toplamı O MENŞE İÇİNDE sayılıyor. Boş = bütün ilanlar
	// (varsayılan); masaüstü güncellenene kadar eski davranış korunuyor.
	//
	// GEÇERSİZ DEĞER 400: tanınmayan bir menşe `domain.ErrOriginInvalid`
	// ile reddediliyor.
	//
	// AYRIM KURALI application.ListingOrigin'de: satıcı kodu ya da
	// barkod "yt"/"ty"/"tt" parçasını taşıyorsa dropshipping, yoksa
	// firma.
	Origin string `query:"origin"`

	Limit  int `query:"limit"`
	Offset int `query:"offset"`

	// StatusGroup ve StatusDetail, ÜRÜN DETAYI ekranının kullandığı
	// eski süzgeç alanları.
	//
	// KORUNUYOR: satır başına dönen `status_group` / `status_detail`
	// alanlarıyla aynı sözlüğü kullanıyorlar ve o alanlara dokunmadık.
	// `durum` süzgeci bunları kapsıyor; ikisi birden verilirse ikisi
	// de uygulanıyor.
	StatusGroup  string `query:"status_group"`
	StatusDetail string `query:"status_detail"`
}

// ListSellerListingsHandler, bir mağazanın ilanlarını verir.
//
// EKRAN PAZARYERİNİN KENDİ PANELİNİ TAKLİT EDİYOR: kullanıcı Trendyol
// panelinde ne görüyorsa burada da onu görüyor. Kovalar, adları,
// renkleri ve ⓘ metinleri sunucudan geliyor; ekranda pazaryeri adına
// bakan tek bir koşul yok (ADR-0054 §3).
//
// BAĞLI VE BAĞLANMAMIŞ İLANLAR AYNI LİSTEDE: mağazadaki ilan,
// bizde karşılığı olsun olmasın, kullanıcının gözünde aynı şey. Ayrı
// ekranlarda gösterilseydi kullanıcı mağazasının tamamını hiçbir yerde
// göremezdi. Hangisinin bağlı olduğu satırdaki "bağlı ana ürün"
// sütunundan ve üstteki iki sayıdan okunuyor.
//
// TEK OKUMA, DOKUZ SAYI: kovalar `Classify` ile Go tarafında türüyor
// (ham statüden değil, stok ve fiyat sayılarından) ve SQL onları
// `GROUP BY` ile sayamıyor. Mağazanın satırları bir kez okunuyor,
// sayım da süzme de o tek okuma üzerinden yapılıyor. Kova başına
// sorgu açılsaydı dokuz sorgu olurdu ve dokuzu da aynı satırları
// okurdu.
type ListSellerListingsHandler struct {
	publications application.ChannelPublicationRepository
	unlinked     application.UnlinkedListingRepository

	// pullRuns, son çekme turunun sonucu. Nil verilebilir: tur kaydı
	// olmadan da liste gösteriliyor.
	pullRuns application.ChannelPullRunRepository

	// summaries, bağlı ana ürünün adı ve görseli. Nil verilebilir.
	summaries application.CatalogProductSummaries

	sellers application.SellerDirectory

	actions map[string]application.ChannelListingActions

	// origins, kullanıcının elle verdiği menşe kararları. Nil
	// verilebilir: karar yoksa menşe yalnız koddan türüyor.
	origins application.ListingOriginOverrideRepository
}

func NewListSellerListingsHandler(
	publications application.ChannelPublicationRepository,
	unlinked application.UnlinkedListingRepository,
	pullRuns application.ChannelPullRunRepository,
	summaries application.CatalogProductSummaries,
	sellers application.SellerDirectory,
	actions []application.ChannelListingActions,
	origins application.ListingOriginOverrideRepository,
) *ListSellerListingsHandler {

	byChannel := make(map[string]application.ChannelListingActions,
		len(actions))
	for _, a := range actions {
		if a != nil {
			byChannel[a.Channel()] = a
		}
	}
	return &ListSellerListingsHandler{
		publications: publications, unlinked: unlinked,
		pullRuns: pullRuns, summaries: summaries, sellers: sellers,
		actions: byChannel, origins: origins,
	}
}

// Handle, mağazanın ilanlarını, süzgeç gruplarını ve sayılarını verir.
func (h *ListSellerListingsHandler) Handle(ctx context.Context,
	req *ListSellerListingsRequest) (
	*application.SellerListingsPageResponse, error) {

	if strings.TrimSpace(req.SellerID) == "" {
		return nil, domain.ErrOwnerRequired()
	}

	origin := strings.TrimSpace(req.Origin)
	if !validOrigin(origin) {
		return nil, domain.ErrOriginInvalid(req.Origin)
	}

	channel := strings.TrimSpace(req.Channel)
	partnerID := strings.TrimSpace(req.TargetPartnerID)
	search := strings.TrimSpace(req.Search)

	rows, err := h.readRows(ctx, req.SellerID, channel, partnerID, search)
	if err != nil {
		return nil, err
	}

	// MENŞE BÜTÜN SAYIMLARDAN ÖNCE BELİRLENİYOR: her satırın menşesi ya
	// koddan türüyor (ListingOrigin) ya da kullanıcının elle verdiği
	// karardan. Karar koddan önce geliyor. Menşe sayıları, süzgeç ve
	// liste bu etkin menşeyi kullanıyor, bu yüzden burada bir kez
	// hesaplanıp satıra yazılıyor.
	h.applyOrigins(ctx, req.SellerID, rows)

	// BAĞLI ÜRÜNLERİN ADI TEK ÇAĞRIDA: satır başına sorulsaydı yüz
	// satırlık bir sayfa yüz çağrı ederdi.
	products := h.productSummaries(ctx, req.SellerID, rows)
	for i := range rows {
		if p, varsa := products[rows[i].productID]; varsa {
			rows[i].productTitle = p.Title
			rows[i].variantCount = p.VariantCount
			// BAĞLI SATIRIN GÖRSELİ BİZİM ÜRÜNÜMÜZDEN: pazaryerinden
			// okunan görsel yalnız bağlanmamış ilanda kullanılıyor,
			// çünkü bağlı ilanda bizim tarifimiz asıl kaynak.
			if rows[i].imageURL == "" {
				rows[i].imageURL = p.ImageURL
			}
		}
	}

	out := &application.SellerListingsPageResponse{
		Channel:         channel,
		TargetPartnerID: partnerID,
		Listings:        []application.SellerListingView{},
		Filters:         []application.ListingFilterGroupView{},
		Reasons:         []application.ListingReasonCount{},
	}

	// MENŞE SAYILARI BÜTÜN SÜZGEÇLERDEN ÖNCE: üç menşe düğmesinin
	// (Tümü · Firma · Dropshipping) etiketi. Menşe süzgeci de dahil
	// hiçbir süzgeç uygulanmadan, mağazanın tamamı üzerinden sayılıyor;
	// yalnız arama (SQL'de) daraltmış olabilir.
	out.OriginCounts = originCounts(rows)

	// MENŞE SÜZGECİ KOVA/SEBEP SAYIMINDAN VE SAYFALAMADAN ÖNCE: kullanıcı
	// "Firma"yı seçtiğinde kovalar, sebepler, satır listesi ve sayfa
	// toplamı yalnız firma ürünlerini gösteriyor. Boş seçim bütün
	// satırları geçiriyor (varsayılan = tümü).
	rows = filterByOrigin(rows, origin)

	// SON ÇEKME TURU BİR KEZ OKUNUYOR: hem panel kova sayıları
	// (aşağıda kovaları ezen sayı) hem ekranın altındaki hata ve "en son
	// güncelleme" buradan geliyor. İkinci kez sorulmuyor.
	run := h.latestRun(ctx, req.SellerID, channel, partnerID)

	// SÜZGEÇ GRUPLARI VE SAYILARI, SÜZGEÇ UYGULANMADAN ÖNCE
	// SAYILIYOR: kullanıcı "Tükenenler"i seçtiğinde öteki kovaların
	// sayısı sıfıra düşmemeli — yoksa başka bir kovaya geçemez.
	//
	// MENŞE PANEL SAYISINI KAPATIYOR: panel sayısı (Trendyol status
	// filtresi → totalElements) BÜTÜN mağazanın sayısı; firma ile
	// dropshipping ayrımı BİZİM kavramımız, pazaryeri onu bilmiyor. Bu
	// yüzden panel sayısı yalnız "Toplam"da (origin boş) kovaları
	// eziyor; "Firma" ya da "Dropshipping" seçiliyken o menşenin kendi
	// satırları yerel olarak sayılıyor (her ürün tek kovada → toplam
	// tutuyor).
	out.Filters = h.filterGroups(channel, rows, run, origin)

	// SÜZGEÇLER SIRAYLA UYGULANIYOR; aralarında VE mantığı.
	kalan := filterByCodes(rows, req)
	kalan = filterByStatusFields(kalan, req)

	// SEBEP LİSTESİ SÜZÜLMÜŞ KÜME ÜZERİNDEN: kullanıcı o anda baktığı
	// kovanın sebeplerini görüyor. Sebep süzgecinin kendisi
	// uygulanmadan ÖNCE sayılıyor, aynı gerekçeyle: seçilen sebep
	// ötekilerin sayısını sıfırlamamalı.
	out.Reasons = reasonCounts(kalan)
	kalan = filterByReasons(kalan, req.Reasons)

	out.Page = application.Page{
		Total:  len(kalan),
		Limit:  pageSize(req.Limit),
		Offset: pageOffset(req.Offset),
	}
	for _, r := range kalan {
		if r.linked {
			out.LinkedCount++
		} else {
			out.UnlinkedCount++
		}
		// ÇOK VARYANTLI İLAN SAYISI: ekranın üstünde "113 ilan · 2
		// varyantlı" yazıyor. Bağlanmamış ilanda ürün yok, yani
		// varyant sayısı da yok — o satırlar sayılmıyor.
		if r.variantCount > 1 {
			out.VariantCount++
		}
	}

	names := h.sellerNames(ctx)
	for _, r := range page(kalan, out.Page) {
		out.Listings = append(out.Listings, r.toView(names))
	}

	if run != nil {
		out.Error = run.LastError
		if !run.LastRunAt.IsZero() {
			out.LastRunAt = run.LastRunAt.UTC().Format(time.RFC3339)
		}
	}
	return out, nil
}

// readRows, bağlı ve bağlanmamış ilanları tek listede toplar.
//
// İKİ TABLO, İKİ OKUMA: yayın satırları bizim yönettiğimiz ilanlar,
// gelen kutusu satırları pazaryerinde olup bizde karşılığı
// olmayanlar. Anahtarları ayrı olduğu için ayrı tablolarda duruyorlar
// (migrations/004) ve ekran ikisini birden gösteriyor.
//
// BİRİNİN HATASI ÖTEKİNİ DÜŞÜRÜYOR: eksik liste, tam sanılan liste
// demek — kullanıcı orada olmayan bir ilanı pazaryerinde yeniden
// açardı.
func (h *ListSellerListingsHandler) readRows(ctx context.Context,
	sellerID, channel, partnerID, search string) ([]sellerListingRow, error) {

	pubs, err := h.publications.ForTarget(ctx, sellerID, channel,
		partnerID, search)
	if err != nil {
		return nil, err
	}
	unlinked, err := h.unlinked.ForTarget(ctx, sellerID, channel,
		partnerID, search)
	if err != nil {
		return nil, err
	}

	out := make([]sellerListingRow, 0, len(pubs)+len(unlinked))
	for _, p := range pubs {
		out = append(out, h.fromPublication(p))
	}
	for _, u := range unlinked {
		out = append(out, h.fromUnlinked(u))
	}

	// SIRA DEĞİŞMEZ OLMAK ZORUNDA: sayfalama kaydırmayla çalışıyor ve
	// sıra istekten isteğe değişseydi aynı ilan iki sayfada birden
	// görünür, başka biri hiç görünmezdi.
	sort.Slice(out, func(i, j int) bool {
		if out[i].channel != out[j].channel {
			return out[i].channel < out[j].channel
		}
		if out[i].targetPartnerID != out[j].targetPartnerID {
			return out[i].targetPartnerID < out[j].targetPartnerID
		}
		return out[i].id < out[j].id
	})
	return out, nil
}

// productSummaries, bağlı satırların ürün özetlerini verir.
//
// HATA YUTULUYOR VE BOŞ HARİTA DÖNÜYOR: ürün adı bulunamazsa ekran
// kimliği gösteriyor. Listeyi hiç göstermemek, ad eksikliğine
// verilecek çok ağır bir cevap olurdu.
func (h *ListSellerListingsHandler) productSummaries(ctx context.Context,
	sellerID string, rows []sellerListingRow) map[string]application.CatalogProductSummary {

	out := map[string]application.CatalogProductSummary{}
	if h.summaries == nil {
		return out
	}

	// KİMLİKLER TEKİLLEŞTİRİLİYOR: çok varyantlı üründe her varyantın
	// ayrı ilanı var ve hepsi aynı ürünü gösteriyor.
	gorulen := map[string]bool{}
	ids := make([]string, 0, len(rows))
	for _, r := range rows {
		if r.productID == "" || gorulen[r.productID] {
			continue
		}
		gorulen[r.productID] = true
		ids = append(ids, r.productID)
	}
	if len(ids) == 0 {
		return out
	}

	summaries, err := h.summaries.ByIDs(ctx, sellerID, ids)
	if err != nil {
		return out
	}
	for _, s := range summaries {
		out[s.ID] = s
	}
	return out
}

// filterGroups, kanalın süzgeç gruplarını sayılarıyla birlikte verir.
//
// KANAL SEÇİLMEMİŞSE BOŞ: hangi kanalın kova tanımının çizileceği
// belli değil. İki kanalın kovaları birleştirilseydi — Trendyol'un
// "Onay Sürecindeki Ürünler"i ile Hepsiburada'nın "Satışa Hazır"ı aynı
// kutuya düşerdi ve kullanıcı ikisini de panelinde bulamazdı.
func (h *ListSellerListingsHandler) filterGroups(channel string,
	rows []sellerListingRow, run *domain.ChannelPullRun,
	origin string) []application.ListingFilterGroupView {

	matrix, known := h.actions[channel]
	if !known {
		return []application.ListingFilterGroupView{}
	}

	// SAYIM TEK GEÇİŞTE: her satır için kodlar bir kez çıkarılıp
	// sayaçlara işleniyor.
	//
	// BİR SATIR AYNI GRUPTA BİRDEN ÇOK KOVAYA DÜŞEBİLİR: Trendyol'da
	// bir ilan hem arşivde hem kara listede olabiliyor ve panel onu
	// iki kovada birden sayıyor. Üst kova kodu da listede olduğu için
	// satır üst kovada yine BİR KEZ sayılıyor.
	counts := map[string]map[string]int{}
	for i := range rows {
		for key, codes := range rows[i].fields.FilterCodes {
			if counts[key] == nil {
				counts[key] = map[string]int{}
			}
			for _, code := range codes {
				counts[key][code]++
			}
		}
	}

	// PANEL SAYISI YEREL SAYIMI EZİYOR: pazaryeri bir ilanı aynı anda
	// birden çok bayrakla işaretliyor ve kendi panelinde onları kendi
	// iç kuralıyla sayıyor — o kural belgede yok, bu yüzden yerel bayrak
	// sayımı panelden sapıyordu (ham arşiv 6812 vs panel 6801). Kanal
	// panel sayısını verebiliyorsa (Trendyol status filtresi →
	// totalElements) o kovalar doğrudan panelin sayısıyla yazılıyor.
	// Status süzgeci olmayan kovalar (Tükenenler, Fiyatı Girilmesi
	// Gerekenler) haritada yok ve yerel sayımda kalıyor.
	//
	// YALNIZ "TOPLAM"DA (origin boş): panel sayısı bütün mağazanın;
	// firma/dropshipping ayrımını pazaryeri bilmiyor. Menşe seçiliyken
	// panel ezmesi kapanıyor ve o menşenin satırları yerel sayılıyor.
	if origin == "" && run != nil && len(run.StatusCounts) > 0 {
		if pc, ok := matrix.(application.ChannelPanelCounts); ok {
			if counts[application.ListingFilterKeyStatus] == nil {
				counts[application.ListingFilterKeyStatus] = map[string]int{}
			}
			for code, n := range pc.PanelCounts(run.StatusCounts) {
				counts[application.ListingFilterKeyStatus][code] = n
			}
		}
	}

	groups := matrix.FilterGroups()
	out := make([]application.ListingFilterGroupView, 0, len(groups))
	for _, g := range groups {
		out = append(out, application.ListingFilterGroupView{
			Key:   g.Key,
			Label: g.Label,
			Hint:  g.Hint,
			Items: itemViews(g.Items, counts[g.Key]),
		})
	}
	return out
}

// itemViews, süzgeç öğelerini sayılarıyla birlikte verir.
//
// ÜST KOVANIN SAYISI ÇOCUKLARININ TOPLAMI DEĞİL, KENDİ SAYISI.
//
// Her satır üst kova kodunu da taşıyor ve orada BİR KEZ sayılıyor.
// Çocukların toplamı alınsaydı, iki çocuğa birden düşen ilan üst
// kovada iki kez sayılır ve toplam gerçek ilan sayısını aşardı —
// Trendyol'da bir ilan hem arşivde hem kara listede olabiliyor.
// Pazaryerinin kendi panelinde de alt kovaların toplamı üst kovadan
// büyük.
func itemViews(items []application.ListingFilterItem,
	counts map[string]int) []application.ListingFilterItemView {

	out := make([]application.ListingFilterItemView, 0, len(items))
	for _, item := range items {
		view := application.ListingFilterItemView{
			Code:       item.Code,
			Label:      item.Label,
			Tone:       item.Tone,
			Count:      counts[item.Code],
			HasReasons: item.HasReasons,
		}
		if len(item.Children) > 0 {
			view.Children = itemViews(item.Children, counts)
		}
		out = append(out, view)
	}
	return out
}

// filterByCodes, süzgeç gruplarının seçimlerini uygular.
//
// GRUPLAR ARASINDA VE MANTIĞI: ikisi birden verilirse ilan ikisine de
// uymak zorunda. Gruplar bağımsız eksenler ve kullanıcı kesişimi
// arıyor.
func filterByCodes(rows []sellerListingRow,
	req *ListSellerListingsRequest) []sellerListingRow {

	secimler := map[string]string{
		application.ListingFilterKeyStatus:    req.StatusFilter,
		application.ListingFilterKeyAPIStatus: req.APIStatusFilter,
	}

	out := rows
	for key, secim := range secimler {
		secim = strings.TrimSpace(secim)
		if secim == "" {
			continue
		}
		kalan := make([]sellerListingRow, 0, len(out))
		for _, r := range out {
			if r.matchesFilter(key, secim) {
				kalan = append(kalan, r)
			}
		}
		out = kalan
	}
	return out
}

// filterByStatusFields, ürün detayı ekranının eski süzgeçlerini
// uygular.
//
// KORUNUYOR: satır başına dönen `status_group` / `status_detail`
// alanlarıyla aynı sözlüğü kullanıyorlar ve o alanlara dokunulmadı.
func filterByStatusFields(rows []sellerListingRow,
	req *ListSellerListingsRequest) []sellerListingRow {

	group := strings.TrimSpace(req.StatusGroup)
	detail := strings.TrimSpace(req.StatusDetail)
	if group == "" && detail == "" {
		return rows
	}

	out := make([]sellerListingRow, 0, len(rows))
	for _, r := range rows {
		if group != "" && r.fields.Status.Group != group {
			continue
		}
		if detail != "" && r.fields.Status.Detail != detail {
			continue
		}
		out = append(out, r)
	}
	return out
}

// validOrigin, menşe süzgeci değerinin geçerli olup olmadığını söyler.
//
// BOŞ GEÇERLİ: varsayılan "tümü" demek. Ötekiler application
// paketindeki menşe sabitleri.
func validOrigin(origin string) bool {
	switch strings.TrimSpace(origin) {
	case "", application.ListingOriginFirma,
		application.ListingOriginDropshipping:
		return true
	}
	return false
}

// applyOrigins, her satırın ETKİN menşesini belirler ve satıra yazar.
//
// KARAR KODDAN ÖNCE: menşe normalde satıcı kodu ve barkoddaki önek/sonek
// kuralından türüyor (application.ListingOrigin) ama o kural her ilanı
// doğru ayıramıyor. Kullanıcı bir ilanı İşlemler menüsünden elle
// işaretlediyse o karar kuralı eziyor.
//
// KARARLAR TEK SORGUDA: satıcının bütün kararları bir kez okunup
// (kanal, barkod, stok kodu) anahtarıyla eşleniyor. Depo yoksa ya da
// okunamıyorsa menşe yalnız koddan türüyor — liste yine çiziliyor.
func (h *ListSellerListingsHandler) applyOrigins(ctx context.Context,
	sellerID string, rows []sellerListingRow) {

	kararlar := map[string]string{}
	if h.origins != nil {
		if list, err := h.origins.ForSeller(ctx, sellerID); err == nil {
			for _, ov := range list {
				kararlar[originKey(ov.Channel, ov.Barcode,
					ov.MerchantSKU)] = ov.Origin
			}
		}
	}

	for i := range rows {
		if karar, varsa := kararlar[originKey(rows[i].channel,
			rows[i].barcode, rows[i].merchantSKU)]; varsa {
			rows[i].origin = karar
			continue
		}
		rows[i].origin = application.ListingOrigin(rows[i].merchantSKU,
			rows[i].barcode)
	}
}

// originKey, menşe kararı haritasının anahtarı.
//
// KANAL + KODLAR: aynı barkod iki ayrı pazaryerinde ayrı ilan; menşe
// kararı kanal başına tutuluyor. Ayraç veride geçmeyen bir karakter.
func originKey(channel, barcode, merchantSKU string) string {
	return strings.TrimSpace(channel) + "\x1f" +
		strings.TrimSpace(barcode) + "\x1f" + strings.TrimSpace(merchantSKU)
}

// filterByOrigin, satırları seçilen menşeye (firma / dropshipping)
// indirir.
//
// BOŞ SEÇİM BÜTÜN SATIRLAR: varsayılan "tümü" ve liste olduğu gibi
// geçiyor — masaüstü menşeyi göndermeden de eski davranışı görüyor.
//
// SATIRIN ETKİN MENŞESİNİ KULLANIYOR: applyOrigins önceden hesapladı
// (koddan ya da elle verilmiş karardan).
func filterByOrigin(rows []sellerListingRow,
	origin string) []sellerListingRow {

	origin = strings.TrimSpace(origin)
	if origin == "" {
		return rows
	}
	out := make([]sellerListingRow, 0, len(rows))
	for _, r := range rows {
		if r.origin == origin {
			out = append(out, r)
		}
	}
	return out
}

// originCounts, kümenin menşe dağılımını sayar.
//
// SÜZGEÇLER UYGULANMADAN ÖNCEKİ KÜME ÜZERİNDEN ÇAĞRILIYOR: üç menşe
// düğmesinin etiketi, menşe seçiminden bağımsız olarak tam dağılımı
// göstermek zorunda.
//
// SATIRIN ETKİN MENŞESİNİ KULLANIYOR: applyOrigins önceden hesapladı.
func originCounts(
	rows []sellerListingRow) application.SellerListingsOriginCounts {

	counts := application.SellerListingsOriginCounts{All: len(rows)}
	for _, r := range rows {
		if r.origin == application.ListingOriginDropshipping {
			counts.Dropshipping++
		} else {
			counts.Firma++
		}
	}
	return counts
}

// filterByReasons, sebep seçimlerini uygular.
//
// ARALARINDA VEYA MANTIĞI: kullanıcı onay kutulu listeden birden çok
// sebep seçiyor ve hepsini birden görmek istiyor.
//
// KOD VE METİN İKİSİ DE KABUL EDİLİYOR: kodu olan sebep koduyla,
// olmayan metniyle süzülüyor ve istemci hangisini göndereceğini
// yanıttaki `reasons[].code` alanından biliyor.
func filterByReasons(rows []sellerListingRow,
	secimler []string) []sellerListingRow {

	istenen := map[string]bool{}
	for _, s := range secimler {
		// METİN SADELEŞTİRİLİYOR: sayımda da aynı sadeleştirme
		// yapılıyor, yoksa bir boşluk farkı süzgeci hiç
		// eşleştirmezdi.
		if t := normalizeFilterText(s); t != "" {
			istenen[t] = true
		}
	}
	if len(istenen) == 0 {
		return rows
	}

	out := make([]sellerListingRow, 0, len(rows))
	for _, r := range rows {
		for _, reason := range r.fields.Reasons {
			if istenen[normalizeFilterText(reason.Code)] ||
				istenen[normalizeFilterText(reason.Label)] {
				out = append(out, r)
				break
			}
		}
	}
	return out
}

// reasonCounts, kümedeki ayrı sebepleri ve sayılarını verir.
//
// ANAHTAR KODU VARSA KOD, YOKSA SADELEŞTİRİLMİŞ METİN: metinler
// serbest ve pazaryerinin elinde; aynı sebep iki ilanda bir boşluk
// farkıyla gelebiliyor ve sadeleştirilmezse listede iki kez görünürdü.
//
// `label` HAM METNİ GÖSTERİYOR: sadeleştirme yalnız anahtar için.
//
// SIRA ÇOKTAN AZA: kullanıcı en çok ilanı etkileyen sebebi üstte
// görüyor. Sayı eşitse metne göre — sıra istekten isteğe değişmesin
// diye.
func reasonCounts(rows []sellerListingRow) []application.ListingReasonCount {
	type sayac struct {
		code  string
		label string
		count int
	}
	byKey := map[string]*sayac{}

	for _, r := range rows {
		// AYNI İLANDA AYNI SEBEP İKİ KEZ SAYILMIYOR: birleştirilmiş
		// metin aynı parçayı tekrarlayabiliyor.
		gorulen := map[string]bool{}
		for _, reason := range r.fields.Reasons {
			key := normalizeFilterText(reason.Code)
			if key == "" {
				key = normalizeFilterText(reason.Label)
			}
			if key == "" || gorulen[key] {
				continue
			}
			gorulen[key] = true

			if s, varsa := byKey[key]; varsa {
				s.count++
				continue
			}
			byKey[key] = &sayac{
				code: reason.Code, label: reason.Label, count: 1,
			}
		}
	}

	out := make([]application.ListingReasonCount, 0, len(byKey))
	for _, s := range byKey {
		out = append(out, application.ListingReasonCount{
			Code: s.code, Label: s.label, Count: s.count,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Label < out[j].Label
	})
	return out
}

// normalizeFilterText, süzgeç anahtarını sadeleştirir.
//
// YALNIZ BOŞLUK SADELEŞTİRİLİYOR: harf, noktalama ve büyük-küçük
// durumu olduğu gibi kalıyor. Fazlasına dokunmak pazaryerinin metnini
// değiştirmek olurdu (ADR-0054 §1).
func normalizeFilterText(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// page, kümenin istenen sayfasını keser.
//
// SINIRIN DIŞINDAKİ KAYDIRMA BOŞ SAYFA DÖNÜYOR, hata değil: ekran
// süzgeç değiştirdiğinde kaydırma eski sayfada kalabiliyor.
func page(rows []sellerListingRow, p application.Page) []sellerListingRow {
	if p.Offset >= len(rows) {
		return []sellerListingRow{}
	}
	son := p.Offset + p.Limit
	if son > len(rows) {
		son = len(rows)
	}
	return rows[p.Offset:son]
}

// latestRun, son çekme turunun kaydını verir: ekranın hem ham hata
// metnini (ADR-0054 §1, §4) hem "en son güncelleme" anını buradan
// okuduğu tek kayıt.
//
// TEK OKUMA: hata ve zaman damgası aynı satırda; ikisi için ayrı sorgu
// açmanın karşılığı yok.
//
// KANAL YA DA HEDEF SEÇİLMEMİŞSE nil: tur kaydı mağaza başına tutuluyor
// ve hangi mağazanınki döneceği belli değil.
//
// HATA YUTULUYOR: tur kaydı okunamazsa liste yine gösteriliyor. İkisi
// ayrı bilgi; biri yoksa öteki hâlâ işe yarıyor.
func (h *ListSellerListingsHandler) latestRun(ctx context.Context,
	sellerID, channel, partnerID string) *domain.ChannelPullRun {

	if h.pullRuns == nil || channel == "" || partnerID == "" {
		return nil
	}
	run, err := h.pullRuns.ForTarget(ctx, sellerID, channel, partnerID)
	if err != nil {
		return nil
	}
	return run
}

// sellerNames, satıcı kimliğinden adına eşleme verir.
func (h *ListSellerListingsHandler) sellerNames(
	ctx context.Context) map[string]string {

	out := map[string]string{}
	if h.sellers == nil {
		return out
	}
	list, err := h.sellers.List(ctx)
	if err != nil {
		return out
	}
	for _, s := range list {
		out[s.ID] = s.Name
	}
	return out
}

// ── Satır ─────────────────────────────────────────────────────────────

// sellerListingRow, bağlı ya da bağlanmamış bir ilanın ekrandan ÖNCEKİ
// hâli.
//
// NEDEN AYRI BİR İÇ TİP: iki ayrı tablodan gelen iki ayrı domain
// nesnesi (yayın ve gelen kutusu) aynı süzme, sayma ve sıralama
// işlemlerinden geçiyor. İki tip ayrı ayrı taşınsaydı her süzgeç iki
// kez yazılır ve biri ötekinden sessizce ayrışırdı.
//
// DIŞA AÇIK DEĞİL: yanıt tipi `application.SellerListingView` ve bu
// tip ona dönüşüyor.
type sellerListingRow struct {
	id              string
	channel         string
	targetPartnerID string

	// linked, ilanın bir varyanta bağlı olup olmadığı.
	linked bool

	productID    string
	variantID    string
	productTitle string
	variantCount int

	imageURL     string
	listingTitle string
	externalID   string
	barcode      string
	merchantSKU  string

	// origin, satırın ETKİN menşesi: "firma" ya da "dropshipping".
	// applyOrigins dolduruyor — ya koddan (ListingOrigin) ya da elle
	// verilmiş karardan. Menşe sayıları, süzgeç ve liste bunu okuyor.
	origin string

	stock     *int64
	salePrice *domain.Money
	listPrice *domain.Money

	// externalStatus, pazaryerinin KENDİ statü adı, HAM.
	externalStatus string
	statusAt       *time.Time

	// fields, SINIFLANDIRMANIN SONUCU: kova, alt durum, sebepler,
	// süzgeç kodları ve izin matrisinden çizilen düğmeler.
	//
	// ÜRÜN DETAYI EKRANIYLA PAYLAŞILAN KOD ÜRETİYOR
	// (query/listing_status.go): iki ekran aynı ilan satırlarını
	// gösteriyor ve sınıflandırma iki yerde yazılsaydı zamanla
	// ayrışırdı.
	fields listingStatusFields
}

// matchesFilter, satırın bir süzgeç seçimine uyup uymadığını söyler.
//
// ÜST KOVAYLA SÜZMEK BÜTÜN ALTINI SÜZÜYOR: satır en alt koda düşüyor
// ama kullanıcı "Onay Sürecindekiler"i seçtiğinde iki çocuğu da
// görmeli. Bu yüzden satırın `status_group` değeri de kabul ediliyor —
// üst kovaların kodu zaten o değer.
func (r sellerListingRow) matchesFilter(key, secim string) bool {
	for _, code := range r.fields.FilterCodes[key] {
		if code == secim {
			return true
		}
	}
	// ÜST KOVA EŞLEŞMESİ yalnız panel grubunda anlamlı: API ekseninin
	// kovaları düz, altlarında kova yok.
	return key == application.ListingFilterKeyStatus &&
		r.fields.Status.Group == secim
}

// fromPublication, bağlı bir ilanı satıra çevirir.
func (h *ListSellerListingsHandler) fromPublication(
	p domain.ChannelPublication) sellerListingRow {

	row := sellerListingRow{
		id:              p.ID,
		channel:         p.Channel,
		targetPartnerID: p.TargetPartnerID,
		linked:          true,
		productID:       p.ProductID,
		variantID:       p.VariantID,
		listingTitle:    p.ListingTitle,
		externalID:      p.ExternalID,
		barcode:         p.Values.Barcode,
		merchantSKU:     p.Values.MerchantSKU,
		salePrice:       p.Values.SalePrice,
		listPrice:       p.Values.ListPrice,
		externalStatus:  p.ExternalStatus,
		statusAt:        p.ExternalStatusAt,
	}
	row.stock = stockAdedi(p.Values.Stock)

	h.classify(&row, application.ListingStatusInput{
		ExternalStatus: p.ExternalStatus,
		// ÖTEKİ BAYRAKLAR: bağlı ilan da aynı anda hem arşivde hem kara
		// listede olabiliyor; bağlanmamış ilandaki (fromUnlinked) ile
		// aynı kova sayımı buraya da geldi. Yoksa bir ürün ana ürüne
		// bağlanır bağlanmaz kesişen kovalarda eksik sayılırdı.
		ExtraStatuses: p.ExtraStatuses,
		// STATÜ OKUNDU MU: zaman damgası varsa mutabakat döngüsü bu
		// ilanı en az bir kez sormuş demektir. Hepsiburada'nın adsız
		// kovaları bu ayrıma dayanıyor.
		StatusRead: p.ExternalStatusAt != nil,
		Stock:      row.stock,
		SalePrice:  p.Values.SalePrice,
		Reason:     p.LastError,
	})
	return row
}

// fromUnlinked, bağlanmamış bir ilanı satıra çevirir.
//
// AYNI SINIFLANDIRMADAN GEÇİYOR: ilan bizde bağlı olmasa da
// pazaryerinde bir statüsü var ve kullanıcı onu aynı kovada görmek
// istiyor. Sınıflandırılmasaydı bağlanmamış ilanlar hiçbir kovada
// sayılmaz, ekranın üstündeki sayılar mağazanın yarısını gösterirdi.
func (h *ListSellerListingsHandler) fromUnlinked(
	u domain.UnlinkedListing) sellerListingRow {

	row := sellerListingRow{
		id:              u.ID,
		channel:         u.Channel,
		targetPartnerID: u.TargetPartnerID,
		linked:          false,
		imageURL:        u.ImageURL,
		listingTitle:    u.ListingTitle,
		externalID:      u.ExternalID,
		barcode:         u.Barcode,
		merchantSKU:     u.MerchantSKU,
		stock:           u.Stock,
		salePrice:       u.SalePrice,
		listPrice:       u.ListPrice,
		externalStatus:  u.ExternalStatus,
	}
	if !u.SeenAt.IsZero() {
		gorulme := u.SeenAt
		row.statusAt = &gorulme
	}

	h.classify(&row, application.ListingStatusInput{
		ExternalStatus: u.ExternalStatus,
		// ÖTEKİ BAYRAKLAR: bir ilan aynı anda hem arşivde hem kara
		// listede olabiliyor ve pazaryerinin paneli onu iki kovada
		// birden sayıyor.
		ExtraStatuses: u.ExtraStatuses,
		// STATÜ OKUNDU: ilan pazaryerinden çekildi, yani statüsü
		// soruldu. Hepsiburada'nın adsız kovaları bu ayrıma
		// dayanıyor.
		StatusRead: true,
		Stock:      u.Stock,
		SalePrice:  u.SalePrice,
		Reason:     u.StatusReason,
	})
	return row
}

// classify, satırın kova, sebep ve izin alanlarını kanaldan doldurur.
//
// ORTAK KOD ÇAĞRILIYOR, KOPYALANMIYOR: aynı hesabı ürün detayındaki
// "Satıcı ve Pazaryerine Göre" sekmesi de yapıyor
// (query/listing_status.go). İki kopya zamanla ayrışırdı ve iki ekran
// aynı ilan için başka kova gösterirdi.
func (h *ListSellerListingsHandler) classify(row *sellerListingRow,
	in application.ListingStatusInput) {

	row.fields = classifyListing(h.actions[row.channel], in)
}

// toView, satırı ekranın okuduğu hâle çevirir.
func (r sellerListingRow) toView(
	names map[string]string) application.SellerListingView {

	view := application.SellerListingView{
		ID:              r.id,
		Linked:          r.linked,
		Channel:         r.channel,
		TargetPartnerID: r.targetPartnerID,
		TargetName:      names[r.targetPartnerID],
		Origin:          r.origin,
		ImageURL:        r.imageURL,
		ListingTitle:    r.listingTitle,
		ExternalID:      r.externalID,
		Barcode:         r.barcode,
		MerchantSKU:     r.merchantSKU,
		// AYNI DEĞER İKİ ADLA: ekranın "SKU" ve "Stok Kodu" kolonları
		// ayrı, bizde kolon tek. Gerekçe response.go'da.
		StockCode: r.merchantSKU,
		Stock:     r.stock,
		SalePrice: moneyText(r.salePrice),
		ListPrice: moneyText(r.listPrice),
		// HAM STATÜ OLDUĞU GİBİ (ADR-0054 §1). Pazaryeri hiç ad
		// vermediyse kanalın kendi yazdığı ad geliyor ve ham
		// karşılığı StatusSource'ta duruyor.
		ExternalStatus:    displayStatus(r.externalStatus, r.fields.Status),
		ExternalStatusRaw: rawStatus(r.externalStatus, r.fields.Status),
		StatusGroup:       r.fields.Status.Group,
		StatusDetail:      r.fields.Status.Detail,
		StatusReason:      r.fields.Status.Reason,
		EditableFields:    r.fields.Status.EditableFields,
		AllowedActions:    r.fields.Allowed,
		BlockedActions:    r.fields.Blocked,
		ProductID:         r.productID,
		ProductTitle:      r.productTitle,
		VariantID:         r.variantID,
		VariantCount:      r.variantCount,
		Reasons:           make([]application.ListingReasonCount, 0, len(r.fields.Reasons)),
	}
	if r.statusAt != nil {
		view.StatusAt = r.statusAt.UTC().Format(time.RFC3339)
	}
	// SATIRIN KENDİ SEBEPLERİ DE DÖNÜYOR: ekran satırın yanına yazıyor
	// ve süzgeç listesindeki kodla aynı kodu taşıyor. Sayı satır
	// düzeyinde anlamsız olduğu için bir.
	for _, reason := range r.fields.Reasons {
		view.Reasons = append(view.Reasons,
			application.ListingReasonCount{
				Code: reason.Code, Label: reason.Label, Count: 1,
			})
	}
	return view
}

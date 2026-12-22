// ROL:     INBOUND PORT
//          Bekleyen gönderim işlerini pazaryerine gönderir
//          (change 20 · 6.3, 6.4, 6.7).
// KALIP:   Command Handler (CQRS) — DURUM DEĞİŞTİRİYOR

package command

import (
	"context"
	"fmt"
	"strings"
	"time"

	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/domain"
)

// dispatchBatchSize, tek turda alınacak azami iş.
//
// KÜÇÜK TUTULUYOR: her iş en az iki ağ çağrısı (ilan sorgusu +
// gönderim). Turda yüz iş alınsaydı tur dakikalarca sürer ve kilitli
// satırlar o süre boyunca başka hiçbir işçiye açılmazdı.
const dispatchBatchSize = 10

// dispatchBackoff, yeniden deneme aralıkları.
//
// ARTAN ARALIK (change 20 · 6.7): geçici hata çoğu zaman pazaryerinin
// kendi yoğunluğu. Sabit aralıkla denemek, düşmüş bir ucu saniyede bir
// dürtmek demek — hız sınırını yiyor ve devre kesici açılıyor.
//
// SON DEĞERDE KALIYOR: liste bittikten sonra deneme durmuyor, yarım
// saatte bir devam ediyor. Durdurulsaydı uzun süren bir kesintiden
// sonra iş hiç toparlanmazdı.
var dispatchBackoff = []time.Duration{
	1 * time.Minute,
	5 * time.Minute,
	15 * time.Minute,
	30 * time.Minute,
}

// nextAttemptAfter, denemeye göre bir sonraki zamanı verir.
func nextAttemptAfter(attempt int, now time.Time) time.Time {
	if attempt < 1 {
		attempt = 1
	}
	index := attempt - 1
	if index >= len(dispatchBackoff) {
		index = len(dispatchBackoff) - 1
	}
	return now.Add(dispatchBackoff[index])
}

// Clock, zamanı veren port.
//
// ARAYÜZ OLARAK DURUYOR ki test saati kendisi ilerletebilsin. Yeniden
// deneme aralığını sınamak için gerçek zamanı beklemek, testi
// dakikalarca sürdürürdü.
type Clock interface {
	Now() time.Time
}

// DispatchProductsHandler, bekleyen gönderim işlerini işler.
//
// ARKA PLAN İŞİ, KULLANICI İSTEĞİ DEĞİL: kuyruktan alıyor, gönderiyor,
// takip anahtarını yazıyor. Kullanıcının isteği kuyruğa yazmakla
// bitiyor (ADR-0023).
type DispatchProductsHandler struct {
	dispatches   application.ProductDispatchRepository
	products     application.CatalogProducts
	publications application.ChannelPublicationRepository
	targets      application.ChannelTargetRepository
	attributes   application.ChannelAttributeValueRepository
	templates    application.TransferTemplateRepository

	// credentials, HEDEF SATICININ kimliğini veriyor (change 20).
	//
	// "Bağlı olan herhangi bir hesap" DEĞİL: ilan satıcıya ait
	// (ADR-0048) ve yanlış hesabın anahtarıyla gönderilen ürün başka
	// bir mağazada açılıyor. Bu sessiz bir hata — istek başarılı
	// dönüyor, ilan da doğuyor, yalnız yanlış yerde.
	credentials application.PartnerMarketplaceCredentials

	publishers map[string]application.ChannelProductPublisher

	// listings, GÖNDERİMDEN ÖNCE SORULAN ilan okuyucuları
	// (change 20 · 6.3).
	listings map[string]application.ChannelListingReader

	brands map[string]application.ChannelBrandResolver

	clock Clock
}

func NewDispatchProductsHandler(
	dispatches application.ProductDispatchRepository,
	products application.CatalogProducts,
	publications application.ChannelPublicationRepository,
	targets application.ChannelTargetRepository,
	attributes application.ChannelAttributeValueRepository,
	templates application.TransferTemplateRepository,
	credentials application.PartnerMarketplaceCredentials,
	publishers []application.ChannelProductPublisher,
	listings []application.ChannelListingReader,
	brands []application.ChannelBrandResolver,
	clock Clock,
) *DispatchProductsHandler {

	byChannel := make(map[string]application.ChannelProductPublisher,
		len(publishers))
	for _, p := range publishers {
		if p != nil {
			byChannel[p.Channel()] = p
		}
	}
	readers := make(map[string]application.ChannelListingReader,
		len(listings))
	for _, l := range listings {
		if l != nil {
			readers[l.Channel()] = l
		}
	}
	brandByChannel := make(map[string]application.ChannelBrandResolver,
		len(brands))
	for _, b := range brands {
		if b != nil {
			brandByChannel[b.Channel()] = b
		}
	}

	return &DispatchProductsHandler{
		dispatches: dispatches, products: products,
		publications: publications, targets: targets,
		attributes: attributes, templates: templates,
		credentials: credentials,
		publishers:  byChannel, listings: readers,
		brands: brandByChannel, clock: clock,
	}
}

// Handle, bir tur işler.
//
// İŞLER SIRAYLA, PARALEL DEĞİL: hız sınırı kanal bazında, kuyruk satıcı
// bazında işliyor (change 20 · 6.7). Paralel koşsaydı aynı satıcının iki
// işi aynı anda aynı pazaryerine gider ve ikisi de sınıra takılırdı.
//
// BİR İŞİN HATASI TURU DURDURMUYOR: kalan işler denenmeye devam
// ediyor. Durdursaydı tek bozuk kayıt bütün kuyruğu kilitlerdi.
func (h *DispatchProductsHandler) Handle(ctx context.Context) error {
	now := h.clock.Now()

	jobs, err := h.dispatches.Claim(ctx, domain.DispatchPending, now,
		dispatchBatchSize)
	if err != nil {
		return err
	}
	// GEÇİCİ HATADA DÜŞEN İŞLER DE ALINIYOR: `gonderilemedi` durumu
	// yeniden denenmek üzere bekliyor.
	failed, err := h.dispatches.Claim(ctx, domain.DispatchFailed, now,
		dispatchBatchSize)
	if err != nil {
		return err
	}
	jobs = append(jobs, failed...)

	for i := range jobs {
		if err := ctx.Err(); err != nil {
			return err
		}
		h.send(ctx, &jobs[i], now)
	}
	return nil
}

// send, tek bir işi gönderir ve sonucunu yazar.
func (h *DispatchProductsHandler) send(ctx context.Context,
	job *domain.ProductDispatch, now time.Time) {

	publisher, known := h.publishers[job.Channel]
	if !known {
		// KANAL TANINMIYOR: yeniden denemenin faydası yok, kod
		// değişmeden bu iş hiçbir zaman gönderilemez.
		h.fail(ctx, job, fmt.Sprintf(
			"%s kanalı için gönderim adaptörü yok.", job.Channel), true,
			now)
		return
	}

	req, err := h.buildRequest(ctx, job)
	if err != nil {
		h.fail(ctx, job, err.Error(), false, now)
		return
	}

	creds, err := h.credentials.ForPartner(ctx, job.TargetPartnerID,
		job.Channel)
	if err != nil {
		h.fail(ctx, job, err.Error(), false, now)
		return
	}

	// GÖNDERİMDEN ÖNCE İLAN SORULUYOR (change 20 · 6.3).
	//
	// SORGULANAMAZSA GÖNDERİM YAPILMIYOR: körlemesine açmak,
	// müşterinin iki yıllık ilanının yanına ikinci bir ilan koymak
	// demek.
	linked, err := h.linkExisting(ctx, job, creds, req)
	if err != nil {
		h.fail(ctx, job, err.Error(), false, now)
		return
	}
	if len(req.Variants) == 0 {
		// BÜTÜN VARYANTLARIN İLANI ZATEN VAR: gönderilecek bir şey
		// kalmadı. İş sonuçlanmış sayılıyor.
		h.settleLinked(ctx, job, linked, now)
		return
	}

	handle, err := publisher.Publish(ctx, creds, *req)
	if err != nil {
		h.fail(ctx, job, err.Error(), false, now)
		return
	}

	if err := job.MarkSent(handle.TrackingKey, now); err != nil {
		h.fail(ctx, job, err.Error(), true, now)
		return
	}
	job.AttemptCount++

	// ANAHTARSIZ CEVAP: sonuç doğrudan geldi, sorgulamaya gerek yok
	// (ADR-0054 §2). Anahtar beklenseydi iş sonsuza kadar "sonuç
	// bekleniyor"da kalırdı.
	if handle.Result != nil && handle.TrackingKey == "" {
		if err := job.MarkSettled(handle.Result.Raw); err == nil {
			job.LastError = dispatchErrorText(handle.Result)
		}
	}
	_ = h.dispatches.Save(ctx, *job)
}

// settleLinked, gönderilecek varyant kalmadığında işi kapatır.
func (h *DispatchProductsHandler) settleLinked(ctx context.Context,
	job *domain.ProductDispatch, linked int, now time.Time) {

	if err := job.MarkSent("", now); err != nil {
		h.fail(ctx, job, err.Error(), true, now)
		return
	}
	if err := job.MarkSettled(nil); err != nil {
		h.fail(ctx, job, err.Error(), true, now)
		return
	}
	job.LastError = fmt.Sprintf(
		"Bu hedefteki %d varyantın ilanı pazaryerinde zaten vardı; "+
			"yeni ilan açılmadı, var olan ilanlara bağlanıldı.", linked)
	_ = h.dispatches.Save(ctx, *job)
}

// fail, işi hata durumuna alır.
//
// KALICI VE GEÇİCİ AYRI: kalıcı rette yeniden deneme yok, çünkü aynı
// veriyle aynı cevap gelir ve her deneme hız sınırından yer.
func (h *DispatchProductsHandler) fail(ctx context.Context,
	job *domain.ProductDispatch, reason string, permanent bool,
	now time.Time) {

	var err error
	if permanent {
		err = job.MarkRejected(reason)
	} else {
		err = job.MarkFailed(reason,
			nextAttemptAfter(job.AttemptCount+1, now))
	}
	if err != nil {
		// GEÇİŞ KESİLDİYSE durum olduğu gibi kalıyor; sebep yine
		// yazılıyor ki kullanıcı ekranda görsün.
		job.LastError = reason
	}
	_ = h.dispatches.Save(ctx, *job)
}

// dispatchErrorText, kalem sonuçlarından kullanıcıya yazılacak metni
// kurar.
//
// SEBEPLER BİRLEŞTİRİLİYOR AMA SEÇİLMİYOR (ADR-0054 §4): pazaryeri hata
// kodu vermiyor, metin tek kaynak.
func dispatchErrorText(res *application.DispatchResult) string {
	if res == nil {
		return ""
	}
	parts := make([]string, 0, len(res.Items))
	for _, it := range res.Items {
		if it.Accepted || len(it.Reasons) == 0 {
			continue
		}
		code := it.Barcode
		if code == "" {
			code = it.MerchantSKU
		}
		parts = append(parts,
			code+": "+strings.Join(it.Reasons, " · "))
	}
	return strings.Join(parts, " | ")
}

// linkExisting, pazaryerinde zaten var olan ilanlara bağlanır.
//
// VAR OLAN İLAN AÇILMIYOR, BAĞLANILIYOR (change 20 · 6.3). Bağlanan
// varyant gönderim listesinden çıkıyor; pazaryerinde ikinci bir ilan
// açılmıyor.
//
// İLAN OKUYUCU YOKSA SORGU ATLANILIYOR ama gönderim yapılıyor: o kanal
// için sorgulanacak belgelenmiş bir uç yok demek, "sorgulanamadı"
// demek değil.
func (h *DispatchProductsHandler) linkExisting(ctx context.Context,
	job *domain.ProductDispatch, creds map[string]string,
	req *application.ChannelPublishRequest) (int, error) {

	reader, known := h.listings[job.Channel]
	if !known {
		return 0, nil
	}

	kalanlar := make([]application.ChannelPublishVariant, 0,
		len(req.Variants))
	bagli := 0

	for _, v := range req.Variants {
		state, err := reader.ReadByCode(ctx, creds, v.Barcode,
			v.MerchantSKU)
		if err != nil {
			// SORGULANAMADI: gönderim yapılmıyor, iş yeniden
			// denenecek. Ağ hatasını "ilan yok" diye okumak ikinci
			// ilan açmak demek olurdu.
			return 0, fmt.Errorf(
				"%s ilan sorgusu yapılamadığı için gönderim "+
					"ertelendi: %w", job.Channel, err)
		}
		if state == nil {
			kalanlar = append(kalanlar, v)
			continue
		}

		bagli++
		if err := h.attachListing(ctx, job, v.VariantID, state); err != nil {
			return 0, err
		}
	}

	req.Variants = kalanlar
	return bagli, nil
}

// attachListing, bulunan ilanı bizdeki satıra bağlar.
func (h *DispatchProductsHandler) attachListing(ctx context.Context,
	job *domain.ProductDispatch, variantID string,
	state *application.ListingState) error {

	pub, err := h.publications.ByTarget(ctx, job.SellerID,
		domain.PublicationKey{
			VariantID:       variantID,
			Channel:         job.Channel,
			TargetPartnerID: job.TargetPartnerID,
		})
	if err != nil {
		return err
	}
	if pub == nil {
		// SATIR YOK: kurulum kaydı silinmiş olabilir. Bağlanacak bir
		// yer yok ama gönderimi durdurmanın da anlamı yok.
		return nil
	}
	// BAŞLIK DA YAZILIYOR: var olan ilana bağlanırken pazaryerindeki
	// başlık ilk kez burada öğreniliyor. Mutabakat turunu beklemek,
	// bağlanan ilanı ekranda bir süre başlıksız göstermek olurdu.
	pub.MarkExternalState(state.ExternalID, state.Status, state.Title,
		state.Reasons, state.ExtraStatuses, state.Raw, h.clock.Now())
	return h.publications.SaveState(ctx, job.SellerID, *pub)
}

// buildRequest, gönderim gövdesinin KANALDAN BAĞIMSIZ yükünü kurar.
//
// KANAL ALAN ADI BİLMİYOR BURASI (ADR-0053 §4): ürün, varyantlar ve
// çözülmüş değerler veriliyor; hangi alan adıyla gideceğine adaptör
// karar veriyor.
func (h *DispatchProductsHandler) buildRequest(ctx context.Context,
	job *domain.ProductDispatch) (*application.ChannelPublishRequest,
	error) {

	p, err := h.products.ForListing(ctx, job.SellerID, job.ProductID)
	if err != nil {
		return nil, err
	}

	targets, err := h.targets.ForProduct(ctx, job.SellerID, job.ProductID)
	if err != nil {
		return nil, err
	}
	target := findTarget(targets, job.Channel, job.TargetPartnerID)
	if target == nil {
		return nil, fmt.Errorf(
			"%s hedefi ürün kurulumunda bulunamadı; gönderim "+
				"yapılmadı.", job.Channel)
	}

	pubs, err := h.publications.ForProduct(ctx, job.SellerID,
		job.ProductID)
	if err != nil {
		return nil, err
	}

	values, err := h.attributes.ForProduct(ctx, job.SellerID,
		job.ProductID)
	if err != nil {
		return nil, err
	}

	// MARKA ÇÖZÜMLEMESİ KANALA GÖRE BAŞKA YERE GİDİYOR: biri tam sayı
	// kimlik, biri guid, biri serbest metin, biri de markayı ayrı bir
	// alan olarak hiç tanımıyor ve öznitelik olarak istiyor.
	brand := h.resolveBrand(ctx, job, p.BrandName,
		target.ChannelCategoryExternalID)

	req := &application.ChannelPublishRequest{
		GroupCode:   firstFilled(p.GroupCode, p.SystemCode),
		Title:       p.Title,
		Description: p.Description,
		// ADI HER ZAMAN GİDİYOR: metinle marka isteyen kanal bunu
		// kullanıyor, kimlik isteyen kanal yok sayıyor.
		BrandName:  p.BrandName,
		CategoryID: target.ChannelCategoryExternalID,
		Template:   h.templateFields(ctx, job, target.TemplateID),
		// GÖRSEL ADRESLERİ ÇÖZÜLMÜŞ GELİYOR (ADR-0055 §2): görsel
		// Katalog'un verisi ve adresi orada üretiliyor. Listeleme o
		// dosyaya hiç dokunmuyor.
		ImageURLs: p.ImageURLs,
	}
	if brand.Resolved {
		switch brand.Kind {
		case application.BrandValueID, application.BrandValueGUID:
			req.BrandID = brand.Value
		case application.BrandValueText:
			req.BrandName = firstFilled(brand.Value, p.BrandName)
		}
	}

	for _, v := range p.Variants {
		pub := domain.FindPublication(pubs, domain.PublicationKey{
			VariantID:       v.ID,
			Channel:         job.Channel,
			TargetPartnerID: job.TargetPartnerID,
		})
		if pub == nil {
			// SATIRI OLMAYAN VARYANT GÖNDERİLMİYOR: kanal değerleri
			// hesaplanmamış demek. Ortak değerle göndermek, kanalın
			// kuralından geçmemiş bir barkod yollamak olurdu.
			continue
		}
		req.Variants = append(req.Variants,
			application.ChannelPublishVariant{
				VariantID:   v.ID,
				Barcode:     pub.Values.Barcode,
				MerchantSKU: pub.Values.MerchantSKU,
				ListPrice:   moneyText(pub.Values.ListPrice),
				SalePrice:   moneyText(pub.Values.SalePrice),
				VATRate:     moneyText(pub.Values.VATRate),
				Stock:       stockText(pub.Values.Stock),
				Attributes: brandAttribute(
					channelAttributes(values, job.Channel, v.ID),
					brand),
			})
	}
	if len(req.Variants) == 0 {
		return nil, fmt.Errorf(
			"%s için gönderilecek varyant bulunamadı; kanal "+
				"kurulumu eksik.", job.Channel)
	}
	return req, nil
}

// templateFields, aktarım şablonunun alanlarını verir.
//
// ŞABLON OKUNAMAZSA BOŞ DÖNÜYOR, gönderim durmuyor: eksik alanı
// pazaryeri kendi hata metniyle söylüyor ve o metin kullanıcıya olduğu
// gibi gösteriliyor.
func (h *DispatchProductsHandler) templateFields(ctx context.Context,
	job *domain.ProductDispatch, templateID string) map[string]string {

	if h.templates == nil || strings.TrimSpace(templateID) == "" {
		return nil
	}
	t, err := h.templates.FindByID(ctx, job.SellerID, templateID)
	if err != nil || t == nil {
		return nil
	}
	return t.Fields
}

// resolveBrand, markanın o kanaldaki karşılığını çözer.
//
// ÇÖZÜLEMEZSE ÇÖZÜLMEMİŞ DÖNÜYOR, gönderim durmuyor: marka adı yine
// gidiyor ve adıyla marka isteyen kanallar çalışmaya devam ediyor.
// Kimlik isteyen kanalda eksik alanı pazaryeri kendi metniyle söylüyor
// — o metin kullanıcıya olduğu gibi gösteriliyor.
func (h *DispatchProductsHandler) resolveBrand(ctx context.Context,
	job *domain.ProductDispatch, brandName,
	categoryID string) application.BrandResolution {

	channel := job.Channel
	resolver, known := h.brands[channel]
	if !known || strings.TrimSpace(brandName) == "" {
		return application.BrandResolution{Channel: channel,
			Name: brandName}
	}
	creds := map[string]string{}
	if resolver.NeedsCredentials() && h.credentials != nil {
		// HEDEF SATICININ KİMLİĞİ: marka listesi pazaryerinin ortak
		// verisi ama ona giden istek yine bir hesabın anahtarıyla
		// gidiyor. Gönderimle aynı hesabı kullanmak, markanın o
		// hesapta görünen hâlini almak demek.
		c, err := h.credentials.ForPartner(ctx, job.TargetPartnerID,
			channel)
		if err != nil {
			return application.BrandResolution{Channel: channel,
				Name: brandName, Warning: err.Error()}
		}
		creds = c
	}
	res, err := resolver.Resolve(ctx, creds, application.BrandRequest{
		Name:               brandName,
		CategoryExternalID: categoryID,
	})
	if err != nil {
		return application.BrandResolution{Channel: channel,
			Name: brandName, Warning: err.Error()}
	}
	return res
}

// brandAttribute, markayı ÖZNİTELİK olarak isteyen kanalda listeye
// ekler.
//
// BİR KANAL MARKAYI AYRI ALAN OLARAK HİÇ TANIMIYOR: kategori
// özniteliklerinden birinin değeri olarak gidiyor. Ayrı alana
// yazılsaydı o kanalda marka hiç gönderilmezdi.
//
// ZATEN DOLDURULMUŞSA EKLENMİYOR: kullanıcı aynı özniteliği elle
// seçmişse onun değeri geçerli.
func brandAttribute(attrs []application.ChannelPublishAttribute,
	brand application.BrandResolution,
) []application.ChannelPublishAttribute {

	if !brand.Resolved || brand.Kind != application.BrandValueAttribute {
		return attrs
	}
	id := strings.TrimSpace(brand.AttributeExternalID)
	if id == "" {
		return attrs
	}
	for _, a := range attrs {
		if strings.TrimSpace(a.ExternalID) == id {
			return attrs
		}
	}

	attr := application.ChannelPublishAttribute{ExternalID: id}
	if brand.CustomValue {
		attr.ValueText = brand.Value
	} else {
		attr.ValueExternalID = brand.Value
	}
	return append(attrs, attr)
}

// findTarget, işin hedefini kurulum listesinde bulur.
func findTarget(targets []domain.ChannelTarget,
	channel, partnerID string) *domain.ChannelTarget {

	for i := range targets {
		if targets[i].Channel == channel &&
			targets[i].TargetPartnerID == partnerID {
			return &targets[i]
		}
	}
	return nil
}

// channelAttributes, bir varyantın o kanaldaki öznitelik değerlerini
// verir.
//
// ÜRÜN DÜZEYİ VE VARYANT DÜZEYİ BİRLİKTE: renk varyanta özel, marka
// bütün varyantlara ortak. İkisi de aynı listede gidiyor çünkü
// pazaryeri ayrımı tanımıyor (ADR-0049).
func channelAttributes(values []domain.ChannelAttributeValue,
	channel, variantID string) []application.ChannelPublishAttribute {

	out := make([]application.ChannelPublishAttribute, 0, len(values))
	for _, v := range values {
		if v.Channel != channel {
			continue
		}
		if v.VariantID != "" && v.VariantID != variantID {
			continue
		}
		out = append(out, application.ChannelPublishAttribute{
			ExternalID:      v.AttributeExternalID,
			ValueExternalID: v.ValueExternalID,
			ValueText:       v.ValueText,
		})
	}
	return out
}

// firstFilled, dolu olan ilk değeri verir.
func firstFilled(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

// moneyText, para değerini metne çevirir. Boşsa boş metin.
func moneyText(m *domain.Money) string {
	if m == nil {
		return ""
	}
	return m.String()
}

// stockText, stok miktarını ADET olarak metne çevirir.
//
// Kanalların hepsi stoğu adet istiyor; ondalık stok diye bir şey yok.
func stockText(q *domain.Quantity) string {
	if q == nil {
		return ""
	}
	return fmt.Sprintf("%d", int64(*q/domain.OneUnit))
}

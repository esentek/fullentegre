// ROL:     INBOUND PORT
//          Ürünün kanal kurulumunu yazar: hedefler, kanal değerleri ve
//          öznitelikler (change 19).
// KALIP:   Command Handler (CQRS) — DURUM DEĞİŞTİRİYOR

package command

import (
	"context"
	"sort"
	"strings"

	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/domain"
)

// ChannelTargetInput, bir kanal–satıcı seçimi.
type ChannelTargetInput struct {
	Channel string `json:"channel"`

	// TargetPartnerID, ürünün gönderileceği satıcı.
	TargetPartnerID string `json:"target_partner_id"`

	// TemplateID, o satıcının o kanaldaki aktarım şablonu.
	TemplateID string `json:"template_id"`

	// ChannelCategoryExternalID, o kanalda seçilen kategori. Boşsa
	// eşleştirmenin verdiği varsayılan kullanılıyor.
	ChannelCategoryExternalID string `json:"channel_category_external_id"`
}

// ChannelValueInput, bir varyantın bir kanaldaki ELLE YAZILMIŞ değerleri.
//
// YALNIZ ELLE YAZILANLAR GELİYOR. Türetilmiş alanlar sunucuda kanal
// kuralından hesaplanıyor; ekran onları geri göndermiyor. Ekran
// gönderseydi iki hesap olurdu ve biri ötekinden sapardı.
type ChannelValueInput struct {
	// VariantPosition, varyantın sırası (1'den başlıyor).
	//
	// KİMLİK DEĞİL SIRA: yeni açılan üründe varyantın kimliği henüz
	// istemcide yok.
	VariantPosition int    `json:"variant_position"`
	Channel         string `json:"channel"`

	// Aşağıdaki alanlar YALNIZ elle yazıldıysa dolduruluyor. Boş bırakılan
	// alan "dokunulmadı" demek, "boşalt" demek değil.
	Barcode     *string `json:"barcode"`
	MerchantSKU *string `json:"merchant_sku"`
	ListPrice   *string `json:"list_price"`
	SalePrice   *string `json:"sale_price"`
	VATRate     *string `json:"vat_rate"`
	Stock       *string `json:"stock"`
}

// ChannelAttributeInput, kanal formunda doldurulan bir öznitelik değeri.
type ChannelAttributeInput struct {
	Channel             string `json:"channel"`
	AttributeExternalID string `json:"attribute_external_id"`

	// VariantPosition sıfırsa değer ÜRÜN düzeyinde: bütün varyantlara
	// aynı gidiyor. Doluysa o varyanta ait (renk, beden gibi).
	VariantPosition int `json:"variant_position"`

	ValueExternalID string `json:"value_external_id"`
	ValueText       string `json:"value_text"`
}

// SaveChannelSetupRequest, kanal kurulumunu yazma isteği.
type SaveChannelSetupRequest struct {
	ProductID string `params:"id"`
	SellerID  string `json:"seller_id"`

	Targets    []ChannelTargetInput    `json:"targets"`
	Values     []ChannelValueInput     `json:"values"`
	Attributes []ChannelAttributeInput `json:"attributes"`

	// Dispatch, kurulumla birlikte GÖNDERİM İŞİ açılıp açılmayacağı
	// (change 20 · 6.1).
	//
	// AYRI BAYRAK, çünkü bu komut iki ayrı niyetle çağrılıyor: ekranda
	// "Sisteme ve Pazaryerine Ekle" düğmesi gönderim istiyor, kurulumu
	// düzeltmek için yapılan kayıt istemiyor. Bayrak olmasaydı her
	// düzeltme ürünü yeniden pazaryerine gönderirdi.
	Dispatch bool `json:"dispatch"`
}

// SaveChannelSetupHandler, ürünün kanal kurulumunu yazar.
//
// ÜRÜN KAYDINDAN AYRI BİR KOMUT ve bu bilerek böyle. Ekranda iki düğme
// var: "Sadece Sisteme Ekle" ürünü açıyor, "Sisteme ve Kanallara Ekle"
// ürünü açıp bu komutu da çağırıyor. Tek komut olsaydı kanal kurulumu
// olmadan ürün açmak mümkün olmazdı — oysa o geçerli bir durum: kanalda
// zaten var olan ürünü sisteme almak.
//
// KANAL DEĞERLERİ BURADA TÜRETİLİYOR. Ekran yalnız elle yazılan alanları
// gönderiyor; türetilmiş alanlar kanal adaptörünün kuralından
// hesaplanıyor. Kural tek yerde (ADR tasarım kararı 4): ekran hiçbir
// kanal kuralı bilmiyor.
type SaveChannelSetupHandler struct {
	products     application.CatalogProducts
	targets      application.ChannelTargetRepository
	publications application.ChannelPublicationRepository
	attributes   application.ChannelAttributeValueRepository
	templates    application.TransferTemplateRepository
	schema       application.ChannelAttributeRepository
	rules        map[string]application.ChannelFieldRules

	// brands, ortak marka adını kanalın istediği biçime çeviriyor.
	//
	// ÇÖZÜLEMEYEN MARKA SESSİZCE GEÇİLMİYOR: bir kanalda marka
	// gönderilmeden ürün hiç açılmıyor ve kullanıcı sebebini ancak
	// kanal panelinde arardı.
	brands      map[string]application.ChannelBrandResolver
	credentials application.MarketplaceCredentials

	ids application.IDGenerator
}

func NewSaveChannelSetupHandler(
	products application.CatalogProducts,
	targets application.ChannelTargetRepository,
	publications application.ChannelPublicationRepository,
	attributes application.ChannelAttributeValueRepository,
	templates application.TransferTemplateRepository,
	schema application.ChannelAttributeRepository,
	rules []application.ChannelFieldRules,
	brands []application.ChannelBrandResolver,
	credentials application.MarketplaceCredentials,
	ids application.IDGenerator,
) *SaveChannelSetupHandler {
	byChannel := make(map[string]application.ChannelFieldRules, len(rules))
	for _, r := range rules {
		if r == nil {
			continue
		}
		byChannel[r.Channel()] = r
	}
	brandByChannel := make(map[string]application.ChannelBrandResolver, len(brands))
	for _, b := range brands {
		if b == nil {
			continue
		}
		brandByChannel[b.Channel()] = b
	}
	return &SaveChannelSetupHandler{
		products: products, targets: targets, publications: publications,
		attributes: attributes, templates: templates, schema: schema,
		rules: byChannel, brands: brandByChannel,
		credentials: credentials, ids: ids,
	}
}

// Handle, kanal kurulumunu yazar.
func (h *SaveChannelSetupHandler) Handle(ctx context.Context,
	req *SaveChannelSetupRequest) (*application.ChannelSetupResponse, error) {

	if strings.TrimSpace(req.SellerID) == "" {
		return nil, domain.ErrOwnerRequired()
	}

	p, err := h.products.ForListing(ctx, req.SellerID, req.ProductID)
	if err != nil {
		return nil, err
	}

	targets, err := h.buildTargets(ctx, req, p)
	if err != nil {
		return nil, err
	}
	if err := domain.ValidateTargets(targets); err != nil {
		return nil, err
	}

	publications, notices, err := h.buildPublications(req, p, targets)
	if err != nil {
		return nil, err
	}

	values, err := h.buildAttributeValues(req, p)
	if err != nil {
		return nil, err
	}
	if err := h.validateAttributes(ctx, p, targets, values); err != nil {
		return nil, err
	}

	// ÜÇ YAZMA, ÜÇ AYRI DEPO. Birbirine bağlı olmayan üç tablo: hedefler
	// ürün başına, kanal değerleri varyant başına, öznitelikler ikisinin
	// de olabildiği yerde. Yarım kalırsa ekran yeniden kaydedildiğinde
	// üçü de baştan yazılıyor.
	if err := h.targets.Replace(ctx, req.SellerID, p.ID, targets); err != nil {
		return nil, err
	}
	// İLAN SATIRLARI VE GÖNDERİM İŞLERİ AYNI İŞLEMDE (change 20 · 6.1).
	jobs, blocked := h.buildDispatches(req, p, targets)
	if err := h.publications.ReplaceWithDispatches(ctx, req.SellerID,
		p.ID, publications, jobs); err != nil {
		return nil, err
	}
	if err := h.attributes.Replace(ctx, req.SellerID, p.ID, values); err != nil {
		return nil, err
	}

	return &application.ChannelSetupResponse{
		ProductID: p.ID,
		Targets:   toTargetViews(targets),
		Values:    toPublicationViews(p.Variants, publications, notices),
		Brands:    h.resolveBrands(ctx, p, targets),
		// KURAL ANLATIMI HER ZAMAN DÖNÜYOR: değer değişmese de
		// kullanıcı o kanalın ne beklediğini görebilsin.
		FieldRules: h.describeRules(uniqueChannels(targets)),
		// EKSİK HEDEFLER KAYIT ANINDA SÖYLENİYOR (change 20 · 6.2):
		// iş açılmayan hedef ve sebebi dönüyor. Sessizce atlansaydı
		// kullanıcı ürünün neden pazaryerinde görünmediğini günler
		// sonra arardı.
		DispatchBlocked: blocked,
	}, nil
}

// buildDispatches, gönderilebilir hedefler için iş kurar.
//
// EKSİK ALANI OLAN HEDEF İÇİN İŞ AÇILMIYOR (change 20 · 6.2). Açılsaydı
// iş kuyrukta dönüp dönüp pazaryerinin hata cevabını alırdı; her deneme
// hız sınırından yer ve kullanıcı sebebi ancak son hata metninde
// görürdü.
//
// BAYRAK KAPALIYSA HİÇ İŞ AÇILMIYOR: kurulumu düzeltmek için yapılan
// kayıt ürünü yeniden göndermiyor.
func (h *SaveChannelSetupHandler) buildDispatches(
	req *SaveChannelSetupRequest, p *domain.ListedProduct,
	targets []domain.ChannelTarget) ([]domain.ProductDispatch,
	[]application.DispatchBlockedView) {

	if !req.Dispatch {
		return nil, nil
	}

	jobs := make([]domain.ProductDispatch, 0, len(targets))
	blocked := []application.DispatchBlockedView{}

	for _, t := range targets {
		if reason := dispatchBlockReason(t, p); reason != "" {
			blocked = append(blocked, application.DispatchBlockedView{
				Channel:         t.Channel,
				TargetPartnerID: t.TargetPartnerID,
				Reason:          reason,
			})
			continue
		}
		job, err := domain.NewProductDispatch(domain.NewDispatchRequest{
			ID:              h.ids.NewID(),
			SellerID:        req.SellerID,
			ProductID:       p.ID,
			Channel:         t.Channel,
			TargetPartnerID: t.TargetPartnerID,
		})
		if err != nil {
			// DOMAIN KURALI KESTİYSE SEBEP KULLANICIYA YAZILIYOR,
			// kayıt düşürülmüyor: ürünün sisteme girmesi için bir
			// engel yok.
			blocked = append(blocked, application.DispatchBlockedView{
				Channel:         t.Channel,
				TargetPartnerID: t.TargetPartnerID,
				Reason:          err.Error(),
			})
			continue
		}
		jobs = append(jobs, *job)
	}
	return jobs, blocked
}

// dispatchBlockReason, hedefin neden gönderilemediğini söyler.
//
// ÜÇ ŞART: pazaryeri kategorisi seçilmiş olmalı, aktarım şablonu
// bağlanmış olmalı, üründe en az bir varyant olmalı. Üçü de gönderim
// gövdesinin ZORUNLU parçası; biri eksikken gönderim pazaryerinden
// kesin hata alıyor.
//
// MARKA BURADA KONTROL EDİLMİYOR: marka çözümlemesi ağ çağrısı ve
// kayıt anında düşebiliyor. Çözülemeyen marka zaten uyarı olarak
// dönüyor (resolveBrands) ve gönderim o uyarıyla kullanıcının kararına
// bırakılıyor.
func dispatchBlockReason(t domain.ChannelTarget,
	p *domain.ListedProduct) string {

	if strings.TrimSpace(t.ChannelCategoryExternalID) == "" {
		return "Pazaryeri kategorisi seçilmediği için gönderim işi " +
			"açılmadı."
	}
	if strings.TrimSpace(t.TemplateID) == "" {
		return "Aktarım şablonu seçilmediği için gönderim işi açılmadı. " +
			"Kargo şablonu ve hazırlık süresi gibi alanlar oradan geliyor."
	}
	if len(p.Variants) == 0 {
		return "Üründe varyant olmadığı için gönderim işi açılmadı."
	}
	return ""
}

// describeRules, verilen kanalların alan kurallarını anlatıma çevirir.
//
// KURAL TEK YERDE: metin de kuralı uygulayan adaptörden geliyor.
// Ekranda kanal adı geçen tek bir koşul yok.
func (h *SaveChannelSetupHandler) describeRules(
	channels []string) []application.ChannelFieldRuleView {

	out := []application.ChannelFieldRuleView{}
	for _, channel := range channels {
		rules, known := h.rules[channel]
		if !known {
			continue
		}
		for field, text := range rules.Describe() {
			out = append(out, application.ChannelFieldRuleView{
				Channel: channel, Field: string(field), Text: text,
			})
		}
	}
	// SIRA SABİT: eşleme gezintisi her koşuda başka sıra veriyor ve
	// yanıt karşılaştıran test kendiliğinden kırılıyordu.
	sort.Slice(out, func(i, j int) bool {
		if out[i].Channel != out[j].Channel {
			return out[i].Channel < out[j].Channel
		}
		return out[i].Field < out[j].Field
	})
	return out
}

// resolveBrands, ortak marka adını her kanal için çözer.
//
// SONUÇ YAZMAYI DURDURMUYOR: ürün sisteme kaydediliyor, yalnız
// çözülemeyen marka uyarı olarak dönüyor. Gönderim o uyarıyla birlikte
// kullanıcının kararına bırakılıyor.
//
// ÇÖZÜMLEME HATASI DA UYARIYA DÖNÜŞÜYOR: marka servisi düştüğünde ürün
// kaydının düşmesi için bir sebep yok.
func (h *SaveChannelSetupHandler) resolveBrands(ctx context.Context,
	p *domain.ListedProduct, targets []domain.ChannelTarget) []application.BrandResolution {

	if len(h.brands) == 0 || strings.TrimSpace(p.BrandName) == "" {
		return nil
	}

	out := make([]application.BrandResolution, 0, len(targets))
	for _, channel := range uniqueChannels(targets) {
		resolver := h.brands[channel]
		if resolver == nil {
			continue
		}

		var creds map[string]string
		if resolver.NeedsCredentials() {
			if h.credentials == nil {
				out = append(out, application.BrandResolution{
					Channel: channel, Name: p.BrandName,
					Warning: "bu kanal için doğrulanmış bağlantı yok",
				})
				continue
			}
			resolved, err := h.credentials.For(ctx, channel)
			if err != nil {
				out = append(out, application.BrandResolution{
					Channel: channel, Name: p.BrandName,
					Warning: err.Error(),
				})
				continue
			}
			creds = resolved
		}

		categoryID := ""
		for _, t := range targets {
			if t.Channel == channel {
				categoryID = t.ChannelCategoryExternalID
				break
			}
		}

		result, err := resolver.Resolve(ctx, creds, application.BrandRequest{
			Name:               p.BrandName,
			CategoryExternalID: categoryID,
		})
		if err != nil {
			out = append(out, application.BrandResolution{
				Channel: channel, Name: p.BrandName, Warning: err.Error(),
			})
			continue
		}
		out = append(out, result)
	}
	return out
}

// buildTargets, kanal hedeflerini kurar ve ŞABLONU DOĞRULAR.
//
// ŞABLONSUZ SATICIYA GÖNDERİM HAZIRLANMIYOR: şablon kargo firmasını ve
// depo adresini taşıyor, onlarsız kanal isteği eksik gider.
func (h *SaveChannelSetupHandler) buildTargets(ctx context.Context,
	req *SaveChannelSetupRequest, p *domain.ListedProduct) (
	[]domain.ChannelTarget, error) {

	out := make([]domain.ChannelTarget, 0, len(req.Targets))
	for _, in := range req.Targets {
		channel := strings.TrimSpace(in.Channel)
		if channel == "" {
			return nil, domain.ErrChannelRequired()
		}
		partnerID := strings.TrimSpace(in.TargetPartnerID)
		if partnerID == "" {
			return nil, domain.ErrTransferTemplatePartnerRequired()
		}

		templateID := strings.TrimSpace(in.TemplateID)
		if templateID == "" {
			return nil, domain.ErrTransferTemplateMissing(channel)
		}
		// ŞABLON SAHİPLİĞİ DENETLENİYOR: başka satıcının şablonu
		// seçilemiyor, çünkü o şablon başka bir deponun adresini taşıyor.
		t, err := h.templates.FindByID(ctx, req.SellerID, templateID)
		if err != nil {
			return nil, err
		}
		if t.TargetPartnerID != partnerID || t.Channel != channel {
			return nil, domain.ErrTransferTemplateMissing(channel)
		}

		out = append(out, domain.ChannelTarget{
			ID:                        h.ids.NewID(),
			SellerID:                  req.SellerID,
			ProductID:                 p.ID,
			Channel:                   channel,
			TargetPartnerID:           partnerID,
			TemplateID:                templateID,
			ChannelCategoryExternalID: strings.TrimSpace(in.ChannelCategoryExternalID),
		})
	}
	return out, nil
}

// buildPublications, her varyant × kanal için satırı kurar.
//
// ÖNCE ORTAK DEĞER KANAL KURALINDAN GEÇİYOR, sonra elle yazılanlar
// uygulanıyor. Elle yazılan değer kurala SOKULMUYOR: kullanıcı ne
// yazdıysa o gidiyor.
//
// İki adımın sırası güvenliği tek başına sağlamıyor — koruma domain'de:
// ApplyDerived elle yazılmış işaretli alana dokunmuyor. Buradaki sıra
// yalnız okunurluk için.
func (h *SaveChannelSetupHandler) buildPublications(
	req *SaveChannelSetupRequest, p *domain.ListedProduct,
	targets []domain.ChannelTarget) ([]domain.ChannelPublication,
	map[string][]domain.ChannelFieldNotice, error) {

	// Elle yazılan değerler (varyant sırası, kanal) ikilisine göre
	// indeksleniyor: her varyant için listeyi baştan taramak gereksiz.
	overrides := map[string]ChannelValueInput{}
	for _, v := range req.Values {
		overrides[channelKey(v.VariantPosition, v.Channel)] = v
	}

	// SATIR BAŞINA BİR HEDEF, KANAL BAŞINA DEĞİL (change 20 · ADR-0048).
	//
	// Aynı ürün aynı pazaryerinde İKİ SATICIYLA satılabiliyor ve her
	// birinin ayrı ilanı, ayrı pazaryeri kimliği, ayrı stoğu oluyor.
	// Kanala göre tek satır üretilseydi ikinci satıcının ilanı hiç
	// doğmazdı.
	notices := map[string][]domain.ChannelFieldNotice{}
	out := make([]domain.ChannelPublication, 0,
		len(p.Variants)*len(targets))

	for _, variant := range p.Variants {
		common := domain.CommonValuesOf(variant, nil)

		for _, target := range targets {
			channel := target.Channel
			pub, err := domain.NewChannelPublication(
				h.ids.NewID(), req.SellerID, variant.ID, channel)
			if err != nil {
				return nil, nil, err
			}
			// ÜRÜN ATFI SATIRIN KENDİSİNE YAZILIYOR: depo onu
			// varyanttan türetmiyor, çünkü varyant→ürün eşlemesi
			// Katalog'da ve iki context birbirinin tablosunu okumuyor
			// (ADR-0055 §2). Boş bırakılırsa NOT NULL kısıtı yazma
			// anında kesiyor.
			pub.ProductID = p.ID
			pub.TargetPartnerID = target.TargetPartnerID

			// KANAL KURALI TEK YERDE: adaptöre soruluyor.
			derived := common
			var reasons map[domain.ChannelField]string
			if rules, known := h.rules[channel]; known {
				derived, reasons = rules.Apply(common, true)
			}
			pub.ApplyDerived(derived)

			if in, found := overrides[channelKey(variant.Position, channel)]; found {
				if err := applyOverrides(pub, in); err != nil {
					return nil, nil, err
				}
			}

			// DEĞİŞEN ALANLAR NOT OLARAK DÖNÜYOR — sessiz kırpma yok.
			key := channelKey(variant.Position, channel)
			notices[key] = domain.DiffChannelValues(common, derived, reasons)
			out = append(out, *pub)
		}
	}
	return out, notices, nil
}

// applyOverrides, ekranın gönderdiği elle yazılmış alanları uygular.
func applyOverrides(pub *domain.ChannelPublication, in ChannelValueInput) error {
	if in.Barcode != nil {
		pub.OverrideBarcode(strings.TrimSpace(*in.Barcode))
	}
	if in.MerchantSKU != nil {
		pub.OverrideMerchantSKU(strings.TrimSpace(*in.MerchantSKU))
	}
	if in.ListPrice != nil {
		m, err := parseMoneyOrNil(*in.ListPrice)
		if err != nil {
			return err
		}
		pub.OverrideListPrice(m)
	}
	if in.SalePrice != nil {
		m, err := parseMoneyOrNil(*in.SalePrice)
		if err != nil {
			return err
		}
		pub.OverrideSalePrice(m)
	}
	if in.VATRate != nil {
		m, err := parseMoneyOrNil(*in.VATRate)
		if err != nil {
			return err
		}
		pub.OverrideVATRate(m)
	}
	if in.Stock != nil {
		q, err := parseQuantityOrNil(*in.Stock)
		if err != nil {
			return err
		}
		pub.OverrideStock(q)
	}
	return nil
}

// buildAttributeValues, kanal formunda doldurulan değerleri kurar.
//
// VARYANT SIRASI KİMLİĞE ÇEVRİLİYOR: ekran sıra gönderiyor çünkü yeni
// üründe varyant kimliği henüz istemcide yok.
func (h *SaveChannelSetupHandler) buildAttributeValues(
	req *SaveChannelSetupRequest, p *domain.ListedProduct) (
	[]domain.ChannelAttributeValue, error) {

	byPosition := map[int]string{}
	for _, v := range p.Variants {
		byPosition[v.Position] = v.ID
	}

	out := make([]domain.ChannelAttributeValue, 0, len(req.Attributes))
	for _, in := range req.Attributes {
		value := domain.ChannelAttributeValue{
			ID:                  h.ids.NewID(),
			SellerID:            req.SellerID,
			ProductID:           p.ID,
			Channel:             strings.TrimSpace(in.Channel),
			AttributeExternalID: strings.TrimSpace(in.AttributeExternalID),
			ValueExternalID:     strings.TrimSpace(in.ValueExternalID),
			ValueText:           strings.TrimSpace(in.ValueText),
		}
		if in.VariantPosition > 0 {
			// BİLİNMEYEN SIRA HATA (ADR-0052 §3).
			//
			// Önce kimlik sessizce boş kalıyor ve değer "bütün
			// varyantlara ortak" sayılıyordu: ekranın yanlış sıra
			// göndermesi veritabanına yanlış veri olarak giriyor ve
			// hiçbir yerde görünmüyordu.
			id, ok := byPosition[in.VariantPosition]
			if !ok {
				return nil, domain.ErrVariantPositionUnknown(
					in.VariantPosition)
			}
			value.VariantID = id
		}
		out = append(out, value)
	}
	return out, nil
}

// validateAttributes, doldurulan değerleri kanalın şemasına karşı sınar.
//
// ZORUNLU ÖZNİTELİK EKSİKSE GÖNDERİM HAZIRLANMIYOR. Kanal bunu zaten
// reddediyor ama cevabı dakikalar sonra geliyor; burada reddetmek
// kullanıcıya anında söylüyor.
func (h *SaveChannelSetupHandler) validateAttributes(ctx context.Context,
	p *domain.ListedProduct, targets []domain.ChannelTarget,
	values []domain.ChannelAttributeValue) error {

	if h.schema == nil {
		return nil
	}

	variantIDs := make([]string, 0, len(p.Variants))
	for _, v := range p.Variants {
		variantIDs = append(variantIDs, v.ID)
	}

	for _, t := range targets {
		if t.ChannelCategoryExternalID == "" {
			continue
		}
		attrs, err := h.schema.ForCategory(ctx, t.Channel,
			t.ChannelCategoryExternalID)
		if err != nil {
			return err
		}
		if len(attrs) == 0 {
			// ŞEMA HENÜZ ÇEKİLMEMİŞ: doğrulama yapılmıyor. Boş şemayla
			// "zorunlu alan yok" demek yanlış olurdu ama gönderimi
			// engellemek de yanlış — eksik, kanalın kendi cevabında
			// görünecek.
			continue
		}

		channelValues := make([]domain.ChannelAttributeValue, 0, len(values))
		for _, v := range values {
			if v.Channel == t.Channel {
				channelValues = append(channelValues, v)
			}
		}
		if err := domain.ValidateAttributeValues(t.Channel, attrs,
			variantIDs, channelValues); err != nil {
			return err
		}
	}
	return nil
}

// channelKey, varyant sırası ve kanal için indeks anahtarı.
func channelKey(position int, channel string) string {
	return strings.TrimSpace(channel) + "|" + itoa(position)
}

// itoa, küçük tam sayıyı metne çevirir.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}

// uniqueChannels, hedeflerdeki kanalları tekilleştirir.
//
// AYNI KANALA İKİ SATICI SEÇİLEBİLİYOR ama kanal değerleri satıcıya göre
// değişmiyor: barkod ve fiyat ürünün, satıcının değil. Bu yüzden kanal
// başına tek satır yazılıyor.
func uniqueChannels(targets []domain.ChannelTarget) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(targets))
	for _, t := range targets {
		if seen[t.Channel] {
			continue
		}
		seen[t.Channel] = true
		out = append(out, t.Channel)
	}
	return out
}

// toTargetViews, hedefleri yanıt tipine çevirir.
func toTargetViews(targets []domain.ChannelTarget) []application.ChannelTargetView {
	out := make([]application.ChannelTargetView, 0, len(targets))
	for _, t := range targets {
		out = append(out, application.ChannelTargetView{
			Channel:                   t.Channel,
			TargetPartnerID:           t.TargetPartnerID,
			TemplateID:                t.TemplateID,
			ChannelCategoryExternalID: t.ChannelCategoryExternalID,
			Ready:                     t.Ready(),
		})
	}
	return out
}

// toPublicationViews, kanal satırlarını yanıt tipine çevirir.
func toPublicationViews(variants []domain.ListedVariant,
	publications []domain.ChannelPublication,
	notices map[string][]domain.ChannelFieldNotice) []application.ChannelValueView {

	position := map[string]int{}
	for _, v := range variants {
		position[v.ID] = v.Position
	}

	out := make([]application.ChannelValueView, 0, len(publications))
	for _, p := range publications {
		pos := position[p.VariantID]
		view := application.ChannelValueView{
			VariantPosition: pos,
			Channel:         p.Channel,
			Barcode:         p.Values.Barcode,
			MerchantSKU:     p.Values.MerchantSKU,
			ListPrice:       moneyOrEmpty(p.Values.ListPrice),
			SalePrice:       moneyOrEmpty(p.Values.SalePrice),
			VATRate:         moneyOrEmpty(p.Values.VATRate),
			Overridden: application.ChannelFieldFlagsView{
				Barcode:     p.Overridden.Barcode,
				MerchantSKU: p.Overridden.MerchantSKU,
				ListPrice:   p.Overridden.ListPrice,
				SalePrice:   p.Overridden.SalePrice,
				VATRate:     p.Overridden.VATRate,
				Stock:       p.Overridden.Stock,
			},
		}
		for _, n := range notices[channelKey(pos, p.Channel)] {
			view.Notices = append(view.Notices, application.ChannelNoticeView{
				Field:    string(n.Field),
				Original: n.Original,
				Applied:  n.Applied,
				Reason:   n.Reason,
			})
		}
		out = append(out, view)
	}
	return out
}

// moneyOrEmpty, boş olabilen parayı metne çevirir.
func moneyOrEmpty(m *domain.Money) string {
	if m == nil {
		return ""
	}
	return m.String()
}

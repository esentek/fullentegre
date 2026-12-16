// ROL:     INBOUND PORT
//          Bir kanal kategorisinin öznitelik formunu verir (change 19).
// KALIP:   Query Handler (CQRS) — YALNIZ OKUYOR

package query

import (
	"context"
	"strings"
	"time"

	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/domain"
)

// ChannelAttributeFormRequest, öznitelik formu isteği.
type ChannelAttributeFormRequest struct {
	SellerID string `query:"seller_id"`

	Channel            string `query:"channel"`
	CategoryExternalID string `query:"category_external_id"`

	// Refresh, şemanın kanaldan yeniden çekilmesini ister.
	//
	// Kullanıcı "listeyi tazele" dediğinde açılıyor. Kendiliğinden
	// tazeleme yaşa bakıyor; bu bayrak onu atlatıyor.
	Refresh bool `query:"refresh"`
}

// schemaMaxAge, saklanan şemanın ne kadar bayat olabileceği.
//
// BİR HAFTA: kanallar öznitelik listesini nadiren değiştiriyor ve dört
// kanalın kategori servisleri hız sınırlı — biri dakikada elli istek.
// Her form açılışında çekmek o sınırı yerdi.
const schemaMaxAge = 7 * 24 * time.Hour

// ListChannelAttributesHandler, kanal kategorisinin formunu verir.
//
// ŞEMA SAKLANANDAN OKUNUYOR; bayatsa ya da hiç yoksa kanaldan çekilip
// saklanıyor. Kullanıcı kategoriyi seçtiği anda form dolmak zorunda.
type ListChannelAttributesHandler struct {
	schema      application.ChannelAttributeRepository
	sources     map[string]application.ChannelAttributeSource
	credentials application.MarketplaceCredentials
}

func NewListChannelAttributesHandler(
	schema application.ChannelAttributeRepository,
	sources []application.ChannelAttributeSource,
	credentials application.MarketplaceCredentials,
) *ListChannelAttributesHandler {
	byChannel := make(map[string]application.ChannelAttributeSource, len(sources))
	for _, s := range sources {
		if s == nil {
			continue
		}
		byChannel[s.Channel()] = s
	}
	return &ListChannelAttributesHandler{
		schema: schema, sources: byChannel, credentials: credentials,
	}
}

// Handle, formu verir.
func (h *ListChannelAttributesHandler) Handle(ctx context.Context,
	req *ChannelAttributeFormRequest) (
	*application.ChannelAttributeFormResponse, error) {

	if strings.TrimSpace(req.SellerID) == "" {
		return nil, domain.ErrOwnerRequired()
	}
	channel := strings.TrimSpace(req.Channel)
	if channel == "" {
		return nil, domain.ErrChannelRequired()
	}
	categoryID := strings.TrimSpace(req.CategoryExternalID)
	if categoryID == "" {
		return nil, domain.ErrProductCategoryRequired()
	}

	if h.shouldRefresh(ctx, channel, categoryID, req.Refresh) {
		// ÇEKİM BAŞARISIZSA SAKLANAN ŞEMA KULLANILIYOR: bayat liste,
		// hiç liste olmamasından iyi. Hata yutulmuyor, yalnız forma
		// engel olmuyor.
		_ = h.refresh(ctx, channel, categoryID)
	}

	attrs, err := h.schema.ForCategory(ctx, channel, categoryID)
	if err != nil {
		return nil, err
	}

	out := &application.ChannelAttributeFormResponse{
		Channel:            channel,
		CategoryExternalID: categoryID,
		Required:           []application.ChannelAttributeView{},
		Optional:           []application.ChannelAttributeView{},
		Fetched:            len(attrs) > 0,
	}

	// ZORUNLULAR VE OPSİYONELLER AYRI LİSTE: ekran zorunluları üstte,
	// opsiyonelleri KAPALI bir bölümde gösteriyor. Bir kanalın opsiyonel
	// listesi otuzdan fazla alan olabiliyor ve hepsi açıkken zorunlular
	// kayboluyor.
	for _, a := range domain.SortChannelAttributes(attrs) {
		// ÜRÜN FORMUNUN DOLDURDUĞU ALAN FORMA GİRMİYOR.
		//
		// Pazaryerleri kategori öznitelik listesinde kendi temel
		// alanlarını da döndürüyor: barkod, satıcı stok kodu, ürün
		// adı, marka, KDV, görsel. Hepsi ürün ve varyant formunda
		// zaten dolduruluyor; burada ikinci kez sorulduklarında
		// kullanıcı aynı değeri iki yere yazıyor ve ikisi sapıyor.
		if a.SuppliedByProduct {
			continue
		}
		view, err := h.toView(ctx, a)
		if err != nil {
			return nil, err
		}
		if a.Required {
			out.Required = append(out.Required, view)
			continue
		}
		out.Optional = append(out.Optional, view)
	}
	return out, nil
}

// shouldRefresh, şemanın tazelenmesi gerekip gerekmediğini söyler.
func (h *ListChannelAttributesHandler) shouldRefresh(ctx context.Context,
	channel, categoryID string, forced bool) bool {

	if h.sources[channel] == nil {
		return false
	}
	if forced {
		return true
	}
	fetchedAt, err := h.schema.FetchedAt(ctx, channel, categoryID)
	if err != nil {
		return true
	}
	return fetchedAt.IsZero() || time.Since(fetchedAt) > schemaMaxAge
}

// refresh, şemayı kanaldan çekip saklar.
func (h *ListChannelAttributesHandler) refresh(ctx context.Context,
	channel, categoryID string) error {

	source := h.sources[channel]
	if source == nil {
		return nil
	}

	var creds map[string]string
	if source.NeedsCredentials() {
		if h.credentials == nil {
			return domain.ErrNoMarketplaceConnection(channel)
		}
		resolved, err := h.credentials.For(ctx, channel)
		if err != nil {
			return err
		}
		creds = resolved
	}

	attrs, options, err := source.FetchAttributes(ctx, creds, categoryID)
	if err != nil {
		return err
	}
	if len(attrs) == 0 {
		// BOŞ ŞEMA YAZILMIYOR: saklanan listeyi boşaltmak, var olan
		// bilgiyi kaybetmek olurdu.
		return nil
	}
	return h.schema.Replace(ctx, channel, categoryID, attrs, options)
}

// toView, bir özniteliği yanıt tipine çevirir.
//
// DEĞER LİSTESİ AYRI OKUNUYOR: bir özniteliğin binlerce değeri
// olabiliyor ve şema okunurken hepsini taşımak formu açmak için
// megabaytlarca veri okumak olurdu.
func (h *ListChannelAttributesHandler) toView(ctx context.Context,
	a domain.ChannelAttribute) (application.ChannelAttributeView, error) {

	view := application.ChannelAttributeView{
		ID:                   a.AttributeExternalID,
		Name:                 a.Name,
		Required:             a.Required,
		VariantAxis:          a.VariantAxis,
		SplitsCard:           a.SplitsCard,
		AllowsCustomValue:    a.AllowsCustomValue,
		AllowsMultipleValues: a.AllowsMultipleValues,
	}

	options, err := h.schema.OptionsFor(ctx, a.Channel,
		a.CategoryExternalID, a.AttributeExternalID)
	if err != nil {
		return application.ChannelAttributeView{}, err
	}
	for _, o := range options {
		view.Options = append(view.Options,
			application.ChannelAttributeOptionView{
				Value: o.ValueExternalID,
				Label: o.ValueLabel,
			})
	}
	return view, nil
}

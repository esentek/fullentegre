// ROL:     INBOUND PORT
//          Bir ürünün ilanlarını satıcıya göre gruplanmış verir
//          (change 20 · 6.8).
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

// GetProductListingsRequest, ürünün ilanlarını isteme.
type GetProductListingsRequest struct {
	ProductID string `params:"id"`
	SellerID  string `query:"seller_id"`
}

// GetProductListingsHandler, ürünün ilanlarını verir.
//
// SATICI BAŞLIĞI ALTINDA GRUPLANIYOR: aynı ürün iki satıcının
// mağazasında AYRI ilanlarla duruyor — ayrı pazaryeri kimliği, ayrı
// stok, ayrı fiyat (ADR-0048). Karıştırılırsa kullanıcı hangi stoğun
// kime ait olduğunu göremiyor.
//
// İZİN MATRİSİ BURADAN GELİYOR (ADR-0054 §3): ekran düğmeleri bu
// yanıttan çiziyor ve kanal adına bakan tek bir koşul taşımıyor.
type GetProductListingsHandler struct {
	products     application.CatalogProducts
	publications application.ChannelPublicationRepository
	dispatches   application.ProductDispatchRepository
	sellers      application.SellerDirectory

	actions map[string]application.ChannelListingActions
}

func NewGetProductListingsHandler(
	products application.CatalogProducts,
	publications application.ChannelPublicationRepository,
	dispatches application.ProductDispatchRepository,
	sellers application.SellerDirectory,
	actions []application.ChannelListingActions,
) *GetProductListingsHandler {

	byChannel := make(map[string]application.ChannelListingActions,
		len(actions))
	for _, a := range actions {
		if a != nil {
			byChannel[a.Channel()] = a
		}
	}
	return &GetProductListingsHandler{
		products: products, publications: publications,
		dispatches: dispatches, sellers: sellers, actions: byChannel,
	}
}

// Handle, ürünün ilanlarını verir.
func (h *GetProductListingsHandler) Handle(ctx context.Context,
	req *GetProductListingsRequest) (
	*application.ProductListingsResponse, error) {

	if strings.TrimSpace(req.SellerID) == "" {
		return nil, domain.ErrOwnerRequired()
	}

	p, err := h.products.ForListing(ctx, req.SellerID, req.ProductID)
	if err != nil {
		return nil, err
	}

	pubs, err := h.publications.ForProduct(ctx, req.SellerID, p.ID)
	if err != nil {
		return nil, err
	}

	// VARYANT ETİKETİ EKRANDA GÖRÜNÜYOR, pazaryerine gitmiyor
	// (ADR-0049). Kullanıcı hangi satırın hangi varyant olduğunu
	// ondan anlıyor.
	labels := map[string]string{}
	for _, v := range p.Variants {
		labels[v.ID] = v.Label
	}

	names := h.sellerNames(ctx)

	grouped := map[string][]application.ChannelListingView{}
	for _, pub := range pubs {
		grouped[pub.TargetPartnerID] = append(
			grouped[pub.TargetPartnerID],
			h.toListingView(pub, labels[pub.VariantID]))
	}

	out := &application.ProductListingsResponse{
		ProductID: p.ID,
		Variants:  toVariantViews(p.Variants),
	}
	for partnerID, listings := range grouped {
		// SIRA SABİT: eşleme gezintisi her koşuda başka sıra veriyor
		// ve yanıt karşılaştıran test kendiliğinden kırılıyordu.
		sort.Slice(listings, func(i, j int) bool {
			if listings[i].Channel != listings[j].Channel {
				return listings[i].Channel < listings[j].Channel
			}
			return listings[i].Barcode < listings[j].Barcode
		})
		out.Sellers = append(out.Sellers, application.SellerListingsView{
			TargetPartnerID: partnerID,
			TargetName:      names[partnerID],
			Listings:        listings,
		})
	}
	sort.Slice(out.Sellers, func(i, j int) bool {
		return out.Sellers[i].TargetPartnerID <
			out.Sellers[j].TargetPartnerID
	})

	out.Dispatches = h.dispatchViews(ctx, req.SellerID, p.ID, names)
	return out, nil
}

// toVariantViews, varyantları ekran görünümüne çevirir.
//
// İLANI OLMAYAN VARYANT DA LİSTEDE: ekran "bu varyant hiçbir yere
// gitmemiş" diyebilsin. İlan satırlarından türetilseydi o varyant hiç
// görünmez ve kullanıcı eksiği fark etmezdi.
func toVariantViews(
	variants []domain.ListedVariant) []application.ListedVariantView {

	out := make([]application.ListedVariantView, 0, len(variants))
	for _, v := range variants {
		view := application.ListedVariantView{
			ID:          v.ID,
			Position:    v.Position,
			Label:       v.Label,
			Barcode:     v.Barcode,
			MerchantSKU: v.MerchantSKU,
			SalePrice:   moneyText(v.SalePrice),
		}
		// STOK NULL KALABİLİR: "stok girilmemiş" ile "stok sıfır"
		// aynı şey değil. Ekran ilkinde kutuyu boş, ikincisinde 0
		// gösteriyor.
		view.Stock = stockAdedi(v.Stock)
		out = append(out, view)
	}
	return out
}

// toListingView, bir ilanı ekran görünümüne çevirir.
func (h *GetProductListingsHandler) toListingView(
	pub domain.ChannelPublication,
	label string) application.ChannelListingView {

	view := application.ChannelListingView{
		Channel:      pub.Channel,
		VariantID:    pub.VariantID,
		VariantLabel: label,
		Barcode:      pub.Values.Barcode,
		MerchantSKU:  pub.Values.MerchantSKU,
		ExternalID:   pub.ExternalID,
		// PAZARYERİNİN KENDİ BAŞLIĞI: boşsa ekran bizimkini gösteriyor.
		ListingTitle: pub.ListingTitle,
		// HAM STATÜ OLDUĞU GİBİ GİDİYOR (ADR-0054 §1): çevrilirse
		// kullanıcı pazaryeri panelinde aynı kelimeyi bulamıyor.
		ExternalStatus: pub.ExternalStatus,
		LastError:      pub.LastError,
		AllowedActions: []string{},
	}
	if pub.ExternalStatusAt != nil {
		view.ExternalStatusAt = pub.ExternalStatusAt.
			UTC().Format(time.RFC3339)
	}
	if pub.Values.Stock != nil {
		adet := int64(*pub.Values.Stock / domain.OneUnit)
		view.Stock = &adet
	}
	if pub.Values.SalePrice != nil {
		text := pub.Values.SalePrice.String()
		view.SalePrice = &text
	}

	// SINIFLANDIRMA PAYLAŞILIYOR, KOPYALANMIYOR: aynı hesabı "Satıcı /
	// Pazaryeri Ürünleri" ekranı da yapıyor ve iki kopya zamanla
	// ayrışırdı — birine yeni bir alan eklenir, ötekine eklenmez ve
	// iki ekran aynı ilan için başka kova gösterirdi. Ortak kod
	// query/listing_status.go içinde.
	//
	// SAYILAR DA GİDİYOR: üç pazaryerinde alt durum ham statüden değil
	// stok ve fiyattan türüyor (ADR-0054 §1 ile çelişmiyor — ham statü
	// yine olduğu gibi duruyor, bu ayrı bir eksen).
	fields := classifyListing(h.actions[pub.Channel],
		application.ListingStatusInput{
			ExternalStatus: pub.ExternalStatus,
			// STATÜ OKUNDU MU: zaman damgası varsa mutabakat döngüsü
			// bu ilanı en az bir kez sormuş demektir.
			// Hepsiburada'nın adsız kovaları bu ayrıma dayanıyor.
			StatusRead: pub.ExternalStatusAt != nil,
			Stock:      view.Stock,
			SalePrice:  pub.Values.SalePrice,
			// SEBEP METNİ HAM (ADR-0054 §4): pazaryerinin kendi
			// cümlesi olduğu gibi gidiyor, çevrilmiyor.
			Reason: pub.LastError,
		})

	// HAM STATÜ BOŞSA KANALIN KENDİ YAZDIĞI AD: Hepsiburada "tükendi"
	// ve "satışa kapalı" için metin döndürmüyor ve boş statü
	// kullanıcıya hiçbir şey söylemiyordu. Ham karşılığı
	// `status_source` alanında duruyor.
	view.ExternalStatus = displayStatus(pub.ExternalStatus, fields.Status)
	view.ExternalStatusRaw = rawStatus(pub.ExternalStatus, fields.Status)
	view.StatusGroup = fields.Status.Group
	view.StatusDetail = fields.Status.Detail
	view.StatusReason = fields.Status.Reason
	view.EditableFields = fields.Status.EditableFields
	view.AllowedActions = fields.Allowed
	view.BlockedActions = fields.Blocked
	return view
}

// dispatchViews, hedef başına gönderim durumunu verir.
//
// HATA DURUMU YANITI DÜŞÜRMÜYOR: gönderim defteri okunamasa bile
// ilanlar gösteriliyor. İkisi ayrı bilgi; biri yoksa öteki hâlâ işe
// yarıyor.
func (h *GetProductListingsHandler) dispatchViews(ctx context.Context,
	sellerID, productID string,
	names map[string]string) []application.DispatchStatusView {

	if h.dispatches == nil {
		return nil
	}
	jobs, err := h.dispatches.ForProduct(ctx, sellerID, productID)
	if err != nil {
		return nil
	}

	out := make([]application.DispatchStatusView, 0, len(jobs))
	for _, j := range jobs {
		view := application.DispatchStatusView{
			Channel:         j.Channel,
			TargetPartnerID: j.TargetPartnerID,
			TargetName:      names[j.TargetPartnerID],
			Status:          string(j.Status),
			AttemptCount:    j.AttemptCount,
			// PAZARYERİNİN KENDİ METNİ, HAM (ADR-0054 §4).
			LastError: j.LastError,
		}
		if !j.UpdatedAt.IsZero() {
			view.UpdatedAt = j.UpdatedAt.UTC().Format(time.RFC3339)
		}
		out = append(out, view)
	}
	return out
}

// sellerNames, satıcı kimliğinden adını çözer.
//
// AD BULUNAMAZSA BOŞ KALIYOR: ekran o zaman kimliği gösteriyor. Uydurma
// bir ad yazmak, kullanıcıyı yanlış satıcının stoğuna bakmaya
// yönlendirirdi.
func (h *GetProductListingsHandler) sellerNames(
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

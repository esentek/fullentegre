// ROL:     INBOUND PORT
//          Ürünün kanal kurulumunu verir (change 19).
// KALIP:   Query Handler (CQRS) — YALNIZ OKUYOR

package query

import (
	"context"
	"strings"

	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/domain"
)

// GetChannelSetupRequest, kanal kurulumu isteği.
type GetChannelSetupRequest struct {
	ProductID string `params:"id"`
	SellerID  string `query:"seller_id"`
}

// GetChannelSetupHandler, ürünün kanal hedeflerini, kanal değerlerini ve
// öznitelik değerlerini verir.
//
// ÜRÜN SORGUSUNDAN AYRI ve bu bilerek böyle. Ürün listesi yüz satır
// dönebiliyor; her satıra kanal kurulumunu eklemek listeyi binlerce
// satıra çevirirdi. Form tek ürün açarken bu sorguyu ayrıca çağırıyor.
type GetChannelSetupHandler struct {
	products     application.CatalogProducts
	targets      application.ChannelTargetRepository
	publications application.ChannelPublicationRepository
	attributes   application.ChannelAttributeValueRepository
}

func NewGetChannelSetupHandler(
	products application.CatalogProducts,
	targets application.ChannelTargetRepository,
	publications application.ChannelPublicationRepository,
	attributes application.ChannelAttributeValueRepository,
) *GetChannelSetupHandler {
	return &GetChannelSetupHandler{
		products: products, targets: targets,
		publications: publications, attributes: attributes,
	}
}

// Handle, kanal kurulumunu verir.
func (h *GetChannelSetupHandler) Handle(ctx context.Context,
	req *GetChannelSetupRequest) (*application.ChannelSetupResponse, error) {

	if strings.TrimSpace(req.SellerID) == "" {
		return nil, domain.ErrOwnerRequired()
	}

	// SAHİPLİK ÖNCE DENETLENİYOR: başka firmanın ürününün kanal
	// kurulumu okunamıyor ve ürünün var olup olmadığı sızmıyor.
	p, err := h.products.ForListing(ctx, req.SellerID, req.ProductID)
	if err != nil {
		return nil, err
	}

	targets, err := h.targets.ForProduct(ctx, req.SellerID, p.ID)
	if err != nil {
		return nil, err
	}
	publications, err := h.publications.ForProduct(ctx, req.SellerID, p.ID)
	if err != nil {
		return nil, err
	}
	values, err := h.attributes.ForProduct(ctx, req.SellerID, p.ID)
	if err != nil {
		return nil, err
	}

	position := map[string]int{}
	for _, v := range p.Variants {
		position[v.ID] = v.Position
	}

	out := &application.ChannelSetupResponse{
		ProductID: p.ID,
		Targets:   make([]application.ChannelTargetView, 0, len(targets)),
		Values:    make([]application.ChannelValueView, 0, len(publications)),
	}
	for _, t := range targets {
		out.Targets = append(out.Targets, application.ChannelTargetView{
			Channel:                   t.Channel,
			TargetPartnerID:           t.TargetPartnerID,
			TemplateID:                t.TemplateID,
			ChannelCategoryExternalID: t.ChannelCategoryExternalID,
			Ready:                     t.Ready(),
		})
	}
	for _, pub := range publications {
		out.Values = append(out.Values, application.ChannelValueView{
			VariantPosition: position[pub.VariantID],
			Channel:         pub.Channel,
			Barcode:         pub.Values.Barcode,
			MerchantSKU:     pub.Values.MerchantSKU,
			ListPrice:       moneyText(pub.Values.ListPrice),
			SalePrice:       moneyText(pub.Values.SalePrice),
			VATRate:         moneyText(pub.Values.VATRate),
			Stock:           quantityText(pub.Values.Stock),
			Overridden: application.ChannelFieldFlagsView{
				Barcode:     pub.Overridden.Barcode,
				MerchantSKU: pub.Overridden.MerchantSKU,
				ListPrice:   pub.Overridden.ListPrice,
				SalePrice:   pub.Overridden.SalePrice,
				VATRate:     pub.Overridden.VATRate,
				Stock:       pub.Overridden.Stock,
			},
		})
	}
	out.Attributes = toAttributeValueViews(values, position)
	return out, nil
}

// toAttributeValueViews, doldurulan öznitelik değerlerini yanıt tipine
// çevirir.
//
// VARYANT KİMLİĞİ SIRAYA ÇEVRİLİYOR: ekran varyantları sırasıyla
// tanıyor, kimlikle değil.
func toAttributeValueViews(values []domain.ChannelAttributeValue,
	position map[string]int) []application.ChannelAttributeValueView {

	out := make([]application.ChannelAttributeValueView, 0, len(values))
	for _, v := range values {
		out = append(out, application.ChannelAttributeValueView{
			Channel:             v.Channel,
			AttributeExternalID: v.AttributeExternalID,
			VariantPosition:     position[v.VariantID],
			ValueExternalID:     v.ValueExternalID,
			ValueText:           v.ValueText,
		})
	}
	return out
}

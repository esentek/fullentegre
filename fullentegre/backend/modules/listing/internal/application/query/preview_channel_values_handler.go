// ROL:     INBOUND PORT
//          Ortak değerlerin pazaryeri kuralından geçmiş hâlini, hiçbir
//          şey kaydetmeden önizler (change 19).
// KALIP:   Query Handler (CQRS) — YALNIZ OKUYOR

package query

import (
	"context"
	"sort"
	"strings"

	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/domain"
)

// ChannelPreviewRequest, önizleme isteği.
//
// ÜRÜN KİMLİĞİ YOK: kullanıcı varyant kutusunu daha yeni doldurdu ve
// ürün henüz kaydedilmedi. Önizleme hiçbir kayda bakmıyor.
type ChannelPreviewRequest struct {
	SellerID string `json:"seller_id"`

	// VariantPosition, yanıtın hangi varyanta ait olduğunu söylüyor.
	// Ekran birden çok varyantın önizlemesini aynı anda isteyebiliyor.
	VariantPosition int `json:"variant_position"`

	// Channels boşsa kuralı bilinen BÜTÜN pazaryerleri dönüyor.
	Channels []string `json:"channels"`

	Barcode     string `json:"barcode"`
	MerchantSKU string `json:"merchant_sku"`
	ListPrice   string `json:"list_price"`
	SalePrice   string `json:"sale_price"`
	VATRate     string `json:"vat_rate"`
	Stock       string `json:"stock"`
}

// ChannelPreviewHandler, ortak değeri kanal kuralından geçirir.
//
// NEDEN AYRI UÇ: kanal kuralı tek yerde, adaptörde. Ekranın "barkodun
// sonuna _ty ekle" gibi bir kuralı bilmesi, aynı kuralın iki yerde
// yaşaması demekti; biri ötekinden saparsa kullanıcı ekranda bir şey
// görüp kanala başka bir şey gönderirdi.
//
// HİÇBİR ŞEY YAZILMIYOR: kullanıcı varyantı doldurup "Ekle" dediğinde
// satırların dolu gelmesi için, kaydetmeden önce çağrılıyor.
type ChannelPreviewHandler struct {
	rules map[string]application.ChannelFieldRules
	order []string
}

func NewChannelPreviewHandler(
	rules []application.ChannelFieldRules,
) *ChannelPreviewHandler {
	byChannel := make(map[string]application.ChannelFieldRules, len(rules))
	order := make([]string, 0, len(rules))
	for _, r := range rules {
		if r == nil {
			continue
		}
		byChannel[r.Channel()] = r
		order = append(order, r.Channel())
	}
	sort.Strings(order)
	return &ChannelPreviewHandler{rules: byChannel, order: order}
}

// Handle, önizlemeyi döner.
func (h *ChannelPreviewHandler) Handle(_ context.Context,
	req *ChannelPreviewRequest) (*application.ChannelPreviewResponse, error) {

	if strings.TrimSpace(req.SellerID) == "" {
		return nil, domain.ErrOwnerRequired()
	}

	common, err := commonValuesOf(req)
	if err != nil {
		return nil, err
	}

	channels := req.Channels
	if len(channels) == 0 {
		channels = h.order
	}

	out := &application.ChannelPreviewResponse{
		Values: []application.ChannelValueView{},
	}
	for _, channel := range channels {
		rules, known := h.rules[strings.TrimSpace(channel)]
		if !known {
			continue
		}

		derived, reasons := rules.Apply(common, true)
		view := application.ChannelValueView{
			VariantPosition: req.VariantPosition,
			Channel:         rules.Channel(),
			Barcode:         derived.Barcode,
			MerchantSKU:     derived.MerchantSKU,
			ListPrice:       moneyText(derived.ListPrice),
			SalePrice:       moneyText(derived.SalePrice),
			VATRate:         moneyText(derived.VATRate),
			Stock:           quantityText(derived.Stock),
		}
		for _, n := range domain.DiffChannelValues(common, derived, reasons) {
			view.Notices = append(view.Notices, application.ChannelNoticeView{
				Field:    string(n.Field),
				Original: n.Original,
				Applied:  n.Applied,
				Reason:   n.Reason,
			})
		}
		out.Values = append(out.Values, view)
	}
	return out, nil
}

// commonValuesOf, metin alanları domain değerlerine çevirir.
//
// ONDALIK ALANLAR METİN GELİYOR: JSON sayısına çevrilirse kayan
// noktaya düşüyor ve fiyat bozuluyor.
func commonValuesOf(req *ChannelPreviewRequest) (
	domain.ChannelFieldValues, error) {

	out := domain.ChannelFieldValues{
		Barcode:     strings.TrimSpace(req.Barcode),
		MerchantSKU: strings.TrimSpace(req.MerchantSKU),
	}

	for _, alan := range []struct {
		ham   string
		hedef **domain.Money
	}{
		{req.ListPrice, &out.ListPrice},
		{req.SalePrice, &out.SalePrice},
		{req.VATRate, &out.VATRate},
	} {
		if strings.TrimSpace(alan.ham) == "" {
			continue
		}
		m, err := domain.ParseMoney(alan.ham)
		if err != nil {
			return domain.ChannelFieldValues{}, err
		}
		*alan.hedef = &m
	}

	if strings.TrimSpace(req.Stock) != "" {
		q, err := domain.ParseQuantity(req.Stock)
		if err != nil {
			return domain.ChannelFieldValues{}, err
		}
		out.Stock = &q
	}
	return out, nil
}

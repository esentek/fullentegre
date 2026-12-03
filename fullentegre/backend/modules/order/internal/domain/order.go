// ROL:     DOMAIN
//          Order aggregate kökü. Müşterinin verdiği taahhüt; hangi kapıdan
//          girdiğine bakılmaz (05-sozluk). Paketleri altında taşır.
// KALIP:   -

package domain

import (
	"time"

	"fullentegre/pkg/apperr"
)

// OrderID, siparişin bizdeki kimliği. Üretimi dış katmanda (ADR-0009).
type OrderID string

// Marketplace, siparişin geldiği pazaryerinin anahtarı. account modülündeki
// platform anahtarlarıyla aynı değerleri taşır ama o modüle bağımlı değil:
// iki context arasındaki tek bağ bu dizedir (ADR-0012).
type Marketplace string

const (
	Trendyol    Marketplace = "trendyol"
	Hepsiburada Marketplace = "hepsiburada"
	N11         Marketplace = "n11"
	Pazarama    Marketplace = "pazarama"
)

// Customer, siparişi veren son müşteri. Sipariş context'inin kendi
// görüşü; İş Ortakları context'indeki cari müşteriyle karıştırılmamalı.
type Customer struct {
	FullName string
	City     string
	District string
	Address  string
}

// Order, bir müşteriye mal çıkışını doğuran taahhüt.
//
// sellerID, siparişin hangi satıcıya ait olduğunu söyler — kayıt sahipliği
// (ADR-0036 kural: hiçbir sorgu yalnız id ile çalışmaz). Pazaryeri
// bağlantısının sahibi olan iş ortağının kimliğidir.
type Order struct {
	id       OrderID
	sellerID string
	channel  Channel

	// marketplace, yalnız çekilen kanallarda dolu. Toptan ve perakende
	// siparişinde boş kalır.
	marketplace Marketplace

	// marketplaceOrderNo, pazaryerinin sipariş numarası. Bölünmüş paketler
	// aynı numara altında kalır.
	marketplaceOrderNo string

	customer  Customer
	orderedAt time.Time // hep UTC

	// fulfillmentModel, siparişin iş modeli. Boşsa yurt içi sayılıyor;
	// pazaryeri bayrak göndermediğinde öntanımlı bu.
	fulfillmentModel FulfillmentModel
	// countryCode, siparişin gittiği ülkenin iki harfli kodu. Modelden
	// BAĞIMSIZ: mikro ihracat olmayan siparişin de kodu TR olmayabilir.
	countryCode string

	packages []*Package
}

// NewOrder, yeni siparişi doğrulayarak kurar.
func NewOrder(
	id OrderID,
	sellerID string,
	channel Channel,
	marketplace Marketplace,
	marketplaceOrderNo string,
	customer Customer,
	orderedAt time.Time,
) (*Order, error) {
	if id == "" {
		return nil, apperr.Invalid("order.id_required", "sipariş kimliği boş olamaz")
	}
	if sellerID == "" {
		return nil, apperr.Invalid("order.seller_required", "sipariş bir satıcıya bağlı olmalı")
	}
	if !channel.Valid() {
		return nil, apperr.Invalid("order.invalid_channel", "tanımsız sipariş kanalı")
	}
	// Çekilen kanalda pazaryeri ve sipariş numarası zorunlu; sipariş orada
	// doğduğu için ikisi de bilinmek zorunda.
	if channel.Fetched() {
		if marketplace == "" {
			return nil, apperr.Invalid("order.marketplace_required",
				"çekilen kanalda pazaryeri boş olamaz")
		}
		if marketplaceOrderNo == "" {
			return nil, apperr.Invalid("order.order_no_required",
				"çekilen kanalda sipariş numarası boş olamaz")
		}
	}

	return &Order{
		id:                 id,
		sellerID:           sellerID,
		channel:            channel,
		marketplace:        marketplace,
		marketplaceOrderNo: marketplaceOrderNo,
		customer:           customer,
		orderedAt:          orderedAt,
	}, nil
}

// RehydrateOrder, veritabanından okunan siparişi doğrulama YAPMADAN kurar
// (ADR-0008). Yalnız infrastructure/ içinden çağrılır.
func RehydrateOrder(
	id OrderID, sellerID string, channel Channel,
	marketplace Marketplace, marketplaceOrderNo string,
	customer Customer, orderedAt time.Time,
	packages []*Package,
) *Order {
	return &Order{
		id:                 id,
		sellerID:           sellerID,
		channel:            channel,
		marketplace:        marketplace,
		marketplaceOrderNo: marketplaceOrderNo,
		customer:           customer,
		orderedAt:          orderedAt,
		packages:           packages,
	}
}

// AddPackage, siparişe paket ekler. Aynı paket iki kez eklenmez.
func (o *Order) AddPackage(p *Package) error {
	if p == nil {
		return apperr.Invalid("order.nil_package", "boş paket eklenemez")
	}
	for _, existing := range o.packages {
		if existing.ID() == p.ID() {
			return apperr.Conflict("order.duplicate_package", "bu paket zaten siparişte")
		}
	}
	o.packages = append(o.packages, p)
	return nil
}

// FindPackage, sipariş içinde paketi kimliğiyle bulur.
func (o *Order) FindPackage(id PackageID) (*Package, error) {
	for _, p := range o.packages {
		if p.ID() == id {
			return p, nil
		}
	}
	return nil, apperr.NotFound("order.package_not_found", "paket bulunamadı")
}

// --- Getter'lar ---

func (o *Order) ID() OrderID                { return o.id }
func (o *Order) SellerID() string           { return o.sellerID }
func (o *Order) Channel() Channel           { return o.channel }
func (o *Order) Marketplace() Marketplace   { return o.marketplace }
func (o *Order) MarketplaceOrderNo() string { return o.marketplaceOrderNo }
func (o *Order) Customer() Customer         { return o.customer }
func (o *Order) OrderedAt() time.Time       { return o.orderedAt }
func (o *Order) Packages() []*Package       { return o.packages }

// FulfillmentModel, siparişin iş modeli. Yazılmamışsa yurt içi.
func (o *Order) FulfillmentModel() FulfillmentModel {
	if !o.fulfillmentModel.Valid() {
		return ModelDomestic
	}
	return o.fulfillmentModel
}

func (o *Order) CountryCode() string { return o.countryCode }

// SetFulfillment, iş modelini ve ülke kodunu işler.
//
// NewOrder'a parametre olarak eklenmedi: bu bilgi yalnız bazı
// pazaryerlerinden geliyor ve geldiği yerde yazılıyor. Zorunlu parametre
// olsa toptan ve perakende siparişi de anlamsız bir değer taşımak zorunda
// kalırdı.
//
// Geçersiz model YOK SAYILIYOR: tanımadığımız bir bayrak yüzünden sipariş
// düşmesin. Ülke kodu büyük harfe çevrilmiyor — pazaryeri ne gönderdiyse o,
// karşılaştırma yapan taraf normalleştirir.
func (o *Order) SetFulfillment(model FulfillmentModel, countryCode string) {
	if model.Valid() {
		o.fulfillmentModel = model
	}
	if countryCode != "" {
		o.countryCode = countryCode
	}
}

// HasOpenPackage, siparişin hâlâ takip edilmesi gereken bir paketi olup
// olmadığını söyler (ADR-0023 açık/kapalı penceresi için).
func (o *Order) HasOpenPackage() bool {
	for _, p := range o.packages {
		if p.LocalStatus().Open() {
			return true
		}
	}
	return false
}

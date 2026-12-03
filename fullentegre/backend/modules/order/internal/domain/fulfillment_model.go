// ROL:     DOMAIN
//          FulfillmentModel value object. Siparişin hangi İŞ MODELİYLE
//          geldiği — pazaryeri adından bağımsız (05-sozluk, Sipariş).
// KALIP:   -

package domain

// FulfillmentModel, siparişin hangi iş modeliyle geldiği.
//
// NİÇİN PAZARYERİ ADI GEÇMİYOR: her pazaryeri aynı şeyi başka bir bayrakla
// söylüyor. Trendyol'da mikro ihracat `micro`, aracılı satış `is4P`;
// Hepsiburada'nın adı başka olacak. Bayrağı bu üç değerden birine çevirmek
// ADAPTER'IN işi. Panel ve fatura tarafı yalnız bu üç değeri görüyor, yoksa
// her yeni pazaryerinde "eğer Trendyol ise" koşulu çoğalırdı.
//
// Niçin önemli: fatura kuralı modele göre değişiyor. Mikro ihracatta KDV
// sıfır ve fatura kesilmeden kargo etiketi yazdırılamıyor; aracılı satışta
// fatura müşteriye değil pazaryerinin kendi şirketine kesiliyor. Bu bilgi
// kaybolursa sipariş yanlış faturalanır.
type FulfillmentModel string

const (
	// ModelDomestic, yurt içi satış. Öntanımlı: bayrak gelmezse bu.
	ModelDomestic FulfillmentModel = "domestic"

	// ModelMicroExport, mikro ihracat. Müşteri gerçek kişi, KDV %0.
	ModelMicroExport FulfillmentModel = "micro_export"

	// ModelBrokered, pazaryeri aracılı satış. Fatura müşteriye değil
	// pazaryerinin şirketine kesiliyor.
	ModelBrokered FulfillmentModel = "brokered"
)

// Valid, modelin tanımlı değerlerden biri olup olmadığını söyler.
func (m FulfillmentModel) Valid() bool {
	switch m {
	case ModelDomestic, ModelMicroExport, ModelBrokered:
		return true
	}
	return false
}

// Special, siparişin yurt içi akıştan ayrıldığını söyler. Panelde işaret,
// faturada ayrı kural demek.
func (m FulfillmentModel) Special() bool {
	return m == ModelMicroExport || m == ModelBrokered
}

func (m FulfillmentModel) String() string { return string(m) }

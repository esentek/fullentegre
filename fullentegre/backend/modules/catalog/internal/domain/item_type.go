// ROL:     DOMAIN
//          ItemType value object. Kalemin türü — maliyetin nereye bindiğini
//          söyler (ADR-0041 §3, dördüncü değer ADR-0042).
// KALIP:   Value Object (DDD)

package domain

// ItemType, kalemin türü.
//
// Tür kalemin NE OLDUĞUNU söylemiyor. Tüketildiğinde MALİYETİN NEREYE
// BİNDİĞİNİ söylüyor.
//
// TÜR BAŞKA HİÇBİR ALANI KISITLAMIYOR (ADR-0042). Al-sat bileşeninin de
// reçetesi olabiliyor: gelen mala etiket yapıştırmak bir reçete satırı.
// Tersi de geçerli — dışarıdan alınan bobinin reçetesi yok ama ürünün
// içine giriyor.
//
// "Ham madde / yarı mamul / mamul" diye bir tür YOK ve bilerek yok: o ayrım
// sektöre göre değişiyor ve zamanla dönüyor. Üstelik veriden okunabiliyor —
// bileşen satırı olmayan ve başkasında kullanılan kalem ham maddedir,
// bileşen satırı olan yarı mamuldür. İki kaynak olursa ayrışıyorlar.
type ItemType string

const (
	// TypeProductionComponent, ürünün içine giren kalem: bobin, kumaş,
	// granül, düğme. Maliyeti ürünün üstüne biniyor.
	TypeProductionComponent ItemType = "production_component"

	// TypeResaleGood, hazır alınıp DOĞRUDAN satılan kalem: bebek bezi,
	// ıslak mendil, sabun. Maliyeti satılan malın maliyetine biniyor.
	//
	// "Reçetesi olmayan kalem" ile AYNI ŞEY DEĞİL. Bu bir maliyet sınıfı;
	// reçetenin varlığı kalemin üretilip üretilmediğini söylüyor. Al-sat
	// bileşeni birleştirilip satılabiliyor ve o zaman reçetesi oluyor.
	TypeResaleGood ItemType = "resale_good"

	// TypeFulfillmentConsumable, siparişi hazırlarken tükenen ama ürünün
	// içinde olmayan kalem: kargo kutusu, bant, etiket. Maliyeti siparişin
	// üstüne biniyor, ürünün değil.
	TypeFulfillmentConsumable ItemType = "fulfillment_consumable"

	// TypeOperatingSupply, üretimi mümkün kılan ama hiçbir ürünün içine
	// girmeyen kalem: kesme bıçağı, kalıp, makine yağı. Maliyeti işletmenin
	// üstüne biniyor.
	TypeOperatingSupply ItemType = "operating_supply"
)

// AllItemTypes, ekranda gösterilme sırası. Arayüz kendi listesini tutmuyor.
var AllItemTypes = []ItemType{
	TypeProductionComponent, TypeResaleGood,
	TypeFulfillmentConsumable, TypeOperatingSupply,
}

// Valid, türün tanımlı türlerden biri olup olmadığını söyler.
func (t ItemType) Valid() bool {
	switch t {
	case TypeProductionComponent, TypeResaleGood,
		TypeFulfillmentConsumable, TypeOperatingSupply:
		return true
	default:
		return false
	}
}

// EntersProduct, kalemin ürünün içine girip girmediğini söyler.
//
// Al-sat bileşeni ürünün İÇİNE girmiyor; satılan şeyin kendisi. O yüzden
// burada false dönüyor ve maliyeti ürünün üstüne binmiyor.
func (t ItemType) EntersProduct() bool { return t == TypeProductionComponent }

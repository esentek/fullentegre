// ROL:     DOMAIN
//          UnitOfMeasure aggregate. Stoğun tutulduğu ölçü (ADR-0041 §4).
// KALIP:   -

package domain

import "strings"

// UnitOfMeasure, bir birim tanımı.
//
// Kalem başına TEK birim var; ikinci bir stok birimi yok. Kural: her çıkışta
// TAM ÖLÇEBİLDİĞİN birim. Bobini kiloyla harcıyorsan kilogram, poşeti adetle
// satıyorsan adet.
//
// İki birim tutulsa biri ölçülür biri türetilir; türetme oranı sabit
// olmadığı için (her bobinin gramajı farklı) türetilen bakiye zamanla
// gerçeğinden ayrılıyor.
//
// Liste KAPALI DEĞİL. Özel birim, tükettiğin birim satın aldığın birimden
// farklı olduğunda açılıyor: parfüm şişeyle alınıp fısla tükeniyorsa birim
// fıs olur, giriş 1 şişe = 2000 fıs olarak yazılır.
type UnitOfMeasure struct {
	ID       string
	SellerID string
	Name     string
}

// NewUnitOfMeasure, bir birim tanımı kurar.
func NewUnitOfMeasure(id, sellerID, name string) (*UnitOfMeasure, error) {
	if strings.TrimSpace(id) == "" || strings.TrimSpace(sellerID) == "" {
		return nil, ErrOwnerRequired()
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, ErrUnitNameRequired()
	}
	return &UnitOfMeasure{ID: id, SellerID: sellerID, Name: name}, nil
}

// SameName, iki birim adının aynı sayılıp sayılmayacağını söyler. Büyük
// küçük harf ve baştaki sondaki boşluk fark değil: aynı satıcıda iki kere
// "kg" olmaz.
func SameName(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}

// FallbackUnitName, birim verilmediğinde kullanılan birim.
//
// Ana kalem ekranı birim SORMUYOR: ana kalem tek başına ölçülen bir şey
// değil, içindeki asıl kalemlerin toplamı. Ama items.unit_id şemada
// NOT NULL ve öyle kalıyor — hareketler o birimde ölçülüyor ve kolonu
// gevşetmek bütün hareket hesabını belirsiz bırakırdı.
//
// "Adet" seçildi çünkü sayılarak tutulan birim hiçbir ölçü iddiasında
// bulunmuyor: kilogram ya da metre yazsaydı ekranda olmayan bir ölçü
// uydurulmuş olurdu.
const FallbackUnitName = "Adet"

// DefaultUnitNames, bir satıcının kataloğu açıldığında hazır gelen birimler.
//
// NEDEN HAZIR GELİYOR: birim zorunlu alan ve boş listeyle açılan formda
// kullanıcı kaydetmeden önce birim açmak zorunda kalıyor. "Kilogram"ı elle
// yazdırmanın kimseye öğrettiği bir şey yok.
//
// LİSTE KAPALI DEĞİL: kendi birimini açmak hâlâ mümkün (ADR-0041 §4).
// Tükettiğin birim satın aldığından farklıysa — bobini kiloyla harcayıp
// adetle alıyorsan — buradaki liste yetmez ve kendi birimini açarsın.
//
// YAZIM: ilk harf büyük. Liste açılır kutuda okunuyor ve küçük harfle
// başlayan satırlar oradaki diğer seçeneklerin yanında yazım hatası gibi
// duruyor. Kısaltma kullanılmıyor — "kg" ile "Kilogram" arasında kullanıcı
// için fark yok ama listede ikisi birden görünürse fark oluşuyor.
//
// SIRA: depo alfabetik sıralıyor, bu listenin sırası ekrana yansımıyor.
// Burada anlamlarına göre gruplanmış durumda, okunabilsin diye.
func DefaultUnitNames() []string {
	return []string{
		// Sayılarak tutulanlar
		"Adet", "Çift", "Deste", "Düzine", "Takım", "Set",

		// Ambalaj
		"Paket", "Koli", "Kutu", "Kasa", "Palet", "Poşet",
		"Çuval", "Bidon", "Varil", "Şişe", "Teneke",

		// Sarılarak / katlanarak tutulanlar
		"Rulo", "Top", "Bağ", "Demet", "Balya",

		// Ağırlık
		"Miligram", "Gram", "Kilogram", "Ton",

		// Hacim
		"Mililitre", "Litre", "Metreküp",

		// Uzunluk
		"Milimetre", "Santimetre", "Metre", "Kilometre",

		// Alan
		"Santimetrekare", "Metrekare",
	}
}

// CanonicalUnitName, verilen ada karşılık gelen VARSAYILAN birim yazımını
// döndürür; ad varsayılanlardan biri değilse boş döner.
//
// Buna ihtiyaç var çünkü birim adı büyük küçük harfe bakılmadan tekil:
// daha önce "adet" diye açılmış bir kayıt varken "Adet" eklenmeye
// çalışıldığında var olan bulunuyor ve küçük harfli hâliyle kalıyor.
// Kurulum bu fonksiyonla kendi yazdığı adların yazımını düzeltiyor.
//
// KULLANICININ KENDİ AÇTIĞI birim dokunulmadan kalıyor: listede olmayan
// bir ad için boş dönüyor.
func CanonicalUnitName(name string) string {
	for _, d := range DefaultUnitNames() {
		if SameName(d, name) {
			return d
		}
	}
	return ""
}

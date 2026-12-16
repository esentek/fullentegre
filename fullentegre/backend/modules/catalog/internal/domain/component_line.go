// ROL:     DOMAIN
//          ComponentLine value object. "Bu kalem neyden oluşur" satırı
//          (ADR-0041 §5).
// KALIP:   Value Object (DDD)

package domain

import "strings"

// ComponentBasis, satırın miktarının HANGİ ÖLÇÜDE yazıldığı.
//
// Kullanıcı "0,25" yazıyor; bu sayının yaprak mı top mu olduğunu ölçü
// söylüyor. Ölçü seçilmezse sistem tahmin etmek zorunda kalıyor ve
// kullanıcı beklediği sayıyı göremiyor.
type ComponentBasis string

const (
	// BasisItemUnit, bileşen kaleminin KENDİ birimi. Çevrim yok.
	BasisItemUnit ComponentBasis = "item_unit"
	// BasisGroupTotal, kalemin "Ana Kalem Cinsinden Toplam" formülünün
	// sonucu. Bir kalem biriminde o formülün değeri kadar ölçü var.
	BasisGroupTotal ComponentBasis = "group_total"
	// BasisAttribute, kalemin SAYISAL bir özelliği. Hangi özellik olduğu
	// BasisKey'de; ad kodda yazmıyor, kalemin kendi verisinden geliyor.
	BasisAttribute ComponentBasis = "attribute"
)

// BasisOrDefault, satırın ölçüsünü verir; boşsa TÜRÜNE GÖRE
// varsayılanı.
//
// Satır yapıcıdan geçmeden kurulabiliyor (göç öncesi kayıtlar, testler).
// Boş ölçü deftere yazılırsa şema kısıtı düşüyor.
func (l ComponentLine) BasisOrDefault() ComponentBasis {
	if l.Basis != "" {
		return l.Basis
	}
	if l.IsGroup() {
		return BasisGroupTotal
	}
	return BasisItemUnit
}

// Valid, ölçü türünün tanınan bir değer olup olmadığını söyler.
func (b ComponentBasis) Valid() bool {
	switch b {
	case BasisItemUnit, BasisGroupTotal, BasisAttribute:
		return true
	}
	return false
}

// ComponentLine, bir bileşen satırı.
//
// Quantity, ÜST KALEMİN BİR BİRİMİ için tükenen miktardır. Yön önemli ve
// tersi hesaplanamıyor:
//
//	yanlis yon:  1 bobin  -->  ? poset      her bobin farkli, cevabi yok
//	dogru yon:   1 poset  -->  0,021 kg     olculebilir, sabit
//
// Birim BURADA TUTULMUYOR. Satırın birimi bileşen kaleminin kendi
// biriminden geliyor ve değiştirilemiyor: iki birim arasında sabit bir çevrim
// olmadığı için başka birimde miktar yazmak anlamsız. Parfümün birimi fıs
// ise satır zorunlu olarak fısla yazılıyor.
// Satır ya bir KALEMİ ya bir KATEGORİYİ gösteriyor, ikisini birden değil.
//
// Kategori satırının sebebi: "bir poşet için 0,25 A4 gidiyor" derken
// kullanıcının derdi hangi MARKA A4 olduğu değil. A4 Kağıt kategorisinde üç
// marka varsa üçü için üç ayrı satır yazmak hem yanlış (üçü birden
// gitmiyor) hem de marka değişince reçeteyi elle düzeltmek demek.
//
// Kategori satırında tüketim FIFO: altındaki kalemlerden İLK ALINAN önce
// tükeniyor, bitince sıradakine geçiliyor.
type ComponentLine struct {
	// ComponentItemID ya da ComponentGroupID dolu; ikisi birden değil.
	ComponentItemID  string
	ComponentGroupID string

	Quantity Quantity

	// Basis, Quantity'nin hangi ölçüde yazıldığı.
	//
	// Deftere yazılan tüketim şu: (Quantity × üretilen) ÷ seçilen
	// ölçünün BİR KALEM BİRİMİNDEKİ değeri. item_unit'te bölen 1.
	Basis ComponentBasis
	// BasisKey, yalnız BasisAttribute'te dolu: özelliğin adı.
	BasisKey string

	// Miktarın neden o kadar olduğunu anlatan serbest metin.
	Note string
}

// validateBasis, ölçü seçimini doğrular.
//
// Boş ölçü BasisItemUnit sayılıyor: eski satırlar ve ölçü göndermeyen
// çağrılar bugünkü davranışta kalıyor.
func validateBasis(basis ComponentBasis, key string, isGroup bool) (ComponentBasis, string, error) {
	// VARSAYILAN SATIRIN TÜRÜNE GÖRE. Kategori satırının miktarı ANA
	// KALEM biriminde yazılıyor; kategorinin kendi birimi yok ve
	// "kalemin kendi birimi" demek altındaki her markanın kendi
	// ölçeğinden saymak olurdu — 0,25 yaprak yerine 0,25 top gider,
	// FIFO havuzu tükenir.
	if basis == "" {
		if isGroup {
			basis = BasisGroupTotal
		} else {
			basis = BasisItemUnit
		}
	}
	if !basis.Valid() {
		return "", "", ErrComponentBasisInvalid()
	}
	key = strings.TrimSpace(key)
	// Özellik ölçüsünde ad ZORUNLU, ötekilerde YASAK: adsız özellik
	// hangi sayıya böleceğini bilemez, ötekilerdeki ad da okunmayan bir
	// değer taşır ve iki kaynak ayrışır.
	if (basis == BasisAttribute) != (key != "") {
		return "", "", ErrComponentBasisInvalid()
	}
	return basis, key, nil
}

// Target, satırın gösterdiği kaydın kimliği. Kümede yineleme denetimi ve
// çevrim denetimi bunu kullanıyor.
func (l ComponentLine) Target() string {
	if l.ComponentGroupID != "" {
		return "grup:" + l.ComponentGroupID
	}
	return l.ComponentItemID
}

// IsGroup, satırın bir kategoriyi gösterip göstermediğini söyler.
func (l ComponentLine) IsGroup() bool { return l.ComponentGroupID != "" }

// NewComponentLine, bir KALEMİ gösteren bileşen satırı kurar.
func NewComponentLine(componentItemID string, qty Quantity, note string,
	basis ComponentBasis, basisKey string) (ComponentLine, error) {
	if strings.TrimSpace(componentItemID) == "" {
		return ComponentLine{}, ErrComponentQuantityInvalid()
	}
	// Sıfır ve eksi miktar anlamsız: tüketmeyen bir satır satır değildir.
	if qty <= 0 {
		return ComponentLine{}, ErrComponentQuantityInvalid()
	}
	resolvedBasis, resolvedKey, err := validateBasis(basis, basisKey, false)
	if err != nil {
		return ComponentLine{}, err
	}
	return ComponentLine{
		ComponentItemID: componentItemID,
		Quantity:        qty,
		Basis:           resolvedBasis,
		BasisKey:        resolvedKey,
		Note:            strings.TrimSpace(note),
	}, nil
}

// NewComponentGroupLine, bir KATEGORİYİ gösteren bileşen satırı kurar.
func NewComponentGroupLine(groupID string, qty Quantity, note string,
	basis ComponentBasis, basisKey string) (ComponentLine, error) {
	if strings.TrimSpace(groupID) == "" {
		return ComponentLine{}, ErrComponentQuantityInvalid()
	}
	if qty <= 0 {
		return ComponentLine{}, ErrComponentQuantityInvalid()
	}
	resolvedBasis, resolvedKey, err := validateBasis(basis, basisKey, true)
	if err != nil {
		return ComponentLine{}, err
	}
	return ComponentLine{
		ComponentGroupID: groupID,
		Quantity:         qty,
		Basis:            resolvedBasis,
		BasisKey:         resolvedKey,
		Note:             strings.TrimSpace(note),
	}, nil
}

// IsResaleItem, bir kalemin al-sat kalem olup olmadığını söyler.
//
// Ayrı bir "tip" alanı YOK: cevap bileşen satırının varlığından okunuyor.
// Reçetesi boş kalem al-sat, reçetesi olan kalem üretilen kalem. İki kaynak
// olursa ayrışıyorlar.
func IsResaleItem(lines []ComponentLine) bool { return len(lines) == 0 }

// ValidateComponentSet, bir kalemin bileşen kümesini sınar.
//
// İki kural: aynı bileşen iki satır olmaz (miktar tek satırda toplanır) ve
// kalem kendini doğrudan içermez. Dolaylı çevrim burada yakalanamıyor —
// onun için alt ağacın bilinmesi gerekiyor, o CevrimVarMi'nin işi.
func ValidateComponentSet(itemID string, lines []ComponentLine, name func(string) string) error {
	seen := make(map[string]struct{}, len(lines))
	for _, l := range lines {
		if l.ComponentItemID == itemID {
			return ErrComponentCycle([]string{name(itemID), name(itemID)})
		}
		target := l.Target()
		if _, exists := seen[target]; exists {
			return ErrComponentDuplicate(name(target))
		}
		seen[target] = struct{}{}
		if l.Quantity <= 0 {
			return ErrComponentQuantityInvalid()
		}
	}
	return nil
}

// ROL:     DOMAIN
//          Kanal kategorisinin öznitelik şeması ve doldurulan değerler
//          (change 19).
// KALIP:   Value Object (DDD)

package domain

import (
	"sort"
	"strings"
)

// ChannelAttribute, bir kanal kategorisinin bir özniteliği.
//
// LİSTE KANALDAN OKUNUYOR, elle yazılmıyor: kanal yeni bir öznitelik
// eklediğinde ekran kodu değişmemeli.
type ChannelAttribute struct {
	Channel             string
	CategoryExternalID  string
	AttributeExternalID string
	Name                string

	// Required, kanalın bu alanı zorunlu tutup tutmadığı.
	Required bool

	// VariantAxis, bu özniteliğin VARYANT YAPIP yapmadığı.
	//
	// Varyant yapan öznitelik formda varyant SAYISI KADAR soruluyor;
	// diğerleri bir kez. Hangisinin varyant yaptığı kanala ve kategoriye
	// göre değişiyor: aynı şeye bir kanal "Beden", biri "Ayakkabı
	// Numarası", biri "Numara" diyor.
	VariantAxis bool

	// SplitsCard, değeri değişince kanalın AYRI İLAN KARTI açıp
	// açmadığı. Bir kanalda renk böyle davranıyor.
	SplitsCard bool

	// AllowsCustomValue, serbest metne izin verilip verilmediği.
	//
	// Kapalıysa değer YALNIZ listeden seçilebiliyor. Bir kanalda serbest
	// metin kaçışı hiç yok: değer listede bulunamazsa o ürün o kanala
	// gönderilemiyor.
	AllowsCustomValue bool

	// AllowsMultipleValues, birden çok değer gönderilip gönderilemediği.
	AllowsMultipleValues bool

	// SuppliedByProduct, bu özniteliğin karşılığının ÜRÜN FORMUNDAN
	// geldiğini söyler.
	//
	// Pazaryerleri kategori öznitelik listesinde kendi temel alanlarını
	// da döndürüyor: barkod, satıcı stok kodu, ürün adı, marka, KDV,
	// görsel. Bunlar ürün ve varyant formunda zaten doldurulduğu için
	// kategori özniteliği olarak İKİNCİ KEZ sorulmuyor — aynı değer iki
	// yere yazılınca ikisi birbirinden sapıyor.
	//
	// KARARI KANAL ADAPTÖRÜ VERİYOR: hangi kimliğin hangi alanımıza denk
	// geldiğini yalnız o biliyor.
	SuppliedByProduct bool

	DisplayOrder int
}

// ChannelAttributeOption, bir özniteliğin seçilebilir değeri.
//
// AYRI TİP, özniteliğin içinde gömülü değil: bir özniteliğin binlerce
// değeri olabiliyor (renk, beden, marka) ve liste için okunan her
// öznitelik satırı onları da taşımak zorunda kalırdı.
type ChannelAttributeOption struct {
	ValueExternalID string
	ValueLabel      string
}

// ChannelAttributeValue, kullanıcının doldurduğu değer.
//
// VARIANTID BOŞSA ürün düzeyinde: bütün varyantlara aynı gidiyor.
// Doluysa o varyanta ait (renk, beden gibi).
type ChannelAttributeValue struct {
	ID        string
	SellerID  string
	ProductID string
	VariantID string
	Channel   string

	AttributeExternalID string

	// İKİ AYRI DEĞER ALANI, çünkü kanallar iki ayrı şey istiyor:
	// biri listeden seçilen değerin kimliğini, biri serbest metni.
	ValueExternalID string
	ValueText       string
}

// Filled, değerin gerçekten doldurulup doldurulmadığını söyler.
func (v ChannelAttributeValue) Filled() bool {
	return strings.TrimSpace(v.ValueExternalID) != "" ||
		strings.TrimSpace(v.ValueText) != ""
}

// SortChannelAttributes, öznitelikleri FORMDAKİ SIRAYA dizer.
//
// ZORUNLULAR ÜSTTE, sonra kanalın verdiği sıra, sonra ad. Bir kanalın
// opsiyonel listesi otuzdan fazla alan olabiliyor; zorunlular aşağı
// düşerse kullanıcı neyin eksik olduğunu göremiyor.
func SortChannelAttributes(attrs []ChannelAttribute) []ChannelAttribute {
	out := make([]ChannelAttribute, len(attrs))
	copy(out, attrs)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Required != out[j].Required {
			return out[i].Required
		}
		if out[i].DisplayOrder != out[j].DisplayOrder {
			return out[i].DisplayOrder < out[j].DisplayOrder
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// RequiredAttributesOf, zorunlu öznitelikleri süzer.
func RequiredAttributesOf(attrs []ChannelAttribute) []ChannelAttribute {
	out := make([]ChannelAttribute, 0, len(attrs))
	for _, a := range attrs {
		if a.Required {
			out = append(out, a)
		}
	}
	return out
}

// VariantAxesOf, varyant yapan öznitelikleri süzer.
//
// Bunlar formda VARYANT SAYISI KADAR soruluyor.
func VariantAxesOf(attrs []ChannelAttribute) []ChannelAttribute {
	out := make([]ChannelAttribute, 0, len(attrs))
	for _, a := range attrs {
		if a.VariantAxis {
			out = append(out, a)
		}
	}
	return out
}

// ValidateAttributeValues, doldurulan değerleri şemaya karşı sınar.
//
// İKİ KURAL:
//   - zorunlu öznitelik doldurulmuş olacak
//   - serbest metne kapalı özniteliğe metin yazılmayacak
//
// Zorunlu öznitelik varyant yapıyorsa HER VARYANT için ayrı aranıyor:
// bir varyantın bedeni dolu, ötekinin boşsa ürün yine gönderilemiyor.
func ValidateAttributeValues(channel string, attrs []ChannelAttribute,
	variantIDs []string, values []ChannelAttributeValue) error {

	// Doldurulan değerler öznitelik ve varyant kimliğine göre
	// indeksleniyor: her kontrol için listeyi baştan taramak, otuz
	// öznitelik × üç varyantta gereksiz iş olurdu.
	filled := map[string]bool{}
	for _, v := range values {
		if !v.Filled() {
			continue
		}
		filled[v.AttributeExternalID+"|"+v.VariantID] = true
	}

	for _, a := range attrs {
		if !a.Required {
			continue
		}
		// ÜRÜNDEN GELEN ALAN BURADA ARANMIYOR: değeri gönderim
		// hazırlanırken ürün ve varyant kayıtlarından okunuyor.
		// Formda hiç sorulmadığı için doldurulmuş olması da
		// beklenemez; aranırsa kayıt hiç geçmezdi.
		if a.SuppliedByProduct {
			continue
		}
		if !a.VariantAxis {
			if !filled[a.AttributeExternalID+"|"] {
				return ErrChannelAttributeRequired(channel, a.Name)
			}
			continue
		}
		for _, variantID := range variantIDs {
			if !filled[a.AttributeExternalID+"|"+variantID] {
				return ErrChannelAttributeRequired(channel, a.Name)
			}
		}
	}

	// SERBEST METNE KAPALI ÖZNİTELİĞE METİN YAZILAMIYOR.
	schema := map[string]ChannelAttribute{}
	for _, a := range attrs {
		schema[a.AttributeExternalID] = a
	}
	for _, v := range values {
		a, known := schema[v.AttributeExternalID]
		if !known {
			continue
		}
		if a.AllowsCustomValue {
			continue
		}
		if strings.TrimSpace(v.ValueText) != "" &&
			strings.TrimSpace(v.ValueExternalID) == "" {
			return ErrChannelAttributeCustomNotAllowed(channel, a.Name)
		}
	}
	return nil
}

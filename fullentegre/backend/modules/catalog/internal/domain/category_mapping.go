// ROL:     DOMAIN
//          Uç kategori eşleşmesi: bir pazaryerinin kategorisinin başka bir
//          pazaryerindeki karşılığı (ADR-0044 §7) ve bu karşılığın bir
//          özniteliğin değerine bağlı olabilmesi (ADR-0046).
// KALIP:   Value Object (DDD)

package domain

import "strings"

// CategoryMappingStatus, bir eşleşmenin ne kadar kesin olduğu.
//
// ÜÇÜ SAKLANIYOR, İKİSİ ÇÖZÜMDE DOĞUYOR. Tabloda yalnız resolved,
// unavailable ve manual duruyor; default ile unmapped çözüm anında
// hesaplanıyor (ADR-0046 §3).
type CategoryMappingStatus string

const (
	// MappingResolved, hedef uç kategori kesin.
	MappingResolved CategoryMappingStatus = "resolved"

	// MappingDefault, hedef bir varsayılan: aynı kategoride koşullu satır
	// var ama özniteliğin değeri bilinmiyor. SAKLANMIYOR, çözümde doğuyor.
	MappingDefault CategoryMappingStatus = "default"

	// MappingUnavailable, kaynağın sunduğu bu değerin hedef pazaryerinde
	// karşılığı yok. Hedef boş olabilir.
	MappingUnavailable CategoryMappingStatus = "unavailable"

	// MappingManual, hedef belirlenemiyor; kullanıcı seçecek.
	MappingManual CategoryMappingStatus = "manual"

	// MappingBroken, eşleşmenin hedef kategorisi hedef pazaryerinin
	// ağacında ARTIK YOK (ADR-0047 §4).
	//
	// unavailable'DAN AYRI: unavailable "bu değerin karşılığı hiç
	// olmadı", broken "vardı ve kayboldu" demek. İkincisi kullanıcının
	// kurduğu bir eşleştirmenin bozulması, yani düzeltilmesi gereken bir
	// şey. SAKLANMIYOR, çözümde hesaplanıyor.
	MappingBroken CategoryMappingStatus = "broken"

	// MappingUnmapped, o pazaryeri için HİÇ eşleşme satırı yok.
	//
	// HEDEFİ BOŞ SATIRDAN AYRI ŞEY (ADR-0046 §5): hedefi boş satır
	// "cevabın olmadığı biliniyor", hiç satır olmaması "cevap bilinmiyor"
	// demek. SAKLANMIYOR, çözümde doğuyor.
	MappingUnmapped CategoryMappingStatus = "unmapped"
)

// IsStorableCategoryMappingStatus, durumun tabloya yazılabilir olup
// olmadığını söyler.
func IsStorableCategoryMappingStatus(status CategoryMappingStatus) bool {
	switch status {
	case MappingResolved, MappingUnavailable, MappingManual:
		return true
	default:
		return false
	}
}

// CategoryMapping, bir uç kategorinin başka bir pazaryerindeki karşılığı.
//
// YALNIZ UÇ KATEGORİDE ANLAMLI. "Aksesuar"ın Hepsiburada karşılığı diye bir
// şey yok; "Abiye Çanta"nın var. Üst kategoriler eşlenmiyor ve sorulduğunda
// reddediliyor.
//
// BİR KATEGORİNİN BİR PAZARYERİNDE BİRDEN FAZLA SATIRI OLABİLİR. Hedef
// pazaryeri aynı şeyi bir özniteliğin değerine göre bölüyorsa her değer için
// ayrı satır duruyor; ayıran şey AttributeValueID (ADR-0046 §1).
type CategoryMapping struct {
	SourceMarketplace string
	SourceExternalID  string

	TargetMarketplace string

	// Hedef alanları yalnız MappingResolved'da dolu olmak zorunda.
	TargetExternalID string
	TargetName       string

	// TargetPath, hedefin kendi ağacındaki yolu.
	//
	// Hedef ağacın tamamı tutulmuyor — yalnız kaynak pazaryerinin ağacı
	// tutuluyor. Yol burada saklanmazsa kullanıcı eşleşmenin nereye
	// düştüğünü göremezdi.
	TargetPath string

	// AttributeID ve AttributeValueID sıfırsa satır KOŞULSUZ.
	//
	// Kimlikler KAYNAK PAZARYERİNİN KENDİ KİMLİKLERİ. Araya bir eşleme daha
	// konmuyor: ürün formu zaten bu kimliklerle çalışıyor ve ikinci bir
	// eşleme ikinci bir hata kaynağı olurdu.
	AttributeID        int64
	AttributeName      string
	AttributeValueID   int64
	AttributeValueName string

	Status CategoryMappingStatus
}

// Conditional, satırın bir öznitelik değerine bağlı olup olmadığını söyler.
func (m CategoryMapping) Conditional() bool { return m.AttributeID != 0 }

// CategoryMappingInput, eşleşme kurarken verilen ham alanlar.
//
// ON BİR PARAMETRE YERİNE YAPI: konumlu çağrıda iki string'in yerini
// karıştırmak derlenen ama yanlış çalışan bir satır üretiyordu.
type CategoryMappingInput struct {
	SourceMarketplace string
	SourceExternalID  string

	TargetMarketplace string
	TargetExternalID  string
	TargetName        string
	TargetPath        string

	AttributeID        int64
	AttributeName      string
	AttributeValueID   int64
	AttributeValueName string

	Status string
}

// NewCategoryMapping, eşleşme kurar ve zorunlu alanları denetler.
func NewCategoryMapping(in CategoryMappingInput) (CategoryMapping, error) {
	sourceMarketplace := strings.TrimSpace(in.SourceMarketplace)
	sourceExternalID := strings.TrimSpace(in.SourceExternalID)
	targetMarketplace := strings.TrimSpace(in.TargetMarketplace)
	targetExternalID := strings.TrimSpace(in.TargetExternalID)
	targetName := strings.TrimSpace(in.TargetName)
	targetPath := strings.TrimSpace(in.TargetPath)
	attributeName := strings.TrimSpace(in.AttributeName)
	attributeValueName := strings.TrimSpace(in.AttributeValueName)

	if sourceMarketplace == "" || targetMarketplace == "" {
		return CategoryMapping{}, ErrMarketplaceRequired()
	}
	if sourceExternalID == "" {
		return CategoryMapping{}, ErrSourceCategoryIDRequired()
	}
	// Kategori kendi pazaryerine eşlenmez: eşleşmenin işi ağaçlar ARASINDA
	// karşılık bulmak.
	if sourceMarketplace == targetMarketplace {
		return CategoryMapping{}, ErrCategorySelfMapping(sourceMarketplace)
	}

	// Durum BOŞ BIRAKILIRSA KESİN SAYILIYOR: koşulsuz eşleşmelerin ezici
	// çoğunluğu kesin ve her satıra tekrar yazdırmak veriyi gürültüye
	// boğardı.
	statusText := strings.TrimSpace(in.Status)
	if statusText == "" {
		statusText = string(MappingResolved)
	}
	status := CategoryMappingStatus(statusText)
	if !IsStorableCategoryMappingStatus(status) {
		return CategoryMapping{}, ErrCategoryMappingStatusInvalid(statusText)
	}

	if status == MappingResolved {
		if targetExternalID == "" {
			return CategoryMapping{}, ErrCategoryMappingTargetRequired()
		}
		if targetName == "" {
			return CategoryMapping{}, ErrSourceCategoryNameRequired()
		}
		if targetPath == "" {
			return CategoryMapping{}, ErrSourceCategoryPathRequired()
		}
	} else if targetExternalID == "" {
		// Hedefi olmayan satırda ad ve yol da taşınmıyor; taşınsaydı ekran
		// var olmayan bir kategoriyi adıyla gösterirdi.
		targetName = ""
		targetPath = ""
	}

	// Öznitelik ve değer BİRLİKTE dolu ya da BİRLİKTE boş.
	if (in.AttributeID == 0) != (in.AttributeValueID == 0) {
		return CategoryMapping{}, ErrCategoryAttributePairInvalid()
	}
	if in.AttributeID < 0 || in.AttributeValueID < 0 {
		return CategoryMapping{}, ErrCategoryAttributePairInvalid()
	}
	if in.AttributeID != 0 && attributeName == "" {
		return CategoryMapping{}, ErrCategoryAttributeNameRequired()
	}
	if in.AttributeID == 0 {
		// Koşulsuz satırda öznitelik adları taşınmıyor.
		attributeName = ""
		attributeValueName = ""
	}

	return CategoryMapping{
		SourceMarketplace:  sourceMarketplace,
		SourceExternalID:   sourceExternalID,
		TargetMarketplace:  targetMarketplace,
		TargetExternalID:   targetExternalID,
		TargetName:         targetName,
		TargetPath:         targetPath,
		AttributeID:        in.AttributeID,
		AttributeName:      attributeName,
		AttributeValueID:   in.AttributeValueID,
		AttributeValueName: attributeValueName,
		Status:             status,
	}, nil
}

// CategoryMappingNote, bir uç kategorinin serbest metin uyarısı (ADR-0046 §4).
//
// EŞLEŞME SATIRINDA DEĞİL AYRI TİPTE. Uyarı uç kategoriye ait, bir hedefe
// değil; satıra konsaydı pazaryeri sayısı kadar tekrarlanırdı.
type CategoryMappingNote struct {
	SourceMarketplace string
	SourceExternalID  string
	Note              string
}

// NewCategoryMappingNote, uyarı kurar ve boş metni reddeder.
func NewCategoryMappingNote(sourceMarketplace, sourceExternalID,
	note string) (CategoryMappingNote, error) {

	sourceMarketplace = strings.TrimSpace(sourceMarketplace)
	sourceExternalID = strings.TrimSpace(sourceExternalID)
	note = strings.TrimSpace(note)

	if sourceMarketplace == "" {
		return CategoryMappingNote{}, ErrMarketplaceRequired()
	}
	if sourceExternalID == "" {
		return CategoryMappingNote{}, ErrSourceCategoryIDRequired()
	}
	if note == "" {
		return CategoryMappingNote{}, ErrCategoryMappingNoteRequired()
	}

	return CategoryMappingNote{
		SourceMarketplace: sourceMarketplace,
		SourceExternalID:  sourceExternalID,
		Note:              note,
	}, nil
}

// CategoryMappingView, bir uç kategorinin tek bir pazaryerindeki ÇÖZÜLMÜŞ
// durumu.
//
// EŞLEŞMESİ OLMAYAN PAZARYERİ DE DÖNÜYOR. Listeden düşürülse kullanıcı o
// pazaryerinde eşleşme olmadığını hiç öğrenemezdi; kategoriyi seçip ilan
// açmaya kalkınca anlardı.
type CategoryMappingView struct {
	Marketplace string

	// Matched, hedef kategorinin dolu olup olmadığı. Ayrıntıyı Status
	// taşıyor; bu alan eski istemciler için duruyor.
	Matched bool

	Status CategoryMappingStatus

	ExternalID string
	Name       string
	Path       string

	// RequiredAttribute, Status default iken doldurulması gereken kaynak
	// özniteliğinin adı.
	RequiredAttribute string

	// Note, uç kategorinin uyarı metni. Eşleşmeyi değiştirmiyor, yanında
	// duruyor; kesin eşleşmede de dolu olabilir.
	Note string
}

// ResolveCategoryMappings, bir uç kategorinin bütün eşleşme satırlarını
// pazaryeri başına TEK sonuca indirger (ADR-0046 §2).
//
// attributeValues, ürünün taşıdığı öznitelik değerleri: öznitelik kimliği →
// değer kimliği. Boş verilebilir; o zaman koşullu kategoriler varsayılanla
// dönüyor ve hangi özniteliğin beklendiği yazılıyor.
//
// KURAL TEK SATIRLIK: değeri tutan satır kazanır, yoksa koşulsuz satır
// döner. Koşulsuz satır kazandığında ve kategoride koşullu satır VARSA durum
// default oluyor — varsayılanın kesin cevaptan ayırt edilmesi bu işin asıl
// sebebi.
//
// Sıra istenen pazaryeri listesinin sırası: ekran kendi sırasını tutmuyor,
// çağıran ne sırada istediyse o sırada alıyor.
func ResolveCategoryMappings(requested []string, mappings []CategoryMapping,
	attributeValues map[int64]int64, note string) (
	[]CategoryMappingView, error) {

	byMarketplace := make(map[string][]CategoryMapping, len(requested))
	for _, m := range mappings {
		byMarketplace[m.TargetMarketplace] =
			append(byMarketplace[m.TargetMarketplace], m)
	}

	result := make([]CategoryMappingView, 0, len(requested))
	for _, marketplace := range requested {
		view, err := resolveOne(marketplace, byMarketplace[marketplace],
			attributeValues)
		if err != nil {
			return nil, err
		}
		view.Note = note
		result = append(result, view)
	}
	return result, nil
}

// resolveOne, tek bir pazaryerinin satırlarını çözer.
func resolveOne(marketplace string, rows []CategoryMapping,
	attributeValues map[int64]int64) (CategoryMappingView, error) {

	if len(rows) == 0 {
		return CategoryMappingView{
			Marketplace: marketplace,
			Matched:     false,
			Status:      MappingUnmapped,
		}, nil
	}

	var conditional, unconditional []CategoryMapping
	for _, r := range rows {
		if r.Conditional() {
			conditional = append(conditional, r)
		} else {
			unconditional = append(unconditional, r)
		}
	}

	if len(conditional) == 0 {
		return viewOf(marketplace, unconditional[0], unconditional[0].Status,
			""), nil
	}

	// Koşullu satırlar tek bir özniteliğe ait; ilki o özniteliği söylüyor.
	attributeID := conditional[0].AttributeID
	attributeName := conditional[0].AttributeName

	value, supplied := attributeValues[attributeID]
	if supplied {
		for _, r := range conditional {
			if r.AttributeValueID == value {
				return viewOf(marketplace, r, r.Status, ""), nil
			}
		}
		// KAYNAĞIN SUNMADIĞI DEĞER. Varsayılana düşmek sessizce yanlış
		// kategoriye ilan açmak olurdu; hata veriliyor.
		return CategoryMappingView{}, ErrCategoryAttributeValueNotOffered(
			attributeName, value)
	}

	// Değer gelmedi: varsayılan gösteriliyor ve hangi öznitelik beklendiği
	// yazılıyor.
	if len(unconditional) == 0 {
		// KOŞULSUZ SATIRI OLMAYAN KOŞULLU KATEGORİ. Aktarılan veride
		// görülmüyor ama veri elle de yazılabiliyor; gösterilecek bir
		// varsayılan yoksa kullanıcı seçmek zorunda.
		return CategoryMappingView{
			Marketplace:       marketplace,
			Matched:           false,
			Status:            MappingManual,
			RequiredAttribute: attributeName,
		}, nil
	}
	return viewOf(marketplace, unconditional[0], MappingDefault,
		attributeName), nil
}

// viewOf, bir satırı görünüme çevirir.
func viewOf(marketplace string, row CategoryMapping,
	status CategoryMappingStatus,
	requiredAttribute string) CategoryMappingView {

	return CategoryMappingView{
		Marketplace:       marketplace,
		Matched:           row.TargetExternalID != "",
		Status:            status,
		ExternalID:        row.TargetExternalID,
		Name:              row.TargetName,
		Path:              row.TargetPath,
		RequiredAttribute: requiredAttribute,
	}
}

// TargetKey, hedef pazaryeri ve kategori kimliğini tek anahtara indirger.
//
// İki alan tek haritada tutuluyor çünkü çözüm bir seviyedeki bütün
// pazaryerlerinin hedeflerini birden sorguluyor.
func TargetKey(marketplace, externalID string) string {
	return marketplace + "|" + externalID
}

// MarkBrokenTargets, hedefi hedef ağaçta bulunmayan çözümleri KIRIK
// işaretler (ADR-0047 §4).
//
// known, hedef ağaçlarda VAR OLAN kategorilerin anahtarları.
//
// verified, AĞACI GERÇEKTEN ÇEKİLMİŞ pazaryerleri.
//
// AĞACI OLMAYAN PAZARYERİ İÇİN KIRIK TESPİTİ YAPILMIYOR. Ağaç boşken
// "hedef bulunamadı" sorgusu her hedefi bulunamadı sayar ve ekran bütün
// eşleşmeleri silinmiş gibi gösterirdi. Oysa orada söylenecek şey
// "silinmiş" değil "bilinmiyor": o pazaryerinin ağacı henüz çekilmedi
// (ADR-0047 §3).
//
// EŞLEŞME SİLİNMİYOR, yalnız işaretleniyor. Hedef geri gelebilir; silmek
// elle kurulmuş bir eşleştirmeyi geri alınamaz biçimde kaybetmek olurdu.
//
// HEDEFİ ZATEN BOŞ OLAN SATIR ETKİLENMİYOR: unavailable ve manual zaten
// "hedef yok" diyor; onları kırık saymak, hiç kurulmamış bir eşleşmenin
// bozulduğunu iddia etmek olurdu.
func MarkBrokenTargets(views []CategoryMappingView,
	known map[string]bool, verified map[string]bool) []CategoryMappingView {

	out := make([]CategoryMappingView, 0, len(views))
	for _, v := range views {
		if v.ExternalID != "" && verified[v.Marketplace] &&
			!known[TargetKey(v.Marketplace, v.ExternalID)] {

			v.Status = MappingBroken
			v.Matched = false
		}
		out = append(out, v)
	}
	return out
}

// TargetsOf, çözümlerin hedef kimliklerini pazaryerine göre toplar.
//
// Hedefi boş olanlar listeye girmiyor: sorulacak bir şey yok.
func TargetsOf(views []CategoryMappingView) map[string][]string {
	out := map[string][]string{}
	seen := map[string]bool{}
	for _, v := range views {
		if v.ExternalID == "" {
			continue
		}
		key := TargetKey(v.Marketplace, v.ExternalID)
		if seen[key] {
			continue
		}
		seen[key] = true
		out[v.Marketplace] = append(out[v.Marketplace], v.ExternalID)
	}
	return out
}

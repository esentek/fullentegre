// ROL:     DOMAIN
//          Attribute value object. Hiçbir şey tüketmeyen bilgi
//          (ADR-0041 §6).
// KALIP:   Value Object (DDD)

package domain

import "strings"

// Attribute, bir kalemin anahtar : değer çifti.
//
// Hiçbir şey TÜKETMİYOR ve eldeki miktarı ETKİLEMİYOR. Ayırt edici soru:
// bu şey bir şey tüketiyor mu? Tüketiyorsa bileşen satırı ya da hareket;
// tüketmiyorsa özellik.
//
// Anahtar listesi KAPALI DEĞİL ve bilerek öyle: sektöre göre değişen her şey
// buraya giriyor. Sabit kolon açılırsa mobilyacı "ağaç türü", gıdacı "son
// kullanma" ister ve kalem tablosu hiçbir sektöre yetmeyecek kadar şişer.
// Sabit alanlar az ve her sektörde aynı; değişen kısım bu liste.
type Attribute struct {
	Key string
	// Değer boş olabilir: "bu kalemde şu anahtar var ama değeri henüz yok".
	Value string

	// ValueType, değerin METİN mi SAYI mı olduğunu söyler.
	//
	// Sayı türündeki özellik içerik tablosunda kendi kolonunu açıyor ve
	// toplanıyor. Metin türündeki toplanmıyor: "Beyaz + Mavi" diye bir
	// toplam yok.
	ValueType AttributeValueType

	// Number, SAYI türündeki değerin çözülmüş hâli. Metin türünde sıfır
	// ve anlamsız; okunmadan önce ValueType'a bakılıyor.
	//
	// NEDEN AYRI ALAN: toplam veritabanında SUM ile alınıyor. Metni her
	// toplamada çözmek, bir satırdaki tek bozuk değer yüzünden bütün
	// sorguyu düşürüyor.
	Number Quantity

	// Formula, FORMUL turundeki degerin belirtec listesi.
	//
	// Sonuc SAKLANMIYOR, okuma aninda hesaplaniyor: formul "baslangic
	// miktari x A4 Adedi" diyorsa ve miktar degisirse saklanan sonuc
	// eskir. Guncel kalmasi zaten formulun varlik sebebi.
	Formula []Token
}

// GroupTotalAttributeKey, "ana kalem cinsinden toplam miktar" formülünün SABIT adı.
//
// Ayrı bir kolon açılmadı: o miktar da bir FORMÜL özelliği ve özellik
// mekanizması zaten var. Sabit ad, Ana Kalemler sayfasının hangi özelliği
// toplayacağını bilmesini sağlıyor — o sayfanın TOPLAM kolonu YALNIZ bu adı
// taşıyan özelliklerden çıkıyor, kalemin diğer sayısal özelliklerinden
// değil. "A4 Adedi" bir topta kaç yaprak olduğunu söylüyor; kategorinin
// toplamı o değil, her kalemin kendi toplamının toplamı.
const GroupTotalAttributeKey = "Ana Kalem Cinsinden Toplam"

// AttributeValueType, özellik değerinin türü.
type AttributeValueType string

const (
	AttributeText   AttributeValueType = "text"
	AttributeNumber AttributeValueType = "number"
	// AttributeFormula, degeri baska degerlerden HESAPLANAN ozellik.
	AttributeFormula AttributeValueType = "formula"
)

// ParseAttributeValueType, dışarıdan gelen tür metnini çözer.
//
// BOŞ GELİRSE metin sayılıyor: tür kolonu bu change'le eklendi ve eski
// kayıtların hepsi metin. Boşu hata saymak, var olan her kaydı okunamaz
// yapardı.
func ParseAttributeValueType(s string) (AttributeValueType, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", string(AttributeText):
		return AttributeText, nil
	case string(AttributeNumber):
		return AttributeNumber, nil
	case string(AttributeFormula):
		return AttributeFormula, nil
	default:
		return "", ErrAttributeValueTypeInvalid(s)
	}
}

// NewAttribute, METİN türünde bir özellik çifti kurar.
func NewAttribute(key, value string) (Attribute, error) {
	return NewTypedAttribute(key, value, AttributeText)
}

// NewTypedAttribute, türü verilmiş bir özellik çifti kurar.
//
// Sayı türünde değer BURADA çözülüyor: çözülemeyen değer kayda hiç
// girmiyor. Kontrolün girişte olmasının sebebi, bozuk sayının ilk fark
// edildiği yerin toplam satırı olmaması — orada fark edildiğinde kullanıcı
// hangi kalemin bozuk olduğunu göremiyor.
//
// Sayı türünde DEĞER BOŞ OLAMAZ: metin türünde "anahtar var, değeri henüz
// yok" anlamlı, sayıda değil — boş bir sayı toplamda sıfır gibi davranır
// ve "sıfır tane" ile "bilmiyorum" aynı şey değil.
func NewTypedAttribute(key, value string, kind AttributeValueType) (Attribute, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return Attribute{}, ErrAttributeKeyRequired()
	}
	value = strings.TrimSpace(value)

	a := Attribute{Key: key, Value: value, ValueType: kind}
	// Formulun DEGERI yok, belirtecleri var; onlari NewFormulaAttribute
	// koyuyor. Burada yalniz tur isaretleniyor.
	if kind == AttributeFormula {
		return a, nil
	}
	if kind != AttributeNumber {
		a.ValueType = AttributeText
		return a, nil
	}

	number, err := ParseQuantity(value)
	if err != nil {
		return Attribute{}, ErrAttributeNumberInvalid(key, value)
	}
	a.Number = number
	return a, nil
}

// SuggestedAttributeKeys, ekranda öneri olarak gösterilen anahtarlar.
//
// Öneri, kısıt DEĞİL: kullanıcı listede olmayan bir anahtar da yazabiliyor.
// Liste burada duruyor ki arayüz kendi listesini tutmasın.
var SuggestedAttributeKeys = []string{
	"renk", "gramaj", "en", "boy", "mikron", "lot", "son kullanma", "beden",
}

// ValidateAttributeSet, bir kalemin özellik kümesini sınar.
//
// İki kural:
//   - Aynı anahtar iki kere olmaz. Büyük küçük harf farkı yeni anahtar
//     sayılmıyor — "gramaj" ve "Gramaj" aynı şey.
//   - Sayı türündeki özelliğin değeri gerçekten sayı olmak zorunda.
//     Küme dışarıdan hazır gelmiş olabiliyor (depo katmanı, eski kayıt);
//     NewTypedAttribute'tan geçmemiş bir satır burada yakalanıyor.
func ValidateAttributeSet(attrs []Attribute) error {
	seen := make(map[string]struct{}, len(attrs))
	for _, a := range attrs {
		if strings.TrimSpace(a.Key) == "" {
			return ErrAttributeKeyRequired()
		}
		key := strings.ToLower(strings.TrimSpace(a.Key))
		if _, exists := seen[key]; exists {
			return ErrAttributeKeyDuplicate(a.Key)
		}
		seen[key] = struct{}{}

		if a.ValueType == AttributeNumber {
			if _, err := ParseQuantity(strings.TrimSpace(a.Value)); err != nil {
				return ErrAttributeNumberInvalid(a.Key, a.Value)
			}
		}
	}
	return nil
}

// NewFormulaAttribute, FORMÜL türünde bir özellik kurar.
//
// Belirteçlerin YAPISI burada sınanıyor; değerleri okunmuyor. Bozuk formül
// kayda hiç girmiyor — okuma anında patlaması, kullanıcının hangi kalemi
// bozduğunu göremediği bir yerde patlaması demek.
func NewFormulaAttribute(key string, tokens []Token) (Attribute, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return Attribute{}, ErrAttributeKeyRequired()
	}
	if len(tokens) == 0 {
		return Attribute{}, ErrFormulaMalformed()
	}
	if err := ValidateFormula(tokens); err != nil {
		return Attribute{}, err
	}
	return Attribute{Key: key, ValueType: AttributeFormula, Formula: tokens}, nil
}

// ResolveAttributes, FORMÜL türündeki özelliklerin değerlerini hesaplar.
//
// Dönen dilimde formül özellikleri de sayı gibi okunabiliyor: Number dolu,
// Value hesaplanan değerin metni. Çözülemeyen formülün değeri BOŞ kalıyor —
// sıfır değil, çünkü "sıfır tane" ile "bilinmiyor" aynı şey değil.
//
// Özellikler birbirini çağırabiliyor; DÖNGÜ burada yakalanıyor. Reçetedeki
// çevrim yasağının aynısı: hesap sonsuza giderdi.
//
// outside, formülün çağırdığı DIŞ kayıtların değerleri (başka kalem, başka
// kategori). Burada yüklenmiyor, hazır geliyor: domain veritabanı bilmiyor.
// Boş verilebilir — o zaman dış başvuru bilinmeyen kalıyor.
func ResolveAttributes(attrs []Attribute, fields, outside map[string]Quantity) ([]Attribute, error) {
	numbers := map[string]Quantity{}
	formulas := map[string]Attribute{}
	for _, a := range attrs {
		switch a.ValueType {
		case AttributeNumber:
			numbers[a.Key] = a.Number
		case AttributeFormula:
			formulas[a.Key] = a
		}
	}

	resolved := map[string]*Quantity{}
	state := map[string]int{} // 0 hiç, 1 işleniyor, 2 bitti

	var resolve func(key string, path []string) (*Quantity, error)
	resolve = func(key string, path []string) (*Quantity, error) {
		if state[key] == 1 {
			return nil, ErrFormulaCycle(append(path, key))
		}
		if state[key] == 2 {
			return resolved[key], nil
		}
		a, isFormula := formulas[key]
		if !isFormula {
			if v, exists := numbers[key]; exists {
				return &v, nil
			}
			return nil, nil
		}

		state[key] = 1
		input := FormulaInput{Fields: fields, Outside: outside,
			Attrs: map[string]Quantity{}}
		for k, v := range numbers {
			input.Attrs[k] = v
		}
		// Çağrılan özellik de formül olabilir: önce o çözülüyor.
		for _, ref := range FormulaAttrRefs(a.Formula) {
			if _, isNumber := numbers[ref]; isNumber {
				continue
			}
			child, err := resolve(ref, append(path, key))
			if err != nil {
				return nil, err
			}
			if child != nil {
				input.Attrs[ref] = *child
			}
		}

		result, err := EvalFormula(a.Formula, input)
		if err != nil {
			return nil, err
		}
		state[key] = 2
		resolved[key] = result
		return result, nil
	}

	out := make([]Attribute, 0, len(attrs))
	for _, a := range attrs {
		if a.ValueType != AttributeFormula {
			out = append(out, a)
			continue
		}
		result, err := resolve(a.Key, nil)
		if err != nil {
			return nil, err
		}
		if result != nil {
			a.Number = *result
			a.Value = result.String()
		} else {
			a.Value = ""
		}
		out = append(out, a)
	}
	return out, nil
}

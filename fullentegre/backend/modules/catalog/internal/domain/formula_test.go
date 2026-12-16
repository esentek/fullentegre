// ROL:     DOMAIN
//          Formül motorunun testi.
// KALIP:   -

package domain_test

import (
	"testing"

	"fullentegre/modules/catalog/internal/domain"
)

func mustNumber(t *testing.T, s string) domain.Quantity {
	t.Helper()
	q, err := domain.ParseQuantity(s)
	if err != nil {
		t.Fatalf("%q okunamadı: %v", s, err)
	}
	return q
}

func numberToken(v string) domain.Token    { return domain.Token{Kind: domain.TokenNumber, Value: v} }
func fieldToken(v string) domain.Token     { return domain.Token{Kind: domain.TokenField, Value: v} }
func attributeToken(v string) domain.Token { return domain.Token{Kind: domain.TokenAttr, Value: v} }
func op(v string) domain.Token             { return domain.Token{Kind: domain.TokenOp, Value: v} }

var openParen = domain.Token{Kind: domain.TokenOpen}
var closeParen = domain.Token{Kind: domain.TokenClose}

// İŞLEM ÖNCELİĞİ: çarpma toplamadan önce bağlıyor.
//
// Soldan sağa okunsaydı (1+5)×0,25 = 1,5 çıkardı; doğrusu 1+(5×0,25) = 2,25.
func TestFormulaAppliesOperatorPrecedence(t *testing.T) {
	tokens := []domain.Token{numberToken("1"), op("+"), numberToken("5"), op("*"), numberToken("0,25")}

	result, err := domain.EvalFormula(tokens, domain.FormulaInput{})
	if err != nil {
		t.Fatalf("formül hesaplanamadı: %v", err)
	}
	if result == nil {
		t.Fatal("sonuç bilinmeyen döndü")
	}
	if *result != mustNumber(t, "2,25") {
		t.Errorf("sonuç %s, 2,25 bekleniyordu", result.String())
	}
}

// PARANTEZ önceliği eziyor.
func TestFormulaParenthesesOverridePrecedence(t *testing.T) {
	tokens := []domain.Token{openParen, numberToken("1"), op("+"), numberToken("5"), closeParen,
		op("*"), numberToken("0,25")}

	result, err := domain.EvalFormula(tokens, domain.FormulaInput{})
	if err != nil {
		t.Fatalf("formül hesaplanamadı: %v", err)
	}
	if *result != mustNumber(t, "1,5") {
		t.Errorf("sonuç %s, 1,5 bekleniyordu", result.String())
	}
}

// Kullanıcının asıl örneği: başlangıç miktarı × A4 Adedi.
func TestFormulaMultipliesQuantityByAttribute(t *testing.T) {
	tokens := []domain.Token{fieldToken("opening_quantity"), op("*"), attributeToken("A4 Adedi")}

	in := domain.FormulaInput{
		Fields: map[string]domain.Quantity{"opening_quantity": mustNumber(t, "5")},
		Attrs:  map[string]domain.Quantity{"A4 Adedi": mustNumber(t, "100")},
	}
	result, err := domain.EvalFormula(tokens, in)
	if err != nil {
		t.Fatalf("formül hesaplanamadı: %v", err)
	}
	if *result != mustNumber(t, "500") {
		t.Errorf("sonuç %s, 500 bekleniyordu", result.String())
	}
}

// Eksik değer SIFIR değil BİLİNMEYEN: "0 yaprak var" ile "bilinmiyor"
// aynı şey değil.
func TestFormulaReturnsUnknownForMissingValue(t *testing.T) {
	tokens := []domain.Token{fieldToken("opening_quantity"), op("*"), attributeToken("A4 Adedi")}

	in := domain.FormulaInput{
		Fields: map[string]domain.Quantity{"opening_quantity": mustNumber(t, "5")},
		Attrs:  map[string]domain.Quantity{}, // özellik yok
	}
	result, err := domain.EvalFormula(tokens, in)
	if err != nil {
		t.Fatalf("formül hata döndürdü: %v", err)
	}
	if result != nil {
		t.Errorf("sonuç %s, bilinmeyen bekleniyordu", result.String())
	}
}

// Bölme TAM kesirle yapılıyor: ara adımda yuvarlanmıyor.
//
// 10 / 3 * 3 kayan noktada 9,999999 verirdi.
func TestFormulaDivisionDoesNotRound(t *testing.T) {
	tokens := []domain.Token{numberToken("10"), op("/"), numberToken("3"), op("*"), numberToken("3")}

	result, err := domain.EvalFormula(tokens, domain.FormulaInput{})
	if err != nil {
		t.Fatalf("formül hesaplanamadı: %v", err)
	}
	if *result != mustNumber(t, "10") {
		t.Errorf("sonuç %s, 10 bekleniyordu", result.String())
	}
}

// Yüzde: "a'nın b yüzdesi".
func TestFormulaComputesPercent(t *testing.T) {
	tokens := []domain.Token{numberToken("200"), op("%"), numberToken("25")}

	result, err := domain.EvalFormula(tokens, domain.FormulaInput{})
	if err != nil {
		t.Fatalf("formül hesaplanamadı: %v", err)
	}
	if *result != mustNumber(t, "50") {
		t.Errorf("sonuç %s, 50 bekleniyordu", result.String())
	}
}

// Aynı öncelikte SOLDAN SAĞA: 8 / 4 / 2 = 1, 4 değil.
func TestFormulaEvaluatesLeftToRightAtSamePrecedence(t *testing.T) {
	tokens := []domain.Token{numberToken("8"), op("/"), numberToken("4"), op("/"), numberToken("2")}

	result, err := domain.EvalFormula(tokens, domain.FormulaInput{})
	if err != nil {
		t.Fatalf("formül hesaplanamadı: %v", err)
	}
	if *result != mustNumber(t, "1") {
		t.Errorf("sonuç %s, 1 bekleniyordu", result.String())
	}
}

// Bozuk formüller reddediliyor.
func TestFormulaRejectsMalformedInput(t *testing.T) {
	cases := []struct {
		name   string
		tokens []domain.Token
	}{
		{"kapanmamış parantez", []domain.Token{openParen, numberToken("1"), op("+"), numberToken("2")}},
		{"sonu işlemle bitiyor", []domain.Token{numberToken("1"), op("+")}},
		{"sıfıra bölme", []domain.Token{numberToken("1"), op("/"), numberToken("0")}},
		{"tanımsız alan", []domain.Token{fieldToken("yok_boyle_bir_alan")}},
		{"iki sayı yan yana", []domain.Token{numberToken("1"), numberToken("2")}},
	}
	for _, h := range cases {
		if _, err := domain.EvalFormula(h.tokens, domain.FormulaInput{}); err == nil {
			t.Errorf("%s: hata beklenirken kabul edildi", h.name)
		}
	}
}

// ValidateFormula değer okumadan YAPIYI sınıyor.
func TestValidateFormulaChecksStructureOnly(t *testing.T) {
	valid := []domain.Token{fieldToken("opening_quantity"), op("*"), attributeToken("A4 Adedi")}
	if err := domain.ValidateFormula(valid); err != nil {
		t.Errorf("geçerli formül reddedildi: %v", err)
	}
	broken := []domain.Token{op("*"), numberToken("5")}
	if err := domain.ValidateFormula(broken); err == nil {
		t.Error("bozuk formül kabul edildi")
	}
}

// ── Özellik formülleri ────────────────────────────────────────────────────

func numberAttribute(t *testing.T, k, v string) domain.Attribute {
	t.Helper()
	a, err := domain.NewTypedAttribute(k, v, domain.AttributeNumber)
	if err != nil {
		t.Fatalf("%s özelliği kurulamadı: %v", k, err)
	}
	return a
}

func formulaAttribute(t *testing.T, k string, tokens ...domain.Token) domain.Attribute {
	t.Helper()
	a, err := domain.NewFormulaAttribute(k, tokens)
	if err != nil {
		t.Fatalf("%s formülü kurulamadı: %v", k, err)
	}
	return a
}

// Kullanıcının asıl senaryosu: 5 top × 100 = 500 yaprak.
func TestResolveAttributesComputesFormula(t *testing.T) {
	attrs := []domain.Attribute{
		numberAttribute(t, "A4 Adedi", "100"),
		formulaAttribute(t, "Toplam Yaprak",
			fieldToken("opening_quantity"), op("*"), attributeToken("A4 Adedi")),
	}
	fields := map[string]domain.Quantity{"opening_quantity": mustNumber(t, "5")}

	resolved, err := domain.ResolveAttributes(attrs, fields, nil)
	if err != nil {
		t.Fatalf("özellikler çözülemedi: %v", err)
	}
	for _, a := range resolved {
		if a.Key != "Toplam Yaprak" {
			continue
		}
		if a.Number != mustNumber(t, "500") {
			t.Errorf("toplam %s, 500 bekleniyordu", a.Number.String())
		}
		if a.Value != "500" {
			t.Errorf("değer metni %q, \"500\" bekleniyordu", a.Value)
		}
		return
	}
	t.Fatal("formül özelliği sonuçta yok")
}

// Formül BAŞKA BİR FORMÜLÜ çağırabiliyor; zincir çözülüyor.
func TestResolveAttributesFollowsFormulaChain(t *testing.T) {
	attrs := []domain.Attribute{
		numberAttribute(t, "A4 Adedi", "100"),
		formulaAttribute(t, "Yaprak", fieldToken("opening_quantity"), op("*"), attributeToken("A4 Adedi")),
		formulaAttribute(t, "Gram", attributeToken("Yaprak"), op("*"), numberToken("5")),
	}
	fields := map[string]domain.Quantity{"opening_quantity": mustNumber(t, "5")}

	resolved, err := domain.ResolveAttributes(attrs, fields, nil)
	if err != nil {
		t.Fatalf("özellikler çözülemedi: %v", err)
	}
	for _, a := range resolved {
		if a.Key == "Gram" && a.Number != mustNumber(t, "2500") {
			t.Errorf("Gram %s, 2500 bekleniyordu", a.Number.String())
		}
	}
}

// DÖNGÜ yakalanıyor: A B'yi, B A'yı çağırırsa hesap sonsuza giderdi.
func TestResolveAttributesDetectsCycle(t *testing.T) {
	attrs := []domain.Attribute{
		formulaAttribute(t, "A", attributeToken("B"), op("*"), numberToken("2")),
		formulaAttribute(t, "B", attributeToken("A"), op("+"), numberToken("1")),
	}
	_, err := domain.ResolveAttributes(attrs, map[string]domain.Quantity{}, nil)
	if err == nil {
		t.Fatal("döngü yakalanmadı")
	}
}

// Çözülemeyen formülün değeri BOŞ kalıyor, sıfır değil.
func TestResolveAttributesLeavesValueEmptyWhenUnresolved(t *testing.T) {
	attrs := []domain.Attribute{
		formulaAttribute(t, "Toplam", fieldToken("opening_quantity"), op("*"), attributeToken("Yok")),
	}
	resolved, err := domain.ResolveAttributes(attrs, map[string]domain.Quantity{}, nil)
	if err != nil {
		t.Fatalf("hata döndü: %v", err)
	}
	if resolved[0].Value != "" {
		t.Errorf("değer %q, boş bekleniyordu", resolved[0].Value)
	}
}

// Bozuk formül KAYDA girmiyor.
func TestRejectsMalformedFormulaAttribute(t *testing.T) {
	if _, err := domain.NewFormulaAttribute("X",
		[]domain.Token{op("*"), numberToken("5")}); err == nil {
		t.Error("bozuk formül kabul edildi")
	}
	if _, err := domain.NewFormulaAttribute("X", nil); err == nil {
		t.Error("boş formül kabul edildi")
	}
}

// ── Dış başvuru ───────────────────────────────────────────────────────────

// Başka bir kalemin değeri okunuyor: "bu poşete bir A4'ün çeyreği giriyor".
func TestFormulaReadsAnotherItem(t *testing.T) {
	ref := domain.Reference{
		Kind: domain.TokenItem, ID: "kalem-a4", Key: "opening_quantity",
	}
	mustQuantity, _ := domain.ParseQuantity("200")

	tokens := []domain.Token{
		{Kind: domain.TokenItem, Value: "kalem-a4", Key: "opening_quantity",
			Label: "A4 Kağıt › Navigator › Başlangıç Miktarı"},
		{Kind: domain.TokenOp, Value: "*"},
		{Kind: domain.TokenNumber, Value: "0,25"},
	}
	result, err := domain.EvalFormula(tokens, domain.FormulaInput{
		Outside: map[string]domain.Quantity{ref.MapKey(): mustQuantity},
	})
	if err != nil {
		t.Fatalf("formül hesaplanamadı: %v", err)
	}
	if result == nil || result.String() != "50" {
		t.Fatalf("sonuç %v, \"50\" bekleniyordu", result)
	}
}

// Kategorinin toplamı okunuyor.
func TestFormulaReadsItemGroupTotal(t *testing.T) {
	ref := domain.Reference{Kind: domain.TokenGroup, ID: "grup-a4"}
	total, _ := domain.ParseQuantity("3000")

	tokens := []domain.Token{
		{Kind: domain.TokenGroup, Value: "grup-a4", Label: "A4 Kağıt › Toplam"},
		{Kind: domain.TokenOp, Value: "/"},
		{Kind: domain.TokenNumber, Value: "4"},
	}
	result, err := domain.EvalFormula(tokens, domain.FormulaInput{
		Outside: map[string]domain.Quantity{ref.MapKey(): total},
	})
	if err != nil {
		t.Fatalf("formül hesaplanamadı: %v", err)
	}
	if result == nil || result.String() != "750" {
		t.Fatalf("sonuç %v, \"750\" bekleniyordu", result)
	}
}

// Çağrılan kayıt yoksa sonuç BOŞ: silinmiş bir kalem hesabı sıfırlamıyor.
func TestFormulaReturnsUnknownForMissingReference(t *testing.T) {
	tokens := []domain.Token{
		{Kind: domain.TokenItem, Value: "silinmis-kalem", Key: "balance"},
		{Kind: domain.TokenOp, Value: "*"},
		{Kind: domain.TokenNumber, Value: "2"},
	}
	result, err := domain.EvalFormula(tokens, domain.FormulaInput{})
	if err != nil {
		t.Fatalf("eksik başvuru hata verdi: %v", err)
	}
	if result != nil {
		t.Errorf("sonuç %v döndü, bilinmeyen (nil) bekleniyordu", result)
	}
}

// Kimliği olan ama hangi değer okunacağı yazılmamış belirteç BOZUK.
func TestFormulaRejectsItemReferenceWithoutKey(t *testing.T) {
	tokens := []domain.Token{
		{Kind: domain.TokenItem, Value: "kalem-a4"},
	}
	if err := domain.ValidateFormula(tokens); err == nil {
		t.Error("anahtarsız kalem başvurusu kabul edildi")
	}
}

// FormulaRefs çağrılan kayıtları veriyor ve aynısını iki kez vermiyor.
func TestFormulaRefsReturnsNoDuplicates(t *testing.T) {
	tokens := []domain.Token{
		{Kind: domain.TokenItem, Value: "k1", Key: "balance"},
		{Kind: domain.TokenOp, Value: "+"},
		{Kind: domain.TokenItem, Value: "k1", Key: "balance"},
		{Kind: domain.TokenOp, Value: "+"},
		{Kind: domain.TokenItem, Value: "k1", Key: "A4 Adedi"},
		{Kind: domain.TokenOp, Value: "+"},
		{Kind: domain.TokenGroup, Value: "g1"},
		{Kind: domain.TokenOp, Value: "+"},
		{Kind: domain.TokenNumber, Value: "1"},
	}
	refs := domain.FormulaRefs(tokens)
	if len(refs) != 3 {
		t.Fatalf("%d başvuru döndü, 3 bekleniyordu: %+v", len(refs), refs)
	}
}

// Etiket hesaba GİRMİYOR: aynı formül etiketsiz de aynı sonucu veriyor.
func TestFormulaLabelDoesNotAffectResult(t *testing.T) {
	ref := domain.Reference{Kind: domain.TokenItem, ID: "k1", Key: "balance"}
	five, _ := domain.ParseQuantity("5")
	input := domain.FormulaInput{
		Outside: map[string]domain.Quantity{ref.MapKey(): five},
	}

	labeled := []domain.Token{
		{Kind: domain.TokenItem, Value: "k1", Key: "balance", Label: "Bir ad"},
	}
	unlabeled := []domain.Token{
		{Kind: domain.TokenItem, Value: "k1", Key: "balance"},
	}
	a, err1 := domain.EvalFormula(labeled, input)
	b, err2 := domain.EvalFormula(unlabeled, input)
	if err1 != nil || err2 != nil {
		t.Fatalf("hesap başarısız: %v / %v", err1, err2)
	}
	if a == nil || b == nil || a.String() != b.String() {
		t.Errorf("etiket sonucu değiştirdi: %v / %v", a, b)
	}
}

// ROL:     DOMAIN
//          Özellik formülü: belirteç listesini okuyup hesaplayan saf kural.
//
//          Formül KULLANICININ YAZDIĞI BİR METİN DEĞİL. Ekran belirteçleri
//          düğmeyle ekliyor; buraya hazır bir dizi geliyor. Bu yüzden
//          sözdizimi hatası, yanlış yazılmış değişken adı ve öğrenilecek
//          bir mini dil yok.
// KALIP:   Interpreter (GoF, davranışsal)

package domain

import (
	"math/big"
	"strings"
)

// ── Belirteç ──────────────────────────────────────────────────────────────

// TokenKind, bir formül belirtecinin cinsi.
type TokenKind string

const (
	// TokenNumber, sabit sayı: "0,25".
	TokenNumber TokenKind = "num"
	// TokenField, formdaki bir alan: başlangıç miktarı, birim maliyeti…
	TokenField TokenKind = "field"
	// TokenAttr, aynı kalemin SAYI türündeki bir özelliği; değeri anahtarı.
	TokenAttr TokenKind = "attr"
	// TokenOp, dört işlemden biri ya da yüzde.
	TokenOp TokenKind = "op"
	// TokenOpen / TokenClose, parantez.
	TokenOpen  TokenKind = "("
	TokenClose TokenKind = ")"

	// TokenItem, BAŞKA bir kalemin değeri. Value o kalemin kimliği, Key
	// kalemin içindeki alan ya da özellik adı.
	//
	// NEDEN VAR: bir kalemin özelliği başka bir kalemden hesaplanabiliyor.
	// "Bu poşete bir A4 kağıdının çeyreği giriyor" demek için A4 kaleminin
	// değerini okumak gerekiyor; kullanıcının o sayıyı elle kopyalaması
	// miktar her değiştiğinde yanlışa dönerdi.
	TokenItem TokenKind = "item"
	// TokenGroup, bir ANA KALEMİN (kategorinin) toplamı. Value kategorinin
	// kimliği.
	TokenGroup TokenKind = "group"
)

// Token, formülün bir parçası.
type Token struct {
	Kind  TokenKind `json:"k"`
	Value string    `json:"v,omitempty"`

	// Key, TokenItem türünde o kalemin İÇİNDEKİ alanın ya da özelliğin
	// adı: "opening_quantity" ya da "A4 Adedi".
	Key string `json:"f,omitempty"`

	// Label, belirtecin ekranda görünen yolu: "A4 Kağıt › CopyMaster ›
	// Başlangıç Miktarı".
	//
	// HESABA GİRMİYOR. Kimlikle saklanan bir başvurunun adı okuma anında
	// yeniden kuruluyor; bu alan yalnız yedek: çağrılan kayıt silinmişse
	// formül "bilinmeyen kimlik" diye değil, son bilinen adıyla görünüyor.
	Label string `json:"l,omitempty"`
}

// Reference, formülün çağırdığı DIŞ kayıt: başka bir kalem ya da bir
// kategori.
//
// Değeri formülün kendi kaleminde yok; okunması için veritabanına gitmek
// gerekiyor. Domain veritabanı bilmediği için yalnız "neye ihtiyaç var"
// diyor; yüklemeyi uygulama katmanı yapıyor.
type Reference struct {
	Kind TokenKind
	ID   string
	// Key yalnız TokenItem'da dolu.
	Key string
}

// MapKey, başvurunun FormulaInput.Outside içindeki anahtarı.
//
// Ayırıcı dikey çizgi: kimlik UUID, anahtar ise kullanıcının yazdığı metin
// ve içinde iki nokta geçebiliyor ("Oran: net").
func (r Reference) MapKey() string {
	return string(r.Kind) + "|" + r.ID + "|" + r.Key
}

// FormulaRefs, formülün çağırdığı dış kayıtları verir.
func FormulaRefs(tokens []Token) []Reference {
	var out []Reference
	seen := map[string]bool{}
	for _, t := range tokens {
		var r Reference
		switch t.Kind {
		case TokenItem:
			r = Reference{Kind: TokenItem, ID: t.Value, Key: t.Key}
		case TokenGroup:
			r = Reference{Kind: TokenGroup, ID: t.Value}
		default:
			continue
		}
		if seen[r.MapKey()] {
			continue
		}
		seen[r.MapKey()] = true
		out = append(out, r)
	}
	return out
}

// ── Alanlar ───────────────────────────────────────────────────────────────

// FormulaFields, formülde kullanılabilen form alanları.
//
// Anahtar İNGİLİZCE ve kalıcı: ekranda gösterilen Türkçe ad değişse bile
// kayıtlı formüller bozulmuyor.
var FormulaFields = map[string]string{
	"opening_quantity":    "Başlangıç Miktarı",
	"balance":             "Güncel Miktar",
	"opening_unit_price":  "Birim Maliyeti",
	"vat_rate":            "KDV Oranı",
	"low_stock_threshold": "Kritik Stok",
}

// ── Hesap ─────────────────────────────────────────────────────────────────

// FormulaInput, formülün okuyacağı değerler.
//
// Fields form alanları, Attrs ise aynı kalemin sayı türündeki özellikleri
// (anahtar -> değer). Eksik olan değer HATA değil, BİLİNMEYEN: sonuç boş
// dönüyor. Sıfır dönseydi "hiç yok" derdi ve o yalan olurdu.
type FormulaInput struct {
	Fields map[string]Quantity
	Attrs  map[string]Quantity

	// Outside, DIŞ kayıtların değerleri; anahtar Reference.MapKey().
	//
	// Eksik olan başvuru da bilinmeyen: çağrılan kalem silinmiş ya da
	// o özelliği kaldırılmış olabiliyor. Sıfır sayılsaydı silinen bir
	// kalem bütün hesapları sessizce sıfırlardı.
	Outside map[string]Quantity
}

// EvalFormula, belirteç listesini hesaplar.
//
// Sonuç nil ise formül ÇÖZÜLEMEDİ: çağrılan bir değer yok. Hata ise formül
// bozuk — ekran bozuk formül üretmemeli, bu yüzden hata gerçek bir kusur
// işareti.
//
// Hesap `big.Rat` ile yapılıyor, kayan noktayla değil: bölme ve yüzde kesirli
// sonuç veriyor ve float64 o kesri yuvarlayıp toplamı kaydırıyor. Rat tam
// kesir tutuyor, yuvarlama YALNIZ en sonda Quantity'ye dönerken oluyor.
func EvalFormula(tokens []Token, in FormulaInput) (*Quantity, error) {
	if len(tokens) == 0 {
		return nil, nil
	}
	p := &formulaParser{tokens: tokens, in: in}
	value, err := p.parseExpression(0)
	if err != nil {
		return nil, err
	}
	if p.i != len(tokens) {
		return nil, ErrFormulaMalformed()
	}
	if value == nil {
		return nil, nil
	}
	q := quantityFromRat(value)
	return &q, nil
}

// ValidateFormula, formülün YAPISINI sınar; değer okumadan.
//
// Kaydetmeden önce çağrılıyor: bozuk formül veritabanına girmiyor.
func ValidateFormula(tokens []Token) error {
	if len(tokens) == 0 {
		return nil
	}
	// Bütün değerler bilinir varsayılıyor; amaç yalnız yapı denetimi.
	p := &formulaParser{tokens: tokens, structureOnly: true}
	if _, err := p.parseExpression(0); err != nil {
		return err
	}
	if p.i != len(tokens) {
		return ErrFormulaMalformed()
	}
	return nil
}

// FormulaAttrRefs, formülün çağırdığı ÖZELLİK anahtarlarını verir.
//
// Döngü denetimi bunu kullanıyor: A özelliği B'yi, B de A'yı çağırırsa
// hesap sonsuza gider.
func FormulaAttrRefs(tokens []Token) []string {
	var out []string
	for _, t := range tokens {
		if t.Kind == TokenAttr {
			out = append(out, t.Value)
		}
	}
	return out
}

// ── Çözümleyici ───────────────────────────────────────────────────────────

// formulaParser, öncelikli iniş (precedence climbing) çözümleyicisi.
//
// Parantez ve işlem önceliği BURADA: "1 + 5 × 0,25" soldan sağa 1,5 verirdi;
// doğrusu 2,25 ve bu çözümleyici onu veriyor.
type formulaParser struct {
	tokens        []Token
	i             int
	in            FormulaInput
	structureOnly bool
}

// precedence, işlemin bağlama gücü. Büyük olan önce bağlıyor.
func precedence(op string) int {
	switch op {
	case "+", "-":
		return 1
	case "*", "/", "%":
		return 2
	}
	return 0
}

// parseExpression, verilen en düşük öncelikten başlayarak bir ifade okur.
//
// nil sonuç "bilinmeyen" demek ve yukarı doğru taşınıyor: bilinmeyenle
// yapılan her işlem bilinmeyen.
func (p *formulaParser) parseExpression(minPrecedence int) (*big.Rat, error) {
	left, err := p.parseTerm()
	if err != nil {
		return nil, err
	}

	for p.i < len(p.tokens) {
		t := p.tokens[p.i]
		if t.Kind != TokenOp {
			break
		}
		o := precedence(t.Value)
		if o == 0 {
			return nil, ErrFormulaOperatorInvalid(t.Value)
		}
		if o < minPrecedence {
			break
		}
		p.i++

		// Sol bağlamalı: aynı öncelikte soldan sağa. "8 / 4 / 2" = 1.
		right, err := p.parseExpression(o + 1)
		if err != nil {
			return nil, err
		}
		left, err = applyOperator(t.Value, left, right)
		if err != nil {
			return nil, err
		}
	}
	return left, nil
}

// parseTerm, tek bir değeri ya da parantezli bir ifadeyi okur.
func (p *formulaParser) parseTerm() (*big.Rat, error) {
	if p.i >= len(p.tokens) {
		return nil, ErrFormulaMalformed()
	}
	t := p.tokens[p.i]

	switch t.Kind {
	case TokenOpen:
		p.i++
		inner, err := p.parseExpression(0)
		if err != nil {
			return nil, err
		}
		if p.i >= len(p.tokens) || p.tokens[p.i].Kind != TokenClose {
			return nil, ErrFormulaUnbalanced()
		}
		p.i++
		return inner, nil

	case TokenNumber:
		p.i++
		q, err := ParseQuantity(t.Value)
		if err != nil {
			return nil, ErrFormulaNumberInvalid(t.Value)
		}
		return ratFromQuantity(q), nil

	case TokenField:
		p.i++
		if _, defined := FormulaFields[t.Value]; !defined {
			return nil, ErrFormulaFieldUnknown(t.Value)
		}
		if p.structureOnly {
			return new(big.Rat), nil
		}
		v, ok := p.in.Fields[t.Value]
		if !ok {
			return nil, nil // bilinmeyen
		}
		return ratFromQuantity(v), nil

	case TokenAttr:
		p.i++
		if strings.TrimSpace(t.Value) == "" {
			return nil, ErrFormulaMalformed()
		}
		if p.structureOnly {
			return new(big.Rat), nil
		}
		v, ok := p.in.Attrs[t.Value]
		if !ok {
			return nil, nil // bilinmeyen
		}
		return ratFromQuantity(v), nil

	case TokenItem, TokenGroup:
		p.i++
		// Kimlik zorunlu; TokenItem'da hangi değer okunacağı da zorunlu.
		// Biri eksikse belirteç eksik yazılmış: bu yapı hatası, eksik
		// veri değil.
		if strings.TrimSpace(t.Value) == "" {
			return nil, ErrFormulaMalformed()
		}
		if t.Kind == TokenItem && strings.TrimSpace(t.Key) == "" {
			return nil, ErrFormulaMalformed()
		}
		if p.structureOnly {
			return new(big.Rat), nil
		}
		key := Reference{Kind: t.Kind, ID: t.Value}
		if t.Kind == TokenItem {
			key.Key = t.Key
		}
		v, ok := p.in.Outside[key.MapKey()]
		if !ok {
			return nil, nil // bilinmeyen
		}
		return ratFromQuantity(v), nil
	}
	return nil, ErrFormulaMalformed()
}

// applyOperator, iki değere işlemi uygular. Biri bilinmeyense sonuç bilinmeyen.
func applyOperator(op string, a, b *big.Rat) (*big.Rat, error) {
	if a == nil || b == nil {
		return nil, nil
	}
	out := new(big.Rat)
	switch op {
	case "+":
		return out.Add(a, b), nil
	case "-":
		return out.Sub(a, b), nil
	case "*":
		return out.Mul(a, b), nil
	case "/":
		if b.Sign() == 0 {
			return nil, ErrFormulaDivideByZero()
		}
		return out.Quo(a, b), nil
	case "%":
		// Yüzde: "a'nın b yüzdesi". 200 % 25 = 50.
		out.Mul(a, b)
		return out.Quo(out, big.NewRat(100, 1)), nil
	}
	return nil, ErrFormulaOperatorInvalid(op)
}

// ── Quantity köprüsü ──────────────────────────────────────────────────────

// quantityFactor, Quantity'nin tam sayı çarpanı: 10^QuantityScale.
//
// QuantityScale ondalık HANE SAYISI (6), çarpanın kendisi değil.
var quantityFactor = func() int64 {
	n := int64(1)
	for i := 0; i < QuantityScale; i++ {
		n *= 10
	}
	return n
}()

var quantityScaleRat = big.NewRat(quantityFactor, 1)

func ratFromQuantity(q Quantity) *big.Rat {
	return new(big.Rat).SetFrac64(int64(q), quantityFactor)
}

// quantityFromRat, tam kesri Quantity'ye çeviriyor ve YALNIZ burada
// yuvarlıyor: ara adımlarda yuvarlamak toplamı kaydırırdı.
func quantityFromRat(r *big.Rat) Quantity {
	scaled := new(big.Rat).Mul(r, quantityScaleRat)
	// En yakına yuvarlama: numerator/denominator bölümüne yarım ekleyip aşağı alıyoruz.
	numerator := new(big.Int).Set(scaled.Num())
	denominator := new(big.Int).Set(scaled.Denom())

	negative := numerator.Sign() < 0
	if negative {
		numerator.Neg(numerator)
	}
	two := big.NewInt(2)
	numerator.Mul(numerator, two)
	numerator.Add(numerator, denominator)
	denominator.Mul(denominator, two)
	numerator.Div(numerator, denominator)
	if negative {
		numerator.Neg(numerator)
	}
	return Quantity(numerator.Int64())
}

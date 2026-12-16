// ROL:     DOMAIN
//          Katalog domain kurallarının testi. Veritabanı ve üçüncü parti
//          kütüphane kullanmıyor; her senaryo ADR-0041'in bir maddesine ya
//          da bir spec gereksinimine karşılık geliyor.
// KALIP:   -

package domain_test

import (
	"testing"

	"fullentegre/modules/catalog/internal/domain"
	"fullentegre/pkg/apperr"
)

const (
	sellerID = "satici-1"
	unitID   = "birim-kg"
)

func mustQuantity(t *testing.T, s string) domain.Quantity {
	t.Helper()
	q, err := domain.ParseQuantity(s)
	if err != nil {
		t.Fatalf("%q miktar olarak okunamadı: %v", s, err)
	}
	return q
}

func expectCode(t *testing.T, err error, code, scenario string) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: hata beklenirken kayıt kabul edildi", scenario)
	}
	if got := apperr.CodeOf(err); got != code {
		t.Errorf("%s: hata kodu %q, %q bekleniyordu (mesaj: %s)",
			scenario, got, code, apperr.MessageOf(err))
	}
}

// ── Quantity ──────────────────────────────────────────────────────────────

// numeric(18,6) altı haneyi tutmak zorunda; üç hane yetmiyordu.
func TestQuantityKeepsSixDecimals(t *testing.T) {
	cases := []struct{ input, expected string }{
		{"0,021", "0.021"},
		{"0.0233", "0.0233"},
		{"0,000125", "0.000125"},
		{"18000", "18000"},
		{"-2,5", "-2.5"},
		{" 138,4 ", "138.4"},
	}
	for _, tt := range cases {
		q, err := domain.ParseQuantity(tt.input)
		if err != nil {
			t.Errorf("%q okunamadı: %v", tt.input, err)
			continue
		}
		if q.String() != tt.expected {
			t.Errorf("%q -> %q, %q bekleniyordu", tt.input, q.String(), tt.expected)
		}
	}
}

// Fazla hane sessizce atılmıyor: atılırsa kullanıcı yazdığından farklı bir
// miktar kaydedilmiş olur ve bunu görmez.
func TestQuantityRejectsExtraDecimals(t *testing.T) {
	_, err := domain.ParseQuantity("0,0000001")
	expectCode(t, err, "catalog.quantity_scale_exceeded", "yedi ondalık hane")
}

func TestQuantityRejectsUnreadableText(t *testing.T) {
	for _, s := range []string{"", "abc", "1,2,3", "-", "+", ".", "-,", "1.2.3"} {
		if _, err := domain.ParseQuantity(s); err == nil {
			t.Errorf("%q kabul edildi, hata bekleniyordu", s)
		}
	}
}

// Defterin tek işi toplamak: toplam tam çıkmak zorunda.
func TestBalanceSumsExactly(t *testing.T) {
	movements := []domain.StockMovement{
		{Quantity: mustQuantity(t, "138,4")},
		{Quantity: mustQuantity(t, "-2,5")},
		{Quantity: mustQuantity(t, "-0,3")},
	}
	if got := domain.OnHand(movements).String(); got != "135.6" {
		t.Errorf("bakiye = %s, 135.6 bekleniyordu", got)
	}

	// Üç yüz kere 0,1 eklemek tam 30 vermek zorunda — kayan noktada vermez.
	var total domain.Quantity
	increment := mustQuantity(t, "0,1")
	for i := 0; i < 300; i++ {
		total = total.Add(increment)
	}
	if total.String() != "30" {
		t.Errorf("300 × 0,1 = %s, 30 bekleniyordu", total.String())
	}
}

// Üretim kaydı birim miktarı üretilen adede çarpıyor.
func TestUnitQuantityMultipliesByProducedCount(t *testing.T) {
	one := mustQuantity(t, "0,0233")
	quantity := mustQuantity(t, "18000")
	if got := one.MulBy(quantity).String(); got != "419.4" {
		t.Errorf("0,0233 × 18.000 = %s, 419.4 bekleniyordu", got)
	}
}

// ── Kalem türü ────────────────────────────────────────────────────────────

func TestItemTypeAcceptsKnownValues(t *testing.T) {
	for _, kind := range domain.AllItemTypes {
		if !kind.Valid() {
			t.Errorf("%q geçerli olmalıydı", kind)
		}
	}
	for _, kind := range []domain.ItemType{"", "semi_finished", "raw_material", "mamul"} {
		if kind.Valid() {
			t.Errorf("%q geçersiz olmalıydı", kind)
		}
	}
}

// Türü ayıran soru: ürünün içine giriyor mu.
func TestOnlyOneTypeEntersProduct(t *testing.T) {
	if !domain.TypeProductionComponent.EntersProduct() {
		t.Error("üretim bileşeni ürünün içine giriyor")
	}
	for _, kind := range []domain.ItemType{
		domain.TypeFulfillmentConsumable, domain.TypeOperatingSupply,
	} {
		if kind.EntersProduct() {
			t.Errorf("%q ürünün içine girmemeli", kind)
		}
	}
}

// ── Kalem ─────────────────────────────────────────────────────────────────

func itemRequest() domain.NewItemRequest {
	return domain.NewItemRequest{
		ID: "kalem-1", SellerID: sellerID,
		Name: "Şeffaf poşet 30x40", StockCode: "PST-3040",
		UnitID: unitID, Type: string(domain.TypeProductionComponent),
	}
}

func TestNewItemRequiresFourFields(t *testing.T) {
	it, err := domain.NewItem(itemRequest())
	if err != nil {
		t.Fatalf("dört alanla kalem açılamadı: %v", err)
	}
	// Zorunlu olmayanlar boş kalıyor.
	if it.Barcode != "" || it.VATRate != nil || it.LowStockThreshold != nil {
		t.Error("zorunlu olmayan alanlar boş kalmalıydı")
	}
}

// DÖRDÜNCÜ TÜR: al-sat bileşeni (ADR-0042).
//
// Hazır alınıp doğrudan satılan mal. Üç değer varken bu mal "üretim
// bileşeni" olarak kaydediliyordu ve maliyetin nereye bindiği sorusu
// cevapsız kalıyordu.
func TestAcceptsResaleGoodType(t *testing.T) {
	r := itemRequest()
	r.Type = "resale_good"
	it, err := domain.NewItem(r)
	if err != nil {
		t.Fatalf("al-sat bileşeni reddedildi: %v", err)
	}
	if it.Type != domain.TypeResaleGood {
		t.Errorf("tür %q geldi, resale_good bekleniyordu", it.Type)
	}
	// Al-sat bileşeni ürünün İÇİNE girmiyor; satılan şeyin kendisi.
	if it.Type.EntersProduct() {
		t.Error("al-sat bileşeni ürünün içine giriyor sayılmış")
	}
}

// Tür listesi DÖRT değer taşıyor ve ekrandaki sıra buradan geliyor.
//
// Arayüz kendi listesini tutmuyor; sıra iki yerde ayrı tutulursa ekran
// dört seçenek gösterip sunucu üçünü kabul eder hâle geliyor.
func TestItemTypeListHasFourValuesInFixedOrder(t *testing.T) {
	expected := []domain.ItemType{
		domain.TypeProductionComponent,
		domain.TypeResaleGood,
		domain.TypeFulfillmentConsumable,
		domain.TypeOperatingSupply,
	}
	if len(domain.AllItemTypes) != len(expected) {
		t.Fatalf("%d tür geldi, %d bekleniyordu",
			len(domain.AllItemTypes), len(expected))
	}
	for i, b := range expected {
		if domain.AllItemTypes[i] != b {
			t.Errorf("%d. sırada %q var, %q bekleniyordu",
				i, domain.AllItemTypes[i], b)
		}
		if !b.Valid() {
			t.Errorf("%q geçerli sayılmıyor", b)
		}
	}
}

func TestNewItemRejectsMissingRequiredField(t *testing.T) {
	cases := []struct {
		scenario string
		code     string
		corrupt  func(*domain.NewItemRequest)
	}{
		{"ad boş", "catalog.item_name_required", func(r *domain.NewItemRequest) { r.Name = "  " }},
		{"stok kodu boş", "catalog.stock_code_required", func(r *domain.NewItemRequest) { r.StockCode = "" }},
		{"birim boş", "catalog.unit_required", func(r *domain.NewItemRequest) { r.UnitID = "" }},
		{"tür boş", "catalog.item_type_invalid", func(r *domain.NewItemRequest) { r.Type = "" }},
		{"tür tanımsız", "catalog.item_type_invalid", func(r *domain.NewItemRequest) { r.Type = "yari_mamul" }},
		{"satıcı yok", "catalog.owner_required", func(r *domain.NewItemRequest) { r.SellerID = "" }},
	}
	for _, tt := range cases {
		r := itemRequest()
		tt.corrupt(&r)
		_, err := domain.NewItem(r)
		expectCode(t, err, tt.code, tt.scenario)
	}
}

// Birim serbestçe değişiyor; yalnız boş birim reddediliyor.
//
// HAREKET KİLİDİ KALDIRILDI: hareketi olan kalemin birimi de
// değiştirilebiliyor. Kural doğruydu — eldeki miktar o birimde ölçülmüş —
// ama hareket geçmişi henüz tasarlanmadı ve kilit kalemin düzeltilmesini de
// engelliyordu. Geçmiş kurulduğunda bu test de geri gelecek.
func TestChangeUnitRejectsEmptyUnit(t *testing.T) {
	it, _ := domain.NewItem(itemRequest())

	if err := it.ChangeUnit("birim-adet"); err != nil {
		t.Fatalf("birim değişmeliydi: %v", err)
	}
	if it.UnitID != "birim-adet" {
		t.Error("birim değişmedi")
	}

	// Hareketi olsa da olmasa da değişiyor: kilit yok.
	if err := it.ChangeUnit("birim-metre"); err != nil {
		t.Fatalf("birim yeniden değişmeliydi: %v", err)
	}
	if it.UnitID != "birim-metre" {
		t.Error("ikinci değişiklik uygulanmadı")
	}

	// Boş birim hâlâ reddediliyor: birimsiz kalem ölçülemiyor.
	expectCode(t, it.ChangeUnit("  "), "catalog.unit_required", "boş birim")
	if it.UnitID != "birim-metre" {
		t.Error("reddedilen değişiklik yine de uygulandı")
	}
}

// Tür serbestçe değişiyor; geçmiş kayıtlar kendi içlerinde ne tükettiklerini
// yazdığı için etkilenmiyor.
func TestChangeTypeAcceptsKnownTypes(t *testing.T) {
	it, _ := domain.NewItem(itemRequest())
	if err := it.ChangeType(string(domain.TypeOperatingSupply)); err != nil {
		t.Fatalf("tür değişmeliydi: %v", err)
	}
	expectCode(t, it.ChangeType("mamul"), "catalog.item_type_invalid", "tanımsız tür")
}

func TestOwnedByChecksSeller(t *testing.T) {
	it, _ := domain.NewItem(itemRequest())
	if !it.OwnedBy(sellerID) {
		t.Error("kendi satıcısına ait olmalıydı")
	}
	for _, s := range []string{"", "baska-satici"} {
		if it.OwnedBy(s) {
			t.Errorf("%q satıcısına ait görünmemeliydi", s)
		}
	}
}

// ── Özellik ───────────────────────────────────────────────────────────────

func TestAttributeKeyRequiredAndUnique(t *testing.T) {
	if _, err := domain.NewAttribute("gramaj", "21 gr"); err != nil {
		t.Fatalf("geçerli özellik reddedildi: %v", err)
	}
	_, err := domain.NewAttribute("   ", "21 gr")
	expectCode(t, err, "catalog.attribute_key_required", "boş anahtar")

	// Değer boş olabilir.
	if _, err := domain.NewAttribute("renk", ""); err != nil {
		t.Errorf("boş değer reddedildi: %v", err)
	}

	// Büyük/küçük harf farkı yeni anahtar sayılmıyor.
	err = domain.ValidateAttributeSet([]domain.Attribute{
		{Key: "gramaj", Value: "21"}, {Key: "Gramaj", Value: "22"},
	})
	expectCode(t, err, "catalog.attribute_key_duplicate", "harf farkıyla yinelenen anahtar")

	if err := domain.ValidateAttributeSet([]domain.Attribute{
		{Key: "gramaj"}, {Key: "renk"}, {Key: "mikron"},
	}); err != nil {
		t.Errorf("farklı anahtarlar reddedildi: %v", err)
	}
}

// ── Bileşen satırı ────────────────────────────────────────────────────────

func TestComponentQuantityMustBePositive(t *testing.T) {
	if _, err := domain.NewComponentLine("bobin", mustQuantity(t, "0,021"), "9 metre", "", ""); err != nil {
		t.Fatalf("geçerli satır reddedildi: %v", err)
	}
	for _, m := range []string{"0", "-0,021"} {
		_, err := domain.NewComponentLine("bobin", mustQuantity(t, m), "", "", "")
		expectCode(t, err, "catalog.component_quantity_invalid", m+" miktarlı satır")
	}
}

// Reçetesi boş kalem al-sat; ayrı bir tip alanı yok.
func TestResaleItemInferredFromEmptyComponentSet(t *testing.T) {
	if !domain.IsResaleItem(nil) {
		t.Error("bileşeni olmayan kalem al-sat olmalı")
	}
	row, _ := domain.NewComponentLine("bobin", mustQuantity(t, "0,021"), "", "", "")
	if domain.IsResaleItem([]domain.ComponentLine{row}) {
		t.Error("bileşeni olan kalem al-sat olmamalı")
	}
}

func TestRejectsDuplicateComponentLine(t *testing.T) {
	name := func(id string) string { return id }
	a, _ := domain.NewComponentLine("bobin", mustQuantity(t, "0,021"), "", "", "")
	b, _ := domain.NewComponentLine("bobin", mustQuantity(t, "0,001"), "", "", "")
	err := domain.ValidateComponentSet("poset", []domain.ComponentLine{a, b}, name)
	expectCode(t, err, "catalog.component_duplicate", "aynı bileşen iki satırda")

	own, _ := domain.NewComponentLine("poset", mustQuantity(t, "1"), "", "", "")
	err = domain.ValidateComponentSet("poset", []domain.ComponentLine{own}, name)
	expectCode(t, err, "catalog.component_cycle", "kalem kendini bileşen olarak alıyor")
}

// ── Çevrim ────────────────────────────────────────────────────────────────

func TestDetectsDirectAndIndirectCycles(t *testing.T) {
	// A -> B -> C
	graph := domain.ComponentGraph{"A": {"B"}, "B": {"C"}}

	// C'nin reçetesine A eklenirse çevrim doğuyor. Yol hedeften başlayıp
	// hedefe dönüyor ve ARADAKİ her kalemi taşıyor: kullanıcı neyin neyi
	// içerdiğini görmeden hatayı çözemiyor.
	path := domain.CyclePath("C", "A", graph)
	expected := []string{"C", "A", "B", "C"}
	if len(path) != len(expected) {
		t.Fatalf("yol %v, %v bekleniyordu", path, expected)
	}
	for i := range expected {
		if path[i] != expected[i] {
			t.Fatalf("yol %v, %v bekleniyordu", path, expected)
		}
	}

	// Doğrudan kendini içerme.
	if path := domain.CyclePath("A", "A", graph); len(path) != 2 {
		t.Errorf("kendini içerme yolu %v, iki öğe bekleniyordu", path)
	}

	// Çevrim olmayan ekleme kabul ediliyor.
	if path := domain.CyclePath("A", "D", graph); len(path) != 0 {
		t.Errorf("çevrimsiz ekleme çevrim sayıldı: %v", path)
	}

	// Hata mesajı yolu yazıyor.
	err := domain.ErrComponentCycle([]string{"Granül", "Poşet", "Bobin", "Granül"})
	msg := apperr.MessageOf(err)
	for _, substring := range []string{"Granül", "Poşet", "Bobin", "->"} {
		if !contains(msg, substring) {
			t.Errorf("çevrim mesajı %q içermeliydi: %s", substring, msg)
		}
	}
}

// Aynı bileşenin birçok kalemde geçmesi çevrim değil — yapı ağaç değil çizge.
func TestSharedComponentIsNotCycle(t *testing.T) {
	graph := domain.ComponentGraph{"poset": {"etiket"}, "kutu": {"etiket"}}
	if path := domain.CyclePath("bant", "etiket", graph); len(path) != 0 {
		t.Errorf("paylaşılan bileşen çevrim sayıldı: %v", path)
	}
}

func TestSubtreeSkipsRepeats(t *testing.T) {
	// poset -> bobin -> granul, poset -> etiket -> granul
	graph := domain.ComponentGraph{
		"poset":  {"bobin", "etiket"},
		"bobin":  {"granul"},
		"etiket": {"granul"},
	}
	child := domain.Subtree("poset", graph)
	if len(child) != 3 {
		t.Errorf("alt ağaç %d kalem, 3 bekleniyordu: %v", len(child), child)
	}
	counts := map[string]int{}
	for _, id := range child {
		counts[id]++
	}
	if counts["granul"] != 1 {
		t.Errorf("granul %d kere geçti, 1 bekleniyordu", counts["granul"])
	}
}

// ── Hareket türü ve sebep ─────────────────────────────────────────────────

func TestMovementKindHasDirection(t *testing.T) {
	cases := map[domain.MovementKind]domain.Direction{
		domain.KindOpening:               domain.DirectionIn,
		domain.KindGoodsReceipt:          domain.DirectionIn,
		domain.KindProductionOutput:      domain.DirectionIn,
		domain.KindIssue:                 domain.DirectionOut,
		domain.KindScrap:                 domain.DirectionOut,
		domain.KindProductionConsumption: domain.DirectionOut,
		domain.KindSale:                  domain.DirectionOut,
		domain.KindCountAdjustment:       domain.DirectionEither,
		domain.KindReversal:              domain.DirectionEither,
	}
	for kind, expected := range cases {
		if got := kind.Direction(); got != expected {
			t.Errorf("%q yönü %d, %d bekleniyordu", kind, got, expected)
		}
	}
}

// Hareketlerin çoğu elle girilmiyor: satış ve üretim kendiliğinden düşüyor.
func TestManualEntryMovementKinds(t *testing.T) {
	for _, kind := range []domain.MovementKind{
		domain.KindSale, domain.KindProductionOutput,
		domain.KindProductionConsumption, domain.KindReversal,
	} {
		if kind.ManualEntry() {
			t.Errorf("%q elle girilmemeli", kind)
		}
	}
	for _, kind := range []domain.MovementKind{
		domain.KindOpening, domain.KindGoodsReceipt, domain.KindIssue,
		domain.KindScrap, domain.KindCountAdjustment,
	} {
		if !kind.ManualEntry() {
			t.Errorf("%q elle girilebilmeli", kind)
		}
	}
}

func TestReasonsFollowDocumentKind(t *testing.T) {
	// Fire listesindeki sebep fire fişinde geçerli.
	if err := domain.ValidateReason(domain.DocumentScrap, domain.ReasonTorn, ""); err != nil {
		t.Errorf("yırtık fire fişinde geçerli olmalıydı: %v", err)
	}
	// Çıkış listesindeki sebep fire fişinde geçersiz.
	expectCode(t, domain.ValidateReason(domain.DocumentScrap, domain.ReasonSample, ""),
		"catalog.reason_invalid", "numune sebebi fire fişinde")
	// Sebep verilmemiş.
	expectCode(t, domain.ValidateReason(domain.DocumentIssue, "", ""),
		"catalog.reason_invalid", "sebepsiz çıkış fişi")
	// "diğer" notsuz olmuyor.
	expectCode(t, domain.ValidateReason(domain.DocumentIssue, domain.ReasonOther, "  "),
		"catalog.reason_note_required", "notsuz diğer")
	// "diğer" notla geçerli.
	if err := domain.ValidateReason(domain.DocumentIssue, domain.ReasonOther, "kayboldu"); err != nil {
		t.Errorf("notlu diğer geçerli olmalıydı: %v", err)
	}
	// Mal girişi ve sayım sebep istemiyor.
	for _, kind := range []domain.DocumentKind{domain.DocumentGoodsReceipt, domain.DocumentCount} {
		if err := domain.ValidateReason(kind, "", ""); err != nil {
			t.Errorf("%q sebep istememeliydi: %v", kind, err)
		}
	}
}

// ── Fiş ───────────────────────────────────────────────────────────────────

func documentRequest(kind string, rows ...domain.DocumentLine) domain.NewStockDocumentRequest {
	r := domain.NewStockDocumentRequest{
		ID: "fis-1", SellerID: sellerID, Kind: kind, Date: "2026-12-06",
		Lines: rows,
	}
	if domain.DocumentKind(kind).WantsSupplier() {
		r.SupplierID = "tedarikci-1"
	}
	return r
}

func TestDocumentKindDeterminesRequiredFields(t *testing.T) {
	row := domain.DocumentLine{ItemID: "bobin", Quantity: mustQuantity(t, "138,4")}

	// Mal girişi tedarikçisiz olmuyor.
	r := documentRequest(string(domain.DocumentGoodsReceipt), row)
	r.SupplierID = ""
	expectCode(t, documentError(domain.NewStockDocument(r)), "catalog.supplier_required",
		"tedarikçisiz mal girişi")

	// Fire tedarikçi istemiyor.
	r = documentRequest(string(domain.DocumentScrap),
		domain.DocumentLine{ItemID: "bobin", Quantity: mustQuantity(t, "2"), Reason: domain.ReasonTorn})
	r.SupplierID = "tedarikci-1"
	expectCode(t, documentError(domain.NewStockDocument(r)), "catalog.supplier_not_allowed",
		"tedarikçili fire fişi")

	// Tanımsız tür.
	expectCode(t, documentError(domain.NewStockDocument(documentRequest("transfer", row))),
		"catalog.document_kind_invalid", "tanımsız fiş türü")

	// Satırsız fiş.
	expectCode(t, documentError(domain.NewStockDocument(documentRequest(string(domain.DocumentGoodsReceipt)))),
		"catalog.document_empty", "satırsız fiş")
}

// Fire fişinin satırları eksi işaret alıyor; kullanıcı eksi yazmıyor.
func TestDocumentDirectionSignsLines(t *testing.T) {
	d, err := domain.NewStockDocument(documentRequest(string(domain.DocumentScrap),
		domain.DocumentLine{ItemID: "bobin", Quantity: mustQuantity(t, "2,5"), Reason: domain.ReasonTorn}))
	if err != nil {
		t.Fatalf("fire fişi kurulamadı: %v", err)
	}
	movements := d.Movements()
	if len(movements) != 1 {
		t.Fatalf("%d hareket, 1 bekleniyordu", len(movements))
	}
	if movements[0].Quantity.String() != "-2.5" {
		t.Errorf("fire hareketi %s, -2.5 bekleniyordu", movements[0].Quantity.String())
	}
	if movements[0].Kind != domain.KindScrap {
		t.Errorf("hareket türü %q, scrap bekleniyordu", movements[0].Kind)
	}
}

// Sayım fişi aynı fişte iki yön taşıyor.
func TestCountDocumentCarriesBothDirections(t *testing.T) {
	d, err := domain.NewStockDocument(documentRequest(string(domain.DocumentCount),
		domain.DocumentLine{ItemID: "bobin", Quantity: mustQuantity(t, "3")},
		domain.DocumentLine{ItemID: "etiket", Quantity: mustQuantity(t, "-12")}))
	if err != nil {
		t.Fatalf("sayım fişi kurulamadı: %v", err)
	}
	movements := d.Movements()
	if movements[0].Quantity.String() != "3" || movements[1].Quantity.String() != "-12" {
		t.Errorf("sayım yönleri korunmadı: %s, %s",
			movements[0].Quantity.String(), movements[1].Quantity.String())
	}
}

// Ortak tedarikçi satırları dolduruyor; satırın kendi değeri korunuyor.
func TestSharedSupplierFillsLines(t *testing.T) {
	d, err := domain.NewStockDocument(documentRequest(string(domain.DocumentGoodsReceipt),
		domain.DocumentLine{ItemID: "iplik", Quantity: mustQuantity(t, "12")},
		domain.DocumentLine{ItemID: "dugme", Quantity: mustQuantity(t, "5000"), SupplierID: "tedarikci-2"}))
	if err != nil {
		t.Fatalf("fiş kurulamadı: %v", err)
	}
	if d.Lines[0].SupplierID != "tedarikci-1" {
		t.Errorf("boş satır ortak tedarikçiyi almadı: %q", d.Lines[0].SupplierID)
	}
	if d.Lines[1].SupplierID != "tedarikci-2" {
		t.Errorf("satırın kendi tedarikçisi bozuldu: %q", d.Lines[1].SupplierID)
	}
}

// Fiş toptan ters fişle kapanıyor; ikinci kez kapatılamıyor.
func TestDocumentClosedByReversal(t *testing.T) {
	d, _ := domain.NewStockDocument(documentRequest(string(domain.DocumentGoodsReceipt),
		domain.DocumentLine{ItemID: "iplik", Quantity: mustQuantity(t, "12")},
		domain.DocumentLine{ItemID: "dugme", Quantity: mustQuantity(t, "5000")}))

	reversal, err := d.Reverse("fis-2")
	if err != nil {
		t.Fatalf("ters fiş üretilemedi: %v", err)
	}
	if reversal.ReversesDocumentID != d.ID {
		t.Error("ters fiş kapattığı fişe bağlanmadı")
	}
	// İki fişin toplamı sıfır.
	total := domain.OnHand(append(d.Movements(), reversal.Movements()...))
	if !total.IsZero() {
		t.Errorf("fiş + ters fiş toplamı %s, sıfır bekleniyordu", total.String())
	}
	// Orijinal fiş bozulmadı.
	if d.Lines[0].Quantity.String() != "12" {
		t.Error("ters fiş üretmek orijinal fişi değiştirdi")
	}

	_, err = reversal.Reverse("fis-3")
	expectCode(t, err, "catalog.already_reversed", "ters fişi yeniden kapatma")
}

// ── Hareket ───────────────────────────────────────────────────────────────

func TestValidatesMovement(t *testing.T) {
	valid := func() domain.StockMovement {
		return domain.StockMovement{
			SellerID: sellerID, DocumentID: "fis-1", ItemID: "bobin",
			Kind: domain.KindGoodsReceipt, Quantity: mustQuantity(t, "138,4"),
		}
	}
	first := valid()
	if err := first.Validate(); err != nil {
		t.Fatalf("geçerli hareket reddedildi: %v", err)
	}

	cases := []struct {
		scenario string
		code     string
		corrupt  func(*domain.StockMovement)
	}{
		{"sıfır miktar", "catalog.movement_zero", func(m *domain.StockMovement) { m.Quantity = 0 }},
		{"tanımsız tür", "catalog.movement_kind_invalid", func(m *domain.StockMovement) { m.Kind = "teleport" }},
		{"satıcı yok", "catalog.owner_required", func(m *domain.StockMovement) { m.SellerID = "" }},
		{"kalem yok", "catalog.item_not_found", func(m *domain.StockMovement) { m.ItemID = "" }},
		{"sahipsiz", "catalog.movement_owner_required", func(m *domain.StockMovement) { m.DocumentID = "" }},
		{"giriş eksi işaretli", "catalog.movement_kind_invalid", func(m *domain.StockMovement) {
			m.Quantity = m.Quantity.Negate()
		}},
	}
	for _, tt := range cases {
		m := valid()
		tt.corrupt(&m)
		expectCode(t, m.Validate(), tt.code, tt.scenario)
	}
}

func TestMovementClosedByReversal(t *testing.T) {
	m := domain.StockMovement{
		ID: "hareket-1", SellerID: sellerID, DocumentID: "fis-1", ItemID: "bobin",
		Kind: domain.KindGoodsReceipt, Quantity: mustQuantity(t, "138,4"),
	}
	reversal, err := m.Reverse("hareket-2")
	if err != nil {
		t.Fatalf("ters hareket üretilemedi: %v", err)
	}
	if reversal.Quantity.String() != "-138.4" {
		t.Errorf("ters hareket %s, -138.4 bekleniyordu", reversal.Quantity.String())
	}
	if reversal.Kind != domain.KindReversal {
		t.Errorf("ters hareket türü %q, reversal bekleniyordu", reversal.Kind)
	}
	if !domain.OnHand([]domain.StockMovement{m, *reversal}).IsZero() {
		t.Error("hareket + ters hareket sıfır vermedi")
	}

	_, err = reversal.Reverse("hareket-3")
	expectCode(t, err, "catalog.already_reversed", "ters hareketi yeniden kapatma")
}

// Eksi bakiye bir hata değil, görünür bir bilgi.
func TestNegativeBalanceIsFlagged(t *testing.T) {
	if !domain.IsNegativeBalance(mustQuantity(t, "-3")) {
		t.Error("eksi bakiye işaretlenmeliydi")
	}
	for _, m := range []string{"0", "0,000001"} {
		if domain.IsNegativeBalance(mustQuantity(t, m)) {
			t.Errorf("%s eksi bakiye sayılmamalıydı", m)
		}
	}
}

// ── Üretim kaydı ──────────────────────────────────────────────────────────

func productionRequest(t *testing.T) domain.NewProductionRecordRequest {
	t.Helper()
	reel, _ := domain.NewComponentLine("bobin", mustQuantity(t, "0,0233"), "", "", "")
	label, _ := domain.NewComponentLine("etiket", mustQuantity(t, "1"), "", "", "")
	return domain.NewProductionRecordRequest{
		ID: "uretim-1", SellerID: sellerID, ItemID: "poset", ItemName: "Şeffaf poşet",
		Produced: mustQuantity(t, "18000"), Date: "2026-12-06",
		Recipe:    []domain.ComponentLine{reel, label},
		UnitNames: map[string]string{"bobin": "kg", "etiket": "adet"},
	}
}

func TestProductionRecordFreezesComponents(t *testing.T) {
	p, err := domain.NewProductionRecord(productionRequest(t))
	if err != nil {
		t.Fatalf("üretim kaydı kurulamadı: %v", err)
	}
	if len(p.Components) != 2 {
		t.Fatalf("%d dondurulmuş bileşen, 2 bekleniyordu", len(p.Components))
	}
	if p.Components[0].TotalQuantity.String() != "419.4" {
		t.Errorf("tüketim %s, 419.4 bekleniyordu", p.Components[0].TotalQuantity.String())
	}
	if p.Components[0].UnitName != "kg" {
		t.Errorf("birim adı %q, kg bekleniyordu", p.Components[0].UnitName)
	}
}

func TestProductionRecordRequiresComponents(t *testing.T) {
	r := productionRequest(t)
	r.Recipe = nil
	expectCode(t, productionError(domain.NewProductionRecord(r)), "catalog.no_recipe",
		"reçetesi olmayan kalem için üretim")

	r = productionRequest(t)
	r.Produced = 0
	expectCode(t, productionError(domain.NewProductionRecord(r)), "catalog.produced_quantity_zero",
		"sıfır üretim")
}

// ÜRETİM YALNIZ ÜRETİLEN KALEMİN GİRİŞİNİ YAZIYOR.
//
// Bileşenlerin stoğu üretimde değil SİPARİŞ GELDİĞİNDE düşüyor: üretim
// her zaman olmuyor, mal çoğu zaman sipariş geldikçe hazırlanıyor.
// İkisinde birden düşürülse aynı tüketim iki kez sayılırdı.
//
// Tüketim bilgisi kaybolmuyor: kaydın dondurulmuş kopyasında duruyor ve
// üretim raporunda TEMSİLÎ olarak gösteriliyor.
func TestProductionRecordWritesOnlyOutput(t *testing.T) {
	p, _ := domain.NewProductionRecord(productionRequest(t))
	movements := p.Movements()
	if len(movements) != 1 {
		t.Fatalf("%d hareket, 1 bekleniyordu (yalnız üretim girişi)", len(movements))
	}
	if movements[0].Kind != domain.KindProductionOutput ||
		movements[0].Quantity.String() != "18000" {
		t.Errorf("üretim girişi yanlış: %q %s", movements[0].Kind,
			movements[0].Quantity.String())
	}
	if err := movements[0].Validate(); err != nil {
		t.Errorf("üretim hareketi doğrulamadan geçmedi: %v", err)
	}

	// Dondurulmuş kopya YERİNDE: hareket yazılmaması bilginin
	// kaybolması demek değil.
	if len(p.Components) == 0 {
		t.Error("dondurulmuş reçete kopyası boş")
	}
}

// Üretim hareketleri İKİ SAHİP taşıyor: fiş ve üretim kaydı. Fişe bağlı
// olmaları ters fişin hepsini bir kerede geri almasını sağlıyor.
func TestProductionMovementsAlsoBelongToDocument(t *testing.T) {
	r := productionRequest(t)
	r.DocumentID = "fis-1"
	p, _ := domain.NewProductionRecord(r)
	for _, h := range p.Movements() {
		if h.DocumentID != "fis-1" {
			t.Errorf("hareket fişe bağlanmadı: %+v", h)
		}
		if h.ProductionRecordID != p.ID {
			t.Errorf("hareket üretim kaydına bağlanmadı: %+v", h)
		}
	}
}

// Ters fiş ÇIKIŞ fişini de gerçekten geri alıyor.
//
// Önce almıyordu: Reverse satırı -15'ten +15'e çeviriyor, sonra Movements
// "çıkış fişi eksi taşır" kuralını yeniden uygulayıp onu tekrar -15 yapıyordu.
// İki fişin toplamı sıfır değil -30 çıkıyordu ve bakiye daha da bozuluyordu.
func TestReversalUndoesIssueDocument(t *testing.T) {
	row := domain.DocumentLine{
		ItemID: "iplik", Quantity: mustQuantity(t, "15"),
		Reason: domain.ReasonInternalUse,
	}
	d, err := domain.NewStockDocument(
		documentRequest(string(domain.DocumentIssue), row))
	if err != nil {
		t.Fatalf("çıkış fişi kurulamadı: %v", err)
	}
	issues := d.Movements()
	if issues[0].Quantity.String() != "-15" {
		t.Fatalf("çıkış hareketi %s, -15 bekleniyordu", issues[0].Quantity.String())
	}

	// Depodan okunan fişin satırları HAREKETLERDEN geliyor: eksi işaretli.
	parsed := domain.StockDocument{
		ID: d.ID, SellerID: d.SellerID, Kind: d.Kind, Date: d.Date,
		Lines: []domain.DocumentLine{{
			ItemID: "iplik", Quantity: issues[0].Quantity,
			MovementKind: domain.KindIssue,
		}},
	}
	reversal, err := parsed.Reverse("fis-2")
	if err != nil {
		t.Fatalf("ters fiş kurulamadı: %v", err)
	}
	reverseMovements := reversal.Movements()
	if reverseMovements[0].Quantity.String() != "15" {
		t.Errorf("ters hareket %s, 15 bekleniyordu", reverseMovements[0].Quantity.String())
	}

	total := domain.OnHand(append(issues, reverseMovements...))
	if !total.IsZero() {
		t.Errorf("fiş + ters fiş toplamı %s, sıfır bekleniyordu", total.String())
	}
}

// Üretim satırının hareketlerini FİŞ yazmıyor; üretim kaydı yazıyor. Fiş de
// yazsa üretilen kalemin girişi defterde iki kere görünürdü.
func TestDocumentSkipsProductionLine(t *testing.T) {
	bag := domain.DocumentLine{
		ItemID: "poset", Quantity: mustQuantity(t, "18000"), Produced: true,
	}
	reel := domain.DocumentLine{ItemID: "bobin", Quantity: mustQuantity(t, "500")}
	d, err := domain.NewStockDocument(
		documentRequest(string(domain.DocumentGoodsReceipt), bag, reel))
	if err != nil {
		t.Fatalf("fiş kurulamadı: %v", err)
	}
	movements := d.Movements()
	if len(movements) != 1 {
		t.Fatalf("%d hareket, 1 bekleniyordu (üretim satırı atlanmalı)", len(movements))
	}
	if movements[0].ItemID != "bobin" {
		t.Errorf("fişin yazdığı satır %q, bobin bekleniyordu", movements[0].ItemID)
	}
}

// Bütün satırları üretim olan fişin tedarikçisi yok: kimseden mal alınmamış,
// dükkânda üretilmiş. Koşulsuz zorunlu tutulsa kullanıcı uydurma bir
// tedarikçi seçmek zorunda kalırdı.
func TestProductionDocumentNeedsNoSupplier(t *testing.T) {
	bag := domain.DocumentLine{
		ItemID: "poset", Quantity: mustQuantity(t, "18000"), Produced: true,
	}
	r := documentRequest(string(domain.DocumentGoodsReceipt), bag)
	r.SupplierID = ""
	if _, err := domain.NewStockDocument(r); err != nil {
		t.Errorf("üretim fişi tedarikçisiz kabul edilmedi: %v", err)
	}

	// Bir tek satın alınan satır varsa tedarikçi yine zorunlu.
	reel := domain.DocumentLine{ItemID: "bobin", Quantity: mustQuantity(t, "500")}
	r = documentRequest(string(domain.DocumentGoodsReceipt), bag, reel)
	r.SupplierID = ""
	expectCode(t, documentError(domain.NewStockDocument(r)), "catalog.supplier_required",
		"satın alınan satırı olan üretim fişi")
}

// Eldeki yetmese de kayıt yazılıyor; eksiklik kaydetmeden önce gösteriliyor.
func TestProductionReportsShortfalls(t *testing.T) {
	p, _ := domain.NewProductionRecord(productionRequest(t))
	shortfalls := p.ShortfallFor(map[string]domain.Quantity{
		"bobin":  mustQuantity(t, "400"),   // 419,4 gerekiyor -> -19,4
		"etiket": mustQuantity(t, "20000"), // 18.000 gerekiyor -> yeter
	})
	if len(shortfalls) != 1 {
		t.Fatalf("%d eksik bileşen, 1 bekleniyordu: %v", len(shortfalls), shortfalls)
	}
	if shortfalls["bobin"].String() != "-19.4" {
		t.Errorf("bobin eksiği %s, -19.4 bekleniyordu", shortfalls["bobin"].String())
	}
}

// ── yardımcılar ───────────────────────────────────────────────────────────

func documentError(_ *domain.StockDocument, err error) error      { return err }
func productionError(_ *domain.ProductionRecord, err error) error { return err }

func contains(s, substring string) bool {
	return len(substring) == 0 || len(s) >= len(substring) && indexOf(s, substring) >= 0
}

func indexOf(s, substring string) int {
	for i := 0; i+len(substring) <= len(s); i++ {
		if s[i:i+len(substring)] == substring {
			return i
		}
	}
	return -1
}

// ── Ambalaj çarpanı ────────────────────────────────────────────────────────

func TestPackFieldsAllOrNothing(t *testing.T) {
	base := func() domain.StockMovement {
		return domain.StockMovement{
			SellerID: "s1", DocumentID: "d1", ItemID: "i1",
			Kind: domain.KindGoodsReceipt, Quantity: 100 * 1_000_000,
		}
	}

	states := []struct {
		name    string
		mutate  func(*domain.StockMovement)
		wantErr bool
	}{
		{"ambalaj yok", func(m *domain.StockMovement) {}, false},
		{"üçü de dolu", func(m *domain.StockMovement) {
			m.PackName = "Top"
			m.PackQuantity = 1 * 1_000_000
			m.PackSize = 100 * 1_000_000
		}, false},
		{"yalnız ad", func(m *domain.StockMovement) {
			m.PackName = "Top"
		}, true},
		{"ad yok sayı var", func(m *domain.StockMovement) {
			m.PackQuantity = 1 * 1_000_000
			m.PackSize = 100 * 1_000_000
		}, true},
		{"içindeki yok", func(m *domain.StockMovement) {
			m.PackName = "Top"
			m.PackQuantity = 1 * 1_000_000
		}, true},
	}

	for _, d := range states {
		t.Run(d.name, func(t *testing.T) {
			m := base()
			d.mutate(&m)
			err := m.Validate()
			if d.wantErr && err == nil {
				t.Fatal("hata bekleniyordu, gelmedi")
			}
			if !d.wantErr && err != nil {
				t.Fatalf("hata beklenmiyordu: %v", err)
			}
		})
	}
}

func TestPackMultiplicationMustMatchQuantity(t *testing.T) {
	m := domain.StockMovement{
		SellerID: "s1", DocumentID: "d1", ItemID: "i1",
		Kind: domain.KindGoodsReceipt,
		// 1 × 100 = 100 olmalı; 90 yazılmış.
		Quantity:     90 * 1_000_000,
		PackName:     "Top",
		PackQuantity: 1 * 1_000_000,
		PackSize:     100 * 1_000_000,
	}
	if err := m.Validate(); err == nil {
		t.Fatal("çarpım tutmayan hareket kabul edildi")
	}
}

func TestPackOnlyOnIncomingMovement(t *testing.T) {
	m := domain.StockMovement{
		SellerID: "s1", DocumentID: "d1", ItemID: "i1",
		Kind:         domain.KindScrap,
		Quantity:     -100 * 1_000_000,
		PackName:     "Top",
		PackQuantity: 1 * 1_000_000,
		PackSize:     100 * 1_000_000,
	}
	if err := m.Validate(); err == nil {
		t.Fatal("fire hareketinde ambalaj kabul edildi")
	}
}

// TestReversalCarriesNoPack, ters fişin satırlarında ambalaj olmadığını
// sınar.
//
// Taşısaydı çarpım kuralı bozulurdu: -100 != 1 × 100. Ayrıca "eksi 1 top"
// diye bir şey yok; geri alınan şey miktar, alışın ambalajı değil.
func TestReversalCarriesNoPack(t *testing.T) {
	document, err := domain.NewStockDocument(domain.NewStockDocumentRequest{
		ID: "d1", SellerID: "s1", Kind: "goods_receipt",
		Date: "2026-12-07", SupplierID: "t1",
		Lines: []domain.DocumentLine{{
			ItemID: "i1", Quantity: 100 * 1_000_000,
			PackName: "Top", PackQuantity: 1 * 1_000_000,
			PackSize: 100 * 1_000_000,
		}},
	})
	if err != nil {
		t.Fatalf("fiş kurulamadı: %v", err)
	}

	reversal, err := document.Reverse("d2")
	if err != nil {
		t.Fatalf("ters fiş üretilemedi: %v", err)
	}
	if reversal.Lines[0].PackName != "" {
		t.Fatalf("ters fiş ambalaj taşıdı: %q", reversal.Lines[0].PackName)
	}

	// Asıl fişin satırı yerinde duruyor: "bu 100 adet kaç toptu" sorusu
	// hâlâ cevaplı.
	if document.Lines[0].PackName != "Top" {
		t.Fatal("asıl fişin ambalajı silindi")
	}

	// İki fişin hareketleri toplamı sıfır.
	total := domain.Quantity(0)
	for _, m := range append(document.Movements(), reversal.Movements()...) {
		total = total.Add(m.Quantity)
	}
	if !total.IsZero() {
		t.Fatalf("toplam %s, sıfır bekleniyordu", total.String())
	}
}

func TestPackRejectedOnIssueDocument(t *testing.T) {
	_, err := domain.NewStockDocument(domain.NewStockDocumentRequest{
		ID: "d1", SellerID: "s1", Kind: "issue", Date: "2026-12-07",
		Lines: []domain.DocumentLine{{
			ItemID: "i1", Quantity: 100 * 1_000_000,
			Reason:   domain.ReasonInternalUse,
			PackName: "Top", PackQuantity: 1 * 1_000_000,
			PackSize: 100 * 1_000_000,
		}},
	})
	if err == nil {
		t.Fatal("çıkış fişinde ambalaj kabul edildi")
	}
}

func TestPackPriceIsDivided(t *testing.T) {
	// 180 TL / 100 yaprak = 1,80
	m, err := domain.DivideMoney("180", 100*1_000_000)
	if err != nil {
		t.Fatalf("bölme hata verdi: %v", err)
	}
	// String nokta ile biçimlendiriyor ve sondaki sıfırı atıyor.
	if m.String() != "1.8" {
		t.Fatalf("birim fiyat %q, 1.8 bekleniyordu", m.String())
	}

	// Tam bölünmeyen durum: 180 / 7 = 25,714285... -> 25.7143 (10⁻⁴).
	unitPrice, err := domain.DivideMoney("180", 7*1_000_000)
	if err != nil {
		t.Fatalf("bölme hata verdi: %v", err)
	}
	if unitPrice.String() != "25.7143" {
		t.Fatalf("birim fiyat %q, 25.7143 bekleniyordu", unitPrice.String())
	}

	// Sıfır ambalaj boyu reddediliyor.
	if _, err := domain.DivideMoney("180", 0); err == nil {
		t.Fatal("sıfıra bölme kabul edildi")
	}
}

// ── Özellik değer türü ────────────────────────────────────────────────────

// Tür iki değer alıyor. Boş gelen tür METİN sayılıyor: tür kolonu sonradan
// eklendi ve eski kayıtların hepsi metin.
func TestAttributeValueTypeHasTwoValues(t *testing.T) {
	for _, s := range []string{"text", "TEXT", " text ", ""} {
		kind, err := domain.ParseAttributeValueType(s)
		if err != nil {
			t.Fatalf("%q reddedildi: %v", s, err)
		}
		if kind != domain.AttributeText {
			t.Errorf("%q -> %q, metin bekleniyordu", s, kind)
		}
	}

	kind, err := domain.ParseAttributeValueType("number")
	if err != nil {
		t.Fatalf("sayı türü reddedildi: %v", err)
	}
	if kind != domain.AttributeNumber {
		t.Errorf("tür %q, sayı bekleniyordu", kind)
	}

	_, err = domain.ParseAttributeValueType("tarih")
	expectCode(t, err, "catalog.attribute_value_type_invalid", "tanınmayan tür")
}

// Sayı türündeki değer kayda GİRERKEN çözülüyor. Çözülemiyorsa özellik hiç
// oluşmuyor — bozuk sayının ilk fark edildiği yer toplam satırı olmamalı.
func TestNumberAttributeResolvedOnCreate(t *testing.T) {
	a, err := domain.NewTypedAttribute("A4 Adedi", "100", domain.AttributeNumber)
	if err != nil {
		t.Fatalf("geçerli sayı özelliği reddedildi: %v", err)
	}
	if a.ValueType != domain.AttributeNumber {
		t.Errorf("tür %q, sayı bekleniyordu", a.ValueType)
	}
	if a.Number != mustQuantity(t, "100") {
		t.Errorf("sayı %v, 100 bekleniyordu", a.Number)
	}
	// Gösterilen metin yerinde duruyor.
	if a.Value != "100" {
		t.Errorf("değer %q, \"100\" bekleniyordu", a.Value)
	}

	// Virgüllü de çözülüyor: kullanıcı Türkçe klavyede virgül yazıyor.
	a, err = domain.NewTypedAttribute("Gramaj", "21,5", domain.AttributeNumber)
	if err != nil {
		t.Fatalf("virgüllü sayı reddedildi: %v", err)
	}
	if a.Number != mustQuantity(t, "21.5") {
		t.Errorf("sayı %v, 21.5 bekleniyordu", a.Number)
	}
}

func TestNumberAttributeRejectsNonNumber(t *testing.T) {
	_, err := domain.NewTypedAttribute("A4 Adedi", "yüz", domain.AttributeNumber)
	expectCode(t, err, "catalog.attribute_number_invalid", "sayı olmayan değer")

	// Sayı türünde BOŞ değer de reddediliyor: "sıfır tane" ile "bilmiyorum"
	// aynı şey değil.
	_, err = domain.NewTypedAttribute("A4 Adedi", "", domain.AttributeNumber)
	expectCode(t, err, "catalog.attribute_number_invalid", "boş sayı değeri")

	// Metin türünde aynı değerler geçerli.
	if _, err := domain.NewTypedAttribute("Renk", "beyaz", domain.AttributeText); err != nil {
		t.Errorf("metin değeri reddedildi: %v", err)
	}
	if _, err := domain.NewTypedAttribute("Renk", "", domain.AttributeText); err != nil {
		t.Errorf("boş metin değeri reddedildi: %v", err)
	}
}

// Küme dışarıdan hazır gelebiliyor (depo katmanı, eski kayıt). O yol
// NewTypedAttribute'tan geçmediği için sınama kümede de duruyor.
func TestAttributeSetCatchesBadNumber(t *testing.T) {
	err := domain.ValidateAttributeSet([]domain.Attribute{
		{Key: "Renk", Value: "beyaz", ValueType: domain.AttributeText},
		{Key: "A4 Adedi", Value: "yüz", ValueType: domain.AttributeNumber},
	})
	expectCode(t, err, "catalog.attribute_number_invalid", "kümedeki bozuk sayı")

	if err := domain.ValidateAttributeSet([]domain.Attribute{
		{Key: "Renk", Value: "beyaz", ValueType: domain.AttributeText},
		{Key: "A4 Adedi", Value: "100", ValueType: domain.AttributeNumber},
	}); err != nil {
		t.Errorf("geçerli küme reddedildi: %v", err)
	}
}

// ── Otomatik stok kodu ────────────────────────────────────────────────────

// Sabit hane sayısı metin sıralamasını doğru tutuyor: dolgusuz yazılsaydı
// "AK-10" ile "AK-9" yanlış sıralanırdı.
func TestFormatAutoStockCodePadsNumber(t *testing.T) {
	for _, d := range []struct {
		sequence int64
		code     string
	}{
		{1, "AK-000001"},
		{42, "AK-000042"},
		{4821, "AK-004821"},
		{999999, "AK-999999"},
	} {
		if got := domain.FormatAutoStockCode(d.sequence); got != d.code {
			t.Errorf("%d -> %q, %q bekleniyordu", d.sequence, got, d.code)
		}
	}
}

// Elle yazılmış kodlar sayaca girmemek zorunda: "AK-ZZZ" gibi bir kod
// sonraki numarayı bozardı.
func TestParseAutoStockCodeSkipsManualCodes(t *testing.T) {
	sequence, ok := domain.ParseAutoStockCode("AK-004821")
	if !ok || sequence != 4821 {
		t.Errorf("AK-004821 -> (%d, %v), (4821, true) bekleniyordu", sequence, ok)
	}

	// Küçük harf ve boşluk tolere ediliyor.
	if sequence, ok := domain.ParseAutoStockCode("  ak-000001 "); !ok || sequence != 1 {
		t.Errorf("ak-000001 -> (%d, %v), (1, true) bekleniyordu", sequence, ok)
	}

	for _, code := range []string{
		"STK-A4-80",   // elle yazılmış
		"AK-ZZZZZZ",   // sayı değil
		"AK-123",      // hane sayısı tutmuyor
		"AK-00000001", // hane sayısı tutmuyor
		"AK-000000",   // sıfır sıra yok
		"",
	} {
		if _, ok := domain.ParseAutoStockCode(code); ok {
			t.Errorf("%q üretilmiş kod sayıldı", code)
		}
	}
}

// ── Hareketin dondurduğu alanlar ──────────────────────────────────────────

// Dondurulan alanlar hareketin üstünde duruyor: kalem sonradan değişse bile
// o günkü değer okunabilmek zorunda.
func TestMovementFrozenFieldsIndependentOfItem(t *testing.T) {
	item, err := domain.NewItem(domain.NewItemRequest{
		ID: "kalem-1", SellerID: sellerID, Name: "A4 Kağıt", StockCode: "A4-1",
		UnitID: "birim-1", Type: "production_component",
		SupplierBarcode: "869-ESKI", BrandID: "marka-eski",
	})
	if err != nil {
		t.Fatalf("kalem kurulamadı: %v", err)
	}

	vat := mustQuantity(t, "20")
	movement := domain.StockMovement{
		ID: "hareket-1", SellerID: sellerID, DocumentID: "fis-1",
		ItemID: item.ID, Kind: domain.KindGoodsReceipt,
		Quantity:        mustQuantity(t, "100"),
		SupplierBrand:   "Navigator",
		SupplierBarcode: "869-ESKI",
		PurchaseURL:     "https://eski",
		Description:     "ilk parti",
		VATRate:         &vat,
	}
	if err := movement.Validate(); err != nil {
		t.Fatalf("hareket reddedildi: %v", err)
	}

	// Kalem değişiyor; hareket değişmiyor.
	item.SupplierBarcode = "869-YENI"
	item.BrandID = "marka-yeni"
	item.PurchaseURL = "https://yeni"

	if movement.SupplierBarcode != "869-ESKI" {
		t.Errorf("tedarikçi barkodu %q, 869-ESKI bekleniyordu",
			movement.SupplierBarcode)
	}
	if movement.SupplierBrand != "Navigator" {
		t.Errorf("marka %q, Navigator bekleniyordu", movement.SupplierBrand)
	}
	if movement.PurchaseURL != "https://eski" {
		t.Errorf("satın alma linki %q, https://eski bekleniyordu",
			movement.PurchaseURL)
	}
	if movement.VATRate == nil || movement.VATRate.String() != "20" {
		t.Error("KDV oranı hareketin üstünde kalmadı")
	}
}

// Bir satır ya ters ya düzeltme olabiliyor; ikisi birden olamıyor.
func TestMovementCarriesSingleRole(t *testing.T) {
	m := domain.StockMovement{
		SellerID: sellerID, DocumentID: "fis-1", ItemID: "bobin",
		Kind: domain.KindCountAdjustment, Quantity: mustQuantity(t, "5"),
		ReversesMovementID: "hareket-1",
		CorrectsMovementID: "hareket-1",
	}
	expectCode(t, m.Validate(), "catalog.movement_single_role",
		"hem ters hem düzeltme")
}

// Düzeltme satırı geri alınırsa ters satır düzeltme bağını TAŞIMIYOR:
// taşırsa aynı satır iki rol birden üstlenir.
func TestCorrectionLineCanBeReversed(t *testing.T) {
	correction := domain.StockMovement{
		ID: "hareket-3", SellerID: sellerID, DocumentID: "fis-1", ItemID: "bobin",
		Kind: domain.KindGoodsReceipt, Quantity: mustQuantity(t, "10"),
		CorrectsMovementID: "hareket-1",
	}
	reversal, err := correction.Reverse("hareket-4")
	if err != nil {
		t.Fatalf("düzeltme satırı geri alınamadı: %v", err)
	}
	if reversal.CorrectsMovementID != "" {
		t.Error("ters satır düzeltme bağını taşıyor")
	}
	if err := reversal.Validate(); err != nil {
		t.Errorf("ters satır geçersiz: %v", err)
	}
}

// ── Düzeltme ──────────────────────────────────────────────────────────────

// Düzeltme ÜÇ satır üretiyor ve net etki yalnız yeni miktar kadar.
func TestCorrectProducesThreeLinesWithNewQuantityNet(t *testing.T) {
	primary := domain.StockMovement{
		ID: "hareket-1", SellerID: sellerID, DocumentID: "fis-1", ItemID: "bobin",
		Kind: domain.KindGoodsReceipt, Quantity: mustQuantity(t, "100"),
		SupplierBrand: "Navigator", SupplierBarcode: "869-ESKI",
	}

	reversal, updated, err := primary.Correct("hareket-2", "hareket-3",
		domain.CorrectionRequest{
			Quantity:      mustQuantity(t, "10"),
			SupplierBrand: "Lutex",
		})
	if err != nil {
		t.Fatalf("düzeltme üretilemedi: %v", err)
	}

	if reversal.Quantity.String() != "-100" {
		t.Errorf("ters hareket %s, -100 bekleniyordu", reversal.Quantity.String())
	}
	if reversal.ReversesMovementID != primary.ID {
		t.Error("ters hareket asıl harekete bağlı değil")
	}
	if updated.Quantity.String() != "10" {
		t.Errorf("yeni hareket %s, 10 bekleniyordu", updated.Quantity.String())
	}
	if updated.CorrectsMovementID != primary.ID {
		t.Error("yeni hareket düzeltme bağını taşımıyor")
	}
	if updated.ReversesMovementID != "" {
		t.Error("yeni hareket ters hareket gibi işaretlenmiş")
	}

	// Net etki: üç satırın toplamı yalnız yeni miktar kadar.
	net := domain.OnHand([]domain.StockMovement{primary, *reversal, *updated})
	if net.String() != "10" {
		t.Errorf("net etki %s, 10 bekleniyordu", net.String())
	}

	// Düzeltilmiş alan yeni satırda, eski değer asıl satırda duruyor.
	if updated.SupplierBrand != "Lutex" {
		t.Errorf("yeni satırın markası %q, Lutex bekleniyordu",
			updated.SupplierBrand)
	}
	if primary.SupplierBrand != "Navigator" {
		t.Error("asıl satırın markası değişti")
	}
	// Düzeltmede verilmeyen alan asıl satırdan devralınıyor.
	if updated.SupplierBarcode != "" {
		t.Errorf("verilmeyen alan %q taşındı, boş bekleniyordu",
			updated.SupplierBarcode)
	}
}

// Ters hareketin kendisi düzeltilemiyor.
func TestReversalCannotBeCorrected(t *testing.T) {
	reversal := domain.StockMovement{
		ID: "hareket-2", SellerID: sellerID, DocumentID: "fis-1", ItemID: "bobin",
		Kind: domain.KindReversal, Quantity: mustQuantity(t, "-100"),
		ReversesMovementID: "hareket-1",
	}
	_, _, err := reversal.Correct("hareket-3", "hareket-4",
		domain.CorrectionRequest{Quantity: mustQuantity(t, "10")})
	expectCode(t, err, "catalog.already_reversed", "ters hareketi düzeltme")
}

// Düzeltme geçersiz bir miktarla istenirse HİÇBİR satır üretilmiyor: yarım
// düzeltme defteri bozuk bırakır.
func TestInvalidCorrectionProducesNoLines(t *testing.T) {
	primary := domain.StockMovement{
		ID: "hareket-1", SellerID: sellerID, DocumentID: "fis-1", ItemID: "bobin",
		Kind: domain.KindGoodsReceipt, Quantity: mustQuantity(t, "100"),
	}
	reversal, updated, err := primary.Correct("hareket-2", "hareket-3",
		domain.CorrectionRequest{Quantity: domain.Quantity(0)})
	expectCode(t, err, "catalog.movement_zero", "sıfır miktarlı düzeltme")
	if reversal != nil || updated != nil {
		t.Error("geçersiz düzeltme satır üretti")
	}
}

// ── Ürün ve ürün kategorisi (ADR-0043) ────────────────────────────────────

func productRequest() domain.NewProductRequest {
	q, _ := domain.ParseQuantity("1")
	return withRequiredProductFields(domain.NewProductRequest{
		ID: "urun-1", SellerID: sellerID,
		Title: "Sleepy Islak Mendil 30'lu Bahar Kokulu",
		Variants: []domain.ProductVariant{{
			ID: "varyant-1", SellerID: sellerID, Position: 1,
			Items: []domain.ProductItemLink{
				{ID: "bag-1", ItemID: "kalem-1", Quantity: q},
			},
		}},
	})
}

// withRequiredProductFields, ürünün ZORUNLU alanlarını doldurur.
//
// Beş alan zorunlu: sahip, açıklama, marka, kategori ve en az bir görsel;
// ayrıca en az bir varyant. Testlerin çoğu bunları sınamıyor, o yüzden
// burada bir kez dolduruluyor. Zorunluluğu sınayan testler alanı bilerek
// boş bırakıp doğrudan NewProduct çağırıyor.
func withRequiredProductFields(r domain.NewProductRequest) domain.NewProductRequest {
	if r.OwnerPartnerID == "" {
		r.OwnerPartnerID = sellerID
	}
	if r.Description == "" {
		r.Description = "Deneme açıklaması"
	}
	if r.BrandID == "" {
		r.BrandID = "marka-1"
	}
	if r.CategoryID == "" && r.SourceCategoryExternalID == "" {
		r.CategoryID = "kategori-1"
	}
	if len(r.Variants) == 0 {
		q, _ := domain.ParseQuantity("1")
		r.Variants = []domain.ProductVariant{{
			ID: "varyant-1", SellerID: r.SellerID, Position: 1,
			// KALEM BAĞI VARYANTTA ZORUNLU (ADR-0049 §1): bağsız
			// varyantın stoğu okunamıyor.
			Items: []domain.ProductItemLink{
				{ID: "bag-1", ItemID: "kalem-1", Quantity: q},
			},
		}}
	}
	if len(r.Images) == 0 {
		r.Images = []domain.ProductImage{{
			ID: "gorsel-1", SellerID: r.SellerID, Position: 1,
			Source: domain.ImageFromURL, OriginalURL: "https://a/b.jpg",
		}}
	}
	return r
}

func TestNewProductSetsFields(t *testing.T) {
	p, err := domain.NewProduct(productRequest())
	if err != nil {
		t.Fatalf("ürün kurulamadı: %v", err)
	}
	if p.Title != "Sleepy Islak Mendil 30'lu Bahar Kokulu" {
		t.Errorf("başlık %q", p.Title)
	}
	links := p.ItemLinks()
	if len(links) != 1 || links[0].ItemID != "kalem-1" {
		t.Errorf("bağ yanlış: %+v", links)
	}
	if len(p.Variants[0].Items) != 1 {
		t.Errorf("bağ varyantta değil: %+v", p.Variants[0].Items)
	}
}

func TestNewProductRejectsMissingRequiredField(t *testing.T) {
	cases := []struct {
		scenario string
		code     string
		corrupt  func(*domain.NewProductRequest)
	}{
		{"başlık boş", "catalog.product_title_required",
			func(r *domain.NewProductRequest) { r.Title = "   " }},
		{"satıcı yok", "catalog.owner_required",
			func(r *domain.NewProductRequest) { r.SellerID = "" }},
		// KALEM BAĞI VARYANTTA (ADR-0049 §1): bozulan alan da orada.
		{"hiç kalem bağı yok", "catalog.product_item_required",
			func(r *domain.NewProductRequest) {
				r.Variants[0].Items = nil
			}},
		{"kalem kimliği boş", "catalog.product_item_required",
			func(r *domain.NewProductRequest) {
				r.Variants[0].Items[0].ItemID = ""
			}},
	}
	for _, tt := range cases {
		r := productRequest()
		tt.corrupt(&r)
		_, err := domain.NewProduct(r)
		expectCode(t, err, tt.code, tt.scenario)
	}
}

// Bağ miktarı sıfırdan büyük olmak zorunda: sıfır adet içeren ürün
// satılamaz ve stoğu da hesaplanamaz.
func TestProductItemQuantityMustBePositive(t *testing.T) {
	r := productRequest()
	r.Variants[0].Items[0].Quantity = 0
	_, err := domain.NewProduct(r)
	expectCode(t, err, "catalog.product_item_quantity_invalid", "sıfır miktar")
}

// Aynı kalem iki kez bağlanamıyor: "kaç tane" sorusunun iki cevabı olurdu.
func TestProductRejectsDuplicateItemLink(t *testing.T) {
	r := productRequest()
	q, _ := domain.ParseQuantity("2")
	r.Variants[0].Items = append(r.Variants[0].Items, domain.ProductItemLink{
		ID: "bag-2", ItemID: "kalem-1", Quantity: q,
	})
	_, err := domain.NewProduct(r)
	expectCode(t, err, "catalog.product_item_duplicate", "tekrarlı kalem")
}

// ÜRÜNÜN STOĞU EN KISITLI KALEMDEN GELİYOR.
//
// Ortalama ya da toplam almak yanlış olurdu: eksik kalan kalem ürünü
// durduruyor.
func TestVariantStockComesFromLimitingItem(t *testing.T) {
	one, _ := domain.ParseQuantity("1")
	two, _ := domain.ParseQuantity("2")
	v := domain.ProductVariant{
		ID: "v1", SellerID: sellerID, Position: 1,
		Items: []domain.ProductItemLink{
			{ID: "b1", ItemID: "mendil", Quantity: one},
			{ID: "b2", ItemID: "kutu", Quantity: two},
		},
	}

	ten, _ := domain.ParseQuantity("10")
	nine, _ := domain.ParseQuantity("9")
	balances := map[string]domain.Quantity{"mendil": ten, "kutu": nine}

	// 10 mendil tek başına 10 set yeter; 9 kutu ikişerli olduğu için 4 set.
	if got := v.StockFrom(balances).String(); got != "4" {
		t.Errorf("stok %q, 4 bekleniyordu", got)
	}
	if k := v.LimitingItem(balances); k != "kutu" {
		t.Errorf("kısıtlayan kalem %q, kutu bekleniyordu", k)
	}
}

// İKİ VARYANT İKİ AYRI KALEME BAĞLIYSA STOKLARI DA AYRI (ADR-0049 §1).
//
// Bağ ürün düzeyinde dururken ikisi de aynı sayıyı gösteriyordu: "38
// Numara Mavi" tükendiğinde "40 Numara Kırmızı" da tükenmiş görünüyordu.
func TestVariantsCarryTheirOwnStock(t *testing.T) {
	one, _ := domain.ParseQuantity("1")
	p, err := domain.NewProduct(withRequiredProductFields(
		domain.NewProductRequest{
			ID: "u1", SellerID: sellerID, Title: "Panduf",
			Variants: []domain.ProductVariant{
				{ID: "v1", SellerID: sellerID, Position: 1,
					Items: []domain.ProductItemLink{
						{ID: "b1", ItemID: "panduf-38", Quantity: one}}},
				{ID: "v2", SellerID: sellerID, Position: 2,
					Items: []domain.ProductItemLink{
						{ID: "b2", ItemID: "panduf-40", Quantity: one}}},
			},
		}))
	if err != nil {
		t.Fatalf("ürün kurulamadı: %v", err)
	}

	seven, _ := domain.ParseQuantity("7")
	zero, _ := domain.ParseQuantity("0")
	balances := map[string]domain.Quantity{
		"panduf-38": seven, "panduf-40": zero,
	}

	if got := p.Variants[0].StockFrom(balances).String(); got != "7" {
		t.Errorf("birinci varyantın stoğu %q, 7 bekleniyordu", got)
	}
	if got := p.Variants[1].StockFrom(balances).String(); got != "0" {
		t.Errorf("ikinci varyantın stoğu %q, 0 bekleniyordu", got)
	}
	// Ürün satırındaki tek sayı varyantların toplamı.
	if got := p.StockFrom(balances).String(); got != "7" {
		t.Errorf("ürün stoğu %q, 7 bekleniyordu", got)
	}
}

// ETİKET HİÇBİR PAZARYERİNE GİTMİYOR ama kayda giriyor (ADR-0049 §3).
func TestVariantKeepsLabel(t *testing.T) {
	one, _ := domain.ParseQuantity("1")
	v, err := domain.NewProductVariant(domain.NewVariantRequest{
		ID: "v1", SellerID: sellerID, Position: 1,
		Label: "  38 Numara / Mavi  ",
		Items: []domain.ProductItemLink{
			{ID: "b1", ItemID: "k", Quantity: one}},
	})
	if err != nil {
		t.Fatalf("varyant kurulamadı: %v", err)
	}
	if v.Label != "38 Numara / Mavi" {
		t.Errorf("etiket %q, kırpılmış hâli bekleniyordu", v.Label)
	}
}

// BAĞSIZ VARYANT KABUL EDİLMİYOR: stoğu okunamıyor (ADR-0049 §1).
func TestVariantRejectsMissingItemLink(t *testing.T) {
	_, err := domain.NewProductVariant(domain.NewVariantRequest{
		ID: "v1", SellerID: sellerID, Position: 1,
	})
	if err == nil {
		t.Fatal("bağsız varyant kabul edildi")
	}
}

// Bakiyesi bilinmeyen kalem sıfır sayılıyor: eksik veriyle yüksek stok
// göstermek, düşük göstermekten kötü.
func TestProductStockTreatsUnknownItemAsZero(t *testing.T) {
	one, _ := domain.ParseQuantity("1")
	v := domain.ProductVariant{ID: "v1", SellerID: sellerID, Position: 1,
		Items: []domain.ProductItemLink{
			{ID: "b1", ItemID: "yok", Quantity: one}}}
	if got := v.StockFrom(map[string]domain.Quantity{}).String(); got != "0" {
		t.Errorf("stok %q, 0 bekleniyordu", got)
	}
}

// Eksi bakiyeli kalemde ürün stoğu sıfır: eksi adet ürün diye bir şey yok.
func TestProductStockClampsNegativeToZero(t *testing.T) {
	one, _ := domain.ParseQuantity("1")
	negative, _ := domain.ParseQuantity("-5")
	v := domain.ProductVariant{ID: "v1", SellerID: sellerID, Position: 1,
		Items: []domain.ProductItemLink{
			{ID: "b1", ItemID: "k", Quantity: one}}}
	balances := map[string]domain.Quantity{"k": negative}
	if got := v.StockFrom(balances).String(); got != "0" {
		t.Errorf("stok %q, 0 bekleniyordu", got)
	}
}

func TestNewProductCategorySetsFields(t *testing.T) {
	c, err := domain.NewProductCategory(domain.NewProductCategoryRequest{
		ID: "kat-1", SellerID: sellerID, Name: "  Bebek Bakım  ",
	})
	if err != nil {
		t.Fatalf("kategori kurulamadı: %v", err)
	}
	if c.Name != "Bebek Bakım" {
		t.Errorf("ad %q, kırpılmış hâli bekleniyordu", c.Name)
	}
	if c.ParentID != "" {
		t.Errorf("üst kategori %q, kök bekleniyordu", c.ParentID)
	}
}

func TestNewProductCategoryRejectsMissingField(t *testing.T) {
	cases := []struct {
		scenario string
		code     string
		corrupt  func(*domain.NewProductCategoryRequest)
	}{
		{"ad boş", "catalog.product_category_name_required",
			func(r *domain.NewProductCategoryRequest) { r.Name = " " }},
		{"satıcı yok", "catalog.owner_required",
			func(r *domain.NewProductCategoryRequest) { r.SellerID = "" }},
	}
	for _, tt := range cases {
		r := domain.NewProductCategoryRequest{
			ID: "kat-1", SellerID: sellerID, Name: "Bebek Bakım",
		}
		tt.corrupt(&r)
		_, err := domain.NewProductCategory(r)
		expectCode(t, err, tt.code, tt.scenario)
	}
}

// Kategori kendi üstü olamıyor. Dolaylı döngü domain'de tutulamıyor —
// alt ağacı bilmek gerekiyor ve o bilgi depoda.
func TestProductCategoryCannotBeItsOwnParent(t *testing.T) {
	_, err := domain.NewProductCategory(domain.NewProductCategoryRequest{
		ID: "kat-1", SellerID: sellerID, Name: "Bebek Bakım", ParentID: "kat-1",
	})
	expectCode(t, err, "catalog.product_category_cycle", "kendi üstü")

	c, _ := domain.NewProductCategory(domain.NewProductCategoryRequest{
		ID: "kat-1", SellerID: sellerID, Name: "Bebek Bakım",
	})
	expectCode(t, c.Reparent("kat-1"), "catalog.product_category_cycle",
		"taşırken kendi üstü")
}

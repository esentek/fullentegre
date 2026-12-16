// ROL:     INBOUND PORT
//          Command handler'larının testi. Her senaryo bir spec
//          gereksinimine karşılık geliyor; veritabanı kullanılmıyor.
// KALIP:   -

package command_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/application/command"
	"fullentegre/modules/catalog/internal/domain"
	"fullentegre/pkg/apperr"
)

// mustQuantity, metni Quantity yapiyor.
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
		t.Fatalf("%s: hata beklenirken istek kabul edildi", scenario)
	}
	if got := apperr.CodeOf(err); got != code {
		t.Errorf("%s: hata kodu %q, %q bekleniyordu (mesaj: %s)",
			scenario, got, code, apperr.MessageOf(err))
	}
}

func item(t *testing.T, id, name, code, unitID string) *domain.Item {
	t.Helper()
	it, err := domain.NewItem(domain.NewItemRequest{
		ID: id, SellerID: sellerID, Name: name, StockCode: code,
		UnitID: unitID, Type: string(domain.TypeProductionComponent),
	})
	if err != nil {
		t.Fatalf("test kalemi kurulamadı: %v", err)
	}
	return it
}

// ── 4.3 Kalem ekle ────────────────────────────────────────────────────────

// Başlangıç miktarı verilen çağrı kalem VE bir açılış hareketi üretiyor.
func TestCreateItemWritesOpeningMovement(t *testing.T) {
	repo := newFakeItemRepo()
	h := command.NewCreateItemHandler(repo, newFakeUnitRepo(), &counterIDGenerator{})

	resp, err := h.Handle(context.Background(), &command.CreateItemRequest{
		SellerID: sellerID, Name: "Şeffaf bobin", StockCode: "BOB-030",
		UnitID: unitKg, ItemType: string(domain.TypeProductionComponent),
		OpeningQuantity: "138,4", OpeningUnitPrice: "42,50", OpeningDate: "2026-12-06",
	})
	if err != nil {
		t.Fatalf("kalem açılamadı: %v", err)
	}
	if repo.openingWritten == nil {
		t.Fatal("açılış hareketi yazılmadı")
	}
	if repo.openingWritten.Kind != domain.KindOpening {
		t.Errorf("hareket türü %q, opening bekleniyordu", repo.openingWritten.Kind)
	}
	if repo.openingWritten.Quantity.String() != "138.4" {
		t.Errorf("açılış miktarı %s, 138.4 bekleniyordu", repo.openingWritten.Quantity.String())
	}
	if repo.openingWritten.UnitPrice == nil || repo.openingWritten.UnitPrice.String() != "42.5" {
		t.Error("birim maliyet açılış hareketine yazılmadı")
	}
	// Açılış da bir fişin satırı: tek başına duran hareket yok.
	if repo.openingDocument == nil {
		t.Error("açılış fişi yazılmadı")
	}
	if resp.Balance != "138.4" {
		t.Errorf("bakiye %s, 138.4 bekleniyordu", resp.Balance)
	}
}

// Başlangıç miktarı verilmeyen çağrı hiç hareket üretmiyor.
func TestCreateItemWithoutQuantityWritesNoMovement(t *testing.T) {
	repo := newFakeItemRepo()
	h := command.NewCreateItemHandler(repo, newFakeUnitRepo(), &counterIDGenerator{})

	resp, err := h.Handle(context.Background(), &command.CreateItemRequest{
		SellerID: sellerID, Name: "Kesme bıçağı", StockCode: "BIC-1",
		UnitID: unitPiece, ItemType: string(domain.TypeOperatingSupply),
	})
	if err != nil {
		t.Fatalf("kalem açılamadı: %v", err)
	}
	if repo.openingWritten != nil {
		t.Error("miktar verilmedi ama hareket yazıldı")
	}
	if resp.Balance != "0" {
		t.Errorf("bakiye %s, 0 bekleniyordu", resp.Balance)
	}
}

// Kullanılan stok kodu reddediliyor ve hangi kalemde durduğu söyleniyor.
func TestCreateItemRejectsStockCodeInUse(t *testing.T) {
	existing := item(t, "kalem-1", "Şeffaf poşet", "PST-3040", unitPiece)
	h := command.NewCreateItemHandler(newFakeItemRepo(existing), newFakeUnitRepo(), &counterIDGenerator{})

	_, err := h.Handle(context.Background(), &command.CreateItemRequest{
		SellerID: sellerID, Name: "Başka", StockCode: "pst-3040",
		UnitID: unitPiece, ItemType: string(domain.TypeProductionComponent),
	})
	expectCode(t, err, "catalog.stock_code_in_use", "kullanılan stok kodu")
	if msg := apperr.MessageOf(err); !contains(msg, "Şeffaf poşet") {
		t.Errorf("mesaj çakışan kalemin adını içermeliydi: %s", msg)
	}
}

// Fazla ondalık hane sessizce yuvarlanmıyor.
func TestCreateItemRejectsExtraDecimals(t *testing.T) {
	h := command.NewCreateItemHandler(newFakeItemRepo(), newFakeUnitRepo(), &counterIDGenerator{})
	_, err := h.Handle(context.Background(), &command.CreateItemRequest{
		SellerID: sellerID, Name: "Bobin", StockCode: "B-1",
		UnitID: unitKg, ItemType: string(domain.TypeProductionComponent),
		OpeningQuantity: "1,0000001",
	})
	expectCode(t, err, "catalog.quantity_scale_exceeded", "yedi ondalık hane")
}

// ── 4.4 Kalemi düzelt ─────────────────────────────────────────────────────

// Hareketi olan kalemin birimi de değişiyor: KİLİT KALDIRILDI.
//
// Kural doğruydu — eldeki miktar o birimde ölçülmüş — ama hareket geçmişi
// henüz tasarlanmadı ve kilit kalemin düzeltilmesini de engelliyordu:
// kullanıcı yeni açtığı kalemi güncelleyemiyordu. Geçmiş kurulduğunda bu
// test de geri gelecek.
func TestUpdateItemChangesUnitEvenWithMovements(t *testing.T) {
	it := item(t, "kalem-1", "Bobin", "BOB-1", unitKg)
	repo := newFakeItemRepo(it)
	repo.itemsWithMovements["kalem-1"] = true
	h := command.NewUpdateItemHandler(repo, newFakeUnitRepo(), newFakeMovementRepo(), &counterIDGenerator{})

	if _, err := h.Handle(context.Background(), &command.UpdateItemRequest{
		ItemID: "kalem-1", SellerID: sellerID,
		Name: "Bobin", StockCode: "BOB-1",
		UnitID: unitPiece, ItemType: string(domain.TypeProductionComponent),
	}); err != nil {
		t.Fatalf("hareketi olan kalemin birimi değişmeliydi: %v", err)
	}
	if repo.updatedItem.UnitID != unitPiece {
		t.Error("birim değişikliği yazılmadı")
	}

	// Birimsiz istek hâlâ reddediliyor: birimsiz kalem ölçülemiyor.
	_, err := h.Handle(context.Background(), &command.UpdateItemRequest{
		ItemID: "kalem-1", SellerID: sellerID,
		Name: "Bobin", StockCode: "BOB-1",
		UnitID: "", ItemType: string(domain.TypeProductionComponent),
	})
	expectCode(t, err, "catalog.unit_required", "birimsiz istek")
}

// ── 4.5 Özellik ───────────────────────────────────────────────────────────

func TestSetItemAttributesRejectsDuplicateKey(t *testing.T) {
	it := item(t, "kalem-1", "Bobin", "BOB-1", unitKg)
	repo := newFakeItemRepo(it)
	h := command.NewSetItemAttributesHandler(repo)

	_, err := h.Handle(context.Background(), &command.SetItemAttributesRequest{
		ItemID: "kalem-1", SellerID: sellerID,
		Attributes: []application.AttributeResponse{
			{Key: "gramaj", Value: "21"}, {Key: "Gramaj", Value: "22"},
		},
	})
	expectCode(t, err, "catalog.attribute_key_duplicate", "yinelenen anahtar")

	// Geçerli küme yazılıyor; değeri boş özellik de kabul ediliyor.
	if _, err := h.Handle(context.Background(), &command.SetItemAttributesRequest{
		ItemID: "kalem-1", SellerID: sellerID,
		Attributes: []application.AttributeResponse{
			{Key: "gramaj", Value: "21 gr"}, {Key: "renk", Value: ""},
		},
	}); err != nil {
		t.Fatalf("geçerli özellik kümesi reddedildi: %v", err)
	}
	if len(repo.writtenAttributes) != 2 {
		t.Errorf("%d özellik yazıldı, 2 bekleniyordu", len(repo.writtenAttributes))
	}
}

// ── 4.6 Reçete ────────────────────────────────────────────────────────────

// Dolaylı çevrim reddediliyor ve yol kullanıcıya gösteriliyor.
func TestSetComponentLinesRejectsIndirectCycle(t *testing.T) {
	a := item(t, "A", "Poşet", "A-1", unitPiece)
	b := item(t, "B", "Bobin", "B-1", unitKg)
	c := item(t, "C", "Granül", "C-1", unitKg)
	items := newFakeItemRepo(a, b, c)
	comp := newFakeCompositionRepo()
	comp.names = map[string]string{"A": "Poşet", "B": "Bobin", "C": "Granül"}
	// A -> B -> C
	comp.graph["A"] = []string{"B"}
	comp.graph["B"] = []string{"C"}

	h := command.NewSetComponentLinesHandler(items, comp)

	// C'nin reçetesine A eklenirse çevrim doğuyor.
	_, err := h.Handle(context.Background(), &command.SetComponentLinesRequest{
		ItemID: "C", SellerID: sellerID,
		Lines: []command.ComponentLineInput{{ComponentItemID: "A", Quantity: "1"}},
	})
	expectCode(t, err, "catalog.component_cycle", "dolaylı çevrim")
	msg := apperr.MessageOf(err)
	for _, substring := range []string{"Poşet", "Bobin", "Granül"} {
		if !contains(msg, substring) {
			t.Errorf("çevrim mesajı %q içermeliydi: %s", substring, msg)
		}
	}
}

// Kesirli miktar ve satır notu yazılıyor; birim istekte yok.
func TestSetComponentLinesKeepsFractionalQuantityAndNote(t *testing.T) {
	bag := item(t, "A", "Poşet", "A-1", unitPiece)
	reel := item(t, "B", "Bobin", "B-1", unitKg)
	comp := newFakeCompositionRepo()
	comp.names = map[string]string{"A": "Poşet", "B": "Bobin"}
	h := command.NewSetComponentLinesHandler(newFakeItemRepo(bag, reel), comp)

	if _, err := h.Handle(context.Background(), &command.SetComponentLinesRequest{
		ItemID: "A", SellerID: sellerID,
		Lines: []command.ComponentLineInput{
			{ComponentItemID: "B", Quantity: "0,000125", Note: "9 metre poşet"},
		},
	}); err != nil {
		t.Fatalf("geçerli reçete reddedildi: %v", err)
	}
	if len(comp.writtenRows) != 1 {
		t.Fatalf("%d satır yazıldı, 1 bekleniyordu", len(comp.writtenRows))
	}
	s := comp.writtenRows[0]
	if s.Quantity.String() != "0.000125" {
		t.Errorf("miktar %s, 0.000125 bekleniyordu", s.Quantity.String())
	}
	if s.Note != "9 metre poşet" {
		t.Errorf("satır notu %q", s.Note)
	}
}

// Sıfır miktarlı satır reddediliyor.
func TestSetComponentLinesRejectsZeroQuantity(t *testing.T) {
	bag := item(t, "A", "Poşet", "A-1", unitPiece)
	reel := item(t, "B", "Bobin", "B-1", unitKg)
	h := command.NewSetComponentLinesHandler(newFakeItemRepo(bag, reel), newFakeCompositionRepo())

	_, err := h.Handle(context.Background(), &command.SetComponentLinesRequest{
		ItemID: "A", SellerID: sellerID,
		Lines: []command.ComponentLineInput{{ComponentItemID: "B", Quantity: "0"}},
	})
	expectCode(t, err, "catalog.component_quantity_invalid", "sıfır miktarlı satır")
}

// ── 4.7 Birim ve marka ────────────────────────────────────────────────────

// Yerinde eklenen birim yalnız ad ile oluşuyor; var olan ad hata değil.
func TestCreateUnitInline(t *testing.T) {
	units := newFakeUnitRepo()
	h := command.NewCreateUnitHandler(units, &counterIDGenerator{})

	resp, err := h.Handle(context.Background(), &command.CreateUnitRequest{
		SellerID: sellerID, Name: "fıs",
	})
	if err != nil {
		t.Fatalf("birim açılamadı: %v", err)
	}
	if resp.Name != "fıs" {
		t.Errorf("birim adı %q", resp.Name)
	}

	// Var olan birim yeniden istenirse var olan dönüyor, hata yok.
	again, err := h.Handle(context.Background(), &command.CreateUnitRequest{
		SellerID: sellerID, Name: "KG",
	})
	if err != nil {
		t.Fatalf("var olan birim hata verdi: %v", err)
	}
	if again.ID != unitKg {
		t.Errorf("var olan birim dönmedi: %q", again.ID)
	}

	expectCode(t, errOfNamedRecord(h.Handle(context.Background(), &command.CreateUnitRequest{
		SellerID: sellerID, Name: "  ",
	})), "catalog.unit_name_required", "boş birim adı")
}

func TestCreateBrandInline(t *testing.T) {
	brands := newFakeBrandRepo()
	h := command.NewCreateBrandHandler(brands, &counterIDGenerator{})

	resp, err := h.Handle(context.Background(), &command.CreateBrandRequest{
		SellerID: sellerID, Name: "Petkim",
	})
	if err != nil {
		t.Fatalf("marka açılamadı: %v", err)
	}
	again, err := h.Handle(context.Background(), &command.CreateBrandRequest{
		SellerID: sellerID, Name: "petkim",
	})
	if err != nil {
		t.Fatalf("var olan marka hata verdi: %v", err)
	}
	if again.ID != resp.ID {
		t.Error("aynı marka ikinci kez oluşturuldu")
	}
}

// ── 4.8 Fiş kaydet ────────────────────────────────────────────────────────

func setupDocument(t *testing.T) (*fakeItemRepo, *fakeCompositionRepo,
	*fakeMovementRepo, *command.CreateStockDocumentHandler) {
	t.Helper()
	thread := item(t, "iplik", "İplik 40/1", "IP-401", unitKg)
	button := item(t, "dugme", "Düğme 4 delik", "DG-4", unitPiece)
	bag := item(t, "poset", "Şeffaf poşet", "PST-1", unitPiece)
	reel := item(t, "bobin", "Şeffaf bobin", "BOB-1", unitKg)
	items := newFakeItemRepo(thread, button, bag, reel)
	comp := newFakeCompositionRepo()
	comp.names = map[string]string{"poset": "Şeffaf poşet", "bobin": "Şeffaf bobin"}
	movements := newFakeMovementRepo()
	h := command.NewCreateStockDocumentHandler(items, comp, movements,
		newFakeUnitRepo(), newFakeBrandRepo(), &counterIDGenerator{})
	return items, comp, movements, h
}

// Tek fişte birden çok kalem, tek kaydetmeyle.
func TestCreateStockDocumentWritesManyLines(t *testing.T) {
	_, _, movements, h := setupDocument(t)

	resp, err := h.Handle(context.Background(), &command.CreateStockDocumentRequest{
		SellerID: sellerID, Kind: string(domain.DocumentGoodsReceipt),
		Date: "2026-12-06", SupplierID: "tedarikci-1", WaybillNo: "IRS-77",
		Lines: []command.DocumentLineInput{
			{ItemID: "iplik", Quantity: "12", UnitPrice: "85"},
			{ItemID: "dugme", Quantity: "5000", UnitPrice: "0,12"},
		},
	})
	if err != nil {
		t.Fatalf("fiş kaydedilemedi: %v", err)
	}
	if resp.NeedsConfirmation {
		t.Error("mal girişi onay istememeliydi")
	}
	if len(movements.writtenMovements) != 2 {
		t.Fatalf("%d hareket yazıldı, 2 bekleniyordu", len(movements.writtenMovements))
	}
	if movements.balances["iplik"].String() != "12" {
		t.Errorf("iplik bakiyesi %s", movements.balances["iplik"].String())
	}
	// Ortak tedarikçi satırlara yerleşti.
	for _, m := range movements.writtenMovements {
		if m.SupplierID != "tedarikci-1" {
			t.Errorf("satır tedarikçisi %q, ortak tedarikçi bekleniyordu", m.SupplierID)
		}
	}
	if movements.writtenDocument.WaybillNo != "IRS-77" {
		t.Error("irsaliye numarası fişe yazılmadı")
	}
}

// Satırın kendi tedarikçisi ortak seçimden etkilenmiyor.
func TestLineSupplierSurvivesSharedSupplier(t *testing.T) {
	_, _, movements, h := setupDocument(t)

	if _, err := h.Handle(context.Background(), &command.CreateStockDocumentRequest{
		SellerID: sellerID, Kind: string(domain.DocumentGoodsReceipt),
		Date: "2026-12-06", SupplierID: "tedarikci-1",
		Lines: []command.DocumentLineInput{
			{ItemID: "iplik", Quantity: "12"},
			{ItemID: "dugme", Quantity: "5000", SupplierID: "tedarikci-2"},
		},
	}); err != nil {
		t.Fatalf("fiş kaydedilemedi: %v", err)
	}
	found := map[string]string{}
	for _, m := range movements.writtenMovements {
		found[m.ItemID] = m.SupplierID
	}
	if found["iplik"] != "tedarikci-1" || found["dugme"] != "tedarikci-2" {
		t.Errorf("tedarikçiler yanlış yerleşti: %v", found)
	}
}

// Bir satır yazılamazsa hiçbiri yazılmıyor.
func TestOneBadLineWritesNothing(t *testing.T) {
	_, _, movements, h := setupDocument(t)
	movements.writeError = domain.ErrMovementZero()

	_, err := h.Handle(context.Background(), &command.CreateStockDocumentRequest{
		SellerID: sellerID, Kind: string(domain.DocumentGoodsReceipt),
		Date: "2026-12-06", SupplierID: "tedarikci-1",
		Lines: []command.DocumentLineInput{
			{ItemID: "iplik", Quantity: "12"},
			{ItemID: "dugme", Quantity: "5000"},
		},
	})
	if err == nil {
		t.Fatal("depo hatası yukarı taşınmadı")
	}
	if len(movements.balances) != 0 {
		t.Errorf("hiçbir satır yazılmamalıydı, bakiyeler: %v", movements.balances)
	}
}

// Fiş türünün sormadığı alan reddediliyor.
func TestDocumentKindEnforcesFields(t *testing.T) {
	_, _, _, h := setupDocument(t)
	ctx := context.Background()

	// Mal girişi tedarikçisiz.
	expectCode(t, errOfDocumentSaveResult(h.Handle(ctx, &command.CreateStockDocumentRequest{
		SellerID: sellerID, Kind: string(domain.DocumentGoodsReceipt), Date: "2026-12-06",
		Lines: []command.DocumentLineInput{{ItemID: "iplik", Quantity: "12"}},
	})), "catalog.supplier_required", "tedarikçisiz mal girişi")

	// Fire fişinde tedarikçi.
	expectCode(t, errOfDocumentSaveResult(h.Handle(ctx, &command.CreateStockDocumentRequest{
		SellerID: sellerID, Kind: string(domain.DocumentScrap), Date: "2026-12-06",
		SupplierID: "tedarikci-1",
		Lines: []command.DocumentLineInput{
			{ItemID: "iplik", Quantity: "2", Reason: string(domain.ReasonTorn)},
		},
	})), "catalog.supplier_not_allowed", "tedarikçili fire fişi")

	// Fire fişinde çıkış sebebi.
	expectCode(t, errOfDocumentSaveResult(h.Handle(ctx, &command.CreateStockDocumentRequest{
		SellerID: sellerID, Kind: string(domain.DocumentScrap), Date: "2026-12-06",
		Lines: []command.DocumentLineInput{
			{ItemID: "iplik", Quantity: "2", Reason: string(domain.ReasonSample)},
		},
	})), "catalog.reason_invalid", "çıkış sebebi fire fişinde")

	// "diğer" notsuz.
	expectCode(t, errOfDocumentSaveResult(h.Handle(ctx, &command.CreateStockDocumentRequest{
		SellerID: sellerID, Kind: string(domain.DocumentScrap), Date: "2026-12-06",
		Lines: []command.DocumentLineInput{
			{ItemID: "iplik", Quantity: "2", Reason: string(domain.ReasonOther)},
		},
	})), "catalog.reason_note_required", "notsuz diğer sebebi")

	// Satırsız fiş.
	expectCode(t, errOfDocumentSaveResult(h.Handle(ctx, &command.CreateStockDocumentRequest{
		SellerID: sellerID, Kind: string(domain.DocumentGoodsReceipt), Date: "2026-12-06",
		SupplierID: "tedarikci-1",
	})), "catalog.document_empty", "satırsız fiş")
}

// 4.9 · Eldeki yetmezken çıkış REDDEDİLMİYOR; onay isteniyor.
func TestIssueBelowOnHandAsksConfirmation(t *testing.T) {
	_, _, movements, h := setupDocument(t)
	ctx := context.Background()

	request := func(confirm bool) *command.CreateStockDocumentRequest {
		return &command.CreateStockDocumentRequest{
			SellerID: sellerID, Kind: string(domain.DocumentScrap), Date: "2026-12-06",
			Lines: []command.DocumentLineInput{
				{ItemID: "iplik", Quantity: "5", Reason: string(domain.ReasonTorn)},
			},
			ConfirmNegative: confirm,
		}
	}

	// Elde hiç yok; onay gelmeden kayıt yazılmıyor ama HATA da dönmüyor.
	resp, err := h.Handle(ctx, request(false))
	if err != nil {
		t.Fatalf("eksiye düşme hata vermemeliydi: %v", err)
	}
	if !resp.NeedsConfirmation {
		t.Fatal("onay istenmedi")
	}
	if len(resp.Shortfalls) != 1 {
		t.Fatalf("%d eksiklik, 1 bekleniyordu", len(resp.Shortfalls))
	}
	if resp.Shortfalls[0].Shortfall != "-5" {
		t.Errorf("eksiklik %s, -5 bekleniyordu", resp.Shortfalls[0].Shortfall)
	}
	if resp.Shortfalls[0].ItemName != "İplik 40/1" {
		t.Errorf("eksiklik kalem adı %q", resp.Shortfalls[0].ItemName)
	}
	if len(movements.balances) != 0 {
		t.Error("onay gelmeden kayıt yazıldı")
	}

	// Onay gelince kayıt tamamlanıyor ve bakiye eksiye düşüyor.
	resp, err = h.Handle(ctx, request(true))
	if err != nil {
		t.Fatalf("onaylı kayıt yazılamadı: %v", err)
	}
	if resp.NeedsConfirmation || resp.DocumentID == "" {
		t.Error("onaylı kayıt tamamlanmadı")
	}
	if movements.balances["iplik"].String() != "-5" {
		t.Errorf("bakiye %s, -5 bekleniyordu", movements.balances["iplik"].String())
	}
}

// Sayım fişi aynı fişte iki yön taşıyor.
func TestCountDocumentWritesBothDirections(t *testing.T) {
	_, _, movements, h := setupDocument(t)

	// Önce elde mal olsun.
	if _, err := h.Handle(context.Background(), &command.CreateStockDocumentRequest{
		SellerID: sellerID, Kind: string(domain.DocumentGoodsReceipt), Date: "2026-12-06",
		SupplierID: "tedarikci-1",
		Lines: []command.DocumentLineInput{
			{ItemID: "iplik", Quantity: "20"},
			{ItemID: "dugme", Quantity: "100"},
		},
	}); err != nil {
		t.Fatalf("mal girişi yazılamadı: %v", err)
	}

	// Sayım: iplik 3 fazla, düğme 12 eksik.
	if _, err := h.Handle(context.Background(), &command.CreateStockDocumentRequest{
		SellerID: sellerID, Kind: string(domain.DocumentCount), Date: "2026-12-07",
		CountedBy: "Depo",
		Lines: []command.DocumentLineInput{
			{ItemID: "iplik", Quantity: "3"},
			{ItemID: "dugme", Quantity: "-12"},
		},
	}); err != nil {
		t.Fatalf("sayım fişi yazılamadı: %v", err)
	}
	if movements.balances["iplik"].String() != "23" {
		t.Errorf("iplik %s, 23 bekleniyordu", movements.balances["iplik"].String())
	}
	if movements.balances["dugme"].String() != "88" {
		t.Errorf("düğme %s, 88 bekleniyordu", movements.balances["dugme"].String())
	}
}

// ── 4.10 Ters kayıt ───────────────────────────────────────────────────────

func TestReverseStockDocumentRejectsSecondReversal(t *testing.T) {
	_, _, movements, h := setupDocument(t)
	ctx := context.Background()

	record, err := h.Handle(ctx, &command.CreateStockDocumentRequest{
		SellerID: sellerID, Kind: string(domain.DocumentGoodsReceipt), Date: "2026-12-06",
		SupplierID: "tedarikci-1",
		Lines: []command.DocumentLineInput{
			{ItemID: "iplik", Quantity: "12"},
			{ItemID: "dugme", Quantity: "5000"},
		},
	})
	if err != nil {
		t.Fatalf("fiş yazılamadı: %v", err)
	}

	reversal := command.NewReverseStockDocumentHandler(movements, &counterIDGenerator{n: 100})
	reverseResp, err := reversal.Handle(ctx, &command.ReverseStockDocumentRequest{
		DocumentID: record.DocumentID, SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("ters fiş yazılamadı: %v", err)
	}
	// Bakiye eski hâline döndü.
	if !movements.balances["iplik"].IsZero() || !movements.balances["dugme"].IsZero() {
		t.Errorf("ters fiş sonrası bakiyeler sıfırlanmadı: %v", movements.balances)
	}

	// Aynı fiş ikinci kez kapatılamıyor.
	_, err = reversal.Handle(ctx, &command.ReverseStockDocumentRequest{
		DocumentID: reverseResp.DocumentID, SellerID: sellerID,
	})
	expectCode(t, err, "catalog.already_reversed", "ters fişi yeniden kapatma")
}

func TestReverseMovementClosesMovement(t *testing.T) {
	movements := newFakeMovementRepo()
	movements.movements["hareket-1"] = &domain.StockMovement{
		ID: "hareket-1", SellerID: sellerID, DocumentID: "fis-1", ItemID: "iplik",
		Kind: domain.KindGoodsReceipt, Quantity: 12_000_000,
	}
	movements.balances["iplik"] = 12_000_000

	h := command.NewReverseMovementHandler(movements, &counterIDGenerator{})
	resp, err := h.Handle(context.Background(), &command.ReverseMovementRequest{
		MovementID: "hareket-1", SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("ters hareket yazılamadı: %v", err)
	}
	// Ekrana mutlak değer ve yön gidiyor; eksi sayı gösterilmiyor.
	if resp.Quantity != "12" || resp.Inbound {
		t.Errorf("ters hareket görünümü yanlış: %s inbound=%v", resp.Quantity, resp.Inbound)
	}
	if !movements.balances["iplik"].IsZero() {
		t.Errorf("bakiye sıfırlanmadı: %s", movements.balances["iplik"].String())
	}
}

// ── 4.11 ve 4.12 Üretim: fişin içinden doğuyor ────────────────────────────
//
// Üretim kaydının kendi ekranı ve kendi ucu yok. Reçetesi olan kaleme mal
// girişi yapılınca bileşenler reçeteden hesaplanıp düşülüyor; kullanıcı
// bileşen miktarlarını yazmıyor. Ayırt edici reçetenin varlığı.

// addBagRecipe, poşete bir bileşen satırı yazar: 1 poşet = 0,0233 kg bobin.
func addBagRecipe(comp *fakeCompositionRepo) {
	comp.rows["poset"] = []application.ComponentLineView{{
		ComponentItemID: "bobin", ComponentName: "Şeffaf bobin",
		Quantity: "0,0233", UnitName: "kg",
	}}
}

// productionDocument, "18.000 poşet girdi" isteğini kurar.
func productionDocument(confirm bool, boughtReady bool) *command.CreateStockDocumentRequest {
	return &command.CreateStockDocumentRequest{
		SellerID: sellerID, Kind: string(domain.DocumentGoodsReceipt),
		Date: "2026-12-06", SupplierID: "tedarikci-1",
		Lines: []command.DocumentLineInput{
			{ItemID: "poset", Quantity: "18000", BoughtReady: boughtReady},
		},
		ConfirmNegative: confirm,
	}
}

func TestReceiptOnItemWithComponentsCreatesProductionRecord(t *testing.T) {
	_, comp, movements, h := setupDocument(t)
	addBagRecipe(comp)
	movements.balances["bobin"] = 500_000_000 // 500 kg

	if _, err := h.Handle(context.Background(), productionDocument(true, false)); err != nil {
		t.Fatalf("fiş kaydedilemedi: %v", err)
	}

	if len(movements.writtenProductions) != 1 {
		t.Fatalf("%d üretim kaydı, 1 bekleniyordu", len(movements.writtenProductions))
	}
	rec := movements.writtenProductions[0].Record
	if rec.DocumentID != movements.writtenDocument.ID {
		t.Errorf("üretim kaydı fişe bağlanmadı: %q", rec.DocumentID)
	}
	if len(rec.Components) != 1 || rec.Components[0].TotalQuantity.String() != "419.4" {
		t.Fatalf("dondurulmuş kopya yanlış: %+v", rec.Components)
	}
	if rec.Components[0].UnitName != "kg" {
		t.Errorf("birim adı %q, kg bekleniyordu", rec.Components[0].UnitName)
	}

	// Fişin KENDİ hareketi yok: üretim satırı atlandı.
	if len(movements.writtenMovements) != 0 {
		t.Errorf("%d fiş hareketi, 0 bekleniyordu", len(movements.writtenMovements))
	}
	// Bakiyeler: poşet +18.000, bobin 500 - 419,4 = 80,6.
	if movements.balances["poset"].String() != "18000" {
		t.Errorf("poşet bakiyesi %s, 18000 bekleniyordu", movements.balances["poset"].String())
	}
	// BİLEŞEN BAKİYESİ DEĞİŞMİYOR: üretim bileşenin defterine hareket
	// yazmıyor. Stok sipariş geldikçe düşüyor — üretim her zaman olmuyor
	// ve ikisinde birden düşürülse aynı tüketim iki kez sayılırdı.
	if movements.balances["bobin"].String() != "500" {
		t.Errorf("bobin bakiyesi %s, 500 kalmalıydı",
			movements.balances["bobin"].String())
	}

	// Reçete sonradan düzeltiliyor; kayıttaki kopya değişmiyor.
	comp.rows["poset"] = []application.ComponentLineView{{
		ComponentItemID: "bobin", Quantity: "0,0500", UnitName: "kg",
	}}
	if rec.Components[0].TotalQuantity.String() != "419.4" {
		t.Error("reçete düzeltilince dondurulmuş kopya değişti")
	}
}

// Reçetesi olmayan kalem düz mal girişi: hiçbir şey düşmüyor, hata da yok.
func TestReceiptWithoutComponentsIsPlainGoodsReceipt(t *testing.T) {
	_, _, movements, h := setupDocument(t)

	if _, err := h.Handle(context.Background(), &command.CreateStockDocumentRequest{
		SellerID: sellerID, Kind: string(domain.DocumentGoodsReceipt),
		Date: "2026-12-06", SupplierID: "tedarikci-1",
		Lines:           []command.DocumentLineInput{{ItemID: "bobin", Quantity: "500"}},
		ConfirmNegative: true,
	}); err != nil {
		t.Fatalf("fiş kaydedilemedi: %v", err)
	}
	if len(movements.writtenProductions) != 0 {
		t.Errorf("%d üretim kaydı, 0 bekleniyordu", len(movements.writtenProductions))
	}
	if len(movements.writtenMovements) != 1 {
		t.Errorf("%d fiş hareketi, 1 bekleniyordu", len(movements.writtenMovements))
	}
}

// Kaçış kapısı: reçetesi olan kalem hazır alınmışsa bileşen düşmüyor.
func TestPurchasedItemWithComponentsConsumesNothing(t *testing.T) {
	_, comp, movements, h := setupDocument(t)
	addBagRecipe(comp)
	movements.balances["bobin"] = 500_000_000

	if _, err := h.Handle(context.Background(), productionDocument(true, true)); err != nil {
		t.Fatalf("fiş kaydedilemedi: %v", err)
	}
	if len(movements.writtenProductions) != 0 {
		t.Errorf("hazır alınan satır üretim kaydı doğurdu: %+v", movements.writtenProductions)
	}
	if movements.balances["bobin"].String() != "500" {
		t.Errorf("bobin bakiyesi %s, 500 bekleniyordu", movements.balances["bobin"].String())
	}
	if movements.balances["poset"].String() != "18000" {
		t.Errorf("poşet bakiyesi %s, 18000 bekleniyordu", movements.balances["poset"].String())
	}
}

// ÜRETİM ARTIK EKSİYE DÜŞME UYARISI DOĞURMUYOR.
//
// Uyarı "bu işlem şu kalemi eksiye düşürecek" demekti. Üretim artık
// bileşenin defterine dokunmadığı için düşürecek bir şey yok. Uyarı
// stok çıkışında yerinde duruyor.
func TestProductionShortfallAsksNoConfirmation(t *testing.T) {
	_, comp, movements, h := setupDocument(t)
	addBagRecipe(comp)
	movements.balances["bobin"] = 400_000_000 // 400 kg

	resp, err := h.Handle(context.Background(), productionDocument(false, false))
	if err != nil {
		t.Fatalf("üretim hata vermemeliydi: %v", err)
	}
	if resp.NeedsConfirmation || len(resp.Shortfalls) != 0 {
		t.Fatalf("onay istendi: %+v", resp)
	}
	if movements.writtenDocument == nil {
		t.Error("fiş yazılmadı")
	}
	if movements.balances["bobin"].String() != "400" {
		t.Errorf("bobin bakiyesi %s, 400 kalmalıydı",
			movements.balances["bobin"].String())
	}
}

// Üretim fişi tedarikçisiz kaydediliyor: kimseden mal alınmamış.
func TestProductionDocumentSavesWithoutSupplier(t *testing.T) {
	_, comp, movements, h := setupDocument(t)
	addBagRecipe(comp)
	movements.balances["bobin"] = 500_000_000

	request := productionDocument(true, false)
	request.SupplierID = ""
	if _, err := h.Handle(context.Background(), request); err != nil {
		t.Fatalf("tedarikçisiz üretim fişi reddedildi: %v", err)
	}
}

// Ters fiş üretim hareketlerini de geri alıyor: onlar da fişe bağlı.
func TestReversalUndoesProductionMovementsToo(t *testing.T) {
	_, comp, movements, h := setupDocument(t)
	addBagRecipe(comp)
	movements.balances["bobin"] = 500_000_000

	document, err := h.Handle(context.Background(), productionDocument(true, false))
	if err != nil {
		t.Fatalf("fiş kaydedilemedi: %v", err)
	}

	// Fişin satırları hareketlerden okunuyor: sahtede üretim hareketlerini
	// fişin satırları olarak yerine koyuyoruz — gerçek depoda document_id
	// taşıdıkları için aynı sorgudan geliyorlar.
	written := movements.documents[document.DocumentID]
	written.Lines = nil
	for _, m := range movements.writtenProductions[0].Movements {
		written.Lines = append(written.Lines, domain.DocumentLine{
			ItemID: m.ItemID, Quantity: m.Quantity, MovementKind: m.Kind,
		})
	}

	reversal := command.NewReverseStockDocumentHandler(movements, &counterIDGenerator{n: 300})
	if _, err := reversal.Handle(context.Background(), &command.ReverseStockDocumentRequest{
		DocumentID: document.DocumentID, SellerID: sellerID,
	}); err != nil {
		t.Fatalf("ters fiş yazılamadı: %v", err)
	}

	// Poşet sıfıra, bobin 500'e dönüyor.
	if !movements.balances["poset"].IsZero() {
		t.Errorf("poşet bakiyesi %s, sıfır bekleniyordu", movements.balances["poset"].String())
	}
	if movements.balances["bobin"].String() != "500" {
		t.Errorf("bobin bakiyesi %s, 500 bekleniyordu", movements.balances["bobin"].String())
	}
}

// ── 4.14 Kayıt sahipliği, her handler ─────────────────────────────────────

// Hiçbir command yalnız kimlikle çalışmıyor: satıcı kimliği boşsa ya da
// başka satıcının kaydına işaret ediyorsa reddediliyor (ADR-0036).
func TestNoCommandWorksWithIDAlone(t *testing.T) {
	ctx := context.Background()
	it := item(t, "kalem-1", "Bobin", "BOB-1", unitKg)
	items := newFakeItemRepo(it)
	comp := newFakeCompositionRepo()
	movements := newFakeMovementRepo()
	movements.documents["fis-1"] = &domain.StockDocument{ID: "fis-1", SellerID: sellerID}
	movements.movements["hareket-1"] = &domain.StockMovement{
		ID: "hareket-1", SellerID: sellerID, DocumentID: "fis-1",
		ItemID: "kalem-1", Kind: domain.KindGoodsReceipt, Quantity: 1_000_000,
	}
	units := newFakeUnitRepo()
	brands := newFakeBrandRepo()
	ids := &counterIDGenerator{}

	// Satıcı kimliği BOŞ: hepsi owner_required dönüyor.
	emptySeller := []struct {
		name string
		call func() error
	}{
		{"kalem ekle", func() error {
			return errOfItemWithBalance(command.NewCreateItemHandler(items, units, ids).Handle(ctx,
				&command.CreateItemRequest{Name: "x", StockCode: "x", UnitID: unitKg,
					ItemType: string(domain.TypeProductionComponent)}))
		}},
		{"kalem düzelt", func() error {
			return errOfItemWithBalance(command.NewUpdateItemHandler(items, newFakeUnitRepo(), newFakeMovementRepo(), &counterIDGenerator{}).Handle(ctx,
				&command.UpdateItemRequest{ItemID: "kalem-1"}))
		}},
		{"özellik yaz", func() error {
			return errOfAttributeList(command.NewSetItemAttributesHandler(items).Handle(ctx,
				&command.SetItemAttributesRequest{ItemID: "kalem-1"}))
		}},
		{"reçete yaz", func() error {
			return errOfComponentLineList(command.NewSetComponentLinesHandler(items, comp).Handle(ctx,
				&command.SetComponentLinesRequest{ItemID: "kalem-1"}))
		}},
		{"birim ekle", func() error {
			return errOfNamedRecord(command.NewCreateUnitHandler(units, ids).Handle(ctx,
				&command.CreateUnitRequest{Name: "kg"}))
		}},
		{"marka ekle", func() error {
			return errOfNamedRecord(command.NewCreateBrandHandler(brands, ids).Handle(ctx,
				&command.CreateBrandRequest{Name: "Petkim"}))
		}},
		{"fiş kaydet", func() error {
			return errOfDocumentSaveResult(command.NewCreateStockDocumentHandler(items, comp, movements, units,
				newFakeBrandRepo(), ids).Handle(ctx,
				&command.CreateStockDocumentRequest{Kind: string(domain.DocumentCount)}))
		}},
		{"ters fiş", func() error {
			return errOfDocumentSaveResult(command.NewReverseStockDocumentHandler(movements, ids).Handle(ctx,
				&command.ReverseStockDocumentRequest{DocumentID: "fis-1"}))
		}},
		{"ters hareket", func() error {
			return errOfMovementView(command.NewReverseMovementHandler(movements, ids).Handle(ctx,
				&command.ReverseMovementRequest{MovementID: "hareket-1"}))
		}},
	}
	for _, tt := range emptySeller {
		expectCode(t, tt.call(), "catalog.owner_required", tt.name+" (satıcı kimliği boş)")
	}

	// BAŞKA satıcının kaydı: var olup olmadığı sızmıyor.
	otherSellerRecord := []struct {
		name string
		call func() error
	}{
		{"kalem düzelt", func() error {
			return errOfItemWithBalance(command.NewUpdateItemHandler(items, newFakeUnitRepo(), newFakeMovementRepo(), &counterIDGenerator{}).Handle(ctx,
				&command.UpdateItemRequest{ItemID: "kalem-1", SellerID: otherSeller}))
		}},
		{"özellik yaz", func() error {
			return errOfAttributeList(command.NewSetItemAttributesHandler(items).Handle(ctx,
				&command.SetItemAttributesRequest{ItemID: "kalem-1", SellerID: otherSeller}))
		}},
		{"ters fiş", func() error {
			return errOfDocumentSaveResult(command.NewReverseStockDocumentHandler(movements, ids).Handle(ctx,
				&command.ReverseStockDocumentRequest{DocumentID: "fis-1", SellerID: otherSeller}))
		}},
		{"ters hareket", func() error {
			return errOfMovementView(command.NewReverseMovementHandler(movements, ids).Handle(ctx,
				&command.ReverseMovementRequest{MovementID: "hareket-1", SellerID: otherSeller}))
		}},
	}
	for _, tt := range otherSellerRecord {
		expectCode(t, tt.call(), "catalog.item_not_found", tt.name+" (başka satıcının kaydı)")
	}
}

// ── yardımcılar ───────────────────────────────────────────────────────────

func errOfItemWithBalance(_ *application.ItemWithBalance, err error) error       { return err }
func errOfAttributeList(_ *application.AttributeList, err error) error           { return err }
func errOfComponentLineList(_ *application.ComponentLineList, err error) error   { return err }
func errOfNamedRecord(_ *application.NamedRecord, err error) error               { return err }
func errOfDocumentSaveResult(_ *application.DocumentSaveResult, err error) error { return err }
func errOfMovementView(_ *application.MovementView, err error) error             { return err }

func contains(s, substring string) bool {
	if substring == "" {
		return true
	}
	for i := 0; i+len(substring) <= len(s); i++ {
		if s[i:i+len(substring)] == substring {
			return true
		}
	}
	return false
}

// ── Ambalaj çarpanı ────────────────────────────────────────────────────────

// Miktar ambalaj çarpımından hesaplanıyor; satırın Quantity alanı okunmuyor.
func TestPackQuantityComesFromMultiplication(t *testing.T) {
	_, _, movements, h := setupDocument(t)

	if _, err := h.Handle(context.Background(), &command.CreateStockDocumentRequest{
		SellerID: sellerID, Kind: string(domain.DocumentGoodsReceipt),
		Date: "2026-12-07", SupplierID: "tedarikci-1",
		Lines: []command.DocumentLineInput{
			{ItemID: "dugme", PackName: "Kutu", PackQuantity: "3",
				PackSize: "500", PackPrice: "180"},
		},
	}); err != nil {
		t.Fatalf("ambalajlı fiş kaydedilemedi: %v", err)
	}

	if movements.balances["dugme"].String() != "1500" {
		t.Fatalf("bakiye %s, 1500 bekleniyordu",
			movements.balances["dugme"].String())
	}

	m := movements.writtenMovements[0]
	if m.PackName != "Kutu" || m.PackSize.String() != "500" {
		t.Fatalf("ambalaj harekete yazılmadı: %q × %s",
			m.PackName, m.PackSize.String())
	}
	// 180 / 500 = 0,36
	if m.UnitPrice == nil || m.UnitPrice.String() != "0.36" {
		t.Fatalf("birim fiyat %v, 0.36 bekleniyordu", m.UnitPrice)
	}
}

// Ambalaj boşken satır bugünkü gibi doğrudan miktarla çalışıyor.
func TestLineWithoutPackUsesQuantityDirectly(t *testing.T) {
	_, _, movements, h := setupDocument(t)

	if _, err := h.Handle(context.Background(), &command.CreateStockDocumentRequest{
		SellerID: sellerID, Kind: string(domain.DocumentGoodsReceipt),
		Date: "2026-12-07", SupplierID: "tedarikci-1",
		Lines: []command.DocumentLineInput{
			{ItemID: "iplik", Quantity: "12", UnitPrice: "85"},
		},
	}); err != nil {
		t.Fatalf("fiş kaydedilemedi: %v", err)
	}
	m := movements.writtenMovements[0]
	if m.PackName != "" || !m.PackQuantity.IsZero() {
		t.Fatal("ambalajsız satıra ambalaj yazıldı")
	}
	if m.Quantity.String() != "12" {
		t.Fatalf("miktar %s, 12 bekleniyordu", m.Quantity.String())
	}
}

// Yarım ambalaj bilgisi reddediliyor.
func TestRejectsIncompletePackInfo(t *testing.T) {
	_, _, _, h := setupDocument(t)

	if _, err := h.Handle(context.Background(), &command.CreateStockDocumentRequest{
		SellerID: sellerID, Kind: string(domain.DocumentGoodsReceipt),
		Date: "2026-12-07", SupplierID: "tedarikci-1",
		Lines: []command.DocumentLineInput{
			{ItemID: "iplik", PackName: "Koli", PackQuantity: "2"},
		},
	}); err == nil {
		t.Fatal("yarım ambalaj bilgisi kabul edildi")
	}
}

// Ambalaj fiyatı ambalajsız satırda reddediliyor: neye böleceği belli değil.
func TestRejectsPackPriceWithoutPack(t *testing.T) {
	_, _, _, h := setupDocument(t)

	if _, err := h.Handle(context.Background(), &command.CreateStockDocumentRequest{
		SellerID: sellerID, Kind: string(domain.DocumentGoodsReceipt),
		Date: "2026-12-07", SupplierID: "tedarikci-1",
		Lines: []command.DocumentLineInput{
			{ItemID: "iplik", Quantity: "12", PackPrice: "180"},
		},
	}); err == nil {
		t.Fatal("ambalajsız satırda ambalaj fiyatı kabul edildi")
	}
}

// ── 4.3b Otomatik stok kodu ve varsayılan birim ───────────────────────────

// Stok kodu boş bırakılınca sunucu üretiyor. Kullanıcıya sorulmamasının
// sebebi: bu kod yalnız iç kimlik, pazaryerinde görünen kod Listeleme
// context'inin alanı.
func TestCreateItemGeneratesStockCode(t *testing.T) {
	repo := newFakeItemRepo()
	h := command.NewCreateItemHandler(repo, newFakeUnitRepo(), &counterIDGenerator{})

	resp, err := h.Handle(context.Background(), &command.CreateItemRequest{
		SellerID: sellerID, Name: "A4 kağıt", UnitID: unitPiece,
		ItemType: string(domain.TypeProductionComponent),
	})
	if err != nil {
		t.Fatalf("stok kodsuz kalem açılamadı: %v", err)
	}
	if resp.StockCode != "AK-000001" {
		t.Errorf("stok kodu %q, AK-000001 bekleniyordu", resp.StockCode)
	}

	// İkinci kalem bir sonraki numarayı alıyor.
	resp, err = h.Handle(context.Background(), &command.CreateItemRequest{
		SellerID: sellerID, Name: "Koli bandı", UnitID: unitPiece,
		ItemType: string(domain.TypeFulfillmentConsumable),
	})
	if err != nil {
		t.Fatalf("ikinci kalem açılamadı: %v", err)
	}
	if resp.StockCode != "AK-000002" {
		t.Errorf("stok kodu %q, AK-000002 bekleniyordu", resp.StockCode)
	}
}

// Elle yazılmış kodlar sayaca girmiyor: "STK-A4" gibi bir kod sonraki
// numarayı bozmamalı.
func TestManualStockCodeDoesNotAffectCounter(t *testing.T) {
	existing := item(t, "kalem-1", "Elle kodlu", "STK-A4-80", unitPiece)
	repo := newFakeItemRepo(existing)
	h := command.NewCreateItemHandler(repo, newFakeUnitRepo(), &counterIDGenerator{})

	resp, err := h.Handle(context.Background(), &command.CreateItemRequest{
		SellerID: sellerID, Name: "A4 kağıt", UnitID: unitPiece,
		ItemType: string(domain.TypeProductionComponent),
	})
	if err != nil {
		t.Fatalf("kalem açılamadı: %v", err)
	}
	if resp.StockCode != "AK-000001" {
		t.Errorf("stok kodu %q, AK-000001 bekleniyordu", resp.StockCode)
	}
}

// İki kullanıcı aynı anda kalem açarsa sayaç aynı sayıyı veriyor ve yazma
// çakışıyor; handler bir sonrakini deniyor.
func TestCreateItemRetriesNextNumberOnConflict(t *testing.T) {
	repo := newFakeItemRepo()
	repo.clashingCode = "AK-000001"
	h := command.NewCreateItemHandler(repo, newFakeUnitRepo(), &counterIDGenerator{})

	resp, err := h.Handle(context.Background(), &command.CreateItemRequest{
		SellerID: sellerID, Name: "A4 kağıt", UnitID: unitPiece,
		ItemType: string(domain.TypeProductionComponent),
	})
	if err != nil {
		t.Fatalf("çakışmadan sonra kalem açılamadı: %v", err)
	}
	if resp.StockCode != "AK-000002" {
		t.Errorf("stok kodu %q, AK-000002 bekleniyordu", resp.StockCode)
	}
}

// Ana kalem ekranı birim sormuyor: ana kalem tek başına ölçülen bir şey
// değil. Birim verilmezse satıcının varsayılan birimi konuyor.
func TestCreateItemUsesDefaultUnitWhenMissing(t *testing.T) {
	repo := newFakeItemRepo()
	units := newFakeUnitRepo()
	h := command.NewCreateItemHandler(repo, units, &counterIDGenerator{})

	resp, err := h.Handle(context.Background(), &command.CreateItemRequest{
		SellerID: sellerID, Name: "A4 kağıt",
		ItemType: string(domain.TypeProductionComponent),
	})
	if err != nil {
		t.Fatalf("birimsiz kalem açılamadı: %v", err)
	}
	if resp.UnitID != unitPiece {
		t.Errorf("birim %q, varsayılan (%q) bekleniyordu", resp.UnitID, unitPiece)
	}
	if units.written != nil {
		t.Errorf("var olan birim dururken yeni birim açıldı: %q", units.written.Name)
	}
}

// Satıcının hiç "Adet" birimi yoksa açılıyor: items.unit_id NOT NULL ve
// öyle kalıyor, hareketler o birimde ölçülüyor.
func TestCreateItemCreatesDefaultUnitWhenAbsent(t *testing.T) {
	repo := newFakeItemRepo()
	units := newFakeUnitRepo()
	delete(units.units, unitPiece)
	h := command.NewCreateItemHandler(repo, units, &counterIDGenerator{})

	resp, err := h.Handle(context.Background(), &command.CreateItemRequest{
		SellerID: sellerID, Name: "A4 kağıt",
		ItemType: string(domain.TypeProductionComponent),
	})
	if err != nil {
		t.Fatalf("birimsiz kalem açılamadı: %v", err)
	}
	if units.written == nil {
		t.Fatal("eksik varsayılan birim açılmadı")
	}
	if units.written.Name != domain.FallbackUnitName {
		t.Errorf("açılan birim %q, %q bekleniyordu",
			units.written.Name, domain.FallbackUnitName)
	}
	if resp.UnitID != units.written.ID {
		t.Errorf("kaleme açılan birim konmadı: %q", resp.UnitID)
	}
}

// ── 4.3c Özellik değer türü ───────────────────────────────────────────────

// Sayı türündeki özellik çözülmüş sayısıyla birlikte yazılıyor.
func TestCreateItemWritesNumberAttribute(t *testing.T) {
	repo := newFakeItemRepo()
	h := command.NewCreateItemHandler(repo, newFakeUnitRepo(), &counterIDGenerator{})

	resp, err := h.Handle(context.Background(), &command.CreateItemRequest{
		SellerID: sellerID, Name: "A4 top", UnitID: unitPiece,
		ItemType: string(domain.TypeProductionComponent),
		Attributes: []application.AttributeResponse{
			{Key: "A4 Adedi", Value: "100", ValueType: "number"},
			{Key: "Renk", Value: "beyaz", ValueType: "text"},
		},
	})
	if err != nil {
		t.Fatalf("özellikli kalem açılamadı: %v", err)
	}

	written := repo.attrs[resp.ID]
	if len(written) != 2 {
		t.Fatalf("yazılan özellik sayısı %d, 2 bekleniyordu", len(written))
	}
	for _, a := range written {
		switch a.Key {
		case "A4 Adedi":
			if a.ValueType != domain.AttributeNumber {
				t.Errorf("A4 Adedi türü %q, sayı bekleniyordu", a.ValueType)
			}
			if a.Number != expectedQuantity(t, "100") {
				t.Errorf("A4 Adedi sayısı %v, 100 bekleniyordu", a.Number)
			}
		case "Renk":
			if a.ValueType != domain.AttributeText {
				t.Errorf("Renk türü %q, metin bekleniyordu", a.ValueType)
			}
		}
	}
}

// Sayı türünde sayı olmayan değer kalemi hiç açtırmıyor: bozuk sayının ilk
// fark edildiği yer toplam satırı olmamalı.
func TestCreateItemRejectsBadNumberAttribute(t *testing.T) {
	repo := newFakeItemRepo()
	h := command.NewCreateItemHandler(repo, newFakeUnitRepo(), &counterIDGenerator{})

	_, err := h.Handle(context.Background(), &command.CreateItemRequest{
		SellerID: sellerID, Name: "A4 top", UnitID: unitPiece,
		ItemType: string(domain.TypeProductionComponent),
		Attributes: []application.AttributeResponse{
			{Key: "A4 Adedi", Value: "yüz", ValueType: "number"},
		},
	})
	expectCode(t, err, "catalog.attribute_number_invalid", "sayı olmayan özellik değeri")
	if len(repo.items) != 0 {
		t.Error("bozuk özellikle kalem yazıldı")
	}
}

// Özellik yazma ucu da aynı sınamadan geçiyor: üç handler aynı yerden
// geçmezse bir uçtan bozuk sayı sızardı.
func TestSetItemAttributesValidatesNumber(t *testing.T) {
	existing := item(t, "kalem-1", "A4 top", "AK-000001", unitPiece)
	repo := newFakeItemRepo(existing)
	h := command.NewSetItemAttributesHandler(repo)

	_, err := h.Handle(context.Background(), &command.SetItemAttributesRequest{
		ItemID: "kalem-1", SellerID: sellerID,
		Attributes: []application.AttributeResponse{
			{Key: "A4 Adedi", Value: "yüz", ValueType: "number"},
		},
	})
	expectCode(t, err, "catalog.attribute_number_invalid", "sayı olmayan özellik değeri")

	out, err := h.Handle(context.Background(), &command.SetItemAttributesRequest{
		ItemID: "kalem-1", SellerID: sellerID,
		Attributes: []application.AttributeResponse{
			{Key: "A4 Adedi", Value: "100", ValueType: "number"},
		},
	})
	if err != nil {
		t.Fatalf("geçerli sayı özelliği reddedildi: %v", err)
	}
	// Tür yanıtta da dönüyor: ekran kutuyu sayı olarak çizmek zorunda.
	if len(*out) != 1 || (*out)[0].ValueType != "number" {
		t.Errorf("yanıt türü taşımıyor: %+v", *out)
	}
}

// expectedQuantity, bir metni Quantity'ye çevirir. Testler beklenen değeri
// ham tam sayı olarak yazmıyor: 100 -> 100000000 okunmuyor.
func expectedQuantity(t *testing.T, s string) domain.Quantity {
	t.Helper()
	q, err := domain.ParseQuantity(s)
	if err != nil {
		t.Fatalf("%q miktar olarak okunamadı: %v", s, err)
	}
	return q
}

// ── Kalem sil ─────────────────────────────────────────────────────────────

// Hiç kullanılmamış kalem gerçekten siliniyor; özellikleri de gidiyor.
func TestDeleteItemRemovesUnusedItem(t *testing.T) {
	it := item(t, "it-sil", "Boş Kalem", "BOS-001", unitPiece)
	repo := newFakeItemRepo(it)
	repo.attrs[it.ID] = []domain.Attribute{{Key: "renk", Value: "mavi"}}
	comp := newFakeCompositionRepo()

	h := command.NewDeleteItemHandler(repo, comp, &fakeProductionRepo{}, &fakeProductRepo{})
	if _, err := h.Handle(context.Background(), &command.DeleteItemRequest{
		ItemID: it.ID, SellerID: sellerID,
	}); err != nil {
		t.Fatalf("silme reddedildi: %v", err)
	}

	if repo.deletedItem != it.ID {
		t.Errorf("silinen kalem %q, %q bekleniyordu", repo.deletedItem, it.ID)
	}
	if _, present := repo.items[it.ID]; present {
		t.Error("kalem silindikten sonra hâlâ depoda")
	}
	if _, present := repo.attrs[it.ID]; present {
		t.Error("kalemin özellikleri silinmemiş")
	}
}

// GEÇMİŞ ÜRETİM KAYDINDA DONMUŞ BİLEŞEN SİLİNMİYOR.
//
// Canlı reçete engelinden ayrı bir engel: reçete satırı düzeltilebiliyor,
// olmuş bir üretimin dondurulmuş kopyası düzeltilemiyor. Engel yokken
// silme doğrudan veritabanına gidiyor, yabancı anahtar patlıyor ve
// kullanıcı "beklenmeyen bir hata oluştu" görüyordu.
func TestDeleteItemRejectsComponentFrozenInProduction(t *testing.T) {
	it := item(t, "it-donmus", "A4 Kağıdı", "A4-001", unitPiece)
	repo := newFakeItemRepo(it)

	// ONAY BAYRAĞI AÇIK: kullanıcı hareket geçmişinin gitmesini
	// onaylamış olsa bile bu engel kalkmıyor — gidecek olan BAŞKA bir
	// kalemin geçmişi.
	h := command.NewDeleteItemHandler(repo, newFakeCompositionRepo(),
		&fakeProductionRepo{frozenProducedNames: []string{"Korbel Çöp Poşeti"}},
		&fakeProductRepo{})
	_, err := h.Handle(context.Background(), &command.DeleteItemRequest{
		ItemID: it.ID, SellerID: sellerID, Force: true,
	})
	expectCode(t, err, "catalog.item_frozen_in_production",
		"geçmiş üretimde donmuş bileşen")

	if _, present := repo.items[it.ID]; !present {
		t.Error("reddedilen silmede kalem yine de gitmiş")
	}
}

// Kalemin KENDİ üretim kayıtları engel değil: kalemle birlikte gidiyorlar.
func TestDeleteItemAllowsOwnProductionRecords(t *testing.T) {
	it := item(t, "it-uretilen", "Korbel Çöp Poşeti", "KRB-001", unitPiece)
	repo := newFakeItemRepo(it)
	repo.itemsWithMovements[it.ID] = true

	h := command.NewDeleteItemHandler(repo, newFakeCompositionRepo(),
		&fakeProductionRepo{}, &fakeProductRepo{})
	if _, err := h.Handle(context.Background(), &command.DeleteItemRequest{
		ItemID: it.ID, SellerID: sellerID, Force: true,
	}); err != nil {
		t.Fatalf("üretilmiş kalemin silinmesi reddedildi: %v", err)
	}
	if _, present := repo.items[it.ID]; present {
		t.Error("kalem silindikten sonra hâlâ depoda")
	}
}

// Hareketi olan kalem silinmiyor: eldeki miktarın geçmişi korunuyor.
func TestDeleteItemRejectsItemWithMovements(t *testing.T) {
	it := item(t, "it-hrk", "Hareketli Kalem", "HRK-001", unitPiece)
	repo := newFakeItemRepo(it)
	repo.itemsWithMovements[it.ID] = true

	h := command.NewDeleteItemHandler(repo, newFakeCompositionRepo(), &fakeProductionRepo{}, &fakeProductRepo{})
	_, err := h.Handle(context.Background(), &command.DeleteItemRequest{
		ItemID: it.ID, SellerID: sellerID,
	})
	expectCode(t, err, "catalog.item_has_movements", "hareketi olan kalem")

	if _, present := repo.items[it.ID]; !present {
		t.Error("reddedilen silmede kalem yine de gitmiş")
	}
}

// Başka bir kalemin içeriğinde geçen kalem silinmiyor ve hata mesajı o
// kalemin ADINI taşıyor.
func TestDeleteItemRejectsItemUsedAsComponent(t *testing.T) {
	it := item(t, "it-a4", "A4 Kağıt", "A4-001", unitPiece)
	repo := newFakeItemRepo(it)
	comp := newFakeCompositionRepo()
	comp.parentNames[it.ID] = []string{"Korbell Poşet"}

	h := command.NewDeleteItemHandler(repo, comp, &fakeProductionRepo{}, &fakeProductRepo{})
	_, err := h.Handle(context.Background(), &command.DeleteItemRequest{
		ItemID: it.ID, SellerID: sellerID,
	})
	expectCode(t, err, "catalog.item_in_use_as_component", "bileşen olarak kullanılan kalem")

	if message := apperr.MessageOf(err); !strings.Contains(message, "Korbell Poşet") {
		t.Errorf("hata mesajı üst kalemin adını taşımıyor: %s", message)
	}
	if _, present := repo.items[it.ID]; !present {
		t.Error("reddedilen silmede kalem yine de gitmiş")
	}
}

// Satıcı kimliği olmadan silme isteği reddediliyor (ADR-0036).
func TestDeleteItemRejectsRequestWithoutSeller(t *testing.T) {
	it := item(t, "it-sah", "Kalem", "SAH-001", unitPiece)
	repo := newFakeItemRepo(it)

	h := command.NewDeleteItemHandler(repo, newFakeCompositionRepo(), &fakeProductionRepo{}, &fakeProductRepo{})
	_, err := h.Handle(context.Background(), &command.DeleteItemRequest{
		ItemID: it.ID,
	})
	expectCode(t, err, "catalog.owner_required", "satıcısız silme")
}

// Başka satıcının kalemi için "bulunamadı" dönüyor; var olduğu sızmıyor.
func TestDeleteItemReportsNotFoundForOtherSeller(t *testing.T) {
	it := item(t, "it-bsk", "Kalem", "BSK-001", unitPiece)
	repo := newFakeItemRepo(it)

	h := command.NewDeleteItemHandler(repo, newFakeCompositionRepo(), &fakeProductionRepo{}, &fakeProductRepo{})
	_, err := h.Handle(context.Background(), &command.DeleteItemRequest{
		ItemID: it.ID, SellerID: "baska-satici",
	})
	expectCode(t, err, "catalog.item_not_found", "başka satıcının kalemi")

	if _, present := repo.items[it.ID]; !present {
		t.Error("başka satıcının isteği kalemi silmiş")
	}
}

// ── Fiş tarihi ────────────────────────────────────────────────────────────

// Başlangıç miktarı verilip TARİH verilmezse açılış fişi BUGÜNE yazılıyor.
//
// Satır formu tarih sormuyor; boş tarih eskiden doğrudan SQL'e gidiyor ve
// "beklenmeyen bir hata oluştu" olarak dönüyordu.
func TestCreateItemDefaultsOpeningDateToToday(t *testing.T) {
	repo := newFakeItemRepo()
	h := command.NewCreateItemHandler(repo, newFakeUnitRepo(), &counterIDGenerator{})

	_, err := h.Handle(context.Background(), &command.CreateItemRequest{
		SellerID: sellerID, Name: "Navigator A4", StockCode: "NAV-001",
		UnitID: unitPiece, ItemType: string(domain.TypeProductionComponent),
		OpeningQuantity: "5",
	})
	if err != nil {
		t.Fatalf("tarihsiz açılış reddedildi: %v", err)
	}
	if repo.openingDocument == nil {
		t.Fatal("açılış fişi yazılmadı")
	}

	today := domain.Today(time.Now())
	if repo.openingDocument.Date != today {
		t.Errorf("açılış tarihi %q, bugün (%q) bekleniyordu",
			repo.openingDocument.Date, today)
	}
}

// Verilen tarih okunamıyorsa istek net bir hatayla reddediliyor.
func TestCreateItemRejectsInvalidOpeningDate(t *testing.T) {
	repo := newFakeItemRepo()
	h := command.NewCreateItemHandler(repo, newFakeUnitRepo(), &counterIDGenerator{})

	_, err := h.Handle(context.Background(), &command.CreateItemRequest{
		SellerID: sellerID, Name: "Navigator A4", StockCode: "NAV-002",
		UnitID: unitPiece, ItemType: string(domain.TypeProductionComponent),
		OpeningQuantity: "5", OpeningDate: "08.12.2026",
	})
	expectCode(t, err, "catalog.document_date_invalid", "bozuk açılış tarihi")

	// Beklenen biçim mesajda: kullanıcı ne yazacağını bilmek zorunda.
	if message := apperr.MessageOf(err); !strings.Contains(message, "YYYY-AA-GG") {
		t.Errorf("hata mesajı beklenen biçimi söylemiyor: %s", message)
	}
}

// ── Açılış düzeltmesi ─────────────────────────────────────────────────────

// "ÖNCEKİ GİRİŞİ DÜZELT": son giriş farkla denkleştiriliyor, deftere
// yeni satır yazılmıyor.
//
// Kullanıcı "yanlış yazmışım" diyor, "saydım" demiyor. Her düzeltme için
// defterde bir satır bırakmak defteri okunmaz hâle getiriyordu.
func TestCorrectingPreviousEntryWritesNoExtraLine(t *testing.T) {
	it := item(t, "kalem-1", "A4", "A4-1", unitPiece)
	repo := newFakeItemRepo(it)
	mov := newFakeMovementRepo()
	mov.openingState = application.OpeningState{
		MovementID: "hrk-1", TotalMovements: 1, Quantity: mustQuantity(t, "10"),
	}
	mov.balances["kalem-1"] = mustQuantity(t, "10")
	h := command.NewUpdateItemHandler(repo, newFakeUnitRepo(), mov, &counterIDGenerator{})

	_, err := h.Handle(context.Background(), &command.UpdateItemRequest{
		ItemID: "kalem-1", SellerID: sellerID,
		Name: "A4", StockCode: "A4-1", UnitID: unitPiece,
		ItemType:        string(domain.TypeProductionComponent),
		OpeningQuantity: "7", QuantityMode: "correct",
	})
	if err != nil {
		t.Fatalf("düzeltme reddedildi: %v", err)
	}
	// 7 - 10 = -3
	if mov.correctedInbound.String() != "-3" {
		t.Errorf("düzeltme farkı %s, -3 bekleniyordu",
			mov.correctedInbound.String())
	}
	if len(mov.writtenMovements) != 0 {
		t.Errorf("%d hareket yazıldı, hiç yazılmamalıydı",
			len(mov.writtenMovements))
	}
	if mov.balances["kalem-1"].String() != "7" {
		t.Errorf("yeni bakiye %s, 7 bekleniyordu",
			mov.balances["kalem-1"].String())
	}
}

// Açılış dışında hareketi olan kalemde eldeki miktar SAYIM FARKIYLA
// düzeltiliyor; açılış satırına dokunulmuyor.
//
// Açılış satırının üstüne yazmak defteri bozuyordu: ekrandaki kutu
// başlangıcı değil ELDEKİ miktarı gösteriyor ve o sayı açılışa yazılınca
// bakiye ikiye katlanıyor.
func TestOnHandCorrectedWithCountAdjustment(t *testing.T) {
	it := item(t, "kalem-1", "A4", "A4-1", unitPiece)
	repo := newFakeItemRepo(it)
	mov := newFakeMovementRepo()
	mov.openingState = application.OpeningState{
		MovementID: "hrk-1", TotalMovements: 2, Quantity: mustQuantity(t, "32"),
	}
	// Defterdeki bakiye 365: açılış 32 + giriş 333.
	mov.balances["kalem-1"] = mustQuantity(t, "365")
	h := command.NewUpdateItemHandler(repo, newFakeUnitRepo(), mov, &counterIDGenerator{})

	if _, err := h.Handle(context.Background(), &command.UpdateItemRequest{
		ItemID: "kalem-1", SellerID: sellerID,
		Name: "A4", StockCode: "A4-1", UnitID: unitPiece,
		ItemType:        string(domain.TypeProductionComponent),
		OpeningQuantity: "400", QuantityMode: "count",
	}); err != nil {
		t.Fatalf("eldeki miktar düzeltmesi reddedildi: %v", err)
	}

	// AÇILIŞ SATIRINA DOKUNULMADI.
	if mov.correctedOpening != "" {
		t.Error("açılış satırı değiştirildi")
	}
	if len(mov.writtenMovements) != 1 {
		t.Fatalf("%d hareket yazıldı, 1 bekleniyordu",
			len(mov.writtenMovements))
	}
	diff := mov.writtenMovements[0]
	if diff.Kind != domain.KindCountAdjustment {
		t.Errorf("hareket türü %q, count_adjustment bekleniyordu", diff.Kind)
	}
	// 400 - 365 = 35
	if diff.Quantity.String() != "35" {
		t.Errorf("sayım farkı %s, 35 bekleniyordu", diff.Quantity.String())
	}
	if mov.balances["kalem-1"].String() != "400" {
		t.Errorf("yeni bakiye %s, 400 bekleniyordu",
			mov.balances["kalem-1"].String())
	}
}

// Eldeki miktar AZALTILIRSA sayım farkı eksi yazılıyor.
func TestLoweringOnHandWritesNegativeCountAdjustment(t *testing.T) {
	it := item(t, "kalem-1", "A4", "A4-1", unitPiece)
	repo := newFakeItemRepo(it)
	mov := newFakeMovementRepo()
	mov.openingState = application.OpeningState{
		MovementID: "hrk-1", TotalMovements: 2, Quantity: mustQuantity(t, "32"),
	}
	mov.balances["kalem-1"] = mustQuantity(t, "365")
	h := command.NewUpdateItemHandler(repo, newFakeUnitRepo(), mov, &counterIDGenerator{})

	if _, err := h.Handle(context.Background(), &command.UpdateItemRequest{
		ItemID: "kalem-1", SellerID: sellerID,
		Name: "A4", StockCode: "A4-1", UnitID: unitPiece,
		ItemType:        string(domain.TypeProductionComponent),
		OpeningQuantity: "300", QuantityMode: "count",
	}); err != nil {
		t.Fatalf("eldeki miktar düzeltmesi reddedildi: %v", err)
	}
	if mov.writtenMovements[0].Quantity.String() != "-65" {
		t.Errorf("sayım farkı %s, -65 bekleniyordu",
			mov.writtenMovements[0].Quantity.String())
	}
}

// Değişmeyen eldeki miktar HİÇBİR hareket yazmıyor.
//
// Ekran bütün alanları geri gönderiyor ve eldeki miktar da aralarında.
func TestUnchangedOnHandWritesNoMovement(t *testing.T) {
	it := item(t, "kalem-1", "A4", "A4-1", unitPiece)
	repo := newFakeItemRepo(it)
	mov := newFakeMovementRepo()
	mov.openingState = application.OpeningState{
		MovementID: "hrk-1", TotalMovements: 2, Quantity: mustQuantity(t, "32"),
	}
	mov.balances["kalem-1"] = mustQuantity(t, "365")
	h := command.NewUpdateItemHandler(repo, newFakeUnitRepo(), mov, &counterIDGenerator{})

	if _, err := h.Handle(context.Background(), &command.UpdateItemRequest{
		ItemID: "kalem-1", SellerID: sellerID,
		Name: "A4 Kağıt", StockCode: "A4-1", UnitID: unitPiece,
		ItemType:        string(domain.TypeProductionComponent),
		OpeningQuantity: "365",
	}); err != nil {
		t.Fatalf("kaydetme reddedildi: %v", err)
	}
	if len(mov.writtenMovements) != 0 || mov.correctedOpening != "" {
		t.Error("değişmeyen miktar için hareket yazıldı")
	}
}

// Hiç hareketi olmayan kaleme başlangıç miktarı sonradan yazılabiliyor.
func TestUpdateItemWritesOpeningForItemWithoutMovements(t *testing.T) {
	it := item(t, "kalem-1", "A4", "A4-1", unitPiece)
	repo := newFakeItemRepo(it)
	mov := newFakeMovementRepo()
	mov.openingState = application.OpeningState{} // hiç hareket yok
	h := command.NewUpdateItemHandler(repo, newFakeUnitRepo(), mov, &counterIDGenerator{})

	_, err := h.Handle(context.Background(), &command.UpdateItemRequest{
		ItemID: "kalem-1", SellerID: sellerID,
		Name: "A4", StockCode: "A4-1", UnitID: unitPiece,
		ItemType:        string(domain.TypeProductionComponent),
		OpeningQuantity: "4",
	})
	if err != nil {
		t.Fatalf("açılış yazılamadı: %v", err)
	}
	if mov.writtenDocument == nil {
		t.Fatal("açılış fişi yazılmadı")
	}
	if len(mov.writtenMovements) != 1 {
		t.Fatalf("%d hareket yazıldı, 1 bekleniyordu", len(mov.writtenMovements))
	}
	// Tarih verilmedi: bugüne yazılıyor.
	if mov.writtenDocument.Date != domain.Today(time.Now()) {
		t.Errorf("açılış tarihi %q, bugün bekleniyordu", mov.writtenDocument.Date)
	}
}

// Yanıt, ekranın satırda gösterdiği alanları taşıyor.
func TestUpdateItemResponseCarriesUnitName(t *testing.T) {
	it := item(t, "kalem-1", "A4", "A4-1", unitPiece)
	repo := newFakeItemRepo(it)
	mov := newFakeMovementRepo()
	mov.balances["kalem-1"] = 0
	h := command.NewUpdateItemHandler(repo, newFakeUnitRepo(), mov, &counterIDGenerator{})

	resp, err := h.Handle(context.Background(), &command.UpdateItemRequest{
		ItemID: "kalem-1", SellerID: sellerID,
		Name: "A4", StockCode: "A4-1", UnitID: unitPiece,
		ItemType: string(domain.TypeProductionComponent),
	})
	if err != nil {
		t.Fatalf("güncelleme reddedildi: %v", err)
	}
	// Boş dönerse ekran dolu değerin üstüne boş yazıyor.
	if resp.UnitName == "" {
		t.Error("yanıtta birim adı boş")
	}
}

// ── 14 Tek kalemlik stok hareketi ─────────────────────────────────────────

func setupSingleMovement(t *testing.T) (*fakeItemRepo, *fakeMovementRepo,
	*fakeBrandRepo, *command.CreateItemMovementHandler) {
	t.Helper()
	thread := item(t, "iplik", "İplik 40/1", "IP-401", unitKg)
	items := newFakeItemRepo(thread)
	comp := newFakeCompositionRepo()
	movements := newFakeMovementRepo()
	brands := newFakeBrandRepo()
	brands.brands["marka-nav"] = "Navigator"
	brands.sellerOf["marka-nav"] = sellerID

	documents := command.NewCreateStockDocumentHandler(items, comp, movements,
		newFakeUnitRepo(), brands, &counterIDGenerator{})
	return items, movements, brands, command.NewCreateItemMovementHandler(documents)
}

// Giriş: eldeki miktar artıyor, dondurulan alanlar harekete yazılıyor.
func TestSingleItemReceiptWritesFrozenFields(t *testing.T) {
	items, movements, _, h := setupSingleMovement(t)

	_, err := h.Handle(context.Background(), &command.CreateItemMovementRequest{
		ItemID: "iplik", SellerID: sellerID, Direction: "in",
		Date: "2026-12-09", Quantity: "100", UnitPrice: "12,5",
		SupplierID: "tedarikci-1", SupplierBrandID: "marka-nav",
		SupplierBarcode: "869123", PurchaseURL: "https://x",
		VATRate: "20", Description: "ilk parti",
		ConfirmNegative: true,
	})
	if err != nil {
		t.Fatalf("giriş kaydedilemedi: %v", err)
	}

	if len(movements.writtenMovements) != 1 {
		t.Fatalf("%d hareket yazıldı, 1 bekleniyordu",
			len(movements.writtenMovements))
	}
	m := movements.writtenMovements[0]
	if m.Quantity.String() != "100" {
		t.Errorf("miktar %s, 100 bekleniyordu", m.Quantity.String())
	}
	if m.Kind != domain.KindGoodsReceipt {
		t.Errorf("tür %q, goods_receipt bekleniyordu", m.Kind)
	}
	// Marka KİMLİĞİ değil ADI donduruluyor.
	if m.SupplierBrand != "Navigator" {
		t.Errorf("dondurulan marka %q, Navigator bekleniyordu", m.SupplierBrand)
	}
	if m.SupplierBarcode != "869123" || m.PurchaseURL != "https://x" {
		t.Error("tedarikçi barkodu ya da satın alma linki dondurulmadı")
	}
	if m.Description != "ilk parti" {
		t.Errorf("açıklama %q, \"ilk parti\" bekleniyordu", m.Description)
	}
	if m.VATRate == nil || m.VATRate.String() != "20" {
		t.Error("KDV oranı dondurulmadı")
	}

	// Kalemin alanları da tazeleniyor: aynı istekte, aynı işlemde.
	if len(movements.writtenRefresh) != 1 {
		t.Fatalf("%d tazeleme yazıldı, 1 bekleniyordu",
			len(movements.writtenRefresh))
	}
	refreshed := movements.writtenRefresh[0]
	if refreshed.ItemID != "iplik" || refreshed.BrandID != "marka-nav" ||
		refreshed.SupplierBarcode != "869123" {
		t.Errorf("tazeleme yanlış: %+v", refreshed)
	}
	if refreshed.VATRate == nil || refreshed.VATRate.String() != "20" {
		t.Error("tazelemede KDV oranı yok")
	}
	_ = items
}

// Çıkış: satın alma bilgisi yazılmıyor ve kalemin tanımına dokunulmuyor.
func TestSingleItemIssueWritesNoPurchaseInfo(t *testing.T) {
	_, movements, _, h := setupSingleMovement(t)

	_, err := h.Handle(context.Background(), &command.CreateItemMovementRequest{
		ItemID: "iplik", SellerID: sellerID, Direction: "out",
		Date: "2026-12-09", Quantity: "30", Reason: string(domain.ReasonSale),
		// Gönderilse bile yazılmaması gerekiyor.
		UnitPrice: "99", SupplierID: "tedarikci-1",
		SupplierBrandID: "marka-nav", VATRate: "20",
		ConfirmNegative: true,
	})
	if err != nil {
		t.Fatalf("çıkış kaydedilemedi: %v", err)
	}

	m := movements.writtenMovements[0]
	if !m.Quantity.IsNegative() {
		t.Errorf("çıkış miktarı %s, eksi bekleniyordu", m.Quantity.String())
	}
	if m.Kind != domain.KindIssue {
		t.Errorf("tür %q, issue bekleniyordu", m.Kind)
	}
	if m.Reason != domain.ReasonSale {
		t.Errorf("sebep %q, sale bekleniyordu", m.Reason)
	}
	if m.UnitPrice != nil || m.SupplierID != "" || m.SupplierBrand != "" ||
		m.VATRate != nil {
		t.Error("çıkış hareketi satın alma bilgisi taşıyor")
	}
	// Kalemin tanımına DOKUNULMUYOR.
	if len(movements.writtenRefresh) != 0 {
		t.Errorf("%d tazeleme yazıldı, çıkışta hiç olmamalı",
			len(movements.writtenRefresh))
	}
}

// Fire sebebi FİRE fişi doğuruyor; çıkış fişi değil.
func TestScrapReasonCreatesScrapDocument(t *testing.T) {
	_, movements, _, h := setupSingleMovement(t)

	_, err := h.Handle(context.Background(), &command.CreateItemMovementRequest{
		ItemID: "iplik", SellerID: sellerID, Direction: "out",
		Date: "2026-12-09", Quantity: "5", Reason: string(domain.ReasonTorn),
		ConfirmNegative: true,
	})
	if err != nil {
		t.Fatalf("fire kaydedilemedi: %v", err)
	}
	if movements.writtenDocument.Kind != domain.DocumentScrap {
		t.Errorf("fiş türü %q, scrap bekleniyordu", movements.writtenDocument.Kind)
	}
	if movements.writtenMovements[0].Kind != domain.KindScrap {
		t.Errorf("hareket türü %q, scrap bekleniyordu",
			movements.writtenMovements[0].Kind)
	}
}

// Yazma başarısız olursa ne hareket ne de kalem tazelemesi kalıyor.
func TestSingleItemMovementLeavesNothingOnWriteFailure(t *testing.T) {
	_, movements, _, h := setupSingleMovement(t)
	movements.writeError = errors.New("veritabanı düştü")

	_, err := h.Handle(context.Background(), &command.CreateItemMovementRequest{
		ItemID: "iplik", SellerID: sellerID, Direction: "in",
		Date: "2026-12-09", Quantity: "100", SupplierBarcode: "869123",
		ConfirmNegative: true,
	})
	if err == nil {
		t.Fatal("yazma hatası geçti")
	}
	if len(movements.balances) != 0 {
		t.Error("yazma başarısızken bakiye değişti")
	}
}

// ADR-0036: satıcı kimliği olmadan ve başka satıcının kalemiyle çalışmıyor.
func TestSingleItemMovementChecksRecordOwnership(t *testing.T) {
	_, _, _, h := setupSingleMovement(t)
	ctx := context.Background()

	_, err := h.Handle(ctx, &command.CreateItemMovementRequest{
		ItemID: "iplik", Direction: "in", Quantity: "10",
	})
	expectCode(t, err, "catalog.owner_required", "satıcı kimliği yok")

	_, err = h.Handle(ctx, &command.CreateItemMovementRequest{
		SellerID: "baska-satici", ItemID: "iplik", Direction: "in",
		Date: "2026-12-09", Quantity: "10", ConfirmNegative: true,
	})
	expectCode(t, err, "catalog.item_not_found", "başka satıcının kalemi")
}

// ── 14 Hareket düzeltme ───────────────────────────────────────────────────

func setupCorrection(t *testing.T) (*fakeMovementRepo,
	*command.CorrectMovementHandler) {
	t.Helper()
	thread := item(t, "iplik", "İplik 40/1", "IP-401", unitKg)
	items := newFakeItemRepo(thread)
	movements := newFakeMovementRepo()
	brands := newFakeBrandRepo()
	brands.brands["marka-lutex"] = "Lutex"
	brands.sellerOf["marka-lutex"] = sellerID

	movements.movements["hareket-1"] = &domain.StockMovement{
		ID: "hareket-1", SellerID: sellerID, DocumentID: "fis-1",
		ItemID: "iplik", Kind: domain.KindGoodsReceipt,
		Quantity: mustQuantity(t, "100"), SupplierBrand: "Navigator",
	}
	return movements, command.NewCorrectMovementHandler(items, movements,
		brands, &counterIDGenerator{})
}

// Düzeltme iki satır yazıyor ve net etki yalnız yeni miktar kadar.
func TestCorrectionWritesReversalAndNewLineTogether(t *testing.T) {
	movements, h := setupCorrection(t)

	_, err := h.Handle(context.Background(), &command.CorrectMovementRequest{
		MovementID: "hareket-1", SellerID: sellerID,
		Quantity: "10", SupplierBrandID: "marka-lutex",
	})
	if err != nil {
		t.Fatalf("düzeltme yazılamadı: %v", err)
	}

	if movements.writtenReversal == nil || movements.writtenCorrection == nil {
		t.Fatal("ters hareket ya da düzeltme satırı yazılmadı")
	}
	if movements.writtenReversal.Quantity.String() != "-100" {
		t.Errorf("ters hareket %s, -100 bekleniyordu",
			movements.writtenReversal.Quantity.String())
	}
	if movements.writtenCorrection.Quantity.String() != "10" {
		t.Errorf("düzeltme %s, 10 bekleniyordu",
			movements.writtenCorrection.Quantity.String())
	}
	if movements.writtenCorrection.CorrectsMovementID != "hareket-1" {
		t.Error("düzeltme satırı asıl harekete bağlı değil")
	}
	if movements.writtenCorrection.SupplierBrand != "Lutex" {
		t.Errorf("düzeltmenin markası %q, Lutex bekleniyordu",
			movements.writtenCorrection.SupplierBrand)
	}
	// Üç satırın net etkisi: 100 - 100 + 10 = 10.
	if movements.balances["iplik"].String() != "-90" {
		// Asıl hareket sahtede zaten bakiyede DEĞİL; yazılan iki satır
		// -100 + 10 = -90 veriyor. Gerçekte asıl +100 ile toplam 10.
		t.Errorf("yazılan iki satırın toplamı %s, -90 bekleniyordu",
			movements.balances["iplik"].String())
	}
}

// Yazma başarısızsa ne ters hareket ne yeni satır kalıyor: ara durum yok.
func TestCorrectionLeavesNoPartialState(t *testing.T) {
	movements, h := setupCorrection(t)
	movements.writeError = errors.New("veritabanı düştü")

	_, err := h.Handle(context.Background(), &command.CorrectMovementRequest{
		MovementID: "hareket-1", SellerID: sellerID, Quantity: "10",
	})
	if err == nil {
		t.Fatal("yazma hatası geçti")
	}
	if _, exists := movements.movements["hareket-2"]; exists {
		t.Error("yazma başarısızken ters hareket defterde kaldı")
	}
	if movements.balances["iplik"] != 0 {
		t.Errorf("yazma başarısızken bakiye değişti: %s",
			movements.balances["iplik"].String())
	}
}

// Kapanmış hareket düzeltilemiyor; mesaj ne yapılacağını söylüyor.
func TestClosedMovementCannotBeCorrected(t *testing.T) {
	movements, h := setupCorrection(t)
	// Asıl hareketi kapatan bir ters hareket defterde.
	movements.movements["hareket-2"] = &domain.StockMovement{
		ID: "hareket-2", SellerID: sellerID, DocumentID: "fis-1",
		ItemID: "iplik", Kind: domain.KindReversal,
		Quantity: mustQuantity(t, "-100"), ReversesMovementID: "hareket-1",
	}

	_, err := h.Handle(context.Background(), &command.CorrectMovementRequest{
		MovementID: "hareket-1", SellerID: sellerID, Quantity: "10",
	})
	expectCode(t, err, "catalog.movement_already_corrected",
		"kapanmış hareketi düzeltme")
}

// Çıkışın düzeltmesi de çıkış: kullanıcı ekrana eksi sayı yazmıyor.
func TestCorrectionKeepsIssueDirection(t *testing.T) {
	movements, h := setupCorrection(t)
	movements.movements["hareket-9"] = &domain.StockMovement{
		ID: "hareket-9", SellerID: sellerID, DocumentID: "fis-2",
		ItemID: "iplik", Kind: domain.KindIssue,
		Quantity: mustQuantity(t, "-30"), Reason: domain.ReasonSale,
	}

	_, err := h.Handle(context.Background(), &command.CorrectMovementRequest{
		MovementID: "hareket-9", SellerID: sellerID, Quantity: "5",
		Reason: string(domain.ReasonSale),
	})
	if err != nil {
		t.Fatalf("çıkış düzeltmesi yazılamadı: %v", err)
	}
	if movements.writtenCorrection.Quantity.String() != "-5" {
		t.Errorf("düzeltme %s, -5 bekleniyordu",
			movements.writtenCorrection.Quantity.String())
	}
	// Çıkışın düzeltmesi kalemin tanımını tazelemiyor.
	if len(movements.writtenRefresh) != 0 {
		t.Error("çıkış düzeltmesi kalemin alanlarını tazeledi")
	}
}

// Elle girilmeyen hareket düzeltilemiyor: satışın ve üretimin kaynağı
// başka bir kayıt.
func TestNonManualMovementCannotBeCorrected(t *testing.T) {
	movements, h := setupCorrection(t)
	movements.movements["hareket-satis"] = &domain.StockMovement{
		ID: "hareket-satis", SellerID: sellerID, DocumentID: "fis-3",
		ItemID: "iplik", Kind: domain.KindSale, Quantity: mustQuantity(t, "-2"),
	}

	_, err := h.Handle(context.Background(), &command.CorrectMovementRequest{
		MovementID: "hareket-satis", SellerID: sellerID, Quantity: "1",
	})
	expectCode(t, err, "catalog.movement_kind_invalid", "satış hareketini düzeltme")
}

// ADR-0036: düzeltme de satıcı kimliğiyle çalışıyor.
func TestCorrectionChecksRecordOwnership(t *testing.T) {
	_, h := setupCorrection(t)
	ctx := context.Background()

	_, err := h.Handle(ctx, &command.CorrectMovementRequest{
		MovementID: "hareket-1", Quantity: "10",
	})
	expectCode(t, err, "catalog.owner_required", "satıcı kimliği yok")

	_, err = h.Handle(ctx, &command.CorrectMovementRequest{
		MovementID: "hareket-1", SellerID: "baska-satici", Quantity: "10",
	})
	expectCode(t, err, "catalog.item_not_found", "başka satıcının hareketi")
}

// Tarih verilmezse BUGÜN yazılıyor: ekran tarih sormuyor.
func TestSingleItemMovementDefaultsDateToToday(t *testing.T) {
	_, movements, _, h := setupSingleMovement(t)

	_, err := h.Handle(context.Background(), &command.CreateItemMovementRequest{
		ItemID: "iplik", SellerID: sellerID, Direction: "in",
		Quantity: "10", SupplierID: "tedarikci-1", ConfirmNegative: true,
	})
	if err != nil {
		t.Fatalf("tarihsiz giriş reddedildi: %v", err)
	}
	today := domain.Today(time.Now())
	if movements.writtenDocument.Date != today {
		t.Errorf("fiş tarihi %q, %q bekleniyordu",
			movements.writtenDocument.Date, today)
	}
}

// Açılış hareketi GERİ ALINAMIYOR: defterin başlangıç noktası.
func TestOpeningMovementCannotBeReversed(t *testing.T) {
	movements := newFakeMovementRepo()
	movements.movements["acilis-1"] = &domain.StockMovement{
		ID: "acilis-1", SellerID: sellerID, DocumentID: "fis-1",
		ItemID: "iplik", Kind: domain.KindOpening, Quantity: mustQuantity(t, "32"),
	}
	h := command.NewReverseMovementHandler(movements, &counterIDGenerator{})

	_, err := h.Handle(context.Background(), &command.ReverseMovementRequest{
		MovementID: "acilis-1", SellerID: sellerID,
	})
	expectCode(t, err, "catalog.opening_not_reversible", "açılışı geri alma")
	if movements.writtenSingle != nil {
		t.Error("açılış için ters hareket yazıldı")
	}
}

// Açılış hareketi DÜZELTİLEMİYOR: düzeltme de onu kapatıyor.
func TestOpeningMovementCannotBeCorrected(t *testing.T) {
	movements, h := setupCorrection(t)
	movements.movements["acilis-1"] = &domain.StockMovement{
		ID: "acilis-1", SellerID: sellerID, DocumentID: "fis-1",
		ItemID: "iplik", Kind: domain.KindOpening, Quantity: mustQuantity(t, "32"),
	}

	_, err := h.Handle(context.Background(), &command.CorrectMovementRequest{
		MovementID: "acilis-1", SellerID: sellerID, Quantity: "40",
	})
	expectCode(t, err, "catalog.opening_not_reversible", "açılışı düzeltme")
	if movements.writtenCorrection != nil || movements.writtenReversal != nil {
		t.Error("açılış için düzeltme yazıldı")
	}
}

// ── 14 Giriş türü: üretim mi tedarik mi ──────────────────────────────────

func setupRecipe(t *testing.T) (*fakeCompositionRepo, *fakeMovementRepo,
	*command.CreateItemMovementHandler) {
	t.Helper()
	bag := item(t, "poset", "Korbell Çöp Poşeti", "KRB9M", unitPiece)
	reel := item(t, "bobin", "35cm Poşet Bobini", "BOB-35", unitKg)
	items := newFakeItemRepo(bag, reel)
	comp := newFakeCompositionRepo()
	comp.names = map[string]string{"poset": "Korbell Çöp Poşeti",
		"bobin": "35cm Poşet Bobini"}
	// Poşetin reçetesi var: adet başına 0,03 kg bobin.
	comp.rows["poset"] = []application.ComponentLineView{{
		ComponentItemID: "bobin", ComponentName: "35cm Poşet Bobini",
		Quantity: "0,03", UnitName: "kg",
	}}
	movements := newFakeMovementRepo()
	documents := command.NewCreateStockDocumentHandler(items, comp, movements,
		newFakeUnitRepo(), newFakeBrandRepo(), &counterIDGenerator{})
	return comp, movements, command.NewCreateItemMovementHandler(documents)
}

// TEDARİK: reçetesi olsa bile bileşenlere DOKUNULMUYOR.
//
// Eski davranış reçetenin varlığından üretim çıkarıyordu ve bileşenler
// sessizce eksiliyordu. Bir kalemin reçetesi olması onu her girişte
// ÜRETTİĞİMİZ anlamına gelmiyor.
func TestSupplyReceiptLeavesComponentsAlone(t *testing.T) {
	_, movements, h := setupRecipe(t)

	_, err := h.Handle(context.Background(), &command.CreateItemMovementRequest{
		ItemID: "poset", SellerID: sellerID, Direction: "in",
		EntryKind: "supply", Date: "2026-12-10", Quantity: "100",
		SupplierID: "tedarikci-1", ConfirmNegative: true,
	})
	if err != nil {
		t.Fatalf("tedarik girişi reddedildi: %v", err)
	}
	if len(movements.writtenProductions) != 0 {
		t.Error("tedarik girişi üretim kaydı doğurdu")
	}
	if movements.balances["bobin"] != 0 {
		t.Errorf("bileşen bakiyesi %s, dokunulmaması bekleniyordu",
			movements.balances["bobin"].String())
	}
	if movements.balances["poset"].String() != "100" {
		t.Errorf("poşet bakiyesi %s, 100 bekleniyordu",
			movements.balances["poset"].String())
	}
}

// ÜRETİM: üretim kaydı doğuyor ama BİLEŞEN DÜŞMÜYOR.
//
// Bileşenin stoğu sipariş geldikçe düşüyor; üretim her zaman olmuyor ve
// ikisinde birden düşürülse aynı tüketim iki kez sayılırdı. Tüketim
// bilgisi kaydın dondurulmuş kopyasında duruyor.
func TestProductionReceiptDoesNotConsumeComponents(t *testing.T) {
	_, movements, h := setupRecipe(t)

	_, err := h.Handle(context.Background(), &command.CreateItemMovementRequest{
		ItemID: "poset", SellerID: sellerID, Direction: "in",
		EntryKind: "production", Date: "2026-12-10", Quantity: "100",
		SupplierID: "tedarikci-1", ConfirmNegative: true,
	})
	if err != nil {
		t.Fatalf("üretim girişi reddedildi: %v", err)
	}
	if len(movements.writtenProductions) != 1 {
		t.Fatalf("%d üretim kaydı, 1 bekleniyordu",
			len(movements.writtenProductions))
	}
	// Bileşen bakiyesi DEĞİŞMİYOR.
	if movements.balances["bobin"] != 0 {
		t.Errorf("bileşen bakiyesi %s, dokunulmaması bekleniyordu",
			movements.balances["bobin"].String())
	}
	// Tüketim bilgisi dondurulmuş kopyada duruyor.
	rec := movements.writtenProductions[0].Record
	if len(rec.Components) != 1 || rec.Components[0].TotalQuantity.String() != "3" {
		t.Errorf("dondurulmuş kopya yanlış: %+v", rec.Components)
	}
}

// Giriş türü VERİLMEZSE tedarik sayılıyor: kimsenin bileşeni sessizce
// eksilmiyor.
func TestReceiptDefaultsToSupplyWhenKindMissing(t *testing.T) {
	_, movements, h := setupRecipe(t)

	_, err := h.Handle(context.Background(), &command.CreateItemMovementRequest{
		ItemID: "poset", SellerID: sellerID, Direction: "in",
		Date: "2026-12-10", Quantity: "100",
		SupplierID: "tedarikci-1", ConfirmNegative: true,
	})
	if err != nil {
		t.Fatalf("giriş reddedildi: %v", err)
	}
	if len(movements.writtenProductions) != 0 {
		t.Error("tür verilmeyince üretim sayıldı")
	}
}

// Üretim maliyeti ÜRETİM KAYDINA yazılıyor, satın alma fiyatına değil.
func TestProductionCostWrittenToRecord(t *testing.T) {
	_, movements, h := setupRecipe(t)

	_, err := h.Handle(context.Background(), &command.CreateItemMovementRequest{
		ItemID: "poset", SellerID: sellerID, Direction: "in",
		EntryKind: "production", Date: "2026-12-10", Quantity: "100",
		ProductionCost: "2,50",
		SupplierID:     "tedarikci-1", ConfirmNegative: true,
	})
	if err != nil {
		t.Fatalf("üretim girişi reddedildi: %v", err)
	}
	if len(movements.writtenProductions) != 1 {
		t.Fatalf("%d üretim kaydı, 1 bekleniyordu",
			len(movements.writtenProductions))
	}
	record := movements.writtenProductions[0].Record
	if record.UnitCost == nil || record.UnitCost.String() != "2.5" {
		t.Errorf("üretim maliyeti %v, 2.5 bekleniyordu", record.UnitCost)
	}
}

// Maliyet verilmezse KALEMDEKİ varsayılan kullanılıyor.
func TestProductionCostFallsBackToItemDefault(t *testing.T) {
	bag := item(t, "poset", "Korbell Çöp Poşeti", "KRB9M", unitPiece)
	price, err := domain.ParseMoney("1,80")
	if err != nil {
		t.Fatalf("fiyat okunamadı: %v", err)
	}
	bag.ProductionCost = &price

	items := newFakeItemRepo(bag)
	comp := newFakeCompositionRepo()
	comp.names = map[string]string{"poset": "Korbell Çöp Poşeti"}
	comp.rows["poset"] = []application.ComponentLineView{{
		ComponentItemID: "bobin", ComponentName: "35cm Poşet Bobini",
		Quantity: "0,03", UnitName: "kg",
	}}
	movements := newFakeMovementRepo()
	documents := command.NewCreateStockDocumentHandler(items, comp, movements,
		newFakeUnitRepo(), newFakeBrandRepo(), &counterIDGenerator{})
	h := command.NewCreateItemMovementHandler(documents)

	if _, err := h.Handle(context.Background(),
		&command.CreateItemMovementRequest{
			ItemID: "poset", SellerID: sellerID, Direction: "in",
			EntryKind: "production", Date: "2026-12-10", Quantity: "10",
			SupplierID: "tedarikci-1", ConfirmNegative: true,
		}); err != nil {
		t.Fatalf("üretim girişi reddedildi: %v", err)
	}
	record := movements.writtenProductions[0].Record
	if record.UnitCost == nil || record.UnitCost.String() != "1.8" {
		t.Errorf("üretim maliyeti %v, kalemdeki 1.8 bekleniyordu",
			record.UnitCost)
	}
}

// TEDARİK girişinde üretim maliyeti okunmuyor: orada ödenen para birim
// maliyetidir.
func TestSupplyReceiptWritesNoProductionCost(t *testing.T) {
	_, movements, h := setupRecipe(t)

	if _, err := h.Handle(context.Background(),
		&command.CreateItemMovementRequest{
			ItemID: "poset", SellerID: sellerID, Direction: "in",
			EntryKind: "supply", Date: "2026-12-10", Quantity: "100",
			ProductionCost: "2,50",
			SupplierID:     "tedarikci-1", ConfirmNegative: true,
		}); err != nil {
		t.Fatalf("tedarik girişi reddedildi: %v", err)
	}
	if len(movements.writtenProductions) != 0 {
		t.Error("tedarik girişi üretim kaydı doğurdu")
	}
}

// ÜRÜNE BAĞLI KALEM SİLİNMİYOR (ADR-0043).
//
// Kalem silinirse ürün "bilinmeyen bir maldan satılıyor" demeye başlıyor
// ve stoğu okunamaz hâle geliyor. Onay bayrağı bu engeli KALDIRMIYOR:
// Force hareket geçmişinin gitmesini onaylıyor, başka bir kaydın
// bozulmasını değil.
func TestDeleteItemRejectsItemBoundToProduct(t *testing.T) {
	it := item(t, "it-urun", "Bebek bezi 2 numara", "BEZ-2", unitPiece)
	repo := newFakeItemRepo(it)

	h := command.NewDeleteItemHandler(repo, newFakeCompositionRepo(),
		&fakeProductionRepo{},
		&fakeProductRepo{boundProducts: map[string][]string{
			it.ID: {"Sleepy Islak Mendil 30'lu"},
		}})
	_, err := h.Handle(context.Background(), &command.DeleteItemRequest{
		ItemID: it.ID, SellerID: sellerID, Force: true,
	})
	expectCode(t, err, "catalog.item_bound_to_product", "ürüne bağlı kalem")

	if _, present := repo.items[it.ID]; !present {
		t.Error("reddedilen silmede kalem yine de gitmiş")
	}
}

// ── Ürün komutları (ADR-0043) ─────────────────────────────────────────────

// Ürün açılırken KALEM SAHİPLİĞİ denetleniyor: başka satıcının kalemi
// bağlanabilseydi ürünün stoğu bizim olmayan bir defterden okunurdu.
func TestCreateProductRejectsOtherSellersItem(t *testing.T) {
	it := item(t, "it-1", "Bebek bezi", "BEZ-1", unitPiece)
	repo := newFakeItemRepo(it)
	h := command.NewCreateProductHandler(&fakeProductRepo{}, repo,
		&fakeProductCategoryRepo{}, &fakeCategorySettingsRepo{}, nil, nil, &counterIDGenerator{})

	_, err := h.Handle(context.Background(), withProductDefaults(command.CreateProductRequest{
		SellerID: sellerID, Title: "Bebek Bezi 2 Numara",
		Variants: []command.ProductVariantInput{{
			Items: []command.ProductItemInput{
				{ItemID: "baskasinin", Quantity: "1"}},
		}},
	}))
	expectCode(t, err, "catalog.item_not_found", "başka satıcının kalemi")
}

// Bağsız ürün reddediliyor: hangi maldan satıldığı bilinmiyor ve stoğu
// okunamıyor.
func TestCreateProductRejectsMissingItemLinks(t *testing.T) {
	h := command.NewCreateProductHandler(&fakeProductRepo{}, newFakeItemRepo(),
		&fakeProductCategoryRepo{}, &fakeCategorySettingsRepo{}, nil, nil, &counterIDGenerator{})
	_, err := h.Handle(context.Background(), withProductDefaults(command.CreateProductRequest{
		SellerID: sellerID, Title: "Ürün",
	}))
	expectCode(t, err, "catalog.product_item_required", "bağsız ürün")
}

// Satış fiyatı ve KDV BOŞ geçilebiliyor: fiyat sonra kararlaştırılabiliyor
// ve sıfır ile "henüz belli değil" aynı şey değil.
func TestCreateProductAllowsEmptyPrice(t *testing.T) {
	it := item(t, "it-1", "Bebek bezi", "BEZ-1", unitPiece)
	categories := &fakeProductCategoryRepo{}
	categories.add(sellerID, "kat-1", "Bebek")
	h := command.NewCreateProductHandler(&fakeProductRepo{}, newFakeItemRepo(it),
		categories, &fakeCategorySettingsRepo{}, nil, nil, &counterIDGenerator{})

	v, err := h.Handle(context.Background(), withProductDefaults(command.CreateProductRequest{
		SellerID: sellerID, Title: "Bebek Bezi 2 Numara",
		CategoryID: "kat-1",
		Variants: []command.ProductVariantInput{{
			Items: []command.ProductItemInput{
				{ItemID: it.ID, Quantity: "1"}},
		}},
	}))
	if err != nil {
		t.Fatalf("ürün açılamadı: %v", err)
	}
	if v.SalePrice != "" {
		t.Errorf("satış fiyatı %q, boş bekleniyordu", v.SalePrice)
	}
}

// Kategori verilmişse SAHİPLİĞİ denetleniyor.
func TestCreateProductRejectsOtherSellersCategory(t *testing.T) {
	it := item(t, "it-1", "Bebek bezi", "BEZ-1", unitPiece)
	h := command.NewCreateProductHandler(&fakeProductRepo{}, newFakeItemRepo(it),
		&fakeProductCategoryRepo{}, &fakeCategorySettingsRepo{}, nil, nil, &counterIDGenerator{})

	_, err := h.Handle(context.Background(), withProductDefaults(command.CreateProductRequest{
		SellerID: sellerID, Title: "Ürün", CategoryID: "baskasinin",
		Variants: []command.ProductVariantInput{{
			Items: []command.ProductItemInput{
				{ItemID: it.ID, Quantity: "1"}},
		}},
	}))
	expectCode(t, err, "catalog.item_not_found", "başka satıcının kategorisi")
}

// ── Ürün kategorisi komutları ─────────────────────────────────────────────

// DOLAYLI DÖNGÜ REDDEDİLİYOR: bir kategori kendi alt ağacındaki bir
// kategorinin altına taşınamıyor. Domain bunu yapamıyor — alt ağacı
// bilmek gerekiyor ve o bilgi depoda.
func TestUpdateProductCategoryRejectsIndirectCycle(t *testing.T) {
	repo := &fakeProductCategoryRepo{
		categories: map[string]*domain.ProductCategory{
			"a": {ID: "a", SellerID: sellerID, Name: "A"},
			"b": {ID: "b", SellerID: sellerID, Name: "B", ParentID: "a"},
			"c": {ID: "c", SellerID: sellerID, Name: "C", ParentID: "b"},
		},
		subtree: map[string][]string{"a": {"a", "b", "c"}},
	}
	h := command.NewUpdateProductCategoryHandler(repo)

	_, err := h.Handle(context.Background(), &command.UpdateProductCategoryRequest{
		CategoryID: "a", SellerID: sellerID, Name: "A", ParentID: "c",
	})
	expectCode(t, err, "catalog.product_category_cycle", "dolaylı döngü")
}

// Kategori silme KAÇ ÜRÜNÜN kategorisiz kalacağını söylüyor: onay kutusu
// bu sayıyı yazıyor ve "silinecek" ile "kategorisiz kalacak" karışmıyor.
func TestDeleteProductCategoryCountsOrphanedProducts(t *testing.T) {
	repo := &fakeProductCategoryRepo{
		categories: map[string]*domain.ProductCategory{
			"k": {ID: "k", SellerID: sellerID, Name: "Bebek Bakım"},
		},
		uncategorizedAfterDelete: 3,
	}
	h := command.NewDeleteProductCategoryHandler(repo)

	v, err := h.Handle(context.Background(), &command.DeleteProductCategoryRequest{
		CategoryID: "k", SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("kategori silinemedi: %v", err)
	}
	if v.OrphanedProducts != 3 {
		t.Errorf("kategorisiz kalan %d, 3 bekleniyordu", v.OrphanedProducts)
	}
}

// withProductDefaults, ürün açma isteğinin ZORUNLU alanlarını doldurur.
//
// Beş alan zorunlu: sahip, açıklama, marka, kategori ve en az bir görsel;
// ayrıca en az bir varyant. Testlerin çoğu bunları sınamıyor, o yüzden
// burada bir kez dolduruluyor. Zorunluluğu sınayan test alanı bilerek boş
// bırakıp doğrudan istek kuruyor.
func withProductDefaults(r command.CreateProductRequest) *command.CreateProductRequest {
	if r.OwnerPartnerID == "" {
		r.OwnerPartnerID = r.SellerID
	}
	if r.Description == "" {
		r.Description = "Deneme açıklaması"
	}
	if r.BrandID == "" {
		r.BrandID = "marka-1"
	}
	if len(r.Variants) == 0 {
		r.Variants = []command.ProductVariantInput{{Barcode: ""}}
	}
	if len(r.Images) == 0 {
		r.Images = []command.ProductImageInput{{
			Source: "url", OriginalURL: "https://a/b.jpg",
		}}
	}
	return &r
}

// withProductUpdateDefaults, ürün güncelleme isteğinin zorunlu alanlarını
// doldurur.
func withProductUpdateDefaults(r command.UpdateProductRequest) *command.UpdateProductRequest {
	if r.OwnerPartnerID == "" {
		r.OwnerPartnerID = r.SellerID
	}
	if r.Description == "" {
		r.Description = "Deneme açıklaması"
	}
	if r.BrandID == "" {
		r.BrandID = "marka-1"
	}
	if len(r.Variants) == 0 {
		r.Variants = []command.ProductVariantInput{{Barcode: ""}}
	}
	if len(r.Images) == 0 {
		r.Images = []command.ProductImageInput{{
			Source: "url", OriginalURL: "https://a/b.jpg",
		}}
	}
	return &r
}

// ROL:     INBOUND PORT
//          Query handler'larının testi. Her senaryo bir spec gereksinimine
//          karşılık geliyor; veritabanı kullanılmıyor.
// KALIP:   -

package query_test

import (
	"context"
	"testing"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/application/query"
	"fullentegre/modules/catalog/internal/domain"
	"fullentegre/pkg/apperr"
)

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

func item(t *testing.T, id, name, code string, kind domain.ItemType) *domain.Item {
	t.Helper()
	it, err := domain.NewItem(domain.NewItemRequest{
		ID: id, SellerID: sellerID, Name: name, StockCode: code,
		UnitID: unitKg, Type: string(kind),
	})
	if err != nil {
		t.Fatalf("test kalemi kurulamadı: %v", err)
	}
	return it
}

func mustQuantity(t *testing.T, s string) domain.Quantity {
	t.Helper()
	q, err := domain.ParseQuantity(s)
	if err != nil {
		t.Fatalf("%q okunamadı: %v", s, err)
	}
	return q
}

// ── 5.1 Kalem listesi: sayfalama ve süzgeç ────────────────────────────────

// Tüm satırlar tek istekte çekilmiyor; toplam kayıt sayısı yanıtta.
func TestListItemsPaginates(t *testing.T) {
	repo := newFakeItemRepo()
	for i, name := range []string{"Bobin", "Etiket", "Granül", "İplik", "Kutu"} {
		it := item(t, string(rune('a'+i)), name, name+"-1", domain.TypeProductionComponent)
		repo.items[it.ID] = it
	}
	h := query.NewListItemsHandler(repo)

	resp, err := h.Handle(context.Background(), &query.ListItemsRequest{
		SellerID: sellerID, Limit: 2, Offset: 0,
	})
	if err != nil {
		t.Fatalf("liste alınamadı: %v", err)
	}
	if len(resp.Items) != 2 {
		t.Errorf("%d satır döndü, 2 bekleniyordu", len(resp.Items))
	}
	// Toplam, sayfadaki satır sayısı değil süzgece uyan TÜM kayıt sayısı.
	if resp.Page.Total != 5 {
		t.Errorf("toplam %d, 5 bekleniyordu", resp.Page.Total)
	}
	if resp.Page.Limit != 2 || resp.Page.Offset != 0 {
		t.Errorf("sayfa bilgisi yanlış: %+v", resp.Page)
	}
}

// Limit verilmezse öntanımlı, üst sınır aşılamıyor, eksi offset sıfırlanıyor.
func TestListItemsClampsPageBounds(t *testing.T) {
	repo := newFakeItemRepo()
	h := query.NewListItemsHandler(repo)
	ctx := context.Background()

	if _, err := h.Handle(ctx, &query.ListItemsRequest{SellerID: sellerID}); err != nil {
		t.Fatalf("liste alınamadı: %v", err)
	}
	if repo.lastFilter.Limit != query.DefaultPageSize {
		t.Errorf("limit %d, öntanımlı %d bekleniyordu",
			repo.lastFilter.Limit, query.DefaultPageSize)
	}

	// "limit=100000" ile sayfalama baypas edilemiyor.
	if _, err := h.Handle(ctx, &query.ListItemsRequest{SellerID: sellerID, Limit: 100000}); err != nil {
		t.Fatalf("liste alınamadı: %v", err)
	}
	if repo.lastFilter.Limit != query.MaxPageSize {
		t.Errorf("limit %d, üst sınır %d bekleniyordu",
			repo.lastFilter.Limit, query.MaxPageSize)
	}

	if _, err := h.Handle(ctx, &query.ListItemsRequest{SellerID: sellerID, Offset: -5}); err != nil {
		t.Fatalf("liste alınamadı: %v", err)
	}
	if repo.lastFilter.Offset != 0 {
		t.Errorf("offset %d, 0 bekleniyordu", repo.lastFilter.Offset)
	}
}

func TestListItemsFilters(t *testing.T) {
	repo := newFakeItemRepo(
		item(t, "bobin", "Şeffaf bobin", "BOB-030", domain.TypeProductionComponent),
		item(t, "kutu", "Kargo kutusu", "KTU-1", domain.TypeFulfillmentConsumable),
		item(t, "bicak", "Kesme bıçağı", "BIC-1", domain.TypeOperatingSupply),
		item(t, "bez", "Bebek bezi 2 numara", "BEZ-2", domain.TypeResaleGood),
	)
	h := query.NewListItemsHandler(repo)
	ctx := context.Background()

	// Türe göre.
	resp, err := h.Handle(ctx, &query.ListItemsRequest{
		SellerID: sellerID, ItemType: string(domain.TypeOperatingSupply),
	})
	if err != nil {
		t.Fatalf("liste alınamadı: %v", err)
	}
	if len(resp.Items) != 1 || resp.Items[0].ID != "bicak" {
		t.Errorf("tür süzgeci yanlış: %+v", resp.Items)
	}

	// Ada göre, büyük küçük harf ayırmadan.
	resp, err = h.Handle(ctx, &query.ListItemsRequest{SellerID: sellerID, Search: "bobin"})
	if err != nil {
		t.Fatalf("liste alınamadı: %v", err)
	}
	if len(resp.Items) != 1 || resp.Items[0].ID != "bobin" {
		t.Errorf("ad süzgeci yanlış: %+v", resp.Items)
	}

	// Stok koduna göre.
	resp, err = h.Handle(ctx, &query.ListItemsRequest{SellerID: sellerID, Search: "KTU"})
	if err != nil {
		t.Fatalf("liste alınamadı: %v", err)
	}
	if len(resp.Items) != 1 || resp.Items[0].ID != "kutu" {
		t.Errorf("kod süzgeci yanlış: %+v", resp.Items)
	}

	// AL-SAT BİLEŞENİ süzgeci (ADR-0042). Dördüncü tür eklenmeden önce bu
	// mal "üretim bileşeni" görünüyordu ve süzgeçle ayrılamıyordu.
	resp, err = h.Handle(ctx, &query.ListItemsRequest{
		SellerID: sellerID, ItemType: string(domain.TypeResaleGood),
	})
	if err != nil {
		t.Fatalf("liste alınamadı: %v", err)
	}
	if len(resp.Items) != 1 || resp.Items[0].ID != "bez" {
		t.Errorf("al-sat süzgeci yanlış: %+v", resp.Items)
	}
	// Üretim bileşeni süzgeci al-sat bileşenini GETİRMİYOR.
	resp, err = h.Handle(ctx, &query.ListItemsRequest{
		SellerID: sellerID, ItemType: string(domain.TypeProductionComponent),
	})
	if err != nil {
		t.Fatalf("liste alınamadı: %v", err)
	}
	if len(resp.Items) != 1 || resp.Items[0].ID != "bobin" {
		t.Errorf("üretim süzgeci al-sat getirdi: %+v", resp.Items)
	}

	// Tanımsız tür reddediliyor.
	_, err = h.Handle(ctx, &query.ListItemsRequest{SellerID: sellerID, ItemType: "yari_mamul"})
	expectCode(t, err, "catalog.item_type_invalid", "tanımsız tür süzgeci")
}

// 5.2 · "Eksideki kalemler" süzgeci yalnız sıfırın altındakileri döndürüyor.
func TestNegativeBalanceFilterReturnsOnlyNegatives(t *testing.T) {
	repo := newFakeItemRepo(
		item(t, "bobin", "Bobin", "B-1", domain.TypeProductionComponent),
		item(t, "iplik", "İplik", "I-1", domain.TypeProductionComponent),
		item(t, "kutu", "Kutu", "K-1", domain.TypeFulfillmentConsumable),
	)
	repo.balances["bobin"] = mustQuantity(t, "138,4")
	repo.balances["iplik"] = mustQuantity(t, "-19,4")
	repo.balances["kutu"] = 0
	h := query.NewListItemsHandler(repo)

	resp, err := h.Handle(context.Background(), &query.ListItemsRequest{
		SellerID: sellerID, NegativeOnly: true,
	})
	if err != nil {
		t.Fatalf("liste alınamadı: %v", err)
	}
	if len(resp.Items) != 1 {
		t.Fatalf("%d satır, 1 bekleniyordu: %+v", len(resp.Items), resp.Items)
	}
	if resp.Items[0].ID != "iplik" {
		t.Errorf("eksideki kalem %q, iplik bekleniyordu", resp.Items[0].ID)
	}
	if !resp.Items[0].IsNegative {
		t.Error("eksi bakiye işaretlenmedi")
	}

	// Süzgeçsiz listede sıfır bakiyeli kalem eksi sayılmıyor.
	resp, err = h.Handle(context.Background(), &query.ListItemsRequest{SellerID: sellerID})
	if err != nil {
		t.Fatalf("liste alınamadı: %v", err)
	}
	for _, it := range resp.Items {
		if it.ID == "kutu" && it.IsNegative {
			t.Error("sıfır bakiye eksi sayıldı")
		}
	}
}

// ── 5.3 Kalemi getir ──────────────────────────────────────────────────────

func TestGetItemReturnsDetail(t *testing.T) {
	it := item(t, "bobin", "Şeffaf bobin", "BOB-030", domain.TypeProductionComponent)
	threshold := mustQuantity(t, "50")
	it.LowStockThreshold = &threshold
	it.DefaultSupplierID = "tedarikci-1"

	items := newFakeItemRepo(it)
	items.attrs["bobin"] = []domain.Attribute{{Key: "gramaj", Value: "21 gr"}}
	comp := newFakeCompositionRepo()
	comp.rows["bobin"] = []application.ComponentLineView{{
		ComponentItemID: "granul", ComponentName: "Granül LDPE",
		Quantity: "0,98", UnitName: "kg", Expandable: false,
	}}
	movements := newFakeMovementRepo()
	movements.balances["bobin"] = mustQuantity(t, "30")

	h := query.NewGetItemHandler(items, comp, movements, newFakeUnitRepo(), newFakeSupplierDirectory())
	detail, err := h.Handle(context.Background(), &query.GetItemRequest{
		ItemID: "bobin", SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("kalem getirilemedi: %v", err)
	}

	if detail.Balance != "30" {
		t.Errorf("bakiye %s, 30 bekleniyordu", detail.Balance)
	}
	if detail.UnitName != "kg" {
		t.Errorf("birim adı %q", detail.UnitName)
	}
	if len(detail.Attributes) != 1 || detail.Attributes[0].Key != "gramaj" {
		t.Errorf("özellikler yanlış: %+v", detail.Attributes)
	}
	// Reçetesi olan kalem al-sat değil.
	if !detail.HasRecipe {
		t.Error("reçetesi olan kalem HasRecipe=false döndü")
	}
	// Kritik stok altındaysa işaretleniyor: 30 < 50.
	if !detail.IsBelowThreshold {
		t.Error("kritik stok altı işaretlenmedi")
	}
	// Varsayılan tedarikçinin adı İş ortakları'ndan geldi.
	if detail.DefaultSupplierName != "Plastik A.Ş." {
		t.Errorf("tedarikçi adı %q", detail.DefaultSupplierName)
	}
	// Hareketi yok, birim kilitli değil.
	if detail.UnitLocked {
		t.Error("hareketi olmayan kalemin birimi kilitli göründü")
	}
}

// Reçetesi olmayan kalem al-sat; ayrı bir tip alanı yok.
func TestGetItemMarksResaleItem(t *testing.T) {
	it := item(t, "kutu", "Kargo kutusu", "KTU-1", domain.TypeFulfillmentConsumable)
	items := newFakeItemRepo(it)
	items.withMovements["kutu"] = true
	movements := newFakeMovementRepo()

	h := query.NewGetItemHandler(items, newFakeCompositionRepo(), movements,
		newFakeUnitRepo(), newFakeSupplierDirectory())
	detail, err := h.Handle(context.Background(), &query.GetItemRequest{
		ItemID: "kutu", SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("kalem getirilemedi: %v", err)
	}
	if detail.HasRecipe {
		t.Error("reçetesi olmayan kalem HasRecipe=true döndü")
	}
	if len(detail.Components) != 0 {
		t.Errorf("bileşen listesi boş olmalıydı: %+v", detail.Components)
	}
	// Hareketi var: birim kilitli.
	if !detail.UnitLocked {
		t.Error("hareketi olan kalemin birimi kilitli görünmedi")
	}
}

// ── 5.4 Ağaç açılışı ──────────────────────────────────────────────────────

// Alt seviye yalnız ayrı istekle geliyor; kalem detayı tek seviye döndürüyor.
func TestItemTreeOpensOneLevel(t *testing.T) {
	bag := item(t, "poset", "Poşet", "P-1", domain.TypeProductionComponent)
	reel := item(t, "bobin", "Bobin", "B-1", domain.TypeProductionComponent)
	items := newFakeItemRepo(bag, reel)
	comp := newFakeCompositionRepo()
	// poset -> bobin (açılabilir), bobin -> granul
	comp.rows["poset"] = []application.ComponentLineView{{
		ComponentItemID: "bobin", ComponentName: "Bobin",
		Quantity: "0,021", UnitName: "kg", Expandable: true,
	}}
	comp.rows["bobin"] = []application.ComponentLineView{{
		ComponentItemID: "granul", ComponentName: "Granül",
		Quantity: "0,98", UnitName: "kg", Expandable: false,
	}}

	h := query.NewListComponentChildrenHandler(items, comp)
	ctx := context.Background()

	// Poşetin alt satırı: yalnız bobin, granül YOK.
	rowsP, err := h.Handle(ctx, &query.ListComponentChildrenRequest{
		ItemID: "poset", SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("alt satırlar alınamadı: %v", err)
	}
	rows := *rowsP
	if len(rows) != 1 || rows[0].ComponentItemID != "bobin" {
		t.Fatalf("tek seviye dönmedi: %+v", rows)
	}
	// Ekran hangi satırın açılabildiğini bilmek zorunda.
	if !rows[0].Expandable {
		t.Error("alt seviyesi olan satır açılabilir işaretlenmedi")
	}

	// Bobine inilince granül geliyor.
	rowsP, err = h.Handle(ctx, &query.ListComponentChildrenRequest{
		ItemID: "bobin", SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("alt satırlar alınamadı: %v", err)
	}
	rows = *rowsP
	if len(rows) != 1 || rows[0].ComponentItemID != "granul" {
		t.Fatalf("ikinci seviye yanlış: %+v", rows)
	}
	if rows[0].Expandable {
		t.Error("reçetesi olmayan satır açılabilir işaretlendi")
	}
}

// ── 5.5 Arama ─────────────────────────────────────────────────────────────

// Arama kutusu sınırlı sayıda satır döndürüyor ve satıcıya daraltılmış.
func TestSearchItemsIsLimitedAndScopedToSeller(t *testing.T) {
	repo := newFakeItemRepo()
	for i := 0; i < 30; i++ {
		it := item(t, "k"+string(rune('a'+i)), "Bobin "+string(rune('a'+i)),
			"BOB-"+string(rune('a'+i)), domain.TypeProductionComponent)
		repo.items[it.ID] = it
	}
	// Başka satıcının kalemi.
	otherSellers, err := domain.NewItem(domain.NewItemRequest{
		ID: "yabanci", SellerID: otherSeller, Name: "Bobin yabancı",
		StockCode: "BOB-X", UnitID: unitKg,
		Type: string(domain.TypeProductionComponent),
	})
	if err != nil {
		t.Fatalf("kalem kurulamadı: %v", err)
	}
	repo.items["yabanci"] = otherSellers

	h := query.NewSearchItemsHandler(repo)
	resp, err := h.Handle(context.Background(), &query.SearchItemsRequest{
		SellerID: sellerID, Search: "bobin",
	})
	if err != nil {
		t.Fatalf("arama yapılamadı: %v", err)
	}
	if len(resp.Items) != query.SearchResultLimit {
		t.Errorf("%d sonuç, en fazla %d bekleniyordu",
			len(resp.Items), query.SearchResultLimit)
	}
	for _, it := range resp.Items {
		if it.ID == "yabanci" {
			t.Error("başka satıcının kalemi arama sonucunda göründü")
		}
	}
}

// ── 5.6 Fiş listesi ───────────────────────────────────────────────────────

func TestListStockDocumentsFilters(t *testing.T) {
	movements := newFakeMovementRepo()
	movements.documents["f1"] = &domain.StockDocument{
		ID: "f1", SellerID: sellerID, Kind: domain.DocumentGoodsReceipt,
		Date: "2026-12-06", SupplierID: "tedarikci-1", WaybillNo: "IRS-77",
	}
	movements.documents["f2"] = &domain.StockDocument{
		ID: "f2", SellerID: sellerID, Kind: domain.DocumentScrap, Date: "2026-12-07",
	}
	movements.documents["f3"] = &domain.StockDocument{
		ID: "f3", SellerID: otherSeller, Kind: domain.DocumentGoodsReceipt,
		Date: "2026-12-06", SupplierID: "tedarikci-1",
	}
	h := query.NewListStockDocumentsHandler(movements, newFakeSupplierDirectory())
	ctx := context.Background()

	// Tedarikçiye göre: "bu tedarikçiden hangi kalemler gelmiş".
	resp, err := h.Handle(ctx, &query.ListStockDocumentsRequest{
		SellerID: sellerID, SupplierID: "tedarikci-1",
	})
	if err != nil {
		t.Fatalf("fiş listesi alınamadı: %v", err)
	}
	if len(resp.Documents) != 1 || resp.Documents[0].ID != "f1" {
		t.Errorf("tedarikçi süzgeci yanlış: %+v", resp.Documents)
	}

	// LİSTE TEDARİKÇİ ADINI TAŞIYOR: Sevkiyatlar ekranının Tedarikçi
	// sütunu bu alanı okuyor. Defter yalnız kimliği tutuyor; ad dizinden
	// çözülüyor.
	if resp.Documents[0].SupplierName != "Plastik A.Ş." {
		t.Errorf("tedarikçi adı %q geldi, Plastik A.Ş. bekleniyordu",
			resp.Documents[0].SupplierName)
	}

	// İrsaliye numarasına göre.
	resp, err = h.Handle(ctx, &query.ListStockDocumentsRequest{
		SellerID: sellerID, WaybillNo: "IRS-77",
	})
	if err != nil {
		t.Fatalf("fiş listesi alınamadı: %v", err)
	}
	if len(resp.Documents) != 1 || resp.Documents[0].ID != "f1" {
		t.Errorf("irsaliye süzgeci yanlış: %+v", resp.Documents)
	}

	// Türe göre.
	resp, err = h.Handle(ctx, &query.ListStockDocumentsRequest{
		SellerID: sellerID, Kind: string(domain.DocumentScrap),
	})
	if err != nil {
		t.Fatalf("fiş listesi alınamadı: %v", err)
	}
	if len(resp.Documents) != 1 || resp.Documents[0].ID != "f2" {
		t.Errorf("tür süzgeci yanlış: %+v", resp.Documents)
	}

	// Başka satıcının fişi hiçbir süzgeçte görünmüyor.
	resp, err = h.Handle(ctx, &query.ListStockDocumentsRequest{SellerID: sellerID})
	if err != nil {
		t.Fatalf("fiş listesi alınamadı: %v", err)
	}
	for _, d := range resp.Documents {
		if d.ID == "f3" {
			t.Error("başka satıcının fişi listede göründü")
		}
	}

	// Tanımsız tür reddediliyor.
	_, err = h.Handle(ctx, &query.ListStockDocumentsRequest{
		SellerID: sellerID, Kind: "transfer",
	})
	expectCode(t, err, "catalog.document_kind_invalid", "tanımsız fiş türü süzgeci")
}

// TERS KAYIT FİŞ DETAYINDA SATIR OLARAK GÖRÜNMÜYOR.
//
// Tek hareket geri alınınca ters satır AYNI FİŞE yazılıyor
// (StockMovement.Reverse fiş kimliğini kopyalıyor) ve defter açısından
// doğrusu bu. Ama fiş detayı onu ikinci bir kalem gibi listeliyordu: iki
// kalemlik sevkiyat üç satır gösteriyor ve üçüncüsü ikincinin aynısı
// görünüyordu.
func TestReversalIsNotALineInDocumentDetail(t *testing.T) {
	reel := item(t, "bobin", "Bobin", "B-1", domain.TypeProductionComponent)
	paper := item(t, "kagit", "A4 Kağıt", "A4-1", domain.TypeResaleGood)
	price := domain.Money(250000) // 25,00
	movements := newFakeMovementRepo()
	movements.documents["f1"] = &domain.StockDocument{
		ID: "f1", SellerID: sellerID, Kind: domain.DocumentGoodsReceipt,
		Date: "2026-12-12", SupplierID: "tedarikci-1",
		Lines: []domain.DocumentLine{
			{ItemID: "bobin", Quantity: mustQuantity(t, "50"), UnitPrice: &price,
				MovementKind: domain.KindGoodsReceipt},
			{ItemID: "kagit", Quantity: mustQuantity(t, "44"), UnitPrice: &price,
				MovementKind: domain.KindGoodsReceipt},
			// Kullanıcı kağıt satırını hareket defterinden geri aldı.
			{ItemID: "kagit", Quantity: mustQuantity(t, "-44"), UnitPrice: &price,
				MovementKind: domain.KindReversal},
		},
	}

	h := query.NewGetStockDocumentHandler(movements, newFakeItemRepo(reel, paper),
		newFakeUnitRepo(), newFakeSupplierDirectory())
	detail, err := h.Handle(context.Background(), &query.GetStockDocumentRequest{
		DocumentID: "f1", SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("fiş getirilemedi: %v", err)
	}

	if len(detail.Lines) != 2 {
		t.Fatalf("%d satır geldi, 2 bekleniyordu: %+v",
			len(detail.Lines), detail.Lines)
	}
	for _, s := range detail.Lines {
		if s.Kind == string(domain.KindReversal) {
			t.Errorf("ters kayıt satır olarak listelendi: %+v", s)
		}
	}

	// SAYISI KAYBOLMUYOR: tamamen gizlenirse fiş "iki kalem geldi" diyor,
	// oysa biri geri alınmış.
	if detail.ReversedLineCount != 1 {
		t.Errorf("geri alınan satır sayısı %d, 1 bekleniyordu",
			detail.ReversedLineCount)
	}
}

// Fiş detayında miktar MUTLAK, yön ayrı alanda: kullanıcı eksi sayı görmüyor.
func TestDocumentDetailCarriesDirectionSeparately(t *testing.T) {
	reel := item(t, "bobin", "Bobin", "B-1", domain.TypeProductionComponent)
	price := domain.Money(425000) // 42,50
	movements := newFakeMovementRepo()
	movements.documents["f1"] = &domain.StockDocument{
		ID: "f1", SellerID: sellerID, Kind: domain.DocumentScrap, Date: "2026-12-06",
		Lines: []domain.DocumentLine{{
			ItemID: "bobin", Quantity: mustQuantity(t, "-2,5"),
			Reason: domain.ReasonTorn, UnitPrice: &price,
		}},
	}

	h := query.NewGetStockDocumentHandler(movements, newFakeItemRepo(reel),
		newFakeUnitRepo(), newFakeSupplierDirectory())
	detail, err := h.Handle(context.Background(), &query.GetStockDocumentRequest{
		DocumentID: "f1", SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("fiş getirilemedi: %v", err)
	}
	if len(detail.Lines) != 1 {
		t.Fatalf("%d satır", len(detail.Lines))
	}
	s := detail.Lines[0]
	if s.Quantity != "2.5" {
		t.Errorf("miktar %q, mutlak değer 2.5 bekleniyordu", s.Quantity)
	}
	if s.Inbound {
		t.Error("fire satırı giriş olarak işaretlendi")
	}
	if s.ReasonText != "yırtık" {
		t.Errorf("sebep metni %q, yırtık bekleniyordu", s.ReasonText)
	}
	if detail.KindText != "fire" {
		t.Errorf("fiş türü metni %q", detail.KindText)
	}
}

// ── 5.7 Hareket geçmişi ───────────────────────────────────────────────────

func TestListItemMovementsPaginates(t *testing.T) {
	reel := item(t, "bobin", "Bobin", "B-1", domain.TypeProductionComponent)
	movements := newFakeMovementRepo()
	for i := 0; i < 7; i++ {
		movements.movements["bobin"] = append(movements.movements["bobin"],
			application.MovementView{ID: "h" + string(rune('a'+i)), Inbound: true})
	}

	h := query.NewListItemMovementsHandler(newFakeItemRepo(reel), movements,
		newFakeSupplierDirectory())
	resp, err := h.Handle(context.Background(), &query.ListItemMovementsRequest{
		ItemID: "bobin", SellerID: sellerID, Limit: 3, Offset: 3,
	})
	if err != nil {
		t.Fatalf("hareket geçmişi alınamadı: %v", err)
	}
	if len(resp.Movements) != 3 {
		t.Errorf("%d hareket, 3 bekleniyordu", len(resp.Movements))
	}
	if resp.Page.Total != 7 {
		t.Errorf("toplam %d, 7 bekleniyordu", resp.Page.Total)
	}
}

// ── 5.8 Üretim kaydı ──────────────────────────────────────────────────────

// Üretim kaydı detayı DONDURULMUŞ kopyadan okunuyor.
func TestProductionRecordDetailReadsFrozenCopy(t *testing.T) {
	bag := item(t, "poset", "Şeffaf poşet", "PST-1", domain.TypeProductionComponent)
	reel := item(t, "bobin", "Şeffaf bobin", "BOB-1", domain.TypeProductionComponent)
	prod := newFakeProductionRepo()
	prod.records["u1"] = &domain.ProductionRecord{
		ID: "u1", SellerID: sellerID, ItemID: "poset",
		ProducedQuantity: mustQuantity(t, "18000"), Date: "2026-12-06",
		Components: []domain.FrozenComponent{{
			ComponentItemID: "bobin",
			UnitQuantity:    mustQuantity(t, "0,0233"),
			TotalQuantity:   mustQuantity(t, "419,4"),
			UnitName:        "kg",
		}},
	}

	mov := newFakeMovementRepo()
	mov.balances["bobin"] = mustQuantity(t, "1250,5")

	h := query.NewGetProductionRecordHandler(prod, newFakeItemRepo(bag, reel),
		newFakeUnitRepo(), mov)
	detail, err := h.Handle(context.Background(), &query.GetProductionRecordRequest{
		RecordID: "u1", SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("üretim kaydı getirilemedi: %v", err)
	}
	if len(detail.Components) != 1 {
		t.Fatalf("%d bileşen", len(detail.Components))
	}
	c := detail.Components[0]
	if c.UnitQuantity != "0.0233" || c.TotalQuantity != "419.4" {
		t.Errorf("kopya miktarları yanlış: %s / %s", c.UnitQuantity, c.TotalQuantity)
	}
	// Birim adı kopyadan geliyor, birim kaydından değil.
	if c.UnitName != "kg" {
		t.Errorf("birim adı %q", c.UnitName)
	}
	if detail.ProducedQuantity != "18000" {
		t.Errorf("üretilen miktar %q", detail.ProducedQuantity)
	}

	// Bileşenin BUGÜNKÜ bakiyesi detayda duruyor — detay penceresi
	// "bu üretimden sonra bileşenlerimden ne kaldı" sorusunu buradan
	// yanıtlıyor. Okumak stoğa dokunmuyor: defterden gelen bir toplam.
	if c.CurrentStock != "1250.5" {
		t.Errorf("bileşenin bugünkü stoğu %q, 1250.5 bekleniyordu", c.CurrentStock)
	}
}

// Üretim detayı okumak BİLEŞEN STOĞUNU DEĞİŞTİRMİYOR.
//
// Detay penceresi bileşenlerin bugünkü stoğunu gösteriyor. Göstermek ile
// düşürmek ayrı şeyler: stok yalnız stok girişi ve stok çıkışıyla
// değişiyor. Bu test kuralı tutuyor — detay ucu bir gün deftere yazmaya
// başlarsa burada kırılır.
func TestProductionDetailDoesNotTouchStock(t *testing.T) {
	bag := item(t, "poset", "Şeffaf poşet", "PST-1", domain.TypeProductionComponent)
	reel := item(t, "bobin", "Şeffaf bobin", "BOB-1", domain.TypeProductionComponent)
	prod := newFakeProductionRepo()
	prod.records["u1"] = &domain.ProductionRecord{
		ID: "u1", SellerID: sellerID, ItemID: "poset",
		ProducedQuantity: mustQuantity(t, "100"), Date: "2026-12-06",
		Components: []domain.FrozenComponent{{
			ComponentItemID: "bobin",
			UnitQuantity:    mustQuantity(t, "2"),
			TotalQuantity:   mustQuantity(t, "200"),
			UnitName:        "kg",
		}},
	}
	mov := newFakeMovementRepo()
	mov.balances["bobin"] = mustQuantity(t, "800")

	h := query.NewGetProductionRecordHandler(prod, newFakeItemRepo(bag, reel),
		newFakeUnitRepo(), mov)
	for i := 0; i < 3; i++ {
		if _, err := h.Handle(context.Background(), &query.GetProductionRecordRequest{
			RecordID: "u1", SellerID: sellerID,
		}); err != nil {
			t.Fatalf("detay okunamadı: %v", err)
		}
	}

	if mov.writeCount != 0 {
		t.Errorf("detay okuması deftere %d kez yazdı, hiç yazmamalıydı",
			mov.writeCount)
	}
	if mov.balances["bobin"].String() != "800" {
		t.Errorf("bileşenin bakiyesi %q oldu, 800 kalmalıydı",
			mov.balances["bobin"].String())
	}
}

func TestListProductionRecordsFiltersByItem(t *testing.T) {
	prod := newFakeProductionRepo()
	prod.records["u1"] = &domain.ProductionRecord{
		ID: "u1", SellerID: sellerID, ItemID: "poset", ProducedQuantity: mustQuantity(t, "100"),
	}
	prod.records["u2"] = &domain.ProductionRecord{
		ID: "u2", SellerID: sellerID, ItemID: "kutu", ProducedQuantity: mustQuantity(t, "50"),
	}
	prod.records["u3"] = &domain.ProductionRecord{
		ID: "u3", SellerID: otherSeller, ItemID: "poset", ProducedQuantity: mustQuantity(t, "10"),
	}

	h := query.NewListProductionRecordsHandler(prod)
	resp, err := h.Handle(context.Background(), &query.ListProductionRecordsRequest{
		SellerID: sellerID, ItemID: "poset",
	})
	if err != nil {
		t.Fatalf("liste alınamadı: %v", err)
	}
	if len(resp.Records) != 1 || resp.Records[0].ID != "u1" {
		t.Errorf("kalem süzgeci yanlış: %+v", resp.Records)
	}
}

// ── 5.9 Birim, marka, tedarikçi listeleri ─────────────────────────────────

// Tedarikçi listesi Katalog şemasından değil gateway'den geliyor.
func TestListSuppliersComesFromGateway(t *testing.T) {
	dir := newFakeSupplierDirectory()
	h := query.NewListSuppliersHandler(dir)

	outP, err := h.Handle(context.Background(), &query.ListSuppliersRequest{SellerID: sellerID})
	if err != nil {
		t.Fatalf("tedarikçi listesi alınamadı: %v", err)
	}
	out := *outP
	if len(out) != 1 || out[0].Name != "Plastik A.Ş." {
		t.Errorf("tedarikçi listesi yanlış: %+v", out)
	}

	// Liste FİRMA ÇAPINDA: iş ortağı kaydının satıcısı olmadığı için başka
	// bir satıcı kimliğiyle de aynı liste dönüyor. Satıcıya göre süzülen şey
	// kalem ve fiş, tedarikçi TANIMI değil.
	samePointer, err := h.Handle(context.Background(), &query.ListSuppliersRequest{SellerID: otherSeller})
	if err != nil {
		t.Fatalf("tedarikçi listesi alınamadı: %v", err)
	}
	same := *samePointer
	if len(same) != len(out) {
		t.Errorf("tedarikçi listesi satıcıya göre değişti: %d / %d", len(out), len(same))
	}
}

func TestListUnitsAndBrands(t *testing.T) {
	ctx := context.Background()

	unitsP, err := query.NewListUnitsHandler(newFakeUnitRepo()).Handle(ctx,
		&query.ListUnitsRequest{SellerID: sellerID})
	if err != nil {
		t.Fatalf("birim listesi alınamadı: %v", err)
	}
	units := *unitsP
	if len(units) != 1 || units[0].Name != "kg" {
		t.Errorf("birim listesi yanlış: %+v", units)
	}

	brands := newFakeBrandRepo()
	brands.brands["m1"] = application.NamedRecord{ID: "m1", Name: "Petkim"}
	brands.sellerOf["m1"] = sellerID
	brandsP, err := query.NewListBrandsHandler(brands).Handle(ctx,
		&query.ListBrandsRequest{SellerID: sellerID})
	if err != nil {
		t.Fatalf("marka listesi alınamadı: %v", err)
	}
	brandList := *brandsP
	if len(brandList) != 1 || brandList[0].Name != "Petkim" {
		t.Errorf("marka listesi yanlış: %+v", brandList)
	}
}

// ── 5.11 Kayıt sahipliği, her query ───────────────────────────────────────

// Hiçbir query yalnız kimlikle çalışmıyor (ADR-0036).
func TestNoQueryWorksWithIDAlone(t *testing.T) {
	ctx := context.Background()
	it := item(t, "bobin", "Bobin", "B-1", domain.TypeProductionComponent)
	items := newFakeItemRepo(it)
	comp := newFakeCompositionRepo()
	movements := newFakeMovementRepo()
	movements.documents["f1"] = &domain.StockDocument{ID: "f1", SellerID: sellerID}
	prod := newFakeProductionRepo()
	prod.records["u1"] = &domain.ProductionRecord{ID: "u1", SellerID: sellerID, ItemID: "bobin"}
	units := newFakeUnitRepo()
	brands := newFakeBrandRepo()
	dir := newFakeSupplierDirectory()

	// Satıcı kimliği BOŞ.
	emptySeller := []struct {
		name string
		call func() error
	}{
		{"kalem listesi", func() error {
			return errOfItemListResponse(query.NewListItemsHandler(items).Handle(ctx, &query.ListItemsRequest{}))
		}},
		{"kalem getir", func() error {
			return errOfItemDetail(query.NewGetItemHandler(items, comp, movements, units, dir).Handle(ctx,
				&query.GetItemRequest{ItemID: "bobin"}))
		}},
		{"ağaç açılışı", func() error {
			return errOfComponentLineList(query.NewListComponentChildrenHandler(items, comp).Handle(ctx,
				&query.ListComponentChildrenRequest{ItemID: "bobin"}))
		}},
		{"arama", func() error {
			return errOfItemListResponse(query.NewSearchItemsHandler(items).Handle(ctx,
				&query.SearchItemsRequest{Search: "bobin"}))
		}},
		{"fiş listesi", func() error {
			return errOfDocumentListResponse(query.NewListStockDocumentsHandler(movements, newFakeSupplierDirectory()).Handle(ctx,
				&query.ListStockDocumentsRequest{}))
		}},
		{"fiş getir", func() error {
			return errOfDocumentDetail(query.NewGetStockDocumentHandler(movements, items, units, dir).Handle(ctx,
				&query.GetStockDocumentRequest{DocumentID: "f1"}))
		}},
		{"hareket geçmişi", func() error {
			return errOfMovementListResponse(query.NewListItemMovementsHandler(items, movements, newFakeSupplierDirectory()).Handle(ctx,
				&query.ListItemMovementsRequest{ItemID: "bobin"}))
		}},
		{"üretim listesi", func() error {
			return errOfProductionListResponse(query.NewListProductionRecordsHandler(prod).Handle(ctx,
				&query.ListProductionRecordsRequest{}))
		}},
		{"üretim getir", func() error {
			return errOfProductionDetail(query.NewGetProductionRecordHandler(prod, items, units, movements).Handle(ctx,
				&query.GetProductionRecordRequest{RecordID: "u1"}))
		}},
		{"birim listesi", func() error {
			return errOfNamedRecord(query.NewListUnitsHandler(units).Handle(ctx, &query.ListUnitsRequest{}))
		}},
		{"marka listesi", func() error {
			return errOfNamedRecord(query.NewListBrandsHandler(brands).Handle(ctx, &query.ListBrandsRequest{}))
		}},
		{"tedarikçi listesi", func() error {
			return errOfNamedRecord(query.NewListSuppliersHandler(dir).Handle(ctx, &query.ListSuppliersRequest{}))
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
		{"kalem getir", func() error {
			return errOfItemDetail(query.NewGetItemHandler(items, comp, movements, units, dir).Handle(ctx,
				&query.GetItemRequest{ItemID: "bobin", SellerID: otherSeller}))
		}},
		{"ağaç açılışı", func() error {
			return errOfComponentLineList(query.NewListComponentChildrenHandler(items, comp).Handle(ctx,
				&query.ListComponentChildrenRequest{ItemID: "bobin", SellerID: otherSeller}))
		}},
		{"fiş getir", func() error {
			return errOfDocumentDetail(query.NewGetStockDocumentHandler(movements, items, units, dir).Handle(ctx,
				&query.GetStockDocumentRequest{DocumentID: "f1", SellerID: otherSeller}))
		}},
		{"hareket geçmişi", func() error {
			return errOfMovementListResponse(query.NewListItemMovementsHandler(items, movements, newFakeSupplierDirectory()).Handle(ctx,
				&query.ListItemMovementsRequest{ItemID: "bobin", SellerID: otherSeller}))
		}},
		{"üretim getir", func() error {
			return errOfProductionDetail(query.NewGetProductionRecordHandler(prod, items, units, movements).Handle(ctx,
				&query.GetProductionRecordRequest{RecordID: "u1", SellerID: otherSeller}))
		}},
	}
	for _, tt := range otherSellerRecord {
		expectCode(t, tt.call(), "catalog.item_not_found", tt.name+" (başka satıcının kaydı)")
	}
}

// ── yardımcılar ───────────────────────────────────────────────────────────

func errOfItemListResponse(_ *application.ItemListResponse, err error) error             { return err }
func errOfItemDetail(_ *application.ItemDetail, err error) error                         { return err }
func errOfComponentLineList(_ *application.ComponentLineList, err error) error           { return err }
func errOfDocumentListResponse(_ *application.DocumentListResponse, err error) error     { return err }
func errOfDocumentDetail(_ *application.DocumentDetail, err error) error                 { return err }
func errOfMovementListResponse(_ *application.MovementListResponse, err error) error     { return err }
func errOfProductionListResponse(_ *application.ProductionListResponse, err error) error { return err }
func errOfProductionDetail(_ *application.ProductionDetail, err error) error             { return err }
func errOfNamedRecord(_ *application.NamedRecordList, err error) error                   { return err }

// Satıcı listesi Katalog'un KENDİ ucundan geliyor: kalem ekranı işe bu
// listeyle başlıyor ve sipariş modülünün ucu başka izne bağlı.
func TestListSellersComesFromGateway(t *testing.T) {
	directory := fakeSellerDirectory{records: []application.NamedRecord{
		{ID: "firma", Name: "Yazan Teknoloji"},
		{ID: "kanal", Name: "Hamile Meyveleri"},
	}}
	h := query.NewListSellersHandler(directory)

	resp, err := h.Handle(context.Background(), &query.ListSellersRequest{})
	if err != nil {
		t.Fatalf("satıcı listesi alınamadı: %v", err)
	}
	if len(*resp) != 2 {
		t.Fatalf("%d satıcı, 2 bekleniyordu", len(*resp))
	}
	// Firma kaydı ilk sırada: gateway sırayı koruyor.
	if (*resp)[0].ID != "firma" {
		t.Errorf("ilk satıcı %q, firma bekleniyordu", (*resp)[0].ID)
	}
}

// ── Ana kalem adları ──────────────────────────────────────────────────────

// Satıcı kimliği olmadan ana kalem adı istenemiyor (ADR-0036).
func TestListRootNamesRejectsRequestWithoutSeller(t *testing.T) {
	h := query.NewListRootNamesHandler(newFakeItemRepo())

	_, err := h.Handle(context.Background(), &query.ListRootNamesRequest{})
	if err == nil {
		t.Fatal("satıcısız istek kabul edildi")
	}
}

// Sınır verilmezse öntanımlı on, tavan aşılamıyor.
func TestListRootNamesClampsLimit(t *testing.T) {
	repo := newFakeItemRepo()
	for i := 0; i < 14; i++ {
		it := item(t, string(rune('a'+i)), "Kalem "+string(rune('A'+i)),
			"K-"+string(rune('A'+i)), domain.TypeProductionComponent)
		repo.items[it.ID] = it
	}
	h := query.NewListRootNamesHandler(repo)

	// Sınır verilmedi: öntanımlı on ad dönüyor ama toplam gerçek sayı.
	resp, err := h.Handle(context.Background(), &query.ListRootNamesRequest{
		SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("ad listesi alınamadı: %v", err)
	}
	if len(resp.Names) != query.DefaultNameLimit {
		t.Errorf("%d ad döndü, %d bekleniyordu",
			len(resp.Names), query.DefaultNameLimit)
	}
	// Toplam, dönen ad sayısı değil süzgece uyan TÜM tekil ad sayısı:
	// ekran "Tüm Ana Kalemleri Gör" satırını buna bakarak koyuyor.
	if resp.Total != 14 {
		t.Errorf("toplam %d, 14 bekleniyordu", resp.Total)
	}

	// Tavanın üstünde sınır isteniyor: tavana iniyor, hata dönmüyor.
	resp, err = h.Handle(context.Background(), &query.ListRootNamesRequest{
		SellerID: sellerID, Limit: query.MaxNameLimit + 1000,
	})
	if err != nil {
		t.Fatalf("ad listesi alınamadı: %v", err)
	}
	if len(resp.Names) != 14 {
		t.Errorf("%d ad döndü, 14 bekleniyordu", len(resp.Names))
	}
}

// Arama metni süzüyor; başka satıcının kalemi listede görünmüyor.
func TestListRootNamesFiltersBySearchText(t *testing.T) {
	repo := newFakeItemRepo()
	for _, a := range []struct{ id, name string }{
		{"i1", "A4 Kağıt"}, {"i2", "A3 Kağıt"}, {"i3", "Bobin"},
	} {
		it := item(t, a.id, a.name, a.id+"-1", domain.TypeProductionComponent)
		repo.items[it.ID] = it
	}
	h := query.NewListRootNamesHandler(repo)

	resp, err := h.Handle(context.Background(), &query.ListRootNamesRequest{
		SellerID: sellerID, Search: "kağıt",
	})
	if err != nil {
		t.Fatalf("ad listesi alınamadı: %v", err)
	}
	if len(resp.Names) != 2 || resp.Total != 2 {
		t.Fatalf("%d ad / toplam %d döndü, 2 / 2 bekleniyordu",
			len(resp.Names), resp.Total)
	}

	// Başka satıcı hiçbir ad görmüyor.
	resp, err = h.Handle(context.Background(), &query.ListRootNamesRequest{
		SellerID: otherSeller,
	})
	if err != nil {
		t.Fatalf("ad listesi alınamadı: %v", err)
	}
	if len(resp.Names) != 0 {
		t.Errorf("başka satıcı %d ad gördü, 0 bekleniyordu", len(resp.Names))
	}
}

// ── Ana kalemler ──────────────────────────────────────────────────────────

// groupTotalFormula, "Ana Kalem Cinsinden Toplam" özelliğini kurar:
// Başlangıç Miktarı × <özellik adı>.
func groupTotalFormula(t *testing.T, attribute string) domain.Attribute {
	t.Helper()
	a, err := domain.NewFormulaAttribute(domain.GroupTotalAttributeKey, []domain.Token{
		{Kind: domain.TokenField, Value: "opening_quantity"},
		{Kind: domain.TokenOp, Value: "*"},
		{Kind: domain.TokenAttr, Value: attribute},
	})
	if err != nil {
		t.Fatalf("toplam formülü kurulamadı: %v", err)
	}
	return a
}

// Kategorinin toplamı, her kalemin kendi toplam formülünün SONUCU toplanarak
// çıkıyor.
//
// Kullanıcının senaryosu: 5 top × 100 = 500, 10 top × 250 = 2500 → 3000.
func TestItemGroupTotalComesFromFormulaResults(t *testing.T) {
	repo := newFakeItemRepo()
	itemAttributes := func(quantity string) []domain.Attribute {
		a, err := domain.NewTypedAttribute("A4 Adedi", quantity, domain.AttributeNumber)
		if err != nil {
			t.Fatalf("özellik kurulamadı: %v", err)
		}
		return []domain.Attribute{a, groupTotalFormula(t, "A4 Adedi")}
	}
	five, _ := domain.ParseQuantity("5")
	prefix, _ := domain.ParseQuantity("10")

	repo.groupsWithItems = []application.GroupWithItems{{
		ID: "g1", Name: "A4 Kağıt",
		Items: []application.FormulaItem{
			{Balance: five, Attrs: itemAttributes("100")},
			{Balance: prefix, Attrs: itemAttributes("250")},
		},
	}}
	h := query.NewListItemGroupsHandler(repo)

	resp, err := h.Handle(context.Background(), &query.ListItemGroupsRequest{
		SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("ana kalem listesi alınamadı: %v", err)
	}
	if len(resp.Groups) != 1 {
		t.Fatalf("%d grup döndü, 1 bekleniyordu", len(resp.Groups))
	}
	g := resp.Groups[0]
	if g.ItemCount != 2 {
		t.Errorf("kalem sayısı %d, 2 bekleniyordu", g.ItemCount)
	}
	if g.Total != "3000" {
		t.Errorf("toplam %q, \"3000\" bekleniyordu", g.Total)
	}
}

// Kalemin DİĞER sayısal özellikleri toplama girmiyor.
//
// "A4 Adedi : 100" bir topta kaç yaprak olduğunu söylüyor; kategoride kaç
// yaprak olduğunu değil. Toplama neyin gireceğine kullanıcı kalem formundaki
// toplam formülüyle karar veriyor; o formül yoksa toplam BİLİNMİYOR.
func TestItemGroupTotalUnknownWithoutFormula(t *testing.T) {
	repo := newFakeItemRepo()
	number, err := domain.NewTypedAttribute("A4 Adedi", "100", domain.AttributeNumber)
	if err != nil {
		t.Fatalf("özellik kurulamadı: %v", err)
	}
	five, _ := domain.ParseQuantity("5")

	repo.groupsWithItems = []application.GroupWithItems{{
		ID: "g1", Name: "A4 Kağıt",
		Items: []application.FormulaItem{
			{Balance: five, Attrs: []domain.Attribute{number}},
		},
	}}
	h := query.NewListItemGroupsHandler(repo)

	resp, err := h.Handle(context.Background(), &query.ListItemGroupsRequest{
		SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("ana kalem listesi alınamadı: %v", err)
	}
	if resp.Groups[0].Total != "" {
		t.Errorf("toplam %q döndü, boş bekleniyordu: formül kurulmamış kalem "+
			"toplam vermez", resp.Groups[0].Total)
	}
}

// Toplam formülü zincirleme okuyabiliyor: başka bir formül özelliğini
// çağırdığında o da çözülüyor.
func TestItemGroupTotalResolvesFormulaChain(t *testing.T) {
	repo := newFakeItemRepo()
	number, _ := domain.NewTypedAttribute("A4 Adedi", "100", domain.AttributeNumber)
	// "Yarım" = A4 Adedi × 0,5 → 50
	half, err := domain.NewFormulaAttribute("Yarım", []domain.Token{
		{Kind: domain.TokenAttr, Value: "A4 Adedi"},
		{Kind: domain.TokenOp, Value: "*"},
		{Kind: domain.TokenNumber, Value: "0,5"},
	})
	if err != nil {
		t.Fatalf("formül kurulamadı: %v", err)
	}
	two, _ := domain.ParseQuantity("2")

	repo.groupsWithItems = []application.GroupWithItems{{
		ID: "g1", Name: "A4 Kağıt",
		Items: []application.FormulaItem{
			{Balance: two, Attrs: []domain.Attribute{
				number, half, groupTotalFormula(t, "Yarım"),
			}},
		},
	}}
	h := query.NewListItemGroupsHandler(repo)

	resp, err := h.Handle(context.Background(), &query.ListItemGroupsRequest{
		SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("ana kalem listesi alınamadı: %v", err)
	}
	// 2 top × (100 × 0,5) = 100
	if resp.Groups[0].Total != "100" {
		t.Errorf("toplam %q, \"100\" bekleniyordu", resp.Groups[0].Total)
	}
}

// Satıcı kimliği olmadan listelenemiyor (ADR-0036).
func TestListItemGroupsRejectsRequestWithoutSeller(t *testing.T) {
	h := query.NewListItemGroupsHandler(newFakeItemRepo())
	if _, err := h.Handle(context.Background(),
		&query.ListItemGroupsRequest{}); err == nil {
		t.Fatal("satıcısız istek kabul edildi")
	}
}

// ── Dış başvuru çözümleyicisi ─────────────────────────────────────────────

// Bir kalemin özelliği BAŞKA bir kalemin miktarından hesaplanıyor.
//
// Kullanıcının senaryosu: "bu poşete bir A4 kağıdının çeyreği giriyor".
func TestExternalReferenceReadsAnotherItem(t *testing.T) {
	repo := newFakeItemRepo()
	twoHundred, _ := domain.ParseQuantity("200")

	repo.groupsWithItems = []application.GroupWithItems{{
		ID: "g-a4", Name: "A4 Kağıt",
		Items: []application.FormulaItem{
			{ID: "k-a4", Name: "Navigator 1 Top", Balance: twoHundred},
		},
	}}

	formula := []domain.Token{
		{Kind: domain.TokenItem, Value: "k-a4", Key: "opening_quantity"},
		{Kind: domain.TokenOp, Value: "*"},
		{Kind: domain.TokenNumber, Value: "0,25"},
	}
	outside, err := application.ResolveOutside(context.Background(), repo, sellerID,
		[][]domain.Token{formula})
	if err != nil {
		t.Fatalf("dış değerler çözülemedi: %v", err)
	}

	result, err := domain.EvalFormula(formula, domain.FormulaInput{Outside: outside})
	if err != nil {
		t.Fatalf("formül hesaplanamadı: %v", err)
	}
	if result == nil || result.String() != "50" {
		t.Fatalf("sonuç %v, \"50\" bekleniyordu", result)
	}
}

// Kategorinin toplamı çağrılıyor: toplam kalemlerin toplam formüllerinden
// çıkıyor ve çözümleyici onu da hesaplıyor.
func TestExternalReferenceResolvesItemGroupTotal(t *testing.T) {
	repo := newFakeItemRepo()
	five, _ := domain.ParseQuantity("5")
	number, _ := domain.NewTypedAttribute("A4 Adedi", "100", domain.AttributeNumber)

	repo.groupsWithItems = []application.GroupWithItems{{
		ID: "g-a4", Name: "A4 Kağıt",
		Items: []application.FormulaItem{{
			ID: "k-a4", Name: "Navigator", Balance: five,
			Attrs: []domain.Attribute{number, groupTotalFormula(t, "A4 Adedi")},
		}},
	}}

	formula := []domain.Token{{Kind: domain.TokenGroup, Value: "g-a4"}}
	outside, err := application.ResolveOutside(context.Background(), repo, sellerID,
		[][]domain.Token{formula})
	if err != nil {
		t.Fatalf("dış değerler çözülemedi: %v", err)
	}

	result, err := domain.EvalFormula(formula, domain.FormulaInput{Outside: outside})
	if err != nil {
		t.Fatalf("formül hesaplanamadı: %v", err)
	}
	// 5 top × 100 = 500
	if result == nil || result.String() != "500" {
		t.Fatalf("sonuç %v, \"500\" bekleniyordu", result)
	}
}

// ZİNCİR: A kalemi B'yi, B de C'yi çağırıyor. Üç kademe çözülüyor.
func TestExternalReferenceResolvesChain(t *testing.T) {
	repo := newFakeItemRepo()
	prefix, _ := domain.ParseQuantity("10")

	// C: düz sayı. B: C'nin miktarını iki katlıyor.
	attrB, err := domain.NewFormulaAttribute("İki Katı", []domain.Token{
		{Kind: domain.TokenItem, Value: "k-c", Key: "balance"},
		{Kind: domain.TokenOp, Value: "*"},
		{Kind: domain.TokenNumber, Value: "2"},
	})
	if err != nil {
		t.Fatalf("formül kurulamadı: %v", err)
	}

	repo.groupsWithItems = []application.GroupWithItems{{
		ID: "g1", Name: "Zincir",
		Items: []application.FormulaItem{
			{ID: "k-c", Name: "C", Balance: prefix},
			{ID: "k-b", Name: "B", Attrs: []domain.Attribute{attrB}},
		},
	}}

	// A: B'nin "İki Katı" özelliğini okuyor → (10 × 2) = 20
	formula := []domain.Token{
		{Kind: domain.TokenItem, Value: "k-b", Key: "İki Katı"},
	}
	outside, err := application.ResolveOutside(context.Background(), repo, sellerID,
		[][]domain.Token{formula})
	if err != nil {
		t.Fatalf("dış değerler çözülemedi: %v", err)
	}
	result, err := domain.EvalFormula(formula, domain.FormulaInput{Outside: outside})
	if err != nil {
		t.Fatalf("formül hesaplanamadı: %v", err)
	}
	if result == nil || result.String() != "20" {
		t.Fatalf("sonuç %v, \"20\" bekleniyordu", result)
	}
}

// DÖNGÜ: iki kalem birbirini çağırıyor. Hesap durmak zorunda ve sonuç
// BİLİNMEYEN olmalı — sonsuza gitmemeli, hata da vermemeli.
func TestExternalReferenceCycleStops(t *testing.T) {
	repo := newFakeItemRepo()

	attrA, err := domain.NewFormulaAttribute("A Değeri", []domain.Token{
		{Kind: domain.TokenItem, Value: "k-b", Key: "B Değeri"},
	})
	if err != nil {
		t.Fatalf("formül kurulamadı: %v", err)
	}
	attrB, err := domain.NewFormulaAttribute("B Değeri", []domain.Token{
		{Kind: domain.TokenItem, Value: "k-a", Key: "A Değeri"},
	})
	if err != nil {
		t.Fatalf("formül kurulamadı: %v", err)
	}

	repo.groupsWithItems = []application.GroupWithItems{{
		ID: "g1", Name: "Döngü",
		Items: []application.FormulaItem{
			{ID: "k-a", Name: "A", Attrs: []domain.Attribute{attrA}},
			{ID: "k-b", Name: "B", Attrs: []domain.Attribute{attrB}},
		},
	}}

	formula := []domain.Token{{Kind: domain.TokenItem, Value: "k-a", Key: "A Değeri"}}
	outside, err := application.ResolveOutside(context.Background(), repo, sellerID,
		[][]domain.Token{formula})
	if err != nil {
		t.Fatalf("döngü hata verdi, bilinmeyen bekleniyordu: %v", err)
	}
	result, err := domain.EvalFormula(formula, domain.FormulaInput{Outside: outside})
	if err != nil {
		t.Fatalf("formül hesaplanamadı: %v", err)
	}
	if result != nil {
		t.Errorf("döngülü formül %v verdi, bilinmeyen bekleniyordu", result)
	}
}

// Satıcı kimliği olmadan dış değer çözülmüyor (ADR-0036).
func TestExternalReferenceRejectsRequestWithoutSeller(t *testing.T) {
	_, err := application.ResolveOutside(context.Background(), newFakeItemRepo(),
		"", [][]domain.Token{{{Kind: domain.TokenGroup, Value: "g1"}}})
	if err == nil {
		t.Fatal("satıcısız istek kabul edildi")
	}
}

// ── Değer seçicisi ────────────────────────────────────────────────────────

// Seçici ağacı: ana kalem → asıl kalem → değerler, her birinin o anki
// sayısıyla.
func TestListFormulaSourcesReturnsTree(t *testing.T) {
	repo := newFakeItemRepo()
	five, _ := domain.ParseQuantity("5")
	number, _ := domain.NewTypedAttribute("A4 Adedi", "100", domain.AttributeNumber)

	repo.groupsWithItems = []application.GroupWithItems{{
		ID: "g-a4", Name: "A4 Kağıt",
		Items: []application.FormulaItem{{
			ID: "k-a4", Name: "Navigator 1 Top", Balance: five,
			Attrs: []domain.Attribute{number, groupTotalFormula(t, "A4 Adedi")},
		}},
	}}
	h := query.NewListFormulaSourcesHandler(repo)

	resp, err := h.Handle(context.Background(),
		&query.ListFormulaSourcesRequest{SellerID: sellerID})
	if err != nil {
		t.Fatalf("kaynak ağacı alınamadı: %v", err)
	}
	if len(resp.Groups) != 1 {
		t.Fatalf("%d kategori döndü, 1 bekleniyordu", len(resp.Groups))
	}
	g := resp.Groups[0]
	if g.Total != "500" {
		t.Errorf("kategori toplamı %q, \"500\" bekleniyordu", g.Total)
	}
	if len(g.Items) != 1 {
		t.Fatalf("%d kalem döndü, 1 bekleniyordu", len(g.Items))
	}

	incoming := map[string]string{}
	for _, v := range g.Items[0].Values {
		incoming[v.Key] = v.Amount
	}
	if incoming["opening_quantity"] != "5" {
		t.Errorf("başlangıç miktarı %q, \"5\" bekleniyordu",
			incoming["opening_quantity"])
	}
	if incoming["A4 Adedi"] != "100" {
		t.Errorf("A4 Adedi %q, \"100\" bekleniyordu", incoming["A4 Adedi"])
	}
	if incoming[domain.GroupTotalAttributeKey] != "500" {
		t.Errorf("toplam özelliği %q, \"500\" bekleniyordu",
			incoming[domain.GroupTotalAttributeKey])
	}
	// Girilmemiş alan seçiciye girmiyor: seçilse sonuç hiç çıkmazdı.
	if _, exists := incoming["vat_rate"]; exists {
		t.Error("girilmemiş KDV oranı seçicide görünüyor")
	}
}

// Satıcı kimliği olmadan seçici dolmuyor (ADR-0036).
func TestListFormulaSourcesRejectsRequestWithoutSeller(t *testing.T) {
	h := query.NewListFormulaSourcesHandler(newFakeItemRepo())
	if _, err := h.Handle(context.Background(),
		&query.ListFormulaSourcesRequest{}); err == nil {
		t.Fatal("satıcısız istek kabul edildi")
	}
}

// Değer seçicisinde SAYI özelliğinin de sayısı görünüyor.
//
// Bu testin sebebi gerçek bir hata: depo sayı özelliğinin yalnız Number
// alanını dolduruyor, Value'yu boş bırakıyordu. Seçici Value'ya baktığı
// için "A4 Adedi" satırı değeri yokmuş gibi görünüyordu — kullanıcı hangi
// değeri seçtiğini göremiyordu.
func TestListFormulaSourcesShowsNumberAttributeValue(t *testing.T) {
	repo := newFakeItemRepo()
	five, _ := domain.ParseQuantity("5")
	oneFifty, _ := domain.ParseQuantity("150")

	// Depodan gelen hâli: Number dolu, Value da dolu olmak zorunda.
	number := domain.Attribute{
		Key: "A4 Adedi", ValueType: domain.AttributeNumber,
		Number: oneFifty, Value: oneFifty.String(),
	}
	repo.groupsWithItems = []application.GroupWithItems{{
		ID: "g-a4", Name: "A4 Kağıt",
		Items: []application.FormulaItem{{
			ID: "k-a4", Name: "CopyMaster", Balance: five,
			Attrs: []domain.Attribute{number},
		}},
	}}
	h := query.NewListFormulaSourcesHandler(repo)

	resp, err := h.Handle(context.Background(),
		&query.ListFormulaSourcesRequest{SellerID: sellerID})
	if err != nil {
		t.Fatalf("kaynak ağacı alınamadı: %v", err)
	}
	for _, v := range resp.Groups[0].Items[0].Values {
		if v.Key != "A4 Adedi" {
			continue
		}
		if v.Amount != "150" {
			t.Errorf("A4 Adedi seçicide %q, \"150\" bekleniyordu", v.Amount)
		}
		return
	}
	t.Error("A4 Adedi seçicide hiç yok")
}

// ── 14 Kapanmış hareket süzgeci ───────────────────────────────────────────

// Varsayılan liste yalnız YAŞAYAN hareketleri gösteriyor: bir düzeltme üç
// satır ediyor ve kullanıcı günlük işte yalnız sonucu görmek istiyor.
func TestClosedMovementsHiddenByDefault(t *testing.T) {
	reel := item(t, "bobin", "Bobin", "B-1", domain.TypeProductionComponent)
	movements := newFakeMovementRepo()
	movements.movements["bobin"] = []application.MovementView{
		// Asıl hareket: kapatılmış.
		{ID: "h1", Kind: "goods_receipt", Inbound: true, Reversed: true},
		// Tersi.
		{ID: "h2", Kind: "reversal", Inbound: false,
			ReversesMovementID: "h1"},
		// Düzeltmenin yaşayan satırı.
		{ID: "h3", Kind: "goods_receipt", Inbound: true,
			CorrectsMovementID: "h1"},
	}

	h := query.NewListItemMovementsHandler(newFakeItemRepo(reel), movements,
		newFakeSupplierDirectory())
	ctx := context.Background()

	closed, err := h.Handle(ctx, &query.ListItemMovementsRequest{
		ItemID: "bobin", SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("hareket geçmişi alınamadı: %v", err)
	}
	if len(closed.Movements) != 1 {
		t.Fatalf("varsayılan listede %d satır, 1 bekleniyordu",
			len(closed.Movements))
	}
	if closed.Movements[0].ID != "h3" {
		t.Errorf("görünen satır %q, h3 bekleniyordu", closed.Movements[0].ID)
	}

	open, err := h.Handle(ctx, &query.ListItemMovementsRequest{
		ItemID: "bobin", SellerID: sellerID, IncludeClosed: true,
	})
	if err != nil {
		t.Fatalf("kapanmışlarla liste alınamadı: %v", err)
	}
	if len(open.Movements) != 3 {
		t.Errorf("kapanmışlarla %d satır, 3 bekleniyordu", len(open.Movements))
	}
}

// Tedarikçi ADI listede dolu geliyor: ad hareketin üstünde tutulmuyor,
// kimliği tutuluyor ve İş ortakları modülünden okunuyor.
func TestMovementListCarriesSupplierName(t *testing.T) {
	reel := item(t, "bobin", "Bobin", "B-1", domain.TypeProductionComponent)
	movements := newFakeMovementRepo()
	movements.movements["bobin"] = []application.MovementView{
		{ID: "h1", Kind: "goods_receipt", Inbound: true,
			SupplierID: "tedarikci-1"},
	}
	index := newFakeSupplierDirectory()
	index.suppliers["tedarikci-1"] = application.NamedRecord{
		ID: "tedarikci-1", Name: "Lutex Kağıt",
	}

	h := query.NewListItemMovementsHandler(newFakeItemRepo(reel), movements, index)
	resp, err := h.Handle(context.Background(), &query.ListItemMovementsRequest{
		ItemID: "bobin", SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("hareket geçmişi alınamadı: %v", err)
	}
	if resp.Movements[0].SupplierName != "Lutex Kağıt" {
		t.Errorf("tedarikçi adı %q, \"Lutex Kağıt\" bekleniyordu",
			resp.Movements[0].SupplierName)
	}
}

// ── 14 Hareket detayı ─────────────────────────────────────────────────────

func setupDetail(t *testing.T) (*fakeMovementRepo, *query.GetMovementHandler) {
	t.Helper()
	reel := item(t, "bobin", "Bobin", "B-1", domain.TypeProductionComponent)
	threshold := mustQuantity(t, "5")
	reel.LowStockThreshold = &threshold
	items := newFakeItemRepo(reel)
	movements := newFakeMovementRepo()
	movements.balances["bobin"] = mustQuantity(t, "30")

	vat := mustQuantity(t, "20")
	movements.singleMovements["h1"] = &domain.StockMovement{
		ID: "h1", SellerID: sellerID, DocumentID: "fis-1", ItemID: "bobin",
		Kind: domain.KindGoodsReceipt, Quantity: mustQuantity(t, "100"),
		SupplierID: "tedarikci-1", SupplierBrand: "Navigator",
		SupplierBarcode: "869123", PurchaseURL: "https://eski",
		Description: "ilk parti", VATRate: &vat,
	}

	index := newFakeSupplierDirectory()
	index.suppliers["tedarikci-1"] = application.NamedRecord{
		ID: "tedarikci-1", Name: "Lutex Kağıt",
	}
	getItem := query.NewGetItemHandler(items, newFakeCompositionRepo(), movements,
		newFakeUnitRepo(), index)
	return movements, query.NewGetMovementHandler(movements, index, getItem)
}

// Detay iki bölüm taşıyor: dondurulmuş alanlar ve kalemin güncel hâli.
func TestMovementDetailSeparatesFrozenAndCurrent(t *testing.T) {
	_, h := setupDetail(t)

	detail, err := h.Handle(context.Background(), &query.GetMovementRequest{
		MovementID: "h1", SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("hareket detayı alınamadı: %v", err)
	}

	// Dondurulmuş bölüm.
	if detail.SupplierBrand != "Navigator" {
		t.Errorf("dondurulmuş marka %q, Navigator bekleniyordu",
			detail.SupplierBrand)
	}
	if detail.SupplierBarcode != "869123" || detail.PurchaseURL != "https://eski" {
		t.Error("dondurulmuş barkod ya da link eksik")
	}
	if detail.VATRate != "20" {
		t.Errorf("dondurulmuş KDV %q, 20 bekleniyordu", detail.VATRate)
	}
	if detail.SupplierName != "Lutex Kağıt" {
		t.Errorf("tedarikçi adı %q, \"Lutex Kağıt\" bekleniyordu",
			detail.SupplierName)
	}
	// Miktar MUTLAK, yön ayrı alanda.
	if detail.Quantity != "100" || !detail.Inbound {
		t.Errorf("miktar %q / giriş %v, 100 / true bekleniyordu",
			detail.Quantity, detail.Inbound)
	}

	// Güncel bölüm.
	if detail.Current == nil {
		t.Fatal("kalemin güncel hâli yok")
	}
	if detail.Current.LowStockThreshold != "5" {
		t.Errorf("güncel kritik stok %q, 5 bekleniyordu",
			detail.Current.LowStockThreshold)
	}
	if detail.Current.Balance != "30" {
		t.Errorf("güncel bakiye %q, 30 bekleniyordu", detail.Current.Balance)
	}
}

// Kapanmış hareketin detayı da açılıyor: kullanıcı düzeltmenin neyi
// değiştirdiğini okuyabilmek zorunda.
func TestClosedMovementDetailStillOpens(t *testing.T) {
	movements, h := setupDetail(t)
	movements.closedOnes["h1"] = true

	detail, err := h.Handle(context.Background(), &query.GetMovementRequest{
		MovementID: "h1", SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("kapanmış hareketin detayı açılmadı: %v", err)
	}
	if !detail.Reversed {
		t.Error("kapanmış hareket kapanmış olarak işaretlenmedi")
	}
}

// ADR-0036: başka satıcının hareketi için bulunamadı dönüyor.
func TestMovementDetailChecksRecordOwnership(t *testing.T) {
	_, h := setupDetail(t)
	ctx := context.Background()

	_, err := h.Handle(ctx, &query.GetMovementRequest{MovementID: "h1"})
	expectCode(t, err, "catalog.owner_required", "satıcı kimliği yok")

	_, err = h.Handle(ctx, &query.GetMovementRequest{
		MovementID: "h1", SellerID: "baska-satici",
	})
	expectCode(t, err, "catalog.item_not_found", "başka satıcının hareketi")
}

// Son girilen birim maliyet kalem detayında geliyor: kalemin üstünde böyle
// bir alan yok, değer defterden okunuyor.
func TestItemDetailCarriesLastUnitCost(t *testing.T) {
	reel := item(t, "bobin", "Bobin", "B-1", domain.TypeProductionComponent)
	items := newFakeItemRepo(reel)
	movements := newFakeMovementRepo()
	movements.balances["bobin"] = mustQuantity(t, "30")
	price, err := domain.ParseMoney("12,5")
	if err != nil {
		t.Fatalf("fiyat okunamadı: %v", err)
	}
	movements.lastPrices["bobin"] = &price

	h := query.NewGetItemHandler(items, newFakeCompositionRepo(), movements,
		newFakeUnitRepo(), newFakeSupplierDirectory())
	detail, err := h.Handle(context.Background(), &query.GetItemRequest{
		ItemID: "bobin", SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("kalem getirilemedi: %v", err)
	}
	if detail.LastUnitPrice != "12.5" {
		t.Errorf("son birim maliyet %q, 12.5 bekleniyordu", detail.LastUnitPrice)
	}
}

// ── Ürün listesi ve stok hesabı (ADR-0043) ────────────────────────────────

// ÜRÜNÜN STOĞU BAĞLI KALEMİN DEFTERİNDEN GELİYOR.
//
// Ürün kaydında stok alanı yok; sayı her okumada hareketlerin
// toplamından çıkıyor.
func TestProductStockComesFromLinkedItem(t *testing.T) {
	diaper := item(t, "bez", "Bebek bezi 2 numara", "BEZ-2", domain.TypeResaleGood)
	items := newFakeItemRepo(diaper)
	mov := newFakeMovementRepo()
	mov.balances["bez"] = mustQuantity(t, "60")

	one := mustQuantity(t, "1")
	products := &fakeProductRepo{rows: []application.ProductRow{{
		ID: "u1", Title: "Sleepy Islak Mendil 30'lu",
		Items: []domain.ProductItemLink{{ID: "b1", ItemID: "bez", Quantity: one}},
	}}}

	h := query.NewListProductsHandler(products, items, mov, newFakeUnitRepo())
	resp, err := h.Handle(context.Background(), &query.ListProductsRequest{
		SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("ürün listesi alınamadı: %v", err)
	}
	if len(resp.Products) != 1 {
		t.Fatalf("%d ürün geldi, 1 bekleniyordu", len(resp.Products))
	}
	u := resp.Products[0]
	if u.Stock != "60" {
		t.Errorf("stok %q, 60 bekleniyordu", u.Stock)
	}
	// Bağın kendi satırı da kalemin adını ve bakiyesini taşıyor:
	// kullanıcı stoğun nereden geldiğini satırda okuyor.
	if len(u.Items) != 1 || u.Items[0].ItemName != "Bebek bezi 2 numara" {
		t.Errorf("bağ satırı yanlış: %+v", u.Items)
	}
	if u.Items[0].Balance != "60" {
		t.Errorf("bağ bakiyesi %q", u.Items[0].Balance)
	}
}

// EN KISITLI KALEM BELİRLİYOR ve adı ipucuna yazılıyor.
//
// Ortalama ya da toplam almak yanlış olurdu: eksik kalan kalem ürünü
// durduruyor.
func TestProductStockComesFromLimitingItemAndNamesIt(t *testing.T) {
	tissue := item(t, "mendil", "Islak mendil", "MND-1", domain.TypeResaleGood)
	box := item(t, "kutu", "Sunum kutusu", "KTU-1", domain.TypeFulfillmentConsumable)
	items := newFakeItemRepo(tissue, box)
	mov := newFakeMovementRepo()
	mov.balances["mendil"] = mustQuantity(t, "10")
	mov.balances["kutu"] = mustQuantity(t, "9")

	one, two := mustQuantity(t, "1"), mustQuantity(t, "2")
	products := &fakeProductRepo{rows: []application.ProductRow{{
		ID: "u1", Title: "Hediye Seti",
		Items: []domain.ProductItemLink{
			{ID: "b1", ItemID: "mendil", Quantity: one},
			{ID: "b2", ItemID: "kutu", Quantity: two},
		},
	}}}

	h := query.NewListProductsHandler(products, items, mov, newFakeUnitRepo())
	resp, err := h.Handle(context.Background(), &query.ListProductsRequest{
		SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("ürün listesi alınamadı: %v", err)
	}
	u := resp.Products[0]
	// 10 mendil tek başına 10 set yeter; 9 kutu ikişerli olduğu için 4.
	if u.Stock != "4" {
		t.Errorf("stok %q, 4 bekleniyordu", u.Stock)
	}
	if u.LimitingItemName != "Sunum kutusu" {
		t.Errorf("kısıtlayan kalem %q, Sunum kutusu bekleniyordu",
			u.LimitingItemName)
	}
}

// Tek kaleme bağlı üründe kısıtlayan kalem YAZILMIYOR: tek bağda bu bilgi
// anlamsız ve satırı gereksiz kalabalıklaştırıyor.
func TestSingleLinkProductOmitsLimitingItem(t *testing.T) {
	diaper := item(t, "bez", "Bebek bezi", "BEZ-1", domain.TypeResaleGood)
	items := newFakeItemRepo(diaper)
	mov := newFakeMovementRepo()
	mov.balances["bez"] = mustQuantity(t, "5")

	one := mustQuantity(t, "1")
	products := &fakeProductRepo{rows: []application.ProductRow{{
		ID: "u1", Title: "Ürün",
		Items: []domain.ProductItemLink{{ID: "b1", ItemID: "bez", Quantity: one}},
	}}}

	h := query.NewListProductsHandler(products, items, mov, newFakeUnitRepo())
	resp, _ := h.Handle(context.Background(), &query.ListProductsRequest{
		SellerID: sellerID,
	})
	if resp.Products[0].LimitingItemName != "" {
		t.Errorf("tek bağda kısıtlayan kalem yazılmış: %q",
			resp.Products[0].LimitingItemName)
	}
}

// VARYANT SAYISI VE VİTRİN GÖRSELİ SATIRA GİRİYOR.
//
// İkisi de ekranın çizimini belirliyor: varyant sayısı stok ve fiyat
// kutusunun ürün satırında mı varyant başlığında mı duracağını söylüyor
// (ADR-0049 §2), görsel de satırın ilk kolonunu dolduruyor. Depodan
// geliyorlar; listede satır başına ayrı sorgu açılmıyor.
func TestProductListCarriesVariantCountAndCoverImage(t *testing.T) {
	diaper := item(t, "bez", "Bebek bezi", "BEZ-1", domain.TypeResaleGood)
	items := newFakeItemRepo(diaper)
	mov := newFakeMovementRepo()
	mov.balances["bez"] = mustQuantity(t, "5")

	one := mustQuantity(t, "1")
	products := &fakeProductRepo{rows: []application.ProductRow{{
		ID: "u1", Title: "Panduf",
		VariantCount: 3,
		ImageURL:     "https://cdn.example.com/panduf/1.jpg",
		Items: []domain.ProductItemLink{
			{ID: "b1", ItemID: "bez", Quantity: one},
		},
	}}}

	h := query.NewListProductsHandler(products, items, mov, newFakeUnitRepo())
	resp, err := h.Handle(context.Background(), &query.ListProductsRequest{
		SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("ürün listesi alınamadı: %v", err)
	}
	u := resp.Products[0]
	if u.VariantCount != 3 {
		t.Errorf("varyant sayısı %d, 3 bekleniyordu", u.VariantCount)
	}
	if u.ImageURL != "https://cdn.example.com/panduf/1.jpg" {
		t.Errorf("vitrin görseli %q", u.ImageURL)
	}
}

// Satıcı kimliği olmadan liste alınamıyor (ADR-0036).
func TestListProductsRejectsRequestWithoutSeller(t *testing.T) {
	h := query.NewListProductsHandler(&fakeProductRepo{}, newFakeItemRepo(),
		newFakeMovementRepo(), newFakeUnitRepo())
	_, err := h.Handle(context.Background(), &query.ListProductsRequest{})
	expectCode(t, err, "catalog.owner_required", "satıcısız ürün listesi")
}

// ── Ürün kategorisi ağacı ─────────────────────────────────────────────────

// AĞAÇ UYGULAMADA KURULUYOR: depo düz liste veriyor, çocuklar üstlerine
// bağlanıyor.
func TestProductCategoryTreeIsBuiltInApplication(t *testing.T) {
	repo := &fakeProductCategoryRepo{rows: []application.ProductCategoryRow{
		{ID: "c", Name: "Islak Mendil", ParentID: "a", ProductCount: 2},
		{ID: "a", Name: "Bebek Bakım", ProductCount: 1},
		{ID: "b", Name: "Temizlik"},
	}}
	h := query.NewListProductCategoriesHandler(repo)

	resp, err := h.Handle(context.Background(),
		&query.ListProductCategoriesRequest{SellerID: sellerID})
	if err != nil {
		t.Fatalf("kategori ağacı alınamadı: %v", err)
	}
	if len(resp.Categories) != 2 {
		t.Fatalf("%d kök geldi, 2 bekleniyordu: %+v",
			len(resp.Categories), resp.Categories)
	}
	// Kökler ada göre sıralı: Bebek Bakım, Temizlik.
	if resp.Categories[0].Name != "Bebek Bakım" {
		t.Errorf("ilk kök %q", resp.Categories[0].Name)
	}
	if len(resp.Categories[0].Children) != 1 ||
		resp.Categories[0].Children[0].Name != "Islak Mendil" {
		t.Errorf("çocuk bağlanmamış: %+v", resp.Categories[0].Children)
	}
	if resp.Categories[0].ProductCount != 1 {
		t.Errorf("ürün sayısı %d", resp.Categories[0].ProductCount)
	}
}

// ÜSTÜ SİLİNMİŞ KATEGORİ KÖKE ÇIKIYOR: kayıp bir kimliğe bağlanırsa
// ağaçta hiç görünmez ve kullanıcı kategorisini kaybettiğini sanar.
func TestCategoryWithMissingParentBecomesRoot(t *testing.T) {
	repo := &fakeProductCategoryRepo{rows: []application.ProductCategoryRow{
		{ID: "c", Name: "Öksüz", ParentID: "silinmis"},
	}}
	h := query.NewListProductCategoriesHandler(repo)

	resp, err := h.Handle(context.Background(),
		&query.ListProductCategoriesRequest{SellerID: sellerID})
	if err != nil {
		t.Fatalf("kategori ağacı alınamadı: %v", err)
	}
	if len(resp.Categories) != 1 || resp.Categories[0].Name != "Öksüz" {
		t.Errorf("öksüz kategori köke çıkmamış: %+v", resp.Categories)
	}
}

// ── Pazaryeri alan kuralları (change 19) ────────────────────────────

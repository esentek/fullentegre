// ROL:     DRIVEN ADAPTER
//          Uçtan uca senaryolar. GERÇEK PostgreSQL'de, gerçek use case
//          handler'larıyla koşuyor: domain -> application -> postgres.
//
//          Depo testlerinden farkı: orada her depo tek tek sınanıyor,
//          burada kullanıcının yaptığı iş sırasıyla yapılıp her adımda
//          bakiye ELLE HESAPLANAN değerle karşılaştırılıyor.
//
//          KAPSAM DIŞI: HTTP katmanı ve tedarikçi gateway'i. Tedarikçi
//          kimliği istekte doğrudan veriliyor; İş ortakları modülünün
//          şeması bu testte kurulu değil. Uçların kendisi
//          cmd/server/openapi_test.go ile sınanıyor.
// KALIP:   -

package postgres_test

import (
	"context"
	"strings"
	"testing"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/application/command"
	"fullentegre/modules/catalog/internal/application/query"
	"fullentegre/modules/catalog/internal/domain"
	"fullentegre/modules/catalog/internal/infrastructure/postgres"
	"fullentegre/pkg/apperr"
)

// uuidGenerator, application.IDGenerator port'unu karşılar.
type uuidGenerator struct{ pool *repos }

func (u uuidGenerator) NewID() string {
	var id string
	_ = u.pool.pool.QueryRow(context.Background(),
		`SELECT gen_random_uuid()::text`).Scan(&id)
	return id
}

// emptySupplierDirectory, application.SupplierDirectory port'unu karşılar.
//
// Tedarikçi İş ortakları modülünde yaşıyor ve bu testlerin sorusu değil:
// burada sınanan şey formül hesabı. Boş defter veriliyor ki test başka bir
// modülün veritabanını ayağa kaldırmak zorunda kalmasın.
type emptySupplierDirectory struct{}

func (emptySupplierDirectory) List(context.Context) ([]application.NamedRecord, error) {
	return nil, nil
}

func (emptySupplierDirectory) Create(context.Context, string) (application.NamedRecord, error) {
	return application.NamedRecord{}, nil
}

func (emptySupplierDirectory) Names(context.Context, []string) (map[string]string, error) {
	return map[string]string{}, nil
}

// scenario, bir uçtan uca testin kullandığı handler'ları bir arada tutar.
type scenario struct {
	d repos

	createItem      *command.CreateItemHandler
	writeRecipe     *command.SetComponentLinesHandler
	saveDocument    *command.CreateStockDocumentHandler
	closeDocument   *command.ReverseStockDocumentHandler
	deleteItem      *command.DeleteItemHandler
	updateItem      *command.UpdateItemHandler
	writeAttributes *command.SetItemAttributesHandler
	readItem        *query.GetItemHandler
	readGroup       *query.GetItemGroupHandler
	updateGroup     *command.UpdateItemGroupHandler
	deleteGroup     *command.DeleteItemGroupHandler
	rootNames       *query.ListRootNamesHandler
	listGroups      *query.ListItemGroupsHandler
	listItems       *query.ListItemsHandler
	listProductions *query.ListProductionRecordsHandler
}

func setupScenario(t *testing.T) scenario {
	t.Helper()
	d := build(t)

	items := postgres.NewItemRepo(d.pool.Pool)
	comp := postgres.NewCompositionRepo(d.pool.Pool)
	mov := postgres.NewMovementRepo(d.pool.Pool)
	prod := postgres.NewProductionRepo(d.pool.Pool)
	units := postgres.NewUnitRepo(d.pool.Pool)
	brands := postgres.NewBrandRepo(d.pool.Pool)
	ids := uuidGenerator{pool: &d}

	return scenario{
		d:           d,
		createItem:  command.NewCreateItemHandler(items, units, ids),
		writeRecipe: command.NewSetComponentLinesHandler(items, comp),
		saveDocument: command.NewCreateStockDocumentHandler(items, comp, mov, units,
			brands, ids),
		closeDocument:   command.NewReverseStockDocumentHandler(mov, ids),
		deleteItem:      command.NewDeleteItemHandler(items, comp, prod, postgres.NewProductRepo(d.pool.Pool)),
		updateItem:      command.NewUpdateItemHandler(items, units, mov, ids),
		writeAttributes: command.NewSetItemAttributesHandler(items),
		readItem: query.NewGetItemHandler(items, comp, mov, units,
			emptySupplierDirectory{}),
		readGroup:       query.NewGetItemGroupHandler(items),
		updateGroup:     command.NewUpdateItemGroupHandler(items),
		deleteGroup:     command.NewDeleteItemGroupHandler(items),
		rootNames:       query.NewListRootNamesHandler(items),
		listGroups:      query.NewListItemGroupsHandler(items),
		listItems:       query.NewListItemsHandler(items),
		listProductions: query.NewListProductionRecordsHandler(prod),
	}
}

// item, senaryoda bir kalem açar ve kimliğini döndürür.
func (s scenario) item(t *testing.T, name, code, unitID string) string {
	t.Helper()
	resp, err := s.createItem.Handle(context.Background(), &command.CreateItemRequest{
		SellerID: sellerID, Name: name, StockCode: code, UnitID: unitID,
		ItemType: string(domain.TypeProductionComponent),
	})
	if err != nil {
		t.Fatalf("%s kalemi açılamadı: %v", name, err)
	}
	return resp.ID
}

// balance, kalemin eldeki miktarını liste sorgusundan okur.
//
// Doğrudan SQL'den değil SORGUDAN okunuyor: kullanıcının ekranda gördüğü
// sayı bu ve sınanması gereken de o.
func (s scenario) balance(t *testing.T, itemID string) application.ItemWithBalance {
	t.Helper()
	resp, err := s.listItems.Handle(context.Background(), &query.ListItemsRequest{
		SellerID: sellerID, Limit: 100,
	})
	if err != nil {
		t.Fatalf("kalem listesi alınamadı: %v", err)
	}
	for _, it := range resp.Items {
		if it.ID == itemID {
			return it
		}
	}
	t.Fatalf("kalem listede yok: %s", itemID)
	return application.ItemWithBalance{}
}

// ── 14.4 ───────────────────────────────────────────────────────────────────
//
// Kalem aç -> reçete yaz -> on kalemlik mal girişi -> üretim -> ters fiş.
// Her adımda bakiye elle hesaplanan değerle karşılaştırılıyor.
func TestEndToEndDocumentProductionAndReversal(t *testing.T) {
	s := setupScenario(t)
	ctx := context.Background()

	// ── 1. Kalemler ──
	granule := s.item(t, "Granül", "GRN-1", s.d.kg)
	reel := s.item(t, "Bobin", "BOB-1", s.d.kg)
	bag := s.item(t, "Şeffaf poşet", "PST-1", s.d.quantity)

	// Fişin on satırını doldurmak için yedi kalem daha.
	others := make([]string, 0, 7)
	for i := 0; i < 7; i++ {
		others = append(others,
			s.item(t, "Sarf "+string(rune('A'+i)),
				"SRF-"+string(rune('A'+i)), s.d.quantity))
	}

	// ── 2. Reçete: 1 poşet = 0,0233 kg granül + 0,002 kg bobin ──
	//
	// Kesirli miktar bilerek: 420 kg / 18.000 adet = 0,0233. numeric(14,3)
	// bu sayıyı 0,023'e yuvarlıyor ve 18.000 adette 5,4 kg kayıyor.
	if _, err := s.writeRecipe.Handle(ctx, &command.SetComponentLinesRequest{
		SellerID: sellerID, ItemID: bag,
		Lines: []command.ComponentLineInput{
			{ComponentItemID: granule, Quantity: "0,0233"},
			{ComponentItemID: reel, Quantity: "0,002"},
		},
	}); err != nil {
		t.Fatalf("reçete yazılamadı: %v", err)
	}

	// ── 3. On kalemlik mal girişi ──
	rows := []command.DocumentLineInput{
		{ItemID: granule, Quantity: "500", UnitPrice: "42,50"},
		{ItemID: reel, Quantity: "120", UnitPrice: "61,00"},
	}
	for _, id := range others {
		rows = append(rows,
			command.DocumentLineInput{ItemID: id, Quantity: "10", UnitPrice: "3,00"})
	}
	// Onuncu satır: aynı granülden ikinci parti, başka fiyata.
	rows = append(rows,
		command.DocumentLineInput{ItemID: granule, Quantity: "250", UnitPrice: "44,00"})

	if len(rows) != 10 {
		t.Fatalf("%d satır, 10 bekleniyordu", len(rows))
	}

	inbound, err := s.saveDocument.Handle(ctx, &command.CreateStockDocumentRequest{
		SellerID: sellerID, Kind: string(domain.DocumentGoodsReceipt),
		Date: "2026-12-01", SupplierID: supplierID, WaybillNo: "IRS-77",
		Lines: rows,
	})
	if err != nil {
		t.Fatalf("mal girişi fişi kaydedilemedi: %v", err)
	}
	if inbound.NeedsConfirmation {
		t.Fatal("giriş fişi eksiye düşme onayı istedi")
	}

	// Elle hesap: granül 500 + 250 = 750, bobin 120.
	if g := s.balance(t, granule); g.Balance != "750" {
		t.Errorf("granül bakiyesi %s, 750 bekleniyordu", g.Balance)
	}
	if b := s.balance(t, reel); b.Balance != "120" {
		t.Errorf("bobin bakiyesi %s, 120 bekleniyordu", b.Balance)
	}

	// ── 4. Üretim: reçetesi olan kaleme giriş ──
	//
	// Kullanıcı yalnız "18.000 poşet girdi" diyor. Tüketilen miktarları
	// yazmıyor; reçeteden hesaplanıyor.
	production, err := s.saveDocument.Handle(ctx, &command.CreateStockDocumentRequest{
		SellerID: sellerID, Kind: string(domain.DocumentGoodsReceipt),
		Date: "2026-12-02",
		Lines: []command.DocumentLineInput{
			{ItemID: bag, Quantity: "18000"},
		},
	})
	if err != nil {
		t.Fatalf("üretim fişi kaydedilemedi: %v", err)
	}
	if production.NeedsConfirmation {
		t.Fatalf("üretim fişi onay istedi: %+v", production.Shortfalls)
	}

	// BİLEŞEN BAKİYELERİ DEĞİŞMİYOR: üretim bileşenin defterine hareket
	// yazmıyor. Stok sipariş geldikçe düşüyor.
	if g := s.balance(t, granule); g.Balance != "750" {
		t.Errorf("granül bakiyesi %s, 750 kalmalıydı", g.Balance)
	}
	if b := s.balance(t, reel); b.Balance != "120" {
		t.Errorf("bobin bakiyesi %s, 120 kalmalıydı", b.Balance)
	}
	if p := s.balance(t, bag); p.Balance != "18000" {
		t.Errorf("poşet bakiyesi %s, 18000 bekleniyordu", p.Balance)
	}

	// Üretim kaydı yazıldı ve fişe bağlı.
	records, err := s.listProductions.Handle(ctx, &query.ListProductionRecordsRequest{
		SellerID: sellerID, Limit: 20,
	})
	if err != nil {
		t.Fatalf("üretim kayıtları alınamadı: %v", err)
	}
	if len(records.Records) != 1 {
		t.Fatalf("%d üretim kaydı, 1 bekleniyordu", len(records.Records))
	}
	if records.Records[0].DocumentID != production.DocumentID {
		t.Errorf("üretim kaydı fişe bağlanmadı: %q != %q",
			records.Records[0].DocumentID, production.DocumentID)
	}
	if records.Records[0].Reversed {
		t.Error("yeni üretim kaydı kapatılmış görünüyor")
	}

	// ── 5. Ters fiş: üretim fişini kapat ──
	//
	// Üretim kaydının ayrı bir iptal ucu yok: hareketleri fişe bağlı olduğu
	// için ters fiş hepsini bir kerede geri alıyor.
	if _, err := s.closeDocument.Handle(ctx, &command.ReverseStockDocumentRequest{
		DocumentID: production.DocumentID, SellerID: sellerID,
	}); err != nil {
		t.Fatalf("ters fiş yazılamadı: %v", err)
	}

	// Bakiyeler üretimden önceki hâline döndü.
	if g := s.balance(t, granule); g.Balance != "750" {
		t.Errorf("ters fişten sonra granül %s, 750 bekleniyordu", g.Balance)
	}
	if b := s.balance(t, reel); b.Balance != "120" {
		t.Errorf("ters fişten sonra bobin %s, 120 bekleniyordu", b.Balance)
	}
	if p := s.balance(t, bag); p.Balance != "0" {
		t.Errorf("ters fişten sonra poşet %s, 0 bekleniyordu", p.Balance)
	}

	// Üretim kaydı SİLİNMEDİ; kapatılmış görünüyor.
	records, err = s.listProductions.Handle(ctx, &query.ListProductionRecordsRequest{
		SellerID: sellerID, Limit: 20,
	})
	if err != nil {
		t.Fatalf("üretim kayıtları alınamadı: %v", err)
	}
	if len(records.Records) != 1 {
		t.Fatalf("%d üretim kaydı, 1 bekleniyordu (kayıt silinmiyor)",
			len(records.Records))
	}
	if !records.Records[0].Reversed {
		t.Error("fişi kapatılmış üretim kaydı kapatılmış görünmüyor")
	}

	// Aynı fiş ikinci kez kapatılamıyor.
	_, err = s.closeDocument.Handle(ctx, &command.ReverseStockDocumentRequest{
		DocumentID: production.DocumentID, SellerID: sellerID,
	})
	expectCode(t, err, "catalog.already_reversed", "kapatılmış fişi yeniden kapatma")

	// Giriş fişi hâlâ açık ve kapatılabiliyor.
	if _, err := s.closeDocument.Handle(ctx, &command.ReverseStockDocumentRequest{
		DocumentID: inbound.DocumentID, SellerID: sellerID,
	}); err != nil {
		t.Fatalf("giriş fişi kapatılamadı: %v", err)
	}
	if g := s.balance(t, granule); g.Balance != "0" {
		t.Errorf("iki fiş de kapatılınca granül %s, 0 bekleniyordu", g.Balance)
	}
}

// ── 14.5 ───────────────────────────────────────────────────────────────────
//
// Eldekinden fazla çıkış -> kalem eksi işaretine düşüyor -> giriş fişi ->
// işaret kalkıyor. "Eksideki kalemler" süzgeci iki durumu da doğru
// gösteriyor.
func TestEndToEndNegativeBalanceFlag(t *testing.T) {
	s := setupScenario(t)
	ctx := context.Background()

	thread := s.item(t, "İplik 40/1", "IP-401", s.d.kg)
	button := s.item(t, "Düğme", "DG-4", s.d.quantity)

	// ── 1. Önce 10 kg iplik girişi ──
	if _, err := s.saveDocument.Handle(ctx, &command.CreateStockDocumentRequest{
		SellerID: sellerID, Kind: string(domain.DocumentGoodsReceipt),
		Date: "2026-12-01", SupplierID: supplierID,
		Lines: []command.DocumentLineInput{
			{ItemID: thread, Quantity: "10", UnitPrice: "120"},
			{ItemID: button, Quantity: "500", UnitPrice: "0,12"},
		},
	}); err != nil {
		t.Fatalf("giriş fişi kaydedilemedi: %v", err)
	}

	// ── 2. Eldekinden fazla çıkış: 15 kg ──
	//
	// Kayıt REDDEDİLMİYOR, önce onay isteniyor. Engellenseydi kullanıcı
	// fiilen yaptığı işi kaydedemez ve uydurma bir giriş fişi açardı.
	issueRequest := &command.CreateStockDocumentRequest{
		SellerID: sellerID, Kind: string(domain.DocumentIssue),
		Date: "2026-12-05",
		Lines: []command.DocumentLineInput{
			{ItemID: thread, Quantity: "15", Reason: string(domain.ReasonInternalUse)},
		},
	}

	unconfirmed, err := s.saveDocument.Handle(ctx, issueRequest)
	if err != nil {
		t.Fatalf("eksiye düşen çıkış hata vermemeliydi: %v", err)
	}
	if !unconfirmed.NeedsConfirmation {
		t.Fatal("eksiye düşme onayı istenmedi")
	}
	if len(unconfirmed.Shortfalls) != 1 || unconfirmed.Shortfalls[0].Shortfall != "-5" {
		t.Fatalf("eksiklik yanlış: %+v", unconfirmed.Shortfalls)
	}
	if unconfirmed.Shortfalls[0].UnitName != "kg" {
		t.Errorf("eksiklik birimi %q, kg bekleniyordu",
			unconfirmed.Shortfalls[0].UnitName)
	}
	// Onay gelmeden HİÇBİR ŞEY yazılmadı.
	if i := s.balance(t, thread); i.Balance != "10" {
		t.Errorf("onay gelmeden bakiye değişti: %s", i.Balance)
	}

	// ── 3. Onaylı kayıt: kalem eksiye düşüyor ──
	issueRequest.ConfirmNegative = true
	issues, err := s.saveDocument.Handle(ctx, issueRequest)
	if err != nil {
		t.Fatalf("onaylı çıkış kaydedilemedi: %v", err)
	}

	i := s.balance(t, thread)
	if i.Balance != "-5" {
		t.Errorf("iplik bakiyesi %s, -5 bekleniyordu", i.Balance)
	}
	if !i.IsNegative {
		t.Error("eksi bakiyeli kalem işaretlenmedi")
	}

	// Süzgeç: yalnız eksideki kalem dönüyor ve SAYAÇ süzülmüş sonucun
	// toplamını gösteriyor.
	negatives, err := s.listItems.Handle(ctx, &query.ListItemsRequest{
		SellerID: sellerID, NegativeOnly: true, Limit: 100,
	})
	if err != nil {
		t.Fatalf("süzgeçli liste alınamadı: %v", err)
	}
	if negatives.Page.Total != 1 || len(negatives.Items) != 1 {
		t.Fatalf("%d kayıt / toplam %d, 1 bekleniyordu",
			len(negatives.Items), negatives.Page.Total)
	}
	if negatives.Items[0].ID != thread {
		t.Errorf("süzgeç yanlış kalemi döndürdü: %s", negatives.Items[0].Name)
	}

	// ── 4. Giriş fişi: işaret kalkıyor ──
	if _, err := s.saveDocument.Handle(ctx, &command.CreateStockDocumentRequest{
		SellerID: sellerID, Kind: string(domain.DocumentGoodsReceipt),
		Date: "2026-12-06", SupplierID: supplierID,
		Lines: []command.DocumentLineInput{
			{ItemID: thread, Quantity: "25", UnitPrice: "125"},
		},
	}); err != nil {
		t.Fatalf("düzeltici giriş fişi kaydedilemedi: %v", err)
	}

	i = s.balance(t, thread)
	if i.Balance != "20" {
		t.Errorf("iplik bakiyesi %s, 20 bekleniyordu (-5 + 25)", i.Balance)
	}
	if i.IsNegative {
		t.Error("giriş fişinden sonra eksi işareti kalkmadı")
	}

	// Süzgeç artık hiçbir kalem döndürmüyor.
	negatives, err = s.listItems.Handle(ctx, &query.ListItemsRequest{
		SellerID: sellerID, NegativeOnly: true, Limit: 100,
	})
	if err != nil {
		t.Fatalf("süzgeçli liste alınamadı: %v", err)
	}
	if negatives.Page.Total != 0 || len(negatives.Items) != 0 {
		t.Errorf("%d kayıt / toplam %d, 0 bekleniyordu",
			len(negatives.Items), negatives.Page.Total)
	}

	// Çıkış fişi ters fişle kapatılınca bakiye 45'e çıkıyor: 20 + 25.
	if _, err := s.closeDocument.Handle(ctx, &command.ReverseStockDocumentRequest{
		DocumentID: issues.DocumentID, SellerID: sellerID,
	}); err != nil {
		t.Fatalf("çıkış fişi kapatılamadı: %v", err)
	}
	if i := s.balance(t, thread); i.Balance != "35" {
		t.Errorf("çıkış kapatılınca iplik %s, 35 bekleniyordu (20 + 15)",
			i.Balance)
	}
}

// ── Satıcı seçimi ──────────────────────────────────────────────────────────
//
// Kalem formunun üstündeki satıcı kutusunda seçilen satıcı, kaydın gerçekten
// o satıcıya yazılmasına yetiyor mu? Ekranın yaptığı sıra aynen yapılıyor:
// birim listesi boş -> varsayılanlar kuruluyor -> kalem o birimle açılıyor ->
// liste tazeleniyor.
//
// Kritik olan son iki iddia: kayıt SEÇİLEN satıcıda görünüyor ve DİĞER
// satıcıda görünmüyor (ADR-0036). Yalnız "kaydedildi" demek yeterli değil,
// çünkü yanlış satıcıya yazılan kayıt da kaydedilmiş olurdu.
func TestEndToEndItemSavedUnderSelectedSeller(t *testing.T) {
	d := build(t)
	ids := uuidGenerator{pool: &d}
	units := postgres.NewUnitRepo(d.pool.Pool)
	items := postgres.NewItemRepo(d.pool.Pool)

	setupUnit := command.NewSeedDefaultUnitsHandler(units, ids)
	unitList := query.NewListUnitsHandler(units)
	createItem := command.NewCreateItemHandler(items, units, ids)
	listItems := query.NewListItemsHandler(items)
	ctx := context.Background()

	// ── 1 · Varsayılan birimler kuruluyor ──
	//
	// kur(t) iki birim açıyor (kg, adet); varsayılanlar onların üstüne
	// ekleniyor.
	created, err := setupUnit.Handle(ctx, &command.SeedDefaultUnitsRequest{
		SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("varsayılan birimler kurulamadı: %v", err)
	}
	for _, name := range domain.DefaultUnitNames() {
		found := false
		for _, k := range *created {
			if domain.SameName(k.Name, name) {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("varsayılan birim listede yok: %s", name)
		}
	}

	// ── 2 · Tekrar çağrılınca kopya doğmuyor ──
	//
	// İstemci ağ koptuğunda tekrar deniyor; her denemede yeni kayıt
	// doğsaydı liste şişerdi.
	second, err := setupUnit.Handle(ctx, &command.SeedDefaultUnitsRequest{
		SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("ikinci kurulum hata verdi: %v", err)
	}
	if len(*second) != len(*created) {
		t.Fatalf("ikinci kurulum liste boyunu değiştirdi: %d -> %d",
			len(*created), len(*second))
	}

	// ── 2b · Yazım düzeltiliyor ──
	//
	// kur(t) birimleri küçük harfle açıyor ("adet"). Arama büyük küçük
	// harfe bakmadığı için kurulum yeni kayıt doğurmuyor; var olanın
	// YAZIMINI düzeltmesi gerekiyor.
	for _, k := range *second {
		if canonical := domain.CanonicalUnitName(k.Name); canonical != "" {
			if k.Name != canonical {
				t.Fatalf("birim yazımı düzeltilmedi: %q, %q bekleniyordu",
					k.Name, canonical)
			}
		}
	}
	for _, k := range *second {
		if domain.SameName(k.Name, "Adet") && k.Name != "Adet" {
			t.Fatalf("adet birimi %q olarak kaldı", k.Name)
		}
	}

	// ── 3 · Birimler ÖTEKİ satıcıya sızmıyor ──
	otherUnits, err := unitList.Handle(ctx, &query.ListUnitsRequest{
		SellerID: otherSeller,
	})
	if err != nil {
		t.Fatalf("öteki satıcının birimleri okunamadı: %v", err)
	}
	if len(*otherUnits) != 0 {
		t.Fatalf("öteki satıcıda %d birim göründü, 0 bekleniyordu",
			len(*otherUnits))
	}

	// ── 4 · Kurulan birimlerden biriyle kalem açılıyor ──
	var kgUnitID string
	for _, k := range *created {
		if domain.SameName(k.Name, "Kilogram") {
			kgUnitID = k.ID
			break
		}
	}
	if kgUnitID == "" {
		t.Fatal("Kilogram birimi kurulmadı")
	}

	opened, err := createItem.Handle(ctx, &command.CreateItemRequest{
		SellerID:  sellerID,
		Name:      "Granül",
		StockCode: "GRN-01",
		UnitID:    kgUnitID,
		ItemType:  string(domain.TypeProductionComponent),
	})
	if err != nil {
		t.Fatalf("kalem açılamadı: %v", err)
	}

	// ── 5 · SEÇİLEN satıcının listesinde görünüyor ──
	ours, err := listItems.Handle(ctx, &query.ListItemsRequest{
		SellerID: sellerID, Limit: 100,
	})
	if err != nil {
		t.Fatalf("kalem listesi alınamadı: %v", err)
	}
	found := false
	for _, it := range ours.Items {
		if it.ID == opened.ID {
			found = true
			if it.UnitName != "Kilogram" {
				t.Fatalf("birim %q geldi, Kilogram bekleniyordu", it.UnitName)
			}
		}
	}
	if !found {
		t.Fatal("kalem kendi satıcısının listesinde yok")
	}

	// ── 6 · ÖTEKİ satıcının listesinde görünmüyor ──
	other, err := listItems.Handle(ctx, &query.ListItemsRequest{
		SellerID: otherSeller, Limit: 100,
	})
	if err != nil {
		t.Fatalf("öteki satıcının listesi alınamadı: %v", err)
	}
	for _, it := range other.Items {
		if it.ID == opened.ID {
			t.Fatal("kalem BAŞKA satıcının listesinde göründü (ADR-0036)")
		}
	}

	// ── 7 · Satıcı kimliği olmadan sorgu reddediliyor ──
	if _, err := listItems.Handle(ctx, &query.ListItemsRequest{
		Limit: 100,
	}); err == nil {
		t.Fatal("satıcısız liste sorgusu kabul edildi (ADR-0036)")
	}
	if _, err := setupUnit.Handle(ctx, &command.SeedDefaultUnitsRequest{}); err == nil {
		t.Fatal("satıcısız birim kurulumu kabul edildi (ADR-0036)")
	}
}

// ── Ambalaj çarpanı ────────────────────────────────────────────────────────
//
// Kullanıcı "1 top aldım, içinde 100 var" diye düşünüyor; defter stok
// biriminde tutuluyor. Senaryo kullanıcının yaptığı işi aynen yapıyor:
// ambalajla giriş -> reçeteyle üretim -> bakiye elle hesaplanan sayıyla
// karşılaştırılıyor.
func TestEndToEndPackMultiplier(t *testing.T) {
	s := setupScenario(t)
	ctx := context.Background()

	a4 := s.item(t, "A4 Kağıdı", "A4-80", s.d.quantity)
	korbell := s.item(t, "9m Korbell", "KRB-9", s.d.quantity)

	// 1 Korbell = 0,25 yaprak A4.
	if _, err := s.writeRecipe.Handle(ctx, &command.SetComponentLinesRequest{
		SellerID: sellerID, ItemID: korbell,
		Lines: []command.ComponentLineInput{
			{ComponentItemID: a4, Quantity: "0,25"},
		},
	}); err != nil {
		t.Fatalf("reçete yazılamadı: %v", err)
	}

	// ── 1 · Ambalajla giriş: 1 Top × 100 = 100 Adet ──
	//
	// Satırda Quantity YOK: miktar çarpımdan geliyor. Fiyat da ambalaj
	// başına: 180 TL/top -> 1,80 TL/yaprak.
	if _, err := s.saveDocument.Handle(ctx, &command.CreateStockDocumentRequest{
		SellerID: sellerID, Kind: "goods_receipt", Date: "2026-12-07",
		SupplierID: supplierID,
		Lines: []command.DocumentLineInput{
			{ItemID: a4, PackName: "Top", PackQuantity: "1",
				PackSize: "100", PackPrice: "180"},
		},
	}); err != nil {
		t.Fatalf("ambalajlı giriş kaydedilemedi: %v", err)
	}

	if g := s.balance(t, a4).Balance; g != "100" {
		t.Fatalf("A4 bakiyesi %q, 100 bekleniyordu", g)
	}

	// ── 2 · Son ambalaj öneriliyor ──
	item := s.balance(t, a4)
	if item.LastPackName != "Top" {
		t.Fatalf("son ambalaj %q, Top bekleniyordu", item.LastPackName)
	}
	if item.LastPackSize != "100" {
		t.Fatalf("son ambalaj boyu %q, 100 bekleniyordu", item.LastPackSize)
	}

	// ── 3 · Aynı kalem FARKLI ambalajla ──
	//
	// Ambalaj kalemin alanı olsaydı bu giriş birincinin bilgisini bozardı.
	if _, err := s.saveDocument.Handle(ctx, &command.CreateStockDocumentRequest{
		SellerID: sellerID, Kind: "goods_receipt", Date: "2026-12-07",
		SupplierID: supplierID,
		Lines: []command.DocumentLineInput{
			{ItemID: a4, PackName: "Top", PackQuantity: "2", PackSize: "250"},
		},
	}); err != nil {
		t.Fatalf("ikinci ambalajlı giriş kaydedilemedi: %v", err)
	}

	// 100 + 500 = 600
	if g := s.balance(t, a4).Balance; g != "600" {
		t.Fatalf("A4 bakiyesi %q, 600 bekleniyordu", g)
	}
	if b := s.balance(t, a4).LastPackSize; b != "250" {
		t.Fatalf("son ambalaj boyu %q, 250 bekleniyordu", b)
	}

	// ── 4 · Üretim reçeteden düşüyor ──
	//
	// 400 Korbell x 0,25 = 100 yaprak. Reçete STOK BİRİMİNDE yazılı;
	// ambalajın üretimle hiçbir ilişkisi yok.
	if _, err := s.saveDocument.Handle(ctx, &command.CreateStockDocumentRequest{
		SellerID: sellerID, Kind: "goods_receipt", Date: "2026-12-07",
		Lines: []command.DocumentLineInput{
			{ItemID: korbell, Quantity: "400"},
		},
	}); err != nil {
		t.Fatalf("üretim kaydedilemedi: %v", err)
	}

	// A4 DEĞİŞMİYOR: üretim bileşenin defterine dokunmuyor.
	if g := s.balance(t, a4).Balance; g != "600" {
		t.Fatalf("üretim sonrası A4 %q, 600 kalmalıydı", g)
	}
	if g := s.balance(t, korbell).Balance; g != "400" {
		t.Fatalf("Korbell %q, 400 bekleniyordu", g)
	}

	// ── 5 · Eksik ambalaj bilgisi reddediliyor ──
	if _, err := s.saveDocument.Handle(ctx, &command.CreateStockDocumentRequest{
		SellerID: sellerID, Kind: "goods_receipt", Date: "2026-12-07",
		SupplierID: supplierID,
		Lines: []command.DocumentLineInput{
			{ItemID: a4, PackName: "Top", PackSize: "100"},
		},
	}); err == nil {
		t.Fatal("yarım ambalaj bilgisi kabul edildi")
	}

	// ── 6 · Ambalaj yalnız mal girişinde ──
	if _, err := s.saveDocument.Handle(ctx, &command.CreateStockDocumentRequest{
		SellerID: sellerID, Kind: "scrap", Date: "2026-12-07",
		Lines: []command.DocumentLineInput{
			{ItemID: a4, PackName: "Top", PackQuantity: "1",
				PackSize: "100", Reason: "damaged"},
		},
	}); err == nil {
		t.Fatal("fire fişinde ambalaj kabul edildi")
	}
}

// ── 13.3 ───────────────────────────────────────────────────────────────────
//
// Kalem silmenin üç yolu da GERÇEK veritabanında sınanıyor: silinen kalem,
// hareketi yüzünden silinemeyen kalem, bileşen olduğu için silinemeyen kalem.
func TestEndToEndItemDeletion(t *testing.T) {
	s := setupScenario(t)
	ctx := context.Background()

	empty := s.item(t, "Boş Kalem", "SIL-001", s.d.quantity)
	withMovements := s.item(t, "Hareketli Kalem", "SIL-002", s.d.quantity)
	component := s.item(t, "A4 Kağıt", "SIL-003", s.d.quantity)
	parent := s.item(t, "Korbell Poşet", "SIL-004", s.d.quantity)

	// Hareketli kaleme mal girişi; bileşen kalemi başka kalemin reçetesine.
	if _, err := s.saveDocument.Handle(ctx, &command.CreateStockDocumentRequest{
		SellerID: sellerID, Kind: string(domain.DocumentGoodsReceipt),
		Date: "2026-12-01", SupplierID: supplierID, WaybillNo: "SIL-IRS",
		Lines: []command.DocumentLineInput{
			{ItemID: withMovements, Quantity: "5", UnitPrice: "10,00"},
		},
	}); err != nil {
		t.Fatalf("mal girişi fişi kaydedilemedi: %v", err)
	}
	if _, err := s.writeRecipe.Handle(ctx, &command.SetComponentLinesRequest{
		SellerID: sellerID, ItemID: parent,
		Lines: []command.ComponentLineInput{
			{ComponentItemID: component, Quantity: "0,25"},
		},
	}); err != nil {
		t.Fatalf("reçete yazılamadı: %v", err)
	}

	// ── 1. Hiç kullanılmamış kalem gerçekten siliniyor ──
	if _, err := s.deleteItem.Handle(ctx, &command.DeleteItemRequest{
		SellerID: sellerID, ItemID: empty,
	}); err != nil {
		t.Fatalf("boş kalem silinemedi: %v", err)
	}
	list, err := s.listItems.Handle(ctx, &query.ListItemsRequest{
		SellerID: sellerID, Limit: 100,
	})
	if err != nil {
		t.Fatalf("kalem listesi alınamadı: %v", err)
	}
	for _, it := range list.Items {
		if it.ID == empty {
			t.Fatal("silinen kalem listede hâlâ duruyor")
		}
	}

	// ── 2. Hareketi olan kalem silinmiyor ──
	_, err = s.deleteItem.Handle(ctx, &command.DeleteItemRequest{
		SellerID: sellerID, ItemID: withMovements,
	})
	if code := apperr.CodeOf(err); code != "catalog.item_has_movements" {
		t.Fatalf("hareketli kalem: hata kodu %q, catalog.item_has_movements bekleniyordu", code)
	}
	// Kalem ve bakiyesi yerinde: reddedilen silme hiçbir şeye dokunmuyor.
	if b := s.balance(t, withMovements); b.Balance != "5" {
		t.Errorf("reddedilen silmeden sonra bakiye %q, \"5\" bekleniyordu", b.Balance)
	}

	// ── 3. Başka kalemin içeriğinde geçen kalem silinmiyor ──
	_, err = s.deleteItem.Handle(ctx, &command.DeleteItemRequest{
		SellerID: sellerID, ItemID: component,
	})
	if code := apperr.CodeOf(err); code != "catalog.item_in_use_as_component" {
		t.Fatalf("bileşen kalem: hata kodu %q, catalog.item_in_use_as_component bekleniyordu", code)
	}
	// Mesaj ÜST kalemin adını taşıyor: kullanıcı ekranda UUID arayamaz.
	if message := apperr.MessageOf(err); !strings.Contains(message, "Korbell Poşet") {
		t.Errorf("hata mesajı üst kalemin adını taşımıyor: %s", message)
	}

	// ── 4. Üst kalem silinince bileşen serbest kalıyor ──
	//
	// Üstün KENDİ içerik satırları onunla birlikte gidiyor; bileşenin
	// kendisine dokunulmuyor.
	if _, err := s.deleteItem.Handle(ctx, &command.DeleteItemRequest{
		SellerID: sellerID, ItemID: parent,
	}); err != nil {
		t.Fatalf("üst kalem silinemedi: %v", err)
	}
	if _, err := s.deleteItem.Handle(ctx, &command.DeleteItemRequest{
		SellerID: sellerID, ItemID: component,
	}); err != nil {
		t.Fatalf("üstü silinen bileşen hâlâ silinemiyor: %v", err)
	}
}

// ── 14.1 ───────────────────────────────────────────────────────────────────
//
// Ana kalem adı listesi KATEGORİLERİ listeliyor, kalemleri değil.
//
// Bu testin eski hâli ana kalemi bir KALEM sanıyordu: üç kalem açıp
// "reçete yazılınca bileşen listeden düşer" diye sınıyordu. ADR-0041'den
// sonra ana kalem bir kategori (catalog.item_groups) ve o soru ortadan
// kalktı — kategori hiçbir zaman bileşen olmuyor. Test yeni modele göre
// yazıldı.
//
// Gerçek veritabanında sınanıyor çünkü kategori bul-ya-da-aç ve sıralama
// tek SQL cümlesinde yaşıyor.
func TestEndToEndItemGroupNames(t *testing.T) {
	s := setupScenario(t)
	ctx := context.Background()

	// kategoride, verilen ana kalem adı altında bir asıl kalem açıyor.
	inCategory := func(name, code, category string) string {
		t.Helper()
		resp, err := s.createItem.Handle(ctx, &command.CreateItemRequest{
			SellerID: sellerID, Name: name, StockCode: code, UnitID: s.d.quantity,
			ItemType: string(domain.TypeProductionComponent), GroupName: category,
		})
		if err != nil {
			t.Fatalf("%s kalemi açılamadı: %v", name, err)
		}
		return resp.ID
	}

	// Üç kategori, dört kalem. "A4 Kağıt" altında iki kalem var:
	// kategori bir KEZ listelenmek zorunda.
	inCategory("Navigator 1 Top", "KOK-001", "A4 Kağıt")
	component := inCategory("Lügaz A4 80gr", "KOK-002", "A4 Kağıt")
	parent := inCategory("Lügaz Bobin", "KOK-003", "Bobin")
	inCategory("Fotokopi Kağıdı", "KOK-004", "A4 Fotokopi")

	// ── 1. Kategoriler listelenir, kalem adları DEĞİL ──
	resp, err := s.rootNames.Handle(ctx, &query.ListRootNamesRequest{
		SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("ad listesi alınamadı: %v", err)
	}
	if resp.Total != 3 {
		t.Fatalf("toplam %d, 3 kategori bekleniyordu: %v",
			resp.Total, resp.Names)
	}
	for _, name := range resp.Names {
		if name == "Navigator 1 Top" || name == "Lügaz A4 80gr" {
			t.Errorf("kalem adı kategori listesinde: %q", name)
		}
	}

	// ── 2. Kalem bileşen olunca kategorisi listeden DÜŞMÜYOR ──
	//
	// Eski modelde düşüyordu: ana kalem bir kalemdi ve bileşen olan kalem
	// listeden çıkıyordu. Kategori bileşen olmuyor, o yüzden kalıyor.
	if _, err := s.writeRecipe.Handle(ctx, &command.SetComponentLinesRequest{
		SellerID: sellerID, ItemID: parent,
		Lines: []command.ComponentLineInput{
			{ComponentItemID: component, Quantity: "1"},
		},
	}); err != nil {
		t.Fatalf("reçete yazılamadı: %v", err)
	}

	resp, err = s.rootNames.Handle(ctx, &query.ListRootNamesRequest{
		SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("ad listesi alınamadı: %v", err)
	}
	if resp.Total != 3 {
		t.Fatalf("reçeteden sonra toplam %d, 3 bekleniyordu: %v",
			resp.Total, resp.Names)
	}
	found := false
	for _, name := range resp.Names {
		if name == "A4 Kağıt" {
			found = true
		}
	}
	if !found {
		t.Errorf("bileşeni olan kategori listede yok: %v", resp.Names)
	}

	// ── 3. Sıralama: aranan metinle BAŞLAYAN önce, kısa olan önce ──
	resp, err = s.rootNames.Handle(ctx, &query.ListRootNamesRequest{
		SellerID: sellerID, Search: "A4",
	})
	if err != nil {
		t.Fatalf("ad listesi alınamadı: %v", err)
	}
	if len(resp.Names) != 2 {
		t.Fatalf("%d ad döndü, 2 bekleniyordu: %v", len(resp.Names), resp.Names)
	}
	// "A4 Kağıt" ile "A4 Fotokopi" ikisi de "A4" ile başlıyor; kısa olan
	// önce geliyor.
	if resp.Names[0] != "A4 Kağıt" {
		t.Errorf("ilk sırada %q, \"A4 Kağıt\" bekleniyordu: %v",
			resp.Names[0], resp.Names)
	}
}

// ── 13.E ───────────────────────────────────────────────────────────────────
//
// Ana Kalemler sayfası GERÇEK veritabanında: kategori, kalem sayısı ve
// toplam. Toplam, kalemlerin toplam formülü sonuçlarından çıkıyor.
func TestEndToEndItemGroupTotals(t *testing.T) {
	s := setupScenario(t)
	ctx := context.Background()

	// Formül: Başlangıç Miktarı × A4 Adedi
	groupTotalFormula := []domain.Token{
		{Kind: domain.TokenField, Value: "opening_quantity"},
		{Kind: domain.TokenOp, Value: "*"},
		{Kind: domain.TokenAttr, Value: "A4 Adedi"},
	}
	attributes := func(quantity string) []application.AttributeResponse {
		return []application.AttributeResponse{
			{Key: "A4 Adedi", Value: quantity, ValueType: "number"},
			{Key: "Ana Kalem Cinsinden Toplam", ValueType: "formula",
				Formula: groupTotalFormula},
		}
	}

	// 5 top x 100 = 500 · 10 top x 250 = 2500
	for _, k := range []struct{ name, code, mustQuantity, quantity string }{
		{"Navigator 1 Top 100 A4", "NAV-1", "5", "100"},
		{"Lutex 1 Top 250 A4", "LUT-1", "10", "250"},
	} {
		if _, err := s.createItem.Handle(ctx, &command.CreateItemRequest{
			SellerID: sellerID, Name: k.name, StockCode: k.code, UnitID: s.d.quantity,
			ItemType:        string(domain.TypeProductionComponent),
			GroupName:       "A4 Kağıdı",
			OpeningQuantity: k.mustQuantity,
			Attributes:      attributes(k.quantity),
		}); err != nil {
			t.Fatalf("%s açılamadı: %v", k.name, err)
		}
	}

	resp, err := s.listGroups.Handle(ctx, &query.ListItemGroupsRequest{
		SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("ana kalem listesi alınamadı: %v", err)
	}
	if len(resp.Groups) != 1 {
		t.Fatalf("%d kategori döndü, 1 bekleniyordu", len(resp.Groups))
	}
	g := resp.Groups[0]
	if g.Name != "A4 Kağıdı" {
		t.Errorf("kategori adı %q, \"A4 Kağıdı\" bekleniyordu", g.Name)
	}
	if g.ItemCount != 2 {
		t.Errorf("kalem sayısı %d, 2 bekleniyordu", g.ItemCount)
	}

	// Toplam = her kalemin formül sonucu: 500 + 2500 = 3000.
	// Formül zaten miktarı içeriyor; miktarla bir daha çarpılsaydı 27500
	// çıkardı.
	if g.Total != "3000" {
		t.Errorf("toplam %q, \"3000\" bekleniyordu", g.Total)
	}
}

// ── 13.F ───────────────────────────────────────────────────────────────────
//
// GÜNCELLEME YOLU: kalem formülsüz açılıyor, sonra Güncelle sayfasından
// formül kuruluyor. Formül kaydedilmek ve toplama girmek zorunda.
//
// Bu testin sebebi gerçek bir hata: Güncelle sayfası özellikleri sunucuya
// hiç göndermiyordu. Formül ekranda kuruluyor, "Kalemi Güncelle" basılıyor,
// kalem kaydediliyor ama formül yok oluyordu. Kullanıcının gördüğü buydu.
func TestEndToEndUpdateSavesFormula(t *testing.T) {
	s := setupScenario(t)
	ctx := context.Background()

	// 1. Kalem FORMÜLSÜZ açılıyor: yalnız "A4 Adedi : 100".
	opened, err := s.createItem.Handle(ctx, &command.CreateItemRequest{
		SellerID: sellerID, Name: "CopyMaster 1 Top 150 A4", StockCode: "CM-1",
		UnitID: s.d.quantity, ItemType: string(domain.TypeProductionComponent),
		GroupName: "A4 Kağıdı", OpeningQuantity: "5",
		Attributes: []application.AttributeResponse{
			{Key: "A4 Adedi", Value: "150", ValueType: "number"},
		},
	})
	if err != nil {
		t.Fatalf("kalem açılamadı: %v", err)
	}

	// Formül yok: kategori toplamı da yok.
	list, err := s.listGroups.Handle(ctx, &query.ListItemGroupsRequest{
		SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("ana kalem listesi alınamadı: %v", err)
	}
	if list.Groups[0].Total != "" {
		t.Errorf("formülsüz kalemde toplam %q döndü, boş bekleniyordu",
			list.Groups[0].Total)
	}

	// 2. Güncelle sayfasının yaptığı iki çağrı: önce kalem, sonra
	// ÖZELLİKLER. İkincisi olmadan formül sunucuya hiç ulaşmıyor.
	if _, err := s.updateItem.Handle(ctx, &command.UpdateItemRequest{
		ItemID: opened.ID, SellerID: sellerID,
		Name: "CopyMaster 1 Top 150 A4", StockCode: "CM-1",
		UnitID: s.d.quantity, ItemType: string(domain.TypeProductionComponent),
		GroupName: "A4 Kağıdı",
	}); err != nil {
		t.Fatalf("kalem güncellenemedi: %v", err)
	}
	if _, err := s.writeAttributes.Handle(ctx, &command.SetItemAttributesRequest{
		ItemID: opened.ID, SellerID: sellerID,
		Attributes: []application.AttributeResponse{
			{Key: "A4 Adedi", Value: "150", ValueType: "number"},
			{Key: domain.GroupTotalAttributeKey, ValueType: "formula", Formula: []domain.Token{
				{Kind: domain.TokenField, Value: "opening_quantity"},
				{Kind: domain.TokenOp, Value: "*"},
				{Kind: domain.TokenAttr, Value: "A4 Adedi"},
			}},
		},
	}); err != nil {
		t.Fatalf("özellikler yazılamadı: %v", err)
	}

	// 3. Toplam artık çıkıyor: 5 top × 150 = 750.
	list, err = s.listGroups.Handle(ctx, &query.ListItemGroupsRequest{
		SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("ana kalem listesi alınamadı: %v", err)
	}
	if list.Groups[0].Total != "750" {
		t.Errorf("toplam %q, \"750\" bekleniyordu", list.Groups[0].Total)
	}

	// 4. Miktar değişince toplam da değişiyor: formülün sonucu saklanmıyor,
	// her okumada yeniden hesaplanıyor.
	if _, err := s.updateItem.Handle(ctx, &command.UpdateItemRequest{
		ItemID: opened.ID, SellerID: sellerID,
		Name: "CopyMaster 1 Top 150 A4", StockCode: "CM-1",
		UnitID: s.d.quantity, ItemType: string(domain.TypeProductionComponent),
		GroupName: "A4 Kağıdı", OpeningQuantity: "10",
	}); err != nil {
		t.Fatalf("açılış miktarı düzeltilemedi: %v", err)
	}
	list, err = s.listGroups.Handle(ctx, &query.ListItemGroupsRequest{
		SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("ana kalem listesi alınamadı: %v", err)
	}
	if list.Groups[0].Total != "1500" {
		t.Errorf("miktar 10'a çıkınca toplam %q, \"1500\" bekleniyordu",
			list.Groups[0].Total)
	}
}

// ── 13.G ───────────────────────────────────────────────────────────────────
//
// ÇAPRAZ BAŞVURU gerçek veritabanında: bir kalemin özelliği BAŞKA bir
// kalemin değerinden ve bir KATEGORİNİN toplamından hesaplanıyor.
//
// Kullanıcının senaryosu: "bu poşete bir A4 kağıdının çeyreği giriyor".
// O sayıyı elle kopyalamak, A4'ün miktarı değiştiğinde yanlışa dönerdi.
func TestEndToEndCrossReference(t *testing.T) {
	s := setupScenario(t)
	ctx := context.Background()

	// A4 kalemi: 5 top, bir topta 150 yaprak, toplamı 750.
	a4, err := s.createItem.Handle(ctx, &command.CreateItemRequest{
		SellerID: sellerID, Name: "CopyMaster 1 Top 150", StockCode: "CM-1",
		UnitID: s.d.quantity, ItemType: string(domain.TypeProductionComponent),
		GroupName: "A4 Kağıdı", OpeningQuantity: "5",
		Attributes: []application.AttributeResponse{
			{Key: "A4 Adedi", Value: "150", ValueType: "number"},
			{Key: domain.GroupTotalAttributeKey, ValueType: "formula",
				Formula: []domain.Token{
					{Kind: domain.TokenField, Value: "opening_quantity"},
					{Kind: domain.TokenOp, Value: "*"},
					{Kind: domain.TokenAttr, Value: "A4 Adedi"},
				}},
		},
	})
	if err != nil {
		t.Fatalf("A4 kalemi açılamadı: %v", err)
	}

	// Kategorinin kimliği, toplamı çağırmak için lazım.
	groups, err := s.listGroups.Handle(ctx, &query.ListItemGroupsRequest{
		SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("ana kalem listesi alınamadı: %v", err)
	}
	if len(groups.Groups) != 1 || groups.Groups[0].Total != "750" {
		t.Fatalf("A4 kategorisinin toplamı %+v, 750 bekleniyordu",
			groups.Groups)
	}
	a4Group := groups.Groups[0].ID

	// Poşet kalemi: 8 adet. İki özelliği de DIŞ kayıttan hesaplanıyor.
	bag, err := s.createItem.Handle(ctx, &command.CreateItemRequest{
		SellerID: sellerID, Name: "Korbel Poşet", StockCode: "POS-1",
		UnitID: s.d.quantity, ItemType: string(domain.TypeProductionComponent),
		GroupName: "Poşet", OpeningQuantity: "8",
		Attributes: []application.AttributeResponse{
			// BAŞKA KALEMİN özelliği: 150 × 0,25 = 37,5
			{Key: "Bir Poşete Giren A4", ValueType: "formula",
				Formula: []domain.Token{
					{Kind: domain.TokenItem, Value: a4.ID, Key: "A4 Adedi",
						Label: "A4 Kağıdı.CopyMaster.A4 Adedi"},
					{Kind: domain.TokenOp, Value: "*"},
					{Kind: domain.TokenNumber, Value: "0,25"},
				}},
			// KATEGORİNİN toplamı: 750 / 4 = 187,5
			{Key: "Kategori Payı", ValueType: "formula",
				Formula: []domain.Token{
					{Kind: domain.TokenGroup, Value: a4Group,
						Label: "A4 Kağıdı.Toplam"},
					{Kind: domain.TokenOp, Value: "/"},
					{Kind: domain.TokenNumber, Value: "4"},
				}},
			// ZİNCİR: kendi alanı × kendi dış başvurulu özelliği.
			// 8 × 37,5 = 300
			{Key: domain.GroupTotalAttributeKey, ValueType: "formula",
				Formula: []domain.Token{
					{Kind: domain.TokenField, Value: "opening_quantity"},
					{Kind: domain.TokenOp, Value: "*"},
					{Kind: domain.TokenAttr, Value: "Bir Poşete Giren A4"},
				}},
		},
	})
	if err != nil {
		t.Fatalf("poşet kalemi açılamadı: %v", err)
	}

	detail, err := s.readItem.Handle(ctx, &query.GetItemRequest{
		SellerID: sellerID, ItemID: bag.ID,
	})
	if err != nil {
		t.Fatalf("poşet kalemi okunamadı: %v", err)
	}
	incoming := map[string]string{}
	for _, a := range detail.Attributes {
		incoming[a.Key] = a.Value
	}
	if incoming["Bir Poşete Giren A4"] != "37.5" {
		t.Errorf("başka kalemden hesap %q, \"37.5\" bekleniyordu",
			incoming["Bir Poşete Giren A4"])
	}
	if incoming["Kategori Payı"] != "187.5" {
		t.Errorf("kategori toplamından hesap %q, \"187.5\" bekleniyordu",
			incoming["Kategori Payı"])
	}
	if incoming[domain.GroupTotalAttributeKey] != "300" {
		t.Errorf("zincirli toplam %q, \"300\" bekleniyordu",
			incoming[domain.GroupTotalAttributeKey])
	}

	// A4'ün miktarı değişince poşetin toplamı DEĞİŞMİYOR: formül A4'ün
	// özelliğini (150) okuyor, miktarını değil. Kategori payı ise
	// DEĞİŞİYOR: kategori toplamı miktardan çıkıyor.
	if _, err := s.updateItem.Handle(ctx, &command.UpdateItemRequest{
		ItemID: a4.ID, SellerID: sellerID, Name: "CopyMaster 1 Top 150",
		StockCode: "CM-1", UnitID: s.d.quantity,
		ItemType:  string(domain.TypeProductionComponent),
		GroupName: "A4 Kağıdı", OpeningQuantity: "10",
	}); err != nil {
		t.Fatalf("A4 miktarı düzeltilemedi: %v", err)
	}

	detail, err = s.readItem.Handle(ctx, &query.GetItemRequest{
		SellerID: sellerID, ItemID: bag.ID,
	})
	if err != nil {
		t.Fatalf("poşet kalemi okunamadı: %v", err)
	}
	incoming = map[string]string{}
	for _, a := range detail.Attributes {
		incoming[a.Key] = a.Value
	}
	// A4 toplamı 10 × 150 = 1500 oldu; payı 1500 / 4 = 375.
	if incoming["Kategori Payı"] != "375" {
		t.Errorf("miktar değişince kategori payı %q, \"375\" bekleniyordu",
			incoming["Kategori Payı"])
	}
	// Sonuç SAKLANMIYOR: her okumada yeniden hesaplanıyor. Saklansaydı
	// burada hâlâ 187,5 görünürdü.
	if incoming["Bir Poşete Giren A4"] != "37.5" {
		t.Errorf("A4 özelliği değişmedi, hesap %q oldu", incoming["Bir Poşete Giren A4"])
	}
}

// ── 13.H ───────────────────────────────────────────────────────────────────
//
// REÇETE, FORMÜL DEĞİL: "her korbel poşette bir A4'ün 0,25'i kullanılıyor"
// denince poşet üretildiğinde A4'ün defterinden düşülmek zorunda.
//
// Bu testin sebebi gerçek bir karışıklık: aynı iş önce FORMÜL özelliğiyle
// kurulmaya çalışıldı. Formül yalnız bir sayı okur ve hiçbir şey tüketmez;
// "A4 Kağıt toplamı × 0,25" yazınca kategorinin TAMAMININ çeyreği çıktı ve
// hiçbir stok hareket etmedi. Tüketen tek mekanizma reçete.
func TestEndToEndComponentsConsumeButFormulaDoesNot(t *testing.T) {
	s := setupScenario(t)
	ctx := context.Background()

	// A4 kalemi: elde 100 adet.
	a4, err := s.createItem.Handle(ctx, &command.CreateItemRequest{
		SellerID: sellerID, Name: "A4 Kağıdı 80gr", StockCode: "A4-80",
		UnitID: s.d.quantity, ItemType: string(domain.TypeProductionComponent),
		GroupName: "A4 Kağıt", OpeningQuantity: "100",
	})
	if err != nil {
		t.Fatalf("A4 kalemi açılamadı: %v", err)
	}

	// Poşet kalemi: elde yok, üretilecek.
	bag, err := s.createItem.Handle(ctx, &command.CreateItemRequest{
		SellerID: sellerID, Name: "Korbell Çöp Poşeti", StockCode: "KRB-1",
		UnitID: s.d.quantity, ItemType: string(domain.TypeProductionComponent),
		GroupName: "Katlanmış Korbell Çöp Poşeti",
	})
	if err != nil {
		t.Fatalf("poşet kalemi açılamadı: %v", err)
	}

	// REÇETE: bir poşet için 0,25 A4. Masaüstünde asıl kalem formundaki
	// "Neyden oluşur" bölümü tam olarak bunu yazıyor.
	if _, err := s.writeRecipe.Handle(ctx, &command.SetComponentLinesRequest{
		SellerID: sellerID, ItemID: bag.ID,
		Lines: []command.ComponentLineInput{
			{ComponentItemID: a4.ID, Quantity: "0,25"},
		},
	}); err != nil {
		t.Fatalf("reçete yazılamadı: %v", err)
	}

	// 100 poşet üretiliyor. Kullanıcı tüketilen A4'ü YAZMIYOR; reçeteden
	// hesaplanıyor.
	production, err := s.saveDocument.Handle(ctx, &command.CreateStockDocumentRequest{
		SellerID: sellerID, Kind: string(domain.DocumentGoodsReceipt),
		Date: "2026-12-09",
		Lines: []command.DocumentLineInput{
			{ItemID: bag.ID, Quantity: "100"},
		},
	})
	if err != nil {
		t.Fatalf("üretim fişi kaydedilemedi: %v", err)
	}
	if production.NeedsConfirmation {
		t.Fatalf("üretim fişi onay istedi: %+v", production.Shortfalls)
	}

	// A4 100 KALIYOR: üretim bileşen düşürmüyor. Reçetenin işi tüketim
	// değil, o günün dondurulmuş kopyasını üretmek.
	if g := s.balance(t, a4.ID); g.Balance != "100" {
		t.Errorf("A4 bakiyesi %s, 100 kalmalıydı", g.Balance)
	}
	if p := s.balance(t, bag.ID); p.Balance != "100" {
		t.Errorf("poşet bakiyesi %s, 100 bekleniyordu", p.Balance)
	}

	// Bileşen miktarı SABİT 1 DEĞİL. Eskiden içerik kutusu her bileşen
	// satırına sabit "1" yazıyordu; o hâlde A4 bakiyesi 0 çıkardı.
	detail, err := s.readItem.Handle(ctx, &query.GetItemRequest{
		SellerID: sellerID, ItemID: bag.ID,
	})
	if err != nil {
		t.Fatalf("poşet kalemi okunamadı: %v", err)
	}
	if len(detail.Components) != 1 {
		t.Fatalf("%d bileşen döndü, 1 bekleniyordu", len(detail.Components))
	}
	if detail.Components[0].Quantity != "0.25" {
		t.Errorf("bileşen miktarı %q, \"0.25\" bekleniyordu",
			detail.Components[0].Quantity)
	}

	// Ters fiş: üretim geri alınınca tüketim de geri geliyor.
	if _, err := s.closeDocument.Handle(ctx, &command.ReverseStockDocumentRequest{
		DocumentID: production.DocumentID, SellerID: sellerID,
	}); err != nil {
		t.Fatalf("ters fiş kaydedilemedi: %v", err)
	}
	if g := s.balance(t, a4.ID); g.Balance != "100" {
		t.Errorf("ters fişten sonra A4 bakiyesi %s, 100 bekleniyordu",
			g.Balance)
	}
}

// ── 13.I ───────────────────────────────────────────────────────────────────
//
// REÇETEDE ANA KALEM: tüketim kategorinin TOPLAMINDAN düşüyor, FIFO ile.
//
// Kullanıcının derdi hangi MARKA A4 olduğu değil: "bir poşete bir A4'ün
// çeyreği giriyor". Kategoride üç marka varsa üçü için üç ayrı satır yazmak
// hem yanlış (üçü birden gitmiyor) hem de marka değişince reçeteyi elle
// düzeltmek demek.
//
// İKİ AYRI BİRİM var ve testin asıl sınadığı şey bu:
//
//	reçete miktarı   ANA KALEM biriminde  — 0,25 yaprak
//	kalem defteri    kendi biriminde      — top
//
// Çevrim kalemin kendi iki sayısının oranı ve markadan markaya değişiyor:
// Lutex'in topunda 250, Navigator'ınkinde 100 yaprak var.
func TestEndToEndItemGroupComponentFIFO(t *testing.T) {
	s := setupScenario(t)
	ctx := context.Background()

	// Toplam formülü: Başlangıç Miktarı × A4 Adedi. Kategorinin havuzu
	// bunların toplamı.
	groupTotalFormula := []domain.Token{
		{Kind: domain.TokenField, Value: "opening_quantity"},
		{Kind: domain.TokenOp, Value: "*"},
		{Kind: domain.TokenAttr, Value: "A4 Adedi"},
	}

	// Üç marka, farklı GİRİŞ tarihleriyle. FIFO sırası tarihten çıkıyor.
	brands := []struct{ name, code, date, reams, quantity string }{
		{"Lutex 1 Top", "LUT-1", "2026-12-01", "15", "250"},     // 3750
		{"Navigator 1 Top", "NAV-1", "2026-12-03", "10", "100"}, // 1000
		{"CopyMaster 1 Top", "CM-1", "2026-12-05", "5", "150"},  //  750
	}
	ids := map[string]string{}
	for _, m := range brands {
		k, err := s.createItem.Handle(ctx, &command.CreateItemRequest{
			SellerID: sellerID, Name: m.name, StockCode: m.code, UnitID: s.d.quantity,
			ItemType:  string(domain.TypeProductionComponent),
			GroupName: "A4 Kağıt", OpeningQuantity: m.reams,
			OpeningDate: m.date,
			Attributes: []application.AttributeResponse{
				{Key: "A4 Adedi", Value: m.quantity, ValueType: "number"},
				{Key: domain.GroupTotalAttributeKey, ValueType: "formula",
					Formula: groupTotalFormula},
			},
		})
		if err != nil {
			t.Fatalf("%s açılamadı: %v", m.name, err)
		}
		ids[m.code] = k.ID
	}

	groups, err := s.listGroups.Handle(ctx, &query.ListItemGroupsRequest{
		SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("ana kalem listesi alınamadı: %v", err)
	}
	if len(groups.Groups) != 1 {
		t.Fatalf("%d kategori döndü, 1 bekleniyordu", len(groups.Groups))
	}
	// 3750 + 1000 + 750 = 5500
	if groups.Groups[0].Total != "5500" {
		t.Fatalf("kategori toplamı %q, \"5500\" bekleniyordu",
			groups.Groups[0].Total)
	}
	a4Group := groups.Groups[0].ID

	// Poşet: reçetesinde KATEGORİ var, tek tek marka değil.
	bag, err := s.createItem.Handle(ctx, &command.CreateItemRequest{
		SellerID: sellerID, Name: "Korbell Çöp Poşeti", StockCode: "KRB-1",
		UnitID: s.d.quantity, ItemType: string(domain.TypeProductionComponent),
		GroupName: "Poşet",
	})
	if err != nil {
		t.Fatalf("poşet kalemi açılamadı: %v", err)
	}
	if _, err := s.writeRecipe.Handle(ctx, &command.SetComponentLinesRequest{
		SellerID: sellerID, ItemID: bag.ID,
		Lines: []command.ComponentLineInput{
			{ComponentGroupID: a4Group, Quantity: "0,25"},
		},
	}); err != nil {
		t.Fatalf("kategori reçetesi yazılamadı: %v", err)
	}

	// 100 poşet üretiliyor: 100 × 0,25 = 25 YAPRAK gerekiyor.
	//
	// FIFO: Lutex (ilk alınan) havuzda 3750 yaprak taşıyor, 25'i de o
	// veriyor. Kendi defterinden düşen miktar 25 × (15 / 3750) = 0,1 TOP.
	production, err := s.saveDocument.Handle(ctx, &command.CreateStockDocumentRequest{
		SellerID: sellerID, Kind: string(domain.DocumentGoodsReceipt),
		Date: "2026-12-09",
		Lines: []command.DocumentLineInput{
			{ItemID: bag.ID, Quantity: "100"},
		},
	})
	if err != nil {
		t.Fatalf("üretim fişi kaydedilemedi: %v", err)
	}
	if production.NeedsConfirmation {
		t.Fatalf("üretim fişi onay istedi: %+v", production.Shortfalls)
	}

	for _, b := range []struct{ code, expected string }{
		// HİÇBİRİ DÜŞMÜYOR: üretim bileşenin defterine dokunmuyor.
		// FIFO yine de çalışıyor — hangi kalemden ne kadar gittiği
		// kaydın dondurulmuş kopyasında duruyor.
		{"LUT-1", "15"},
		{"NAV-1", "10"},
		{"CM-1", "5"},
	} {
		if g := s.balance(t, ids[b.code]); g.Balance != b.expected {
			t.Errorf("%s bakiyesi %s, %s bekleniyordu",
				b.code, g.Balance, b.expected)
		}
	}
	if p := s.balance(t, bag.ID); p.Balance != "100" {
		t.Errorf("poşet bakiyesi %s, 100 bekleniyordu", p.Balance)
	}

	// ASIL SINANAN: kategorinin toplamı DEĞİŞMİYOR, çünkü hiçbir kalemin
	// bakiyesi düşmedi.
	groups, err = s.listGroups.Handle(ctx, &query.ListItemGroupsRequest{
		SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("ana kalem listesi alınamadı: %v", err)
	}
	for _, g := range groups.Groups {
		if g.Name != "A4 Kağıt" {
			continue
		}
		if g.Total != "5500" {
			t.Errorf("üretimden sonra kategori toplamı %q, \"5500\" "+
				"kalmalıydı", g.Total)
		}
	}

	// Ters fiş: FIFO ile düşen miktar olduğu gibi geri geliyor.
	if _, err := s.closeDocument.Handle(ctx, &command.ReverseStockDocumentRequest{
		DocumentID: production.DocumentID, SellerID: sellerID,
	}); err != nil {
		t.Fatalf("ters fiş kaydedilemedi: %v", err)
	}
	if g := s.balance(t, ids["LUT-1"]); g.Balance != "15" {
		t.Errorf("ters fişten sonra Lutex %s, 15 bekleniyordu", g.Balance)
	}
}

// Kategorinin toplamı hesaplanamıyorsa tüketim REDDEDİLİYOR.
//
// Kategoriden tüketim ana kalem biriminde ölçülüyor ve o ölçü kalemlerin
// toplam formüllerinden çıkıyor. Formül yoksa havuzun kaç ettiği bilinmiyor;
// bilinmeyen bir havuzdan düşmek sessizce yanlış bir defter yazardı.
func TestEndToEndItemGroupComponentRejectsMissingTotal(t *testing.T) {
	s := setupScenario(t)
	ctx := context.Background()

	// Toplam formülü OLMAYAN kalem.
	if _, err := s.createItem.Handle(ctx, &command.CreateItemRequest{
		SellerID: sellerID, Name: "Lutex 1 Top", StockCode: "LUT-1",
		UnitID: s.d.quantity, ItemType: string(domain.TypeProductionComponent),
		GroupName: "A4 Kağıt", OpeningQuantity: "15",
	}); err != nil {
		t.Fatalf("kalem açılamadı: %v", err)
	}

	groups, err := s.listGroups.Handle(ctx, &query.ListItemGroupsRequest{
		SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("ana kalem listesi alınamadı: %v", err)
	}
	a4Group := groups.Groups[0].ID

	bag, err := s.createItem.Handle(ctx, &command.CreateItemRequest{
		SellerID: sellerID, Name: "Korbell Çöp Poşeti", StockCode: "KRB-1",
		UnitID: s.d.quantity, ItemType: string(domain.TypeProductionComponent),
		GroupName: "Poşet",
	})
	if err != nil {
		t.Fatalf("poşet kalemi açılamadı: %v", err)
	}
	if _, err := s.writeRecipe.Handle(ctx, &command.SetComponentLinesRequest{
		SellerID: sellerID, ItemID: bag.ID,
		Lines: []command.ComponentLineInput{
			{ComponentGroupID: a4Group, Quantity: "0,25"},
		},
	}); err != nil {
		t.Fatalf("kategori reçetesi yazılamadı: %v", err)
	}

	// Üretim REDDEDİLİYOR: havuz bilinmiyor.
	_, err = s.saveDocument.Handle(ctx, &command.CreateStockDocumentRequest{
		SellerID: sellerID, Kind: string(domain.DocumentGoodsReceipt),
		Date: "2026-12-09",
		Lines: []command.DocumentLineInput{
			{ItemID: bag.ID, Quantity: "100"},
		},
	})
	if err == nil {
		t.Fatal("toplamı olmayan kategoriden tüketim kabul edildi")
	}
}

// Kategori satırlı reçete İKİNCİ KEZ yazılabiliyor.
//
// Bu testin sebebi gerçek bir hata: çevrim denetiminin çizge sorgusu
// component_item_id'yi düz metne okuyordu ve kategori satırında o kolon
// NULL. Kullanıcı kalemi kaydediyor, sonra Güncelle deyip tekrar
// kaydettiğinde "beklenmeyen bir hata oluştu" alıyordu — ilk kayıtta
// çizgede henüz kategori satırı yoktu, ikincisinde vardı.
func TestEndToEndGroupComponentCanBeWrittenTwice(t *testing.T) {
	s := setupScenario(t)
	ctx := context.Background()

	if _, err := s.createItem.Handle(ctx, &command.CreateItemRequest{
		SellerID: sellerID, Name: "Lutex 1 Top", StockCode: "LUT-1",
		UnitID: s.d.quantity, ItemType: string(domain.TypeProductionComponent),
		GroupName: "A4 Kağıt", OpeningQuantity: "15",
	}); err != nil {
		t.Fatalf("kalem açılamadı: %v", err)
	}
	groups, err := s.listGroups.Handle(ctx, &query.ListItemGroupsRequest{
		SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("ana kalem listesi alınamadı: %v", err)
	}
	a4Group := groups.Groups[0].ID

	bag, err := s.createItem.Handle(ctx, &command.CreateItemRequest{
		SellerID: sellerID, Name: "Korbell Çöp Poşeti", StockCode: "KRB-1",
		UnitID: s.d.quantity, ItemType: string(domain.TypeProductionComponent),
		GroupName: "Poşet",
	})
	if err != nil {
		t.Fatalf("poşet kalemi açılamadı: %v", err)
	}

	request := &command.SetComponentLinesRequest{
		SellerID: sellerID, ItemID: bag.ID,
		Lines: []command.ComponentLineInput{
			{ComponentGroupID: a4Group, Quantity: "0,25"},
		},
	}
	if _, err := s.writeRecipe.Handle(ctx, request); err != nil {
		t.Fatalf("reçete ilk kez yazılamadı: %v", err)
	}
	// İKİNCİ KEZ: çizgede artık kategori satırı var.
	if _, err := s.writeRecipe.Handle(ctx, request); err != nil {
		t.Fatalf("reçete ikinci kez yazılamadı: %v", err)
	}
	// ÜÇÜNCÜ KEZ, bu sefer satır değiştirilerek.
	request.Lines[0].Quantity = "0,5"
	if _, err := s.writeRecipe.Handle(ctx, request); err != nil {
		t.Fatalf("reçete üçüncü kez yazılamadı: %v", err)
	}

	// Kalem okunabiliyor ve satır kategoriyi gösteriyor.
	detail, err := s.readItem.Handle(ctx, &query.GetItemRequest{
		SellerID: sellerID, ItemID: bag.ID,
	})
	if err != nil {
		t.Fatalf("poşet kalemi okunamadı: %v", err)
	}
	if len(detail.Components) != 1 {
		t.Fatalf("%d bileşen döndü, 1 bekleniyordu", len(detail.Components))
	}
	if detail.Components[0].ComponentGroupID != a4Group {
		t.Errorf("bileşen kategori kimliği %q, %q bekleniyordu",
			detail.Components[0].ComponentGroupID, a4Group)
	}
	if detail.Components[0].Quantity != "0.5" {
		t.Errorf("bileşen miktarı %q, \"0.5\" bekleniyordu",
			detail.Components[0].Quantity)
	}
}

// ── 13.J ───────────────────────────────────────────────────────────────────
//
// ANA KALEM YÖNETİMİ: adını değiştirmek, altındaki kalemlerin türünü
// birden değiştirmek ve kategoriyi silmek.
//
// SİLMENİN KURALI: kategori bir AD, kalemler ise stok taşıyor. Bir adı
// silmek stoğu silmek olamaz — kalemler kategorisiz kalıyor ve listede
// durmaya devam ediyor.
func TestEndToEndItemGroupManagement(t *testing.T) {
	s := setupScenario(t)
	ctx := context.Background()

	for _, k := range []struct{ name, code string }{
		{"Lutex 1 Top", "LUT-1"}, {"Navigator 1 Top", "NAV-1"},
	} {
		if _, err := s.createItem.Handle(ctx, &command.CreateItemRequest{
			SellerID: sellerID, Name: k.name, StockCode: k.code, UnitID: s.d.quantity,
			ItemType:  string(domain.TypeProductionComponent),
			GroupName: "A4 Kağıt", OpeningQuantity: "5",
		}); err != nil {
			t.Fatalf("%s açılamadı: %v", k.name, err)
		}
	}

	groups, err := s.listGroups.Handle(ctx, &query.ListItemGroupsRequest{
		SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("ana kalem listesi alınamadı: %v", err)
	}
	groupID := groups.Groups[0].ID

	// ── 1. Detay: ad, ortak tür, kalemler ──
	detail, err := s.readGroup.Handle(ctx, &query.GetItemGroupRequest{
		SellerID: sellerID, GroupID: groupID,
	})
	if err != nil {
		t.Fatalf("ana kalem okunamadı: %v", err)
	}
	if detail.Name != "A4 Kağıt" {
		t.Errorf("ad %q, \"A4 Kağıt\" bekleniyordu", detail.Name)
	}
	if detail.ItemType != string(domain.TypeProductionComponent) {
		t.Errorf("ortak tür %q, üretim bileşeni bekleniyordu", detail.ItemType)
	}
	if len(detail.Items) != 2 {
		t.Fatalf("%d kalem döndü, 2 bekleniyordu", len(detail.Items))
	}

	// ── 2. Ad ve tür değişiyor; tür ALTINDAKİ HEPSİNE uygulanıyor ──
	if _, err := s.updateGroup.Handle(ctx, &command.UpdateItemGroupRequest{
		SellerID: sellerID, GroupID: groupID,
		Name: "A4 Fotokopi Kağıdı", ItemType: string(domain.TypeOperatingSupply),
	}); err != nil {
		t.Fatalf("ana kalem güncellenemedi: %v", err)
	}

	detail, err = s.readGroup.Handle(ctx, &query.GetItemGroupRequest{
		SellerID: sellerID, GroupID: groupID,
	})
	if err != nil {
		t.Fatalf("ana kalem okunamadı: %v", err)
	}
	if detail.Name != "A4 Fotokopi Kağıdı" {
		t.Errorf("yeni ad %q yazılmadı", detail.Name)
	}
	for _, it := range detail.Items {
		if it.ItemType != string(domain.TypeOperatingSupply) {
			t.Errorf("%s türü %q, hepsi değişmeliydi", it.Name, it.ItemType)
		}
	}

	// ── 3. Silme: kategori gidiyor, KALEMLER KALIYOR ──
	result, err := s.deleteGroup.Handle(ctx, &command.DeleteItemGroupRequest{
		SellerID: sellerID, GroupID: groupID,
	})
	if err != nil {
		t.Fatalf("ana kalem silinemedi: %v", err)
	}
	if result.Orphaned != 2 {
		t.Errorf("%d kalem kategorisiz kaldı, 2 bekleniyordu", result.Orphaned)
	}

	groups, err = s.listGroups.Handle(ctx, &query.ListItemGroupsRequest{
		SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("ana kalem listesi alınamadı: %v", err)
	}
	if len(groups.Groups) != 0 {
		t.Errorf("%d kategori kaldı, 0 bekleniyordu", len(groups.Groups))
	}

	// Kalemler YERİNDE: silinen şey yalnız kategori adıydı.
	list, err := s.listItems.Handle(ctx, &query.ListItemsRequest{
		SellerID: sellerID, Limit: 50,
	})
	if err != nil {
		t.Fatalf("kalem listesi alınamadı: %v", err)
	}
	if list.Page.Total != 2 {
		t.Errorf("%d kalem kaldı, 2 bekleniyordu — kategori silindi, "+
			"kalemler silinmemeliydi", list.Page.Total)
	}
}

// Ana kalem süzgeci: yalnız o kategorinin altındaki kalemler dönüyor.
func TestEndToEndItemListFiltersByItemGroup(t *testing.T) {
	s := setupScenario(t)
	ctx := context.Background()

	for _, k := range []struct{ name, code, category string }{
		{"Lutex 1 Top", "LUT-1", "A4 Kağıt"},
		{"Navigator 1 Top", "NAV-1", "A4 Kağıt"},
		{"Korbell Poşet", "KRB-1", "Poşet"},
	} {
		if _, err := s.createItem.Handle(ctx, &command.CreateItemRequest{
			SellerID: sellerID, Name: k.name, StockCode: k.code, UnitID: s.d.quantity,
			ItemType: string(domain.TypeProductionComponent), GroupName: k.category,
		}); err != nil {
			t.Fatalf("%s açılamadı: %v", k.name, err)
		}
	}

	groups, err := s.listGroups.Handle(ctx, &query.ListItemGroupsRequest{
		SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("ana kalem listesi alınamadı: %v", err)
	}
	var a4 string
	for _, g := range groups.Groups {
		if g.Name == "A4 Kağıt" {
			a4 = g.ID
		}
	}
	if a4 == "" {
		t.Fatal("A4 Kağıt kategorisi bulunamadı")
	}

	list, err := s.listItems.Handle(ctx, &query.ListItemsRequest{
		SellerID: sellerID, GroupID: a4, Limit: 50,
	})
	if err != nil {
		t.Fatalf("kalem listesi alınamadı: %v", err)
	}
	if list.Page.Total != 2 {
		t.Errorf("süzgeçle %d kalem döndü, 2 bekleniyordu", list.Page.Total)
	}
	for _, it := range list.Items {
		if it.RootName != "A4 Kağıt" {
			t.Errorf("süzgece uymayan kalem döndü: %s (%s)",
				it.Name, it.RootName)
		}
	}
}

// Reçetedeki bileşenin SAYI özelliği olan kalem okunabiliyor.
//
// Bu testin sebebi gerçek bir hata: içerik toplamı SQL'de
// "miktar × özellik" çarpıyordu ve numeric(18,6) × numeric(18,6)
// PostgreSQL'de 12 ondalık haneli bir sayı veriyor. "30 × 35" sonucu
// "1050.000000000000" diye geliyor, miktar okuyucusu altı haneden
// fazlasını reddediyor ve BÜTÜN KALEM okunamaz hâle geliyordu — kullanıcı
// kalemi açamıyor, eklediği reçete satırı yüzünden kalem kaybolmuş gibi
// görünüyordu.
//
// O çarpım tamamen kaldırıldı: "30 kg × 35 cm = 1050" diye bir sayı
// anlamsız. Test kalemin OKUNABİLDİĞİNİ ve reçetenin yerinde durduğunu
// sınıyor.
func TestEndToEndItemWithComponentBasisIsReadable(t *testing.T) {
	s := setupScenario(t)
	ctx := context.Background()

	// Bileşen: SAYI özelliği olan, KİLOGRAM birimli bir kalem.
	reel, err := s.createItem.Handle(ctx, &command.CreateItemRequest{
		SellerID: sellerID, Name: "1 Adet 35cm Poşet Bobini", StockCode: "BOB-1",
		UnitID: s.d.kg, ItemType: string(domain.TypeProductionComponent),
		GroupName: "Poşet Bobini", OpeningQuantity: "36",
		Attributes: []application.AttributeResponse{
			{Key: "Poşet Genişliği (cm)", Value: "35", ValueType: "number"},
		},
	})
	if err != nil {
		t.Fatalf("bobin açılamadı: %v", err)
	}

	bag, err := s.createItem.Handle(ctx, &command.CreateItemRequest{
		SellerID: sellerID, Name: "Korbell Çöp Poşeti", StockCode: "KRB-1",
		UnitID: s.d.quantity, ItemType: string(domain.TypeProductionComponent),
		GroupName: "Poşet", OpeningQuantity: "500",
	})
	if err != nil {
		t.Fatalf("poşet açılamadı: %v", err)
	}

	// Reçete: bir poşet 30 gram = 0,03 KİLOGRAM bobin.
	if _, err := s.writeRecipe.Handle(ctx, &command.SetComponentLinesRequest{
		SellerID: sellerID, ItemID: bag.ID,
		Lines: []command.ComponentLineInput{
			{ComponentItemID: reel.ID, Quantity: "0,03"},
		},
	}); err != nil {
		t.Fatalf("reçete yazılamadı: %v", err)
	}

	detail, err := s.readItem.Handle(ctx, &query.GetItemRequest{
		SellerID: sellerID, ItemID: bag.ID,
	})
	if err != nil {
		t.Fatalf("kalem okunamadı: %v", err)
	}
	if len(detail.Components) != 1 {
		t.Fatalf("%d bileşen döndü, 1 bekleniyordu", len(detail.Components))
	}
	if detail.Components[0].Quantity != "0.03" {
		t.Errorf("bileşen miktarı %q, \"0.03\" bekleniyordu",
			detail.Components[0].Quantity)
	}
	if detail.Components[0].UnitName != "kg" {
		t.Errorf("bileşen birimi %q, \"kg\" bekleniyordu",
			detail.Components[0].UnitName)
	}
	// Anlamsız ağırlıklı toplam artık YOK.
	if len(detail.Totals.Numbers) != 0 {
		t.Errorf("ağırlıklı toplam döndü: %+v — kaldırılmıştı",
			detail.Totals.Numbers)
	}

	// 1000 poşet üretiliyor. Reçete 1000 × 0,03 = 30 kg bobin diyor ama
	// BAKİYE DÜŞMÜYOR: tüketim kaydın kopyasında duruyor, defterde değil.
	if _, err := s.saveDocument.Handle(ctx, &command.CreateStockDocumentRequest{
		SellerID: sellerID, Kind: string(domain.DocumentGoodsReceipt),
		Date: "2026-12-09",
		Lines: []command.DocumentLineInput{
			{ItemID: bag.ID, Quantity: "1000"},
		},
	}); err != nil {
		t.Fatalf("üretim fişi kaydedilemedi: %v", err)
	}
	if g := s.balance(t, reel.ID); g.Balance != "36" {
		t.Errorf("bobin bakiyesi %s, 36 kalmalıydı", g.Balance)
	}
}

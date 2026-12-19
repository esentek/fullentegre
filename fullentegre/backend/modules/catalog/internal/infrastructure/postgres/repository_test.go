// ROL:     DRIVEN ADAPTER
//          Katalog depolarının testi. GERÇEK PostgreSQL'de koşuyor
//          (ADR-0029, testcontainers); üretimdeki migration'ın aynısı
//          uygulanıyor.
// KALIP:   -

package postgres_test

import (
	"context"
	"testing"

	"fullentegre/modules/catalog"
	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
	"fullentegre/modules/catalog/internal/infrastructure/postgres"
	"fullentegre/pkg/apperr"
	"fullentegre/pkg/database"
	"fullentegre/pkg/testdb"
)

const (
	sellerID    = "11111111-1111-1111-1111-111111111111"
	otherSeller = "22222222-2222-2222-2222-222222222222"
	supplierID  = "33333333-3333-3333-3333-333333333333"
)

// repos, bir testin kullandığı bütün depoları bir arada tutar.
type repos struct {
	pool     *database.Pool
	items    *postgres.ItemRepo
	comp     *postgres.CompositionRepo
	mov      *postgres.MovementRepo
	prod     *postgres.ProductionRepo
	units    *postgres.UnitRepo
	brand    *postgres.BrandRepo
	kg       string
	quantity string
}

func build(t *testing.T) repos {
	t.Helper()
	pool := testdb.Start(t, catalog.Migrations())
	d := repos{
		pool:  pool,
		items: postgres.NewItemRepo(pool.Pool),
		comp:  postgres.NewCompositionRepo(pool.Pool),
		mov:   postgres.NewMovementRepo(pool.Pool),
		prod:  postgres.NewProductionRepo(pool.Pool),
		units: postgres.NewUnitRepo(pool.Pool),
		brand: postgres.NewBrandRepo(pool.Pool),
	}
	d.kg = d.insertUnit(t, "kg")
	d.quantity = d.insertUnit(t, "adet")
	return d
}

// insertBrand, gerçek bir marka kaydı açar ve kimliğini verir.
//
// KURULUMDA AÇILMIYOR, İSTENDİĞİNDE AÇILIYOR: her teste bir marka
// eklemek marka listesini sınayan testin beklediği listeyi bozuyordu.
func (d repos) insertBrand(t *testing.T, name string) string {
	t.Helper()
	id := newID(t, d)
	if err := d.brand.Create(context.Background(), sellerID, id, name); err != nil {
		t.Fatalf("marka açılamadı: %v", err)
	}
	return id
}

func (d repos) insertUnit(t *testing.T, name string) string {
	t.Helper()
	u, err := domain.NewUnitOfMeasure(newID(t, d), sellerID, name)
	if err != nil {
		t.Fatalf("birim kurulamadı: %v", err)
	}
	if err := d.units.Create(context.Background(), u); err != nil {
		t.Fatalf("%s birimi yazılamadı: %v", name, err)
	}
	return u.ID
}

// newID, veritabanından bir UUID alır. Testler kendi UUID'lerini
// uydurmasın diye: elle yazılan kimlikler çakışıyor ve okunmuyor.
func newID(t *testing.T, d repos) string {
	t.Helper()
	var id string
	if err := d.pool.QueryRow(context.Background(),
		`SELECT gen_random_uuid()::text`).Scan(&id); err != nil {
		t.Fatalf("kimlik üretilemedi: %v", err)
	}
	return id
}

func (d repos) insertItem(t *testing.T, name, code, unitID string, mustQuantity string) string {
	t.Helper()
	ctx := context.Background()
	it, err := domain.NewItem(domain.NewItemRequest{
		ID: newID(t, d), SellerID: sellerID, Name: name, StockCode: code,
		UnitID: unitID, Type: string(domain.TypeProductionComponent),
	})
	if err != nil {
		t.Fatalf("kalem kurulamadı: %v", err)
	}

	var opening *domain.StockMovement
	var document *domain.StockDocument
	if mustQuantity != "" {
		q, err := domain.ParseQuantity(mustQuantity)
		if err != nil {
			t.Fatalf("%q okunamadı: %v", mustQuantity, err)
		}
		document = &domain.StockDocument{
			ID: newID(t, d), SellerID: sellerID,
			Kind: domain.DocumentCount, Date: "2026-12-06",
			Lines: []domain.DocumentLine{{ItemID: it.ID, Quantity: q}},
		}
		opening = &domain.StockMovement{
			ID: newID(t, d), SellerID: sellerID, DocumentID: document.ID,
			ItemID: it.ID, Kind: domain.KindOpening, Quantity: q,
		}
	}
	if err := d.items.Create(ctx, it, nil, opening, document); err != nil {
		t.Fatalf("%s kalemi yazılamadı: %v", name, err)
	}
	return it.ID
}

func expectCode(t *testing.T, err error, code, label string) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: hata beklenirken kabul edildi", label)
	}
	if got := apperr.CodeOf(err); got != code {
		t.Errorf("%s: hata kodu %q, %q bekleniyordu (mesaj: %s)",
			label, got, code, apperr.MessageOf(err))
	}
}

// ── 6.1 Kalem deposu ──────────────────────────────────────────────────────

// insertTypedItem, türü ve ana kalemi verilen bir kalem açar.
//
// insertItem türü her zaman üretim bileşeni yazıyor ve kategorisiz açıyor;
// tür süzgecini sınamak için ikisi de gerekiyor.
func (d repos) insertTypedItem(t *testing.T, name, code, unitID string,
	kind domain.ItemType, groupID string) string {

	t.Helper()
	it, err := domain.NewItem(domain.NewItemRequest{
		ID: newID(t, d), SellerID: sellerID, Name: name, StockCode: code,
		UnitID: unitID, Type: string(kind), GroupID: groupID,
	})
	if err != nil {
		t.Fatalf("kalem kurulamadı: %v", err)
	}
	if err := d.items.Create(context.Background(), it, nil, nil, nil); err != nil {
		t.Fatalf("kalem yazılamadı: %v", err)
	}
	return it.ID
}

// ANA KALEM TÜR SÜZGECİ: "altında o türden EN AZ BİR kalem olan" (ADR-0042).
//
// Süzgeç SQL'de ve sayfalamayla aynı sorguda. Uygulamada süzülse sayfa 20
// satır isteyip 7 satır gösterir, sayaç yanlış sayı yazar ve "sonraki
// sayfa" boş gelir — bu test o yüzden toplamı da denetliyor.
func TestItemGroupListFiltersByItemType(t *testing.T) {
	d := build(t)
	ctx := context.Background()

	mixed, err := d.items.FindOrCreateGroup(ctx, sellerID, "Bebek Grubu", newID(t, d))
	if err != nil {
		t.Fatalf("grup kurulamadı: %v", err)
	}
	pureProduction, err := d.items.FindOrCreateGroup(ctx, sellerID, "Bobin Grubu", newID(t, d))
	if err != nil {
		t.Fatalf("grup kurulamadı: %v", err)
	}

	// Karışık grup: bir al-sat, bir üretim bileşeni.
	d.insertTypedItem(t, "Bebek bezi 2 numara", "BEZ-2", d.quantity,
		domain.TypeResaleGood, mixed)
	d.insertTypedItem(t, "Bez ambalaj bandı", "BND-1", d.quantity,
		domain.TypeProductionComponent, mixed)

	// Saf üretim grubu: yalnız üretim bileşeni.
	d.insertTypedItem(t, "Şeffaf bobin", "BOB-1", d.kg,
		domain.TypeProductionComponent, pureProduction)

	// Al-sat süzgeci: yalnız karışık grup geliyor.
	groups, total, err := d.items.GroupsWithItems(ctx, sellerID, "",
		domain.TypeResaleGood, 50, 0)
	if err != nil {
		t.Fatalf("grup listesi alınamadı: %v", err)
	}
	if len(groups) != 1 || groups[0].Name != "Bebek Grubu" {
		t.Fatalf("al-sat süzgeci yanlış: %+v", groups)
	}
	if total != 1 {
		t.Errorf("toplam %d, 1 bekleniyordu", total)
	}

	// Süzgeç kategoriyi getirirken ALTINDAKİ BÜTÜN kalemleri veriyor:
	// toplam hesabı eksik kalemle yapılamaz.
	if len(groups[0].Items) != 2 {
		t.Errorf("%d kalem geldi, 2 bekleniyordu", len(groups[0].Items))
	}

	// Üretim bileşeni süzgeci: iki grup da geliyor, ikisinde de var.
	groups, total, err = d.items.GroupsWithItems(ctx, sellerID, "",
		domain.TypeProductionComponent, 50, 0)
	if err != nil {
		t.Fatalf("grup listesi alınamadı: %v", err)
	}
	if len(groups) != 2 || total != 2 {
		t.Errorf("üretim süzgeci %d grup / toplam %d verdi, 2 / 2 bekleniyordu",
			len(groups), total)
	}

	// Sarf bileşeni süzgeci: hiçbir grupta yok.
	groups, total, err = d.items.GroupsWithItems(ctx, sellerID, "",
		domain.TypeFulfillmentConsumable, 50, 0)
	if err != nil {
		t.Fatalf("grup listesi alınamadı: %v", err)
	}
	if len(groups) != 0 || total != 0 {
		t.Errorf("sarf süzgeci %d grup verdi, 0 bekleniyordu", len(groups))
	}

	// Süzgeç boşken bütün gruplar geliyor.
	groups, total, err = d.items.GroupsWithItems(ctx, sellerID, "", "", 50, 0)
	if err != nil {
		t.Fatalf("grup listesi alınamadı: %v", err)
	}
	if len(groups) != 2 || total != 2 {
		t.Errorf("süzgeçsiz %d grup / toplam %d, 2 / 2 bekleniyordu",
			len(groups), total)
	}
}

func TestItemRepoWritesAndReads(t *testing.T) {
	d := build(t)
	ctx := context.Background()
	id := d.insertItem(t, "Şeffaf bobin 30 cm", "BOB-030", d.kg, "138,4")

	it, err := d.items.FindByID(ctx, sellerID, id)
	if err != nil {
		t.Fatalf("kalem okunamadı: %v", err)
	}
	if it.Name != "Şeffaf bobin 30 cm" || it.StockCode != "BOB-030" {
		t.Errorf("kalem yanlış okundu: %+v", it)
	}
	if it.Type != domain.TypeProductionComponent {
		t.Errorf("tür %q", it.Type)
	}

	// Açılış hareketi aynı işlemde yazıldı: bakiye hemen okunuyor.
	balances, err := d.mov.OnHand(ctx, sellerID, []string{id})
	if err != nil {
		t.Fatalf("bakiye okunamadı: %v", err)
	}
	if balances[id].String() != "138.4" {
		t.Errorf("bakiye %s, 138.4 bekleniyordu", balances[id].String())
	}
}

// Sorgu YALNIZ id ile çalışmıyor: satıcı koşulu WHERE'in parçası.
func TestItemNotVisibleToOtherSeller(t *testing.T) {
	d := build(t)
	ctx := context.Background()
	id := d.insertItem(t, "Bobin", "BOB-1", d.kg, "")

	expectCode(t, errOfItem(d.items.FindByID(ctx, otherSeller, id)),
		"catalog.item_not_found", "başka satıcının kalemi")

	// Geçersiz UUID de "bulunamadı": 500 değil 404.
	expectCode(t, errOfItem(d.items.FindByID(ctx, sellerID, "bu-bir-uuid-degil")),
		"catalog.item_not_found", "geçersiz kimlik")
}

// Güncelleme başka satıcının kalemine dokunamıyor.
func TestItemUpdateChecksOwnership(t *testing.T) {
	d := build(t)
	ctx := context.Background()
	id := d.insertItem(t, "Bobin", "BOB-1", d.kg, "")

	it, err := d.items.FindByID(ctx, sellerID, id)
	if err != nil {
		t.Fatalf("kalem okunamadı: %v", err)
	}
	it.SellerID = otherSeller
	it.Name = "Çalınmış bobin"
	expectCode(t, d.items.Update(ctx, it), "catalog.item_not_found",
		"başka satıcı adına güncelleme")

	// Orijinal kayıt bozulmadı.
	again, err := d.items.FindByID(ctx, sellerID, id)
	if err != nil {
		t.Fatalf("kalem okunamadı: %v", err)
	}
	if again.Name != "Bobin" {
		t.Errorf("kalem adı değişti: %q", again.Name)
	}
}

func TestItemAttributesReplacedOnWrite(t *testing.T) {
	d := build(t)
	ctx := context.Background()
	id := d.insertItem(t, "Bobin", "BOB-1", d.kg, "")

	if err := d.items.SetAttributes(ctx, sellerID, id, []domain.Attribute{
		{Key: "gramaj", Value: "21 gr"}, {Key: "mikron", Value: "25"},
	}); err != nil {
		t.Fatalf("özellikler yazılamadı: %v", err)
	}
	attrs, err := d.items.Attributes(ctx, sellerID, id)
	if err != nil {
		t.Fatalf("özellikler okunamadı: %v", err)
	}
	if len(attrs) != 2 {
		t.Fatalf("%d özellik, 2 bekleniyordu", len(attrs))
	}

	// İkinci yazma tamamen değiştiriyor, eklemiyor.
	if err := d.items.SetAttributes(ctx, sellerID, id, []domain.Attribute{
		{Key: "renk", Value: "şeffaf"},
	}); err != nil {
		t.Fatalf("özellikler yazılamadı: %v", err)
	}
	attrs, err = d.items.Attributes(ctx, sellerID, id)
	if err != nil {
		t.Fatalf("özellikler okunamadı: %v", err)
	}
	if len(attrs) != 1 || attrs[0].Key != "renk" {
		t.Errorf("özellik kümesi değiştirilmedi: %+v", attrs)
	}
}

// Aramada "%" ve "_" JOKER DEĞİL, düz metin: "%" yazan kullanıcı bütün
// kalemleri değil yalnız adında "%" geçeni görüyor.
func TestItemSearchTreatsLikeWildcardsLiterally(t *testing.T) {
	d := build(t)
	ctx := context.Background()
	d.insertItem(t, "Pamuk %100", "PMK-1", d.quantity, "")
	d.insertItem(t, "Etiket", "ETK-1", d.quantity, "")
	d.insertItem(t, "Kutu_A", "KUT-1", d.quantity, "")

	cases := map[string]int{"%": 1, "_": 1, `\`: 0, "etiket": 1}
	for search, want := range cases {
		list, total, err := d.items.List(ctx, application.ItemFilter{
			SellerID: sellerID, Search: search, Limit: 10,
		})
		if err != nil {
			t.Fatalf("%q araması başarısız: %v", search, err)
		}
		if len(list) != want || total != want {
			t.Errorf("%q araması %d satır (toplam %d) döndürdü, %d bekleniyordu",
				search, len(list), total, want)
		}
	}
}

// Liste bakiyeyi TEK gruplanmış toplamla getiriyor ve toplam kayıt sayısını
// aynı sorguda veriyor.
func TestItemListReturnsBalanceAndTotal(t *testing.T) {
	d := build(t)
	ctx := context.Background()
	reel := d.insertItem(t, "Şeffaf bobin", "BOB-1", d.kg, "138,4")
	d.insertItem(t, "Etiket", "ETK-1", d.quantity, "5000")
	d.insertItem(t, "Kesme bıçağı", "BIC-1", d.quantity, "")

	list, total, err := d.items.List(ctx, application.ItemFilter{
		SellerID: sellerID, Limit: 2, Offset: 0,
	})
	if err != nil {
		t.Fatalf("liste alınamadı: %v", err)
	}
	if len(list) != 2 {
		t.Errorf("%d satır, 2 bekleniyordu", len(list))
	}
	if total != 3 {
		t.Errorf("toplam %d, 3 bekleniyordu", total)
	}

	// Bakiyeler doğru eşleşti.
	found := map[string]string{}
	list, _, err = d.items.List(ctx, application.ItemFilter{SellerID: sellerID, Limit: 10})
	if err != nil {
		t.Fatalf("liste alınamadı: %v", err)
	}
	for _, it := range list {
		found[it.ID] = it.Balance
	}
	if found[reel] != "138.4" {
		t.Errorf("bobin bakiyesi %s, 138.4 bekleniyordu", found[reel])
	}
}

// "Eksideki kalemler" süzgeci bakiyeye bakıyor.
func TestItemListNegativeBalanceFilter(t *testing.T) {
	d := build(t)
	ctx := context.Background()
	reel := d.insertItem(t, "Bobin", "BOB-1", d.kg, "10")
	thread := d.insertItem(t, "İplik", "IP-1", d.kg, "")

	// İpliği eksiye düşür.
	document := &domain.StockDocument{
		ID: newID(t, d), SellerID: sellerID, Kind: domain.DocumentScrap,
		Date: "2026-12-06",
		Lines: []domain.DocumentLine{{
			ItemID: thread, Quantity: mustQ(t, "-5"), Reason: domain.ReasonTorn,
		}},
	}
	movement := domain.StockMovement{
		ID: newID(t, d), SellerID: sellerID, DocumentID: document.ID, ItemID: thread,
		Kind: domain.KindScrap, Quantity: mustQ(t, "-5"), Reason: domain.ReasonTorn,
	}
	if err := d.mov.CreateDocument(ctx, document, []domain.StockMovement{movement}, nil, nil); err != nil {
		t.Fatalf("fire fişi yazılamadı: %v", err)
	}

	list, total, err := d.items.List(ctx, application.ItemFilter{
		SellerID: sellerID, NegativeOnly: true, Limit: 10,
	})
	if err != nil {
		t.Fatalf("liste alınamadı: %v", err)
	}
	if total != 1 || len(list) != 1 {
		t.Fatalf("%d satır / toplam %d, 1 bekleniyordu", len(list), total)
	}
	if list[0].ID != thread {
		t.Errorf("eksideki kalem %q, iplik bekleniyordu", list[0].ID)
	}
	if !list[0].IsNegative {
		t.Error("eksi bakiye işaretlenmedi")
	}
	if list[0].ID == reel {
		t.Error("artı bakiyeli kalem eksideki listesinde")
	}
}

func TestHasMovements(t *testing.T) {
	d := build(t)
	ctx := context.Background()
	withMovements := d.insertItem(t, "Bobin", "BOB-1", d.kg, "10")
	empty := d.insertItem(t, "Bıçak", "BIC-1", d.quantity, "")

	exists, err := d.items.HasMovements(ctx, sellerID, withMovements)
	if err != nil {
		t.Fatalf("sorgulanamadı: %v", err)
	}
	if !exists {
		t.Error("açılış hareketi olan kalem için false döndü")
	}
	exists, err = d.items.HasMovements(ctx, sellerID, empty)
	if err != nil {
		t.Fatalf("sorgulanamadı: %v", err)
	}
	if exists {
		t.Error("hareketi olmayan kalem için true döndü")
	}
}

// ── 6.2 Fiş deposu ────────────────────────────────────────────────────────

// On satırlı fiş tek işlemde yazılıyor.
func TestTenLineDocumentWrittenInOneTransaction(t *testing.T) {
	d := build(t)
	ctx := context.Background()

	items := make([]string, 0, 10)
	rows := make([]domain.DocumentLine, 0, 10)
	for i := 0; i < 10; i++ {
		id := d.insertItem(t, "Kalem "+string(rune('A'+i)),
			"K-"+string(rune('A'+i)), d.kg, "")
		items = append(items, id)
		rows = append(rows, domain.DocumentLine{
			ItemID: id, Quantity: mustQ(t, "12,5"),
		})
	}

	doc, err := domain.NewStockDocument(domain.NewStockDocumentRequest{
		ID: newID(t, d), SellerID: sellerID,
		Kind: string(domain.DocumentGoodsReceipt), Date: "2026-12-06",
		SupplierID: supplierID, WaybillNo: "IRS-77", Lines: rows,
	})
	if err != nil {
		t.Fatalf("fiş kurulamadı: %v", err)
	}
	movements := doc.Movements()
	for i := range movements {
		movements[i].ID = newID(t, d)
	}
	if err := d.mov.CreateDocument(ctx, doc, movements, nil, nil); err != nil {
		t.Fatalf("fiş yazılamadı: %v", err)
	}

	balances, err := d.mov.OnHand(ctx, sellerID, items)
	if err != nil {
		t.Fatalf("bakiyeler okunamadı: %v", err)
	}
	for _, id := range items {
		if balances[id].String() != "12.5" {
			t.Errorf("%s bakiyesi %s, 12.5 bekleniyordu", id, balances[id].String())
		}
	}
}

// FİŞİN KALEM SAYISI TERS KAYITLARI SAYMIYOR.
//
// Tek hareket geri alınınca ters satır AYNI FİŞE yazılıyor ve sevkiyat
// listesinde "2 kalem" yerine "3 kalem" görünüyordu.
func TestDocumentItemCountSkipsReversals(t *testing.T) {
	d := build(t)
	ctx := context.Background()
	reel := d.insertItem(t, "Bobin", "BOB-1", d.kg, "")
	paper := d.insertItem(t, "A4 Kağıt", "A4-1", d.quantity, "")

	doc, err := domain.NewStockDocument(domain.NewStockDocumentRequest{
		ID: newID(t, d), SellerID: sellerID,
		Kind: string(domain.DocumentGoodsReceipt), Date: "2026-12-12",
		SupplierID: supplierID, WaybillNo: "IRS-TERS",
		Lines: []domain.DocumentLine{
			{ItemID: reel, Quantity: mustQ(t, "50")},
			{ItemID: paper, Quantity: mustQ(t, "44")},
		},
	})
	if err != nil {
		t.Fatalf("fiş kurulamadı: %v", err)
	}
	movements := doc.Movements()
	for i := range movements {
		movements[i].ID = newID(t, d)
	}
	if err := d.mov.CreateDocument(ctx, doc, movements, nil, nil); err != nil {
		t.Fatalf("fiş yazılamadı: %v", err)
	}

	number := func() int {
		t.Helper()
		documents, _, err := d.mov.ListDocuments(ctx, application.DocumentFilter{
			SellerID: sellerID, Limit: 50,
		})
		if err != nil {
			t.Fatalf("fiş listesi alınamadı: %v", err)
		}
		for _, f := range documents {
			if f.ID == doc.ID {
				return f.LineCount
			}
		}
		t.Fatalf("fiş listede yok")
		return 0
	}

	if n := number(); n != 2 {
		t.Fatalf("geri almadan önce kalem sayısı %d, 2 bekleniyordu", n)
	}

	// Kağıt satırı hareket defterinden geri alınıyor.
	var paperMovement *domain.StockMovement
	for i := range movements {
		if movements[i].ItemID == paper {
			paperMovement = &movements[i]
		}
	}
	if paperMovement == nil {
		t.Fatalf("kağıt hareketi bulunamadı")
	}
	reversal, err := paperMovement.Reverse(newID(t, d))
	if err != nil {
		t.Fatalf("ters kayıt kurulamadı: %v", err)
	}
	if err := d.mov.CreateMovement(ctx, reversal); err != nil {
		t.Fatalf("ters kayıt yazılamadı: %v", err)
	}

	// Ters kayıt AYNI FİŞE yazıldı ama kalem sayısı değişmedi.
	if reversal.DocumentID != doc.ID {
		t.Errorf("ters kayıt fişi %q, %q bekleniyordu", reversal.DocumentID, doc.ID)
	}
	if n := number(); n != 2 {
		t.Errorf("geri aldıktan sonra kalem sayısı %d, 2 bekleniyordu", n)
	}

	// FİŞİN CANLI HAREKETİ TEK KALDI. DocumentMovements hem ters
	// kayıtları hem de geri alınmış hareketleri eliyor; fişin tamamı
	// ters fişle kapatılırsa kağıt satırı İKİNCİ kez geri alınmıyor.
	live, err := d.mov.DocumentMovements(ctx, sellerID, doc.ID)
	if err != nil {
		t.Fatalf("fiş hareketleri okunamadı: %v", err)
	}
	if len(live) != 1 || live[0].ItemID != reel {
		t.Errorf("%d canlı hareket var, yalnız bobin bekleniyordu: %+v",
			len(live), live)
	}
}

// Bir satır yazılamazsa HİÇBİRİ yazılmıyor.
func TestOneBadLineWritesNothing(t *testing.T) {
	d := build(t)
	ctx := context.Background()
	valid := d.insertItem(t, "Bobin", "BOB-1", d.kg, "")

	doc := &domain.StockDocument{
		ID: newID(t, d), SellerID: sellerID,
		Kind: domain.DocumentGoodsReceipt, Date: "2026-12-06",
		SupplierID: supplierID,
	}
	movements := []domain.StockMovement{
		{ID: newID(t, d), SellerID: sellerID, DocumentID: doc.ID,
			ItemID: valid, Kind: domain.KindGoodsReceipt, Quantity: mustQ(t, "12")},
		// İkinci satır var olmayan kaleme işaret ediyor: yabancı anahtar
		// kısıtı kesecek.
		{ID: newID(t, d), SellerID: sellerID, DocumentID: doc.ID,
			ItemID: newID(t, d), Kind: domain.KindGoodsReceipt, Quantity: mustQ(t, "5")},
	}
	if err := d.mov.CreateDocument(ctx, doc, movements, nil, nil); err == nil {
		t.Fatal("geçersiz satır kabul edildi")
	}

	// İlk satır da yazılmadı.
	balances, err := d.mov.OnHand(ctx, sellerID, []string{valid})
	if err != nil {
		t.Fatalf("bakiye okunamadı: %v", err)
	}
	if !balances[valid].IsZero() {
		t.Errorf("bakiye %s, sıfır bekleniyordu — işlem geri alınmadı",
			balances[valid].String())
	}
	// Fiş de yazılmadı.
	if _, err := d.mov.FindDocument(ctx, sellerID, doc.ID); err == nil {
		t.Error("fiş yazılmış; işlem geri alınmadı")
	}
}

func TestDocumentReadAndFilters(t *testing.T) {
	d := build(t)
	ctx := context.Background()
	reel := d.insertItem(t, "Bobin", "BOB-1", d.kg, "")
	price := domain.Money(425000)

	doc, err := domain.NewStockDocument(domain.NewStockDocumentRequest{
		ID: newID(t, d), SellerID: sellerID,
		Kind: string(domain.DocumentGoodsReceipt), Date: "2026-12-06",
		SupplierID: supplierID, WaybillNo: "IRS-77",
		Lines: []domain.DocumentLine{{
			ItemID: reel, Quantity: mustQ(t, "138,4"), UnitPrice: &price,
		}},
	})
	if err != nil {
		t.Fatalf("fiş kurulamadı: %v", err)
	}
	movements := doc.Movements()
	movements[0].ID = newID(t, d)
	if err := d.mov.CreateDocument(ctx, doc, movements, nil, nil); err != nil {
		t.Fatalf("fiş yazılamadı: %v", err)
	}

	parsed, err := d.mov.FindDocument(ctx, sellerID, doc.ID)
	if err != nil {
		t.Fatalf("fiş okunamadı: %v", err)
	}
	if parsed.WaybillNo != "IRS-77" || parsed.SupplierID != supplierID {
		t.Errorf("fiş başlığı yanlış: %+v", parsed)
	}
	if len(parsed.Lines) != 1 {
		t.Fatalf("%d satır", len(parsed.Lines))
	}
	if parsed.Lines[0].Quantity.String() != "138.4" {
		t.Errorf("satır miktarı %s", parsed.Lines[0].Quantity.String())
	}
	if parsed.Lines[0].UnitPrice == nil || parsed.Lines[0].UnitPrice.String() != "42.5" {
		t.Error("satır fiyatı okunamadı")
	}
	// Ortak tedarikçi satıra yerleşmişti.
	if parsed.Lines[0].SupplierID != supplierID {
		t.Errorf("satır tedarikçisi %q", parsed.Lines[0].SupplierID)
	}

	// İrsaliye numarasıyla aranıyor.
	list, total, err := d.mov.ListDocuments(ctx, application.DocumentFilter{
		SellerID: sellerID, WaybillNo: "IRS-77", Limit: 10,
	})
	if err != nil {
		t.Fatalf("fiş listesi alınamadı: %v", err)
	}
	if total != 1 || len(list) != 1 || list[0].ID != doc.ID {
		t.Errorf("irsaliye süzgeci yanlış: %+v (toplam %d)", list, total)
	}
	if list[0].LineCount != 1 {
		t.Errorf("satır sayısı %d", list[0].LineCount)
	}

	// Başka satıcı göremiyor.
	if _, err := d.mov.FindDocument(ctx, otherSeller, doc.ID); err == nil {
		t.Error("başka satıcı fişi okudu")
	}
}

// Çift tıklama yarışı: iki istek AYNI ANDA "kapanmış mı?" sorusunu geçip
// ikisi de ters hareket yazmaya kalkıyor. Okuma kontrolü yarışı
// engelleyemez; engelleyen tekil indeks (uq_stock_movements_reverses).
// Biri yazılıyor, diğeri Türkçe "zaten kapatılmış" çakışması alıyor.
func TestConcurrentDoubleReversalWritesOnlyOne(t *testing.T) {
	d := build(t)
	ctx := context.Background()
	reel := d.insertItem(t, "Bobin", "BOB-YARIS", d.kg, "")

	doc := &domain.StockDocument{
		ID: newID(t, d), SellerID: sellerID,
		Kind: domain.DocumentGoodsReceipt, Date: "2026-12-06", SupplierID: supplierID,
	}
	first := domain.StockMovement{
		ID: newID(t, d), SellerID: sellerID, DocumentID: doc.ID, ItemID: reel,
		Kind: domain.KindGoodsReceipt, Quantity: mustQ(t, "5"),
	}
	if err := d.mov.CreateDocument(ctx, doc, []domain.StockMovement{first}, nil, nil); err != nil {
		t.Fatalf("fiş yazılamadı: %v", err)
	}

	// İki istek de kontrolü geçiyor: henüz hiçbiri yazmadı.
	reversals := make([]*domain.StockMovement, 2)
	for i := range reversals {
		open, err := d.mov.FindOpenMovement(ctx, sellerID, first.ID)
		if err != nil {
			t.Fatalf("%d. istek kontrolü geçemedi: %v", i+1, err)
		}
		reversals[i], err = open.Reverse(newID(t, d))
		if err != nil {
			t.Fatalf("ters hareket kurulamadı: %v", err)
		}
	}

	errs := make(chan error, 2)
	for _, r := range reversals {
		go func(m *domain.StockMovement) { errs <- d.mov.CreateMovement(ctx, m) }(r)
	}
	var ok, conflict int
	for range reversals {
		err := <-errs
		switch {
		case err == nil:
			ok++
		case apperr.CodeOf(err) == "catalog.already_reversed":
			conflict++
		default:
			t.Errorf("beklenmeyen hata: %v", err)
		}
	}
	if ok != 1 || conflict != 1 {
		t.Fatalf("1 yazım + 1 çakışma bekleniyordu; yazılan %d, çakışan %d", ok, conflict)
	}

	var count int
	if err := d.pool.QueryRow(ctx, `
		SELECT count(*) FROM catalog.stock_movements
		 WHERE reverses_movement_id = $1`, first.ID).Scan(&count); err != nil {
		t.Fatalf("sayım başarısız: %v", err)
	}
	if count != 1 {
		t.Errorf("%d ters hareket yazıldı, 1 bekleniyordu", count)
	}
}

// Aynı hareket ikinci kez kapatılamıyor — tekil indeks kesiyor.
func TestMovementCannotBeReversedTwice(t *testing.T) {
	d := build(t)
	ctx := context.Background()
	reel := d.insertItem(t, "Bobin", "BOB-1", d.kg, "")

	doc := &domain.StockDocument{
		ID: newID(t, d), SellerID: sellerID,
		Kind: domain.DocumentGoodsReceipt, Date: "2026-12-06", SupplierID: supplierID,
	}
	first := domain.StockMovement{
		ID: newID(t, d), SellerID: sellerID, DocumentID: doc.ID, ItemID: reel,
		Kind: domain.KindGoodsReceipt, Quantity: mustQ(t, "12"),
	}
	if err := d.mov.CreateDocument(ctx, doc, []domain.StockMovement{first}, nil, nil); err != nil {
		t.Fatalf("fiş yazılamadı: %v", err)
	}

	parsed, err := d.mov.FindMovement(ctx, sellerID, first.ID)
	if err != nil {
		t.Fatalf("hareket okunamadı: %v", err)
	}
	reversal, err := parsed.Reverse(newID(t, d))
	if err != nil {
		t.Fatalf("ters hareket kurulamadı: %v", err)
	}
	if err := d.mov.CreateMovement(ctx, reversal); err != nil {
		t.Fatalf("ters hareket yazılamadı: %v", err)
	}

	// Bakiye eski hâline döndü.
	balances, err := d.mov.OnHand(ctx, sellerID, []string{reel})
	if err != nil {
		t.Fatalf("bakiye okunamadı: %v", err)
	}
	if !balances[reel].IsZero() {
		t.Errorf("bakiye %s, sıfır bekleniyordu", balances[reel].String())
	}

	// Aynı hareket yeniden kapatılmak istenirse depo "zaten kapatılmış"
	// diyor: kontrol okuma anında, kullanıcı boş bir forma girmiyor.
	//
	// SORU FindOpenMovement'a soruluyor, FindMovement'a değil. İkisi ayrı
	// sorular: FindMovement "bu hareket ne?" diye soruyor ve kapanmış
	// olanı da döndürüyor, çünkü DETAY PENCERESİ kapanmış satırın
	// bilgilerini de göstermek zorunda. FindOpenMovement "bu hareketi
	// kapatabilir miyim?" diye soruyor ve kapanmışı reddediyor.
	expectCode(t, errOfMovement(d.mov.FindOpenMovement(ctx, sellerID, first.ID)),
		"catalog.already_reversed", "kapatılmış hareketi yeniden kapatma")

	// Kapanmış hareketin BİLGİLERİ yine okunabiliyor: detay penceresi
	// "kapanmış hareketleri göster" işaretlendiğinde o satırları da
	// açmak zorunda.
	if _, err := d.mov.FindMovement(ctx, sellerID, first.ID); err != nil {
		t.Errorf("kapanmış hareketin detayı okunamadı: %v", err)
	}
}

func TestItemMovementHistory(t *testing.T) {
	d := build(t)
	ctx := context.Background()
	reel := d.insertItem(t, "Bobin", "BOB-1", d.kg, "100")

	// İki ayrı tedarikçiden giriş: tedarikçi hareketin alanı.
	const supplierTwoID = "44444444-4444-4444-4444-444444444444"
	for _, t2 := range []string{supplierID, supplierTwoID} {
		doc := &domain.StockDocument{
			ID: newID(t, d), SellerID: sellerID,
			Kind: domain.DocumentGoodsReceipt, Date: "2026-12-07", SupplierID: t2,
		}
		m := domain.StockMovement{
			ID: newID(t, d), SellerID: sellerID, DocumentID: doc.ID, ItemID: reel,
			Kind: domain.KindGoodsReceipt, Quantity: mustQ(t, "10"), SupplierID: t2,
		}
		if err := d.mov.CreateDocument(ctx, doc, []domain.StockMovement{m}, nil, nil); err != nil {
			t.Fatalf("fiş yazılamadı: %v", err)
		}
	}

	movements, total, err := d.mov.ItemMovements(ctx, sellerID, reel, true, 10, 0)
	if err != nil {
		t.Fatalf("hareket geçmişi alınamadı: %v", err)
	}
	if total != 3 {
		t.Errorf("toplam %d, 3 bekleniyordu (açılış + iki giriş)", total)
	}
	seenSupplier := map[string]bool{}
	for _, h := range movements {
		if h.SupplierID != "" {
			seenSupplier[h.SupplierID] = true
		}
		// Ekrana mutlak değer ve yön gidiyor.
		if h.Quantity[0] == '-' {
			t.Errorf("görünümde eksi miktar var: %s", h.Quantity)
		}
	}
	if len(seenSupplier) != 2 {
		t.Errorf("%d tedarikçi göründü, 2 bekleniyordu", len(seenSupplier))
	}

	balances, err := d.mov.OnHand(ctx, sellerID, []string{reel})
	if err != nil {
		t.Fatalf("bakiye okunamadı: %v", err)
	}
	if balances[reel].String() != "120" {
		t.Errorf("bakiye %s, 120 bekleniyordu", balances[reel].String())
	}
}

// ── 6.5 Reçete deposu ─────────────────────────────────────────────────────

func TestComponentLinesWriteReadAndTree(t *testing.T) {
	d := build(t)
	ctx := context.Background()
	bag := d.insertItem(t, "Şeffaf poşet", "PST-1", d.quantity, "")
	reel := d.insertItem(t, "Şeffaf bobin", "BOB-1", d.kg, "")
	granule := d.insertItem(t, "Granül LDPE", "GRN-1", d.kg, "")

	// poset -> bobin -> granul
	if err := d.comp.SetLines(ctx, sellerID, bag, []domain.ComponentLine{
		{ComponentItemID: reel, Quantity: mustQ(t, "0,021"), Note: "9 metre"},
	}); err != nil {
		t.Fatalf("poşet reçetesi yazılamadı: %v", err)
	}
	if err := d.comp.SetLines(ctx, sellerID, reel, []domain.ComponentLine{
		{ComponentItemID: granule, Quantity: mustQ(t, "0,98")},
	}); err != nil {
		t.Fatalf("bobin reçetesi yazılamadı: %v", err)
	}

	rows, err := d.comp.Lines(ctx, sellerID, bag)
	if err != nil {
		t.Fatalf("reçete okunamadı: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("%d satır", len(rows))
	}
	s := rows[0]
	if s.Quantity != "0.021" {
		t.Errorf("miktar %s, 0.021 bekleniyordu", s.Quantity)
	}
	// Satırın birimi bileşenin KENDİ biriminden geliyor.
	if s.UnitName != "kg" {
		t.Errorf("birim %q, kg bekleniyordu (bileşenin birimi)", s.UnitName)
	}
	if s.Note != "9 metre" {
		t.Errorf("not %q", s.Note)
	}
	// Bobinin kendi reçetesi var: satır açılabilir.
	if !s.Expandable {
		t.Error("alt seviyesi olan satır açılabilir işaretlenmedi")
	}

	// Granülün reçetesi yok: açılamaz.
	childRows, err := d.comp.Lines(ctx, sellerID, reel)
	if err != nil {
		t.Fatalf("reçete okunamadı: %v", err)
	}
	if len(childRows) != 1 || childRows[0].Expandable {
		t.Errorf("granül satırı yanlış: %+v", childRows)
	}
}

// Graf çevrim kontrolü için tek sorguda geliyor; alt ağaç eksiksiz.
func TestComponentGraphAndSubtree(t *testing.T) {
	d := build(t)
	ctx := context.Background()
	a := d.insertItem(t, "A", "A-1", d.quantity, "")
	b := d.insertItem(t, "B", "B-1", d.kg, "")
	c := d.insertItem(t, "C", "C-1", d.kg, "")
	e := d.insertItem(t, "E", "E-1", d.kg, "")

	// A -> B -> C -> E
	for _, p := range [][2]string{{a, b}, {b, c}, {c, e}} {
		if err := d.comp.SetLines(ctx, sellerID, p[0], []domain.ComponentLine{
			{ComponentItemID: p[1], Quantity: mustQ(t, "1")},
		}); err != nil {
			t.Fatalf("reçete yazılamadı: %v", err)
		}
	}

	graph, err := d.comp.Graph(ctx, sellerID)
	if err != nil {
		t.Fatalf("graf alınamadı: %v", err)
	}
	child := domain.Subtree(a, graph)
	if len(child) != 3 {
		t.Errorf("alt ağaç %d kalem, 3 bekleniyordu: %v", len(child), child)
	}

	// E'nin reçetesine A eklenirse dört seviyeli çevrim doğuyor.
	path := domain.CyclePath(e, a, graph)
	if len(path) == 0 {
		t.Fatal("dört seviyeli çevrim yakalanmadı")
	}
	names, err := d.comp.ItemNames(ctx, sellerID, path)
	if err != nil {
		t.Fatalf("adlar alınamadı: %v", err)
	}
	for _, id := range path {
		if names[id] == "" {
			t.Errorf("yoldaki %s kaleminin adı bulunamadı", id)
		}
	}
}

// ── 6.3 Üretim kaydı deposu ───────────────────────────────────────────────
//
// Üretim kaydının kendi yazma ucu yok: mal girişi fişiyle AYNI işlemde
// yazılıyor. Testler de o yoldan geçiyor.

// documentWithProduction, reçetesi olan kaleme giriş yapan bir fiş ve onun üretim
// kaydını kurar, ikisini tek işlemde yazar ve kaydın kimliğini döndürür.
func documentWithProduction(t *testing.T, d repos, bag, reel, produced, unitQuantity string,
) (documentID, recordID string) {
	t.Helper()
	ctx := context.Background()

	row := domain.DocumentLine{
		ItemID: bag, Quantity: mustQ(t, produced), Produced: true,
	}
	doc, err := domain.NewStockDocument(domain.NewStockDocumentRequest{
		ID: newID(t, d), SellerID: sellerID,
		Kind: string(domain.DocumentGoodsReceipt), Date: "2026-12-06",
		Lines: []domain.DocumentLine{row},
	})
	if err != nil {
		t.Fatalf("fiş kurulamadı: %v", err)
	}

	rec, err := domain.NewProductionRecord(domain.NewProductionRecordRequest{
		ID: newID(t, d), SellerID: sellerID, ItemID: bag, ItemName: "Şeffaf poşet",
		Produced: mustQ(t, produced), Date: "2026-12-06", DocumentID: doc.ID,
		Recipe: []domain.ComponentLine{
			{ComponentItemID: reel, Quantity: mustQ(t, unitQuantity)},
		},
		UnitNames: map[string]string{reel: "kg"},
	})
	if err != nil {
		t.Fatalf("üretim kaydı kurulamadı: %v", err)
	}
	movements := rec.Movements()
	for i := range movements {
		movements[i].ID = newID(t, d)
	}

	// Fişin kendi hareketi yok: tek satırı üretim satırı.
	if err := d.mov.CreateDocument(ctx, doc, doc.Movements(),
		[]application.ProductionWrite{{Record: rec, Movements: movements}},
		nil); err != nil {
		t.Fatalf("fiş ve üretim kaydı yazılamadı: %v", err)
	}
	return doc.ID, rec.ID
}

func TestProductionRecordFrozenCopyWriteRead(t *testing.T) {
	d := build(t)
	ctx := context.Background()
	bag := d.insertItem(t, "Şeffaf poşet", "PST-1", d.quantity, "")
	reel := d.insertItem(t, "Şeffaf bobin", "BOB-1", d.kg, "500")

	documentID, recordID := documentWithProduction(t, d, bag, reel, "18000", "0,0233")

	parsed, closed, err := d.prod.FindByID(ctx, sellerID, recordID)
	if err != nil {
		t.Fatalf("kayıt okunamadı: %v", err)
	}
	if closed {
		t.Error("yeni kayıt kapatılmış görünüyor")
	}
	if parsed.DocumentID != documentID {
		t.Errorf("kayıt fişe bağlanmadı: %q", parsed.DocumentID)
	}
	if len(parsed.Components) != 1 {
		t.Fatalf("%d dondurulmuş bileşen", len(parsed.Components))
	}
	c := parsed.Components[0]
	if c.UnitQuantity.String() != "0.0233" || c.TotalQuantity.String() != "419.4" {
		t.Errorf("kopya yanlış okundu: %s / %s",
			c.UnitQuantity.String(), c.TotalQuantity.String())
	}
	if c.UnitName != "kg" {
		t.Errorf("birim adı %q", c.UnitName)
	}

	// Hareket YALNIZ ÜRETİLEN KALEME yazıldı: bileşenin stoğu üretimde
	// değil sipariş geldikçe düşüyor.
	balances, err := d.mov.OnHand(ctx, sellerID, []string{bag, reel})
	if err != nil {
		t.Fatalf("bakiyeler okunamadı: %v", err)
	}
	if balances[bag].String() != "18000" {
		t.Errorf("poşet bakiyesi %s", balances[bag].String())
	}
	if balances[reel].String() != "500" {
		t.Errorf("bobin bakiyesi %s, 500 kalmalıydı",
			balances[reel].String())
	}

	// Üretim hareketi FİŞİN de satırı: ters fiş onu da geri alabilsin.
	document, err := d.mov.FindDocument(ctx, sellerID, documentID)
	if err != nil {
		t.Fatalf("fiş okunamadı: %v", err)
	}
	if len(document.Lines) != 1 {
		t.Fatalf("fişin %d satırı, 1 bekleniyordu (yalnız üretim girişi)",
			len(document.Lines))
	}
	if document.Lines[0].MovementKind != domain.KindProductionOutput {
		t.Errorf("fiş satırının türü %q", document.Lines[0].MovementKind)
	}

	// Reçete sonradan değişse bile kopya değişmiyor.
	if err := d.comp.SetLines(ctx, sellerID, bag, []domain.ComponentLine{
		{ComponentItemID: reel, Quantity: mustQ(t, "0,9")},
	}); err != nil {
		t.Fatalf("reçete yazılamadı: %v", err)
	}
	again, _, err := d.prod.FindByID(ctx, sellerID, recordID)
	if err != nil {
		t.Fatalf("kayıt okunamadı: %v", err)
	}
	if again.Components[0].TotalQuantity.String() != "419.4" {
		t.Errorf("reçete değişince kopya da değişti: %s",
			again.Components[0].TotalQuantity.String())
	}

	// Liste de kaydı görüyor.
	list, total, err := d.prod.List(ctx, sellerID, bag, 10, 0)
	if err != nil {
		t.Fatalf("liste alınamadı: %v", err)
	}
	if total != 1 || len(list) != 1 {
		t.Fatalf("%d kayıt / toplam %d", len(list), total)
	}
	if list[0].ProducedQuantity != "18000" || list[0].ComponentCount != 1 {
		t.Errorf("liste satırı yanlış: %+v", list[0])
	}
	if list[0].Reversed {
		t.Error("yeni kayıt listede kapatılmış görünüyor")
	}
}

// Üretim, kaydı doğuran FİŞ ters fişle kapatılınca geri alınıyor. Kaydın
// kendisi silinmiyor; o gün ne üretildiği yerinde duruyor.
func TestProductionReversedWithDocument(t *testing.T) {
	d := build(t)
	ctx := context.Background()
	bag := d.insertItem(t, "Poşet", "PST-1", d.quantity, "")
	reel := d.insertItem(t, "Bobin", "BOB-1", d.kg, "500")

	documentID, recordID := documentWithProduction(t, d, bag, reel, "1000", "0,02")

	document, err := d.mov.FindDocument(ctx, sellerID, documentID)
	if err != nil {
		t.Fatalf("fiş okunamadı: %v", err)
	}
	reversal, err := document.Reverse(newID(t, d))
	if err != nil {
		t.Fatalf("ters fiş kurulamadı: %v", err)
	}
	reverseMovements := reversal.Movements()
	for i := range reverseMovements {
		reverseMovements[i].ID = newID(t, d)
		reverseMovements[i].Kind = domain.KindReversal
	}
	if err := d.mov.CreateDocument(ctx, reversal, reverseMovements, nil, nil); err != nil {
		t.Fatalf("ters fiş yazılamadı: %v", err)
	}

	// Bakiyeler eski hâline döndü.
	balances, err := d.mov.OnHand(ctx, sellerID, []string{bag, reel})
	if err != nil {
		t.Fatalf("bakiyeler okunamadı: %v", err)
	}
	if !balances[bag].IsZero() || balances[reel].String() != "500" {
		t.Errorf("bakiyeler geri dönmedi: poşet %s, bobin %s",
			balances[bag].String(), balances[reel].String())
	}

	// Kayıt duruyor ama kapatılmış görünüyor.
	parsed, closed, err := d.prod.FindByID(ctx, sellerID, recordID)
	if err != nil {
		t.Fatalf("kayıt okunamadı: %v", err)
	}
	if !closed {
		t.Error("fişi kapatılmış kayıt kapatılmış görünmüyor")
	}
	if len(parsed.Components) != 1 {
		t.Errorf("dondurulmuş kopya kayboldu: %+v", parsed.Components)
	}

	// Aynı fiş ikinci kez kapatılamıyor.
	second, err := document.Reverse(newID(t, d))
	if err != nil {
		t.Fatalf("ikinci ters fiş kurulamadı: %v", err)
	}
	secondMovements := second.Movements()
	for i := range secondMovements {
		secondMovements[i].ID = newID(t, d)
		secondMovements[i].Kind = domain.KindReversal
	}
	expectCode(t, d.mov.CreateDocument(ctx, second, secondMovements, nil, nil),
		"catalog.already_reversed", "kapatılmış fişi yeniden kapatma")
}

// ── 6.4 Birim ve marka deposu ─────────────────────────────────────────────

func TestUnitAndBrandRepos(t *testing.T) {
	d := build(t)
	ctx := context.Background()

	// Aynı ad büyük/küçük harf farkıyla bulunuyor.
	u, err := d.units.FindByName(ctx, sellerID, "  KG ")
	if err != nil {
		t.Fatalf("birim aranamadı: %v", err)
	}
	if u == nil || u.ID != d.kg {
		t.Errorf("kg birimi bulunamadı: %+v", u)
	}
	// Olmayan birim hata değil.
	u, err = d.units.FindByName(ctx, sellerID, "fıs")
	if err != nil || u != nil {
		t.Errorf("olmayan birim için nil,nil bekleniyordu: %+v %v", u, err)
	}

	names, err := d.units.Names(ctx, sellerID, []string{d.kg, d.quantity})
	if err != nil {
		t.Fatalf("birim adları alınamadı: %v", err)
	}
	if names[d.kg] != "kg" || names[d.quantity] != "adet" {
		t.Errorf("birim adları yanlış: %v", names)
	}

	brandID := newID(t, d)
	if err := d.brand.Create(ctx, sellerID, brandID, "Petkim"); err != nil {
		t.Fatalf("marka yazılamadı: %v", err)
	}
	byMarketplace, err := d.brand.FindByName(ctx, sellerID, "petkim")
	if err != nil {
		t.Fatalf("marka aranamadı: %v", err)
	}
	if byMarketplace != brandID {
		t.Errorf("marka bulunamadı: %q", byMarketplace)
	}
	list, err := d.brand.List(ctx, sellerID)
	if err != nil {
		t.Fatalf("marka listesi alınamadı: %v", err)
	}
	if len(list) != 1 || list[0].Name != "Petkim" {
		t.Errorf("marka listesi yanlış: %+v", list)
	}
	// Başka satıcının markası görünmüyor.
	list, err = d.brand.List(ctx, otherSeller)
	if err != nil {
		t.Fatalf("marka listesi alınamadı: %v", err)
	}
	if len(list) != 0 {
		t.Errorf("başka satıcının markası göründü: %+v", list)
	}
}

// ── yardımcılar ───────────────────────────────────────────────────────────

func mustQ(t *testing.T, s string) domain.Quantity {
	t.Helper()
	q, err := domain.ParseQuantity(s)
	if err != nil {
		t.Fatalf("%q okunamadı: %v", s, err)
	}
	return q
}

func errOfItem(_ *domain.Item, err error) error              { return err }
func errOfMovement(_ *domain.StockMovement, err error) error { return err }

// Ambalaj bilgisi hareketle birlikte yazılıp okunuyor; son ambalaj öneri
// olarak kalem listesine geliyor.
func TestPackWriteReadAndSuggestion(t *testing.T) {
	d := build(t)
	ctx := context.Background()
	a4 := d.insertItem(t, "A4 Kağıdı", "A4-80", d.quantity, "")

	documentWithPack := func(quantity, inner string) *domain.StockDocument {
		doc, err := domain.NewStockDocument(domain.NewStockDocumentRequest{
			ID: newID(t, d), SellerID: sellerID,
			Kind: string(domain.DocumentGoodsReceipt), Date: "2026-12-07",
			SupplierID: supplierID,
			Lines: []domain.DocumentLine{{
				ItemID:       a4,
				Quantity:     mustQ(t, quantity).MulBy(mustQ(t, inner)),
				PackName:     "Top",
				PackQuantity: mustQ(t, quantity),
				PackSize:     mustQ(t, inner),
			}},
		})
		if err != nil {
			t.Fatalf("fiş kurulamadı: %v", err)
		}
		h := doc.Movements()
		for i := range h {
			h[i].ID = newID(t, d)
		}
		if err := d.mov.CreateDocument(ctx, doc, h, nil, nil); err != nil {
			t.Fatalf("fiş yazılamadı: %v", err)
		}
		return doc
	}

	first := documentWithPack("1", "100")

	// ── Fiş okunduğunda ambalaj geri geliyor ──
	parsed, err := d.mov.FindDocument(ctx, sellerID, first.ID)
	if err != nil {
		t.Fatalf("fiş okunamadı: %v", err)
	}
	if parsed.Lines[0].PackName != "Top" {
		t.Fatalf("ambalaj adı %q, Top bekleniyordu", parsed.Lines[0].PackName)
	}
	if parsed.Lines[0].PackSize.String() != "100" {
		t.Fatalf("ambalaj boyu %s, 100 bekleniyordu",
			parsed.Lines[0].PackSize.String())
	}

	// ── AYNI kalem FARKLI ambalajla ──
	//
	// Ambalaj kalemin alanı olsaydı bu giriş birincinin bilgisini bozardı.
	documentWithPack("2", "250")

	list, _, err := d.items.List(ctx, application.ItemFilter{
		SellerID: sellerID, Limit: 50,
	})
	if err != nil {
		t.Fatalf("kalem listesi alınamadı: %v", err)
	}
	var item application.ItemWithBalance
	for _, it := range list {
		if it.ID == a4 {
			item = it
		}
	}
	if item.Balance != "600" {
		t.Fatalf("bakiye %q, 600 bekleniyordu", item.Balance)
	}
	if item.LastPackSize != "250" {
		t.Fatalf("son ambalaj boyu %q, 250 bekleniyordu", item.LastPackSize)
	}
}

// Ters fişle kapatılmış hareket ambalaj önermiyor.
//
// Kullanıcının geri aldığı bir girişin ambalajını ona tekrar önermek,
// düzelttiği hatayı geri getirmek olurdu.
func TestReversedPackIsNotSuggested(t *testing.T) {
	d := build(t)
	ctx := context.Background()
	a4 := d.insertItem(t, "A4 Kağıdı", "A4-80", d.quantity, "")

	doc, err := domain.NewStockDocument(domain.NewStockDocumentRequest{
		ID: newID(t, d), SellerID: sellerID,
		Kind: string(domain.DocumentGoodsReceipt), Date: "2026-12-07",
		SupplierID: supplierID,
		Lines: []domain.DocumentLine{{
			ItemID: a4, Quantity: mustQ(t, "100"),
			PackName: "Top", PackQuantity: mustQ(t, "1"),
			PackSize: mustQ(t, "100"),
		}},
	})
	if err != nil {
		t.Fatalf("fiş kurulamadı: %v", err)
	}
	h := doc.Movements()
	for i := range h {
		h[i].ID = newID(t, d)
	}
	if err := d.mov.CreateDocument(ctx, doc, h, nil, nil); err != nil {
		t.Fatalf("fiş yazılamadı: %v", err)
	}

	reversal, err := doc.Reverse(newID(t, d))
	if err != nil {
		t.Fatalf("ters fiş üretilemedi: %v", err)
	}
	reverseMovement := reversal.Movements()
	for i := range reverseMovement {
		reverseMovement[i].ID = newID(t, d)
		reverseMovement[i].ReversesMovementID = h[i].ID
	}
	if err := d.mov.CreateDocument(ctx, reversal, reverseMovement, nil, nil); err != nil {
		t.Fatalf("ters fiş yazılamadı: %v", err)
	}

	list, _, err := d.items.List(ctx, application.ItemFilter{
		SellerID: sellerID, Limit: 50,
	})
	if err != nil {
		t.Fatalf("kalem listesi alınamadı: %v", err)
	}
	for _, it := range list {
		if it.ID != a4 {
			continue
		}
		if it.Balance != "0" {
			t.Fatalf("bakiye %q, 0 bekleniyordu", it.Balance)
		}
		if it.LastPackName != "" {
			t.Fatalf("kapatılmış hareket ambalaj önerdi: %q", it.LastPackName)
		}
	}
}

// ── 14 Dondurulan alanlar, süzgeç ve düzeltme ─────────────────────────────

// Hareketin dondurduğu alanlar yazılıp geri okunuyor ve kalem sonradan
// değişse bile değişmiyor.
func TestMovementStoresFrozenFields(t *testing.T) {
	d := build(t)
	ctx := context.Background()
	reel := d.insertItem(t, "Bobin", "BOB-1", d.kg, "")

	vat := mustQ(t, "20")
	doc := &domain.StockDocument{
		ID: newID(t, d), SellerID: sellerID,
		Kind: domain.DocumentGoodsReceipt, Date: "2026-12-09",
		SupplierID: supplierID,
	}
	m := domain.StockMovement{
		ID: newID(t, d), SellerID: sellerID, DocumentID: doc.ID, ItemID: reel,
		Kind: domain.KindGoodsReceipt, Quantity: mustQ(t, "100"),
		SupplierID:      supplierID,
		SupplierBrand:   "Navigator",
		SupplierBarcode: "869123",
		PurchaseURL:     "https://eski",
		Description:     "ilk parti",
		VATRate:         &vat,
	}
	if err := d.mov.CreateDocument(ctx, doc,
		[]domain.StockMovement{m}, nil, nil); err != nil {
		t.Fatalf("fiş yazılamadı: %v", err)
	}

	parsed, err := d.mov.FindMovement(ctx, sellerID, m.ID)
	if err != nil {
		t.Fatalf("hareket okunamadı: %v", err)
	}
	if parsed.SupplierBrand != "Navigator" ||
		parsed.SupplierBarcode != "869123" ||
		parsed.PurchaseURL != "https://eski" ||
		parsed.Description != "ilk parti" {
		t.Errorf("dondurulan alanlar geri okunamadı: %+v", parsed)
	}
	if parsed.VATRate == nil || parsed.VATRate.String() != "20" {
		t.Error("dondurulan KDV oranı geri okunamadı")
	}

	// Kalem değişiyor; hareket değişmiyor.
	it, err := d.items.FindByID(ctx, sellerID, reel)
	if err != nil {
		t.Fatalf("kalem okunamadı: %v", err)
	}
	it.SupplierBarcode = "869-YENI"
	it.PurchaseURL = "https://yeni"
	if err := d.items.Update(ctx, it); err != nil {
		t.Fatalf("kalem güncellenemedi: %v", err)
	}

	again, err := d.mov.FindMovement(ctx, sellerID, m.ID)
	if err != nil {
		t.Fatalf("hareket yeniden okunamadı: %v", err)
	}
	if again.SupplierBarcode != "869123" ||
		again.PurchaseURL != "https://eski" {
		t.Error("kalem değişince hareketin dondurulmuş alanları da değişti")
	}

	// Kalemin kendi alanı yeni değeri taşıyor.
	current, err := d.items.FindByID(ctx, sellerID, reel)
	if err != nil {
		t.Fatalf("kalem okunamadı: %v", err)
	}
	if current.SupplierBarcode != "869-YENI" {
		t.Errorf("kalemin tedarikçi barkodu %q, 869-YENI bekleniyordu",
			current.SupplierBarcode)
	}
}

// Stok girişi kalemin alanlarını AYNI işlemde tazeliyor.
func TestItemFieldsRefreshedByGoodsReceipt(t *testing.T) {
	d := build(t)
	ctx := context.Background()
	reel := d.insertItem(t, "Bobin", "BOB-1", d.kg, "")

	vat := mustQ(t, "18")
	doc := &domain.StockDocument{
		ID: newID(t, d), SellerID: sellerID,
		Kind: domain.DocumentGoodsReceipt, Date: "2026-12-09",
	}
	m := domain.StockMovement{
		ID: newID(t, d), SellerID: sellerID, DocumentID: doc.ID, ItemID: reel,
		Kind: domain.KindGoodsReceipt, Quantity: mustQ(t, "50"),
	}
	refresh := []application.ItemFieldRefresh{{
		ItemID:          reel,
		SupplierID:      supplierID,
		SupplierBarcode: "4015110",
		PurchaseURL:     "https://tedarikci",
		VATRate:         &vat,
	}}
	if err := d.mov.CreateDocument(ctx, doc,
		[]domain.StockMovement{m}, nil, refresh); err != nil {
		t.Fatalf("fiş yazılamadı: %v", err)
	}

	it, err := d.items.FindByID(ctx, sellerID, reel)
	if err != nil {
		t.Fatalf("kalem okunamadı: %v", err)
	}
	if it.SupplierBarcode != "4015110" ||
		it.PurchaseURL != "https://tedarikci" ||
		it.DefaultSupplierID != supplierID {
		t.Errorf("kalemin alanları tazelenmedi: %+v", it)
	}
	if it.VATRate == nil || it.VATRate.String() != "18" {
		t.Error("kalemin KDV oranı tazelenmedi")
	}

	// Boş geçilen alan DOKUNULMADAN kalıyor: çıkış ekranı tedarikçi ve
	// maliyet sormuyor, kalemin tanımına da dokunmuyor.
	doc2 := &domain.StockDocument{
		ID: newID(t, d), SellerID: sellerID,
		Kind: domain.DocumentIssue, Date: "2026-12-09",
	}
	m2 := domain.StockMovement{
		ID: newID(t, d), SellerID: sellerID, DocumentID: doc2.ID, ItemID: reel,
		Kind: domain.KindIssue, Quantity: mustQ(t, "-5"),
		Reason: domain.ReasonSale,
	}
	empty := []application.ItemFieldRefresh{{ItemID: reel}}
	if err := d.mov.CreateDocument(ctx, doc2,
		[]domain.StockMovement{m2}, nil, empty); err != nil {
		t.Fatalf("çıkış fişi yazılamadı: %v", err)
	}
	after, err := d.items.FindByID(ctx, sellerID, reel)
	if err != nil {
		t.Fatalf("kalem okunamadı: %v", err)
	}
	if after.SupplierBarcode != "4015110" ||
		after.DefaultSupplierID != supplierID {
		t.Error("boş tazeleme kalemin alanlarını sildi")
	}
}

// Düzeltme ters hareketi ve yeni doğrusunu TEK işlemde yazıyor; kapanmış
// satırlar varsayılan listede görünmüyor.
func TestCorrectionWrittenInOneTransactionAndFiltered(t *testing.T) {
	d := build(t)
	ctx := context.Background()
	reel := d.insertItem(t, "Bobin", "BOB-1", d.kg, "")

	doc := &domain.StockDocument{
		ID: newID(t, d), SellerID: sellerID,
		Kind: domain.DocumentGoodsReceipt, Date: "2026-12-09",
	}
	primary := domain.StockMovement{
		ID: newID(t, d), SellerID: sellerID, DocumentID: doc.ID, ItemID: reel,
		Kind: domain.KindGoodsReceipt, Quantity: mustQ(t, "100"),
	}
	if err := d.mov.CreateDocument(ctx, doc,
		[]domain.StockMovement{primary}, nil, nil); err != nil {
		t.Fatalf("fiş yazılamadı: %v", err)
	}

	reversal, updated, err := primary.Correct(newID(t, d), newID(t, d),
		domain.CorrectionRequest{Quantity: mustQ(t, "10")})
	if err != nil {
		t.Fatalf("düzeltme üretilemedi: %v", err)
	}
	if err := d.mov.CreateCorrection(ctx, reversal, updated, nil); err != nil {
		t.Fatalf("düzeltme yazılamadı: %v", err)
	}

	// Net etki: 100 - 100 + 10 = 10.
	balances, err := d.mov.OnHand(ctx, sellerID, []string{reel})
	if err != nil {
		t.Fatalf("bakiye okunamadı: %v", err)
	}
	if balances[reel].String() != "10" {
		t.Errorf("bakiye %s, 10 bekleniyordu", balances[reel].String())
	}

	// Varsayılan liste yalnız YAŞAYAN satırı gösteriyor.
	living, totalLiving, err := d.mov.ItemMovements(ctx, sellerID, reel,
		false, 20, 0)
	if err != nil {
		t.Fatalf("liste alınamadı: %v", err)
	}
	if totalLiving != 1 {
		t.Errorf("varsayılan listede %d satır, 1 bekleniyordu", totalLiving)
	}
	if len(living) == 1 && living[0].ID != updated.ID {
		t.Errorf("görünen satır %q, düzeltme satırı bekleniyordu", living[0].ID)
	}

	// Kapanmışlarla üç satır.
	_, totalAll, err := d.mov.ItemMovements(ctx, sellerID, reel, true, 20, 0)
	if err != nil {
		t.Fatalf("liste alınamadı: %v", err)
	}
	if totalAll != 3 {
		t.Errorf("kapanmışlarla %d satır, 3 bekleniyordu", totalAll)
	}

	// Kapanmış hareket yeniden kapatılamıyor.
	expectCode(t, errOfMovementList(d.mov.FindOpenMovement(ctx, sellerID, primary.ID)),
		"catalog.already_reversed", "kapanmış hareketi yeniden açma")

	// Detay sorgusu kapanmış satırı YİNE de okuyor.
	if _, err := d.mov.FindMovement(ctx, sellerID, primary.ID); err != nil {
		t.Errorf("kapanmış hareketin detayı okunamadı: %v", err)
	}
}

// Son girilen birim maliyet defterden okunuyor; geri alınmış alışın fiyatı
// sayılmıyor.
func TestLastUnitCostSkipsReversedEntries(t *testing.T) {
	d := build(t)
	ctx := context.Background()
	reel := d.insertItem(t, "Bobin", "BOB-1", d.kg, "")

	save := func(date, price string) domain.StockMovement {
		doc := &domain.StockDocument{
			ID: newID(t, d), SellerID: sellerID,
			Kind: domain.DocumentGoodsReceipt, Date: date,
		}
		p := mustMoney(t, price)
		m := domain.StockMovement{
			ID: newID(t, d), SellerID: sellerID, DocumentID: doc.ID,
			ItemID: reel, Kind: domain.KindGoodsReceipt,
			Quantity: mustQ(t, "10"), UnitPrice: &p,
		}
		if err := d.mov.CreateDocument(ctx, doc,
			[]domain.StockMovement{m}, nil, nil); err != nil {
			t.Fatalf("fiş yazılamadı: %v", err)
		}
		return m
	}

	save("2026-12-01", "100")
	next := save("2026-12-08", "180")

	price, err := d.mov.LastUnitPrice(ctx, sellerID, reel)
	if err != nil {
		t.Fatalf("son fiyat okunamadı: %v", err)
	}
	if price == nil || price.String() != "180" {
		t.Fatalf("son fiyat %v, 180 bekleniyordu", price)
	}

	// İkinci alış geri alınıyor: artık "son ödediğim fiyat" değil.
	reversal, err := next.Reverse(newID(t, d))
	if err != nil {
		t.Fatalf("ters hareket üretilemedi: %v", err)
	}
	if err := d.mov.CreateMovement(ctx, reversal); err != nil {
		t.Fatalf("ters hareket yazılamadı: %v", err)
	}

	price, err = d.mov.LastUnitPrice(ctx, sellerID, reel)
	if err != nil {
		t.Fatalf("son fiyat okunamadı: %v", err)
	}
	if price == nil || price.String() != "100" {
		t.Fatalf("geri almadan sonra son fiyat %v, 100 bekleniyordu", price)
	}
}

// errOfMovementList, hareket dönen çağrının yalnız hatasını verir.
func errOfMovementList(_ *domain.StockMovement, err error) error { return err }

// mustMoney, metni Money yapar.
func mustMoney(t *testing.T, s string) domain.Money {
	t.Helper()
	m, err := domain.ParseMoney(s)
	if err != nil {
		t.Fatalf("%q para olarak okunamadı: %v", s, err)
	}
	return m
}

// Geri alma kalemin "son kullanılan" alanlarını BİR ÖNCEKİ girişe döndürür.
//
// Kalemin üstündeki tedarikçi, marka, barkod, link ve KDV son girişin
// değerleri. Giriş geri alındığında o değerlerin de bir önceki girişe
// dönmesi gerekiyor; dönmezse kalem artık defterde olmayan bir girişin
// bilgilerini göstermeye devam ediyor.
func TestReversalRestoresItemFieldsFromPreviousReceipt(t *testing.T) {
	d := build(t)
	ctx := context.Background()
	reel := d.insertItem(t, "Bobin", "BOB-1", d.kg, "")

	const supplierTwo = "44444444-4444-4444-4444-444444444444"
	brandOne := newID(t, d)
	brandTwo := newID(t, d)
	for _, m := range []struct{ id, name string }{
		{brandOne, "Lutex"}, {brandTwo, "Navigator"},
	} {
		if err := d.brand.Create(ctx, sellerID, m.id, m.name); err != nil {
			t.Fatalf("marka yazılamadı: %v", err)
		}
	}

	// giris, bir mal girişi yazıp hareketini döndürür.
	inbound := func(date, supplier, brandName, brandID, barcode, link,
		vatText string) domain.StockMovement {

		vat := mustQ(t, vatText)
		doc := &domain.StockDocument{
			ID: newID(t, d), SellerID: sellerID,
			Kind: domain.DocumentGoodsReceipt, Date: date,
			SupplierID: supplier,
		}
		m := domain.StockMovement{
			ID: newID(t, d), SellerID: sellerID, DocumentID: doc.ID,
			ItemID: reel, Kind: domain.KindGoodsReceipt,
			Quantity: mustQ(t, "10"), SupplierID: supplier,
			SupplierBrand: brandName, SupplierBarcode: barcode,
			PurchaseURL: link, VATRate: &vat,
		}
		refresh := []application.ItemFieldRefresh{{
			ItemID: reel, SupplierID: supplier, BrandID: brandID,
			SupplierBarcode: barcode, PurchaseURL: link, VATRate: &vat,
		}}
		if err := d.mov.CreateDocument(ctx, doc,
			[]domain.StockMovement{m}, nil, refresh); err != nil {
			t.Fatalf("giriş yazılamadı: %v", err)
		}
		return m
	}

	inbound("2026-12-01", supplierID, "Lutex", brandOne, "111", "https://bir", "8")
	second := inbound("2026-12-08", supplierTwo, "Navigator", brandTwo,
		"222", "https://iki", "20")

	// İkinci giriş kalemin üstünde.
	it, err := d.items.FindByID(ctx, sellerID, reel)
	if err != nil {
		t.Fatalf("kalem okunamadı: %v", err)
	}
	if it.SupplierBarcode != "222" || it.DefaultSupplierID != supplierTwo ||
		it.BrandID != brandTwo {
		t.Fatalf("ikinci giriş kaleme yazılmadı: %+v", it)
	}

	// İkinci giriş geri alınıyor.
	reversal, err := second.Reverse(newID(t, d))
	if err != nil {
		t.Fatalf("ters hareket üretilemedi: %v", err)
	}
	if err := d.mov.CreateMovement(ctx, reversal); err != nil {
		t.Fatalf("ters hareket yazılamadı: %v", err)
	}

	// Kalem BİRİNCİ girişin değerlerine dönmüş olmak zorunda.
	it, err = d.items.FindByID(ctx, sellerID, reel)
	if err != nil {
		t.Fatalf("kalem okunamadı: %v", err)
	}
	if it.SupplierBarcode != "111" {
		t.Errorf("tedarikçi barkodu %q, 111 bekleniyordu", it.SupplierBarcode)
	}
	if it.PurchaseURL != "https://bir" {
		t.Errorf("satın alma linki %q, https://bir bekleniyordu",
			it.PurchaseURL)
	}
	if it.DefaultSupplierID != supplierID {
		t.Errorf("tedarikçi %q, ilk tedarikçi bekleniyordu",
			it.DefaultSupplierID)
	}
	if it.BrandID != brandOne {
		t.Errorf("marka %q, Lutex bekleniyordu", it.BrandID)
	}
	if it.VATRate == nil || it.VATRate.String() != "8" {
		t.Errorf("KDV oranı %v, 8 bekleniyordu", it.VATRate)
	}
}

// Geri almadan SONRA varsayılan liste sessiz kalıyor.
//
// Kullanıcının yaşadığı senaryo: birkaç giriş yapıp sonuncusunu geri
// alınca ekranda dokuz satır belirdi. Sebebi ekrandaki süzgecin kendiliğinden
// açılmasıydı; bu test defterin kendi cevabını sabitliyor — varsayılan
// listede yalnız YAŞAYAN satırlar var ve geri alınan hareket orada yok.
func TestDefaultListStaysQuietAfterReversal(t *testing.T) {
	d := build(t)
	ctx := context.Background()
	reel := d.insertItem(t, "Bobin", "BOB-1", d.kg, "32")

	inbound := func(date, mustQuantity string) domain.StockMovement {
		doc := &domain.StockDocument{
			ID: newID(t, d), SellerID: sellerID,
			Kind: domain.DocumentGoodsReceipt, Date: date,
			SupplierID: supplierID,
		}
		m := domain.StockMovement{
			ID: newID(t, d), SellerID: sellerID, DocumentID: doc.ID,
			ItemID: reel, Kind: domain.KindGoodsReceipt,
			Quantity: mustQ(t, mustQuantity), SupplierID: supplierID,
		}
		if err := d.mov.CreateDocument(ctx, doc,
			[]domain.StockMovement{m}, nil, nil); err != nil {
			t.Fatalf("giriş yazılamadı: %v", err)
		}
		return m
	}

	inbound("2026-12-06", "333")
	lastOne := inbound("2026-12-10", "100")

	// Geri almadan önce: açılış + iki giriş.
	_, before, err := d.mov.ItemMovements(ctx, sellerID, reel, false, 50, 0)
	if err != nil {
		t.Fatalf("liste alınamadı: %v", err)
	}
	if before != 3 {
		t.Fatalf("geri almadan önce %d satır, 3 bekleniyordu", before)
	}

	reversal, err := lastOne.Reverse(newID(t, d))
	if err != nil {
		t.Fatalf("ters hareket üretilemedi: %v", err)
	}
	if err := d.mov.CreateMovement(ctx, reversal); err != nil {
		t.Fatalf("ters hareket yazılamadı: %v", err)
	}

	// VARSAYILAN LİSTE: iki satır. Geri alınan giriş ve onun ters kaydı
	// görünmüyor; ekranda satır patlaması olmuyor.
	rows, after, err := d.mov.ItemMovements(ctx, sellerID, reel,
		false, 50, 0)
	if err != nil {
		t.Fatalf("liste alınamadı: %v", err)
	}
	if after != 2 {
		t.Errorf("geri almadan sonra %d satır, 2 bekleniyordu", after)
	}
	for _, s := range rows {
		if s.ID == lastOne.ID {
			t.Error("geri alınan hareket varsayılan listede duruyor")
		}
		if s.Kind == string(domain.KindReversal) {
			t.Error("ters kayıt varsayılan listede duruyor")
		}
	}

	// Kapanmışlar istenince dördü de görünüyor.
	_, all, err := d.mov.ItemMovements(ctx, sellerID, reel, true, 50, 0)
	if err != nil {
		t.Fatalf("liste alınamadı: %v", err)
	}
	if all != 4 {
		t.Errorf("kapanmışlarla %d satır, 4 bekleniyordu", all)
	}

	// Bakiye: 32 + 333 + 100 - 100 = 365.
	balances, err := d.mov.OnHand(ctx, sellerID, []string{reel})
	if err != nil {
		t.Fatalf("bakiye okunamadı: %v", err)
	}
	if balances[reel].String() != "365" {
		t.Errorf("bakiye %s, 365 bekleniyordu", balances[reel].String())
	}

	// Kayıt anı DOLU geliyor: ekran saati bundan okuyor. 18 kolonluk
	// sorguya 19. hedefi eklenmiş hâli bu alanı boş bırakıyordu ve istek
	// 500 ile düşüyordu.
	for _, s := range rows {
		if s.CreatedAt == "" {
			t.Error("kayıt anı boş geldi")
		}
	}
}

// GERİ ALINAN ÜRETİM RAPORDAN DA DÜŞÜYOR.
//
// Kullanıcının uçtan uca beklediği zincir: stok girişi yapılır, üretim
// raporunda görünür; hareket geçmişinden geri alınır, raporda da kaybolur.
// Toplamlar da aynı süzgeçten geçiyor — satırı gizleyip toplamda saymak
// kullanıcının toplayamadığı bir liste yapardı.
//
// Kayıt SİLİNMİYOR: "geri alınanları göster" kutusu onu geri getiriyor.
func TestReversedProductionDropsFromReport(t *testing.T) {
	d := build(t)
	ctx := context.Background()
	bag := d.insertItem(t, "Poşet", "PST-1", d.quantity, "")
	reel := d.insertItem(t, "Bobin", "BOB-1", d.kg, "500")

	documentID, _ := documentWithProduction(t, d, bag, reel, "1000", "0,02")

	filter := application.ReportFilter{SellerID: sellerID, Limit: 50}

	// 1 · Üretim raporda ve toplamda görünüyor.
	rows, _, totals, err := d.prod.ProductionReport(ctx, filter)
	if err != nil {
		t.Fatalf("rapor okunamadı: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("%d satır, 1 bekleniyordu", len(rows))
	}
	if totals.Quantity.String() != "1000" {
		t.Errorf("toplam miktar %q, 1000 bekleniyordu",
			totals.Quantity.String())
	}

	// 2 · Fiş geri alınıyor — hareket geçmişindeki Geri Al'ın yaptığı iş.
	document, err := d.mov.FindDocument(ctx, sellerID, documentID)
	if err != nil {
		t.Fatalf("fiş okunamadı: %v", err)
	}
	reversal, err := document.Reverse(newID(t, d))
	if err != nil {
		t.Fatalf("ters fiş kurulamadı: %v", err)
	}
	reverseMovements := reversal.Movements()
	for i := range reverseMovements {
		reverseMovements[i].ID = newID(t, d)
		reverseMovements[i].Kind = domain.KindReversal
	}
	if err := d.mov.CreateDocument(ctx, reversal, reverseMovements, nil, nil); err != nil {
		t.Fatalf("ters fiş yazılamadı: %v", err)
	}

	// 3 · Rapordan düştü, toplam da sıfırlandı.
	rows, total, totals, err := d.prod.ProductionReport(ctx, filter)
	if err != nil {
		t.Fatalf("rapor okunamadı: %v", err)
	}
	if len(rows) != 0 {
		t.Errorf("geri alınan üretim raporda duruyor: %d satır", len(rows))
	}
	if total != 0 {
		t.Errorf("sayaç %d, 0 bekleniyordu", total)
	}
	if !totals.Quantity.IsZero() {
		t.Errorf("toplam miktar %q, sıfır bekleniyordu",
			totals.Quantity.String())
	}

	// 4 · Kayıt SİLİNMEDİ: kutu işaretlenince geri geliyor.
	open := filter
	open.IncludeClosed = true
	rows, _, _, err = d.prod.ProductionReport(ctx, open)
	if err != nil {
		t.Fatalf("rapor okunamadı: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("kutu işaretliyken %d satır, 1 bekleniyordu", len(rows))
	}
	if !rows[0].Reversed {
		t.Error("satır geri alınmış olarak işaretlenmemiş")
	}
}

// GERİ ALINAN TEDARİK GİRİŞİ DE RAPORDAN DÜŞÜYOR.
func TestReversedSupplyDropsFromReport(t *testing.T) {
	d := build(t)
	ctx := context.Background()
	reel := d.insertItem(t, "Bobin", "BOB-1", d.kg, "")

	row := domain.DocumentLine{ItemID: reel, Quantity: mustQ(t, "40")}
	doc, err := domain.NewStockDocument(domain.NewStockDocumentRequest{
		ID: newID(t, d), SellerID: sellerID,
		Kind: string(domain.DocumentGoodsReceipt), Date: "2026-12-06",
		SupplierID: supplierID,
		Lines:      []domain.DocumentLine{row},
	})
	if err != nil {
		t.Fatalf("fiş kurulamadı: %v", err)
	}
	movements := doc.Movements()
	for i := range movements {
		movements[i].ID = newID(t, d)
	}
	if err := d.mov.CreateDocument(ctx, doc, movements, nil, nil); err != nil {
		t.Fatalf("fiş yazılamadı: %v", err)
	}

	filter := application.ReportFilter{SellerID: sellerID, Limit: 50}
	rows, _, _, err := d.mov.SupplyReport(ctx, filter)
	if err != nil {
		t.Fatalf("rapor okunamadı: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("%d satır, 1 bekleniyordu", len(rows))
	}

	// Hareket tek tek geri alınıyor: hareket geçmişindeki Geri Al böyle
	// çalışıyor — fiş değil, satır kapatılıyor.
	primary, err := d.mov.FindOpenMovement(ctx, sellerID, movements[0].ID)
	if err != nil {
		t.Fatalf("hareket okunamadı: %v", err)
	}
	reverseMovement, err := primary.Reverse(newID(t, d))
	if err != nil {
		t.Fatalf("ters hareket kurulamadı: %v", err)
	}
	if err := d.mov.CreateMovement(ctx, reverseMovement); err != nil {
		t.Fatalf("ters hareket yazılamadı: %v", err)
	}

	rows, _, totals, err := d.mov.SupplyReport(ctx, filter)
	if err != nil {
		t.Fatalf("rapor okunamadı: %v", err)
	}
	if len(rows) != 0 {
		t.Errorf("geri alınan giriş raporda duruyor: %d satır", len(rows))
	}
	if !totals.Quantity.IsZero() {
		t.Errorf("toplam miktar %q, sıfır bekleniyordu",
			totals.Quantity.String())
	}

	open := filter
	open.IncludeClosed = true
	rows, _, _, err = d.mov.SupplyReport(ctx, open)
	if err != nil {
		t.Fatalf("rapor okunamadı: %v", err)
	}
	if len(rows) != 1 {
		t.Errorf("kutu işaretliyken %d satır, 1 bekleniyordu", len(rows))
	}
}

// ── Ürün ve ürün kategorisi (ADR-0043) ────────────────────────────────────

// Kategori ağacı kuruluyor ve ad AYNI ÜST ALTINDA tekil.
func TestProductCategoryTreeAndNameUniqueness(t *testing.T) {
	d := build(t)
	ctx := context.Background()
	repo := postgres.NewProductCategoryRepo(d.pool.Pool)

	root, err := domain.NewProductCategory(domain.NewProductCategoryRequest{
		ID: newID(t, d), SellerID: sellerID, Name: "Bebek Bakım",
	})
	if err != nil {
		t.Fatalf("kategori kurulamadı: %v", err)
	}
	if err := repo.Create(ctx, root); err != nil {
		t.Fatalf("kök yazılamadı: %v", err)
	}

	child, _ := domain.NewProductCategory(domain.NewProductCategoryRequest{
		ID: newID(t, d), SellerID: sellerID, Name: "Islak Mendil",
		ParentID: root.ID,
	})
	if err := repo.Create(ctx, child); err != nil {
		t.Fatalf("alt kategori yazılamadı: %v", err)
	}

	// AYNI ÜST ALTINDA aynı ad reddediliyor.
	second, _ := domain.NewProductCategory(domain.NewProductCategoryRequest{
		ID: newID(t, d), SellerID: sellerID, Name: "Islak Mendil",
		ParentID: root.ID,
	})
	expectCode(t, repo.Create(ctx, second),
		"catalog.product_category_name_taken", "aynı üst altında aynı ad")

	// FARKLI ÜST altında aynı ad kabul ediliyor.
	cleaning, _ := domain.NewProductCategory(domain.NewProductCategoryRequest{
		ID: newID(t, d), SellerID: sellerID, Name: "Temizlik",
	})
	if err := repo.Create(ctx, cleaning); err != nil {
		t.Fatalf("ikinci kök yazılamadı: %v", err)
	}
	third, _ := domain.NewProductCategory(domain.NewProductCategoryRequest{
		ID: newID(t, d), SellerID: sellerID, Name: "Islak Mendil",
		ParentID: cleaning.ID,
	})
	if err := repo.Create(ctx, third); err != nil {
		t.Fatalf("farklı üst altında aynı ad reddedildi: %v", err)
	}

	// ALT AĞAÇ okunuyor: döngü denetimi bunu kullanıyor.
	subtree, err := repo.Descendants(ctx, sellerID, root.ID)
	if err != nil {
		t.Fatalf("alt ağaç okunamadı: %v", err)
	}
	if len(subtree) != 2 {
		t.Errorf("alt ağaçta %d kategori var, 2 bekleniyordu: %v",
			len(subtree), subtree)
	}
}

// ÜRÜN VE BAĞLARI TEK İŞLEMDE yazılıyor; stoğu bağlı kalemden okunuyor.
func TestProductAndLinksWrittenInOneTransaction(t *testing.T) {
	d := build(t)
	ctx := context.Background()
	products := postgres.NewProductRepo(d.pool.Pool)

	diaper := d.insertTypedItem(t, "Bebek bezi 2 numara", "BEZ-2", d.quantity,
		domain.TypeResaleGood, "")
	box := d.insertTypedItem(t, "Sunum kutusu", "KTU-1", d.quantity,
		domain.TypeFulfillmentConsumable, "")

	one, two := mustQ(t, "1"), mustQ(t, "2")
	p, err := domain.NewProduct(withRequiredProductFields(t, d, domain.NewProductRequest{
		ID: newID(t, d), SellerID: sellerID,
		Title: "Hediye Seti",
		// KALEM BAĞI VARYANTTA (ADR-0049 §1).
		Variants: []domain.ProductVariant{{
			ID: newID(t, d), SellerID: sellerID, Position: 1,
			Items: []domain.ProductItemLink{
				{ID: newID(t, d), ItemID: diaper, Quantity: one},
				{ID: newID(t, d), ItemID: box, Quantity: two},
			},
		}},
	}))
	if err != nil {
		t.Fatalf("ürün kurulamadı: %v", err)
	}
	if err := products.Create(ctx, p); err != nil {
		t.Fatalf("ürün yazılamadı: %v", err)
	}

	parsed, err := products.FindByID(ctx, sellerID, p.ID)
	if err != nil {
		t.Fatalf("ürün okunamadı: %v", err)
	}
	if len(parsed.Variants[0].Items) != 2 {
		t.Fatalf("%d bağ okundu, 2 bekleniyordu",
			len(parsed.Variants[0].Items))
	}

	// Başka satıcıya görünmüyor (ADR-0036).
	if _, err := products.FindByID(ctx, otherSeller, p.ID); err == nil {
		t.Error("başka satıcı ürünü okuyabildi")
	}

	// KALEME BAĞLI ÜRÜN ADI okunuyor: kalem silme engeli bunu kullanıyor.
	names, err := products.BoundProductNames(ctx, sellerID, diaper)
	if err != nil {
		t.Fatalf("bağlı ürünler okunamadı: %v", err)
	}
	if len(names) != 1 || names[0] != "Hediye Seti" {
		t.Errorf("bağlı ürünler %v", names)
	}
}

// BAĞLAR GÜNCELLEMEDE BAŞTAN yazılıyor: eksik gelen bağ siliniyor.
func TestUpdateProductRewritesLinks(t *testing.T) {
	d := build(t)
	ctx := context.Background()
	products := postgres.NewProductRepo(d.pool.Pool)

	diaper := d.insertTypedItem(t, "Bebek bezi", "BEZ-1", d.quantity,
		domain.TypeResaleGood, "")
	box := d.insertTypedItem(t, "Kutu", "KTU-1", d.quantity,
		domain.TypeFulfillmentConsumable, "")

	one := mustQ(t, "1")
	p, _ := domain.NewProduct(withRequiredProductFields(t, d, domain.NewProductRequest{
		ID: newID(t, d), SellerID: sellerID, Title: "Ürün",
		// KALEM BAĞI VARYANTTA (ADR-0049 §1).
		Variants: []domain.ProductVariant{{
			ID: newID(t, d), SellerID: sellerID, Position: 1,
			Items: []domain.ProductItemLink{
				{ID: newID(t, d), ItemID: diaper, Quantity: one},
				{ID: newID(t, d), ItemID: box, Quantity: one},
			},
		}},
	}))
	if err := products.Create(ctx, p); err != nil {
		t.Fatalf("ürün yazılamadı: %v", err)
	}

	// Kutu bağı kaldırılıyor. BAĞ VARYANTTA (ADR-0049 §1), o yüzden
	// varyant listesi baştan yazılıyor.
	yeni := p.Variants
	yeni[0].Items = []domain.ProductItemLink{
		{ID: newID(t, d), ItemID: diaper, Quantity: one},
	}
	if err := p.SetVariants(yeni); err != nil {
		t.Fatalf("bağlar kurulamadı: %v", err)
	}
	if err := products.Update(ctx, p); err != nil {
		t.Fatalf("ürün güncellenemedi: %v", err)
	}

	parsed, _ := products.FindByID(ctx, sellerID, p.ID)
	if len(parsed.Variants[0].Items) != 1 ||
		parsed.Variants[0].Items[0].ItemID != diaper {
		t.Errorf("bağlar baştan yazılmamış: %+v", parsed.Variants[0].Items)
	}
}

// ÜRÜN SİLİNİNCE KALEM VE DEFTERİ DURUYOR (ADR-0043).
func TestDeletingProductKeepsItem(t *testing.T) {
	d := build(t)
	ctx := context.Background()
	products := postgres.NewProductRepo(d.pool.Pool)

	diaper := d.insertItem(t, "Bebek bezi", "BEZ-1", d.quantity, "60")

	one := mustQ(t, "1")
	p, _ := domain.NewProduct(withRequiredProductFields(t, d, domain.NewProductRequest{
		ID: newID(t, d), SellerID: sellerID, Title: "Ürün",
		// KALEM BAĞI VARYANTTA (ADR-0049 §1).
		Variants: []domain.ProductVariant{{
			ID: newID(t, d), SellerID: sellerID, Position: 1,
			Items: []domain.ProductItemLink{
				{ID: newID(t, d), ItemID: diaper, Quantity: one},
			},
		}},
	}))
	if err := products.Create(ctx, p); err != nil {
		t.Fatalf("ürün yazılamadı: %v", err)
	}
	if err := products.Delete(ctx, sellerID, p.ID); err != nil {
		t.Fatalf("ürün silinemedi: %v", err)
	}

	// Kalem duruyor ve bakiyesi değişmedi.
	balances, err := d.mov.OnHand(ctx, sellerID, []string{diaper})
	if err != nil {
		t.Fatalf("bakiye okunamadı: %v", err)
	}
	if balances[diaper].String() != "60" {
		t.Errorf("ürün silinince kalemin bakiyesi %s oldu, 60 bekleniyordu",
			balances[diaper].String())
	}
	if _, err := d.items.FindByID(ctx, sellerID, diaper); err != nil {
		t.Errorf("ürün silinince kalem de gitmiş: %v", err)
	}
}

// KATEGORİ SİLİNİNCE ÜRÜNLER KATEGORİSİZ KALIYOR, silinmiyor.
func TestDeletingProductCategoryLeavesProductsUncategorized(t *testing.T) {
	d := build(t)
	ctx := context.Background()
	products := postgres.NewProductRepo(d.pool.Pool)
	categories := postgres.NewProductCategoryRepo(d.pool.Pool)

	category, _ := domain.NewProductCategory(domain.NewProductCategoryRequest{
		ID: newID(t, d), SellerID: sellerID, Name: "Bebek Bakım",
	})
	if err := categories.Create(ctx, category); err != nil {
		t.Fatalf("kategori yazılamadı: %v", err)
	}

	diaper := d.insertTypedItem(t, "Bebek bezi", "BEZ-1", d.quantity,
		domain.TypeResaleGood, "")
	one := mustQ(t, "1")
	p, _ := domain.NewProduct(withRequiredProductFields(t, d, domain.NewProductRequest{
		ID: newID(t, d), SellerID: sellerID, Title: "Ürün",
		CategoryID: category.ID,
		// KALEM BAĞI VARYANTTA (ADR-0049 §1).
		Variants: []domain.ProductVariant{{
			ID: newID(t, d), SellerID: sellerID, Position: 1,
			Items: []domain.ProductItemLink{
				{ID: newID(t, d), ItemID: diaper, Quantity: one},
			},
		}},
	}))
	if err := products.Create(ctx, p); err != nil {
		t.Fatalf("ürün yazılamadı: %v", err)
	}

	uncategorizedCount, err := categories.Delete(ctx, sellerID, category.ID)
	if err != nil {
		t.Fatalf("kategori silinemedi: %v", err)
	}
	if uncategorizedCount != 1 {
		t.Errorf("kategorisiz kalan %d, 1 bekleniyordu", uncategorizedCount)
	}

	parsed, err := products.FindByID(ctx, sellerID, p.ID)
	if err != nil {
		t.Fatalf("ürün silinmiş: %v", err)
	}
	if parsed.CategoryID != "" {
		t.Errorf("ürünün kategorisi %q, boş bekleniyordu", parsed.CategoryID)
	}
}

// withRequiredProductFields, ürünün ZORUNLU alanlarını doldurur
// (change 19).
//
// Beş alan zorunlu: sahip, açıklama, marka, kategori ve en az bir görsel;
// ayrıca en az bir varyant. Depo testleri bunları sınamıyor, o yüzden
// burada bir kez dolduruluyor.
//
// MARKA VE KATEGORİ ÇAĞIRANIN İŞİ: ikisinin de yabancı anahtarı var ve
// gerçek kayıt gerekiyor. Burada yalnız boş bırakılmadıkları güvence
// altına alınıyor.
func withRequiredProductFields(t *testing.T, d repos,
	r domain.NewProductRequest) domain.NewProductRequest {
	t.Helper()
	if r.OwnerPartnerID == "" {
		r.OwnerPartnerID = r.SellerID
	}
	if r.BrandID == "" {
		// ADI TEKİL: aynı testte iki ürün açıldığında marka adı
		// çakışmasın.
		r.BrandID = d.insertBrand(t, "Deneme Marka "+r.ID[:8])
	}
	if r.Description == "" {
		r.Description = "Deneme açıklaması"
	}
	if r.CategoryID == "" && r.SourceCategoryExternalID == "" {
		r.SourceCategoryMarketplace = "trendyol"
		r.SourceCategoryExternalID = "1"
	}
	if len(r.Variants) == 0 {
		r.Variants = []domain.ProductVariant{{
			ID: newID(t, d), SellerID: r.SellerID, Position: 1,
		}}
	}
	if len(r.Images) == 0 {
		r.Images = []domain.ProductImage{{
			ID: newID(t, d), SellerID: r.SellerID, Position: 1,
			Source: domain.ImageFromURL, OriginalURL: "https://a/b.jpg",
		}}
	}
	return r
}

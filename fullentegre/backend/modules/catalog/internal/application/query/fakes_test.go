// ROL:     INBOUND PORT
//          Query testlerinin sahte depoları. Veritabanı kullanmıyor;
//          amaç handler mantığını tek başına sınamak.
// KALIP:   Test Double (Fake)

package query_test

import (
	"context"
	"sort"
	"strings"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

const (
	sellerID    = "satici-1"
	otherSeller = "satici-2"
	unitKg      = "birim-kg"
)

// fakeItemRepo, kalem deposunun sahtesi.
//
// Süzgeçleri GERÇEKTEN uyguluyor: testler "süzgeç depoya doğru iletildi mi"
// yerine "sonuç doğru mu" sorusunu sorabilsin diye.
type fakeItemRepo struct {
	// groups, acilan ana kalemler: ad -> kimlik.
	groups map[string]string
	// groupsWithItems, GroupsWithItems sahtesinin donecegi liste.
	groupsWithItems []application.GroupWithItems

	items         map[string]*domain.Item
	balances      map[string]domain.Quantity
	attrs         map[string][]domain.Attribute
	withMovements map[string]bool

	// lastFilter, handler'ın depoya verdiği süzgeci saklıyor: sayfalama
	// sınırlarının uygulandığı testler buna bakıyor.
	lastFilter application.ItemFilter
}

func newFakeItemRepo(items ...*domain.Item) *fakeItemRepo {
	r := &fakeItemRepo{
		items:         map[string]*domain.Item{},
		balances:      map[string]domain.Quantity{},
		attrs:         map[string][]domain.Attribute{},
		withMovements: map[string]bool{},
	}
	for _, it := range items {
		r.items[it.ID] = it
	}
	return r
}

func (r *fakeItemRepo) Create(_ context.Context, _ *domain.Item, _ []domain.Attribute,
	_ *domain.StockMovement, _ *domain.StockDocument) error {
	return nil
}

func (r *fakeItemRepo) Update(_ context.Context, _ *domain.Item) error { return nil }

func (r *fakeItemRepo) Delete(_ context.Context, _, itemID string) error {
	delete(r.items, itemID)
	return nil
}

func (r *fakeItemRepo) FindByID(_ context.Context, sellerID, itemID string) (*domain.Item, error) {
	it, ok := r.items[itemID]
	if !ok || !it.OwnedBy(sellerID) {
		return nil, domain.ErrItemNotFound()
	}
	return it, nil
}

func (r *fakeItemRepo) FindByStockCode(_ context.Context, _, _ string) (*domain.Item, error) {
	return nil, nil
}

func (r *fakeItemRepo) List(_ context.Context, f application.ItemFilter) ([]application.ItemWithBalance, int, error) {
	r.lastFilter = f

	matched := []application.ItemWithBalance{}
	for _, it := range r.items {
		if !it.OwnedBy(f.SellerID) {
			continue
		}
		if f.Type != "" && it.Type != f.Type {
			continue
		}
		balance := r.balances[it.ID]
		if f.NegativeOnly && !domain.IsNegativeBalance(balance) {
			continue
		}
		if f.Search != "" && !contains(it.Name, f.Search) && !contains(it.StockCode, f.Search) &&
			!contains(it.Barcode, f.Search) {
			continue
		}
		matched = append(matched, application.ItemWithBalance{
			ID: it.ID, Name: it.Name, StockCode: it.StockCode,
			ItemType: string(it.Type), Balance: balance.String(),
			IsNegative: domain.IsNegativeBalance(balance),
		})
	}

	total := len(matched)
	// Sayfalama: toplam süzgeçten SONRA, kırpmadan ÖNCE hesaplanıyor.
	from := f.Offset
	if from > total {
		from = total
	}
	last := from + f.Limit
	if f.Limit <= 0 || last > total {
		last = total
	}
	return matched[from:last], total, nil
}

// RootNames, kok adlar: sahte depoda bilesen olan kalem yok, hepsi ana
// kalem sayiliyor.
func (r *fakeItemRepo) RootNames(_ context.Context, sellerID, search string, limit int) ([]string, int, error) {
	var names []string
	for _, it := range r.items {
		if !it.OwnedBy(sellerID) {
			continue
		}
		if search != "" && !strings.Contains(strings.ToLower(it.Name), strings.ToLower(search)) {
			continue
		}
		names = append(names, it.Name)
	}
	sort.Strings(names)
	total := len(names)
	if limit > 0 && len(names) > limit {
		names = names[:limit]
	}
	return names, total, nil
}

// groupsWithItems, GroupsWithItems'in donecegi veri.
// GroupsWithItems, sahte depoda tür süzgecini de uyguluyor.
//
// Süzgeç GERÇEKTEN uygulanıyor, yok sayılmıyor: gerçek depo "altında o
// türden en az bir kalem olan" kategorileri veriyor ve testin o kuralı
// sınaması gerekiyor.
func (r *fakeItemRepo) GroupsWithItems(_ context.Context, _, _ string,
	itemType domain.ItemType, _, _ int) (
	[]application.GroupWithItems, int, error) {

	if itemType == "" {
		return r.groupsWithItems, len(r.groupsWithItems), nil
	}
	out := []application.GroupWithItems{}
	for _, g := range r.groupsWithItems {
		for _, it := range g.Items {
			if it.ItemType == string(itemType) {
				out = append(out, g)
				break
			}
		}
	}
	return out, len(out), nil
}

// GroupFIFO, sahte depoda kategorinin kalemlerini VERİLDİĞİ SIRADA döner.
//
// Gerçek depo ilk giriş tarihine göre sıralıyor; testte sıra zaten elle
// kuruluyor ve sınanan şey dağıtım kuralı, sıralama sorgusu değil.
func (r *fakeItemRepo) GroupFIFO(_ context.Context, _ string,
	groupIDs []string) (map[string][]application.FormulaItem, error) {

	requested := map[string]bool{}
	for _, id := range groupIDs {
		requested[id] = true
	}
	out := map[string][]application.FormulaItem{}
	for _, g := range r.groupsWithItems {
		if !requested[g.ID] {
			continue
		}
		for _, k := range g.Items {
			k.GroupID = g.ID
			out[g.ID] = append(out[g.ID], k)
		}
	}
	return out, nil
}

// FormulaSources, sahte depoda kalemleri kimliğe ve kategoriye göre süzer.
//
// Gerçek depodaki tek sorgunun karşılığı: istenen kalemler VE istenen
// kategorilerin altındaki kalemler bir arada dönüyor.
func (r *fakeItemRepo) FormulaSources(_ context.Context, _ string,
	itemIDs, groupIDs []string) ([]application.FormulaItem, error) {

	requested := map[string]bool{}
	for _, id := range itemIDs {
		requested[id] = true
	}
	requestedGroup := map[string]bool{}
	for _, id := range groupIDs {
		requestedGroup[id] = true
	}

	out := []application.FormulaItem{}
	for _, g := range r.groupsWithItems {
		for _, k := range g.Items {
			if requested[k.ID] || requestedGroup[g.ID] {
				k.GroupID = g.ID
				out = append(out, k)
			}
		}
	}
	return out, nil
}

// GroupName, sahte depoda kimlik "grup-<ad>" seklinde.
func (r *fakeItemRepo) GroupName(_ context.Context, _, groupID string) (string, error) {
	return strings.TrimPrefix(groupID, "grup-"), nil
}

// FindOrCreateGroup, sahte depoda adi kimlik olarak kullaniyor.
func (r *fakeItemRepo) FindOrCreateGroup(_ context.Context, _, name, _ string) (string, error) {
	if strings.TrimSpace(name) == "" {
		return "", nil
	}
	if r.groups == nil {
		r.groups = map[string]string{}
	}
	r.groups[name] = "grup-" + name
	return r.groups[name], nil
}

func (r *fakeItemRepo) HasMovements(_ context.Context, _, itemID string) (bool, error) {
	return r.withMovements[itemID], nil
}

func (r *fakeItemRepo) SetAttributes(_ context.Context, _, itemID string, attrs []domain.Attribute) error {
	r.attrs[itemID] = attrs
	return nil
}

func (r *fakeItemRepo) Attributes(_ context.Context, _, itemID string) ([]domain.Attribute, error) {
	return r.attrs[itemID], nil
}

// fakeCompositionRepo, reçete deposunun sahtesi.
type fakeCompositionRepo struct {
	rows   map[string][]application.ComponentLineView
	totals map[string]application.ComponentTotals
}

func newFakeCompositionRepo() *fakeCompositionRepo {
	return &fakeCompositionRepo{rows: map[string][]application.ComponentLineView{},
		totals: map[string]application.ComponentTotals{}}
}

func (r *fakeCompositionRepo) SetLines(_ context.Context, _, _ string, _ []domain.ComponentLine) error {
	return nil
}

func (r *fakeCompositionRepo) Lines(_ context.Context, _, itemID string) ([]application.ComponentLineView, error) {
	return r.rows[itemID], nil
}

func (r *fakeCompositionRepo) HaveComponents(_ context.Context, _ string,
	itemIDs []string) (map[string]bool, error) {
	out := map[string]bool{}
	for _, id := range itemIDs {
		if len(r.rows[id]) > 0 {
			out[id] = true
		}
	}
	return out, nil
}

func (r *fakeCompositionRepo) Graph(_ context.Context, _ string) (domain.ComponentGraph, error) {
	return domain.ComponentGraph{}, nil
}

func (r *fakeCompositionRepo) ItemNames(_ context.Context, _ string, _ []string) (map[string]string, error) {
	return map[string]string{}, nil
}

func (r *fakeCompositionRepo) ParentNames(_ context.Context, _, _ string) ([]string, error) {
	return nil, nil
}

// fakeMovementRepo, hareket ve fiş deposunun sahtesi.
type fakeMovementRepo struct {
	balances  map[string]domain.Quantity
	documents map[string]*domain.StockDocument
	movements map[string][]application.MovementView

	// singleMovements, detay sorgusunun okudugu hareketler.
	singleMovements map[string]*domain.StockMovement
	// closedOnes, ters hareketle kapatilmis sayilan hareketler.
	closedOnes map[string]bool
	// lastPrices, kalem basina son girilen birim maliyet.
	lastPrices map[string]*domain.Money

	// correctedInbound, AdjustLastInbound ile eklenen fark.
	correctedInbound domain.Quantity

	lastFilter application.DocumentFilter

	// writeCount, deftere yazan çağrıların sayısı.
	//
	// SORGU handler'larının buna dokunmaması gerekiyor: detay penceresi
	// bileşen stoğunu GÖSTERİYOR, düşürmüyor. Sayaç bu kuralı testte
	// tutuyor.
	writeCount int
}

func newFakeMovementRepo() *fakeMovementRepo {
	return &fakeMovementRepo{
		balances:        map[string]domain.Quantity{},
		documents:       map[string]*domain.StockDocument{},
		movements:       map[string][]application.MovementView{},
		singleMovements: map[string]*domain.StockMovement{},
		closedOnes:      map[string]bool{},
		lastPrices:      map[string]*domain.Money{},
	}
}

func (r *fakeMovementRepo) CreateDocument(_ context.Context, _ *domain.StockDocument,
	_ []domain.StockMovement, _ []application.ProductionWrite,
	_ []application.ItemFieldRefresh) error {
	r.writeCount++
	return nil
}

func (r *fakeMovementRepo) CreateCorrection(_ context.Context,
	_, _ *domain.StockMovement, _ []application.ItemFieldRefresh) error {
	r.writeCount++
	return nil
}

func (r *fakeMovementRepo) LastUnitPrice(_ context.Context, _, itemID string) (*domain.Money, error) {
	return r.lastPrices[itemID], nil
}

func (r *fakeMovementRepo) FindDocument(_ context.Context, sellerID, docID string) (*domain.StockDocument, error) {
	d, ok := r.documents[docID]
	if !ok || !d.OwnedBy(sellerID) {
		return nil, domain.ErrItemNotFound()
	}
	return d, nil
}

func (r *fakeMovementRepo) ListDocuments(_ context.Context, f application.DocumentFilter) ([]application.DocumentSummary, int, error) {
	r.lastFilter = f
	out := []application.DocumentSummary{}
	for _, d := range r.documents {
		if !d.OwnedBy(f.SellerID) {
			continue
		}
		if f.Kind != "" && d.Kind != f.Kind {
			continue
		}
		if f.SupplierID != "" && d.SupplierID != f.SupplierID {
			continue
		}
		if f.WaybillNo != "" && d.WaybillNo != f.WaybillNo {
			continue
		}
		out = append(out, application.DocumentSummary{
			ID: d.ID, Kind: string(d.Kind), KindText: d.Kind.Turkish(),
			Date: d.Date, SupplierID: d.SupplierID, WaybillNo: d.WaybillNo,
			LineCount: len(d.Lines),
		})
	}
	return out, len(out), nil
}

func (r *fakeMovementRepo) FindMovement(_ context.Context, sellerID, movementID string) (*domain.StockMovement, error) {
	m, ok := r.singleMovements[movementID]
	if !ok || m.SellerID != sellerID {
		return nil, domain.ErrItemNotFound()
	}
	return m, nil
}

// FindOpenMovement, kapatilmis diye isaretlenmis hareketi reddediyor.
func (r *fakeMovementRepo) FindOpenMovement(ctx context.Context, sellerID, movementID string) (*domain.StockMovement, error) {
	m, err := r.FindMovement(ctx, sellerID, movementID)
	if err != nil {
		return nil, err
	}
	if r.closedOnes[movementID] {
		return nil, domain.ErrAlreadyReversed("hareket")
	}
	return m, nil
}

func (r *fakeMovementRepo) CreateMovement(_ context.Context, _ *domain.StockMovement) error {
	r.writeCount++
	return nil
}

func (r *fakeMovementRepo) ItemMovements(_ context.Context, _, itemID string,
	includeClosed bool, limit, offset int) ([]application.MovementView, int, error) {
	all := r.movements[itemID]
	if !includeClosed {
		living := []application.MovementView{}
		for _, m := range all {
			if m.Kind == "reversal" || m.Reversed {
				continue
			}
			living = append(living, m)
		}
		all = living
	}
	total := len(all)
	from := offset
	if from > total {
		from = total
	}
	last := from + limit
	if limit <= 0 || last > total {
		last = total
	}
	return all[from:last], total, nil
}

func (r *fakeMovementRepo) FindOpening(_ context.Context, _, _ string) (application.OpeningState, error) {
	return application.OpeningState{}, nil
}

func (r *fakeMovementRepo) UpdateOpening(_ context.Context, _, _ string, _ domain.Quantity, _ *domain.Money) error {
	r.writeCount++
	return nil
}

// DocumentMovements, fişin hareketlerini verir — kapanmışlar hariç.
func (r *fakeMovementRepo) DocumentMovements(_ context.Context,
	_, docID string) ([]domain.StockMovement, error) {
	out := []domain.StockMovement{}
	for _, m := range r.singleMovements {
		if m.DocumentID == docID && m.Kind != domain.KindReversal &&
			!r.closedOnes[m.ID] {
			out = append(out, *m)
		}
	}
	return out, nil
}

// AdjustLastInbound, son girişin miktarına fark ekler.
func (r *fakeMovementRepo) AdjustLastInbound(_ context.Context,
	_, itemID string, delta domain.Quantity) error {
	r.correctedInbound = delta
	r.balances[itemID] = r.balances[itemID].Add(delta)
	return nil
}

func (r *fakeMovementRepo) OnHand(_ context.Context, _ string, itemIDs []string) (map[string]domain.Quantity, error) {
	out := map[string]domain.Quantity{}
	for _, id := range itemIDs {
		out[id] = r.balances[id]
	}
	return out, nil
}

// fakeProductionRepo, üretim kaydı deposunun sahtesi.
type fakeProductionRepo struct {
	records map[string]*domain.ProductionRecord
	// frozenProducedNames, FrozenInOthers'in döneceği kalem adları.
	frozenProducedNames []string
}

// FrozenInOthers, kalemin başka kalemlerin geçmiş üretim kayıtlarında
// bileşen olarak donup donmadığını söyler.
func (r *fakeProductionRepo) FrozenInOthers(_ context.Context,
	_, _ string) ([]string, error) {
	return r.frozenProducedNames, nil
}

// RepresentativeUse, kalemin üretimlerde temsilen tükenen miktarı.
func (r *fakeProductionRepo) RepresentativeUse(_ context.Context,
	_, itemID string) ([]application.RepresentativeUseRow, domain.Quantity, error) {
	out := []application.RepresentativeUseRow{}
	var total domain.Quantity
	for _, k := range r.records {
		for _, c := range k.Components {
			if c.ComponentItemID != itemID {
				continue
			}
			mustQuantity := c.TotalQuantity
			if mustQuantity.IsNegative() {
				mustQuantity = mustQuantity.Negate()
			}
			total = total.Add(mustQuantity)
			out = append(out, application.RepresentativeUseRow{
				ProductionID: k.ID, ParentItemName: k.ItemID,
				Date: k.Date, Quantity: mustQuantity.String(),
				UnitName: c.UnitName,
			})
		}
	}
	return out, total, nil
}

func newFakeProductionRepo() *fakeProductionRepo {
	return &fakeProductionRepo{records: map[string]*domain.ProductionRecord{}}
}

func (r *fakeProductionRepo) FindByID(_ context.Context, sellerID, recordID string) (*domain.ProductionRecord, bool, error) {
	rec, ok := r.records[recordID]
	if !ok || !rec.OwnedBy(sellerID) {
		return nil, false, domain.ErrItemNotFound()
	}
	// Sahte depo iptal durumu tutmuyor: iptal fişe bakıyor ve fiş bu
	// pakette sınanıyor değil.
	return rec, false, nil
}

func (r *fakeProductionRepo) List(_ context.Context, sellerID, itemID string, limit, offset int) ([]application.ProductionSummary, int, error) {
	matched := []application.ProductionSummary{}
	for _, rec := range r.records {
		if !rec.OwnedBy(sellerID) {
			continue
		}
		if itemID != "" && rec.ItemID != itemID {
			continue
		}
		matched = append(matched, application.ProductionSummary{
			ID: rec.ID, ItemID: rec.ItemID,
			ProducedQuantity: rec.ProducedQuantity.String(),
			Date:             rec.Date, ComponentCount: len(rec.Components),
		})
	}
	total := len(matched)
	from := offset
	if from > total {
		from = total
	}
	last := from + limit
	if limit <= 0 || last > total {
		last = total
	}
	return matched[from:last], total, nil
}

// fakeUnitRepo, birim deposunun sahtesi.
type fakeUnitRepo struct {
	units map[string]*domain.UnitOfMeasure
}

func newFakeUnitRepo() *fakeUnitRepo {
	return &fakeUnitRepo{units: map[string]*domain.UnitOfMeasure{
		unitKg: {ID: unitKg, SellerID: sellerID, Name: "kg"},
	}}
}

func (r *fakeUnitRepo) Create(_ context.Context, _ *domain.UnitOfMeasure) error { return nil }

func (r *fakeUnitRepo) FindByName(_ context.Context, _, _ string) (*domain.UnitOfMeasure, error) {
	return nil, nil
}

func (r *fakeUnitRepo) Rename(_ context.Context, sellerID, unitID, name string) error {
	for _, u := range r.units {
		if u.SellerID == sellerID && u.ID == unitID {
			u.Name = name
			return nil
		}
	}
	return nil
}

func (r *fakeUnitRepo) List(_ context.Context, sellerID string) ([]*domain.UnitOfMeasure, error) {
	out := []*domain.UnitOfMeasure{}
	for _, u := range r.units {
		if u.SellerID == sellerID {
			out = append(out, u)
		}
	}
	return out, nil
}

func (r *fakeUnitRepo) Names(_ context.Context, _ string, ids []string) (map[string]string, error) {
	out := map[string]string{}
	for _, id := range ids {
		if u, ok := r.units[id]; ok {
			out[id] = u.Name
		}
	}
	return out, nil
}

// fakeBrandRepo, marka deposunun sahtesi.
type fakeBrandRepo struct {
	brands   map[string]application.NamedRecord
	sellerOf map[string]string
}

func newFakeBrandRepo() *fakeBrandRepo {
	return &fakeBrandRepo{
		brands:   map[string]application.NamedRecord{},
		sellerOf: map[string]string{},
	}
}

func (r *fakeBrandRepo) Create(_ context.Context, _, _, _ string) error { return nil }

func (r *fakeBrandRepo) FindByName(_ context.Context, _, _ string) (string, error) {
	return "", nil
}

func (r *fakeBrandRepo) FindNameByID(_ context.Context, sellerID, brandID string) (string, error) {
	if r.sellerOf[brandID] != sellerID {
		return "", nil
	}
	return r.brands[brandID].Name, nil
}

func (r *fakeBrandRepo) List(_ context.Context, sellerID string) ([]application.NamedRecord, error) {
	out := []application.NamedRecord{}
	for id, m := range r.brands {
		if r.sellerOf[id] == sellerID {
			out = append(out, m)
		}
	}
	return out, nil
}

// fakeSupplierDirectory, İş ortakları gateway'inin sahtesi.
type fakeSupplierDirectory struct {
	suppliers map[string]application.NamedRecord
}

func newFakeSupplierDirectory() *fakeSupplierDirectory {
	return &fakeSupplierDirectory{
		suppliers: map[string]application.NamedRecord{
			"tedarikci-1": {ID: "tedarikci-1", Name: "Plastik A.Ş."},
		},
	}
}

// List, firma çapındaki tedarikçileri döndürür; satıcıya göre süzmüyor.
func (r *fakeSupplierDirectory) List(_ context.Context) ([]application.NamedRecord, error) {
	out := []application.NamedRecord{}
	for _, t := range r.suppliers {
		out = append(out, t)
	}
	return out, nil
}

func (r *fakeSupplierDirectory) Create(_ context.Context, name string) (application.NamedRecord, error) {
	rec := application.NamedRecord{ID: "tedarikci-yeni", Name: name}
	r.suppliers[rec.ID] = rec
	return rec, nil
}

func (r *fakeSupplierDirectory) Names(_ context.Context, ids []string) (map[string]string, error) {
	out := map[string]string{}
	for _, id := range ids {
		if t, ok := r.suppliers[id]; ok {
			out[id] = t.Name
		}
	}
	return out, nil
}

// contains, büyük küçük harf ayırmadan alt dizge arar.
func contains(s, substring string) bool {
	if substring == "" {
		return true
	}
	s, substring = toLower(s), toLower(substring)
	for i := 0; i+len(substring) <= len(s); i++ {
		if s[i:i+len(substring)] == substring {
			return true
		}
	}
	return false
}

func toLower(s string) string {
	out := []byte(s)
	for i := range out {
		if out[i] >= 'A' && out[i] <= 'Z' {
			out[i] += 'a' - 'A'
		}
	}
	return string(out)
}

// fakeSellerDirectory, satıcı hesabı gateway'inin sahtesi.
type fakeSellerDirectory struct {
	records []application.NamedRecord
}

func (r fakeSellerDirectory) List(context.Context) ([]application.NamedRecord, error) {
	return r.records, nil
}

// NextAutoStockCodeSeq, sorgu tarafında kullanılmıyor; arayüzü karşılamak
// için var.
func (r *fakeItemRepo) NextAutoStockCodeSeq(_ context.Context, _ string) (int64, error) {
	return 1, nil
}

// Totals, içerik toplamları. Sorgu testleri toplamı depodan hazır alıyor:
// hesap gerçek deponun SQL'inde ve burada taklit edilmesi yanıltıcı olurdu.
func (r *fakeCompositionRepo) Totals(_ context.Context, _, itemID string) (
	application.ComponentTotals, error,
) {
	return r.totals[itemID], nil
}

// ── Ana kalem yönetimi ────────────────────────────────────────────────────
//
// Sahte depo bu dört metodu taşımak zorunda: port'ta tanımlılar. Gövdeleri
// en basit hâlinde — bu dosyadaki testler ana kalem düzeltmeyi sınamıyor,
// onların gerçek veritabanı testi var.

func (r *fakeItemRepo) RenameGroup(_ context.Context, _, _, _ string) error {
	return nil
}

func (r *fakeItemRepo) SetGroupItemType(_ context.Context, _, _, _ string) (int, error) {
	return 0, nil
}

func (r *fakeItemRepo) DeleteGroup(_ context.Context, _, _ string) (int, error) {
	return 0, nil
}

func (r *fakeItemRepo) GroupDetail(_ context.Context, _, groupID string) (
	*application.GroupWithItems, error,
) {
	for i := range r.groupsWithItems {
		if r.groupsWithItems[i].ID == groupID {
			return &r.groupsWithItems[i], nil
		}
	}
	return nil, domain.ErrItemNotFound()
}

func (r *fakeMovementRepo) SupplyReport(_ context.Context,
	_ application.ReportFilter) ([]application.SupplyReportRow, int,
	application.ReportTotals, error) {
	return nil, 0, application.ReportTotals{}, nil
}

func (r *fakeProductionRepo) ProductionReport(_ context.Context,
	_ application.ReportFilter) ([]application.ProductionReportRow, int,
	application.ReportTotals, error) {
	return nil, 0, application.ReportTotals{}, nil
}

func (r *fakeProductionRepo) UpdateProductionCost(_ context.Context,
	_, _ string, _ *domain.Money, _ string) error {
	return nil
}

// ── Ürün ve ürün kategorisi depoları (ADR-0043) ───────────────────────────

// fakeProductRepo, ürün deposunun sahtesi.
//
// satirlar ELLE kuruluyor: sınanan şey stok hesabı ve alan çevirisi,
// süzgeç sorgusu değil.
type fakeProductRepo struct {
	rows     []application.ProductRow
	products map[string]*domain.Product

	// categoryCounts, akıllı mod kategorisine bağlı ürün sayıları.
	categoryCounts map[string]int
}

func (r *fakeProductRepo) Create(_ context.Context, _ *domain.Product) error {
	return nil
}

func (r *fakeProductRepo) Update(_ context.Context, _ *domain.Product) error {
	return nil
}

func (r *fakeProductRepo) FindByID(_ context.Context, _, productID string) (
	*domain.Product, error) {
	p := r.products[productID]
	if p == nil {
		return nil, domain.ErrItemNotFound()
	}
	return p, nil
}

func (r *fakeProductRepo) List(_ context.Context, _ application.ProductFilter) (
	[]application.ProductRow, int, error) {
	return r.rows, len(r.rows), nil
}

func (r *fakeProductRepo) Delete(_ context.Context, _, _ string) error {
	return nil
}

func (r *fakeProductRepo) BoundProductNames(_ context.Context, _, _ string) (
	[]string, error) {
	return nil, nil
}

// fakeProductCategoryRepo, kategori deposunun sahtesi.
type fakeProductCategoryRepo struct {
	rows       []application.ProductCategoryRow
	categories map[string]*domain.ProductCategory
}

func (r *fakeProductCategoryRepo) Create(_ context.Context,
	_ *domain.ProductCategory) error {
	return nil
}

func (r *fakeProductCategoryRepo) Update(_ context.Context,
	_ *domain.ProductCategory) error {
	return nil
}

func (r *fakeProductCategoryRepo) FindByID(_ context.Context,
	_, categoryID string) (*domain.ProductCategory, error) {
	c := r.categories[categoryID]
	if c == nil {
		return nil, domain.ErrItemNotFound()
	}
	return c, nil
}

func (r *fakeProductCategoryRepo) List(_ context.Context, _ string) (
	[]application.ProductCategoryRow, error) {
	return r.rows, nil
}

func (r *fakeProductCategoryRepo) Descendants(_ context.Context, _, _ string) (
	[]string, error) {
	return nil, nil
}

func (r *fakeProductCategoryRepo) Delete(_ context.Context, _, _ string) (int, error) {
	return 0, nil
}

// CountBySourceCategory, akıllı mod kategorisine bağlı ürün sayıları.
//
// YALNIZ İSTENEN KİMLİKLER dönüyor: gerçek depo da sorguyu o listeyle
// sınırlıyor ve taklidin daha cömert olması testi yanıltırdı.
func (r *fakeProductRepo) RecordUploadedImage(_ context.Context,
	_ application.UploadedImage) error {
	return nil
}

func (r *fakeProductRepo) FindUploadedImage(_ context.Context,
	_, _ string) (*application.UploadedImage, error) {
	return nil, domain.ErrProductImageUnknown()
}

func (r *fakeProductRepo) SetImagePublicURL(_ context.Context,
	_, _, _, _ string) error {
	return nil
}

func (r *fakeProductRepo) PublicURLInUse(_ context.Context,
	_, _ string) (bool, error) {
	return false, nil
}

func (r *fakeProductRepo) CountBySourceCategory(_ context.Context,
	_, _ string, externalIDs []string) (map[string]int, error) {
	out := map[string]int{}
	for _, k := range externalIDs {
		if quantity, found := r.categoryCounts[k]; found {
			out[k] = quantity
		}
	}
	return out, nil
}

// VariantsByCodes, kod aramasının taklidi.
//
// BOŞ DÖNÜYOR: bu paketteki testler aday eşleşmeye bakmıyor. Aday
// eşleşmenin kendi testleri Listeleme'nin tarafında
// (change 20 · 11.3).
func (r *fakeProductRepo) VariantsByCodes(_ context.Context,
	_ string, _ []string) ([]application.VariantCodeMatch, error) {
	return []application.VariantCodeMatch{}, nil
}

// SummariesByIDs, ürün özetinin taklidi.
//
// BOŞ DÖNÜYOR: bu paketteki testler ilan listesinin "bağlı ana ürün"
// sütununa bakmıyor. O sütunun kendi testleri Listeleme'nin
// tarafında.
func (r *fakeProductRepo) SummariesByIDs(_ context.Context,
	_ string, _ []string) ([]application.ProductSummary, error) {
	return []application.ProductSummary{}, nil
}

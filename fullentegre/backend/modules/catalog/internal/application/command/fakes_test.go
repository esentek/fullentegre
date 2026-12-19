// ROL:     INBOUND PORT
//          Command testlerinin sahte depoları. Veritabanı kullanmıyor;
//          amaç handler mantığını tek başına sınamak.
// KALIP:   Test Double (Fake)

package command_test

import (
	"context"
	"strconv"
	"strings"
	"time"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

const (
	sellerID    = "satici-1"
	otherSeller = "satici-2"
	unitKg      = "birim-kg"
	unitPiece   = "birim-adet"
)

// sayaçID, sırayla kimlik üretir; testler kimliği önceden bilsin diye.
type counterIDGenerator struct{ n int }

func (s *counterIDGenerator) NewID() string {
	s.n++
	return "id-" + strconv.Itoa(s.n)
}

// fakeItemRepo, kalem deposunun sahtesi.
type fakeItemRepo struct {
	// groups, acilan ana kalemler: ad -> kimlik.
	groups map[string]string
	// groupsWithItems, GroupsWithItems sahtesinin donecegi liste.
	groupsWithItems []application.GroupWithItems
	items           map[string]*domain.Item
	attrs           map[string][]domain.Attribute
	// itemsWithMovements, HasMovements'ın true döneceği kalemler.
	itemsWithMovements map[string]bool

	openingWritten    *domain.StockMovement
	openingDocument   *domain.StockDocument
	writtenAttributes []domain.Attribute
	updatedItem       *domain.Item
	deletedItem       string

	// clashingCode, Create'in BİR KEZ stok kodu çakışması döneceği kod.
	// Gerçekte bu yarışı veritabanı indeksi yakalıyor; sahtede elle
	// kuruluyor ki handler'ın yeniden deneme davranışı sınanabilsin.
	clashingCode string
}

func newFakeItemRepo(items ...*domain.Item) *fakeItemRepo {
	r := &fakeItemRepo{
		items:              map[string]*domain.Item{},
		attrs:              map[string][]domain.Attribute{},
		itemsWithMovements: map[string]bool{},
	}
	for _, it := range items {
		r.items[it.ID] = it
	}
	return r
}

func (r *fakeItemRepo) Create(_ context.Context, item *domain.Item,
	attrs []domain.Attribute, opening *domain.StockMovement,
	openingDoc *domain.StockDocument) error {
	if r.clashingCode != "" && domain.SameName(r.clashingCode, item.StockCode) {
		r.clashingCode = ""
		return domain.ErrStockCodeInUse(item.StockCode, "başka kalem")
	}
	r.items[item.ID] = item
	r.attrs[item.ID] = attrs
	r.openingWritten = opening
	r.openingDocument = openingDoc
	return nil
}

func (r *fakeItemRepo) Update(_ context.Context, item *domain.Item) error {
	r.items[item.ID] = item
	r.updatedItem = item
	return nil
}

// Delete, kayıt sahipliğini sahte depoda da zorluyor.
func (r *fakeItemRepo) Delete(_ context.Context, sellerID, itemID string) error {
	it, ok := r.items[itemID]
	if !ok || !it.OwnedBy(sellerID) {
		return domain.ErrItemNotFound()
	}
	delete(r.items, itemID)
	delete(r.attrs, itemID)
	r.deletedItem = itemID
	return nil
}

// FindByID, kayıt sahipliğini sahte depoda da zorluyor: testler bu kuralı
// handler seviyesinde sınayabilsin diye.
func (r *fakeItemRepo) FindByID(_ context.Context, sellerID, itemID string) (*domain.Item, error) {
	it, ok := r.items[itemID]
	if !ok || !it.OwnedBy(sellerID) {
		return nil, domain.ErrItemNotFound()
	}
	return it, nil
}

func (r *fakeItemRepo) FindByStockCode(_ context.Context, sellerID, stockCode string) (*domain.Item, error) {
	for _, it := range r.items {
		if it.OwnedBy(sellerID) && domain.SameName(it.StockCode, stockCode) {
			return it, nil
		}
	}
	return nil, nil
}

// NextAutoStockCodeSeq, var olan üretilmiş kodların en büyüğünün bir
// fazlasını veriyor; gerçek deponun kuralını birebir izliyor.
func (r *fakeItemRepo) NextAutoStockCodeSeq(_ context.Context, sellerID string) (int64, error) {
	var largest int64
	for _, it := range r.items {
		if !it.OwnedBy(sellerID) {
			continue
		}
		if sequence, ok := domain.ParseAutoStockCode(it.StockCode); ok && sequence > largest {
			largest = sequence
		}
	}
	return largest + 1, nil
}

func (r *fakeItemRepo) List(_ context.Context, _ application.ItemFilter) ([]application.ItemWithBalance, int, error) {
	return nil, 0, nil
}

func (r *fakeItemRepo) RootNames(_ context.Context, _, _ string, _ int) ([]string, int, error) {
	return nil, 0, nil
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
	return r.itemsWithMovements[itemID], nil
}

func (r *fakeItemRepo) SetAttributes(_ context.Context, _, itemID string, attrs []domain.Attribute) error {
	r.attrs[itemID] = attrs
	r.writtenAttributes = attrs
	return nil
}

func (r *fakeItemRepo) Attributes(_ context.Context, _, itemID string) ([]domain.Attribute, error) {
	return r.attrs[itemID], nil
}

// fakeCompositionRepo, reçete deposunun sahtesi.
type fakeCompositionRepo struct {
	graph domain.ComponentGraph
	rows  map[string][]application.ComponentLineView
	names map[string]string

	writtenRows []domain.ComponentLine

	// parentNames, ParentNames'in döneceği adlar: bileşen kimliği -> onu
	// kullanan kalemlerin adları.
	parentNames map[string][]string
}

func newFakeCompositionRepo() *fakeCompositionRepo {
	return &fakeCompositionRepo{
		graph:       domain.ComponentGraph{},
		rows:        map[string][]application.ComponentLineView{},
		names:       map[string]string{},
		parentNames: map[string][]string{},
	}
}

func (r *fakeCompositionRepo) SetLines(_ context.Context, _, itemID string, lines []domain.ComponentLine) error {
	r.writtenRows = lines
	ids := make([]string, 0, len(lines))
	view := make([]application.ComponentLineView, 0, len(lines))
	for _, l := range lines {
		ids = append(ids, l.ComponentItemID)
		view = append(view, application.ComponentLineView{
			ComponentItemID: l.ComponentItemID,
			ComponentName:   r.names[l.ComponentItemID],
			Quantity:        l.Quantity.String(),
			Note:            l.Note,
		})
	}
	r.graph[itemID] = ids
	r.rows[itemID] = view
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
	copy := domain.ComponentGraph{}
	for k, v := range r.graph {
		copy[k] = append([]string(nil), v...)
	}
	return copy, nil
}

func (r *fakeCompositionRepo) ItemNames(_ context.Context, _ string, ids []string) (map[string]string, error) {
	out := map[string]string{}
	for _, id := range ids {
		if name, ok := r.names[id]; ok {
			out[id] = name
		}
	}
	return out, nil
}

func (r *fakeCompositionRepo) ParentNames(_ context.Context, _, componentID string) ([]string, error) {
	return r.parentNames[componentID], nil
}

// fakeMovementRepo, hareket ve fiş deposunun sahtesi.
type fakeMovementRepo struct {
	balances  map[string]domain.Quantity
	documents map[string]*domain.StockDocument
	movements map[string]*domain.StockMovement

	records map[string]*domain.ProductionRecord

	writtenDocument    *domain.StockDocument
	writtenMovements   []domain.StockMovement
	writtenProductions []application.ProductionWrite
	writtenSingle      *domain.StockMovement
	// correctedInbound, AdjustLastInbound ile eklenen fark.
	correctedInbound domain.Quantity

	writtenReversal   *domain.StockMovement
	writtenCorrection *domain.StockMovement
	writtenRefresh    []application.ItemFieldRefresh
	// writeError doluysa CreateDocument hata döndürüyor: "bir satır
	// hatalıysa hiçbiri yazılmaz" senaryosu için.
	writeError error

	// openingState, FindOpening'in döneceği durum.
	openingState application.OpeningState
	// correctedOpening, UpdateOpening çağrıldıysa yazılan değerler.
	correctedOpening  string
	correctedQuantity domain.Quantity
	correctedPrice    *domain.Money
}

func newFakeMovementRepo() *fakeMovementRepo {
	return &fakeMovementRepo{
		balances:  map[string]domain.Quantity{},
		documents: map[string]*domain.StockDocument{},
		movements: map[string]*domain.StockMovement{},
		records:   map[string]*domain.ProductionRecord{},
	}
}

func (r *fakeMovementRepo) CreateDocument(_ context.Context, doc *domain.StockDocument,
	movements []domain.StockMovement, productions []application.ProductionWrite,
	refresh []application.ItemFieldRefresh) error {
	if r.writeError != nil {
		return r.writeError
	}
	r.documents[doc.ID] = doc
	r.writtenDocument = doc
	r.writtenMovements = movements
	r.writtenProductions = productions
	r.writtenRefresh = refresh
	// Hareketler fişin altına da yazılıyor: ters fiş onları tek tek
	// kapatmak için okuyor.
	for _, m := range movements {
		r.balances[m.ItemID] = r.balances[m.ItemID].Add(m.Quantity)
		copy := m
		r.movements[m.ID] = &copy
	}
	for _, p := range productions {
		r.records[p.Record.ID] = p.Record
		for _, m := range p.Movements {
			r.balances[m.ItemID] = r.balances[m.ItemID].Add(m.Quantity)
			copy := m
			r.movements[m.ID] = &copy
		}
	}
	return nil
}

func (r *fakeMovementRepo) FindDocument(_ context.Context, sellerID, docID string) (*domain.StockDocument, error) {
	d, ok := r.documents[docID]
	if !ok || !d.OwnedBy(sellerID) {
		return nil, domain.ErrItemNotFound()
	}
	return d, nil
}

func (r *fakeMovementRepo) ListDocuments(_ context.Context, _ application.DocumentFilter) ([]application.DocumentSummary, int, error) {
	return nil, 0, nil
}

func (r *fakeMovementRepo) FindMovement(_ context.Context, sellerID, movementID string) (*domain.StockMovement, error) {
	m, ok := r.movements[movementID]
	if !ok || m.SellerID != sellerID {
		return nil, domain.ErrItemNotFound()
	}
	return m, nil
}

func (r *fakeMovementRepo) CreateMovement(_ context.Context, m *domain.StockMovement) error {
	r.movements[m.ID] = m
	r.writtenSingle = m
	r.balances[m.ItemID] = r.balances[m.ItemID].Add(m.Quantity)
	return nil
}

func (r *fakeMovementRepo) ItemMovements(_ context.Context, _, _ string,
	_ bool, _, _ int) ([]application.MovementView, int, error) {
	return nil, 0, nil
}

// FindOpenMovement, kapanmış hareketi reddediyor: kapatan satır var mı diye
// defterdeki bütün hareketlere bakıyor.
func (r *fakeMovementRepo) FindOpenMovement(ctx context.Context, sellerID, movementID string) (*domain.StockMovement, error) {
	m, err := r.FindMovement(ctx, sellerID, movementID)
	if err != nil {
		return nil, err
	}
	for _, h := range r.movements {
		if h.ReversesMovementID == m.ID {
			return nil, domain.ErrAlreadyReversed("hareket")
		}
	}
	return m, nil
}

// CreateCorrection, ters hareketi ve yeni doğrusunu birlikte yazıyor.
//
// writeError KURULUYSA HİÇBİRİ yazılmıyor: gerçek depo ikisini tek
// işlemde yazıyor ve sahtesi de ara durum bırakmamak zorunda, yoksa test
// gerçeği doğrulamıyor.
func (r *fakeMovementRepo) CreateCorrection(_ context.Context,
	reversal, corrected *domain.StockMovement,
	refresh []application.ItemFieldRefresh) error {
	if r.writeError != nil {
		return r.writeError
	}
	for _, m := range []*domain.StockMovement{reversal, corrected} {
		r.movements[m.ID] = m
		r.balances[m.ItemID] = r.balances[m.ItemID].Add(m.Quantity)
	}
	r.writtenReversal = reversal
	r.writtenCorrection = corrected
	r.writtenRefresh = refresh
	return nil
}

// LastUnitPrice, defterdeki son fiyatlı hareketin fiyatını veriyor.
func (r *fakeMovementRepo) LastUnitPrice(_ context.Context, _, itemID string) (*domain.Money, error) {
	var last *domain.Money
	for _, m := range r.movements {
		if m.ItemID == itemID && m.UnitPrice != nil {
			last = m.UnitPrice
		}
	}
	return last, nil
}

// DocumentMovements, fişin hareketlerini verir — kapanmışlar hariç.
func (r *fakeMovementRepo) DocumentMovements(_ context.Context,
	_, docID string) ([]domain.StockMovement, error) {
	out := []domain.StockMovement{}
	for _, m := range r.movements {
		if m.DocumentID == docID && m.Kind != domain.KindReversal {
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

// fakeUnitRepo, birim deposunun sahtesi.
type fakeUnitRepo struct {
	units   map[string]*domain.UnitOfMeasure
	written *domain.UnitOfMeasure
}

func newFakeUnitRepo() *fakeUnitRepo {
	return &fakeUnitRepo{units: map[string]*domain.UnitOfMeasure{
		unitKg:    {ID: unitKg, SellerID: sellerID, Name: "kg"},
		unitPiece: {ID: unitPiece, SellerID: sellerID, Name: "adet"},
	}}
}

func (r *fakeUnitRepo) Create(_ context.Context, u *domain.UnitOfMeasure) error {
	r.units[u.ID] = u
	r.written = u
	return nil
}

func (r *fakeUnitRepo) FindByName(_ context.Context, sellerID, name string) (*domain.UnitOfMeasure, error) {
	for _, u := range r.units {
		if u.SellerID == sellerID && domain.SameName(u.Name, name) {
			return u, nil
		}
	}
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
	brands   map[string]string // id -> ad
	sellerOf map[string]string // id -> satici
	written  string
}

func newFakeBrandRepo() *fakeBrandRepo {
	return &fakeBrandRepo{brands: map[string]string{}, sellerOf: map[string]string{}}
}

func (r *fakeBrandRepo) Create(_ context.Context, sellerID, id, name string) error {
	r.brands[id] = name
	r.sellerOf[id] = sellerID
	r.written = id
	return nil
}

func (r *fakeBrandRepo) FindByName(_ context.Context, sellerID, name string) (string, error) {
	for id, existing := range r.brands {
		if r.sellerOf[id] == sellerID && strings.EqualFold(existing, name) {
			return id, nil
		}
	}
	return "", nil
}

func (r *fakeBrandRepo) FindNameByID(_ context.Context, sellerID, brandID string) (string, error) {
	if r.sellerOf[brandID] != sellerID {
		return "", nil
	}
	return r.brands[brandID], nil
}

func (r *fakeBrandRepo) List(_ context.Context, sellerID string) ([]application.NamedRecord, error) {
	out := []application.NamedRecord{}
	for id, name := range r.brands {
		if r.sellerOf[id] == sellerID {
			out = append(out, application.NamedRecord{ID: id, Name: name})
		}
	}
	return out, nil
}

// Totals, içerik toplamları. Komut tarafında kullanılmıyor; arayüzü
// karşılamak için var.
func (r *fakeCompositionRepo) Totals(_ context.Context, _, _ string) (
	application.ComponentTotals, error,
) {
	return application.ComponentTotals{}, nil
}

func (r *fakeMovementRepo) FindOpening(_ context.Context, _, _ string) (
	application.OpeningState, error,
) {
	return r.openingState, nil
}

func (r *fakeMovementRepo) UpdateOpening(_ context.Context, _, movementID string,
	qty domain.Quantity, price *domain.Money) error {

	r.correctedOpening = movementID
	r.correctedQuantity = qty
	r.correctedPrice = price
	return nil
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

// ── Üretim deposu ─────────────────────────────────────────────────────────

// fakeProductionRepo, silme engelini sınamak için var.
//
// Silme komutu üretim deposuna TEK soru soruyor: "bu kalem başka bir
// kalemin geçmiş üretim kaydında donmuş mu". Geri kalan metotlar
// arayüzü karşılamak için duruyor ve çağrılmıyor.
type fakeProductionRepo struct {
	frozenProducedNames []string
}

func (r *fakeProductionRepo) FrozenInOthers(_ context.Context,
	_, _ string) ([]string, error) {
	return r.frozenProducedNames, nil
}

func (r *fakeProductionRepo) FindByID(_ context.Context, _, _ string) (
	*domain.ProductionRecord, bool, error) {
	return nil, false, nil
}

func (r *fakeProductionRepo) List(_ context.Context, _, _ string, _, _ int) (
	[]application.ProductionSummary, int, error) {
	return nil, 0, nil
}

func (r *fakeProductionRepo) RepresentativeUse(_ context.Context, _, _ string) (
	[]application.RepresentativeUseRow, domain.Quantity, error) {
	return nil, domain.Quantity(0), nil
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

// ── Ürün deposu ───────────────────────────────────────────────────────────

// fakeProductRepo, kalem silme engelini sınamak için var.
//
// Silme komutu ürün deposuna TEK soru soruyor: "bu kaleme bağlı ürün var
// mı". Geri kalan metotlar arayüzü karşılamak için duruyor ve
// çağrılmıyor.
type fakeProductRepo struct {
	// boundProducts, kalem kimliğine göre o kaleme bağlı ürün adları.
	boundProducts map[string][]string

	// records, Create ve Update ile yazılan ürünler.
	//
	// Son yazılanı okuyabilmek için duruyor: kategori alanlarının
	// gerçekten yazılıp yazılmadığı ancak böyle görülüyor.
	records []domain.Product

	// uploads, yükleme ucunun kaydettiği görseller (kimliğe göre).
	uploads map[string]application.UploadedImage

	// inUse, başka bir üründe hâlâ kullanılan herkese açık adresler.
	inUse map[string]bool

	// publicUpdates, SetImagePublicURL ile yenilenen adresler.
	publicUpdates map[string]string
}

func (r *fakeProductRepo) RecordUploadedImage(_ context.Context,
	img application.UploadedImage) error {
	if r.uploads == nil {
		r.uploads = map[string]application.UploadedImage{}
	}
	r.uploads[img.ImageID] = img
	return nil
}

func (r *fakeProductRepo) FindUploadedImage(_ context.Context,
	sellerID, imageID string) (*application.UploadedImage, error) {
	img, ok := r.uploads[imageID]
	if !ok || img.SellerID != sellerID {
		return nil, domain.ErrProductImageUnknown()
	}
	return &img, nil
}

func (r *fakeProductRepo) SetImagePublicURL(_ context.Context,
	_, productImageID, url, _ string) error {
	if r.publicUpdates == nil {
		r.publicUpdates = map[string]string{}
	}
	r.publicUpdates[productImageID] = url
	return nil
}

func (r *fakeProductRepo) PublicURLInUse(_ context.Context,
	_, url string) (bool, error) {
	return r.inUse[url], nil
}

// lastSaved, depoya en son yazılan ürünü verir.
func (r *fakeProductRepo) lastSaved() domain.Product {
	if len(r.records) == 0 {
		return domain.Product{}
	}
	return r.records[len(r.records)-1]
}

func (r *fakeProductRepo) BoundProductNames(_ context.Context,
	_, itemID string) ([]string, error) {
	return r.boundProducts[itemID], nil
}

func (r *fakeProductRepo) Create(_ context.Context, p *domain.Product) error {
	r.records = append(r.records, *p)
	return nil
}

func (r *fakeProductRepo) Update(_ context.Context, p *domain.Product) error {
	r.records = append(r.records, *p)
	return nil
}

// FindByID, daha önce yazılmış ürünü verir.
//
// Güncelleme testleri bunu kullanıyor: handler önce ürünü okuyup sonra
// alanlarını değiştiriyor ve aktif olmayan modun kategorisini okuduğu
// gibi geri yazıyor.
func (r *fakeProductRepo) FindByID(_ context.Context, sellerID, productID string) (
	*domain.Product, error) {
	for i := len(r.records) - 1; i >= 0; i-- {
		p := r.records[i]
		if p.ID == productID && p.SellerID == sellerID {
			copy := p
			return &copy, nil
		}
	}
	return nil, domain.ErrItemNotFound()
}

func (r *fakeProductRepo) List(_ context.Context, _ application.ProductFilter) (
	[]application.ProductRow, int, error) {
	return nil, 0, nil
}

func (r *fakeProductRepo) Delete(_ context.Context, _, _ string) error {
	return nil
}

// ── Ürün kategorisi deposu ────────────────────────────────────────────────

// fakeProductCategoryRepo, kategori deposunun sahtesi.
//
// subtree ELLE kuruluyor: döngü denetimi alt ağacı depodan okuyor ve
// testin o yolu sınaması gerekiyor.
type fakeProductCategoryRepo struct {
	categories               map[string]*domain.ProductCategory
	subtree                  map[string][]string
	uncategorizedAfterDelete int
}

func (r *fakeProductCategoryRepo) Create(_ context.Context,
	c *domain.ProductCategory) error {
	if r.categories == nil {
		r.categories = map[string]*domain.ProductCategory{}
	}
	r.categories[c.ID] = c
	return nil
}

func (r *fakeProductCategoryRepo) Update(_ context.Context,
	c *domain.ProductCategory) error {
	r.categories[c.ID] = c
	return nil
}

func (r *fakeProductCategoryRepo) FindByID(_ context.Context,
	sellerID, categoryID string) (*domain.ProductCategory, error) {
	c := r.categories[categoryID]
	if c == nil || c.SellerID != sellerID {
		return nil, domain.ErrItemNotFound()
	}
	return c, nil
}

func (r *fakeProductCategoryRepo) List(_ context.Context, sellerID string) (
	[]application.ProductCategoryRow, error) {
	out := []application.ProductCategoryRow{}
	for _, c := range r.categories {
		if c.SellerID != sellerID {
			continue
		}
		out = append(out, application.ProductCategoryRow{
			ID: c.ID, Name: c.Name, ParentID: c.ParentID,
		})
	}
	return out, nil
}

func (r *fakeProductCategoryRepo) Descendants(_ context.Context,
	_, categoryID string) ([]string, error) {
	return r.subtree[categoryID], nil
}

func (r *fakeProductCategoryRepo) Delete(_ context.Context,
	_, categoryID string) (int, error) {
	delete(r.categories, categoryID)
	return r.uncategorizedAfterDelete, nil
}

// CountBySourceCategory, akıllı mod kategorisine bağlı ürün sayıları.
//
// Taklit depoda akıllı kategori bağı tutulmuyor: bu testler sistem
// modunu sınıyor ve orada akıllı alan hiç dolmuyor.
func (r *fakeProductRepo) CountBySourceCategory(_ context.Context,
	_, _ string, _ []string) (map[string]int, error) {
	return map[string]int{}, nil
}

// fakeCategorySettingsRepo, kategori kaynağı ayarının taklidi.
//
// VARSAYILAN SİSTEM MODU: var olan ürün testleri sistem kategorisini
// sınıyor ve mod değişmedikçe davranışları aynı kalmalı.
type fakeCategorySettingsRepo struct {
	mode    domain.CategorySourceMode
	seen    int64
	opening time.Time
}

func (s *fakeCategorySettingsRepo) Mode(context.Context, string) (
	domain.CategorySourceMode, error) {
	if s.mode == "" {
		return domain.DefaultCategorySourceMode, nil
	}
	return s.mode, nil
}

func (s *fakeCategorySettingsRepo) SetMode(_ context.Context, _ string,
	m domain.CategorySourceMode) error {
	s.mode = m
	return nil
}

func (s *fakeCategorySettingsRepo) SeenSequence(context.Context, string) (int64, error) {
	return s.seen, nil
}

func (s *fakeCategorySettingsRepo) MarkSeen(_ context.Context, _ string,
	sequence int64) error {
	// GERİYE GİTMİYOR: gerçek depodaki GREATEST kuralının aynısı.
	if sequence > s.seen {
		s.seen = sequence
	}
	return nil
}

func (s *fakeCategorySettingsRepo) CreatedAt(context.Context, string) (time.Time, error) {
	return s.opening, nil
}

// add, taklit kategori deposuna hazır bir kategori koyar.
func (r *fakeProductCategoryRepo) add(sellerID, id, name string) {
	if r.categories == nil {
		r.categories = map[string]*domain.ProductCategory{}
	}
	r.categories[id] = &domain.ProductCategory{
		ID: id, SellerID: sellerID, Name: name,
	}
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

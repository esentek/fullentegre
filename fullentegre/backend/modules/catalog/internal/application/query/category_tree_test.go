// ROL:     INBOUND PORT
//          Kategori ağacı ve değişiklik şeridi sorgularının testi
//          (ADR-0044).
// KALIP:   -

package query_test

import (
	"context"
	"testing"
	"time"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/application/query"
	"fullentegre/modules/catalog/internal/domain"
)

// ── Taklitler ─────────────────────────────────────────────────────────────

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

func (s *fakeCategorySettingsRepo) MarkSeen(_ context.Context, _ string, sequence int64) error {
	if sequence > s.seen {
		s.seen = sequence
	}
	return nil
}

func (s *fakeCategorySettingsRepo) CreatedAt(context.Context, string) (time.Time, error) {
	return s.opening, nil
}

// fakeSourceCategoryRepo, application.SourceCategoryRepository port'unu
// karşılar.
type fakeSourceCategoryRepo struct {
	tree []domain.SourceCategory

	// hata doluysa okuma çağrıları onu döndürüyor: kaynağın kapalı
	// hâlini taklit ediyor.
	failure error

	// eksikHedefler, ağaçtan SİLİNMİŞ sayılan kimlikler. Kırık eşleşme
	// testleri hedefi böyle kaldırıyor (ADR-0047 §4).
	eksikHedefler map[string]bool
}

func (s *fakeSourceCategoryRepo) Roots(_ context.Context, m string) (
	[]domain.SourceCategory, error) {
	return s.level(m, ""), s.failure
}

func (s *fakeSourceCategoryRepo) Children(_ context.Context, m, parent string) (
	[]domain.SourceCategory, error) {
	return s.level(m, parent), s.failure
}

func (s *fakeSourceCategoryRepo) level(m, parent string) []domain.SourceCategory {
	if s.failure != nil {
		return nil
	}
	var out []domain.SourceCategory
	for _, c := range s.tree {
		if c.Marketplace == m && c.ParentExternalID == parent {
			out = append(out, c)
		}
	}
	return out
}

func (s *fakeSourceCategoryRepo) ChildCounts(_ context.Context, m string,
	ids []string) (map[string]int, error) {
	if s.failure != nil {
		return nil, s.failure
	}
	requested := make(map[string]bool, len(ids))
	for _, k := range ids {
		requested[k] = true
	}
	out := map[string]int{}
	for _, c := range s.tree {
		if c.Marketplace == m && requested[c.ParentExternalID] {
			out[c.ParentExternalID]++
		}
	}
	return out, nil
}

func (s *fakeSourceCategoryRepo) Find(_ context.Context, m, externalID string) (
	domain.SourceCategory, bool, error) {
	if s.failure != nil {
		return domain.SourceCategory{}, false, s.failure
	}
	for _, c := range s.tree {
		if c.Marketplace == m && c.ExternalID == externalID {
			return c, true, nil
		}
	}
	return domain.SourceCategory{}, false, nil
}

func (s *fakeSourceCategoryRepo) Search(_ context.Context, _, _ string, _ int) (
	[]domain.SourceCategory, error) {
	if s.failure != nil {
		return nil, s.failure
	}
	var out []domain.SourceCategory
	for _, c := range s.tree {
		if c.Leaf {
			out = append(out, c)
		}
	}
	return out, nil
}

// MarketplacesWithTree, ağacı çekilmiş pazaryerlerini verir (ADR-0047 §3).
//
// Testlerin varsayımı: dört pazaryerinin de ağacı çekilmiş. Ağacı
// çekilmemiş pazaryerinin kırık sayılmaması domain testinde
// doğrulanıyor.
func (s *fakeSourceCategoryRepo) MarketplacesWithTree(_ context.Context) (
	map[string]bool, error) {

	if s.failure != nil {
		return nil, s.failure
	}
	out := map[string]bool{}
	for _, m := range domain.AllCategoryMarketplaces {
		out[m] = true
	}
	return out, nil
}

// ExistingExternalIDs, kimliklerden ağaçta var olanları verir
// (ADR-0047 §4).
//
// eksikHedefler içindeki kimlikler YOK sayılıyor; kırık eşleşme testleri
// hedefi böyle siliyor.
func (s *fakeSourceCategoryRepo) ExistingExternalIDs(_ context.Context,
	_ string, externalIDs []string) (map[string]bool, error) {

	if s.failure != nil {
		return nil, s.failure
	}
	out := map[string]bool{}
	for _, id := range externalIDs {
		if !s.eksikHedefler[id] {
			out[id] = true
		}
	}
	return out, nil
}

func (s *fakeSourceCategoryRepo) All(_ context.Context, _ string) (
	[]domain.SourceCategory, error) {
	return s.tree, s.failure
}

func (s *fakeSourceCategoryRepo) Replace(_ context.Context, _ string,
	a []domain.SourceCategory) error {
	s.tree = a
	return nil
}

// fakeCategoryMappingRepo, application.CategoryMappingRepository port'unu
// karşılar.
type fakeCategoryMappingRepo struct {
	// mappings, uç kategori kimliğinden o kategorinin karşılıklarına.
	mappings map[string][]domain.CategoryMapping

	// notes, uç kategori kimliğinden uyarı metnine.
	notes map[string]string

	failure error

	// askedFor, toplu okumada hangi kimliklerin sorulduğu. Testler satır
	// başına sorgu açılmadığını bununla ölçüyor.
	askedFor []string

	written      []domain.CategoryMapping
	notesWritten []domain.CategoryMappingNote
}

func (s *fakeCategoryMappingRepo) For(_ context.Context, _, externalID string) (
	[]domain.CategoryMapping, error) {
	return s.mappings[externalID], s.failure
}

func (s *fakeCategoryMappingRepo) ForMany(_ context.Context, _ string,
	externalIDs []string) (map[string][]domain.CategoryMapping, error) {

	if s.failure != nil {
		return nil, s.failure
	}
	// İSTENMEYEN KATEGORİ DÖNMÜYOR: gerçek depo da yalnız sorulan
	// kimlikleri veriyor ve testin bunu zorlaması gerekiyor.
	out := map[string][]domain.CategoryMapping{}
	s.askedFor = append(s.askedFor, externalIDs...)
	for _, id := range externalIDs {
		if rows, found := s.mappings[id]; found {
			out[id] = rows
		}
	}
	return out, nil
}

func (s *fakeCategoryMappingRepo) NotesFor(_ context.Context, _ string,
	externalIDs []string) (map[string]string, error) {

	if s.failure != nil {
		return nil, s.failure
	}
	out := map[string]string{}
	for _, id := range externalIDs {
		if note, found := s.notes[id]; found {
			out[id] = note
		}
	}
	return out, nil
}

func (s *fakeCategoryMappingRepo) Upsert(_ context.Context,
	mappings []domain.CategoryMapping,
	notes []domain.CategoryMappingNote) error {

	if s.failure != nil {
		return s.failure
	}
	s.written = append(s.written, mappings...)
	s.notesWritten = append(s.notesWritten, notes...)
	return nil
}

func (s *fakeCategoryMappingRepo) Count(context.Context) (int, error) {
	return len(s.mappings), s.failure
}

func (s *fakeCategoryMappingRepo) NoteCount(context.Context) (int, error) {
	return len(s.notes), s.failure
}

// fakeCategoryChangeRepo, application.CategoryChangeRepository port'unu
// karşılar.
type fakeCategoryChangeRepo struct {
	records []domain.CategoryChange
	failure error
}

func (s *fakeCategoryChangeRepo) Append(_ context.Context,
	d []domain.CategoryChange) (int, error) {
	s.records = append(s.records, d...)
	return len(d), s.failure
}

// ForMarketplace, bir pazaryerinin son değişikliklerini verir
// (ADR-0047 §5).
func (s *fakeCategoryChangeRepo) ForMarketplace(_ context.Context,
	marketplace string, _ int) ([]domain.CategoryChange, error) {

	if s.failure != nil {
		return nil, s.failure
	}
	var out []domain.CategoryChange
	for _, d := range s.records {
		if d.Marketplace == marketplace {
			out = append(out, d)
		}
	}
	return out, nil
}

func (s *fakeCategoryChangeRepo) Since(_ context.Context, sequence int64,
	_ int) ([]domain.CategoryChange, error) {
	if s.failure != nil {
		return nil, s.failure
	}
	var out []domain.CategoryChange
	for _, d := range s.records {
		if d.Sequence > sequence {
			out = append(out, d)
		}
	}
	return out, nil
}

func (s *fakeCategoryChangeRepo) SinceTime(_ context.Context, _ time.Time,
	_ int) ([]domain.CategoryChange, error) {
	return s.records, s.failure
}

type fakeMarketplaceDirectory struct {
	connected []string
}

func (s *fakeMarketplaceDirectory) Connected(context.Context, string) ([]string, error) {
	return s.connected, nil
}

// ── Testler ───────────────────────────────────────────────────────────────

func smartTree() *fakeSourceCategoryRepo {
	return &fakeSourceCategoryRepo{
		tree: []domain.SourceCategory{
			{ExternalID: "1", Marketplace: "trendyol", Name: "Aksesuar",
				Path: "Aksesuar"},
			{ExternalID: "2", Marketplace: "trendyol", Name: "Çanta",
				Path: "Aksesuar > Çanta", ParentExternalID: "1"},
			{ExternalID: "3", Marketplace: "trendyol", Name: "Abiye Çanta",
				Path:             "Aksesuar > Çanta > Abiye Çanta",
				ParentExternalID: "2", Leaf: true},
		},
	}
}

// smartMappings, "3" numaralı uç kategorinin Hepsiburada karşılığı.
//
// n11 KASITLI OLARAK YOK: eşleşmeyen pazaryerinin de satır döndürmesi
// kuralını sınayan testler buna dayanıyor.
func smartMappings() *fakeCategoryMappingRepo {
	return &fakeCategoryMappingRepo{
		mappings: map[string][]domain.CategoryMapping{
			"3": {{
				SourceMarketplace: "trendyol", SourceExternalID: "3",
				TargetMarketplace: "hepsiburada", TargetExternalID: "1234",
				TargetName: "Abiye", TargetPath: "Giyim > Abiye",
				Status: domain.MappingResolved,
			}},
		},
	}
}

// EKRAN HANGİ MODDA OLDUĞUNU CEVAPTA ÖĞRENİYOR.
func TestCategoryTreeReportsModeInResponse(t *testing.T) {
	t.Parallel()

	settings := &fakeCategorySettingsRepo{mode: domain.SourceSmart}
	h := query.NewListCategoryTreeHandler(settings, smartTree(),
		smartMappings(), &fakeProductCategoryRepo{}, &fakeProductRepo{},
		&fakeMarketplaceDirectory{})

	response, err := h.Handle(context.Background(),
		&query.ListCategoryTreeRequest{SellerID: sellerID})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if response.Mode != string(domain.SourceSmart) {
		t.Fatalf("mod bildirilmedi: %q", response.Mode)
	}
	// AKILLI MODDA AĞAÇ DÜZENLENEMİYOR: ekran düğmeleri buna bakıyor.
	if response.Editable {
		t.Fatalf("akıllı modda ağaç düzenlenebilir göründü")
	}
	if len(response.Categories) != 1 || response.Categories[0].Name != "Aksesuar" {
		t.Fatalf("kök seviye beklenenden farklı: %#v", response.Categories)
	}
}

// EŞLEŞME YALNIZ UÇ SEVİYEDE ÇİZİLİYOR (ADR-0044 §6).
func TestReturnsMatchesOnlyForLeafCategories(t *testing.T) {
	t.Parallel()

	source := smartTree()
	settings := &fakeCategorySettingsRepo{mode: domain.SourceSmart}
	marketplaces := &fakeMarketplaceDirectory{connected: []string{"hepsiburada", "n11"}}
	h := query.NewListCategoryTreeHandler(settings, source, smartMappings(),
		&fakeProductCategoryRepo{}, &fakeProductRepo{}, marketplaces)

	// Üst seviye: eşleşme yok.
	parent, err := h.Handle(context.Background(),
		&query.ListCategoryTreeRequest{SellerID: sellerID, ParentExternalID: "1"})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	for _, c := range parent.Categories {
		if len(c.Matches) != 0 {
			t.Fatalf("üst kategoride eşleşme çizildi: %#v", c)
		}
	}

	// Uç seviye: eşleşme var.
	leaf, err := h.Handle(context.Background(),
		&query.ListCategoryTreeRequest{SellerID: sellerID, ParentExternalID: "2"})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if len(leaf.Categories) != 1 {
		t.Fatalf("bir uç bekleniyordu: %#v", leaf.Categories)
	}
	if len(leaf.Categories[0].Matches) != 2 {
		t.Fatalf("eşleşme çizilmedi: %#v", leaf.Categories[0])
	}
	// EŞLEŞMEYEN PAZARYERİ DE LİSTEDE: düşürülse kullanıcı eşleşme
	// olmadığını ilan açmaya kalkana kadar öğrenemezdi.
	hasShortfall := false
	for _, m := range leaf.Categories[0].Matches {
		if !m.Matched {
			hasShortfall = true
		}
	}
	if !hasShortfall {
		t.Fatalf("eşleşmeyen pazaryeri listeden düştü")
	}
}

// EŞLEŞME YALNIZ BAĞLI PAZARYERLERİNİ GÖSTERİYOR.
//
// Bağlı olmadığı bir pazaryerinin kategorisini göstermek kullanıcıya
// gürültü.
func TestShowsMappingsOnlyForConnectedMarketplaces(t *testing.T) {
	t.Parallel()

	source := smartTree()
	h := query.NewListCategoryTreeHandler(
		&fakeCategorySettingsRepo{mode: domain.SourceSmart}, source,
		smartMappings(), &fakeProductCategoryRepo{}, &fakeProductRepo{},
		&fakeMarketplaceDirectory{connected: []string{"hepsiburada"}})

	response, err := h.Handle(context.Background(),
		&query.ListCategoryTreeRequest{
			SellerID: sellerID, ParentExternalID: "2",
		})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	if len(response.Categories) != 1 {
		t.Fatalf("bir uç bekleniyordu: %#v", response.Categories)
	}
	mappings := response.Categories[0].Matches
	if len(mappings) != 1 || mappings[0].Marketplace != "hepsiburada" {
		t.Fatalf("bağlı olmayan pazaryeri listede: %#v", mappings)
	}
}

// Satıcının kaynak pazaryerine de bağlantısı var; o hedef listesine
// girmiyor. Girseydi Trendyol ağacının her uç kategorisinde "trendyol:
// eşleşme yok" satırı çizilirdi — kategori kendi pazaryerine eşlenmiyor.
func TestSourceMarketplaceIsNotMappingTarget(t *testing.T) {
	t.Parallel()

	h := query.NewListCategoryTreeHandler(
		&fakeCategorySettingsRepo{mode: domain.SourceSmart}, smartTree(),
		smartMappings(), &fakeProductCategoryRepo{}, &fakeProductRepo{},
		&fakeMarketplaceDirectory{connected: []string{
			domain.MarketplaceTrendyol, "hepsiburada",
		}})

	response, err := h.Handle(context.Background(),
		&query.ListCategoryTreeRequest{
			SellerID: sellerID, ParentExternalID: "2",
		})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if len(response.Categories) != 1 {
		t.Fatalf("bir uç bekleniyordu: %#v", response.Categories)
	}
	for _, m := range response.Categories[0].Matches {
		if m.Marketplace == domain.MarketplaceTrendyol {
			t.Fatalf("kaynak pazaryeri hedef olarak çizildi: %#v",
				response.Categories[0].Matches)
		}
	}
	if len(response.Categories[0].Matches) != 1 {
		t.Fatalf("yalnız hepsiburada bekleniyordu: %#v",
			response.Categories[0].Matches)
	}
}

// Tanımadığımız bir pazaryeri bağlıysa eşleşme hedefi sayılmıyor: kategori
// ağacı olmayan bir pazaryeri için eşleşme sorusu anlamsız.
func TestUnknownMarketplaceIsNotMappingTarget(t *testing.T) {
	t.Parallel()

	h := query.NewListCategoryTreeHandler(
		&fakeCategorySettingsRepo{mode: domain.SourceSmart}, smartTree(),
		smartMappings(), &fakeProductCategoryRepo{}, &fakeProductRepo{},
		&fakeMarketplaceDirectory{connected: []string{"hepsiburada", "ciceksepeti"}})

	response, err := h.Handle(context.Background(),
		&query.ListCategoryTreeRequest{
			SellerID: sellerID, ParentExternalID: "2",
		})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	for _, m := range response.Categories[0].Matches {
		if m.Marketplace == "ciceksepeti" {
			t.Fatalf("tanınmayan pazaryeri hedef oldu: %#v",
				response.Categories[0].Matches)
		}
	}
}

// Hiç bağlantı yoksa eşleşme kolonu hiç çizilmiyor.
func TestNoConnectionsDrawsNoMappingColumn(t *testing.T) {
	t.Parallel()

	h := query.NewListCategoryTreeHandler(
		&fakeCategorySettingsRepo{mode: domain.SourceSmart}, smartTree(),
		smartMappings(), &fakeProductCategoryRepo{}, &fakeProductRepo{},
		&fakeMarketplaceDirectory{})

	response, err := h.Handle(context.Background(),
		&query.ListCategoryTreeRequest{SellerID: sellerID, ParentExternalID: "2"})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	for _, c := range response.Categories {
		if len(c.Matches) != 0 {
			t.Fatalf("bağlantısız kurulumda eşleşme çizildi: %#v", c)
		}
	}
}

// Ürün sayıları seviyeye yansıyor.
func TestLevelCarriesProductCounts(t *testing.T) {
	t.Parallel()

	products := &fakeProductRepo{categoryCounts: map[string]int{"3": 4}}
	h := query.NewListCategoryTreeHandler(
		&fakeCategorySettingsRepo{mode: domain.SourceSmart}, smartTree(),
		smartMappings(), &fakeProductCategoryRepo{}, products,
		&fakeMarketplaceDirectory{})

	response, err := h.Handle(context.Background(),
		&query.ListCategoryTreeRequest{SellerID: sellerID, ParentExternalID: "2"})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if response.Categories[0].ProductCount != 4 {
		t.Fatalf("ürün sayısı gelmedi: %#v", response.Categories[0])
	}
}

// YOL ŞERİDİ KÖKTEN GELİYOR ve her basamak tıklanabilir.
func TestBreadcrumbStartsAtRoot(t *testing.T) {
	t.Parallel()

	source := smartTree()
	h := query.NewListCategoryTreeHandler(
		&fakeCategorySettingsRepo{}, source, smartMappings(),
		&fakeProductCategoryRepo{rows: []application.ProductCategoryRow{
			{ID: "a", Name: "Temizlik"},
			{ID: "b", Name: "Çöp Poşeti", ParentID: "a"},
			{ID: "c", Name: "10'lu", ParentID: "b"},
		}}, &fakeProductRepo{}, &fakeMarketplaceDirectory{})

	response, err := h.Handle(context.Background(),
		&query.ListCategoryTreeRequest{SellerID: sellerID, ParentExternalID: "b"})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	// SİSTEM MODU: ağaç düzenlenebiliyor.
	if !response.Editable {
		t.Fatalf("sistem modunda ağaç düzenlenemez göründü")
	}
	if len(response.Breadcrumb) != 2 ||
		response.Breadcrumb[0].Name != "Temizlik" ||
		response.Breadcrumb[1].Name != "Çöp Poşeti" {
		t.Fatalf("yol sırası bozuk: %#v", response.Breadcrumb)
	}
	for _, b := range response.Breadcrumb {
		if b.ExternalID == "" {
			t.Fatalf("yol basamağı tıklanamaz: %#v", b)
		}
	}
	// Çocuğu olmayan satır uç sayılıyor.
	if len(response.Categories) != 1 || !response.Categories[0].Leaf {
		t.Fatalf("uç tespiti yanlış: %#v", response.Categories)
	}
}

// DEĞİŞİKLİK ŞERİDİ ETKİLENEN ÜRÜN SAYISINI YAZIYOR.
//
// "Bebek Diş Macunu silindi" tek başına bilgi; "senin 3 ürünün oradaydı"
// eyleme çağrı.
func TestChangeFeedCountsAffectedProducts(t *testing.T) {
	t.Parallel()

	ledger := &fakeCategoryChangeRepo{records: []domain.CategoryChange{
		{Sequence: 5, Marketplace: "trendyol", ExternalID: "411",
			Kind:         domain.CategoryRemoved,
			CategoryPath: "Temizlik > Çöp Poşeti"},
		{Sequence: 6, Marketplace: "trendyol", ExternalID: "412",
			Kind: domain.CategoryAdded, CategoryPath: "Temizlik > Deterjan"},
	}}
	products := &fakeProductRepo{categoryCounts: map[string]int{"411": 3}}

	h := query.NewListCategoryChangesHandler(
		&fakeCategorySettingsRepo{mode: domain.SourceSmart}, ledger, products)

	response, err := h.Handle(context.Background(),
		&query.ListCategoryChangesRequest{SellerID: sellerID})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if len(response.Changes) != 2 {
		t.Fatalf("iki kayıt bekleniyordu: %#v", response.Changes)
	}
	if response.Changes[0].AffectedProducts != 3 {
		t.Fatalf("etkilenen ürün sayısı yazılmadı: %#v", response.Changes[0])
	}
	if response.Changes[1].AffectedProducts != 0 {
		t.Fatalf("etkilenmeyen satıra sayı yazıldı: %#v", response.Changes[1])
	}
	// "Okudum, kapat" bu sayıyı geri gönderiyor.
	if response.LatestSequence != 6 {
		t.Fatalf("son sıra dönmedi: %d", response.LatestSequence)
	}
}

// SİSTEM MODUNDA ŞERİT HİÇ ÇIKMIYOR.
//
// Kurulumun kendi ağacı pazaryerinden değişmiyor; değişiklik diye bir şey
// olmuyor.
func TestChangeFeedEmptyInSystemMode(t *testing.T) {
	t.Parallel()

	ledger := &fakeCategoryChangeRepo{records: []domain.CategoryChange{
		{Sequence: 5, Marketplace: "trendyol", ExternalID: "411",
			Kind: domain.CategoryRemoved, CategoryPath: "X"},
	}}

	h := query.NewListCategoryChangesHandler(
		&fakeCategorySettingsRepo{mode: domain.SourceSystem}, ledger,
		&fakeProductRepo{})

	response, err := h.Handle(context.Background(),
		&query.ListCategoryChangesRequest{SellerID: sellerID})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if len(response.Changes) != 0 {
		t.Fatalf("sistem modunda şerit doldu: %#v", response.Changes)
	}
}

// HER SORGU SATICI KİMLİĞİYLE ÇALIŞIYOR (ADR-0036).
func TestCategoryQueriesRequireSellerID(t *testing.T) {
	t.Parallel()

	tree := query.NewListCategoryTreeHandler(&fakeCategorySettingsRepo{},
		smartTree(), smartMappings(), &fakeProductCategoryRepo{},
		&fakeProductRepo{}, &fakeMarketplaceDirectory{})
	if _, err := tree.Handle(context.Background(),
		&query.ListCategoryTreeRequest{}); err == nil {
		t.Fatalf("satıcı kimliği olmadan ağaç döndü")
	}

	feed := query.NewListCategoryChangesHandler(&fakeCategorySettingsRepo{},
		&fakeCategoryChangeRepo{}, &fakeProductRepo{})
	if _, err := feed.Handle(context.Background(),
		&query.ListCategoryChangesRequest{}); err == nil {
		t.Fatalf("satıcı kimliği olmadan şerit döndü")
	}

	settings := query.NewGetCategorySourceHandler(&fakeCategorySettingsRepo{})
	if _, err := settings.Handle(context.Background(),
		&query.GetCategorySourceRequest{}); err == nil {
		t.Fatalf("satıcı kimliği olmadan ayar döndü")
	}

	searchText := query.NewSearchCategoryTreeHandler(&fakeCategorySettingsRepo{},
		smartTree(), &fakeProductCategoryRepo{}, &fakeProductRepo{})
	if _, err := searchText.Handle(context.Background(),
		&query.SearchCategoryTreeRequest{Query: "çanta"}); err == nil {
		t.Fatalf("satıcı kimliği olmadan arama döndü")
	}
}

// KAYNAK CEVAP VERMİYORSA BOŞ LİSTE DEĞİL HATA DÖNÜYOR (ADR-0044 §9).
func TestReturnsErrorNotEmptyListWhenSourceUnreachable(t *testing.T) {
	t.Parallel()

	source := smartTree()
	source.failure = domain.ErrCategorySourceUnreachable("connection refused")

	h := query.NewListCategoryTreeHandler(
		&fakeCategorySettingsRepo{mode: domain.SourceSmart}, source,
		smartMappings(), &fakeProductCategoryRepo{}, &fakeProductRepo{},
		&fakeMarketplaceDirectory{})

	response, err := h.Handle(context.Background(),
		&query.ListCategoryTreeRequest{SellerID: sellerID})
	if err == nil {
		t.Fatalf("kaynak kapalıyken boş liste döndü: %#v", response)
	}
}

// Arama sonuçları yoluyla geliyor; sistem modunda da yol kuruluyor.
func TestSearchResultsCarryPath(t *testing.T) {
	t.Parallel()

	h := query.NewSearchCategoryTreeHandler(
		&fakeCategorySettingsRepo{}, smartTree(),
		&fakeProductCategoryRepo{rows: []application.ProductCategoryRow{
			{ID: "a", Name: "Temizlik"},
			{ID: "b", Name: "Çöp Poşeti", ParentID: "a"},
		}}, &fakeProductRepo{})

	response, err := h.Handle(context.Background(),
		&query.SearchCategoryTreeRequest{SellerID: sellerID, Query: "poşet"})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if len(response.Categories) != 1 {
		t.Fatalf("bir sonuç bekleniyordu: %#v", response.Categories)
	}
	if response.Categories[0].Path != "Temizlik > Çöp Poşeti" {
		t.Fatalf("sonuç yolsuz döndü: %q", response.Categories[0].Path)
	}

	// Boş arama metni sonuç döndürmüyor ama hata da vermiyor.
	empty, err := h.Handle(context.Background(),
		&query.SearchCategoryTreeRequest{SellerID: sellerID})
	if err != nil {
		t.Fatalf("boş arama hata verdi: %v", err)
	}
	if len(empty.Categories) != 0 {
		t.Fatalf("boş aramada sonuç döndü: %#v", empty.Categories)
	}
}

// conditionalMappings, "3" numaralı uç kategoride koşullu eşleşme kurar:
// bir koşulsuz varsayılan, bir cinsiyet değeri ve karşılığı olmayan bir
// değer. Ayrıca kategoriye bir uyarı iliştirilmiş.
func conditionalMappings() *fakeCategoryMappingRepo {
	return &fakeCategoryMappingRepo{
		mappings: map[string][]domain.CategoryMapping{
			"3": {
				{SourceMarketplace: "trendyol", SourceExternalID: "3",
					TargetMarketplace: "hepsiburada",
					TargetExternalID:  "varsayilan", TargetName: "Abiye",
					TargetPath: "Giyim > Abiye",
					Status:     domain.MappingResolved},
				{SourceMarketplace: "trendyol", SourceExternalID: "3",
					TargetMarketplace: "hepsiburada",
					TargetExternalID:  "kadin", TargetName: "Kadın Abiye",
					TargetPath:  "Giyim > Kadın > Abiye",
					AttributeID: 343, AttributeName: "Cinsiyet",
					AttributeValueID: 4295, AttributeValueName: "Kadın",
					Status: domain.MappingResolved},
				{SourceMarketplace: "trendyol", SourceExternalID: "3",
					TargetMarketplace: "hepsiburada",
					AttributeID:       343, AttributeName: "Cinsiyet",
					AttributeValueID: 4296, AttributeValueName: "Unisex",
					Status: domain.MappingUnavailable},
			},
		},
		notes: map[string]string{
			"3": "Hedef pazaryeri abiyeyi boyuna göre bölüyor; kontrol edin.",
		},
	}
}

// KOŞULLU KATEGORİDE SEVİYE LİSTESİ VARSAYILANI DÖNDÜRÜYOR VE BEKLENEN
// ÖZNİTELİĞİ YAZIYOR (ADR-0046 §2).
//
// Seviye listesi bir ürüne değil kategoriye bakıyor, bu yüzden öznitelik
// değeri verilmiyor. Varsayılan kesin gibi dönseydi kullanıcı yanlış
// kategoriye ilan açardı ve bunu hiç göremezdi.
func TestCategoryTreeMarksDefaultOnConditionalCategory(t *testing.T) {
	t.Parallel()

	h := query.NewListCategoryTreeHandler(
		&fakeCategorySettingsRepo{mode: domain.SourceSmart}, smartTree(),
		conditionalMappings(), &fakeProductCategoryRepo{}, &fakeProductRepo{},
		&fakeMarketplaceDirectory{connected: []string{"hepsiburada"}})

	response, err := h.Handle(context.Background(),
		&query.ListCategoryTreeRequest{SellerID: sellerID, ParentExternalID: "2"})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if len(response.Categories) != 1 {
		t.Fatalf("bir uç bekleniyordu: %#v", response.Categories)
	}

	matches := response.Categories[0].Matches
	if len(matches) != 1 {
		t.Fatalf("bir eşleşme bekleniyordu: %#v", matches)
	}
	if matches[0].Status != string(domain.MappingDefault) {
		t.Fatalf("varsayılan kesin gibi döndü: %s", matches[0].Status)
	}
	if matches[0].ExternalID != "varsayilan" {
		t.Fatalf("varsayılan hedef dönmedi: %#v", matches[0])
	}
	if matches[0].RequiredAttribute != "Cinsiyet" {
		t.Fatalf("beklenen öznitelik yazılmadı: %q", matches[0].RequiredAttribute)
	}
	// UYARI DA GELİYOR ve eşleşmeyi değiştirmiyor (ADR-0046 §4).
	if matches[0].Note == "" {
		t.Fatalf("uyarı satıra iliştirilmedi")
	}
}

// EŞLEŞMESİ HİÇ OLMAYAN PAZARYERİ unmapped DÖNÜYOR, "karşılığı yok"tan ayrı.
func TestCategoryTreeSeparatesUnmappedFromUnavailable(t *testing.T) {
	t.Parallel()

	h := query.NewListCategoryTreeHandler(
		&fakeCategorySettingsRepo{mode: domain.SourceSmart}, smartTree(),
		smartMappings(), &fakeProductCategoryRepo{}, &fakeProductRepo{},
		&fakeMarketplaceDirectory{
			connected: []string{"hepsiburada", "n11"}})

	response, err := h.Handle(context.Background(),
		&query.ListCategoryTreeRequest{SellerID: sellerID, ParentExternalID: "2"})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	byMarketplace := map[string]string{}
	for _, m := range response.Categories[0].Matches {
		byMarketplace[m.Marketplace] = m.Status
	}
	if byMarketplace["hepsiburada"] != string(domain.MappingResolved) {
		t.Fatalf("eşleşen pazaryeri: %s", byMarketplace["hepsiburada"])
	}
	// n11'in HİÇ satırı yok: cevap bilinmiyor.
	if byMarketplace["n11"] != string(domain.MappingUnmapped) {
		t.Fatalf("satırsız pazaryeri unmapped değil: %s", byMarketplace["n11"])
	}
}

// SEVİYEDEKİ BÜTÜN UÇ KATEGORİLER TEK ÇAĞRIDA SORULUYOR.
//
// Satır başına sorgu açmak elli satırlık bir seviyede yüz sorgu ederdi.
func TestCategoryTreeAsksMappingsInOneCall(t *testing.T) {
	t.Parallel()

	tree := &fakeSourceCategoryRepo{
		tree: []domain.SourceCategory{
			{ExternalID: "1", Marketplace: "trendyol", Name: "Kök", Path: "Kök"},
			{ExternalID: "10", Marketplace: "trendyol", Name: "A",
				Path: "Kök > A", ParentExternalID: "1", Leaf: true},
			{ExternalID: "11", Marketplace: "trendyol", Name: "B",
				Path: "Kök > B", ParentExternalID: "1", Leaf: true},
			{ExternalID: "12", Marketplace: "trendyol", Name: "C",
				Path: "Kök > C", ParentExternalID: "1", Leaf: true},
		},
	}
	mappings := &fakeCategoryMappingRepo{
		mappings: map[string][]domain.CategoryMapping{},
	}

	h := query.NewListCategoryTreeHandler(
		&fakeCategorySettingsRepo{mode: domain.SourceSmart}, tree,
		mappings, &fakeProductCategoryRepo{}, &fakeProductRepo{},
		&fakeMarketplaceDirectory{connected: []string{"hepsiburada"}})

	if _, err := h.Handle(context.Background(),
		&query.ListCategoryTreeRequest{
			SellerID: sellerID, ParentExternalID: "1",
		}); err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	// Üç uç kategori TEK listede soruldu: askedFor üç kimlik taşıyor ve
	// çağrı sayısı bir.
	if len(mappings.askedFor) != 3 {
		t.Fatalf("toplu okuma beklenen kimlikleri taşımıyor: %#v",
			mappings.askedFor)
	}
}

// SEVİYE SORGUSU KIRIK EŞLEŞMEYİ KENDİ DURUMUYLA DÖNDÜRÜYOR
// (ADR-0047 §4).
func TestCategoryTreeReportsBrokenMapping(t *testing.T) {
	t.Parallel()

	tree := smartTree()
	// Hepsiburada hedefi "1234" ağaçta YOK sayılıyor.
	tree.eksikHedefler = map[string]bool{"1234": true}

	h := query.NewListCategoryTreeHandler(
		&fakeCategorySettingsRepo{mode: domain.SourceSmart}, tree,
		smartMappings(), &fakeProductCategoryRepo{}, &fakeProductRepo{},
		&fakeMarketplaceDirectory{connected: []string{"hepsiburada"}})

	response, err := h.Handle(context.Background(),
		&query.ListCategoryTreeRequest{
			SellerID: sellerID, ParentExternalID: "2",
		})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	matches := response.Categories[0].Matches
	if len(matches) != 1 {
		t.Fatalf("bir eşleşme bekleniyordu: %#v", matches)
	}
	if matches[0].Status != string(domain.MappingBroken) {
		t.Fatalf("silinen hedef kırık dönmedi: %s", matches[0].Status)
	}
	// EŞLEŞME SİLİNMİYOR: hedef kimliği yanıtta duruyor.
	if matches[0].ExternalID != "1234" {
		t.Fatalf("kırık eşleşmenin hedefi kayboldu: %#v", matches[0])
	}
}

// HEDEFİ DURAN EŞLEŞME ETKİLENMİYOR.
func TestCategoryTreeKeepsResolvedWhenTargetExists(t *testing.T) {
	t.Parallel()

	h := query.NewListCategoryTreeHandler(
		&fakeCategorySettingsRepo{mode: domain.SourceSmart}, smartTree(),
		smartMappings(), &fakeProductCategoryRepo{}, &fakeProductRepo{},
		&fakeMarketplaceDirectory{connected: []string{"hepsiburada"}})

	response, err := h.Handle(context.Background(),
		&query.ListCategoryTreeRequest{
			SellerID: sellerID, ParentExternalID: "2",
		})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if got := response.Categories[0].Matches[0].Status; got != string(domain.MappingResolved) {
		t.Fatalf("duran hedef bozuldu: %s", got)
	}
}

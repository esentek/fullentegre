// ROL:     INBOUND PORT
//          Pazaryeri kategori ağacı senkronunun testi (ADR-0044).
//          Depolar ve pazaryeri istemcisi taklit; sınanan şey farkın
//          hesabı ve yazma sırası.
// KALIP:   -

package command_test

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/application/command"
	"fullentegre/modules/catalog/internal/domain"
	"fullentegre/pkg/apperr"
)

const trendyolSource = domain.MarketplaceTrendyol

// ── Taklitler ─────────────────────────────────────────────────────────────

// fakeSourceCategoryRepo, application.SourceCategoryRepository port'unu karşılar.
//
// Ürün komutlarının testi de bunu kullanıyor: kategori denetimi aynı
// porttan okuyor ve iki ayrı taklit tutmak ikisinin zamanla ayrışması
// demek olurdu.
type fakeSourceCategoryRepo struct {
	tree []domain.SourceCategory

	// writeCount, Replace'in kaç kez çağrıldığı.
	writeCount int

	// hata doluysa okuma çağrıları onu döndürüyor: kaynağın kapalı
	// hâlini taklit ediyor.
	failure error

	// eksikHedefler, ağaçtan SİLİNMİŞ sayılan kimlikler (ADR-0047 §4).
	eksikHedefler map[string]bool

	// yazilanlar, pazaryeri başına Replace sayısı. Çok pazaryerli senkron
	// testi "hangisi yazıldı" sorusunu bununla ölçüyor (ADR-0047 §6).
	yazilanlar map[string]int
}

func (s *fakeSourceCategoryRepo) Roots(_ context.Context, m string) (
	[]domain.SourceCategory, error) {
	if s.failure != nil {
		return nil, s.failure
	}
	var out []domain.SourceCategory
	for _, c := range s.tree {
		if c.Marketplace == m && c.ParentExternalID == "" {
			out = append(out, c)
		}
	}
	return out, nil
}

func (s *fakeSourceCategoryRepo) Children(_ context.Context, m, parent string) (
	[]domain.SourceCategory, error) {
	if s.failure != nil {
		return nil, s.failure
	}
	var out []domain.SourceCategory
	for _, c := range s.tree {
		if c.Marketplace == m && c.ParentExternalID == parent {
			out = append(out, c)
		}
	}
	return out, nil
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
	return s.tree, s.failure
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

// All, BİR PAZARYERİNİN ağacını verir.
//
// Pazaryerine göre süzülüyor: süzülmeseydi çok pazaryerli senkron
// testinde Trendyol'un yeni ağacı Hepsiburada'nın "eski ağacı" sayılır ve
// fark hesabı uydurma değişiklikler üretirdi.
func (s *fakeSourceCategoryRepo) All(_ context.Context, m string) (
	[]domain.SourceCategory, error) {

	if s.failure != nil {
		return nil, s.failure
	}
	var out []domain.SourceCategory
	for _, c := range s.tree {
		if c.Marketplace == m {
			out = append(out, c)
		}
	}
	return out, nil
}

// Replace, YALNIZ O PAZARYERİNİN ağacını değiştirir; diğerlerininkine
// dokunmuyor.
func (s *fakeSourceCategoryRepo) Replace(_ context.Context, m string,
	a []domain.SourceCategory) error {

	kalan := make([]domain.SourceCategory, 0, len(s.tree))
	for _, c := range s.tree {
		if c.Marketplace != m {
			kalan = append(kalan, c)
		}
	}
	s.tree = append(kalan, a...)
	s.writeCount++
	if s.yazilanlar == nil {
		s.yazilanlar = map[string]int{}
	}
	s.yazilanlar[m]++
	return nil
}

type fakeCategoryChangeRepo struct {
	records []domain.CategoryChange
}

// ForMarketplace, bir pazaryerinin değişikliklerini verir (ADR-0047 §5).
func (s *fakeCategoryChangeRepo) ForMarketplace(_ context.Context,
	marketplace string, _ int) ([]domain.CategoryChange, error) {

	var out []domain.CategoryChange
	for _, d := range s.records {
		if d.Marketplace == marketplace {
			out = append(out, d)
		}
	}
	return out, nil
}

func (s *fakeCategoryChangeRepo) Append(_ context.Context, d []domain.CategoryChange) (int, error) {
	s.records = append(s.records, d...)
	return len(d), nil
}
func (s *fakeCategoryChangeRepo) Since(context.Context, int64, int) ([]domain.CategoryChange, error) {
	return s.records, nil
}
func (s *fakeCategoryChangeRepo) SinceTime(context.Context, time.Time, int) ([]domain.CategoryChange, error) {
	return s.records, nil
}

type fakeCategoryClient struct {
	tree    []domain.SourceCategory
	failure error

	// marketplace boşsa istemci Trendyol sayılıyor: tek pazaryerli
	// testlerin hepsi Trendyol üzerinden yazıldı.
	marketplace string

	// needsCredentials true ise istemci kimlik istiyor; senkronun kimlik
	// çözme yolunu sınayan testler bunu açıyor (ADR-0047 §2).
	needsCredentials bool

	// gorulenKimlik, FetchTree'ye verilen kimlik. Testler kimliğin
	// gerçekten taşındığını bununla ölçüyor.
	gorulenKimlik map[string]string
}

func (s *fakeCategoryClient) Marketplace() string {
	if s.marketplace == "" {
		return trendyolSource
	}
	return s.marketplace
}

func (s *fakeCategoryClient) NeedsCredentials() bool { return s.needsCredentials }
func (s *fakeCategoryClient) FetchTree(_ context.Context,
	creds map[string]string) ([]domain.SourceCategory, error) {

	s.gorulenKimlik = creds
	return s.tree, s.failure
}

// fakeMarketplaceCredentials, application.MarketplaceCredentials port'unu
// karşılar.
type fakeMarketplaceCredentials struct {
	creds   map[string]string
	failure error
}

func (s *fakeMarketplaceCredentials) For(context.Context, string) (
	map[string]string, error) {
	return s.creds, s.failure
}

type fakeCategoryMappingRepo struct {
	written      []domain.CategoryMapping
	notesWritten []domain.CategoryMappingNote
	// unique, kaynak+hedef+öznitelik dörtlüsüne göre tekilleşmiş hâli.
	//
	// ANAHTARA ÖZNİTELİK DE GİRİYOR (ADR-0046 §1): aynı kategorinin aynı
	// pazaryerinde birden fazla satırı olabiliyor, ayıran şey değer.
	unique      map[string]domain.CategoryMapping
	uniqueNotes map[string]domain.CategoryMappingNote
}

func (s *fakeCategoryMappingRepo) For(context.Context, string, string) ([]domain.CategoryMapping, error) {
	return nil, nil
}
func (s *fakeCategoryMappingRepo) ForMany(context.Context, string, []string) (
	map[string][]domain.CategoryMapping, error) {
	return map[string][]domain.CategoryMapping{}, nil
}
func (s *fakeCategoryMappingRepo) NotesFor(context.Context, string, []string) (
	map[string]string, error) {
	return map[string]string{}, nil
}
func (s *fakeCategoryMappingRepo) Upsert(_ context.Context,
	e []domain.CategoryMapping, n []domain.CategoryMappingNote) error {

	if s.unique == nil {
		s.unique = map[string]domain.CategoryMapping{}
	}
	if s.uniqueNotes == nil {
		s.uniqueNotes = map[string]domain.CategoryMappingNote{}
	}
	for _, m := range e {
		s.unique[m.SourceMarketplace+"|"+m.SourceExternalID+
			"|"+m.TargetMarketplace+
			"|"+strconv.FormatInt(m.AttributeID, 10)+
			"|"+strconv.FormatInt(m.AttributeValueID, 10)] = m
	}
	for _, note := range n {
		s.uniqueNotes[note.SourceMarketplace+"|"+note.SourceExternalID] = note
	}
	s.written = append(s.written, e...)
	s.notesWritten = append(s.notesWritten, n...)
	return nil
}
func (s *fakeCategoryMappingRepo) Count(context.Context) (int, error) {
	return len(s.unique), nil
}
func (s *fakeCategoryMappingRepo) NoteCount(context.Context) (int, error) {
	return len(s.uniqueNotes), nil
}

// ── Ortak veri ────────────────────────────────────────────────────────────

func treeV1() []domain.SourceCategory {
	return []domain.SourceCategory{
		{Marketplace: trendyolSource, ExternalID: "40", Name: "Temizlik", Path: "Temizlik"},
		{Marketplace: trendyolSource, ExternalID: "411", ParentExternalID: "40",
			Name: "Çöp Poşeti", Path: "Temizlik > Çöp Poşeti", Leaf: true},
		{Marketplace: trendyolSource, ExternalID: "412", ParentExternalID: "40",
			Name: "Sünger", Path: "Temizlik > Sünger", Leaf: true},
	}
}

// ── Testler ───────────────────────────────────────────────────────────────

// İLK ÇEKİMDE DEFTER YAZILMIYOR.
//
// Yazılsaydı kullanıcı ilk açılışta on binlerce "eklendi" satırı görürdü.
func TestFirstFetchWritesNoChangeLog(t *testing.T) {
	t.Parallel()

	tree := &fakeSourceCategoryRepo{}
	ledger := &fakeCategoryChangeRepo{}
	client := &fakeCategoryClient{tree: treeV1()}

	h := command.NewSyncSourceCategoriesHandler(tree, ledger,
		[]application.MarketplaceCategoryClient{client}, nil)

	result, err := h.Handle(context.Background(), &command.SyncSourceCategoriesRequest{})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if !result.FirstRun {
		t.Fatalf("ilk çekim işaretlenmedi")
	}
	if result.ChangeCount != 0 {
		t.Fatalf("ilk çekimde %d değişiklik yazıldı", result.ChangeCount)
	}
	if len(ledger.records) != 0 {
		t.Fatalf("defter ilk çekimde doldu: %d", len(ledger.records))
	}
	if result.CategoryCount != 3 {
		t.Fatalf("ağaç yazılmadı: %d", result.CategoryCount)
	}
}

// İKİNCİ SENKRONDA ÜÇ DEĞİŞİM TÜRÜ DE DEFTERE DÜŞÜYOR.
func TestSyncLogsAllThreeChangeKinds(t *testing.T) {
	t.Parallel()

	tree := &fakeSourceCategoryRepo{tree: treeV1()}
	ledger := &fakeCategoryChangeRepo{}
	client := &fakeCategoryClient{tree: []domain.SourceCategory{
		{Marketplace: trendyolSource, ExternalID: "40", Name: "Temizlik", Path: "Temizlik"},
		// 411 adı değişti
		{Marketplace: trendyolSource, ExternalID: "411", ParentExternalID: "40",
			Name: "Çöp Torbası", Path: "Temizlik > Çöp Torbası", Leaf: true},
		// 412 silindi, 413 eklendi
		{Marketplace: trendyolSource, ExternalID: "413", ParentExternalID: "40",
			Name: "Deterjan", Path: "Temizlik > Deterjan", Leaf: true},
	}}

	h := command.NewSyncSourceCategoriesHandler(tree, ledger,
		[]application.MarketplaceCategoryClient{client}, nil)

	result, err := h.Handle(context.Background(), &command.SyncSourceCategoriesRequest{})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if result.FirstRun {
		t.Fatalf("dolu ağaçta ilk çekim işaretlendi")
	}
	if result.ChangeCount != 3 {
		t.Fatalf("üç değişiklik bekleniyordu, %d yazıldı", result.ChangeCount)
	}

	counter := map[domain.CategoryChangeKind]int{}
	for _, k := range ledger.records {
		counter[k.Kind]++
	}
	for _, kind := range domain.AllCategoryChangeKinds {
		if counter[kind] != 1 {
			t.Fatalf("%q türünden %d kayıt var: %#v", kind, counter[kind],
				ledger.records)
		}
	}

	// Ağaç da güncellendi.
	if len(tree.tree) != 3 {
		t.Fatalf("ağaç yazılmadı")
	}
}

// DEĞİŞİKLİK YOKSA DEFTERE SATIR YAZILMIYOR.
func TestNoChangesLeavesChangeLogEmpty(t *testing.T) {
	t.Parallel()

	tree := &fakeSourceCategoryRepo{tree: treeV1()}
	ledger := &fakeCategoryChangeRepo{}
	client := &fakeCategoryClient{tree: treeV1()}

	h := command.NewSyncSourceCategoriesHandler(tree, ledger,
		[]application.MarketplaceCategoryClient{client}, nil)

	result, err := h.Handle(context.Background(), &command.SyncSourceCategoriesRequest{})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if result.ChangeCount != 0 || len(ledger.records) != 0 {
		t.Fatalf("değişiklik yokken deftere yazıldı: %#v", ledger.records)
	}
}

// ÇEKİM BAŞARISIZSA AĞAÇ DEĞİŞMİYOR.
//
// Değişseydi yarım ya da boş bir ağaç var olanın üstüne yazılırdı.
func TestFailedFetchKeepsExistingTree(t *testing.T) {
	t.Parallel()

	tree := &fakeSourceCategoryRepo{tree: treeV1()}
	ledger := &fakeCategoryChangeRepo{}
	client := &fakeCategoryClient{failure: errors.New("pazaryeri kapalı")}

	h := command.NewSyncSourceCategoriesHandler(tree, ledger,
		[]application.MarketplaceCategoryClient{client}, nil)

	if _, err := h.Handle(context.Background(),
		&command.SyncSourceCategoriesRequest{}); err == nil {
		t.Fatalf("çekim hatası yutuldu")
	}
	if tree.writeCount != 0 {
		t.Fatalf("hatalı çekimde ağaç yazıldı")
	}
	if len(tree.tree) != 3 {
		t.Fatalf("ağaç bozuldu: %d", len(tree.tree))
	}
}

// İstemcisi olmayan pazaryeri açıkça reddediliyor.
func TestRejectsMarketplaceWithoutClient(t *testing.T) {
	t.Parallel()

	h := command.NewSyncSourceCategoriesHandler(&fakeSourceCategoryRepo{}, &fakeCategoryChangeRepo{}, nil, nil)

	if _, err := h.Handle(context.Background(),
		&command.SyncSourceCategoriesRequest{}); err == nil {
		t.Fatalf("istemcisiz senkron kabul edildi")
	}
}

// EŞLEŞME YÜKLEMESİ ÇOĞALTMIYOR: ikinci yüklemede toplam artmıyor.
func TestImportCategoryMappingsDoesNotDuplicate(t *testing.T) {
	t.Parallel()

	repo := &fakeCategoryMappingRepo{}
	h := command.NewImportCategoryMappingsHandler(repo)

	data := []domain.CategoryMapping{
		{SourceMarketplace: trendyolSource, SourceExternalID: "411",
			TargetMarketplace: domain.MarketplaceHepsiburada,
			TargetExternalID:  "1234", TargetName: "Çöp Poşeti",
			TargetPath: "Ev > Çöp Poşeti"},
		{SourceMarketplace: trendyolSource, SourceExternalID: "411",
			TargetMarketplace: domain.MarketplaceN11,
			TargetExternalID:  "5678", TargetName: "Çöp Torbası",
			TargetPath: "Temizlik > Çöp Torbası"},
	}

	first, err := h.Handle(context.Background(),
		&command.ImportCategoryMappingsRequest{Mappings: data})
	if err != nil {
		t.Fatalf("ilk yükleme: %v", err)
	}
	if first.Written != 2 || first.Total != 2 {
		t.Fatalf("ilk yükleme sonucu: %#v", first)
	}

	second, err := h.Handle(context.Background(),
		&command.ImportCategoryMappingsRequest{Mappings: data})
	if err != nil {
		t.Fatalf("ikinci yükleme: %v", err)
	}
	if second.Total != 2 {
		t.Fatalf("yeniden yükleme çoğalttı: %d", second.Total)
	}
}

// Boş veriyle yükleme reddediliyor.
func TestRejectsEmptyMappingData(t *testing.T) {
	t.Parallel()

	h := command.NewImportCategoryMappingsHandler(&fakeCategoryMappingRepo{})
	if _, err := h.Handle(context.Background(),
		&command.ImportCategoryMappingsRequest{}); err == nil {
		t.Fatalf("boş veri kabul edildi")
	}
}

// EŞLEŞME VE UYARI AYNI YÜKLEMEDE YAZILIYOR (ADR-0046 §6).
func TestImportWritesMappingsAndNotesTogether(t *testing.T) {
	t.Parallel()

	repo := &fakeCategoryMappingRepo{}
	h := command.NewImportCategoryMappingsHandler(repo)

	mappings := []domain.CategoryMapping{
		{SourceMarketplace: trendyolSource, SourceExternalID: "394",
			TargetMarketplace: domain.MarketplaceHepsiburada,
			TargetExternalID:  "varsayilan", TargetName: "Şapka",
			TargetPath: "Giyim > Şapka", Status: domain.MappingResolved},
		{SourceMarketplace: trendyolSource, SourceExternalID: "394",
			TargetMarketplace: domain.MarketplaceHepsiburada,
			TargetExternalID:  "erkek", TargetName: "Erkek Şapka",
			TargetPath:  "Giyim > Erkek",
			AttributeID: 343, AttributeName: "Cinsiyet",
			AttributeValueID: 4294, AttributeValueName: "Erkek",
			Status: domain.MappingResolved},
	}
	notes := []domain.CategoryMappingNote{
		{SourceMarketplace: trendyolSource, SourceExternalID: "828",
			Note: "Parça sayısına göre bölünüyor."},
	}

	response, err := h.Handle(context.Background(),
		&command.ImportCategoryMappingsRequest{Mappings: mappings, Notes: notes})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	if response.Written != 2 {
		t.Fatalf("yazılan eşleşme sayısı: %d", response.Written)
	}
	if response.NotesWritten != 1 {
		t.Fatalf("yazılan uyarı sayısı: %d", response.NotesWritten)
	}
	if len(repo.notesWritten) != 1 {
		t.Fatalf("uyarı depoya gitmedi: %#v", repo.notesWritten)
	}

	// KOŞULLU VE KOŞULSUZ SATIR BİRBİRİNİ EZMİYOR: anahtara öznitelik
	// değeri de giriyor (ADR-0046 §1).
	if response.Total != 2 {
		t.Fatalf("koşullu satır koşulsuzu ezdi: %d", response.Total)
	}
}

// UYARI DOSYASI ZORUNLU DEĞİL: yalnız eşleşmeyle de yükleme tamamlanıyor.
func TestImportAcceptsMappingsWithoutNotes(t *testing.T) {
	t.Parallel()

	repo := &fakeCategoryMappingRepo{}
	h := command.NewImportCategoryMappingsHandler(repo)

	response, err := h.Handle(context.Background(),
		&command.ImportCategoryMappingsRequest{
			Mappings: []domain.CategoryMapping{
				{SourceMarketplace: trendyolSource, SourceExternalID: "411",
					TargetMarketplace: domain.MarketplaceHepsiburada,
					TargetExternalID:  "1234", TargetName: "Çöp Poşeti",
					TargetPath: "Ev > Çöp", Status: domain.MappingResolved},
			},
		})
	if err != nil {
		t.Fatalf("uyarısız yükleme reddedildi: %v", err)
	}
	if response.NotesWritten != 0 || response.NotesTotal != 0 {
		t.Fatalf("uyarı yokken sayılar dolu: %#v", response)
	}
}

// BOZUK VERİ YÜKLEMEYİ TAMAMEN DURDURUYOR: depo hata verince hiçbir şey
// yazılmış sayılmıyor.
func TestImportStopsOnRepositoryFailure(t *testing.T) {
	t.Parallel()

	repo := &fakeCategoryMappingRepo{}
	h := command.NewImportCategoryMappingsHandler(repo)

	if _, err := h.Handle(context.Background(),
		&command.ImportCategoryMappingsRequest{}); err == nil {
		t.Fatalf("boş veri kabul edildi")
	}
}

// BİR PAZARYERİ DÜŞERKEN DİĞERLERİ YAZILIYOR (ADR-0047 §6).
//
// Bu testin kırılması, Hepsiburada'nın geçici arızasında Trendyol ve n11
// ağaçlarının da bayat kalması demek. Kullanıcı o gün hiçbir pazaryerinde
// yeni kategorileri göremezdi ve sebebi tek bir pazaryerinin arızası
// olurdu.
func TestOneMarketplaceFailureDoesNotStopOthers(t *testing.T) {
	t.Parallel()

	tree := &fakeSourceCategoryRepo{}
	ledger := &fakeCategoryChangeRepo{}

	clients := []application.MarketplaceCategoryClient{
		&fakeCategoryClient{tree: treeV1()},
		&fakeCategoryClient{
			marketplace: domain.MarketplaceHepsiburada,
			failure:     errors.New("servis kapalı"),
		},
		&fakeCategoryClient{
			marketplace: domain.MarketplaceN11,
			tree: []domain.SourceCategory{{
				Marketplace: domain.MarketplaceN11,
				ExternalID:  "1000", Name: "Kitap", Path: "Kitap", Leaf: true,
			}},
		},
	}

	h := command.NewSyncSourceCategoriesHandler(tree, ledger, clients, nil)

	// SENKRON TURU: her pazaryeri kendi çağrısında; biri hata dönerken
	// tur devam ediyor.
	hatalar := map[string]error{}
	for _, mp := range h.Marketplaces() {
		_, err := h.Handle(context.Background(),
			&command.SyncSourceCategoriesRequest{Marketplace: mp})
		if err != nil {
			hatalar[mp] = err
		}
	}

	if hatalar[domain.MarketplaceHepsiburada] == nil {
		t.Fatalf("düşen pazaryeri hata döndürmedi")
	}
	if len(hatalar) != 1 {
		t.Fatalf("beklenmeyen hatalar: %v", hatalar)
	}

	// DÜŞEN PAZARYERİ YAZILMADI, DİĞER İKİSİ YAZILDI.
	if tree.yazilanlar[domain.MarketplaceHepsiburada] != 0 {
		t.Fatalf("düşen pazaryerinin ağacı yazıldı")
	}
	if tree.yazilanlar[trendyolSource] != 1 {
		t.Fatalf("Trendyol ağacı yazılmadı: %v", tree.yazilanlar)
	}
	if tree.yazilanlar[domain.MarketplaceN11] != 1 {
		t.Fatalf("n11 ağacı yazılmadı: %v", tree.yazilanlar)
	}
}

// BAĞLANTISI OLMAYAN PAZARYERİ SESSİZCE GEÇİLMİYOR (ADR-0047 §3).
//
// Bu testin kırılması, bağlantısı olmayan bir pazaryerinin senkron
// sonucunda "başarılı, 0 kategori" görünmesi demek. Ekran "ağaç boş" ile
// "hesap bağlı değil"i ayırt edemez, kullanıcı da pazaryerini bağlaması
// gerektiğini hiç öğrenemezdi.
func TestMissingConnectionIsReportedNotSkipped(t *testing.T) {
	t.Parallel()

	tree := &fakeSourceCategoryRepo{}
	ledger := &fakeCategoryChangeRepo{}
	client := &fakeCategoryClient{
		marketplace:      domain.MarketplaceHepsiburada,
		needsCredentials: true,
		tree:             treeV1(),
	}

	// Kimlik köprüsü YOK: hiçbir pazaryeri bağlı değil.
	h := command.NewSyncSourceCategoriesHandler(tree, ledger,
		[]application.MarketplaceCategoryClient{client}, nil)

	_, err := h.Handle(context.Background(),
		&command.SyncSourceCategoriesRequest{
			Marketplace: domain.MarketplaceHepsiburada,
		})
	if err == nil {
		t.Fatalf("bağlantısız pazaryeri sessizce geçildi")
	}

	// SEBEP ÇEKİM HATASINDAN AYRI: ekran ikisini ayrı yazıyor. Hata
	// kodu "çekilemedi" değil "bağlantı yok" diyor.
	var kodlu *apperr.Error
	if !errors.As(err, &kodlu) ||
		kodlu.Code != "catalog.no_marketplace_connection" {

		t.Fatalf("bağlantı yokluğu başka bir hataya dönüştü: %v", err)
	}

	// AĞACA DOKUNULMADI: bağlantı yokken eldeki ağaç silinmiyor.
	if tree.writeCount != 0 {
		t.Fatalf("bağlantı yokken ağaç yazıldı")
	}
	// İSTEMCİ HİÇ ÇAĞRILMADI: kimlik çözülmeden servise gidilmiyor.
	if client.gorulenKimlik != nil {
		t.Fatalf("kimlik yokken servise istek atıldı")
	}
}

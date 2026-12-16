// ROL:     DRIVEN ADAPTER
//          Pazaryeri kategori ağacı, eşleşme ve değişiklik defteri
//          depolarının testi. GERÇEK PostgreSQL'de koşuyor (ADR-0029);
//          üretimdeki migration'ın aynısı uygulanıyor.
// KALIP:   -

// ROL:     DRIVEN ADAPTER
//          Kategori servisi depolarının testi. GERÇEK PostgreSQL'de
//          koşuyor (ADR-0029, testcontainers); üretimdeki migration'ın
//          aynısı uygulanıyor.
// KALIP:   -

package postgres_test

import (
	"context"
	"testing"
	"time"

	"fullentegre/modules/catalog"
	"fullentegre/modules/catalog/internal/domain"
	"fullentegre/modules/catalog/internal/infrastructure/postgres"
	"fullentegre/pkg/database"
	"fullentegre/pkg/testdb"
)

const trendyolSource = domain.MarketplaceTrendyol

// depolar, bir testin kullandığı bütün depoları bir arada tutar.
type sourceRepos struct {
	pool       *database.Pool
	tree       *postgres.SourceCategoryRepo
	mapping    *postgres.CategoryMappingRepo
	changeKind *postgres.CategoryChangeRepo
}

func setupSource(t *testing.T) sourceRepos {
	t.Helper()
	pool := testdb.Start(t, catalog.Migrations())
	return sourceRepos{
		pool:       pool,
		tree:       postgres.NewSourceCategoryRepo(pool.Pool),
		mapping:    postgres.NewCategoryMappingRepo(pool.Pool),
		changeKind: postgres.NewCategoryChangeRepo(pool.Pool),
	}
}

// ornekAgac, iki seviyeli küçük bir ağaç.
//
//	Temizlik (40)
//	  Çöp Poşeti (411)         uç
//	  Bulaşık Süngeri (412)    uç
//	Bebek (50)
//	  Islak Mendil (511)       uç
func sampleSourceTree() []domain.SourceCategory {
	return []domain.SourceCategory{
		{Marketplace: trendyolSource, ExternalID: "40", Name: "Temizlik", Path: "Temizlik"},
		{Marketplace: trendyolSource, ExternalID: "411", ParentExternalID: "40",
			Name: "Çöp Poşeti", Path: "Temizlik > Çöp Poşeti", Leaf: true},
		{Marketplace: trendyolSource, ExternalID: "412", ParentExternalID: "40",
			Name: "Bulaşık Süngeri", Path: "Temizlik > Bulaşık Süngeri", Leaf: true},
		{Marketplace: trendyolSource, ExternalID: "50", Name: "Bebek", Path: "Bebek"},
		{Marketplace: trendyolSource, ExternalID: "511", ParentExternalID: "50",
			Name: "Islak Mendil", Path: "Bebek > Islak Mendil", Leaf: true},
	}
}

// SEVİYE SORGUSU YALNIZ O SEVİYEYİ DÖNDÜRÜYOR.
//
// Ağacın tamamı dönseydi on binlerce kategorili gerçek ağaçta ekran tek
// istekte kilitlenirdi (ADR-0044 §5).
func TestLevelQueryReturnsOnlyThatLevel(t *testing.T) {
	d := setupSource(t)
	ctx := context.Background()

	if err := d.tree.Replace(ctx, trendyolSource, sampleSourceTree()); err != nil {
		t.Fatalf("ağaç yazılamadı: %v", err)
	}

	roots, err := d.tree.Roots(ctx, trendyolSource)
	if err != nil {
		t.Fatalf("kökler okunamadı: %v", err)
	}
	if len(roots) != 2 {
		t.Fatalf("iki kök bekleniyordu, %d geldi", len(roots))
	}
	// Kökler ada göre sıralı: Bebek, Temizlik.
	if roots[0].Name != "Bebek" || roots[1].Name != "Temizlik" {
		t.Fatalf("kök sırası bozuk: %v, %v", roots[0].Name, roots[1].Name)
	}
	for _, k := range roots {
		if k.ParentExternalID != "" {
			t.Fatalf("kökün üstü dolu: %#v", k)
		}
	}

	children, err := d.tree.Children(ctx, trendyolSource, "40")
	if err != nil {
		t.Fatalf("çocuklar okunamadı: %v", err)
	}
	if len(children) != 2 {
		t.Fatalf("Temizlik'in iki çocuğu bekleniyordu, %d geldi", len(children))
	}
	// Başka kökün çocuğu sızmıyor.
	for _, c := range children {
		if c.ParentExternalID != "40" {
			t.Fatalf("başka seviyenin satırı geldi: %#v", c)
		}
		if !c.Leaf {
			t.Fatalf("uç kategori uç sayılmadı: %#v", c)
		}
	}
}

// Tek kategori okuma ve bulunamayan kategori.
func TestFindsCategoryAndReportsMissing(t *testing.T) {
	d := setupSource(t)
	ctx := context.Background()

	if err := d.tree.Replace(ctx, trendyolSource, sampleSourceTree()); err != nil {
		t.Fatalf("ağaç yazılamadı: %v", err)
	}

	k, found, err := d.tree.Find(ctx, trendyolSource, "411")
	if err != nil {
		t.Fatalf("okuma hatası: %v", err)
	}
	if !found {
		t.Fatalf("var olan kategori bulunamadı")
	}
	if k.Name != "Çöp Poşeti" || k.Path != "Temizlik > Çöp Poşeti" ||
		k.ParentExternalID != "40" || !k.Leaf {
		t.Fatalf("kategori alanları beklenenden farklı: %#v", k)
	}

	_, found, err = d.tree.Find(ctx, trendyolSource, "yok")
	if err != nil {
		t.Fatalf("okuma hatası: %v", err)
	}
	if found {
		t.Fatalf("olmayan kategori bulundu")
	}
}

// ARAMA YALNIZ UÇ KATEGORİLERİ DÖNDÜRÜYOR ve baştan eşleşen önce geliyor.
func TestSearchReturnsLeavesPrefixMatchesFirst(t *testing.T) {
	d := setupSource(t)
	ctx := context.Background()

	tree := append(sampleSourceTree(),
		domain.SourceCategory{Marketplace: trendyolSource, ExternalID: "413",
			ParentExternalID: "40", Name: "Buzdolabı Poşeti Tutucu",
			Path: "Temizlik > Buzdolabı Poşeti Tutucu", Leaf: true},
		// Üst kategori adında da "poşet" geçiyor ama uç değil: gelmemeli.
		domain.SourceCategory{Marketplace: trendyolSource, ExternalID: "60",
			Name: "Poşet Grubu", Path: "Poşet Grubu"},
	)
	if err := d.tree.Replace(ctx, trendyolSource, tree); err != nil {
		t.Fatalf("ağaç yazılamadı: %v", err)
	}

	result, err := d.tree.Search(ctx, trendyolSource, "poşet", 50)
	if err != nil {
		t.Fatalf("arama hatası: %v", err)
	}
	if len(result) != 2 {
		t.Fatalf("iki uç bekleniyordu, %d geldi: %#v", len(result), result)
	}
	for _, s := range result {
		if !s.Leaf {
			t.Fatalf("üst kategori arama sonucuna girdi: %#v", s)
		}
		if s.Path == "" {
			t.Fatalf("arama sonucu yolsuz döndü: %#v", s)
		}
	}
	// "Çöp Poşeti" baştan eşleşmiyor ama yolu daha kısa; "Buzdolabı..."
	// da baştan eşleşmiyor. İkisi de ikinci ölçütten sıralanıyor.
	if result[0].Name != "Çöp Poşeti" {
		t.Fatalf("sıralama beklenenden farklı: %v", result[0].Name)
	}

	// Joker karakter aramayı bozmuyor: "%" yazan kullanıcı bütün ağacı
	// değil hiçbir şeyi almalı.
	all, err := d.tree.Search(ctx, trendyolSource, "%", 50)
	if err != nil {
		t.Fatalf("arama hatası: %v", err)
	}
	if len(all) != 0 {
		t.Fatalf("joker karakter ağacı döktü: %d satır", len(all))
	}
}

// AĞAÇ DEĞİŞTİRME TEK İŞLEMDE: eski ağaç tamamen gidiyor, yenisi oturuyor.
func TestReplaceTreeLeavesNoOldRows(t *testing.T) {
	d := setupSource(t)
	ctx := context.Background()

	if err := d.tree.Replace(ctx, trendyolSource, sampleSourceTree()); err != nil {
		t.Fatalf("ilk yazım: %v", err)
	}

	updated := []domain.SourceCategory{
		{Marketplace: trendyolSource, ExternalID: "40", Name: "Temizlik", Path: "Temizlik"},
		{Marketplace: trendyolSource, ExternalID: "411", ParentExternalID: "40",
			Name: "Çöp Torbası", Path: "Temizlik > Çöp Torbası", Leaf: true},
	}
	if err := d.tree.Replace(ctx, trendyolSource, updated); err != nil {
		t.Fatalf("ikinci yazım: %v", err)
	}

	all, err := d.tree.All(ctx, trendyolSource)
	if err != nil {
		t.Fatalf("okuma hatası: %v", err)
	}
	if len(all) != 2 {
		t.Fatalf("eski ağaçtan satır kaldı: %d", len(all))
	}

	k, found, err := d.tree.Find(ctx, trendyolSource, "411")
	if err != nil || !found {
		t.Fatalf("kategori okunamadı: %v", err)
	}
	if k.Name != "Çöp Torbası" {
		t.Fatalf("ad güncellenmedi: %v", k.Name)
	}
}

// resolvedMapping, testlerde kesin koşulsuz eşleşme kurar.
func resolvedMapping(sourceID, targetMarketplace, targetID,
	name string) domain.CategoryMapping {

	return domain.CategoryMapping{
		SourceMarketplace: trendyolSource, SourceExternalID: sourceID,
		TargetMarketplace: targetMarketplace, TargetExternalID: targetID,
		TargetName: name, TargetPath: "Kök > " + name,
		Status: domain.MappingResolved,
	}
}

// EŞLEŞME İKİNCİ YÜKLEMEDE ÇOĞALMIYOR, güncelleniyor.
func TestMappingReloadUpdatesInsteadOfDuplicating(t *testing.T) {
	d := setupSource(t)
	ctx := context.Background()

	first := []domain.CategoryMapping{
		resolvedMapping("411", domain.MarketplaceHepsiburada, "1234", "Çöp Poşeti"),
		resolvedMapping("411", domain.MarketplaceN11, "5678", "Çöp Torbası"),
	}
	if err := d.mapping.Upsert(ctx, first, nil); err != nil {
		t.Fatalf("ilk yükleme: %v", err)
	}

	quantity, err := d.mapping.Count(ctx)
	if err != nil {
		t.Fatalf("sayım: %v", err)
	}
	if quantity != 2 {
		t.Fatalf("iki eşleşme bekleniyordu, %d var", quantity)
	}

	// Aynı kaynak-hedef çifti, değişmiş hedef: güncelleniyor, çoğalmıyor.
	second := []domain.CategoryMapping{
		resolvedMapping("411", domain.MarketplaceHepsiburada, "9999",
			"Çöp Poşetleri"),
		first[1],
	}
	if err := d.mapping.Upsert(ctx, second, nil); err != nil {
		t.Fatalf("ikinci yükleme: %v", err)
	}

	quantity, err = d.mapping.Count(ctx)
	if err != nil {
		t.Fatalf("sayım: %v", err)
	}
	if quantity != 2 {
		t.Fatalf("yeniden yükleme çoğalttı: %d", quantity)
	}

	byMarketplace, err := d.mapping.For(ctx, trendyolSource, "411")
	if err != nil {
		t.Fatalf("okuma: %v", err)
	}
	if len(byMarketplace) != 2 {
		t.Fatalf("iki eşleşme bekleniyordu, %d geldi", len(byMarketplace))
	}
	for _, m := range byMarketplace {
		if m.TargetMarketplace == domain.MarketplaceHepsiburada &&
			m.TargetExternalID != "9999" {
			t.Fatalf("eşleşme güncellenmedi: %#v", m)
		}
	}
}

// KOŞULLU VE KOŞULSUZ SATIR AYNI KATEGORİDE BİRLİKTE DURUYOR (ADR-0046 §1).
//
// Eski tekillik anahtarı pazaryeri başına tek satır veriyordu; bu test o
// anahtarın gerçekten genişlediğini ölçüyor.
func TestMappingStoresConditionalRowsAlongsideDefault(t *testing.T) {
	d := setupSource(t)
	ctx := context.Background()

	rows := []domain.CategoryMapping{
		resolvedMapping("394", domain.MarketplaceHepsiburada, "varsayilan",
			"Şapka"),
		{SourceMarketplace: trendyolSource, SourceExternalID: "394",
			TargetMarketplace: domain.MarketplaceHepsiburada,
			TargetExternalID:  "erkek", TargetName: "Erkek Şapka",
			TargetPath:  "Giyim > Erkek Şapka",
			AttributeID: 343, AttributeName: "Cinsiyet",
			AttributeValueID: 4294, AttributeValueName: "Erkek",
			Status: domain.MappingResolved},
		{SourceMarketplace: trendyolSource, SourceExternalID: "394",
			TargetMarketplace: domain.MarketplaceHepsiburada,
			AttributeID:       343, AttributeName: "Cinsiyet",
			AttributeValueID: 4296, AttributeValueName: "Unisex",
			Status: domain.MappingUnavailable},
	}
	if err := d.mapping.Upsert(ctx, rows, nil); err != nil {
		t.Fatalf("yükleme: %v", err)
	}

	stored, err := d.mapping.For(ctx, trendyolSource, "394")
	if err != nil {
		t.Fatalf("okuma: %v", err)
	}
	if len(stored) != 3 {
		t.Fatalf("üç satır bekleniyordu, %d geldi: %#v", len(stored), stored)
	}

	// Koşulsuz satır önce geliyor (öznitelik kimliği sıfır).
	if stored[0].Conditional() {
		t.Fatalf("koşulsuz satır başta değil: %#v", stored[0])
	}

	var unavailable *domain.CategoryMapping
	for i := range stored {
		if stored[i].AttributeValueID == 4296 {
			unavailable = &stored[i]
		}
	}
	if unavailable == nil {
		t.Fatalf("karşılığı olmayan satır kaybolmuş")
	}
	if unavailable.Status != domain.MappingUnavailable {
		t.Fatalf("durum saklanmamış: %s", unavailable.Status)
	}
	// HEDEFİ BOŞ SATIR SAKLANABİLİYOR: kesin olmayan satırın hedefi
	// olmayabilir (ADR-0046 §3).
	if unavailable.TargetExternalID != "" {
		t.Fatalf("boş hedef dolu geldi: %q", unavailable.TargetExternalID)
	}
}

// TOPLU OKUMA YALNIZ İSTENEN KATEGORİLERİ DÖNDÜRÜYOR.
func TestMappingForManyReturnsOnlyRequested(t *testing.T) {
	d := setupSource(t)
	ctx := context.Background()

	rows := []domain.CategoryMapping{
		resolvedMapping("411", domain.MarketplaceHepsiburada, "a", "A"),
		resolvedMapping("412", domain.MarketplaceHepsiburada, "b", "B"),
		resolvedMapping("413", domain.MarketplaceHepsiburada, "c", "C"),
	}
	if err := d.mapping.Upsert(ctx, rows, nil); err != nil {
		t.Fatalf("yükleme: %v", err)
	}

	got, err := d.mapping.ForMany(ctx, trendyolSource, []string{"411", "413"})
	if err != nil {
		t.Fatalf("toplu okuma: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("iki kategori bekleniyordu: %#v", got)
	}
	if _, found := got["412"]; found {
		t.Fatalf("istenmeyen kategori döndü")
	}

	// Boş liste boş harita veriyor, sorgu hiç açılmıyor.
	empty, err := d.mapping.ForMany(ctx, trendyolSource, nil)
	if err != nil {
		t.Fatalf("boş liste: %v", err)
	}
	if len(empty) != 0 {
		t.Fatalf("boş listede satır döndü: %#v", empty)
	}
}

// UYARI EŞLEŞMEYLE AYNI İŞLEMDE YAZILIYOR ve toplu okunuyor.
func TestMappingUpsertWritesNotesInSameTransaction(t *testing.T) {
	d := setupSource(t)
	ctx := context.Background()

	notes := []domain.CategoryMappingNote{
		{SourceMarketplace: trendyolSource, SourceExternalID: "828",
			Note: "N11 puzzle'ı parça sayısına göre bölüyor."},
	}
	rows := []domain.CategoryMapping{
		resolvedMapping("828", domain.MarketplaceHepsiburada, "p", "Puzzle"),
	}
	if err := d.mapping.Upsert(ctx, rows, notes); err != nil {
		t.Fatalf("yükleme: %v", err)
	}

	quantity, err := d.mapping.NoteCount(ctx)
	if err != nil {
		t.Fatalf("uyarı sayımı: %v", err)
	}
	if quantity != 1 {
		t.Fatalf("bir uyarı bekleniyordu, %d var", quantity)
	}

	got, err := d.mapping.NotesFor(ctx, trendyolSource, []string{"828", "999"})
	if err != nil {
		t.Fatalf("uyarı okuma: %v", err)
	}
	if got["828"] == "" {
		t.Fatalf("uyarı okunamadı: %#v", got)
	}
	// UYARISI OLMAYAN KATEGORİ HARİTADA HİÇ GÖRÜNMÜYOR.
	if _, found := got["999"]; found {
		t.Fatalf("uyarısı olmayan kategori haritada: %#v", got)
	}

	// İkinci yükleme uyarıyı çoğaltmıyor, güncelliyor.
	notes[0].Note = "güncellenmiş uyarı"
	if err := d.mapping.Upsert(ctx, rows, notes); err != nil {
		t.Fatalf("ikinci yükleme: %v", err)
	}
	quantity, err = d.mapping.NoteCount(ctx)
	if err != nil {
		t.Fatalf("uyarı sayımı: %v", err)
	}
	if quantity != 1 {
		t.Fatalf("uyarı çoğaldı: %d", quantity)
	}
	got, err = d.mapping.NotesFor(ctx, trendyolSource, []string{"828"})
	if err != nil {
		t.Fatalf("uyarı okuma: %v", err)
	}
	if got["828"] != "güncellenmiş uyarı" {
		t.Fatalf("uyarı güncellenmedi: %q", got["828"])
	}
}

// BOZUK SATIRDA YÜKLEMENİN TAMAMI GERİ ALINIYOR.
//
// Yarım yüklenmiş eşleşme tablosu, eksik olduğu belli olmayan bir tablo.
func TestMappingImportRollsBackOnBadRow(t *testing.T) {
	d := setupSource(t)
	ctx := context.Background()

	broken := []domain.CategoryMapping{
		resolvedMapping("411", domain.MarketplaceHepsiburada, "1234",
			"Çöp Poşeti"),
		// Hedef adı boş ama durum kesin: veritabanı kısıtı reddediyor.
		{SourceMarketplace: trendyolSource, SourceExternalID: "412",
			TargetMarketplace: domain.MarketplaceN11,
			TargetExternalID:  "5678", TargetName: "   ",
			TargetPath: "X", Status: domain.MappingResolved},
	}
	if err := d.mapping.Upsert(ctx, broken, nil); err == nil {
		t.Fatalf("bozuk satır kabul edildi")
	}

	quantity, err := d.mapping.Count(ctx)
	if err != nil {
		t.Fatalf("sayım: %v", err)
	}
	if quantity != 0 {
		t.Fatalf("yarım yükleme kaldı: %d satır", quantity)
	}
}

// BOZUK UYARI DA EŞLEŞMEYİ GERİ ALIYOR: ikisi tek işlemde (ADR-0046 §6).
func TestMappingImportRollsBackOnBadNote(t *testing.T) {
	d := setupSource(t)
	ctx := context.Background()

	rows := []domain.CategoryMapping{
		resolvedMapping("411", domain.MarketplaceHepsiburada, "1234",
			"Çöp Poşeti"),
	}
	// Boş metin: veritabanı kısıtı reddediyor.
	badNotes := []domain.CategoryMappingNote{
		{SourceMarketplace: trendyolSource, SourceExternalID: "411",
			Note: "   "},
	}
	if err := d.mapping.Upsert(ctx, rows, badNotes); err == nil {
		t.Fatalf("bozuk uyarı kabul edildi")
	}

	quantity, err := d.mapping.Count(ctx)
	if err != nil {
		t.Fatalf("sayım: %v", err)
	}
	if quantity != 0 {
		t.Fatalf("uyarı düşerken eşleşme yazıldı: %d satır", quantity)
	}
}

// DEFTER ARTAN SIRALI ve "şu sıradan sonrası" doğru okuyor.
func TestChangeLogReturnsRowsAfterSequence(t *testing.T) {
	d := setupSource(t)
	ctx := context.Background()

	firstBatch := []domain.CategoryChange{
		{Marketplace: trendyolSource, ExternalID: "411", Kind: domain.CategoryAdded,
			CategoryPath: "Temizlik > Çöp Poşeti"},
		{Marketplace: trendyolSource, ExternalID: "412", Kind: domain.CategoryRemoved,
			CategoryPath: "Temizlik > Bulaşık Süngeri"},
	}
	if _, err := d.changeKind.Append(ctx, firstBatch); err != nil {
		t.Fatalf("ilk parti: %v", err)
	}

	all, err := d.changeKind.Since(ctx, 0, 100)
	if err != nil {
		t.Fatalf("okuma: %v", err)
	}
	if len(all) != 2 {
		t.Fatalf("iki kayıt bekleniyordu, %d geldi", len(all))
	}
	if all[0].Sequence >= all[1].Sequence {
		t.Fatalf("sıra artmıyor: %d, %d", all[0].Sequence, all[1].Sequence)
	}

	lastSequence := all[len(all)-1].Sequence

	// Okunmuş kayıtlar ikinci kez gelmiyor.
	remaining, err := d.changeKind.Since(ctx, lastSequence, 100)
	if err != nil {
		t.Fatalf("okuma: %v", err)
	}
	if len(remaining) != 0 {
		t.Fatalf("okunmuş kayıt tekrar geldi: %d", len(remaining))
	}

	// Yeni kayıt geliyor ve yalnız o dönüyor.
	if _, err := d.changeKind.Append(ctx, []domain.CategoryChange{
		{Marketplace: trendyolSource, ExternalID: "413", Kind: domain.CategoryRenamed,
			CategoryPath: "Temizlik > Deterjan",
			OldName:      "Deterjanlar", NewName: "Deterjan"},
	}); err != nil {
		t.Fatalf("ikinci parti: %v", err)
	}

	updated, err := d.changeKind.Since(ctx, lastSequence, 100)
	if err != nil {
		t.Fatalf("okuma: %v", err)
	}
	if len(updated) != 1 {
		t.Fatalf("bir yeni kayıt bekleniyordu, %d geldi", len(updated))
	}
	if updated[0].Kind != domain.CategoryRenamed ||
		updated[0].OldName != "Deterjanlar" || updated[0].NewName != "Deterjan" {
		t.Fatalf("ad değişikliği eksik okundu: %#v", updated[0])
	}
}

// HİÇ OKUMAMIŞ KURULUM kendi tarihinden sonrasını alıyor, defterin
// tamamını değil.
func TestChangeLogReadsFromInstallDate(t *testing.T) {
	d := setupSource(t)
	ctx := context.Background()

	if _, err := d.changeKind.Append(ctx, []domain.CategoryChange{
		{Marketplace: trendyolSource, ExternalID: "411", Kind: domain.CategoryAdded,
			CategoryPath: "Eski Kayıt"},
	}); err != nil {
		t.Fatalf("eski kayıt: %v", err)
	}

	// Kurulum şimdi açıldı: bundan öncesi onu ilgilendirmiyor.
	setupTime := time.Now()
	time.Sleep(10 * time.Millisecond)

	if _, err := d.changeKind.Append(ctx, []domain.CategoryChange{
		{Marketplace: trendyolSource, ExternalID: "412", Kind: domain.CategoryAdded,
			CategoryPath: "Yeni Kayıt"},
	}); err != nil {
		t.Fatalf("yeni kayıt: %v", err)
	}

	after, err := d.changeKind.SinceTime(ctx, setupTime, 100)
	if err != nil {
		t.Fatalf("okuma: %v", err)
	}
	if len(after) != 1 {
		t.Fatalf("bir kayıt bekleniyordu, %d geldi", len(after))
	}
	if after[0].CategoryPath != "Yeni Kayıt" {
		t.Fatalf("kurulumdan önceki kayıt geldi: %#v", after[0])
	}
}

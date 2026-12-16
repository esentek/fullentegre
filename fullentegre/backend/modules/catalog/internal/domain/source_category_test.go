// ROL:     DOMAIN
//          Pazaryeri kategori ağacının domain kurallarının testi
//          (ADR-0044, ADR-0045). Veritabanı ve üçüncü parti kullanmıyor.
// KALIP:   -

package domain_test

import (
	"testing"

	"fullentegre/modules/catalog/internal/domain"
)

// Kategori kurulurken zorunlu alanlar denetleniyor.
func TestNewSourceCategoryRequiresFields(t *testing.T) {
	t.Parallel()

	table := []struct {
		name         string
		marketplace  string
		externalID   string
		parent       string
		categoryName string
		path         string
		wantErr      bool
	}{
		{"tam", "trendyol", "411", "", "Çöp Poşeti", "Temizlik > Çöp Poşeti", false},
		{"pazaryeri boş", "", "411", "", "Çöp Poşeti", "X", true},
		{"kimlik boş", "trendyol", "", "", "Çöp Poşeti", "X", true},
		{"ad boş", "trendyol", "411", "", "   ", "X", true},
		{"yol boş", "trendyol", "411", "", "Çöp Poşeti", "  ", true},
		{"kendi üstü", "trendyol", "411", "411", "Çöp Poşeti", "X", true},
		{"üstü var", "trendyol", "411", "40", "Çöp Poşeti", "Temizlik > Çöp Poşeti", false},
	}

	for _, d := range table {
		t.Run(d.name, func(t *testing.T) {
			_, err := domain.NewSourceCategory(d.marketplace, d.externalID, d.parent,
				d.categoryName, d.path, true)
			if d.wantErr && err == nil {
				t.Fatalf("hata bekleniyordu, gelmedi")
			}
			if !d.wantErr && err != nil {
				t.Fatalf("beklenmeyen hata: %v", err)
			}
		})
	}
}

// Uç kategori ile üst kategori ayrımı ve kök tespiti.
func TestSourceCategoryLeafAndRoot(t *testing.T) {
	t.Parallel()

	root, err := domain.NewSourceCategory("trendyol", "40", "", "Temizlik", "Temizlik", false)
	if err != nil {
		t.Fatalf("kök kurulamadı: %v", err)
	}
	if !root.Root() {
		t.Fatalf("üstü olmayan kategori kök sayılmadı")
	}
	if root.Leaf {
		t.Fatalf("altında kategori olan düğüm uç sayıldı")
	}

	leaf, err := domain.NewSourceCategory("trendyol", "411", "40", "Çöp Poşeti",
		"Temizlik > Çöp Poşeti", true)
	if err != nil {
		t.Fatalf("uç kurulamadı: %v", err)
	}
	if leaf.Root() {
		t.Fatalf("üstü olan kategori kök sayıldı")
	}
	if !leaf.Leaf {
		t.Fatalf("uç kategori uç sayılmadı")
	}

	segments := leaf.PathSegments()
	if len(segments) != 2 || segments[0] != "Temizlik" || segments[1] != "Çöp Poşeti" {
		t.Fatalf("yol parçaları beklenenden farklı: %#v", segments)
	}
}

// Yol kurulurken kökte ayraç eklenmiyor.
func TestBuildCategoryPathOmitsSeparatorAtRoot(t *testing.T) {
	t.Parallel()

	if got := domain.BuildCategoryPath("", "Temizlik"); got != "Temizlik" {
		t.Fatalf("kök yolu: %q", got)
	}
	if got := domain.BuildCategoryPath("Temizlik", "Çöp Poşeti"); got != "Temizlik > Çöp Poşeti" {
		t.Fatalf("alt yol: %q", got)
	}
}

// mapping, testlerde eşleşme kurmayı kısaltır.
func mapping(in domain.CategoryMappingInput) domain.CategoryMapping {
	m, err := domain.NewCategoryMapping(in)
	if err != nil {
		panic("test verisi geçersiz: " + err.Error())
	}
	return m
}

// resolvedTo, verilen pazaryerine kesin eşleşen koşulsuz bir satır kurar.
func resolvedTo(marketplace, targetID string) domain.CategoryMapping {
	return mapping(domain.CategoryMappingInput{
		SourceMarketplace: "trendyol", SourceExternalID: "394",
		TargetMarketplace: marketplace, TargetExternalID: targetID,
		TargetName: "Şapka", TargetPath: "Giyim > Şapka",
	})
}

// conditionalTo, bir öznitelik değerine bağlı satır kurar.
func conditionalTo(marketplace, targetID string, valueID int64,
	valueName string, status domain.CategoryMappingStatus) domain.CategoryMapping {

	return mapping(domain.CategoryMappingInput{
		SourceMarketplace: "trendyol", SourceExternalID: "394",
		TargetMarketplace: marketplace, TargetExternalID: targetID,
		TargetName: "Şapka " + valueName, TargetPath: "Giyim > Şapka " + valueName,
		AttributeID: 343, AttributeName: "Cinsiyet",
		AttributeValueID: valueID, AttributeValueName: valueName,
		Status: string(status),
	})
}

// Eşleşme kendi pazaryerine kurulamıyor.
func TestNewCategoryMappingRejectsSameMarketplace(t *testing.T) {
	t.Parallel()

	_, err := domain.NewCategoryMapping(domain.CategoryMappingInput{
		SourceMarketplace: "trendyol", SourceExternalID: "411",
		TargetMarketplace: "trendyol", TargetExternalID: "412",
		TargetName: "X", TargetPath: "Y",
	})
	if err == nil {
		t.Fatalf("kendi pazaryerine eşleşme kabul edildi")
	}

	_, err = domain.NewCategoryMapping(domain.CategoryMappingInput{
		SourceMarketplace: "trendyol", SourceExternalID: "411",
		TargetMarketplace: "hepsiburada", TargetExternalID: "1234",
		TargetName: "Çöp Poşeti", TargetPath: "Ev > Temizlik > Çöp Poşeti",
	})
	if err != nil {
		t.Fatalf("geçerli eşleşme reddedildi: %v", err)
	}
}

// Yanlış kurulmuş eşleşme yapıcıdan geçmiyor (ADR-0046 §1, §3).
func TestNewCategoryMappingRejectsMalformedRows(t *testing.T) {
	t.Parallel()

	base := domain.CategoryMappingInput{
		SourceMarketplace: "trendyol", SourceExternalID: "394",
		TargetMarketplace: "hepsiburada", TargetExternalID: "1",
		TargetName: "Şapka", TargetPath: "Giyim > Şapka",
	}

	cases := []struct {
		name  string
		build func(domain.CategoryMappingInput) domain.CategoryMappingInput
	}{
		{"bilinmeyen durum", func(in domain.CategoryMappingInput) domain.CategoryMappingInput {
			in.Status = "belkide"
			return in
		}},
		{"default saklanamaz", func(in domain.CategoryMappingInput) domain.CategoryMappingInput {
			in.Status = string(domain.MappingDefault)
			return in
		}},
		{"unmapped saklanamaz", func(in domain.CategoryMappingInput) domain.CategoryMappingInput {
			in.Status = string(domain.MappingUnmapped)
			return in
		}},
		{"hedefsiz kesin eşleşme", func(in domain.CategoryMappingInput) domain.CategoryMappingInput {
			in.TargetExternalID = ""
			return in
		}},
		{"öznitelik kimliği var değer yok", func(in domain.CategoryMappingInput) domain.CategoryMappingInput {
			in.AttributeID = 343
			in.AttributeName = "Cinsiyet"
			return in
		}},
		{"değer var öznitelik kimliği yok", func(in domain.CategoryMappingInput) domain.CategoryMappingInput {
			in.AttributeValueID = 4294
			return in
		}},
		{"koşullu satırda öznitelik adı yok", func(in domain.CategoryMappingInput) domain.CategoryMappingInput {
			in.AttributeID = 343
			in.AttributeValueID = 4294
			return in
		}},
		{"eksi öznitelik kimliği", func(in domain.CategoryMappingInput) domain.CategoryMappingInput {
			in.AttributeID = -1
			in.AttributeValueID = -1
			in.AttributeName = "Cinsiyet"
			return in
		}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := domain.NewCategoryMapping(tc.build(base)); err == nil {
				t.Fatalf("kabul edildi")
			}
		})
	}
}

// Hedefi boş satır yalnız karşılığı olmayan ve elle seçilecek durumlarda
// kabul ediliyor; ad ve yol temizleniyor.
func TestNewCategoryMappingAllowsEmptyTargetOnlyWhenNotResolved(t *testing.T) {
	t.Parallel()

	for _, status := range []domain.CategoryMappingStatus{
		domain.MappingUnavailable, domain.MappingManual,
	} {
		m, err := domain.NewCategoryMapping(domain.CategoryMappingInput{
			SourceMarketplace: "trendyol", SourceExternalID: "394",
			TargetMarketplace: "hepsiburada",
			TargetName:        "sızmamalı", TargetPath: "sızmamalı",
			Status: string(status),
		})
		if err != nil {
			t.Fatalf("%s hedefsiz reddedildi: %v", status, err)
		}
		if m.TargetName != "" || m.TargetPath != "" {
			t.Fatalf("%s satırında ad/yol temizlenmedi: %#v", status, m)
		}
	}
}

// Durum yazılmazsa kesin sayılıyor: koşulsuz satırların çoğu kesin.
func TestNewCategoryMappingDefaultsToResolved(t *testing.T) {
	t.Parallel()

	m := resolvedTo("hepsiburada", "1234")
	if m.Status != domain.MappingResolved {
		t.Fatalf("durum kesin sayılmadı: %s", m.Status)
	}
	if m.Conditional() {
		t.Fatalf("öznitelik verilmeden koşullu sayıldı")
	}
}

// Eşleşmesi olmayan pazaryeri de listede dönüyor, sırası korunuyor.
func TestResolveCategoryMappingsIncludeUnmapped(t *testing.T) {
	t.Parallel()

	requested := []string{"hepsiburada", "n11", "pazarama"}
	views, err := domain.ResolveCategoryMappings(requested,
		[]domain.CategoryMapping{resolvedTo("hepsiburada", "1234")}, nil, "")
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	if len(views) != 3 {
		t.Fatalf("istenen pazaryeri sayısı kadar satır dönmedi: %d", len(views))
	}
	for i, v := range views {
		if v.Marketplace != requested[i] {
			t.Fatalf("%d. satır sırası bozuk: %s", i, v.Marketplace)
		}
	}
	if !views[0].Matched || views[0].ExternalID != "1234" {
		t.Fatalf("eşleşen pazaryeri eşleşmemiş döndü: %#v", views[0])
	}
	if views[0].Status != domain.MappingResolved {
		t.Fatalf("koşulsuz tek satır kesin sayılmadı: %s", views[0].Status)
	}

	// HİÇ SATIRI OLMAYAN PAZARYERİ unmapped: "cevap bilinmiyor".
	for _, v := range views[1:] {
		if v.Matched {
			t.Fatalf("eşleşmeyen pazaryeri eşleşmiş döndü: %#v", v)
		}
		if v.Status != domain.MappingUnmapped {
			t.Fatalf("satırsız pazaryeri unmapped değil: %s", v.Status)
		}
		if v.ExternalID != "" || v.Path != "" {
			t.Fatalf("eşleşmeyen satırda alan dolu: %#v", v)
		}
	}
}

// HEDEFİ BOŞ SATIR ile HİÇ SATIR OLMAMASI AYRI ŞEYLER (ADR-0046 §5).
func TestResolveCategoryMappingsSeparatesUnavailableFromUnmapped(t *testing.T) {
	t.Parallel()

	unavailable := mapping(domain.CategoryMappingInput{
		SourceMarketplace: "trendyol", SourceExternalID: "394",
		TargetMarketplace: "hepsiburada",
		Status:            string(domain.MappingUnavailable),
	})

	views, err := domain.ResolveCategoryMappings(
		[]string{"hepsiburada", "n11"},
		[]domain.CategoryMapping{unavailable}, nil, "")
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	if views[0].Status != domain.MappingUnavailable {
		t.Fatalf("karşılığı olmadığı bilinen satır: %s", views[0].Status)
	}
	if views[1].Status != domain.MappingUnmapped {
		t.Fatalf("hiç satırı olmayan pazaryeri: %s", views[1].Status)
	}
	if views[0].Status == views[1].Status {
		t.Fatalf("iki durum ayırt edilemiyor")
	}
	// İkisi de eşleşmemiş sayılıyor ama sebepleri ayrı.
	if views[0].Matched || views[1].Matched {
		t.Fatalf("hedefsiz satır eşleşmiş sayıldı")
	}
}

// Öznitelik değeri bilindiğinde koşullu satır kazanıyor (ADR-0046 §2).
func TestResolveCategoryMappingsConditionalWinsWhenValueKnown(t *testing.T) {
	t.Parallel()

	rows := []domain.CategoryMapping{
		resolvedTo("hepsiburada", "varsayilan"),
		conditionalTo("hepsiburada", "erkek-hedef", 4294, "Erkek",
			domain.MappingResolved),
		conditionalTo("hepsiburada", "kadin-hedef", 4295, "Kadın",
			domain.MappingResolved),
	}

	views, err := domain.ResolveCategoryMappings([]string{"hepsiburada"}, rows,
		map[int64]int64{343: 4295}, "")
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if views[0].ExternalID != "kadin-hedef" {
		t.Fatalf("değere uyan satır kazanmadı: %#v", views[0])
	}
	if views[0].Status != domain.MappingResolved {
		t.Fatalf("değer bilinince durum kesin olmalı: %s", views[0].Status)
	}
	if views[0].RequiredAttribute != "" {
		t.Fatalf("değer bilinirken öznitelik isteniyor: %q",
			views[0].RequiredAttribute)
	}
}

// Değer gelmezse varsayılan dönüyor ve DEFAULT olarak işaretleniyor.
//
// Bu testin kırılması, sistemin varsayılanı kesin cevap gibi göstermesi
// demek; ADR-0046'nın yazılma sebebi tam olarak bu.
func TestResolveCategoryMappingsMarksDefaultWhenValueMissing(t *testing.T) {
	t.Parallel()

	rows := []domain.CategoryMapping{
		resolvedTo("hepsiburada", "varsayilan"),
		conditionalTo("hepsiburada", "erkek-hedef", 4294, "Erkek",
			domain.MappingResolved),
	}

	views, err := domain.ResolveCategoryMappings([]string{"hepsiburada"}, rows,
		nil, "")
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if views[0].ExternalID != "varsayilan" {
		t.Fatalf("varsayılan dönmedi: %#v", views[0])
	}
	if views[0].Status != domain.MappingDefault {
		t.Fatalf("varsayılan kesin gibi döndü: %s", views[0].Status)
	}
	if views[0].RequiredAttribute != "Cinsiyet" {
		t.Fatalf("beklenen öznitelik yazılmadı: %q", views[0].RequiredAttribute)
	}
}

// Koşullu satırı OLMAYAN kategoride koşulsuz satır KESİN kalıyor.
func TestResolveCategoryMappingsKeepsResolvedWithoutConditionalRows(t *testing.T) {
	t.Parallel()

	views, err := domain.ResolveCategoryMappings([]string{"hepsiburada"},
		[]domain.CategoryMapping{resolvedTo("hepsiburada", "1234")}, nil, "")
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if views[0].Status != domain.MappingDefault && views[0].Status != domain.MappingResolved {
		t.Fatalf("beklenmeyen durum: %s", views[0].Status)
	}
	if views[0].Status != domain.MappingResolved {
		t.Fatalf("koşullu satırı olmayan kategoride durum kesin olmalı: %s",
			views[0].Status)
	}
	if views[0].RequiredAttribute != "" {
		t.Fatalf("koşulsuz kategoride öznitelik isteniyor")
	}
}

// Kaynağın sunmadığı değer verilirse eşleşme dönülmüyor, hata veriliyor.
//
// VARSAYILANA DÜŞÜLMÜYOR: düşülseydi yanlış kategoriye sessizce ilan
// açılırdı.
func TestResolveCategoryMappingsRejectsValueNotOffered(t *testing.T) {
	t.Parallel()

	rows := []domain.CategoryMapping{
		resolvedTo("hepsiburada", "varsayilan"),
		conditionalTo("hepsiburada", "erkek-hedef", 4294, "Erkek",
			domain.MappingResolved),
	}

	_, err := domain.ResolveCategoryMappings([]string{"hepsiburada"}, rows,
		map[int64]int64{343: 9999}, "")
	if err == nil {
		t.Fatalf("sunulmayan değer kabul edildi")
	}
}

// Unisex gibi karşılığı olmayan değer, değeri bilinse bile unavailable
// dönüyor.
func TestResolveCategoryMappingsReportsUnavailableValue(t *testing.T) {
	t.Parallel()

	rows := []domain.CategoryMapping{
		resolvedTo("hepsiburada", "varsayilan"),
		conditionalTo("hepsiburada", "erkek-hedef", 4294, "Erkek",
			domain.MappingResolved),
		mapping(domain.CategoryMappingInput{
			SourceMarketplace: "trendyol", SourceExternalID: "394",
			TargetMarketplace: "hepsiburada",
			AttributeID:       343, AttributeName: "Cinsiyet",
			AttributeValueID: 4296, AttributeValueName: "Unisex",
			Status: string(domain.MappingUnavailable),
		}),
	}

	views, err := domain.ResolveCategoryMappings([]string{"hepsiburada"}, rows,
		map[int64]int64{343: 4296}, "")
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if views[0].Status != domain.MappingUnavailable {
		t.Fatalf("karşılığı olmayan değer: %s", views[0].Status)
	}
	if views[0].Matched {
		t.Fatalf("hedefi olmayan satır eşleşmiş sayıldı")
	}
}

// Uyarı metni her satıra iliştiriliyor ve eşleşmeyi değiştirmiyor
// (ADR-0046 §4).
func TestResolveCategoryMappingsAttachesNoteWithoutChangingStatus(t *testing.T) {
	t.Parallel()

	const note = "N11 puzzle'ı parça sayısına göre bölüyor; kontrol edin."

	views, err := domain.ResolveCategoryMappings(
		[]string{"hepsiburada", "n11"},
		[]domain.CategoryMapping{resolvedTo("hepsiburada", "1234")}, nil, note)
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	for _, v := range views {
		if v.Note != note {
			t.Fatalf("%s satırına uyarı iliştirilmedi: %q", v.Marketplace, v.Note)
		}
	}
	// KESİN EŞLEŞMEDE DE UYARI GELİYOR ama durum değişmiyor.
	if views[0].Status != domain.MappingResolved {
		t.Fatalf("uyarı durumu değiştirdi: %s", views[0].Status)
	}
}

// Koşulsuz satırı olmayan koşullu kategoride gösterilecek varsayılan yok:
// kullanıcı seçmek zorunda.
func TestResolveCategoryMappingsFallsBackToManualWithoutDefaultRow(t *testing.T) {
	t.Parallel()

	rows := []domain.CategoryMapping{
		conditionalTo("hepsiburada", "erkek-hedef", 4294, "Erkek",
			domain.MappingResolved),
	}

	views, err := domain.ResolveCategoryMappings([]string{"hepsiburada"}, rows,
		nil, "")
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if views[0].Status != domain.MappingManual {
		t.Fatalf("varsayılansız koşullu kategori: %s", views[0].Status)
	}
	if views[0].RequiredAttribute != "Cinsiyet" {
		t.Fatalf("beklenen öznitelik yazılmadı: %q", views[0].RequiredAttribute)
	}
}

// Uyarı metni boş bırakılamıyor; kaynak alanları zorunlu.
func TestNewCategoryMappingNoteValidates(t *testing.T) {
	t.Parallel()

	if _, err := domain.NewCategoryMappingNote("trendyol", "828", "   "); err == nil {
		t.Fatalf("boş uyarı kabul edildi")
	}
	if _, err := domain.NewCategoryMappingNote("", "828", "metin"); err == nil {
		t.Fatalf("pazaryerisiz uyarı kabul edildi")
	}
	if _, err := domain.NewCategoryMappingNote("trendyol", "", "metin"); err == nil {
		t.Fatalf("kategorisiz uyarı kabul edildi")
	}
	n, err := domain.NewCategoryMappingNote("trendyol", "828", "  metin  ")
	if err != nil {
		t.Fatalf("geçerli uyarı reddedildi: %v", err)
	}
	if n.Note != "metin" {
		t.Fatalf("uyarı kırpılmadı: %q", n.Note)
	}
}

// Değişim türü denetimi ve ad alanlarının tutarlılığı.
func TestNewCategoryChangeValidatesKindAndNames(t *testing.T) {
	t.Parallel()

	if _, err := domain.NewCategoryChange("trendyol", "411", "silindi", "X", "", ""); err == nil {
		t.Fatalf("geçersiz değişim türü kabul edildi")
	}
	if _, err := domain.NewCategoryChange("trendyol", "411", domain.CategoryRenamed, "X", "Eski", ""); err == nil {
		t.Fatalf("yeni adı olmayan ad değişikliği kabul edildi")
	}
	if _, err := domain.NewCategoryChange("trendyol", "411", domain.CategoryRenamed, "X", "", "Yeni"); err == nil {
		t.Fatalf("eski adı olmayan ad değişikliği kabul edildi")
	}
	if _, err := domain.NewCategoryChange("trendyol", "411", domain.CategoryAdded, "X", "", "Ad"); err == nil {
		t.Fatalf("ad taşıyan ekleme kabul edildi")
	}
	if _, err := domain.NewCategoryChange("trendyol", "411", domain.CategoryAdded, "", "", ""); err == nil {
		t.Fatalf("yolu olmayan kayıt kabul edildi")
	}
	if _, err := domain.NewCategoryChange("trendyol", "411", domain.CategoryRenamed, "X", "Eski", "Yeni"); err != nil {
		t.Fatalf("geçerli ad değişikliği reddedildi: %v", err)
	}
}

// İlk çekimde defter yazılmıyor: boş eski ağaç "hiçbiri yoktu" demek değil.
func TestDiffCategoryTreeEmptyOnFirstFetch(t *testing.T) {
	t.Parallel()

	updated := []domain.SourceCategory{
		{Marketplace: "trendyol", ExternalID: "40", Name: "Temizlik", Path: "Temizlik"},
		{Marketplace: "trendyol", ExternalID: "411", Name: "Çöp Poşeti", Path: "Temizlik > Çöp Poşeti", Leaf: true},
	}

	changes, err := domain.DiffCategoryTree(nil, updated)
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if len(changes) != 0 {
		t.Fatalf("ilk çekimde %d değişiklik yazıldı", len(changes))
	}
}

// Üç değişim türü de bulunuyor; değişiklik yoksa defter boş kalıyor.
func TestDiffCategoryTreeDetectsAllChangeKinds(t *testing.T) {
	t.Parallel()

	old := []domain.SourceCategory{
		{Marketplace: "trendyol", ExternalID: "40", Name: "Temizlik", Path: "Temizlik"},
		{Marketplace: "trendyol", ExternalID: "411", Name: "Çöp Poşeti", Path: "Temizlik > Çöp Poşeti", Leaf: true},
		{Marketplace: "trendyol", ExternalID: "412", Name: "Bulaşık Süngeri", Path: "Temizlik > Bulaşık Süngeri", Leaf: true},
	}

	// 411 adı değişti, 412 silindi, 413 eklendi.
	updated := []domain.SourceCategory{
		{Marketplace: "trendyol", ExternalID: "40", Name: "Temizlik", Path: "Temizlik"},
		{Marketplace: "trendyol", ExternalID: "411", Name: "Çöp Torbası", Path: "Temizlik > Çöp Torbası", Leaf: true},
		{Marketplace: "trendyol", ExternalID: "413", Name: "Deterjan", Path: "Temizlik > Deterjan", Leaf: true},
	}

	changes, err := domain.DiffCategoryTree(old, updated)
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if len(changes) != 3 {
		t.Fatalf("üç değişiklik bekleniyordu, %d geldi: %#v", len(changes), changes)
	}

	counter := map[domain.CategoryChangeKind]int{}
	for _, f := range changes {
		counter[f.Kind]++
		if f.Kind == domain.CategoryRenamed {
			if f.OldName != "Çöp Poşeti" || f.NewName != "Çöp Torbası" {
				t.Fatalf("ad değişikliği iki adı taşımıyor: %#v", f)
			}
		}
		if f.Kind == domain.CategoryRemoved && f.CategoryPath != "Temizlik > Bulaşık Süngeri" {
			t.Fatalf("silinen kaydın yolu yanlış: %q", f.CategoryPath)
		}
	}
	for _, kind := range domain.AllCategoryChangeKinds {
		if counter[kind] != 1 {
			t.Fatalf("%q türünden %d kayıt var", kind, counter[kind])
		}
	}

	// Değişiklik yoksa defter boş.
	same, err := domain.DiffCategoryTree(old, old)
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if len(same) != 0 {
		t.Fatalf("değişiklik yokken %d kayıt yazıldı", len(same))
	}
}

// HEDEFİ AĞAÇTA BULUNMAYAN EŞLEŞME KIRIK SAYILIYOR (ADR-0047 §4).
//
// Bu testin kırılması, hedef pazaryerinden silinmiş bir kategorinin
// ekranda hâlâ kesin eşleşme gibi görünmesi demek; hata ancak ilan
// açılırken, sebebinden günler sonra çıkardı.
func TestMarkBrokenTargetsFlagsMissingTarget(t *testing.T) {
	t.Parallel()

	views, err := domain.ResolveCategoryMappings(
		[]string{"hepsiburada", "n11"},
		[]domain.CategoryMapping{
			resolvedTo("hepsiburada", "duran"),
			resolvedTo("n11", "silinen"),
		}, nil, "")
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	// n11'in hedefi ağaçta yok.
	known := map[string]bool{
		domain.TargetKey("hepsiburada", "duran"): true,
	}
	verified := map[string]bool{"hepsiburada": true, "n11": true}
	marked := domain.MarkBrokenTargets(views, known, verified)

	byMarketplace := map[string]domain.CategoryMappingView{}
	for _, v := range marked {
		byMarketplace[v.Marketplace] = v
	}

	if byMarketplace["hepsiburada"].Status != domain.MappingResolved {
		t.Fatalf("duran hedef bozuldu: %s",
			byMarketplace["hepsiburada"].Status)
	}
	if byMarketplace["n11"].Status != domain.MappingBroken {
		t.Fatalf("silinen hedef kırık sayılmadı: %s",
			byMarketplace["n11"].Status)
	}
	if byMarketplace["n11"].Matched {
		t.Fatalf("kırık eşleşme eşleşmiş sayıldı")
	}

	// EŞLEŞME SİLİNMİYOR: satır listede duruyor ve hedef kimliği
	// korunuyor. Hedef geri gelirse eşleşme kendiliğinden düzeliyor.
	if byMarketplace["n11"].ExternalID != "silinen" {
		t.Fatalf("kırık eşleşmenin hedefi silindi: %#v",
			byMarketplace["n11"])
	}
}

// HEDEFİ ZATEN BOŞ OLAN SATIR KIRIK SAYILMIYOR.
//
// unavailable "bu değerin karşılığı hiç olmadı", broken "vardı ve
// kayboldu" demek. İkisini karıştırmak, hiç kurulmamış bir eşleşmenin
// bozulduğunu iddia etmek olurdu.
func TestMarkBrokenTargetsIgnoresEmptyTargets(t *testing.T) {
	t.Parallel()

	unavailable := mapping(domain.CategoryMappingInput{
		SourceMarketplace: "trendyol", SourceExternalID: "394",
		TargetMarketplace: "hepsiburada",
		Status:            string(domain.MappingUnavailable),
	})

	views, err := domain.ResolveCategoryMappings(
		[]string{"hepsiburada", "n11"},
		[]domain.CategoryMapping{unavailable}, nil, "")
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	// Hiçbir hedef bilinmiyor; yine de ikisi de kırık sayılmamalı.
	marked := domain.MarkBrokenTargets(views, map[string]bool{},
		map[string]bool{"hepsiburada": true, "n11": true})
	for _, v := range marked {
		if v.Status == domain.MappingBroken {
			t.Fatalf("hedefi olmayan satır kırık sayıldı: %#v", v)
		}
	}
}

// AĞACI HİÇ ÇEKİLMEMİŞ PAZARYERİ KIRIK SAYILMIYOR (ADR-0047 §3).
//
// Bu testin kırılması, bağlantısı olmadığı ya da servisi cevap vermediği
// için ağacı boş kalan bir pazaryerinin BÜTÜN eşleşmelerinin ekranda
// silinmiş görünmesi demek. Kullanıcı elindeki eşleşmeleri kaybettiğini
// sanıp yeniden kurmaya kalkardı; oysa kaybolan bir şey yok, yalnız o
// pazaryerinin ağacı henüz çekilmedi.
func TestMarkBrokenTargetsSkipsUnfetchedMarketplace(t *testing.T) {
	t.Parallel()

	views, err := domain.ResolveCategoryMappings(
		[]string{"hepsiburada", "n11"},
		[]domain.CategoryMapping{
			resolvedTo("hepsiburada", "duran"),
			resolvedTo("n11", "bilinmiyor"),
		}, nil, "")
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	// Yalnız Hepsiburada ağacı çekilmiş; n11 tablosu boş.
	known := map[string]bool{
		domain.TargetKey("hepsiburada", "duran"): true,
	}
	marked := domain.MarkBrokenTargets(views, known,
		map[string]bool{"hepsiburada": true})

	for _, v := range marked {
		if v.Marketplace != "n11" {
			continue
		}
		if v.Status == domain.MappingBroken {
			t.Fatalf("ağacı çekilmemiş pazaryeri kırık sayıldı: %#v", v)
		}
		if !v.Matched {
			t.Fatalf("ağacı çekilmemiş pazaryerinin eşleşmesi " +
				"eşleşmemiş sayıldı")
		}
	}
}

// TargetsOf, sorulacak hedefleri pazaryerine göre topluyor ve tekrarı
// eliyor.
func TestTargetsOfGroupsByMarketplaceWithoutDuplicates(t *testing.T) {
	t.Parallel()

	views := []domain.CategoryMappingView{
		{Marketplace: "hepsiburada", ExternalID: "a"},
		{Marketplace: "hepsiburada", ExternalID: "a"},
		{Marketplace: "hepsiburada", ExternalID: "b"},
		{Marketplace: "n11", ExternalID: "c"},
		// Hedefi boş olan sorulmuyor.
		{Marketplace: "pazarama", ExternalID: ""},
	}

	got := domain.TargetsOf(views)
	if len(got["hepsiburada"]) != 2 {
		t.Fatalf("tekrar elenmedi: %#v", got["hepsiburada"])
	}
	if len(got["n11"]) != 1 {
		t.Fatalf("n11 hedefi eksik: %#v", got["n11"])
	}
	if _, found := got["pazarama"]; found {
		t.Fatalf("hedefi boş pazaryeri sorulacaklara girdi")
	}
}

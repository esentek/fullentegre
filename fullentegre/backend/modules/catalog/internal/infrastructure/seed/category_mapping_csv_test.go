// ROL:     DRIVEN ADAPTER
//          Kategori eşleşme CSV okuyucusunun testi.
// KALIP:   -

// ROL:     DRIVEN ADAPTER
//          Eşleşme dosyası okuyucusunun testi.
// KALIP:   -

package seed_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fullentegre/modules/catalog/internal/domain"
	"fullentegre/modules/catalog/internal/infrastructure/seed"
)

const title = "source_marketplace,source_external_id,target_marketplace," +
	"target_external_id,target_name,target_path\n"

// Geçerli dosya okunuyor ve alanlar yerine oturuyor.
func TestReadsValidFile(t *testing.T) {
	t.Parallel()

	content := title +
		"trendyol,411,hepsiburada,1234,Çöp Poşeti,Ev > Temizlik > Çöp Poşeti\n" +
		"trendyol,411,n11,5678,Çöp Torbası,Temizlik > Çöp Torbası\n"

	mappings, err := seed.ReadCategoryMappings(strings.NewReader(content))
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if len(mappings) != 2 {
		t.Fatalf("iki satır bekleniyordu, %d geldi", len(mappings))
	}

	first := mappings[0]
	if first.SourceMarketplace != domain.MarketplaceTrendyol ||
		first.SourceExternalID != "411" ||
		first.TargetMarketplace != domain.MarketplaceHepsiburada ||
		first.TargetExternalID != "1234" ||
		first.TargetName != "Çöp Poşeti" ||
		first.TargetPath != "Ev > Temizlik > Çöp Poşeti" {
		t.Fatalf("alanlar yerine oturmadı: %#v", first)
	}
}

// KOLON SIRASI DEĞİŞSE DE OKUNUYOR: ada bakılıyor, yere değil.
func TestReadsColumnsByName(t *testing.T) {
	t.Parallel()

	content := "target_path,target_name,target_external_id," +
		"target_marketplace,source_external_id,source_marketplace\n" +
		"Ev > Temizlik,Çöp Poşeti,1234,hepsiburada,411,trendyol\n"

	mappings, err := seed.ReadCategoryMappings(strings.NewReader(content))
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if len(mappings) != 1 {
		t.Fatalf("bir satır bekleniyordu, %d geldi", len(mappings))
	}
	if mappings[0].SourceExternalID != "411" ||
		mappings[0].TargetName != "Çöp Poşeti" {
		t.Fatalf("kolonlar karıştı: %#v", mappings[0])
	}
}

// BOZUK SATIR OKUMANIN TAMAMINI DÜŞÜRÜYOR ve satır numarasını söylüyor.
func TestMalformedRowFailsWholeRead(t *testing.T) {
	t.Parallel()

	table := []struct {
		name       string
		content    string
		searchText string
	}{
		{
			"hedef adı boş",
			title +
				"trendyol,411,hepsiburada,1234,Çöp Poşeti,Ev > Temizlik\n" +
				"trendyol,412,n11,5678,   ,Temizlik > Sünger\n",
			"3. satır",
		},
		{
			"kendi pazaryerine eşleşme",
			title + "trendyol,411,trendyol,412,X,Y\n",
			"2. satır",
		},
		{
			"tanınmayan hedef pazaryeri",
			title + "trendyol,411,amazon,1234,X,Y\n",
			"2. satır",
		},
		{
			"kolon eksik",
			"source_marketplace,source_external_id\ntrendyol,411\n",
			"kolonu yok",
		},
		{
			"dosya boş",
			"",
			"boş",
		},
		{
			"başlık var satır yok",
			title,
			"satır yok",
		},
	}

	for _, d := range table {
		t.Run(d.name, func(t *testing.T) {
			_, err := seed.ReadCategoryMappings(strings.NewReader(d.content))
			if err == nil {
				t.Fatalf("bozuk dosya kabul edildi")
			}
			if !strings.Contains(err.Error(), d.searchText) {
				t.Fatalf("hata nereye bakılacağını söylemiyor: %v", err)
			}
		})
	}
}

// TEKRARLANAN ÇİFTTE SON SATIR KAZANIYOR.
//
// Veritabanı kısıtı aynı çifti reddederdi; dosyada düzeltilmiş bir satır
// olması hata değil.
func TestLastRowWinsForDuplicatePair(t *testing.T) {
	t.Parallel()

	content := title +
		"trendyol,411,hepsiburada,1111,Eski Ad,Eski > Yol\n" +
		"trendyol,411,n11,5678,Çöp Torbası,Temizlik > Çöp Torbası\n" +
		"trendyol,411,hepsiburada,2222,Yeni Ad,Yeni > Yol\n"

	mappings, err := seed.ReadCategoryMappings(strings.NewReader(content))
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if len(mappings) != 2 {
		t.Fatalf("iki satır bekleniyordu, %d geldi: %#v", len(mappings), mappings)
	}

	for _, m := range mappings {
		if m.TargetMarketplace != domain.MarketplaceHepsiburada {
			continue
		}
		if m.TargetExternalID != "2222" || m.TargetName != "Yeni Ad" {
			t.Fatalf("son satır kazanmadı: %#v", m)
		}
	}
}

// Depodaki örnek dosya gerçekten okunabiliyor.
//
// Biçim belgesi ile örnek dosya ayrışırsa bu test kırmızı yanıyor.
func TestReadsSampleFile(t *testing.T) {
	t.Parallel()

	path := filepath.Join("..", "..", "..", "seed", "ornek_eslesme.csv")
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("örnek dosya açılamadı: %v", err)
	}
	defer func() { _ = f.Close() }()

	mappings, err := seed.ReadCategoryMappings(f)
	if err != nil {
		t.Fatalf("örnek dosya okunamadı: %v", err)
	}
	if len(mappings) == 0 {
		t.Fatalf("örnek dosyadan satır gelmedi")
	}
	for _, m := range mappings {
		if m.SourceMarketplace != domain.MarketplaceTrendyol {
			t.Fatalf("örnek dosyada kaynak Trendyol değil: %#v", m)
		}
	}
}

// KOŞULLU EŞLEŞME KOLONLARI OKUNUYOR (ADR-0046 §1).
func TestReadsConditionalColumns(t *testing.T) {
	t.Parallel()

	const data = "source_marketplace,source_external_id,target_marketplace," +
		"target_external_id,target_name,target_path," +
		"attribute_id,attribute_name,attribute_value_id," +
		"attribute_value_name,status\n" +
		"trendyol,394,hepsiburada,varsayilan,Şapka,Giyim > Şapka,0,,0,,resolved\n" +
		"trendyol,394,hepsiburada,erkek,Erkek Şapka,Giyim > Erkek,343,Cinsiyet,4294,Erkek,resolved\n" +
		"trendyol,394,hepsiburada,,,,343,Cinsiyet,4296,Unisex,unavailable\n"

	rows, err := seed.ReadCategoryMappings(strings.NewReader(data))
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if len(rows) != 3 {
		t.Fatalf("üç satır bekleniyordu: %#v", rows)
	}

	if rows[0].Conditional() {
		t.Fatalf("sıfır kimlikli satır koşullu sayıldı: %#v", rows[0])
	}
	if rows[1].AttributeID != 343 || rows[1].AttributeValueID != 4294 {
		t.Fatalf("öznitelik okunmadı: %#v", rows[1])
	}
	if rows[1].AttributeName != "Cinsiyet" {
		t.Fatalf("öznitelik adı okunmadı: %q", rows[1].AttributeName)
	}
	// HEDEFİ BOŞ SATIR KABUL EDİLİYOR ama yalnız kesin olmayan durumda.
	if rows[2].Status != domain.MappingUnavailable {
		t.Fatalf("durum okunmadı: %s", rows[2].Status)
	}
	if rows[2].TargetExternalID != "" {
		t.Fatalf("boş hedef dolu geldi: %q", rows[2].TargetExternalID)
	}
}

// KOŞULLU KOLONLAR ZORUNLU DEĞİL: altı kolonlu dosya koşulsuz ve kesin
// satırlar üretiyor.
func TestConditionalColumnsAreOptional(t *testing.T) {
	t.Parallel()

	const data = "source_marketplace,source_external_id,target_marketplace," +
		"target_external_id,target_name,target_path\n" +
		"trendyol,411,hepsiburada,1234,Çöp Poşeti,Ev > Çöp Poşeti\n"

	rows, err := seed.ReadCategoryMappings(strings.NewReader(data))
	if err != nil {
		t.Fatalf("altı kolonlu dosya reddedildi: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("bir satır bekleniyordu: %#v", rows)
	}
	if rows[0].Conditional() {
		t.Fatalf("kolonsuz satır koşullu sayıldı")
	}
	if rows[0].Status != domain.MappingResolved {
		t.Fatalf("kolonsuz satır kesin sayılmadı: %s", rows[0].Status)
	}
}

// AYNI KATEGORİNİN FARKLI DEĞERLERİ AYRI SATIR KALIYOR.
//
// Tekilleştirme anahtarına öznitelik girmeseydi koşullu satırlar birbirini
// ezerdi ve dosyadan tek satır okunurdu.
func TestDuplicateKeyIncludesAttributeValue(t *testing.T) {
	t.Parallel()

	const data = "source_marketplace,source_external_id,target_marketplace," +
		"target_external_id,target_name,target_path," +
		"attribute_id,attribute_name,attribute_value_id," +
		"attribute_value_name,status\n" +
		"trendyol,394,hepsiburada,erkek,Erkek,Giyim > Erkek,343,Cinsiyet,4294,Erkek,resolved\n" +
		"trendyol,394,hepsiburada,kadin,Kadın,Giyim > Kadın,343,Cinsiyet,4295,Kadın,resolved\n"

	rows, err := seed.ReadCategoryMappings(strings.NewReader(data))
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("iki ayrı değer tek satıra indi: %#v", rows)
	}
}

// SAYI OLMAYAN VE EKSİ KİMLİK REDDEDİLİYOR, satır numarası söyleniyor.
func TestRejectsBadAttributeID(t *testing.T) {
	t.Parallel()

	head := "source_marketplace,source_external_id,target_marketplace," +
		"target_external_id,target_name,target_path," +
		"attribute_id,attribute_name,attribute_value_id," +
		"attribute_value_name,status\n"

	for _, bad := range []string{
		"trendyol,394,hepsiburada,x,X,Y,abc,Cinsiyet,4294,Erkek,resolved\n",
		"trendyol,394,hepsiburada,x,X,Y,-1,Cinsiyet,-1,Erkek,resolved\n",
	} {
		_, err := seed.ReadCategoryMappings(strings.NewReader(head + bad))
		if err == nil {
			t.Fatalf("bozuk kimlik kabul edildi: %s", bad)
		}
		if !strings.Contains(err.Error(), "2. satır") {
			t.Fatalf("hata satır numarasını söylemiyor: %v", err)
		}
	}
}

// BİLİNMEYEN DURUM REDDEDİLİYOR.
func TestRejectsUnknownStatus(t *testing.T) {
	t.Parallel()

	const data = "source_marketplace,source_external_id,target_marketplace," +
		"target_external_id,target_name,target_path,status\n" +
		"trendyol,411,hepsiburada,1234,Çöp Poşeti,Ev > Çöp,belkide\n"

	if _, err := seed.ReadCategoryMappings(strings.NewReader(data)); err == nil {
		t.Fatalf("bilinmeyen durum kabul edildi")
	}
}

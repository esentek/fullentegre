// ROL:     -
//          Uyarı dosyası okuyucusunun testleri.
// KALIP:   -

package seed_test

import (
	"strings"
	"testing"

	"fullentegre/modules/catalog/internal/infrastructure/seed"
)

const noteHeader = "source_marketplace,source_external_id,note\n"

// Uyarı dosyası okunuyor ve metin kırpılıyor.
func TestReadsCategoryNotes(t *testing.T) {
	t.Parallel()

	data := noteHeader +
		"trendyol,828,  N11 puzzle'ı parça sayısına göre bölüyor.  \n" +
		"trendyol,1600,Toplar spora göre bölünüyor; kontrol edin.\n"

	notes, err := seed.ReadCategoryNotes(strings.NewReader(data))
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if len(notes) != 2 {
		t.Fatalf("iki uyarı bekleniyordu: %#v", notes)
	}
	if notes[0].Note != "N11 puzzle'ı parça sayısına göre bölüyor." {
		t.Fatalf("metin kırpılmadı: %q", notes[0].Note)
	}
	if notes[0].SourceExternalID != "828" {
		t.Fatalf("kategori kimliği okunmadı: %q", notes[0].SourceExternalID)
	}
}

// Kolonlar SIRAYA DEĞİL ADA göre bulunuyor.
func TestReadsNoteColumnsByName(t *testing.T) {
	t.Parallel()

	data := "note,source_external_id,source_marketplace\n" +
		"Uyarı metni,828,trendyol\n"

	notes, err := seed.ReadCategoryNotes(strings.NewReader(data))
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if notes[0].Note != "Uyarı metni" || notes[0].SourceExternalID != "828" {
		t.Fatalf("kolonlar yanlış eşlendi: %#v", notes[0])
	}
}

// Eksik kolon HANGİSİ olduğunu söylüyor.
func TestReportsMissingNoteColumn(t *testing.T) {
	t.Parallel()

	data := "source_marketplace,source_external_id\ntrendyol,828\n"

	_, err := seed.ReadCategoryNotes(strings.NewReader(data))
	if err == nil {
		t.Fatalf("eksik kolonlu dosya kabul edildi")
	}
	if !strings.Contains(err.Error(), "note") {
		t.Fatalf("hata hangi kolonun eksik olduğunu söylemiyor: %v", err)
	}
}

// BOZUK SATIR OKUMANIN TAMAMINI DÜŞÜRÜYOR ve satır numarasını söylüyor.
//
// Satırı atlayıp devam etmek eksik bir uyarı tablosu üretirdi; uyarı tam da
// gözden kaçmaması gereken bilgi.
func TestRejectsEmptyNoteRow(t *testing.T) {
	t.Parallel()

	data := noteHeader +
		"trendyol,828,Geçerli uyarı\n" +
		"trendyol,1600,   \n"

	_, err := seed.ReadCategoryNotes(strings.NewReader(data))
	if err == nil {
		t.Fatalf("boş uyarı kabul edildi")
	}
	if !strings.Contains(err.Error(), "3. satır") {
		t.Fatalf("hata satır numarasını söylemiyor: %v", err)
	}
}

// Tanınmayan pazaryeri reddediliyor: sessizce yüklense uyarı hiçbir ekranda
// görünmezdi.
func TestRejectsUnknownNoteMarketplace(t *testing.T) {
	t.Parallel()

	data := noteHeader + "amazon,828,Uyarı\n"

	_, err := seed.ReadCategoryNotes(strings.NewReader(data))
	if err == nil {
		t.Fatalf("tanınmayan pazaryeri kabul edildi")
	}
}

// Boş dosya ve satırsız dosya ayrı ayrı bildiriliyor.
func TestRejectsEmptyNoteFile(t *testing.T) {
	t.Parallel()

	if _, err := seed.ReadCategoryNotes(strings.NewReader("")); err == nil {
		t.Fatalf("boş dosya kabul edildi")
	}
	if _, err := seed.ReadCategoryNotes(strings.NewReader(noteHeader)); err == nil {
		t.Fatalf("satırsız dosya kabul edildi")
	}
}

// Aynı kategorinin SON uyarısı kazanıyor.
func TestLastNoteWinsForDuplicateCategory(t *testing.T) {
	t.Parallel()

	data := noteHeader +
		"trendyol,828,Eski uyarı\n" +
		"trendyol,828,Yeni uyarı\n"

	notes, err := seed.ReadCategoryNotes(strings.NewReader(data))
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if len(notes) != 1 {
		t.Fatalf("tekrar tekilleşmedi: %#v", notes)
	}
	if notes[0].Note != "Yeni uyarı" {
		t.Fatalf("son satır kazanmadı: %q", notes[0].Note)
	}
}

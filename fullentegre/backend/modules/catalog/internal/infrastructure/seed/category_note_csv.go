// ROL:     DRIVEN ADAPTER
//          Uç kategori uyarılarını dosyadan okuyup domain tipine çevirir
//          (ADR-0046 §4). Biçim tanımı modules/catalog/seed/README.md
//          içinde.
// KALIP:   Adapter (GoF, yapısal)

package seed

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"

	"fullentegre/modules/catalog/internal/domain"
)

// expectedNoteHeader, uyarı dosyasının ilk satırında bulunması gereken
// kolonlar.
//
// SIRAYA DEĞİL ADA BAKILIYOR: kolonların yeri değişirse dosya yine okunuyor,
// ama eksik kolon açıkça söyleniyor.
var expectedNoteHeader = []string{
	"source_marketplace", "source_external_id", "note",
}

// ReadCategoryNotes, uyarı dosyasını okur.
//
// AYRI DOSYA, eşleşme dosyasına tür kolonu eklemek yerine: tek dosyaya satır
// türü konsaydı dosyada iki ayrı şekil yan yana dururdu ve okuyucu her
// satırda hangi kolonların anlamlı olduğunu dallanarak bulurdu.
//
// BOZUK TEK SATIR OKUMANIN TAMAMINI DÜŞÜRÜYOR. Satırı atlayıp devam etmek
// eksik bir uyarı tablosu üretirdi ve eksik olduğu hiçbir yerde görünmezdi;
// uyarı tam da gözden kaçmaması gereken bilgi.
func ReadCategoryNotes(r io.Reader) ([]domain.CategoryMappingNote, error) {
	reader := csv.NewReader(r)
	reader.TrimLeadingSpace = true

	title, err := reader.Read()
	if errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("uyarı dosyası boş")
	}
	if err != nil {
		return nil, fmt.Errorf("uyarı dosyasının başlık satırı okunamadı: %w", err)
	}
	index, err := resolveNoteHeader(title)
	if err != nil {
		return nil, err
	}

	var notes []domain.CategoryMappingNote
	rowNo := 1 // başlık okundu

	for {
		row, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		rowNo++
		if err != nil {
			return nil, fmt.Errorf("uyarı dosyası %d. satır: %w", rowNo, err)
		}

		get := func(column string) string {
			return strings.TrimSpace(row[index[column]])
		}

		n, err := domain.NewCategoryMappingNote(get("source_marketplace"),
			get("source_external_id"), get("note"))
		if err != nil {
			return nil, fmt.Errorf("uyarı dosyası %d. satır: %w", rowNo, err)
		}

		// Tanınmayan pazaryeri sessizce yüklenirse uyarı hiçbir ekranda
		// görünmez ve veri bozuk olduğu anlaşılmaz.
		if !domain.IsValidMarketplace(n.SourceMarketplace) {
			return nil, fmt.Errorf(
				"uyarı dosyası %d. satır: tanınmayan pazaryeri %q",
				rowNo, n.SourceMarketplace)
		}

		notes = append(notes, n)
	}

	if len(notes) == 0 {
		return nil, fmt.Errorf("uyarı dosyasında satır yok")
	}
	return dedupeNotes(notes), nil
}

// resolveNoteHeader, kolon adlarını yerlerine eşler.
func resolveNoteHeader(title []string) (map[string]int, error) {
	positions := make(map[string]int, len(title))
	for i, name := range title {
		positions[strings.TrimSpace(strings.ToLower(name))] = i
	}
	for _, required := range expectedNoteHeader {
		if _, ok := positions[required]; !ok {
			return nil, fmt.Errorf("uyarı dosyasında %q kolonu yok", required)
		}
	}
	return positions, nil
}

// dedupeNotes, aynı kategorinin son uyarısını bırakır.
//
// Eşleşme dosyasındaki dedupe ile aynı gerekçe: veri elle de üretilebiliyor
// ve düzeltilmiş hâli dosyanın sonuna eklenmiş olabiliyor.
func dedupeNotes(notes []domain.CategoryMappingNote) []domain.CategoryMappingNote {
	positions := make(map[string]int, len(notes))
	out := make([]domain.CategoryMappingNote, 0, len(notes))

	for _, n := range notes {
		key := n.SourceMarketplace + "|" + n.SourceExternalID
		if i, existed := positions[key]; existed {
			out[i] = n
			continue
		}
		positions[key] = len(out)
		out = append(out, n)
	}
	return out
}

// ROL:     DRIVEN ADAPTER
//          Eşleşme veri dosyasını okuyup domain tipine çevirir. Biçim
//          tanımı modules/catalog/seed/README.md içinde.
// KALIP:   Adapter (GoF, yapısal)

package seed

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"fullentegre/modules/catalog/internal/domain"
)

// expectedHeader, dosyanın ilk satırında bulunması gereken kolonlar.
//
// SIRAYA DEĞİL ADA BAKILIYOR: kolonların yeri değişirse dosya yine
// okunuyor, ama eksik kolon açıkça söyleniyor.
var expectedHeader = []string{
	"source_marketplace", "source_external_id",
	"target_marketplace", "target_external_id",
	"target_name", "target_path",
}

// KOŞULLU EŞLEŞMENİN KOLONLARI ZORUNLU DEĞİL (ADR-0046 §1). Dosyada
// attribute_id, attribute_name, attribute_value_id, attribute_value_name ve
// status kolonları varsa okunuyor, yoksa satır KOŞULSUZ ve KESİN sayılıyor.
// Zorunlu olsalardı elle yazılan basit bir eşleşme dosyası beş boş kolon
// taşımak zorunda kalırdı.

// ReadCategoryMappings, CSV akışını eşleşme listesine çevirir.
//
// BOZUK TEK SATIR OKUMANIN TAMAMINI DÜŞÜRÜYOR. Satırı atlayıp devam etmek
// eksik bir tablo üretirdi ve eksik olduğu hiçbir yerde görünmezdi;
// kullanıcı o kategoriyi seçip ilan açmaya kalkana kadar fark etmezdi.
//
// Hata mesajı satır numarasını taşıyor: veriyi üreten kişinin dosyada
// nereye bakacağını bilmesi gerekiyor.
func ReadCategoryMappings(r io.Reader) ([]domain.CategoryMapping, error) {
	reader := csv.NewReader(r)
	reader.TrimLeadingSpace = true
	// KOLON SAYISI BAŞLIKTAN ÖĞRENİLİYOR, önceden dayatılmıyor.
	//
	// Dayatılsaydı eksik kolonlu bir dosyada başlık satırı ham CSV
	// hatasıyla düşer, kullanıcı HANGİ kolonun eksik olduğunu hiç
	// öğrenemezdi. Sayıyı sıfır bırakınca csv ilk satırdan öğreniyor ve
	// sonraki satırlara kendisi uyguluyor; eksik kolonu aşağıdaki
	// resolveHeader adıyla söylüyor.

	title, err := reader.Read()
	if errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("eşleşme dosyası boş")
	}
	if err != nil {
		return nil, fmt.Errorf("eşleşme dosyasının başlık satırı okunamadı: %w", err)
	}
	index, err := resolveHeader(title)
	if err != nil {
		return nil, err
	}

	var mappings []domain.CategoryMapping
	rowNo := 1 // başlık okundu

	for {
		row, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		rowNo++
		if err != nil {
			return nil, fmt.Errorf("eşleşme dosyası %d. satır: %w", rowNo, err)
		}

		// OLMAYAN KOLON BOŞ DÖNÜYOR: opsiyonel kolonlar dosyada
		// bulunmayabiliyor.
		get := func(column string) string {
			at, found := index[column]
			if !found || at >= len(row) {
				return ""
			}
			return strings.TrimSpace(row[at])
		}

		attributeID, err := readID(get("attribute_id"))
		if err != nil {
			return nil, fmt.Errorf("eşleşme dosyası %d. satır: attribute_id: %w",
				rowNo, err)
		}
		attributeValueID, err := readID(get("attribute_value_id"))
		if err != nil {
			return nil, fmt.Errorf("eşleşme dosyası %d. satır: attribute_value_id: %w",
				rowNo, err)
		}

		m, err := domain.NewCategoryMapping(domain.CategoryMappingInput{
			SourceMarketplace:  get("source_marketplace"),
			SourceExternalID:   get("source_external_id"),
			TargetMarketplace:  get("target_marketplace"),
			TargetExternalID:   get("target_external_id"),
			TargetName:         get("target_name"),
			TargetPath:         get("target_path"),
			AttributeID:        attributeID,
			AttributeName:      get("attribute_name"),
			AttributeValueID:   attributeValueID,
			AttributeValueName: get("attribute_value_name"),
			Status:             get("status"),
		})
		if err != nil {
			return nil, fmt.Errorf("eşleşme dosyası %d. satır: %w", rowNo, err)
		}

		// Tanınmayan pazaryeri sessizce yüklenirse eşleşme hiçbir ekranda
		// görünmez ve veri bozuk olduğu anlaşılmaz.
		if !domain.IsValidMarketplace(m.SourceMarketplace) {
			return nil, fmt.Errorf("eşleşme dosyası %d. satır: tanınmayan kaynak pazaryeri %q",
				rowNo, m.SourceMarketplace)
		}
		if !domain.IsValidMarketplace(m.TargetMarketplace) {
			return nil, fmt.Errorf("eşleşme dosyası %d. satır: tanınmayan hedef pazaryeri %q",
				rowNo, m.TargetMarketplace)
		}

		mappings = append(mappings, m)
	}

	if len(mappings) == 0 {
		return nil, fmt.Errorf("eşleşme dosyasında satır yok")
	}
	return dedupe(mappings), nil
}

// readID, öznitelik ve değer kimliğini okur. Boş hücre sıfır demek:
// koşulsuz satır.
//
// SIFIR KİMLİK AÇIKÇA YAZILABİLİYOR ama eksi değer reddediliyor; kaynak
// pazaryeri eksi kimlik kullanmıyor ve eksi bir sayı veride hata demek.
func readID(text string) (int64, error) {
	if text == "" {
		return 0, nil
	}
	value, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("sayı değil: %q", text)
	}
	if value < 0 {
		return 0, fmt.Errorf("eksi olamaz: %d", value)
	}
	return value, nil
}

// resolveHeader, kolon adlarını yerlerine eşler.
func resolveHeader(title []string) (map[string]int, error) {
	positions := make(map[string]int, len(title))
	for i, name := range title {
		positions[strings.TrimSpace(strings.ToLower(name))] = i
	}
	for _, required := range expectedHeader {
		if _, ok := positions[required]; !ok {
			return nil, fmt.Errorf("eşleşme dosyasında %q kolonu yok", required)
		}
	}
	return positions, nil
}

// dedupe, aynı kaynak-hedef çiftinin son satırını bırakır.
//
// Dosyada tekrar olması hata değil: veri elle de üretilebiliyor ve bir
// kategorinin düzeltilmiş hâli dosyanın sonuna eklenmiş olabiliyor.
// Veritabanı kısıtı aynı çifti zaten reddederdi; burada son satır
// kazanıyor ve yükleme hata vermeden tamamlanıyor.
func dedupe(mappings []domain.CategoryMapping) []domain.CategoryMapping {
	positions := make(map[string]int, len(mappings))
	out := make([]domain.CategoryMapping, 0, len(mappings))

	for _, m := range mappings {
		key := m.SourceMarketplace + "|" + m.SourceExternalID +
			"|" + m.TargetMarketplace +
			"|" + strconv.FormatInt(m.AttributeID, 10) +
			"|" + strconv.FormatInt(m.AttributeValueID, 10)
		if i, existed := positions[key]; existed {
			out[i] = m
			continue
		}
		positions[key] = len(out)
		out = append(out, m)
	}
	return out
}

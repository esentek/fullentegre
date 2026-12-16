// ROL:     INBOUND PORT
//          Formül çözümleyicisinin DIŞ KAYIT yükleyicisi.
//
//          Formül başka bir kalemin ya da bir kategorinin değerini
//          çağırabiliyor. O değer formülün kendi kaleminde yok; okunması
//          için veritabanına gitmek gerekiyor. Domain veritabanı bilmediği
//          için yalnız "neye ihtiyaç var" diyor (domain.FormulaRefs),
//          yüklemeyi burası yapıyor.
// KALIP:   -

package application

import (
	"context"

	"fullentegre/modules/catalog/internal/domain"
)

// MaxLoadRounds, dış başvuruların kaç kademe derin izleneceği.
//
// A kalemi B'yi, B C'yi çağırabiliyor. Sınır olmazsa birbirini çağıran iki
// kalem sonsuza giderdi ve her kademe yeni bir veritabanı gidişi demek.
// Dört kademe elle kurulan her formüle yetiyor; ötesi çözülemedi sayılıyor
// ve sonuç BOŞ kalıyor — sıfır değil.
const MaxLoadRounds = 4

// MaxResolveRounds, değer yazma turlarının sayısı.
//
// Yüklenen kalemlerin formülleri birbirini çağırıyor olabiliyor: ilk turda
// çözülemeyen bir başvuru, çağırdığı değer ikinci turda yazıldıktan sonra
// çözülüyor. Yeni değer çıkmayan turda duruyor.
const MaxResolveRounds = 6

// ResolveOutside, verilen formüllerin çağırdığı dış kayıtları yükleyip
// değerlerini tek haritada verir. Anahtar domain.Reference.MapKey().
//
// Eksik kalan başvuru HATA DEĞİL: çağrılan kalem silinmiş ya da o özelliği
// kaldırılmış olabiliyor. Haritada yer almıyor ve formül onu bilinmeyen
// sayıyor.
func ResolveOutside(ctx context.Context, items ItemRepository, sellerID string,
	formulas [][]domain.Token) (map[string]domain.Quantity, error) {

	outside := map[string]domain.Quantity{}
	if sellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	// ── 1. YÜKLEME ──
	//
	// Önce bütün kayıtlar toplanıyor, hesap sonra. Yüklerken hesaplansaydı
	// ilk turda çözülemeyen başvuru yanlış (bilinmeyen) yazılır ve bir
	// daha denenmezdi.
	loaded := map[string]FormulaItem{}
	// requestedGroups, formülün toplamını SORDUĞU kategoriler. Kategorinin
	// kalemleri yüklendi diye toplamı isteniyor demek değil.
	requestedGroups := map[string]bool{}
	groupItems := map[string][]FormulaItem{}

	pending := formulas
	for round := 0; round < MaxLoadRounds && len(pending) > 0; round++ {
		var newItem, newGroup []string
		for _, f := range pending {
			for _, r := range domain.FormulaRefs(f) {
				switch r.Kind {
				case domain.TokenItem:
					if _, exists := loaded[r.ID]; !exists {
						newItem = append(newItem, r.ID)
					}
				case domain.TokenGroup:
					if !requestedGroups[r.ID] {
						requestedGroups[r.ID] = true
						newGroup = append(newGroup, r.ID)
					}
				}
			}
		}
		if len(newItem) == 0 && len(newGroup) == 0 {
			break
		}

		sources, err := items.FormulaSources(ctx, sellerID, newItem, newGroup)
		if err != nil {
			return nil, err
		}

		pending = nil
		for _, k := range sources {
			if _, exists := loaded[k.ID]; exists {
				continue
			}
			loaded[k.ID] = k
			if k.GroupID != "" {
				groupItems[k.GroupID] = append(groupItems[k.GroupID], k)
			}
			// Yeni yüklenen kalemin formülleri de dış kayıt çağırıyor
			// olabiliyor: bir sonraki tur onları yüklüyor.
			for _, a := range k.Attrs {
				if a.ValueType == domain.AttributeFormula {
					pending = append(pending, a.Formula)
				}
			}
		}
	}

	// ── 2. HESAP ──
	for round := 0; round < MaxResolveRounds; round++ {
		previous := len(outside)

		for _, k := range loaded {
			fields := k.Fields()
			for key, v := range fields {
				outside[domain.Reference{
					Kind: domain.TokenItem, ID: k.ID, Key: key,
				}.MapKey()] = v
			}
			resolved, err := domain.ResolveAttributes(k.Attrs, fields, outside)
			if err != nil {
				// Bozuk ya da döngülü formülü olan kalem kendi değerini
				// vermiyor; diğer kalemler çözülmeye devam ediyor. Bir
				// kalemin kusuru bütün sayfayı düşürmüyor.
				continue
			}
			for _, a := range resolved {
				if a.Value == "" {
					continue
				}
				outside[domain.Reference{
					Kind: domain.TokenItem, ID: k.ID, Key: a.Key,
				}.MapKey()] = a.Number
			}
		}

		for groupID := range requestedGroups {
			total, created := GroupTotal(groupItems[groupID], outside)
			if !created {
				continue
			}
			outside[domain.Reference{
				Kind: domain.TokenGroup, ID: groupID,
			}.MapKey()] = total
		}

		// Yeni değer çıkmadıysa bir tur daha aynı sonucu verir.
		if len(outside) == previous {
			break
		}
	}
	return outside, nil
}

// GroupTotal, bir kategorinin toplamını kalemlerinden çıkarır.
//
// Toplam, her kalemde kullanıcının kurduğu "Ana Kalem Cinsinden Toplam"
// formülünün SONUCU. Kalemin diğer sayısal özellikleri toplama girmiyor:
// "A4 Adedi : 100" bir topta kaç yaprak olduğunu söylüyor, kategoride kaç
// yaprak olduğunu değil.
//
// İkinci dönüş false ise toplam BİLİNMİYOR: hiçbir kalemde o formül
// kurulmamış. Sıfır dönseydi "bu kategoride hiç yok" derdi ve o yalan
// olurdu.
func GroupTotal(items []FormulaItem,
	outside map[string]domain.Quantity) (domain.Quantity, bool) {

	var total domain.Quantity
	created := false

	for _, k := range items {
		resolved, err := domain.ResolveAttributes(k.Attrs, k.Fields(), outside)
		if err != nil {
			continue
		}
		for _, a := range resolved {
			if a.Key != domain.GroupTotalAttributeKey || a.Value == "" {
				continue
			}
			total += a.Number
			created = true
		}
	}
	return total, created
}

// FormulasOf, kalemin FORMÜL türündeki özelliklerinin belirteç listelerini
// verir. Dış başvuruları toplamak için kullanılıyor.
func FormulasOf(attrs []domain.Attribute) [][]domain.Token {
	var out [][]domain.Token
	for _, a := range attrs {
		if a.ValueType == domain.AttributeFormula {
			out = append(out, a.Formula)
		}
	}
	return out
}

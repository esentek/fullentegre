// ROL:     DOMAIN
//          Kategori değişikliği: senkronun pazaryeri ağacında bulduğu fark
//          (ADR-0044).
// KALIP:   Value Object (DDD)

package domain

import "time"

// CategoryChangeKind, ağaçta ne olduğunu söyler.
type CategoryChangeKind string

const (
	// CategoryAdded, ağaçta daha önce olmayan kategori bulundu.
	CategoryAdded CategoryChangeKind = "added"

	// CategoryRemoved, daha önce var olan kategori ağaçta bulunamadı.
	//
	// KATEGORİ SİLİNMİYOR, yalnız deftere yazılıyor. Kurulumun o kategoriye
	// bağlı ürünleri olabilir; kaydı ortadan kaldırmak o ürünlerin
	// kategorisini sessizce yok ederdi.
	CategoryRemoved CategoryChangeKind = "removed"

	// CategoryRenamed, kategorinin adı değişti.
	CategoryRenamed CategoryChangeKind = "renamed"
)

// AllCategoryChangeKinds, tanımlı değişim türleri.
var AllCategoryChangeKinds = []CategoryChangeKind{
	CategoryAdded, CategoryRemoved, CategoryRenamed,
}

// Valid, değişim türünün tanımlı olup olmadığını söyler.
func (k CategoryChangeKind) Valid() bool {
	switch k {
	case CategoryAdded, CategoryRemoved, CategoryRenamed:
		return true
	default:
		return false
	}
}

// CategoryChange, değişiklik defterindeki tek bir kayıt.
type CategoryChange struct {
	// Sequence, defterdeki artan sıra. Kurulum "şu sıradan sonrasını ver"
	// derken bu sayıyı kullanıyor.
	Sequence int64

	Marketplace string
	ExternalID  string
	Kind        CategoryChangeKind

	// CategoryPath, kategorinin değişim anındaki yolu.
	//
	// Silinen kategorinin yolu ağaçta artık yok; "ne silindi" demek için
	// burada saklanıyor.
	CategoryPath string

	// OldName ve NewName yalnız CategoryRenamed'de dolu.
	OldName string
	NewName string

	DetectedAt time.Time
}

// NewCategoryChange, defter kaydı kurar ve tutarlılığını denetler.
func NewCategoryChange(marketplace, externalID string,
	kind CategoryChangeKind, categoryPath, oldName, newName string) (
	CategoryChange, error) {

	if marketplace == "" {
		return CategoryChange{}, ErrMarketplaceRequired()
	}
	if externalID == "" {
		return CategoryChange{}, ErrSourceCategoryIDRequired()
	}
	if !kind.Valid() {
		return CategoryChange{}, ErrInvalidCategoryChangeKind(string(kind))
	}
	if categoryPath == "" {
		return CategoryChange{}, ErrSourceCategoryPathRequired()
	}

	// AD DEĞİŞİKLİĞİ İKİ ADI DA TAŞIMAK ZORUNDA. Tek ad yazılsa kullanıcı
	// "hangisi benim bildiğim" sorusunu cevaplayamazdı.
	if kind == CategoryRenamed {
		if oldName == "" || newName == "" {
			return CategoryChange{}, ErrCategoryRenameNamesRequired()
		}
	} else if oldName != "" || newName != "" {
		// Ekleme ve silmede ad alanları boş kalıyor: dolu olsalar hangi
		// adın ne anlama geldiği belirsiz olurdu.
		return CategoryChange{}, ErrCategoryNamesNotAllowed(string(kind))
	}

	return CategoryChange{
		Marketplace:  marketplace,
		ExternalID:   externalID,
		Kind:         kind,
		CategoryPath: categoryPath,
		OldName:      oldName,
		NewName:      newName,
	}, nil
}

// DiffCategoryTree, eski ve yeni ağacı karşılaştırıp değişiklikleri
// üretir.
//
// İLK ÇEKİMDE BOŞ DÖNÜYOR. Eski ağaç boşsa her kategori "eklendi" sayılırdı
// ve kullanıcı ilk açılışta on binlerce satırlık bir değişiklik listesiyle
// karşılaşırdı. Boş ağaç "henüz bilmiyoruz" demek, "hiçbiri yoktu" demek
// değil.
func DiffCategoryTree(old, updated []SourceCategory) ([]CategoryChange, error) {
	if len(old) == 0 {
		return nil, nil
	}

	oldIndex := make(map[string]SourceCategory, len(old))
	for _, c := range old {
		oldIndex[c.ExternalID] = c
	}
	newIndex := make(map[string]SourceCategory, len(updated))
	for _, c := range updated {
		newIndex[c.ExternalID] = c
	}

	var changes []CategoryChange

	// Eklenen ve adı değişen: yeni ağaçta gezilir.
	for _, y := range updated {
		e, existed := oldIndex[y.ExternalID]
		if !existed {
			d, err := NewCategoryChange(y.Marketplace, y.ExternalID,
				CategoryAdded, y.Path, "", "")
			if err != nil {
				return nil, err
			}
			changes = append(changes, d)
			continue
		}
		if e.Name != y.Name {
			d, err := NewCategoryChange(y.Marketplace, y.ExternalID,
				CategoryRenamed, y.Path, e.Name, y.Name)
			if err != nil {
				return nil, err
			}
			changes = append(changes, d)
		}
	}

	// Silinen: eski ağaçta gezilir.
	for _, e := range old {
		if _, present := newIndex[e.ExternalID]; present {
			continue
		}
		d, err := NewCategoryChange(e.Marketplace, e.ExternalID,
			CategoryRemoved, e.Path, "", "")
		if err != nil {
			return nil, err
		}
		changes = append(changes, d)
	}

	return changes, nil
}

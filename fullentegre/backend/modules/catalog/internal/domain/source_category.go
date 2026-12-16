// ROL:     DOMAIN
//          Pazaryeri kategori ağacının düğümü ve yol kuralları
//          (ADR-0044, ADR-0045).
//
//          ÜRÜN KATEGORİSİNDEN AYRI TİP. `ProductCategory` bizim kurduğumuz
//          ağacın düğümü; bu, pazaryerinden çekilen ağacın kopyası. İkisi
//          aynı ekranda görünüyor ama biri bizim kaydımız, öteki dış veri.
// KALIP:   Value Object (DDD)

package domain

import "strings"

// CategoryPathSeparator, kategori yolunun parçalarını ayıran dizi.
//
// Ekranda da aynı ayraç görünüyor: kullanıcı "Temizlik > Çöp Poşeti"
// okuyor. Yol tek metin olarak saklanıyor; parçalanması gerektiğinde
// buradan ayrılıyor.
const CategoryPathSeparator = " > "

// SourceCategory, bir pazaryerinin kategori ağacındaki tek bir düğüm.
//
// BİZİM KAYDIMIZ DEĞİL, pazaryerinin ağacının kopyası. O yüzden kimliği de
// bizim değil: ExternalID pazaryerindeki kimlik ve ilan açılırken giden
// değer bu.
type SourceCategory struct {
	// Marketplace, ağacın hangi pazaryerine ait olduğu.
	Marketplace string

	// ExternalID, kategorinin pazaryerindeki kimliği.
	ExternalID string

	// ParentExternalID boşsa kategori ağacın kökünde.
	ParentExternalID string

	Name string

	// Path, kökten kendisine kadar olan yol.
	Path string

	// Leaf, altında kategori olmadığını söyler.
	//
	// AYRI ALAN OLARAK DURUYOR, çocuk sayısından hesaplanmıyor: seviye
	// sorgusu yalnız o seviyeyi okuyor ve çocukların çocuklarını görmüyor.
	// Hesaplansaydı her satır için ikinci bir sorgu gerekirdi.
	Leaf bool
}

// NewSourceCategory, ağaç düğümü kurar ve zorunlu alanları denetler.
func NewSourceCategory(marketplace, externalID, parentExternalID, name,
	path string, leaf bool) (SourceCategory, error) {

	marketplace = strings.TrimSpace(marketplace)
	externalID = strings.TrimSpace(externalID)
	parentExternalID = strings.TrimSpace(parentExternalID)
	name = strings.TrimSpace(name)
	path = strings.TrimSpace(path)

	if marketplace == "" {
		return SourceCategory{}, ErrMarketplaceRequired()
	}
	if externalID == "" {
		return SourceCategory{}, ErrSourceCategoryIDRequired()
	}
	if name == "" {
		return SourceCategory{}, ErrSourceCategoryNameRequired()
	}
	if path == "" {
		return SourceCategory{}, ErrSourceCategoryPathRequired()
	}
	// Kategori kendi üstü olamaz: ağaç döngüye girerdi ve yol sonsuz
	// uzardı.
	if parentExternalID != "" && parentExternalID == externalID {
		return SourceCategory{}, ErrSourceCategorySelfParent(name)
	}

	return SourceCategory{
		Marketplace:      marketplace,
		ExternalID:       externalID,
		ParentExternalID: parentExternalID,
		Name:             name,
		Path:             path,
		Leaf:             leaf,
	}, nil
}

// Root, kategorinin ağacın kökünde olup olmadığını söyler.
func (c SourceCategory) Root() bool { return c.ParentExternalID == "" }

// PathSegments, yolu kökten kendisine doğru parçalara ayırır.
func (c SourceCategory) PathSegments() []string {
	if c.Path == "" {
		return nil
	}
	return strings.Split(c.Path, CategoryPathSeparator)
}

// BuildCategoryPath, üstün yoluna kendi adını ekleyerek yeni yolu üretir.
//
// Üst yol boşsa kategori köktedir ve yol yalnız kendi adıdır.
func BuildCategoryPath(parentPath, name string) string {
	name = strings.TrimSpace(name)
	parentPath = strings.TrimSpace(parentPath)
	if parentPath == "" {
		return name
	}
	return parentPath + CategoryPathSeparator + name
}

// ROL:     DOMAIN
//          Ürün kategorisi: SATTIĞIMIZ şeyin sınıfı (ADR-0043).
// KALIP:   Composite (GoF, yapısal) — ağacın her düğümü aynı tip

package domain

import "strings"

// ProductCategory, ÜRÜN KATEGORİSİ.
//
// ANA KALEMLE AYNI ŞEY DEĞİL ve karıştırılması veriyi bozuyor:
//
//	ana kalem         depodaki KALEMLERİ gruplar, stok toplamı taşır
//	ürün kategorisi   sattığımız ÜRÜNLERİ sınıflar, stok taşımaz
//
// Aynı bobin "35cm Poşet Bobini" ana kaleminde durur ama ürün olarak
// "Temizlik › Çöp Poşeti" kategorisinde satılır. İkisi bağımsız.
//
// Pazaryeri kategorisine ileride eşlenecek olan BU ağaçtır.
type ProductCategory struct {
	ID       string
	SellerID string
	Name     string

	// ParentID boşsa kategori ağacın kökünde.
	ParentID string
}

// NewProductCategoryRequest, kategori açma isteği.
type NewProductCategoryRequest struct {
	ID       string
	SellerID string
	Name     string
	ParentID string
}

// NewProductCategory, kategoriyi kurallarını sınayarak kurar.
func NewProductCategory(r NewProductCategoryRequest) (*ProductCategory, error) {
	if strings.TrimSpace(r.SellerID) == "" {
		return nil, ErrOwnerRequired()
	}
	name := strings.TrimSpace(r.Name)
	if name == "" {
		return nil, ErrProductCategoryNameRequired()
	}

	parent := strings.TrimSpace(r.ParentID)
	// KENDİ ÜSTÜ OLAMAZ. Dolaylı döngü burada tutulamıyor — alt ağacı
	// bilmek gerekiyor ve o bilgi depoda; komut katmanı denetliyor.
	if parent != "" && parent == strings.TrimSpace(r.ID) {
		return nil, ErrProductCategoryCycle(name)
	}

	return &ProductCategory{
		ID:       strings.TrimSpace(r.ID),
		SellerID: strings.TrimSpace(r.SellerID),
		Name:     name,
		ParentID: parent,
	}, nil
}

// Rename, kategorinin adını değiştirir.
func (c *ProductCategory) Rename(name string) error {
	updated := strings.TrimSpace(name)
	if updated == "" {
		return ErrProductCategoryNameRequired()
	}
	c.Name = updated
	return nil
}

// Reparent, kategoriyi başka bir üstün altına taşır.
//
// Dolaylı döngüyü SINAMAZ: alt ağacı bilmiyor. Çağıran taraf
// CategoryDescendants ile alt ağacı okuyup bu metottan ÖNCE denetliyor.
func (c *ProductCategory) Reparent(parentID string) error {
	updated := strings.TrimSpace(parentID)
	if updated != "" && updated == c.ID {
		return ErrProductCategoryCycle(c.Name)
	}
	c.ParentID = updated
	return nil
}

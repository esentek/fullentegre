package domain_test

import (
	"testing"

	"fullentegre/modules/catalog/internal/domain"
)

// Aynı reçete, iki farklı ölçü, iki farklı tüketim.
//
// Kullanıcı "0,25" yazıyor. Bu sayı kalemin kendi birimiyse çeyrek top,
// "A4 Kağıdı Adedi" ölçüsündeyse çeyrek yaprak demek. Ölçü seçilmezse
// sistem tahmin etmek zorunda kalıyor ve kullanıcı beklediği sayıyı
// göremiyor.
func TestBasisChangesConsumption(t *testing.T) {
	const sheetsPerPack = "150" // Bir topun içindeki yaprak.

	build := func(t *testing.T, basis domain.ComponentBasis, key string,
	) *domain.ProductionRecord {
		t.Helper()
		row, err := domain.NewComponentGroupLine("a4grup",
			mustQuantity(t, "0,25"), "", basis, key)
		if err != nil {
			t.Fatalf("satır kurulamadı: %v", err)
		}
		rec, err := domain.NewProductionRecord(domain.NewProductionRecordRequest{
			ID: "u1", SellerID: "s1", ItemID: "poset", ItemName: "Poşet",
			Produced: mustQuantity(t, "100"), Date: "2026-12-10",
			Recipe: []domain.ComponentLine{row},
			GroupStock: map[string][]domain.GroupStockItem{
				"a4grup": {{
					ItemID: "copymaster", OnHand: mustQuantity(t, "5"),
					PoolAmount: mustQuantity(t, "750"), UnitName: "Adet",
					Attributes: map[string]domain.Quantity{
						"A4 Kağıdı Adedi":             mustQuantity(t, sheetsPerPack),
						domain.GroupTotalAttributeKey: mustQuantity(t, "750"),
					},
				}},
			},
		})
		if err != nil {
			t.Fatalf("kayıt kurulamadı: %v", err)
		}
		return rec
	}

	// Kalemin kendi birimi: 0,25 × 100 = 25 TOP. Çevrim yok.
	ownUnit := build(t, domain.BasisItemUnit, "")
	if got := ownUnit.Components[0].TotalQuantity.String(); got != "25" {
		t.Errorf("kendi biriminde tüketim %q, 25 bekleniyordu", got)
	}

	// Özellik ölçüsü: 0,25 × 100 = 25 YAPRAK = 25/150 top.
	byAttribute := build(t, domain.BasisAttribute, "A4 Kağıdı Adedi")
	if got := byAttribute.Components[0].TotalQuantity.String(); got != "0.166667" {
		t.Errorf("özellik ölçüsünde tüketim %q, 0.166667 bekleniyordu", got)
	}

	// Ana kalem toplamı: havuz 750 yaprak = 5 top, yani yine 150'lik top.
	byGroupTotal := build(t, domain.BasisGroupTotal, "")
	if got := byGroupTotal.Components[0].TotalQuantity.String(); got != "0.166667" {
		t.Errorf("ana kalem ölçüsünde tüketim %q, 0.166667 bekleniyordu", got)
	}
}

// Seçilen özellik okunamıyorsa üretim SESSİZCE 1 saymıyor.
func TestRejectsUnreadableBasis(t *testing.T) {
	row, err := domain.NewComponentLine("bobin", mustQuantity(t, "0,25"), "",
		domain.BasisAttribute, "Olmayan Ozellik")
	if err != nil {
		t.Fatalf("satır kurulamadı: %v", err)
	}
	_, err = domain.NewProductionRecord(domain.NewProductionRecordRequest{
		ID: "u1", SellerID: "s1", ItemID: "poset", ItemName: "Poşet",
		Produced: mustQuantity(t, "100"), Date: "2026-12-10",
		Recipe: []domain.ComponentLine{row},
	})
	expectCode(t, err, "catalog.component_basis_missing", "okunmayan ölçü")
}

// Özellik ölçüsünde ad ZORUNLU, ötekilerde YASAK.
func TestValidatesBasisAttributeName(t *testing.T) {
	_, err := domain.NewComponentLine("bobin", mustQuantity(t, "1"), "",
		domain.BasisAttribute, "")
	expectCode(t, err, "catalog.component_basis_invalid", "adsız özellik ölçüsü")

	_, err = domain.NewComponentLine("bobin", mustQuantity(t, "1"), "",
		domain.BasisItemUnit, "A4 Kağıdı Adedi")
	expectCode(t, err, "catalog.component_basis_invalid", "adlı kendi birimi")

	_, err = domain.NewComponentLine("bobin", mustQuantity(t, "1"), "",
		domain.ComponentBasis("uydurma"), "")
	expectCode(t, err, "catalog.component_basis_invalid", "tanınmayan ölçü")
}

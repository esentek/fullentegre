// ROL:     DOMAIN
//          Item aggregate. Dükkana giren her şeyin tek kayıt tipi
//          (ADR-0041 §2).
// KALIP:   -

package domain

import "strings"

// Item, bir kalem.
//
// Satılan mal, üretime giren malzeme, kargo poşeti, makinenin kesme bıçağı —
// hepsi aynı tipte kayıt. Aralarındaki ayrım kaydın tipinden değil, TÜRÜNDEN
// (maliyet nereye biniyor) ve REÇETESİNDEN (neyden oluşuyor) doğuyor.
//
// Bir şeyin satılık olması da kaleminden doğmuyor, bir kanalda ilan
// açılmasından doğuyor; ilan Listeleme'nin işi. İlanı olmayan kalem meşru
// bir kayıt: numune de, bıçak da, bobin de öyle.
//
// EldekiMiktar BURADA YOK ve bilerek yok. Bakiye hareketlerin toplamı
// (ADR-0041). Kalemin üstünde bir sayı tutulursa sayı ile defter
// ayrışıyor ve hangisinin doğru olduğunu söyleyen bir şey kalmıyor.
type Item struct {
	ID       string
	SellerID string

	// Dört zorunlu alan.
	Name      string
	StockCode string
	UnitID    string
	Type      ItemType

	Barcode string
	// SupplierBarcode, TEDARİKÇİNİN kendi barkodu.
	//
	// StockCode ve Barcode BU SİSTEMİN ürettiği kodlar. Tedarikçi barkodu
	// malın geldiği kutuda yazan, tedarikçinin verdiği kod — üçü farklı şey
	// ve biri ötekinin yerine geçmiyor.
	//
	// Burada duran değer SON KULLANILAN değer: stok girişi ekranı alanı boş
	// değil, son girişin barkoduyla açıyor. Her girişin kendi barkodu
	// hareketin üstünde duruyor.
	SupplierBarcode string
	// ProductionCost, ÜRETTİRİRKEN ödenen birim fiyat.
	//
	// Satın alma fiyatından AYRI: aynı kalemi bir gün hazır alıyorsun
	// (hareketin unit_price'ı), bir gün ürettiriyorsun. Tek alana
	// sıkıştırmak ikisinden birini bozardı.
	//
	// Buradaki değer VARSAYILAN: üretim girişinde üstüne yazılabiliyor,
	// çünkü fiyat ürettiren kişiye göre değişiyor.
	ProductionCost    *Money
	VATRate           *Quantity // yüzde; boş olabilir
	LowStockThreshold *Quantity // kritik stok; boş olabilir

	BrandID           string
	ShelfLocation     string
	PurchaseURL       string
	Description       string
	DefaultSupplierID string

	// GroupID, kalemin ANA KALEMİ — üst kategorisi.
	//
	// Ana kalem bir KALEM DEĞİL: stok kodu, bakiyesi, hareketi yok.
	// Asıl kalemin hangi başlık altında durduğunu söyleyen bir ad.
	// Boş olabilir: kategorisiz kalem de açılabiliyor.
	GroupID string
}

// NewItemRequest, kalem kurmak için verilen alanlar.
//
// Ayrı bir tip var çünkü zorunlu dört alanı ayırt edilebilir kılıyor: bir
// sürü string parametresi sırası karıştığında derleyici uyarmıyor.
type NewItemRequest struct {
	ID       string
	SellerID string

	Name      string
	StockCode string
	UnitID    string
	Type      string

	Barcode           string
	SupplierBarcode   string
	ProductionCost    *Money
	VATRate           *Quantity
	LowStockThreshold *Quantity
	BrandID           string
	ShelfLocation     string
	PurchaseURL       string
	Description       string
	DefaultSupplierID string

	// GroupID, kalemin ANA KALEMİ — üst kategorisi.
	//
	// Ana kalem bir KALEM DEĞİL: stok kodu, bakiyesi, hareketi yok.
	// Asıl kalemin hangi başlık altında durduğunu söyleyen bir ad.
	// Boş olabilir: kategorisiz kalem de açılabiliyor.
	GroupID string
}

// NewItem, bir kalem kurar ve dört zorunlu alanı sınar.
//
// Zorunlu olmayan alanların hiçbiri sorulmuyor: kalem dört alanla açılıp
// sonradan tamamlanabiliyor. Fiş girerken yeni kalem açmak gerektiğinde bu
// önemli — iplik girdikten sonra reçetesini oturup yazıyorsun.
func NewItem(r NewItemRequest) (*Item, error) {
	if strings.TrimSpace(r.ID) == "" || strings.TrimSpace(r.SellerID) == "" {
		return nil, ErrOwnerRequired()
	}

	name := strings.TrimSpace(r.Name)
	if name == "" {
		return nil, ErrItemNameRequired()
	}
	code := strings.TrimSpace(r.StockCode)
	if code == "" {
		return nil, ErrStockCodeRequired()
	}
	if strings.TrimSpace(r.UnitID) == "" {
		return nil, ErrUnitRequired()
	}
	kind := ItemType(strings.TrimSpace(r.Type))
	if !kind.Valid() {
		return nil, ErrItemTypeInvalid(r.Type)
	}

	return &Item{
		ID:                r.ID,
		SellerID:          r.SellerID,
		Name:              name,
		StockCode:         code,
		UnitID:            r.UnitID,
		Type:              kind,
		Barcode:           strings.TrimSpace(r.Barcode),
		SupplierBarcode:   strings.TrimSpace(r.SupplierBarcode),
		ProductionCost:    r.ProductionCost,
		VATRate:           r.VATRate,
		LowStockThreshold: r.LowStockThreshold,
		BrandID:           strings.TrimSpace(r.BrandID),
		ShelfLocation:     strings.TrimSpace(r.ShelfLocation),
		PurchaseURL:       strings.TrimSpace(r.PurchaseURL),
		Description:       strings.TrimSpace(r.Description),
		DefaultSupplierID: strings.TrimSpace(r.DefaultSupplierID),
		GroupID:           strings.TrimSpace(r.GroupID),
	}, nil
}

// ChangeUnit, kalemin birimini değiştirir.
//
// HAREKET KİLİDİ KALDIRILDI. Önceden hareketi olan kalemin birimi
// değiştirilemiyordu: eldeki miktar o birimde ölçülmüş, birim değişince
// geçmiş anlamını yitiriyor. Kural doğru ama hareket geçmişi henüz
// tasarlanmadı ve kilit kalemin düzeltilmesini de engelliyordu — kullanıcı
// yeni açtığı kalemi güncelleyemiyordu.
//
// Hareket geçmişi kurulduğunda bu kural geri gelecek. O zaman tek doğru
// davranış da belli olacak: birim değişince geçmiş miktarların çevrilmesi
// mi, yoksa değişimin yasaklanması mı.
func (i *Item) ChangeUnit(unitID string) error {
	if strings.TrimSpace(unitID) == "" {
		return ErrUnitRequired()
	}
	i.UnitID = unitID
	return nil
}

// ChangeType, kalemin türünü değiştirir.
//
// Tür serbestçe değişebiliyor: maliyetin BUNDAN SONRA nereye bineceğini
// söylüyor. Geçmiş hareketler ve üretim kayıtları değişmiyor, çünkü onlar
// kendi içlerinde ne tükettiklerini yazıyor.
func (i *Item) ChangeType(t string) error {
	kind := ItemType(strings.TrimSpace(t))
	if !kind.Valid() {
		return ErrItemTypeInvalid(t)
	}
	i.Type = kind
	return nil
}

// OwnedBy, kalemin verilen satıcıya ait olup olmadığını söyler.
//
// Her okuma ve her yazma bundan geçiyor (ADR-0036). Yalnız id ile çalışan
// hiçbir yol yok.
func (i *Item) OwnedBy(sellerID string) bool {
	return sellerID != "" && i.SellerID == sellerID
}

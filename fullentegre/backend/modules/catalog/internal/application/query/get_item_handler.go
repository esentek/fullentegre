// ROL:     INBOUND PORT
//          "Kalemi getir" sorgusu ve handler'ı. Kalem ekranının tamamını
//          dolduruyor.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// GetItemRequest, tek kalem isteği.
type GetItemRequest struct {
	ItemID   string `params:"id"`
	SellerID string `query:"seller_id"`
}

// GetItemHandler, kalemi özellikleri, birinci seviye reçetesi ve bakiyesiyle
// döner.
type GetItemHandler struct {
	items       application.ItemRepository
	composition application.CompositionRepository
	movements   application.MovementRepository
	units       application.UnitRepository
	suppliers   application.SupplierDirectory
}

func NewGetItemHandler(
	items application.ItemRepository,
	composition application.CompositionRepository,
	movements application.MovementRepository,
	units application.UnitRepository,
	suppliers application.SupplierDirectory,
) *GetItemHandler {
	return &GetItemHandler{
		items: items, composition: composition, movements: movements,
		units: units, suppliers: suppliers,
	}
}

// Handle, kalem ekranının verisini döner.
//
// Components yalnız BİRİNCİ SEVİYE. Ağaç kapalı geldiği için alt seviyeler
// bu yanıtta yok; satıra tıklanınca ayrı istekle isteniyor. Sınırsız
// derinlikte büyük reçetelerde tüm ağacı tek seferde getirmek ekranı
// kilitler.
func (h *GetItemHandler) Handle(ctx context.Context, req *GetItemRequest) (*application.ItemDetail, error) {
	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	// Kayıt sahipliği: kalem satıcı kimliğiyle aranıyor. Başka satıcının
	// kalemi için "bulunamadı" dönüyor; var olup olmadığı sızmıyor.
	item, err := h.items.FindByID(ctx, req.SellerID, req.ItemID)
	if err != nil {
		return nil, err
	}

	attrs, err := h.items.Attributes(ctx, req.SellerID, item.ID)
	if err != nil {
		return nil, err
	}
	rows, err := h.composition.Lines(ctx, req.SellerID, item.ID)
	if err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []application.ComponentLineView{}
	}

	// Bakiye kalemin alanı değil: hareketlerin toplamı.
	balances, err := h.movements.OnHand(ctx, req.SellerID, []string{item.ID})
	if err != nil {
		return nil, err
	}
	balance := balances[item.ID]

	unitNames, err := h.units.Names(ctx, req.SellerID, []string{item.UnitID})
	if err != nil {
		return nil, err
	}

	// Birim kilidi: hareketi olan kalemin birimi değişemiyor. Ekran alanı
	// pasif göstersin diye yanıtta taşınıyor.
	hasMovements, err := h.items.HasMovements(ctx, req.SellerID, item.ID)
	if err != nil {
		return nil, err
	}

	// Varsayılan tedarikçinin adı İş ortakları'ndan geliyor; Katalog kendi
	// tedarikçi tablosunu açmıyor (ADR-0012, ADR-0016).
	// Toplamlar depoda hesaplanıyor: miktar ölçekli tam sayı ve burada
	// toplamak kayan noktaya düşmek demek.
	// FORMUL turundeki ozellikler okuma aninda hesaplaniyor; sonuc
	// saklanmiyor. Formul "baslangic miktari x A4 Adedi" diyorsa ve
	// miktar degisirse saklanan sonuc eskirdi.
	//
	// Alanlar kalemin kendi degerlerinden kuruluyor: formul bunlari
	// cagirabiliyor.
	fields := map[string]domain.Quantity{"balance": balance}
	if item.VATRate != nil {
		fields["vat_rate"] = *item.VATRate
	}
	if item.LowStockThreshold != nil {
		fields["low_stock_threshold"] = *item.LowStockThreshold
	}
	// Baslangic miktari ayri bir alan degil: acilis hareketi bakiyeye
	// zaten girdi. Formulde "Baslangic Miktari" secildiginde guncel
	// miktar okunuyor ve kullanicinin kastettigi de o.
	fields["opening_quantity"] = balance

	// Formül BAŞKA bir kalemin ya da kategorinin değerini çağırabiliyor:
	// o kayıtlar hesaptan önce yükleniyor. "Bu poşete bir A4'ün çeyreği
	// giriyor" diyen formül A4 kaleminin miktarını buradan okuyor.
	outside, err := application.ResolveOutside(ctx, h.items, req.SellerID,
		application.FormulasOf(attrs))
	if err != nil {
		return nil, err
	}

	resolvedAttrs, err := domain.ResolveAttributes(attrs, fields, outside)
	if err != nil {
		return nil, err
	}

	totals, err := h.composition.Totals(ctx, req.SellerID, req.ItemID)
	if err != nil {
		return nil, err
	}

	// Ana kalem ADI: Güncelle ekranındaki "Ana Kalem Adı" kutusu bunu
	// gösteriyor. Kalemin kendi adı değil, üst kategorisinin adı.
	groupName, err := h.items.GroupName(ctx, req.SellerID, item.GroupID)
	if err != nil {
		return nil, err
	}

	supplierName := ""
	if item.DefaultSupplierID != "" {
		names, err := h.suppliers.Names(ctx, []string{item.DefaultSupplierID})
		if err != nil {
			return nil, err
		}
		supplierName = names[item.DefaultSupplierID]
	}

	detail := &application.ItemDetail{
		ItemWithBalance: application.ItemWithBalance{
			ID: item.ID, Name: item.Name, StockCode: item.StockCode,
			Barcode:      item.Barcode,
			ItemType:     string(item.Type),
			ItemTypeText: application.ItemTypeText(item.Type),
			UnitID:       item.UnitID,
			UnitName:     unitNames[item.UnitID],
			Balance:      balance.String(),
			IsNegative:   domain.IsNegativeBalance(balance),
			// Al-sat mı üretilen mi sorusunun cevabı reçetenin varlığı;
			// ayrı bir tip alanı yok (domain.IsResaleItem ile aynı kural).
			HasRecipe: len(rows) > 0,
			RootName:  groupName,
		},
		ShelfLocation:       item.ShelfLocation,
		PurchaseURL:         item.PurchaseURL,
		Description:         item.Description,
		BrandID:             item.BrandID,
		DefaultSupplierID:   item.DefaultSupplierID,
		DefaultSupplierName: supplierName,
		Attributes:          application.AttributesToResponse(resolvedAttrs),
		Components:          rows,
		Totals:              totals,
		UnitLocked:          hasMovements,
		SupplierBarcode:     item.SupplierBarcode,
	}

	// Son girilen birim maliyet. Kalemin üstünde böyle bir alan YOK:
	// fiyat her alışta değişiyor ve kalemde durursa ikinci alış birincinin
	// bilgisini bozar. Ekranın "son girdiğim maliyet" ihtiyacı defterden
	// karşılanıyor.
	lastPrice, err := h.movements.LastUnitPrice(ctx, req.SellerID, req.ItemID)
	if err != nil {
		return nil, err
	}
	if lastPrice != nil {
		detail.LastUnitPrice = lastPrice.String()
	}

	// Başlangıç miktarı YALNIZ kalemin tek hareketi açılışken düzeltilebilir.
	//
	// Üzerine giriş çıkış bindiğinde ekrandaki kutu artık başlangıcı değil
	// ELDEKİ miktarı gösteriyor; o sayının açılış satırına yazılması
	// defteri sessizce bozuyor. Ekran kilitliyken kutuyu salt okunur
	// gösteriyor ve değeri geri göndermiyor.
	opening, err := h.movements.FindOpening(ctx, req.SellerID, req.ItemID)
	if err != nil {
		return nil, err
	}
	detail.OpeningLocked = opening.TotalMovements > 1
	if opening.MovementID != "" {
		detail.OpeningQuantity = opening.Quantity.String()
	}
	if item.VATRate != nil {
		detail.VATRate = item.VATRate.String()
	}
	if item.LowStockThreshold != nil {
		detail.LowStockThreshold = item.LowStockThreshold.String()
		detail.IsBelowThreshold = balance < *item.LowStockThreshold
	}
	return detail, nil
}

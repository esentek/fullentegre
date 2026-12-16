// ROL:     INBOUND PORT
//          "Kalemi düzelt" komutu ve handler'ı. Kalemin TARİFİNİ
//          değiştiriyor; eldeki miktara dokunmuyor.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"
	"strings"
	"time"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// UpdateItemRequest, kalem düzeltme isteği.
//
// Eldeki miktar için SERBEST bir alan yok: miktar hareketlerin toplamı
// (ADR-0041) ve doğrudan yazılamıyor. Yazılabilen tek şey AÇILIŞ: ilk
// girişte yanlış yazılan sayıyı düzeltmenin başka yolu olmadığı için.
// Açılış dışında hareketi olan kalemde o da kilitleniyor.
type UpdateItemRequest struct {
	ItemID   string `params:"id"`
	SellerID string `json:"seller_id"`

	Name      string `json:"name"`
	StockCode string `json:"stock_code"`
	UnitID    string `json:"unit_id"`
	ItemType  string `json:"item_type"`

	Barcode string `json:"barcode"`
	// SupplierBarcode, TEDARİKÇİNİN kendi barkodu. Stok kodu ve barkod bu
	// sistemin ürettiği kodlar; bu, malın kutusunda yazan koddur.
	SupplierBarcode string `json:"supplier_barcode"`
	// ProductionCost, ÜRETTİRİRKEN ödenen birim fiyat.
	//
	// Satın alma fiyatından ayrı: aynı kalemi bir gün hazır alıyorsun, bir
	// gün ürettiriyorsun. Buradaki değer VARSAYILAN; üretim girişinde
	// üstüne yazılabiliyor.
	ProductionCost    string `json:"production_cost"`
	VATRate           string `json:"vat_rate"`
	LowStockThreshold string `json:"low_stock_threshold"`

	BrandID           string `json:"brand_id"`
	ShelfLocation     string `json:"shelf_location"`
	PurchaseURL       string `json:"purchase_url"`
	Description       string `json:"description"`
	DefaultSupplierID string `json:"default_supplier_id"`

	// GroupName, kalemin ANA KALEMİ — üst kategorisinin adı. Yoksa o anda
	// açılıyor.
	GroupName string `json:"group_name"`

	// Açılış düzeltmesi. Boş bırakılırsa hiçbir harekete dokunulmuyor.
	OpeningQuantity  string `json:"opening_quantity"`
	OpeningUnitPrice string `json:"opening_unit_price"`
	OpeningDate      string `json:"opening_date"`

	// QuantityMode, eldeki miktar değiştiğinde NE YAPILACAĞI.
	//
	//	correct  Bir önceki girişi DÜZELT. "Yanlış yazmışım" demek:
	//	         son giriş hareketinin miktarı farkla denkleştiriliyor
	//	         ve defterde yeni satır doğmuyor.
	//	count    Yeni SAYIM gir. "Saydım, şu kadar çıktı" demek: fark
	//	         bir sayım farkı hareketi olarak yazılıyor, geçmiş
	//	         satırların hiçbiri değişmiyor.
	//
	// Boş gelirse correct: ekran soruyu sormadan kaydettiyse kullanıcı
	// bir sayım yaptığını söylememiş demektir.
	QuantityMode string `json:"quantity_mode"`
}

// UpdateItemHandler, kalemin tarifini günceller.
type UpdateItemHandler struct {
	items     application.ItemRepository
	units     application.UnitRepository
	movements application.MovementRepository
	ids       application.IDGenerator
}

func NewUpdateItemHandler(items application.ItemRepository,
	units application.UnitRepository,
	movements application.MovementRepository,
	ids application.IDGenerator) *UpdateItemHandler {

	return &UpdateItemHandler{items: items, units: units,
		movements: movements, ids: ids}
}

func (h *UpdateItemHandler) Handle(ctx context.Context, req *UpdateItemRequest) (*application.ItemWithBalance, error) {
	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	// Kayıt sahipliği: kalem satıcı kimliğiyle aranıyor (ADR-0036).
	item, err := h.items.FindByID(ctx, req.SellerID, req.ItemID)
	if err != nil {
		return nil, err
	}

	// Stok kodu değiştiyse tekillik yeniden sınanıyor.
	if !domain.SameName(item.StockCode, req.StockCode) {
		existing, err := h.items.FindByStockCode(ctx, req.SellerID, req.StockCode)
		if err != nil {
			return nil, err
		}
		if existing != nil && existing.ID != item.ID {
			return nil, domain.ErrStockCodeInUse(req.StockCode, existing.Name)
		}
	}

	// Birim kilidi: hareketi olan kalemin birimi değişemiyor. Soru depoya
	// SORULUYOR, domain'in kendisi veritabanı görmüyor.
	if err := item.ChangeUnit(req.UnitID); err != nil {
		return nil, err
	}
	if err := item.ChangeType(req.ItemType); err != nil {
		return nil, err
	}

	vat, err := parseOptionalQuantity(req.VATRate)
	if err != nil {
		return nil, err
	}
	threshold, err := parseOptionalQuantity(req.LowStockThreshold)
	if err != nil {
		return nil, err
	}

	// Ana kalem (kategori) bul-ya-da-aç; boş ad kategorisiz demek.
	groupID, err := h.items.FindOrCreateGroup(ctx, req.SellerID,
		req.GroupName, h.ids.NewID())
	if err != nil {
		return nil, err
	}

	// Ad ve stok kodu domain'in kurucu kurallarından geçsin diye yeniden
	// kuruluyor; yarım doğrulanmış alan kalmıyor.

	// Üretim maliyeti METİN geliyor; boşsa alan boş kalıyor.
	var productionCost *domain.Money
	if strings.TrimSpace(req.ProductionCost) != "" {
		m, err := domain.ParseMoney(req.ProductionCost)
		if err != nil {
			return nil, err
		}
		productionCost = &m
	}

	updated, err := domain.NewItem(domain.NewItemRequest{
		ID: item.ID, SellerID: item.SellerID,
		Name: req.Name, StockCode: req.StockCode,
		UnitID: item.UnitID, Type: string(item.Type),
		Barcode: req.Barcode, SupplierBarcode: req.SupplierBarcode,
		ProductionCost: productionCost,
		VATRate:        vat, LowStockThreshold: threshold,
		BrandID: req.BrandID, ShelfLocation: req.ShelfLocation,
		PurchaseURL: req.PurchaseURL, Description: req.Description,
		DefaultSupplierID: req.DefaultSupplierID,
		GroupID:           groupID,
	})
	if err != nil {
		return nil, err
	}

	if err := h.items.Update(ctx, updated); err != nil {
		return nil, err
	}

	if err := h.correctOpening(ctx, req, updated); err != nil {
		return nil, err
	}

	// Yanıt ekranın satırda gösterdiği alanların TAMAMINI taşıyor: eksik
	// alan, ekranda dolu değerin üstüne boş yazılması demek.
	unitNames, err := h.units.Names(ctx, req.SellerID, []string{updated.UnitID})
	if err != nil {
		return nil, err
	}
	balances, err := h.movements.OnHand(ctx, req.SellerID, []string{updated.ID})
	if err != nil {
		return nil, err
	}
	response := application.NewItemWithBalance(updated, unitNames[updated.UnitID],
		balances[updated.ID])
	return &response, nil
}

// correctOpening, başlangıç miktarını ve birim maliyetini işler.
//
// Üç durum var ve üçü de ayrı:
//
//	hareket yok          -> açılış fişi ve hareketi YAZILIYOR
//	yalnız açılış var    -> o hareket DÜZELTİLİYOR
//	başka hareket de var -> REDDEDİLİYOR
//
// Üçüncüsünün sebebi ADR-0041: eldeki miktar hareketlerin toplamı. Açılış
// hareketi bir olay değil bir başlangıç değeri olduğu için düzeltilmesi
// geçmişi değiştirmek sayılmıyor; üzerine gerçek bir giriş çıkış bindiği
// anda o serbestlik bitiyor.
func (h *UpdateItemHandler) correctOpening(ctx context.Context,
	req *UpdateItemRequest, item *domain.Item) error {

	if req.OpeningQuantity == "" {
		return nil
	}

	qty, err := domain.ParseQuantity(req.OpeningQuantity)
	if err != nil {
		return err
	}

	var price *domain.Money
	if req.OpeningUnitPrice != "" {
		m, err := domain.ParseMoney(req.OpeningUnitPrice)
		if err != nil {
			return err
		}
		price = &m
	}

	state, err := h.movements.FindOpening(ctx, req.SellerID, item.ID)
	if err != nil {
		return err
	}

	// ELDEKİ MİKTAR DÜZELTİLEBİLİR — AMA AÇILIŞ SATIRININ ÜSTÜNE YAZILMAZ.
	//
	// Açılışın yanında başka hareket varken ekrandaki kutu artık başlangıcı
	// değil ELDEKİ miktarı gösteriyor. O sayıyı açılış satırına yazmak
	// defteri sessizce bozuyordu:
	//
	//	Açılış      + 32
	//	Mal Girişi  +333
	//	             ----
	//	Elde          365   <- ekrandaki kutu bunu gösteriyor
	//
	// Kullanıcı başka bir alanı düzeltip kaydedince 365 açılış satırına
	// yazılıyor ve bakiye bir anda 698 oluyordu. Hiçbir hareket girilmediği
	// hâlde.
	//
	// Kutu yine de düzeltilebiliyor: girilen sayı ile defterdeki bakiye
	// arasındaki fark bir SAYIM FARKI hareketi olarak yazılıyor. Defterin
	// kendi mekanizması bu — sayım fişi iki yönde de olabiliyor ve "saydım,
	// şu kadar çıktı" demenin doğru yolu.
	//
	// Geçmiş hiçbir satır değişmiyor: eldeki miktar yeni bir satırla
	// isteneni gösteriyor ve o satır neden değiştiğini de söylüyor.
	// SEÇİM KULLANICININ ve her durumda soruluyor. Eskiden tek hareketli
	// kalemde açılış sessizce üstüne yazılıyordu; kullanıcı aynı kutuya
	// aynı şekilde yazarken bir kalemde iz kalıyor, ötekinde kalmıyordu.
	if state.MovementID != "" {
		balances, err := h.movements.OnHand(ctx, req.SellerID,
			[]string{item.ID})
		if err != nil {
			return err
		}
		existing := balances[item.ID]

		// Ekran bütün alanları geri gönderiyor ve eldeki miktar da
		// aralarında. Değişmediyse hiçbir şey yazılmıyor.
		if qty == existing {
			return nil
		}
		if req.QuantityMode == "count" {
			return h.writeCountAdjustment(ctx, req, item.ID,
				qty.Add(existing.Negate()))
		}
		return h.movements.AdjustLastInbound(ctx, req.SellerID, item.ID,
			qty.Add(existing.Negate()))
	}

	// Hiç hareket yok: açılış şimdi yazılıyor. Kalem açılırken miktar boş
	// bırakılıp sonradan girilebiliyor.
	if qty.IsZero() {
		return domain.ErrMovementZero()
	}

	date := req.OpeningDate
	if date == "" {
		date = domain.Today(time.Now())
	}
	if err := domain.ValidateDocumentDate(date); err != nil {
		return err
	}

	doc := &domain.StockDocument{
		ID: h.ids.NewID(), SellerID: req.SellerID,
		Kind: domain.DocumentCount, Date: date,
		Lines: []domain.DocumentLine{{
			ItemID: item.ID, Quantity: qty, UnitPrice: price,
		}},
	}
	mov := domain.StockMovement{
		ID: h.ids.NewID(), SellerID: req.SellerID,
		DocumentID: doc.ID, ItemID: item.ID,
		Kind: domain.KindOpening, Quantity: qty, UnitPrice: price,
	}
	if err := mov.Validate(); err != nil {
		return err
	}
	return h.movements.CreateDocument(ctx, doc,
		[]domain.StockMovement{mov}, nil, nil)
}

// samePrice, iki isteğe bağlı fiyatın aynı olup olmadığını söyler.
//
// İkisi de boşsa aynı sayılıyor: ekran fiyat girilmemiş bir açılışı yine
// boş geri gönderiyor ve bu bir değişiklik değil.
func samePrice(a, b *domain.Money) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

// writeCountAdjustment, eldeki miktarı istenen sayıya getiren sayım farkı
// hareketini yazar.
//
// fark İŞARETLİ: eksiyse sayımda eksik çıkmış, artıysa fazla. Sayım fişi
// iki yönü de taşıyabilen tek fiş türü ve bu yüzden burada o kullanılıyor.
func (h *UpdateItemHandler) writeCountAdjustment(ctx context.Context,
	req *UpdateItemRequest, itemID string, diff domain.Quantity) error {

	date := req.OpeningDate
	if date == "" {
		date = domain.Today(time.Now())
	}
	if err := domain.ValidateDocumentDate(date); err != nil {
		return err
	}

	doc := &domain.StockDocument{
		ID: h.ids.NewID(), SellerID: req.SellerID,
		Kind: domain.DocumentCount, Date: date,
		Lines: []domain.DocumentLine{{ItemID: itemID, Quantity: diff}},
	}
	mov := domain.StockMovement{
		ID: h.ids.NewID(), SellerID: req.SellerID,
		DocumentID: doc.ID, ItemID: itemID,
		Kind: domain.KindCountAdjustment, Quantity: diff,
	}
	if err := mov.Validate(); err != nil {
		return err
	}
	return h.movements.CreateDocument(ctx, doc,
		[]domain.StockMovement{mov}, nil, nil)
}

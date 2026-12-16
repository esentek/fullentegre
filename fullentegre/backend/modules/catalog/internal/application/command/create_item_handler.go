// ROL:     INBOUND PORT
//          "Kalem ekle" komutu ve handler'ı. Başlangıç miktarı verilirse
//          AÇILIŞ HAREKETİ de bu komutta doğuyor; kalemin üstüne bir miktar
//          alanı yazılmıyor (ADR-0041).
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"
	"strings"
	"time"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
	"fullentegre/pkg/apperr"
)

// CreateItemRequest, yeni kalem isteği.
//
// İki alan zorunlu: Name ve ItemType. Gerisi isteğe bağlı ve sonradan
// tamamlanabiliyor — fiş girerken yeni kalem açmak gerektiğinde bu önemli.
//
// StockCode boş bırakılabiliyor: ana kalem ekranı sormuyor, sunucu
// üretiyor. Pazaryerinde görünen stok kodu Katalog'un alanı değil,
// Listeleme context'inin alanı; buradaki kod yalnız iç kimlik.
//
// UnitID de boş bırakılabiliyor: ana kalem tek başına ölçülen bir şey
// değil. Verilmezse satıcının varsayılan birimi konuyor.
type CreateItemRequest struct {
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
	ProductionCost string `json:"production_cost"`
	// Ondalık alanlar METİN olarak geliyor: JSON sayısına çevrilirse kayan
	// noktaya düşüyor ve tam değer kaybolabiliyor.
	VATRate           string `json:"vat_rate"`
	LowStockThreshold string `json:"low_stock_threshold"`

	BrandID           string `json:"brand_id"`
	ShelfLocation     string `json:"shelf_location"`
	PurchaseURL       string `json:"purchase_url"`
	Description       string `json:"description"`
	DefaultSupplierID string `json:"default_supplier_id"`

	// GroupName, kalemin ANA KALEMİ — üst kategorisinin adı.
	//
	// AD gönderiliyor, kimlik değil: kullanıcı kutuya var olan bir adı
	// seçebildiği gibi yeni bir ad da yazabiliyor. Kategori yoksa o anda
	// açılıyor; ayrı bir "kategori ekle" ekranı yok.
	GroupName string `json:"group_name"`

	Attributes []application.AttributeResponse `json:"attributes"`

	// Açılış. OpeningQuantity boşsa hiç hareket doğmuyor ve eldeki miktar
	// sıfır görünüyor.
	OpeningQuantity   string `json:"opening_quantity"`
	OpeningUnitPrice  string `json:"opening_unit_price"`
	OpeningSupplierID string `json:"opening_supplier_id"`
	OpeningDate       string `json:"opening_date"`
}

// autoCodeAttempts, stok kodu çakışmasında kaç kez yeniden
// deneneceği.
//
// Çakışma yalnız iki kullanıcı AYNI ANDA kalem açarsa oluyor: sayaç var
// olan kodların en büyüğünden okunuyor ve ikisi aynı sayıyı görebiliyor.
// Üç deneme bu yarışı kapatmaya fazlasıyla yetiyor; sınırsız denemek
// başka bir sebeple çakışan kodu sonsuz döngüye çevirirdi.
const autoCodeAttempts = 3

// CreateItemHandler, kalem açar.
type CreateItemHandler struct {
	items application.ItemRepository
	units application.UnitRepository
	ids   application.IDGenerator
}

func NewCreateItemHandler(items application.ItemRepository,
	units application.UnitRepository, ids application.IDGenerator) *CreateItemHandler {
	return &CreateItemHandler{items: items, units: units, ids: ids}
}

func (h *CreateItemHandler) Handle(ctx context.Context, req *CreateItemRequest) (*application.ItemWithBalance, error) {
	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	unitID, err := h.resolveUnit(ctx, req.SellerID, req.UnitID)
	if err != nil {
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

	// Tür çözümü, sayı doğrulaması ve "aynı anahtar iki kere olmaz" kuralı
	// tek yerde.
	attrs, err := application.AttributesFromResponse(req.Attributes)
	if err != nil {
		return nil, err
	}

	// Elle yazılmış kod: tekilliği ÖNCEDEN sorulup hangi kalemde durduğu
	// mesaja giriyor. Kullanıcı yazdığı kodun nerede kullanıldığını arama
	// yapmadan görmek zorunda.
	manualCode := strings.TrimSpace(req.StockCode)
	if manualCode != "" {
		existing, err := h.items.FindByStockCode(ctx, req.SellerID, manualCode)
		if err != nil {
			return nil, err
		}
		if existing != nil {
			return nil, domain.ErrStockCodeInUse(manualCode, existing.Name)
		}
		return h.save(ctx, req, manualCode, unitID, vat, threshold, attrs)
	}

	// Üretilen kod: tekillik ÖNCEDEN sorulmuyor, çakışma yazarken
	// yakalanıyor. Önceden sormak yarışı kapatmıyor — iki istek arasında
	// soru ile yazma arasında yer var — ve gereksiz bir sorgu açıyor.
	sequence, err := h.items.NextAutoStockCodeSeq(ctx, req.SellerID)
	if err != nil {
		return nil, err
	}
	var lastError error
	for attempt := 0; attempt < autoCodeAttempts; attempt++ {
		code := domain.FormatAutoStockCode(sequence + int64(attempt))
		result, err := h.save(ctx, req, code, unitID, vat, threshold, attrs)
		if err == nil {
			return result, nil
		}
		if apperr.CodeOf(err) != "catalog.stock_code_in_use" {
			return nil, err
		}
		lastError = err
	}
	return nil, lastError
}

// resolveUnit, isteğin birimini belirler.
//
// Boş gelirse satıcının varsayılan birimi (Adet) kullanılıyor; satıcıda
// hiç yoksa açılıyor. items.unit_id şemada NOT NULL ve öyle kalıyor —
// hareketler o birimde ölçülüyor ve kolonu gevşetmek bütün hareket
// hesabını belirsiz bırakırdı. Değişen şey değerin NEREDEN geldiği.
func (h *CreateItemHandler) resolveUnit(ctx context.Context, sellerID, unitID string) (string, error) {
	if strings.TrimSpace(unitID) != "" {
		return unitID, nil
	}

	existing, err := h.units.FindByName(ctx, sellerID, domain.FallbackUnitName)
	if err != nil {
		return "", err
	}
	if existing != nil {
		return existing.ID, nil
	}

	fallback, err := domain.NewUnitOfMeasure(h.ids.NewID(), sellerID, domain.FallbackUnitName)
	if err != nil {
		return "", err
	}
	if err := h.units.Create(ctx, fallback); err != nil {
		return "", err
	}
	return fallback.ID, nil
}

// save, kalemi verilen stok koduyla kurup kaydeder.
//
// Kalem her denemede YENİDEN kuruluyor: stok kodu domain nesnesinin
// içinde ve değiştirilebilir bir alanı yok — tarif bir kez kurulup
// doğrulanıyor.
func (h *CreateItemHandler) save(ctx context.Context, req *CreateItemRequest,
	stockCode, unitID string, vat, threshold *domain.Quantity,
	attrs []domain.Attribute) (*application.ItemWithBalance, error) {

	// Ana kalem (kategori) bul-ya-da-aç. Boş ad geçerli: kategorisiz
	// kalem de açılabiliyor.
	groupID, err := h.items.FindOrCreateGroup(ctx, req.SellerID,
		req.GroupName, h.ids.NewID())
	if err != nil {
		return nil, err
	}

	// Üretim maliyeti METİN geliyor; boşsa alan boş kalıyor.
	var productionCost *domain.Money
	if strings.TrimSpace(req.ProductionCost) != "" {
		m, err := domain.ParseMoney(req.ProductionCost)
		if err != nil {
			return nil, err
		}
		productionCost = &m
	}
	item, err := domain.NewItem(domain.NewItemRequest{
		ID: h.ids.NewID(), SellerID: req.SellerID,
		Name: req.Name, StockCode: stockCode,
		UnitID: unitID, Type: req.ItemType,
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

	// Açılış hareketi. Kalem ve hareket AYNI işlemde yazılıyor: yarısı
	// yazılmış kalem olmaz.
	var opening *domain.StockMovement
	var openingDoc *domain.StockDocument
	if req.OpeningQuantity != "" {
		opening, openingDoc, err = h.opening(req, item.ID)
		if err != nil {
			return nil, err
		}
	}

	if err := h.items.Create(ctx, item, attrs, opening, openingDoc); err != nil {
		return nil, err
	}

	balance := domain.Quantity(0)
	if opening != nil {
		balance = opening.Quantity
	}
	// Birim ADI yanitta: ekran doneni satira isliyor ve eksik alan dolu
	// degerin ustune bos yazilmasi demek.
	unitNames, err := h.units.Names(ctx, req.SellerID, []string{item.UnitID})
	if err != nil {
		return nil, err
	}
	response := application.NewItemWithBalance(item, unitNames[item.UnitID], balance)
	return &response, nil
}

// opening, başlangıç miktarını bir açılış fişine ve hareketine çevirir.
//
// Miktar kalemin alanı DEĞİL. Açılış da bir fiş: tek başına duran hareket
// yok, her hareket bir fişin satırı.
func (h *CreateItemHandler) opening(req *CreateItemRequest, itemID string) (
	*domain.StockMovement, *domain.StockDocument, error,
) {
	qty, err := domain.ParseQuantity(req.OpeningQuantity)
	if err != nil {
		return nil, nil, err
	}
	if qty.IsZero() {
		return nil, nil, domain.ErrMovementZero()
	}

	var price *domain.Money
	if req.OpeningUnitPrice != "" {
		m, err := domain.ParseMoney(req.OpeningUnitPrice)
		if err != nil {
			return nil, nil, err
		}
		price = &m
	}

	// Tarih verilmediyse BUGÜN. Kalem formu açılış tarihi sormuyor ve
	// sorması da gerekmiyor: "elde şu an şu kadar var" demek bugünü
	// kastediyor.
	//
	// Boş tarih eskiden doğrudan SQL'e gidiyor ve "invalid input syntax
	// for type date" ile 500 döndürüyordu; ekranda "beklenmeyen bir hata
	// oluştu" çıkıyordu.
	date := req.OpeningDate
	if date == "" {
		date = domain.Today(time.Now())
	}
	if err := domain.ValidateDocumentDate(date); err != nil {
		return nil, nil, err
	}

	// Açılış fişi mal girişi türünde DEĞİL: tedarikçi zorunlu olmasın diye.
	// Elde zaten duran mal için tedarikçi bilinmiyor olabilir.
	doc := &domain.StockDocument{
		ID: h.ids.NewID(), SellerID: req.SellerID,
		Kind: domain.DocumentCount, Date: date,
	}
	mov := &domain.StockMovement{
		ID: h.ids.NewID(), SellerID: req.SellerID,
		DocumentID: doc.ID, ItemID: itemID,
		Kind: domain.KindOpening, Quantity: qty,
		UnitPrice: price, SupplierID: req.OpeningSupplierID,
	}
	if err := mov.Validate(); err != nil {
		return nil, nil, err
	}
	doc.Lines = []domain.DocumentLine{{
		ItemID: itemID, Quantity: qty, UnitPrice: price,
		SupplierID: req.OpeningSupplierID,
	}}
	return mov, doc, nil
}

// parseOptionalQuantity, boş bırakılabilen bir ondalık alanı çevirir.
func parseOptionalQuantity(s string) (*domain.Quantity, error) {
	if s == "" {
		return nil, nil
	}
	q, err := domain.ParseQuantity(s)
	if err != nil {
		return nil, err
	}
	return &q, nil
}

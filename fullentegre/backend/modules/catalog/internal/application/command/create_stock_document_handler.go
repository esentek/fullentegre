// ROL:     INBOUND PORT
//          "Fiş kaydet" komutu ve handler'ı. Tek teslimatta gelen bütün
//          kalemler tek fişte, tek kaydetmeyle giriyor.
//
//          Reçetesi olan kaleme giriş yapılınca aynı kaydetme üretim
//          kaydını da doğuruyor: bileşenler reçeteden hesaplanıp düşülüyor.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"
	"strings"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// DocumentLineInput, istekteki bir fiş satırı.
type DocumentLineInput struct {
	ItemID   string `json:"item_id"`
	Quantity string `json:"quantity"`
	// Yalnız mal girişinde dolu.
	UnitPrice string `json:"unit_price"`
	// Boşsa fişin ortak tedarikçisi yerleşiyor.
	SupplierID string `json:"supplier_id"`
	// Yalnız çıkış ve fire fişinde dolu.
	Reason     string `json:"reason"`
	ReasonNote string `json:"reason_note"`
	Note       string `json:"note"`

	// BoughtReady, reçetesi olan kalemin bu girişte ÜRETİLMEDİĞİNİ,
	// hazır alındığını söyler.
	//
	// Varsayılan false ve bilerek öyle: reçetesi olan kalem normalde
	// üretiliyor. Nadir durum için kaçış kapısı — bir gün kendi ürettiğin
	// poşeti tedarikçiden hazır alırsan bileşenlerin düşmemesi gerekiyor.
	BoughtReady bool `json:"bought_ready"`

	// ── Ambalaj çarpanı ──
	//
	// Kullanıcı "1 top aldım, içinde 100 var" diye düşünüyor; stok ise
	// harcama biriminde tutuluyor (ADR-0041 §4). Bu üç alan doluysa
	// Quantity OKUNMUYOR, çarpımdan hesaplanıyor.
	//
	// Üçü birlikte dolu ya da üçü birden boş; yalnız mal girişinde.
	PackName     string `json:"pack_name"`
	PackQuantity string `json:"pack_quantity"`
	PackSize     string `json:"pack_size"`

	// PackPrice, AMBALAJ BAŞINA fiyat. Doluysa UnitPrice okunmuyor ve
	// birim fiyat PackSize'a bölünerek bulunuyor: topa 180 ödeyen kullanıcı
	// yaprak başına 1,80'i kendisi hesaplamıyor.
	PackPrice string `json:"pack_price"`

	// ── Hareketin DONDURDUĞU alanlar ──
	//
	// Tek kalemlik stok girişi ekranı dolduruyor; toplu fiş ekranı boş
	// bırakıyor. Harekete yazılıp orada kalıyorlar: kalem sonradan değişse
	// bile o günkü değer okunabilmek zorunda.
	//
	// SupplierBrandID marka KİMLİĞİ; harekete markanın ADI donduruluyor.
	// Marka kaydı sonradan yeniden adlandırılırsa geçmiş hareket eski adı
	// göstermeye devam ediyor.
	SupplierBrandID string `json:"supplier_brand_id"`
	SupplierBarcode string `json:"supplier_barcode"`
	PurchaseURL     string `json:"purchase_url"`
	Description     string `json:"description"`
	VATRate         string `json:"vat_rate"`

	// ProductionCost, üretim satırının birim maliyeti. Yalnız üretim
	// girişinde dolu.
	ProductionCost string `json:"production_cost"`
}

// CreateStockDocumentRequest, fiş kaydetme isteği.
type CreateStockDocumentRequest struct {
	SellerID string `json:"seller_id"`

	Kind string `json:"kind"`
	Date string `json:"date"`
	// Ortak tedarikçi: bütün satırlara yerleşiyor. Yalnız mal girişinde.
	SupplierID string `json:"supplier_id"`
	WaybillNo  string `json:"waybill_no"`
	CountedBy  string `json:"counted_by"`

	// EntrySource, fişi hangi ekranın yazdığı: "single" tek kalemlik
	// stok girişi, "bulk" toplu sevkiyat ekranı.
	//
	// Boş gelirse single. Satır sayısından çıkarılamıyor: toplu
	// ekrandan tek kalem de girilebiliyor.
	EntrySource string `json:"entry_source"`

	Lines []DocumentLineInput `json:"lines"`

	// ConfirmNegative, eksiye düşme uyarısının onaylandığını söyler.
	//
	// Kayıt eksi bakiye yüzünden REDDEDİLMİYOR; yalnız onay isteniyor.
	// Fiilen yapılmış iş kaydedilemezse kullanıcı uydurma bir giriş fişi
	// açar ve o fiş defteri kalıcı olarak bozar.
	ConfirmNegative bool `json:"confirm_negative"`

	// RefreshItemFields true ise satırda verilen dondurulan alanlar
	// KALEMİN ÜSTÜNE de yazılıyor.
	//
	// HTTP gövdesinde YOK: toplu fiş ekranı bu alanları hiç sormuyor ve
	// kalemin tanımını değiştirmemesi gerekiyor. Bayrağı yalnız tek kalemlik
	// stok girişi komutu açıyor.
	RefreshItemFields bool `json:"-"`
}

// CreateStockDocumentHandler, fişi, satırlarını ve fişten doğan üretim
// kayıtlarını yazar.
type CreateStockDocumentHandler struct {
	items       application.ItemRepository
	composition application.CompositionRepository
	movements   application.MovementRepository
	units       application.UnitRepository
	brands      application.BrandRepository
	ids         application.IDGenerator
}

func NewCreateStockDocumentHandler(
	items application.ItemRepository,
	composition application.CompositionRepository,
	movements application.MovementRepository,
	units application.UnitRepository,
	brands application.BrandRepository,
	ids application.IDGenerator,
) *CreateStockDocumentHandler {
	return &CreateStockDocumentHandler{
		items: items, composition: composition, movements: movements,
		units: units, brands: brands, ids: ids,
	}
}

// Handle, fişi kaydeder.
//
// Eksiye düşecek satır varsa ve onay gelmemişse kayıt YAZILMIYOR ve
// eksiklik listesi döndürülüyor; kullanıcı onaylayınca aynı istek onayla
// tekrar geliyor. Eksiklik hesabı üretimin tüketeceği bileşenleri de
// kapsıyor: kullanıcı "100 poşet girdi" dediğinde eksiye düşecek olan
// granül, poşet değil.
func (h *CreateStockDocumentHandler) Handle(ctx context.Context, req *CreateStockDocumentRequest) (*application.DocumentSaveResult, error) {
	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	items := make(map[string]*domain.Item, len(req.Lines))
	lines := make([]domain.DocumentLine, 0, len(req.Lines))
	itemIDs := make([]string, 0, len(req.Lines))
	refresh := make([]application.ItemFieldRefresh, 0, len(req.Lines))
	for _, l := range req.Lines {
		// Kayıt sahipliği: her satırın kalemi satıcı kimliğiyle aranıyor.
		// Başka satıcının kalemine işaret eden satır varsa fiş kaydedilmiyor.
		it, err := h.items.FindByID(ctx, req.SellerID, l.ItemID)
		if err != nil {
			return nil, err
		}
		items[l.ItemID] = it

		// Ambalaj çözümleniyor. Üçü de doluysa miktar BURADAN hesaplanıyor
		// ve satırın kendi Quantity alanı okunmuyor: aynı sayının iki
		// kaynağı olursa hangisinin doğru olduğu sorusu doğar.
		packName, packQuantity, packContents, err := resolvePack(l)
		if err != nil {
			return nil, err
		}

		var qty domain.Quantity
		if packName != "" {
			qty = packQuantity.MulBy(packContents)
		} else {
			qty, err = domain.ParseQuantity(l.Quantity)
			if err != nil {
				return nil, err
			}
		}

		// Fiyat ambalaj başına girilmişse bölünüyor: topa 180 ödeyen
		// kullanıcı yaprak başına 1,80'i kendisi hesaplamıyor.
		//
		// Bölünmüş fiyat Money ölçeğine (10⁻⁴) yuvarlanıyor. Kullanıcı
		// kaydetmeden önce bölünmüş birim fiyatı ekranda görüyor.
		moneyText := l.UnitPrice
		if l.PackPrice != "" {
			if packName == "" {
				return nil, domain.ErrPackIncomplete()
			}
			divided, err := domain.DivideMoney(l.PackPrice, packContents)
			if err != nil {
				return nil, err
			}
			moneyText = divided.String()
		}

		var price *domain.Money
		if moneyText != "" {
			m, err := domain.ParseMoney(moneyText)
			if err != nil {
				return nil, err
			}
			price = &m
		}
		// Dondurulan alanlar. Marka KİMLİĞİ geliyor, harekete markanın ADI
		// yazılıyor: marka kaydı yeniden adlandırılırsa geçmiş hareket eski
		// adı göstermeye devam ediyor.
		var brandName string
		if l.SupplierBrandID != "" {
			brandName, err = h.brands.FindNameByID(ctx, req.SellerID, l.SupplierBrandID)
			if err != nil {
				return nil, err
			}
		}
		var productionPrice *domain.Money
		if strings.TrimSpace(l.ProductionCost) != "" {
			m, err := domain.ParseMoney(l.ProductionCost)
			if err != nil {
				return nil, err
			}
			productionPrice = &m
		}

		var vat *domain.Quantity
		if strings.TrimSpace(l.VATRate) != "" {
			q, err := domain.ParseQuantity(l.VATRate)
			if err != nil {
				return nil, err
			}
			vat = &q
		}

		lines = append(lines, domain.DocumentLine{
			ItemID: l.ItemID, Quantity: qty, UnitPrice: price,
			SupplierID: l.SupplierID,
			Reason:     domain.MovementReason(l.Reason), ReasonNote: l.ReasonNote,
			Note:         l.Note,
			PackName:     packName,
			PackQuantity: packQuantity,
			PackSize:     packContents,

			SupplierBrand:   brandName,
			SupplierBarcode: l.SupplierBarcode,
			PurchaseURL:     l.PurchaseURL,
			Description:     l.Description,
			VATRate:         vat,
			ProductionCost:  productionPrice,
		})

		// Kalem alanlarının tazelenmesi. Yalnız tek kalemlik stok girişi
		// açıyor; toplu fiş ekranı kalemin tanımına dokunmuyor.
		if req.RefreshItemFields {
			refresh = append(refresh, application.ItemFieldRefresh{
				ItemID:          l.ItemID,
				SupplierID:      l.SupplierID,
				BrandID:         l.SupplierBrandID,
				SupplierBarcode: l.SupplierBarcode,
				PurchaseURL:     l.PurchaseURL,
				VATRate:         vat,
			})
		}
		itemIDs = append(itemIDs, l.ItemID)
	}

	// Hangi satır üretim satırı: ayırt edici REÇETENİN VARLIĞI.
	//
	// Kullanıcıya "aldın mı ürettin mi" diye ayrı bir düğme sorulmuyor.
	// Reçetesi olan kalem üretiliyor, olmayan satın alınıyor — kalem türünü
	// de aynı soru belirliyor, tutarlı. Kaçış kapısı satırın kendisinde:
	// BoughtReady.
	if domain.DocumentKind(req.Kind) == domain.DocumentGoodsReceipt {
		withRecipe, err := h.composition.HaveComponents(ctx, req.SellerID, itemIDs)
		if err != nil {
			return nil, err
		}
		for i := range lines {
			if withRecipe[lines[i].ItemID] && !req.Lines[i].BoughtReady {
				lines[i].Produced = true
			}
		}
	}

	// Fiş türünün zorunlu kıldığı alanlar, sebep listesi ve ortak
	// tedarikçinin satırlara yerleşmesi burada.
	doc, err := domain.NewStockDocument(domain.NewStockDocumentRequest{
		ID: h.ids.NewID(), SellerID: req.SellerID,
		Kind: req.Kind, Date: req.Date,
		SupplierID: req.SupplierID, WaybillNo: req.WaybillNo,
		CountedBy: req.CountedBy, EntrySource: req.EntrySource,
		Lines: lines,
	})
	if err != nil {
		return nil, err
	}

	// Fişin kendi hareketleri. Üretim satırları ATLANIYOR; onların
	// hareketlerini üretim kaydı yazıyor.
	documentMovements := doc.Movements()
	for i := range documentMovements {
		documentMovements[i].ID = h.ids.NewID()
		if err := documentMovements[i].Validate(); err != nil {
			return nil, err
		}
	}

	productions, productionMovements, err := h.buildProductionRecords(ctx, req.SellerID, doc, items)
	if err != nil {
		return nil, err
	}

	// Eksiye düşme uyarısı. Kaydetmeden ÖNCE hesaplanıyor ve üretimin
	// tüketeceği bileşenleri de kapsıyor.
	if !req.ConfirmNegative {
		allMovements := append(append([]domain.StockMovement{}, documentMovements...),
			productionMovements...)
		shortfalls, err := h.shortfallItems(ctx, req.SellerID, allMovements)
		if err != nil {
			return nil, err
		}
		if len(shortfalls) > 0 {
			return &application.DocumentSaveResult{
				NeedsConfirmation: true, Shortfalls: shortfalls,
			}, nil
		}
	}

	// Fiş, bütün satırları ve üretim kayıtları TEK işlemde: bir satır
	// yazılamazsa hiçbiri yazılmıyor.
	if err := h.movements.CreateDocument(ctx, doc, documentMovements, productions, refresh); err != nil {
		return nil, err
	}
	return &application.DocumentSaveResult{DocumentID: doc.ID}, nil
}

// buildProductionRecords, fişin üretim satırları için üretim kayıtlarını ve
// hareketlerini kurar.
//
// Her kayıt o ANDAKİ reçeteyi donduruyor ve fişe bağlanıyor. Fişe bağlı
// olması ters fişin bu hareketleri de geri almasını sağlıyor; kayıt yerinde
// duruyor ve hangi reçeteyle üretildiğini söylemeye devam ediyor.
func (h *CreateStockDocumentHandler) buildProductionRecords(
	ctx context.Context, sellerID string, doc *domain.StockDocument,
	items map[string]*domain.Item,
) ([]application.ProductionWrite, []domain.StockMovement, error) {

	productions := make([]application.ProductionWrite, 0)
	all := make([]domain.StockMovement, 0)

	for _, l := range doc.Lines {
		if !l.Produced {
			continue
		}
		rows, err := h.composition.Lines(ctx, sellerID, l.ItemID)
		if err != nil {
			return nil, nil, err
		}
		recipe := make([]domain.ComponentLine, 0, len(rows))
		unitNames := make(map[string]string, len(rows))
		var groupIDs []string
		for _, s := range rows {
			qty, err := domain.ParseQuantity(s.Quantity)
			if err != nil {
				return nil, nil, err
			}
			// Satır ya kalemi ya kategoriyi gösteriyor. Kategori satırının
			// tüketimi FIFO ile altındaki kalemlere dağılıyor; onun için
			// o kalemlerin sırası ve bakiyeleri lazım.
			var line domain.ComponentLine
			if s.ComponentGroupID != "" {
				line, err = domain.NewComponentGroupLine(s.ComponentGroupID,
					qty, s.Note, domain.ComponentBasis(s.Basis), s.BasisKey)
				groupIDs = append(groupIDs, s.ComponentGroupID)
			} else {
				line, err = domain.NewComponentLine(s.ComponentItemID, qty,
					s.Note, domain.ComponentBasis(s.Basis), s.BasisKey)
				unitNames[s.ComponentItemID] = s.UnitName
			}
			if err != nil {
				return nil, nil, err
			}
			recipe = append(recipe, line)
		}

		// ÖLÇÜ SEÇİLMİŞ doğrudan kalem satırları için o kalemlerin
		// kendi verisi lazım: ölçünün bir birimdeki değeri oradan
		// okunuyor. Hiçbiri ölçü seçmemişse sorgu açılmıyor.
		var itemsWithBasis []string
		for _, line := range recipe {
			if line.IsGroup() || line.Basis == domain.BasisItemUnit {
				continue
			}
			itemsWithBasis = append(itemsWithBasis, line.ComponentItemID)
		}
		itemBasisFacts := map[string]domain.GroupStockItem{}
		if len(itemsWithBasis) > 0 {
			itemBasisFacts, err = h.itemBasisFacts(ctx, sellerID, itemsWithBasis)
			if err != nil {
				return nil, nil, err
			}
		}

		// Kategori satırı yoksa sorgu hiç açılmıyor.
		groupStock := map[string][]domain.GroupStockItem{}
		if len(groupIDs) > 0 {
			groupStock, err = h.groupPools(ctx, sellerID, groupIDs)
			if err != nil {
				return nil, nil, err
			}
		}

		rec, err := domain.NewProductionRecord(domain.NewProductionRecordRequest{
			ID: h.ids.NewID(), SellerID: sellerID,
			ItemID: l.ItemID, ItemName: items[l.ItemID].Name,
			Produced: l.Quantity, Date: doc.Date, Note: l.Note,
			// Üretim maliyeti satırdan geliyor; verilmediyse kalemdeki
			// varsayılan kullanılıyor.
			UnitCost:   productionCost(l, items[l.ItemID]),
			DocumentID: doc.ID,
			Recipe:     recipe, UnitNames: unitNames,
			GroupStock: groupStock, ItemFacts: itemBasisFacts,
		})
		if err != nil {
			return nil, nil, err
		}

		movements := rec.Movements()
		for i := range movements {
			movements[i].ID = h.ids.NewID()
			if err := movements[i].Validate(); err != nil {
				return nil, nil, err
			}
		}
		productions = append(productions, application.ProductionWrite{
			Record: rec, Movements: movements,
		})
		all = append(all, movements...)
	}
	return productions, all, nil
}

// shortfallItems, fiş kaydedilince hangi kalemin ne kadar eksiye düşeceğini
// hesaplar. Bakiyeler TEK sorguda alınıyor; kalem başına ayrı sorgu yok.
func (h *CreateStockDocumentHandler) shortfallItems(
	ctx context.Context, sellerID string, movements []domain.StockMovement,
) ([]application.ShortfallView, error) {
	itemIDs := make([]string, 0, len(movements))
	seenItem := map[string]struct{}{}
	for _, m := range movements {
		if _, exists := seenItem[m.ItemID]; exists {
			continue
		}
		seenItem[m.ItemID] = struct{}{}
		itemIDs = append(itemIDs, m.ItemID)
	}

	balances, err := h.movements.OnHand(ctx, sellerID, itemIDs)
	if err != nil {
		return nil, err
	}
	for _, m := range movements {
		balances[m.ItemID] = balances[m.ItemID].Add(m.Quantity)
	}

	shortfalls := make([]application.ShortfallView, 0)
	for _, id := range itemIDs {
		after := balances[id]
		if !domain.IsNegativeBalance(after) {
			continue
		}
		it, err := h.items.FindByID(ctx, sellerID, id)
		if err != nil {
			return nil, err
		}
		names, err := h.units.Names(ctx, sellerID, []string{it.UnitID})
		if err != nil {
			return nil, err
		}
		shortfalls = append(shortfalls, application.ShortfallView{
			ItemID: it.ID, ItemName: it.Name,
			Shortfall: after.String(), UnitName: names[it.UnitID],
		})
	}
	return shortfalls, nil
}

// resolvePack, satırın ambalaj alanlarını okur.
//
// Üçü birden boşsa boş döner ve satır bugünkü gibi doğrudan miktarla
// çalışır. Bir kısmı doluysa reddediliyor: yarım ambalaj bilgisi hiçbir
// soruya cevap vermiyor — adı olup sayısı olmayan kayıt "kaç toptu"
// sorusunu cevaplayamıyor.
func resolvePack(l DocumentLineInput) (string, domain.Quantity, domain.Quantity, error) {
	name := strings.TrimSpace(l.PackName)
	quantityText := strings.TrimSpace(l.PackQuantity)
	contentsText := strings.TrimSpace(l.PackSize)

	if name == "" && quantityText == "" && contentsText == "" {
		return "", 0, 0, nil
	}
	if name == "" || quantityText == "" || contentsText == "" {
		return "", 0, 0, domain.ErrPackIncomplete()
	}

	quantity, err := domain.ParseQuantity(quantityText)
	if err != nil {
		return "", 0, 0, err
	}
	inner, err := domain.ParseQuantity(contentsText)
	if err != nil {
		return "", 0, 0, err
	}
	if quantity.IsZero() || inner.IsZero() {
		return "", 0, 0, domain.ErrPackIncomplete()
	}
	return name, quantity, inner, nil
}

// groupPools, kategorilerin kalemlerini FIFO sırasında ve HAVUZ PAYIYLA
// verir.
//
// Havuz payı kalemin "Ana Kalem Cinsinden Toplam" formülünün sonucu ve ANA
// KALEM biriminde: "15 top" değil "3750 yaprak". Reçetede kategori
// seçildiğinde miktar o birimde yazılıyor, tüketim ise kalemin kendi
// defterinden düşüyor; çevrimi domain yapıyor.
//
// Formül BAŞKA kayıtları çağırabiliyor: onlar da önce çözülüyor.
func (h *CreateStockDocumentHandler) groupPools(ctx context.Context,
	sellerID string, groupIDs []string) (map[string][]domain.GroupStockItem, error) {

	groups, err := h.items.GroupFIFO(ctx, sellerID, groupIDs)
	if err != nil {
		return nil, err
	}

	var formulas [][]domain.Token
	for _, items := range groups {
		for _, k := range items {
			formulas = append(formulas, application.FormulasOf(k.Attrs)...)
		}
	}
	outside, err := application.ResolveOutside(ctx, h.items, sellerID, formulas)
	if err != nil {
		return nil, err
	}

	out := map[string][]domain.GroupStockItem{}
	for groupID, items := range groups {
		for _, k := range items {
			row := domain.GroupStockItem{
				ItemID: k.ID, OnHand: k.Balance, UnitName: k.UnitName,
			}
			resolved, err := domain.ResolveAttributes(k.Attrs, k.Fields(), outside)
			if err != nil {
				// Bozuk formülü olan kalem havuza katkı vermiyor;
				// diğerleri çözülmeye devam ediyor. Bir kalemin kusuru
				// bütün üretimi durdurmuyor.
				out[groupID] = append(out[groupID], row)
				continue
			}
			// Bütün SAYISAL özellikler satıra giriyor: reçete satırı
			// ölçü olarak bunlardan birini seçmiş olabiliyor.
			row.Attributes = map[string]domain.Quantity{}
			for _, a := range resolved {
				if a.Value != "" {
					row.Attributes[a.Key] = a.Number
				}
				if a.Key == domain.GroupTotalAttributeKey && a.Value != "" {
					row.PoolAmount = a.Number
				}
			}
			out[groupID] = append(out[groupID], row)
		}
	}
	return out, nil
}

// productionCost, bir üretim satırının birim maliyetini seçer.
//
// Satırda verilen değer KALEMDEKİNİ EZİYOR: fiyat ürettiren kişiye göre
// değişiyor ve kalemdeki değer yalnız varsayılan. Satırda da yoksa kalemin
// değeri kullanılıyor; o da yoksa maliyet boş kalıyor.
func productionCost(l domain.DocumentLine, item *domain.Item) *domain.Money {
	if l.ProductionCost != nil {
		return l.ProductionCost
	}
	if item != nil {
		return item.ProductionCost
	}
	return nil
}

// itemBasisFacts, DOĞRUDAN kalem satırlarının ölçü verisini verir.
//
// Reçete satırı ölçü olarak kalemin bir SAYISAL ÖZELLİĞİNİ seçmiş olabiliyor
// ("A4 Kağıdı Adedi"). O zaman bir kalem biriminde kaç ölçü olduğunu o
// özelliğin değeri söylüyor ve değer okuma anında hesaplanıyor — özellik
// bir formül olabiliyor.
//
// groupPools ile aynı işi yapıyor, farkı kategori değil kalem listesi
// alması. İkisi tek işleve indirilmedi çünkü biri kategoriyi FIFO sırasında
// açıyor, öteki açmıyor; ortak kısım ResolveAttributes'ın kendisi.
func (h *CreateStockDocumentHandler) itemBasisFacts(ctx context.Context,
	sellerID string, itemIDs []string) (map[string]domain.GroupStockItem, error) {

	items, err := h.items.FormulaSources(ctx, sellerID, itemIDs, nil)
	if err != nil {
		return nil, err
	}

	var formulas [][]domain.Token
	for _, k := range items {
		formulas = append(formulas, application.FormulasOf(k.Attrs)...)
	}
	outside, err := application.ResolveOutside(ctx, h.items, sellerID, formulas)
	if err != nil {
		return nil, err
	}

	out := map[string]domain.GroupStockItem{}
	for _, k := range items {
		row := domain.GroupStockItem{
			ItemID: k.ID, OnHand: k.Balance, UnitName: k.UnitName,
			Attributes: map[string]domain.Quantity{},
		}
		resolved, err := domain.ResolveAttributes(k.Attrs, k.Fields(), outside)
		if err != nil {
			// Bozuk formüllü kalemin ölçüsü okunamıyor; domain bunu
			// hata olarak bildiriyor. Burada susmak yanlış miktar
			// düşürürdü.
			out[k.ID] = row
			continue
		}
		for _, a := range resolved {
			if a.Value != "" {
				row.Attributes[a.Key] = a.Number
			}
			if a.Key == domain.GroupTotalAttributeKey && a.Value != "" {
				row.PoolAmount = a.Number
			}
		}
		out[k.ID] = row
	}
	return out, nil
}

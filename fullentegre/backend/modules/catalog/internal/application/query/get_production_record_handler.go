// ROL:     INBOUND PORT
//          "Üretim kaydını getir" sorgusu ve handler'ı. Kaydın DONDURULMUŞ
//          reçete kopyasını döner.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// GetProductionRecordRequest, tek üretim kaydı isteği.
type GetProductionRecordRequest struct {
	RecordID string `params:"id"`
	SellerID string `query:"seller_id"`
}

// GetProductionRecordHandler, kaydı dondurulmuş kopyasıyla döner.
type GetProductionRecordHandler struct {
	production application.ProductionRepository
	items      application.ItemRepository
	units      application.UnitRepository
	movements  application.MovementRepository
}

func NewGetProductionRecordHandler(
	production application.ProductionRepository,
	items application.ItemRepository,
	units application.UnitRepository,
	movements application.MovementRepository,
) *GetProductionRecordHandler {
	return &GetProductionRecordHandler{
		production: production, items: items, units: units,
		movements: movements,
	}
}

// Handle, kaydı döner.
//
// Bileşenler kaydın KENDİ kopyasından okunuyor, kalemin BUGÜNKÜ reçetesinden
// değil. Reçete sonradan düzeltilmiş olsa bile bu kayıt o gün hangi
// bileşenden ne kadar tükendiğini söylemeye devam ediyor (ADR-0041 §8).
//
// Birim adı da kopyadan geliyor: birim kaydı sonradan yeniden adlandırılsa
// bile kaydın anlattığı şey değişmiyor.
func (h *GetProductionRecordHandler) Handle(ctx context.Context, req *GetProductionRecordRequest) (*application.ProductionDetail, error) {
	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}
	rec, closed, err := h.production.FindByID(ctx, req.SellerID, req.RecordID)
	if err != nil {
		return nil, err
	}

	item, err := h.items.FindByID(ctx, req.SellerID, rec.ItemID)
	if err != nil {
		return nil, err
	}
	unitNames, err := h.units.Names(ctx, req.SellerID, []string{item.UnitID})
	if err != nil {
		return nil, err
	}

	// Bileşenlerin BUGÜNKÜ bakiyesi tek sorguda okunuyor — yalnız
	// gösterim için. Okumak stoğa dokunmuyor: stok yalnız stok girişi ve
	// stok çıkışıyla değişiyor.
	producedQuantity := rec.ProducedQuantity
	if producedQuantity.IsNegative() {
		producedQuantity = producedQuantity.Negate()
	}

	componentIDs := make([]string, 0, len(rec.Components))
	for _, c := range rec.Components {
		componentIDs = append(componentIDs, c.ComponentItemID)
	}
	balances, err := h.movements.OnHand(ctx, req.SellerID, componentIDs)
	if err != nil {
		return nil, err
	}

	// ÖLÇÜ CİNSİNDEN STOK: reçete yaprakla konuşurken stoğu topla
	// göstermek karşılaştırılamaz iki sayıyı yan yana koymak oluyordu.
	// Her bileşenin bugünkü stoğu, satırın kendi ölçüsüne çevriliyor.
	basisStocks, err := h.stockInBasisUnits(ctx, req.SellerID,
		componentIDs, balances)
	if err != nil {
		return nil, err
	}

	components := make([]application.FrozenComponentView, 0, len(rec.Components))
	for _, c := range rec.Components {
		name := ""
		if componentItem, err := h.items.FindByID(ctx, req.SellerID, c.ComponentItemID); err == nil {
			name = componentItem.Name
		}
		absolute := c.TotalQuantity
		if absolute.IsNegative() {
			absolute = absolute.Negate()
		}
		// Kategori satırının ANA KALEM adı: kullanıcı reçeteye
		// kategoriyi yazdı, defter altındaki kalemi yazıyor. İkisi de
		// gösterilmezse satır tanınmıyor.
		groupName := ""
		if c.FromGroupID != "" {
			if name, err := h.items.GroupName(ctx, req.SellerID, c.FromGroupID); err == nil {
				groupName = name
			}
		}

		// ÖLÇÜ KAYITTAN okunuyor, bugünkü reçeteden değil: reçete
		// sonradan başka bir ölçüye çevrilse bile bu kayıt o gün
		// hangi ölçüyle hesaplandığını söylemeye devam ediyor.
		basisName := ""
		basisQuantity := ""
		switch c.Basis {
		case domain.BasisAttribute:
			basisName = c.BasisKey
		case domain.BasisGroupTotal:
			basisName = domain.GroupTotalAttributeKey
		}
		if basisName != "" {
			// Çevrimsiz ölçüde iki sayı aynı olurdu; aynı sayıyı iki
			// kez göstermek kafa karıştırıyor.
			absoluteBasis := c.BasisQuantity
			if absoluteBasis.IsNegative() {
				absoluteBasis = absoluteBasis.Negate()
			}
			basisQuantity = absoluteBasis.String()
		}

		// Satırın kendi ölçüsündeki bugünkü stok ve tüketim.
		consumed := c.BasisQuantity
		if consumed.IsNegative() {
			consumed = consumed.Negate()
		}
		basisStock := balances[c.ComponentItemID]
		if c.Basis != domain.BasisItemUnit {
			basisStock = basisStocks[c.ComponentItemID]
		}

		components = append(components, application.FrozenComponentView{
			ComponentItemID: c.ComponentItemID,
			ComponentName:   name,
			UnitQuantity:    c.UnitQuantity.String(),
			TotalQuantity:   absolute.String(),
			UnitName:        c.UnitName,
			FromGroupID:     c.FromGroupID,
			FromGroupName:   groupName,
			BasisLabel:      basisName,
			BasisQuantity:   basisQuantity,
			CurrentStock:    balances[c.ComponentItemID].String(),
			BasisStock:      basisStock.String(),
			BasisRemaining:  basisStock.Add(consumed.Negate()).String(),
		})
	}

	return &application.ProductionDetail{
		ProductionSummary: application.ProductionSummary{
			ID: rec.ID, ItemID: item.ID, ItemName: item.Name,
			StockCode:        item.StockCode,
			ProducedQuantity: producedQuantity.String(),
			UnitName:         unitNames[item.UnitID],
			Date:             rec.Date, Note: rec.Note,
			ComponentCount: len(rec.Components),
			DocumentID:     rec.DocumentID,
			Reversed:       closed,
		},
		Components: components,
	}, nil
}

// stockInBasisUnits, bileşenlerin bugünkü stoğunu ÖLÇÜ CİNSİNDEN verir.
//
// Reçete "0,25 yaprak" diyorsa stoğu "5 top" diye göstermek
// karşılaştırılamaz iki sayıyı yan yana koymak oluyor. Her kalemin
// bugünkü stoğu kendi ölçüsüne çevriliyor:
//
//	item_unit    çevrim yok      stok = bakiye
//	group_total  "Ana Kalem Cinsinden Toplam" formülünün bugünkü sonucu
//	attribute    bakiye × özelliğin değeri
//
// Okunamayan formül SESSİZ GEÇİLMİYOR değil, o kalem için sıfır dönüyor:
// bir kalemin kusurlu formülü bütün detay penceresini düşürmemeli.
func (h *GetProductionRecordHandler) stockInBasisUnits(ctx context.Context,
	sellerID string, itemIDs []string,
	balances map[string]domain.Quantity) (map[string]domain.Quantity, error) {

	out := map[string]domain.Quantity{}
	if len(itemIDs) == 0 {
		return out, nil
	}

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

	for _, k := range items {
		out[k.ID] = balances[k.ID]
		resolved, err := domain.ResolveAttributes(k.Attrs, k.Fields(), outside)
		if err != nil {
			continue
		}
		for _, a := range resolved {
			if a.Key == domain.GroupTotalAttributeKey && a.Value != "" {
				out[k.ID] = a.Number
			}
		}
	}
	return out, nil
}

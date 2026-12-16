// ROL:     INBOUND PORT
//          "Kalemin reçetesini yaz" komutu ve handler'ı. Çevrim kontrolü
//          domain'de; graf buradan veriliyor (design.md §8).
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// ComponentLineInput, istekteki bir bileşen satırı.
//
// Birim alanı YOK: satırın birimi bileşen kaleminin kendi biriminden geliyor
// ve seçilemiyor. İstekte birim kabul etsek kullanıcı başka birimde miktar
// yazabilir ve iki birim arasında sabit bir çevrim olmadığı için o miktar
// anlamsız olur.
type ComponentLineInput struct {
	// ComponentItemID ya da ComponentGroupID veriliyor; ikisi birden
	// değil. Kategori satırının tüketimi FIFO ile altındaki kalemlere
	// dağılıyor.
	ComponentItemID  string `json:"component_item_id"`
	ComponentGroupID string `json:"component_group_id"`

	Quantity string `json:"quantity"`
	Note     string `json:"note"`

	// Basis, miktarın HANGİ ÖLÇÜDE yazıldığı: item_unit · group_total ·
	// attribute. Boş gelirse item_unit — eski istemciler bugünkü
	// davranışta kalıyor.
	//
	// BasisKey yalnız attribute türünde dolu: o kalemin sayısal
	// özelliğinin adı. Ad kodda yazmıyor, kalemin kendi verisinden
	// geliyor.
	Basis    string `json:"basis"`
	BasisKey string `json:"basis_key"`
}

// SetComponentLinesRequest, kalemin bileşen kümesini TAMAMEN değiştirir.
type SetComponentLinesRequest struct {
	ItemID   string `params:"id"`
	SellerID string `json:"seller_id"`

	Lines []ComponentLineInput `json:"lines"`
}

// SetComponentLinesHandler, reçeteyi yazar.
type SetComponentLinesHandler struct {
	items       application.ItemRepository
	composition application.CompositionRepository
}

func NewSetComponentLinesHandler(
	items application.ItemRepository,
	composition application.CompositionRepository,
) *SetComponentLinesHandler {
	return &SetComponentLinesHandler{items: items, composition: composition}
}

func (h *SetComponentLinesHandler) Handle(ctx context.Context, req *SetComponentLinesRequest) (*application.ComponentLineList, error) {
	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}
	if _, err := h.items.FindByID(ctx, req.SellerID, req.ItemID); err != nil {
		return nil, err
	}

	lines := make([]domain.ComponentLine, 0, len(req.Lines))
	componentIDs := make([]string, 0, len(req.Lines)+1)
	for _, l := range req.Lines {
		qty, err := domain.ParseQuantity(l.Quantity)
		if err != nil {
			return nil, err
		}
		// KATEGORİ satırı: tüketim altındaki kalemlere FIFO ile
		// dağılacak. Çevrim denetimine girmiyor çünkü kategori bir kalem
		// değil — kendi reçetesi yok ve bir çevrimin halkası olamıyor.
		// Kategorinin altındaki kalem üst kalemin kendisiyse tüketim
		// onu atlıyor (distributeFIFO bakiyesi olmayanı zaten atlıyor).
		if l.ComponentGroupID != "" {
			line, err := domain.NewComponentGroupLine(l.ComponentGroupID,
				qty, l.Note, domain.ComponentBasis(l.Basis), l.BasisKey)
			if err != nil {
				return nil, err
			}
			// Kategorinin kendi satıcısına ait olduğu doğrulanıyor
			// (ADR-0036): başka satıcının kategorisi reçeteye giremiyor.
			//
			// GroupName bulunamayan kategoride BOŞ AD dönüyor, hata
			// değil — kategorisiz kalem için öyle tasarlandı. Burada
			// boş ad "bu satıcının böyle bir kategorisi yok" demek ve
			// reddedilmek zorunda; yoksa başka satıcının kategorisi
			// sessizce reçeteye girerdi.
			groupName, err := h.items.GroupName(ctx, req.SellerID,
				l.ComponentGroupID)
			if err != nil {
				return nil, err
			}
			if groupName == "" {
				return nil, domain.ErrItemNotFound()
			}
			lines = append(lines, line)
			continue
		}

		line, err := domain.NewComponentLine(l.ComponentItemID, qty, l.Note,
			domain.ComponentBasis(l.Basis), l.BasisKey)
		if err != nil {
			return nil, err
		}
		// Bileşenin kendi satıcısına ait olduğu doğrulanıyor: başka
		// satıcının kalemi reçeteye giremiyor (ADR-0036).
		if _, err := h.items.FindByID(ctx, req.SellerID, l.ComponentItemID); err != nil {
			return nil, err
		}
		lines = append(lines, line)
		componentIDs = append(componentIDs, l.ComponentItemID)
	}
	componentIDs = append(componentIDs, req.ItemID)

	// Adlar çevrim hatasında kullanıcıya gösterilmek üzere alınıyor; kimlik
	// göstermek işe yaramıyor.
	names, err := h.composition.ItemNames(ctx, req.SellerID, componentIDs)
	if err != nil {
		return nil, err
	}
	name := func(id string) string {
		if a, ok := names[id]; ok && a != "" {
			return a
		}
		return id
	}

	// Doğrudan kendini içerme ve aynı bileşenin iki satırda geçmesi.
	if err := domain.ValidateComponentSet(req.ItemID, lines, name); err != nil {
		return nil, err
	}

	// Dolaylı çevrim: grafı depo veriyor, kararı domain veriyor. domain
	// veritabanı görmüyor (ADR-0005).
	graph, err := h.composition.Graph(ctx, req.SellerID)
	if err != nil {
		return nil, err
	}
	// Yazılacak satırlar grafa işleniyor ki eski satırlar yanlış çevrim
	// uyarısı doğurmasın.
	graph[req.ItemID] = componentIDs[:len(componentIDs)-1]
	for _, l := range lines {
		// Kategori satırı çevrim doğuramıyor: kategori bir kalem değil,
		// kendi reçetesi yok ve zincirin halkası olamıyor.
		if l.IsGroup() {
			continue
		}
		path := domain.CyclePath(req.ItemID, l.ComponentItemID, graph)
		if len(path) == 0 {
			continue
		}
		// Çevrim var. Yol KİMLİK taşıyor; kullanıcıya kimlik gösterilmez,
		// o yüzden yoldaki kalemlerin adları ayrıca alınıyor. Yol graf
		// içinden geçtiği için istekte geçmeyen kalemler de içerebiliyor.
		pathNames, err := h.composition.ItemNames(ctx, req.SellerID, path)
		if err != nil {
			return nil, err
		}
		readOnly := make([]string, 0, len(path))
		for _, id := range path {
			if a, ok := pathNames[id]; ok && a != "" {
				readOnly = append(readOnly, a)
				continue
			}
			readOnly = append(readOnly, id)
		}
		return nil, domain.ErrComponentCycle(readOnly)
	}

	if err := h.composition.SetLines(ctx, req.SellerID, req.ItemID, lines); err != nil {
		return nil, err
	}
	rows, err := h.composition.Lines(ctx, req.SellerID, req.ItemID)
	if err != nil {
		return nil, err
	}
	out := application.ComponentLineList(rows)
	if out == nil {
		out = application.ComponentLineList{}
	}
	return &out, nil
}

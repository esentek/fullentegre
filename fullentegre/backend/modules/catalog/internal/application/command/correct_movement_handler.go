// ROL:     INBOUND PORT
//          "Hareketi düzelt" komutu ve handler'ı.
//
//          Yanlış girilmiş hareket silinmiyor. Düzeltme TEK işlemde iki
//          satır yazıyor: eskinin tersi ve yeni doğrusu. Üç satır da
//          defterde duruyor ve net etki yalnız düzeltilmiş miktar kadar
//          oluyor.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"
	"strings"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
	"fullentegre/pkg/apperr"
)

// CorrectMovementRequest, hareket düzeltme isteği.
//
// Kalem, fiş ve tür DEĞİŞMİYOR: düzeltme "bu satırı yanlış girdim" demek,
// "başka bir kalemin hareketiydi" demek değil. Kalem yanlışsa hareket geri
// alınıp doğru kaleme yeni hareket yazılıyor.
type CorrectMovementRequest struct {
	MovementID string `params:"id"`
	SellerID   string `json:"seller_id"`

	Quantity  string `json:"quantity"`
	UnitPrice string `json:"unit_price"`

	SupplierID      string `json:"supplier_id"`
	SupplierBrandID string `json:"supplier_brand_id"`
	SupplierBarcode string `json:"supplier_barcode"`
	PurchaseURL     string `json:"purchase_url"`
	VATRate         string `json:"vat_rate"`
	Description     string `json:"description"`

	Reason     string `json:"reason"`
	ReasonNote string `json:"reason_note"`
}

// CorrectMovementHandler, düzeltmeyi yazar.
type CorrectMovementHandler struct {
	items     application.ItemRepository
	movements application.MovementRepository
	brands    application.BrandRepository
	ids       application.IDGenerator
}

func NewCorrectMovementHandler(
	items application.ItemRepository,
	movements application.MovementRepository,
	brands application.BrandRepository,
	ids application.IDGenerator,
) *CorrectMovementHandler {
	return &CorrectMovementHandler{
		items: items, movements: movements, brands: brands, ids: ids,
	}
}

// Handle, ters hareketi ve yeni doğrusunu tek işlemde yazar.
func (h *CorrectMovementHandler) Handle(ctx context.Context, req *CorrectMovementRequest) (*application.MovementListResponse, error) {
	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	primary, err := h.movements.FindOpenMovement(ctx, req.SellerID, req.MovementID)
	if err != nil {
		// Kapanmış hareketin mesajı düzeltme bağlamında başka: kullanıcı
		// hareketi kapatmaya değil düzeltmeye çalıştı ve ne yapması
		// gerektiğini okumak zorunda.
		if apperr.CodeOf(err) == "catalog.already_reversed" {
			return nil, domain.ErrMovementAlreadyCorrected()
		}
		return nil, err
	}

	// AÇILIŞ DÜZELTİLMİYOR. Düzeltme eski satırı kapatıp yenisini yazıyor;
	// açılışta bu, defterin başlangıç noktasını kapatmak demek. Açılışın
	// miktarı kalem ekranındaki eldeki miktar kutusundan düzeltiliyor.
	if primary.Kind == domain.KindOpening {
		return nil, domain.ErrOpeningNotReversible()
	}

	// Düzeltme YALNIZ elle girilen hareketler için. Satış, üretim girişi ve
	// üretim tüketimi elle girilmiyor; onları doğuran kaydın kendisi
	// düzeltiliyor.
	if !primary.Kind.ManualEntry() {
		return nil, domain.ErrMovementKindInvalid(string(primary.Kind))
	}

	mustQuantity, err := domain.ParseQuantity(req.Quantity)
	if err != nil {
		return nil, err
	}
	// Yön asıl hareketten geliyor: çıkışın düzeltmesi de çıkış. Kullanıcı
	// ekrana eksi sayı yazmıyor.
	if primary.Quantity.IsNegative() && !mustQuantity.IsNegative() {
		mustQuantity = mustQuantity.Negate()
	}

	var price *domain.Money
	if strings.TrimSpace(req.UnitPrice) != "" {
		m, err := domain.ParseMoney(req.UnitPrice)
		if err != nil {
			return nil, err
		}
		price = &m
	}

	var vat *domain.Quantity
	if strings.TrimSpace(req.VATRate) != "" {
		q, err := domain.ParseQuantity(req.VATRate)
		if err != nil {
			return nil, err
		}
		vat = &q
	}

	// Marka KİMLİĞİ geliyor, harekete markanın ADI donduruluyor.
	var brandName string
	if req.SupplierBrandID != "" {
		brandName, err = h.brands.FindNameByID(ctx, req.SellerID, req.SupplierBrandID)
		if err != nil {
			return nil, err
		}
	}

	reversal, updated, err := primary.Correct(h.ids.NewID(), h.ids.NewID(),
		domain.CorrectionRequest{
			Quantity:        mustQuantity,
			UnitPrice:       price,
			SupplierID:      req.SupplierID,
			Reason:          domain.MovementReason(req.Reason),
			ReasonNote:      req.ReasonNote,
			SupplierBrand:   brandName,
			SupplierBarcode: req.SupplierBarcode,
			PurchaseURL:     req.PurchaseURL,
			Description:     req.Description,
			VATRate:         vat,
			// Ambalaj bilgisi düzeltmeye TAŞINMIYOR: düzeltilen şey
			// miktarın kendisi ve ambalaj çarpanı o miktarı yeniden
			// hesaplamaya çalışır.
		})
	if err != nil {
		return nil, err
	}

	// Kalemin alanları yalnız GİREN hareketin düzeltmesinde tazeleniyor.
	var refresh []application.ItemFieldRefresh
	if !updated.Quantity.IsNegative() {
		refresh = []application.ItemFieldRefresh{{
			ItemID:          updated.ItemID,
			SupplierID:      req.SupplierID,
			BrandID:         req.SupplierBrandID,
			SupplierBarcode: req.SupplierBarcode,
			PurchaseURL:     req.PurchaseURL,
			VATRate:         vat,
		}}
	}

	if err := h.movements.CreateCorrection(ctx, reversal, updated, refresh); err != nil {
		return nil, err
	}

	// Yanıt üç satırın hepsini değil, YENİ satırı taşıyor: ekran listeyi
	// yeniden yüklüyor ve kapanmışlar varsayılan olarak gizli.
	absolute := updated.Quantity
	if absolute.IsNegative() {
		absolute = absolute.Negate()
	}
	return &application.MovementListResponse{
		Movements: []application.MovementView{{
			ID:                 updated.ID,
			Kind:               string(updated.Kind),
			KindText:           application.MovementKindText(updated.Kind),
			Inbound:            !updated.Quantity.IsNegative(),
			Quantity:           absolute.String(),
			CorrectsMovementID: updated.CorrectsMovementID,
		}},
		Page: application.Page{Total: 1, Limit: 1},
	}, nil
}

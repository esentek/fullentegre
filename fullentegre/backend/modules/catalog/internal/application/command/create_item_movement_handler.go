// ROL:     INBOUND PORT
//          "Tek kalemin stoğuna giriş / çıkış yap" komutu ve handler'ı.
//
//          Kalem listesindeki satırdan açılan ekranın arkasındaki komut.
//          Toplu Hareket Girişi ekranının mantığını TEKRAR YAZMIYOR: tek
//          satırlık bir fiş kurup var olan fiş yazma yolunu çağırıyor.
//          Reçete tüketimi, üretim kaydının dondurulması ve kategori
//          bileşenlerinin FIFO dağıtımı böylece aynı kodda kalıyor.
// KALIP:   Command Handler (CQRS) + Facade (GoF, yapısal)

package command

import (
	"context"
	"strings"
	"time"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// CreateItemMovementRequest, tek kalemlik stok hareketi isteği.
//
// Fiş türü BURADA SORULMUYOR; Direction'dan türetiliyor. Kullanıcı ekranda
// "Stok Girişi Yap" ya da "Stok Çıkışı Yap" seçiyor, "mal girişi fişi mi
// çıkış fişi mi" diye bir soruyla karşılaşmıyor.
type CreateItemMovementRequest struct {
	ItemID   string `params:"id"`
	SellerID string `json:"seller_id"`

	// Direction, "in" ya da "out".
	Direction string `json:"direction"`

	// EntryKind, GİRİŞİN NEREDEN GELDİĞİ: "production" ya da "supply".
	//
	// REÇETENİN VARLIĞINDAN TÜRETİLMİYOR. Önceden öyleydi: reçetesi olan
	// kaleme giriş yapmak otomatik olarak üretim sayılıyor ve bileşenler
	// düşüyordu. Yanlış — bir kalemin reçetesi olması onu her girişte
	// ÜRETTİĞİMİZ anlamına gelmiyor. Aynı poşeti kendimiz de üretiyor
	// olabiliriz, hazır da alıyor olabiliriz.
	//
	// Varsayılan "supply": soru sorulmadıysa stok yalnızca ekleniyor,
	// kimsenin bileşeni sessizce eksilmiyor.
	EntryKind string `json:"entry_kind"`

	// ProductionCost, ÜRETİM girişinin birim maliyeti.
	//
	// Boş geçilirse kalemdeki varsayılan kullanılıyor. Tedarik girişinde
	// okunmuyor: orada ödenen para birim maliyetidir, üretim maliyeti
	// değil.
	ProductionCost string `json:"production_cost"`

	// Date boş geçilebilir; boşsa bugünün tarihi yazılıyor.
	Date string `json:"date"`

	Quantity string `json:"quantity"`

	// ── Yalnız girişte ──
	UnitPrice       string `json:"unit_price"`
	SupplierID      string `json:"supplier_id"`
	SupplierBrandID string `json:"supplier_brand_id"`
	SupplierBarcode string `json:"supplier_barcode"`
	PurchaseURL     string `json:"purchase_url"`
	VATRate         string `json:"vat_rate"`
	WaybillNo       string `json:"waybill_no"`

	// ── Yalnız çıkışta ──
	//
	// Sebep KAPALI listeden: fire analizi "en çok hangi sebepten kaybediyoruz"
	// sorusuna cevap vermek zorunda ve serbest metinde aynı sebep beş
	// yazımla girilip gruplanamıyor.
	Reason     string `json:"reason"`
	ReasonNote string `json:"reason_note"`

	Description string `json:"description"`

	// ConfirmNegative, eksiye düşme uyarısının onaylandığını söyler.
	ConfirmNegative bool `json:"confirm_negative"`
}

// CreateItemMovementHandler, tek kalemlik hareketi yazar.
//
// Kendi SQL'i yok: fiş handler'ını çağırıyor.
type CreateItemMovementHandler struct {
	documents *CreateStockDocumentHandler
}

func NewCreateItemMovementHandler(
	documents *CreateStockDocumentHandler,
) *CreateItemMovementHandler {
	return &CreateItemMovementHandler{documents: documents}
}

// Handle, tek satırlık fişi kurar ve fiş handler'ına verir.
//
// ÇIKIŞIN SEBEBİ FİŞ TÜRÜNÜ BELİRLİYOR. Kullanıcıya dört seçenek
// gösteriliyor — Satış · Ziyan · Fire · Numune — ve defterde ikisi çıkış
// fişi, biri fire fişi oluyor:
//
//	Satış  -> çıkış fişi, sebep satış
//	Numune -> çıkış fişi, sebep numune
//	Ziyan  -> çıkış fişi, sebep hasar
//	Fire   -> FİRE fişi, sebebi kullanıcı fire listesinden seçiyor
//
// Fire'ın ayrı fiş olmasının sebebi: fire analizi fire fişlerini kendi
// sebepleriyle grupluyor. Fire'ı çıkış fişine yazmak o analizi kör ederdi.
func (h *CreateItemMovementHandler) Handle(ctx context.Context, req *CreateItemMovementRequest) (*application.DocumentSaveResult, error) {
	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}
	if strings.TrimSpace(req.ItemID) == "" {
		return nil, domain.ErrItemNotFound()
	}

	inbound := strings.TrimSpace(req.Direction) != "out"

	// Tarih boşsa BUGÜN. Ekran tarih sormuyor: tek kalemlik hareket
	// girildiği gün yazılıyor ve kullanıcı her girişte aynı tarihi
	// doldurmuyor. Geçmişe dönük kayıt toplu fiş ekranından yapılıyor,
	// orada tarih alanı var.
	date := strings.TrimSpace(req.Date)
	if date == "" {
		date = domain.Today(time.Now())
	}

	documentKind := string(domain.DocumentGoodsReceipt)
	if !inbound {
		documentKind = string(domain.DocumentIssue)
		if domain.MovementReason(req.Reason).ScrapReason() {
			documentKind = string(domain.DocumentScrap)
		}
	}

	row := DocumentLineInput{
		ItemID:      req.ItemID,
		Quantity:    req.Quantity,
		Description: req.Description,
	}

	// ÜRETİM Mİ TEDARİK Mİ: kullanıcı söylüyor, program tahmin etmiyor.
	//
	// BoughtReady true ise fiş yazma yolu bileşenlere dokunmuyor ve üretim
	// kaydı doğurmuyor; yalnız stok ekliyor.
	row.BoughtReady = strings.TrimSpace(req.EntryKind) != kindProduction
	if !row.BoughtReady {
		row.ProductionCost = req.ProductionCost
	}
	if inbound {
		row.UnitPrice = req.UnitPrice
		row.SupplierID = req.SupplierID
		row.SupplierBrandID = req.SupplierBrandID
		row.SupplierBarcode = req.SupplierBarcode
		row.PurchaseURL = req.PurchaseURL
		row.VATRate = req.VATRate
	} else {
		// Çıkışta satın alma bilgisi SORULMUYOR ve gönderilse bile
		// yazılmıyor: çıkışın tedarikçisi, maliyeti ve KDV oranı yok.
		row.Reason = req.Reason
		row.ReasonNote = req.ReasonNote
	}

	return h.documents.Handle(ctx, &CreateStockDocumentRequest{
		SellerID:  req.SellerID,
		Kind:      documentKind,
		Date:      date,
		WaybillNo: req.WaybillNo,
		// Ortak tedarikçi satıra yerleşiyor; tek satır olduğu için ikisi
		// aynı değer.
		SupplierID: lineSupplier(inbound, req.SupplierID),
		Lines:      []DocumentLineInput{row},
		// Kalemin alanları YALNIZ GİRİŞTE tazeleniyor: çıkış ekranı
		// tedarikçi ve maliyet sormuyor, o yüzden kalemin tanımına da
		// dokunmuyor.
		RefreshItemFields: inbound,
		ConfirmNegative:   req.ConfirmNegative,
	})
}

// lineSupplier, fişin ortak tedarikçisini verir. Çıkışta boş.
func lineSupplier(inbound bool, supplierID string) string {
	if !inbound {
		return ""
	}
	return supplierID
}

// kindProduction, giriş türünün "ürettim" değeri.
//
// Öteki değer "supply" (tedarik): dışarıdan alındı. Sabit burada duruyor
// ki istek gövdesindeki yazım ile karşılaştırma tek yerde olsun.
const kindProduction = "production"

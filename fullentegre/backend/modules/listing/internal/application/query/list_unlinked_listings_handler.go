// ROL:     INBOUND PORT
//          Hiçbir varyanta bağlanmamış ilanları listeler
//          (change 20 · 6.9).
// KALIP:   Query Handler (CQRS) — YALNIZ OKUYOR

package query

import (
	"context"
	"strconv"
	"strings"
	"time"

	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/domain"
)

// ListUnlinkedListingsRequest, bağlanmamış ilanları isteme.
type ListUnlinkedListingsRequest struct {
	SellerID string `query:"seller_id"`

	// Channel, kanal süzgeci. BOŞ GEÇİLEBİLİR: boşsa bütün kanallar.
	//
	// NEDEN SÜZGEÇ VAR: dört mağazanın ilanları tek listede toplanınca
	// kullanıcı "Trendyol'da neyim bağlanmamış" sorusunu
	// cevaplayamıyor. Süzgeç sunucuda çalışıyor, ekranda değil —
	// sayfalama sunucuda ve ekranda süzmek sayfa sayısını bozardı.
	Channel string `query:"channel"`

	Limit  int `query:"limit"`
	Offset int `query:"offset"`
}

// ListUnlinkedListingsHandler, bağlanmamış ilanları verir.
//
// NEDEN BÖYLE BİR LİSTE VAR: pazaryerinde ilan duruyor ama bizde
// karşılığı yok. Daha önce kullanılan sistemde bu ilanlar elle
// bağlanıyordu ve bağ kurulana kadar hiçbir işe girmiyorlardı — stok
// ve fiyat güncellemesi onlara ulaşmıyordu.
//
// SATIRLARI ÇEKME İŞİ ÜRETİYOR (change 20 · 11.2): mutabakat döngüsü
// yalnız bizde zaten satırı olan ilanları tazeliyor, bizde karşılığı
// olmayanı hiç göremiyor.
//
// SAYFALI: satıcının binlerce ilanı olabiliyor. Tamamı tek yanıtta
// dönseydi ekran açılmazdı.
type ListUnlinkedListingsHandler struct {
	unlinked application.UnlinkedListingRepository

	// sellers, satıcı adlarının kaynağı. Nil verilebilir: ad
	// bulunamazsa ekran kimliği gösteriyor.
	//
	// NEDEN AD GEREKİYOR: aynı barkod iki satıcının mağazasında ayrı
	// ayrı durabiliyor (ADR-0048) ve kullanıcı hangi satırın hangi
	// mağaza olduğunu kimlikten okuyamıyor.
	sellers application.SellerDirectory
}

func NewListUnlinkedListingsHandler(
	unlinked application.UnlinkedListingRepository,
	sellers application.SellerDirectory,
) *ListUnlinkedListingsHandler {
	return &ListUnlinkedListingsHandler{
		unlinked: unlinked, sellers: sellers,
	}
}

// Handle, bağlanmamış ilanları verir.
func (h *ListUnlinkedListingsHandler) Handle(ctx context.Context,
	req *ListUnlinkedListingsRequest) (
	*application.UnlinkedListingsResponse, error) {

	if strings.TrimSpace(req.SellerID) == "" {
		return nil, domain.ErrOwnerRequired()
	}

	limit := pageSize(req.Limit)
	offset := pageOffset(req.Offset)

	rows, total, err := h.unlinked.List(ctx, req.SellerID,
		strings.TrimSpace(req.Channel), limit, offset)
	if err != nil {
		return nil, err
	}

	names := h.sellerNames(ctx)

	out := &application.UnlinkedListingsResponse{
		Listings: make([]application.UnlinkedListingView, 0, len(rows)),
		Page: application.Page{
			Total: total, Limit: limit, Offset: offset,
		},
	}
	for _, u := range rows {
		out.Listings = append(out.Listings,
			application.UnlinkedListingView{
				ID:              u.ID,
				Channel:         u.Channel,
				TargetPartnerID: u.TargetPartnerID,
				TargetName:      names[u.TargetPartnerID],
				Barcode:         u.Barcode,
				MerchantSKU:     u.MerchantSKU,
				ExternalID:      u.ExternalID,
				// HAM VERİ OLDUĞU GİBİ (ADR-0054 §1, §4): başlık,
				// statü ve sebep pazaryerinin kendi kelimesiyle
				// dönüyor.
				ListingTitle:   u.ListingTitle,
				ExternalStatus: u.ExternalStatus,
				StatusReason:   u.StatusReason,
				Stock:          stockMetni(u.Stock),
				ListPrice:      moneyText(u.ListPrice),
				SalePrice:      moneyText(u.SalePrice),
				// ADAY — KURULMUŞ BAĞ DEĞİL (change 20 · 11.3).
				CandidateProductID: u.CandidateProductID,
				CandidateVariantID: u.CandidateVariantID,
				CandidateSource:    u.CandidateSource,
				SeenAt:             zamanMetni(u.SeenAt),
			})
	}
	return out, nil
}

// sellerNames, satıcı kimliğinden adına eşleme verir.
//
// HATA YUTULUYOR VE BOŞ HARİTA DÖNÜYOR: ad bulunamazsa ekran kimliği
// gösteriyor. Listeyi hiç göstermemek, ad eksikliğine verilecek çok
// ağır bir cevap olurdu.
func (h *ListUnlinkedListingsHandler) sellerNames(
	ctx context.Context) map[string]string {

	if h.sellers == nil {
		return map[string]string{}
	}
	records, err := h.sellers.List(ctx)
	if err != nil {
		return map[string]string{}
	}
	out := make(map[string]string, len(records))
	for _, r := range records {
		out[r.ID] = r.Name
	}
	return out
}

// stockMetni, adedi metne çevirir. Boşsa boş metin.
//
// METİN OLARAK DÖNÜYOR: boş metin "pazaryeri bu alanı döndürmedi"
// demek ve sıfır stokla aynı şey değil — biri tükenmiş ilan, öteki
// durumu bilinmeyen ilan.
func stockMetni(v *int64) string {
	if v == nil {
		return ""
	}
	return strconv.FormatInt(*v, 10)
}

// zamanMetni, zamanı RFC3339 olarak verir. Sıfır zaman boş metin.
func zamanMetni(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

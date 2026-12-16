// ROL:     INBOUND PORT
//          Ürün listesindeki İLAN kolonunu dolduran sorgu: ürün başına
//          ilan sayısı ve ham statü özeti.
// KALIP:   Query Handler (CQRS) — YALNIZ OKUYOR

package query

import (
	"context"
	"strings"

	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/domain"
)

// kAzamiIlanSayimi, tek istekte sorulabilecek ürün sayısı.
//
// SAYFA BOYUYLA AYNI (kAzamiSayfa): ekran ürün listesinin o anki
// sayfasını soruyor ve sayfa en çok 200 satır. Daha fazlası sorulursa
// fazlası kesiliyor — sorgu `IN` listesini sınırsız büyütemez.
const kAzamiIlanSayimi = kAzamiSayfa

// ListListingCountsRequest, ürün başına ilan sayısı isteği.
type ListListingCountsRequest struct {
	SellerID string `query:"seller_id"`

	// ProductIDs, virgülle ayrılmış ürün kimlikleri.
	//
	// TEK PARAMETREDE LİSTE: ekran ürün satırlarını çizdikten sonra
	// sayfanın kimliklerini tek çağrıda soruyor. Ürün başına çağrı
	// açılsaydı yüz satırlık sayfa yüz istek ederdi.
	ProductIDs string `query:"product_ids"`
}

// ListListingCountsHandler, ürün başına ilan sayısını verir.
//
// NEDEN LİSTELEME'DE: sayılar `listing.channel_publications` tablosundan
// geliyor ve Katalog o tabloyu okuyamıyor (ADR-0055 §2). Ürün listesi
// Katalog'dan, ilan kolonu buradan doluyor.
//
// NEDEN AYRI ÇAĞRI: ürün listesi ilanları beklemeden çiziliyor. Tek
// yanıtta birleştirilseydi liste, pazaryeri kayıtlarının sayımı bitene
// kadar hiç açılmazdı.
type ListListingCountsHandler struct {
	publications application.ChannelPublicationRepository
}

func NewListListingCountsHandler(
	publications application.ChannelPublicationRepository,
) *ListListingCountsHandler {
	return &ListListingCountsHandler{publications: publications}
}

// Handle, istenen ürünlerin ilan sayılarını verir.
func (h *ListListingCountsHandler) Handle(ctx context.Context,
	req *ListListingCountsRequest) (
	*application.ListingCountsResponse, error) {

	if strings.TrimSpace(req.SellerID) == "" {
		return nil, domain.ErrOwnerRequired()
	}

	ids := kimlikleriAyikla(req.ProductIDs)

	// ÜRÜN KİMLİĞİ YOKSA BOŞ LİSTE, HATA DEĞİL: ekran süzgeçle hiç
	// ürün bulamadığında da bu ucu çağırıyor ve o bir hata değil.
	out := &application.ListingCountsResponse{
		Counts: make([]application.ProductListingCount, 0, len(ids)),
	}
	if len(ids) == 0 {
		return out, nil
	}

	counts, err := h.publications.CountsByProduct(ctx, req.SellerID, ids)
	if err != nil {
		return nil, err
	}

	// SIRA İSTEKTEKİ SIRA: ekran satırlarını zaten o sırada çizmiş
	// durumda ve kolonu aynı sırada dolduruyor.
	for _, id := range ids {
		c := counts[id]
		out.Counts = append(out.Counts, application.ProductListingCount{
			ProductID: id,
			Total:     c.Total,
			// HAM STATÜ OLDUĞU GİBİ (ADR-0054 §1).
			ByStatus: c.ByStatus,
		})
	}
	return out, nil
}

// kimlikleriAyikla, virgülle ayrılmış kimlik listesini böler.
//
// TEKRARLAR ATILIYOR: aynı kimlik iki kez sorulursa yanıtta iki satır
// dönerdi ve ekran hangisini yazacağını bilemezdi.
//
// SINIR KESİLİYOR, REDDEDİLMİYOR: istek sayfa boyundan büyükse fazlası
// atılıyor. Hata dönseydi ekranın ilan kolonu hiç dolmazdı; oysa ilk 200
// satırın sayısı doğru.
func kimlikleriAyikla(raw string) []string {
	out := []string{}
	gorulen := map[string]bool{}
	for _, parca := range strings.Split(raw, ",") {
		id := strings.TrimSpace(parca)
		if id == "" || gorulen[id] {
			continue
		}
		gorulen[id] = true
		out = append(out, id)
		if len(out) == kAzamiIlanSayimi {
			break
		}
	}
	return out
}

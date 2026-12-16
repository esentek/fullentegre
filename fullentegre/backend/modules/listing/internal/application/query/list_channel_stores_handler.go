// ROL:     INBOUND PORT
//          "Satıcı / Pazaryeri Ürünleri" ekranının sol kenarı ve üst
//          şeridi: API bağlantısı DOĞRULANMIŞ pazaryerleri ve her
//          birinde hesabı olan satıcılar (change 20 · 11).
// KALIP:   Query Handler (CQRS) — YALNIZ OKUYOR

package query

import (
	"context"
	"sort"

	"fullentegre/modules/listing/internal/application"
)

// ListChannelStoresRequest, mağaza listesini isteme.
//
// PARAMETRESİ YOK ve bu bilerek böyle: kurulum tek bir firmaya ait
// (CLAUDE.md) ve bağlantılar kurulumun tamamına ait. Satıcı süzgeci
// eklenseydi, "hangi satıcının hangi pazaryerinde hesabı var"
// sorusunun cevabı zaten listenin kendisi olduğu için dairesel olurdu.
type ListChannelStoresRequest struct{}

// ListChannelStoresHandler, doğrulanmış pazaryerlerini ve
// mağazalarını verir.
//
// NEDEN LİSTELEME'DE: ekranın sol kenarı yalnız İLAN ÇEKİLEBİLEN
// pazaryerlerini gösteriyor, yani Listeleme'nin çekme işinin kapsamını.
// Hesap Bağlantıları modülünün `/connections` ucu satıcı başına
// soruluyor ve ekranın her satıcı için ayrı çağrı atması gerekirdi;
// üstelik o uç "bu pazaryerinin ilan okuma adaptörü var mı" sorusunu
// cevaplayamıyor — o bilgi bu modülde (ADR-0012).
//
// YALNIZ DOĞRULANMIŞ BAĞLANTILAR: doğrulanmamış hesaptan ilan çekmek
// her turda yetki hatası üretirdi ve ekranda boş bir sekme olarak
// görünürdü.
type ListChannelStoresHandler struct {
	connections application.MarketplaceConnections

	// sellers, satıcı adlarının kaynağı. Nil verilebilir: ad
	// bulunamazsa ekran kimliği gösteriyor.
	sellers application.SellerDirectory

	// channels, ilan OKUYABİLDİĞİMİZ kanallar.
	//
	// NEDEN SÜZGEÇ: bir pazaryerine bağlantı kurulmuş olabilir ama o
	// pazaryerinin ilan okuma adaptörü henüz yazılmamış olabilir.
	// Listelenirse kullanıcı hiç dolmayacak bir sekmeye tıklar ve
	// sebebini hiçbir yerde göremez.
	channels map[string]bool
}

func NewListChannelStoresHandler(
	connections application.MarketplaceConnections,
	sellers application.SellerDirectory,
	catalogs []application.ChannelListingCatalog,
) *ListChannelStoresHandler {

	okunabilir := make(map[string]bool, len(catalogs))
	for _, c := range catalogs {
		if c != nil {
			okunabilir[c.Channel()] = true
		}
	}
	return &ListChannelStoresHandler{
		connections: connections, sellers: sellers,
		channels: okunabilir,
	}
}

// Handle, pazaryerlerini ve mağazalarını verir.
func (h *ListChannelStoresHandler) Handle(ctx context.Context,
	_ *ListChannelStoresRequest) (
	*application.ChannelStoresResponse, error) {

	out := &application.ChannelStoresResponse{
		Channels: []application.ChannelStoresView{},
	}
	if h.connections == nil {
		// BAĞLANTI MODÜLÜ YOKSA BOŞ LİSTE, hata değil: taşıyıcısız
		// bir kurulumda çekilecek mağaza yok ve ekran "bağlı
		// pazaryeri yok" diyebiliyor.
		return out, nil
	}

	conns, err := h.connections.List(ctx)
	if err != nil {
		return nil, err
	}

	// FİRMA KİMLİĞİ YANITA GİRİYOR.
	//
	// HATA YUTULMUYOR AMA LİSTE DE DURDURULMUYOR: firma kaydı yoksa
	// alan boş dönüyor ve ekran "satıcı seçilmedi" durumunda kalıyor.
	// Liste hiç dönmeseydi kullanıcı mağazalarını da göremezdi.
	if owner, err := h.connections.OwnerPartnerID(ctx); err == nil {
		out.OwnerPartnerID = owner
	}

	names := h.sellerNames(ctx)

	byChannel := map[string][]application.NamedRecord{}
	for _, c := range conns {
		if !h.channels[c.Channel] {
			continue
		}
		byChannel[c.Channel] = append(byChannel[c.Channel],
			application.NamedRecord{
				ID: c.PartnerID, Name: names[c.PartnerID],
			})
	}

	for channel, stores := range byChannel {
		// SIRA SABİT: eşleme gezintisi her koşuda başka sıra veriyor
		// ve ekrandaki sekmeler istekten isteğe yer değiştirirdi.
		sort.Slice(stores, func(i, j int) bool {
			if stores[i].Name != stores[j].Name {
				return stores[i].Name < stores[j].Name
			}
			return stores[i].ID < stores[j].ID
		})
		out.Channels = append(out.Channels, application.ChannelStoresView{
			Channel: channel,
			Stores:  stores,
		})
	}
	sort.Slice(out.Channels, func(i, j int) bool {
		return out.Channels[i].Channel < out.Channels[j].Channel
	})
	return out, nil
}

// sellerNames, satıcı kimliğinden adına eşleme verir.
//
// HATA YUTULUYOR: ad bulunamazsa ekran kimliği gösteriyor. Listeyi hiç
// göstermemek, ad eksikliğine verilecek çok ağır bir cevap olurdu.
func (h *ListChannelStoresHandler) sellerNames(
	ctx context.Context) map[string]string {

	out := map[string]string{}
	if h.sellers == nil {
		return out
	}
	list, err := h.sellers.List(ctx)
	if err != nil {
		return out
	}
	for _, s := range list {
		out[s.ID] = s.Name
	}
	return out
}

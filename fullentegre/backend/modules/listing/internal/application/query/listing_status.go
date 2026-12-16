// ROL:     INBOUND PORT
//          İki ekranın PAYLAŞTIĞI ilan sınıflandırması: üst kova, alt
//          durum, sebepler, süzgeç kodları ve izin matrisinden çizilen
//          düğmeler.
// KALIP:   -

package query

import (
	"fullentegre/modules/listing/internal/application"
)

// TEK YERDE DURUYOR, ÇÜNKÜ İKİ EKRAN AYNI VERİYİ OKUYOR.
//
// Ürün detayındaki "Satıcı ve Pazaryerine Göre" sekmesi ile "Satıcı /
// Pazaryeri Ürünleri" ekranı aynı ilan satırlarını gösteriyor; biri
// ürüne göre, öteki mağazaya göre süzüyor. Sınıflandırma iki handler'da
// ayrı ayrı yazılsaydı iki kopya zamanla ayrışırdı: birine yeni bir
// alan eklenir, ötekine eklenmez ve iki ekran aynı ilan için başka
// kova gösterirdi. Hatanın fark edilmesi de zor olurdu — ikisi de
// "çalışıyor" görünür.
//
// SORGU KATMANINDA, DOMAIN'DE DEĞİL: burada iş kuralı yok, bir
// PORT'UN sonucunun ekranın okuduğu alanlara dağıtılması var. Kuralın
// kendisi (hangi statü hangi kovaya düşüyor) kanalın kendi dosyasında
// (ADR-0054 §3) ve bu kod oraya soruyor.

// allListingActions, ekranda düğmesi olan işlerin tamamı.
//
// SIRA SABİT: ekranda düğmeler hep aynı yerde duruyor.
var allListingActions = []application.ListingAction{
	application.ListingActionStock,
	application.ListingActionPrice,
	application.ListingActionContent,
	application.ListingActionRevise,
	application.ListingActionOpenSale,
	application.ListingActionCloseSale,
	application.ListingActionArchive,
	application.ListingActionUnarchive,
	application.ListingActionUnlock,
	application.ListingActionDelete,
}

// listingStatusFields, bir ilanın sınıflandırılmış hâli.
//
// EKRANIN OKUDUĞU HER ŞEY BURADA: iki handler da bu yapıyı alıp kendi
// yanıt tipine kopyalıyor. Yanıt tipleri ayrı çünkü iki ekranın
// sütunları ayrı; sınıflandırma ortak.
type listingStatusFields struct {
	// Status, kanalın Classify sonucu: kova, alt durum, sebep,
	// değiştirilebilir alanlar ve açık işler.
	Status application.ListingStatusView

	// FilterCodes, satırın hangi süzgeç grubunda hangi kovaya
	// düştüğü. Mağaza ekranı bununla sayıyor ve süzüyor.
	FilterCodes map[string][]string

	// Reasons, sebep metninin AYRIŞTIRILMIŞ hâli: kodlu olanlar
	// koduyla, serbest metin olanlar metniyle.
	Reasons []application.ListingReason

	// Allowed ve Blocked, izin matrisinden çizilen düğmeler.
	Allowed []string
	Blocked []application.ListingActionBlockView
}

// classifyListing, bir ilanı kanalın kendi tablolarına sorarak
// sınıflandırır.
//
// KANAL ADINA BAKAN KOŞUL YOK (ADR-0054 §3): hangi kovaya düştüğünü,
// hangi işlere izin verildiğini, sebebin kodlu olup olmadığını ve
// pazaryerinin hiç ad vermediği kovada ne yazılacağını kanalın kendi
// dosyası söylüyor. Bu fonksiyon yalnız sonucu taşıyor.
//
// MATRİS YOKSA BOŞ ALANLAR DÖNÜYOR, hata değil: ilan listede görünmeye
// devam ediyor, yalnız kovasız ve düğmesiz. Satırı gizlemek,
// kullanıcının mağazasındaki bir ilanı hiç göstermemek olurdu.
//
// KAPALI İŞİN SEBEBİ DE DÖNÜYOR: ekran düğmeyi kapatıp o metni
// yazıyor. Sebepsiz kapalı düğme, kullanıcıyı "neden çalışmıyor" diye
// pazaryeri paneline gönderirdi.
func classifyListing(matrix application.ChannelListingActions,
	in application.ListingStatusInput) listingStatusFields {

	out := listingStatusFields{
		FilterCodes: map[string][]string{},
		Allowed:     []string{},
		Reasons:     []application.ListingReason{},
	}
	if matrix == nil {
		return out
	}

	out.Status = matrix.Classify(in)
	out.FilterCodes = matrix.FilterCodes(in)

	// SEBEP LİSTESİ SINIFLANDIRMANIN SONUCUNDAN, HAM GİRDİDEN DEĞİL:
	// Classify boş gelen sebebi kanalın kendi yedek cümlesiyle
	// dolduruyor ve ekran o cümleyi gösteriyor. Ham girdi
	// kullanılsaydı "Kilitliler" kovasının sebep süzgeci boş kalırdı —
	// pazaryeri o kovada çoğu zaman hiç metin vermiyor.
	out.Reasons = matrix.SplitReasons(out.Status.Reason)

	acik := map[application.ListingAction]bool{}
	for _, a := range out.Status.Actions {
		acik[a] = true
		out.Allowed = append(out.Allowed, string(a))
	}
	for _, a := range allListingActions {
		if acik[a] {
			continue
		}
		out.Blocked = append(out.Blocked,
			application.ListingActionBlockView{
				Action: string(a),
				Reason: matrix.ActionReason(in.ExternalStatus, a),
			})
	}
	return out
}

// displayStatus, ekranda gösterilecek statü adını verir.
//
// PAZARYERİNİN METNİ ÖNCELİKLİ (ADR-0054 §1). Boşsa kanalın kendi
// yazdığı ad kullanılıyor — Hepsiburada "tükendi" ve "satışa kapalı"
// için HİÇ METİN döndürmüyor, yalnız bayrak ve sayı veriyor. Boş statü
// kullanıcıya hiçbir şey söylemiyordu; ham karşılığı
// `external_status_raw` alanında duruyor ve hiçbir yerde kaybolmuyor.
func displayStatus(externalStatus string,
	view application.ListingStatusView) string {

	if externalStatus != "" {
		return externalStatus
	}
	return view.StatusLabel
}

// rawStatus, ekranın İPUCUNDA göstereceği ham karşılığı verir.
//
// İKİ AYRI DEĞER, İKİSİ DE HAM:
//
//   - Pazaryeri statü adı verdiyse o adın kendisi.
//   - Hiç vermediyse adın TÜREDİĞİ ALANLAR
//     ("IsSalable=false · availableStock=0" gibi).
//
// EKRAN HANGİSİNİN HANGİSİ OLDUĞUNU BİLMİYOR: yazılanı yazıyor, hamı
// ipucuna koyuyor. Pazaryeri adına bakan koşul taşımıyor
// (ADR-0054 §3).
func rawStatus(externalStatus string,
	view application.ListingStatusView) string {

	if externalStatus != "" {
		return externalStatus
	}
	return view.StatusSource
}

// ROL:     DOMAIN
//          Listeleme context'inin hata kodları. Hata üretimi apperr ile
//          yapılıyor (ADR-0024); mesajlar kullanıcıya dönüyor, o yüzden
//          Türkçe (ADR-0037).
//
//          KATALOG'UN HATALARINDAN AYRI ve kodları `listing.` önekiyle:
//          iki context aynı kodu paylaşsaydı ekran hatanın hangi sınırdan
//          geldiğini ayırt edemezdi (ADR-0055).
// KALIP:   -

package domain

import (
	"strconv"

	"fullentegre/pkg/apperr"
)

// ErrChannelAttributeCustomNotAllowed, serbest metne kapalı bir
// özniteliğe metin yazıldığında döner.
//
// Bir kanalda serbest metin kaçışı HİÇ YOK: değer listede yoksa ürün o
// kanala gönderilemiyor.
func ErrChannelAttributeCustomNotAllowed(channel, attribute string) error {
	return apperr.Invalid("listing.channel_attribute_custom_not_allowed",
		channel+" bu alanda serbest metin kabul etmiyor, listeden seçilmeli: "+
			attribute)
}

// ErrChannelAttributeRequired, kanalın zorunlu tuttuğu bir öznitelik
// doldurulmadığında döner.
func ErrChannelAttributeRequired(channel, attribute string) error {
	return apperr.Invalid("listing.channel_attribute_required",
		channel+" için zorunlu alan boş: "+attribute)
}

func ErrChannelRequired() error {
	return apperr.Invalid("listing.channel_required",
		"kanal seçilmeden işlem yapılamaz")
}

// ErrDispatchTargetRequired, hedef satıcı verilmediğinde döner.
//
// İŞ BİRİMİ ÜRÜN × KANAL × HEDEF SATICI (ADR-0053 §2): kimlik bilgisi
// satıcıya ait, hedefsiz iş hangi hesapla gideceğini bilemez.
func ErrDispatchTargetRequired() error {
	return apperr.Invalid("listing.dispatch_target_required",
		"gönderim işi bir hedef satıcıya bağlı olmak zorunda")
}

// ErrDispatchTransitionInvalid, geçersiz durum geçişinde döner.
//
// GEÇİŞ TABLOSU DOMAIN'DE: "gönderildi" durumundan doğrudan "bekliyor"a
// dönmek takip anahtarını atmak demek ve o anahtar bir daha alınamıyor.
func ErrDispatchTransitionInvalid(simdiki, hedef string) error {
	return apperr.Invalid("listing.dispatch_transition_invalid",
		"gönderim durumu \""+simdiki+"\" hâlinden \""+hedef+
			"\" hâline geçemiyor")
}

// ErrItemNotFound, istek başka bir satıcının kalemine işaret
// ettiğinde döner. Kaydın var olup olmadığı bilgisi sızdırılmıyor.
func ErrItemNotFound() error {
	return apperr.NotFound("listing.item_not_found", "kalem bulunamadı")
}

// ErrNoMarketplaceConnection, kategori ağacı çekilecek pazaryerine hiç
// doğrulanmış bağlantı olmadığında döner (ADR-0047 §3).
//
// ÇEKİM HATASINDAN AYRI: kullanıcıya söylenecek şey farklı. "Bağlantı yok"
// kullanıcının düzeltebileceği bir durum, "çekilemedi" değil.
func ErrNoMarketplaceConnection(marketplace string) error {
	return apperr.Invalid("listing.no_marketplace_connection",
		"bu pazaryeri için doğrulanmış bağlantı yok: "+marketplace)
}

// ErrOriginInvalid, menşe (firma / dropshipping) süzgecine tanınmayan
// bir değer verildiğinde döner.
//
// GEÇERLİ DEĞERLER: "" (tümü), "firma", "dropshipping". Tanınmayan
// değer sessizce "tümü" gibi davransaydı kullanıcı yanlış süzgeçle
// doğru sonuç gördüğünü sanırdı.
func ErrOriginInvalid(value string) error {
	return apperr.Invalid("listing.origin_invalid",
		"geçersiz menşe süzgeci değeri: "+value)
}

// ErrOriginCodesRequired, menşe ELLE tanımlanırken ne barkod ne de stok
// kodu geldiğinde döner.
//
// MENŞE KARARI KODLARLA EŞLEŞİYOR: ikisi de boşsa eşleşecek bir ilan yok
// ve karar hiçbir satırı etkilemez.
func ErrOriginCodesRequired() error {
	return apperr.Invalid("listing.origin_codes_required",
		"menşe tanımlamak için barkod ya da stok kodu gerekiyor")
}

// ErrOwnerRequired, satıcı kimliği olmadan kayıt kurulmaya ya da okunmaya
// çalışıldığında döner (ADR-0036: hiçbir sorgu yalnız id ile çalışmaz).
func ErrOwnerRequired() error {
	return apperr.Invalid("listing.owner_required",
		"kayıt satıcı kimliği olmadan işlenemez")
}

// ErrPackIncomplete, ambalaj alanlarının bir kısmı doldurulduğunda döner.
//
// Yarım ambalaj bilgisi hiçbir soruya cevap vermiyor: adı olup sayısı olmayan
// kayıt "kaç toptu" sorusunu cevaplayamıyor.
func ErrPackIncomplete() error {
	return apperr.Invalid("listing.pack_incomplete",
		"ambalaj bilgisi eksik: ambalaj adı, adedi ve içindeki miktar "+
			"birlikte girilir ya da üçü birden boş bırakılır")
}

// ErrProductCategoryRequired, kategori seçilmediğinde döner.
func ErrProductCategoryRequired() error {
	return apperr.Invalid("listing.product_category_required",
		"ürün kategorisi zorunlu")
}

// ErrProductRequired, gönderim işi ürünsüz açılmak istendiğinde döner.
func ErrProductRequired() error {
	return apperr.Invalid("listing.product_required",
		"gönderim işi bir ürüne bağlı olmak zorunda")
}

// ErrQuantityScaleExceeded, verilen ondalık hane sayısı tutulabilenden fazla
// olduğunda döner. Fazla hane sessizce atılmıyor: atılırsa kullanıcı
// yazdığından farklı bir miktar kaydedilmiş olur ve bunu görmez.
func ErrQuantityScaleExceeded(given string, scale int) error {
	return apperr.Invalid("listing.quantity_scale_exceeded",
		"\""+given+"\" en çok "+strconv.Itoa(scale)+" ondalık hane taşıyabilir")
}

// ErrQuantityUnreadable, miktar metni sayıya çevrilemediğinde döner.
func ErrQuantityUnreadable(given string) error {
	return apperr.Invalid("listing.quantity_unreadable",
		"\""+given+"\" bir miktar olarak okunamadı")
}

// ErrStoreRefreshUnavailable, canlı yenileme istenen pazaryerinin ilan
// çekme adaptörü olmadığında döner (hibrit tazeleme).
//
// ÇEKME ADAPTÖRÜ OLMAYAN KANAL: bağlantı kurulmuş olabilir ama o
// pazaryerinin ilan okuma kodu henüz yazılmamış. Kullanıcıya "bu mağaza
// canlı yenilenemiyor" demek, hiç dolmayacak bir bekleyişten iyi.
func ErrStoreRefreshUnavailable(channel string) error {
	return apperr.NotFound("listing.store_refresh_unavailable",
		"bu pazaryerinin ilan çekme adaptörü yok: "+channel)
}

// ErrStoreConnectionMissing, canlı yenileme istenen mağazaya ait
// doğrulanmış bir pazaryeri bağlantısı bulunamadığında döner.
//
// DOĞRULANMAMIŞ BAĞLANTIDAN ÇEKİLMEZ: anahtarı yanlış bir hesaptan ilan
// okumak her istekte yetki hatası üretirdi.
func ErrStoreConnectionMissing(channel string) error {
	return apperr.NotFound("listing.store_connection_missing",
		"bu mağaza için doğrulanmış pazaryeri bağlantısı bulunamadı: "+
			channel)
}

// ErrTransferTemplateMissing, seçilen satıcının o kanalda şablonu
// olmadığında döner.
func ErrTransferTemplateMissing(channel string) error {
	return apperr.Invalid("listing.transfer_template_missing",
		"bu satıcının "+channel+" kanalında aktarım şablonu yok")
}

// ErrTransferTemplateNameRequired, şablon adı verilmediğinde döner.
func ErrTransferTemplateNameRequired() error {
	return apperr.Invalid("listing.transfer_template_name_required",
		"aktarım şablonunun adı zorunlu")
}

// ErrTransferTemplateNameTaken, aynı satıcının aynı kanalda aynı adda
// ikinci bir şablonu olduğunda döner.
func ErrTransferTemplateNameTaken(name string) error {
	return apperr.Invalid("listing.transfer_template_name_taken",
		"bu satıcının bu kanalda aynı adda şablonu zaten var: "+name)
}

// ErrTransferTemplatePartnerRequired, şablona satıcı seçilmediğinde döner.
//
// ŞABLON SATICI × KANAL BAŞINA: her satıcının kendi kanal panelindeki depo
// adresi ve kargo anlaşması farklı. Satıcısız şablon hangi depodan
// çıkacağını söyleyemez.
func ErrTransferTemplatePartnerRequired() error {
	return apperr.Invalid("listing.transfer_template_partner_required",
		"aktarım şablonu bir satıcıya ait olmak zorunda")
}

// ErrUnlinkedListingKeyRequired, pazaryerinden okunan ilanın kimliği
// çıkarılamadığında döner (change 20 · 11.2).
//
// KİMLİKSİZ İLAN SAKLANMIYOR: tekillik anahtarı o alan. Boş geçilse
// çekme işi her turda aynı ilanı bir kez daha eklerdi.
func ErrUnlinkedListingKeyRequired() error {
	return apperr.Invalid("listing.unlinked_listing_key_required",
		"pazaryerinden okunan ilanın kimliği bulunamadı: ne dış kimlik, "+
			"ne barkod, ne de satıcı kodu geldi")
}

// ErrUnlinkedListingTargetMismatch, bağlanacak ilanın mağazası
// istekteki mağazadan farklı olduğunda döner (change 20 · 6.10).
//
// SUNUCUNUN BİLDİĞİ KAZANIYOR: ilan hangi hesabın anahtarıyla
// okunduysa o mağazada duruyor. İstekteki değer sessizce yok
// sayılsaydı kullanıcı seçtiği mağazanın yazıldığını sanırdı; ilanı
// istekteki mağazaya yazmak ise ilanı hiç bulunmadığı bir hesaba
// bağlamak olurdu.
func ErrUnlinkedListingTargetMismatch() error {
	return apperr.Invalid("listing.unlinked_listing_target_mismatch",
		"bu ilan başka bir satıcının mağazasında duruyor; hedef satıcı "+
			"ilanın okunduğu hesaptan geliyor ve değiştirilemiyor")
}

// ErrVariantPositionUnknown, kanal değeri bilinmeyen bir varyant
// sırasına yazılmak istendiğinde döner (ADR-0052 §3).
func ErrVariantPositionUnknown(position int) error {
	return apperr.Invalid("listing.variant_position_unknown",
		"bu üründe böyle bir varyant yok: "+strconv.Itoa(position))
}

// ErrVariantRequired, ürün hiç varyant taşımadığında döner.
//
// VARYANTSIZ ÜRÜN YOK: satılan şey varyant. Bir kanal varyantsız üründe
// bile grup kodu istiyor; iki ayrı yol tutmak yerine her ürün en az bir
// varyant taşıyor.
func ErrVariantRequired() error {
	return apperr.Invalid("listing.variant_required",
		"ürün en az bir varyant taşımak zorunda")
}

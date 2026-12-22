// ROL:     OUTBOUND PORT
//          Command ve query'nin paylaştığı yanıt tipleri (ADR-0004,
//          ADR-0040). Listeleme'nin geri kalan yanıt tipleri port.go
//          içinde duruyor; burada ÜRÜN LİSTESİNİN İLAN KOLONU yaşıyor.
// KALIP:   -

package application

// ListingCountsResponse, bir dizi ürünün ilan sayıları.
//
// AYRI UÇ ve bu bilerek böyle: ürün listesi Katalog'dan geliyor,
// `listing.channel_publications` ise bu context'in tablosu ve Katalog
// onu okuyamıyor (ADR-0055 §2). Ekran önce ürün satırlarını çiziyor,
// sonra bu ucu çağırıp İLAN kolonunu dolduruyor.
type ListingCountsResponse struct {
	Counts []ProductListingCount `json:"counts"`
}

// ProductListingCount, bir ürünün ilan sayısı ve durum özeti.
type ProductListingCount struct {
	ProductID string `json:"product_id"`

	// Total, ürünün kaç ilanı olduğu. İlanı olmayan ürün de listede
	// dönüyor, sıfırla: ekran "hiç ilan yok" diyebilsin. Yanıttan
	// düşseydi o satırın kolonu boş kalır, kullanıcı sorgunun
	// yetişmediğini mi yoksa ilan olmadığını mı anlayamazdı.
	Total int `json:"total"`

	// ByStatus, PAZARYERİNİN HAM STATÜSÜ başına sayı.
	//
	// STATÜ ÇEVRİLMİYOR (ADR-0054 §1): onay rejimi her pazaryerinde
	// farklı ve ortak bir sözlüğe oturmuyor. Kullanıcı pazaryeri
	// panelinde hangi kelimeyi görüyorsa ekranda da onu görüyor.
	//
	// Statüsü hiç okunmamış satırlar BOŞ ANAHTARDA toplanıyor.
	ByStatus map[string]int `json:"by_status,omitempty"`
}

// ── "Satıcı / Pazaryeri Ürünleri" ekranı (change 20 · 11) ─────────────

// SellerListingsPageResponse, bir mağazanın ilanları ve süzgeçleri.
//
// EKRAN PAZARYERİNİN KENDİ PANELİNİ TAKLİT EDİYOR: kullanıcı Trendyol
// panelinde ne görüyorsa burada da onu görüyor. Kovalar, adları,
// renkleri ve ⓘ metinleri sunucudan geliyor; ekranda pazaryeri adına
// bakan tek bir koşul yok (ADR-0054 §3).
type SellerListingsPageResponse struct {
	Channel         string `json:"channel,omitempty"`
	TargetPartnerID string `json:"target_partner_id,omitempty"`

	// Filters, kanalın KENDİ süzgeç grupları ve sayıları.
	//
	// SABİT KOVA LİSTESİ DEĞİL: "aktif · onay · pasif" üçlüsü
	// Trendyol'a uyuyor, Hepsiburada'ya uymuyor — orada onay süreci
	// panelde hiç görünmüyor ve ayrı bir eksen. Beşinci pazaryeri
	// eklendiğinde masaüstünde tek satır değişmiyor.
	//
	// SAYILAR SÜZGEÇ UYGULANMADAN ÖNCE: kullanıcı bir kovayı
	// seçtiğinde ötekilerin sayısı sıfıra düşmüyor, yoksa başka bir
	// kovaya geçemezdi.
	Filters []ListingFilterGroupView `json:"filters"`

	// Reasons, O ANDA BAKILAN kümedeki ayrı sebepler ve sayıları.
	//
	// EKRANDA TEK BİR ÇOKLU SEÇİM KUTUSU: bir pazaryerinde yirmiye
	// yakın sebep olabiliyor ve sekme yapılamıyor.
	//
	// SIRA ÇOKTAN AZA: en çok ilanı etkileyen sebep üstte.
	//
	// SEBEP SÜZGECİ UYGULANMADAN ÖNCE SAYILIYOR: seçilen sebep
	// ötekilerin sayısını sıfırlamıyor.
	Reasons []ListingReasonCount `json:"reasons"`

	Listings []SellerListingView `json:"listings"`

	// LinkedCount ve UnlinkedCount, ekranın üstündeki "N bağlı ·
	// M bağlanmamış" sayıları.
	//
	// SÜZÜLMÜŞ KÜME ÜZERİNDEN: kullanıcı bir kovayı seçtiğinde o
	// kovadaki bağlı/bağlanmamış dağılımını görüyor.
	LinkedCount   int `json:"linked"`
	UnlinkedCount int `json:"unlinked"`

	// VariantCount, kaç ilanın ÇOK VARYANTLI bir ürüne bağlı olduğu.
	//
	// Ekranın üstünde "113 ilan · 2 varyantlı" diye yazıyor.
	//
	// BAĞLANMAMIŞ İLAN SAYILMIYOR: bizde ürünü yok, yani varyant
	// sayısı da yok. Sıfır saymak yerine hiç saymamak doğru — orada
	// "varyantsız" değil, "bilinmiyor" durumu var.
	VariantCount int `json:"variant_count"`

	// OriginCounts, mağazanın MENŞE dağılımı: firma / dropshipping.
	//
	// EKRANDAKİ ÜÇ DÜĞMENİN ETİKETİ: "Tümü · Firma · Dropshipping"
	// düğmeleri bu üç sayıyı yazıyor ve kullanıcı ek bir istek atmadan
	// her menşede kaç ilan olduğunu görüyor.
	//
	// SÜZGEÇLERDEN ÖNCE SAYILIYOR: menşe seçimi, kova/sebep seçimi ya da
	// menşe süzgeci bu üç sayıyı DEĞİŞTİRMİYOR — yoksa bir düğmeye
	// basınca ötekinin sayısı düşer, kullanıcı geri dönemezdi.
	//
	// ARAMA KUTUSU DARALTIYOR: sayım, kova sayılarıyla (`filters`) AYNI
	// küme üzerinden yapılıyor — arama SQL'de uygulanmış, ama
	// kova/sebep/menşe süzgeci uygulanmamış. Arama aktifse üç sayı da
	// arama sonucuna iniyor; böylece `all`, o an `filters`'ın saydığı
	// tabanla hep aynı kümeyi gösteriyor.
	OriginCounts SellerListingsOriginCounts `json:"origin_counts"`

	Page Page `json:"page"`

	// Error, SON ÇEKME TURUNUN ham hata metni. Boş = sorun yok.
	//
	// NEDEN YANITTA: boş listenin iki ayrı sebebi olabiliyor —
	// mağazada gerçekten ilan yok, ya da ilanlar çekilemedi (jeton
	// geçersiz, hesap kısıtlı). İkisi kullanıcıya farklı şey söylüyor
	// ve ayrım yapılmazsa kullanıcı pazaryerinde duran ilanları bizde
	// yeniden açmaya kalkıyor.
	//
	// HAM METİN (ADR-0054 §1, §4): pazaryerinin kendi cevabı olduğu
	// gibi dönüyor — kullanıcı sebebi görmeden bağlantıyı
	// düzeltemiyor.
	//
	// ⚠ BAŞARISIZ TUR İLANLARI SİLMİYOR: çekilmiş kayıtlar yerinde
	// kalıyor. Silinseydi geçici bir jeton hatası kullanıcının bütün
	// listesini süpürürdü.
	Error string `json:"error,omitempty"`

	// LastRunAt, SON ÇEKME TURUNUN anı (RFC3339). Boş = hiç çekilmedi.
	//
	// EKRAN "EN SON GÜNCELLEME" DİYE GÖSTERİYOR ve canlı yenilemeden
	// önce/sonra karşılaştırıyor: değer ilerlediyse liste tazelendi
	// demek, masaüstü o zaman listeyi bir kez yeniden yüklüyor.
	//
	// KANAL VE HEDEF SEÇİLİYKEN DOLUYOR: tur kaydı mağaza başına
	// tutuluyor; ikisi boşken hangi mağazanınki döneceği belli değil.
	LastRunAt string `json:"last_run_at,omitempty"`
}

// SellerListingsOriginCounts, mağazadaki ilanların menşe dağılımı.
//
// All = Firma + Dropshipping her zaman: her ilan tam bir menşeye
// düşüyor (işaret taşıyan dropshipping, taşımayan firma) ve ikisinin
// dışında üçüncü bir kova yok.
type SellerListingsOriginCounts struct {
	// All, bütün ilanlar (menşe süzgeci uygulanmadan).
	All int `json:"all"`

	// Firma, firmanın kendi ürünü olan ilanlar.
	Firma int `json:"firma"`

	// Dropshipping, dropshipping ilanları.
	Dropshipping int `json:"dropshipping"`
}

// SellerListingView, mağaza listesindeki bir ilan satırı.
type SellerListingView struct {
	ID string `json:"id"`

	// Linked, ilanın bir varyanta bağlı olup olmadığı.
	//
	// EKRAN İKİSİNİ AYNI LİSTEDE GÖSTERİYOR: mağazadaki ilan, bizde
	// karşılığı olsun olmasın, kullanıcının gözünde aynı şey. Ayrı
	// ekranlarda gösterilseydi kullanıcı mağazasının tamamını hiçbir
	// yerde göremezdi.
	Linked bool `json:"linked"`

	Channel         string `json:"channel"`
	TargetPartnerID string `json:"target_partner_id"`
	TargetName      string `json:"target_name,omitempty"`

	// Origin, satırın ETKİN menşesi: "firma" ya da "dropshipping".
	//
	// EKRAN BUNU İŞLEMLER MENÜSÜNDE GÖSTERİYOR: "… olarak tanımla"
	// seçeneklerinden hangisinin zaten geçerli olduğu buradan belli.
	// Değer ya satıcı kodu/barkod kuralından ya da kullanıcının elle
	// verdiği karardan geliyor; ikisinin arasındaki farkı ekran
	// bilmiyor, yalnız sonucu gösteriyor.
	Origin string `json:"origin,omitempty"`

	// ImageURL, satırdaki küçük resim.
	//
	// BAĞLI SATIRDA BİZİM ÜRÜNÜMÜZÜN görseli, bağlanmamış satırda
	// PAZARYERİNDEN okunan görsel. Bağlanmamış ilanın bizde ürünü
	// yok, yani başka kaynak da yok.
	ImageURL string `json:"image_url,omitempty"`

	// ListingTitle, PAZARYERİNİN KENDİ başlığı (ADR-0054 §1).
	ListingTitle string `json:"listing_title,omitempty"`

	// ExternalID, pazaryerinin ilana verdiği kimlik.
	ExternalID string `json:"external_id,omitempty"`

	Barcode string `json:"barcode,omitempty"`

	// MerchantSKU ve StockCode, SATICININ KENDİ KODU.
	//
	// AYNI DEĞER İKİ ADLA ve bu bilerek böyle: ekranın "SKU" ve "Stok
	// Kodu" diye iki ayrı kolonu var, çünkü bazı pazaryerlerinde bu
	// ikisi ayrışabiliyor — pazaryeri kendi SKU'sunu üretip satıcının
	// kodunu ayrı tutuyor. BİZDE BUGÜN TEK KOLON: ilan satırı yalnız
	// bizim gönderdiğimiz kodu saklıyor, pazaryerinin ürettiği SKU
	// `external_id` alanında duruyor.
	//
	// İKİ AD BİRDEN DÖNÜYOR ki ekran sözleşmesi bozulmasın; ayrıştığı
	// gün ikisi ayrı kolondan beslenir ve EKRAN DEĞİŞMEZ.
	MerchantSKU string `json:"merchant_sku,omitempty"`
	StockCode   string `json:"stock_code,omitempty"`

	Stock     *int64 `json:"stock,omitempty"`
	SalePrice string `json:"sale_price,omitempty"`
	ListPrice string `json:"list_price,omitempty"`

	// ExternalStatus, pazaryerinin KENDİ statü adı, HAM.
	ExternalStatus string `json:"external_status,omitempty"`

	// ExternalStatusRaw, PAZARYERİNİN HAM KARŞILIĞI — ekran bunu
	// ipucunda gösteriyor.
	//
	// İKİ AYRI DEĞER TAŞIYOR VE İKİSİ DE "ham":
	//
	//   - Pazaryeri statü adı verdiyse o adın kendisi. O zaman
	//     ExternalStatus ile aynı; ekran ipucunda "olduğu gibi" diye
	//     yazıyor.
	//   - Pazaryeri HİÇ AD VERMEDİYSE adı biz yazıyoruz ve burada
	//     adın TÜREDİĞİ ALANLAR duruyor:
	//     "IsSalable=false · availableStock=0" gibi.
	//
	// NEDEN AYRI ALAN: kullanıcı "bu adı siz mi uydurdunuz" diye
	// soruyor ve cevabı ipucunda. Pazaryerinin ham verisi hiçbir
	// yerde kaybolmuyor (ADR-0054 §1, §5).
	ExternalStatusRaw string `json:"external_status_raw,omitempty"`

	StatusAt string `json:"status_at,omitempty"`

	// StatusGroup ve StatusDetail, ÜRÜN DETAYI ekranının okuduğu
	// alanlar (change 20 · 13.19-13.20). Satır başına korunuyor.
	StatusGroup  string `json:"status_group,omitempty"`
	StatusDetail string `json:"status_detail,omitempty"`

	// StatusReason, satışa durdurulma / ret sebebi. Pazaryerinin kendi
	// metni, çevrilmiyor (ADR-0054 §1).
	StatusReason string `json:"status_reason,omitempty"`

	// Reasons, satırın sebepleri AYRIŞTIRILMIŞ hâlde.
	//
	// SÜZGEÇ LİSTESİYLE AYNI KODU TAŞIYOR: ekran satırın sebebine
	// tıklayıp o sebebi süzgeçte seçebiliyor. `count` satır düzeyinde
	// anlamsız olduğu için bir.
	Reasons []ListingReasonCount `json:"reasons,omitempty"`

	EditableFields []string                 `json:"editable_fields,omitempty"`
	AllowedActions []string                 `json:"allowed_actions"`
	BlockedActions []ListingActionBlockView `json:"blocked_actions,omitempty"`

	// ProductID ve ProductTitle, BAĞLI ANA ÜRÜN. Bağlanmamış ilanda
	// ikisi de boş.
	ProductID    string `json:"product_id,omitempty"`
	ProductTitle string `json:"product_title,omitempty"`

	VariantID string `json:"variant_id,omitempty"`

	// VariantCount, bağlı ürünün kaç varyantı olduğu. Bağlanmamış
	// ilanda sıfır.
	VariantCount int `json:"variant_count,omitempty"`
}

// ChannelStoresResponse, ilan çekilebilen pazaryerleri ve mağazaları.
//
// EKRANIN SOL KENARI VE ÜST ŞERİDİ BUNDAN ÇİZİLİYOR: solda yalnız API
// bağlantısı DOĞRULANMIŞ pazaryerleri, üstte de yalnız o pazaryerinde
// hesabı olan satıcılar.
type ChannelStoresResponse struct {
	Channels []ChannelStoresView `json:"channels"`

	// OwnerPartnerID, KURULUMUN SAHİBİ FİRMA.
	//
	// EKRANIN `seller_id` OLARAK GÖNDERECEĞİ KİMLİK BU. Mağaza
	// listesindeki kimlikler `target_partner_id`, yani "ilan hangi
	// mağazada duruyor"; kaydın SAHİBİ ise her zaman firma
	// (ADR-0036 · ADR-0048 §4). İkisi karıştırılırsa firmanın kendi
	// sekmesi dışındaki her sekme boş görünüyor — müşteri satıcının
	// kimliğiyle sorulan sorgu hiçbir satır bulmuyor.
	//
	// YANITTA DÖNÜYOR ÇÜNKÜ EKRANIN BAŞKA KAYNAĞI YOK: satıcı
	// listesinde firmanın hangisi olduğunu söyleyen bir alan yok ve
	// ekranın rolü kendi başına bilmesi beklenemez.
	OwnerPartnerID string `json:"owner_partner_id,omitempty"`
}

// ChannelStoresView, bir pazaryeri ve oradaki mağazalar.
type ChannelStoresView struct {
	Channel string `json:"channel"`

	// Stores, o pazaryerinde DOĞRULANMIŞ hesabı olan satıcılar.
	//
	// BOŞ DÖNMÜYOR: hesabı olmayan pazaryeri listede hiç yok.
	Stores []NamedRecord `json:"stores"`
}

// ── Tek mağaza canlı yenileme (hibrit tazeleme) ───────────────────────

// StoreRefreshResponse, tek bir mağazanın canlı yenileme isteğinin
// karşılığı.
//
// EKRAN AÇILIŞTA BUNU ÇAĞIRIYOR: önbellekteki liste hemen görünüyor, bu
// istek o mağazanın canlı çekimini ARKA PLANDA başlatıyor ve sayılar
// pazaryerinin güncel değerine yaklaşıyor. Zamanlayıcı turu artık seyrek
// koşan bir güvenlik ağı.
type StoreRefreshResponse struct {
	// Status, çekimin ne olduğu:
	//   - started: arka planda yeni çekim başladı.
	//   - skipped: son tur yeterince taze (TTL içinde), yeni çekim yok.
	//   - running: bu mağaza için bir çekim zaten sürüyor.
	Status string `json:"status"`

	// LastRunAt, son çekme turunun anı (RFC3339). Boş = hiç çekilmedi.
	LastRunAt string `json:"last_run_at"`
}

// StoreRefreshStatusResponse, canlı yenileme göstergesinin ucuz yoklama
// yanıtı.
//
// MASAÜSTÜ ~3 SANİYEDE BİR SORUYOR: refreshing=true iken
// "güncelleniyor…" yazıyor; false'a dönüp last_run_at ilerleyince
// listeyi bir kez yeniden yüklüyor.
type StoreRefreshStatusResponse struct {
	// Refreshing, o mağaza için şu an bir çekim sürüyor mu.
	Refreshing bool `json:"refreshing"`

	// LastRunAt, son çekme turunun anı (RFC3339). Boş = hiç çekilmedi.
	LastRunAt string `json:"last_run_at"`

	// LastError, son turun HAM hata metni (ADR-0054 §1, §4). Boş = sorun
	// yok.
	LastError string `json:"last_error"`
}

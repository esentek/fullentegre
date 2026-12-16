// ROL:     DOMAIN
//          Listeleme'nin ürün görünümü: Katalog'dan gelen tarifin bu
//          context'teki karşılığı (ADR-0055 §2).
// KALIP:   Value Object (DDD)

package domain

// ListedProduct, ilanlanacak ürünün Listeleme'deki görünümü.
//
// KATALOG'UN `Product` TİPİ DEĞİL ve bilerek değil: iki context
// birbirinin domain modelini görmüyor (ADR-0005, ADR-0055 §2). Gateway,
// Katalog'un dışa açık yüzünden aldığı tarifi bu tipe çeviriyor.
//
// NEDEN KOPYA DEĞİL DE AYRI TİP: Katalog'un ürününde bu context'i hiç
// ilgilendirmeyen alanlar var — kalem bağı, reçete, üretim kaydı. Onları
// taşımak, Listeleme'nin bilmemesi gereken şeyi bilmesi demek olurdu.
type ListedProduct struct {
	ID       string
	SellerID string

	// OwnerPartnerID, ürünün sahibi firma (ADR-0048). İlanı açan satıcı
	// AYRI bir alan ve hedefte duruyor.
	OwnerPartnerID string

	Title       string
	Description string

	// BrandName, markanın bizdeki adı. Pazaryerindeki karşılığını
	// (kimlik, guid ya da öznitelik) marka çözücü buluyor.
	BrandName string

	// GroupCode, varyantları pazaryerinde TEK İLAN KARTINDA toplayan
	// model kodu. Boşsa sistem kodu kullanılıyor.
	GroupCode  string
	SystemCode string

	// CategoryID, ürünün BİZDEKİ kategorisi. Pazaryeri kategorisi
	// hedefte duruyor ve eşleştirmeden geliyor.
	CategoryID string

	// ImageURLs, HERKESE AÇIK ADRESE ÇEVRİLMİŞ görseller.
	//
	// ADRESİ KATALOG ÇÖZÜYOR: görsel Katalog'un verisi, yerel dosya
	// asıl kaynak ve adres tek kullanımlık. Listeleme o dosyaya hiç
	// dokunmuyor (ADR-0055 §2).
	ImageURLs []string

	Variants []ListedVariant
}

// ListedVariant, ilanlanacak varyantın Listeleme'deki görünümü.
type ListedVariant struct {
	ID string

	// Position, varyantın sırası (1'den başlıyor).
	//
	// KİMLİK DEĞİL SIRA: yeni açılan üründe varyantın kimliği henüz
	// istemcide yok ve ekran kanal değerlerini sırayla eşleştiriyor.
	Position int

	// Label, kullanıcının yazdığı etiket. HİÇBİR PAZARYERİNE GİTMİYOR
	// (ADR-0049); yalnız ekranda hangi satırın hangi varyant olduğunu
	// göstermek için.
	Label string

	Barcode     string
	MerchantSKU string

	ListPrice *Money
	SalePrice *Money
	VATRate   *Money

	// Stock, varyantın ELLE GİRİLMİŞ stoğu (ADR-0050): pazaryerine
	// bildirilen adet, depodaki miktar değil.
	Stock *Quantity
}

// VariantByPosition, sıraya göre varyantı verir.
//
// BULUNAMAZSA nil: ekran tanınmayan bir sıra gönderdiyse bu bir hata ve
// çağıran onu kendi diliyle söylüyor (ADR-0052: bilinmeyen varyant sırası
// sessizce atlanmıyor).
func VariantByPosition(variants []ListedVariant, position int) *ListedVariant {
	for i := range variants {
		if variants[i].Position == position {
			return &variants[i]
		}
	}
	return nil
}

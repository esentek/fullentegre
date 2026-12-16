// ROL:     INBOUND PORT
//          Handler'ların döndürdüğü ortak yanıt tipleri. Düz Go struct'ı;
//          dış dünyaya (HTTP/JSON) taşınıyor. Command ve query aynı tipleri
//          paylaşıyor (ADR-0040).
// KALIP:   DTO (Data Transfer Object)

package application

import "fullentegre/modules/catalog/internal/domain"

// NamedRecord, listeden seçilen bir kayıt: tedarikçi, marka, birim.
//
// Üçü de serbest metin olarak yazılmıyor, listeden seçiliyor; listede yoksa
// yerinde eklenip aynı tip olarak dönüyor.
type NamedRecord struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// AttributeResponse, bir anahtar : değer çifti.
type AttributeResponse struct {
	Key   string `json:"key"`
	Value string `json:"value"`

	// ValueType, "text" ya da "number". Boş gelirse metin sayılıyor: tür
	// alanı sonradan eklendi ve eski istemciler onu göndermiyor.
	ValueType string `json:"value_type,omitempty"`

	// Formula, SISTEM DEGISKENI turundeki ozelligin belirtecleri.
	//
	// Ekran formulu dugmeyle kuruyor; kullanici metin yazmiyor. Bu yuzden
	// burada ifade DIZESI degil, hazir belirtec listesi tasiniyor.
	Formula []domain.Token `json:"formula,omitempty"`

	// Computed, formulun HESAPLANMIS degeri. Yalniz okuma yanitlarinda
	// dolu; istekte yok sayiliyor. Bos ise formul cozulemedi (cagirdigi
	// bir deger yok) — sifir degil, cunku "sifir tane" ile "bilinmiyor"
	// ayni sey degil.
	Computed string `json:"computed,omitempty"`
}

// ItemWithBalance, kalem listesinde BİR SATIR.
//
// Balance kalemin bir alanı değil: hareketlerin toplamı. Metin olarak
// taşınıyor çünkü ondalık miktar JSON sayısına çevrilirken kayan noktaya
// düşüyor ve tam değer kaybolabiliyor.
type ItemWithBalance struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	StockCode string `json:"stock_code"`
	Barcode   string `json:"barcode"`

	ItemType     string `json:"item_type"`
	ItemTypeText string `json:"item_type_text"`

	UnitID   string `json:"unit_id"`
	UnitName string `json:"unit_name"`

	Balance string `json:"balance"`
	// IsNegative, eldeki miktarın sıfırın altında olup olmadığı. Bir hata
	// değil, girilmemiş bir giriş hareketinin işareti; liste bunu
	// işaretliyor ve süzgeç bunu kullanıyor.
	IsNegative bool `json:"is_negative"`

	// LowStockThreshold boş olabilir; doluysa altına inince uyarı veriliyor.
	LowStockThreshold string `json:"low_stock_threshold,omitempty"`
	IsBelowThreshold  bool   `json:"is_below_threshold"`

	BrandName string `json:"brand_name"`

	// RootName, bu kalemi İÇERİĞİNDE kullanan kalemin adı — yani ana
	// kalemi. Boşsa kalem hiçbir şeyin bileşeni değil, kendisi ana kalem.
	//
	// Yapı çizge olduğu için bir kalem birden çok ana kaleme girebiliyor;
	// liste tek sütun taşıdığından İLKİ gösteriliyor.
	RootName string `json:"root_name"`

	// LastPackName / LastPackSize, kalemin EN SON mal girişindeki ambalajı.
	//
	// Kalemin alanı DEĞİL, hareket geçmişinden okunan bir ÖNERİ: fiş
	// satırına kalem eklenince ambalaj kutuları bununla doluyor ve
	// kullanıcı her seferinde "Top" ve "100" yazmıyor.
	//
	// Kalemde saklanmamasının sebebi ambalajın değişmesi: aynı A4 bir gün
	// 100lük bir gün 250lik top olarak geliyor. Öneri olduğu için üstüne
	// yazmak hiçbir şeyi bozmuyor.
	LastPackName string `json:"last_pack_name,omitempty"`
	LastPackSize string `json:"last_pack_size,omitempty"`
	// HasRecipe, kalemin bileşen satırı olup olmadığı. Al-sat mı üretilen
	// mi sorusunun cevabı bu; ayrı bir tip alanı yok.
	HasRecipe bool `json:"has_recipe"`
}

// ItemDetail, kalem ekranının tamamı.
//
// Components yalnız BİRİNCİ SEVİYE. Ağaç kapalı geliyor; alt seviyeler
// satıra tıklanınca ayrı istekle isteniyor.
type ItemDetail struct {
	ItemWithBalance

	VATRate       string `json:"vat_rate,omitempty"`
	ShelfLocation string `json:"shelf_location"`
	PurchaseURL   string `json:"purchase_url"`
	Description   string `json:"description"`

	BrandID string `json:"brand_id"`

	DefaultSupplierID   string `json:"default_supplier_id"`
	DefaultSupplierName string `json:"default_supplier_name"`

	Attributes []AttributeResponse `json:"attributes"`
	Components []ComponentLineView `json:"components"`

	// Totals, içerik tablosunun toplam şeridi. Backend'de hesaplanıyor;
	// ekran yalnız yazdırıyor.
	Totals ComponentTotals `json:"totals"`

	// UnitLocked, birimin değiştirilebilir olup olmadığı. Hareketi olan
	// kalemin birimi kilitli; ekran alanı pasif gösteriyor.
	UnitLocked bool `json:"unit_locked"`

	// OpeningLocked, başlangıç miktarının düzeltilebilir olup olmadığı.
	//
	// Açılışın yanında başka hareket varken kutu artık BAŞLANGICI değil
	// ELDEKİ miktarı gösteriyor ve o sayı açılış satırına yazılırsa defter
	// sessizce bozuluyor. Kilitliyken ekran kutuyu salt okunur gösteriyor
	// ve değeri geri göndermiyor; düzeltme hareket defterindeki Düzelt ile
	// yapılıyor.
	OpeningLocked bool `json:"opening_locked"`

	// OpeningQuantity, AÇILIŞ hareketinin kendi miktarı.
	//
	// Balance ile aynı şey DEĞİL: bakiye bütün hareketlerin toplamı,
	// bu yalnız açılış satırının sayısı. Ekran kilitsiz durumda bu değeri
	// düzeltilebilir kutuda gösteriyor; kilitliyken bakiyeyi gösteriyor.
	OpeningQuantity string `json:"opening_quantity,omitempty"`

	// LastUnitPrice, kaleme EN SON girilen birim maliyet.
	//
	// Kalemin üstünde birim maliyet alanı YOK ve olmaması doğru: fiyat her
	// alışta değişiyor ve kalemde durursa ikinci alış birincinin bilgisini
	// bozar. Ekranın "son girdiğim maliyet" ihtiyacı buradan karşılanıyor.
	//
	// Hiç fiyatlı hareket yoksa boş.
	LastUnitPrice string `json:"last_unit_price,omitempty"`

	// SupplierBarcode, TEDARİKÇİNİN kendi barkodu. Stok kodu ve barkod bu
	// sistemin ürettiği kodlar; bu, malın kutusunda yazan koddur.
	SupplierBarcode string `json:"supplier_barcode"`
}

// MovementDetail, hareket defterindeki bir satırın detayı.
//
// İKİ BÖLÜM: dondurulmuş alanlar hareketin kendi üstünden, Current ise
// kalemin BUGÜNKÜ hâlinden geliyor. Ayrı durmaları şart — kullanıcı hangi
// bilginin o günden donduğunu, hangisinin bugünün değeri olduğunu okumak
// zorunda.
type MovementDetail struct {
	MovementView

	// Current, kalemin güncel hâli: kritik stok, kalem özellikleri, kalem
	// reçetesi ve ana kalem cinsinden toplam miktar.
	//
	// Bunlar DONDURULMUYOR: kalemin tanımı, bir teslimatın bilgisi değil.
	// Reçetenin dondurulması gereken yerde (üretim) üretim kaydı zaten
	// kendi kopyasını tutuyor.
	Current *ItemDetail `json:"current"`
}

// ComponentLineView, reçete ağacında bir satır.
type ComponentLineView struct {
	// ComponentItemID ya da ComponentGroupID dolu; ikisi birden değil.
	//
	// Kategori satırında stok kodu ve birim BOŞ: kategori sayılan bir şey
	// değil, altındaki kalemlerin başlığı. Tüketim FIFO ile altındaki
	// kalemlere dağılıyor.
	ComponentItemID  string `json:"component_item_id"`
	ComponentGroupID string `json:"component_group_id,omitempty"`
	ComponentName    string `json:"component_name"`
	StockCode        string `json:"stock_code"`

	Quantity string `json:"quantity"`
	// UnitName bileşenin KENDİ birimi; satırda seçilemiyor.
	UnitName string `json:"unit_name"`
	Note     string `json:"note"`

	// Expandable, bu bileşenin kendi bileşenleri olup olmadığı. Ağaç
	// kapalı geldiği için ekran hangi satırın açılabildiğini bilmek
	// zorunda.
	Expandable bool `json:"expandable"`

	// Basis, miktarın HANGİ ÖLÇÜDE yazıldığı: item_unit · group_total ·
	// attribute. BasisKey yalnız attribute türünde dolu — o kalemin
	// sayısal özelliğinin adı.
	//
	// Ölçü olmadan "0,25" sayısının yaprak mı top mu olduğu okunmuyor.
	Basis    string `json:"basis"`
	BasisKey string `json:"basis_key,omitempty"`

	// Numbers, bu satırın SAYI türündeki özellikleri. Ekranda her biri
	// kendi kolonunu açıyor.
	Numbers []NamedAmount `json:"numbers,omitempty"`
}

// NamedAmount, adı olan bir ölçekli sayı.
//
// Değer METİN: ondalık sayı JSON sayısına çevrilirken kayan noktaya
// düşüyor ve tam değer kaybolabiliyor. Defterin tek işi toplamak.
type NamedAmount struct {
	Name   string `json:"name"`
	Amount string `json:"amount"`
}

// ComponentTotals, içerik listesinin TOPLAM satırı.
//
// Backend'de hesaplanıyor, masaüstünde değil: miktar 10⁻⁶ ölçekli tam
// sayı ve Qt tarafında toplamak float kullanmak demek — üç yüz satırın
// toplamı tam çıkmak zorunda.
type ComponentTotals struct {
	// Quantity, miktar toplamı. BOŞ OLABİLİR: yalnız bütün satırların
	// birimi aynıysa dolu. "5 Adet + 120 Metre" diye bir sayı yok ve
	// uydurulmuş bir toplam, olmayan toplamdan kötü.
	Quantity string `json:"quantity,omitempty"`
	// UnitName, miktar toplamının birimi. Quantity boşsa o da boş.
	UnitName string `json:"unit_name,omitempty"`

	// Numbers, sayısal özelliklerin AĞIRLIKLI toplamı:
	// SUM(satır miktarı × özellik değeri).
	//
	// Ağırlıklı çünkü soru "bu kalemde toplam kaç A4 var" — iki top
	// 100'erlik A4 iki yüz yaprak eder, iki yüz değil.
	Numbers []NamedAmount `json:"numbers,omitempty"`
}

// MovementView, hareket listesinde bir satır.
//
// Quantity İŞARETLİ taşınmıyor: ekran mutlak değeri ve yönü gösteriyor,
// kullanıcı eksi sayı görmüyor.
type MovementView struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
	// KindText kullanıcıya gösterilen ad.
	KindText string `json:"kind_text"`
	// Inbound true ise giriş, false ise çıkış.
	Inbound  bool   `json:"inbound"`
	Quantity string `json:"quantity"`
	UnitName string `json:"unit_name"`

	UnitPrice string `json:"unit_price,omitempty"`

	SupplierID   string `json:"supplier_id,omitempty"`
	SupplierName string `json:"supplier_name,omitempty"`

	Reason     string `json:"reason,omitempty"`
	ReasonText string `json:"reason_text,omitempty"`
	ReasonNote string `json:"reason_note,omitempty"`

	DocumentID         string `json:"document_id,omitempty"`
	ProductionRecordID string `json:"production_record_id,omitempty"`

	// Date, SEVKİYAT TARİHİ: malın fiziken hareket ettiği GÜN.
	//
	// Saati YOK ve bilerek yok: fişin günü var, saati değil. Mal fiziken
	// geldiği gün ile kaydın girildiği gün aynı olmak zorunda değil.
	Date string `json:"date"`

	// CreatedAt, kaydın DEFTERE YAZILDIĞI AN — saatiyle birlikte.
	//
	// Date ile aynı şey DEĞİL: sevkiyat 6 Aralık olabilir ama kayıt 10
	// Aralık saat 17:45'te girilmiş olabilir. Defterde "bunu ne zaman
	// yazdım" sorusunun cevabı bu.
	//
	// SAAT DİLİMİYLE gönderiliyor (RFC 3339, UTC): ekran kullanıcının
	// kendi saatine çeviriyor. Sunucunun saatini göndermek, konteyner UTC
	// çalıştığı için üç saat geri gösterirdi.
	CreatedAt string `json:"created_at,omitempty"`

	// Reversed, bu hareketin ters hareketle kapatılmış olup olmadığı.
	Reversed bool `json:"reversed"`

	// ReversesMovementID doluysa bu satırın KENDİSİ bir ters hareket.
	ReversesMovementID string `json:"reverses_movement_id,omitempty"`

	// CorrectsMovementID doluysa bu satır bir DÜZELTME: hangi hareketin
	// yerine yazıldığını söylüyor.
	CorrectsMovementID string `json:"corrects_movement_id,omitempty"`

	// ── Kalemin satır üstündeki kimliği ──
	//
	// Hareket defteri kalem adını, stok kodunu ve barkodu kolonlarında
	// gösteriyor. Bunlar kalemin GÜNCEL değerleri; dondurulmuş değil.
	ItemName  string `json:"item_name"`
	StockCode string `json:"stock_code"`
	Barcode   string `json:"barcode"`

	// ── Hareketin DONDURDUĞU alanlar ──
	//
	// Girişte elle girilmiş, hareketin üstünde kalmış değerler. Kalem
	// sonradan değişse bile değişmiyorlar.
	//
	// Göç öncesi yazılmış hareketlerde BOŞ: kalemin bugünkü değeri eski
	// satıra kopyalanmıyor, çünkü kopyalamak olmayan bir geçmiş uydurmak
	// olurdu. Ekran boşluğu "o gün kaydedilmemiş" olarak gösteriyor.
	SupplierBrand   string `json:"supplier_brand,omitempty"`
	SupplierBarcode string `json:"supplier_barcode,omitempty"`
	PurchaseURL     string `json:"purchase_url,omitempty"`
	Description     string `json:"description,omitempty"`
	VATRate         string `json:"vat_rate,omitempty"`
}

// DocumentSummary, fiş listesinde bir satır.
type DocumentSummary struct {
	ID       string `json:"id"`
	Kind     string `json:"kind"`
	KindText string `json:"kind_text"`
	Date     string `json:"date"`

	SupplierID   string `json:"supplier_id,omitempty"`
	SupplierName string `json:"supplier_name,omitempty"`
	WaybillNo    string `json:"waybill_no,omitempty"`

	LineCount int `json:"line_count"`

	// Reversed, fişin ters fişle kapatılmış olup olmadığı. Kapatılmış fiş
	// listede işaretli duruyor; silinmiyor.
	Reversed bool `json:"reversed"`
	// ReversesDocumentID doluysa bu fişin kendisi bir ters fiş.
	ReversesDocumentID string `json:"reverses_document_id,omitempty"`
}

// DocumentDetail, fişin tamamı satırlarıyla.
type DocumentDetail struct {
	DocumentSummary
	CountedBy string             `json:"counted_by,omitempty"`
	Lines     []DocumentLineView `json:"lines"`

	// ReversedLineCount, bu fişin GERİ ALINMIŞ satır sayısı.
	//
	// Ters kayıtlar Lines içinde YOK: tek hareket geri alınınca ters
	// satır aynı fişe yazılıyor ve listede ikinci bir kalem gibi
	// görünüyordu. Ama tamamen gizlenirse fiş "iki kalem geldi" diyor,
	// oysa biri geri alınmış. Sayı o yüzden ayrı bir alanda duruyor ve
	// ekran bunu not olarak yazıyor.
	ReversedLineCount int `json:"reversed_line_count,omitempty"`
}

// DocumentLineView, fişin bir satırı.
type DocumentLineView struct {
	ItemID    string `json:"item_id"`
	ItemName  string `json:"item_name"`
	StockCode string `json:"stock_code"`

	Quantity  string `json:"quantity"`
	UnitName  string `json:"unit_name"`
	Inbound   bool   `json:"inbound"`
	UnitPrice string `json:"unit_price,omitempty"`

	SupplierID   string `json:"supplier_id,omitempty"`
	SupplierName string `json:"supplier_name,omitempty"`

	Reason     string `json:"reason,omitempty"`
	ReasonText string `json:"reason_text,omitempty"`
	ReasonNote string `json:"reason_note,omitempty"`
	Note       string `json:"note,omitempty"`

	// Kind, satırı doğuran hareketin türü. Aynı fişte iki tür satır
	// bulunabiliyor: mal girişi satırı ve o satırın doğurduğu üretim
	// tüketimi. Ekran ikisini bu alanla ayırıyor.
	Kind     string `json:"kind"`
	KindText string `json:"kind_text"`
}

// ProductionSummary, üretim kaydı listesinde bir satır.
type ProductionSummary struct {
	ID        string `json:"id"`
	ItemID    string `json:"item_id"`
	ItemName  string `json:"item_name"`
	StockCode string `json:"stock_code"`

	ProducedQuantity string `json:"produced_quantity"`
	UnitName         string `json:"unit_name"`
	Date             string `json:"date"`
	Note             string `json:"note,omitempty"`

	ComponentCount int `json:"component_count"`

	// DocumentID, kaydı doğuran mal girişi fişi. Üretim kaydı kendi
	// ekranından açılmıyor; fişin içinden doğuyor.
	DocumentID string `json:"document_id,omitempty"`

	// Reversed, kaydı doğuran fişin ters fişle kapatılmış olup olmadığı.
	// Kaydın kendisi silinmiyor; hareketleri fişle birlikte geri alınıyor.
	Reversed bool `json:"reversed"`
}

// ProductionDetail, üretim kaydının tamamı dondurulmuş kopyasıyla.
//
// Components kaydın KENDİ kopyası; bugünkü reçeteden okunmuyor. Reçete
// sonradan düzeltilmiş olsa bile bu kayıt o gün ne tükettiğini söylüyor.
type ProductionDetail struct {
	ProductionSummary
	Components []FrozenComponentView `json:"components"`
}

// FrozenComponentView, dondurulmuş kopyanın bir satırı.
type FrozenComponentView struct {
	ComponentItemID string `json:"component_item_id"`
	ComponentName   string `json:"component_name"`
	// UnitQuantity reçetedeki birim miktar, TotalQuantity gerçekten tüketilen.
	UnitQuantity  string `json:"unit_quantity"`
	TotalQuantity string `json:"total_quantity"`
	UnitName      string `json:"unit_name"`

	// FromGroupID, satır bir ANA KALEM satırından doğduysa o kategorinin
	// kimliği. Kategori satırı FIFO ile birkaç kaleme bölünebiliyor ve o
	// zaman bu alan hepsinde aynı oluyor.
	FromGroupID string `json:"from_group_id,omitempty"`

	// FromGroupName, o kategorinin adı.
	//
	// KULLANICININ REÇETEYE YAZDIĞI AD BU. Kullanıcı "A4 Kağıt" yazdı;
	// sistem o kategorinin altından FIFO ile "CopyMaster 1 Top 150 Adet"
	// kalemini seçti. Ekranda yalnız seçilen kalem görünürse kullanıcı
	// kendi yazdığı satırı tanıyamıyor.
	FromGroupName string `json:"from_group_name,omitempty"`

	// BasisLabel, o gün hangi ÖLÇÜYLE hesaplandığı — kayda donmuş.
	//
	// Reçete sonradan başka bir ölçüye çevrilse bile bu kayıt o gün
	// "0,25"in neyin çeyreği olduğunu söylemeye devam ediyor.
	BasisLabel string `json:"basis_label,omitempty"`

	// BasisQuantity, tüketimin ÖLÇÜ CİNSİNDEN miktarı.
	//
	// TotalQuantity ile AYNI ŞEY DEĞİL ve ikisi de doğru: kullanıcı
	// "0,25 × 100 = 25 yaprak" diye düşünüyor, defter o 25 yaprağın
	// hangi kalemden kaç BİRİM ettiğini yazıyor (150'lik topun
	// 0,1667'si). İkisi ayrı gösterilmezse kullanıcı 25 beklerken 0,17
	// görüyor ve sayıyı yanlış sanıyor.
	//
	// Çevrim gerektirmeyen ölçüde (kalemin kendi birimi) BOŞ: iki sayı
	// aynı olurdu ve aynı sayıyı iki kez göstermek kafa karıştırıyor.
	BasisQuantity string `json:"basis_quantity,omitempty"`

	// BasisStock, bileşenin bugünkü stoğu ÖLÇÜ CİNSİNDEN.
	//
	// CurrentStock defterdeki sayı (5 top); bu ise aynı stoğun reçetenin
	// konuştuğu ölçüdeki karşılığı (750 yaprak). Reçete yaprakla
	// konuşurken stoğu topla göstermek karşılaştırılamaz iki sayı
	// yan yana koymak oluyordu.
	BasisStock string `json:"basis_stock,omitempty"`

	// BasisRemaining, BU ÜRETİMDEN SONRA kalan — ölçü cinsinden.
	//
	// BasisStock eksi BasisQuantity. YALNIZ GÖSTERİM: bu üretim stoktan
	// bir şey düşürmedi, sayı "düşseydi ne kalırdı" sorusunu yanıtlıyor.
	BasisRemaining string `json:"basis_remaining,omitempty"`

	// CurrentStock, bileşenin BUGÜNKÜ eldeki miktarı — YALNIZ GÖSTERİM.
	//
	// Defterden okunan bir toplam; hiçbir şeyi değiştirmiyor. Kullanıcı
	// "bu üretimden sonra bileşenlerimden ne kaldı" sorusunu detay
	// penceresinde okuyor. Bu alanın varlığı stoğa dokunmuyor: stok
	// yalnız stok girişi ve stok çıkışıyla değişiyor.
	CurrentStock string `json:"current_stock"`
}

// ShortfallView, kaydetmeden önce gösterilen eksi bakiye uyarısı.
//
// Kayıt ENGELLENMİYOR; uyarı onaylanınca tamamlanıyor. Eksi bakiyeye izin
// verilmesinin gerekçesi: fiilen yapılmış iş kaydedilemezse kullanıcı
// uydurma bir giriş fişi açar ve defter kalıcı olarak bozulur.
type ShortfallView struct {
	ItemID   string `json:"item_id"`
	ItemName string `json:"item_name"`
	// Shortfall eksi bir değer: işlem sonrası eldeki miktar.
	Shortfall string `json:"shortfall"`
	UnitName  string `json:"unit_name"`
}

// Page, sayfalanmış bir listenin sayaçları.
//
// Toplam kayıt sayısı yanıtta ZORUNLU: masaüstü sayfa sayısını ve "kaç
// kayıttan kaçı" bilgisini bundan hesaplıyor.
type Page struct {
	Total  int `json:"total"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

// ItemListResponse, kalem listesi yanıtı.
type ItemListResponse struct {
	Items []ItemWithBalance `json:"items"`
	Page  Page              `json:"page"`
}

// DocumentListResponse, fiş listesi yanıtı.
type DocumentListResponse struct {
	Documents []DocumentSummary `json:"documents"`
	Page      Page              `json:"page"`
}

// MovementListResponse, hareket listesi yanıtı.
type MovementListResponse struct {
	Movements []MovementView `json:"movements"`
	Page      Page           `json:"page"`
}

// ProductionListResponse, üretim kaydı listesi yanıtı.
type ProductionListResponse struct {
	Records []ProductionSummary `json:"records"`
	Page    Page                `json:"page"`
}

// ── domain -> yanıt çevirileri ────────────────────────────────────────────

// ItemTypeText, kalem türünün kullanıcıya gösterilen adı.
//
// Çeviri BURADA, arayüzde değil: üç istemci (masaüstü, web, mobil) aynı
// metni göstermek zorunda ve üç yerde ayrı tutulursa ayrışıyorlar.
func ItemTypeText(t domain.ItemType) string {
	switch t {
	case domain.TypeProductionComponent:
		return "Üretim Bileşeni"
	case domain.TypeResaleGood:
		return "Al-sat Bileşeni"
	case domain.TypeFulfillmentConsumable:
		return "Sarf Bileşeni"
	case domain.TypeOperatingSupply:
		return "İşletme Bileşeni"
	default:
		return string(t)
	}
}

// ItemTypeDescription, tür seçeneğinin ALTINDA yazan açıklama.
//
// Ayırt edici soru ekranda yazılı olmak zorunda, yoksa kullanıcı tahmin
// ediyor. Metin burada duruyor çünkü üç istemci aynı açıklamayı
// göstermek zorunda ve üç yerde ayrı tutulursa ayrışıyorlar.
func ItemTypeDescription(t domain.ItemType) string {
	switch t {
	case domain.TypeProductionComponent:
		return "Ürünün içine giren şey: bobin, kumaş, granül, düğme."
	case domain.TypeResaleGood:
		return "Hazır alınıp doğrudan satılan şey: bebek bezi, " +
			"ıslak mendil, sabun."
	case domain.TypeFulfillmentConsumable:
		return "Siparişi hazırlarken tükenen ama ürünün içinde " +
			"olmayan şey: kargo kutusu, bant, etiket."
	case domain.TypeOperatingSupply:
		return "Üretimi mümkün kılan ama hiçbir ürünün içine " +
			"girmeyen şey: kesme bıçağı, kalıp, makine yağı."
	default:
		return ""
	}
}

// MovementKindText, hareket türünün kullanıcıya gösterilen adı.
//
// HER KELİMENİN İLK HARFİ BÜYÜK. Bu bir ad, cümle değil: defterde kendi
// kolonunda tek başına duruyor ve küçük harfle başlayınca satırın ortasında
// unutulmuş bir sözcük gibi görünüyor.
func MovementKindText(k domain.MovementKind) string {
	switch k {
	case domain.KindOpening:
		return "Açılış"
	case domain.KindGoodsReceipt:
		return "Mal Girişi"
	case domain.KindIssue:
		return "Çıkış"
	case domain.KindScrap:
		return "Fire"
	case domain.KindCountAdjustment:
		return "Sayım Farkı"
	case domain.KindProductionOutput:
		return "Üretim Girişi"
	case domain.KindProductionConsumption:
		return "Üretim Tüketimi"
	case domain.KindSale:
		return "Satış"
	case domain.KindReversal:
		return "Ters Kayıt"
	default:
		return string(k)
	}
}

// ReasonText, sebebin kullanıcıya gösterilen adı.
func ReasonText(r domain.MovementReason) string {
	switch r {
	case domain.ReasonTorn:
		return "yırtık"
	case domain.ReasonDefective:
		return "bozuk"
	case domain.ReasonMachineFault:
		return "makine hatası"
	case domain.ReasonExpired:
		return "son kullanma"
	case domain.ReasonSale:
		return "satış"
	case domain.ReasonSample:
		return "numune"
	case domain.ReasonInternalUse:
		return "iç kullanım"
	case domain.ReasonDamaged:
		return "hasar"
	case domain.ReasonOther:
		return "diğer"
	default:
		return string(r)
	}
}

// AttributesToResponse, domain özelliklerini yanıt tipine çevirir.
//
// Sayı değeri AYRI ALAN OLARAK DÖNMÜYOR: ekranda gösterilen ve düzeltilen
// şey Value, sayı onun çözülmüş hâli. İkisini birden göndermek ekrana
// "hangisini göstereyim" diye bir soru doğururdu.
func AttributesToResponse(attrs []domain.Attribute) []AttributeResponse {
	out := make([]AttributeResponse, 0, len(attrs))
	for _, a := range attrs {
		kind := a.ValueType
		if kind == "" {
			kind = domain.AttributeText
		}
		r := AttributeResponse{
			Key: a.Key, Value: a.Value, ValueType: string(kind),
		}
		if kind == domain.AttributeFormula {
			r.Formula = a.Formula
			// Cozulmus deger Value'da duruyor; ekran ham formulle
			// hesaplanmis degeri ayri gostermek zorunda.
			r.Computed = a.Value
		}
		out = append(out, r)
	}
	return out
}

// AttributesFromResponse, gelen özellik listesini domain tipine çevirir.
//
// Üç handler aynı işi yapıyordu (kalem açma, kalem güncelleme, özellik
// yazma); tür çözümü eklenince üçünün de aynı yerden geçmesi gerekti —
// biri atlanırsa o uçtan bozuk sayı girebilirdi.
func AttributesFromResponse(in []AttributeResponse) ([]domain.Attribute, error) {
	attrs := make([]domain.Attribute, 0, len(in))
	for _, a := range in {
		kind, err := domain.ParseAttributeValueType(a.ValueType)
		if err != nil {
			return nil, err
		}
		if kind == domain.AttributeFormula {
			attr, err := domain.NewFormulaAttribute(a.Key, a.Formula)
			if err != nil {
				return nil, err
			}
			attrs = append(attrs, attr)
			continue
		}
		attr, err := domain.NewTypedAttribute(a.Key, a.Value, kind)
		if err != nil {
			return nil, err
		}
		attrs = append(attrs, attr)
	}
	if err := domain.ValidateAttributeSet(attrs); err != nil {
		return nil, err
	}
	return attrs, nil
}

// DocumentSaveResult, fiş kaydetme sonucu.
//
// İki sonuç birden taşınıyor: kayıt yazıldı ya da onay bekleniyor. Eksi
// bakiye kaydı REDDETMİYOR; yalnız kullanıcıya hangi kalemin ne kadar
// eksiye düşeceğini kaydetmeden önce gösteriyor. Onay gelince aynı istek
// ConfirmNegative ile tekrar geliyor.
type DocumentSaveResult struct {
	DocumentID string `json:"document_id,omitempty"`

	NeedsConfirmation bool            `json:"needs_confirmation"`
	Shortfalls        []ShortfallView `json:"shortfalls,omitempty"`
}

// ── Raporlar ──────────────────────────────────────────────────────────────

// ProductionReportRow, üretim raporunda bir satır.
//
// "Ne ürettik, kaça mal oldu" sorusunun cevabı. Tedarik girişleri BURADA
// YOK: onlar dışarıdan alındı, üretilmedi — kendi raporlarında.
type ProductionReportRow struct {
	ID        string `json:"id"`
	ItemID    string `json:"item_id"`
	ItemName  string `json:"item_name"`
	StockCode string `json:"stock_code"`
	UnitName  string `json:"unit_name"`

	Date string `json:"date"`

	// Quantity, o üretimde çıkan miktar.
	Quantity string `json:"quantity"`

	// UnitCost, o üretimin birim maliyeti. Kalemdeki bugünkü değer DEĞİL:
	// kaydın kendi üstünde donmuş değer.
	UnitCost string `json:"unit_cost,omitempty"`
	// TotalCost, miktar × birim maliyet. Boş maliyette boş.
	TotalCost string `json:"total_cost,omitempty"`

	// RunningStock, BU ÜRETİMDEN SONRAKİ eldeki miktar.
	//
	// Satırın kendi miktarı değil, o ana kadarki toplam: kullanıcı "bu
	// üretimden sonra elimde kaç tane kaldı" sorusunu satırda okuyor.
	RunningStock string `json:"running_stock"`

	Note string `json:"note,omitempty"`

	// OperatorID, üretimi yapan kişi. Şimdilik boş.
	OperatorID string `json:"operator_id,omitempty"`

	// ShipmentNo, satırı doğuran FİŞİN kısa numarası.
	//
	// Aynı fişten gelen satırların numarası AYNI: "bunlar tek
	// sevkiyattan çıkmış" bilgisini taşıyan tek şey bu.
	ShipmentNo string `json:"shipment_no,omitempty"`
	// ShipmentKind: "single" tek kalemlik stok girişi, "bulk" toplu
	// sevkiyat ekranından girilmiş.
	ShipmentKind string `json:"shipment_kind,omitempty"`

	// Reversed, kaydı doğuran fişin geri alınmış olup olmadığı.
	Reversed bool `json:"reversed"`
}

// ProductionReportResponse, üretim raporu yanıtı.
type ProductionReportResponse struct {
	Rows []ProductionReportRow `json:"rows"`
	Page Page                  `json:"page"`

	// TotalQuantity ve TotalCost, SÜZGECE UYAN BÜTÜN satırların toplamı —
	// yalnız bu sayfanın değil. Kullanıcı "bu ay ne kadar ürettik" sorusunu
	// sayfa çevirmeden okuyor.
	TotalQuantity string `json:"total_quantity"`
	TotalCost     string `json:"total_cost"`
}

// SupplyReportRow, tedarik raporunda bir satır.
//
// Üretim OLMAYAN girişler: dışarıdan alınan mal. Üretim raporuyla aynı
// iskelet, farkı maliyetin satın alma fiyatı olması.
type SupplyReportRow struct {
	ID        string `json:"id"`
	ItemID    string `json:"item_id"`
	ItemName  string `json:"item_name"`
	StockCode string `json:"stock_code"`
	UnitName  string `json:"unit_name"`

	Date string `json:"date"`

	Quantity  string `json:"quantity"`
	UnitPrice string `json:"unit_price,omitempty"`
	TotalCost string `json:"total_cost,omitempty"`

	SupplierID   string `json:"supplier_id,omitempty"`
	SupplierName string `json:"supplier_name,omitempty"`
	WaybillNo    string `json:"waybill_no,omitempty"`

	RunningStock string `json:"running_stock"`
	Note         string `json:"note,omitempty"`

	// ShipmentNo, satırı doğuran FİŞİN kısa numarası.
	//
	// Aynı fişten gelen satırların numarası AYNI: "bunlar tek
	// sevkiyattan çıkmış" bilgisini taşıyan tek şey bu.
	ShipmentNo string `json:"shipment_no,omitempty"`
	// ShipmentKind: "single" tek kalemlik stok girişi, "bulk" toplu
	// sevkiyat ekranından girilmiş.
	ShipmentKind string `json:"shipment_kind,omitempty"`
	Reversed     bool   `json:"reversed"`
}

// SupplyReportResponse, tedarik raporu yanıtı.
type SupplyReportResponse struct {
	Rows []SupplyReportRow `json:"rows"`
	Page Page              `json:"page"`

	TotalQuantity string `json:"total_quantity"`
	TotalCost     string `json:"total_cost"`
}

// ReportFilter, iki raporun ortak süzgeci.
type ReportFilter struct {
	SellerID string
	// ItemID boşsa bütün kalemler.
	ItemID string
	// OperatorID boşsa bütün personel. Yalnız üretim raporunda.
	OperatorID string
	// Arama kalem adında, stok kodunda ve barkodda geçiyor.
	Query    string
	DateFrom string
	DateTo   string

	// IncludeClosed, GERİ ALINMIŞ satırların da listeleneceği.
	//
	// Varsayılan KAPALI: geri alınan üretim olmamış sayılıyor ve raporda
	// görünmesi "bu ay ne ürettik" sorusunu yanlış cevaplıyor. Toplamlar
	// da aynı süzgeçten geçiyor — satırı gizleyip toplamda saymak
	// kullanıcının toplayamadığı bir liste yapardı.
	//
	// Kayıt SİLİNMİYOR: hareket defterindeki gibi kutuyla geri
	// getirilebiliyor.
	IncludeClosed bool

	// ShipmentKind boşsa bütün sevkiyatlar: "single" tek kalemlik stok
	// girişleri, "bulk" toplu sevkiyat ekranından girilenler.
	ShipmentKind string

	Limit  int
	Offset int
}

// ── Adlandırılmış liste tipleri ───────────────────────────────────────────
//
// pkg/httpserver.Serve[I,O] yanıt tipinin işaretçisini istiyor ve dilimin
// işaretçisi (*[]T) hem okunmaz hem de JSON tarafında şaşırtıcı. Kalıp
// order modülündeki SellerListResponse ile aynı: dilime ad verilip o adın
// işaretçisi döndürülüyor.

// NamedRecordList, listeden seçilen kayıtların listesi: birim, marka,
// tedarikçi.
type NamedRecordList []NamedRecord

// AttributeList, bir kalemin özellik kümesi.
type AttributeList []AttributeResponse

// ComponentLineList, reçete ağacının bir seviyesi.
type ComponentLineList []ComponentLineView

// Empty, gövdesi olmayan (204) yanıtlar için. Silme ucu bunu dönüyor:
// silinen kaydın geri dönecek bir hâli yok.
type Empty struct{}

// RootNameList, ANA KALEM adlarının listesi.
//
// Ana kalem = hiçbir kalemin bileşeni olmayan kalem. Ayrım "reçetesi var
// mı" ile YAPILMIYOR: içeriği henüz boş olan yeni bir ana kalemin de
// reçetesi yok ve o liste dışında kalırdı.
//
// Total, süzgece uyan TEKİL ad sayısı — döndürülen kadarı değil. Ekran
// "Tüm Ana Kalemleri Gör" satırını bu sayıya bakarak koyuyor.
type RootNameList struct {
	Names []string `json:"names"`
	Total int      `json:"total"`
}

// NewItemWithBalance, kalem yazma uçlarının yanıtını kurar.
//
// TEK YERDE kuruluyor: oluşturma ve güncelleme ayrı ayrı doldurduğunda
// biri eksik kalıyordu. Eksik alan ekranda dolu değerin üstüne boş
// yazılması demek — ekran yanıtı satıra olduğu gibi işliyor.
func NewItemWithBalance(item *domain.Item, unitName string,
	balance domain.Quantity) ItemWithBalance {

	out := ItemWithBalance{
		ID: item.ID, Name: item.Name, StockCode: item.StockCode,
		Barcode:      item.Barcode,
		ItemType:     string(item.Type),
		ItemTypeText: ItemTypeText(item.Type),
		UnitID:       item.UnitID,
		UnitName:     unitName,
		Balance:      balance.String(),
		IsNegative:   domain.IsNegativeBalance(balance),
	}
	if item.LowStockThreshold != nil {
		out.LowStockThreshold = item.LowStockThreshold.String()
		out.IsBelowThreshold = balance < *item.LowStockThreshold
	}
	return out
}

// ── Ana kalem (kategori) listesi ──────────────────────────────────────────

// FormulaItem, formül hesabına giren BİR kalem.
//
// Yalnız formülün okuyabildiği şeyleri taşıyor; stok kodu, barkod ve geri
// kalanı hiçbir hesaba girmiyor.
//
// İKİ YERDE KULLANILIYOR ve bilerek tek tip: Ana Kalemler sayfası
// kategorinin toplamını bu kalemlerden çıkarıyor, formül çözümleyicisi de
// BAŞKA bir kalemin değerini okurken aynı şeye ihtiyaç duyuyor. İki ayrı
// tip olsaydı aynı hesap iki yerde iki ayrı veriyle yapılırdı.
type FormulaItem struct {
	ID      string
	Name    string
	GroupID string

	// StockCode, Barcode ve UnitName hesaba GİRMİYOR; bileşen seçicisinin
	// satırlarını dolduruyor. Kullanıcı kalemi stok kodundan tanıyor.
	StockCode string
	Barcode   string
	UnitName  string
	// ItemType, kalemin türü. Ana kalem sayfası altındaki kalemlerin
	// ORTAK türünü bundan çıkarıyor; kategorinin kendi türü yok.
	ItemType string

	Balance domain.Quantity

	// VATRate ve LowStockThreshold BOŞ OLABİLİR. Boş olan alan formülde
	// BİLİNMEYEN sayılıyor, sıfır değil: girilmemiş bir KDV oranıyla
	// yapılan hesabın sonucu yok, sıfır değil.
	//
	// NEDEN BURADA: aynı formülü get_item de hesaplıyor ve orada bu iki
	// alan okunuyor. Burada okunmasaydı aynı formül iki ekranda iki ayrı
	// sonuç verirdi.
	VATRate           *domain.Quantity
	LowStockThreshold *domain.Quantity

	Attrs []domain.Attribute
}

// Fields, kalemin formülde ALAN olarak okunan değerleri.
//
// Başlangıç miktarı ayrı bir alan değil: açılış hareketi bakiyeye zaten
// girdi ve kullanıcının "başlangıç miktarı" derken kastettiği de eldeki
// miktar. get_item de aynı eşlemeyi yapıyor.
func (f FormulaItem) Fields() map[string]domain.Quantity {
	out := map[string]domain.Quantity{
		"balance":          f.Balance,
		"opening_quantity": f.Balance,
	}
	if f.VATRate != nil {
		out["vat_rate"] = *f.VATRate
	}
	if f.LowStockThreshold != nil {
		out["low_stock_threshold"] = *f.LowStockThreshold
	}
	return out
}

// GroupWithItems, ana kalem ve altındaki kalemler.
type GroupWithItems struct {
	ID    string
	Name  string
	Items []FormulaItem
}

// ItemGroupRow, Ana Kalemler sayfasında BİR SATIR. Üç şey: ad, kalem
// sayısı, toplam.
type ItemGroupRow struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	ItemCount int    `json:"item_count"`

	// Total, kategorinin ana kalem cinsinden toplam miktarı: altındaki her
	// kalemin "Ana Kalem Cinsinden Toplam" formülünün sonucu toplanmış.
	//
	// Kalemin DİĞER sayısal özellikleri buraya girmiyor. "A4 Adedi : 100"
	// bir topta kaç yaprak olduğunu söylüyor, kategorinin toplamını değil;
	// toplama neyin girdiğine kullanıcı kalem formunda karar veriyor.
	//
	// BOŞ OLABİLİR: hiçbir kalemde o formül kurulmamışsa toplam
	// BİLİNMİYOR. Sıfır yazılsaydı "bu kategoride hiç yok" derdi ve o
	// yalan olurdu.
	Total string `json:"total,omitempty"`
}

// ── Ana kalem ekranı ──────────────────────────────────────────────────────

// DeletedCount, silme sonucunda kategorisiz kalan kalem sayısı.
//
// Ekran bunu kullanıcıya söylüyor: "3 kalem kategorisiz kaldı". Sessiz
// kalınsaydı kullanıcı kalemlerinin de silindiğini sanırdı.
type DeletedCount struct {
	Orphaned int `json:"orphaned"`
}

// GroupItemRow, ana kalem sayfasında ALTTAKİ bir asıl kalem.
type GroupItemRow struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	StockCode string `json:"stock_code,omitempty"`
	Barcode   string `json:"barcode,omitempty"`
	UnitName  string `json:"unit_name,omitempty"`
	ItemType  string `json:"item_type"`
	// ItemTypeText kullanıcıya gösterilen tür adı.
	ItemTypeText string `json:"item_type_text"`

	// Balance kalemin kendi birimindeki bakiyesi, Total ise ana kalem
	// cinsinden karşılığı. Total BOŞ OLABİLİR: o kalemde toplam formülü
	// kurulmamış.
	Balance string `json:"balance"`
	Total   string `json:"total,omitempty"`

	// HasFormula, kalemin FORMÜL türünde özelliği olup olmadığı. Silme
	// uyarısı bunu kullanıyor: formüllü bir kalemi silmek, onu çağıran
	// başka formülleri de çözülemez hâle getiriyor.
	HasFormula bool `json:"has_formula"`
}

// ItemGroupDetail, ana kalem düzeltme sayfasının tamamı.
type ItemGroupDetail struct {
	ID   string `json:"id"`
	Name string `json:"name"`

	// ItemType, altındaki kalemlerin ORTAK türü. Kalemler farklı
	// türlerdeyse BOŞ: kategorinin kendi türü yok, tür kalemin alanı ve
	// burada gösterilen "altındakilerin türü".
	ItemType     string `json:"item_type,omitempty"`
	ItemTypeText string `json:"item_type_text,omitempty"`

	// Total, ana kalem cinsinden toplam.
	Total string `json:"total,omitempty"`

	Items []GroupItemRow `json:"items"`
}

// ── Bileşen seçicisi ──────────────────────────────────────────────────────

// ItemTreeItem, bileşen seçicisinde bir ASIL KALEM.
type ItemTreeItem struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	StockCode string `json:"stock_code,omitempty"`
	Barcode   string `json:"barcode,omitempty"`
	UnitName  string `json:"unit_name,omitempty"`

	// Balance, kalemin ANA KALEM CİNSİNDEN karşılığı: "Ana Kalem
	// Cinsinden Toplam" formülünün sonucu. Satırların toplamı üstteki
	// kategori sayısını veriyor.
	//
	// BOŞ OLABİLİR: o kalemde formül kurulmamış. Sıfır değil.
	Balance string `json:"balance,omitempty"`

	// OwnBalance, kalemin KENDİ birimindeki bakiyesi. Kalem bileşen
	// olarak seçilirse tüketim bu birimden düşüyor; ekranda ipucunda
	// duruyor.
	OwnBalance string `json:"own_balance"`
}

// ItemTreeGroup, bileşen seçicisinde bir ANA KALEM.
//
// Stok kodu, barkodu ve birimi YOK ve bilerek yok: kategori sayılan bir şey
// değil, altındaki kalemlerin başlığı. Balance altındaki kalemlerin
// bakiyeleri toplamı — reçeteye kategori yazıldığında tüketim bu havuzdan
// FIFO ile düşüyor.
type ItemTreeGroup struct {
	ID      string         `json:"id"`
	Name    string         `json:"name"`
	Balance string         `json:"balance"`
	Items   []ItemTreeItem `json:"items"`
}

// ItemTreeList, bileşen seçicisinin ağacı.
type ItemTreeList struct {
	Groups []ItemTreeGroup `json:"groups"`
}

// ── Formül kaynakları ─────────────────────────────────────────────────────

// FormulaValue, formülde seçilebilen TEK bir değer.
//
// Amount O ANKİ değer ve yalnız ekranda göstermek için: kullanıcı "A4
// Adedi"ni seçerken şu an kaç olduğunu görmek zorunda, yoksa hangi değeri
// seçtiğini bilemiyor. Formül kimliği ve anahtarı saklıyor, bu sayıyı
// saklamıyor — sayı her okumada yeniden geliyor.
type FormulaValue struct {
	// Kind, "field" (kalemin alanı) ya da "attr" (kalemin özelliği).
	Kind string `json:"kind"`
	// Key, belirtece yazılan anahtar: "opening_quantity" ya da "A4 Adedi".
	Key string `json:"key"`
	// Label, ekranda görünen ad.
	Label  string `json:"label"`
	Amount string `json:"amount,omitempty"`
}

// FormulaSourceItem, değer seçicisinde bir ASIL KALEM.
type FormulaSourceItem struct {
	ID     string         `json:"id"`
	Name   string         `json:"name"`
	Values []FormulaValue `json:"values"`
}

// FormulaSourceGroup, değer seçicisinde bir ANA KALEM.
//
// İki kademe: kullanıcı önce ana kalemi, sonra onun altındaki değeri
// seçiyor. Tek düz listeye sığmıyor — üç kategori × beş kalem × dört değer
// altmış satır eder ve hiçbiri okunmaz.
type FormulaSourceGroup struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Total, kategorinin o anki toplamı. Boşsa hiçbir kaleminde toplam
	// formülü kurulmamış.
	Total string              `json:"total,omitempty"`
	Items []FormulaSourceItem `json:"items"`
}

// FormulaSourceList, değer seçicisinin bütün ağacı.
type FormulaSourceList struct {
	Groups []FormulaSourceGroup `json:"groups"`
}

// ItemGroupList, ana kalem listesi yanıtı.
type ItemGroupList struct {
	Groups []ItemGroupRow `json:"groups"`
	Page   Page           `json:"page"`
}

// ComponentBasisOption, reçete satırında seçilebilecek bir ölçü.
//
// Seçenekler KALEMİN KENDİ VERİSİNDEN çıkıyor; hiçbir ad kodda yazmıyor.
// "A4 Kağıdı Adedi" bu firmada bir özellik adı, başka firmada "Kutudaki
// Çift" olacak.
type ComponentBasisOption struct {
	// Kind: item_unit · group_total · attribute
	Kind string `json:"kind"`
	// Key, yalnız attribute türünde dolu: özelliğin adı.
	Key string `json:"key,omitempty"`
	// Label, kullanıcıya gösterilen ad.
	Label string `json:"label"`
	// SampleValue, o ölçünün bir kalemdeki değeri — kullanıcı "150" i
	// görünce hangi ölçüyü seçtiğini anlıyor.
	SampleValue string `json:"sample_value,omitempty"`
}

// ComponentBasisList, ölçü seçenekleri.
type ComponentBasisList []ComponentBasisOption

// RepresentativeUseRow, bir kalemin BAŞKA kalemlerin üretiminde temsilî
// olarak ne kadar tüketildiğini anlatan satır.
//
// TEMSİLÎ: bu miktarlar kalemin stoğundan DÜŞMEDİ. Stok sipariş geldikçe
// düşüyor, çünkü üretim her zaman olmuyor — mal çoğu zaman sipariş
// geldikçe hazırlanıyor. Üretimde de düşürülse aynı tüketim iki kez
// sayılırdı.
type RepresentativeUseRow struct {
	ProductionID string `json:"production_id"`
	// ParentItemName, ÜRETİLEN kalemin adı — bu kalemi tüketen.
	ParentItemName  string `json:"parent_item_name"`
	ParentStockCode string `json:"parent_stock_code"`
	Date            string `json:"date"`
	// ProducedQuantity, o gün üretilen miktar.
	ProducedQuantity string `json:"produced_quantity"`
	// Quantity, bu kalemden o üretimde temsilen giden miktar.
	Quantity string `json:"quantity"`
	UnitName string `json:"unit_name"`
	// Reversed, üretimin geri alınmış olup olmadığı.
	Reversed bool `json:"reversed"`
}

// RepresentativeUseResponse, temsilî tüketim listesi ve toplamı.
type RepresentativeUseResponse struct {
	// OnHand, kalemin BUGÜNKÜ gerçek stoğu — defterden.
	OnHand string `json:"on_hand"`
	// Total, geri alınmamış üretimlerde temsilen giden toplam miktar.
	Total string `json:"total"`
	// Remaining, OnHand − Total. YALNIZ GÖSTERİM: hiçbir yere yazılmıyor.
	Remaining string                 `json:"remaining"`
	UnitName  string                 `json:"unit_name"`
	Rows      []RepresentativeUseRow `json:"rows"`
}

// ── Ürün ve ürün kategorisi (ADR-0043) ────────────────────────────────────

// ProductCategoryView, kategori ağacında bir düğüm.
//
// Çocuklar İÇİNDE taşınıyor: ekran ağacı tek yanıttan çiziyor ve her
// seviye için ayrı istek atmıyor.
type ProductCategoryView struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	ParentID string `json:"parent_id,omitempty"`

	// ProductCount, DOĞRUDAN bu kategorideki ürün sayısı; alt
	// kategorilerdekiler sayılmıyor.
	ProductCount int `json:"product_count"`

	Children []ProductCategoryView `json:"children"`
}

// ProductCategoryList, kategori ağacı yanıtı.
type ProductCategoryList struct {
	Categories []ProductCategoryView `json:"categories"`
}

// ProductItemView, ürünün bir kaleme bağı.
type ProductItemView struct {
	ItemID    string `json:"item_id"`
	ItemName  string `json:"item_name"`
	StockCode string `json:"stock_code"`
	UnitName  string `json:"unit_name"`

	// Quantity, BİR ADET üründe o kalemden kaç tane var.
	Quantity string `json:"quantity"`

	// Balance, o kalemin KENDİ birimindeki bakiyesi. Kullanıcı ürünün
	// stoğunun neden o kadar çıktığını satırda okuyor.
	Balance string `json:"balance"`
}

// ProductRowView, ürün listesinde bir satır.
type ProductRowView struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`

	SalePrice string `json:"sale_price,omitempty"`
	VATRate   string `json:"vat_rate,omitempty"`

	BrandID      string `json:"brand_id,omitempty"`
	BrandName    string `json:"brand_name,omitempty"`
	CategoryID   string `json:"category_id,omitempty"`
	CategoryName string `json:"category_name,omitempty"`

	// SourceCategory*, AKILLI moddaki kategori (ADR-0044 §8).
	//
	// İKİ KATEGORİ AYNI KAYITTA: mod değişince diğerinin değeri
	// silinmiyor, geri dönüldüğünde yerinde duruyor.
	//
	// Ad ve yol YALNIZ TEK ÜRÜN SORGUSUNDA dolu: onlar kaynaktan
	// okunuyor ve listede satır başına bir kaynak çağrısı açmak
	// yüz ürünlük sayfada yüz çağrı ederdi.
	SourceCategoryMarketplace string `json:"source_category_marketplace,omitempty"`
	SourceCategoryExternalID  string `json:"source_category_external_id,omitempty"`
	SourceCategoryName        string `json:"source_category_name,omitempty"`
	SourceCategoryPath        string `json:"source_category_path,omitempty"`

	Barcode string `json:"barcode,omitempty"`

	// Stock, ürünün ELDEKİ ADEDİ. Ürün kaydının alanı DEĞİL: bağlı
	// kalemlerin defterinden hesaplanıyor (ADR-0043). Birden çok kaleme
	// bağlı üründe EN KISITLI kalem belirliyor.
	Stock string `json:"stock"`

	// LimitingItemName, stoğu kısıtlayan kalemin adı. Kullanıcı "stoğum
	// neden az görünüyor" sorusunun cevabını ipucunda okuyor.
	LimitingItemName string `json:"limiting_item_name,omitempty"`

	// OwnerPartnerID ve OwnerName, malın sahibi (ADR-0048 §4).
	//
	// Sahibi başka bir firma olan ürün listede ayırt ediliyor: dükkânda
	// fiziksel olarak bulunmayabiliyor.
	OwnerPartnerID string `json:"owner_partner_id,omitempty"`
	OwnerName      string `json:"owner_name,omitempty"`

	// GroupCode, varyantları kanalda tek ilan kartında toplayan kod.
	GroupCode string `json:"group_code,omitempty"`

	// SystemCode, kullanıcının İÇ KODU (ADR-0051 §1). Ürünün alanı:
	// bütün varyantlar aynı kodu paylaşıyor. Kanala gitmiyor.
	SystemCode string `json:"system_code,omitempty"`

	// VariantCount, ürünün kaç varyantı olduğu. Birden büyükse ekran
	// "varyantlı ürün" diye işaretliyor.
	//
	// EKRAN STOK VE FİYAT KUTUSUNU BUNA BAKIP YERLEŞTİRİYOR: tek
	// varyantlı üründe kutular ürün satırının kendisinde duruyor, çok
	// varyantlıda varyant başlığının altına iniyor — ürünün tek bir
	// stoğu ve tek bir fiyatı olmadığı için (ADR-0049 §2).
	VariantCount int `json:"variant_count"`

	// ImageURL, VİTRİN GÖRSELİNİN adresi: position'ı en küçük olan
	// görsel. Listede yalnız bu adres dönüyor, görsellerin tamamı değil;
	// satır tek bir küçük resim çiziyor ve yüz ürünlük sayfada bütün
	// görselleri taşımak yanıtı gereksiz büyütürdü.
	//
	// Yapıştırılan adres varsa o, yoksa yüklenen dosyanın herkese açık
	// adresi dönüyor (ADR-0053: yerel dosya asıl kaynak, açık adres tek
	// kullanımlık).
	ImageURL string `json:"image_url,omitempty"`

	Items []ProductItemView `json:"items"`

	// Variants YALNIZ TEK ÜRÜN SORGUSUNDA dolu. Listede her ürünün
	// bütün varyantlarını taşımak, yüz ürünlük sayfayı binlerce satıra
	// çevirirdi.
	Variants []ProductVariantView `json:"variants,omitempty"`

	// Images de yalnız tek ürün sorgusunda dolu.
	Images []ProductImageView `json:"images,omitempty"`
}

// ProductVariantView, bir varyant satırı.
//
// SATILAN ŞEY BU. Barkod, satıcı stok kodu, fiyat ve stok burada; ürün
// kaydında değil.
type ProductVariantView struct {
	// ID, varyantın kimliği. EKRAN BUNU GERİ GÖNDERİYOR (ADR-0052):
	// kimlik korunmazsa kanal yayını ve öznitelik değerleri düşer.
	ID       string `json:"id"`
	Position int    `json:"position"`

	Barcode     string `json:"barcode,omitempty"`
	MerchantSKU string `json:"merchant_sku,omitempty"`

	ListPrice string `json:"list_price,omitempty"`
	SalePrice string `json:"sale_price,omitempty"`
	VATRate   string `json:"vat_rate,omitempty"`

	DimensionalWeight string `json:"dimensional_weight,omitempty"`

	// Label, kullanıcının varyanta verdiği serbest ad (ADR-0049 §3).
	// Hiçbir pazaryerine gitmiyor.
	Label string `json:"label,omitempty"`

	// Items, BU VARYANTIN kalemleri ve adetleri (ADR-0049 §1).
	Items []ProductItemView `json:"items"`

	// Stock, PAZARYERİNE AÇILAN miktar (ADR-0050). Kullanıcının
	// girdiği sayı; pazaryerine giden de bu.
	Stock string `json:"stock,omitempty"`

	// ItemStock, bağlı kalemlerin defterinden HESAPLANAN sayı.
	//
	// STOK ALANINDAN AYRI: biri depodaki malı, öteki pazaryerine
	// açılan miktarı söylüyor ve ikisi bilerek farklı olabiliyor.
	// Ekran ikisini yan yana gösterip farkı kullanıcıya bırakıyor.
	ItemStock string `json:"item_stock,omitempty"`

	// LimitingItemID, hesaplanan sayıyı kısıtlayan kalemin kimliği.
	LimitingItemID string `json:"limiting_item_id,omitempty"`
}

// ProductImageView, bir ürün görseli.
type ProductImageView struct {
	ID       string `json:"id"`
	Position int    `json:"position"`

	// ImageID, yükleme ucunun verdiği KİMLİK. İstemci ürünü kaydederken
	// bunu geri gönderiyor; sunucunun dosya yolu istemciye sızmıyor.
	ImageID string `json:"image_id,omitempty"`

	// Source, "url" ya da "file".
	Source string `json:"source"`

	OriginalURL string `json:"original_url,omitempty"`

	// PublicURL, kanalın erişeceği adres. Yüklenen dosyada üretiliyor.
	PublicURL string `json:"public_url,omitempty"`

	ContentType string `json:"content_type,omitempty"`
	ByteSize    int64  `json:"byte_size,omitempty"`
}

// ProductListResponse, ürün listesi yanıtı.
type ProductListResponse struct {
	Products []ProductRowView `json:"products"`
	Page     Page             `json:"page"`
}

// ── Kategori kaynağı (ADR-0044) ───────────────────────────────────────────

// CategorySourceOption, kategori ayarları penceresindeki bir seçenek.
type CategorySourceOption struct {
	Mode        string `json:"mode"`
	Title       string `json:"title"`
	Description string `json:"description"`

	// Editable, bu kaynakta ağacın elle değiştirilip değiştirilemeyeceği.
	Editable bool `json:"editable"`
}

// CategorySourceSettings, kurulumun kategori kaynağı ayarı.
type CategorySourceSettings struct {
	Mode     string `json:"mode"`
	Editable bool   `json:"editable"`

	// Options SUNUCUDAN GELİYOR: ekran kendi seçenek listesini tutmuyor.
	Options []CategorySourceOption `json:"options"`
}

// CategorySourceTitle, kaynağın ekranda görünen adı.
func CategorySourceTitle(m domain.CategorySourceMode) string {
	switch m {
	case domain.SourceSmart:
		return "FullEntegre Akıllı Kategori Servisi"
	case domain.SourceSystem:
		return "FullEntegre Sistem Kategorisi"
	default:
		return string(m)
	}
}

// CategorySourceDescription, kaynağın ne yaptığını bir cümleyle söyler.
//
// METİN SUNUCUDA: üç ekranda (ayarlar penceresi, kategori sayfası, ürün
// formu) aynı cümle görünüyor ve üç yerde ayrı yazılsa zamanla ayrışırdı.
func CategorySourceDescription(m domain.CategorySourceMode) string {
	switch m {
	case domain.SourceSmart:
		return "Ağaç pazaryerinden geliyor ve diğer pazaryerlerinin " +
			"kategorileri otomatik eşleniyor. Ağaç düzenlenemiyor."
	case domain.SourceSystem:
		return "Kendi kategori ağacını sen kuruyorsun. Pazaryeri " +
			"eşleşmesi yok."
	default:
		return ""
	}
}

// CategoryNodeView, ekranda bir kategori satırı.
type CategoryNodeView struct {
	ExternalID       string `json:"external_id"`
	Marketplace      string `json:"marketplace"`
	Name             string `json:"name"`
	Path             string `json:"path"`
	ParentExternalID string `json:"parent_external_id,omitempty"`

	// Leaf true ise kategori ürüne bağlanabilir.
	Leaf bool `json:"leaf"`

	// ChildCount, doğrudan alt kategori sayısı.
	//
	// Ekranda ayrı kolon: kullanıcı hangi dalın derin olduğunu buradan
	// görüyor. Uç kategoride her zaman sıfır.
	ChildCount int `json:"child_count"`

	// ProductCount, bu kategoriye bağlı KENDİ ürünlerimizin sayısı.
	//
	// Kaynaktan gelmiyor: servis kimin hangi ürünü olduğunu bilmiyor.
	ProductCount int `json:"product_count"`

	// Matches yalnız UÇ kategoride dolu (ADR-0044 §6).
	Matches []CategoryMatchView `json:"matches,omitempty"`
}

// CategoryMatchView, bir uç kategorinin tek bir pazaryerindeki ÇÖZÜLMÜŞ
// karşılığı (ADR-0046).
type CategoryMatchView struct {
	Marketplace string `json:"marketplace"`

	// Matched, hedefin dolu olup olmadığı.
	//
	// AYRINTI STATUS'TA. Bu alan eski istemciler için duruyor: masaüstünün
	// güncellenmemiş sürümüyle arka ucun yeni sürümü bir süre yan yana
	// çalışacak.
	Matched bool `json:"matched"`

	// Status, çözümün ne kadar kesin olduğu: resolved, default,
	// unavailable, manual, unmapped.
	Status string `json:"status"`

	ExternalID string `json:"external_id,omitempty"`
	Name       string `json:"name,omitempty"`
	Path       string `json:"path,omitempty"`

	// RequiredAttribute, status default iken doldurulması gereken kaynak
	// özniteliğinin adı.
	RequiredAttribute string `json:"required_attribute,omitempty"`

	// Note, uç kategorinin uyarı metni. Eşleşmeyi değiştirmiyor; kesin
	// eşleşmede de dolu olabilir (ADR-0046 §4).
	Note string `json:"note,omitempty"`
}

// CategoryStepView, yol şeridindeki bir basamak.
type CategoryStepView struct {
	ExternalID string `json:"external_id"`
	Name       string `json:"name"`
}

// CategoryLevelResponse, bir seviyenin içeriği.
type CategoryLevelResponse struct {
	// Mode, hangi kaynaktan geldiği: system ya da smart. Ekran
	// düğmelerini buna göre açıp kapıyor.
	Mode string `json:"mode"`

	// Editable, ağacın elle değiştirilip değiştirilemeyeceği.
	Editable bool `json:"editable"`

	Marketplace string             `json:"marketplace,omitempty"`
	Categories  []CategoryNodeView `json:"categories"`
	Breadcrumb  []CategoryStepView `json:"breadcrumb"`
}

// CategoryChangeView, kullanıcıya gösterilen bir ağaç değişikliği.
type CategoryChangeView struct {
	Sequence     int64  `json:"sequence"`
	Marketplace  string `json:"marketplace"`
	ExternalID   string `json:"external_id"`
	Kind         string `json:"kind"`
	CategoryPath string `json:"category_path"`
	OldName      string `json:"old_name,omitempty"`
	NewName      string `json:"new_name,omitempty"`
	DetectedAt   string `json:"detected_at"`

	// AffectedProducts, bu değişiklikten etkilenen KENDİ ürünlerimizin
	// sayısı.
	//
	// ASIL BİLGİ BU. "Bebek Diş Macunu silindi" tek başına bilgi;
	// "senin 3 ürünün oradaydı" eyleme çağrı.
	AffectedProducts int `json:"affected_products"`
}

// CategoryChangeListResponse, kullanıcının görmediği değişiklikler.
type CategoryChangeListResponse struct {
	Changes []CategoryChangeView `json:"changes"`

	// LatestSequence, "Okudum, kapat" ile geri gönderilecek sıra.
	LatestSequence int64 `json:"latest_sequence"`
}

// MarketplaceCategoryReportView, bir pazaryerinin kategori durumu
// (ADR-0047 §3).
type MarketplaceCategoryReportView struct {
	Marketplace string `json:"marketplace"`

	// LastAttemptAt ve LastSuccessAt boşsa o pazaryeri HİÇ çekilmemiş.
	//
	// İKİSİ AYRI: takvim son denemeye bakıyor, "ağaç ne kadar bayat"
	// sorusu son başarıya. Tek alan olsaydı sürekli düşen bir
	// pazaryerinde ekran ağacın güncel olduğunu sanırdı.
	LastAttemptAt string `json:"last_attempt_at,omitempty"`
	LastSuccessAt string `json:"last_success_at,omitempty"`

	// CategoryCount, son başarılı çekimdeki kategori sayısı.
	CategoryCount int `json:"category_count"`

	// Failure, son deneme başarısızsa sebebi.
	//
	// "BAĞLANTI YOK" İLE "ÇEKİLEMEDİ" AYRI GÖRÜNMEK ZORUNDA ve ikisini
	// ayıran şey bu metin (ADR-0047 §3).
	Failure string `json:"failure,omitempty"`

	// ChangeCount, bu pazaryerinde dönen değişiklik sayısı.
	ChangeCount int `json:"change_count"`

	// AddedCount, yeni eklenen kategori sayısı. Eşleştirme gerektiren
	// tek değişim türü bu.
	AddedCount int `json:"added_count"`

	Changes []CategoryChangeView `json:"changes,omitempty"`
}

// MarketplaceCategoryReportResponse, bildirim penceresinin tamamı.
type MarketplaceCategoryReportResponse struct {
	Marketplaces []MarketplaceCategoryReportView `json:"marketplaces"`

	// TotalChanges, bütün pazaryerlerindeki değişiklik sayısı. Bildirim
	// düğmesinin üstündeki sayı bu.
	TotalChanges int `json:"total_changes"`

	// NeedsMatching true ise yeni kategori gelmiş ve eşleştirilmesi
	// gerekiyor.
	NeedsMatching bool `json:"needs_matching"`
}

// CategorySyncResultResponse, ağaç senkronunun sonucu.
type CategorySyncResultResponse struct {
	Marketplace string `json:"marketplace"`

	// CategoryCount, senkron sonrası ağaçtaki kategori sayısı.
	CategoryCount int `json:"category_count"`

	// ChangeCount, deftere yazılan değişiklik sayısı.
	ChangeCount int `json:"change_count"`

	// FirstRun true ise bu ilk çekimdi ve defter yazılmadı: boş bir eski
	// ağaç "hiçbiri yoktu" demek değil, "henüz bakmadık" demek.
	FirstRun bool `json:"first_run"`
}

// CategoryMappingImportResponse, eşleşme yüklemesinin sonucu.
type CategoryMappingImportResponse struct {
	// Written, dosyadan okunup yazılan satır sayısı.
	Written int `json:"written"`

	// Total, yükleme sonrası tablodaki toplam eşleşme sayısı. Aynı dosya
	// ikinci kez yüklendiğinde bu sayı artmıyor.
	Total int `json:"total"`

	// NotesWritten, dosyadan okunup yazılan uyarı sayısı.
	//
	// AYRI SAYILIYOR: uyarı dosyası boş bırakılabiliyor ve yükleme
	// günlüğünde "eşleşme geldi ama uyarı gelmedi" durumunun görünmesi
	// gerekiyor.
	NotesWritten int `json:"notes_written"`

	// NotesTotal, yükleme sonrası tablodaki toplam uyarı sayısı.
	NotesTotal int `json:"notes_total"`
}

// ── Kanal kurulumu (change 19) ────────────────────────────────────────────

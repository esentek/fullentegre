// ROL:     OUTBOUND PORT
//          Katalog modülünün infrastructure'dan beklediği sözleşmeler.
//          Handler'lar yalnız bu arayüzleri çağırır; somut veritabanını ve
//          İş ortakları modülünü bilmezler (ADR-0006, ADR-0012).
// KALIP:   Repository (DDD)

package application

import (
	"context"
	"time"

	"fullentegre/modules/catalog/internal/domain"
)

// ── Süzgeçler ─────────────────────────────────────────────────────────────

// ItemFilter, kalem listesinin daraltma ölçütleri.
//
// SellerID ZORUNLU: hiçbir sorgu yalnız kimlikle çalışmaz (ADR-0036). Boş
// bırakılırsa depo hata döner.
type ItemFilter struct {
	SellerID string

	// Serbest arama: kalem adı, stok kodu ve barkod üzerinden.
	Search string
	// Type boşsa bütün türler.
	Type domain.ItemType
	// NegativeOnly true ise yalnız eldeki miktarı sıfırın altında olanlar.
	// "Eksideki kalemler" süzgeci bu.
	NegativeOnly bool
	// GroupID boşsa bütün kategoriler.
	GroupID string

	Limit  int
	Offset int
}

// DocumentFilter, fiş listesinin daraltma ölçütleri.
type DocumentFilter struct {
	SellerID string

	// Kind boşsa bütün fiş türleri.
	Kind domain.DocumentKind
	// SupplierID boşsa bütün tedarikçiler.
	SupplierID string
	WaybillNo  string
	// DateFrom / DateTo, "YYYY-MM-DD". Boş değer "sınır yok" demek.
	DateFrom string
	DateTo   string

	// EntrySource boşsa bütün fişler. "bulk" verilince yalnız toplu
	// sevkiyat ekranından girilenler dönüyor: sevkiyat listesinin tek
	// kalemlik stok girişleriyle dolmaması için.
	EntrySource string

	Limit  int
	Offset int
}

// ── Depo sözleşmeleri ─────────────────────────────────────────────────────

// ItemRepository, kalem deposu sözleşmesi.
//
// Bakiye kalemin bir alanı DEĞİL; depo onu hareketleri toplayarak veriyor
// (ADR-0041). O yüzden ItemWithBalance ayrı bir tip.
type ItemRepository interface {
	// Create, kalemi ve varsa özelliklerini tek işlemde yazar. Başlangıç
	// miktarı verilmişse açılış hareketini de aynı işlemde yazar: yarısı
	// yazılmış kalem olmaz.
	Create(ctx context.Context, item *domain.Item, attrs []domain.Attribute,
		opening *domain.StockMovement, openingDocument *domain.StockDocument) error

	// Update, kalemin tarifini günceller. Eldeki miktara dokunmaz.
	Update(ctx context.Context, item *domain.Item) error

	// Delete, kalemi kendi özellikleri ve kendi içerik satırlarıyla birlikte
	// TEK işlemde siler.
	//
	// Engel kontrolü burada DEĞİL, handler'da: hareketi olan ya da başka bir
	// kalemin içeriğinde geçen kalemin silinmemesi iş kuralı, depo kuralı
	// değil. Depo yalnız sahipliğe bakar.
	Delete(ctx context.Context, sellerID, itemID string) error

	// FindByID, kalemi satıcı kimliğiyle birlikte arar. Başka satıcının
	// kalemi için bulunamadı döner; var olup olmadığı sızmaz.
	FindByID(ctx context.Context, sellerID, itemID string) (*domain.Item, error)

	// FindByStockCode, stok kodunun kullanımda olup olmadığını söyler.
	// Bulunamazsa nil, nil döner — yokluk hata değil.
	FindByStockCode(ctx context.Context, sellerID, stockCode string) (*domain.Item, error)

	// NextAutoStockCodeSeq, satıcının otomatik stok kodu sayacının bir
	// sonraki değerini verir. Hiç otomatik kod yoksa 1.
	//
	// Sayaç ayrı bir tabloda DURMUYOR: var olan kodların en büyüğünden
	// okunuyor. Ayrı sayaç, kalem silindiğinde ya da elle kod yazıldığında
	// gerçekle ayrışır ve iki kaynak arasında hangisinin doğru olduğu
	// sorusu doğardı.
	//
	// Yarış koşuluna karşı tek başına YETMİYOR: iki istek aynı sayıyı
	// okuyabiliyor. Tekilliği veritabanı indeksi koruyor, handler
	// çakışmada bir sonraki sayıyı deniyor.
	NextAutoStockCodeSeq(ctx context.Context, sellerID string) (int64, error)

	// List, süzülmüş ve sayfalanmış kalem listesini ve süzgece uyan toplam
	// kayıt sayısını döndürür.
	List(ctx context.Context, f ItemFilter) ([]ItemWithBalance, int, error)

	// RootNames, ANA KALEM adlarını döndürür.
	//
	// Kaynak catalog.item_groups: ana kalem bir kalem değil, kategori.
	//
	// Sıralama EN YAKINDAN uzağa: önce aranan metinle başlayanlar, sonra
	// içinde geçenler. Ekran ilk sırada en olası adı görmek zorunda.
	RootNames(ctx context.Context, sellerID, search string, limit int) ([]string, int, error)

	// GroupsWithItems, ana kalemleri ve altlarındaki kalemlerin bakiye +
	// özelliklerini verir.
	//
	// Toplamlar UYGULAMADA alınıyor, SQL'de değil: formül türündeki
	// özelliğin değeri önce hesaplanmak zorunda ve o hesap domain'in işi.
	// itemType boşsa bütün türler. Doluyken süzgeç ALTINDA o türden EN AZ
	// BİR kalem bulunan ana kalemleri veriyor (ADR-0042): tür ana kalemin
	// alanı değil, altındakilerin alanı.
	GroupsWithItems(ctx context.Context, sellerID, search string,
		itemType domain.ItemType, limit, offset int) ([]GroupWithItems, int, error)

	// GroupFIFO, kategorilerin kalemlerini FIFO sırasında ve bakiyeleriyle
	// verir. Anahtar kategori kimliği.
	//
	// SIRA ÖLÇÜTÜ ilk GİRİŞ tarihi: ilk alınan marka önce tükeniyor. Hiç
	// girişi olmayan kalem en sona düşüyor — ondan tüketmek için önce bir
	// giriş yapılmış olması gerekiyor.
	//
	// Kural YAZILIMSAL: ambarda kimse "önce şu paleti aç" demiyor ve
	// zaten elle çıkış yapılabiliyor. Burada tanımlı olmasının sebebi
	// reçete kategori gösterdiğinde hangi kalemin defterinden düşüleceğine
	// bir cevap gerekmesi.
	// Dönen kalemler ÖZELLİKLERİYLE geliyor: havuz payı ("Ana Kalem
	// Cinsinden Toplam") bir FORMÜL ve değeri okuma anında hesaplanıyor.
	// Depo formül bilmiyor, hesabı uygulama yapıyor.
	GroupFIFO(ctx context.Context, sellerID string,
		groupIDs []string) (map[string][]FormulaItem, error)

	// RenameGroup, ana kalemin adını değiştirir.
	//
	// Aynı ada sahip başka kategori varsa hata dönüyor: iki "A4 Kağıt"
	// kullanıcının hangisine baktığını bilemediği bir liste yapardı.
	RenameGroup(ctx context.Context, sellerID, groupID, name string) error

	// SetGroupItemType, kategorinin ALTINDAKİ bütün kalemlerin türünü
	// değiştirir ve kaç kalemin değiştiğini döner.
	//
	// Kategorinin kendi türü YOK: tür kalemin alanı. Ana kalem ekranında
	// tür göstermek "altındakilerin türü" demek ve değiştirmek de hepsini
	// birden değiştirmek demek. Ayrı bir kolon açılmadı — aynı gerçeği
	// iki yerde tutmak ikisinin ayrışmasıyla biter.
	SetGroupItemType(ctx context.Context, sellerID, groupID, itemType string) (int, error)

	// DeleteGroup, ana kalemi siler. Altındaki kalemler SİLİNMİYOR,
	// kategorisiz kalıyor: kategori bir ad, kalemler ise stok taşıyor ve
	// bir adı silmek stoğu silmek olamaz.
	//
	// Dönen sayı kategorisiz kalan kalem sayısı.
	DeleteGroup(ctx context.Context, sellerID, groupID string) (int, error)

	// GroupDetail, bir ana kalemi ve altındaki kalemleri verir.
	GroupDetail(ctx context.Context, sellerID, groupID string) (*GroupWithItems, error)

	// FormulaSources, formülün ÇAĞIRDIĞI kalemleri yükler.
	//
	// itemIDs doğrudan o kalemleri, groupIDs ise o kategorilerin
	// ALTINDAKİ bütün kalemleri getiriyor. İkisi bir arada çünkü
	// kategorinin toplamı da kalemlerinden çıkıyor; ayrı çağrı olsa aynı
	// tur iki kez veritabanına giderdi.
	//
	// İkisi de boşsa boş dilim dönüyor, sorgu açılmıyor.
	FormulaSources(ctx context.Context, sellerID string,
		itemIDs, groupIDs []string) ([]FormulaItem, error)

	// GroupName, ana kalemin adını kimliğinden verir. Boş kimlikte boş.
	GroupName(ctx context.Context, sellerID, groupID string) (string, error)

	// FindOrCreateGroup, ana kalemi adıyla bulur, yoksa açar.
	//
	// Bul-ya-da-aç: kullanıcı kutuya yeni bir ad yazdığında kategori o
	// anda doğuyor, ayrı bir "kategori ekle" ekranı yok.
	FindOrCreateGroup(ctx context.Context, sellerID, name, newID string) (string, error)

	// HasMovements, kalemin hiç hareketi olup olmadığını söyler. Birim
	// kilidi bunu soruyor.
	HasMovements(ctx context.Context, sellerID, itemID string) (bool, error)

	// SetAttributes, kalemin özellik kümesini tamamen değiştirir.
	SetAttributes(ctx context.Context, sellerID, itemID string, attrs []domain.Attribute) error

	// Attributes, kalemin özelliklerini döndürür.
	Attributes(ctx context.Context, sellerID, itemID string) ([]domain.Attribute, error)
}

// CompositionRepository, reçete deposu sözleşmesi.
type CompositionRepository interface {
	// SetLines, kalemin bileşen satırlarını tamamen değiştirir.
	SetLines(ctx context.Context, sellerID, itemID string, lines []domain.ComponentLine) error

	// Lines, kalemin BİRİNCİ SEVİYE bileşen satırlarını döndürür. Ağaç
	// kapalı geldiği için tek seferde bütün ağaç istenmiyor.
	//
	// Her satır kendi SAYI türündeki özelliklerini taşıyor: ekranda her
	// biri kendi kolonunu açıyor.
	Lines(ctx context.Context, sellerID, itemID string) ([]ComponentLineView, error)

	// Totals, birinci seviye içeriğin toplamlarını verir.
	//
	// Toplam BURADA alınıyor, ekranda değil: miktar 10⁻⁶ ölçekli tam sayı
	// ve ekran tarafında toplamak kayan noktaya düşmek demek. Defterin tek
	// işi toplamak ve toplamın tam çıkması gerekiyor.
	Totals(ctx context.Context, sellerID, itemID string) (ComponentTotals, error)

	// Graph, satıcının bütün reçete çizgesini döndürür. Çevrim kontrolü
	// bunu kullanıyor; domain veritabanı görmediği için grafı hazır alıyor.
	Graph(ctx context.Context, sellerID string) (domain.ComponentGraph, error)

	// ItemNames, verilen kalemlerin adlarını döndürür. Çevrim hatası
	// kullanıcıya kimlik değil ad göstermek zorunda.
	ItemNames(ctx context.Context, sellerID string, itemIDs []string) (map[string]string, error)

	// ParentNames, verilen kalemi İÇERİĞİNDE kullanan kalemlerin adlarını
	// döndürür. Silme engeli bunu soruyor.
	//
	// Yön Lines'ın TERSİ: Lines "bu kalem neyden oluşuyor" diye soruyor,
	// bu "bu kalemi kim kullanıyor" diye. Ad dönüyor, kimlik değil:
	// kullanıcı hata mesajında UUID arayamaz.
	ParentNames(ctx context.Context, sellerID, componentItemID string) ([]string, error)

	// HaveComponents, verilen kalemlerin hangilerinin reçetesi olduğunu TEK
	// sorguda söyler.
	//
	// Fiş kaydedilirken her satır için soruluyor: reçetesi olan satır üretim
	// satırı, olmayan düz mal girişi. Kalem başına ayrı sorgu atılmıyor;
	// on satırlı fiş on sorgu açmaz.
	HaveComponents(ctx context.Context, sellerID string, itemIDs []string) (map[string]bool, error)
}

// MovementRepository, hareket ve fiş deposu sözleşmesi.
type MovementRepository interface {
	// CreateDocument, fişi, bütün satırlarını, fişten doğan üretim
	// kayıtlarını ve kalem alanı tazelemelerini TEK İŞLEMDE yazar. Bir satır
	// yazılamazsa hiçbiri yazılmaz (spec: satırlardan biri hatalıdır).
	//
	// Üretim kayıtları da aynı işlemde: reçetesi olan satırın girişi yazılıp
	// bileşen çıkışları yazılamazsa defter kalıcı olarak bozulur.
	//
	// refresh, stok girişinde verilen alanların kalemin üstüne yazılması.
	// AYNI İŞLEMDE olmak zorunda: hareket yazılıp kalem güncellenmezse
	// kullanıcı kalem ekranında eski değerleri görüyor ama defterde hareket
	// var — yarım durum hatayı yanlış yerde gösteriyor. Toplu fiş ekranı
	// boş geçiyor.
	CreateDocument(ctx context.Context, doc *domain.StockDocument,
		movements []domain.StockMovement, productions []ProductionWrite,
		refresh []ItemFieldRefresh) error

	// FindDocument, fişi satırlarıyla birlikte satıcı kimliğiyle arar.
	FindDocument(ctx context.Context, sellerID, docID string) (*domain.StockDocument, error)

	// DocumentMovements, fişin BÜTÜN hareketlerini verir.
	//
	// Fiş satırlarıyla aynı şey DEĞİL: üretim satırının bileşen
	// çıkışları da bu fişe bağlı ve satırlar arasında görünmüyor. Ters
	// fiş bunların hepsini tek tek kapatmak zorunda — satırlardan
	// üretilen ters hareketler bileşen çıkışlarını ıskalardı.
	DocumentMovements(ctx context.Context, sellerID, docID string) ([]domain.StockMovement, error)

	// ListDocuments, süzülmüş fiş listesini ve toplam kayıt sayısını verir.
	ListDocuments(ctx context.Context, f DocumentFilter) ([]DocumentSummary, int, error)

	// FindMovement, tek hareketi satıcı kimliğiyle arar.
	//
	// KAPANMIŞ hareketi de döndürüyor: detay penceresi kapanmış satırın
	// bilgilerini de göstermek zorunda, yoksa "kapanmış hareketleri göster"
	// işaretlendiğinde o satırların detayı açılmazdı.
	FindMovement(ctx context.Context, sellerID, movementID string) (*domain.StockMovement, error)

	// FindOpenMovement, YAŞAYAN bir hareketi arar: kapanmışsa reddediyor.
	// Ters hareket ve düzeltme bunu kullanıyor.
	FindOpenMovement(ctx context.Context, sellerID, movementID string) (*domain.StockMovement, error)

	// CreateMovement, tek bir ters hareketi yazar.
	CreateMovement(ctx context.Context, m *domain.StockMovement) error

	// CreateCorrection, bir hareketin DÜZELTMESİNİ tek işlemde yazar: eski
	// hareketin tersi ve yeni doğrusu birlikte.
	//
	// İkisi ayrı ayrı yazılırsa arada program kapanabiliyor ve defterde
	// yalnız ters hareket kalıyor — miktar sıfırlanmış, doğrusu hiç
	// yazılmamış olur. Kullanıcı neyi kaybettiğini de bilmiyor, çünkü ekran
	// kapanmıştır.
	CreateCorrection(ctx context.Context, reversal, corrected *domain.StockMovement,
		refresh []ItemFieldRefresh) error

	// ItemMovements, bir kalemin hareketlerini yeniden eskiye döndürür.
	//
	// includeClosed false ise KAPANMIŞ satırlar ve onların ters hareketleri
	// listeye girmiyor. Süzgeç burada, ekranda değil: liste sayfalı, elli
	// satır isteyip yirmisini ekranda gizlemek sayfa boyutunu ve toplam
	// sayacı yanlış gösterir.
	ItemMovements(ctx context.Context, sellerID, itemID string,
		includeClosed bool, limit, offset int) ([]MovementView, int, error)

	// LastUnitPrice, kalemin EN SON girilen birim maliyetini verir.
	//
	// Kalemin üstünde birim maliyet alanı YOK ve olmaması doğru: fiyat her
	// alışta değişiyor ve kalemde durursa ikinci alış birincinin bilgisini
	// bozar. Ekranın "son girdiğim maliyet" ihtiyacı buradan karşılanıyor.
	//
	// Kapanmış hareketler ve ters hareketler sayılmıyor. Hiç fiyatlı hareket
	// yoksa nil, nil döner — yokluk hata değil.
	LastUnitPrice(ctx context.Context, sellerID, itemID string) (*domain.Money, error)

	// SupplyReport, süzülmüş tedarik raporunu ve toplamı döndürür.
	//
	// ÜRETİM OLMAYAN girişler: dışarıdan alınan mal. Üretimden doğan
	// girişler kendi raporunda.
	SupplyReport(ctx context.Context, f ReportFilter) (
		[]SupplyReportRow, int, ReportTotals, error)

	// OnHand, verilen kalemlerin bakiyesini TEK sorguda döndürür. Kalem
	// başına ayrı sorgu atılmıyor.
	OnHand(ctx context.Context, sellerID string, itemIDs []string) (map[string]domain.Quantity, error)

	// FindOpening, kalemin açılış hareketinin durumunu verir.
	//
	// Açılış miktarının düzeltilip düzeltilemeyeceği buna bakılarak
	// kararlaştırılıyor; karar depoda değil handler'da.
	FindOpening(ctx context.Context, sellerID, itemID string) (OpeningState, error)

	// UpdateOpening, açılış hareketinin miktarını ve birim fiyatını
	// düzeltir. Hareketin kendisi silinmiyor, değeri düzeltiliyor.
	UpdateOpening(ctx context.Context, sellerID, movementID string,
		qty domain.Quantity, price *domain.Money) error

	// AdjustLastInbound, kalemin SON GİRİŞ hareketinin miktarına fark EKLER.
	//
	// "Bir önceki girişi düzelt" demek: kullanıcı eldeki miktarı
	// değiştiriyor ama bunun yeni bir satır olarak deftere yazılmasını
	// istemiyor — yanlış yazdığı sayıyı düzeltiyor.
	//
	// SON AÇIK GİRİŞ seçiliyor: açılış, mal girişi, sayım farkı ya da
	// üretim girişi. Kapanmış satır ve çıkışlar atlanıyor; kapanmış bir
	// satırı düzeltmek onu diriltmek, çıkışı düzeltmek de "girdiğim
	// miktarı yanlış yazdım" demekle aynı şey değil.
	//
	// ÜSTÜNE YAZMIYOR, EKLİYOR: hedef miktarı doğrudan yazmak kalemin
	// öteki hareketlerini ikinci kez saydırıyordu (canlıda görülen "44"
	// hatası).
	//
	// Düzeltilecek giriş yoksa ya da sonuç sıfır/eksi çıkıyorsa hata
	// dönüyor: kullanıcı "yeni sayım gir"i seçmek zorunda.
	AdjustLastInbound(ctx context.Context, sellerID, itemID string,
		delta domain.Quantity) error
}

// OpeningState, bir kalemin açılış hareketinin durumu.
//
// TotalMovements ayrı taşınıyor çünkü karar ona bağlı: açılış tek başınaysa
// düzeltilebiliyor, üzerine gerçek hareket bindiyse kilitleniyor.
type OpeningState struct {
	// MovementID boşsa kalemin açılış hareketi hiç yok.
	MovementID string
	// TotalMovements, kalemin BÜTÜN hareketlerinin sayısı.
	TotalMovements int

	// Quantity ve UnitPrice, açılış hareketinin KENDİ değerleri.
	//
	// Kilitli açılışta gerekiyorlar: ekran bütün alanları geri gönderiyor
	// ve açılış da aralarında. Gelen değer açılışın mevcut değeriyle
	// aynıysa bu bir düzeltme değil, yalnız geri gönderim — reddedilmiyor.
	Quantity  domain.Quantity
	UnitPrice *domain.Money
}

// ProductionWrite, fişle birlikte yazılacak bir üretim kaydı.
//
// Kayıt ve hareketleri birlikte taşınıyor: ikisi aynı işlemde yazılmak
// zorunda ve hareketlerin kimlikleri application katmanında üretiliyor.
type ProductionWrite struct {
	Record    *domain.ProductionRecord
	Movements []domain.StockMovement
}

// ProductionRepository, üretim kaydı deposu sözleşmesi.
//
// YAZMA YOK ve bilerek yok: üretim kaydı kendi ekranından açılmıyor, mal
// girişi fişinin içinden doğuyor. Yazma MovementRepository.CreateDocument
// ile fişle aynı işlemde yapılıyor.
type ProductionRepository interface {
	// FindByID, kaydı dondurulmuş kopyasıyla birlikte arar ve kaydı doğuran
	// fişin ters fişle kapatılmış olup olmadığını söyler.
	//
	// İptal durumu kaydın kendi alanı DEĞİL: kayıt ters kayıtla kapatılmıyor,
	// doğduğu fiş kapatılınca hareketleri birlikte geri alınıyor. O yüzden
	// ayrı bir dönüş değeri — kayda yazılmış olsa yalan bir alan olurdu.
	FindByID(ctx context.Context, sellerID, recordID string) (*domain.ProductionRecord, bool, error)

	// List, süzülmüş kayıt listesini ve toplam sayıyı verir.
	List(ctx context.Context, sellerID, itemID string, limit, offset int) ([]ProductionSummary, int, error)
	// RepresentativeUse, bir kalemin BAŞKA kalemlerin üretiminde temsilen
	// ne kadar tüketildiğini verir.
	//
	// Bu miktarlar kalemin stoğundan DÜŞMEDİ; dondurulmuş reçete
	// kopyalarından okunuyor. Kullanıcı "ürettiklerim hesaba katılırsa
	// elimde ne kalır" sorusunu buradan okuyor.
	RepresentativeUse(ctx context.Context, sellerID, itemID string) ([]RepresentativeUseRow, domain.Quantity, error)

	// ProductionReport, süzülmüş üretim raporunu ve süzgece uyan TOPLAMI
	// döndürür.
	//
	// Yürüyen stok satırın içinde geliyor: "bu üretimden sonra elimde kaç
	// tane kaldı" sorusu ancak defterin tamamı toplanarak cevaplanıyor ve
	// o hesabı ekran yapamaz.
	ProductionReport(ctx context.Context, f ReportFilter) (
		[]ProductionReportRow, int, ReportTotals, error)

	// UpdateProductionCost, bir üretim kaydının birim maliyetini ve notunu
	// düzeltir.
	//
	// MİKTAR BURADAN DEĞİŞMİYOR: miktar defterdeki hareketin konusu ve
	// düzeltmesi ters kayıtla yapılıyor. Maliyet ise yalnız para — hiçbir
	// bakiyeye dokunmuyor, serbestçe düzeltilebiliyor.
	UpdateProductionCost(ctx context.Context, sellerID, recordID string,
		unitCost *domain.Money, note string) error

	// FrozenInOthers, kalemin BAŞKA kalemlerin geçmiş üretim kayıtlarında
	// bileşen olarak donmuş olup olmadığını söyler ve o kalemlerin
	// ADLARINI verir.
	//
	// Silme engeli için var: dondurulmuş kopya geçmişte olmuş bir işin
	// kaydı ve kalem silinirse o kayıt okunamaz hâle geliyor. Kalemin
	// KENDİ üretim kayıtları sayılmıyor — onlar kalemle birlikte gidiyor.
	FrozenInOthers(ctx context.Context, sellerID, itemID string) ([]string, error)
}

// UnitRepository, birim deposu sözleşmesi.
type UnitRepository interface {
	Create(ctx context.Context, u *domain.UnitOfMeasure) error
	// FindByName, aynı adlı birim olup olmadığını söyler; yoksa nil, nil.
	// Büyük küçük harf fark değil: aynı satıcıda iki kere "kg" olmaz.
	FindByName(ctx context.Context, sellerID, name string) (*domain.UnitOfMeasure, error)
	// Rename, birimin YAZIMINI düzeltir. Kimlik değişmiyor, dolayısıyla o
	// birimi kullanan kalemler etkilenmiyor.
	Rename(ctx context.Context, sellerID, unitID, name string) error
	List(ctx context.Context, sellerID string) ([]*domain.UnitOfMeasure, error)
	// Names, verilen birimlerin adlarını döndürür. Üretim kaydı dondurulmuş
	// kopyaya birim ADINI yazıyor, kimliğini değil.
	Names(ctx context.Context, sellerID string, unitIDs []string) (map[string]string, error)
}

// ItemFieldRefresh, bir stok girişinin KALEMİN ÜSTÜNE yazdığı alanlar.
//
// Kalemde duran değer SON KULLANILAN değerdir: yeni bir stok girişi
// yapılırken alanlar boş gelmesin diye duruyor. Geçmişi bu değer anlatmıyor;
// geçmişi hareketler anlatıyor — her hareket girildiği günün değerlerini
// kendi üstünde donduruyor.
//
// Kritik stok, kalem özellikleri, kalem reçetesi ve ana kalem cinsinden
// toplam miktar formülü BURADA YOK ve bilerek yok: onlar kalemin tanımı,
// bir teslimatın bilgisi değil.
type ItemFieldRefresh struct {
	ItemID string

	// Boş geçilen alan kalemde DOKUNULMADAN kalıyor: stok çıkışı ekranı
	// tedarikçi ve maliyet sormuyor, o yüzden kalemin tedarikçisini de
	// değiştirmiyor.
	SupplierID      string
	BrandID         string
	SupplierBarcode string
	PurchaseURL     string
	VATRate         *domain.Quantity
}

// BrandRepository, marka deposu sözleşmesi.
type BrandRepository interface {
	Create(ctx context.Context, sellerID, id, name string) error
	FindByName(ctx context.Context, sellerID, name string) (string, error)
	// FindNameByID, markanın ADINI verir.
	//
	// Hareket marka kimliğini değil marka ADINI donduruyor: marka kaydı
	// sonradan yeniden adlandırılırsa geçmiş hareket eski adı göstermeye
	// devam etmek zorunda. Bulunamazsa boş dize, nil döner.
	FindNameByID(ctx context.Context, sellerID, brandID string) (string, error)
	List(ctx context.Context, sellerID string) ([]NamedRecord, error)
}

// ── Gateway sözleşmesi ────────────────────────────────────────────────────

// SupplierDirectory, tedarikçi listesini İş ortakları modülünden alır.
//
// Katalog kendi tedarikçi tablosunu AÇMIYOR: context map tedarikçiyi İş
// ortakları'na veriyor. Katalog kendi kaydını açarsa aynı firma iki yerde
// iki ayrı kayıt olur ve her hareket satırı yanlış olana işaret eder; geri
// almak her hareket satırına dokunmak demek.
//
// Erişim gateway ile, başka şemaya SELECT ile değil (ADR-0012, ADR-0016).
//
// SATICI KİMLİĞİ YOK ve bilerek yok: partners.business_partners tablosunda
// seller_id kolonu yok, iş ortağı kaydı firma çapında. Tedarikçiden mal
// firma alıyor; hangi satıcı hesabının o malı sattığı ayrı bir soru.
// Kalemin ve fişin kendisi satıcıya ait (ADR-0036), tedarikçi tanımı değil.
type SupplierDirectory interface {
	List(ctx context.Context) ([]NamedRecord, error)
	// Create, yalnız ad ile tedarikçi açar. Diğer bilgiler kendi yönetim
	// ekranından tamamlanıyor; amaç ekran değiştirmeden fiş girebilmek.
	Create(ctx context.Context, name string) (NamedRecord, error)
	// Names, verilen tedarikçilerin adlarını döndürür.
	Names(ctx context.Context, supplierIDs []string) (map[string]string, error)
}

// SellerDirectory, satıcı hesaplarının listesini İş ortakları modülünden
// alır.
//
// Katalog'un KENDİ satıcı ucu var çünkü sipariş modülünün ucu iki sebepten
// bu işi göremiyor: o uç `panel.siparisler` izninin arkasında ve yalnız
// doğrulanmış pazaryeri bağlantısı olan satıcıları veriyor. Pazaryerine hiç
// bağlanmamış bir satıcının da kalemi olur.
//
// SATICI KİMLİĞİ PARAMETRESİ YOK: bu sorgunun kendisi "hangi satıcılar var"
// sorusu ve iş ortağı kaydı firma çapında.
type SellerDirectory interface {
	List(ctx context.Context) ([]NamedRecord, error)
}

// ── Kimlik üretici ────────────────────────────────────────────────────────

// IDGenerator, yeni kayıt kimliği üretir. Handler'lar uuid kütüphanesini
// doğrudan çağırmıyor; application katmanı üçüncü parti görmüyor.
type IDGenerator interface {
	NewID() string
}

// ReportTotals, bir raporun süzgece uyan BÜTÜN satırlarının toplamı.
//
// Sayfanın değil, süzgecin toplamı: kullanıcı "bu ay ne kadar ürettik"
// sorusunu sayfa çevirmeden okuyor.
type ReportTotals struct {
	Quantity domain.Quantity
	Cost     domain.Money
}

// ── Ürün ve ürün kategorisi (ADR-0043) ────────────────────────────────────

// ProductCategoryRepository, ürün kategorisi deposu sözleşmesi.
//
// ANA KALEM DEPOSUNDAN AYRI: ana kalem depodaki kalemleri gruplar ve stok
// toplamı taşır, ürün kategorisi sattığımız ürünleri sınıflar ve stok
// taşımaz.
type ProductCategoryRepository interface {
	Create(ctx context.Context, c *domain.ProductCategory) error
	Update(ctx context.Context, c *domain.ProductCategory) error

	// FindByID, kategoriyi satıcı kimliğiyle arar.
	FindByID(ctx context.Context, sellerID, categoryID string) (*domain.ProductCategory, error)

	// List, satıcının bütün kategorilerini ürün sayılarıyla verir.
	//
	// AĞAÇ DÜZ LİSTE OLARAK dönüyor: ağacı kuran taraf uygulama katmanı.
	// Depo özyinelemeli sorgu açmıyor — kategori sayısı küçük ve ağacı
	// bellekte kurmak tek sorguyla bitiyor.
	List(ctx context.Context, sellerID string) ([]ProductCategoryRow, error)

	// Descendants, kategorinin ALT AĞACINDAKİ bütün kategori kimliklerini
	// verir (kendisi dahil).
	//
	// Döngü denetimi için: bir kategori kendi alt ağacındaki bir
	// kategorinin altına taşınamıyor.
	Descendants(ctx context.Context, sellerID, categoryID string) ([]string, error)

	// Delete, kategoriyi siler ve KAÇ ÜRÜNÜN kategorisiz kaldığını
	// söyler. Ürünler ve alt kategoriler silinmiyor.
	Delete(ctx context.Context, sellerID, categoryID string) (int, error)
}

// ProductCategoryRow, kategori listesinde bir satır.
type ProductCategoryRow struct {
	ID       string
	Name     string
	ParentID string
	// ProductCount, DOĞRUDAN bu kategorideki ürün sayısı; alt
	// kategorilerdekiler sayılmıyor.
	ProductCount int
}

// ProductRepository, ürün deposu sözleşmesi.
type ProductRepository interface {
	// Create, ürünü ve kalem bağlarını TEK İŞLEMDE yazar. Bir bağ
	// yazılamazsa hiçbiri yazılmıyor.
	Create(ctx context.Context, p *domain.Product) error
	Update(ctx context.Context, p *domain.Product) error

	FindByID(ctx context.Context, sellerID, productID string) (*domain.Product, error)

	// List, süzülmüş ürün listesini ve toplam sayıyı verir.
	//
	// BAKİYE BURADA YOK: ürünün stoğu bağlı kalemlerin defterinden
	// okunuyor ve o hesap uygulama katmanında yapılıyor.
	List(ctx context.Context, f ProductFilter) ([]ProductRow, int, error)

	Delete(ctx context.Context, sellerID, productID string) error

	// BoundProductNames, bir KALEME bağlı ürünlerin adlarını verir.
	//
	// Kalem silme engelinin dördüncüsü için: ürüne bağlı kalem
	// silinemiyor ve hangi ürüne bağlı olduğu kullanıcıya yazılıyor.
	BoundProductNames(ctx context.Context, sellerID, itemID string) ([]string, error)

	// RecordUploadedImage, yükleme ucunun ürettiği görseli satıcıyla
	// birlikte kaydeder.
	RecordUploadedImage(ctx context.Context, img UploadedImage) error

	// FindUploadedImage, satıcının yüklediği görseli kimliğiyle arar.
	// Başka satıcının görseli "bulunamadı" dönüyor.
	FindUploadedImage(ctx context.Context, sellerID, imageID string) (
		*UploadedImage, error)

	// SetImagePublicURL, ürün görselinin herkese açık adresini ve silme
	// anahtarını yeniler. Gönderim öncesi ölü adres yeniden
	// yüklendiğinde çağrılıyor.
	SetImagePublicURL(ctx context.Context, sellerID, productImageID,
		url, deleteToken string) error

	// PublicURLInUse, adresin satıcının herhangi bir ürün görselinde
	// hâlâ kullanılıp kullanılmadığını söyler. Kopyalanmış üründe iki
	// ürün aynı adresi paylaşabiliyor; biri silinince diğerinin görseli
	// host'tan silinmemeli.
	PublicURLInUse(ctx context.Context, sellerID, url string) (bool, error)

	// CountBySourceCategory, verilen uç kategorilere bağlı ürün
	// sayılarını verir.
	//
	// Değişiklik şeridi bunu kullanıyor: "şu kategori silindi" tek
	// başına bilgi, "senin 3 ürünün oradaydı" eyleme çağrı.
	CountBySourceCategory(ctx context.Context, sellerID, marketplace string,
		externalIDs []string) (map[string]int, error)

	// VariantsByCodes, verilen barkod ya da satıcı kodlarının hangi
	// varyanta karşılık geldiğini verir (change 20 · 11.3).
	//
	// NEDEN VAR: pazaryerinden çekilen ilanın bizde karşılığı olup
	// olmadığı yalnız koddan anlaşılıyor. Listeleme kodu biliyor,
	// varyantı bilmiyor — varyant Katalog'un verisi ve iki context
	// birbirinin tablosunu okumuyor (ADR-0055 §2).
	//
	// TEK SORGUDA ÇOK KOD: bir mağazada on binlerce ilan olabiliyor;
	// kod başına sorgu açmak o kadar sorgu demek.
	//
	// BOŞ KOD SÜZÜLÜYOR: boş barkodla arama bütün barkodsuz
	// varyantları eşleştirirdi.
	VariantsByCodes(ctx context.Context, sellerID string,
		codes []string) ([]VariantCodeMatch, error)

	// SummariesByIDs, verilen ürünlerin BAŞLIĞINI, görselini ve
	// varyant sayısını verir (change 20 · "Satıcı / Pazaryeri
	// Ürünleri" ekranı).
	//
	// NEDEN AYRI METOT: ekran satır başına yalnız "bağlı ana ürün"
	// sütununu dolduruyor. `FindByID` çağrılsaydı ürün başına bir
	// sorgu açılır ve her biri varyantları, görselleri, kalem
	// bağlarını da okurdu — yüz satırlık bir sayfada yüz kat gereksiz
	// iş.
	//
	// TEK SORGUDA ÇOK ÜRÜN: kimlikler dizi olarak gidiyor.
	//
	// KAYIT SAHİPLİĞİ (ADR-0036): satıcı kimliği zorunlu.
	SummariesByIDs(ctx context.Context, sellerID string,
		productIDs []string) ([]ProductSummary, error)
}

// ProductSummary, bir ürünün listede gösterilen özeti.
type ProductSummary struct {
	ID    string
	Title string

	// ImageURL, İLK görselin GÖSTERİLEBİLİR adresi.
	//
	// HAZIR OLAN ADRES VERİLİYOR, YENİSİ ÜRETİLMİYOR: yapıştırılmış
	// görselde özgün adres, yüklenmiş görselde daha önce üretilmiş
	// herkese açık adres. İkisi de yoksa boş.
	//
	// NEDEN ÜRETİLMİYOR: herkese açık adres tek kullanımlık ve onu
	// üretmek gönderim akışının işi (change 19 · 9. karar). Liste
	// ekranındaki küçük resim için yüz ürüne yüz adres üretmek,
	// hiçbiri gönderime girmeyecekken boşuna iş olurdu. Adres
	// yoksa ekran görselsiz satır çiziyor.
	ImageURL string

	// VariantCount, ürünün kaç varyantı olduğu. Birden büyükse ekran
	// "varyantlı ürün" diye sayıyor.
	VariantCount int
}

// VariantCodeMatch, bir kodun bizdeki karşılığı.
//
// ÜRÜN KİMLİĞİ DE DÖNÜYOR: ilan satırı ürün atfını kendi taşıyor
// (ADR-0055 §2) ve bağlama komutu ikisini birden istiyor.
type VariantCodeMatch struct {
	ProductID   string
	VariantID   string
	Barcode     string
	MerchantSKU string
}

// ProductFilter, ürün listesi süzgeci.
type ProductFilter struct {
	SellerID string
	// Search satış başlığında ve barkodda arıyor.
	Search string
	// CategoryID boşsa bütün kategoriler. SİSTEM modunun kategorisi.
	CategoryID string

	// SourceCategory*, AKILLI modun kategorisi. İki alan ayrı duruyor
	// (ADR-0044 §8); ekran hangisi aktifse onunla süzüyor.
	SourceCategoryMarketplace string
	SourceCategoryExternalID  string

	Limit  int
	Offset int
}

// ProductRow, ürün listesinde bir satır — DEPODAN gelen hâli.
//
// Stok burada YOK: bağlı kalemlerin bakiyesi okunduktan sonra uygulama
// katmanı hesaplıyor.
type ProductRow struct {
	ID          string
	Title       string
	Description string
	SalePrice   *domain.Money
	VATRate     *domain.Money

	BrandID      string
	BrandName    string
	CategoryID   string
	CategoryName string

	// SourceCategory*, akıllı moddaki kategori kimliği. Adı ve yolu
	// kaynaktan okunuyor; depo yalnız kimliği taşıyor.
	SourceCategoryMarketplace string
	SourceCategoryExternalID  string

	// Barcode, SalePrice ve VATRate İLK VARYANTIN değerleri.
	//
	// Bu alanlar artık ürünün değil varyantın. Listede her varyantı ayrı
	// satır yapmak ürün listesini varyant listesine çevirirdi; ilk
	// varyant gösteriliyor ve kaç varyant olduğu VariantCount'ta.
	Barcode string

	// VariantCount, ürünün kaç varyantı olduğu. Birden büyükse ekran
	// "varyantlı ürün" diye işaretliyor.
	VariantCount int

	// ImageURL, VİTRİN GÖRSELİNİN adresi: position'ı en küçük olan
	// görsel. Listede görsellerin tamamı taşınmıyor; satır tek bir
	// küçük resim çiziyor.
	ImageURL string

	Items []domain.ProductItemLink
}

// ── Pazaryeri kategori ağacı (ADR-0044, ADR-0045) ─────────────────────────
//
// AYRI BİR SERVİS PORT'U YOK. Ağaç önce ayrı bir modülde duruyordu ve
// Katalog ona tek bir "kaynak" port'u üzerinden soruyordu; ADR-0045 ile
// kaynak Katalog'un içine alındı. Sınırı artık aşağıdaki DEPO port'ları
// çiziyor — ürün ve kalem deposu neyse bunlar da o.
//
// İleride ağaç gerçekten ayrı bir sunucuya çıkarsa bu port'ların HTTP
// konuşan bir karşılayıcısı yazılır; application katmanı değişmez.
//
// SATICI KİMLİĞİ YOK ve bu bilerek böyle. ADR-0036'nın kayıt sahipliği
// kuralı satıcıya ait kayıtlar için; pazaryerinin kategori ağacı kimsenin
// kaydı değil, herkesin okuduğu referans veri.

// SourceCategoryRepository, pazaryeri kategori ağacının deposu.
type SourceCategoryRepository interface {
	// ExistingExternalIDs, verilen kimliklerden ağaçta GERÇEKTEN var
	// olanları verir (ADR-0047 §4).
	//
	// Kırık eşleşme tespiti buna dayanıyor: eşleşmenin hedef kimliği
	// hedef ağaçta aranıyor. Hepsini tek sorguda soruyor; satır başına
	// sorgu açmak elli satırlık bir seviyede yüz sorgu ederdi.
	ExistingExternalIDs(ctx context.Context, marketplace string,
		externalIDs []string) (map[string]bool, error)

	// MarketplacesWithTree, ağacı GERÇEKTEN çekilmiş pazaryerlerini
	// verir (ADR-0047 §3).
	//
	// Kırık eşleşme tespiti yalnız bunlar için yapılıyor: ağacı
	// çekilmemiş bir pazaryerinde her hedef "bulunamadı" çıkar ve ekran
	// bütün eşleşmeleri silinmiş gibi gösterirdi.
	MarketplacesWithTree(ctx context.Context) (map[string]bool, error)

	// Roots, ağacın en üst seviyesini döndürür.
	Roots(ctx context.Context, marketplace string) (
		[]domain.SourceCategory, error)

	// Children, bir kategorinin yalnız doğrudan çocuklarını döndürür.
	//
	// ALT AĞACIN TAMAMI DEĞİL: ekran bir seferde tek seviye gösteriyor ve
	// on binlerce satırlık ağaç tek istekte taşınmıyor (ADR-0044 §5).
	Children(ctx context.Context, marketplace, parentExternalID string) (
		[]domain.SourceCategory, error)

	// ChildCounts, verilen kategorilerin KAÇ doğrudan çocuğu olduğunu
	// söyler. Dönen haritada yalnız çocuğu olanlar var.
	//
	// TEK SORGU: ekranın "ALT KATEGORİLER" kolonu bunu yazıyor ve bir
	// seviyede otuz satır olabiliyor; satır başına bir Children çağırmak
	// otuz sorgu açardı.
	ChildCounts(ctx context.Context, marketplace string,
		externalIDs []string) (map[string]int, error)

	// Find, tek bir kategoriyi döndürür. Bulunamazsa ikinci dönüş false.
	Find(ctx context.Context, marketplace, externalID string) (
		domain.SourceCategory, bool, error)

	// Search, adı aranan metni içeren UÇ kategorileri döndürür.
	//
	// Yalnız uçlar aranıyor çünkü üst kategori zaten seçilemiyor; üstleri
	// de döndürmek kullanıcıya seçemeyeceği satırlar göstermek olurdu.
	Search(ctx context.Context, marketplace, text string, limit int) (
		[]domain.SourceCategory, error)

	// All, bir pazaryerinin ağacının tamamını döndürür.
	//
	// YALNIZ SENKRON KULLANIYOR: eski ağaçla yeni ağacı karşılaştırmak
	// için ikisinin de tamamı gerekiyor. Ekran bu metodu çağırmıyor.
	All(ctx context.Context, marketplace string) (
		[]domain.SourceCategory, error)

	// Replace, bir pazaryerinin ağacını yeni ağaçla değiştirir.
	//
	// Tek işlemde: ağaç yarım kalmış hâlde okunamaz.
	Replace(ctx context.Context, marketplace string,
		tree []domain.SourceCategory) error
}

// CategoryMappingRepository, uç kategori eşleşmelerinin deposu.
type CategoryMappingRepository interface {
	// For, bir uç kategorinin BÜTÜN eşleşme satırlarını döndürür.
	//
	// KOŞULLU SATIRLAR DA GELİYOR ve hangisinin kazandığına depo karar
	// vermiyor; kural domain'de (ADR-0046 §2). Depo öznitelik değerini alıp
	// filtreleseydi ekran "değer verilmedi" durumunda varsayılanı göstermek
	// için ikinci bir sorgu açmak zorunda kalırdı.
	For(ctx context.Context, marketplace, externalID string) (
		[]domain.CategoryMapping, error)

	// ForMany, birden fazla uç kategorinin satırlarını TEK sorguda verir.
	//
	// Dönen harita kaynak kategori kimliğinden o kategorinin satırlarına.
	// Satır başına sorgu açmak elli satırlık bir seviyede elli sorgu
	// ederdi; aynı kalıp ChildCounts ve CountBySourceCategory'de de var.
	ForMany(ctx context.Context, marketplace string, externalIDs []string) (
		map[string][]domain.CategoryMapping, error)

	// NotesFor, verilen uç kategorilerin uyarı metinlerini TEK sorguda
	// verir. Uyarısı olmayan kategori haritada hiç görünmüyor.
	NotesFor(ctx context.Context, marketplace string, externalIDs []string) (
		map[string]string, error)

	// Upsert, eşleşmeleri ve uyarıları yazar; var olanı günceller,
	// çoğaltmaz.
	//
	// İKİSİ TEK İŞLEMDE: bozuk bir satırda yüklemenin tamamı geri alınıyor,
	// yarım yükleme kalmıyor (ADR-0044 §7, ADR-0046 §6). Eşleşme yazılıp
	// uyarı yazılmazsa tablo kendi içinde çelişirdi.
	Upsert(ctx context.Context, mappings []domain.CategoryMapping,
		notes []domain.CategoryMappingNote) error

	// Count, yüklü eşleşme sayısını döndürür. Yükleme doğrulaması için.
	Count(ctx context.Context) (int, error)

	// NoteCount, yüklü uyarı sayısını döndürür.
	NoteCount(ctx context.Context) (int, error)
}

// CategoryChangeRepository, kategori değişiklik defterinin deposu.
type CategoryChangeRepository interface {
	// Append, değişiklikleri deftere ekler ve yazılan kayıt sayısını
	// döndürür.
	Append(ctx context.Context, changes []domain.CategoryChange) (
		int, error)

	// Since, verilen sıradan SONRAKİ değişiklikleri döndürür.
	Since(ctx context.Context, afterSequence int64, limit int) (
		[]domain.CategoryChange, error)

	// SinceTime, verilen andan SONRAKİ değişiklikleri döndürür.
	//
	// Hiç okumamış kurulum için: sıra bilgisi yokken defterin tamamı
	// dönmesin diye kurulum tarihi kullanılıyor.
	SinceTime(ctx context.Context, after time.Time, limit int) (
		[]domain.CategoryChange, error)

	// ForMarketplace, bir pazaryerinin SON değişikliklerini döndürür.
	//
	// "GÖRÜLDÜ" İŞARETİNE BAKMIYOR: bildirim ekranı o pazaryerinde ne
	// olduğunun tamamını gösteriyor, şerit ise yalnız görülmemişi.
	// İkisi ayrı soru (ADR-0047 §5).
	ForMarketplace(ctx context.Context, marketplace string, limit int) (
		[]domain.CategoryChange, error)
}

// MarketplaceCategoryClient, pazaryerinden kategori ağacını çeken istemci.
//
// Sipariş modülündeki pazaryeri karşılayıcısından AYRI: o satıcıya ait
// siparişleri çekiyor, kategori ağacı ise satıcıdan bağımsız kurulum geneli
// referans verisi (ADR-0044, ADR-0047 §2).
type MarketplaceCategoryClient interface {
	// Marketplace, istemcinin hangi pazaryerini konuştuğunu söyler.
	Marketplace() string

	// NeedsCredentials, ağacı çekmek için kimlik gerekip gerekmediğini
	// söyler.
	//
	// TRENDYOL HERKESE AÇIK, diğer üçü değil. Bunu istemcinin kendisi
	// söylüyor: senkron, kimlik çözmeye kalkmadan önce gerekip
	// gerekmediğini bilmek zorunda, yoksa bağlantısı olmayan bir
	// kurulumda Trendyol ağacı da çekilemezdi.
	NeedsCredentials() bool

	// FetchTree, ağacın tamamını çeker.
	//
	// creds, NeedsCredentials false ise boş geçilebilir.
	FetchTree(ctx context.Context, creds map[string]string) (
		[]domain.SourceCategory, error)
}

// CategorySyncRunRepository, pazaryeri çekim kayıtlarının deposu
// (ADR-0047 §7).
//
// TAKVİM KARARI BUNA DAYANIYOR: "haftası doldu mu" sorusu son deneme
// zamanına bakarak cevaplanıyor. Saklanmasaydı uygulama her açılışta
// bütün ağaçları yeniden çekerdi.
type CategorySyncRunRepository interface {
	// All, bütün pazaryerlerinin son kaydını verir.
	All(ctx context.Context) (map[string]domain.CategorySyncRun, error)

	// Record, bir denemenin sonucunu yazar. Başarısız deneme de yazılıyor.
	Record(ctx context.Context, run domain.CategorySyncRun) error
}

// MarketplaceCredentials, bir pazaryerine bağlı herhangi bir hesabın kimlik
// bilgilerini veren outbound port (ADR-0047 §2).
//
// HESAP MODÜLÜNE DOĞRUDAN BAĞLANILMIYOR: Katalog, bağlantıların nerede
// durduğunu bilmiyor. Port'un karşılayıcısı infrastructure/gateway
// altında ve ADR-0012'deki gateway kalıbını izliyor.
type MarketplaceCredentials interface {
	// For, pazaryerine bağlı doğrulanmış bir hesabın kimliğini verir.
	//
	// HİÇ BAĞLANTI YOKSA HATA DÖNÜYOR, boş harita değil: "bağlantı yok"
	// ile "kimlik boş geldi" ekranda ayrı görünmek zorunda
	// (ADR-0047 §3).
	For(ctx context.Context, marketplace string) (map[string]string, error)
}

// CategorySettingsRepository, kurulumun kategori kaynağı ayarının deposu.
//
// AYAR KURULUMUN KENDİ VERİSİ (ADR-0044 §1): her kurulum kendi kaynağını
// seçiyor ve seçim uygulama kapanıp açılınca duruyor.
type CategorySettingsRepository interface {
	// Mode, satıcının açık kategori kaynağını döner. Kayıt yoksa
	// varsayılan dönüyor.
	Mode(ctx context.Context, sellerID string) (domain.CategorySourceMode, error)

	// SetMode, açık kaynağı değiştirir.
	SetMode(ctx context.Context, sellerID string,
		mode domain.CategorySourceMode) error

	// SeenSequence, kurulumun değişiklik defterinde en son gördüğü sıra.
	SeenSequence(ctx context.Context, sellerID string) (int64, error)

	// MarkSeen, görülen sırayı ilerletir.
	//
	// GERİYE GİTMİYOR: daha küçük bir sıra yazılmak istenirse yok
	// sayılıyor. İki ekran aynı anda "okudum" derse eski olanı yeni
	// olanı geri almamalı.
	MarkSeen(ctx context.Context, sellerID string, sequence int64) error

	// CreatedAt, kurulumun ayar kaydının açılış anı.
	//
	// Hiç okumamış kurulum defteri bu andan sonrası için istiyor;
	// defterin tamamı dönseydi kurulumdan önceki değişiklikler de gelirdi.
	CreatedAt(ctx context.Context, sellerID string) (time.Time, error)
}

// MarketplaceDirectory, satıcının bağlı olduğu pazaryerlerini verir.
//
// Katalog bağlantı tablosuna bakmıyor; Hesap Bağlantıları modülünün dışa
// açık yüzünü çağırıyor (ADR-0012, ADR-0016).
type MarketplaceDirectory interface {
	// Connected, satıcının DOĞRULANMIŞ pazaryeri bağlantılarını verir.
	//
	// Doğrulanmamış bağlantı sayılmıyor: anahtarı yanlış bir hesabın
	// kategorisini göstermek kullanıcıya olmayan bir yol açardı.
	Connected(ctx context.Context, sellerID string) ([]string, error)
}

// ── Ürün ekleme ve kanala hazırlık (change 19) ────────────────────────────

// BrandResolution, marka çözümlemesinin sonucu.
//
// ÇÖZÜLEMEYEN MARKA SESSİZCE GEÇİLMİYOR: `Resolved` false dönüyor ve
// `Warning` gönderim öncesi ekranda görünüyor. Bir kanalda marka
// gönderilmeden ürün hiç açılmıyor; sessiz geçilseydi kullanıcı ürünün
// neden açılmadığını ancak kanal panelinde arardı.
// Kind alanının alabileceği değerler.
//
// PORT'TA DURUYOR, adaptörde değil: uygulama katmanı çözümlemenin ne tür
// bir değer olduğuna bakıp gövdeye nereye koyacağına karar veriyor.
// Adaptörde kalsaydı uygulama katmanı infrastructure'ı import etmek
// zorunda kalırdı — katman kuralı buna izin vermiyor (ADR-0005).

// ImageStore, görseli kanalın erişebileceği adrese çevirir.
//
// KANAL BİZDEN DOSYA KABUL ETMİYOR: adres istiyor ve o adrese kendisi
// gidip indiriyor.
//
// PORT AYRI DURUYOR: bugün ücretsiz host zinciri kullanılıyor; ölçek
// büyüyünce nesne depolama adaptörü yazılır ve geri kalan kod değişmez.
type ImageStore interface {
	PublicImageRemover

	// Save, yüklenen dosyayı YERELE yazar ve yolunu verir.
	//
	// ASIL KAYNAK YEREL: kanala verilen adres tek kullanımlık.
	Save(ctx context.Context, name string, content []byte) (
		path string, contentType string, err error)

	// Publish, yerel dosyayı herkese açık bir adrese yükler.
	//
	// Yüklemeden önce dosyadaki gömülü bilgiler (EXIF, konum, yazılım
	// adı) atılıyor; görselin kendisine dokunulmuyor.
	Publish(ctx context.Context, localPath string) (PublicImage, error)

	// Verify, adresin gerçekten görsel döndürüp döndürmediğini sınar.
	//
	// YALNIZ BİZİM YÜKLEDİĞİMİZ HOST'LARIN ADRESİ SINANIYOR: başka bir
	// adres istek atılmadan reddediliyor.
	Verify(ctx context.Context, url string) error

	// EnsurePublic, gönderim öncesi görselin ayakta bir adresi olduğunu
	// garanti eder.
	//
	// VAR OLAN ADRES AYAKTAYSA YENİDEN YÜKLENMİYOR; her gönderimde yeni
	// bir kopya üretmek dışarıda sınırsız kopya bırakırdı. Ölü ya da
	// boşsa yerelden yeniden yükleniyor ve changed true dönüyor; çağıran
	// yeni adresi kaydediyor.
	EnsurePublic(ctx context.Context, img domain.ProductImage) (
		fresh domain.ProductImage, changed bool, err error)

	// PathFor, görselin KİMLİĞİNDEN yerel yolunu çözer.
	//
	// NEDEN KİMLİK, YOL DEĞİL: sunucunun dosya yolu istemciye
	// sızmamalı. Yükleme ucu kimlik döndürüyor, ürün kaydedilirken o
	// kimlik geri geliyor ve yol burada çözülüyor.
	//
	// Yol İSTEMCİDEN ALINSAYDI kullanıcı istediği yolu yazabilirdi;
	// kimlik ise bizim ürettiğimiz dosya adı.
	PathFor(name string) (string, error)
}

// PublicImage, herkese açık bir adrese yüklenmiş görsel.
type PublicImage struct {
	URL string

	// DeleteToken, kopyayı host'tan silmeye yarayan anahtar. Süresi
	// kendiliğinden dolan host'larda boş. API cevabına KONMAZ.
	DeleteToken string
}

// PublicImageRemover, herkese açık kopyayı barındırma servisinden siler.
//
// EN İYİ ÇABA: görsel üründen çıkarıldığında ya da ürün silindiğinde
// çağrılıyor. Silme başarısız olursa kullanıcının işlemi bozulmuyor;
// silinemeyen kopyanın süresi host'ta kendiliğinden doluyor.
type PublicImageRemover interface {
	// RemovePublic, adresi host'tan siler. Anahtar boşsa ya da host
	// silmeyi desteklemiyorsa hiçbir şey yapmıyor.
	RemovePublic(ctx context.Context, url, deleteToken string) error
}

// UploadedImage, yükleme ucunun kaydettiği görsel.
//
// NEDEN AYRI KAYIT: görsel ürüne bağlanmadan ÖNCE yükleniyor. Kimin
// yüklediği (satıcı) ve sunucunun ürettiği herkese açık adres burada
// duruyor. Ürün kaydedilirken istemcinin gönderdiği kimlik bu kayıtla
// eşleştiriliyor: başka satıcının görseli bağlanamıyor ve istemcinin
// yazdığı adres kullanılmıyor (ADR-0036).
type UploadedImage struct {
	ImageID           string
	SellerID          string
	PublicURL         string
	PublicDeleteToken string
	ContentType       string
	ByteSize          int64
}

// ── Ürün gönderimi (change 20) ────────────────────────────────────────────

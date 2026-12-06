# order/marketplace-order-sync Specification

## Purpose

Pazaryerlerindeki siparişlerin sisteme alınması ve güncel tutulması. Sipariş
kaydı pazaryerinde doğar; biz onu okur, kendi kaydımıza çevirir ve pazaryeri
değiştikçe takip ederiz.

## Requirements

### Requirement: Pazaryeri siparişleri düzenli aralıkla çekilir
Sistem, bağlantısı kurulmuş her satıcı–pazaryeri çifti için siparişleri
kullanıcı istemeden, düzenli aralıklarla çeker ZORUNLUDUR (SHALL). Kullanıcı
panelde beklerken listenin kendiliğinden güncellenmesi beklenir.

#### Scenario: Yeni sipariş kendiliğinden görünür
- **WHEN** bir pazaryerinde yeni bir sipariş oluşur
- **THEN** sistem onu bir sonraki çekme turunda alır
- **AND** sipariş panelde kullanıcı bir şey yapmadan görünür

#### Scenario: Pazaryerindeki değişiklik yansır
- **WHEN** satıcı pazaryerinin kendi panelinden bir siparişin durumunu
  değiştirir
- **THEN** sistem değişikliği bir sonraki turda görür
- **AND** siparişi ilgili sekmeye taşır

#### Scenario: Kargoya verilen sipariş sekme değiştirir
- **WHEN** kargo görevlisi paketi okutur ve pazaryeri siparişi kargoda olarak
  bildirir
- **THEN** sistem siparişi kargoda sekmesine taşır

#### Scenario: Yeni bağlantı kurulduğunda çekim başlar
- **WHEN** bir satıcı için yeni bir pazaryeri bağlantısı doğrulanır
- **THEN** sistem o çifti yeniden başlatma gerekmeden çekim hedeflerine ekler

### Requirement: Sipariş paket düzeyinde saklanır
Sistem siparişi, kargoya verilecek fiziksel birim olan **paket** düzeyinde
saklar ZORUNLUDUR (SHALL). Bir siparişin birden fazla paketi olabilir ve her
paketin kendi kargo kodu, kendi durumu ve kendi süreci vardır.

#### Scenario: Tek paketli sipariş
- **WHEN** pazaryerinden tek paketli bir sipariş çekilir
- **THEN** sistem bir sipariş kaydı ve ona bağlı bir paket kaydı oluşturur
- **AND** paketin kalemleri paket altında saklanır

#### Scenario: Birden fazla paketi olan sipariş
- **WHEN** pazaryerinde aynı sipariş numarası altında birden fazla paket varsa
- **THEN** sistem her paketi ayrı bir kayıt olarak saklar
- **AND** hepsi aynı sipariş numarasına bağlı kalır

#### Scenario: Paketler birbirinden bağımsız ilerler
- **WHEN** aynı siparişin bir paketi kargoya verilir, diğeri hazırlanmamıştır
- **THEN** sistem yalnız kargoya verileni kargoda durumuna taşır
- **AND** diğer paket bulunduğu durumda kalır

### Requirement: Sipariş kaydı kanalını taşır
Her sipariş, hangi kanaldan geldiğini kaydında taşır ZORUNLUDUR (SHALL).
Pazaryeri, web sitesi, toptan ve perakende siparişleri aynı kayıt yapısını
paylaşır; kanal aralarındaki tek ayrımdır.

#### Scenario: Pazaryeri siparişi kanalıyla saklanır
- **WHEN** bir pazaryerinden sipariş çekilir
- **THEN** sistem kaydı pazaryeri kanalı ile işaretler

#### Scenario: Sipariş paneli yalnız kendi kanalını gösterir
- **WHEN** kullanıcı sipariş panelini açar
- **THEN** sistem yalnız pazaryeri kanalındaki siparişleri listeler
- **AND** diğer kanalların siparişleri bu listede görünmez

### Requirement: Pazaryeri durumu kendi durumumuza eşlenir
Sistem, pazaryerinin kendi durum adını bizim durum adımıza çevirir ZORUNLUDUR
(SHALL). Henüz kargoya verilmemiş bütün siparişler bizde **Yeni** olarak
başlar; pazaryeri onları kendiliğinden hazırlamış olsa bile.

#### Scenario: Henüz hazırlanmamış sipariş
- **WHEN** pazaryerinde yeni oluşmuş bir sipariş çekilir
- **THEN** sistem onu Yeni durumuna koyar

#### Scenario: Pazaryerinin kendiliğinden hazırladığı sipariş
- **WHEN** pazaryeri siparişi kendiliğinden hazırlanmış olarak bildirir
- **THEN** sistem onu yine de Yeni durumuna koyar
- **AND** kullanıcı hazırlığı kendisi onaylayana kadar orada kalır

#### Scenario: Kargoya verilmiş sipariş ilk kez çekilir
- **WHEN** pazaryerinde zaten kargoya verilmiş bir sipariş ilk kez çekilir
- **THEN** sistem onu doğrudan kargoda durumuna koyar
- **AND** Yeni durumundan geçirmez

#### Scenario: Kapanan sipariş
- **WHEN** pazaryeri siparişi teslim edildi, iptal edildi ya da iade edildi
  olarak bildirir
- **THEN** sistem onu karşılık gelen duruma taşır

### Requirement: Pazaryerinin kendi durumu da saklanır ve gösterilir
Sistem, pazaryerinin kullandığı durum adını kendi durumumuzun yanında saklar ve
kullanıcıya gösterir ZORUNLUDUR (SHALL). İki durum yan yana yaşar; biri
diğerinin yerine geçmez. Aynı ham durum adı iki ayrı uçta zıt anlama
geliyorsa, saklanan ad o ucun ifade ettiği anlamı taşır ZORUNLUDUR (SHALL).

#### Scenario: İki durum birlikte görünür
- **WHEN** kullanıcı bir siparişi listede görür
- **THEN** sistem bizim durumumuzu sekmede, pazaryerinin durumunu satırda
  gösterir

#### Scenario: Aynı sekmede farklı pazaryeri durumları
- **WHEN** iki farklı pazaryerinden gelen siparişler aynı sekmede listelenir
- **THEN** her satır kendi pazaryerinin durum adını gösterir
- **AND** adlar birbirine çevrilmez

#### Scenario: Tanımadığımız durum
- **WHEN** pazaryeri daha önce görmediğimiz bir durum adı gönderir
- **THEN** sistem adı olduğu gibi saklar ve gösterir
- **AND** bilgi kaybetmez

#### Scenario: Aynı ham ad iki uçta zıt anlamda
- **WHEN** bir pazaryeri aynı durum adını iki ayrı uçta zıt anlamda kullanır
- **THEN** sistem o ucun ifade ettiği anlamı saklar
- **AND** ham adı olduğu gibi yazıp anlamı kaybetmez

#### Scenario: Yanıt durum alanı taşımaz
- **WHEN** bir uç yalnız kayıtları döndürüp durum bildirmez
- **THEN** sistem o ucun ima ettiği durum adını saklar

### Requirement: Takip edilmeye devam edilecek siparişi pazaryeri belirler
Her pazaryeri, kendi durum adlarından hangilerinin hâlâ değişebileceğini
kendisi bildirir ZORUNLUDUR (SHALL). Durumu değişebilen sipariş takip edilmeye
devam eder; kapanmış sipariş bir kez alınır.

#### Scenario: Aynı ad iki pazaryerinde farklı anlam taşır
- **WHEN** iki pazaryeri paket bozulduğunda benzer bir durum adı kullanır
- **AND** birinde sipariş ölmüş, diğerinde yeniden hazırlanmayı bekliyordur
- **THEN** sistem her birini kendi pazaryerinin bildirdiğine göre sınıflar

#### Scenario: Yeniden canlanan sipariş
- **WHEN** kapanmış sayılmayan bir sipariş pazaryerinde yeniden işleme açılır
- **THEN** sistem onu takip etmeye devam eder
- **AND** sipariş panelde donup kalmaz

### Requirement: Zaman bilgisi tek bir zaman diliminde saklanır
Sistem, pazaryerinden gelen bütün zaman bilgilerini tek ve ortak bir zaman
dilimine çevirerek saklar ZORUNLUDUR (SHALL). Kullanıcıya gösterim yerel saate
göre yapılır.

#### Scenario: Farklı biçimlerde gelen zaman
- **WHEN** pazaryerleri sipariş zamanını farklı biçimlerde gönderir
- **THEN** sistem hepsini ortak zaman dilimine çevirerek saklar

#### Scenario: Kalan süre doğru hesaplanır
- **WHEN** kullanıcı listede kalan süreyi görür
- **THEN** gösterilen süre pazaryerinin tanıdığı termin ile tutarlıdır
- **AND** saat farkından kaynaklanan sapma göstermez

#### Scenario: Süresi dolmuş sipariş
- **WHEN** bir siparişin termini geçmiştir
- **THEN** sistem bunu kullanıcıya ayırt edilebilir biçimde gösterir

### Requirement: Çekme satıcı kimliğiyle sınırlıdır
Sistem her çekme işlemini, o pazaryeri bağlantısının ait olduğu satıcı adına
yapar ZORUNLUDUR (SHALL). Bir satıcının siparişi başka bir satıcının kaydına
yazılamaz.

#### Scenario: Birden fazla satıcı aynı pazaryerinde
- **WHEN** iki ayrı satıcının aynı pazaryerinde bağlantısı vardır
- **THEN** sistem her birinin siparişlerini kendi kimlik bilgisiyle çeker
- **AND** siparişleri ilgili satıcıya bağlar

#### Scenario: Satıcı seçimi listeyi sınırlar
- **WHEN** kullanıcı bir satıcı seçer
- **THEN** sistem yalnız o satıcıya ait siparişleri gösterir

### Requirement: Pazaryerine ulaşılamadığında tur atlanır
Pazaryerine ulaşılamazsa sistem o turu atlar ve bir sonraki turda devam eder
ZORUNLUDUR (SHALL). Bir pazaryerindeki arıza diğerlerinin çekimini durdurmaz.

#### Scenario: Bir pazaryeri yanıt vermiyor
- **WHEN** bir pazaryerine yapılan istek başarısız olur
- **THEN** sistem diğer pazaryerlerinin siparişlerini çekmeye devam eder
- **AND** o pazaryerini bir sonraki turda yeniden dener

#### Scenario: Art arda başarısızlık
- **WHEN** bir pazaryerine yapılan istekler art arda başarısız olur
- **THEN** sistem bir süre o pazaryerine istek atmayı bırakır
- **AND** süre dolunca yeniden dener

#### Scenario: Yarıda kalan çekim
- **WHEN** çok sayıda sipariş çekilirken işlem yarıda kalır
- **THEN** sistem bir sonraki turda kaldığı yerden devam eder
- **AND** okunmamış sipariş atlanmaz

### Requirement: Aynı sipariş tekrar çekildiğinde çoğalmaz
Sistem, daha önce aldığı bir siparişi yeniden çektiğinde yeni bir kayıt
oluşturmaz ZORUNLUDUR (SHALL). Var olan kaydı günceller.

#### Scenario: Değişmemiş sipariş yeniden çekilir
- **WHEN** aynı sipariş ikinci kez çekilir ve hiçbir şeyi değişmemiştir
- **THEN** sistem listede ikinci bir satır göstermez

#### Scenario: Değişmiş sipariş yeniden çekilir
- **WHEN** aynı siparişin pazaryerindeki durumu değişmiştir
- **THEN** sistem var olan kaydı günceller
- **AND** kullanıcının kendi durumunu gereksiz yere bozmaz

### Requirement: Çekme turu açık siparişlerin tamamını kapsar
Çekme turu, bir satıcının o pazaryerindeki açık siparişlerinin TAMAMINI
getirir ZORUNLUDUR (SHALL). Pazaryeri siparişleri aşamalara göre ayrı uçlara
bölüyorsa hepsi çağrılır; sayfalama pazaryeri "devamı yok" diyene kadar
sürer; tarih penceresi en eski açık siparişi kapsar.

#### Scenario: Aşama başına ayrı uç
- **WHEN** pazaryeri kargoya verilmiş paketleri ayrı bir uçtan sunuyorsa
- **THEN** sistem o ucu da çağırır
- **AND** paket kargoda sekmesinde görünür

#### Scenario: Sayfa boyutundan çok sipariş
- **WHEN** açık sipariş sayısı bir sayfaya sığmıyorsa
- **THEN** sistem bütün sayfaları gezer
- **AND** hiçbir sipariş atlanmaz

#### Scenario: Pazaryerinin pencere sınırı
- **WHEN** pazaryeri bir istekte sınırlı uzunlukta tarih aralığı kabul ediyorsa
- **THEN** sistem aralığı o sınırın altındaki dilimlere böler
- **AND** en eski açık siparişe kadar geriye gider

#### Scenario: Tavana çarpma sessiz geçilmez
- **WHEN** sayfalama sonsuz döngü korumasının tavanına çarpar
- **THEN** sistem turu hata ile bitirir

#### Scenario: Pazaryerine özgü sipariş türü
- **WHEN** bir sipariş teslimat noktası, mikro ihracat ya da pazaryeri
  aracılığıyla yurt dışı satışı kapsamındadır
- **THEN** sistem onu çeker
- **AND** pazaryerinin verdiği tür işaretini kayıtta tutar

### Requirement: Kapalı kalan sunucu kaldığı yerden devam eder
Sistem, kapalı kaldığı süre ne kadar uzun olursa olsun, açıldığında o süre
içinde pazaryerlerinde olan değişiklikleri yakalar ZORUNLUDUR (SHALL).
Kapsanacak aralık takvimden değil, en son nereye kadar geldiğimizden ve
elimizdeki en eski açık siparişten türer.

#### Scenario: İki hafta kapalı kalan sunucu
- **WHEN** sunucu iki hafta kapalı kaldıktan sonra açılır
- **THEN** sistem o iki haftada değişen siparişleri çeker
- **AND** her siparişin durumu pazaryerindeki durumuyla aynı olur

#### Scenario: Kapalıyken kargoya verilen sipariş
- **WHEN** sunucu kapalıyken bir paket kargoya verilmiş ve teslim edilmiştir
- **THEN** sistem açılışta paketi teslim durumunda gösterir

#### Scenario: Uzun süredir bekleyen açık sipariş
- **WHEN** elimizde pazaryerinin varsayılan penceresinden daha eski bir açık
  sipariş vardır
- **THEN** kapsanacak aralık o siparişin tarihine kadar geriye uzanır

#### Scenario: Uzun aralık dilimlere bölünür
- **WHEN** kapsanacak aralık pazaryerinin tek istekte kabul ettiğinden uzundur
- **THEN** sistem aralığı pazaryerinin sınırına uyan dilimlere böler
- **AND** dilimleri sırayla gezer

#### Scenario: Yarıda kalan telafi kaybolmaz
- **WHEN** telafi turu bütün dilimleri bitiremeden durur
- **THEN** sistem yalnız tamamlanan dilimlere kadar ilerlediğini kaydeder
- **AND** sonraki tur kalan dilimden devam eder

#### Scenario: İlk bağlantıda geçmiş çekilir
- **WHEN** bir satıcı için bir pazaryeri bağlantısı ilk kez doğrulanır
- **THEN** sistem o pazaryerinin izin verdiği geçmişi çeker

### Requirement: Verilmeyen tarih parametresi pencerenin kalktığı anlamına gelmez
Çekme turu, bir tarih parametresini göndermemeyi "pazaryeri tarih penceresi
uygulamıyor" diye yorumlayamaz ZORUNLUDUR (SHALL). Kapsanan aralık,
parametrenin yokluğundan değil açıkça gönderilen değerden türer.

#### Scenario: Tarih parametresi verilmeyen uç
- **WHEN** bir açık sipariş ucu tarih parametresi olmadan da yanıt veriyorsa
- **THEN** sistem o parametreyi yine de gönderir
- **AND** gönderdiği değer en eski açık siparişi kapsar

#### Scenario: Sayfalama pencereyi genişletmez
- **WHEN** bir uç hem tarih penceresi hem sayfalama parametresi kabul ediyorsa
- **THEN** sistem sayfalamanın yalnız pencerenin içinde gezdiğini varsayar
- **AND** pencereyi sayfalamaya bırakmaz

#### Scenario: Pencere kuralı ölçümle doğrulanır
- **WHEN** bir tarih parametresinin kaldırılması önerilir
- **THEN** karar verilmeden önce parametreli ve parametresiz iki istek
  karşılaştırılır
- **AND** dönen kayıt sayıları aynı değilse parametre kaldırılmaz

### Requirement: Çekme turu kapsadığı en eski tarihi bildirir
Çekme turu, getirdiği kayıtların yanında kapsadığı en eski tarihi de bildirir
ZORUNLUDUR (SHALL). Turun sonucuna bakan kararlar bu tarihi kullanır.

#### Scenario: Tur tamamlanır
- **WHEN** bir çekme turu eksiksiz tamamlanır
- **THEN** sonucu kapsadığı en eski tarihi taşır

#### Scenario: Tur hatayla biter
- **WHEN** bir çekme turu hatayla biter
- **THEN** sonucu kapsanan tarih bildirmez
- **AND** o tarihe dayanan hiçbir karar çalıştırılmaz

# catalog/item-ledger Specification

## Purpose

Dükkana giren her şeyin tek bir kayıt tipiyle tutulması. Satılan mal, üretime
giren malzeme, kargo poşeti ve makine bıçağı aynı tipte kayıttır; aralarındaki
ayrım kaydın tipinden değil, türünden ve reçetesinden doğar.

## Requirements

### Requirement: Kalem dört zorunlu alanla açılır

Bir kalem kaydı ad, stok kodu, birim ve tür olmadan var olamaz ZORUNLUDUR
(SHALL). Ana kalem ekranında bunlardan yalnız ikisi sorulur: ad ve tür. Stok
kodu verilmezse satıcı içinde tekil olacak şekilde otomatik üretilir. Birim
verilmezse satıcının varsayılan birimi kullanılır; asıl kalemin birimi içerik
satırında sorulmaya devam eder.

#### Scenario: Dört alan verilir

- **WHEN** istek ad, stok kodu, birim ve tür taşıyor
- **THEN** kalem kaydı oluşur
- **AND** kalem listesinde görünür

#### Scenario: Stok kodu verilmeden kaydedilir

- **WHEN** kullanıcı ana kalem ekranında yalnız ad ve tür girip kaydeder
- **THEN** kalem kaydı oluşur
- **AND** stok kodu otomatik üretilmiş olarak kalemde durur
- **AND** üretilen kod o satıcıda başka bir kalemde kullanılmıyordur

#### Scenario: Birim verilmeden kaydedilir

- **WHEN** istek birim taşımıyor
- **THEN** kalem satıcının varsayılan birimiyle oluşur
- **AND** düzeltmede o birim korunur

#### Scenario: Zorunlu alan boş bırakılır

- **WHEN** kullanıcı ad yazmadan kaydetmeyi dener
- **THEN** kayıt oluşmaz
- **AND** eksik alan ekranda işaretlenir

#### Scenario: Zorunlu olmayan alanlar boş bırakılır

- **WHEN** kullanıcı yalnız sorulan iki alanı doldurup kaydeder
- **THEN** kalem kaydı oluşur
- **AND** barkod, marka, raf, açıklama, KDV oranı, kritik stok ve kategori boş
  kalır

### Requirement: Stok kodu satıcı içinde tekildir

İki kalem aynı stok kodunu taşıyamaz ZORUNLUDUR (SHALL). Tekillik satıcı
içindedir; iki ayrı satıcının aynı stok kodunu kullanması engellenmez.

#### Scenario: Kullanılan stok kodu yeniden girilir

- **WHEN** kullanıcı başka bir kalemde duran bir stok kodunu girip kaydeder
- **THEN** kayıt oluşmaz
- **AND** o kodun hangi kalemde kullanıldığı ekranda gösterilir

#### Scenario: Başka satıcının stok kodu girilir

- **WHEN** kullanıcı yalnız başka bir satıcıda duran bir stok kodunu girer
- **THEN** kayıt oluşur

### Requirement: Kalem tek birimde tutulur

Bir kalemin eldeki miktarı tek bir birimde tutulur ZORUNLUDUR (SHALL).
İkinci bir stok birimi tanımlanamaz. Birim boş bırakılamaz.

HAREKET KİLİDİ KALKTI. Önceki kural "hareketi olan bir kalemin birimi
değiştirilemez" diyordu; eldeki miktar o birimde ölçülmüş ve birim
değişince geçmiş anlamını yitiriyor. Kural doğru ama HAREKET GEÇMİŞİ
HENÜZ TASARLANMADI ve kilit, kalemin düzeltilmesini de engelliyordu:
kullanıcı yeni açtığı kalemi güncelleyemiyordu.

Hareket geçmişi kurulduğunda kural geri gelecek. O zaman tek doğru
davranış da belli olacak: birim değişince geçmiş miktarların çevrilmesi
mi, yoksa değişimin yasaklanması mı.

#### Scenario: Kalemin birimi değiştirilir

- **WHEN** kullanıcı bir kalemin birimini değiştirir
- **THEN** değişiklik kaydedilir

#### Scenario: Hareketi olan kalemin birimi de değiştirilir

- **WHEN** kullanıcı hareketi olan bir kalemin birimini değiştirir
- **THEN** değişiklik kaydedilir
- **AND** eldeki miktar olduğu gibi kalır

#### Scenario: Birim boş bırakılamaz

- **WHEN** kullanıcı birimi boş bırakarak kaydetmeyi dener
- **THEN** istek reddedilir
- **AND** sebebi ekranda yazılır

### Requirement: Özel birim tanımlanabilir

Tüketilen birim satın alınan birimden farklı olduğunda kullanıcı kendi birimini
tanımlayabilir ZORUNLUDUR (SHALL). Hazır birim listesi kapalı değildir.

#### Scenario: Yeni birim yerinde eklenir

- **WHEN** kullanıcı birim listesinde aradığı birimi bulamayıp yeni birim ekler
- **THEN** birim kaydedilir
- **AND** açık olan kalem formunda seçili hâle gelir
- **AND** sonraki kalemlerde listede görünür

#### Scenario: Özel birimle stok tutulur

- **WHEN** birimi özel bir birim olan bir kaleme giriş yapılır
- **THEN** eldeki miktar o birimde görünür

### Requirement: Özellik serbest anahtar ve değer çiftidir

Kullanıcı bir kaleme istediği sayıda anahtar–değer çifti ekleyebilir ZORUNLUDUR
(SHALL). Anahtar listesi kapalı değildir. Özellik hiçbir şey tüketmez ve eldeki
miktarı etkilemez. Her özellik bir değer türü taşır: `metin` ya da `sayı`
ZORUNLUDUR (SHALL); varsayılan `metin`'dir.

#### Scenario: Özellik eklenir

- **WHEN** kullanıcı anahtarı ve değeri yazıp kaydeder
- **THEN** özellik kalemde görünür
- **AND** tür seçilmemişse `metin` olarak saklanır

#### Scenario: Sayı türünde özellik eklenir

- **WHEN** kullanıcı `A4 Adedi` anahtarını, tür olarak `sayı`yı ve değer olarak
  `100`ü girer
- **THEN** özellik sayı olarak saklanır
- **AND** toplamalarda ve hesaplarda kullanılabilir

#### Scenario: Sayı türüne sayı olmayan değer girilir

- **WHEN** kullanıcı tür olarak `sayı` seçip değer olarak `yüz` yazar
- **THEN** kayıt oluşmaz
- **AND** değerin sayı olması gerektiği ekranda belirtilir

#### Scenario: Metin türündeki özellik hesaba girmez

- **WHEN** bir kalemde `Renk : mavi` metin özelliği vardır
- **THEN** o özellik hiçbir toplamda ve hesapta kullanılmaz

#### Scenario: Önerilen anahtarlar gösterilir

- **WHEN** kullanıcı özellik ekleme alanına girer
- **THEN** sık kullanılan anahtarlar öneri olarak listelenir
- **AND** kullanıcı listede olmayan bir anahtar da yazabilir

#### Scenario: Aynı anahtar iki kere girilir

- **WHEN** kullanıcı bir kalemde zaten duran bir anahtarı yeniden ekler
- **THEN** ikinci kayıt oluşmaz
- **AND** var olan değerin güncellenebileceği ekranda belirtilir

### Requirement: Eldeki miktar hareketlerin toplamından okunur

Eldeki miktar hiçbir yerde elle yazılan bir alan olarak tutulmaz ZORUNLUDUR
(SHALL). Her zaman o kalemin hareketlerinin toplamıdır.

#### Scenario: Kalem listesinde miktar görünür

- **WHEN** kullanıcı kalem listesini açar
- **THEN** her satırda eldeki miktar ve kalemin birimi görünür

#### Scenario: Miktar doğrudan değiştirilmek istenir

- **WHEN** kullanıcı kalem formunda eldeki miktarı düzenlemeyi dener
- **THEN** alan düzenlenemez
- **AND** miktarın hareket girişinden değiştiği ekranda yazılır

#### Scenario: Hareket eklenince miktar değişir

- **WHEN** bir kaleme giriş hareketi yazılır
- **THEN** eldeki miktar hareket kadar artmış görünür

### Requirement: Eksi bakiyeli kalem işaretlenir

Eldeki miktarı sıfırın altına düşen kalem listede işaretli görünür ZORUNLUDUR
(SHALL) ve bu kalemler ayrıca süzülebilir. Eksi bakiye bir hata değil, girilmemiş
bir giriş hareketinin işaretidir.

#### Scenario: Kalem eksiye düşer

- **WHEN** bir kalemin eldeki miktarı sıfırın altına iner
- **THEN** kalem listedeki satırı işaretli görünür

#### Scenario: Eksideki kalemler süzülür

- **WHEN** kullanıcı "eksideki kalemler" süzgecini seçer
- **THEN** yalnız eldeki miktarı sıfırın altında olan kalemler listelenir

#### Scenario: Eksi bakiye kapanır

- **WHEN** eksideki bir kaleme yeterli giriş hareketi yazılır
- **THEN** işaret kalkar

### Requirement: Kalem kaydı yalnız sahibi satıcıya görünür

Hiçbir kalem sorgusu yalnız kalem kimliğiyle çalışmaz ZORUNLUDUR (SHALL). Her
okuma ve her yazma satıcı kimliğiyle birlikte çalışır.

#### Scenario: Başka satıcının kalemi istenir

- **WHEN** kullanıcı başka bir satıcıya ait bir kalemin kimliğiyle istek yapar
- **THEN** kayıt dönmez
- **AND** kalemin var olup olmadığı bilgisi sızmaz

#### Scenario: Liste satıcıya göre gelir

- **WHEN** kullanıcı kalem listesini açar
- **THEN** yalnız kendi satıcısının kalemleri listelenir

#### Scenario: Ekran satıcı listesini kendi izniyle alır

- **WHEN** yalnız kalem izni olan bir kullanıcı Kalemler ekranını açar
- **THEN** satıcı seçimi dolu gelir
- **AND** liste pazaryeri bağlantısı olmayan satıcıları da içerir

### Requirement: Kalem açma ekranı her yerden çağrılır ve kendi içinde açılabilir

Kalem açma formu tek bir formdur ZORUNLUDUR (SHALL) ve nereden açılırsa açılsın
aynı alanları gösterir. Kabuğu açıldığı kapıya göre değişir: menüden sayfa,
içerik kutusundan kutu içi form, hareket fişinden pencere. İçerik kutusundan
açılan form yeni sayfa açmaz ve üstteki formu ekrandan kaldırmaz ZORUNLUDUR
(SHALL). Her açılış kendi başına kaydedilir.

#### Scenario: Reçete satırından açılır

- **WHEN** kullanıcı içerik kutusundaki yeni kalem düğmesini kullanır
- **THEN** form aynı kutunun içinde açılır
- **AND** sayfa değişmez ve üstteki alanlar ekranda kalır
- **AND** kaydedince form kapanıp satır olur

#### Scenario: Satır yerinde düzeltilir

- **WHEN** kullanıcı bir içerik satırının güncelleme düğmesini kullanır
- **THEN** satır aşağı doğru açılıp aynı formu gösterir
- **AND** form kaydedilince satır güncellenmiş hâliyle kapanır

#### Scenario: Fişten açılır

- **WHEN** kullanıcı hareket fişinde sistemde olmayan bir kalemi girmek ister
- **THEN** aynı form pencere olarak görünür
- **AND** kaydedince kalem fiş satırına yerleşir

#### Scenario: İç içe açılır

- **WHEN** kullanıcı içerik kutusunda açtığı formun kendi içerik kutusundan bir
  kalem daha açar
- **THEN** o form da bulunduğu kutunun içinde açılır
- **AND** her kalem kaydedildiği anda üstteki satıra yerleşir

#### Scenario: İç içe açılan ekran iptal edilir

- **WHEN** kullanıcı iç içe açtığı formu kaydetmeden kapatır
- **THEN** yeni satır oluşmaz
- **AND** üstteki formda girilmiş bilgiler kaybolmaz

### Requirement: Tedarikçi, marka ve birim listeden seçilir, yoksa yerinde eklenir

Tedarikçi, marka ve birim serbest metin olarak yazılamaz ZORUNLUDUR (SHALL);
kayıtlı listeden seçilir. Aranan kayıt listede yoksa kullanıcı ekran
değiştirmeden yerinde ekleyebilir; yerinde eklemede yalnız ad sorulur.

#### Scenario: Listede olmayan tedarikçi eklenir

- **WHEN** kullanıcı tedarikçi listesinin altındaki ekleme seçeneğini kullanır
- **THEN** yalnız ad soran bir kutu açılır
- **AND** kaydedince tedarikçi açık formda seçili hâle gelir

#### Scenario: Yerinde eklenen kayıt eksik kalır

- **WHEN** yerinde eklenen bir tedarikçinin diğer bilgileri girilmemiştir
- **THEN** kayıt yine de kullanılabilir
- **AND** eksik bilgiler kendi yönetim ekranından tamamlanabilir
### Requirement: Kalem silme

Sistem, satıcının bir kalemini kalıcı olarak silebilmelidir. Silme isteği
satıcı kimliğiyle birlikte gelir; başka satıcının kalemi için "bulunamadı"
döner ve kaydın var olup olmadığı sızmaz.

Silme KOŞULLUDUR. İki engel vardır ve ikisi de ayrı hata kodu döndürür:

- Kalemin **hareketi** varsa silinmez. Eldeki miktar hareketlerin toplamı;
  kalem silinirse hareketler sahipsiz kalır ve geçmiş anlamını yitirir.
- Kalem **başka bir kalemin içeriğinde** geçiyorsa silinmez. O satırlar
  üst kalemin ne tükettiğini anlatıyor; bileşen silinirse reçete eksilir.

Engel yoksa kalem, kendi özellikleri ve kendi içerik satırlarıyla birlikte
TEK işlemde silinir.

#### Scenario: Hiç kullanılmamış kalem siliniyor

- **GIVEN** satıcının bir kalemi var
- **AND** kalemin hiç hareketi yok
- **AND** kalem başka hiçbir kalemin içeriğinde geçmiyor
- **WHEN** kalem silme isteği gönderilir
- **THEN** kalem silinir
- **AND** kalemin özellikleri ve kendi içerik satırları da silinir
- **AND** kalem listede görünmez

#### Scenario: Hareketi olan kalem silinmiyor

- **GIVEN** kalemin en az bir stok hareketi var
- **WHEN** kalem silme isteği gönderilir
- **THEN** istek `catalog.item_has_movements` kodu ile reddedilir
- **AND** kalem, hareketleri ve özellikleri yerinde kalır

#### Scenario: Başka kalemin içeriğinde geçen kalem silinmiyor

- **GIVEN** kalem, başka bir kalemin içerik satırında bileşen olarak geçiyor
- **WHEN** kalem silme isteği gönderilir
- **THEN** istek `catalog.item_in_use_as_component` kodu ile reddedilir
- **AND** mesaj kalemi kullanan kalemin ADINI içerir

#### Scenario: Satıcı kimliği olmadan silinmiyor

- **GIVEN** silme isteği satıcı kimliği taşımıyor
- **WHEN** istek gönderilir
- **THEN** istek `catalog.owner_required` kodu ile reddedilir

#### Scenario: Başka satıcının kalemi silinmiyor

- **GIVEN** istekteki kalem başka bir satıcıya ait
- **WHEN** istek gönderilir
- **THEN** `catalog.item_not_found` döner
- **AND** kalem silinmez

### Requirement: Ana kalem adı listesi

Sistem, satıcının ANA KALEM adlarını listeleyebilmelidir.

**Ana kalem, hiçbir kalemin bileşeni olmayan kalemdir.** Ayrım reçetenin
varlığıyla yapılmaz: içeriği henüz boş olan yeni bir ana kalemin de reçetesi
yoktur ve bu tanım onu da kapsar.

Liste satıcı kimliğiyle daraltılır; başka satıcının ana kalemi görünmez.

Dönen adlar tekildir. Ad tekil bir alan değildir — yalnız stok kodu tekildir —
bu yüzden aynı ad birden çok kalemde geçebilir ve listede bir kez görünür.

Sıralama en yakın eşleşmeden uzağa doğrudur: önce aranan metinle başlayanlar,
sonra metni içinde geçirenler. Eşitlikte kısa ad önce gelir.

Yanıt, süzgece uyan toplam tekil ad sayısını da taşır. Bu sayı döndürülen ad
sayısından farklı olabilir ve ekran "tümünü gör" seçeneğini buna bakarak
gösterir.

#### Scenario: İçeriği boş ana kalem listede görünüyor

- **GIVEN** satıcının içerik satırı olmayan bir kalemi var
- **AND** bu kalem başka hiçbir kalemin içeriğinde geçmiyor
- **WHEN** ana kalem adları istenir
- **THEN** o kalemin adı listede yer alır

#### Scenario: Bileşen olan kalem listede görünmüyor

- **GIVEN** bir kalem başka bir kalemin içerik satırında bileşen olarak geçiyor
- **WHEN** ana kalem adları istenir
- **THEN** o kalemin adı listede yer almaz

#### Scenario: Arama metni listeyi daraltıyor ve en yakın eşleşme başta

- **GIVEN** satıcının "A4 Kağıt" ve "A4 Fotokopi" adlı ana kalemleri var
- **WHEN** "A4" metniyle ana kalem adları istenir
- **THEN** her iki ad da listede yer alır
- **AND** aranan metinle başlayan adlardan kısa olan ilk sırada döner

#### Scenario: Aynı ad listede bir kez dönüyor

- **GIVEN** satıcının aynı adda iki ana kalemi var
- **WHEN** ana kalem adları istenir
- **THEN** o ad listede bir kez yer alır

#### Scenario: Sınır verilmezse öntanımlı uygulanıyor

- **GIVEN** satıcının öntanımlı sınırdan çok ana kalemi var
- **WHEN** sınır verilmeden ana kalem adları istenir
- **THEN** öntanımlı sayıda ad döner
- **AND** toplam tekil ad sayısı gerçek sayıyı gösterir

#### Scenario: Tavanın üstünde sınır tavana iniyor

- **WHEN** tavandan büyük bir sınırla ana kalem adları istenir
- **THEN** istek reddedilmez
- **AND** en çok tavan kadar ad döner

#### Scenario: Satıcı kimliği olmadan listelenemiyor

- **GIVEN** istek satıcı kimliği taşımıyor
- **WHEN** ana kalem adları istenir
- **THEN** istek `catalog.owner_required` kodu ile reddedilir

### Requirement: Kalem yazma yanıtları ekranın gösterdiği alanları taşır

Kalem oluşturma ve kalem güncelleme yanıtları, ekranın satırda gösterdiği
alanların tamamını taşımalıdır: birim adı, eldeki miktar, kritik stok eşiği
ve eşiğin altında olup olmadığı.

Eksik alan dönmek, ekranın dolu değerin üstüne boş yazmasına yol açar.

#### Scenario: Oluşturma yanıtı birim adını taşıyor

- **GIVEN** bir kalem birim verilmeden açılıyor
- **WHEN** kalem oluşturulur
- **THEN** yanıt, sunucunun seçtiği birimin ADINI taşır
- **AND** yanıttaki eldeki miktar açılış miktarına eşittir

#### Scenario: Güncelleme yanıtı birim adını ve eldeki miktarı taşıyor

- **GIVEN** var olan bir kalem güncelleniyor
- **WHEN** güncelleme yapılır
- **THEN** yanıt birim adını ve kalemin güncel eldeki miktarını taşır

### Requirement: Açılış miktarı ve birim maliyeti düzeltilebilir

Kalem güncelleme isteği açılış miktarı ve açılış birim maliyeti kabul
etmelidir.

Kalemin tek hareketi açılış hareketiyse, o hareketin miktarı ve birim
fiyatı düzeltilir. Kalemin başka hareketi varsa istek reddedilir: eldeki
miktar hareketlerin toplamıdır ve geçmişin üstüne yazılmaz (ADR-0041).

#### Scenario: Yalnız açılışı olan kalemin miktarı düzeltiliyor

- **GIVEN** kalemin tek hareketi açılış hareketi
- **WHEN** güncelleme isteği yeni bir açılış miktarı taşır
- **THEN** açılış hareketinin miktarı yeni değere döner
- **AND** kalemin eldeki miktarı yeni değere eşit olur

#### Scenario: Açılış birim maliyeti düzeltiliyor

- **GIVEN** kalemin tek hareketi açılış hareketi
- **WHEN** güncelleme isteği yeni bir açılış birim maliyeti taşır
- **THEN** açılış hareketinin birim fiyatı yeni değere döner

#### Scenario: Başka hareketi olan kalemin açılışı değiştirilmiyor

- **GIVEN** kalemin açılış dışında en az bir hareketi daha var
- **WHEN** güncelleme isteği yeni bir açılış miktarı taşır
- **THEN** istek `catalog.opening_locked` kodu ile reddedilir
- **AND** hiçbir hareket değişmez

#### Scenario: Açılışı olmayan kaleme açılış yazılıyor

- **GIVEN** kalemin hiç hareketi yok
- **WHEN** güncelleme isteği bir açılış miktarı taşır
- **THEN** kaleme açılış fişi ve hareketi yazılır
- **AND** kalemin eldeki miktarı o değere eşit olur

### Requirement: Kalem listesi ana kalem adını taşır

Kalem listesinin her satırı, o kalemi içeriğinde kullanan kalemin adını
taşımalıdır.

Kalem hiçbir kalemin içeriğinde geçmiyorsa alan boştur: o kalem zaten ana
kalemdir.

#### Scenario: Asıl kalem ana kaleminin adını taşıyor

- **GIVEN** "Lügaz A4" kalemi "A4 Kağıt" kaleminin içeriğinde geçiyor
- **WHEN** kalem listesi istenir
- **THEN** "Lügaz A4" satırı ana kalem adı olarak "A4 Kağıt" taşır

#### Scenario: Ana kalemin ana kalemi yok

- **GIVEN** bir kalem hiçbir kalemin içeriğinde geçmiyor
- **WHEN** kalem listesi istenir
- **THEN** o satırın ana kalem adı boştur

### Requirement: Kalem tedarikçi barkodunu taşır

Kalem, tedarikçinin kendi barkodunu ayrı bir alanda tutabilir ZORUNLUDUR
(SHALL). Stok kodu ve barkod bu sistemin ürettiği kodlardır; tedarikçi barkodu
malın kutusunda yazan, tedarikçinin verdiği koddur ve ikisinin yerini almaz.

Alan zorunlu değildir. Kalem bilgilerinde barkodun altında, tedarikçi ismi ve
tedarikçi markasıyla aynı grupta durur.

#### Scenario: Tedarikçi barkodu girilir

- **WHEN** kullanıcı kalem bilgilerinde tedarikçi barkodu alanını doldurur
- **THEN** değer kalemde saklanır
- **AND** stok kodu ve barkod değişmeden kalır

#### Scenario: Tedarikçi barkodu boş bırakılır

- **WHEN** kullanıcı alanı boş bırakıp kaydeder
- **THEN** kalem kaydedilir
- **AND** alan boş görünür

#### Scenario: Alan her kalem ekranında görünür

- **WHEN** kullanıcı kalemi yeni kalem ekranından, kalem düzeltme ekranından ya
  da stok girişi ekranından açar
- **THEN** tedarikçi ismi, tedarikçi markası ve tedarikçi barkodu üçü birlikte
  görünür
- **AND** sıraları her ekranda aynıdır

#### Scenario: Aynı barkod iki kalemde kullanılır

- **WHEN** kullanıcı iki ayrı kaleme aynı tedarikçi barkodunu girer
- **THEN** ikisi de kaydedilir
- **AND** tekillik aranmaz

### Requirement: Kalem listesi satırı tek işlemler menüsünden yönetilir

Kalem listesinin her satırı, işlemlerini tek bir menüde toplar ZORUNLUDUR
(SHALL). Satırın sonunda yan yana duran ayrı düğmeler yerine bir `İşlemler`
düğmesi durur; tıklanınca menü açılır.

Menüde dört seçenek vardır: `Kalemi Güncelle`, `Sil`, `Stok Girişi Yap`,
`Stok Çıkışı Yap`.

#### Scenario: Menü açılır

- **WHEN** kullanıcı bir satırın işlemler düğmesini kullanır
- **THEN** o satıra ait menü açılır
- **AND** menüde kalemi güncelle, sil, stok girişi ve stok çıkışı seçenekleri
  durur

#### Scenario: Toplu hareket girişine giden satır düğmesi kalkar

- **WHEN** kullanıcı kalem listesine bakar
- **THEN** satırda toplu hareket girişi ekranına götüren bir düğme yoktur
- **AND** toplu hareket girişi ekranı menüden erişilebilir kalır

#### Scenario: Silme engeli menüden de uygulanır

- **WHEN** kullanıcı menüden silmeyi seçer ve kalemin hareketi vardır
- **THEN** silme reddedilir
- **AND** sebebi ekranda yazar

### Requirement: Kalem alanları son stok girişiyle tazelenir

Stok girişi ekranında girilen tedarikçi ismi, tedarikçi markası, tedarikçi
barkodu, birim maliyeti, satın alma linki ve KDV oranı, kaydedildiğinde kalemin
kendi alanlarına da yazılır ZORUNLUDUR (SHALL). Kalemde duran değer **son
kullanılan** değerdir; her girişin kendi değeri hareketin üstünde kalır.

Kritik stok, kalem özellikleri, kalem reçetesi ve ana kalem cinsinden toplam
miktar formülü bu yazmadan etkilenmez.

#### Scenario: Son giriş kalemde görünür

- **WHEN** kullanıcı stok girişinde yeni bir tedarikçi ve birim maliyeti girip
  kaydeder
- **THEN** kalem düzeltme ekranı o tedarikçiyi ve maliyeti gösterir

#### Scenario: Dokunulmayan alanlar korunur

- **WHEN** stok girişi kaydedilir
- **THEN** kalemin kritik stok değeri değişmez
- **AND** kalem özellikleri, kalem reçetesi ve toplam miktar formülü değişmez

#### Scenario: Eski değer defterde kalır

- **WHEN** kalemin tedarikçisi yeni girişle değişir
- **THEN** önceki girişin tedarikçisi o hareketin üstünde durmaya devam eder
- **AND** hareket geçmişinde okunabilir

### Requirement: Kalem listesi süzülür ve sayfalanır

Kalem listesi sayfa sayfa getirilir ZORUNLUDUR (SHALL); tüm kalemler tek
istekte çekilmez. Kullanıcı sayfa başına kaç satır göreceğini seçer ve yanıt
toplam kayıt sayısını bildirir.

Süzgeçler tek bir kutuda toplanır ZORUNLUDUR (SHALL). Satıcı seçimi kutunun
üstünde ayrı durur; kutunun içinde sıra ana kalem, bileşen türü, arama
şeklindedir. Tür süzgecinin etiketi `BİLEŞEN TÜRÜ`'dür.

#### Scenario: Sayfa başına satır sayısı seçilir

- **WHEN** kullanıcı sayfa başına 20, 50 ya da 100 satır seçer
- **THEN** liste o kadar satır gösterir
- **AND** toplam kalem sayısı ve sayfa sayısı görünür

#### Scenario: Ada, koda ve türe göre süzülür

- **WHEN** kullanıcı kalem adı, stok kodu, barkod ya da tür süzgeci girer
- **THEN** yalnız eşleşen kalemler listelenir
- **AND** sayaç süzülmüş sonucun toplamını gösterir

#### Scenario: Süzgeçler tek kutuda ve sabit sırada duruyor

- **WHEN** kullanıcı kalem listesini açar
- **THEN** satıcı seçimi süzgeç kutusunun üstünde görünür
- **AND** kutunun içinde ana kalem, bileşen türü ve arama bu sırada durur

#### Scenario: Al-sat bileşenleri süzülebiliyor

- **WHEN** kullanıcı bileşen türü süzgecinde al-sat bileşenini seçer
- **THEN** yalnız al-sat bileşeni türündeki kalemler listelenir

### Requirement: Kalem türü dört değerden birini taşır

Her kalem dört türden birini taşır ZORUNLUDUR (SHALL): üretim bileşeni,
al-sat bileşeni, sarf bileşeni, işletme bileşeni. Tür kalemin ne olduğunu
değil, tüketildiğinde maliyetin nereye bindiğini söyler.

Tür kalemin başka hiçbir alanını kısıtlamaz ZORUNLUDUR (SHALL).

#### Scenario: Dört tür seçilebilir

- **WHEN** kullanıcı kalem formunu açar
- **THEN** dört tür seçeneği ve her birinin açıklaması görünür
- **AND** sıra şöyledir: üretim bileşeni, al-sat bileşeni, sarf bileşeni,
  işletme bileşeni

#### Scenario: Al-sat bileşeni hazır alınıp satılan malı anlatıyor

- **WHEN** kullanıcı al-sat bileşeni seçeneğinin açıklamasını okur
- **THEN** açıklama hazır alınıp doğrudan satılan malı anlattığını söyler
- **AND** maliyetinin doğrudan satılan malın maliyetine bindiğini söyler

#### Scenario: Ayırt edici soru ekranda yazıyor

- **WHEN** kullanıcı tür seçeneklerine bakar
- **THEN** her türün altında maliyetin nereye bindiğini anlatan bir
  açıklama durur

#### Scenario: Tür reçeteyi kısıtlamıyor

- **GIVEN** kullanıcı türü al-sat bileşeni olarak seçmiş
- **WHEN** kalem formuna bakar
- **THEN** kalem reçetesi kutusu görünür ve doldurulabilir
- **AND** ana kalem cinsinden toplam miktar kutusu da görünür

#### Scenario: Tür sonradan değiştirilir

- **WHEN** kullanıcı bir kalemin türünü değiştirir
- **THEN** değişiklik kaydedilir
- **AND** geçmiş hareketler ve üretim kayıtları değişmez

#### Scenario: Tanımsız tür reddedilir

- **WHEN** dört tür dışında bir değerle kalem kaydedilmek istenir
- **THEN** kayıt reddedilir
- **AND** hangi değerlerin geçerli olduğu hata mesajında yazar

### Requirement: Ana kalem listesi süzülür

Ana kalem listesi satıcı, tür ve arama süzgeçleriyle daraltılır ZORUNLUDUR
(SHALL). Satıcı seçimi süzgeç kutusunun üstünde durur; kutunun içinde sıra
tür, arama şeklindedir.

Tür ana kalemin kendi alanı değildir. Süzgeç, altında o türden **en az bir**
kalem bulunan ana kalemleri getirir ZORUNLUDUR (SHALL).

#### Scenario: Türe göre süzülüyor

- **GIVEN** bir ana kalemin altında bir al-sat bileşeni ve bir üretim
  bileşeni var
- **WHEN** kullanıcı tür süzgecinde al-sat bileşenini seçer
- **THEN** o ana kalem listede görünür

#### Scenario: Hiç eşleşmeyen ana kalem gizleniyor

- **GIVEN** bir ana kalemin altındaki bütün kalemler üretim bileşeni
- **WHEN** kullanıcı tür süzgecinde al-sat bileşenini seçer
- **THEN** o ana kalem listede görünmez

#### Scenario: Süzgeç sırası sabit

- **WHEN** kullanıcı ana kalem listesini açar
- **THEN** satıcı seçimi süzgeç kutusunun üstünde görünür
- **AND** kutunun içinde tür ve arama bu sırada durur

#### Scenario: Süzgeç toplamı etkiliyor

- **WHEN** kullanıcı tür süzgecini uygular
- **THEN** listenin sayacı süzülmüş ana kalem sayısını gösterir
- **AND** sonraki sayfa boş gelmiyor

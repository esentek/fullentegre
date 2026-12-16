# catalog/item-composition Specification

## Purpose

Bir kalemin neyden oluştuğunun kaydı. Hangi kalemden ne kadar tükendiği
yazılır; bu satırlar iç içe geçerek reçete ağacını kurar ve üretim kaydının
tüketimi buradan okunur.

## Requirements

### Requirement: Bileşen satırı kalem, miktar ve not taşır

Bir kaleme istenen sayıda bileşen satırı eklenebilir ZORUNLUDUR (SHALL). Her
satır hangi kalemden ne kadar tükendiğini söyler ve isteğe bağlı bir not taşır.
Miktar, üst kalemin **bir birimi** için tükenen miktardır.

#### Scenario: Bileşen satırı eklenir

- **WHEN** kullanıcı bir bileşen kalemi seçip miktarını yazar
- **THEN** satır reçeteye eklenir

#### Scenario: Satıra not yazılır

- **WHEN** kullanıcı bir bileşen satırına serbest metin not yazar
- **THEN** not satırla birlikte kaydedilir
- **AND** satır görüntülenirken not da görünür

#### Scenario: Satır silinir

- **WHEN** kullanıcı bir bileşen satırını siler
- **THEN** satır reçeteden çıkar
- **AND** geçmiş üretim kayıtlarının tükettiği miktarlar değişmez

#### Scenario: Yön kullanıcıya açıklanır

- **WHEN** kullanıcı reçete bölümünün açıklamasını görür
- **THEN** miktarın üst kalemin bir birimi için istendiği yazılı olur

### Requirement: Bileşen satırının birimi bileşenin kendi birimidir

Bileşen satırının birimi kullanıcı tarafından seçilemez ZORUNLUDUR (SHALL);
seçilen bileşen kaleminin stok biriminden gelir ve değiştirilemez. Başka bir
birimde miktar yazılamaz, çünkü iki birim arasında sabit bir çevrim yoktur.

#### Scenario: Bileşen seçilince birim yerleşir

- **WHEN** kullanıcı birimi kilogram olan bir bileşeni seçer
- **THEN** satırın birimi kilogram olarak görünür
- **AND** birim alanı değiştirilemez

#### Scenario: Özel birimli bileşen seçilir

- **WHEN** kullanıcı birimi özel bir birim olan bir bileşeni seçer
- **THEN** satır o özel birimde yazılır

### Requirement: Bileşen miktarı kesirli olabilir

Bileşen miktarı tam sayı olmak zorunda değildir ZORUNLUDUR (SHALL). Bir ürünün
bir biriminde bileşenin küçük bir kesri tükeniyorsa o kesir yazılabilir.

#### Scenario: Birden küçük miktar yazılır

- **WHEN** kullanıcı bir satıra birden küçük bir miktar yazar
- **THEN** miktar olduğu gibi kaydedilir

#### Scenario: Sıfır ya da eksi miktar yazılır

- **WHEN** kullanıcı bir satıra sıfır ya da eksi miktar yazar
- **THEN** satır kaydedilmez
- **AND** sebebi ekranda yazılır

### Requirement: Kalem kendini dolaylı olarak içeremez

Bir kalem, doğrudan ya da bileşenleri üzerinden dolaylı olarak kendini bileşen
olarak taşıyamaz ZORUNLUDUR (SHALL). Kontrol satır eklendiği anda yapılır ve
sonuç kullanıcıya hemen gösterilir.

#### Scenario: Kalem kendini bileşen olarak seçer

- **WHEN** kullanıcı bir kalemin reçetesine aynı kalemi eklemeyi dener
- **THEN** satır eklenmez
- **AND** sebebi ekranda yazılır

#### Scenario: Çevrim dolaylı olarak kurulur

- **WHEN** A kalemi B'yi, B kalemi C'yi içeriyorken kullanıcı C'nin reçetesine
  A'yı eklemeyi dener
- **THEN** satır eklenmez
- **AND** çevrimin hangi kalemlerden geçtiği ekranda gösterilir

#### Scenario: Aynı bileşen birden çok kalemde kullanılır

- **WHEN** aynı bileşen birbirinden bağımsız iki kalemin reçetesinde geçer
- **THEN** ikisi de kaydedilir
- **AND** bu bir çevrim sayılmaz

### Requirement: İçerik satırı dört sabit kolonla ve ölçülebilir kolonlarla listelenir

İçerik listesinin her satırı en az **kalem ismi, birim, stok kodu ve barkod**
kolonlarını gösterir ZORUNLUDUR (SHALL).

Bunların yanına, toplanabilir olan her bilgi kendi kolonunu açar: eldeki
miktar, birim maliyet ve listedeki kalemlerde geçen her **sayı** türündeki
özellik. Metin türündeki özellik kolon açmaz.

Satırın sonunda `Güncelle` ve `Sil` düğmeleri durur ZORUNLUDUR (SHALL).

#### Scenario: Satır listelenir

- **WHEN** içerik kutusunda bir kalem satırı vardır
- **THEN** satırda kalem ismi, birim, stok kodu ve barkod görünür
- **AND** satırın sonunda güncelleme ve silme düğmeleri durur

#### Scenario: Sayısal özellik kolon açar

- **WHEN** listedeki kalemlerden birinde `A4 Adedi` adlı sayı özelliği vardır
- **THEN** listede `A4 Adedi` kolonu görünür
- **AND** o özelliği taşımayan satırlarda hücre boş kalır

#### Scenario: Metin özelliği kolon açmaz

- **WHEN** listedeki bir kalemde yalnız `Renk : mavi` metin özelliği vardır
- **THEN** o özellik için kolon açılmaz

#### Scenario: Satır silinir

- **WHEN** kullanıcı bir satırın silme düğmesini kullanır
- **THEN** satır listeden kalkar
- **AND** bileşen kaleminin kendi kaydı silinmez

### Requirement: Reçete ağacı kapalı gelir, satıra tıklanınca açılır

Reçete ağacının alt seviyeleri baştan açık gösterilmez ZORUNLUDUR (SHALL).
Kullanıcı bir satıra tıkladığında o bileşenin kendi bileşenleri açılır; aynı
kural aşağı doğru her seviyede işler.

#### Scenario: Ekran ilk açıldığında

- **WHEN** kullanıcı reçetesi olan bir kalemin ekranını açar
- **THEN** yalnız birinci seviye bileşenler görünür
- **AND** alt seviyesi olan satırlar açılabilir olarak işaretlenir

#### Scenario: Satıra tıklanır

- **WHEN** kullanıcı alt seviyesi olan bir satıra tıklar
- **THEN** o bileşenin kendi bileşenleri satırın altında görünür
- **AND** yeniden tıklanınca kapanır

#### Scenario: Alt seviyede de inilir

- **WHEN** kullanıcı açılmış bir alt satıra tıklar
- **THEN** onun bileşenleri de açılır

#### Scenario: Alt seviyesi olmayan satır

- **WHEN** kullanıcı reçetesi olmayan bir bileşenin satırına tıklar
- **THEN** satır açılmaz
- **AND** açılabilir olarak işaretlenmemiştir

### Requirement: Alt seviye salt okunurdur ve kendi ekranından düzeltilir

Birinci seviyedeki içerik satırı **bulunduğu kutudan düzeltilir** ZORUNLUDUR
(SHALL): `Güncelle` düğmesi satırı aşağı doğru açıp formunu gösterir, form
kaydedilince satır güncellenir.

Birinci seviyenin **altındaki** bileşen satırları bulundukları ekrandan
düzenlenemez ZORUNLUDUR (SHALL); başka bir kalemin reçetesine aittirler ve o
kalem başka ürünlerde de kullanılıyor olabilir. Kullanıcı o kalemin kendi
ekranına geçerek düzeltir.

#### Scenario: Birinci seviye satır yerinde düzeltilir

- **WHEN** kullanıcı birinci seviye bir satırın güncelleme düğmesini kullanır
- **THEN** satır aşağı doğru açılıp formunu gösterir
- **AND** form kaydedilince satır güncellenmiş hâliyle kapanır

#### Scenario: Alt satır düzenlenmek istenir

- **WHEN** kullanıcı açılmış bir alt seviye satırının miktarını değiştirmeyi
  dener
- **THEN** alan düzenlenemez

#### Scenario: Alt satırdan o kalemin ekranına geçilir

- **WHEN** kullanıcı bir alt seviye satırının sonundaki geçiş düğmesini kullanır
- **THEN** o bileşen kaleminin kendi ekranı açılır
- **AND** reçetesi orada düzenlenebilir

### Requirement: Bileşen var olan kalemler arasından aranarak seçilir

Bileşen satırının kalemi serbest metin olarak yazılamaz ZORUNLUDUR (SHALL);
var olan kalemler arasından aranarak seçilir. Arama kalem adı, stok kodu ve
barkod üzerinden çalışır.

#### Scenario: Kalem adının bir parçası yazılır

- **WHEN** kullanıcı bileşen kutusuna kalem adının bir parçasını yazar
- **THEN** eşleşen kalemler listelenir
- **AND** her satırda kalemin adı, stok kodu ve birimi görünür

#### Scenario: Aranan kalem bulunamaz

- **WHEN** kullanıcının yazdığına uyan kalem yoktur
- **THEN** listede eşleşme olmadığı yazılır
- **AND** yeni kalem açma seçeneği sunulur

#### Scenario: Başka satıcının kalemi aranır

- **WHEN** arama başka bir satıcının kalemine uyuyor olsa bile
- **THEN** o kalem listede görünmez

### Requirement: Reçetenin varlığı kalemin üretildiğini söyler

Bir kalemin üretilen bir şey mi yoksa hazır alınmış bir şey mi olduğu ayrı
bir alanda tutulmaz ZORUNLUDUR (SHALL). Ayrım bileşen satırının
varlığından okunur: reçetesi olan kalem üretilen, reçetesi olmayan kalem
hazır alınmış kalemdir.

#### Scenario: Reçete boş bırakılır

- **WHEN** kullanıcı hiç bileşen satırı eklemeden kalemi kaydeder
- **THEN** kalem kaydedilir
- **AND** reçetesi olmayan, hazır alınmış bir kalem olarak ele alınır

#### Scenario: Reçetesi olmayan kaleme sonradan reçete yazılır

- **WHEN** kullanıcı reçetesi boş olan bir kaleme bileşen satırı ekler
- **THEN** kalem bundan sonra üretilen bir kalem olarak ele alınır
- **AND** hiçbir tip alanı değiştirilmez

### Requirement: Reçetenin varlığı kalemin türünden bağımsızdır

Reçetenin varlığı ile kalemin türü iki ayrı şeydir ZORUNLUDUR (SHALL). Tür
maliyetin nereye bineceğini söyler; reçetenin varlığı kalemin üretilip
üretilmediğini söyler. Biri ötekini belirlemez ve biri ötekini kısıtlamaz.

#### Scenario: Al-sat bileşeninin reçetesi olabiliyor

- **GIVEN** bir kalemin türü al-sat bileşeni
- **WHEN** kullanıcı o kaleme bileşen satırı ekler
- **THEN** satır kaydedilir
- **AND** kalemin türü değişmez

#### Scenario: Üretim bileşeninin reçetesi olmayabiliyor

- **GIVEN** bir kalemin türü üretim bileşeni
- **WHEN** kullanıcı hiç bileşen satırı eklemeden kaydeder
- **THEN** kalem kaydedilir
- **AND** kalemin türü değişmez

#### Scenario: Reçete eklenmesi türü değiştirmiyor

- **GIVEN** türü al-sat bileşeni olan ve reçetesi boş bir kalem
- **WHEN** kullanıcı reçeteye bir bileşen satırı ekler
- **THEN** kalem üretilen bir kalem olarak ele alınır
- **AND** türü hâlâ al-sat bileşenidir

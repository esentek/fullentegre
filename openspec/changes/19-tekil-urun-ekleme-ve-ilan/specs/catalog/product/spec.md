# Spec Delta

## ADDED Requirements

### Requirement: Ürün firmaya aittir

Ürün kurulumun sahibi firmaya aittir ZORUNLUDUR (SHALL). Satıcıya ait
değildir.

Satıcı, firmanın ürününü kendi kanal hesabında listeleyen taraftır: ister
firmanın kendi ikinci kanal hesabı, ister ürünü satan iş ortağı. İkisi de
ürünün sahipliğini değiştirmez ZORUNLUDUR (SHALL).

Aynı ürün birden çok satıcının hesabından listelense bile tek kayıttır
ZORUNLUDUR (SHALL). Satıcı başına ayrı ürün kaydı açılsaydı başlık
değişince her birinde ayrı değiştirilir ve stok birden çok yerde sayılırdı.

Her ürün sorgusu firma kimliğiyle birlikte çalışır ZORUNLUDUR (SHALL):
hiçbir sorgu yalnız ürün kimliğiyle çalışmaz.

#### Scenario: Ürün satıcıdan bağımsız açılıyor

- **WHEN** kullanıcı bir ürün açar
- **THEN** ürün satıcı seçilmeden kaydedilir
- **AND** ürün listesinde satıcıdan bağımsız görünür

#### Scenario: Başka firmanın ürünü görünmüyor

- **WHEN** başka bir firmanın ürünü kimliğiyle istenir
- **THEN** kayıt bulunamadı yanıtı döner
- **AND** ürünün var olup olmadığı sızmaz

#### Scenario: Birden çok satıcıya gönderilen ürün tek kayıt kalıyor

- **GIVEN** iki satıcının hesabına gönderilmiş bir ürün
- **WHEN** kullanıcı ürün listesini açar
- **THEN** ürün tek satır olarak görünür

#### Scenario: Başlık bir kez değişiyor

- **GIVEN** iki satıcının hesabına gönderilmiş bir ürün
- **WHEN** kullanıcı başlığı değiştirir
- **THEN** değişiklik tek yerde yapılır

### Requirement: Ürünün sahibi firma ya da başka bir firma olabilir

Her ürün bir **sahip** taşır ZORUNLUDUR (SHALL): kurulumun firması ya da
ürünü listelemesi için bize veren başka bir firma.

Sahibi başka firma olan ürün dükkânda fiziksel olarak bulunmayabilir
ZORUNLUDUR (SHALL).

#### Scenario: Sahip seçilmeden ürün kaydedilmiyor

- **WHEN** kullanıcı sahip seçmeden kaydeder
- **THEN** kayıt reddedilir
- **AND** sahibin seçilmesi gerektiği yazar

#### Scenario: Başka firmanın ürünü listede ayırt ediliyor

- **GIVEN** sahibi başka bir firma olan bir ürün
- **WHEN** kullanıcı ürün listesini açar
- **THEN** sahibinin kim olduğu satırda görünür

### Requirement: Ürün en az bir varyant taşır

Ürün şemsiyedir, satılan birim varyanttır ZORUNLUDUR (SHALL). Her ürün en
az bir varyant taşır.

Barkod, satıcı stok kodu, fiyat, stok ve KDV oranı ürün kaydında DEĞİL
varyantta durur ZORUNLUDUR (SHALL).

#### Scenario: Varyantsız ürün reddediliyor

- **WHEN** kullanıcı hiç varyant eklemeden kaydeder
- **THEN** kayıt reddedilir
- **AND** en az bir varyant gerektiği yazar

#### Scenario: Ürün kaydında barkod alanı yok

- **WHEN** kullanıcı ürün formunu açar
- **THEN** barkod ve fiyat alanları varyant bölümünde görünür
- **AND** ürün bölümünde görünmez

## MODIFIED Requirements

### Requirement: Ürün satış alanlarını taşır

Ürün satış başlığını, açıklamasını, markasını, kategorisini, etiketlerini
ve görsellerini taşır ZORUNLUDUR (SHALL).

Başlık, kategori, marka, açıklama ve en az bir görsel ZORUNLUDUR (SHALL):
kanalların hepsi bunları istiyor ve biri eksikse ürün hiçbir kanala
gönderilemiyor.

Barkod, fiyat ve KDV oranı ürün kaydında TUTULMAZ ZORUNLUDUR (SHALL);
varyantta durur.

Satış başlığı kalemin adından AYRI tutulur ZORUNLUDUR (SHALL): kalem adı
depoda tanımak için kısa, satış başlığı müşteriye sunmak için uzundur.

#### Scenario: Başlıksız ürün reddediliyor

- **WHEN** kullanıcı satış başlığı boş bırakıp kaydeder
- **THEN** kayıt reddedilir
- **AND** hangi alanın eksik olduğu ekranda yazar

#### Scenario: Satış başlığı kalemin adını değiştirmiyor

- **GIVEN** adı "Sleepy Mendil" olan bir kalem
- **WHEN** kullanıcı o kaleme "Sleepy Islak Mendil 30'lu Bahar Kokulu"
  başlıklı bir ürün bağlar
- **THEN** kalemin adı değişmez

#### Scenario: Satış fiyatı boş bırakılabiliyor

- **WHEN** kullanıcı varyantın satış fiyatını boş bırakıp kaydeder
- **THEN** ürün kaydedilir
- **AND** listede fiyat boş görünür

#### Scenario: Eksik zorunlu alanlar tek satırda toplanıyor

- **WHEN** kullanıcı başlık, marka, açıklama ya da görseli eksik bırakır
- **THEN** sayfanın altında eksiklerin hepsi tek satırda yazar
- **AND** kayıt düğmeleri pasif kalır

### Requirement: Ürün kalemlere miktarıyla bağlanır

Ürün en az bir kaleme bağlanır ZORUNLUDUR (SHALL) ve her bağ bir miktar
taşır: bir adet üründe o kalemden kaç tane olduğu.

Hazır alınıp satılan üründe bağ birebirdir. Paketlenmiş sette setin kendisi
bir kalemdir ve bağ yine birebir kurulur; setin neyden oluştuğu kalemin
reçetesinde durur.

Ürünün kalem listesi ile kalemin kendi reçetesi AYRI şeylerdir ZORUNLUDUR
(SHALL): birincisi bir adet üründe hangi kalemden kaç tane olduğunu, ikincisi
bir kalemin neyden üretildiğini söyler.

Bağlanacak kalem ürünle aynı firmaya ait olmak zorundadır ZORUNLUDUR
(SHALL).

#### Scenario: Bağsız ürün reddediliyor

- **WHEN** kullanıcı hiç kalem bağlamadan ürünü kaydeder
- **THEN** kayıt reddedilir
- **AND** en az bir kalem gerektiği ekranda yazar

#### Scenario: Bir kaleme birden çok ürün bağlanabiliyor

- **GIVEN** bir kalem
- **WHEN** kullanıcı o kaleme iki ayrı ürün bağlar
- **THEN** ikisi de kaydedilir
- **AND** iki ürün aynı stoğu paylaşır

#### Scenario: Başka satıcının kalemi bağlanamıyor

- **WHEN** kullanıcı başka bir firmaya ait kalemi ürüne bağlamayı dener
- **THEN** kayıt reddedilir

#### Scenario: Kalemi olmayan kullanıcı yönlendiriliyor

- **WHEN** kullanıcı bağlayacak kalem bulamaz
- **THEN** yeni kalem eklemeye götüren bir yol görünür

## REMOVED Requirements

### Requirement: Ürün yalnız sahibi satıcıya görünür

Ürün firmaya ait olduğu için satıcıya göre daraltma kalkıyor. Kayıt
sahipliği kuralı ilan, sipariş ve kanal hesabı için yürürlükte kalıyor;
katalog kayıtları için düşüyor. Gerekçe yeni bir mimari kararda yazılıyor.

# Spec Delta

## Purpose

Varyant, müşterinin sepete attığı şeydir: aynı ayakkabının 38 numarası ile
39 numarası ayrı barkod, ayrı stok, ayrı fiyattır. Ürün o varyantları
toplayan şemsiyedir; satılan birim varyanttır.

## ADDED Requirements

### Requirement: Varyant satılan birimdir

Her ürün en az bir varyant taşır ZORUNLUDUR (SHALL). Varyantsız ürün
yoktur; tek varyantlı ürün vardır.

Kanaldaki ilan ürüne değil varyanta bağlanır ZORUNLUDUR (SHALL). Sipariş
geldiğinde hangi malın çıkacağı ancak varyanttan okunabilir.

#### Scenario: Varyantsız ürün reddediliyor

- **WHEN** kullanıcı hiç varyant eklemeden ürünü kaydeder
- **THEN** kayıt reddedilir
- **AND** en az bir varyant gerektiği ekranda yazar

#### Scenario: Tek varyantlı ürün açılabiliyor

- **WHEN** kullanıcı tek varyantla ürün kaydeder
- **THEN** ürün kaydedilir
- **AND** varyant listesinde tek satır görünür

#### Scenario: Varyantlar numarayla ayırt ediliyor

- **GIVEN** üç varyantlı bir ürün
- **WHEN** kullanıcı formu açar
- **THEN** varyantlar Varyant 1, Varyant 2, Varyant 3 olarak görünür

### Requirement: Varyant kendi kodlarını taşır

Her varyant kendi sistem kodunu, barkodunu ve satıcı stok kodunu taşır
ZORUNLUDUR (SHALL).

Sistem kodu hiçbir kanala gönderilmez ZORUNLUDUR (SHALL): iç kimliktir ve
dışarı çıkarsa kanalın verisiyle karışır.

Aynı ürünün iki varyantı aynı barkodu taşıyamaz ZORUNLUDUR (SHALL).

#### Scenario: Aynı barkod iki varyantta reddediliyor

- **WHEN** kullanıcı iki varyanta aynı barkodu yazar
- **THEN** kayıt reddedilir
- **AND** hangi iki varyantın çakıştığı yazar

#### Scenario: Sistem kodu kanala gitmiyor

- **GIVEN** sistem kodu olan bir varyant
- **WHEN** kanala gidecek değerler gösterilir
- **THEN** sistem kodu o listede yer almaz

### Requirement: Varyant kendi satış bilgisini taşır

Her varyant kendi indirimsiz fiyatını, indirimli fiyatını, stok adedini ve
KDV oranını taşır ZORUNLUDUR (SHALL).

İndirimsiz fiyat indirimli fiyattan küçük olamaz ZORUNLUDUR (SHALL).

#### Scenario: İndirimsiz fiyat indirimliden küçükse uyarılıyor

- **WHEN** kullanıcı indirimsiz fiyatı indirimli fiyattan küçük yazar
- **THEN** uyarı gösterilir
- **AND** hangi varyantta olduğu yazar

#### Scenario: Varyantlar farklı fiyat taşıyabiliyor

- **GIVEN** iki varyantlı bir ürün
- **WHEN** kullanıcı ikisine farklı fiyat yazar
- **THEN** ikisi de kaydedilir

### Requirement: Varyantın stoğu bağlı kalemden okunur

Varyant kaydında stok alanı saklanmaz ZORUNLUDUR (SHALL). Stok sorulduğunda
ürünün bağlı kalemlerinin defterinden hesaplanır.

Formda girilen stok, bağlı kaleme yapılan bir **stok girişidir** ZORUNLUDUR
(SHALL). Bu giriş kalemlerin reçetesini DÜŞÜRMEZ: ne kalemin kendi
bileşenleri, ne o bileşenlere bağlı başka kalemler. Ürün dükkâna hazır
geliyor, üretilmiyor.

#### Scenario: Stok girişi reçeteyi düşürmüyor

- **GIVEN** reçetesi olan bir kaleme bağlı bir varyant
- **WHEN** kullanıcı formdan 20 birim stok girer
- **THEN** kalemin eldeki miktarı 20 artar
- **AND** reçetedeki bileşenlerin miktarı değişmez

#### Scenario: Stok kalemin defterinden okunuyor

- **GIVEN** eldeki miktarı 60 olan bir kaleme bağlı varyant
- **WHEN** varyantın stoğu sorulur
- **THEN** 60 görünür
- **AND** varyant kaydında stok saklanmaz

### Requirement: Varyant grup kodu üretilir ve bir daha değişmez

Varyantları kanalda tek ilan altında toplayan grup kodu sistem tarafından
üretilir ZORUNLUDUR (SHALL). Kullanıcının yazdığı bir koddan KESİLMEZ.

Üretilen kod en dar kanal sınırına sığar ve başka hiçbir ürünün koduyla
çakışmaz ZORUNLUDUR (SHALL).

Grup kodu bir kez üretildikten sonra değişmez ZORUNLUDUR (SHALL):
değişirse kanaldaki ilan kartı bölünür ve karttaki yorumlar kopar.

#### Scenario: İki ürün aynı grup kodunu almıyor

- **GIVEN** adları birbirine çok benzeyen iki ürün
- **WHEN** ikisi de kaydedilir
- **THEN** grup kodları farklı olur

#### Scenario: Ürün güncellenince grup kodu korunuyor

- **GIVEN** kanala gönderilmiş bir ürün
- **WHEN** kullanıcı başlığını değiştirip kaydeder
- **THEN** grup kodu aynı kalır

### Requirement: Varyantlar arasında yalnız belirli alanlar farklılaşır

Başlık, açıklama, görseller, marka ve kategori varyantlar arasında aynıdır
ZORUNLUDUR (SHALL). Kanallar bunu zaten zorunlu kılıyor.

Varyantlar arasında yalnız şunlar farklılaşabilir: barkod, satıcı stok
kodu, varyant yapan öznitelik değeri, fiyatlar, stok, KDV oranı ve desi.

#### Scenario: Başlık varyant başına değiştirilemiyor

- **WHEN** kullanıcı bir varyanta ayrı başlık yazmayı dener
- **THEN** böyle bir alan formda yoktur
- **AND** başlık ürün düzeyinde kalır

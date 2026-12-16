# Spec Delta

## REMOVED Requirements

### Requirement: Kalemin türü maliyetin nereye bineceğini söyler

**Reason**: Tür listesi üçten dörde çıktı. Gereksinimin gövdesi de
senaryoları da "üç tür" sayısına bağlıydı; sayıyı değiştirmek senaryo
adlarını da geçersiz kılıyor.

**Migration**: Yerine `Kalem türü dört değerden birini taşır` gereksinimi
geldi. Kural değişmedi — tür hâlâ maliyetin nereye bindiğini söylüyor ve
kalemin ne olduğunu söylemiyor. Yalnız dördüncü değer eklendi ve türün
başka alanları kısıtlamadığı yazıldı.

## ADDED Requirements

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

## MODIFIED Requirements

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

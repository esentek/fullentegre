# catalog/production Specification

## Purpose

Üretimin reçeteden işlenmesi. Üretim kaydının kendi ekranı yoktur: reçetesi
olan bir kaleme mal girişi yapıldığında, girilen miktar kadar reçete işletilir
ve bileşenleri düşülür. Kayıt o günkü reçetenin bir kopyasını dondurur, böylece
reçete sonradan düzeltilse de geçmiş üretimler değişmez.

## Requirements

### Requirement: Üretim reçetesi olan kaleme yapılan girişten doğar

Reçetesi olan bir kaleme Mal Girişi fişiyle giriş yapıldığında, girilen miktar
kadar reçete işletilir ve bileşenlerin tüketimi aynı kaydetmeyle yazılır
ZORUNLUDUR (SHALL). Kullanıcı tüketilen bileşen miktarlarını girmez.

Ayırt edici ölçüt reçetenin varlığıdır: kullanıcıya "aldın mı, ürettin mi" diye
ayrı bir soru sorulmaz, ayrı bir ekran ve ayrı bir fiş türü de yoktur.

#### Scenario: Reçetesi olan kaleme giriş yapılır

- **WHEN** kullanıcı Mal Girişi fişine reçetesi olan bir kalemi ve miktarını
  girip kaydeder
- **THEN** o kalem için girilen miktarda giriş hareketi oluşur
- **AND** reçetesindeki her bileşen için miktarla çarpılmış çıkış hareketi oluşur
- **AND** bileşen miktarları kullanıcıya sorulmaz

#### Scenario: Reçetesi olmayan kaleme giriş yapılır

- **WHEN** kullanıcı Mal Girişi fişine bileşen satırı olmayan bir kalemi girer
- **THEN** yalnız o kalemin girişi yazılır
- **AND** hiçbir bileşen düşülmez
- **AND** hata verilmez — bu satır düz bir satın alma satırıdır

#### Scenario: Tüketilecek miktarlar kaydetmeden önce gösterilir

- **WHEN** kullanıcı reçetesi olan bir satırın miktarını girer
- **THEN** o fiş kaydedilince hangi bileşenden ne kadar düşeceği kaydetmeden
  önce ekranda listelenir

#### Scenario: Reçetesi olan kalem hazır alınır

- **WHEN** kullanıcı reçetesi olan bir satırda "hazır alındı" seçeneğini
  işaretler
- **THEN** yalnız o kalemin girişi yazılır
- **AND** hiçbir bileşen düşülmez

### Requirement: Üretim kaydı o günkü reçetenin kopyasını dondurur

Üretim kaydı, kaydedildiği andaki reçetenin bir kopyasını kendi içinde taşır
ZORUNLUDUR (SHALL). Kayıt reçeteye bağlı kalmaz; hangi bileşenden ne kadar
tüketildiği kaydın kendisinde yazılıdır.

#### Scenario: Geçmiş üretim kaydı görüntülenir

- **WHEN** kullanıcı eski bir üretim kaydını açar
- **THEN** o gün hangi bileşenden ne kadar tüketildiği kaydın içinden okunur
- **AND** kalemin bugünkü reçetesine bakılmaz

#### Scenario: Kopya kaydın parçasıdır

- **WHEN** üretim kaydı yazılır
- **THEN** her bileşen satırının o andaki kalemi, miktarı ve birimi kayda yazılır

#### Scenario: Kayıt kendisini doğuran fişe bağlıdır

- **WHEN** kullanıcı bir üretim kaydını görüntüler
- **THEN** kaydın hangi fişten doğduğu görünür

### Requirement: Reçete sonradan düzeltilince geçmiş üretim kayıtları değişmez

Reçetedeki bir miktarın düzeltilmesi, daha önce yazılmış üretim kayıtlarını ve
onların ürettiği hareketleri değiştirmez ZORUNLUDUR (SHALL). Reçete miktarları
başta tahmin olarak girilip veriyle düzeltilebilir.

#### Scenario: Reçete miktarı düzeltilir

- **WHEN** kullanıcı bir bileşen satırının miktarını değiştirir
- **THEN** o kalemin daha önceki üretim kayıtları olduğu gibi kalır
- **AND** eldeki miktarlar değişmez

#### Scenario: Düzeltmeden sonraki üretim

- **WHEN** reçete düzeltildikten sonra aynı kaleme yeniden giriş yapılır
- **THEN** yeni kayıt düzeltilmiş miktarları kullanır

#### Scenario: Bileşen reçeteden çıkarılır

- **WHEN** kullanıcı bir bileşen satırını reçeteden siler
- **THEN** o bileşeni tüketmiş geçmiş üretim kayıtları değişmez

### Requirement: Üretim eldeki bileşen yetmese de yazılır

Bileşenin eldeki miktarı yetmediği için üretim reddedilmez ZORUNLUDUR (SHALL).
Üretim fiilen yapılmıştır; eldeki eksiklik girilmemiş bir giriş fişinin
işaretidir.

#### Scenario: Bileşen yetmez

- **WHEN** reçetenin tükettiği miktar eldeki miktardan fazladır
- **THEN** fiş kaydedilir
- **AND** yetmeyen bileşen eksi bakiyeli olarak işaretlenir

#### Scenario: Kaydetmeden önce uyarılır

- **WHEN** kaydedilecek fiş bir bileşeni sıfırın altına düşürecektir
- **THEN** hangi bileşenin ne kadar eksiye düşeceği kaydetmeden önce gösterilir
- **AND** kullanıcı onaylayınca kayıt tamamlanır

#### Scenario: Uyarı üretilen kalemi değil tükenen bileşeni gösterir

- **WHEN** kullanıcı reçetesi olan bir kaleme giriş yapar ve bileşeni yetmez
- **THEN** uyarıda eksiye düşen bileşen yazılır, girilen kalem yazılmaz

### Requirement: Üretim, doğduğu fişin ters fişiyle geri alınır

Yazılmış üretim kaydı düzenlenemez ve silinemez ZORUNLUDUR (SHALL). Yanlış
girilmiş üretim, kaydı doğuran fişin ters fişle kapatılmasıyla geri alınır;
kaydın kendi iptal işlemi yoktur.

#### Scenario: Üretim fişi kapatılır

- **WHEN** kullanıcı reçete işletmiş bir fişi ters fişle kapatır
- **THEN** üretilen kalemin girişi ve bütün bileşen çıkışları ters yönde yazılır
- **AND** ilgili kalemlerin eldeki miktarları fişten önceki hâline döner

#### Scenario: Kapatılan fişin üretim kaydı silinmez

- **WHEN** üretim doğuran bir fiş ters fişle kapatılır
- **THEN** üretim kaydı ve dondurulmuş reçete kopyası yerinde durur
- **AND** kayıt listede kapatılmış olarak işaretli görünür

#### Scenario: Geri alma dondurulmuş kopyayı kullanır

- **WHEN** reçete fişten sonra değişmiştir ve fiş kapatılır
- **THEN** geri alınan miktarlar fişin yazdığı hareketlerin kendisidir
- **AND** bugünkü reçeteye bakılmaz

#### Scenario: Kapatılmış fiş yeniden kapatılmak istenir

- **WHEN** kullanıcı zaten kapatılmış bir fişi yeniden kapatmayı dener
- **THEN** ikinci ters fiş oluşmaz

### Requirement: Üretim kaydı yalnız sahibi satıcıya görünür

Hiçbir üretim kaydı sorgusu yalnız kimlikle çalışmaz ZORUNLUDUR (SHALL). Her
okuma ve her yazma satıcı kimliğiyle birlikte çalışır.

#### Scenario: Başka satıcının üretim kaydı istenir

- **WHEN** kullanıcı başka bir satıcıya ait bir üretim kaydının kimliğiyle istek
  yapar
- **THEN** kayıt dönmez

#### Scenario: Başka satıcının kalemi için fiş satırı girilmek istenir

- **WHEN** fiş satırı başka bir satıcının kalemine işaret eder
- **THEN** fiş kaydedilmez ve hiçbir üretim kaydı oluşmaz

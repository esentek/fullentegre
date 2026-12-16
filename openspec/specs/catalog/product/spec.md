# catalog/product Specification

## Purpose

Ürün, sattığımız şeyin kaydıdır: satış başlığı, açıklama, satış fiyatı ve
kategorisi. Kalem deponun dili, ürün satışın dili; ikisi ayrı kayıt ama tek
defteri paylaşıyor.

## Requirements

### Requirement: Ürün kalemden ayrı bir kayıttır

Ürün ve kalem ayrı kayıtlardır ZORUNLUDUR (SHALL). Kalem dükkâna giren
şeydir ve deponun dilini taşır; ürün sattığımız şeydir ve satışın dilini
taşır.

Bir kalemin ürün kaydı olmadan var olabilmesi ZORUNLUDUR (SHALL): numune,
kesme bıçağı ve bobin satılmıyor ama dükkânda duruyor.

#### Scenario: Ürünsüz kalem açılabiliyor

- **WHEN** kullanıcı bir kalem açar ve hiç ürün tanımlamaz
- **THEN** kalem kaydedilir ve stok girişi yapılabilir
- **AND** kalem listelerinde görünür

#### Scenario: Kalem ürüne çevrildiğinde defteri değişmiyor

- **GIVEN** eldeki miktarı olan bir kalem
- **WHEN** kullanıcı o kaleme bağlı bir ürün açar
- **THEN** kalemin eldeki miktarı değişmez
- **AND** hareket geçmişine yeni satır yazılmaz

#### Scenario: Ürün kalem listelerinden çıkarmıyor

- **GIVEN** bir kaleme bağlı bir ürün var
- **WHEN** kullanıcı asıl kalem listesini açar
- **THEN** o kalem listede durmaya devam eder

### Requirement: Ürün satış alanlarını taşır

Ürün satış başlığını taşır ZORUNLUDUR (SHALL). Başlık zorunludur; satış
fiyatı, açıklama, KDV oranı, marka, barkod ve kategori isteğe bağlıdır.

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

- **WHEN** kullanıcı satış fiyatını boş bırakıp kaydeder
- **THEN** ürün kaydedilir
- **AND** listede fiyat boş görünür

### Requirement: Ürün kalemlere miktarıyla bağlanır

Ürün en az bir kaleme bağlanır ZORUNLUDUR (SHALL) ve her bağ bir miktar
taşır: bir adet üründe o kalemden kaç tane olduğu.

Hazır alınıp satılan üründe bağ birebirdir. Paketlenmiş sette setin kendisi
bir kalemdir ve bağ yine birebir kurulur; setin neyden oluştuğu kalemin
reçetesinde durur.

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

- **WHEN** kullanıcı başka bir satıcıya ait kalemi ürüne bağlamayı dener
- **THEN** kayıt reddedilir

### Requirement: Ürünün stoğu saklanmaz, bağlı kalemlerden okunur

Ürün kaydında stok alanı tutulmaz ZORUNLUDUR (SHALL). Ürünün stoğu
sorulduğunda bağlı kalemlerin defterinden hesaplanır.

Ürüne ayrı bir hareket defteri açılmaz ZORUNLUDUR (SHALL). İki defter aynı
fiziksel malı iki yerde sayar ve hangisinin doğru olduğu bilinemez.

#### Scenario: Stok kalemin defterinden geliyor

- **GIVEN** eldeki miktarı 60 olan bir kaleme bağlı bir ürün
- **WHEN** kullanıcı ürün listesini açar
- **THEN** ürünün stoğu 60 görünür

#### Scenario: Kaleme giriş yapılınca ürünün stoğu da değişiyor

- **GIVEN** stoğu 60 görünen bir ürün
- **WHEN** bağlı kaleme 20 birimlik stok girişi yapılır
- **THEN** ürünün stoğu 80 görünür
- **AND** ürün kaydına hiçbir şey yazılmaz

#### Scenario: Birden çok kaleme bağlı ürünün stoğu en kısıtlı kalemden geliyor

- **GIVEN** iki kaleme bağlı bir ürün
- **AND** birinde 10 birim, ötekinde 4 birim var
- **WHEN** ürünün stoğu sorulur
- **THEN** kaç adet ürün çıkabileceği gösterilir

#### Scenario: Ürüne ayrı hareket yazılamıyor

- **WHEN** ürün üzerinden stok girişi yapılmak istenir
- **THEN** giriş kalemin defterine yazılır
- **AND** ürün kaydında hareket oluşmaz

### Requirement: Ürün yalnız sahibi satıcıya görünür

Hiçbir ürün sorgusu yalnız ürün kimliğiyle çalışmaz ZORUNLUDUR (SHALL). Her
okuma ve her yazma satıcı kimliğiyle birlikte çalışır.

#### Scenario: Başka satıcının ürünü görünmüyor

- **WHEN** kullanıcı başka bir satıcının ürününü kimliğiyle ister
- **THEN** kayıt bulunamadı yanıtı döner
- **AND** ürünün var olup olmadığı sızmaz

#### Scenario: Liste satıcıyla daraltılıyor

- **WHEN** ürün listesi istenir
- **THEN** yalnız seçili satıcının ürünleri listelenir

### Requirement: Ürün listesi süzülür ve sayfalanır

Ürün listesi sayfa sayfa getirilir ZORUNLUDUR (SHALL). Kullanıcı sayfa
başına kaç satır göreceğini seçer ve yanıt toplam kayıt sayısını bildirir.

Liste satış başlığında, barkodda ve kategoride süzülür.

#### Scenario: Sayfa başına satır sayısı seçilir

- **WHEN** kullanıcı sayfa başına 20, 50 ya da 100 satır seçer
- **THEN** liste o kadar satır gösterir
- **AND** toplam ürün sayısı ve sayfa sayısı görünür

#### Scenario: Başlığa göre süzülüyor

- **WHEN** kullanıcı satış başlığının bir parçasını yazar
- **THEN** yalnız eşleşen ürünler listelenir
- **AND** sayaç süzülmüş sonucun toplamını gösterir

#### Scenario: Kategoriye göre süzülüyor

- **WHEN** kullanıcı bir kategori seçer
- **THEN** yalnız o kategorideki ürünler listelenir

### Requirement: Ürün silinir, bağlı kalem silinmez

Ürün silindiğinde bağlı kalemler ve onların defteri etkilenmez ZORUNLUDUR
(SHALL). Silinen şey satış yüzüdür; depodaki mal yerinde durur.

#### Scenario: Ürün siliniyor

- **WHEN** kullanıcı bir ürünü siler
- **THEN** ürün listeden kalkar
- **AND** bağlı kalem kalem listesinde durmaya devam eder
- **AND** kalemin eldeki miktarı değişmez

#### Scenario: Silme onayı isteniyor

- **WHEN** kullanıcı silmeyi seçer
- **THEN** onay sorulur
- **AND** neyin silineceği ve neyin kalacağı yazar

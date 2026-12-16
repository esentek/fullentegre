# catalog/product-category Specification

## Purpose

Ürün kategorisi, sattığımız şeyin sınıfıdır: "Bebek Bezi", "Temizlik",
"Tekstil". Ürünler bu ağaçta durur ve ileride pazaryeri kategorisine
eşlenecek olan bu ağaçtır.

## Requirements

### Requirement: Ürün kategorisi ana kalemden ayrı bir ağaçtır

Ürün kategorisi ile ana kalem iki ayrı şeydir ZORUNLUDUR (SHALL). Ana kalem
depodaki kalemleri gruplar ve stok toplamını taşır; ürün kategorisi
sattığımız şeyi sınıflar ve stok taşımaz.

Bir ürünün kategorisi, bağlı kaleminin ana kaleminden bağımsızdır
ZORUNLUDUR (SHALL).

#### Scenario: İki ağaç birbirini etkilemiyor

- **GIVEN** ana kalemi "Islak Mendil" olan bir kalem
- **WHEN** kullanıcı o kaleme bağlı ürünü "Bebek Bakım" kategorisine koyar
- **THEN** kalemin ana kalemi değişmez
- **AND** ürünün kategorisi ana kalem listelerinde görünmez

#### Scenario: Kategorisiz ürün açılabiliyor

- **WHEN** kullanıcı kategori seçmeden ürünü kaydeder
- **THEN** ürün kaydedilir
- **AND** listede kategori boş görünür

### Requirement: Kategori ağaç olarak kurulur

Her kategori en fazla bir üst kategori taşır ZORUNLUDUR (SHALL). Üst
kategorisi olmayan kategori ağacın kökünde durur.

Kategori adı aynı üst kategori altında tekildir ZORUNLUDUR (SHALL); farklı
üstler altında aynı ad kullanılabilir.

#### Scenario: Alt kategori açılıyor

- **GIVEN** "Bebek Bakım" kategorisi var
- **WHEN** kullanıcı onun altına "Islak Mendil" kategorisini açar
- **THEN** kategori kaydedilir
- **AND** ağaçta "Bebek Bakım" altında görünür

#### Scenario: Aynı üst altında aynı ad reddediliyor

- **GIVEN** "Bebek Bakım" altında "Islak Mendil" var
- **WHEN** kullanıcı aynı üst altına ikinci bir "Islak Mendil" açmayı dener
- **THEN** kayıt reddedilir

#### Scenario: Farklı üst altında aynı ad kabul ediliyor

- **GIVEN** "Bebek Bakım" altında "Islak Mendil" var
- **WHEN** kullanıcı "Temizlik" altına da "Islak Mendil" açar
- **THEN** ikisi de kaydedilir

### Requirement: Kategori kendini dolaylı olarak içeremez

Bir kategori kendi alt ağacındaki bir kategoriyi üst kategorisi olarak
alamaz ZORUNLUDUR (SHALL). Döngü kurulursa ağaç okunamaz hâle gelir.

#### Scenario: Doğrudan döngü reddediliyor

- **WHEN** kullanıcı bir kategorinin üstü olarak kendisini seçer
- **THEN** kayıt reddedilir

#### Scenario: Dolaylı döngü reddediliyor

- **GIVEN** "A" altında "B", "B" altında "C" var
- **WHEN** kullanıcı "A" kategorisinin üstü olarak "C"yi seçer
- **THEN** kayıt reddedilir
- **AND** döngü oluşacağı ekranda yazar

### Requirement: Kategori silinince ürünleri kategorisiz kalır

Kategori silindiğinde o kategorideki ürünler silinmez ZORUNLUDUR (SHALL);
kategorisiz kalırlar.

Alt kategorileri olan bir kategori silinirse altındakiler de kategorisiz
kalır ZORUNLUDUR (SHALL); sessizce üst kategoriye taşınmazlar.

#### Scenario: Ürünler kategorisiz kalıyor

- **GIVEN** altında üç ürün olan bir kategori
- **WHEN** kullanıcı kategoriyi siler
- **THEN** üç ürün de listede durmaya devam eder
- **AND** kategorileri boş görünür

#### Scenario: Silme onayı kaç ürünü etkileyeceğini söylüyor

- **WHEN** kullanıcı silmeyi seçer
- **THEN** onay kutusu kaç ürünün kategorisiz kalacağını yazar

### Requirement: Kategori yalnız sahibi satıcıya görünür

Hiçbir kategori sorgusu yalnız kategori kimliğiyle çalışmaz ZORUNLUDUR
(SHALL). Her okuma ve her yazma satıcı kimliğiyle birlikte çalışır.

#### Scenario: Başka satıcının kategorisi görünmüyor

- **WHEN** kullanıcı başka bir satıcının kategorisini kimliğiyle ister
- **THEN** kayıt bulunamadı yanıtı döner

#### Scenario: Başka satıcının kategorisi üst olarak seçilemiyor

- **WHEN** kullanıcı başka satıcıya ait bir kategoriyi üst kategori seçer
- **THEN** kayıt reddedilir

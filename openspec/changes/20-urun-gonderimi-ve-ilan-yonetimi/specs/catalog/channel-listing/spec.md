# Spec Delta

## Purpose

İlan, bir varyantın bir satıcı adına bir pazaryerinde satışa çıkmış hâlidir.
Katalog firmanın, ilan satıcınındır
([ADR-0048](../../../../../docs/02-architecture/adr/tr/0048-katalog-firmanin-ilan-saticinin.md)).
Bu yetenek ilanın pazaryeriyle olan bağını, oradaki durumunu ve o durumda
hangi işlemlere izin verildiğini tutar.

## ADDED Requirements

### Requirement: İlan varyant, satıcı ve pazaryeri üçlüsüyle tanınır

Bir ilan kaydı varyant, hedef satıcı ve pazaryeri üçlüsüyle tekildir
ZORUNLUDUR (SHALL).

Aynı varyantı iki satıcı aynı pazaryerinde satabilir ZORUNLUDUR (SHALL) ve
her birinin ayrı ilanı, ayrı pazaryeri kimliği, ayrı stoğu ve ayrı fiyatı
olur. İki satıcının tek kaydı paylaşması yasaktır: biri ötekinin verisini
ezer.

#### Scenario: İki satıcı iki ayrı ilan taşıyor

- **GIVEN** bir varyant iki satıcı için aynı pazaryerinde satılıyor
- **WHEN** ilan kayıtları okunur
- **THEN** iki ayrı kayıt döner
- **AND** her biri kendi pazaryeri kimliğini taşır

### Requirement: Pazaryerindeki kimlik saklanır

Pazaryerinin ilana verdiği kimlik ilan kaydına yazılır ZORUNLUDUR (SHALL).

Kimlik olmadan ilan güncellenemez, durumu sorulamaz ve kullanıcı ürününün
pazaryerindeki karşılığını göremez. Kimliğin adı pazaryerine göre değişir;
bizim için tek bir alandır.

#### Scenario: Gönderim sonucu kimliği yazıyor

- **WHEN** pazaryeri gönderilen varyant için bir ilan kimliği döner
- **THEN** kimlik o ilan kaydına yazılır
- **AND** sonraki işlemler bu kimliği kullanır

### Requirement: Pazaryerinin statüsü ham saklanır

İlanın pazaryerindeki statüsü, pazaryerinin kendi adıyla saklanır
ZORUNLUDUR (SHALL). Ortak bir sözlüğe çevrilmez.

Bunun yanında bizim ürettiğimiz küçük ve sabit bir durum tutulur
ZORUNLUDUR (SHALL); boru hattı ona bakar. İkisi ayrı alanlardır.

Ekranda pazaryerinin kendi statü adı gösterilir ZORUNLUDUR (SHALL):
kullanıcı aynı kelimeyi pazaryeri panelinde bulabilmeli.

#### Scenario: Ekran pazaryerinin kelimesini yazıyor

- **GIVEN** bir ilan pazaryerinde "Onay Bekliyor" statüsünde
- **WHEN** kullanıcı ilan listesini açar
- **THEN** satırda "Onay Bekliyor" yazar
- **AND** bizim ürettiğimiz durum ekranda statünün yerine geçmez

#### Scenario: Tanınmayan statü kaybolmuyor

- **WHEN** pazaryeri daha önce görülmemiş bir statü adı döner
- **THEN** statü olduğu gibi saklanır ve gösterilir
- **AND** kayıt hata sayılmaz

### Requirement: Statüye göre izin verilen işlemler pazaryerinden gelir

Bir ilanın bulunduğu statüde hangi işlemlerin yapılabileceğini pazaryerinin
kendi kuralı belirler ZORUNLUDUR (SHALL). Bu kural veri olarak tutulur ve
ekran onu sorar.

Ekranda pazaryeri adına bakan koşul bulunması yasaktır ZORUNLUDUR (SHALL).
Beşinci pazaryeri eklendiğinde ekran değişmemeli.

İzin verilmeyen işlem ekranda kapalı görünür ve sebebi söylenir
ZORUNLUDUR (SHALL).

#### Scenario: Onaydaki ilanda stok kutusu kapalı

- **GIVEN** bir pazaryeri onay sürecindeki ilanda stok güncellemeyi kabul
  etmiyor
- **WHEN** kullanıcı o ilanın satırını görür
- **THEN** stok ve fiyat kutuları kapalı gelir
- **AND** kapalı olmasının sebebi okunabilir

#### Scenario: Aynı statü başka pazaryerinde açık olabiliyor

- **GIVEN** iki pazaryeri aynı adı taşıyan statüde farklı davranıyor
- **WHEN** iki ilan yan yana gösterilir
- **THEN** her satır kendi pazaryerinin kuralına göre çizilir

### Requirement: Var olan ilana bağlanılır, ikinci ilan açılmaz

Bir varyant gönderilmeden önce o pazaryerinde o satıcıda zaten bir ilan olup
olmadığı sorulur ZORUNLUDUR (SHALL). İlan varsa yeni ilan açılmaz; var olana
bağlanılır.

Sorgu barkod ya da satıcı stok kodu üzerinden yapılır ZORUNLUDUR (SHALL).

Bağ kurulduğunda ilanın o anki durumu okunur ve kaydedilir ZORUNLUDUR
(SHALL).

#### Scenario: Eski ilan yeniden açılmıyor

- **GIVEN** satıcının pazaryerinde o barkodla bir ilanı zaten var
- **WHEN** ürün o pazaryerine gönderilmek istenir
- **THEN** yeni ilan açılmaz
- **AND** var olan ilanın kimliği bizim kaydımıza bağlanır
- **AND** ilanın o anki durumu okunup saklanır

#### Scenario: Sorgu yapılamazsa körlemesine açılmıyor

- **WHEN** pazaryerine sorulamaz (ağ ya da yetki hatası)
- **THEN** gönderim yapılmaz ve iş yeniden denenir
- **AND** aynı barkodla ikinci ilan açılmaz

### Requirement: Bağlanmamış ilanlar görünür ve elle bağlanabilir

Pazaryerinde bulunan ama bizdeki hiçbir ürüne bağlı olmayan ilanlar
kullanıcıya listelenir ZORUNLUDUR (SHALL) ve her satırda bağlı olup
olmadığı yazar.

Kullanıcı bağlanmamış bir ilanı var olan bir ürüne elle bağlayabilir
ZORUNLUDUR (SHALL).

#### Scenario: Bağsız ilan listede sebebiyle duruyor

- **GIVEN** pazaryerinde bizde karşılığı olmayan bir ilan var
- **WHEN** kullanıcı satıcı ve pazaryeri ilanlarını açar
- **THEN** ilan listede görünür
- **AND** "ana ürüne bağlanmadı" diye işaretlidir

#### Scenario: Elle bağlanan ilan ürüne geçiyor

- **WHEN** kullanıcı bağsız bir ilanı bir ürünün varyantına bağlar
- **THEN** bağ kaydedilir
- **AND** ilan o ürünün ilan listesinde görünür
- **AND** sonraki gönderim o ilanı yeniden açmaz

### Requirement: Ürünün ilanları satıcıya göre gruplanır

Bir ürün açıldığında ilanları satıcı başlığı altında gruplanmış olarak
listelenir ZORUNLUDUR (SHALL). Her satır pazaryerini, ilan başlığını,
pazaryerindeki kodu, stoğu, fiyatı ve pazaryeri durumunu gösterir.

İlan başlığı pazaryerinden okunur ZORUNLUDUR (SHALL); üründen
hesaplanmaz. Aynı ürünün başlığı pazaryerinden pazaryerine farklı olabilir.

#### Scenario: İki satıcının ilanları ayrı başlık altında

- **GIVEN** bir ürün iki satıcı için dört pazaryerinde satılıyor
- **WHEN** kullanıcı ürünü açar
- **THEN** iki satıcı başlığı görünür
- **AND** her başlık altında o satıcının pazaryeri ilanları listelenir

#### Scenario: İlan başlığı pazaryerinden geliyor

- **GIVEN** bir ilanın başlığı pazaryerinde değiştirilmiş
- **WHEN** ilan listesi okunur
- **THEN** satırda pazaryerindeki başlık yazar
- **AND** ürünün kendi başlığı onun yerine geçmez

### Requirement: İlan sorguları satıcı kimliğiyle çalışır

Hiçbir ilan sorgusu yalnız ilan kimliğiyle çalışmaz ZORUNLUDUR (SHALL); her
okuma ve her yazma firma kimliğiyle birlikte yapılır
([ADR-0036](../../../../../docs/02-architecture/adr/tr/0036-guvenlik-tabani.md)).

#### Scenario: Başka firmanın ilanı okunamıyor

- **WHEN** bir ilan kimliği başka bir firmanın kimliğiyle sorulur
- **THEN** kayıt bulunamadı cevabı döner
- **AND** ilanın var olup olmadığı sızdırılmaz

# catalog/category-source Specification

## Purpose

Kategorinin nereden geldiğinin kararı. Kullanıcı ürüne kategori seçerken hangi
ağacı gördüğü, o ağacın nasıl gezildiği ve neyin seçilebilir olduğu buradan
belirlenir. Katalog kategori hakkında bildiği her şeyi bu kaynaktan sorar.

## Requirements

### Requirement: Kategori kaynağı iki moddan biri olarak seçilir

Kurulum kategoriyi ya akıllı kategori servisinden ya da kendi kurduğu sistem
ağacından alır. Aynı anda yalnız bir kaynak açıktır. Kaynak, Kategoriler
sayfasındaki kategori ayarlarından değiştirilir.

#### Scenario: Akıllı kaynak seçilir

- **WHEN** kullanıcı kategori ayarlarından akıllı kategori servisini seçer
- **THEN** Kategoriler sayfası pazaryeri ağacını gösterir
- **AND** ağaç düzenlenemez; ekle, düzelt ve sil eylemleri kapalıdır

#### Scenario: Sistem kaynağı seçilir

- **WHEN** kullanıcı kategori ayarlarından sistem kategorisini seçer
- **THEN** Kategoriler sayfası kurulumun kendi ağacını gösterir
- **AND** ekle, düzelt ve sil eylemleri açıktır

#### Scenario: Kullanıcıya tek kategori sorulur

- **WHEN** kullanıcı ürün ekleme ekranında kategori kutusunu açar
- **THEN** yalnız açık kaynağın kategorileri listelenir
- **AND** ikinci bir kategori kutusu gösterilmez

### Requirement: Katalog kategoriyi yalnız kaynak üzerinden sorar

Katalog pazaryerlerine doğrudan istek atmaz. Kategori ağacı, arama ve eşleşme
soruları tek bir kategori kaynağına gider. Kaynağın aynı kurulumda mı yoksa
uzak bir sunucuda mı çalıştığı Katalog'un davranışını değiştirmez.

#### Scenario: Kaynak yerelde çalışır

- **WHEN** kurulum kategori kaynağını yerel çalışacak biçimde yapılandırmıştır
- **THEN** kategori soruları aynı kurulum içinde cevaplanır
- **AND** dışarıya hiçbir istek çıkmaz

#### Scenario: Kaynak uzakta çalışır

- **WHEN** kurulum kategori kaynağını uzak sunucuyu gösterecek biçimde yapılandırmıştır
- **THEN** kategori soruları uzak sunucuya gider
- **AND** kullanıcının gördüğü ekran ve seçenekler değişmez

### Requirement: Kategori ağacı seviye seviye istenir

Kategori ağacı bir seferde indirilmez. Ekran yalnız bulunduğu seviyedeki
kategorileri ister; alt kategoriye inmek yeni bir istektir. Her kategori,
altında kategori olup olmadığını ve ürüne bağlanabilir uç kategori olup
olmadığını bildirir.

#### Scenario: Kök seviye açılır

- **WHEN** kullanıcı Kategoriler sayfasını açar
- **THEN** yalnız en üst seviyedeki kategoriler listelenir
- **AND** her satır alt kategorisi olup olmadığını gösterir

#### Scenario: Alt kategoriye inilir

- **WHEN** kullanıcı bir kategorinin alt kategorilerine tıklar
- **THEN** yalnız o kategorinin çocukları listelenir
- **AND** bulunulan yol ekranın başında gösterilir

#### Scenario: Üst seviyeye dönülür

- **WHEN** kullanıcı yoldaki bir üst kategoriye tıklar
- **THEN** o seviyedeki kategoriler yeniden listelenir

### Requirement: Kategori aramaya kaynak cevap verir

Arama kurulumda değil kaynakta yapılır. Kullanıcı aradığı metni yazar, kaynak
eşleşen kategorileri tam yoluyla döner. Böylece kullanıcı ağacı seviye seviye
gezmeden derindeki bir kategoriye ulaşır.

#### Scenario: Arama sonucu yoluyla gelir

- **WHEN** kullanıcı arama kutusuna bir metin yazar
- **THEN** eşleşen kategoriler listelenir
- **AND** her sonuç kök kategoriden kendisine kadar olan yolunu taşır

#### Scenario: Arama sonucu yok

- **WHEN** arama hiçbir kategoriyle eşleşmez
- **THEN** sonuç bulunamadığı yazılır
- **AND** boş bir tablo gösterilmez

### Requirement: Ürün yalnız uç kategoriye bağlanır

Altında başka kategori bulunan bir kategori ürüne verilemez. Pazaryerleri ilanı
uç kategoriyle açar; üst kategori seçtirmek, ilan anında geçersiz olacak bir
seçimi kaydetmek demektir.

#### Scenario: Uç kategori seçilir

- **WHEN** kullanıcı altında kategori bulunmayan bir kategoriyi seçer
- **THEN** seçim kabul edilir
- **AND** o kategorinin pazaryeri eşleşmeleri gösterilir

#### Scenario: Üst kategori seçilemez

- **WHEN** kullanıcı altında kategori bulunan bir kategoriyi seçmeye çalışır
- **THEN** seçim kabul edilmez
- **AND** alt kategoriye inmesi gerektiği yazılır

### Requirement: Pazaryeri eşleşmesi yalnız uç kategoride gösterilir

Eşleşme bilgisi üst kategorilerde anlamsızdır. Pazaryeri eşleşmesi, ancak uç
kategorilerin listelendiği seviyede ekrana gelir ve yalnız kurulumun bağlı
olduğu pazaryerlerini sayar.

#### Scenario: Uç seviyede eşleşme görünür

- **WHEN** kullanıcı uç kategorilerin listelendiği bir seviyeye iner
- **THEN** her satırda o kategorinin pazaryeri karşılıkları gösterilir

#### Scenario: Üst seviyede eşleşme görünmez

- **WHEN** kullanıcı altında kategori bulunan kategorilerin listelendiği bir seviyededir
- **THEN** pazaryeri eşleşmesi gösterilmez

#### Scenario: Eşleşmesi olmayan uç kategori işaretlenir

- **WHEN** bir uç kategorinin bir pazaryerinde karşılığı yoktur
- **THEN** o pazaryeri eşleşmemiş olarak işaretlenir
- **AND** kategori yine de seçilebilir kalır

### Requirement: Kategori kaynağına ulaşılamazsa ürün kategorisiz bırakılmaz

Kaynak cevap vermiyorsa kullanıcıya boş liste gösterilmez. Ekran sorunun
kaynakta olduğunu açıkça yazar ve kategori seçimi beklemeye alınır.

#### Scenario: Kaynak cevap vermiyor

- **WHEN** kategori kaynağına ulaşılamaz
- **THEN** kategori listesi yerine kaynağa ulaşılamadığı yazılır
- **AND** boş kategori listesi gösterilmez

#### Scenario: Kategori seçilemeden ürün kaydedilemez

- **WHEN** kaynak cevap vermiyorken kullanıcı ürünü kaydetmeye çalışır
- **THEN** kayıt reddedilir
- **AND** reddin sebebi kategorinin seçilememesi olarak yazılır

### Requirement: Her kurulum kendi kaynak ayarını taşır

Kategori kaynağı ayarı kurulumun kendi verisidir. Ayar değiştiğinde ekranların
beslendiği kaynak değişir; daha önce kaydedilmiş ürünlerin kategorileri
silinmez.

#### Scenario: Ayar kalıcıdır

- **WHEN** kullanıcı kaynağı değiştirir ve uygulamayı yeniden açar
- **THEN** son seçtiği kaynak açık gelir

#### Scenario: Mod değişimi veriyi silmez

- **WHEN** kullanıcı kaynağı değiştirir
- **THEN** önceki modda seçilmiş ürün kategorileri silinmez
- **AND** eski moda dönüldüğünde o kategoriler yine görünür

### Requirement: Kategori değişiklikleri etkisiyle birlikte bildirilir

Akıllı kaynak açıkken, kaynağın bildirdiği ve kullanıcının henüz görmediği
kategori değişiklikleri Kategoriler sayfasının başında gösterilir. Her kayıt
hangi pazaryerinde ne olduğunu ve kurulumun kaç ürününü etkilediğini yazar.
Kullanıcı okuduğunu bildirdiğinde aynı değişiklikler bir daha gösterilmez.

#### Scenario: Okunmamış değişiklik gösterilir

- **WHEN** kullanıcı Kategoriler sayfasını açar ve okunmamış değişiklik vardır
- **THEN** sayfanın başında değişiklik şeridi gösterilir
- **AND** her satır pazaryerini, değişimin türünü ve kategorinin yolunu yazar

#### Scenario: Etkilenen ürün sayısı yazılır

- **WHEN** silinen ya da adı değişen bir kategoriye kurulumun ürünleri bağlıdır
- **THEN** o satır kaç ürünün etkilendiğini yazar

#### Scenario: Okundu bilgisi kalıcıdır

- **WHEN** kullanıcı değişiklik şeridini okuduğunu bildirir
- **THEN** şerit kapanır
- **AND** sayfa yeniden açıldığında aynı değişiklikler gösterilmez

#### Scenario: Değişiklik yokken şerit çıkmaz

- **WHEN** okunmamış değişiklik yoktur
- **THEN** değişiklik şeridi gösterilmez

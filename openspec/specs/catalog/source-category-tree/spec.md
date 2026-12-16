# catalog/source-category-tree Specification

## Purpose

Katalog'un tuttuğu pazaryeri kategori ağacı, ağaçlar arası eşleşme ve ağaçta
olan değişikliklerin defteri. Ağacı kullanıcı kurmuyor: pazaryerinden çekiliyor
ve eşleşme hazır veri olarak yükleniyor. Böylece her kurulum aynı cevabı
yeniden üretmek zorunda kalmıyor.

## Requirements

### Requirement: Katalog pazaryeri kategori ağacını tutar

Katalog, Trendyol'un kategori ağacını kendi tablosunda saklar ve
sorulduğunda seviye seviye verir. Her kategori adını, üstünü, altında kategori olup
olmadığını ve pazaryerindeki kimliğini taşır.

#### Scenario: Seviye sorulur

- **WHEN** bir kategorinin altındaki kategoriler sorulur
- **THEN** yalnız o kategorinin çocukları dönülür
- **AND** her çocuk uç kategori olup olmadığını bildirir

#### Scenario: Ağaç tek parça istenmez

- **WHEN** kök kategoriler sorulur
- **THEN** yalnız en üst seviye dönülür
- **AND** ağacın tamamı dönülmez

#### Scenario: Kategori yoluyla birlikte sorulur

- **WHEN** bir kategorinin kimliği verilip kendisi sorulur
- **THEN** kategori, kökten kendisine kadar olan yoluyla dönülür

### Requirement: Uç kategori diğer pazaryerlerine eşlenir

Her uç kategorinin desteklenen diğer pazaryerlerindeki karşılığı saklanır.
Eşleşme sorulduğunda pazaryeri adı, oradaki kategori kimliği ve kategori yolu
dönülür. Karşılığı olmayan pazaryeri eşleşmesiz olarak bildirilir.

#### Scenario: Eşleşme dönülür

- **WHEN** bir uç kategorinin eşleşmeleri sorulur
- **THEN** her pazaryeri için karşılık gelen kategori dönülür

#### Scenario: Eşleşmesi olmayan pazaryeri bildirilir

- **WHEN** bir uç kategorinin bir pazaryerinde karşılığı yoktur
- **THEN** o pazaryeri eşleşmesiz olarak dönülür
- **AND** istek hata vermez

#### Scenario: Üst kategorinin eşleşmesi sorulmaz

- **WHEN** altında kategori bulunan bir kategorinin eşleşmesi sorulur
- **THEN** eşleşme dönülmez
- **AND** kategorinin uç kategori olmadığı bildirilir

### Requirement: Eşleşme tablosu hazır veri olarak yüklenir

Eşleşme çalışma anında üretilmez; hazır bir veri kümesi olarak yüklenir.
Yükleme tekrarlanabilir: aynı veri ikinci kez yüklendiğinde kayıtlar
çoğalmaz, var olanlar güncellenir.

#### Scenario: İlk yükleme

- **WHEN** eşleşme verisi boş bir tabloya yüklenir
- **THEN** her uç kategori için eşleşme kayıtları oluşur

#### Scenario: Yeniden yükleme çoğaltmaz

- **WHEN** aynı eşleşme verisi ikinci kez yüklenir
- **THEN** kayıt sayısı artmaz
- **AND** değişen eşleşmeler güncellenir

### Requirement: Senkron ağaçtaki değişikliği defterine yazar

Katalog pazaryeri ağacını belirli aralıklarla yeniler. Yeni ağaçla eski ağaç
karşılaştırılır; eklenen, silinen ve adı değişen kategoriler değişiklik
defterine yazılır. Her kayıt hangi pazaryerine ait olduğunu, kategorinin
yolunu ve değişimin türünü taşır.

#### Scenario: Kategori eklenmiş

- **WHEN** senkronda ağaçta daha önce olmayan bir kategori bulunur
- **THEN** deftere eklenme kaydı yazılır
- **AND** kayıt kategorinin tam yolunu taşır

#### Scenario: Kategori silinmiş

- **WHEN** senkronda daha önce var olan bir kategori ağaçta bulunamaz
- **THEN** deftere silinme kaydı yazılır

#### Scenario: Kategori adı değişmiş

- **WHEN** senkronda bir kategorinin adı değişmiş olarak bulunur
- **THEN** deftere güncellenme kaydı yazılır
- **AND** kayıt eski ve yeni adı birlikte taşır

#### Scenario: Değişiklik yok

- **WHEN** senkronda ağaçta hiçbir değişiklik bulunmaz
- **THEN** deftere kayıt yazılmaz

### Requirement: Kurulum görmediği değişikliği öğrenir

Kurulum, en son hangi noktaya kadar okuduğunu bildirerek o noktadan sonraki
değişiklikleri ister. Aynı değişiklik ikinci kez verilmez.

#### Scenario: Okunmamış değişiklikler istenir

- **WHEN** kurulum son gördüğü noktayı bildirerek değişiklikleri ister
- **THEN** yalnız o noktadan sonraki değişiklikler dönülür

#### Scenario: Okunmuş değişiklik tekrar gelmez

- **WHEN** kurulum değişiklikleri okuduğunu bildirir ve yeniden sorar
- **THEN** aynı değişiklikler dönülmez

#### Scenario: Hiç okumamış kurulum

- **WHEN** daha önce hiç değişiklik okumamış bir kurulum sorar
- **THEN** kendi kurulum tarihinden sonraki değişiklikler dönülür
- **AND** defterin tamamı dönülmez

### Requirement: Ağaç tek bir depo port'u arkasından okunur

Kategori ağacı, eşleşme ve değişiklik defteri Katalog'un application
katmanından yalnız depo port'ları üzerinden okunur. Ağacın nerede durduğu
çağıranın sorusu değildir: bugün aynı kurulumun veritabanı, ileride uzak bir
kaynak olabilir ve application katmanı bundan etkilenmez.

#### Scenario: Aynı kurulumun veritabanından okunur

- **WHEN** kategori soruları Katalog'un kendi veritabanından cevaplanır
- **THEN** dışarıya istek çıkmaz

#### Scenario: Kaynak değişince çağıran değişmez

- **WHEN** aynı depo port'u uzak bir kaynağı karşılayan bir karşılayıcıyla
  değiştirilir
- **THEN** aynı sorular aynı cevapları döner
- **AND** application katmanının kodu değişmez

#### Scenario: Yetkisiz çağrı reddedilir

- **WHEN** kategori uçlarına kimliğini doğrulamayan bir çağrı gelir
- **THEN** çağrı reddedilir
- **AND** kategori verisi dönülmez

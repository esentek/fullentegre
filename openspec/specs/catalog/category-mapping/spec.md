# catalog/category-mapping Specification

## Purpose

Bir kaynak uç kategorinin hedef pazaryerindeki karşılığının tek bir cevaba nasıl
indirgendiğini tanımlar. Karşılık her zaman bire bir değildir: hedef pazaryeri
aynı şeyi bir özniteliğin değerine göre birden fazla uç kategoride tutabilir, ya
da hiç tutmayabilir. Bu yetenek hangi satırın kazandığını, cevabın ne kadar kesin
olduğunu ve kullanıcıya ne söylendiğini belirler.

## Requirements

### Requirement: Eşleşme bir kaynak özniteliğinin değerine bağlı olabilir

Bir uç kategorinin bir hedef pazaryerindeki karşılığı, kaynak pazaryerinin bir
özniteliğinin değerine göre değişebilir. Bu durumda o kategori için pazaryeri
başına birden fazla eşleşme saklanır ve her biri hangi öznitelik değerine ait
olduğunu taşır.

Öznitelik ve değer, kaynak pazaryerinin kendi kimlikleriyle saklanır.

#### Scenario: Koşullu eşleşmeler saklanır

- **WHEN** bir uç kategorinin karşılığı bir özniteliğin değerine göre değişir
- **THEN** o kategori için her öznitelik değerine ayrı bir eşleşme saklanır
- **AND** her eşleşme hangi öznitelik ve hangi değer için geçerli olduğunu taşır

#### Scenario: Koşulsuz eşleşme öznitelik taşımaz

- **WHEN** bir uç kategorinin karşılığı hiçbir özniteliğe bağlı değildir
- **THEN** eşleşme öznitelik bilgisi olmadan saklanır

### Requirement: Öznitelik değeri bilindiğinde koşullu satır kazanır

Eşleşme sorulurken ürünün öznitelik değerleri birlikte verilebilir. Verilen
değerlerden biri o kategorinin koşullu eşleşmelerinden birine uyuyorsa cevap o
eşleşmedir.

Birden fazla eşleşme aynı anda uyuyorsa cevap tektir; aynı öznitelik için aynı
kategoride iki değer birden geçerli olamaz.

#### Scenario: Değer uyuyor

- **WHEN** bir uç kategorinin eşleşmesi, kategorinin koşullu olduğu özniteliğin
  bir değeriyle birlikte sorulur
- **THEN** o değere ait eşleşme dönülür

#### Scenario: Değer verilmedi

- **WHEN** koşullu eşleşmesi olan bir kategorinin eşleşmesi öznitelik değeri
  verilmeden sorulur
- **THEN** varsayılan eşleşme dönülür
- **AND** hangi özniteliğin beklendiği bildirilir

#### Scenario: Kaynağın sunmadığı değer verildi

- **WHEN** o kategoride kaynağın sunmadığı bir öznitelik değeri verilir
- **THEN** eşleşme dönülmez
- **AND** değerin o kategoride geçerli olmadığı bildirilir

### Requirement: Koşullu kuralı olan kategoride koşulsuz satır yalnız varsayılandır

Bir uç kategorinin hem koşulsuz hem koşullu eşleşmeleri olabilir. Koşullu
eşleşmesi bulunan bir kategoride koşulsuz satır kesin cevap sayılmaz; yalnız
öznitelik değeri bilinmediğinde gösterilen varsayılandır.

Koşullu eşleşmesi olmayan bir kategoride koşulsuz satır kesin cevaptır.

#### Scenario: Varsayılan kesin cevaptan ayrılır

- **WHEN** koşullu eşleşmesi olan bir kategorinin koşulsuz eşleşmesi dönülür
- **THEN** cevabın bir varsayılan olduğu bildirilir

#### Scenario: Koşulsuz kategoride cevap kesindir

- **WHEN** koşullu eşleşmesi olmayan bir kategorinin eşleşmesi dönülür
- **THEN** cevabın kesin olduğu bildirilir

### Requirement: Her eşleşme satırı bir çözüm durumu taşır

Her eşleşme dört durumdan birini taşır: hedef kesin, hedef varsayılan, hedef
pazaryerinde karşılığı yok, hedef kullanıcı tarafından seçilecek.

Durum eşleşmeyle birlikte dönülür; çağıranın kendi hesaplaması gerekmez.

#### Scenario: Durum eşleşmeyle birlikte gelir

- **WHEN** bir uç kategorinin eşleşmeleri sorulur
- **THEN** her eşleşme kendi çözüm durumunu taşır

#### Scenario: Karşılığı olmayan değer bildirilir

- **WHEN** kaynağın sunduğu bir değerin hedef pazaryerinde karşılığı yoktur
- **THEN** eşleşme karşılığın bulunmadığı durumuyla dönülür
- **AND** kullanıcının seçmesi gerektiği bildirilir

### Requirement: Hedefi boş satır ile eşleşmesi hiç olmayan pazaryeri ayrı şeylerdir

Hedef kategorisi boş olan bir eşleşme, o pazaryeri için cevabın bilinmediğini
değil, **olmadığının bilindiğini** anlatır. Hiç eşleşme satırı bulunmayan
pazaryeri ise cevabın bilinmediğini anlatır.

İkisi ekranda ve yanıtta ayrı görünür.

#### Scenario: Karşılığı olmadığı bilinen pazaryeri

- **WHEN** bir uç kategoride bir pazaryeri için hedefi boş eşleşme vardır
- **THEN** o pazaryeri için karşılığın bulunmadığı bildirilir

#### Scenario: Hiç eşleşmesi olmayan pazaryeri

- **WHEN** bir uç kategoride bir pazaryeri için hiç eşleşme yoktur
- **THEN** o pazaryeri eşleşmesiz olarak bildirilir
- **AND** bu iki durum birbirinden ayırt edilebilir

### Requirement: Uç kategori serbest metin uyarı taşıyabilir

Bir uç kategori, eşleşmesinden bağımsız bir uyarı metni taşıyabilir. Uyarı
eşleşmeyi değiştirmez; eşleşmenin yanında gösterilir.

Uyarısı olan kategoride eşleşme kesin olsa bile uyarı gösterilir.

#### Scenario: Uyarı eşleşmeyle birlikte gelir

- **WHEN** uyarısı olan bir uç kategorinin eşleşmesi sorulur
- **THEN** eşleşmeyle birlikte uyarı metni dönülür

#### Scenario: Uyarı eşleşmeyi değiştirmez

- **WHEN** uyarısı olan bir kategorinin eşleşmesi kesindir
- **THEN** eşleşme kesin olarak dönülür
- **AND** uyarı da dönülür

### Requirement: Öznitelik kuralları eşleşmeyle aynı yükleme adımında gelir

Koşullu eşleşmeler, çözüm durumları ve uyarı metinleri koşulsuz eşleşmelerle
aynı yükleme adımında okunur. Yükleme tekrarlanabilir: aynı veri ikinci kez
yüklendiğinde kayıt çoğalmaz.

Veri eksik ya da tutarsızsa yükleme tamamı reddedilir; yarısı yüklenmiş bir
tablo bırakılmaz.

#### Scenario: Kurallar ve uyarılar birlikte yüklenir

- **WHEN** eşleşme verisi yüklenir
- **THEN** koşulsuz eşleşmeler, koşullu eşleşmeler ve uyarılar birlikte yazılır

#### Scenario: Yeniden yükleme çoğaltmaz

- **WHEN** aynı veri ikinci kez yüklenir
- **THEN** kayıt sayısı artmaz
- **AND** değişen satırlar güncellenir

#### Scenario: Bozuk satır yüklemeyi durdurur

- **WHEN** veride okunamayan bir satır vardır
- **THEN** yükleme reddedilir
- **AND** hangi satırda sorun olduğu bildirilir
- **AND** tabloya hiçbir satır yazılmaz

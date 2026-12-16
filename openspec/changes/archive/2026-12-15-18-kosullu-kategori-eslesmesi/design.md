# Design

## Context

Karar [ADR-0046](../../../docs/02-architecture/adr/tr/0046-kosullu-kategori-eslesmesi.md)
olarak yazıldı; gerekçe için `proposal.md` → Why. Bu belge yalnız uygulamanın
şeklini anlatıyor.

Bugünkü yerleşim
[ADR-0045](../../../docs/02-architecture/adr/tr/0045-kategori-kaynagi-katalogun-icinde.md)
ile kurulmuş hâliyle duruyor:

```
fullentegre/backend/modules/catalog/
  migrations/019_source_categories.up.sql        üç tablo: ağaç, eşleşme, değişiklik defteri
  internal/domain/category_mapping.go            eşleşme ve eşleşme görünümü
  internal/application/port.go                   CategoryMappingRepository
  internal/application/query/list_category_tree_handler.go
  internal/infrastructure/postgres/category_mapping_repository.go
  internal/infrastructure/seed/category_mapping_csv.go
  seed/README.md                                 dosya biçimi
```

Kısıtlar:

- `domain/` hiçbir şey import etmiyor; çözüm kuralı oraya yazılırsa veritabanısız
  test edilebilir.
- Eşleşme kurulum geneli bir veri; satıcıya göre değişmiyor. Satıcı kimliği
  yalnız **hangi pazaryerlerinin sorulacağını** belirliyor (bağlı pazaryerleri).
- Ekranda bir seviyede en fazla elli satır var ve her satır için eşleşme
  soruluyor; satır başına sorgu açmak kabul edilemez.

## Goals / Non-Goals

**Goals:**

- Çözüm kuralı `domain/` içinde, veritabanısız test edilebilir olsun.
- Bir seviyedeki bütün satırların eşleşmesi sabit sayıda sorguyla gelsin.
- Yüklemenin tamamı tek işlemde olsun; yarısı yüklenmiş tablo kalmasın.
- Varsayılan cevap ile kesin cevap yanıtta ayırt edilebilsin.

**Non-Goals:**

- Öznitelik değerinin ürün formunda toplanması. Form o değerlerle zaten
  çalışıyor; bu tasarım yalnız değeri eşleşmeye bağlıyor.
- Eşleşmenin kullanıcı tarafından düzeltilebilmesi. `Düzelt` düğmesi devre dışı
  kalmaya devam ediyor.
- Öznitelik kimliklerinin pazaryerleri arasında çevrilmesi. Kimlikler kaynağın
  kendi kimlikleri olarak saklanıyor.

## Decisions

### 1 · Koşullu ve koşulsuz eşleşme tek tabloda, boş öznitelik alanıyla ayrılır

`catalog.category_mappings` beş kolon kazanıyor ve birincil anahtarı
`(source_marketplace, source_external_id, target_marketplace, attribute_id,
attribute_value_id)` oluyor. Koşulsuz satırda `attribute_id = 0` ve
`attribute_value_id = 0`.

`target_external_id` boş olabilir hâle geliyor: karşılığı olmadığı bilinen değer
de bir satır olarak duruyor.

**Neden iki ayrı tablo değil:** iki tablo olsaydı her okuma ikisini birleştirmek
zorunda kalır ve hangisinin kazandığı kuralı sorgunun içine girerdi. Tek tabloda
sıralama kuralı tek satır: önce değeri tutan satır, yoksa koşulsuz satır.

**Neden `NULL` değil `0`:** birincil anahtarda `NULL` karşılaştırması
belirsizleşiyor ve aynı koşulsuz satır iki kez yazılabiliyor. `0` kaynağın
kullanmadığı bir kimlik ve tekilliği koruyor.

### 2 · Uyarı metni ayrı tabloda durur

Yeni tablo `catalog.category_mapping_notes`, anahtarı
`(source_marketplace, source_external_id)`.

**Neden eşleşme satırında değil:** uyarı uç kategoriye ait, eşleşme satırına
değil. Satıra konsaydı aynı metin pazaryeri sayısı kadar tekrarlanır ve biri
güncellenip diğeri unutulduğunda tablo kendi içinde çelişirdi.

### 3 · Çözümü depo değil, domain yapar

Depo bir uç kategorinin **bütün** eşleşme satırlarını döner. Hangisinin
kazandığına `internal/domain/category_mapping.go` karar verir.

Satır sayısı küçük: bir uç kategoride pazaryeri başına bir koşulsuz satır ve
özniteliğin değer sayısı kadar koşullu satır var. Ölçülen ortalama 3,5 değer, en
büyüğü 23 (bir kategoride `Boyut`). Yani bir uç kategorinin bütün satırları iki
pazaryeri için en kötü durumda elli satırın altında kalıyor.

**Neden SQL'de değil:** kural ADR'nin maddesi, şemanın değil. SQL'e gömülseydi
kuralı sınamak için veritabanı gerekirdi ve aynı kural ikinci bir depo
karşılayıcısında (ileride uzak kaynak) yeniden yazılırdı.

**Neden depo filtrelemiyor:** depo öznitelik değerini alıp filtreleseydi, ekran
"değer verilmedi" durumunda varsayılanı göstermek için ikinci bir sorgu açmak
zorunda kalırdı.

### 4 · Bir seviyenin eşleşmesi tek sorguda gelir

`CategoryMappingRepository` iki metot taşıyor: tek kategori için ve **kimlik
listesi** için. `list_category_tree_handler.go` seviyedeki uç kategorilerin
kimliklerini toplayıp tek çağrı yapıyor; uyarılar da aynı şekilde toplu
okunuyor.

Bu, `019`'daki `ChildCounts` ve `CountBySourceCategory` ile aynı kalıp.

**Neden satır başına sorgu değil:** elli satırlık bir seviyede yüz sorgu ederdi.

### 5 · Durum veriden gelir, varsayılan çözümde hesaplanır

Satırın durumu dosyadan okunup tabloda saklanıyor: `resolved`, `unavailable`,
`manual`. `default` tabloda saklanmıyor — koşulsuz bir satır, aynı kategoride
koşullu satır **varsa** çözüm anında `default` olarak dönüyor.

**Neden `default` de saklanmıyor:** saklansaydı iki kaynaktan doğru olması
gerekirdi; koşullu satır eklenip koşulsuz satırın durumu güncellenmezse tablo
yalan söylerdi. Hesaplanınca tek kaynak var.

**Neden `unavailable` ve `manual` hesaplanmıyor:** ikisi veriden geliyor ve
hiçbir şekilde türetilemiyor. Hedef pazaryerinde karşılık olup olmadığını
bilen tek şey eşleştirmeyi kuran kişi.

### 6 · Veri iki dosyadan okunur

Eşleşme dosyası beş kolon kazanıyor: `attribute_id`, `attribute_name`,
`attribute_value_id`, `attribute_value_name`, `status`. Uyarılar ikinci bir
dosyadan okunuyor; yolu ayrı bir ayar.

**Neden tek dosyada tür kolonu değil:** tek dosyaya satır türü kolonu konsaydı
dosyada iki ayrı şekil yan yana dururdu ve okuyucu her satırda hangi kolonların
anlamlı olduğunu dallanarak bulurdu.

**Neden uyarı dosyası zorunlu değil:** uyarı olmadan da eşleşme çalışıyor. Yol
boşsa uyarı okunmuyor, kolon boş görünüyor.

### 7 · Yükleme tek işlemde

`ImportCategoryMappings` eşleşmeleri ve uyarıları tek veritabanı işleminde
yazıyor. Dosyanın herhangi bir satırı okunamazsa hiçbir satır yazılmıyor.

**Neden satır atlayıp devam etmek değil:** eksik bir eşleşme tablosu üretirdi ve
eksik olduğu hiçbir yerde görünmezdi; kullanıcı o kategoride ilan açmaya
kalkana kadar fark edilmezdi. Bu kural `019`'da da aynı.

### 8 · Şema adımı boş tablo kurar

`migrations/020_conditional_category_mappings.up.sql` yalnız kolonları ve
anahtarı değiştiriyor, satır yazmıyor. `019`'daki eşleşme satırları anahtar
değiştiği için siliniyor; veri dosyadan yeniden yükleniyor.

**Neden veriyi migration'a gömmek değil:** eşleşme kurulum verisi, şemanın
parçası değil. Gömülseydi verinin her değişiminde yeni bir migration yazmak
gerekirdi ve şema geçmişi veri geçmişine dönerdi.

### 9 · Yanıt alanları

`/api/v1/catalog/category-tree` yanıtındaki her `matches` girdisi üç alan
kazanıyor:

| Alan | Anlamı |
|---|---|
| `status` | `resolved` · `default` · `unavailable` · `manual` |
| `required_attribute` | Doldurulması gereken özniteliğin adı; boş olabilir |
| `note` | Uç kategorinin uyarı metni; boş olabilir |

`matched` alanı kalıyor: eski istemciyi kırmamak için. `matched = false` artık
iki şeyi birden anlatmıyor — ayrımı `status` taşıyor.

**Neden `matched` kaldırılmıyor:** masaüstü onu okuyor ve bu change'de
masaüstünün eski sürümüyle arka ucun yeni sürümü bir süre yan yana çalışacak.

### 10 · Hedefi değiştirmeyen koşullu satır yazılmaz

Bir kategori–pazaryeri çiftinde özniteliğin **bütün** değerleri aynı hedefi
gösteriyorsa o çift için koşullu satır yazılmıyor; yalnız koşulsuz satır
kalıyor.

Bu durum gerçek veride var: bir kategoride `Boyut` özniteliğinin 23 değeri
Hepsiburada'da tek bir uç kategoriyi gösteriyor, n11'de ise farklı
kategorilere dağılıyor. Satırlar olduğu gibi yazılsaydı Hepsiburada için de
"önce `Boyut` özniteliğini doldurun" denirdi; oysa o pazaryerinde cevap
özniteliğe bağlı değil ve zaten kesin.

Ölçülen: koşullu satırı olan 288 kategori–pazaryeri çiftinin 13'ü böyle, 103
satır. Kalan 275 çiftte öznitelik hedefi gerçekten değiştiriyor.

**Neden yüklemede değil veri üretiminde:** kural verinin şekline ait, okuyucunun
davranışına değil. Okuyucuya konsaydı her yüklemede yeniden hesaplanır ve
dosyaya bakan kişi dosyada gördüğü satırın yüklenmeyeceğini bilemezdi.

**Neden satırları yazıp çözümde elemek değil:** çözüm anında elenseydi kural
satır başına değil çift başına çalışırdı; çözüm fonksiyonunun o kategorinin
bütün pazaryerlerindeki satırlarını birden görmesi gerekirdi. Şimdi çözüm tek
bir pazaryerine bakıp karar verebiliyor.

## Risks / Trade-offs

**Anahtar değişimi var olan satırları düşürüyor.** `019` ile yüklenmiş 6450
satır migration'da siliniyor ve dosyadan yeniden yükleniyor. Veri dosyada
durduğu için kayıp yok, ama migration çalıştıktan sonra arka uç yeniden
başlatılmadan tablo boş kalıyor. Yükleme açılışta olduğu için tek başlatma
yetiyor.

**`0` kimliğinin kaynakta kullanılmadığı varsayımı.** Kaynak pazaryeri
`attribute_id = 0` diye bir öznitelik tanımlarsa koşulsuz satırla çakışır.
Yüklemede bu değer reddediliyor ve hata veriliyor; sessizce karışmıyor.

**Öznitelik değeri gelmeyen üründe varsayılan saklanıyor.** Ürün `default`
durumuyla kaydediliyor ve kullanıcı özniteliği sonradan doldurursa eşleşme
değişiyor. Üründe saklanan şey kategori kimliği olduğu için bu kendiliğinden
düzeliyor; ama ürün bu arada ilana gitmişse ilan eski kategoriyle açılmış olur.
İlan açma bu change'in kapsamı dışında, o yüzden burada yalnız not ediliyor.

**On beş kategoride veri "Unisex" için bir hedef taşıyor ama durum
`unavailable`.** Kaynak veride hedef kolonu dolu, çözüm durumu ise karşılığın
olmadığını söylüyor. Hedef bilgisi saklanıyor ama `unavailable` durumu
kazanıyor; ekran "karşılığı yok, seçin" diyor ve hedefi öneri olarak
göstermiyor. Öneriyi göstermek kullanıcıyı yanlış kategoriye yönlendirirdi.

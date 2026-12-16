# Proposal

## Why

Uç kategori eşleşmesi bugün bir kaynak kategoriye hedef pazaryeri başına tek bir
karşılık veriyor. Aktarılan eşleşme verisi bu varsayımı tutmuyor: 144 uç
kategoride hedef pazaryeri, kaynağın tek kategoride tuttuğu şeyi bir özniteliğin
değerine göre birden fazla uç kategoriye bölüyor. Kaynakta "Şapka" tek
kategoriyken hedefte "Erkek Şapka" ve "Kadın Şapka" ayrı uç kategoriler.

Tablo bu boyutu tutamadığı için 136 uç kategorinin eşleşmesi hiç yüklenemedi ve
15 uç kategori **varsayılan** değeriyle yüklendi. İkincisi daha tehlikeli: sistem
o satırın bir varsayılan olduğunu bilmiyor, bu yüzden yanlış kategoriyi doğru
gibi gösteriyor ve hata ilan açılana kadar görünmüyor.

Karar [ADR-0046](../../../docs/02-architecture/adr/tr/0046-kosullu-kategori-eslesmesi.md)
olarak yazıldı.

## What Changes

- **BREAKING** `catalog.category_mappings` tablosunun birincil anahtarı
  `(source_marketplace, source_external_id, target_marketplace)` iken
  `(source_marketplace, source_external_id, target_marketplace, attribute_id,
  attribute_value_id)` olur. Koşulsuz satır boş öznitelik alanlarıyla durur.
- Tabloya `attribute_id`, `attribute_name`, `attribute_value_id`,
  `attribute_value_name` ve `status` kolonları eklenir. `target_external_id`
  boş olabilir hâle gelir.
- Uç kategori başına serbest metin uyarı tutan yeni bir tablo açılır.
- Eşleşme verisi dosya biçimi beş kolon kazanır; uyarılar için ikinci bir dosya
  okunur.
- Eşleşme sorgusu tek satır yerine çözüm sonucu döner: hedef kategori, çözüm
  durumu, gereken öznitelik ve varsa uyarı.
- Kategoriler ekranındaki `PAZARYERİ EŞLEŞMESİ` kolonu çözüm durumunu ve uyarıyı
  gösterir; ürün formu gereken özniteliği yazar.
- Eşleşme verisi yeniden yüklenir: 3361 uç kategorinin tamamı, 508 öznitelik
  kuralı ve 8 uyarı.

### Kapsam dışı

- Pazaryeri kategori ağacının kendisi, senkronu ve değişiklik defteri
  ([ADR-0045](../../../docs/02-architecture/adr/tr/0045-kategori-kaynagi-katalogun-icinde.md)
  yürürlükte, değişmiyor).
- Sistem kategorisi modu. Koşullu eşleşme yalnız akıllı modda anlamlı.
- Pazarama eşleşmesi. Aktarılan veri kümesinde Pazarama yok; o pazaryeri
  eşleşmesiz kalmaya devam ediyor.
- Öznitelik değerinin ürün formunda toplanması. Form zaten kaynağın öznitelik
  kimlikleriyle çalışıyor; bu change yalnız o değeri eşleşmeye bağlar.
- İlan açma. Eşleşmenin ilana nasıl taşındığı ayrı bir iş.

## Capabilities

### New Capabilities

- `catalog/category-mapping`: Bir kaynak uç kategorinin hedef pazaryerindeki
  karşılığının nasıl tek bir cevaba indirgendiği. Ağacın kendisi ve eşleşmenin
  nereden geldiği `catalog/source-category-tree` yeteneğinde kalıyor; bu yetenek
  yalnız çözüm kuralını tanımlıyor.

  Gereksinim başlıkları:
  1. Eşleşme bir kaynak özniteliğinin değerine bağlı olabilir
  2. Öznitelik değeri bilindiğinde koşullu satır kazanır
  3. Koşullu kuralı olan kategoride koşulsuz satır yalnız varsayılandır
  4. Her eşleşme satırı bir çözüm durumu taşır
  5. Hedefi boş satır ile eşleşmesi hiç olmayan pazaryeri ayrı şeylerdir
  6. Uç kategori serbest metin uyarı taşıyabilir
  7. Öznitelik kuralları eşleşmeyle aynı yükleme adımında gelir

### Modified Capabilities

Yok. `catalog/source-category-tree` yeteneği `17-urun-kategorisi` change'inin
içinde duruyor ve henüz ana spec'e geçmedi; bu change onun gereksinimlerine
dokunmuyor, yanına yeni bir yetenek koyuyor.

## Impact

**Şema:** `catalog.category_mappings` anahtarı ve kolonları; yeni
`catalog.category_mapping_notes` tablosu. Yeni migration. Şema adımı boş tablo
kurar, veri dosyadan gelir.

**Domain:** `CategoryMapping` öznitelik ve durum alanları kazanır;
`CategoryMappingViews` çözüm kuralını uygulayan hâle gelir. Yeni
`CategoryMappingStatus` ve uyarı tipi.

**Port:** `CategoryMappingRepository.For` imzası öznitelik değerlerini alır;
uyarıları okuyan yeni bir port ya da aynı port üzerinde yeni bir metot.

**Uygulama:** `ListCategoryTreeHandler` çözüm sonucunu taşır;
`ImportCategoryMappingsHandler` kuralları ve uyarıları da yazar;
`CreateProductHandler` ve `UpdateProductHandler` seçilen kategorinin koşullu
olup olmadığına bakar.

**API:** `/api/v1/catalog/category-tree` yanıtındaki `matches` alanı
`status`, `required_attribute` ve `note` kazanır. `openapi.yaml` güncellenir.
Yeni uç eklenmiyor, `guards` tablosu değişmiyor.

**Masaüstü:** `SmartCategoryBrowser` eşleşme kolonu durumu ve uyarıyı gösterir;
`ProductEditForm` gereken özniteliği yazar.

**Veri:** Eşleşme dosyası yeniden üretilir ve yüklenir. Yükleme yolu
`CATEGORY_MAPPING_FILE` ortam değişkeniyle veriliyor, değişmiyor.

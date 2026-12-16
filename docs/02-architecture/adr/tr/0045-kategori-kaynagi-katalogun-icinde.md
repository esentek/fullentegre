# ADR-0045 — Pazaryeri kategori ağacı Katalog'un içindedir

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-13
- **Karar sahibi:** Yazılım geliştirici
- **Karar türü:** mimari
- **İlgili:** [ADR-0044](0044-kategori-kaynagi.md), [ADR-0004](0004-modul-siniri.md), [ADR-0006](0006-port-yerlesimi.md), [ADR-0016](0016-veritabani.md), [ADR-0041](0041-katalog-kalem-modeli.md)

## Bağlam

[ADR-0044](0044-kategori-kaynagi.md) kategori kaynağını iki kaynaklı hâle
getirdi ve 4. maddesinde pazaryeri ağacını `modules/category/` adında ayrı bir
modül ağacına, `category.*` adında ayrı bir şemaya koydu. Kod yazıldıktan sonra
o ayrımın karşılığı olmadığı görüldü.

**Ayrımın gerekçesi yoktu.** Modül ayırmanın üç meşru sebebi var: ayrı
dağıtım, ayrı ölçekleme, ayrı ekip. Üçü de yoktu. Kategori ağacının tek
müşterisi Katalog; başka hiçbir context kategori sormuyor.

**Ayrım bir context de kurmuyordu.** Bounded context'i belirleyen şey verinin
nereden geldiği değil, kendi dili ve kendi uzmanı olması. "Uç kategori",
"eşleşme" kelimeleri Katalog'un ürün hakkındaki kelimeleri. Pazaryerinden
gelen ağaç, Domain-Driven Design'ın dilinde **dış referans verisi**; onu
çeviren katman da **Anticorruption Layer**, yani tüketen context'in içindeki
bir adapter.

**Ayrım bedel bindiriyordu.** Go'nun `internal/` kuralı yüzünden `main.go`
servisin tiplerini adlandıramadı; bu yüzden ayrı bir dışa açık tip seti ve bir
çeviri cephesi yazıldı, Katalog tarafında bir çeviri daha. Aynı veri üç kez
çevriliyordu ve üç çevirinin tek sebebi modül sınırıydı.

**Ayrım proje kuralına da aykırıydı.** `CLAUDE.md`, kategori eşleştirme
mantığının Katalog context'i içinde, aynı kodda durmasını söylüyor.

[ADR-0016](0016-veritabani.md) şema sınırının **modül** sınırını takip ettiğini
söylüyor ve aynı ADR bunun emsalini taşıyor: stok Katalog'un içinde olduğu için
`inventory` şeması hiç açılmadı. Kod Katalog'a girerse `category.*` şemasının
kalması, Katalog'un kendi dışındaki bir şemadan okuması demek olurdu.

## Karar

### 1 · Pazaryeri kategori ağacı Katalog modülünün içinde yaşar

`modules/category/` kapanır. Ağaç, eşleşme ve değişiklik defteri Katalog'un
ağacına girer:

```
modules/catalog/internal/
  domain/
    source_category.go     pazaryeri kategorisi · yol kuralları
    category_mapping.go    eşleşme · eşleşme görünümü
    category_change.go     değişim türleri · ağaç farkı
  application/
    port.go                üç depo port'u + pazaryeri istemcisi port'u
    command/sync_source_categories_handler.go
    command/import_category_mappings_handler.go
    query/list_category_tree_handler.go · search · changes
  infrastructure/
    postgres/              üç depo
    marketplace/           Trendyol kategori istemcisi
    seed/                  eşleşme CSV okuyucusu
```

Pazaryerine giden istemci Katalog'un `infrastructure/marketplace/` klasöründe
duruyor — Sipariş modülünün pazaryeri karşılayıcılarını kendi
`infrastructure/marketplace/` klasöründe tuttuğu yerin aynısı.

### 2 · Tablolar `catalog` şemasına geçer, `category` şeması kapanır

`marketplace_categories`, `category_mappings` ve `category_changes` artık
`catalog` şemasında. Tablolar birleşmiyor, kolonları değişmiyor; yalnız şema
adı değişiyor. Taşıma bir şema adımıyla yapılıyor ve var olan veri kopyalanıyor
— ağaç yeniden çekilmiyor, defter yeniden kurulmuyor.

**ADR-0044 §4'ün "ayrı şema" gerekçesi düşüyor.** O gerekçe taşınabilirlikti;
taşınabilirliği sağlayan şey şema değil, aşağıdaki port.

### 3 · Sınırı servis port'u değil DEPO port'ları çizer

ADR-0044 §2 ve §3 tek bir `CategorySource` port'u ve onun iki karşılayıcısını
(yerel/uzak) tanımlıyordu. O port kalkıyor. Yerine üç depo port'u geliyor:
`SourceCategoryRepository`, `CategoryMappingRepository`,
`CategoryChangeRepository` — ürün ve kalem deposu neyse bunlar da o.

Seviye kurma, yol şeridi tırmanışı ve arama sınırı **application katmanında**
kalıyor. Servis port'u korunsaydı bu mantık bir adapter'in içine düşerdi.

**İLERİDEKİ AYRI SUNUCU BU KARARLA KAPANMIYOR.** Ağaç gerçekten ayrı bir
sunucuya çıktığında aynı depo port'larının HTTP konuşan bir karşılayıcısı
yazılır; application katmanı değişmez. Port'un olayı bu: taşıma bedelini o güne
bırakıyor. Bugün modül açmak o bedeli öne çekiyor ve karşılığında hiçbir şey
vermiyordu.

### 4 · `/category-service` HTTP uçları kapanır

Altı uç kayıtlıydı ve hiçbirini kimse çağırmıyordu — masaüstü de dahil. Bugün
karşılığı olmayan bir dış yüz, korunması gereken bir yüzdür: `guards`
tablosunda satır tutuyor, openapi'de şema tutuyor, testte yer tutuyor.

Ekranın kullandığı uçlar değişmiyor: hepsi `/api/v1/catalog/...` altında ve
masaüstünde tek satır değişmedi.

## ADR-0044'ten düşen ve duran maddeler

| Madde | Durum |
|---|---|
| §1 kaynak seçilebilir, ayar kurulumun verisi | **yürürlükte** |
| §2 katalog tek bir outbound port üzerinden sorar | **düştü** — üç depo port'u (bu ADR §3) |
| §3 port'un yerel ve uzak iki karşılayıcısı | **düştü** — uzak karşılayıcı o güne kaldı (bu ADR §3) |
| §4 servis ayrı modül ağacı ve ayrı şema; context değil | **düştü** — Katalog'un içinde (bu ADR §1, §2). "Context değil" kısmı duruyor: dokuz context listesi değişmedi |
| §5 ağaç hiçbir zaman tek parça taşınmaz | **yürürlükte** |
| §6 ürün yalnız uç kategoriye bağlanır | **yürürlükte** |
| §7 eşleşme hesaplanmaz, yüklenir | **yürürlükte** |
| §8 ürün iki kategori bağı taşır | **yürürlükte** |
| §9 kaynak ulaşılamazsa ürün kategorisiz bırakılmaz | **yürürlükte** |

## Neden diğerleri değil

### Modül kalsın, ADR-0016'ya istisna yazılsın

Bir kuralı kodun peşinden değiştirmek yanlış yön. Üstelik değiştirilecek kural
bu projenin en çok işe yarayan kurallarından biri: şema sınırı modül sınırını
takip ediyor ve bu yüzden "bu tabloyu kim yazıyor" sorusunun her zaman tek bir
cevabı var.

### Modül kalsın, ileride ayrı sunucuya çıkacak

Sınırı port çiziyor, modül değil. Ayrı sunucu ihtiyacı doğduğunda port'un
ikinci bir karşılayıcısı yazılıyor ve bu bir dosya. Bugün modül açmak o
dosyayı yazdırmıyor, yalnız üç çeviri katmanı ekliyor.

### Tablolar `category` şemasında kalsın, kod Katalog'a girsin

ADR-0016 "her modül yalnız kendi şemasını okur, başka şemaya `SELECT` yok"
diyor. Kod Katalog'da, tablo başka şemadaysa kural çiğneniyor. Şema ayrımının
tek faydası — taşınacak tabloların belli olması — zaten tablo adlarından
okunabiliyor.

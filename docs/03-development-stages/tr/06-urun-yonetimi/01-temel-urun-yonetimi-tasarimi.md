# Temel ürün yönetimi tasarımı

- **Tarih:** 2026-12-12
- **Ekran:** Ürün Yönetimi (Kategoriler · Ürün Ekle · Ürünler)
- **OpenSpec change:** `16-urun-yonetimi-temelleri`

## Ne istendi

Kalemler Yönetimi bitti ama **ne sattığımız** hiçbir yerde yazmıyordu. Ürün
yönetiminin temel tasarımı istendi: menüde `Kalemler Yönetimi`'nin kardeşi
olarak `Ürün Yönetimi`, altında Kategoriler · Ürün Ekle (Tekil / Çoklu) ·
Ürünler.

Bir kural baştan konuldu: **pazaryerindeki ürünler bizden önce de orada.**
Bu uygulamayı bugün alan işletmenin Trendyol'da iki yıllık ilanları var; o
ilanları silip yeniden açmak söz konusu değil. Yani ürün yönetimi tek yönlü
bir "bizden kanala gönder" ekranı olamaz.

## Ürün nedir, kalemden farkı ne

İkisi ayrı kayıt ve ayrı dil konuşuyor.

| | Kalem | Ürün |
|---|---|---|
| Neyin kaydı | Dükkâna giren şey | Sattığımız şey |
| Dili | Depo: stok kodu, birim, tedarikçi, alış maliyeti, reçete | Satış: satış başlığı, satış fiyatı, kategori |
| Stoğu | **Var** — hareketlerin toplamı | **Yok** — bağlı kalemden okunuyor |
| Hepsinin ürünü var mı | Hayır: bıçak, granül, numune satılmıyor | Her ürünün en az bir kalemi var |

```
  URUN          "Sleepy Islak Mendil 30'lu Bahar Kokulu"   89,90 TL
    |            satis basligi, aciklama, kategori, barkod
    |  bag: 1 adet urun = 1 adet kalem
    v
  KALEM         "Bebek bezi 2 numara"   BEZ-2   Adet
    |            stok kodu, birim, tedarikci, alis maliyeti
    v
  DEFTER        +60  +20  = 80
```

Ürünün stoğu sorulduğunda bağlı kalemin defterine bakılıyor. **İkinci bir
defter açılmadı** ve bu bilinçli: aynı fiziksel mal iki yerde sayılsaydı
sipariş geldiğinde hangisinin düşeceği belirsiz kalırdı.

Bir kaleme **birden çok ürün** bağlanabiliyor — aynı mal iki ayrı adla
satılabiliyor ve ikisi aynı stoğu paylaşıyor.

## Üç "kategori" kavramı karışmasın

Bu change'in en çok karışma riski taşıyan yeri burası.

| Terim | Kodda | Neyi gruplar | Stok taşır mı |
|---|---|---|---|
| **ana kalem** | `ItemGroup` | Depodaki kalemleri. "A4 Kağıt" altında üç marka top | **Evet** |
| **kalem türü** | `ItemType` | Hiçbir şeyi. Maliyetin nereye bineceğini söyler; dört değer | Hayır |
| **ürün kategorisi** | `ProductCategory` | Sattığımız ürünleri. "Temizlik › Çöp Poşeti" | Hayır |

Aynı bobin `35cm Poşet Bobini` ana kaleminde durur, türü `üretim
bileşeni`dir ve ürün olarak `Temizlik › Çöp Poşeti` kategorisinde satılır.
Üçü bağımsız.

Pazaryeri kategorisine ileride eşlenecek olan **ürün kategorisidir**.

## Sayfalar

```
  Kalem ve Urun Yonetimi
    > Kalemler Yonetimi          (var)
    > Urun Yonetimi              (yeni)
        Kategoriler
        Urun Ekle
            Tekil Urun Ekle
            Coklu Urun Ekle          <- bekliyor
        Urunler
            Ana Urunler
            Satici / Pazaryeri Urunleri   <- bekliyor
```

**Kategoriler** — ürün kategorisi ağacı. Ekle, güncelle, sil. Yeni kategori
ağaçta seçili olanın altına giriyor; kullanıcı nereye ekleyeceğini önce
ağaçta gösteriyor. Silme onayı kaç ürünün **kategorisiz kalacağını**
yazıyor — ürünler silinmiyor.

**Tekil Ürün Ekle** — iki kart: genel bilgiler (satış başlığı, kategori,
marka, satış fiyatı, KDV, barkod, açıklama) ve bağlı kalemler. Kalem
bağlama reçete ekranındaki seçiciyi yeniden kullanıyor. Altta tek düğme
şeridi: `İptal` · `Sadece Sisteme Ekle`.

**Ana Ürünler** — satıcı şeridi + süzgeç kartı (ürün kategorisi, ara).
Kolonlar: ürün · ürün kategorisi · bağlı kalem · stok · satış fiyatı ·
işlem. Stok sütununun ipucunda nereden geldiği, birden çok kaleme bağlıysa
hangi kalemin kısıtladığı yazıyor.

**Çoklu Ürün Ekle** ve **Satıcı / Pazaryeri Ürünleri** — açılıyor ama
çalışmıyor; neyin eksik olduğunu yazıyorlar. Boş liste "hiç ilanım yok"
diye okunur, oysa ilanlar pazaryerinde duruyor ve henüz çekilemiyor.

## Ne yapıldı

- **Üç yeni tablo:** `catalog.product_categories`, `catalog.products`,
  `catalog.product_items`. `items` ve `stock_movements` değişmedi.
- **Ürünün stoğu hesaplanıyor:** bağlı kalemlerin bakiyesinden
  `floor(bakiye ÷ bağ miktarı)`. Birden çok kaleme bağlıysa **en kısıtlı
  kalem** belirliyor ve adı ekrana yazılıyor.
- **Kategori ağacı** kendi `parent_id`'siyle kuruluyor. Dolaylı döngü
  reddediliyor; alt ağaç özyinelemeli sorguyla okunuyor.
- **Kalem silmeye dördüncü engel:** kalem bir ürüne bağlıysa silinemiyor ve
  hangi ürüne bağlı olduğu yazılıyor. Onay bayrağı bu engeli kaldırmıyor —
  gidecek olan başka bir kaydın dayanağı.
- **Ürün silinince kalem ve defteri duruyor.** Silinen şey satış yüzü.
- **Kategori silinince ürünler kategorisiz kalıyor**, alt kategoriler köke
  çıkıyor. Sessizce üst kategoriye taşınmıyorlar.

## Kapsam dışı bırakılanlar

Hepsi Listeleme modülüne bağlı ve o modül henüz yazılmadı:

- Pazaryerine gönderim (`Sisteme ve Pazaryerlerine Ekle` düğmesi yok)
- Var olan ilanı çekip ürüne bağlama (eşleştirme)
- Varyant (renk/beden)
- Ürün görselleri
- Ürün Ekleme Raporu
- Ürün kategorisi ↔ pazaryeri kategorisi eşlemesi

## Context ve kod

| | |
|---|---|
| Context | `Katalog` |
| Aggregate | `Product`, `ProductCategory` |
| Value object | `ProductItemLink`, `Money`, `Quantity` |
| Şema ve tablo | `catalog.products`, `catalog.product_categories`, `catalog.product_items` |
| Mekanizma | migration · stoğun bağlı kalemden hesaplanması · özyinelemeli ağaç sorgusu · dördüncü silme engeli |
| Backend | `domain/product.go` · `domain/product_category.go` · `application/command/*_product*.go` · `application/query/list_products_handler.go` · `postgres/product_repository.go` · `postgres/product_category_repository.go` |
| Masaüstü | `productcategorypage` · `productlistpage` · `producteditform` · `pendingpage` |

## Uygulanan kararlar

- [ADR-0043](../../../02-architecture/adr/tr/0043-urun-kaydi.md) ürün kaydı —
  bu change'le birlikte yazıldı
- [ADR-0041](../../../02-architecture/adr/tr/0041-katalog-kalem-modeli.md) kalem
  modeli; "ürün ayrı bir kayıt değil" maddesi ADR-0043'e taşındı
- [ADR-0042](../../../02-architecture/adr/tr/0042-al-sat-kalem-turu.md) al-sat
  kalem türü — ürünün dayandığı kalem genellikle bu tür
- [ADR-0040](../../../02-architecture/adr/tr/0040-use-case-yerlesimi.md) command
  / query ayrımı, dosya başına bir use case
- [ADR-0037](../../../02-architecture/adr/tr/0037-kod-ve-belge-dili.md) şema
  İngilizce, anlatım Türkçe
- [ADR-0036](../../../02-architecture/adr/tr/0036-guvenlik-tabani.md) kayıt
  sahipliği — hiçbir ürün sorgusu yalnız kimlikle çalışmıyor
- [ADR-0035](../../../02-architecture/adr/tr/0035-api-sozlesmesi.md) dokuz yeni
  uç `openapi.yaml`'da
- [ADR-0029](../../../02-architecture/adr/tr/0029-test-stratejisi.md) gerçek
  PostgreSQL ile beş test
- [ADR-0025](../../../02-architecture/adr/tr/0025-dogrulama.md) doğrulama tek
  yerde
- [ADR-0017](../../../02-architecture/adr/tr/0017-migration.md) üç migration
- [ADR-0016](../../../02-architecture/adr/tr/0016-veritabani.md) ürün aynı
  şemada; ayrı context olsaydı bakiye hesabı gateway'den geçerdi

## Doğrulama

| Ne | Sonuç |
|---|---|
| Migration | `schema_migrations_catalog` = 17, dirty = false; üç tablo yerinde |
| Go testleri | `./modules/catalog/... ./cmd/server/...` exit 0 |
| Ekran testleri | 38 passed, 0 failed (5 yeni ürün testi) |
| Canlı uçtan uca | 29 kontrol, hepsi geçti |

Canlı testte doğrulananlar: kategori ağacı kuruluyor ve aynı üst altında
aynı ad reddediliyor · dolaylı döngü 409 veriyor · ürün açılıp kaleme
bağlanıyor · başlıksız ve bağsız ürün reddediliyor · ürünün stoğu kalemin
defterinden geliyor · kaleme giriş yapılınca ürün stoğu 60'tan 80'e
çıkıyor · iki kaleme bağlı sette en kısıtlı kalem belirliyor ve adı
dönüyor · ürüne bağlı kalem silinemiyor · ürün silinince kalemin bakiyesi
değişmiyor · kategori silinince ürün kategorisiz kalıyor.

## Açık kalan

- **Kalem ürüne bağlıyken silme** şimdilik reddediliyor. Onaylanabilir bir
  engel olup olmayacağı ekranda görülünce karara bağlanacak
  (ADR-0043 "koda bırakılan").
- **Pazaryeri tarafı bekliyor.** İki sayfa açılıyor ama çalışmıyor; ikisi de
  Listeleme modülüne bağlı.

---

## 2026-12-15 · Listeleme modülü açıldı

**OpenSpec change:** `20-urun-gonderimi-ve-ilan-yonetimi`

**Ne istendi:** Yukarıdaki "Listeleme modülü henüz yazılmadı" notu artık geçerli
değil. Modül açıldı.

**Ne yapıldı:** `modules/listing/` açıldı ve change 19 ile change 20'nin kanal
tarafı oraya taşındı: kanal hedefleri, kanal değerleri, aktarım şablonları,
öznitelik şeması, gönderim kuyruğu ve ilanın pazaryerindeki durumu. Katalog
ürünün bizdeki varoluşunu, stoğu, üretimi ve kategori ağacını tutmaya devam
ediyor. İki modül birbirinin içini görmüyor; Listeleme ürünü Katalog'un dışa
açık yüzünden okuyor.

Bu iş bir düzeltmeydi: ADR-0041 ilanı zaten `Listeleme`'ye vermişti, kod ona
uymuyordu.

**Context ve kod:** `Listeleme` · `listing.channel_publications` ·
`listing.product_dispatches` · `listing.transfer_templates`

**Kararlar:** [ADR-0055](../../../02-architecture/adr/tr/0055-listeleme-context-i.md)
Listeleme kendi modülünde

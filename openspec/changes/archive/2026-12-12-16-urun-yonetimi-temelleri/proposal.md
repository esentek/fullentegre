# Proposal

## Why

Kalemler Yönetimi bitti: dükkâna giren her şey kalem olarak kaydediliyor,
stoğu defterde duruyor, raporlarda okunuyor. Ama **ne sattığımız** hiçbir
yerde yazmıyor.

Kalem kaydı deponun dili: stok kodu, birim, tedarikçi, alış maliyeti,
reçete. Satışın dili başka: satış başlığı, satış fiyatı, kategori, görsel.
Bebek bezini "BEZ-2 · Adet · Sleepy · 18 TL alış" diye tanımlamak depo için
yeterli; müşteriye "Sleepy Islak Mendil 30'lu Bahar Kokulu · 89,90 TL" diye
sunmak için ikinci bir kayıt gerekiyor.

İkinci bir gerçek daha var ve tasarımı o belirliyor: **pazaryerindeki
ürünler bizden önce de orada.** Bu uygulamayı bugün alan bir işletmenin
Trendyol'da iki yıllık ilanları var. O ilanları silip yeniden açmak söz
konusu değil. Yani ürün yönetimi tek yönlü bir "bizden kanala gönder"
ekranı olamaz; var olan ilanı bizim ürünümüze **bağlayabilmesi** gerekiyor.

Bu change ürün yönetiminin **temel tasarımını** kuruyor: ürün kaydı, ürün
kategorisi, ürünün kalemlere bağlanması ve ekran iskeleti. Pazaryerine
gönderim ve ilan eşleştirme bu change'de YOK — ikisi de Listeleme
modülünü gerektiriyor ve o modül henüz yazılmadı.

## What Changes

- **Ürün kaydı Katalog'a giriyor.** Kalemden AYRI bir kayıt: satış başlığı,
  açıklama, satış fiyatı, KDV, marka, kategori, barkod.
- **Ürünün stoğu saklanmıyor.** Bağlı kalemlerin defterinden okunuyor. İkinci
  bir defter yok; aynı fiziksel mal iki yerde sayılmıyor.
- **Ürün ↔ kalem bağı miktarlı.** `1 adet ürün = n adet kalem`. Al-sat
  üründe bağ 1:1; paketlenmiş sette setin kendisi bir kalem.
- **Ürün kategorisi ayrı bir ağaç.** Ana kalem (kategori) ile aynı şey
  DEĞİL: ana kalem depodaki kalemleri gruplar, ürün kategorisi sattığımız
  şeyi sınıflar ve ileride pazaryeri kategorisine eşlenecek olan budur.
- **Menüye `Ürün Yönetimi` giriyor**, `Kalemler Yönetimi`'nin **kardeşi**
  olarak:

```
  Kalem ve Urun Yonetimi
    > Kalemler Yonetimi          (var)
    > Urun Yonetimi              (yeni)
        Kategoriler
        Urun Ekle
            Tekil Urun Ekle
            Coklu Urun Ekle
        Urunler
            Ana Urunler
            Satici / Pazaryeri Urunleri
```

- **Kategoriler** — ürün kategorisi ağacı; ekle, düzelt, sil.
- **Tekil Ürün Ekle** — ürünü tanımlayıp kalemlere bağlıyor. Bu change'de
  yalnız `Sadece Sisteme Ekle` çalışıyor.
- **Ana Ürünler** — bizim sistemimizdeki ürünlerin listesi; stok bağlı
  kalemden okunuyor.
- **Çoklu Ürün Ekle** ve **Satıcı / Pazaryeri Ürünleri** — sayfa açılıyor ve
  neden henüz boş olduğunu yazıyor. İkisi de Listeleme modülüne bağlı.

### Kapsam dışı

- **Pazaryerine gönderim.** `Sisteme ve Pazaryerlerine Ekle` düğmesi bu
  change'de YOK. Listeleme modülü, kanal adaptörleri ve outbox gerekiyor.
- **İlan eşleştirme.** Kanaldaki var olan ilanı çekip ürüne bağlama. Aynı
  sebep.
- **Varyant.** Bir ürünün renk/beden varyantları. Ayrı change; pazaryeri
  tarafı varyantı tek ilan altında istiyor ve o kuralı gönderimle birlikte
  kurmak gerekiyor.
- **Ürün görselleri.** Dosya yükleme ve saklama ayrı bir iş.
- **Ürün Ekleme Raporu.** Gönderim olmadan raporlanacak bir şey yok.
- **Ürün kategorisi ↔ pazaryeri kategorisi eşlemesi.**

## Capabilities

### New Capabilities

- `catalog/product`: ürün kaydı — kalemden ayrı satış yüzü, kalemlere
  miktarlı bağ, stoğun bağlı kalemlerden okunması.

  Gereksinimler:
  - `Ürün kalemden ayrı bir kayıttır`
  - `Ürün satış alanlarını taşır`
  - `Ürün kalemlere miktarıyla bağlanır`
  - `Ürünün stoğu saklanmaz, bağlı kalemlerden okunur`
  - `Ürün yalnız sahibi satıcıya görünür`
  - `Ürün listesi süzülür ve sayfalanır`
  - `Ürün silinir, bağlı kalem silinmez`

- `catalog/product-category`: ürün kategorisi ağacı — sattığımız şeyin
  sınıfı; ana kalemden ayrı.

  Gereksinimler:
  - `Ürün kategorisi ana kalemden ayrı bir ağaçtır`
  - `Kategori ağaç olarak kurulur`
  - `Kategori kendini dolaylı olarak içeremez`
  - `Kategori silinince ürünleri kategorisiz kalır`
  - `Kategori yalnız sahibi satıcıya görünür`

### Modified Capabilities

Yok. Kalem tarafındaki hiçbir gereksinim değişmiyor.

## Impact

### Mimari karar

[ADR-0041](../../../docs/02-architecture/adr/tr/0041-katalog-kalem-modeli.md)
bir maddesi düşüyor ve yeni bir ADR gerektiriyor:

- "`Product` ve `StockItem` kod adları düştü; ikisinin yerini `Item` aldı.
  Konuşma dilinde `ürün`, ilanı açılmış bir kalem demek — **ayrı bir kayıt
  değil**."

Ürün artık ayrı bir kayıt. **Yürürlükte kalan maddeleri:** kalem tek kayıt
tipi, tek defter, eldeki miktarın hareketlerden toplanması, kaleme "ürün /
ham madde" tip alanı konulmaması, dokuz context.

Sözlükteki `ürün` maddesi de yeniden yazılacak: bugün iki anlamı var
(`Katalog`'da kalem, `Listeleme`'de ilan), üçüncüsü geliyor.

### Veritabanı

Üç yeni tablo, `catalog` şemasında:

- `catalog.product_categories` — ad, üst kategori, satıcı
- `catalog.products` — satış başlığı, açıklama, satış fiyatı, KDV, marka,
  kategori, barkod, satıcı
- `catalog.product_items` — ürün, kalem, miktar

`catalog.items` ve `catalog.stock_movements` DEĞİŞMİYOR.

### Backend

- `modules/catalog/internal/domain/` — `Product`, `ProductCategory`
- `modules/catalog/internal/application/command/` — ürün ve kategori
  yazma use case'leri
- `modules/catalog/internal/application/query/` — ürün ve kategori listeleri
- `modules/catalog/internal/infrastructure/postgres/` — iki yeni depo
- `openapi.yaml` — ürün ve kategori uçları
- `cmd/server/main.go` — `guards` tablosu; `/catalog` öneki zaten korunuyor,
  yeni önek açılmıyor

### Masaüstü

- `mainwindow` — `Ürün Yönetimi` menü ağacı
- Yeni sayfalar: ürün kategorileri, tekil ürün ekleme formu, ürün listesi,
  iki iskelet sayfa
- `apiclient` — yeni uçlar

### Belge

- Yeni ADR: ürün kaydının Katalog'da ayrı kayıt olması
- `docs/01-domain-design/05-sozluk/05-sozluk.md` — `ürün` maddesi
- `docs/03-development-stages/06-urun-yonetimi/01-temel-tasarim.md`

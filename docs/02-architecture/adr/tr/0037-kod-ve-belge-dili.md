# ADR-0037 — Kod dili ve belge dili

- **Durum:** Kabul edildi
- **Tarih:** 2026-11-29
- **Karar sahibi:** Yazılım geliştirici
- **Karar türü:** iş gereksinimi
- **Değişen madde:** Context adı tablosu ve şema örnekleri →
  [ADR-0041](0041-katalog-kalem-modeli.md). `Stok` / `Inventory` / `inventory`
  satırı düşüyor; `catalog.products` yerine `catalog.items` var. Aşağıdaki
  tabloda ve örneklerde eski adlar duruyor; gövde düzeltilmiyor. **Bu ADR'nin
  kararı — tanımlayıcılar İngilizce, yorumlar ve belgeler Türkçe, iş terimi
  önce sözlüğe yazılır — yürürlüktedir.**
- **İlgili:** [ADR-0005](0005-katmanlar.md), [ADR-0007](0007-zengin-domain.md), [ADR-0041](0041-katalog-kalem-modeli.md)

## Bağlam

Projede iki dil bir arada kullanılıyor. İşin kendisi Türkçe yürüyor — domain
expert Türkçe konuşuyor, iş terimleri Türkçe (`fason kalem`, `fiyat sapması`,
`hedef fiyat`). Kodun yaşadığı ekosistem ise İngilizce.

Kural yazılmazsa karışık kod çıkıyor: aynı dosyada `siparis.Paketle()` ile
`repo.FindByID()` yan yana duruyor, `StokDusurucu` arayüzünü `Repository`
karşılıyor. Bu karışım hem okunurluğu bozuyor hem de bir terimin hangi dilde
yazıldığını her seferinde hatırlamayı gerektiriyor.

## Karar

Kural tek cümle: **koda giren her şey İngilizce, kodu açıklayan her şey Türkçe.**

| Ne | Dil |
|---|---|
| Bounded context adı | İngilizce |
| Modül klasörü, paket adı | İngilizce |
| Tip, aggregate, value object, domain olayı | İngilizce |
| Fonksiyon, metot, değişken, sabit | İngilizce |
| Veritabanı şeması, tablo, kolon | İngilizce |
| Ubiquitous language terimleri — kodda geçen hâli | İngilizce |
| Kod içindeki yorum satırları | **Türkçe** |
| Dosya başlığındaki `ROL` / `KALIP` | **Türkçe** |
| ADR ve `docs/01-domain-design/` belgeleri | **Türkçe** |
| Log mesajları | Türkçe |
| Kullanıcıya dönen hata mesajları | Türkçe |

### Bounded context adları

On context'in İngilizce adı
[03-bounded-contexts](../../../01-domain-design/tr/03-bounded-contexts/03-bounded-contexts.md)
içinde belirlendi; burada o adların modül klasörü ve veritabanı şeması
karşılığı sabitleniyor:

| Türkçe | Context adı | Klasör ve şema |
|---|---|---|
| Hesap bağlantıları | `Sales Platform Accounts` | `accounts` |
| Katalog | `Catalog` | `catalog` |
| Listeleme | `Listing` | `listing` |
| Sipariş | `Order Management` | `order` · şema `orders` |
| Stok | `Inventory` | `inventory` |
| Kargo | `Shipping` | `shipping` |
| Stoksuz tedarik | `Dropshipping` | `dropshipping` |
| İş ortakları | `Business Partners` | `partners` |
| Faturalandırma | `Invoicing` | `invoicing` |
| Kimlik | `Identity & Access` | `identity` |

İki kolon arasındaki fark kasıtlı. **Context adı** belgelerde ve konuşmada
kullanılan tam ad; birden fazla kelime olabiliyor. **Klasör ve şema adı** tek
kelime, çünkü Go paket adları küçük harf ve tek kelime olur — `ordermanagement`
ya da `salesplatformaccounts` okunmuyor. Tip adları paket içinde kısalır:
`order.Order`, `partners.Customer`.

Tek istisna sipariş: Go paketi `order`, veritabanı şeması `orders`. `ORDER`
PostgreSQL'de ayrılmış bir kelime; şema adı `order` olursa her sorguda
tırnak içinde yazılması gerekiyor (`"order".orders`). Şema çoğul yazılarak
bu tırnak zorunluluğu ortadan kalkıyor.

Örnek:

```go
// ROL:     DRIVEN ADAPTER
//          application/order_repository.go'daki Repository
//          outbound port'unu karşılar.
// KALIP:   Adapter (GoF, yapısal)

package postgres

// Save, siparişi ve kalemlerini tek transaction'da yazar.
// Kalemler aggregate root ile birlikte gelir; ayrı repository yok.
func (r *OrderRepository) Save(ctx context.Context, o *order.Order) error {
```

Tanımlayıcılar İngilizce, açıklama Türkçe.

### Veritabanı

Şema adı, tablo adı ve kolon adı **İngilizce**. Modül başına şema
([ADR-0016](0016-veritabani.md)) olduğu için şema adları da modül adlarıyla
birlikte İngilizceye geçiyor:

```sql
orders.orders           orders.order_lines      orders.outbox
inventory.stocks        inventory.processed_events
catalog.products        catalog.product_history
listing.listings        listing.listing_history
partners.customers      shipping.shipments      invoicing.invoices
```

Kolonlar da aynı:

```sql
CREATE TABLE listing.listing_history (
    id            UUID        PRIMARY KEY,
    listing_id    UUID        NOT NULL,
    occurred_at   TIMESTAMPTZ NOT NULL,
    actor         TEXT        NOT NULL,   -- kullanıcı adı ya da pazaryeri adı
    action        TEXT        NOT NULL,   -- sabit liste, ADR-0020
    old_value     TEXT,
    new_value     TEXT
);
```

Migration dosya adları da İngilizce: `0001_orders.up.sql`.

`SELECT` içindeki yorumlar ve migration dosyasının başındaki açıklama Türkçe
kalır.

**İş terimlerinin karşılığı sözlükte tutulur.** `docs/01-domain-design/tr/05-sozluk/`
Türkçe iş terimini İngilizce kod adına eşler. Bir terimin İngilizce karşılığı
kodda tek başına seçilmez; önce sözlüğe yazılır.

```
  fason kalem      ->  SubcontractedItem
  fiyat sapması    ->  PriceDrift
  hedef fiyat      ->  TargetPrice
  gözlenen fiyat   ->  ObservedPrice
```

**Belgelerin İngilizce kopyası sonra yapılır.** 37 ADR'nin İngilizce çevirisi
`docs/02-architecture/adr/en/` altına konacak. Türkçe sürüm asıl kaynak kalır; çeviri
ondan türetilir, tersi olmaz.

## Neden diğerleri değil

### Her şey Türkçe (tanımlayıcılar dahil)

`type Siparis`, `siparis.Paketle()`, `StokDusurucu`. İş diliyle kod dili
birebir aynı oluyor; domain expert kodu okuyabiliyor ve çeviri kaybı yaşanmıyor.
Ubiquitous language açısından en tutarlı seçenek.

İki sebeple reddedildi. Birincisi karışım kaçınılmaz: standart kütüphane ve
bütün bağımlılıklar İngilizce, dolayısıyla `siparis.Paketle()` ile
`context.Context` aynı satırda duruyor ve `SiparisRepository.FindByID` gibi
melez adlar üretiliyor. İkincisi Türkçe karakterler — `ürün`, `fiyat_değişti`
gibi adlar bazı araçlarda ve terminallerde sorun çıkarıyor; karaktersiz
yazıldığında (`urun`, `fiyat_degisti`) zaten Türkçe olmaktan çıkıyor.

### Her şey İngilizce (yorumlar ve belgeler dahil)

Tek dilli proje; uluslararası okuyucu için en rahat. Reddedilme gerekçesi:
geliştiricinin anadili Türkçe ve ADR'ler öğrenme amacıyla da yazılıyor. Bir
kararın gerekçesini ikinci dilde yazmak hem yazarken hem altı ay sonra okurken
kayıp üretiyor. İngilizce kopya ayrı bir klasörde tutulacak.

### Yorumları da İngilizce yazmak

Kodun tamamı tek dilde okunuyor. Reddedilme gerekçesi yukarıdakiyle aynı:
yorumun işi açıklamak, ve açıklama en rahat anadilde yazılıyor. Tanımlayıcı
İngilizce olduğu için kodun yapısı yine evrensel kalıyor; yorum okunmasa da kod
anlaşılıyor.

## Sonuçlar

**İyi yönü**

- Kod tek dilli; melez adlar yok.
- Türkçe karakter sorunu hiç doğmuyor.
- Açıklamalar anadilde, yani gerçekten yazılıyor ve okunuyor.
- Sözlük zorunlu olduğu için bir iş teriminin kod karşılığı tek yerde.

**Bedeli**

- Her yeni iş terimi için İngilizce karşılık bulmak gerekiyor ve bazıları tam
  oturmuyor; sözlük bu yüzden tartışma yeri haline geliyor.
- İngilizce okuyan biri yorumları ve ADR'leri anlamıyor. `docs/02-architecture/adr/en/`
  bu boşluğu kapatacak ama iki sürümün eşzamanlı tutulması iş çıkarıyor.
- Türkçe log ve hata mesajları, projeyi ileride çok dilli yapmak gerekirse
  değişmek zorunda.

**Koda bırakılan**

- Log mesajlarının Türkçe kalması, log'u okuyan bir aracın (örneğin uyarı
  kuralı yazan biri) Türkçe metne bağlanması anlamına geliyor. Bunun yerine
  sabit bir olay kodu kullanılması gerekip gerekmediği kod yazılırken
  değerlendirilecek.

# ADR-0016 — Veritabanı ve şema ayrımı

- **Durum:** Kabul edildi
- **Tarih:** 2026-11-29
- **Karar sahibi:** Yazılım geliştirici ve Claude
- **Karar türü:** teknik tercih
- **Değişen madde:** Şema listesi → [ADR-0041](0041-katalog-kalem-modeli.md).
  `inventory` şeması **açılmıyor** (Stok, Katalog'un içinde) ve
  `catalog.products` yerine `catalog.items` var. Aşağıdaki örnek listede eski
  adlar duruyor; gövde düzeltilmiyor. **Bu ADR'nin kararı — PostgreSQL + pgx,
  modül başına ayrı şema, başka şemaya `SELECT` yok, ORM yok —
  yürürlüktedir.**
- **İlgili:** [ADR-0002](0002-moduler-monolit.md), [ADR-0004](0004-modul-siniri.md), [ADR-0017](0017-migration.md), [ADR-0041](0041-katalog-kalem-modeli.md)

## Bağlam

Modüler monolitte ([ADR-0002](0002-moduler-monolit.md)) kod sınırı `internal/`
ile çizildi ([ADR-0004](0004-modul-siniri.md)). Veritabanı tarafında karşılığı
yoksa sınır yarım kalıyor: Sipariş modülünün SQL'i `stok_hareketleri` tablosunu
okuyabiliyor ve derleyici bunu göremiyor.

Tablo adı önekleriyle (`siparis_`, `stok_`) ayrım yapmak mümkün ama bu bir
isimlendirme alışkanlığı, teknik bir sınır değil: bir `JOIN` iki modülün
tablosunu birleştirdiğinde hiçbir şey uyarmıyor.

## Karar

PostgreSQL ve `pgx` sürücüsü. ORM kullanılmaz, SQL elle yazılır.

**Modül başına ayrı şema.**

```
orders.orders         orders.outbox      orders.processed_events
inventory.stocks      inventory.outbox   inventory.processed_events
catalog.products      catalog.product_history
listing.listings      listing.listing_history
partners.customers
...
```

Her modül yalnız kendi şemasını okur ve yazar. Başka şemaya `SELECT` atılmaz.
Başka modülün verisi gerekiyorsa gateway ([ADR-0012](0012-gateway.md)) ya da
olay ([ADR-0013](0013-event-bus.md)) kullanılır.

**Uygulamanın veritabanı kullanıcısı kısıtlı yetkilidir**, `SUPERUSER` değil
([ADR-0036](0036-guvenlik-tabani.md)).

**Her sorgu satıcı kimliği alır.** Yalnız `id` ile çalışan sorgu yazılmaz
([ADR-0036](0036-guvenlik-tabani.md), kayıt sahipliği).

**SQL her zaman parametreli.** `$1`, `$2`. Kullanıcı girdisi sorgu metnine
birleştirilmez; `ORDER BY` gibi parametre alamayan yerlerde `switch` ile beyaz
liste kullanılır.

## Neden diğerleri değil

### Tek şema (`public`), tablo adı önekiyle ayrım

En az kurulum işi ve raporlama sorguları en kolay. Sınır yok: bir `JOIN` iki
modülün tablosunu birleştirebiliyor ve hiçbir şey engellemiyor. Modül sınırı
kâğıt üstünde kalıyor.

### Modül başına ayrı veritabanı

En katı ayrım. Bedeli ağır: bağlantı havuzu sayısı artıyor, tek bir yedek
dosyası alınamıyor ([ADR-0031](0031-yedekleme.md)), ve modüller arası raporlama
için uygulama katmanında birleştirme yazmak gerekiyor.

Şema ayrımı aynı korumanın büyük kısmını tek veritabanıyla sağlıyor.

### ORM (GORM, ent, sqlc)

GORM yansıma ile çalışıyor; üretilen SQL görünmüyor ve zengin domain modeliyle
([ADR-0007](0007-zengin-domain.md)) çakışıyor — alanlar dışa kapalı olduğu için
ORM onları doldurmak adına etiket ve dışa açık alan istiyor.

`sqlc` daha iyi bir seçenek: SQL yazılıyor, Go kodu üretiliyor. Reddedilme
gerekçesi bir araç kurulumu daha olması ve üretilen tiplerin domain tipleriyle
eşlenmesi için ayrıca dönüşüm kodu gerekmesi. Elle yazılan `rows.Scan`
zinciri uzun ama görünür.

### `database/sql` ve `lib/pq`

Standart kütüphane arayüzü, daha yaygın. `pgx` PostgreSQL'e özel protokolü
doğrudan kullanıyor; `COPY`, `JSONB` ve dizi tiplerinde belirgin biçimde daha
hızlı ve daha az dönüşüm yapıyor. Her iki durumda da üçüncü parti sürücü
gerekiyor ([ADR-0003](0003-go-ve-fiber.md)), dolayısıyla bağımlılık sayısı
açısından fark yok.

## Sonuçlar

**İyi yönü**

- Şema adı sorguda görünüyor; başka modülün tablosuna erişim kod incelemesinde
  hemen farkedilir.
- Tek veritabanı, tek yedek dosyası, tek bağlantı havuzu.
- SQL görünür; yavaş sorgu doğrudan okunabiliyor.

**Bedeli**

- Modüller arası raporlama için uygulama katmanında birleştirme yazılıyor.
- `rows.Scan` zincirleri uzun ve elle bakım gerektiriyor; alan eklendiğinde
  birkaç yer güncelleniyor.
- Şema ayrımı teknik olarak aşılabilir — kısıtlı yetkili kullanıcı başka şemayı
  göremeyecek biçimde yapılandırılmadıkça kural yine kod incelemesine kalıyor.

**Koda bırakılan**

- Veritabanı kullanıcısına şema bazlı yetki verilmesi (`GRANT USAGE ON SCHEMA
  siparis TO ...`) ile modül sınırının veritabanı düzeyinde de zorlanıp
  zorlanmayacağı. Tek kullanıcıyla başlanacak; sorun çıkarsa ayrıştırılır.

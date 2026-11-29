# ADR-0017 — Veritabanı migration

- **Durum:** Kabul edildi
- **Tarih:** 2026-11-29
- **Karar sahibi:** Yazılım geliştirici ve Claude
- **Karar türü:** teknik tercih
- **İlgili:** [ADR-0016](0016-veritabani.md), [ADR-0030](0030-derleme-ci.md)

## Bağlam

**Migration**, veritabanı şemasını değiştiren sıralı adımlar. Yeni bir tablo,
yeni bir kolon, bir indeks. Her adım bir dosya, dosyalar numaralı, sıra önemli.

Gereken şey: uygulama açıldığında şemanın beklenen sürümde olduğundan emin olmak.
Geliştirme makinesinde elle `CREATE TABLE` çalıştırmak yetmiyor; başka bir
kurulumda hangi adımların uygulandığı bilinmiyor.

## Karar

`golang-migrate/migrate` kütüphanesi, `embed.FS` kaynağıyla.

```go
//go:embed migrations/*.sql
var migrationsFS embed.FS
```

Migration dosyaları derleme zamanında binary'nin içine gömülür. Çalışma anında
dışarıdan dosya okunmaz — tek dosyalık dağıtım
([ADR-0003](0003-go-ve-fiber.md)) korunuyor.

**Modül başına `migrations/` klasörü.**

```
modules/siparis/migrations/0001_siparisler.up.sql
modules/siparis/migrations/0001_siparisler.down.sql
modules/stok/migrations/0001_stoklar.up.sql
```

Her modül kendi şemasını ([ADR-0016](0016-veritabani.md)) kendi migration'larıyla
kurar. Uygulanan adımlar `schema_migrations` tablosunda tutulur; aynı adım iki
kez uygulanmaz.

Migration'lar uygulama açılışında, HTTP sunucusu başlamadan önce koşar. Başarısız
olursa uygulama açılmaz.

## Neden diğerleri değil

### Kendi migration koşucumuzu yazmak

Yaklaşık 80 satır: `embed.FS` içindeki dosyaları oku, `schema_migrations`
tablosundaki en yüksek numarayı bul, sonrakileri sırayla uygula.

Tartışıldı ve reddedildi. Gerekçe iki uç durum:

**Kirli durum (dirty state).** Bir migration yarısında patlarsa veritabanı ne
eski ne yeni sürümde. `golang-migrate` bunu `dirty` bayrağıyla işaretliyor ve
sonraki açılışta uygulamayı durdurup elle müdahale istiyor. Kendi
koşucumuz bu durumu farketmezse bir sonraki açılışta aynı migration'ı baştan
uygulamaya çalışıyor ve ikinci bir hata üretiyor.

**Eşzamanlı koşma.** İki süreç aynı anda açılırsa ikisi de migration uygulamaya
çalışıyor. `golang-migrate` veritabanı kilidi alıyor. Tek süreçte bu sorun yok
ama CI'da test konteynerleri paralel koştuğunda
([ADR-0029](0029-test-stratejisi.md)) ortaya çıkabiliyor.

Bu iki durumun doğru ele alınmış olması, 80 satır tasarruftan değerli. Kütüphane
yaklaşık 45 satırlık ince bir sarmalayıcıyla kullanılıyor; `embed.FS` kaynağını
bağlamak ve hata mesajını Türkçeleştirmek dışında iş kalmıyor.

### Atlas, goose, dbmate gibi diğer araçlar

Atlas şema farkını otomatik üretiyor — güçlü ama ayrı bir ikili dosya kurulumu
gerektiriyor ve üretilen farkın gözden geçirilmesi gerekiyor. goose ve dbmate
`golang-migrate`e yakın; belirgin bir üstünlüğü yok, `golang-migrate` daha yaygın.

### ORM'un otomatik şema senkronizasyonu (`AutoMigrate`)

GORM'un `AutoMigrate` özelliği. ORM kullanılmıyor ([ADR-0016](0016-veritabani.md))
ve kullanılsa da reddedilirdi: otomatik senkronizasyon kolon silme ve tip
değiştirme gibi yıkıcı işlemleri öngörülemez biçimde yapıyor.

### SQL'i elle çalıştırmak

Hangi adımın uygulandığı kayıtsız kalıyor; ikinci bir kurulumda şema farkı
bulunamıyor ve hangi `ALTER TABLE`'ın çalıştırıldığı hatırlanmak zorunda.

## Sonuçlar

**İyi yönü**

- Şema sürümü `schema_migrations` tablosunda kayıtlı; hangi adımın uygulandığı
  belli.
- Tek dosyalık dağıtım korunuyor; migration dosyaları binary'nin içinde.
- Modül başına klasör, modül sınırını migration tarafında da sürdürüyor.
- Testler aynı migration'ları koşuyor; test şeması üretim şemasıyla aynı
  ([ADR-0029](0029-test-stratejisi.md)).

**Bedeli**

- Bir üçüncü parti kütüphane daha. Güvenlikle ilgili olmadığı için kütüphane
  kuralına ([ADR-0003](0003-go-ve-fiber.md)) aykırı değil.
- Migration dosyası yazıldıktan sonra **değiştirilemez**; uygulanmış bir adımı
  düzeltmek için yeni bir adım yazmak gerekiyor.
- `down` dosyaları yazılıyor ama pratikte nadiren kullanılıyor; geri alma
  genellikle yedekten dönmekle yapılıyor ([ADR-0031](0031-yedekleme.md)).

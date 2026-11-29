# ADR-0029 — Test stratejisi

- **Durum:** Kabul edildi
- **Tarih:** 2026-11-29
- **Karar sahibi:** Claude
- **Karar türü:** teknik tercih (Docker kullanımı iş gereksinimi)
- **İlgili:** [ADR-0005](0005-katmanlar.md), [ADR-0004](0004-modul-siniri.md), [ADR-0017](0017-migration.md), [ADR-0030](0030-derleme-ci.md)

## Bağlam

Katmanlı bir yapıda ([ADR-0005](0005-katmanlar.md)) her katmanın test maliyeti
ve değeri farklı. Hepsini aynı şekilde test etmek ya çok yavaş ya da çok yüzeysel
oluyor.

Test yazılacağı kesin, ama hangi katmana ne kadar yazılacağı belirlenmezse
testler en kolay yere toplanıyor ve en değerli yerler boş kalıyor.

Seviyelerin dağılımı teknik bir tercih. Docker kullanımı ise iş gereksinimi
olarak belirlendi.

## Karar

Beş seviye.

### 1. Domain testi

En kalabalık katman. Veritabanı yok, sahte nesne yok, hızlı.

```go
func TestStockCannotGoNegative(t *testing.T) {
    s, _ := domain.NewStock("BARKOD1", 5)
    err := s.Reduce(10)
    if !apperr.IsInvalid(err) {
        t.Fatalf("stok 5 iken 10 düşülebildi")
    }
}
```

Saniyeler içinde binlercesi koşuyor. İş kuralı burada test edilir.

### 2. Application testi

Handler testi. Port'lar ([ADR-0006](0006-port-yerlesimi.md)) **elle yazılmış
stub** ile karşılanır.

```go
type stubRepo struct{ saved *domain.Order }

func (s *stubRepo) Save(ctx context.Context, o *domain.Order) error {
    s.saved = o
    return nil
}
```

Test edilen şey orkestrasyon: doğru domain metodu çağrıldı mı, outbox'a satır
yazıldı mı, hata doğru sarmalandı mı.

### 3. Repository testi

**Gerçek PostgreSQL'e karşı**, Docker içinde, `testcontainers-go` ile.

```go
func TestSaveOrder(t *testing.T) {
    db := testdb.Start(t)        // konteyner ayağa kalkar, migration koşar
    defer db.Close()
    ...
}
```

Sahte bir veritabanıyla test edilen SQL hiçbir şey kanıtlamıyor; `ON CONFLICT`
davranışı, şema ayrımı ve indeks kullanımı yalnız gerçek PostgreSQL'de
görülüyor.

Her test kendi transaction'ında çalışır ve sonunda geri alınır; testler
birbirini kirletmiyor. Şema üretimdeki migration'larla kuruluyor
([ADR-0017](0017-migration.md)) — test şeması ile üretim şeması aynı.

### 4. Uçtan uca testi

Az sayıda. HTTP test sunucusu ile tüm yığın: istek → veritabanı → cevap.

Yalnız kritik akışlar: sipariş yutma, fiyat gönderme, stok düşümü.

### 5. Mimari testi

`modules/arch_test.go` ([ADR-0004](0004-modul-siniri.md)). Import kurallarını
zorluyor:

```
domain/      -> üçüncü parti import ederse        KIRMIZI
application/ -> pgx, fiber, zap import ederse     KIRMIZI
domain/, application/ -> başka modülün internal'ı KIRMIZI
```

Ayrıca API sözleşmesi uyum testi ([ADR-0035](0035-api-sozlesmesi.md)) bu
seviyede koşuyor.

### İki kural

**Kütüphane: yalnız standart `testing`.** `testify`, `gomock`, `mockery`
kullanılmıyor. Stub'lar elle yazılıyor; Go'da deyimsel olan bu, çünkü arayüzler
küçük ([ADR-0006](0006-port-yerlesimi.md)) ve elle karşılamak kısa kalıyor.
İstisna `testcontainers-go`; o bir doğrulama kütüphanesi değil,
altyapı aracı ve üretim binary'sine girmiyor.

**Kapsam yüzdesi hedefi yok.** "%80 kapsam" kovalamak anlamsız test yazdırıyor.
Kural şu: iş kuralı olan her şey test edilir, getter ve DTO dönüştürücü edilmez.

## Neden diğerleri değil

### Docker yerine yerel test veritabanı

Önce bu önerildi: kurulu PostgreSQL'de `fullentegre_test` adında ayrı bir
veritabanı, bağımlılık yok, Docker daemon gerekmiyor.

Reddedildi: Docker kullanımı bu projede bir iş gereksinimi. Kurulumun her
makinede aynı davranması ve CI'da ([ADR-0030](0030-derleme-ci.md)) aynı kodun
ek yapılandırma olmadan koşması bu sayede sağlanıyor.

### `docker-compose.yml`'deki PostgreSQL servisi

Test öncesi elle `docker compose up -d`, sonra testler. Kütüphane bağımlılığı
yok.

Reddedilme gerekçesi: adım unutulduğunda testler kırmızı yanıyor ve sebebi
anlaşılmıyor. `testcontainers-go` konteyneri test kodunun kendisi başlatıp
siliyor; unutulacak bir adım yok.

### `testify` ve `gomock`

`testify/assert` okunabilirlik sağlıyor, `gomock` sahte nesneleri üretiyor.
İkisi de çok yaygın.

Reddedilme gerekçesi: elle yazılmış stub, üretilen sahte nesneden okunur ve
testin ne beklediği stub'ın gövdesinde görünüyor. `gomock`'un `EXPECT().Times(1)`
zincirleri testi bir yapılandırma diline çeviriyor. Standart `testing` ile
yazılan test düz Go kodu.

### Her şeyi uçtan uca test etmek

Gerçeğe en yakın test. Yavaş — her test veritabanı ve HTTP gerektiriyor — ve
hata verdiğinde hangi katmanın bozulduğunu söylemiyor.

### Hiç repository testi yazmamak

SQL'in yalnız elle denenmesi. `ON CONFLICT` ifadesinin doğru kolonları
hedefleyip hedeflemediği ve idempotency'nin
([ADR-0019](0019-idempotency.md)) gerçekten çalışıp çalışmadığı o zaman
kanıtlanmamış kalıyor — ve bu ikisi veri bütünlüğünün dayandığı yer. Bu kararın
en önemli maddesi 3. seviye.

## Sonuçlar

**İyi yönü**

- İş kuralı testi hızlı; geliştirirken sürekli koşturulabiliyor.
- SQL gerçekten test ediliyor; idempotency davranışı kanıtlanıyor.
- Mimari ihlal derleme hattında yakalanıyor, kod incelemesine kalmıyor.
- Test şeması üretim şemasıyla aynı migration'lardan kuruluyor.

**Bedeli**

- Docker daemon açık olmak zorunda; kapalıysa 3. ve 4. seviye koşmuyor.
- İlk koşuda PostgreSQL imajı iniyor (yaklaşık 1 dakika), sonra önbellekte.
- Elle yazılan stub'lar, port imzası değiştiğinde elle güncelleniyor.
- Konteyner başlatma her test paketi için ek süre getiriyor; paket başına tek
  konteyner paylaşılarak azaltılıyor.

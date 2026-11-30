# ADR-0018 — Outbox işçisi

- **Durum:** Kabul edildi
- **Tarih:** 2026-11-29
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0013](0013-event-bus.md), [ADR-0014](0014-outbox.md), [ADR-0019](0019-idempotency.md)

## Bağlam

Outbox tablosunda işlenmeyi bekleyen satırlar var ([ADR-0014](0014-outbox.md)).
Bunları okuyup event bus'a ([ADR-0013](0013-event-bus.md)) verecek bir mekanizma
gerekiyor.

## Karar

**Goroutine ve `time.Ticker`.**

```go
func (w *Worker) Start(ctx context.Context) {
    go func() {
        ticker := time.NewTicker(w.interval)
        defer ticker.Stop()
        for {
            select {
            case <-ctx.Done():
                return
            case <-ticker.C:
                w.runOnce(ctx)
            }
        }
    }()
}
```

`ctx` iptal olunca döngü temiz duruyor ([ADR-0027](0027-yasam-dongusu.md)).
Her tur `recover` ile sarılır; bir satırdaki panik süreci düşürmez.

**Bir tur ne yapıyor:**

```
1  processed_at IS NULL olan satırları sırayla oku
2  her satır için bus.Publish(event_name, body)
3  Publish nil döndürdüyse  ->  UPDATE ... SET processed_at = NOW()
   hata döndürdüyse         ->  satır işaretlenmez, sonraki turda tekrar denenir
```

Bu yapı olayın **en az bir kez** ulaşmasını garanti ediyor, tam bir kez değil.
Dolayısıyla handler'ların idempotent olması zorunlu
([ADR-0019](0019-idempotency.md)).

**ROL ve KALIP:**

```go
// ROL:   DRIVING ADAPTER — uygulamayı kendi başına harekete geçirir,
//        dışarıdan bir istek beklemez.
// KALIP: -
```

İşçinin bir GoF kalıbı yok. Yaptığı iş tabloyu yoklamak ve bulduğu satırı bus'a
vermek; bir şeye abone olmuyor, kimse ona haber vermiyor. Observer kalıbı
abone listesini tutan ve haber veren tarafa ait, yani event bus'a
([ADR-0013](0013-event-bus.md)).

**Tek dönüşüm.** Domain olayı ([ADR-0010](0010-domain-olayi.md)) modül içinde
yaşayan bir tip; outbox'a yazılırken integration event'e dönüşür. Bu dönüşüm
**bir kez** yapılır, outbox yazımında. İşçi bu dönüşümü tekrar yapmaz, satırı
olduğu gibi bus'a verir.

Gerekçe: domain olayı modülün iç kavramı, integration event modüller arası
sözleşme. İkisi aynı tip olursa bir modülün iç olay yapısını değiştirmek diğer
modülleri kırıyor.

## Neden diğerleri değil

### Satır başına goroutine

Paralel işleme. [ADR-0013](0013-event-bus.md) ile aynı gerekçelerle reddedildi:
hata kaybı ve sıra kaybı.

### PostgreSQL `LISTEN` / `NOTIFY`

Outbox'a satır yazıldığı anda işçiyi uyandırmak. Ticker'ın gecikmesi ortadan
kalkıyor. Bedeli: `NOTIFY` transaction commit edildiğinde gönderiliyor ama
teslim garantisi yok — dinleyici o anda bağlı değilse bildirim kayboluyor.
Dolayısıyla ticker yine gerekiyor, `NOTIFY` yalnız gecikmeyi kısaltıyor.

Gecikme sorun olmadığı için eklenmedi. Gerekirse sonradan eklenebilir; ticker
yedek olarak kalır.

### Ayrı bir zamanlayıcı süreci (cron)

Harici bir cron işinin uygulamayı HTTP ile dürtmesi. Uygulama tek süreç olduğu
için ([ADR-0002](0002-moduler-monolit.md)) anlamsız; ayrıca işletim sistemi
zamanlayıcısına bağımlılık getiriyor.

### Cron kütüphanesi (`robfig/cron` gibi)

Dakika/saat ifadeleri yazmayı sağlıyor. Outbox işçisinin ihtiyacı sabit aralık;
`time.Ticker` bunu standart kütüphaneyle karşılıyor.

### `SELECT ... FOR UPDATE SKIP LOCKED`

Birden fazla işçinin aynı tabloyu paylaşması için. Tek süreçte tek işçi olduğu
için gerekmiyor. Bir modül ayrı sürece taşınırsa gerekli hale gelir.

## Sonuçlar

**İyi yönü**

- Standart kütüphane, dış bağımlılık yok.
- Uygulama kapanıp açılsa bile işlenmeyen satır kayıp değil.
- İşlenmeyen satır tabloda görünür kalıyor; sorun teşhisi kolay.

**Bedeli**

- Olay ticker aralığı kadar gecikiyor.
- Sürekli hata veren bir handler o satırı tıkıyor ve arkasındaki olaylar
  bekliyor. İşçi deneme sayısını saymalı ve belirli bir eşikten sonra satırı
  "başarısız" olarak işaretleyip loglamalı; aksi halde kuyruk durur.
- Olay en az bir kez ulaştığı için idempotency zorunlu
  ([ADR-0019](0019-idempotency.md)).

**Koda bırakılan**

- Deneme sayısı eşiği ve başarısız satırların nasıl görünür kılınacağı (log,
  panelde uyarı, ya da ikisi). Kod yazılırken belirlenecek.

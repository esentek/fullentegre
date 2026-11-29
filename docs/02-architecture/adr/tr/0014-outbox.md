# ADR-0014 — Outbox ve transaction sınırı

- **Durum:** Kabul edildi
- **Tarih:** 2026-11-29
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0010](0010-domain-olayi.md), [ADR-0013](0013-event-bus.md), [ADR-0018](0018-outbox-iscisi.md), [ADR-0019](0019-idempotency.md)

## Bağlam

Sipariş kaydedildi ve `OrderPlaced` olayı üretildi. İki iş var: aggregate
tabloya yazılacak, olay diğer modüllere ulaştırılacak.

Bunlar ayrı yapılırsa iki başarısızlık senaryosu çıkıyor:

```
kaydet  ->  OK      yayınla ->  PATLADI    olay kayboldu, stok düşmedi
yayınla ->  OK      kaydet  ->  PATLADI    stok düştü, sipariş yok
```

Ne kadar dikkatli yazılırsa yazılsın, iki ayrı sistem (veritabanı ve bellek içi
bus) arasında atomik yazma mümkün değil.

## Karar

**Outbox pattern.** Olay, bir mesaj sistemine gönderilmek yerine **aynı
veritabanına, aynı transaction'da** satır olarak yazılır.

```go
err := txm.Run(ctx, func(tx pgx.Tx) error {
    if err := repo.Save(ctx, tx, order); err != nil {
        return err
    }
    for _, event := range order.PopEvents() {
        if err := outbox.Write(ctx, tx, event); err != nil {
            return err
        }
    }
    return nil
})
```

Transaction geri alınırsa ikisi de geri alınıyor. Sipariş var ama olay yok, ya da
olay var ama sipariş yok — bu durumlar imkânsız hale geliyor.

**Transaction yönetimi `application/` katmanında, açıkça.**

```go
txm.Run(ctx, func(tx pgx.Tx) error { ... })
```

Kapanış (closure) biçiminde. `txm.Run` içinde `defer tx.Rollback(ctx)` bulunur;
fonksiyon hata dönerse geri alma otomatik.

**Transaction modül sınırını geçmez** ([ADR-0012](0012-gateway.md)).

**Repository outbox'ı bilmez.** `repo.Kaydet` yalnız aggregate'i yazar. Outbox
yazımı ayrı bir çağrı, `application/` katmanında. Gerekçe: repository'nin
sorumluluğu tek — aggregate kalıcılığı.

Outbox tablosu her modülün kendi şemasındadır
([ADR-0016](0016-veritabani.md)):

```sql
CREATE TABLE orders.outbox (
    id           UUID        PRIMARY KEY,
    event_name   TEXT        NOT NULL,
    body         JSONB       NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    processed_at TIMESTAMPTZ
);
```

## Neden diğerleri değil

### Kaydet, sonra yayınla (outbox yok)

En az kod, en az yapı. İki başarısızlık senaryosu yukarıda ve ikisi de pratikte
görülüyor — özellikle biriken değerlerde (müşteri harcama toplamı, stok sayacı)
yarıda kalan bir akış veriyi sessizce bozuyor.

### Değişiklik veri yakalama (change data capture)

PostgreSQL'in çoğaltma akışını (logical replication) okuyup olayları tablolardan
türetmek. Hazır araçlarla yapılıyor ve outbox tablosu gerekmiyor.

Reddedilme gerekçesi: ayrı bir süreç, ayrı yapılandırma, ve olaylar tablo
değişikliğinden türetildiği için iş anlamı taşımıyor. `UPDATE siparisler SET
status='packed'` satırından `OrderPacked` olayını çıkarmak için
yorumlama kodu yazmak gerekiyor.

### İki fazlı commit (2PC)

Veritabanı ve mesaj sistemi arasında dağıtık transaction. Tek süreçte,
bellek içi bus ile anlamsız; ayrıca PostgreSQL tarafında hazırlanmış
transaction (prepared transaction) yönetimi işletme yükü getiriyor.

### Transaction'ı gizli bir dekoratörle sarmak

Handler transaction'ı hiç görmüyor; bir dekoratör katmanı açıp kapatıyor. Temiz
görünüyor ve unutulması imkânsız oluyor.

Reddedilme gerekçesi [ADR-0011](0011-mediator-yok.md) ile aynı: dekoratör hattı
olmadığı için sarmalayacak yer yok. Ayrıca görünür `txm.Run` çağrısı, transaction
sınırının nerede başlayıp bittiğini okuyan kişiye doğrudan gösteriyor.

## Sonuçlar

**İyi yönü**

- Aggregate ile olay arasında tutarsızlık imkânsız.
- Uygulama olay yayınlanmadan kapanırsa satır outbox'ta kalıyor; açılışta
  işleniyor.
- Dış altyapı yok; tek veritabanı yeterli.

**Bedeli**

- Olay anında ulaşmıyor; işçinin tur süresi kadar gecikiyor
  ([ADR-0018](0018-outbox-iscisi.md)).
- Outbox tablosu büyüyor; işlenmiş satırların temizlenmesi gerekiyor.
- Olay **en az bir kez** ulaşıyor, tam bir kez değil. Handler'ların idempotent
  olması zorunlu ([ADR-0019](0019-idempotency.md)).

# ADR-0009 — Aggregate kuralları

- **Durum:** Kabul edildi
- **Tarih:** 2026-11-29
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0008](0008-invariant-korumasi.md), [ADR-0014](0014-outbox.md), [ADR-0016](0016-veritabani.md)

## Bağlam

**Aggregate**, birlikte tutarlı olmak zorunda olan nesne kümesi. **Aggregate
root** o kümenin dışarıya açık tek girişi. Sipariş ve kalemleri bir aggregate:
kalem siparişten bağımsız yaşamıyor, sipariş kaleminin geçerliliğinden sorumlu.

Üç soru cevaplanmalı: kimlik nereden geliyor, bir transaction'da kaç aggregate
değişiyor, repository neyi yüklüyor.

## Karar

**1. Kimliği kod üretir, veritabanı değil.**

```go
id := OrderID(uuid.NewString())
order, err := NewOrder(id, satici, kalemler)
```

`SERIAL` ya da `IDENTITY` kullanılmaz. Gerekçe: nesne veritabanına yazılmadan
önce kimliği olmak zorunda. Domain olayı ([ADR-0010](0010-domain-olayi.md))
kimlik taşıyor ve olay, kayıt işleminden önce üretiliyor. Kimlik veritabanından
gelirse aggregate ile outbox satırını aynı transaction'da yazmak
([ADR-0014](0014-outbox.md)) iki adıma bölünüyor.

İkinci gerekçe: pazaryerinden gelen kayıtlar için idempotency
([ADR-0019](0019-idempotency.md)) iş anahtarıyla çalışıyor; kimliğin sıra
numarası olmaması bu anahtarla çakışmayı engelliyor.

**2. Bir transaction'da tek aggregate değişir.**

İki aggregate aynı transaction'da güncellenmez. Birinci aggregate kaydedilir,
domain olayı yayınlanır, ikinci aggregate o olayı kendi transaction'ında işler
([ADR-0013](0013-event-bus.md)).

Sonuç: iki aggregate arasındaki tutarlılık **eninde sonunda** sağlanıyor, anında
değil. Bunun kabul edilebilir olduğu domain vizyonunda yazılı.

**3. Repository yalnız root yükler ve kaydeder.**

```go
type Repository interface {
    Bul(ctx context.Context, satici SellerID, id OrderID) (*Order, error)
    Save(ctx context.Context, o *Order) error
}
```

`OrderLine` için ayrı repository yok. Kalemler siparişle birlikte yükleniyor,
siparişle birlikte kaydediliyor. Kalem tek başına sorgulanmıyor.

Her sorgu satıcı kimliği alır — yalnız `id` ile çalışan sorgu yazılmaz
([ADR-0036](0036-guvenlik-tabani.md), kayıt sahipliği kuralı).

## Neden diğerleri değil

### Kimliği veritabanının üretmesi (`SERIAL`)

En yaygın yaklaşım, en az kod. Bedeli yukarıda: nesne kaydedilene kadar kimliksiz
kalıyor, outbox satırı ikinci bir adıma düşüyor, ve kimlik tahmin edilebilir hale
geliyor (`/siparis/41` varsa `/siparis/42` de vardır — kayıt sahipliği kuralı
olmasa ciddi bir açık).

### Bir transaction'da birden fazla aggregate güncellemek

Anında tutarlılık sağlıyor ve bazı akışlarda düşünmeyi kolaylaştırıyor. Ama
transaction büyüdükçe kilit süresi uzuyor ve iki aggregate birbirine bağlanıyor;
modül sınırı aşıldığında ([ADR-0012](0012-gateway.md)) bu zaten imkânsız.

Kuralı tek aggregate olarak sabitlemek, modül içi ve modül arası akışın aynı
şekilde çalışmasını sağlıyor.

### Kalem için ayrı repository

`OrderLineRepository.FindByOrderID(...)` biçiminde. Kalem listesini siparişten
bağımsız sorgulamayı mümkün kılıyor. Bedeli: kalem siparişsiz yüklenebildiği için
siparişin invariant'ı (en az bir kalem) dolaşılabiliyor.

Raporlama ihtiyacı için ayrı okuma sorguları yazılır; bunlar aggregate
yüklemez, doğrudan projeksiyon döner.

## Sonuçlar

**İyi yönü**

- Nesne doğduğu anda kimliği var; olay ve outbox tek transaction'a sığıyor.
- Transaction küçük; kilit süresi kısa.
- Aggregate dışından kalem değiştirilemiyor.

**Bedeli**

- UUID bir `SERIAL`'den büyük; indeks boyutu ve okunabilirlik açısından daha
  pahalı.
- Eninde sonunda tutarlılık, "kaydettim ama diğer tarafta henüz yok" durumunu
  mümkün kılıyor. Arayüzün bunu hesaba katması gerekiyor.
- Raporlama için aggregate dışında ayrı okuma sorguları yazılıyor.

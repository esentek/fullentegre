# ADR-0010 — Domain olayı

- **Durum:** Kabul edildi
- **Tarih:** 2026-11-29
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0013](0013-event-bus.md), [ADR-0014](0014-outbox.md), [ADR-0018](0018-outbox-iscisi.md)

## Bağlam

Aggregate bir şey yaptığında ("sipariş paketlendi") başka modüllerin bundan
haberdar olması gerekiyor. Aggregate onları doğrudan çağıramaz — çağırırsa modül
sınırı ([ADR-0004](0004-modul-siniri.md)) ve bağımlılık yönü
([ADR-0005](0005-katmanlar.md)) kırılıyor.

Çözüm domain olayı: aggregate "şu oldu" diye bir kayıt üretiyor, kimin tepki
verdiğini bilmiyor.

## Karar

Aggregate olayları kendi içinde biriktirir, dışarıya kapalı bir listede:

```go
type Order struct {
    ...
    events []DomainEvent
}

func (o *Order) addEvent(e DomainEvent) {
    o.events = append(o.events, e)
}
```

`addEvent` küçük harfle başlar; paket dışından çağrılamaz. Olay yalnız
aggregate'in kendi metotları içinde üretilir:

```go
func (o *Order) Pack() error {
    if o.status != StatusNew {
        return apperr.Invalid("order.invalid_transition", "...")
    }
    o.status = StatusPacked
    o.addEvent(OrderPacked{OrderID: o.id, OccurredAt: time.Now()})
    return nil
}
```

Olayları alan tek yol `PopEvents`:

```go
func (o *Order) PopEvents() []DomainEvent {
    e := o.events
    o.events = nil
    return e
}
```

**Alır ve boşaltır.** İki kez çağrılırsa ikinci çağrı boş döner. Gerekçe: aynı
olayın iki kez yayınlanma riskini yapının kendisi ortadan kaldırıyor.

**Olay için arayüz tanımlanmaz.** `DomainEvent` tek bir işaret arayüzüdür
(`EventName() string` gibi), her olay türü için ayrı arayüz yazılmaz. Olaylar düz
struct'lardır.

Olaylar `application/` katmanında repository kaydından hemen sonra alınır ve
outbox'a yazılır ([ADR-0014](0014-outbox.md)).

## Neden diğerleri değil

### Olayı doğrudan event bus'a yayınlamak (aggregate içinden)

Aggregate bus'ı tutmak zorunda kalıyor; `domain/` bir altyapı nesnesi görüyor ve
[ADR-0005](0005-katmanlar.md) kırılıyor. Ayrıca aggregate testi için bus taklidi
gerekiyor — şu anda hiç gerekmiyor.

### Olay listesini dışa açık tutmak (`Olaylar []DomainEvent`)

Daha az kod. Bedeli: dışarıdan olay eklenebiliyor ve liste iki kez okunabiliyor.
`PopEvents` boşaltma davranışı bu iki riski kapatıyor.

### Olay başına arayüz (`OrderPackedEvent` arayüzü)

Her olay için arayüz, uygulayıcı ve tip doğrulaması demek. Go'da tek uygulayıcısı
olan arayüz genellikle gereksiz. Olaylar veri taşıyor, davranış taşımıyor;
dolayısıyla struct yeterli.

### Event sourcing

Aggregate durumunu olay geçmişinden kurmak. Burada olaylar yalnız haberleşme
aracı; durumun kaynağı tablolar. Gerekçe
[ADR-0007](0007-zengin-domain.md) içinde.

## Sonuçlar

**İyi yönü**

- `domain/` hiçbir altyapı nesnesi görmüyor.
- Aynı olayın iki kez yayınlanması yapı gereği imkânsız.
- Aggregate testi olayları doğrudan kontrol edebiliyor: metodu çağır,
  `PopEvents()` ile doğru olayın üretildiğini doğrula.

**Bedeli**

- `PopEvents` çağrılmazsa olay sessizce kaybolur. Çağrıyı `application/`
  katmanının yapması gerekiyor ve bunu zorlayan bir mekanizma yok; kod
  incelemesine kalıyor.
- Olay tipleri `domain/` içinde durduğu için outbox'a yazılırken ayrı bir
  dönüşüm gerekiyor ([ADR-0018](0018-outbox-iscisi.md)).

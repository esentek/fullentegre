# ADR-0013 — Event bus

- **Durum:** Kabul edildi
- **Tarih:** 2026-11-29
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0010](0010-domain-olayi.md), [ADR-0014](0014-outbox.md), [ADR-0018](0018-outbox-iscisi.md)

## Bağlam

Domain olayı üretildi ([ADR-0010](0010-domain-olayi.md)) ve outbox'a yazıldı
([ADR-0014](0014-outbox.md)). Outbox işçisi onu okuyup ilgili modüllere
dağıtacak. Dağıtımı yapan mekanizma event bus.

Karar verilmesi gerekenler: bus senkron mu asenkron mu çalışacak, kim onu
besleyecek, hata nasıl ele alınacak.

## Karar

**Bus her zaman asenkrondur.** Olay üreten kod, olayı işleyen kodun sonucunu
beklemez. Senkron ihtiyaç gateway ile çözülür
([ADR-0012](0012-gateway.md)) — bus'ın senkron kipi yoktur.

**Bus'ı yalnız outbox işçisi besler.** `application/` katmanı bus'a doğrudan
yayın yapmaz; outbox'a satır yazar, işçi onu alıp bus'a verir.

```mermaid
flowchart LR
    A[application] -->|aynı tx| B[(outbox tablosu)]
    B --> C[outbox işçisi]
    C --> D[event bus]
    D --> E[Stok handler]
    D --> F[İş ortakları handler]
```

Gerekçe şu. Aggregate'in kaydı ile olayın outbox'a yazılması **aynı
transaction'da** oluyor ([ADR-0014](0014-outbox.md)); ikisi birlikte kalıcı
oluyor ya da ikisi birlikte geri alınıyor.

`application/` katmanı bus'a doğrudan yayın yaparsa bu güvence kayboluyor, çünkü
bus bellekte çalışıyor ve veritabanı transaction'ının parçası değil:

```
  1  tx ac
  2  siparisi kaydet                 (tx icinde, henuz kalici degil)
  3  bus.Publish(OrderPlaced) <- BELLEKTE, tx'i tanimiyor
                                        Stok modulu stogu DUSURDU
  4  tx commit edilemedi, geri alindi
  ------------------------------------------------------------------
  sonuc: siparis YOK, ama stok DUSTU
```

3. adım geri alınamıyor. Olay yayınlandığı anda karşı taraf işini yapmış oluyor
ve 4. adımdaki geri alma onu etkilemiyor.

Outbox'ta ise 3. adım bir `INSERT`, yani transaction'ın içinde. Geri alınırsa
olay hiç var olmamış oluyor. Bus'ı yalnız outbox işçisinin beslemesi, bus'ın
ancak transaction kalıcı olduktan sonra devreye girmesini garanti ediyor.

**Yapısı en basit hali.**

```go
// ROL:   COMPOSITION
// KALIP: Observer (GoF, davranışsal) — abone listesini tutar ve olay
//        geldiğinde hepsine haber verir; olay üretenle tüketeni ayırır.

type Bus struct {
    handlers map[string][]Handler
}

func (b *Bus) Publish(ctx context.Context, eventName string, body []byte) error {
    for _, h := range b.handlers[eventName] {
        if err := h.Handle(ctx, body); err != nil {
            return err
        }
    }
    return nil
}
```

Düz döngü. Handler'lar için **goroutine açılmaz**; sırayla çağrılır.

Observer kalıbı bu projede yalnız burada: abone listesi (`handlers`) ve haber
verme (`Publish`) ikisi de bus'ta. Outbox işçisi
([ADR-0018](0018-outbox-iscisi.md)) bus'ı besleyen taraf, kalıbın parçası
değil.

**`Publish` hata döndürür.** Dönen hata outbox işçisine gider; işçi o satırı
"işlendi" olarak işaretleyip işaretlemeyeceğine buna bakarak karar verir
([ADR-0018](0018-outbox-iscisi.md)). Hata yutulmaz.

## Neden diğerleri değil

### Handler başına goroutine açmak

İlk bakışta doğal: olaylar bağımsız, paralel işlenebilir. İki sorun çıkıyor.

Birincisi hata kaybı. Goroutine içindeki hata `Publish`'in dönüş değerine
ulaşmıyor; outbox işçisi satırı başarılı sanıp "işlendi" işaretliyor ve olay
sessizce kayboluyor.

İkincisi sıra kaybı. Aynı aggregate'e ait iki olay (`OrderPlaced`,
`OrderPacked`) paralel işlenirse ikincisi birincisinden önce bitebiliyor.

### `application/` katmanının doğrudan bus'a yayın yapması

En az kod ve en hızlı: olay anında ulaşıyor, gecikme yok. Transaction geri
alındığında olay yayınlanmış kalıyor; stok düşülüyor ama sipariş kaydedilmiyor.
Outbox tam bu sorunu çözmek için var ([ADR-0014](0014-outbox.md)).

### Hazır mesaj kuyruğu (RabbitMQ, NATS, Kafka)

Bus arkasına bir soyutlama koyup ileride broker'a geçmeyi mümkün kılmak. Tek
süreçte, tek ofis bilgisayarında çalışan bir uygulamada broker kurmak, işletmek
ve yedeklemek karşılığında hiçbir şey getirmiyor. Soyutlamanın kendisi de
bedelsiz değil: kullanılmayan bir esneklik için bugün fazladan bir katman
okunuyor.

Bir modül ayrı sürece taşınırsa bu karar yeniden ele alınır; o noktada o sınırda
inbox da gerekir ([ADR-0019](0019-idempotency.md) tetikleyici notu).

### Olay tipine göre arayüz (tip güvenli abonelik)

`Subscribe[T Event](h func(T) error)` biçiminde. Go'da metotlar tip parametresi
alamadığı için ([ADR-0011](0011-mediator-yok.md)) bus metodu bunu sunamıyor.
Fonksiyon olarak yazılsa bile handler listesi `map` içinde `any` olarak
duracağı için tip güvenliği kayboluyor. İsimle eşleme açık ve dürüst çözüm.

## Sonuçlar

**İyi yönü**

- Hata kaybolmuyor; işlenmeyen olay outbox'ta bekliyor ve tekrar deneniyor.
- Aynı aggregate'in olayları üretildiği sırada işleniyor.
- Dış bağımlılık yok; bus yaklaşık 40 satır.

**Bedeli**

- Handler'lar sırayla koştuğu için yavaş bir handler sonrakileri bekletiyor.
- Bir handler sürekli hata verirse o outbox satırı tekrar tekrar deneniyor ve
  arkasındaki olaylar bekliyor. İşçinin bunu farketmesi gerekiyor
  ([ADR-0018](0018-outbox-iscisi.md)).
- Olay adı string olduğu için yazım hatası derleme zamanında yakalanmıyor; olay
  adları sabit olarak tanımlanır.

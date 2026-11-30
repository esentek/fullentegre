# ADR-0027 — Uygulama yaşam döngüsü

- **Durum:** Kabul edildi
- **Tarih:** 2026-11-29
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0015](0015-manuel-dependency-injection.md), [ADR-0017](0017-migration.md), [ADR-0018](0018-outbox-iscisi.md), [ADR-0023](0023-senkronizasyon.md)

## Bağlam

Uygulamada aynı anda çalışan birkaç şey var:

```
HTTP sunucusu          istek bekliyor
outbox işçisi          goroutine + ticker
sipariş zamanlayıcısı  goroutine + ticker
ürün zamanlayıcısı     goroutine + ticker
tedarikçi zamanlayıcısı goroutine + ticker
```

İki soru: açılış sırası ne, ve kapanırken bunlar nasıl durduruluyor.

Kapanış önemli, çünkü yarıda kesilen bir iş veri bırakıyor: outbox işçisi olayı
yayınladı ama satırı işaretleyemedi, ya da bir senkron turu sayfanın yarısında
kesildi.

## Karar

### Açılış sırası

```
1  config.yaml ve .env oku             ([ADR-0028](0028-yapilandirma.md))
2  log kur                              ([ADR-0026](0026-gozlemlenebilirlik.md))
3  veritabanı havuzunu aç
4  migration'ları koştur                ([ADR-0017](0017-migration.md))
      başarısızsa UYGULAMA AÇILMAZ
5  modülleri kur                        ([ADR-0015](0015-manuel-dependency-injection.md))
6  outbox işçisini ve zamanlayıcıları başlat
7  HTTP sunucusunu başlat
```

Migration adımı HTTP'den önce. Şema beklenen sürümde değilse istek kabul
edilmiyor.

### Kapanış (graceful shutdown)

```go
rootCtx, cancel := signal.NotifyContext(context.Background(),
    os.Interrupt, syscall.SIGTERM)
defer cancel()
```

`rootCtx` bütün arka plan işlerine geçiyor. `Ctrl+C` ya da `SIGTERM` geldiğinde:

```
1  rootCtx iptal olur
2  HTTP sunucusu yeni istek almayı bırakır, mevcut istekleri bitirir
      zaman sınırı: 15 sn
3  zamanlayıcılar ve outbox işçisi döngüden çıkar
      çalışan bir tur varsa ctx üzerinden iptal olur
4  veritabanı havuzu kapanır
5  süreç çıkar
```

Zaman sınırı dolarsa süreç yine çıkıyor; sonsuza kadar beklemiyor.

Arka plan işlerinin iptal davranışı: `ctx` iptal olduğunda **çalışan tur
yarıda kesilir**. Bunun güvenli olmasının sebebi iki önceki karar — sayfa sayfa
ilerleme kaydı ([ADR-0023](0023-senkronizasyon.md)) ve idempotency
([ADR-0019](0019-idempotency.md)). Yarıda kalan tur bir sonraki açılışta
kaldığı yerden devam ediyor.

### Sağlık kontrolü (healthcheck)

İki uç, `api/` katmanında:

```
GET /health/live     süreç ayakta mı
                     her zaman 200 döner, hiçbir şeye bağımlı değil

GET /health/ready    istek alabilir durumda mı
                     veritabanına basit bir sorgu atar
                     migration tamam mı kontrol eder
                     başarısızsa 503
```

İkisinin ayrı olmasının sebebi: "ayakta ama hazır değil" durumu gerçek. Açılışta
migration koşarken süreç ayakta ama istek kabul etmemeli.

Masaüstü istemci bu uçları kullanarak "arka uç hazır" göstergesi gösterebiliyor.

### Panik koruması

Her goroutine turu `recover` ile sarılır:

```go
func (p *Poller) runOnce(ctx context.Context) {
    defer func() {
        if r := recover(); r != nil {
            p.log.Error("tur panik", "ad", p.name, "panik", r)
        }
    }()
    p.work(ctx)
}
```

Gerekçe: tek süreç ([ADR-0002](0002-moduler-monolit.md)). Bir senkron turundaki
panik bütün uygulamayı düşürüyor; ofis ortamında bu kabul edilemez.

`recover` yalnız goroutine sınırında kullanılır, hata taşımak için değil
([ADR-0024](0024-hata-yonetimi.md)).

## Neden diğerleri değil

### Kapanışta hiçbir şey yapmamak (süreci öldürmek)

En az kod. Yarıda kesilen HTTP isteği kullanıcıya hata olarak dönüyor, yarıda
kesilen transaction geri alınıyor (PostgreSQL bağlantı kopunca otomatik).

Veri kaybı olmuyor ama kullanıcı deneyimi kötü: kaydet düğmesine basıldığı anda
kapanırsa kullanıcı kaydın olup olmadığını bilmiyor. 15 saniyelik bekleme bu
durumu ortadan kaldırıyor.

### Migration'ı HTTP'den sonra koşturmak

Uygulama daha hızlı açılıyor. Şema eski haldeyken gelen istekler SQL hatası
alıyor ve kullanıcıya "beklenmeyen hata" dönüyor. Sebebi anlaşılmaz bir hata
yerine açılmayan bir uygulama tercih ediliyor.

### Migration'ı ayrı bir komutla çalıştırmak

`fullentegre migrate` gibi. Üretimde doğru yaklaşım: dağıtım adımı olarak bir
kez koşuyor. Burada reddedildi çünkü kurulum tek ofis bilgisayarında ve
kullanıcı bir komut satırı adımı çalıştırmayacak. Açılışta otomatik koşması
gerekiyor.

### Tek sağlık kontrolü ucu

`GET /health` tek uç. İki durumu ayırt edemiyor; açılış sırasında "ayakta ama
hazır değil" durumu "çökmüş" ile aynı görünüyor.

### `init()` ile otomatik başlatma

Gerekçe [ADR-0015](0015-manuel-dependency-injection.md) içinde: sıra garantisi yok.

## Sonuçlar

**İyi yönü**

- Şema uyuşmazlığı istek kabul edilmeden yakalanıyor.
- Kapanışta çalışan istekler bitiyor; kullanıcı yarım iş görmüyor.
- Bir modülün paniği uygulamayı düşürmüyor.
- Masaüstü istemci arka ucun hazır olup olmadığını sorabiliyor.

**Bedeli**

- Kapanış 15 saniyeye kadar sürebiliyor; geliştirme sırasında yeniden başlatma
  yavaşlıyor.
- `recover` bir paniği yutuyor; log'a yazılıyor ama uygulama hatalı durumda
  çalışmaya devam ediyor olabilir. Panik log'u bir uyarı olarak izlenmek zorunda
  ([ADR-0026](0026-gozlemlenebilirlik.md)).
- Migration açılışta koştuğu için büyük bir şema değişikliği uygulamanın
  açılmasını geciktiriyor.

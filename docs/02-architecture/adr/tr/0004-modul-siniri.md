# ADR-0004 — Modül sınırı ve import testi

- **Durum:** Kabul edildi
- **Tarih:** 2026-11-29
- **Karar sahibi:** Yazılım geliştirici
- **Değişen madde:** Klasör sayısı ve listesi →
  [ADR-0041](0041-katalog-kalem-modeli.md). `modules/inventory/` **açılmıyor** (Stok,
  Katalog'un içinde), on klasör değil dokuz. Aşağıdaki ağaçta ve örneklerde eski
  ad duruyor; gövde düzeltilmiyor. **Bu ADR'nin kararı — modül sınırı `internal/`
  ile çizilir, `modules/arch_test.go` import testiyle zorlanır, ayrı `go.mod`
  yok — yürürlüktedir.**
- **İlgili:** [ADR-0002](0002-moduler-monolit.md), [ADR-0005](0005-katmanlar.md), [ADR-0016](0016-veritabani.md), [ADR-0041](0041-katalog-kalem-modeli.md)

## Bağlam

Uygulama on bounded context içeriyor ve bunlar tek bir programın içinde modül
olarak yaşıyor ([ADR-0002](0002-moduler-monolit.md)). Bu kararın anlamlı olması
modüllerin gerçekten ayrı kalmasına bağlı.

Sorun şu: **hiçbir şey engellemezse ayrı kalmıyorlar.** Sipariş modülünü yazan
kişi stok bilgisine ihtiyaç duyduğunda en kısa yol Stok modülünün
repository'sini doğrudan çağırmak. Bu çağrı yazıldığı anda iki modül birbirine
bağlanıyor ve kimse farketmiyor, çünkü program derleniyor ve çalışıyor.

Kuralı yazıya dökmek yetmiyor. "Modüller birbirini çağırmasın" cümlesi bir
belgede durursa, acil bir iş geldiğinde ihlal ediliyor ve bir yıl sonra modüller
birbirine geçmiş halde bulunuyor. Sınırın **teknik olarak** zorlanması
gerekiyor.

İkinci sorun katmanlar. [ADR-0005](0005-katmanlar.md) `domain/` katmanının
hiçbir şey import etmemesini, `application/` katmanının altyapı kütüphanesi
görmemesini söylüyor. Bu da aynı şekilde zorlanmak zorunda.

## Karar

### Proje ağacı

```
fullentegre/backend/      Go kodu buraya; desktop/ frontend/ mobil/ ayri agaclar
  cmd/
    server/
      main.go          composition root — her şeyi burada bağlıyoruz
  pkg/                 modüllerin paylaştığı altyapı
    outbox/
    eventbus/
    httpclient/
    ...
  modules/             her bounded context bir klasör
    order/
      module.go        dışarıya açık TEK dosya
      migrations/      bu modülün şema adımları
      internal/        DIŞARIDAN ERİŞİLEMEZ
        api/
        application/
        domain/
        infrastructure/
    inventory/
      ...
    catalog/
      ...
    arch_test.go       import testi
```

On bounded context, on klasör. Hepsinin içi `order/` ile birebir aynı:
`module.go`, `migrations/` ve `internal/` altında dört katman.

Katmanların içinde ne olduğu [ADR-0005](0005-katmanlar.md) içinde.

### `internal/` neyi yapıyor

Go'da `internal` özel bir klasör adı. Kural şu:

```
  modules/order/internal/... icindeki kodu
  YALNIZCA modules/order/ agacinin icindeki kod import edebilir.
```

Yani Stok modülü şu satırı yazarsa:

```go
import "fullentegre/modules/order/internal/domain"
```

program **derlenmiyor.** Hata şöyle geliyor:

```
use of internal package fullentegre/modules/order/internal/domain not allowed
```

Bu bir anlaşma, bir yorum satırı ya da bir inceleme kuralı değil — Go
derleyicisinin kendi kuralı. Kimsenin hatırlamasına, kimsenin kontrol etmesine
gerek yok; ihlal derleme hatası.

Soruyu doğrudan cevaplamak gerekirse: evet, `internal/` tam olarak "başka modül
buraya erişemesin" demek için var.

### Dışarıya açık tek yüz

Modülün dışarıya gösterdiği tek dosya `module.go`. Diğer modüller ve `main.go`
yalnızca onu görüyor:

```go
// modules/inventory/module.go

type Module struct { /* ... */ }

func NewModule(pool *pgxpool.Pool, bus eventbus.Bus, log *slog.Logger) *Module
func (m *Module) RegisterRoutes(r fiber.Router)
func (m *Module) Reduce(ctx context.Context, sellerID SellerID, barcode Barcode, quantity int) error
```

İçteki repository, handler ve aggregate tipleri dışarıdan görünmüyor. Bir modülün
iç yapısı değiştiğinde diğer modüller etkilenmiyor, çünkü onları hiç görmüyorlardı.

Modüller arası iletişim yalnız iki yoldan: senkron çağrı için gateway
([ADR-0012](0012-gateway.md)), asenkron haberleşme için outbox
([ADR-0014](0014-outbox.md)).

### İmport testi

`internal/` modüller arasını kapatıyor ama **katman kurallarını**
([ADR-0005](0005-katmanlar.md)) zorlamıyor. Go'nun böyle bir kuralı yok: aynı
modül içinde `domain/` paketi `pgx`'i import edebilir ve derleyici susar.

Bu yüzden `modules/arch_test.go` yazılıyor. Normal bir Go testi; `go/parser` ile
her dosyanın import listesini okuyup şunları kontrol ediyor:

| Katman | Yasaklı import |
|---|---|
| `domain/` | standart kütüphane dışında her şey |
| `application/` | `pgx`, `fiber`, `zap`, `gobreaker`, `retryablehttp`, `prometheus`, `validator` |
| `domain/` ve `application/` | başka bir modülün `internal/`'ı |

İhlal varsa test kırmızı yanıyor ve CI birleştirmeyi engelliyor
([ADR-0030](0030-derleme-ci.md)).

### Tek `go.mod`

Her modül için ayrı `go.mod` oluşturulmaz. Tek modül dosyası, tek sürüm ağacı.

## Neden diğerleri değil

### Modül başına ayrı `go.mod`

Sınırı en katı biçimde zorluyor: bir modül diğerinin kodunu ancak yayınlanmış
bir sürüm üzerinden görebiliyor.

Bedeli ağır. Yerel geliştirmede her modül için `replace` satırı gerekiyor,
derleme bağlamı repo köküne taşınıyor ve konteyner imajına bütün modül
klasörlerinin kopyalanması zorunlu hale geliyor. On modül için bu, her
bağımlılık güncellemesinde on ayrı işlem demek.

`internal/` kuralı aynı korumanın büyük kısmını bedelsiz sağlıyor.

### Yalnız isimlendirme disiplini, teknik engel yok

Kuralı yazıp zorlamamak. Bağlam bölümündeki birinci sorun: ilk acil iş
geldiğinde ihlal ediliyor ve kimse farketmiyor.

### `internal/` yerine düz klasör (`modules/order/domain/`)

Bir klasör seviyesi az, yollar kısa. `internal/` kelimesi gittiği anda Go'nun
kuralı da devre dışı kalıyor: her modül her modülün iç paketini import
edebiliyor ve tek koruma import testi oluyor. Test unutulan bir kütüphaneyi
yakalamıyor; derleyici her zaman yakalıyor.

Bir klasör seviyesi, bu koruma için ödenen makul bir bedel.

### Mimari kontrol aracı (YAML tabanlı linter)

Go'da import kurallarını YAML ile tanımlayan araçlar var. Elle yazılmış ~80
satırlık bir test aynı işi yapıyor, bir bağımlılık daha getirmiyor, ve kuralın
kendisi Go kodu olduğu için okunabiliyor ve hata ayıklanabiliyor.

## Sonuçlar

**İyi yönü**

- `internal/` kuralını derleyici zorluyor; yorum ya da kod incelemesi
  gerekmiyor.
- Katman ihlali testle yakalanıyor ve CI'da görünüyor.
- Tek `go.mod` sayesinde bağımlılık güncellemesi tek yerde.
- Bir modülün iç yapısı değiştiğinde diğerleri etkilenmiyor.

**Bedeli**

- Modüller arası kod paylaşımı yok. Ortak ihtiyaç `pkg/` altına çıkmak zorunda;
  bu da `pkg/`'nin zamanla çöplük olma riskini taşıyor.
- İmport testi elle yazılmış kurallara dayanıyor; yeni bir kütüphane eklenirse
  yasaklı listeye eklenmesi hatırlanmak zorunda.
- `internal/` yolları uzatıyor: `modules/order/internal/application/...`

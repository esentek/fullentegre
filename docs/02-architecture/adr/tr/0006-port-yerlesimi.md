# ADR-0006 — Port yerleşimi

- **Durum:** Kabul edildi
- **Tarih:** 2026-11-29
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0005](0005-katmanlar.md), [ADR-0012](0012-gateway.md)

## Bağlam

Hexagonal architecture iki tür port tanımlar.

```
INBOUND PORT    uygulamaya giriş arayüzü — dış dünya onu çağırır
OUTBOUND PORT   uygulamanın dışarıya ihtiyaç duyduğu arayüz —
                uygulama onu çağırır, altyapı karşılar
```

Soru ikisinin hangi klasörde duracağı. Özellikle repository arayüzünün yeri
tartışmalı: klasik DDD kaynakları domain katmanını işaret ediyor, katmanlı
mimari kaynakları application katmanını.

## Karar

**Outbound port → `application/`**, repository dahil.

```
application/order_repository.go      type Repository interface { ... }
application/stock_reducer.go         type StockReducer interface { ... }
```

Gerekçe Go'nun deyimi: arayüz onu **kullanan** tarafta tanımlanır.
`application/` repository'ye ihtiyaç duyuyor, dolayısıyla arayüzü o tanımlıyor.
`infrastructure/` arayüzü import etmeden, yalnız metot imzalarını karşılayarak
uyuyor — Go'da `implements` anahtar kelimesi yok, uyum örtük.

**Inbound port → `pkg/httpserver/` içinde tek jenerik arayüz.**

```go
type Handler[I any, O any] interface {
    Handle(ctx context.Context, in I) (O, error)
}
```

Use case başına ayrı inbound port arayüzü **tanımlanmaz**. `application/`
içindeki somut handler struct'ları bu jenerik arayüzü karşılar.

**Gateway arayüzü → çağıran modülün `application/`'ında.**

Sipariş modülü Stok modülünden stok düşmesini istiyorsa, arayüzü Sipariş
tanımlar:

```
modules/siparis/application/stock_reducer.go     ← arayüz burada (outbound port)
modules/siparis/infrastructure/stokgw/            ← adapter burada
modules/stok/module.go                            ← Stok'un karşıladığı yer (inbound port)
```

Aynı arayüz iki rolde: çağıran için outbound port, çağrılan için inbound port.

**`domain/` arayüzsüz kalır.** Hiçbir arayüz tanımlamaz, hiçbir arayüz import
etmez.

## Neden diğerleri değil

### Repository arayüzü `domain/` içinde

Klasik DDD yerleşimi. Bu yerleşimde `domain/` kalıcılığın var olduğunu biliyor;
`Save`, `FindByID` gibi isimler bir depolama kavramı taşıyor.

Pratik gerekçe daha belirleyici: `domain/` hiçbir şey import etmiyor
([ADR-0005](0005-katmanlar.md)). Arayüz orada durursa `context.Context`
parametresi domain'e giriyor; `context` standart kütüphane olsa da iptal ve
zaman aşımı bir altyapı kaygısı. Ayrıca sayfalama, sıralama ve filtre
parametreleri repository imzasına girdiğinde bunlar da domain'e sızıyor.

### Ayrı `ports/` paketi

Bütün arayüzlerin tek klasörde toplanması. Bulunması kolay, ama onları kullanan
koddan ayrı duruyor; bir use case'i okumak için iki klasör arasında gidip gelmek
gerekiyor. Ayrıca klasör adı mimari terimi taşıyor ve
[ADR-0005](0005-katmanlar.md) buna karşı.

### Inbound port arayüzünü `api/` içine koymak

İlk düşünülen yerleşim buydu ve geri alındı. Çağrı yönüne aykırı: inbound port'u
somut handler karşılıyor, handler `application/` içinde, dolayısıyla arayüzün
`api/` içinde durması bağımlılığı ters çeviriyor — `application/` kendisini
tanımlayan arayüzü görmek için `api/`'yi import etmek zorunda kalıyor ve katman
kuralı kırılıyor.

### Use case başına inbound port arayüzü

`FetchOrdersUseCase` gibi tek metotlu arayüzler. Her handler için bir arayüz, bir
struct ve bir bağlama satırı demek. Go'da tek uygulayıcısı olan arayüz
genellikle gereksiz; jenerik `Handler[I,O]` aynı işi tek tanımla yapıyor ve
`pkg/httpserver/` içindeki ortak sarmalayıcı bütün uçlara uyguluyor.

## Sonuçlar

**İyi yönü**

- **Outbound port** onu kullanan dosyanın yanında, `application/` içinde; bir
  use case'i okumak için tek klasör yeterli. (Inbound port bu maddenin dışında —
  o `pkg/httpserver/` içinde, çünkü tek ve ortak.)
- `infrastructure/` arayüzü **hiç import etmiyor**: Go'da bir tip, arayüzün metot
  imzalarını karşıladığı sürece o arayüzü sağlar (örtük uyum — duck typing'in
  derleme zamanında kontrol edilen hali). Sonucu: `application/` tek başına
  derleniyor ve test edilebiliyor; adapter değişse ya da silinse `application/`
  dosyalarına dokunulmuyor.
- Jenerik `Handler[I,O]` sayesinde her yeni uç için arayüz yazılmıyor.

**Bedeli**

- Aynı repository arayüzünün iki modülde benzer tanımlanması olabilir; paylaşım
  yok, tekrar var. Modül sınırının bedeli bu.
- Jenerik `Handler[I,O]` yalnızca istek/cevap biçimindeki uçlara uyuyor; akış
  (stream) ya da dosya indirme gibi uçlar bu kalıba girmiyor ve ayrı yazılıyor.

**Koda bırakılan**

- `pkg/transaction` yöneticisi şu an somut tip olarak enjekte ediliyor, arkasında
  port yok. Go'da ikisi de yaygın; kod yazılırken karara bağlanacak.

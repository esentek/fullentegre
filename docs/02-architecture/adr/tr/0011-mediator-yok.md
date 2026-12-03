# ADR-0011 — Mediator ve command bus kullanılmaz

- **Durum:** Kabul edildi
- **Tarih:** 2026-11-29
- **Karar sahibi:** Yazılım geliştirici
- **Değişen madde:** Handler demetinin şekli ve paketi →
  [ADR-0040](0040-use-case-yerlesimi.md). Aşağıdaki `Application` struct'ı artık
  `api/server.go` içinde `Handlers{Commands, Queries}` olarak duruyor ve
  handler'lar `application/command/` ile `application/query/` paketlerine
  ayrılmış durumda. **Bu ADR'nin kararı — mediator ve command bus kullanılmaz,
  handler doğrudan çağrılır — yürürlüktedir.**
- **İlgili:** [ADR-0003](0003-go-ve-fiber.md), [ADR-0006](0006-port-yerlesimi.md), [ADR-0015](0015-manuel-dependency-injection.md), [ADR-0040](0040-use-case-yerlesimi.md)

## Bağlam

Modüler monolit mimarisinde yaygın bir kalıp var: her modülün tek bir giriş
noktası olur, çağıran taraf hiçbir handler'ı tanımaz, bir komut nesnesi verir ve
bir aracı (mediator) doğru handler'ı bulur.

```
ExecuteCommand<TResult>(ICommand<TResult> command)
```

Bu kalıp C# ve Java dünyasında olgun kütüphanelerle destekleniyor ve üzerine
loglama, doğrulama ve transaction yönetimi gibi ortak davranışlar bir dekoratör
hattı olarak ekleniyor.

Soru: aynı yapı Go'da kurulabilir mi, kurulmalı mı.

## Karar

Mediator ve command bus kullanılmaz. Handler'lar bir `Application` struct'ında
toplanır ve doğrudan çağrılır.

```go
type Application struct {
    FetchOrders *FetchOrdersHandler
    PackOrder   *PackOrderHandler
    CancelOrder *CancelOrderHandler
}
```

`api/` katmanı ihtiyaç duyduğu handler'ı alandan okur:

```go
h.app.PackOrder.Handle(ctx, cmd)
```

Route kaydı modülün kendi işi; `module.go` içindeki `RegisterRoutes` bunu yapar
([ADR-0015](0015-manuel-dependency-injection.md)).

## Neden diğerleri değil

### Tip güvenli mediator — Go'da yazılamıyor

Go'da **metotlar tip parametresi alamaz.** Aşağıdaki kod derlenmiyor:

```go
func (m *Mediator) Send[T any](ctx context.Context, cmd Command[T]) (T, error)
//                      ^^^^^^ method must have no type parameters
```

Fonksiyonlar tip parametresi alabilir, metotlar alamaz. Mediator bir nesne
olduğu için `Send` bir metot olmak zorunda; dolayısıyla C#'taki
`ExecuteCommand<TResult>` imzasının Go karşılığı yok.

Mediator'ı fonksiyon olarak yazmak teknik olarak mümkün ama kazanç getirmiyor:
fonksiyon yine doğru handler'ı bulmak için `any` üzerinden tip anahtarı ya da
yansıma (reflection) kullanmak zorunda, ve derleme zamanı güvenliği orada
kayboluyor. Kalan tek fayda "tek giriş noktası" oluyor, ki bunu `Application`
struct'ı zaten sağlıyor.

### Mediator'ın çözdüğü sorun Go'da mevcut değil

C# ve Java'da import birimi **sınıf**. Bir controller elli handler kullanıyorsa
elli `using` satırı yazıyor ve o elli sınıfa derleme zamanında bağlanıyor.
Mediator bu bağımlılığı tek bir arayüze indiriyor; kalıbın asıl değeri burada.

Go'da import birimi **paket**. Elli handler aynı `application` paketindeyse
birbirlerini import etmeden görüyorlar; `api/` katmanı tek bir
`application` import satırıyla hepsine erişiyor. Çözülecek bir problem yok.

### Dekoratör hattı (loglama, doğrulama, transaction)

Kalıbın en değerli kısmı bu. Go'da dekoratör fonksiyonla kurulabiliyor — çünkü
**fonksiyon** tip parametresi alabiliyor:

```go
func WithLogging[I, O any](h Handler[I, O], log *slog.Logger) Handler[I, O]
```

Yani teknik olarak mümkün. Kurulmama gerekçesi: bu projede ihtiyaç duyulan üç
ortak davranışın hiçbiri bu hatta ihtiyaç duymuyor.

```
loglama      api/ katmanında tek yerde ([ADR-0024](0024-hata-yonetimi.md))
doğrulama    api/ DTO'sunda, pkg/httpserver'da tek çağrı ([ADR-0025](0025-dogrulama.md))
transaction  application/ içinde açıkça: txm.Run(...) ([ADR-0014](0014-outbox.md))
```

Üçüncüsü bilinçli bir tercih: gizli bir sarmalayıcı yerine görünür bir `txm.Run`
çağrısı, transaction sınırının nerede başlayıp bittiğini okuyan kişiye doğrudan
gösteriyor.

### Olay yayını için bus — bu ayrı bir konu

Komut için bus yok ama **olay** için var ([ADR-0013](0013-event-bus.md)). Fark
şu: komutun tek bir alıcısı ve bir dönüş değeri var, dolayısıyla doğrudan çağrı
daha basit ve tip güvenli. Olayın birden fazla alıcısı var ve dönüş değeri yok,
dolayısıyla isimle eşleme (`map[string][]Handler`) uygun.

## Sonuçlar

**İyi yönü**

- Çağrı zinciri okunuyor; "bu istek hangi koda gidiyor" sorusu tanımla gidilerek
  cevaplanıyor.
- Tip güvenliği tam. Yanlış komut tipi derleme hatası.
- Yansıma yok, performans maliyeti yok.

**Bedeli**

- `Application` struct'ı her yeni use case'de bir alan daha alıyor; dosya uzuyor.
- Her handler `main.go`'da elle bağlanıyor ([ADR-0015](0015-manuel-dependency-injection.md)).
  Otomatik kayıt yok; unutulan bir handler derleme hatası vermiyor, yalnız route
  çalışmıyor.
- Tüm komutlara ortak bir davranış (örneğin her komutu loglamak) eklemek
  istenirse tek bir yer yok; elli handler'a tek tek dokunmak gerekiyor.

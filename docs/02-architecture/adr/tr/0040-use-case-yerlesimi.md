# ADR-0040 — Use case yerleşimi: command / query ayrımı

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-02
- **Karar sahibi:** Yazılım geliştirici ve Claude
- **Karar türü:** yapısal
- **İlgili:** [ADR-0005](0005-katmanlar.md), [ADR-0006](0006-port-yerlesimi.md), [ADR-0011](0011-mediator-yok.md), [ADR-0015](0015-manuel-dependency-injection.md), [ADR-0025](0025-dogrulama.md)

## Bağlam

[ADR-0011](0011-mediator-yok.md) aracı (mediator) ve command bus kullanılmamasına
karar verdi: handler'lar bir struct'ta toplanır ve doğrudan çağrılır. **O karar
yürürlükte** — bu ADR onu tartışmıyor.

Tartışılan şey, o ADR'nin henüz kod yazılmadan verdiği iki ikincil ayrıntı:

```
ADR-0011'in varsaydigi          Kod yazilinca ortaya cikan
----------------------          --------------------------
tek duz "Application" struct    iki duzey: Commands + Queries
tek "application" paketi        application/command + application/query
```

`application/` katmanının içi yazılmadan önce kararlaştırılmadığı için üç soru
açık kaldı:

1. Bir use case hangi dosyaya, hangi adla yazılır?
2. Durum değiştiren işler ile yalnız okuyan işler ayrılır mı?
3. Handler demeti hangi pakette durur?

[ADR-0005](0005-katmanlar.md) katmanları, [ADR-0006](0006-port-yerlesimi.md)
port yerleşimini, [ADR-0015](0015-manuel-dependency-injection.md) bağlamayı
tanımladı. Bu üç soru hiçbirinde cevaplanmıyor.

## Karar

### 1 · Use case başına bir dosya, bir struct

Her use case kendi dosyasında yaşar. Adlandırma zorunlu:

```
dosya        <use_case>_handler.go
struct       <UseCase>Handler
yapici       New<UseCase>Handler
istek tipi   <UseCase>Request
```

Örnek:

```
application/command/create_business_partner_handler.go
    type CreateBusinessPartnerRequest struct { ... }
    type CreateBusinessPartnerHandler struct { repo application.BusinessPartnerRepository }
    func NewCreateBusinessPartnerHandler(repo application.BusinessPartnerRepository) *CreateBusinessPartnerHandler
    func (h *CreateBusinessPartnerHandler) Handle(ctx, req *CreateBusinessPartnerRequest) (*application.BusinessPartnerResponse, error)
```

`Handle` metodu [ADR-0006](0006-port-yerlesimi.md)'daki jenerik
`httpserver.Handler[I,O]` arayüzünü örtük olarak karşılar; ayrı bir inbound port
arayüzü yazılmaz.

### 2 · `command/` ve `query/` ayrı paketler

`application/` altında iki alt paket:

```
application/
  port.go                 outbound port arayuzleri (ADR-0006)
  response.go             iki tarafin paylastigi yanit tipleri
  command/                DURUM DEGISTIRENLER  — create, update, delete, deactivate
  query/                  YALNIZ OKUYANLAR     — get, list
```

Ölçüt tek ve kesin: **handler veritabanına yazıyorsa `command/`, yalnız
okuyorsa `query/`.**

Tek istisna **jeton işlemleri**: giriş, jeton yenileme ve çıkış `command/`
altındadır. Yenileme hiçbir satır yazmaz — yalnız iptal listesini ve kullanıcıyı
okur, sonra yeni bir access jetonu üretir. Yine de `query/` altında durması
yanıltıcı olur: ortaya yeni bir kimlik bilgisi çıkıyor, yani oturum durumu
değişiyor. Kural şöyle genişler: **jeton üretmek ya da iptal etmek durum
değişikliğidir.**

Bu CQRS'in yalnız kod yerleşimi tarafı. Ayrı okuma veritabanı, read model ya da
olayla beslenen projeksiyon **kurulmaz**; iki paket de aynı tabloyu aynı
repository üzerinden okur.

`port.go` ve `response.go` `application/` kökünde kalır, çünkü ikisini de hem
`command/` hem `query/` kullanıyor.

Port'lar tek dosyada durmak zorunda değil: konu başına ayrılabilir
([ADR-0006](0006-port-yerlesimi.md) bunu zaten öngörüyor). Örnek, identity
modülünde depo sözleşmeleri `port.go`'da, şifre özütleme sözleşmesi
`credential.go`'da duruyor. Kural şu: kökteki her dosya ya bir outbound port
ya da paylaşılan bir yanıt tipi tanımlar; use case gövdesi köke yazılmaz.

### 3 · Handler demeti `api/server.go` içinde

Demet üç struct olarak modülün `api/` paketinde tanımlanır:

```go
// modules/<ctx>/internal/api/server.go

type Handlers struct {
    Commands Commands
    Queries  Queries
}
type Commands struct { /* *command.XHandler alanlari */ }
type Queries  struct { /* *query.XHandler alanlari  */ }

func Register(router fiber.Router, h Handlers) { /* path -> handler */ }
```

İki gerekçe:

- **Teknik zorunluluk.** Demet `application` paketinde duramaz. `command/` ve
  `query/` paketleri `application`'ı import ediyor (`port.go`, `response.go`
  için); `application`'ın da onları import etmesi Go'da import cycle demek ve
  derleyici reddediyor:

  ```
  imports .../internal/application/command
  imports .../internal/application: import cycle not allowed
  ```

- **Go deyimi.** [ADR-0006](0006-port-yerlesimi.md)'daki kural burada da
  geçerli: tanım, onu **kullanan** pakette durur. Demetin tek kullanıcısı rota
  tablosu, rota tablosu `api/` içinde.
  [ADR-0015](0015-manuel-dependency-injection.md) zaten `api.Register(r, m.orders)`
  biçimini yazmıştı; bu onun uygulanmış hali.

Dosya adı `handler.go` değil **`server.go`**: içinde handler yok, rota tablosu
var. Tekrar eden controller kodu `pkg/httpserver.Serve` içinde
([ADR-0006](0006-port-yerlesimi.md), [ADR-0025](0025-dogrulama.md)).

### 4 · Bağlama yeri `module.go`

Repo ve handler'lar modülün kendi composition root'unda kurulur:

```go
func New(d Deps) *Module {
    repo := infrastructure.NewBusinessPartnerRepo(d.Pool)
    return &Module{handlers: api.Handlers{
        Commands: api.Commands{CreateBusinessPartner: command.NewCreateBusinessPartnerHandler(repo), ...},
        Queries:  api.Queries{ListCustomers: query.NewListCustomersHandler(repo), ...},
    }}
}
```

`main.go` bunu yapamaz: `internal/` altındaki paketleri Go kuralı gereği import
edemez ([ADR-0004](0004-modul-siniri.md)). `main.go`'nun modüle verdiği iki şey
var — veritabanı havuzu ve API router'ı.

Bu, [ADR-0011](0011-mediator-yok.md)'in `Sonuçlar` bölümündeki "her handler
`main.go`'da elle bağlanıyor" ifadesini de düzeltir;
[ADR-0015](0015-manuel-dependency-injection.md) ile uyumlu olan `module.go`'dur.

### Bu ADR'nin değiştirdiği madde

Bu ADR, [ADR-0011](0011-mediator-yok.md)'in handler demetine ilişkin iki
ayrıntısını değiştirir: demetin tek düzey `Application` struct'ı olması ve bütün
handler'ların tek `application` paketinde durması. ADR-0011'in **kararı**
(mediator ve command bus kullanılmaz, handler doğrudan çağrılır) ve gerekçeleri
yürürlüktedir.

## Neden diğerleri değil

### Tek düzey `Application` struct'ı, tek `application` paketi

[ADR-0011](0011-mediator-yok.md)'in varsayımı. Küçük bir context'te çalışıyor.

Reddedilme gerekçesi iki tane. Birincisi okunabilirlik: Katalog gibi yirmi beş
use case'li bir context'te yirmi beş alan tek listede sıralanıyor ve okuyan kişi
hangisinin veritabanına yazdığını, hangisinin yalnız okuduğunu dosya adından
göremiyor. İkincisi dosya boyu: istek tipi, handler struct'ı, yapıcı ve `Handle`
gövdesi aynı pakette biriktiğinde `application` paketi yüz dosyaya çıkıyor ve
içinde arama yapmak gerekiyor.

Bu bir ihlal değil, bir tercih: iki düzey ayrım bedelsiz değil (aşağıdaki
`Bedeli` maddesine bakılır) ama karşılığında niyet dosya yolundan okunuyor.

### Tam CQRS — ayrı okuma modeli ve ayrı veritabanı

Komut tarafı normalize tablolara yazıyor, sorgu tarafı olaylarla beslenen ayrı
bir okuma şemasından okuyor.

Reddedilme gerekçesi: bu projede okuma yükü yok. Tek firma, tek kurulum; en
büyük liste birkaç bin satır. Karşılığında senkronizasyon gecikmesi (eventual
consistency), ikinci bir şema ve projeksiyon işçisi geliyor. Kazanç olmadan
karmaşıklık.

Alınan şey yalnız kod yerleşimi; veri tarafı tek kalıyor.

### Demeti `application` paketine koymak

İlk tercih buydu ve **teknik olarak imkânsız** çıktı: import cycle (yukarıda).
Mümkün kılmanın tek yolu `port.go` ve `response.go` dosyalarını bir alt pakete
(`application/port`) indirmek. Bedeli on bir dosyada import ve tip adı
değişikliği, artı bir paket daha; karşılığı yalnız "demet `application`'da
duruyor" demek. Oransız.

Referans projelerde (Wild Workouts) demet `app/` içinde duruyor, çünkü orada
repository arayüzleri `domain/` içinde ve `app/` kökünde ortak bir port dosyası
yok. Bizde [ADR-0006](0006-port-yerlesimi.md) gereği port `application/`
kökünde, dolayısıyla o yer boş değil.

### Demeti silip `Register`'a parametre vermek

```go
func Register(r fiber.Router,
    create *command.CreateBusinessPartnerHandler,
    update *command.UpdateBusinessPartnerHandler,
    ... yedi parametre )
```

Struct tanımı gitmiş görünüyor. Bedeli: imza her yeni use case'te değişiyor ve
aynı tipten iki handler olduğunda sıranın karışması derleyiciden kaçabiliyor.
[ADR-0015](0015-manuel-dependency-injection.md)'in "parametre sayısı altıyı
geçerse gözden geçirilir" kuralına da ilk use case'te takılıyor.

### Rota tablosunu `module.go` içine almak

`api/server.go` dosyası tamamen kalkıyor, `g.Post(...)` satırları `module.go`'ya
giriyor; üç struct da gereksiz hale geliyor. Çalışır bir seçenek.

Reddedilme gerekçesi: `module.go` o zaman hem composition root hem driving
adapter oluyor, Fiber'ı import ediyor ve HTTP'ye bağımlı hale geliyor. İleride
ikinci bir driving adapter (CLI, kuyruk tüketicisi) eklendiğinde `module.go`
yeniden yazılmak zorunda. Ayrı dosyada rota tablosu, üç satırlık tip tanımı
karşılığında bunu önlüyor.

### Handler başına tek metotlu inbound port arayüzü

`CreateBusinessPartnerUseCase` gibi. [ADR-0006](0006-port-yerlesimi.md) bunu
zaten reddetti; jenerik `Handler[I,O]` aynı işi tek tanımla yapıyor. Burada
tekrar değerlendirildi ve aynı sonuca varıldı: incelenen Go projelerinin
(GoTurkiye, Emre Savcı, Wild Workouts) hiçbiri handler başına arayüz
tanımlamıyor; hepsinde repository arayüzü aggregate seviyesinde tek parça.

## Sonuçlar

**İyi yönü**

- Dosya yolundan niyet okunuyor: `application/query/list_customers_handler.go`
  dosyasının veritabanına yazmadığı adından belli.
- `query/` paketi üçüncü parti hiçbir şey import etmiyor (ölçüldü: yalnız
  `context`, kendi `domain`'i ve `application`). Bağımlılık yönü en temiz
  burada.
- İleride okuma tarafının ayrılması gerekirse sınır zaten çizili; `query/`
  paketine başka bir port verilmesi yeterli, `command/` dosyalarına
  dokunulmuyor.
- Use case başına tek dosya olduğu için iki use case aynı dosyada çakışmıyor.

**Bedeli**

- Dosya sayısı artıyor: yedi use case yedi dosya, artı `port.go` ve
  `response.go`. `partners` modülünde `application/` altında on dosya var.
- Demet `api/` paketinde duruyor; "application'ın handler'larını api mi
  listelemeli" sorusu kapanmıyor. Teknik zorunluluk olduğu için kabul edildi.
- `command/` ile `query/` arasında ortak kod paylaşılamıyor; paylaşılması
  gereken şey `application/` köküne çıkmak zorunda ve o kök zamanla çöplük olma
  riski taşıyor.
- Üç struct tanımı her modülde tekrar ediyor; ortaklaştırılamıyor, çünkü alan
  tipleri modüle özel.

**Koda bırakılan**

- Bir handler hem okuyup hem yazıyorsa (örneğin "varsa güncelle, yoksa oluştur")
  `command/` içine girer. Böyle bir use case çıkana kadar ayrı kural yazılmıyor.
- İzin kontrolü (`CheckPermission`) bir HTTP ucu değil, middleware'in çağırdığı
  bir sorgu. `query/` altında duruyor ve modül onu gateway metodu olarak dışa
  veriyor ([ADR-0012](0012-gateway.md)). Bu kalıbın başka örnekleri çıkarsa
  ayrıca yazılacak.

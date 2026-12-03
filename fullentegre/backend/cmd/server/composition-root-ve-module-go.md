# Composition root ve `module.go`

> Bu dosya tek bir soruya cevap verir: **bağımlılıklar nerede kurulur, niçin
> orada kurulur ve modüler monolitte bu yer neden ikiye bölünür?**

---

## 1 · Nerede kalmıştık

Buraya kadar iki şey tanımlandı:

- **Domain-Driven Design** ile domain'in *ne* olduğu belirlendi: hangi kavram
  hangi sınırın içinde yaşıyor, hangi kelime ne anlama geliyor.
- **Hexagonal mimari** ile domain'in dış dünyadan *nasıl bağımsız kalacağı*
  belirlendi: port'lar (arayüzler) ve adapter'lar (o arayüzleri karşılayan
  somut uygulamalar).

Bir parça eksik kaldı. Port ve adapter ayrımı, "domain veritabanını tanımaz"
der; ama o zaman **veritabanını kim kurar ve handler'a kim verir?** Çünkü
bir yerde birinin somut PostgreSQL bağlantısını açıp somut repository'yi
üretmesi ve onu use case'e vermesi gerekiyor.

İşte o yerin adı **composition root**.

---

## 2 · Composition root nedir

Mark Seemann'ın tanımı: *uygulamanın giriş noktasında, tüm nesne grafiğinin
kurulduğu izole bölüm.* Yeri de "kullanıcı kodunun ilk çalıştığı yere yakın"
olmalıdır — Go'da bu `main` fonksiyonudur.

Sorumluluğu üç maddedir:

1. Bağımlılıkları **oluşturmak** (repository, client, servis, handler).
2. Bağımlılıkları **enjekte etmek** (dependency injection).
3. Uygulamayı **başlatmak**.

Buradaki asıl kural şudur: **somut tipler yalnızca burada görünür.** İç
katmanlardaki hiçbir dosya `NewPostgresRepository()` çağırmaz; onlar yalnızca
arayüzü tanır. Somut olanı seçme işi tek bir yere, composition root'a
hapsedilir. Bağımlılığın tersine çevrilmesi (DIP) pratikte böyle çalışır.

---

## 3 · Klasik tek servis: her şey `main` içinde

Tek modüllü bir uygulamada ya da tek bir mikroserviste bağlamanın tamamı
`main` içinde yapılır. Sıra her zaman aynıdır:

```mermaid
flowchart TD
    A["1 · Driven adapter kurulur<br/>(somut repository, veritabanı bağlantısı)"]
    B["2 · Handler'lar kurulur<br/>(use case'ler)"]
    C["3 · Repository handler'lara enjekte edilir"]
    D["4 · HTTP sunucusu kurulur"]
    E["5 · Rota ↔ handler eşleştirilir"]
    A --> B --> C --> D --> E
```

Bu sıranın karşılığı incelenen iki referans projede birebir görünüyor.

**DDD02 — GoTurkiye (`main.go`):**

```go
couchbaseRepository := couchbase.NewCouchbaseRepository(tp)              // 1
createProductHandler := product.NewCreateProductHandler(couchbaseRepository) // 2 + 3
app := fiber.New(...)                                                    // 4
app.Post("/products", handle[CreateProductRequest, CreateProductRespone](createProductHandler)) // 5
```

**DDD01 — Emre Savcı (`main.go`):**

```go
shipmentRepository := repository.NewShipmentRepository()                 // 1
createShipmentHandler := shipment.NewCreateShipmentHandler(shipmentRepository) // 2 + 3
srv := api.New()                                                         // 4
api.Serve[CreateShipmentRequest, CreateShipmentResponse]("/shipments", createShipmentHandler) // 5
```

Özetle: **veritabanı bağlantısı açılır, handler'lar kurulur ve bu bağlantı
onlara geçirilir, sonra handler'lar router'a verilir** ki HTTP isteği
geldiğinde framework isteği ilgili handler'a yönlendirsin.

> **Altı çizilmesi gereken nokta:** handler somut veritabanını *almaz*.
> Yapıcıya somut repository verilir, ama handler onu kendi alanında **port
> arayüzü** olarak tutar:
>
> ```go
> type CreateBusinessPartnerHandler struct {
>     repo application.BusinessPartnerRepository   // arayüz — PostgreSQL değil
> }
> ```
>
> Bu yüzden handler PostgreSQL'i hiç tanımaz; yarın başka bir depo gelse
> handler'ın tek satırı değişmez. Somut tipi bilen tek yer composition
> root'tur.

---

## 4 · Modüler monolitte `main` tek başına yetmiyor

FullEntegre tek servis değil; on bounded context'in aynı binary içinde
yaşadığı modüler bir monolit. Bütün context'lerin bağlamasını tek `main`
içinde yapmak iki sebeple mümkün değil.

### Sebep 1 — `main` taşar

Her context'in kendi repository'leri ve use case'leri var. On context ×
ortalama yedi handler, `main` içinde yetmiş nesnenin kurulması demek. Yeni
her modülde bu dosya biraz daha büyür ve okunamaz hâle gelir.

### Sebep 2 — Go'nun `internal/` kuralı (asıl engel)

Go'da `internal` klasörü altındaki paketler, yalnızca o `internal`'ın bir üst
klasörü içinden import edilebilir:

```
modules/partners/internal/application/command   ← buraya
modules/partners/                               ← yalnızca buradan erişilir
cmd/server/main.go                              ← erişemez (derleme hatası)
```

Yani `main.go`, `command.NewCreateBusinessPartnerHandler(...)` satırını
**yazamaz**; o paketi import edemez. Bu bir tasarım tercihi değil, derleyici
kuralıdır.

---

## 5 · Çözüm: her modülün kendi composition root'u — `module.go`

Composition root ikiye bölünür. `main` ortak kaynakları üretip dağıtır; her
modül kendi içini kendi kurar.

```mermaid
flowchart TD
    subgraph M["cmd/server/main.go — ORTAK composition root"]
        P["veritabanı havuzu açılır<br/>database.Open(...)"]
        S["HTTP sunucusu kurulur<br/>httpserver.New(...) → srv.API()"]
    end
    subgraph G["modules/partners/module.go — MODÜLÜN composition root'u"]
        R["driven adapter kurulur<br/>infrastructure.NewBusinessPartnerRepo(pool)"]
        H["handler'lar kurulur<br/>repo enjekte edilir"]
        RR["api.Register(router, handlers)<br/>rota ↔ handler"]
    end
    P -->|"Deps{Pool}"| R
    S -->|"apiGroup (fiber.Router)"| RR
    R --> H --> RR
```

### `main`'in modüle gönderdiği iki şey

```go
businessPartnerMod := partners.New(partners.Deps{Pool: pool.Pool})  // 1) veritabanı havuzu
businessPartnerMod.RegisterRoutes(apiGroup)                         // 2) HTTP router'ı
```

- **Veritabanı havuzu:** bağlantı havuzunu her modülün ayrı ayrı açması
  gereksiz ve zararlı olurdu; tek havuz `main`'de açılıp paylaştırılır.
- **API router'ı (Fiber grubu):** modülün rotalarını kaydedeceği yer. Bu
  yüzden `RegisterRoutes` diye ayrı bir fonksiyon var — HTTP framework'ü
  modüle bu fonksiyonla aktarılıyor ki modül handler'larını rotalarla
  eşleştirebilsin.

### `module.go`'nun yaptıkları

```go
func New(d Deps) *Module {
    repo := infrastructure.NewBusinessPartnerRepo(d.Pool)   // somut adapter burada kurulur
    return &Module{
        repo: repo,
        handlers: api.Handlers{
            Commands: api.Commands{
                CreateBusinessPartner: command.NewCreateBusinessPartnerHandler(repo),
                UpdateBusinessPartner: command.NewUpdateBusinessPartnerHandler(repo),
                ...
            },
            Queries: api.Queries{
                GetOwner:      query.NewGetOwnerHandler(repo),
                ListCustomers: query.NewListCustomersHandler(repo),
                ...
            },
        },
    }
}
```

Tek servisli projede `main`'de yapılan işin aynısı; sadece modülün içine
taşınmış hâli. Aynı `repo` örneği bütün handler'lara verilir; her handler
ondan yalnızca ihtiyacı olan metodu çağırır.

---

## 6 · Peki `module.go` içinde niçin üç struct var?

`api.Handlers`, `api.Commands`, `api.Queries` — bunlar ilk bakışta fazladan
bir katman gibi duruyor. Emre Savcı'nın projesinde böyle bir şey yok, handler
doğrudan kullanılıyor. Sebep mimari değil, **Go'nun tip sistemi**.

### Neden kaçınılmaz

Rota tablosu ayrı bir dosyada (`internal/api/server.go`) durduğu için
handler'ların oraya **taşınması** gerekiyor:

```go
api.Register(router, m.handlers)
```

Go statik tipli bir dil. `m.handlers` bir fonksiyon parametresi olarak
geçecekse, **bir tipi olmak zorunda**. "Süslü parantez açıp içine doldurulmuş
isimsiz bir torba" geçilemez. O yüzden `type Handlers struct{...}` tanımı
gerekiyor; struct'ın varlık sebebi tam olarak budur.

### Üç seçenek

| | Rota tablosu nerede | Struct | Bedeli |
|---|---|---|---|
| **A** | `module.go` içinde (`g.Post(...)` orada yazılır) | gerekmez | `module.go` hem composition root hem driving adapter olur; Fiber'ı import eder, rota yönetimini üstlenir |
| **B** | ayrı `internal/api/server.go` | **gerekir** | üç satırlık tip tanımı |
| **C** | ayrı dosya, struct yok | gerekmez | `Register` yedi ayrı parametre alır; yeni her use case'te imza ve çağrı değişir |

**A seçeneğinde** `api/server.go`'ya hiç gerek kalmaz; HTTP istekleri
`module.go` içinde tek tek ele alınır. Çalışır, ama o zaman modülün kurulum
dosyası aynı zamanda router'ı da yönetir — iki ayrı sorumluluk tek dosyada
birleşir.

**C seçeneğinde** struct gider, yerine parametre kalabalığı gelir:

```go
func Register(r fiber.Router,
    create *command.CreateBusinessPartnerHandler,
    update *command.UpdateBusinessPartnerHandler,
    deactivate *command.DeactivateBusinessPartnerHandler,
    del *command.DeleteBusinessPartnerHandler,
    getOwner *query.GetOwnerHandler,
    get *query.GetBusinessPartnerHandler,
    list *query.ListCustomersHandler,
)
```

Aynı tipten iki handler olduğunda sıranın karışması derleyiciden kaçabilir.

### Neden B seçildi

Sorumlulukları ayrı tutmak için:

- `internal/api/server.go` → yalnızca **driving adapter**: hangi path hangi
  use case'e gider.
- `module.go` → yalnızca **composition root**: ne kurulur, neye ne enjekte
  edilir.
- `module.go` Fiber'ı import etmez; HTTP'den bağımsız kalır. İleride ikinci
  bir driving adapter (gRPC, CLI, kuyruk tüketicisi) eklenirse `module.go`
  değişmez, yalnızca yeni bir adapter yazılır.

Bedeli üç satırlık tip tanımı; karşılığı katmanların temiz kalması.

---

## 7 · Kim nerede, tek bakışta

| Dosya | Sorumluluk | Ne bilir |
|---|---|---|
| `cmd/server/main.go` | ortak composition root | her modülün dış yüzünü; `internal/`'ı göremez |
| `modules/<ctx>/module.go` | modülün composition root'u | kendi `internal/` katmanlarını |
| `internal/api/server.go` | driving adapter (rota tablosu) | `application`'ı; `infrastructure`'ı bilmez |
| `internal/application/` | use case'ler (inbound port) | `domain`'i; `api` ve `infrastructure`'ı bilmez |
| `internal/infrastructure/` | driven adapter | `domain`'i |
| `internal/domain/` | iş kuralları | hiçbir şeyi |

Bu yön `modules/arch_test.go` ile otomatik denetleniyor; biri bağımlılığı
ters çevirirse test başarısız olur.

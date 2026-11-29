# ADR-0015 — Manuel dependency injection

- **Durum:** Kabul edildi
- **Tarih:** 2026-11-29
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0006](0006-port-yerlesimi.md), [ADR-0011](0011-mediator-yok.md), [ADR-0012](0012-gateway.md)

## Bağlam

Handler'lar repository'ye, repository veritabanı havuzuna, pazaryeri istemcisi
kimlik çözücüye ihtiyaç duyuyor. Bu zincirin bir yerde kurulması gerekiyor.

İki yaklaşım var: bir container'ın çalışma zamanında çözmesi, ya da bağlamanın
elle yazılması.

## Karar

Bağımlılıklar elle bağlanır. Container kullanılmaz.

**Modül başına bir factory fonksiyonu.**

```go
// modules/order/module.go
//
// ROL:   COMPOSITION
// KALIP: Facade (GoF, yapısal) — modülün dışa açık tek yüzü

func NewModule(
    pool *pgxpool.Pool,
    bus eventbus.Bus,
    ob outbox.Repository,
    stock app.StockReducer,
    shipping app.ShipmentCreator,
    log *slog.Logger,
) *Module
```

Her modül kendi iç nesnelerini bu fonksiyonda kurar. Dışarıya yalnız `Module`
tipini ve metotlarını açar.

**`main.go` composition root.**

```go
pool := ...
bus := eventbus.New()

stockModule := stock.NewModule(pool, bus, ..., log)
orderModule := order.NewModule(pool, bus, ...,
    stockgw.New(stockModule),       // gateway adapter
    shippinggw.New(shippingModule),
    log)
```

Bağlama sırası dosyada görünüyor; hangi modülün hangisine bağlı olduğu tek
yerden okunuyor.

**Route kaydını modül kendisi yapar.**

```go
func (m *Module) RegisterRoutes(r fiber.Router) {
    api.Register(r, m.orders)
    api.RegisterPacking(r, m.packing)
}
```

`main.go` hangi route'ların kaydedildiğini bilmiyor; yalnız `RegisterRoutes`
çağırıyor.

## Neden diğerleri değil

### DI container (uber/dig, google/wire)

`dig` çalışma zamanında yansıma ile çözüyor. Bedeli: eksik bir bağımlılık
derleme zamanında değil, uygulama açılışında hata veriyor. Bağlama zinciri kodda
görünmüyor; "bu repository nereden geliyor" sorusu için container
yapılandırmasını okumak gerekiyor.

`wire` kod üretiyor, yani derleme zamanında çözüyor — bu daha iyi. Ama üretilen
dosya okunması zor, ve bir araç kurulumu daha gerekiyor. On modüllük bir projede
elle bağlama `main.go`'yu yaklaşık 80 satır uzatıyor; `wire`'ın tasarruf ettiği
şey bu 80 satır.

### Servis bulucu (service locator)

`container.Get[Repository]()` biçiminde. Bağımlılık imzada görünmüyor; bir
handler'ın neye ihtiyaç duyduğunu anlamak için gövdesini okumak gerekiyor.
Dependency inversion ilkesine ([ADR-0005](0005-katmanlar.md)) aykırı.

### Global değişkenler

`var DB *pgxpool.Pool` biçiminde paket düzeyinde. Test edilemiyor: testte sahte
bir havuz koymak için global değişkeni değiştirmek gerekiyor, bu da testleri
paralel koşturmayı imkânsız kılıyor.

### `main.go` yerine her modülün kendini kaydetmesi (`init()`)

Go'nun `init()` fonksiyonuyla otomatik kayıt. Sıra garantisi yok ve bağımlılık
yönü görünmüyor; ayrıca import yan etkisi (`_ "modules/stok"`) ile çalıştığı
için bir modülü devre dışı bırakmak import satırı silmeye dönüşüyor.

## Sonuçlar

**İyi yönü**

- Eksik bağımlılık derleme hatası, çalışma zamanı hatası değil.
- Bağlama zinciri `main.go`'da tek yerde okunuyor.
- Test içinde modül kurmak kolay: factory'ye sahte nesneler verilir.

**Bedeli**

- `main.go` uzun. On modül, gateway adapter'ları ve poller'larla birlikte
  yaklaşık 150 satır.
- Yeni bir bağımlılık eklendiğinde factory imzası değişiyor ve çağıran yerler
  güncellenmek zorunda kalıyor. Derleyici bunu söylüyor ama iş çıkıyor.
- Factory imzaları zamanla uzuyor. Kural: parametre sayısı altıyı geçerse o
  modülün sorumluluğu gözden geçirilir — uzun imza genellikle modülün çok iş
  yaptığının göstergesi.

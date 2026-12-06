# Açık sipariş penceresi ve yanlış iptal

## Why

Canlıda bir sipariş kayboldu ve sistem onu **iptal etti.** Pazaryerinde paket
hâlâ açıktı.

Olay: Hepsiburada paketi `1000000001` (sipariş `1000000002`) 3 Aralık 11:15'te
geldi, kayda da o an girdi. 4 Aralık 11:18'de lokal durumu `cancelled` oldu.
Hepsiburada'da aynı paket o anda `Open` durumdaydı ve son gönderim süresi
aynı günün 15:30'uydu. Panelde görünmediği için gönderilmeyecekti.

Zincir dört adım:

1. `GET /packages/merchantid/{m}` ucu `timespan` parametresi verilmezse
   **sessizce son 24 saati** döndürüyor. Belgede bu yazmıyor.
2. Paket 24 saati geçince listeden düştü.
3. Adapter `FullOpenListing: true` beyan ediyor, yani "açık listem eksiksiz"
   diyor. Beyan yanlıştı.
4. Kayıp paket tespiti o beyana güvenip 3 dakika sonra paketi iptal etti.

Canlı ölçüm:

| Sorgu | Dönen paket |
|---|---|
| `timespan` yok | 4 |
| `timespan=12` | 1 |
| `timespan=24` | 4 |
| `timespan=48` | **5** |
| `timespan=168` | 5 |
| `timespan=99999` | 5 |

Aynı paket tek tek sorulunca geliyor:
`GET /packages/merchantid/{m}/packagenumber/1000000001` → HTTP 200,
`"status":"Open"`. Yani paket canlıydı, yalnız liste onu vermiyordu.

**Bu bir gerileme (regression).** `timespan=168` eski kodda vardı ve change
07'de bilerek kaldırıldı. Koddaki gerekçe şuydu:

> `timespan=168`'i de ekliyordu ve o parametre sonucu SON 7 GÜNE kısıyordu;
> daha eski paketler sessizce kayboluyordu.

Varsayım yanlıştı: parametre sonucu **daraltmıyor, genişletiyordu.**
`limit+offset` tarih penceresini kaldırmıyor, yalnız o pencerenin İÇİNDE
sayfalıyor.

Spec bunu zaten gerektiriyordu. `marketplace-order-sync` şöyle yazıyor:

> tarih penceresi en eski açık siparişi kapsar

ve

> **WHEN** elimizde pazaryerinin varsayılan penceresinden daha eski bir açık
> sipariş vardır **THEN** kapsanacak aralık o siparişin tarihine kadar geriye
> uzanır

Yani gereksinim doğru yazılmıştı, kod ona uymuyordu. Eksik olan şey başka: hiçbir
gereksinim "bir parametreyi vermemek pencereyi kaldırır sayılamaz" demiyor ve
hiçbir gereksinim kayıp tespitini çekilen pencerenin içine hapsetmiyor. Bu iki
boşluk olmasa yanlış varsayım kodda tutunamazdı.

## What Changes

### 1 · Açık uç kapsadığı pencereyi açıkça söyler

- Hepsiburada'nın açık paket ve açık kalem uçlarına `timespan` eklenir.
- Değer `Capabilities.MaxHistory`'den türer; tahmin edilmez.
- Hiçbir uç "parametre vermezsem sınır yok" varsayımıyla çağrılmaz.

### 2 · Kayıp tespiti çekilen pencerenin dışına uzanamaz

Asıl koruma bu. Birinci madde bu olayı önler, bu madde **sınıfı** önler.

- Çekme turu, kapsadığı en eski tarihi birlikte döndürür.
- Kayıp tespiti yalnız o tarihten sonra sipariş edilmiş paketlere uygulanır.
- Penceresinin dışında kalan açık paket kayıp adayı olmaz, iptal edilmez;
  panelde görünmeye devam eder.
- **BREAKING** `Repository.MarkMissing` imzası bir parametre alır.

### 3 · Yanlış bir yorum düzeltilir, davranış DEĞİŞMEZ

`hbPackaged` sabitinin üstünde "uç bir durum alanı taşımıyor" yazıyor.
Yanlış: uç `"status":"Open"` döndürüyor, ölçüldü.

Ama **koddaki davranış doğru** ve değişmiyor. Sebebi belgede yazılı
(`uygulama_notlari.md`, "Statü değerleri"):

| Hepsiburada | Anlamı |
|---|---|
| `Open` (**orders**) | sipariş yeni, paketlenmemiş |
| `Packaged` / `Open` (**packages**) | paketlenmiş, **gönderime hazır** |

Aynı kelime iki uçta zıt anlamda; anlamı çağrılan uç belirliyor. Yanıttaki
`"Open"` olduğu gibi yazılsa panel onu "Paketlenecek" diye gösterir ve
pazaryerinin söylediği bilgi kaybolur.

Değişen tek şey yorum, artı bu davranışı koruyan bir test. Bu change'in
geliştirilmesi sırasında tam tersi yapıldı ("API `Open` diyor, biz `Packaged`
yazıyoruz, hata") ve panel bozuldu; test o yolu kapatıyor.

### 4 · Bozulan kayıt düzeltilir

- Yanlış iptal edilen tek paket (`1000000001`) açık duruma döndürülür.
- Aynı imzaya uyan başka kayıt var mı diye taranır: lokal durumu `cancelled`
  ama pazaryeri durumu iptal ailesinden olmayan paketler.

## Capabilities

### New Capabilities

Yeni yetenek yok. Üçü de var olan yeteneklerin düzeltilmesi.

### Modified Capabilities

- `order/marketplace-order-sync`:
  - **Yeni** `Verilmeyen tarih parametresi pencerenin kalktığı anlamına
    gelmez` — varsayılan pencere tuzağı; parametre kaldırma kararının
    ölçümle doğrulanması.
  - **Yeni** `Çekme turu kapsadığı en eski tarihi bildirir` — turun ne kadar
    geriye gittiğinin sonuca yazılması.
  - `Pazaryerinin kendi durumu da saklanır ve gösterilir` — aynı ham durum
    adının iki uçta zıt anlama gelebileceği; anlamın çağrılan uçtan
    okunması.
- `order/order-closure`:
  - `Pazaryeri listelerinden kaybolan paket bekleme süresinden sonra iptal
    sayılır` — tespitin çekilen pencereyle sınırlanması.

## Impact

### Dokunulacak yerler

| Katman | Ne |
|---|---|
| `infrastructure/marketplace/hepsiburada.go` | `timespan`, durum yorumlarının düzeltilmesi |
| `application/port.go` | `MarkMissing` imzası, turun kapsadığı aralığı taşıyan alan |
| `application/command/sync_orders_handler.go` | kapsanan aralığın tespite geçirilmesi |
| `infrastructure/postgres/order_queries.go` | `MarkMissing` sorgusuna tarih tabanı |
| migrations | yok — şema değişmiyor |

### Uygulanan kararlar

- [ADR-0023](../../../docs/02-architecture/adr/tr/0023-senkronizasyon.md)
  senkronizasyon turları ve pencereleri
- [ADR-0019](../../../docs/02-architecture/adr/tr/0019-idempotency.md)
  tekrar çekmenin çoğaltmaması — pencereyi genişletmeyi bedelsiz kılan şey bu
- [ADR-0036](../../../docs/02-architecture/adr/tr/0036-guvenlik-tabani.md)
  kayıt sahipliği; `MarkMissing` satıcı kimliğiyle çalışmaya devam eder
- [ADR-0006](../../../docs/02-architecture/adr/tr/0006-port-yerlesimi.md)
  pazaryeri adı application katmanına sızmaz; `timespan` adapter'da kalır

Hiçbir ADR değişmiyor. ADR-0023 zaten "pencere en eski açık siparişi kapsar"
diyor; bu change kodu o karara uyduruyor.

### Kapsam dışı

- **Trendyol, N11, Pazarama.** `FullOpenListing` yalnız Hepsiburada'da `true`,
  yani yanlış iptal başka pazaryerinde oluşamıyor. İkinci madde korumayı
  hepsine birden getiriyor. Pazaryeri belgelerinin satır satır denetimi ayrı
  yürüyor; bulguları kendi change'ine girer.
- **`MaxHistory` değerinin tartışılması.** Hepsiburada için 180 gün yazılı,
  dokunulmuyor.
- **Teslim edilmiş siparişlerin geri doldurulması.** Change 06'nın
  `design.md` sonunda, maliyet bazlı fiyatlama işiyle birlikte.

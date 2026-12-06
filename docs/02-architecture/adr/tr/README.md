# Mimari karar kayıtları

Bu klasördeki her dosya bir mimari kararı ve gerekçesini tutar. Kararlar
**bağlayıcıdır**: kod yazmadan önce ilgili ADR okunur, aykırı bir şey gerekiyorsa
kod değil karar tartışılır.

Biçim ve disiplin [ADR-0001](0001-adr-sablonu.md) içinde. Yeni karar yazarken
[sablon.md](sablon.md) kullanılır.

Bu klasör **asıl kaynaktır**. İngilizce çeviri [`../en/`](../en/README.md)
altında yaşar; bir karar önce burada değişir, sonra oraya taşınır
([ADR-0037](0037-kod-ve-belge-dili.md)).

## Liste

| # | Karar | Özet |
|---|---|---|
| [0001](0001-adr-sablonu.md) | ADR şablonu | Nygard biçimi, kronolojik numara, karar silinmez |
| [0002](0002-moduler-monolit.md) | Modüler monolit | Tek binary, dokuz context ([0041](0041-katalog-kalem-modeli.md)), mikroservis yok |
| [0003](0003-go-ve-fiber.md) | Go ve Fiber | Dil ve web çerçevesi |
| [0004](0004-modul-siniri.md) | Modül sınırı | Proje ağacı, `internal/` + import testi, ayrı `go.mod` yok |
| [0005](0005-katmanlar.md) | Katmanlar | api / application / domain / infrastructure, bağımlılık içe |
| [0006](0006-port-yerlesimi.md) | Port yerleşimi | Outbound port `application/`'da, inbound tek jenerik `Handler[I,O]` |
| [0007](0007-zengin-domain.md) | Zengin domain | Kural verinin yanında, anemic model değil |
| [0008](0008-invariant-korumasi.md) | Invariant koruması | Alanlar kapalı, yapıcı doğrular, DB'den kurma ayrı |
| [0009](0009-aggregate.md) | Aggregate | Kimliği kod üretir, bir tx'te tek aggregate, yalnız root |
| [0010](0010-domain-olayi.md) | Domain olayı | Aggregate biriktirir, `PopEvents` alır ve boşaltır |
| [0011](0011-mediator-yok.md) | Mediator yok | Doğrudan çağrı; Go'da metot tip parametresi alamaz (demet şekli → [0040](0040-use-case-yerlesimi.md)) |
| [0012](0012-gateway.md) | Gateway | Senkron, birebir, her modül kendi transaction'ı |
| [0013](0013-event-bus.md) | Event bus | Her zaman asenkron, yalnız outbox besler, düz döngü |
| [0014](0014-outbox.md) | Outbox | Aggregate + olay aynı transaction'da |
| [0015](0015-manuel-dependency-injection.md) | Manuel DI | Container yok, modül başına factory, `main.go` kurar |
| [0016](0016-veritabani.md) | Veritabanı | PostgreSQL + pgx, modül başına şema, ORM yok |
| [0017](0017-migration.md) | Migration | golang-migrate + `embed.FS`, modül başına klasör |
| [0018](0018-outbox-iscisi.md) | Outbox işçisi | Goroutine + ticker, en az bir kez teslim |
| [0019](0019-idempotency.md) | Idempotency | Varsayılan kesin yazma; göreli işte işlenmiş olaylar defteri |
| [0020](0020-urun-ve-ilan-gecmisi.md) | Ürün ve ilan geçmişi | Domain verisi, iki fiyat alanı, sapma tespiti, geri dönüş |
| [0021](0021-dayaniklilik.md) | Dayanıklılık | Zaman aşımı, tekrar, devre kesici, hız sınırı — anahtar başına |
| [0022](0022-kimlik-bilgisi.md) | Kimlik bilgisi | `.env`'de ana anahtar, DB'de AES-GCM şifreli, kodda yok |
| [0023](0023-senkronizasyon.md) | Senkronizasyon | Açık 10 sn, kapalı 60 sn pencereli, ASC, sayfa sayfa ilerleme |
| [0024](0024-hata-yonetimi.md) | Hata yönetimi | `pkg/apperr` tek tip, Kind + Code, log yalnız `api/`'de |
| [0025](0025-dogrulama.md) | Doğrulama | Etiket `api/` DTO'sunda, komut domain tipleriyle |
| [0026](0026-gozlemlenebilirlik.md) | Gözlemlenebilirlik | zap, Prometheus, OpenTelemetry — hepsi `pkg/`'de |
| [0027](0027-yasam-dongusu.md) | Yaşam döngüsü | Açılış sırası, graceful shutdown, healthcheck, panik koruması |
| [0028](0028-yapilandirma.md) | Yapılandırma | `.env` sır, `config.yaml` davranış, DB iş ayarı |
| [0029](0029-test-stratejisi.md) | Test stratejisi | Beş seviye, stdlib `testing`, testcontainers |
| [0030](0030-derleme-ci.md) | Derleme ve CI | GitHub Actions beş adım, `scripts/kontrol.ps1`, Docker |
| [0031](0031-yedekleme.md) | Yedekleme | Panelde hatırlatma + düğme, şifreli, bütünlük kontrolü |
| [0032](0032-qt-masaustu.md) | Qt masaüstü | Donanım erişimi gerektiği için Electron değil |
| [0033](0033-react-web.md) | React web | Depo ve muhasebe ekranları, kurulumsuz erişim |
| [0034](0034-flutter-mobil.md) | Flutter mobil | Dar kapsam: bakma ve bildirim |
| [0035](0035-api-sozlesmesi.md) | API sözleşmesi | `/api/v1` öneki, `openapi.yaml` + CI uyum testi |
| [0036](0036-guvenlik-tabani.md) | Güvenlik tabanı | Altı katman, 28 kural; en kritiği kayıt sahipliği |
| [0037](0037-kod-ve-belge-dili.md) | Kod ve belge dili | Tanımlayıcılar İngilizce, yorumlar ve ADR'ler Türkçe |
| [0038](0038-yetkilendirme-modeli.md) | Yetkilendirme modeli | Rol/izin ayrı, panel seviyesi, sabit rol, admin muaf |
| [0039](0039-kutuphane-guvenilirlik-olcutu.md) | Kütüphane güvenilirlik ölçütü | Ölçüt alan değil güvenilirlik; JWT golang-jwt, AES/pbkdf2 stdlib |
| [0040](0040-use-case-yerlesimi.md) | Use case yerleşimi | `command/` + `query/`, `<use_case>_handler.go`, demet `api/server.go`'da |
| [0041](0041-katalog-kalem-modeli.md) | Katalog kalem modeli | Dokuz context, Stok Katalog'un içinde; kalem · tür · birim · özellik · bileşen satırı · hareket |

## ADR olmayan, ama bağlayıcı kurallar

### Dosya başlığı

Her kod dosyasının başında, `package` satırından önce:

```go
// ROL:     DRIVEN ADAPTER
//          application/order_repository.go'daki Repository
//          outbound port'unu karşılar.
// KALIP:   Adapter (GoF, yapısal)

package postgres
```

`ROL` şunlardan biri: `DRIVING ADAPTER` · `INBOUND PORT` · `OUTBOUND PORT` ·
`DRIVEN ADAPTER` · `DOMAIN` · `COMPOSITION`. `KALIP` uygulanan GoF kalıbı ya
da `-`.

**Başlıktan sonra boş satır zorunlu.** Boş satır yoksa başlık paket
dokümantasyonu sayılıyor ve `gofmt` girintili satırları kod bloğuna çeviriyor.
Boş satır ayrıca başlığın `go doc` çıktısına girmesini engelliyor; bu bir dosya
notu, paket dokümantasyonu değil.

Klasör ve dosya **adları** "port" / "adapter" kelimelerini içermez
([ADR-0005](0005-katmanlar.md)).

### GoF tasarım kalıpları

Kalıplar ezbere uygulanmıyor. Bir kalıp ancak projede somut bir ihtiyaca
karşılık geldiğinde listeye giriyor; karşılığı olmayan reddediliyor.

| Durum | Kalıplar |
|---|---|
| Uygulanacak | Adapter · Decorator · Facade · Observer · Strategy · Command |
| Güçlü aday | Composite (reçete / bileşen çizgesi — [0041](0041-katalog-kalem-modeli.md)) |
| Reddedilen | Mediator ([ADR-0011](0011-mediator-yok.md)) · Singleton · Template Method (kalıtım gerektiriyor, Go'da yok) · Abstract Factory · Builder · Bridge · Proxy · Flyweight · Prototype · Iterator · Visitor · Memento · State · Interpreter · Chain of Responsibility |

Repository bir GoF kalıbı **değil** — Fowler ve Evans'a ait.

### Kütüphane kuralı

Güvenlik ve şifreleme yalnız Go standart kütüphanesiyle
([ADR-0022](0022-kimlik-bilgisi.md)). Diğer alanlarda hazır kütüphane serbest.

### Koda bırakılan üç karar

| Konu | Nerede |
|---|---|
| `pkg/transaction` yöneticisinin arkasına port konulacak mı | [ADR-0006](0006-port-yerlesimi.md) |
| `UnDelivered` statüsü açık mı kapalı mı | [ADR-0023](0023-senkronizasyon.md) |
| ASC sıralamayı hangi pazaryeri destekliyor | [ADR-0023](0023-senkronizasyon.md) |

# Proposal

## Why

Otuz yedi mimari karar yazılı, ama hiçbiri çalışmıyor. `domain/` katmanının
üçüncü parti kütüphane import etmemesi şu an bir temenni; ihlal edildiğinde
kimse farketmez. Go kodu da yok — `go.mod` olmadan hiçbir dosya derlenmiyor.

Bu değişiklik iki şey kuruyor: kodun yaşayacağı klasör yapısı, ve o yapıyı
**zorlayan** araçlar. Zorlama kısmı ilk özellikten önce gelmek zorunda, çünkü
ilk özellik yazılırken ihlal edilen bir kuralı sonradan geri almak kodun
tamamını dolaşmak demek.

## What Changes

- `fullentegre/backend/` altında Go modülü kurulur: `go.mod`, `cmd/server/main.go`,
  `pkg/`, `modules/`. Yerleşim [ADR-0004](../../../docs/02-architecture/adr/tr/0004-modul-siniri.md)'ün
  proje ağacına birebir uyar.
- `modules/arch_test.go` yazılır. Katman ve modül sınırı kurallarını import
  testiyle zorlar; ihlal testi kırmızıya düşürür. Kural mantığı
  `pkg/archcheck/` içinde yaşar ve **kendi testine** sahiptir — hiç ihlal
  yakalamayan bir denetleyici, olmayan denetleyiciden kötüdür.
- Uygulama açılış sırası ve kapanışı
  [ADR-0027](../../../docs/02-architecture/adr/tr/0027-yasam-dongusu.md)'ye göre
  kurulur: yapılandırma oku → log kur → veritabanı havuzu → migration → modüller
  → arka plan işleri → HTTP sunucusu.
- İki sağlık kontrolü ucu açılır: `GET /health/live` ve `GET /health/ready`.
- Yapılandırma okuma kurulur
  ([ADR-0028](../../../docs/02-architecture/adr/tr/0028-yapilandirma.md)): sırlar
  `.env`'den, davranış `config.yaml`'dan. Zorunlu bir ayar eksikse uygulama
  açılmaz.
- Derleme ve denetim araçları kurulur
  ([ADR-0030](../../../docs/02-architecture/adr/tr/0030-derleme-ci.md)):
  `Dockerfile`, `docker-compose.yml`, `scripts/kontrol.ps1`,
  `.golangci.yml`, GitHub Actions iş akışı.

Kırıcı değişiklik yok — proje henüz hiç kod içermiyor.

## Capabilities

### New Capabilities

**`platform/service-lifecycle`** — Arka ucun açılışı, hazır olup olmadığının
dışarıdan sorulabilmesi ve kapanışı.

```
  Sema hazir olmadan istek kabul edilmemesi
  Canlilik ve hazirlik ayri sorulabilmesi
  Kapanista calisan isin bitirilmesi
  Bir arka plan isinin cokmesi uygulamayi dusurmemesi
```

**`platform/configuration`** — Uygulamanın ayarlarını nereden okuduğu ve eksik
ya da geçersiz ayar karşısındaki davranışı.

```
  Sirlarin diger ayarlardan ayri tutulmasi
  Ayar kaynaklarinin oncelik sirasi
  Eksik veya gecersiz ayarin acilista yakalanmasi
  Ayarlarin tek yerde okunmasi
```

Her maddenin senaryoları `specs/` altındaki dosyalarda. Bu liste gereksinimlerin
tamamı — eksik bir davranış varsa buradan görülür.

### Modified Capabilities

Yok. Projede henüz hiç spec yok.

## Impact

**Yeni kod**

```
  fullentegre/backend/go.mod
  fullentegre/backend/cmd/server/main.go
  fullentegre/backend/pkg/config/ · logger/ · database/ · httpserver/ · archcheck/
  fullentegre/backend/modules/arch_test.go
```

**Yeni araç dosyaları**

```
  Dockerfile · docker-compose.yml · .golangci.yml
  scripts/kontrol.ps1
  .github/workflows/ci.yml
```

**Bağımlılıklar.** İlk kez üçüncü parti kütüphane giriyor: Fiber
([ADR-0003](../../../docs/02-architecture/adr/tr/0003-go-ve-fiber.md)), pgx ve
golang-migrate ([ADR-0016](../../../docs/02-architecture/adr/tr/0016-veritabani.md),
[ADR-0017](../../../docs/02-architecture/adr/tr/0017-migration.md)), zap
([ADR-0026](../../../docs/02-architecture/adr/tr/0026-gozlemlenebilirlik.md)).
Hiçbiri `domain/` ya da `application/` içine giremiyor; `arch_test.go` bunu
denetliyor.

**Çalıştırma biçimi değişiyor.** Bu değişiklikten sonra proje `docker compose up`
ile ayağa kalkıyor. PostgreSQL de compose içinde geliyor, ayrıca kurulum
gerekmiyor.

**Dayandığı kararlar:** ADR-0002 · ADR-0003 · ADR-0004 · ADR-0005 · ADR-0006 ·
ADR-0015 · ADR-0016 · ADR-0017 · ADR-0026 · ADR-0027 · ADR-0028 · ADR-0029 ·
ADR-0030 · ADR-0035 · ADR-0036 · ADR-0037.

**Değiştirilen karar yok.** Bu değişiklik var olan kararları uyguluyor, hiçbirini
geçersiz kılmıyor.

## Kapsam dışı

Bu değişiklikte **yapılmayacak** olanlar:

- **Hiçbir iş mantığı.** Sipariş çekme, stok düşme, ilan gönderme — hiçbiri.
- **Modül klasörleri açılmıyor.** `modules/` yalnız kural testini taşıyor. Her
  bounded context'in klasörü, o context'in ilk özelliğiyle birlikte doğuyor
  (gerekçe `design.md` → karar 4).
- **Hiçbir veritabanı tablosu.** Migration koşucusu kuruluyor ama uygulanacak
  adım yok.
- **Pazaryeri bağlantısı yok.** `pkg/httpclient/` açılmıyor.
- **Outbox ve event bus yok.** `pkg/outbox/` ve `pkg/eventbus/` ilk olay üreten
  özellikle birlikte doğuyor (gerekçe `design.md` → karar 5).
- **Kimlik doğrulama yok.** `GET /health/*` dışında hiçbir uç açılmıyor;
  JWT ve yetkilendirme ayrı bir change.
- **İstemci yok.** Qt, React ve Flutter ağaçları boş kalıyor.
- **`openapi.yaml` yazılmıyor.** Sözleşme ilk iş ucuyla birlikte doğuyor
  ([ADR-0035](../../../docs/02-architecture/adr/tr/0035-api-sozlesmesi.md)).
  Sağlık kontrolü uçları sözleşmenin parçası değil.

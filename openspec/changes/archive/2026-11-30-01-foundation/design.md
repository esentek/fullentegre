# Design

## Context

Gerekçe için `proposal.md` → Why.

Bugünkü durum: depoda hiç Go dosyası yok. `fullentegre/` altında dört boş klasör
duruyor (`backend/`, `desktop/`, `frontend/`, `mobil/`). Otuz yedi karar kaydı
yazılı ve bağlayıcı.

Yerleşimi belirleyen kısıtlar:

```
  ADR-0004   proje agaci, internal/ ile modul siniri
  ADR-0005   api -> application -> domain <- infrastructure
  ADR-0015   elle dependency injection, composition root main.go
  ADR-0027   acilis sirasi, graceful shutdown, saglik kontrolu
  ADR-0028   uc kaynak: .env, config.yaml, veritabani
  ADR-0030   CI adimlari, Dockerfile, scripts/kontrol.ps1
  ADR-0037   koda giren her sey Ingilizce
```

## Goals / Non-Goals

**Goals:**

- Katman ve modül kurallarının **insan denetimine bırakılmaması.** İhlal bir
  test kırmızısı olmalı.
- Kuralı denetleyen kodun kendisinin test edilmesi. Hiç ihlal yakalamayan bir
  denetleyici, olmayan denetleyiciden kötüdür: güven veriyor ama iş yapmıyor.
- `docker compose up` ile çalışan bir arka uç. Ayrıca PostgreSQL kurulumu
  gerekmemesi.
- Ölü kod bırakmamak. Kullanıcısı olmayan paket açılmaz.

**Non-Goals:**

- Kapsam dışı listesi `proposal.md` içinde.
- Bu tasarım hiçbir mimari kararı değiştirmiyor. Kararlara aykırı bir ihtiyaç
  çıkarsa önce yeni bir ADR yazılır.

## Decisions

### 1 · Go kodunun kökü `fullentegre/backend/`, modül adı `fullentegre`

```
  fullentegre/backend/go.mod        ->  module fullentegre
  fullentegre/backend/cmd/server/main.go
  fullentegre/backend/pkg/...
  fullentegre/backend/modules/...
```

İmport yolları böylece `fullentegre/modules/order/internal/domain` oluyor —
[ADR-0004](../../../docs/02-architecture/adr/tr/0004-modul-siniri.md) içindeki
örneklerle birebir aynı.

**Neden kökte değil.** `fullentegre/` altında üç istemci daha yaşıyor (Qt, React,
Flutter — ADR-0032/0033/0034). `go.mod` kökte olursa Go araçları istemci
ağaçlarını da taramaya çalışıyor; `desktop/` içindeki C++ dosyaları sorun
çıkarmasa da `go build ./...` anlamsız yerlere bakıyor. Ayrı ağaç ayrımı net
tutuyor.

**Neden `github.com/esnafmuh/fullentegre` değil.** Modül adı olarak depo yolu
kullanmak, kütüphane olarak dışarıdan import edilecek projelerde gerekiyor. Bu
bir uygulama, kimse import etmeyecek. Kısa ad import satırlarını okunabilir
tutuyor.

### 2 · Mimari kural testi: `go/parser` ile import taraması

`modules/arch_test.go` bütün `.go` dosyalarını okuyup import listelerini kurallara
karşı denetliyor. Standart kütüphanenin `go/parser` ve `go/ast` paketleri
kullanılıyor.

Denetlenen kurallar:

| Nerede | Neyi import edemez |
|---|---|
| `**/internal/domain/**` | üçüncü parti hiçbir şey; başka katman |
| `**/internal/application/**` | pgx · fiber · zap · gobreaker · retryablehttp · validator · prometheus |
| `**/internal/application/**` | kendi modülünün `api/` ve `infrastructure/` klasörleri |
| `**/internal/domain/**` | `application/` · `api/` · `infrastructure/` |

Üçüncü parti ayrımı import yolunun ilk parçasına bakıyor: nokta içeriyorsa
(`github.com/...`) dış bağımlılık, içermiyorsa standart kütüphane. Kendi modül
önekimiz (`fullentegre/`) ayrıca tanınıyor.

**Neden `golang.org/x/tools/go/packages` değil.** Tam tip bilgisi veriyor ve daha
sağlam. İki bedeli var: üçüncü parti bağımlılık, ve **derlenmeyen kodu
okuyamıyor.** İskelet aşamasında yarım dosya olması normal; `go/parser` tip
çözümlemesi yapmadığı için derlenmeyen dosyayı da okuyabiliyor.

**Neden hazır bir mimari test kütüphanesi değil.** Bir bağımlılık daha getiriyor
ve kural tanımını kendi yapılandırma diline taşıyor. Denetlenecek dört kural var;
yüz satır Go bunu karşılıyor ve kuralın ne olduğu kodda okunuyor.

**Neden `go list -json ./...` değil.** Harici komut çağırmak gerekiyor ve çıktıyı
ayrıştırmak ek iş. Ayrıca derlenmeyen paketlerde hata veriyor.

### 3 · Denetleyicinin kendisi ayrıca test ediliyor

İki ayrı test:

```
  modules/arch_test.go        gercek agaci tarar
                              bugun hic dosya yok, bos gecer
                              ilk dosya girdigi anda zorlamaya baslar

  pkg/archcheck/check_test.go kuralin KENDISINI test eder
                              tablo testi: verilen import listesi +
                              verilen dosya yolu -> ihlal bekleniyor mu
```

Kural mantığı `pkg/archcheck/` içinde bir fonksiyon olarak yaşıyor; `arch_test.go`
onu gerçek ağaç üzerinde çağırıyor.

**Neden bu ayrım.** Bugün `modules/` içinde hiç dosya olmadığı için
`arch_test.go` boş geçer. Boş geçen bir test, çalıştığını kanıtlamıyor. İkinci
test sahte girdilerle "pgx import eden bir `application/` dosyası ihlal
sayılıyor mu" sorusunu bugün cevaplıyor.

**Neden `modules/` içine örnek bir ihlal dosyası koymuyoruz.** Kasıtlı olarak
kuralı bozan bir dosya depoda duruyor olurdu; sonraki geliştirici onu gerçek kod
sanıp düzeltmeye çalışır.

### 4 · Modül klasörleri bu change'de açılmıyor

`modules/` yalnız `arch_test.go` taşıyor. On bounded context'in klasörü, o
context'in ilk özelliğiyle birlikte açılıyor.

**Neden on boş klasör açmıyoruz.** Her modül derlenebilmek için bir `module.go`
istiyor; içi boşsa bu dosya hiçbir şey döndüren bir fonksiyon oluyor. On tane ölü
dosya, `main.go` içinde on tane kullanılmayan kurulum satırı, ve `arch_test.go`
için taranacak hiçbir gerçek içerik. Yapının şeklini göstermek belgenin işi —
[ADR-0004](../../../docs/02-architecture/adr/tr/0004-modul-siniri.md) proje
ağacını zaten gösteriyor.

**Bedeli:** depoya ilk bakan biri `modules/` klasörünü boş görüyor. Karşılığında
ölü kod yok.

### 5 · `pkg/` içinde yalnız bu change'de kullanılan paketler

```
  pkg/config/      yapilandirma okuma            ADR-0028
  pkg/logger/      log kurulumu                  ADR-0026
  pkg/database/    havuz + migration kosucusu    ADR-0016 · ADR-0017
  pkg/httpserver/  Fiber kurulumu + saglik uclari ADR-0027
  pkg/archcheck/   mimari kural denetleyicisi
```

`pkg/outbox/`, `pkg/eventbus/`, `pkg/httpclient/`, `pkg/apperr/` **açılmıyor.**
Her biri ilk kullanıcısıyla birlikte doğuyor.

**Neden hepsini şimdi açmıyoruz.** Kullanıcısı olmayan bir paketin arayüzü
tahmine dayanıyor. `pkg/outbox/` bugün yazılırsa ilk gerçek olay geldiğinde
yeniden yazılıyor — iki kere iş, ve arada yanlış bir arayüz depoda duruyor.

### 6 · Sağlık kontrolü uçları `pkg/httpserver/` içinde

```
  GET /health/live     her zaman 200
  GET /health/ready    veritabani + sema kontrolu, basarisizsa 503
```

Bu uçlar bir bounded context'e ait değil; uygulamanın kendisi hakkında. Bu yüzden
`modules/` altında değil `pkg/` altında.

`/api/v1` öneki **almıyorlar**. Gerekçe
[ADR-0027](../../../docs/02-architecture/adr/tr/0027-yasam-dongusu.md) içinde
zaten böyle yazılı: bu uçlar istemci sözleşmesinin parçası değil, dolayısıyla
sürümlenmiyor ve `openapi.yaml`'a girmiyor.

Dosya başlığı: `ROL: DRIVING ADAPTER`, `KALIP: -`.

**Neden bir `health` modülü açmıyoruz.** Bounded context iş sınırıdır; sağlık
kontrolü bir iş alanı değil, işletim detayı. Modül yapmak ADR-0002'deki context
listesini bozuyor.

### 7 · Migration koşucusu bugün sıfır adım koşuyor

Açılış sırası [ADR-0027](../../../docs/02-architecture/adr/tr/0027-yasam-dongusu.md)'ye
göre migration adımını içeriyor. Bugün hiçbir modül olmadığı için uygulanacak
adım yok.

`pkg/database/` koşucusu "uygulanacak adım yok" durumunu **başarı** sayıyor,
hata değil. Şema sürümü de "sıfır adım uygulandı" olarak geçerli bir durum.

**Neden migration adımını tamamen atlamıyoruz.** Bugün atlanırsa ilk tabloyla
birlikte açılış sırası yeniden kurulmak zorunda kalıyor ve o sırada hata yapma
riski var. Boş koşan bir adım bugün bedava.

### 8 · `docker-compose.yml` iki servis

```
  postgres   ADR-0016'daki surum, kalici birim (volume) ile
  backend    Dockerfile'dan derlenir, postgres hazir olunca baslar
```

`backend` servisi `postgres`'in sağlık kontrolünü bekliyor. Böylece ilk açılışta
veritabanı hazır olmadan migration denemesi olmuyor.

**Neden tek compose dosyası.** [ADR-0030](../../../docs/02-architecture/adr/tr/0030-derleme-ci.md)
geliştirme, test ve dağıtım için aynı dosyayı söylüyor. Ortam farkı ortam
değişkenleriyle çözülüyor (ADR-0028 öncelik sırası).

### 9 · CI'da golangci-lint sürümü sabitleniyor

İş akışı `golangci-lint` sürümünü açıkça yazıyor.

**Neden sabitleniyor.** Lint aracının yeni sürümü yeni kurallar getiriyor;
sabitlenmezse hiç değişmemiş kod bir gün kırmızıya düşüyor ve sebebi anlaşılmıyor.
Yükseltme bilinçli bir adım olmalı.

## Risks / Trade-offs

**Üçüncü parti ayrımı sezgisel.** `go/parser` tip bilgisi vermediği için "ilk
parçada nokta var mı" kuralı kullanılıyor. Teorik olarak `example` gibi noktasız
bir dış modül adı standart kütüphane sanılabilir.
→ `pkg/archcheck/check_test.go` bu sınıflandırmayı tablo testiyle doğruluyor;
yanlış sınıflandırma testte görünür. Ayrıca `go.mod` dışındaki her bağımlılık
zaten nokta içeriyor.

**`modules/arch_test.go` bugün boş geçiyor.** Hiç dosya olmadığı için hiçbir şey
denetlemiyor; yanlış bir güven duygusu verebilir.
→ Denetleyici ayrıca kendi testine sahip (karar 3). Ayrıca `arch_test.go`
taradığı dosya sayısını log'a yazıyor, böylece "sıfır dosya tarandı" görünür
oluyor.

**Windows'ta Docker gerekliliği.** `docker compose up` için Docker Desktop
kurulu olmalı.
→ `scripts/kontrol.ps1` Docker istemiyor; veritabanı testi henüz yok. İlk
veritabanı testi geldiğinde Docker zorunlu hale geliyor ve bu
[ADR-0029](../../../docs/02-architecture/adr/tr/0029-test-stratejisi.md)'da kabul
edilmiş bir bedel.

**Boş `modules/` klasörü.** Depoya ilk bakan kişi yapıyı göremiyor.
→ `docs/README.md` ve ADR-0004 yapıyı anlatıyor. İlk özellik change'iyle gerçek
bir modül ağacı doğuyor.

**İskelet aşamasında kullanılmayan bağımlılık.** `go.mod` Fiber, pgx,
golang-migrate ve zap'i içeriyor ama iş mantığı yok.
→ Dördü de bu change'de gerçekten kullanılıyor: Fiber sağlık uçlarında, pgx
havuzda, golang-migrate koşucuda, zap log'da. Kullanılmayan bağımlılık yok.

## Migration Plan

Bu ilk kod change'i; geri alınacak bir çalışan sistem yok.

```
  1  fullentegre/backend/ altinda Go modulu kurulur
  2  pkg/ paketleri yazilir, her biri kendi testiyle
  3  main.go acilis sirasini kurar
  4  arch_test.go ve archcheck testi yazilir
  5  Dockerfile · docker-compose.yml · kontrol.ps1 · .golangci.yml
  6  CI is akisi eklenir
  7  docker compose up ile ayaga kalktigi ve /health/ready 200
     dondurdugu elle dogrulanir
```

**Geri alma:** değişiklik tek dalda yapılıyor; birleştirilmezse depoda hiçbir iz
kalmıyor.

## Open Questions

- `golangci-lint` yapılandırmasında `gosec` kurallarının hangileri bu aşamada
  gürültü üretiyor (henüz SQL ve HTTP kodu yok). İlk koşudan sonra gereksiz
  kurallar kapatılabilir. Spec'i, yerleşimi ya da görev listesini etkilemiyor.

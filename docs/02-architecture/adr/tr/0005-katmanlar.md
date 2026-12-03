# ADR-0005 — Katmanlar ve bağımlılık yönü

- **Durum:** Kabul edildi
- **Tarih:** 2026-11-29
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0004](0004-modul-siniri.md), [ADR-0006](0006-port-yerlesimi.md), [ADR-0007](0007-zengin-domain.md), [ADR-0040](0040-use-case-yerlesimi.md)

## Bağlam

Modül sınırı çizildi ([ADR-0004](0004-modul-siniri.md)): her bounded context bir
klasör, içi `internal/` ile kapalı. Sırada o klasörün **içinin** nasıl
düzenleneceği var.

İki yerleşik yaklaşım var ve ikisi aynı fikri farklı adlandırıyor.

```
HEXAGONAL ARCHITECTURE   uygulamanin cekirdegi ortada durur,
                         dis dunyaya PORT'larla bakar,
                         portlari ADAPTER'lar karsilar

CLEAN ARCHITECTURE       ayni fikri ic ice dort halka olarak cizer,
                         bagimlilik her zaman ICE dogru akar
```

Ortak nokta ikisinde de aynı: iş kuralı en içte durur ve hiçbir şeye bağımlı
olmaz. Ayrıldıkları yer klasör adları — hexagonal `ports/` ve `adapters/`
klasörleri önerir, clean architecture halkaları isimlendirir.

Karar verilmesi gereken şey hangi isimlerin kullanılacağı ve bağımlılığın hangi
yöne akacağı.

## Karar

Projede **hexagonal architecture temelli clean architecture** uygulanır: iş
kuralı en içte durur ve bağımlılık her zaman içe doğru akar (clean
architecture), dış dünyaya açılan her nokta bir port ve onu karşılayan bir
adapter olarak düşünülür (hexagonal). İkisi çelişmiyor; biri bağımlılık yönünü,
diğeri dış dünyayla temas biçimini tanımlıyor.

Klasik hexagonal yerleşim ise **uygulanmaz**: klasörler `ports/` ve `adapters/`
olarak ayrılmaz. Port ve adapter ayrımı klasör adlarında değil, dosya
başlığındaki `ROL` yorumunda yaşar (aşağıda).

Her modül dört katman içerir:

```
api/              HTTP rota tablosu, DTO, yönlendirme
application/      use case handler'ları, outbound port arayüzleri
domain/           aggregate, value object, iş kuralı
infrastructure/   PostgreSQL, pazaryeri istemcileri, dosya sistemi
```

`application/` katmanının içinin nasıl bölündüğü (`command/` ve `query/` alt
paketleri, dosya adlandırması, handler demetinin yeri)
[ADR-0040](0040-use-case-yerlesimi.md) içinde.

Bağımlılık **içe doğrudur**:

```
                  +-----------------------------+
                  |         application         |
                  |                             |
  +-------+       |   +---------------------+   |       +------------------+
  |  api  | ----> |   |       domain        |   | <---- |  infrastructure  |
  +-------+       |   +---------------------+   |       +------------------+
                  |                             |
                  +-----------------------------+
```

`api` handler'ların implement ettiği arayüzü kullanır, `infrastructure` ise
`application`'ın outbound port arayüzlerini implement eder.

`domain`, `application` kutusunun içinde: hexagonal architecture'ın çekirdeği bu
ikisi. Çekirdek dışarıyı tanımaz.

İki kesin kural:

1. `domain/` hiçbir şey import etmez. Standart kütüphane dışında bağımlılığı
   yoktur; üçüncü parti kütüphane yasaktır.
2. `application/` altyapı kütüphanesi import etmez. `pgx`, `fiber`, `zap`,
   `gobreaker`, `retryablehttp` burada geçmez. Yalnız kendi tanımladığı
   arayüzleri görür ([ADR-0006](0006-port-yerlesimi.md)).

Bu iki kural `modules/arch_test.go` içindeki import testiyle zorlanır
([ADR-0004](0004-modul-siniri.md)).

Projede SOLID ilkeleri, özellikle **dependency inversion**, bu yapının temeli:
`application/` ihtiyacı olan arayüzü kendisi tanımlar, `infrastructure/` onu
karşılar. Yüksek seviyeli katman alçak seviyeliye bağımlı değil; ikisi de
arayüze bağımlı.

Klasör ve dosya adları "port" ya da "adapter" kelimelerini içermez. Hexagonal
eşlemesi dosya başlığı yorumunda yaşar:

```go
// ROL:     DRIVEN ADAPTER
//          application/order_repository.go'daki Repository
//          outbound port'unu karşılar.
// KALIP:   Adapter (GoF, yapısal)

package postgres
```

## Neden diğerleri değil

### `ports/` ve `adapters/` klasörleri (klasik hexagonal)

Klasör adı mimari terimi taşıdığında dosyanın ne yaptığı değil, hangi kategoriye
girdiği görünüyor. `ports/order.go` dosyasını açmadan ne yaptığı bilinmiyor;
`application/fetch_orders_handler.go` ise adıyla söylüyor.

İkinci sorun: "port" kelimesi pratikte iki farklı şey için kullanılıyor — bazı
yerleşimlerde `ports/` klasöründe HTTP sunucusu duruyor, yani inbound port
yerine driving adapter anlamında. Bu belirsizlik yanlış eşleme kurduruyor.

Terimi tamamen kaybetmemek için yorum satırı kuralı var: hexagonal eşlemesi
okunabiliyor ama klasör gezinmesini bozmuyor.

### `handlers/`, `services/`, `models/` biçiminde teknik tip ayrımı

Dosyaları yaptıkları işe göre değil, türüne göre gruplamak. Bir use case'i
okumak için üç klasör dolaşmak gerekiyor ve bağımlılık yönü görünmüyor — hiçbir
şey `models/`'in `services/`'i import etmesini engellemiyor.

### Katman ayırmamak, tek paket

Domain ile SQL'in aynı dosyada durması. İş kuralını test etmek için veritabanı
gerekiyor, dolayısıyla iş kuralı pratikte test edilmiyor
([ADR-0029](0029-test-stratejisi.md)). Dosya sayısı azalıyor ama her dosya hem
kural hem sorgu taşıyor.

## Sonuçlar

**İyi yönü**

- İş kuralı veritabanı olmadan test edilebiliyor ([ADR-0029](0029-test-stratejisi.md)).
- Pazaryeri API'si değiştiğinde yalnız `infrastructure/` değişiyor.
- Import testi sızmayı derleme zamanında yakalıyor.

**Bedeli**

- Küçük bir use case için dört katmana dokunmak gerekiyor; basit kayıt
  işlemlerinde fazla dosya açılıyor.
- `domain/` ile `application/` arasındaki sınır her zaman apaçık değil; "bu kural
  hangisine ait" sorusu tekrar tekrar çıkıyor.

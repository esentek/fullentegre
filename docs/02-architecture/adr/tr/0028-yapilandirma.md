# ADR-0028 — Yapılandırma

- **Durum:** Kabul edildi
- **Tarih:** 2026-11-29
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0021](0021-dayaniklilik.md), [ADR-0022](0022-kimlik-bilgisi.md), [ADR-0023](0023-senkronizasyon.md)

## Bağlam

Ayarlanması gereken üç tür değer var ve üçü farklı yere ait:

```
SIR                  DB şifresi, JWT imza anahtarı, şifreleme anahtarı
                     kuruluma özel, asla repoda olmamalı

DAVRANIŞ AYARI       senkron aralıkları, zaman aşımı süreleri,
                     hız sınırları, devre kesici eşikleri
                     varsayılanı var, kuruluma göre değişebilir

İŞ AYARI             tedarikçi çekme aralığı, kâr marjı kuralları
                     kullanıcı panelden değiştiriyor
```

Üçünü aynı yere koymak her birini bozuyor: sırlar repoya giriyor, davranış
ayarları sürümlenmiyor, ya da kullanıcı ayarları için uygulama yeniden
başlatılmak zorunda kalıyor.

## Karar

Üç kaynak, net ayrım:

```
.env            SIRLAR
                DB_PASSWORD · JWT_SECRET · SMTP_PASSWORD · ENCRYPTION_KEY
                .gitignore'da · yanında .env.example (değerler boş)

config.yaml     DAVRANIŞ AYARLARI
                repoda · sır içermez · okunabilir

DB              İŞ AYARLARI
                panelden değiştirilir
```

Okuma `spf13/viper` ile, `pkg/config/` içinde. Öncelik sırası:

```
ortam değişkeni  >  config.yaml  >  kodda yazılı varsayılan
```

Ortam değişkeni en üstte, çünkü kurulumda tek bir değeri değiştirmek için dosya
düzenlemek gerekmiyor.

`config.yaml` örneği:

```yaml
server:
  port: 8080
  shutdown_timeout: 15s

database:
  host: localhost
  port: 5432
  name: fullentegre
  max_connections: 20

sync:
  open_orders: 10s
  closed_orders: 60s
  claims: 60s
  products_listings: 1h

httpclient:
  default:
    timeout: 30s
    retries: 3
  sources:
    trendyol:
      requests_per_second: 10
      breaker_threshold: 5
    hepsiburada:
      requests_per_second: 5
      breaker_threshold: 5

log:
  level: info
```

**Yapılandırma `main.go`'da bir kez okunur** ve değerler modüllere parametre
olarak geçer ([ADR-0015](0015-manuel-dependency-injection.md)). Hiçbir modül `viper`'ı import
etmiyor; `domain/` ve `application/` yapılandırma nesnesini bile görmüyor —
yalnız ihtiyaç duyduğu değeri alıyor.

**Eksik ya da geçersiz ayar açılışta hata verir.** Zorunlu bir alan boşsa
uygulama açılmıyor ([ADR-0027](0027-yasam-dongusu.md)); çalışma anında
"bu ayar yoktu" sürprizi olmuyor.

**Hiçbir sır `config.yaml`'a yazılmaz.** Dosya repoda olduğu için bu kural
teknik olarak da gerekli; `.env.example` sır adlarını listeliyor, değerleri
değil.

### Senkron aralıkları niçin burada

Pazaryeri senkron aralıkları ([ADR-0023](0023-senkronizasyon.md)) `config.yaml`
içinde, panelde değil: kullanıcı bu sayıyı ayarlamak zorunda olmamalı. İleride
bir "geliştirici ayarları" ekranı eklenirse bu dosyayı okur.

Tedarikçi aralığı ayrı; o DB'de ve panelden ayarlanıyor, çünkü tedarikçi başına
gerçekten değişiyor.

## Neden diğerleri değil

### Her şeyi `.env`'e koymak

Küçük projelerde yaygın: senkron aralığı da, hız sınırı da `.env`'de bir satır.

İki sorun. Birincisi iç içe yapı: `httpclient.sources.trendyol.requests_per_second`
gibi bir ağacı düz ortam değişkenleriyle ifade etmek
`HTTPCLIENT_SOURCES_TRENDYOL_REQUESTS_PER_SECOND` gibi okunamaz adlar üretiyor.
İkincisi sürümleme: davranış ayarları repoda olmalı ki bir değişiklik git
geçmişinde görünsün, ama `.env` repoda olamıyor çünkü sır içeriyor.

### Her şeyi `config.yaml`'a koymak

Tek dosya, iç içe yapı mümkün. Sırlar repoda olmak zorunda kalıyor — kabul
edilemez ([ADR-0022](0022-kimlik-bilgisi.md)).

`config.yaml`'ı `.gitignore`'a koymak da çözüm değil: o zaman davranış ayarları
sürümlenmiyor ve yeni bir kurulumda hangi ayarların var olduğu bilinmiyor.

### Kodda yazılı sabitler

`const PollInterval = 10 * time.Second`. En basit. Değiştirmek için derleme
gerekiyor. `const claimsEvery = 6` gibi bir satır, "iade 60 saniyede bir
senkronlanır" bilgisini de kodun içine gömüyor ve okunamaz hale getiriyor.

Varsayılan değer olarak kodda duruyor; tek kaynak olarak değil.

### Yapılandırmayı veritabanında tutmak

Panelden ayarlanabilir olurdu. Açılışta okunması gereken ayarlar (veritabanı
bağlantısı) tanımı gereği veritabanından okunamıyor. İş ayarları DB'de,
altyapı ayarları dosyada.

### `viper` yerine standart kütüphane

`os.Getenv` ve `encoding/json` ile aynı iş yapılabilir — YAML yerine JSON
kullanılırsa standart kütüphane yeterli.

`viper`'ın seçilme gerekçesi: üç kaynağı (ortam değişkeni, dosya, varsayılan)
öncelik sırasıyla birleştirme işini hazır yapıyor. Elle yazılırsa her alan için
üç kademeli bir kontrol zinciri gerekiyor ve bir alanın atlanması sessizce sıfır
değer üretiyor.

YAML'ın JSON'a tercih edilme sebebi yorum satırı desteği: ayarın niçin o değerde
olduğunu dosyanın içine yazmak mümkün.

## Sonuçlar

**İyi yönü**

- Sır ile ayar birbirinden ayrı; `config.yaml` repoda güvenle duruyor.
- Davranış değişikliği git geçmişinde görünüyor.
- Yeni pazaryeri eklemek `config.yaml`'a bir blok eklemek demek; kodda pazaryeri
  adı geçmiyor ([ADR-0021](0021-dayaniklilik.md)).
- Eksik ayar açılışta yakalanıyor.

**Bedeli**

- İki dosya ve ortam değişkenleri — bir ayarın hangi değeri aldığını anlamak
  için üç yere bakmak gerekiyor. `pkg/config/` açılışta etkin değerleri
  loglayarak bunu hafifletiyor (sırlar maskeli).
- `viper` bir bağımlılık daha ve paket ağacı küçük değil.
- `config.yaml` repoda olduğu için her kurulum aynı dosyayla başlıyor; kuruluma
  özel değişiklikler ya ortam değişkenine taşınıyor ya da dosya yerel olarak
  değişip git'te kirli kalıyor.

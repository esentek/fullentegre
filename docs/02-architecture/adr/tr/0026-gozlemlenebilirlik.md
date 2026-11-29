# ADR-0026 — Gözlemlenebilirlik

- **Durum:** Kabul edildi
- **Tarih:** 2026-11-29
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0021](0021-dayaniklilik.md), [ADR-0024](0024-hata-yonetimi.md), [ADR-0036](0036-guvenlik-tabani.md)

## Bağlam

Uygulama tek ofis bilgisayarında, kullanıcının yanında çalışıyor. "Sipariş
çekilmedi" dendiğinde sebebi bulmanın bir yolu olması gerekiyor: pazaryeri mi
hata verdi, kimlik bilgisi mi yanlış, hız sınırı mı devrede, yoksa senkron hiç
koşmadı mı.

Arka plan işleri kullanıcının göremediği yerde çalışıyor
([ADR-0018](0018-outbox-iscisi.md), [ADR-0023](0023-senkronizasyon.md)). Bir
senkron turu sessizce durursa kimse farketmiyor; bunu görünür kılmak gerekiyor.

## Karar

Üç ayrı araç, üç ayrı soru:

| Araç | Cevapladığı soru | Yerleşim |
|---|---|---|
| Yapılandırılmış log (zap) | Ne oldu | `pkg/log/` |
| Metrik (Prometheus) | Ne kadar, ne sıklıkla | `pkg/metrics/` |
| İzleme (OpenTelemetry) | Bir istek hangi adımlardan geçti, nerede yavaşladı | `pkg/tracing/` |

**Log: `zap`.** Yapılandırılmış, yani her satır alanlardan oluşuyor:

```go
log.Error("pazaryeri çekme hatası",
    "kaynak", "trendyol", "satici", saticiID, "hata", err)
```

Log yalnız `api/` katmanında ve arka plan işlerinin tur sonunda yazılır, bir kez
([ADR-0024](0024-hata-yonetimi.md)). `domain/` ve `application/` loglamıyor;
import testi bunu zorluyor.

**Hiçbir sır loglanmaz.** API anahtarı, jeton, şifre log'a yazılmaz; yazılması
gereken yerde maskelenir ([ADR-0036](0036-guvenlik-tabani.md), 26. kural).

**Metrik: `prometheus/client_golang`.** `/metrics` ucunda metin olarak
sunuluyor, Grafana oradan okuyor. İlk sürümde tutulan metrikler:

```
istek_suresi_saniye{yol,yontem,durum}     histogram
pazaryeri_cagri_toplam{kaynak,sonuc}      sayaç
pazaryeri_cagri_suresi{kaynak}            histogram
outbox_bekleyen_satir                     ölçer
devre_kesici_durum{anahtar}               ölçer
senkron_son_basarili_zaman{kaynak}        ölçer
```

Son metrik en önemlisi: [ADR-0023](0023-senkronizasyon.md)'ün en büyük riski
sessiz başarısızlık ve bu metrik onu görünür kılıyor.

**İzleme: OpenTelemetry.** Bir isteğin katmanlar ve dış çağrılar boyunca
izlenmesi. `ctx` zincirinin tamamında taşınıyor
([ADR-0021](0021-dayaniklilik.md)).

### İşlevsel olmayan gereksinimler

Bu ADR ve [ADR-0021](0021-dayaniklilik.md), [ADR-0027](0027-yasam-dongusu.md),
[ADR-0028](0028-yapilandirma.md) birlikte şu listeyi kapsıyor. Hepsi uygulanacak
ve hiçbiri `domain/` ya da `application/` içine girmeyecek:

| Gereksinim | ADR |
|---|---|
| Yapılandırılmış log | bu ADR |
| Metrik ve görselleştirme | bu ADR |
| İstek süresi metriği | bu ADR |
| Dağıtık izleme | bu ADR |
| Graceful shutdown | [ADR-0027](0027-yasam-dongusu.md) |
| Healthcheck | [ADR-0027](0027-yasam-dongusu.md) |
| Ortam değişkeni ve dosya yapılandırması | [ADR-0028](0028-yapilandirma.md) |
| Zaman aşımı | [ADR-0021](0021-dayaniklilik.md) |
| HTTP istemcisi | [ADR-0021](0021-dayaniklilik.md) |
| Context propagation | [ADR-0021](0021-dayaniklilik.md) |
| HTTP tekrar deneme | [ADR-0021](0021-dayaniklilik.md) |
| Devre kesici | [ADR-0021](0021-dayaniklilik.md) |
| Hız sınırı | [ADR-0021](0021-dayaniklilik.md) |

## Neden diğerleri değil

### `zap` yerine `log/slog`

`log/slog` Go 1.21'den beri standart kütüphanede ve aynı yapılandırılmış log
işini yapıyor. Bir bağımlılık azalırdı.

`zap`'ta kalma gerekçesi iki: üretim ortamında yaygın kullanılan bir araç olması
ve örnekleme (sampling), birden çok çıktı hedefi gibi yetenekleri hazır sunması.
Kütüphane kuralı ([ADR-0022](0022-kimlik-bilgisi.md)) yalnız güvenlik ve
şifrelemeyi kapsıyor; bu alan serbest.

Karar yeniden ele alınırsa maliyeti düşük: log çağrıları `pkg/log/` arkasında,
`zap` yalnız orada görünüyor.

### Prometheus istemcisini kendimiz yazmak

Prometheus bir kütüphane değil, bir metin biçimi. Sayaçları `sync/atomic` ile
bellekte tutup `/metrics` ucunda şu satırları yazdırmak yeterli:

```
pazaryeri_cagri_toplam{kaynak="trendyol"} 1423
istek_suresi_saniye_bucket{le="0.1"} 980
```

Sayaç ve ölçer kolay. Zor olan histogram — süreleri kovalara bölmek, `le`
etiketlerini doğru üretmek, toplamları tutarlı tutmak. Burada yapılan bir hata
grafikleri sessizce yanlış gösteriyor ve kimse farketmiyor. Yaklaşık 150 satır
kod karşılığında bu risk alınmıyor.

Grafana zaten harici bir araç; Go bağımlılığı değil.

### OpenTelemetry'yi atmak

Tek süreçli bir uygulamada dağıtık izlemenin değeri sınırlı: bir istek tek
süreçte kalıyor, modüller arası çağrı doğrudan fonksiyon çağrısı
([ADR-0012](0012-gateway.md)). Dış HTTP çağrılarının süresi metriklerden de
görülebiliyor.

Yine ekleniyor, çünkü bir senkron turu beş pazaryerini sırayla geziyor
([ADR-0023](0023-senkronizasyon.md)) ve hangi adımda yavaşladığı metrikten
okunamıyor.

İzleme en ağır bağımlılık; paket ağacı büyük. Sıralamada en sona bırakılıyor,
log ve metrik önce yazılır.

### Harici günlük toplayıcı (Loki, ELK)

Log'ları merkezi bir yere göndermek. Tek makinede çalışan bir uygulamada
dosyadaki log'u okumak yeterli. Ayrı bir servis işletmek ve yedeklemek gerekiyor.

### Barındırılan APM hizmeti

Aylık ücret, ve verinin dışarıya gitmesi. Uygulama satıcı verisi taşıyor; dışarı
çıkması istenmiyor.

## Sonuçlar

**İyi yönü**

- "Sipariş çekilmedi" şikâyeti log'dan ve metrikten cevaplanabiliyor.
- `senkron_son_basarili_zaman` metriği sessiz başarısızlığı görünür kılıyor.
- Üçü de `pkg/` altında; `domain/` ve `application/` hiçbirini görmüyor.

**Bedeli**

- Üç ayrı araç, üç ayrı yapılandırma. OpenTelemetry paket ağacı büyük.
- Grafana ve Prometheus sunucusu ayrı kurulum gerektiriyor; uygulama tek
  dosyalık dağıtım olsa da gözlemlenebilirlik yığını değil.
- Log dosyası büyüyor; döndürme (rotation) ayarı gerekiyor.
- Metrik etiketlerinde satıcı kimliği kullanılmıyor — kullanılırsa etiket
  birleşimi sayısı (cardinality) patlıyor ve Prometheus yavaşlıyor. Satıcı
  bazlı ayrıntı metrikte değil, log'da.

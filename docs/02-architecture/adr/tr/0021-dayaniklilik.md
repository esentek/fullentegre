# ADR-0021 — Dış çağrı dayanıklılığı

- **Durum:** Kabul edildi
- **Tarih:** 2026-11-29
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0005](0005-katmanlar.md), [ADR-0023](0023-senkronizasyon.md), [ADR-0028](0028-yapilandirma.md)

## Bağlam

Uygulama sürekli dış sistemlere istek atıyor: beş pazaryerinin API'si, çok
sayıda tedarikçinin XML akışı, kargo firmasının servisi. Bunların hepsi
yavaşlıyor, hata veriyor, hız sınırı uyguluyor.

Dört mekanizma gerekiyor:

| Mekanizma | Hangi sorunu çözüyor |
|---|---|
| Zaman aşımı (timeout) | Cevap vermeyen sunucu goroutine'i sonsuza kadar tutuyor |
| Tekrar deneme (retry) | Geçici hata (ağ kesintisi, 503) tüm turu düşürüyor |
| Devre kesici (circuit breaker) | Çöken bir pazaryerine istek atmaya devam etmek boşa zaman |
| Hız sınırı (rate limit) | Pazaryeri "çok istek attın" diyip hesabı kısıtlıyor |

## Karar

| Mekanizma | Araç |
|---|---|
| Zaman aşımı | `context.WithTimeout` (standart kütüphane) |
| Tekrar deneme | `hashicorp/go-retryablehttp` (geri çekilme + rastgele gecikme) |
| Devre kesici | `sony/gobreaker/v2` |
| Hız sınırı | `golang.org/x/time/rate` |

**Devre kesici ve hız sınırı anahtar başına çalışır.**

```
anahtar  =  "<kaynak>:<satici>"

örnekler:  "trendyol:satici7"   "hepsiburada:satici7"   "tedarikciXYZ:-"
```

Gerekçe: Trendyol'un bir satıcı için uyguladığı hız sınırı diğer satıcıyı
etkilemiyor. Tek bir küresel sınır ya hepsini gereksiz yavaşlatıyor ya da hiç
korumuyor. Aynı mantık devre kesici için de geçerli — bir satıcının hesabı
kısıtlandıysa diğerinin çağrıları engellenmemeli.

**Yerleşim: `pkg/httpclient/` ve `infrastructure/`.**

```
pkg/httpclient/        zaman aşımı, tekrar deneme, devre kesici, hız sınırı
                       anahtar bazlı, pazaryeri adı BİLMEZ

infrastructure/        pazaryeri istemcisi bu client'ı kullanır

application/           yalnız PORTU görür ([ADR-0006](0006-port-yerlesimi.md))
                       retryablehttp, gobreaker import ETMEZ
```

Bu kural kritik. Tekrar deneme ve devre kesici handler katmanına girdiğinde
`application/` altyapıya bağımlı hale geliyor ve handler testi için HTTP
sunucusu taklidi gerekiyor. Import testi ([ADR-0004](0004-modul-siniri.md)) bunu
derleme zamanında engelliyor.

**Ayarlar `config.yaml`'da** ([ADR-0028](0028-yapilandirma.md)). Kodda pazaryeri
adı geçmiyor:

```yaml
httpclient:
  varsayilan:
    zaman_asimi: 30s
    tekrar_sayisi: 3
  kaynaklar:
    trendyol:
      istek_saniye: 10
      devre_esigi: 5
```

**Context propagation:** `ctx` her katmandan geçer ve dış çağrıya kadar
taşınır. İptal ve zaman aşımı zincirin tamamında işliyor. Transaction nesnesi
`ctx` içinde taşınmaz; açıkça parametre olarak geçer
([ADR-0014](0014-outbox.md)).

## Neden diğerleri değil

### Dördünü de kendimiz yazmak

Her biri 50-80 satır: `time` ve `sync` ile belirteç kovası (token bucket),
sayaçlı devre kesici, geri çekilmeli tekrar döngüsü. Projede `pgx` dışında
üçüncü parti kütüphane kalmazdı.

Tartışıldı ve reddedildi. Kütüphane kuralı yalnız güvenlik ve şifrelemeyi
kapsıyor ([ADR-0022](0022-kimlik-bilgisi.md)); bu alanda hazır kütüphane
kullanılıyor. Kendi yazmanın getirisi estetik, bedeli hazır kütüphanelerin test
edilmiş uç durumları — özellikle devre kesicinin yarı açık durumu ve tekrar
denemenin rastgele gecikme hesabı.

### Tek küresel hız sınırı

Tek bir `rate.Limiter`. En az kod. Beş pazaryeri ve N tedarikçi tek kovadan
içtiği için ya hepsi gereksiz yavaşlıyor ya da pazaryeri başına sınır aşılıyor.

### Tekrar deneme ve devre kesiciyi handler içinde tutmak

`application/` katmanının `retryablehttp.Client` tutması. Daha az dosya, daha az
soyutlama. Katman altyapıya bağımlı hale geliyor ve handler birim testi HTTP
gerektiriyor. Karardaki yerleşim kuralı tam bunu engellemek için var.

### Dayanıklılığı dışarıdan bir katmanla sağlamak

Ters vekil sunucu (reverse proxy) ya da hizmet ağı (service mesh) kullanmak. Tek
süreçli, tek makineli bir uygulamada ayrı bir bileşen işletmek anlamsız; ayrıca
hız sınırının anahtar bazlı olması uygulama içi bilgiyi (hangi satıcı) gerektiriyor
ve bu bilgi vekil sunucuda yok.

## Sonuçlar

**İyi yönü**

- Bir pazaryeri çökse diğerleri çalışmaya devam ediyor.
- Hız sınırı aşımı yaşanmıyor; ayar değiştirmek için kod derlemek gerekmiyor.
- `application/` ve `domain/` bu kütüphaneleri hiç görmüyor.
- Kodda pazaryeri adı yok; yeni bir pazaryeri eklemek `config.yaml`'a satır
  eklemek demek.

**Bedeli**

- Dört üçüncü parti kütüphane.
- Anahtar bazlı yönetim bellekte anahtar başına nesne tutuyor; satıcı ve kaynak
  sayısı arttıkça bu artıyor.
- Devre kesici açıkken yapılan çağrılar hata dönüyor; çağıran tarafın bunu
  "sistem hatası" değil "şimdi deneme" olarak ele alması gerekiyor.
- Tekrar deneme, idempotent olmayan bir çağrıyı iki kez yapabiliyor. Pazaryerine
  yazma çağrılarında bu dikkat gerektiriyor.

**Koda bırakılan**

- Pazaryerine **yazma** çağrılarında tekrar denemenin güvenli olup olmadığı her
  uç için ayrı doğrulanacak. Okuma çağrılarında sorun yok.

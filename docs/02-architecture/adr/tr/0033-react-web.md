# ADR-0033 — React web arayüzü

- **Durum:** Kabul edildi
- **Tarih:** 2026-11-29
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0032](0032-qt-masaustu.md), [ADR-0035](0035-api-sozlesmesi.md), [ADR-0036](0036-guvenlik-tabani.md)

## Bağlam

Masaüstü istemcisi ([ADR-0032](0032-qt-masaustu.md)) ofis bilgisayarında. Ama
bazı kullanım yerleri masaüstüne uymuyor:

```
depo personeli    kendi bilgisayarından yalnız paketleme ekranı
muhasebe          kendi bilgisayarından yalnız fatura ekranı
ofis dışı erişim  kurulum yapmadan tarayıcıdan bakmak
```

Üç erişim seviyesinin ikisi bu şekilde çalışıyor. Her makineye Qt uygulaması
kurmak ve güncellemek yerine tarayıcıdan erişim gerekiyor.

## Karar

Web arayüzü React ile yazılır. Arka uçla `/api/v1` sözleşmesi üzerinden konuşur
([ADR-0035](0035-api-sozlesmesi.md)).

Güvenlik kuralları ([ADR-0036](0036-guvenlik-tabani.md)):

```
17  dangerouslySetInnerHTML YASAK — React'in kendi kaçışı kullanılır (XSS)
18  jeton localStorage'da DEĞİL; httpOnly cookie ya da bellekte
19  cookie kullanılırsa SameSite=Strict + CSRF jetonu
20  hiçbir sır frontend paketine girmez
```

20. kural özellikle önemli: tarayıcıya giden her şey görülebiliyor. Pazaryeri
API anahtarı hiçbir durumda istemciye ulaşmıyor; pazaryerine istek atan taraf
her zaman arka uç.

## Neden diğerleri değil

### Vue ya da Svelte

Svelte daha küçük paket üretiyor, Vue öğrenme eğrisi daha yumuşak. İkisi de
teknik olarak uygun.

React'ın seçilme gerekçesi iki: iş görüşmelerinde en çok istenen arayüz
kütüphanesi, ve Flutter dışındaki üçüncü parti bileşen ekosisteminin en geniş
olanı. Bu projede binlerce satırlık tablo, filtre ve sütun ayarı gerekiyor;
hazır tablo bileşenleri React tarafında daha olgun.

### Sunucu tarafı HTML şablonu (Go `html/template`)

Arka uç HTML üretir, JavaScript neredeyse yok. En az hareketli parça, tek dil,
tek dağıtım.

Reddedilme gerekçesi: sipariş ekranı canlı güncellenmek zorunda — 10 saniyede bir
yeni sipariş geliyor ([ADR-0023](0023-senkronizasyon.md)) ve sayfanın yenilenmesi
kullanıcıyı işinden koparıyor. Tablo sıralama, çoklu seçim ve toplu işlem de
sunucu şablonuyla her tıklamada sayfa yenilemesi demek.

### HTMX

Sunucu şablonunun canlı güncelleme ile birleştirilmiş hali. Yukarıdaki sorunların
çoğunu çözüyor ve JavaScript yazmayı neredeyse ortadan kaldırıyor. Gerçek bir
seçenek.

Reddedilme gerekçesi: toplu ürün yükleme ekranı gibi karmaşık istemci tarafı
durum tutan ekranlarda HTMX'in modeli zorlanıyor. Ayrıca iş görüşmesi hedefi
([ADR-0001](0001-adr-sablonu.md) bağlamında projenin amacı) React'i öne
çıkarıyor.

### Qt arayüzünü web'e taşımak (Qt for WebAssembly)

Tek arayüz kodu. Paket boyutu çok büyük, tarayıcıda ilk yükleme süresi kabul
edilemez, ve erişilebilirlik ile tarayıcı davranışları (geri düğmesi, bağlantı
kopyalama) çalışmıyor.

## Sonuçlar

**İyi yönü**

- Kurulum gerektirmiyor; tarayıcı yeterli.
- Depo ve muhasebe personeli yalnız kendi ekranını görüyor.
- Güncelleme tek yerde; her makineye dağıtım yok.

**Bedeli**

- Masaüstü arayüzüyle görsel ve davranışsal tutarlılık elle sağlanıyor; iki ayrı
  kod tabanı.
- Donanım erişimi yok (barkod okuyucu, etiket yazıcısı). Bu ekranlar yalnız
  masaüstünde.
- JavaScript paket boyutu ve derleme adımı; `npm` bağımlılık ağacı Go tarafından
  büyük.

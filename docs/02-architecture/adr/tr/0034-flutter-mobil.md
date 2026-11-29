# ADR-0034 — Flutter mobil istemcisi

- **Durum:** Kabul edildi
- **Tarih:** 2026-11-29
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0033](0033-react-web.md), [ADR-0035](0035-api-sozlesmesi.md)

## Bağlam

Mobil ihtiyacı masaüstü ve web'den farklı. Tam bir yönetim arayüzü değil, iki
dar iş:

```
bakma      "bugün kaç sipariş geldi", "şu ürünün stoğu ne"
           ofis dışındayken hızlı kontrol

bildirim   yeni sipariş, stok tükenmesi, fiyat sapması
           ([ADR-0020](0020-urun-ve-ilan-gecmisi.md))
```

Mobil istemcinin önemli bir özelliği var: **zorla güncellenemiyor.** Kullanıcı
uygulamayı güncellemezse eski sürüm cebinde kalıyor ve eski uçları çağırmaya
devam ediyor. Bu, API sürümleme kararının
([ADR-0035](0035-api-sozlesmesi.md)) tek gerekçesi.

## Karar

Mobil istemci Flutter ile yazılır. Arka uçla `/api/v1` sözleşmesi üzerinden
konuşur.

Kapsam bilinçli olarak dar: görüntüleme ve bildirim. Ürün yükleme, toplu işlem,
fiyat kuralı tanımlama gibi ekranlar mobilde yok.

## Neden diğerleri değil

### React Native

React bilgisi ([ADR-0033](0033-react-web.md)) doğrudan kullanılabilirdi; tek dil,
tek ekosistem.

Reddedilme gerekçesi: Flutter'ın tek bir çizim motoru kullanması, iOS ve Android
arasında görsel tutarlılığı kendiliğinden sağlıyor. React Native platform
bileşenlerini sardığı için aynı kod iki platformda farklı görünüyor ve farklar
elle kapatılıyor. Dar kapsamlı bir uygulamada bu farkla uğraşmak istenmiyor.

İkinci gerekçe: Flutter de iş görüşmelerinde istenen bir beceri ve React'ten
farklı bir alan açıyor.

### Yalnız mobil uyumlu web arayüzü (responsive)

React arayüzünün ([ADR-0033](0033-react-web.md)) telefonda da çalışması. Hiç
yeni kod gerekmiyor, sürümleme sorunu da ortadan kalkıyor — tarayıcı her zaman
en son sürümü yüklüyor.

Reddedilme gerekçesi tek: **anlık bildirim.** Tarayıcı bildirimleri iOS'ta
sınırlı ve uygulama kapalıyken güvenilir çalışmıyor. Bildirim mobil ihtiyacının
yarısı olduğu için bu belirleyici.

Not: bu gerekçe zayıflarsa (iOS tarayıcı bildirimleri olgunlaşırsa) karar
yeniden ele alınmaya değer. Mobil istemci üçüncü bir kod tabanı ve projedeki en
tartışmaya açık karar bu.

### Yerel Android ve iOS (Kotlin + Swift)

En iyi platform uyumu. İki ayrı kod tabanı, iki ayrı dil. Dar kapsamlı bir
uygulama için orantısız.

### Mobil istemci hiç yazmamak

Masaüstü ve web yeterli olurdu; mobil kapsam zaten dar. Yazılma gerekçesi
anlık bildirim ihtiyacı yazılmasını gerektirdi.

## Sonuçlar

**İyi yönü**

- Ofis dışından hızlı kontrol ve anlık bildirim mümkün.
- Tek kod tabanı iki platforma çıkıyor.
- Kapsam dar tutulduğu için bakım yükü sınırlı.

**Bedeli**

- Üçüncü bir arayüz kod tabanı, üçüncü bir dil (Dart).
- **API sürümleme zorunlu hale geliyor** ([ADR-0035](0035-api-sozlesmesi.md)).
  Eski bir mobil sürüm aylarca eski uçları çağırmaya devam edebiliyor, dolayısıyla
  bir uç kırıcı biçimde değiştirilemiyor.
- Uygulama mağazası süreçleri (inceleme, sürüm yayınlama) ek iş getiriyor.
- Mobil, ofis ağı dışından bağlanıyor; arka ucun dışa açık bir adresi gerekiyor.
  Bu, güvenlik yüzeyini genişletiyor ([ADR-0036](0036-guvenlik-tabani.md)).

**Koda bırakılan**

- Arka ucun dışa nasıl açılacağı (sabit IP, tünel hizmeti, VPN). Güvenlik
  etkisi olduğu için ayrı değerlendirilecek; mobil istemci sıralamada en sonda.

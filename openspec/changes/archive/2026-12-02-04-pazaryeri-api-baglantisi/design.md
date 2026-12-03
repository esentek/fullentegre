# Design

## Context

`account` modülü bugün bağlantı kaydetme, listeleme, güncelleme ve silmeyi
yapıyor; `TestConnection` handler'ı ise sahte — yalnız kayıtlı verinin
şifresinin çözülebildiğine bakıyor, dışarıya hiç çıkmıyor.

Mevcut yerleşim:

```
  modules/account/
    module.go                                      composition root
    internal/api/server.go                         rota tablosu
    internal/application/port.go                   ConnectionRepository, Encryptor
    internal/application/command/                   4 handler
      test_connection_handler.go                   <- sahte olan burada
    internal/application/query/                     3 handler
      list_platforms_handler.go                    alan listesini uretir
    internal/domain/connection.go                  PlatformConnection aggregate
    internal/domain/platform.go                    platform listesi + alan tanimlari
    internal/infrastructure/connection_repository.go
    internal/infrastructure/encryptor.go           AES-256-GCM
```

Kısıt: `pkg/` altında dış dünyaya konuşan hiçbir paket yok. Uygulamanın bugüne
kadarki bütün trafiği içe dönük (veritabanı, HTTP sunucusu). Bu değişiklik dışa
doğru ilk adım.

İkinci kısıt: beş pazaryeri beş farklı kimlik doğrulama biçimi kullanıyor. Üçü
isteğe doğrudan kimlik koyuyor, biri önce jeton alıyor, biri tek jeton
taşıyor. Ortak bir "kimlik koy" soyutlaması bu beşini örtmüyor.

Masaüstünde pazaryeri kart ızgarası (`makePlatformGrid`) üç sayfada ortak
kullanılıyor ama durumsuz: hangi pazaryerine bağlantı olduğunu bilmiyor.

## Goals / Non-Goals

**Goals:**

- Kullanıcı her pazaryeri için kimlik bilgisini girebilsin ve girdiğinin doğru
  olduğunu uygulama içinde görebilsin.
- Doğrulama gerçek olsun: pazaryerinin kendi ucuna istek atsın.
- Dış istek altyapısı bir kez kurulsun ve sonraki bütün entegrasyonlar onu
  kullansın.
- Kimlik bilgisinin çözülmüş hâli sunucudan hiç çıkmasın.
- Üç ekranda tek bileşen kalsın; davranış tek yerde tanımlı olsun.

**Non-Goals:**

- Pazaryerinden veri çekmek. Bu değişiklik yalnız kimlik doğrular.
- IdeaSoft'un tarayıcı üzerinden yetki verme akışı.
- Test ortamı seçimi.
- Jeton önbelleği ve yenileme döngüsü. Pazarama doğrulamada bir kez jeton
  alıyor; önbellek sipariş çekmeye geldiğinde gerekecek.
- Eski veritabanından anahtar taşıma.

## Decisions

### 1 · Doğrulama `account` modülünde kalıyor

Doğrulama isteğini `account/internal/infrastructure/` altındaki pazaryeri
adapter'ları atacak. Sipariş çekme kodu buraya girmeyecek; o kendi modülünde
olacak ve anahtarı `account`'tan gateway metoduyla isteyecek
([ADR-0012](../../../docs/02-architecture/adr/tr/0012-gateway.md)).

Kural tek cümle: **anahtarın sahibi `account`, isteği atan ise veriye ihtiyacı
olan modül.** Doğrulamada veriye ihtiyaç duyan `account`'un kendisi — "bu
anahtar geçerli mi" onun sorusu.

**Neden diğerini seçmedik.** Bütün pazaryeri istemcilerini tek bir ortak modülde
toplamak düşünüldü. Reddedildi: o modül bütün context'lerin ihtiyacını taşıyan
bir ortak yığına dönüşür ve modül sınırı
([ADR-0004](../../../docs/02-architecture/adr/tr/0004-modul-siniri.md)) anlamını
yitirir. Her modül kendi ihtiyacı kadar adapter yazıyor; paylaşılan tek şey
taşıma katmanı.

### 2 · Dayanıklı taşıma `pkg/httpclient` içinde

Zaman aşımı, yeniden deneme, devre kesici ve hedef başına hız sınırı tek bir
ortak pakette
([ADR-0021](../../../docs/02-architecture/adr/tr/0021-dayaniklilik.md)).

```
  pkg/httpclient/
    client.go      istek atan sarmalayici; zaman asimi + yeniden deneme
    breaker.go     hedef basina devre kesici
    limiter.go     hedef basina hiz siniri
```

Devre kesici ve hız sınırı **anahtar başına** tutulacak ve anahtarın biçimi
ADR-0021'de belirlenmiş:

```
  anahtar = "<kaynak>:<satici>"      ornek: "trendyol:satici7"
```

Satıcı da anahtara giriyor, yalnız pazaryeri değil: Trendyol'un bir satıcıya
uyguladığı kısıt diğer satıcıyı etkilemiyor. Pazaryeri bazlı tek anahtar, bir
satıcının hesabı kısıtlandığında diğerinin çağrılarını da keser.

`pkg/httpclient` **pazaryeri adı bilmiyor.** Anahtarı çağıran veriyor, ayarları
`config.yaml`'daki kaynak adıyla okuyor. Paketin içinde "trendyol" gibi bir
sabit geçmiyor.

Ayarlar ADR-0021'in verdiği biçimde:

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

Hız sınırı değerleri pazaryeri dokümanlarından geliyor; Trendyol aynı uca 10
saniyede 50 istek veriyor. Doğrulama kullanıcı tetiklemeli ve seyrek olduğu için
sınıra yaklaşmıyor, ama sınır baştan kuruluyor çünkü sipariş çekme onu
kullanacak.

Kullanılacak araçlar ADR-0021'de sabit: zaman aşımı `context.WithTimeout`,
tekrar deneme `hashicorp/go-retryablehttp`, devre kesici `sony/gobreaker/v2`,
hız sınırı `golang.org/x/time/rate`.

**Neden diğerini seçmedik.** Üç mekanizmayı her adapter'ın kendi içinde
kurması düşünüldü. Reddedildi: beş adapter beş kez aynı kodu taşır, ve biri
unutulduğunda bu ancak üretimde anlaşılır.

### 3 · Dış servis istemcisinin arkasına port konuyor

[ADR-0006](../../../docs/02-architecture/adr/tr/0006-port-yerlesimi.md) bu
kararı koda bırakmıştı. Karar: **port konuyor.**

`application/port.go` içinde pazaryeri doğrulayıcısı için bir outbound port
tanımlanıyor; `infrastructure/` onu pazaryeri başına karşılıyor. Handler somut
istemciyi değil port'u tanıyor.

```
  application/port.go          CredentialVerifier arayuzu
  infrastructure/verify/       pazaryeri basina adapter
```

Gerekçe: doğrulama handler'ının testi ağ olmadan yazılabiliyor. Port olmazsa
handler'ı test etmek için gerçek HTTP sunucusu gerekir.

**Neden diğerini seçmedik.** `pkg/transaction` gibi somut tip olarak enjekte
etmek düşünüldü. Reddedildi: transaction yöneticisinin tek bir uygulaması var,
doğrulayıcının beş tane var ve testte altıncısı (sahte) gerekiyor. Çoklu
uygulama port'u haklı çıkarıyor.

### 4 · Pazaryeri başına adapter, ortak arayüz

Her pazaryeri aynı port'u karşılayan kendi adapter'ını yazıyor. Kimlik koyma
biçimi adapter'ın içinde kalıyor:

| Pazaryeri | Kimliği nereye koyuyor | Doğrulama çağrısı | Sınır |
|---|---|---|---|
| Trendyol | Basic + zorunlu istemci kimliği başlığı | onaylı ürün listesi, tek kayıt | 2000/dk |
| Hepsiburada | Basic | ucuz liste sorgusu | — |
| N11 | iki ayrı başlık | tek kayıtlık sevkiyat paketi | 1000/dk |
| Pazarama | önce jeton alır, sonra kullanır | jetonun dönmesi | — |
| Kargonomi | tek jeton, Bearer | bakiye sorgusu | — |

Doğrulama çağrıları okuma; hiçbiri pazaryerinde bir şey değiştirmiyor. Canlıya
karşı atılması güvenli.

**Doğrulama ucu seçilirken sınıra bakılıyor.** Trendyol için ilk aday iade ve
sevkiyat adresleri sorgusuydu; dokümanı o uca **saatte 1 istek** sınırı koyuyor.
Kullanıcı "kaydet ve bağlan"a ikinci kez bastığında yetki hatası değil sınır
hatası alırdı ve bu, bilgilerini yanlış sanmasına yol açardı. Yerine satıcıya
özel, salt okuma ve yüksek sınırlı onaylı ürün listesi seçildi; tek kayıt
istenerek yanıt küçük tutuluyor.

Ölçüt üç madde: **satıcıya özel** olmalı (yanlış satıcı kimliği hata vermeli),
**salt okuma** olmalı, ve **sınırı bol** olmalı.

**Neden diğerini seçmedik.** Tek bir jenerik adapter yazıp kimlik biçimini
yapılandırmadan okumak düşünüldü. Reddedildi: Pazarama'nın jeton alma adımı ve
Trendyol'un istemci kimliği başlığı yapılandırmayla anlatılamıyor; jenerik
adapter her pazaryeri için bir istisna dalı kazanır ve okunamaz hâle gelir.

### 5 · Hata üç sınıfa ayrılıyor

Kullanıcıya dönen mesajı belirleyen ayrım:

```
  YETKI HATASI      pazaryeri 401/403 dondu
                    -> "su bilgileri kontrol edin"

  ULASILAMADI       zaman asimi, baglanti hatasi, 5xx, devre kesici acik
                    -> "pazaryerine ulasilamadi, sonra tekrar deneyin"
                    -> bilgilerin yanlis oldugu SOYLENMIYOR

  YETKI BEKLEMEDE   yetkilendirmenin gecikmesi bilinen pazaryerinde yetki hatasi
                    -> "yetkilendirme devreye girmemis olabilir, bekleyin"
```

Üçüncü sınıf Hepsiburada için gerekiyor: satıcı bizi entegratör olarak
yetkilendirdikten sonra devreye girmesi zaman alıyor ve bu süre içinde yetki
hatası dönüyor. İlk denemede "bilgileriniz yanlış" demek kullanıcıyı yanlış
yere gönderir.

Hatalar `pkg/apperr` türlerine eşleniyor: yetki hatası `Invalid`, ulaşılamadı
`External`
([ADR-0024](../../../docs/02-architecture/adr/tr/0024-hata-yonetimi.md)).

**Neden diğerini seçmedik.** Tek tip "bağlantı kurulamadı" mesajı düşünüldü.
Reddedildi: kullanıcı doğru anahtarı yanlış sanıp değiştirmeye çalışır, ve
gerçek sorun (ağ ya da bekleme) hiç anlaşılmaz.

### 6 · Bağlantı durumu dört hâl

`domain/connection.go` içindeki durum kümesine bir hâl ekleniyor:

```
  untested      kaydedildi, henuz dogrulanmadi
  ok            dogrulandi
  failed        dogrulama basarisiz
  disconnected  kullanici baglantiyi kesti      <- YENI
```

`disconnected` ile `failed` ayrı tutuluyor: biri kullanıcının kararı, diğeri bir
hata. Kart ikisini de "bağlı değil" gösteriyor ama kayıt hangisi olduğunu
biliyor ve kullanıcıya doğru mesaj veriliyor.

Şema adımı: `account` modülüne durum kümesini genişleten bir migration
([ADR-0017](../../../docs/02-architecture/adr/tr/0017-migration.md)).

**Neden diğerini seçmedik.** Kesmeyi `failed` olarak yazmak düşünüldü.
Reddedildi: kullanıcı bilinçli kestiğinde ekranda "doğrulama başarısız" görmek
yanlış bilgi.

### 7 · Entegratör adı kimlik bilgisi haritasında

Entegratör adı `credentials` haritasına yeni bir alan olarak giriyor; ayrı kolon
açılmıyor. Sır değil ama her zaman anahtarlarla birlikte kullanılıyor ve yalnız
istek kurulurken okunuyor. Şema değişikliği gerektirmiyor.

`domain/platform.go` içindeki Trendyol alan listesine ekleniyor, böylece form da
kendiliğinden bu alanı gösteriyor.

**Neden diğerini seçmedik.** Ayrı kolon düşünüldü. Reddedildi: bir migration
daha açıyor ve karşılığında hiçbir şey kazandırmıyor — alan şifreyi çözmeden
okunmak zorunda değil.

### 8 · Kargonomi alan listesi düzeltiliyor

`domain/platform.go` Kargonomi için iki alan tanımlıyor (`api_key`,
`api_secret`). Dokümanı tek bir Bearer jetonu istiyor. Alan listesi tek alana
indiriliyor.

Bu bir veri göçü sorunu doğurmuyor: Kargonomi bağlantısı henüz hiç
kurulamadığı için kayıt yok.

### 9 · Maskeleme ve dokunulmayan alan

Okuma bugün zaten maskeli dönüyor (son dört karakter). Eklenen davranış:
güncelleme isteğinde bir alan **maskeli hâliyle** geldiyse, sistem onu
"değiştirilmedi" sayıp saklı değeri koruyor. Kullanıcı yalnız değiştirdiği
alanı yazıyor.

Çözülmüş kimlik bilgisi hiçbir uçtan dışarı çıkmıyor
([ADR-0022](../../../docs/02-architecture/adr/tr/0022-kimlik-bilgisi.md)).

**Neden diğerini seçmedik.** Düz metin döndürüp formu doldurmak düşünüldü.
Reddedildi: anahtar ağ üzerinden düz metin geçer ve masaüstü belleğinde durur;
kazancı yalnız kullanım kolaylığı.

### 10 · Masaüstü: ızgara durum kazanıyor

`makePlatformGrid` bugün durumsuz bir yardımcı. İş ortağı kimliği alan ve o
ortağın bağlantılarını yükleyen bir bileşene dönüşüyor. Üç sayfa aynı bileşeni
kullandığı için davranış tek yerde kalıyor.

```
  desktop/src/
    platformgrid.{h,cpp}        <- yeni: durumlu izgara
    platformcredentialdialog.{h,cpp}  <- yeni: pazaryerine ozel form
    mainwindow.cpp              <- izgarayi uc sayfada kullanir
```

Form alanlarını sunucudan okuyor; masaüstüne gömülmüyor. Yeni bir pazaryeri
eklendiğinde masaüstü değişmiyor.

**Neden diğerini seçmedik.** Alan listesini masaüstüne gömmek düşünüldü.
Reddedildi: alan listesi iki yerde tutulur ve biri güncellenmeyi unutur.

## Risks / Trade-offs

**Canlı pazaryerine istek atılıyor.** Doğrulama çağrılarının hepsi okuma, ama
gerçek hesaba gidiyor. Yanlış yazılmış bir adapter pazaryerinin istek sınırını
tüketebilir. Hız sınırı bu yüzden baştan kuruluyor.

**Hepsiburada'nın bekleme süresi.** Yetkilendirme devreye girene kadar doğrulama
başarısız dönüyor ve bunu yetki hatasından ayırt etmenin kesin bir yolu yok —
pazaryeri aynı kodu dönüyor. Mesajda "olabilir" diyoruz; kesin bilgi veremiyoruz.

**N11'in ayrı doğrulama ucu yok.** Sevkiyat paketi listesini tek kayıtla
sorarak doğruluyoruz. Bu uç sipariş verisi döndürüyor; doğrulama için
kullanmak dolaylı. Pazaryeri daha ucuz bir uç eklerse değiştirilir.

**Jeton önbelleği yok.** Pazarama her doğrulamada yeni jeton alıyor. Doğrulama
seyrek olduğu için sorun değil; sipariş çekmeye geldiğinde önbellek gerekecek
ve o zaman eklenecek.

**Beş yeni adapter beş ayrı bakım yükü.** Pazaryeri API'si değiştiğinde o
adapter kırılıyor. Karşılığında her pazaryerinin kendi tuhaflığı kendi
dosyasında kalıyor ve diğerlerini etkilemiyor.

**Devre kesici kullanıcıyı şaşırtabilir.** Art arda başarısızlıktan sonra
devre açıldığında, kullanıcı doğru anahtarı girse bile bir süre
"ulaşılamadı" görüyor. Mesajda tekrar denemesi gerektiği söyleniyor.

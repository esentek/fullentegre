# Proposal

## Why

Masaüstünde API bağlantıları ekranı duruyor ve pazaryeri kartlarında "Bağlan"
düğmesi var, ama düğme hiçbir şey açmıyor. Arka uçta bağlantı kaydetme uçları
çalışıyor; eksik olan iki şey var: kullanıcının anahtarı girebileceği bir form,
ve girilen anahtarın doğru olup olmadığını söyleyen bir doğrulama.

Bu iki eksik, sonraki her işin önünde duruyor. Sipariş çekme, ilan açma ve kargo
etiketi — hepsi "bu satıcının bu pazaryerindeki anahtarı" ile çalışacak. Anahtar
girilemiyorsa hiçbiri başlayamaz.

İkinci sebep: bugün "bağlantı testi" ucu sahte. Yalnız kaydedilen verinin
şifresinin çözülebildiğine bakıyor, pazaryerine hiç gitmiyor. Yani yanlış bir
anahtar "test edildi, çalışıyor" görünebiliyor. Bu, kullanıcıyı yanıltan bir
davranış.

Üçüncü sebep: dokümanlar okununca koddaki alan listesinin bir pazaryerinde
yanlış olduğu çıktı. Kargonomi tek bir Bearer token istiyor; kodda iki alan
(`api_key`, `api_secret`) tanımlı. Form yazılırken bu da düzeltilmek zorunda.

Bu değişiklik aynı zamanda uygulamanın **ilk kez dışarıya istek attığı** yer.
`pkg/` altında dış dünyaya konuşan hiçbir şey yok; dayanıklılık altyapısı
([ADR-0021](../../../docs/02-architecture/adr/tr/0021-dayaniklilik.md)) burada
kuruluyor ve sonraki bütün entegrasyonlar onu kullanacak.

## What Changes

**Masaüstü — üç ekranda ortak bileşen.** Şirket Bilgileri → API Bağlantıları,
Müşteri Ekle ve Müşteri Detayı sayfaları aynı pazaryeri kart ızgarasını
kullanıyor. Izgara durum bilgisi kazanıyor: hangi pazaryerine bağlantı var, var
olanın durumu ne.

Kart üç durumdan birini gösteriyor:

```
  baglanti yok    ->  "API bilgilerini gir"
  dogrulandi      ->  yesil [Bagli]        + "API bilgilerini guncelle"
  dogrulanamadi   ->  kirmizi [Bagli degil] + "API bilgilerini guncelle"
```

**Pazaryerine özel form.** Düğmeye basınca o pazaryerinin istediği alanlarla bir
form açılıyor. Alanlar sunucudan geliyor, masaüstüne gömülmüyor. Formun içinde
anahtarın satıcı panelinde nereden alınacağını anlatan yönlendirme var. Gizli
alanlar yıldızla gösteriliyor ve göz düğmesiyle açılabiliyor.

Form iki düğme taşıyor: kaydet-ve-bağlan (yeni kayıtta) ya da
güncelle-ve-bağlan + bağlantıyı-kes (var olan kayıtta).

**Gerçek doğrulama.** Kaydet-ve-bağlan önce anahtarları şifreli yazıyor, sonra o
pazaryerinin kendi ucuna bir istek atıyor. Başarılıysa durum "bağlı", değilse
"bağlı değil" ve kullanıcıya hangi bilginin yanlış olabileceği söyleniyor.
Doğrulama başarısız olsa bile kayıt silinmiyor — kullanıcı düzeltip yeniden
deneyebiliyor.

Pazaryeri başına doğrulama yöntemi dokümanlarından belirlendi:

| Pazaryeri | Kimlik bilgisi | Yöntem | Doğrulama |
|---|---|---|---|
| Trendyol | satıcı kimliği, anahtar, gizli anahtar, entegratör adı | Basic + zorunlu istemci kimliği başlığı | onaylı ürün listesi (tek kayıt) |
| Hepsiburada | mağaza kimliği, kullanıcı, servis anahtarı | Basic | ucuz liste sorgusu |
| N11 | uygulama anahtarı, uygulama gizli anahtarı | başlıkta kimlik | tek kayıtlık sevkiyat paketi sorgusu |
| Pazarama | istemci kimliği, istemci gizli anahtarı | jeton alma | jetonun dönmesi |
| Kargonomi | tek jeton | Bearer | bakiye sorgusu |

**Entegratör adı.** Trendyol, istemci kimliği başlığı olmayan isteği reddediyor.
Başlık "satıcı kimliği - entegratör adı" biçiminde. Firma kendi hesabına
bağlanırken entegratör yok, müşterisinin hesabına bağlanırken biz aracıyız. Bu
yüzden entegratör adı bağlantı başına tutulan bir alan oluyor; boş bırakılırsa
kendi entegrasyonu anlamına gelen sabit değer gönderiliyor.

**Bağlantıyı kesme.** Anahtarlar şifreli olarak kalıyor, durum "bağlı değil"e
çekiliyor. Kullanıcı tek adımda yeniden bağlanabiliyor. Kayıt silinmiyor.

**Dayanıklılık altyapısı.** Dış isteklerin ortak taşıma katmanı kuruluyor:
zaman aşımı, yeniden deneme, devre kesici ve hedef başına hız sınırı
([ADR-0021](../../../docs/02-architecture/adr/tr/0021-dayaniklilik.md)).
Pazaryeri yanıt vermediğinde kullanıcı belirsiz bir hata değil, "pazaryerine
ulaşılamadı" bilgisi görüyor.

### Dayandığı kararlar

- [ADR-0021](../../../docs/02-architecture/adr/tr/0021-dayaniklilik.md) — zaman
  aşımı, yeniden deneme, devre kesici, hız sınırı. İlk kez burada uygulanıyor.
- [ADR-0022](../../../docs/02-architecture/adr/tr/0022-kimlik-bilgisi.md) —
  anahtarlar şifreli saklanıyor, düz metin dışarı çıkmıyor.
- [ADR-0036](../../../docs/02-architecture/adr/tr/0036-guvenlik-tabani.md) —
  kayıt sahipliği: her bağlantı bir iş ortağına ait, sorgu sahibiyle birlikte
  çalışıyor.
- [ADR-0038](../../../docs/02-architecture/adr/tr/0038-yetkilendirme-modeli.md) —
  bağlantı uçları panel izni istiyor; harita değişmiyor.
- [ADR-0040](../../../docs/02-architecture/adr/tr/0040-use-case-yerlesimi.md) —
  doğrulama ve bağlantı kesme durum değiştirdiği için command, alan listesi
  query.
- [ADR-0012](../../../docs/02-architecture/adr/tr/0012-gateway.md) — doğrulama
  `account` modülünün kendi işi; sipariş çekme sonraki modülün.
- [ADR-0035](../../../docs/02-architecture/adr/tr/0035-api-sozlesmesi.md) — yeni
  uç sözleşmeye yazılıyor, uyum testi zorluyor.

### Değiştirdiği karar

Hiçbir ADR'nin kararı değişmiyor. Bir ADR'nin **açık bıraktığı** madde
kapanıyor: [ADR-0006](../../../docs/02-architecture/adr/tr/0006-port-yerlesimi.md)
"koda bırakılan" bölümünde dış servis istemcisinin arkasına port konulup
konulmayacağı kod yazılırken karara bağlanacak deniyor. Bu değişiklik o kararı
veriyor ve `design.md` içinde gerekçesini yazıyor.

## Capabilities

### New Capabilities

Yeni yetenek yok. Dayanıklılık altyapısı kullanıcıya görünen yeni bir davranış
getirmiyor; etkisi var olan yeteneğin hata davranışında görünüyor ve oraya
yazılıyor.

### Modified Capabilities

- `account/platform-connections`: bağlantı kurma artık gerçek doğrulama içeriyor;
  bağlantı kesme, entegratör adı, pazaryeri başına alan listesi ve dış servis
  hata davranışı ekleniyor.

Bu yeteneğin değişen ve eklenen gereksinim başlıkları:

- Pazaryerine özel kimlik bilgisi formu
- Anahtarın satıcı panelinde nerede olduğunun gösterilmesi
- Doğrulama başarısızken kaydın korunması
- Bağlantı durumunun kart üzerinde görünmesi
- Bağlantıyı kesme
- Trendyol için entegratör adı
- Pazaryerine ulaşılamadığında kullanıcıya dönen bilgi
- Yetkilendirmenin gecikmesinden doğan başarısızlığın ayırt edilmesi
- **(değişiyor)** Firma düzeyinde API bağlantısı ekleme — Kargonomi tek jetona
  düzeltiliyor, IdeaSoft ertelendiği için kartı devre dışı
- **(değişiyor)** Kimlik bilgisi şifreli saklama — çözülmüş hâli istemciye hiç
  gönderilmiyor, dokunulmayan alan korunuyor
- **(değişiyor)** Bağlantı doğrulama — artık pazaryerine gerçek istek atılıyor

## Impact

**Masaüstü (`fullentegre/desktop/`)** — pazaryeri kart ızgarası durum bilgisi
kazanıyor, pazaryerine özel form ekranı ekleniyor. Üç sayfa aynı bileşeni
kullandığı için değişiklik tek yerde.

**`account` modülü** — doğrulama ve bağlantı kesme use case'leri ekleniyor;
sahte test handler'ı gerçeğiyle değişiyor. Pazaryeri başına doğrulama adapter'ı
infrastructure katmanına giriyor. Kargonomi'nin alan listesi düzeltiliyor.
Bağlantı durumuna "bağlı değil" hâli ekleniyor; şema adımı gerekiyor.

**`pkg/` altında yeni ortak paket** — dış HTTP isteklerinin dayanıklı taşıma
katmanı. Üç yeni kütüphane bağımlılığı geliyor; üçü de izin listesinde
([ADR-0039](../../../docs/02-architecture/adr/tr/0039-kutuphane-guvenilirlik-olcutu.md)).

**API sözleşmesi** — doğrulama ve bağlantı kesme uçları `openapi.yaml`'a
yazılıyor; uyum testi zaten zorluyor.

**Kapsam dışı**

- IdeaSoft. Tarayıcı yönlendirmesi ve jeton yenileme gerektiren farklı bir
  yetkilendirme akışı; ayrı iş olarak yapılacak. Kartı devre dışı kalıyor.
- Amazon, İdefix, PttAVM. Bu servislerde API desteği henüz yok; kartları
  "yakında" olarak kalıyor.
- Test ortamı seçimi. Doğrulama çağrılarının tamamı zararsız okuma olduğu için
  canlıya karşı çalışıyor. Gerçekten gerektiğinde ayrı bir madde olarak eklenir.
- Sipariş, ilan ve kargo işlemleri. Bu değişiklik yalnız anahtarın girilmesini ve
  doğrulanmasını kapsıyor; pazaryerinden veri çekmek sonraki iş.
- Eski veritabanındaki anahtarların taşınması. Kullanıcı elle girecek.

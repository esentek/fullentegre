# Design

## Context

Sipariş paneli Yeni → Gönderime Hazır → Kargoda → Teslim akışını yürütüyor.
Bu değişiklik akışın iki ucunu kapatıyor: siparişin **kapanma** yolları
(iptal, iade) ve **taşıyıcı değiştirme**.

Dört pazaryerinin belgeleri okundu. Çıkan tablo, tasarımı belirleyen asıl
veridir ve aşağıda önce o duruyor.

---

## 1 · Pazaryerlerinin iptal ve iade yolları

### Okunan gerçek

| | İptal nereden | İade nereden |
|---|---|---|
| **Trendyol** | Paket statüsü `Cancelled`, `UnSupplied` | **Ayrı kaynak:** `GET /integration/order/sellers/{id}/claims` |
| **Hepsiburada** | `/orders` satırındaki `CancelledByCustomer` / `CancelledByMerchant` / `CancelledBySap` — **ayrı uç YOK** | Kalem statüsü `ClaimCreated` |
| **N11** | SOAP statüsü `Rejected`, REST `Cancelled` / `UnSupplied` | SOAP statüsü `Claimed` |
| **Pazarama** | Kod `6` (iptal), `13` (tedarik edilemedi), `14` (teslim edilemedi) | Kod `7`, `8`, `10` |

**Üç pazaryerinde iade normal çekme turunda bir statüdür.** Ek uç
gerekmiyor; eşleme zaten var.

**Trendyol tek istisna.** Orada iade paketin statüsü değil, kendi kimliği
ve kendi yaşam döngüsü olan ayrı bir kayıt:

```
  Created --> WaitingInAction --> Accepted
                   |         \--> Rejected
                   |          \-> WaitingFraudCheck
                   \------------> Unresolved
```

Paket `Returned` olduğunda iş çoktan bitmiştir. Müşteri iade butonuna
bastığı an paket hâlâ `Delivered`'dır ve yalnız `/claims` bunu söyler.

Belgenin iki ek kuralı tasarımı etkiliyor:

- **48 saat** aksiyon alınmayan iade otomatik kabul ediliyor (`autoAccepted`)
- `claimDate` **GMT**, satıcı paneliyle eşlemek için **GMT+3** gerekiyor

### Hepsiburada'nın iptal boşluğu

Belgesi açık:

> `/packages/.../cancelled` uç noktası **yoktur (404 döner)**. İptal bilgisi
> yalnız `/orders` listesinden gelir.

Ve `/orders` ucu yalnız `Open` ile `Unpacked` döndürüyor. Yani **paketlenmiş
sonra iptal edilen** bir sipariş hiçbir uçta görünmez — yalnız listelerden
kaybolur.

Bu, kayıp tespitini (bölüm 3) isteğe bağlı değil **zorunlu** yapıyor.

### Karar: iade talebi, paket statüsünden ayrı bir sinyaldir

İki seçenek vardı:

| | Bedeli |
|---|---|
| Paket `Returned` olunca İade'ye geç | Ek uç yok, ama iade günlerce görünmez |
| **İade talebi açılınca geç** | `/claims` turu gerekiyor |

İkincisi seçildi. Kullanıcının panele bakıp "bu sipariş hâlâ bende mi"
sorusuna cevap alması, talebin açıldığı an başlıyor — paketin fiziksel
dönüşünde değil.

### Port tasarımı

`ClaimFetcher` **opsiyonel** bir outbound port. `PackagePreparer` ve
`LineFiller` ile aynı kalıp: tabloda olmayan pazaryeri bu portu uygulamaz,
`module.go` kimin uyguladığını açıkça söyler, kod tipe bakmaz.

```
  application/port.go
  +--------------------------------------------------+
  |  ClaimFetcher  (opsiyonel)                        |
  |    FetchClaims(ctx, sellerID, creds, w) ->        |
  |        []ClaimReport                              |
  +--------------------------------------------------+
                        ^
                        |
                    Trendyol        (tek uygulayan)
```

`ClaimReport` yeni bir **sipariş doğurmaz**, var olan paketi günceller —
`PackageStatusReport` ile aynı mantık. Bu yüzden ikisi kardeş tiptir ve
depo tarafında aynı yoldan geçerler.

Hepsiburada, N11 ve Pazarama bu portu uygulamaz; onların iadesi `Fetch`
içinde statü eşlemesiyle gelir. **Üç adapter'a boş metot yazdırılmıyor** —
arayüz ayrımı ilkesi.

### Nerede çalışır

Kapalı sipariş turunda (60 saniye). Gerekçe: iade ve iptal yeni sipariş
kadar sık değişmiyor, ve Trendyol'un `/claims` ucu ayrı bir istek — açık
turu 10 saniyede bir yormanın karşılığı yok.

`SyncOrdersRequest.ClosedOnly` zaten var; `ClaimFetcher` yalnız o turda
çağrılır.

---

## 2 · Yerel durum kuralları

`LocalStatus` ve `CanTransitionTo` **değişmiyor**. Mevcut tablo zaten
doğru:

```
  Yeni ----+
           |
  Hazir ---+--> Kargoda --> Teslim --> Iade
           |        |          |
           +--------+----------+--> Iptal   (Teslim haric)
```

- `Teslim → İade` izinli — iade talebi için gereken tam bu.
- `Teslim → İptal` yasak — teslim edilmiş sipariş iptal edilmez.
- İptal ve İade'den çıkış yok.

Paketin **tek** `local_status` kolonu var ve `CHECK` kısıtlı. "Hem Yeni'de
hem İptal'de görünme" yapısal olarak imkânsız; bu değişiklikte korunuyor.

**Yeni domain kuralı yok.** Eksik olan sinyalin kendisiydi, kural değil.

---

## 3 · Kaybolan paketin tespiti

### Problem

Hepsiburada iptal edilen paketi hiçbir listede döndürmüyor. O paket bizde
son gördüğümüz durumda sonsuza kadar kalıyor — kullanıcının "bana olmayan
siparişi gösterme" dediği durum.

### Tasarım

Bir paket, **o turun hiçbir listesinde** görünmediyse kayıp adayıdır.
Hemen iptal edilmez; bir **bekleme süresi** tanınır.

```
   tur 1: paket listede yok   -> aday olarak isaretle, zaman yaz
   tur 2: paket yine yok      -> sure dolmadi, bekle
   tur 3: paket GERI GELDI    -> adayligi sil, normal isle
   ...
   sure doldu, hala yok       -> Iptal
```

Bekleme süresi niçin gerekli: Hepsiburada'da paket geçici olarak her iki
listeden birden kaybolabiliyor. Süre tanınmazsa gerçek sipariş yanlışlıkla
iptal edilir — bu, kaybolan siparişten daha kötü bir hata.

### Üç koruma

**1 · İkinci bir istek atılmaz.** Kayıp tespiti o turun **zaten çekilmiş**
listesini kullanır. Ayrı bir doğrulama çağrısı, pazaryerinin geçici
tutarsızlığını yakalayıp gerçek siparişi iptal ettiriyor.

**2 · Eksik tur kullanılmaz.** Tur hatayla bittiyse elindeki liste
eksiktir; o turda hiçbir paket aday işaretlenmez. Bu kritik: ağ hatası
yüzünden bütün siparişleri iptal etmek mümkün olmamalı.

**3 · Yalnız açık paketler.** Zaten kapalı olan paket aday olmaz.

### Nerede durur

Adaylığın ilk görülme anı **veritabanında**, paket satırında. Bellekte
tutulursa sunucu her yeniden başladığında bekleme süresi sıfırlanır ve
kayıp paket hiç kapanmaz.

### Kararı kim verir

"Süre doldu mu" bir **domain** kuralıdır; `Package` üzerinde bir metot
olarak durur ve zamanı dışarıdan alır (`now time.Time`). Depo yalnız
tarihi taşır, karar vermez.

---

## 4 · Taşıyıcı değiştirme

### Okunan gerçek

| | Listeleme ucu | Değiştirme ucu | Koşul |
|---|---|---|---|
| **Hepsiburada** | `GET /packages/merchantid/{m}/packagenumber/{p}/changablecargocompanies` | `PUT .../changecargocompany`, gövde `{"CargoCompanyShortName":"…"}` → **204** | `isCargoChangable` alanı |
| **Pazarama** | — | `PUT /order/update-packages` (satıcı adresi veya kargo firması) | paket `PACKED` (10) |
| **N11** | `GetShipmentCompanies` | **ayrı uç yok** — `shipmentCompany` toplama talebinin bir alanı | `Picking` |
| **Trendyol** | **belgede yok** | **belgede yok** | — |

Dört ayrı şekil. İki tanesi tasarımı doğrudan etkiliyor:

**N11'de bu ayrı bir işlem değil.** Kargo firması, toplama talebi
(`collectionRequest`) gövdesinin bir alanı ve yalnız üç lojistik firma
kısa kodu kabul ediliyor (`HLZ`, `CEVA`, `BL`). Paketteki **bütün sipariş
kalemleri** aynı istekte gönderilmek zorunda, eksik gönderim hata veriyor.
Bu, "taşıyıcıyı değiştir" ile aynı iş değil; N11 bu portu **uygulamaz**.

**Trendyol'un ucu belgemizde yok.** `genel/servis_limitleri.md` içinde
*"Paket Kargo Firması Değiştirme — 100 req/min"* satırı var, yani uç
mevcut; adresi ve gövdesi yazılı değil. Portaldan teyit edilene kadar
Trendyol tabloya girmez. Bugün `/undelivered` ucunda alan adı uydurmanın
bedeli görüldü; aynı hata tekrarlanmıyor.

Hepsiburada'nın bir ek kuralı var: *"Kargo değişikliğinde paket numarası ve
barkod değişmez — aynı barkod kullanılmalıdır."* Spec'teki "paket
numarasını ve kargo kodunu bozmaz" gereksinimi buradan geliyor.

### Port tasarımı

```
  application/port.go
  +--------------------------------------------------+
  |  CargoCarrierChanger  (opsiyonel)                 |
  |    Available(ctx, creds, o, p) -> []CargoCarrier  |
  |    Change(ctx, creds, o, p, carrier) -> error     |
  +--------------------------------------------------+
            ^                    ^
            |                    |
      Hepsiburada            Pazarama
```

İki metot tek arayüzde çünkü ikisi **aynı soruya** hizmet ediyor ve
ayrılırsa çağıran iki tabloya bakmak zorunda kalır. Listeleme olmadan
değiştirme anlamsız: hangi değerin kabul edileceğini yalnız pazaryeri
biliyor.

`Available` bir **sorgu**dur ama pazaryerine istek atar. Bu yüzden
`query/` tarafında dursa bile portu `OrderFetcher` değil kendi arayüzüdür —
liste sorgusu ona erişemez.

### Hangi durumda sunulur

Yetenek beyanına (`Capabilities`) iki alan eklenir:

```go
CarrierChangeSupported bool          // dugme hic cizilsin mi
CarrierChangeStatuses  []LocalStatus // hangi yerel durumlarda
```

Arayüz yalnız bunlara bakar; masaüstünde pazaryeri adı geçen koşul
yazılmaz. Mevcut kalıbın aynısı.

### Hata sınıflandırması

Kullanıcının göreceği üç ayrı sonuç var ve bunlar **farklı işler**
gerektiriyor:

| Pazaryeri cevabı | Kullanıcıya | Ne yapmalı |
|---|---|---|
| 2xx | "Taşıyıcı değiştirildi: <yeni>" | — |
| 409 / "uygun değil" | "Bu taşıyıcı <pazaryeri> tarafından kabul edilmedi." | Başka taşıyıcı seç |
| 429 / hız sınırı | "Çok sık denediniz. <süre> sonra tekrar deneyin." | Bekle |
| ağ hatası | "Pazaryerine ulaşılamadı." | Sonra dene |

İkinci ve üçüncünün ayrılması şart: birinde kullanıcı seçimini değiştirmeli,
diğerinde aynı seçimle beklemeli. Tek mesaj verilirse kullanıcı yanlış şeyi
yapar.

Sınıflandırma **adapter'ın işi** — HTTP kodunu yalnız o görür. Yukarı
`apperr` ile çıkar; `application/` katmanı HTTP bilmez.

### Toplu işlem

Mevcut toplu hazırlama kalıbının aynısı: tek paket handler'ı sarılır,
paket başına sonuç döner, biri patlarsa diğerleri devam eder.

Bir ek kural: seçimde **birden çok pazaryeri** varsa taşıyıcı listesi
ortak değildir. Arayüz her pazaryeri için ayrı seçim sunar; bir
pazaryerinin taşıyıcısı diğerinin paketine uygulanmaz.

---

## 5 · Katman yerleşimi

```
  api/server.go
      POST /packages/:id/carrier          tek paket
      POST /packages/carrier              toplu
      GET  /packages/:id/carriers         izin verilenler
            |
            v
  application/command/
      change_carrier_handler.go
      change_carriers_handler.go          toplu sarmalayici
  application/query/
      list_carriers_handler.go
            |
            v
  application/port.go
      CargoCarrierChanger                 opsiyonel
      ClaimFetcher                        opsiyonel
            ^
            |
  infrastructure/marketplace/
      hepsiburada.go   CargoCarrierChanger
      pazarama.go      CargoCarrierChanger
      trendyol.go      ClaimFetcher
```

Use case başına bir dosya (ADR-0040). Yeni korunan uç öneki açılmıyor —
hepsi mevcut `/packages` önekinin altında, `guards` tablosu değişmiyor
(ADR-0038).

Her sorgu satıcı kimliğiyle birlikte çalışır (ADR-0036); taşıyıcı
değiştirme de paketi satıcıyla birlikte arar.

---

## 6 · Açık sorular

**1 · Trendyol taşıyıcı değiştirme ucu.** Adres ve gövde portaldan teyit
edilmeli. Teyit gelene kadar Trendyol `CargoCarrierChanger` tablosunda yok;
diğer üç pazaryeri bundan etkilenmiyor.

**2 · İade talebi nerede saklanacak.** İki seçenek:

| | Artısı | Eksisi |
|---|---|---|
| Paket satırında alan | Göç basit, sorgu tek tablo | Bir pakete iki talep gelirse taşmaz |
| Ayrı tablo | Talep geçmişi durur | Göç ve sorgu daha karmaşık |

İlk sürüm için **paket satırında alan** öneriliyor: bu değişiklik iadeyi
*görünür* kılıyor, *yönetmiyor*. Onaylama ve ret kendi değişikliğine
kaldığında geçmiş gerekirse ayrı tabloya taşınır.

**3 · Kayıp paket bekleme süresi.** Sabit mi, pazaryerine göre mi? İlk
sürüm için tek sabit öneriliyor; pazaryerine göre ayrışması gerekirse
yetenek beyanına taşınır.

---

## 7 · Başlangıç ölçümü (2026-12-03)

İşe başlamadan önce panelde görünen iptal ve iade sayıları:

| Pazaryeri | İptal | İade |
|---|---|---|
| Trendyol | 2 | 1 |
| Hepsiburada | **0** | **0** |
| N11 | **0** | **0** |
| Pazarama | **0** | **0** |

Toplam 627 paketin yalnız 3'ü kapalı durumda.

Hepsiburada'nın sıfırı beklenen: iptal ucu yok, kapalı paketler yalnız
listelerden kaybolarak belli oluyor ve kayıp tespiti henüz yazılmadı.
N11 ve Pazarama'nın sıfırı ise o satıcılarda gerçekten iptal/iade
olmadığını da gösterebilir; bölüm 10'daki canlı doğrulamada pazaryeri
panelleriyle karşılaştırılacak.

Dört adapter'ın iptal/iade eşlemesi kodda **zaten doğru** (görev 1.2):

```
  Trendyol      Cancelled, UnSupplied, UnPacked  -> Iptal
                Returned                         -> Iade
  Hepsiburada   CancelledByMerchant/Customer/Sap -> Iptal
                ClaimCreated, Returned, UnDelivered -> Iade
  N11           Cancelled, Canceled, Rejected,
                UnSupplied, Unpacked             -> Iptal
                Claimed, Returned                -> Iade
  Pazarama      6, 13, 14                        -> Iptal
                7, 8, 10                         -> Iade
```

Yani eksik olan **eşleme değil, sinyalin kendisi**: Trendyol'un iade
talebi hiç çekilmiyor, Hepsiburada'nın kapalı paketi hiç görünmüyor.

---

## 8 · Düzeltme — iade penceresi açık siparişten bağımsız

Bölüm 1'de iade çekimi "kapalı sipariş turunda çalışır" diye yazılmıştı.
Uygulama sırasında bunun bir deliği olduğu görüldü.

Kapalı sipariş turu şu kuralla başlıyor:

```
  acik siparisimiz yoksa  ->  hic istek atma
```

Bu kural kapalı **sipariş listesi** için doğru: sorulacak bir şey yok. Ama
**iade talebi** için yanlış — iade talepleri teslim edilmiş siparişlere
ait. Satıcı işini bitirip açık siparişi sıfırlandığında iade hiç
sorulmuyor; müşteri dün teslim aldığı ürüne iade açsa panele düşmüyor.

Üstelik pencere de açık siparişten türüyordu: en eski açık siparişimiz
dünse, üç gün önceki iade talebi pencereye girmiyordu.

**Düzeltme:** iade talebinin kendi imleci ve kendi penceresi var.

| | Pencere | Açık sipariş şartı |
|---|---|---|
| Kapalı sipariş listesi | en eski açık sipariş | **var** |
| İade talebi | kendi imleci (`claims` işi) | **yok** |

İkisi aynı 60 saniyelik işte çalışmaya devam ediyor; yalnız iade tarafı
"açık siparişin var mı" sorusuna takılmıyor. İmleç mekanizması aynı
(`LoadCursor` / `SaveCursor`, iş adı `claims`) ve ADR-0023'ün 3. kuralına
uyuyor: ilerleme yalnız tamamlanan turda yazılıyor.

Bedeli: açık siparişi olmayan satıcıda da 60 saniyede bir istek. Trendyol'un
iade ucu 1000 istek/dakika sınırlı; sorun değil.

---

## 9 · Düzeltme — kayıp tespiti yalnız EKSİKSİZ listede

Bölüm 3'te kayıp tespiti bütün pazaryerleri için tasarlanmıştı. Canlıda
ilk turda yanlış bir aday çıktı ve varsayımın hatalı olduğu görüldü.

Tespit şu varsayıma dayanıyor:

```
  listede yoksa  ->  pazaryerinde de yok
```

Varsayım yalnız liste EKSİKSİZ ise doğru. Bizim çekme sorgularımızın
çoğu tarih penceresiyle çalışıyor:

| Pazaryeri | Sorgu | Yokluk ne demek |
|---|---|---|
| **Hepsiburada** | yalnız `limit` + `offset` | **pazaryerinde yok** |
| Trendyol | `lastModifiedStartDate` / `EndDate` | son pencerede değişmedi |
| N11 | statü turu + tarih | o statüde değil |
| Pazarama | `startDate` / `endDate` | son pencerede değişmedi |

Pencereli sorguda **üç gündür değişmemiş açık bir paket** pencereye
girmiyor ama pazaryerinde duruyor. Canlıda tam bu oldu: kullanıcının
kendi hazırladığı (`ready_to_ship`) bir Trendyol paketi kayıp adayı
işaretlendi ve bekleme süresi dolunca iptal edilecekti.

**Düzeltme:** tespit bir yetenek beyanına bağlandı.

```go
FullOpenListing bool   // cekme turu acik paketlerin TAMAMINI donduruyor mu
```

Bugün yalnız Hepsiburada `true`. Ve zaten iptali ayrı bir uçta sunmayan
tek pazaryeri o; diğer üçünde iptal normal turda statü olarak geliyor ve
kayıp tespitine hiç ihtiyaç yok.

Yani kapsam daralmadı — tespit tam da gerektiği yerde kaldı, gereksiz ve
tehlikeli olduğu yerlerden çıktı.

---

## 10 · Açık karar kapandı — Trendyol taşıyıcı değiştirme ucu

Bölüm 4'te bu uç "belgemizde yok" diye kapsam dışı bırakılmıştı. Resmi
belgeden ve eski sistemin üretimdeki kullanımından doğrulandı.

```
PUT https://apigw.trendyol.com/integration/order/sellers/{sellerId}
      /shipment-packages/{packageId}/cargo-providers

{ "cargoProvider": "SURATMP" }
```

Ayrıntı: `docs/04-api/.../trendyol/siparis_entegrasyonu/kargo_firmasi_degistirme.md`
(bu değişiklikle yazıldı; klasörde eksikti).

### Tasarımı etkileyen üç kural

**1 · Paket başına 5 dakikada bir.** Belge: *"This operation can only be
done once in 5 minutes for a package."* Üst üste denenirse `409 RTE003`.
Bu, kullanıcının gördüğü "biraz sonra deneyin" mesajının kaynağı ve
`CPE00x` hatalarından **ayrı** ele alınmalı: birinde başka firma seçmeli,
diğerinde beklemeli.

**2 · Pakete özel izin listesi YOK.** Hepsiburada
`/changablecargocompanies` ile "bu pakete hangi firmalar olur" diyor;
Trendyol demiyor. Elimizdeki tek kaynak sabit kod listesi, bir de ürün
tarafındaki genel arama ucu
(`/integration/product/lookup/cargo-providers`) — o da `TEXMP`'i çoğu
hesapta döndürmüyor.

Sonuç: `Available` iki pazaryerinde **farklı kesinlikte** çalışıyor.
Hepsiburada'da liste pazaryerinden, Trendyol'da adapter'ın sabit
listesinden geliyor ve seçimin kabul edilip edilmeyeceği ancak `Change`
denendiğinde belli oluyor. Arayüz bunu zaten karşılıyor: red mesajı
"bu firma kabul edilmedi" diyor.

**3 · TY Pays → TY Pays.** Paket hangi ödeme modelindeyse o modelin
firmalarına geçebiliyor. Belge model bilgisini çekme yanıtında
vermediği için önceden süzülemiyor; kabul edilmeyen seçim `CPE002` ya da
`CPE007` ile dönüyor ve kullanıcıya red mesajı gösteriliyor.

### Güncel port tablosu

| Pazaryeri | `CargoCarrierChanger` | İzin listesi kaynağı |
|---|---|---|
| Hepsiburada | **evet** | pazaryeri (`/changablecargocompanies`) |
| Trendyol | **evet** | adapter sabit listesi |
| Pazarama | **evet** | adapter sabit listesi (belgede uç yok) |
| N11 | hayır | — (toplama talebinin alanı, ayrı işlem değil) |

---

## 11 · Canlı kullanımdan gelen üç düzeltme

### 1 · Hepsiburada'nın İKİ ayrı servisi var

Canlıda paketlenmemiş bir Hepsiburada siparişinde kargo firması
değiştirilmek istendi ve *"paketin Hepsiburada paket numarası yok"*
hatası alındı. Hata doğruydu ama **eksik teşhisti**: Hepsiburada o
siparişte değişikliğe izin veriyor, yalnız başka bir uçla.

| Durum | Anahtar | Listeleme | Değiştirme |
|---|---|---|---|
| Paketlenecek (`Open`) | `orderLineId` | `/delivery/changeablecargocompanies/merchantid/{m}/orderlineid/{id}` | `PUT /lineitems/merchantid/{m}/orderlineid/{id}/cargocompany` |
| Paketlenmiş | `packageNumber` | `/packages/.../packagenumber/{p}/changablecargocompanies` | `PUT /packages/.../packagenumber/{p}/changecargocompany` |

Gövde ikisinde de aynı: `{"CargoCompanyShortName": "..."}` → 204.

Adapter artık pakette numara varsa paket ucunu, yoksa ilk kalemin
kimliğiyle kalem ucunu kullanıyor. İkisi de yoksa açık hata veriyor.

### 2 · Pazarama paket numarasını YENİLİYOR

Belge: *"tekrar istek atıldığında paket numarası güncellenir ve önceki
numara silinerek işlem sağlanmış olur."*

Bu, spec'teki "taşıyıcı değişikliği paket numarasını bozmaz"
gereksinimine **aykırı** — ama pazaryerinin kuralı, bizim seçimimiz
değil. Trendyol ve Hepsiburada'da numara sabit kalıyor; Pazarama tek
istisna.

Çözüm: yanıt yeni numarayı veriyor (`shipmentPackageDtos[].packageNumber`),
okunup pakete yazılıyor. Okunmazsa bizim kaydımız ölü bir numarayla
kalır ve sonraki hiçbir işlem eşleşmez.

Spec gereksinimi bu yüzden şöyle okunmalı: **kullanıcı kimliğini
kaybetmiyor** — numara pazaryerinde değişse bile bizim kaydımız onunla
birlikte güncelleniyor.

### 3 · N11'de uç gerçekten yok

Belgelerin tamamı tarandı: N11'de kargo firması değiştirme servisi yok.
`shipmentCompany` yalnız toplama talebi (`collectionRequest`) gövdesinin
bir alanı ve üç lojistik firma kısa kodu kabul ediyor (`HLZ`, `CEVA`,
`BL`). Port uygulanmıyor, düğme çizilmiyor.

---

## 12 · Kapanış ölçümü (2026-12-03, aynı gün akşam)

Bölüm 7'deki başlangıç ölçümünün karşılığı. Aynı veritabanı, iş bittikten
sonra:

| Pazaryeri | İptal önce → sonra | İade önce → sonra |
|---|---|---|
| Trendyol | 2 → 2 | 1 → 1 |
| Hepsiburada | 0 → 0 | **0 → 1** |
| N11 | 0 → 0 | 0 → 0 |
| Pazarama | 0 → 0 | 0 → 0 |

Toplam paket 627 → 631. Kapalı durumdaki paket 3 → 4.

**Değişen tek sayı Hepsiburada'nın İade'si ve değişmesi gereken de buydu.**
Bölüm 7 şunu yazıyordu: "eksik olan eşleme değil, sinyalin kendisi —
Hepsiburada'nın kapalı paketi hiç görünmüyor." `/undelivered` ucu eklenince
o paket göründü. Ham durumu `UnDelivered`.

Trendyol'un sayıları değişmedi çünkü zaten doğruydu: `Cancelled` ve
`Returned` filtresiz akış çağrısından geliyordu.

**N11 ve Pazarama'nın sıfırı bu ölçümde HİÇBİR ŞEY SÖYLEMİYOR.** Sebep:

| Pazaryeri | Sipariş | Paket |
|---|---|---|
| hepsiburada | 384 | 394 |
| trendyol | 236 | 237 |
| n11 | 0 | 0 |
| pazarama | 0 | 0 |

İki pazaryerinin hiç siparişi yok, dolayısıyla iptal/iade sayısının sıfır
olması "iptal yok" demiyor, "veri yok" diyor. N11 ve Pazarama'nın iptal/iade
eşlemesi yalnız sahte sunucu testleriyle doğrulanmış durumda; canlı
doğrulama o satıcılar bağlanınca yapılacak.

### Hiçbir paket iki sekmede değil (görev 10.3)

Yapısal güvence: `orders.packages.local_status` **tek** kolon ve
`ck_packages_local_status` kontrolü onu altı değerden birine kilitliyor;
liste sorgusu `WHERE p.local_status = $N` ile çalışıyor. Bir satırın iki
sekmeye düşmesi şemanın izin verdiği bir şey değil.

Canlı doğrulama: sekme sayaçlarının toplamı 631, tekil paket kimliği sayısı
631. Fark yok. İade'deki paketler Teslim'de görünmüyor.

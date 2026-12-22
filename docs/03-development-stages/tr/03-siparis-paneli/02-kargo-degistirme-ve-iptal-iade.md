# Kargo firması değiştirme, iptal ve iade

- **Tarih:** 2026-12-03
- **Ekran:** Sipariş paneli
- **OpenSpec change:** `07-iptal-iade-ve-kargo`

[01-siparis-paneli.md](01-siparis-paneli.md) paneli anlatıyor ve iptal, iade,
kargo firması değiştirmeyi kapsam dışı bırakıyordu. Bu dosya o üçünü anlatır.

Kapsam dışı kalmaya devam edenler: kargo etiketi yazdırma, paket bölme.

---

## 1 · Ne istendi

İki ayrı eksik vardı.

**Birincisi: iptal ve iade panelde görünmüyordu.** Paneldeki İptal ve İade
sekmeleri neredeyse boştu. Sebep iki ayrıydı:

- Trendyol'un iade talebi hiç çekilmiyordu. Müşteri iade başlatınca sipariş
  bizde Teslim sekmesinde kalıyordu.
- Hepsiburada'nın kapalı paketleri hiç görünmüyordu ve Hepsiburada'nın iptal
  ucu **yok**. İptal edilen paket yalnızca listelerden kaybolarak belli
  oluyor.

Bunun operasyonel bedeli şu: kullanıcı iade sürecine girmiş bir siparişi
teslim edilmiş sanıyor, ya da iptal edilmiş siparişi hazırlamaya çalışıyor.

**İkincisi: kargo firması değiştirilemiyordu.** Satıcı bir kargo firmasıyla
anlaşmasını bozduğunda ya da firma o bölgeye gitmediğinde, paketin firmasını
pazaryeri panelinden tek tek değiştirmek gerekiyordu.

İstenen kural: *teslim statüsünde olup da aynı zamanda iade statüsünde
görünen bir paket olmayacak.* Bir paket tek sekmede durur.

---

## 2 · Yerel durum kuralı

Panelin altı yerel durumundan ikisi bu işin konusu:

| Yerel durum | Panel sekmesi | Son durum mu |
|---|---|---|
| `cancelled` | İptal | evet |
| `returned` | İade | evet |

İkisi de **son durum.** Bir paket iptale ya da iadeye düştükten sonra geri
dönmüyor. Gerekçe: veritabanında `local_status` **tek** kolon ve
`ck_packages_local_status` kontrolü onu altı değerden birine kilitliyor. Liste
sorgusu `WHERE p.local_status = $N` ile çalışıyor. Yani bir satırın iki
sekmede birden görünmesi şemanın izin verdiği bir şey değil — istenen kural
koda değil **şemaya** gömülü.

Canlı doğrulama: 631 paket var, sekme sayaçlarının toplamı 631, tekil paket
kimliği sayısı 631.

---

## 3 · İade talebi ayrı bir sinyal

Burada bir tasarım kararı var ve anlaşılması gerekiyor.

İade **paketin statüsü değil.** Trendyol'da paket `Delivered` durumunda
kalmaya devam ederken müşteri iade talebi açabiliyor. Paket statüsünü
sorgulayan uç iade talebinden hiç haberdar değil; talep ayrı bir uçta yaşıyor
(`/claims`).

Bu yüzden port tarafında ayrı bir arayüz tanımlandı:

```
application.ClaimFetcher
    FetchClaims(ctx, sellerID, creds, SyncWindow) -> []PackageStatusReport
```

**Opsiyonel arayüz** — yani her adapter'ın uygulaması şart değil. Hangi
pazaryerinin iade talebi çektiği `module.go` içindeki tabloda yazılı, kodun
içine dağılmış tip kontrolleriyle değil:

```go
claimFetchers := map[domain.Marketplace]application.ClaimFetcher{
    domain.Trendyol: ty,
}
```

Tablo bugün tek satır. N11, Pazarama ve Hepsiburada'da iade bilgisi paketin
kendi statüsünden geliyor, ayrı uç gerekmiyor.

### İade talebinin kendi penceresi var

Çekme turu normalde "en eski açık siparişten bugüne" bakıyor. İade talebinde
bu yetmiyor: **iade talebi açık siparişten bağımsız.** Satıcının tek bir açık
siparişi olmasa bile üç hafta önce teslim edilmiş bir siparişe iade talebi
açılabilir.

İlk kurulumda açık sipariş yoksa iade penceresi hiç açılmıyordu ve talep
görünmüyordu. Düzeltildi: iade talebinin **kendi imleci** var.

| | Değer |
|---|---|
| İmleç adı | `claims` |
| İlk pencere (imleç hiç yazılmamışsa) | 30 gün |
| Çakışma payı | 5 dakika |
| Tur sıklığı | 60 saniye (kapalı sipariş turu, ADR-0023) |

Çakışma payı şu işe yarıyor: pencerenin başı her turda 5 dakika geriye
çekiliyor, böylece tam sınırda duran kayıt iki tur arasına düşüp kaybolmuyor.
Aynı kaydı iki kez işlemek zararsız ([ADR-0019](../../../02-architecture/adr/tr/0019-idempotency.md)).

### Hangi iade statüsü bizde İade

Trendyol'un talep statülerinin hepsi bizde İade'ye düşüyor:

```
Created, WaitingInAction, Accepted, Rejected,
WaitingFraudCheck, Unresolved, InAnalysis   ->  İade
```

İki karar açıklama istiyor:

- **`Created` de İade.** Müşteri iade butonuna bastığı an bu statü doğuyor ve
  sipariş artık satıcının elinde değil. Beklenirse panelde Teslim sekmesinde
  duran bir sipariş aslında iade sürecinde olur; kullanıcı yanlış bilgiyle
  çalışır.
- **`Rejected` de İade kalıyor, teslime geri dönmüyor.** Reddedilen talep
  Trendyol'da itiraza açık ve paket çoğu zaman satıcıya çoktan ulaşmış
  oluyor. Zaten yerel durum kuralında iade son durum.

Panelde iade satırının üstünde **cevap süresi** de gösteriliyor
(`claim_deadline` kolonu): talebe cevap verilmesi gereken son an.

---

## 4 · `UnDelivered` iki pazaryerinde başka şey anlatıyor

Bu, bu işte bulunan en sinsi tuzak ve not edilmesi gerekiyor.

| Pazaryeri | `UnDelivered` ne demek | Bizdeki durum |
|---|---|---|
| Trendyol | Teslim **denemesi** başarısız; paket hâlâ kargo ağında. İade ancak `Returned` ile tamamlanıyor | **Kargoda** |
| Hepsiburada | `/undelivered` **kapalı** bir uç; belge onu `/shipped` ve `/delivered` ile aynı grupta sayıyor. Paket müşteriye ulaşmadı, satıcıya dönüyor | **İade** |

Trendyol tarafı başlangıçta yanlış eşlenmişti: `UnDelivered` İade'ye
düşürülüyordu. Sonuç şu oldu — Trendyol panelinde Kargoda görünen bir paket
bizde İade'de kayboluyordu ve sayılar tutmuyordu (bizde 12, Trendyol'da 13).
Düzeltildikten sonra 13 = 13.

Trendyol'un belgesi ikisini açıkça ayırıyor:

```
UnDelivered   "siparis musteriye ulastirilamadigi zaman donen bilgi"
Returned      "...tedarikciye GERI DONDUGU bilgisidir. Bu statuden sonra
               herhangi bir statu degisikligi yapilamaz"
```

İki eşlemeyi "tutarlılık" adına birbirine benzetmek ikisinden birini bozar.
Bu yüzden karar adapter'a ait ve gerekçe iki dosyada da yorum olarak yazılı.

---

## 5 · Hepsiburada'nın iptal boşluğu ve kayıp paket tespiti

Hepsiburada'da `/packages/.../cancelled` **uç noktası yok**; çağrılırsa 404
dönüyor. İptal bilgisi yalnız `/orders` listesinden `CancelledByCustomer`,
`CancelledByMerchant`, `CancelledBySap` olarak geliyor. Ama paketlenmiş bir
sipariş iptal edilince o listede de görünmüyor — **sessizce kayboluyor.**

Çözüm: paketin listelerden kaybolmasını sinyal saymak.

```
  tur 1       paket listede       ->  missing_since = NULL
  tur 2       paket YOK           ->  missing_since = şimdi   (KayipAdayi)
  tur 3..N    paket YOK, 3 dk     ->  local_status = cancelled (KayipKesin)
  herhangi    paket geri geldi    ->  missing_since = NULL
```

Bekleme süresi `domain.KayipBeklemeSuresi = 3 dakika`. Niçin hemen iptal
edilmiyor: pazaryerleri paketi geçici olarak bütün listelerden birden
düşürebiliyor. Süre tanınmazsa gerçek sipariş yanlışlıkla iptal edilir — bu
kaybolan siparişten daha kötü bir hata, çünkü kullanıcı hazırladığı paketi
panelde bulamaz.

### Üç koruma

Bu mekanizma tehlikeli olduğu için üç korumayla çevrili:

1. **Bekleme süresi** — 3 dakika dolmadan hiçbir paket kapanmıyor.
2. **Yalnız açık paketler aday** — `LocalStatus.KayipSayilabilir()` yalnız
   açık durumlarda true. Kapanmış paketin listede görünmemesi normaldir.
3. **`FullOpenListing` yetenek beyanı** — tespit yalnız açık paketlerin
   **tamamını** döndüren pazaryerinde çalışıyor.

Üçüncüsü canlıda bir yanlış iptalin önüne geçti. Tespit şu varsayıma
dayanıyor: "listede yoksa pazaryerinde de yok." Bu varsayım yalnız çekme turu
tüm açık paketleri gezdiğinde doğru. Trendyol'un çekmesi **tarih
pencereli** — pencereye girmeyen bir paket listede olmadığı hâlde
pazaryerinde duruyor. Tespit açılınca kullanıcının elle hazırladığı bir
Trendyol paketi iptal adayı oldu. Bayrak eklendi:

| Pazaryeri | `FullOpenListing` |
|---|---|
| Hepsiburada | **true** |
| Trendyol | false |
| N11 | false |
| Pazarama | false |

Kararı domain veriyor (`domain.KayipAsamasi`), zamanı dışarıdan alıyor;
böylece domain saat okumuyor ve karar test edilebilir kalıyor.

---

## 6 · Kargo firması değiştirme

### Hangi pazaryerinde var

```go
carrierChangers := map[domain.Marketplace]application.CargoCarrierChanger{
    domain.Trendyol:    ty,
    domain.Hepsiburada: hb,
    domain.Pazarama:    pz,
}
```

**N11 tabloda yok.** Orada kargo firması ayrı bir işlem değil, toplama
talebinin bir alanı ve yalnız üç lojistik firma kısa kodu kabul ediliyor. Boş
metot yazdırmanın anlamı yok — tabloda olmayan pazaryerinde düğme hiç
çizilmiyor.

### Düğmenin görünüp görünmemesine sunucu karar veriyor

Masaüstünde pazaryeri adı geçen hiçbir koşul yok. Her adapter kendi kuralını
yetenek beyanına çeviriyor:

| Alan | Ne söylüyor |
|---|---|
| `CarrierChangeSupported` | Bu pazaryerinde mümkün mü. Değilse düğme çizilmiyor |
| `CarrierChangeStatuses` | Hangi **yerel** durumlarda değiştirilebilir |
| `CarrierChangeCooldown` | İki değişiklik arasında geçmesi gereken süre |

Üç pazaryerinde de izin verilen durumlar aynı: `new` (Yeni) ve
`ready_to_ship` (Gönderime Hazır). Kargoya verilmiş paketin firması
değiştirilemiyor.

Niçin **yerel** durum: arayüzde "eğer Hepsiburada ise" diye bir satır
yazılmıyor. Beyan listesi geldiği gibi uygulanıyor.

### Taşıyıcı seçme kutusu

Kullanıcı bir pakette "Kargo firmasını değiştir"e bastığında açılan kutu şunu
gösteriyor:

- Üstte paketin **şu anki** firması
- Altında pazaryerinin izin verdiği firmalar, radyo düğmesi listesi olarak
- Şu anki firma listede `(mevcut)` yazısıyla ve **seçilemez** olarak

Mevcut firmanın kilitli olması boşuna soğuma süresi harcanmasını önlüyor:
aynı firmayı yeniden seçmek Trendyol'da 5 dakikayı yakıyor ve hiçbir şey
değişmiyor.

Liste **pazaryerinden** geliyor, elle yazılmıyor. Pazaryeri hiç firma
döndürmezse kutu bunu söylüyor ve istek atılmıyor.

Toplu işlemlerde seçimde birden çok pazaryeri varsa her biri için **ayrı**
firma seçimi sunuluyor: bir pazaryerinin kodu diğerinin paketine
gönderilirse reddedilir.

### Trendyol

| | |
|---|---|
| Firma listesi ucu | yok — liste **sabit**, pazaryerine istek atılmıyor |
| Değiştirme ucu | `PUT /integration/order/sellers/{supplierId}/shipment-packages/{packageId}/cargo-providers` |
| Gövde | `{"cargoProvider": "<kod>"}` |
| Soğuma süresi | **5 dakika** |
| Paket numarası | sabit kalıyor |

Trendyol pakete özel firma listesi sunmuyor, bu yüzden liste kodda sabit:

```
TEXMP          Trendyol Express      PTTMP           PTT Kargo
YKMP           Yurtiçi Kargo         CEVAMP          Ceva Lojistik
ARASMP         Aras Kargo            UPSMP           UPS
SURATMP        Sürat Kargo           KOLAYGELSINMP   Kolay Gelsin
HOROZMP        Horoz Lojistik        DHLECOMMP       DHL eCommerce
```

**Beş dakika kuralı belgede aynen yazılı:** *"This operation can only be done
once in 5 minutes for a package."* Kullanıcıya gösterilen mesaj bu süreyi
söylüyor; "biraz sonra deneyin" diye sabit metin yazmak yanlış süre
göstermek olurdu.

Bir ayrıntı daha: **Trendyol soğuma süresini 429 ile değil, 409 + `RTE003`
ile bildiriyor.** Durum koduna bakmak yetmiyor, çünkü diğer 409'lar "bu firma
kabul edilmedi" demek ve kullanıcının yapması gereken şey farklı. Bu yüzden
yanıt gövdesinde `RTE003` aranıyor.

Bu uç proje içindeki Trendyol belgelerinde yoktu; araştırıldı, resmi
dokümantasyondan doğrulandı ve eksik belge yazıldı:
[kargo_firmasi_degistirme.md](../../../04-api/api_dokumantasyonlari/trendyol/siparis_entegrasyonu/kargo_firmasi_degistirme.md).

### Hepsiburada — İKİ ayrı servis var

Burada canlı kullanım bir eksik buldu. Hepsiburada'da paket **ancak
paketleme yapıldıktan sonra var oluyor.** Paketlenmemiş siparişin paket
numarası yok — ama kargo firması yine de değiştirilebiliyor, bu kez **kalem
kimliğiyle.**

İlk yazımda yalnız paket numaralı uç vardı ve "paketlenecek" durumundaki
sipariş için "paket numarası yok" hatası veriliyordu. Hepsiburada'nın iki
ayrı servisi olduğu anlaşıldı:

| Paketin durumu | Firma listesi ucu | Değiştirme ucu |
|---|---|---|
| Paketlenmiş (paket numarası var) | `/packages/merchantid/{m}/packagenumber/{p}/changablecargocompanies` | `/packages/merchantid/{m}/packagenumber/{p}/changecargocompany` |
| Paketlenmemiş (yalnız kalem kimliği var) | `/delivery/changeablecargocompanies/merchantid/{m}/orderlineid/{id}` | `/lineitems/merchantid/{m}/orderlineid/{id}/cargocompany` |

Gövde iki uçta da aynı: `{"CargoCompanyShortName": "..."}` → `204`.

Uç seçimi `hbKargoAnahtari()` ile yapılıyor: paket numarası varsa onu, yoksa
ilk kalem kimliğini kullanıyor. İkisi de boşsa işlem yapılamıyor.

**İkinci düzeltme:** paketlenmemiş siparişte kutu "şu anki kargo firması
henüz atanmamış" diyordu. Yanlıştı — Hepsiburada paketlenmeden önce de
siparişe firma atıyor. Kargo **kodu** yok ama **firma adı** var ve
`items.cargoCompanyModel.name` / `.shortName` alanlarında duruyor. Okunmaya
başlandı; canlıda Hepsiburada'nın Yeni durumundaki 4 paketin 4'ünde,
Paketlenmiş durumundaki 2 paketin 2'sinde firma adı doldu.

Hepsiburada soğuma süresi bildirmiyor.

### Pazarama — paket numarasını YENİLİYOR

| | |
|---|---|
| Firma listesi ucu | `GET /sellerRegister/getSellerDelivery` |
| Değiştirme ucu | `PUT /order/update-packages` |
| Paket tanımı | **kalem kimlikleriyle**, paket numarasıyla değil |
| Soğuma süresi | bildirilmiyor |

Pazarama'nın tek istisnası şu: **istek atıldığında paket numarası
değişiyor.** Belge aynen diyor: *"tekrar istek atıldığında paket numarası
güncellenir ve önceki numara silinerek işlem sağlanmış olur."* Trendyol ve
Hepsiburada'da numara sabit kalıyor, Pazarama tek istisna.

Yanıt yeni numarayı veriyor (`shipmentPackageDtos[].packageNumber`). Okunup
bizim kaydımıza yazılmazsa paket ölü bir numarayla kalır ve sonraki işlemler
eşleşmez.

### Hata kodları — üçü ayrı, çünkü kullanıcı farklı şey yapmalı

```
cargo.carrier_rejected          ->  başka firma seç
cargo.change_too_soon           ->  aynı seçimle BEKLE
cargo.marketplace_unreachable   ->  sonra dene
```

Tek mesaj verilse kullanıcı yanlış şeyi yapar: beklemesi gerekirken firma
değiştirir, ya da firma değiştirmesi gerekirken bekler.

Sınıflandırma nasıl yapılıyor:

| Pazaryeri yanıtı | Hata kodu | Kullanıcıya ne yazıyor |
|---|---|---|
| `429`, ya da `409` + `RTE003` | `cargo.change_too_soon` | "Aynı paketin kargo firması 5 dakikada bir değiştirilebiliyor" |
| `409` ya da `400` | `cargo.carrier_rejected` | "Bu kargo firması Trendyol tarafından kabul edilmedi. Listeden başka bir firma seçebilirsiniz" |
| HTTP durumu okunamadı (ağ, zaman aşımı, devre kesici) | `cargo.marketplace_unreachable` | "Trendyol'a ulaşılamadı. Lütfen biraz sonra tekrar deneyin" |
| Diğer durum kodları | `cargo.marketplace_unreachable` | "Trendyol isteği kabul etmedi (503). Lütfen biraz sonra tekrar deneyin" |

Masaüstü üç kodu üç ayrı renkle ve üç ayrı yönlendirmeyle gösteriyor.
Bekleme süresi mesajı **beyandan** geliyor; sabit metin değil, pazaryeri
kaç dakika diyorsa o yazılıyor.

Toplu işlemde sonuç paket başına gösteriliyor: bir paket reddedilip diğeri
geçtiyse hangisinin ne olduğu ayrı ayrı yazılı.

---

## 7 · Canlı ölçüm

İşe başlamadan önce ve bittikten sonra paneldeki sayılar:

| Pazaryeri | İptal önce → sonra | İade önce → sonra |
|---|---|---|
| Trendyol | 2 → 2 | 1 → 1 |
| Hepsiburada | 0 → 0 | **0 → 1** |
| N11 | 0 → 0 | 0 → 0 |
| Pazarama | 0 → 0 | 0 → 0 |

Değişen tek sayı Hepsiburada'nın İade'si ve değişmesi gereken de buydu:
`/undelivered` ucu eklenince kapalı paket göründü. Trendyol'un sayıları
değişmedi çünkü zaten doğruydu.

N11 ve Pazarama'nın sıfırı **hiçbir şey söylemiyor:** o iki pazaryerinin bu
kurulumda hiç siparişi yok (Hepsiburada 384, Trendyol 236, N11 0, Pazarama
0). Eşlemeleri yalnız sahte sunucu testleriyle doğrulanmış durumda; canlı
doğrulama o satıcılar bağlanınca yapılacak.

Kargo firması değiştirme Trendyol ve Hepsiburada'da canlıda denendi,
pazaryeri panelinde de değişti. Üst üste denemede hız sınırı mesajı çıktı.

---

## 8 · Katman yerleşimi

Yeni hiçbir mekanizma icat edilmedi; var olan kalıplar kullanıldı.

| Katman | Ne eklendi |
|---|---|
| `domain/` | `missing_package.go` — kayıp paketin iptal sayılma kuralı |
| `application/port.go` | `ClaimFetcher`, `CargoCarrierChanger`, `CargoCarrier`, `PackageStatusReport` outbound port'ları; `Capabilities`'e üç kargo alanı |
| `application/command/` | `change_carrier_handler.go`; `sync_orders_handler.go` içine iade penceresi ve kayıp tespiti |
| `infrastructure/marketplace/` | `kargo_degistirme.go` (ortak hata sınıflandırması) + dört adapter'a kendi uçları |
| `infrastructure/postgres/` | `ApplyStatusReports`, `MarkMissing` |
| `migrations/` | `004_add_claim_deadline`, `005_add_missing_since` |
| `desktop/` | taşıyıcı seçme kutusu, üç yollu hata gösterimi, iade cevap süresi satırı |

İki kural korundu:

- **Adapter'lar birbirini import etmiyor.** Ortak olan yalnız hata
  sınıflandırması ve o da pazaryerinden bağımsız.
- **Opsiyonel yetenekler tip kontrolüyle değil, `module.go` tablosuyla
  bildiriliyor.** `carrierChangers` ve `claimFetchers` tabloları tek
  okunacak yer.

---

## 9 · Context ve kod

| | |
|---|---|
| Context | `Order Management` |
| Aggregate | `Order`, `Package`, `OrderLine` |
| Şema ve tablo | `orders.orders`, `orders.packages`, `orders.order_lines`, `orders.sync_cursors` |
| Yeni kolon | `packages.claim_deadline`, `packages.missing_since` |
| Mekanizma | opsiyonel outbound port · yetenek beyanı · ayrı senkron imleci · devre kesici · hız sınırı |

---

## 10 · Uygulanan kararlar

- [ADR-0005](../../../02-architecture/adr/tr/0005-katmanlar.md) katmanlar ve
  bağımlılık yönü
- [ADR-0006](../../../02-architecture/adr/tr/0006-port-yerlesimi.md) port ve
  adapter yerleşimi; her adapter kendi kuralını kendi dosyasında taşır
- [ADR-0019](../../../02-architecture/adr/tr/0019-idempotency.md) çakışma payının
  ve yeniden çekmenin zararsızlığı
- [ADR-0023](../../../02-architecture/adr/tr/0023-senkronizasyon.md) iade/iptal
  talebi 60 saniyelik kapalı sipariş turunda
- [ADR-0036](../../../02-architecture/adr/tr/0036-guvenlik-tabani.md) kayıt
  sahipliği — taşıyıcı değiştirme sorgusu satıcı kimliğiyle çalışır
- [ADR-0040](../../../02-architecture/adr/tr/0040-use-case-yerlesimi.md) use case
  yerleşimi — taşıyıcı değiştirme yazdığı için `command/`

# Sipariş paneli — karar kaydı

Bu dosya `proposal.md`, `design.md`, `specs/` ve `tasks.md` yazılmadan önce
tutulmuştur. Amacı tek: **uygularken hiçbir maddenin unutulmaması.**

Geliştirici bu kaydı açıkça istedi, sebebini de söyledi: bir görev bittiğinde
diğerlerinin unutulması ve işin yarım kalması. Uygulama sırasında bu dosya
`tasks.md` ile birlikte her turda yeniden okunur.

Konuşma ses yazımından geldiği için düz Türkçeye çevrildi; hiçbir karar
atılmadı. Tartışma sırası değil, konu sırası izleniyor. Gerçek firma ve müşteri
adları yazılmadı — bu klasör yayınlanıyor.

---

## 1 · İlke — bu projeyi ayıran karar

> Satıcı hem pazaryerinin kendi panelini hem bizim panelimizi sonuna kadar
> kullanabilir. İkisi birbirini bloke etmez, kırmaz, kilitlemez.

Diğer entegratörler "statüyü bizim panelden değiştir, pazaryeri panelinden
dokunma" diyor; bizde böyle bir kısıt yok. **Lokal statüler bu ilkenin
sonucudur:** kendi defterimizi tutuyoruz çünkü pazaryerinin defterini kontrol
etmeye kalkmıyoruz.

Bu bir arayüz tercihi değil, bir domain kararıdır. **Yeni bir ADR gerekmiyor**
— ilke `docs/01-domain-design/00-domain-vision/00-domain-vision.md` §9'da zaten
kayıtlı ve bağlayıcı:

> Madde 1: *"FullEntegre pazaryeri panelini kilitlemez. Panelden yapılan işlem
> sistemi, sistemden yapılan işlem paneli bozmaz."*
>
> Madde 5: *"Yerel (FullEntegre) ürün ve sipariş statüsü ile pazaryeri ürün ve
> sipariş statüsü yan yana yaşar. Biri diğerine çevrilmez; ikisi birlikte
> görünür."*

Sipariş panelinin lokal statüleri bu iki maddenin doğrudan uygulanmasıdır.

---

## 2 · Ekranın yapısı

Mevcut panelin iskeleti alınacak, giydirme FullEntegre'nin tasarım diline göre
yeniden yapılacak — daha modern, daha iyi kullanıcı deneyimi.

```
  +--------------------------------------------------------------+
  | SATICILAR | <satici 1> | <satici 2> |      Gonderilmeyi       |
  |                                               Bekleyen: N     |
  +--------------------------------------------------------------+
  | [Filtrele] | Yeni  GonderimeHazir  Kargoda                    |
  |              Teslim  Iptal  Iade                   [Yenile]   |
  +-----------+--------------------------------------------------+
  | PAZARYER. | [Toplu Islemler v]   N siparis   * Canli [Sirala] |
  | Tumu      +--------------------------------------------------+
  | Trendyol  | [x] MUSTERI | URUN ADI | KARGO | SIPARIS | PAZARY.|
  | Hepsibur. |     ISMI    | / FIYATI | FIRMA | BILGILER| DURUMU |
  | Pazarama  |             |          |       |         | ISLEML.|
  | N11       |                                                   |
  |           |                                                   |
  | Panel     |                                                   |
  | Bilgi     |                                                   |
  | Tablosu   |                                                   |
  +-----------+--------------------------------------------------+
```

### Satıcı sekmeleri (üstte)

- **Dinamik.** Sabit menü değil.
- İlk sıra her zaman **firmanın kendisi**: Firma Bilgileri'ndeki
  `channel_seller_name` (Pazaryeri / Web Sitesi Satıcı İsmi) alanı.
- Sonrakiler: kanal satıcı adı girilmiş **ve** en az bir pazaryerine bağlanmış
  cari müşteriler.
- Bir müşteri herhangi bir pazaryerine bağlandığı anda burada belirir.

### Pazaryeri kenar çubuğu (solda)

- **Dinamik.** API bağlantısı girilmiş pazaryerlerinden gelir.
- Yeni bir pazaryerinin API'si eklenirse o da burada görünür.
- Seçili satıcının o pazaryerindeki paket sayısı yanında yazar.
- En altta **Panel Bilgi Tablosu** bağlantısı.

### "Gönderilmeyi Bekleyen"

Sağ üst köşedeki sayaç. **Tüm satıcıların**, bizim lokal **Yeni + Gönderime
Hazır** statüsündeki paketlerinin toplamı. Satıcı/pazaryeri seçiminden
bağımsızdır.

Sekmelerdeki ve kenar çubuğundaki sayılar ise seçime bağlıdır.

---

## 3 · Lokal statüler

```
  Yeni · Gonderime Hazir · Kargoda · Teslim · Iptal · Iade
```

Bunlar **bizim** statülerimizdir, pazaryerinin değil.

### Pazaryerinden gelen siparişin hangi sekmeye düşeceği

Her pazaryerinin ilk iki statüsü (henüz kargoya verilmemiş olanlar) bizim
**Yeni** sekmemize düşer:

| Pazaryeri | Bizim Yeni'ye düşen statüler |
|---|---|
| Trendyol | `Created` (Yeni) + `Picking` (İşleme Alınmıştır) |
| Hepsiburada | `Open` (Paketlenecek) + `Packaged` (Gönderime Hazır) |
| N11 | Yeni + Onaylandı |
| Pazarama | `3` Siparişiniz Alındı + `12` Siparişiniz Hazırlanıyor |

Trendyol'da `Invoiced` de kargodan önceki bir statüdür; o da Yeni'ye düşer.

Gerisi doğrudan eşlenir:

```
  kargoda, teslimat noktasi  -->  Kargoda
  teslim edildi              -->  Teslim
  iptal                      -->  Iptal
  iade                       -->  Iade
```

İlk senkronda pazaryerinde zaten kargoya verilmiş bir sipariş **doğrudan
Kargoda'ya** düşer; Yeni'den geçmez.

### Gönderime Hazır nasıl oluşur

**Yalnız elle.** Pazaryerinden gelen hiçbir sipariş doğrudan Gönderime Hazır'a
düşmez. Kullanıcı `Yeni` sekmesindeki bir satırda **Paketi Hazırla**'ya
bastığında oraya geçer.

Sebebi: bazı pazaryerleri siparişi kendiliğinden paketliyor. Pazaryeri
"paketlendi" dese bile ürün hâlâ rafta olabilir. Lokal statü **bizim depomuzun
gerçeğini** söyler; pazaryeri statüsü **pazaryerinin ne sandığını** söyler.

Bu, event storming'deki **Hot spot 1**'in ("hazırlanan ile hazırlanmayan
karışıyor") çözümüdür.

---

## 4 · Panel Bilgi Tablosu

Pazaryerlerinin sipariş panelindeki farklı davranışları. Hem bir ekran olarak
gösterilecek, hem de **her pazaryeri adapter'ının beyan ettiği yetenek** olarak
koda girecek. Masaüstüne gömülü `if` yazılmaz; düğmeler bu beyana göre
görünür/gizlenir.

| Özellik | Trendyol | Hepsiburada | Pazarama | N11 |
|---|---|---|---|---|
| Sistemdeki **Hazırla** butonu pazaryerindeki statüyü Gönderime Hazır'a çeker | — | ✓ | ✓ | ✓ |
| Sistemdeki **Paketi Boz** butonu pazaryerindeki statüyü Yeni'ye çeker | — | ✓ | — | — |
| Pazaryerinde "Yeni / Alındı" aşamasında barkod veya gönderi kodu gelir | ✓ | — | ✓ | ✓ |
| Kargo takip numarası kargoya verilince oluşur | ✓ | ✓ | ✓ | ✓ |
| Paket bölme (aynı sipariş, ayrı satırlar) | ✓ | ✓ | ✓ | ✓ |

Notlar:
- Pazarama ve N11'de **paket bozma özelliği yok**; düğme hiç görünmemeli.
- Tablo **canlı tutulacak.** Yeni pazaryerleri eklendiğinde API dokümantasyonu
  okunup satır doldurulur.

### POST'un iki ayrı sebebi

| Pazaryeri | Hazırla POST atar mı | Niçin |
|---|---|---|
| Trendyol | Hayır | Kargo kodu zaten var, onay da gerekmiyor |
| Hepsiburada | Evet | **Kargo kodunu almak için.** Kod olmadan etiket basılamaz |
| N11 | Evet | **Pazaryerinin iş akışı için.** Kod var ama "onaylandı" olmadan çıkış yapılamıyor |
| Pazarama | Evet | Aynı sebep; `12`'ye alınmadan kargo kartı açılamıyor |

### Geliştiricinin koyduğu kesin kural

> Kargo kodu Pazarama ve N11 için "yeni"de gelse bile, biz **Hazırla POST'unu
> yapmadan onu çıkarmamalıyız** — hata alabiliriz.

Yani tablodaki üçüncü satır **bilgi amaçlıdır**; etiket basma izni ona değil
lokal statüye bağlıdır:

```
  Etiket basilabilir  <==>  lokal statu = Gonderime Hazir
```

İstisnasız, bütün pazaryerleri için.

---

## 5 · Bağlılık kuralı

Tek bir beyan iki şeyi birden sürer: düğmenin davranışını **ve** senkronun
bağlılığını.

```
  "Hazirla POST atar mi?"  sorusunun cevabi
   ayni zamanda
  "Lokal statu pazaryerine BAGLI mi?"  sorusunun cevabidir.

  HAYIR (Trendyol)
      Lokal statu BAGIMSIZ.
      Pazaryeri Yeni ya da Isleme Alindi olabilir;
      bizim Gonderime Hazir'imiz etkilenmez.

  EVET (Hepsiburada, N11, Pazarama)
      Lokal statu BAGLI.
      Oraya POST atarak geldik; pazaryeri geri alirsa
      bizim statumuz de geri doner  -->  Yeni.
```

Gerekçe: Hepsiburada'yı POST yapmadan gönderime hazıra alamıyoruz. O hâlde
birisi kendi panelinden paketi bozduğunda bizim sistemimizde hâlâ gönderime
hazırda durması mantığa aykırı olur.

**Kabul edilen bedel:** fiziksel olarak hazırlanmış bir paket listeden Yeni'ye
düşebilir. Kargocu gelir, paketi okutamaz. **Bunu ayırt etmeye
çalışmayacağız** — açık karar: bu işe hiç girişilmeyecek.

### Onay kutuları

POST atılmadan önce kullanıcıya sorulur.

**Paketi Hazırla**
> Bazı Hepsiburada siparişlerinin kargo kodu oluşmamış, bu siparişler panelde
> gönderime hazır statüsüne çekilecek. Onaylıyor musunuz?
> `[Vazgeç]  [Onayla ve Hazırla]`

**Paketi Boz**
> Gönderime Hazır olan bir siparişi bozduğunuzda kargo kodu kaybolacaktır,
> onaylıyor musunuz?
> `[Hayır]  [Evet]`

Pazaryerinde zaten gönderime hazır olan bir sipariş için Hazırla'ya basılırsa
POST idempotent davranır; lokal statü doğrudan Gönderime Hazır olur.

**Pazarama için ek uyarı gerekli** (belgeden çıktı, bölüm 11).

---

## 6 · Model

```
  Order  (siparis no, musteri, pazaryeri, satici, KANAL)
    |
    +-- Package   <-- PANELDE BIR SATIR
    |     paket no, kargo kodu, kargo firmasi,
    |     lokal statu, pazaryeri statusu, kalan sure
    |     +-- OrderLine (urun, barkod, SKU, adet, fiyat)
    |     +-- OrderLine
    |
    +-- Package   <-- bolununce ikinci satir, KENDI yasam dongusu
          +-- OrderLine
```

### Satır = paket

Her satır bir pakete denk gelir ve her paketin kendi kargo kodu vardır. Önceki
denemede satırlar sipariş numarasına göre kurulmuş; paket bölündüğünde bu
yapıya yansımamış ve model bozulmuş.

### Lokal statü `Package` üstünde yaşar, `Order` üstünde değil

Yaşanmış hata senaryosu: bölünmüş bir siparişin bir paketi kargoya verildiğinde
aynı sipariş numarasındaki diğer paket de kargoya geçiyor. Oysa her paketin
ayrı ayrı kargo ve teslim süreci olmalı.

Yani "sipariş gönderime hazır oldu" diye bir şey yoktur; **paket** hazır olur.

### Kanal alanı ilk günden

`modules/order/` **tek context** ve bütün kanalları taşır. Bounded context
belgesi bunu ayrıca tartışmış: *"Kanal farkı sınır değil, aynı sınırın içindeki
varyasyon."* Önceki sistemdeki ayrı satış modülü bizde bilerek yok.

```
  modules/order/  (TEK context)
         |
         +-- kanal: pazaryeri  --> Siparis Paneli          <-- BU CHANGE
         +-- kanal: web sitesi --> Web sitesi siparisleri
         +-- kanal: toptan     --> Cari musteri siparisleri
         +-- kanal: perakende  --> Dukkan satislari
```

Somut etkileri:

- `Order.Channel` **ilk günden** var olacak; bu change'de yalnız `marketplace`
  değeri kullanılacak ama alan boş bırakılmayacak.
- `Package.MarketplaceStatus` **opsiyonel**; toptan siparişin dış statüsü yok.
- `OrderFetcher` portu yalnız **çekilen** kanallar için. Toptan ve perakende
  siparişi bizde **doğar**, çekilmez — command'la oluşur.
- Lokal statülerin hepsi her kanalda anlamlı değil (dükkan satışında "Kargoda"
  yok). Bu varyasyondur, ayrı model değil.

---

## 7 · Liste

### Sütunlar

| Sütun | İçerik |
|---|---|
| Seçim | Toplu işlem onay kutusu |
| Müşteri İsmi | Ad soyad + "N. Sipariş" bilgisi |
| Ürün Adı / Fiyatı | Görsel + adet rozeti + ürün adı + fiyat |
| Kargo Firması | Firma adı + takip numarası |
| Sipariş Bilgileri | Sipariş numarası · sipariş tarihi · paket no · SKU · **kalan süre** |
| Pazaryeri Durumu | Pazaryeri adı + o pazaryerindeki statü |
| İşlemler | Satır işlemleri menüsü |

**Pazaryeri Durumu her sekmede görünür** — Kargoda'da da, Teslim'de de,
İptal'de de, İade'de de.

Bir siparişin içindeki **sipariş kalemleri listelenir**, her kalemin fiyatı
altında yazar, en altta **toplam tutar** bulunur.

### Satır işlemleri

```
  Yeni / Gonderime Hazir :  Paketi Hazirla  (ya da Paketi Boz)
                            Siparis Detaylari
                            Kargo Firmasini Degistir

  Kargoda / Teslim / Iptal :  Siparis Detaylari
```

### Toplu işlemler

Seçili satır sayısı gösterilir, menüde:

- Toplu Paket Hazırla
- Kargo Firmasını Değiştir
- Toplu Kargo Etiketi Yazdır

### İade sekmesi farklı

Aynı satır yapısına ek olarak **talep nedeni**, **durum/red**, **oluşturulma
tarihi** alanları bulunur. İade ekranı **ayrıca tasarlanacak**; bu change'de
tasarlanmıyor.

---

## 8 · Filtreleme ekranı

`Filtrele` düğmesine basınca açılır. Alanlar:

```
  Satici        Pazaryeri     Statu      Musteri Ismi    Urun Adi
  Barkod        SKU/Stok Kodu Siparis No Etiket *        Baslangic Tarihi
  Bitis Tarihi  [Ara]
```

### Etiket alanı

Ana ürün sistemine bağlı bir kavram. Katalog/Listeleme tarafında ana ürünler
tanımlanacak, her ana ürün pazaryerindeki ilan ürünleriyle eşleştirilecek ve
bir **etiket** alacak.

Sebebi: aynı fiziksel ürün satış stratejisi gereği 2-3 farklı ilanda birden
satışta olabiliyor (bir ilan engele takılır, kapanır, ihlal alır diye). Etiket
bunları tek başlık altında toplar.

Bu, event storming'deki **Hot spot 2**'nin ("toplama gruplaması elle yapılıyor,
aynı içerikteki ürün farklı barkodlarda olabiliyor") çözümüdür: etiket seçilir,
o etikete sahip ürünler gruplu listelenir, kargo etiketleri gruplu basılır.

**Bu change'deki karar:** kutu **tasarımda duracak** ama **çalışmayacak**.
Katalog context'i kurulduğunda aktifleşir.

---

## 9 · Sipariş Detayları ekranı

| Bölüm | Alanlar |
|---|---|
| Müşteri bilgileri | Ad, soyad, şehir, ilçe, açık adres |
| Sipariş bilgileri | Sipariş tarihi, pazaryeri, satıcı |
| Ürünler | Ürün, barkod, adet, tutar |
| Kargo | Kargo firması, kargo numarası |
| Durum | Lokal statü, pazaryeri durumu, kalan süre |

---

## 10 · Senkronizasyon

ADR-0023 bunu zaten kararlaştırmış; yeniden tasarlanmayacak:

| İş | Aralık |
|---|---|
| Açık sipariş listesi | **10 sn** |
| Kapalı sipariş listesi | 60 sn |
| İade / iptal talebi | 60 sn |

Beklenti: kargocu paketi okuttuğunda ya da pazaryeri panelinde statü elle
değiştirildiğinde, bu 10 saniyelik turdan sonra sipariş bizim panelimizde doğru
sekmeye geçmiş olmalı.

Zamanlayıcı `pkg/scheduler/`, **DRIVING ADAPTER** rolünde, `main.go` bağlar.
Hedefler her turda veritabanından okunur; satıcı eklenince yeniden başlatma
gerekmez.

---

## 11 · Belgelerden doğrulananlar ve bulunan hatalar

Bunlar tahmin değil, konuşma sırasında kendi `docs/04-api/` belgelerimizden
okunarak doğrulandı.

### Doğrulandı

- **Trendyol:** `Picking` beslenince panelde "Sipariş İşleme Alınmıştır" yazıyor.
  `Invoiced` opsiyonel ve kargodan önce.
  Kaynak: `trendyol/siparis_entegrasyonu/paket_statu_ve_tedarik.md`
- **Pazarama:** `3` = Siparişiniz Alındı, `12` = Siparişiniz Hazırlanıyor.
  Kaynak: `pazarama/06_Siparis_Entegrasyonu/01_siparis_listeleme.md`
- **Teslimat noktası** (`AtCollectionPoint`) ADR-0023'te zaten **AÇIK**
  statüler arasında; takip edilmeye devam ediyor.

### Hata 1 — kendi belgemizde yanlış not

`pazarama/06_Siparis_Entegrasyonu/00_genel_bakis.md` sonundaki "Proje notu"
şöyle diyor:

> *"Yerel statü değişikliğinde pazaryerine POST atılmaz."*

Aynı belgenin üç satır yukarısı ise:

> *"Pazarama anlaşmalı kargo kullananlarda sipariş **12'ye alınmadan kargo
> kartı açılamaz.**"*

Yetenek tablosu doğru, o **not yanlış** ve düzeltilmeli.

### Tasarım tuzağı — `UnPacked` iki pazaryerinde zıt anlama geliyor

Bu bir belge hatası değil, **uygulamada düşülmesi kolay bir tuzak.** Not olarak
duruyor ki adapter'lar yazılırken atlanmasın.

```
  TRENDYOL     UnPacked = bolunmus ESKI paket; yerine yeni
               shipmentPackageId'ler dogdu. Gercekten olu.
               --> KAPALI
               Kaynak: trendyol/siparis_entegrasyonu/
                       siparis_paketlerini_bolme.md

  HEPSIBURADA  Unpacked = paket bozuldu, siparis "Paketlenecek"e
               GERI DONDU. Canli, hazirlanmayi bekliyor.
               --> ACIK
               (Bizdeki HB belgesinde bu deger hic gecmiyor;
                paketleme.md ile DOGRULANDI: kalemler yeniden
                paketlenecek listeye donuyor.)
```

ADR-0023 bunu zaten doğru kurmuş: *"Bu statüler Trendyol'un. Her pazaryerinin
kendi isimleri var; **adapter onları bu iki kümeden birine eşler.** Domain tek
şey bilir: açık mı, kapalı mı."*

Yani ADR'de düzeltilecek bir şey yok. Risk şurada: eski sistemdeki gibi tek bir
ortak `NormalizeMarketplaceStatus` yazıp açık/kapalı kararını **canonical
isme** bakarak verirsek hatayı biz üretiriz. HB'de biri paketi bozar, sipariş
canlanır, biz "kapalı" sayıp bir daha sormayız — panelde donar.

**Kural:** açık/kapalı kararı **her adapter'ın kendi ham statüsü üzerinden**
verilir. Ortak canonical set yalnız kullanıcıya etiket göstermek içindir;
senkron kararını sürmez.

### Risk — Pazarama'da Hazırla bir saat başlatıyor

> *"Statü 12'ye alındığı halde kargoya verilmezse **otomatik iade süreci
> başlar** ve satıcı puanı olumsuz etkilenir."*
> — `pazarama/06_Siparis_Entegrasyonu/00_genel_bakis.md`

Pazarama'da "Paketi Hazırla"ya basmak Trendyol'daki gibi masum değil. Onay
kutusunun metni bunu söylemeli.

Aynı belgede: Pazarama siparişleri **`OrderItemId` bazlı** takip edilmek
zorunda. Tarih aralığı sorgularında başlangıç–bitiş arası **1 ayı geçemez**.

---

## 12 · Saat dilimi

Önceki sistemde çok zaman kaybettiren konu. Kural:

```
  Pazaryeri  -->  ACL sinirinda UTC'ye cevrilir
  Veritabani -->  TIMESTAMPTZ
  Masaustu   -->  Europe/Istanbul'a cevirip gosterir
  Kalan sure -->  UTC uzerinden hesaplanir
```

Tipik hata: saat dilimsiz bir metni yerel saat sanmak — 3 saat kayar. Her
pazaryerinin tarih formatı **belgeden tek tek doğrulanıp teste bağlanacak.**

---

## 13 · Sidebar yeniden bölünüyor

```
  Siparisler
    +-- Siparis Paneli              (pazaryerleri)   <-- BU CHANGE
    +-- Web sitesi siparisleri      (IdeaSoft buraya)
    +-- Cari musteri siparisleri    (toptan)
    +-- Dukkan satislari            (perakende)
```

IdeaSoft sipariş panelinde **gösterilmeyecek**; web sitesi siparişleri altında
ele alınacak. (IdeaSoft bugün `account` modülünde zaten
`AvailabilityDeferred`.)

---

## 14 · Kapsam

### Bu change'de VAR

- `modules/order/` domain, şema, depo
- Dört pazaryeri adapter'ı: çekme + statü eşlemesi + yetenek beyanı
  (Trendyol, Hepsiburada, N11, Pazarama)
- Senkronizasyon zamanlayıcısı (ADR-0023)
- Paketi Hazırla / Paketi Boz — pazaryeri başına POST ya da lokal, onay kutuları
- Masaüstü: sidebar bölünmesi, sipariş paneli, altı sekme, satıcı sekmeleri,
  pazaryeri kenar çubuğu, liste
- Filtre ekranı (Etiket kutusu pasif), toplu işlemler, Sipariş Detayları,
  Panel Bilgi Tablosu ekranı
- Saat dilimi ve kalan süre
- Uçtan uca gerçek siparişle doğrulama

### Bu change'de YOK

- **Paket bölme** — model destekleyecek ama işlem yazılmayacak
- **Kargo firması değiştirme** — düğme duracak, işlem sonra
- **İade ekranının tasarımı** — ayrıca ele alınacak
- **Etiket** — kutu duracak, çalışmayacak (Katalog context'i gerekiyor)
- İdefix, PttAVM, Amazon, IdeaSoft

---

## 15 · Çalışma tarzına dair talepler

Bunlar kod kadar bağlayıcıdır.

1. **Önceki sistemin kodu alınmayacak.** O kod testsiz ve denetimsiz yazılmış.
   Yalnız hangi uca ne gönderildiği referans alınır; gerisi testleriyle
   sıfırdan yazılır.

2. **Mimari ezbere uygulanmayacak.** Java/C# tercümesi gibi değil, Go
   deyimlerine uygun. Kod okunduğunda akış anlaşılmalı.

3. **Port / adapter / ACL temiz olacak.** Adapter'lar birbirini **import
   etmez**; yalnız portu karşılar. Hangisinin kullanılacağına `module.go`'daki
   tablo karar verir — `account/internal/infrastructure/verify/` kalıbının
   aynısı. Yeni pazaryeri = yeni dosya + tabloya bir satır.

4. **Mevcut yerleşime uyulacak:** `modules/<context>/internal/...`,
   `command/` ve `query/` ayrımı, dosya başlığı kuralı (`ROL` / `KALIP`),
   katman testleri.

5. **Görev listesi eksiksiz yazılacak ve her turda yeniden okunacak.** Önceki
   turlarda bir görev yapılıp diğerlerinin unutulması yaşandı. Bu dosyanın var
   olma sebebi budur.

6. **Tasarım yeniden giydirilecek.** İskelet mevcut panelden, görünüm
   FullEntegre'nin diline göre — daha modern, daha iyi kullanıcı deneyimi.

---
## 16 · Açık konular

**Üçü kapandı (görev 0.1 – 0.3, belgeden doğrulandı):**

- **Hepsiburada `Unpacked` CANLI.** `paketleme.md`: paket bozulunca kalemler
  tekrar "Ödemesi Tamamlanmış Siparişler" ucunda listelenmeye başlıyor. AÇIK
  sayılacak.
- **N11'de paket bozma YOK.** Bozma ucu bulunmuyor. N11'in `Unpacked`'i
  Trendyol gibi **ölü kabuk** — Hepsiburada'nınkinin tersi. Yetenek tablosu
  doğru.
- ~~"N11 SOAP gerektirmiyor"~~ **GERİ ALINDI.** Belge yalnız fatura servisinin
  SOAP olduğunu yazıyor, ama sipariş tarafında da gerekiyor: **panelde görünen
  paket numarası yalnız SOAP `DetailedOrderList`'ten geliyor**
  (`item.campaignNumber`). SOAP ve REST birlikte kullanılıyor. Ayrıca SOAP
  statüsüz sorguda kargodaki siparişi kaybettiriyor ve kendi 20 saniyelik hız
  sınırı var. Ayrıntı `design.md` → "Pazaryeri başına özel durumlar".

**Dört pazaryerinde de belgenin yazmadığı davranışlar bulundu** (önceki
uygulamanın adapter yorumlarından; kod alınmadı, bilgi alındı). Hepsi
"yapılmazsa sipariş sessizce kaybolur ya da panel donar" türünden:

- **Trendyol:** teslimat noktası siparişleri statü filtresinden kaçıyor; son 14
  günün statüsüz penceresi ikinci bir çağrı olarak gerekiyor
- **Hepsiburada:** `/orders` ve `/packages` iki ayrı uç, iki ayrı şekil;
  `/packages` için `limit`≤10 + `offset` + `timespan` üçü birlikte verilmezse
  eski paketler kayboluyor
- **N11:** yukarıdaki SOAP durumu
- **Pazarama:** `packageNumber` hazırlanıyor ve kargoda iken 0 geliyor; kargo
  takip numarası paket kimliği olarak kullanılmazsa satır panelde donuyor ve
  ürün kimliği paket sanılırsa sipariş kalem sayısı kadar satıra bölünüyor

Görev listesi buna göre genişletildi: grup 4, 9 görevden 18'e çıktı.

**Yeni çıkan, tasarımı ilgilendiren bulgu:**

- **Hepsiburada'da paket, hazırlanmadan önce yoktur.** Kalem ucunda `Open` =
  paketlenebilir, paket ucunda `Open` = gönderime hazır — aynı kelime, iki zıt
  anlam. Paket numarası ve kargo kodu hazırlık sonrası oluşuyor. `design.md`
  bölüm "0.1-ek" bunun modele etkisini yazıyor.

**Açık kalan tek varsayım:**

- **Hepsiburada tarihleri saat dilimi taşımıyor** (`"2018-12-21T09:34:47"`).
  Belge hangi dilim olduğunu söylemiyor; Türkiye yerel saati varsayılacak ve
  gerçek siparişle doğrulanacak (görev 11.9).

**Kapanan konu — yeni ADR yazılmayacak.** Bir ara iki ADR gerektiği
düşünülmüştü; ikisi de gereksiz çıktı:

- *"Pazaryeri paneli bloke edilmez"* ilkesi `00-domain-vision.md` §9 madde 1 ve
  madde 5'te zaten yazılı ve bağlayıcı. İkinci kez yazmak CLAUDE.md'nin "iki
  dosya aynı soruya cevap veriyorsa biri ölür" kuralına aykırı olurdu.
- ADR-0023'ün açık/kapalı maddesi bozuk değil; eşlemeyi zaten adapter'a
  veriyor. Yanlış okumadan doğan bir tespitti, geri alındı. Konunun uygulama
  tarafındaki karşılığı bölüm 11'de not olarak duruyor.

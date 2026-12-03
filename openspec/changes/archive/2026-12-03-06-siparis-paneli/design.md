# Design

## Context

Üç modül yazılmış: `identity`, `partners`, `account`. Dördüncüsü `order`.

Bugün elimizde olan ve bu değişikliğin üzerine kurulacağı şeyler:

```
  modules/account/   pazaryeri baglantilari, sifreli kimlik bilgisi,
                     platform basina alan ve yetenek beyani kalibi
  modules/partners/  is ortaklari, kanal satici adi (channel_seller_name)
  pkg/httpclient/    hiz siniri -> devre kesici -> zaman asimi -> tekrar deneme
  pkg/httpserver/    Serve[I,O] jenerik ucu
  pkg/testdb/        testcontainers ile gercek PostgreSQL
```

Dışarıya istek atan tek yer bugün `account/internal/infrastructure/verify/`.
Orada kurulan kalıp — platform başına bir dosya, ortak iskelet, `module.go`'da
tablo — bu değişiklikte ölçek olarak kullanılıyor: beş yerine dört pazaryeri,
tek uç yerine birçok uç.

Sipariş `Order Management` bounded context'i. Bağlayıcı kaynaklar:
`00-domain-vision` §9, `03-bounded-contexts` §3.2, `01-pazaryeri-satisi`
event storming akışı, ADR-0023, ADR-0021, ADR-0040.

## Goals / Non-Goals

**Goals**

- Dört pazaryerinin siparişi tek listede, satıcı ve pazaryerine göre
  daraltılabilir biçimde görünsün
- Pazaryerinin durumu ile bizim durumumuz yan yana yaşasın; biri diğerini
  bozmasın
- Pazaryerleri arasındaki davranış farkı **koda dağılmasın**, tek yerde beyan
  edilsin
- Yeni pazaryeri eklemek: bir dosya + bir satır
- Kod okunduğunda akış anlaşılsın

**Non-Goals**

- Paket bölme işlemi (model destekler, işlem yazılmaz)
- Kargo firması değiştirme
- İade ekranının tasarımı
- Etiket süzgecinin çalışması
- Fatura, stok düşümü, IdeaSoft

## Decisions

### 1 · Aggregate kökü `Order`, panelde satır `Package`

```
  Order        siparis no · musteri · pazaryeri · satici · KANAL
    |
    +-- Package      paket no · kargo kodu · kargo firmasi
    |                LOKAL DURUM · pazaryeri durumu · termin
    |     +-- OrderLine   urun · barkod · SKU · adet · fiyat
    |     +-- OrderLine
    |
    +-- Package      bolununce ikinci satir, KENDI yasam dongusu
          +-- OrderLine
```

**Lokal durum `Package` üstünde yaşıyor, `Order` üstünde değil.** Bölünmüş bir
siparişin bir paketi kargoda, diğeri hazırlanmamış olabilir. "Sipariş gönderime
hazır oldu" diye bir şey yok; **paket** hazır oluyor.

**Neden diğerini seçmedik.** Durumu `Order` üstünde tutmak düşünüldü — daha
basit görünüyor. Reddedildi: önceki sistemde bu denenmiş ve paket bölündüğünde
bir paketin kargoya verilmesi diğerini de kargoya sürüklemiş. Panelde bir satır
zaten bir paket; durum da satırın gösterdiği şeyin üstünde olmalı.

Paket bölme bu değişiklikte yazılmıyor ama model onu destekliyor. Sonradan
`Order`'dan `Package`'a taşımak bütün sorguları ve ekranları elden geçirmek
demek.

### 2 · `Channel` alanı ilk günden

`03-bounded-contexts` §3.2: *"Kanal farkı sınır değil, aynı sınırın içindeki
varyasyon."* `modules/order/` dört kanalı birden taşıyacak.

```
  Order.Channel   marketplace  <- bu degisiklikte kullanilan tek deger
                  website
                  wholesale
                  retail
```

Somut sonuçları:

- `Package.MarketplaceStatus` **opsiyonel**; toptan siparişin dış durumu yok
- `OrderFetcher` portu yalnız **çekilen** kanallar için. Toptan ve perakende
  siparişi bizde **doğar**, çekilmez — command'la oluşur
- Lokal durumların hepsi her kanalda anlamlı değil (dükkan satışında "Kargoda"
  yok). Varyasyon, ayrı model değil

**Neden diğerini seçmedik.** Kanalı sonra eklemek düşünüldü. Reddedildi: alan
sonradan eklenince mevcut kayıtlara bir değer uydurmak gerekir ve bütün
sorgulara koşul eklenir. Bir `string` alanı bugünden taşımanın bedeli yok.

### 3 · Üç durum katmanı, ama canonical set karar sürmez

```
  HAM PAZARYERI DURUMU          ne geldiyse o, saklanir
    "Packaged" · "3" · "Picking" · "waiting_for_approval"
         |
         |  adapter cevirir
         v
  LOKAL DURUM                   bizim 6 sekmemiz
    Yeni · Gonderime Hazir · Kargoda · Teslim · Iptal · Iade
```

Ham durum **gösterim için** saklanır ve `PAZARYERİ DURUMU` kolonunda olduğu
gibi görünür (`00-domain-vision` §9/5: *"Biri diğerine çevrilmez; ikisi
birlikte görünür."*).

**Açık/kapalı kararı her adapter'ın kendi ham durumundan verilir.**

ADR-0023 bunu zaten böyle kurmuş: *"Bu statüler Trendyol'un. Her pazaryerinin
kendi isimleri var; adapter onları bu iki kümeden birine eşler."*

**Neden diğerini seçmedik.** Bütün pazaryerlerini ortak bir canonical sete
çevirip açık/kapalı kararını o setin adına bakarak vermek düşünüldü — önceki
sistem böyle yapıyor. Reddedildi, çünkü aynı ad iki pazaryerinde zıt anlama
geliyor:

```
  TRENDYOL     paket bolununce ESKI paket olur     --> KAPALI
  HEPSIBURADA  paket bozulunca siparis CANLANIR    --> ACIK
```

Canonical ada bakan bir karar, Hepsiburada'da canlanan siparişi "kapalı" sayıp
takibi keserdi; sipariş panelde donardı. Ortak set yalnız etiket göstermek için
kullanılabilir, senkron kararını süremez.

### 4 · Pazaryeri yetenekleri beyan edilir, koda dağılmaz

Pazaryerleri arasındaki fark bir tablo:

| | Trendyol | Hepsiburada | Pazarama | N11 |
|---|---|---|---|---|
| Hazırla pazaryerine bildirilir | — | ✓ | ✓ | ✓ |
| Bozma pazaryerine bildirilir | — | ✓ | yok | yok |
| Kargo kodu "yeni"de gelir | ✓ | — | ✓ | ✓ |
| Paket bölme | ✓ | ✓ | ✓ | ✓ |

Her adapter bu beyanı döndürür. Beyan **iki şeyi birden sürer**:

```
  1  Arayuz    hangi dugme gorunur, hangisi hic cizilmez
  2  Senkron   lokal durum pazaryerine BAGLI mi, BAGIMSIZ mi
```

İkisi aynı bayraktan türüyor, ayrı iki ayar değil:

```
  "Hazirla pazaryerine bildirilir mi?"

  HAYIR (Trendyol)   -> lokal durum BAGIMSIZ
                        pazaryeri ne derse desin bizim
                        Gonderime Hazir'imiz etkilenmez

  EVET  (HB,PZ,N11)  -> lokal durum BAGLI
                        oraya bildirerek geldik; pazaryeri
                        geri alirsa biz de geri aliriz
```

`account` modülünde platform alanları (`PlatformField`) aynı biçimde sunucudan
geliyor ve masaüstü onu okuyor. Burada da aynısı: **masaüstünde pazaryeri adı
geçen hiçbir `if` yazılmaz.**

**Neden diğerini seçmedik.** Farkları doğrudan masaüstüne yazmak düşünüldü — üç
dört satır `if`. Reddedildi: Amazon eklendiğinde masaüstü, backend ve belge ayrı
ayrı güncellenmek zorunda kalır, biri unutulur. Beyan tek kaynak olunca
Panel Bilgi Tablosu ekranı da aynı veriden besleniyor.

### 5 · Hazırlık: iki ayrı sebep, tek akış

POST'un sebebi pazaryerine göre değişiyor ama akış aynı:

```
  kullanici "Paketi Hazirla" der
        |
        v
  beyan: bildirim gerekiyor mu?
        |
   hayir|              |evet
        |              v
        |      kullaniciya onay sor
        |      (sonucu agirsa metinde soyle)
        |              |
        |         onay |  vazgec -> hicbir sey yapma
        |              v
        |      pazaryerine bildir
        |      (basarisizsa DURUMU DEGISTIRME,
        |       nedenini kullaniciya soyle)
        |              |
        |      kargo kodu simdi olusuyorsa al
        |              |
        +------+-------+
               v
      lokal durum = Gonderime Hazir
```

Bildirim **idempotent**: pazaryerinde zaten hazırsa hata vermez, mevcut bilgiyi
döndürür.

**Kargo etiketi kuralı istisnasız:**

```
  Etiket basilabilir  <==>  lokal durum = Gonderime Hazir
```

Pazarama ve N11 kargo kodunu "yeni"de veriyor olsa bile. Kullanıcının koyduğu
kural: bildirim yapılmadan kod kullanılırsa hata alınabiliyor.

**Neden diğerini seçmedik.** "Kargo kodu varsa etiket basılsın" düşünüldü. Daha
az adım. Reddedildi: pazaryerinin iş akışını atlamış oluyoruz ve N11 ile
Pazarama'da çıkış reddedilebiliyor. Üstelik Pazarama'da hazırlığı bildirip
kargoya vermemek **otomatik iade sürecini başlatıyor ve satıcı puanını
düşürüyor** — bu yüzden bildirim bilinçli ve onaylı olmalı.

### 6 · Zaman tek dilimde

```
  Pazaryeri   -->  adapter sinirinda UTC'ye cevrilir
  Veritabani  -->  TIMESTAMPTZ
  Masaustu    -->  Europe/Istanbul'a cevirip gosterir
  Kalan sure  -->  UTC uzerinden hesaplanir
```

Her pazaryerinin tarih biçimi belgeden tek tek doğrulanır ve **teste bağlanır**.
Tipik hata: saat dilimsiz bir metni yerel saat sanmak — üç saat kayar ve termin
yanlış görünür.

**Neden diğerini seçmedik.** Gelen metni olduğu gibi saklayıp gösterirken
çevirmek düşünüldü. Reddedildi: kalan süre hesabı iki farklı biçimdeki metni
karşılaştırmak zorunda kalır ve sıralama bozulur.

### 7 · Yerleşim

```
  modules/order/
    module.go                         composition root; adapter tablosu burada
    migrations/
    internal/
      api/server.go                   rota tablosu + Handlers{Commands, Queries}
      application/
        port.go                       OrderRepository · OrderFetcher
                                      PackagePreparer · MarketplaceCapabilities
        response.go
        command/                      prepare_package_handler.go
                                      unpack_package_handler.go
                                      sync_orders_handler.go
        query/                        list_packages_handler.go
                                      get_package_handler.go
                                      list_sellers_handler.go
                                      list_capabilities_handler.go
      domain/
        order.go · package.go · order_line.go
        local_status.go · channel.go
      infrastructure/
        postgres/
        marketplace/
          marketplace.go              ortak iskelet + strateji arayuzu
          trendyol.go                 \
          hepsiburada.go               |  her biri TEK dosya
          n11.go                       |  birbirini IMPORT ETMEZ
          pazarama.go                 /   yalniz arayuzu karsilar

  pkg/scheduler/                      ROL: DRIVING ADAPTER
                                      time.Ticker + recover; main.go baglar
```

**Adapter'lar birbirini import etmez.** Her biri yalnız `application/port.go`
içindeki arayüzü karşılar; hangisinin kullanılacağına `module.go`'daki tablo
karar verir — `account/internal/infrastructure/verify/New()` ile aynı kalıp.

```go
// module.go icinde, ornek sekil
fetchers := map[domain.Marketplace]application.OrderFetcher{
    domain.Trendyol:    marketplace.NewTrendyol(client),
    domain.Hepsiburada: marketplace.NewHepsiburada(client),
    ...
}
```

Yeni pazaryeri = yeni dosya + tabloya bir satır. Başka hiçbir yer değişmez.

**Neden diğerini seçmedik.** Pazaryeri başına ayrı bir alt paket
(`infrastructure/trendyol/`, `infrastructure/hepsiburada/`) düşünüldü — önceki
sistem böyle. Reddedildi: ortak yardımcılar ya tekrarlanıyor ya da paketler
birbirini import etmeye başlıyor. Tek paket içinde dosya başına strateji,
`verify/` kalıbında zaten çalıştı ve okunması kolay.

### 8 · Senkron turu

ADR-0023'ün altı kuralı aynen uygulanır; yeniden tasarlanmaz:

```
  1  Pencere durum degil DEGISIM ZAMANI (+5 dk cakisma payi)
  2  Siralama ASC; DESC yasak
  3  Ilerleme SAYFA SAYFA yazilir
  4  Bitis kosulu: donen kayit < sayfa boyu
  5  Mutabakat ters yonde: pencere BIZIM verimizden turer
  6  son_senkron cok eskiyse 1 gunluk dilimlere bolunur
```

Aralıklar: açık sipariş **10 sn**, kapalı **60 sn**. Hedefler her turda
veritabanından okunur; satıcı eklenince yeniden başlatma gerekmez.

Zamanlayıcı `main.go`'da bağlanır, modülün içine girmez — ADR-0023 onu
**DRIVING ADAPTER** olarak tanımlıyor: uygulamayı dışarıdan bir istek
beklemeden harekete geçiriyor.

### 9 · Diğer modüllerden okuma

Satıcı listesi iki modülün kesişiminden çıkıyor:

```
  partners  -->  kanal satici adi olan is ortaklari
  account   -->  en az bir dogrulanmis baglantisi olanlar
         |
         v
  order   satici sekmeleri
```

İkisi de **gateway metoduyla** okunur (ADR-0012); `order` modülü başka modülün
tablosuna bakmaz (ADR-0016).

**Neden diğerini seçmedik.** `order` içinde satıcıyı kopyalayıp tutmak
düşünüldü — her turda iki modüle sormaktan hızlı. Reddedildi: kanal satıcı adı
değiştiğinde iki yerde ayrışır ve hangisinin doğru olduğu belirsizleşir.

## Risks / Trade-offs

**Hazırlanmış paket listeden düşebilir.** Bildirim yapılan pazaryerlerinde biri
kendi panelinden paketi bozarsa bizim durumumuz da Yeni'ye döner — paket
fiziksel olarak hazırlanmış olsa bile. Kargocu gelir, paketi okutamaz.
Bilinçli kabul edildi; ayırt etmeye çalışmak iki defterin hangisinin doğru
olduğunu bilmeyi gerektirir ve bilinemez.

**Canlı siparişe yazma.** "Paketi Hazırla" gerçek müşteri siparişine dokunuyor.
Doğrulama düşük hacimli, kullanıcı gözetiminde yapılacak.

**N11 iki protokol kullanıyor.** Bazı uçlar REST, bazıları SOAP. Port aynı
kalır — SOAP da sonuçta HTTP POST'tur ve `pkg/httpclient` onu da sarar; gövdenin
XML olması adapter'ın iç meselesi. Hangi ucun hangi protokolde olduğu belgeden
çıkarılacak.

**10 saniyelik tur dört pazaryeri × N satıcı demek.** `pkg/httpclient`'ın hız
sınırlayıcısı `<kaynak>:<satıcı>` başına çalışıyor; pazaryerinin sınırına
çarpılmaması buna bağlı. Satıcı sayısı arttıkça tur süresi ölçülmeli.

**Panel Bilgi Tablosu elle doldurulan bir beyandır.** Bir pazaryeri davranışını
değiştirirse tablo sessizce yanlış kalır. Yanlış beyan, görünmeyen bir düğme ya
da atılmayan bir bildirim demek.

## Belgeden doğrulananlar (görev 0.1 – 0.4)

Aşağıdakiler kod yazılmadan önce `docs/04-api/` belgelerinden okundu. Üçü
varsayımı doğruladı, biri varsayımı çürüttü.

### 0.1 · Hepsiburada'da bozulan paket CANLIDIR — doğrulandı

`hepsiburada/siparis_entegrasyonu/paketleme.md`:

> *"Paket bozulduktan sonra paket içindeki kalemler **tekrar 'Ödemesi
> Tamamlanmış Siparişler' endpoint'inde listelenmeye başlar** (statü
> `Unpacked`)."*

Yani Hepsiburada'nın `Unpacked`'i ölü değil; kalemler yeniden paketlenmeyi
bekleyen listeye dönüyor. **AÇIK** sayılacak. Karar 3'teki tespit doğrulandı.

### 0.1-ek · Hepsiburada'da paket, hazırlanmadan ÖNCE YOKTUR

Aynı belgeden çıkan, tasarımı ilgilendiren bir yapı farkı:

```
  HEPSIBURADA'DA IKI AYRI KAVRAM, IKI AYRI UC

  Kalem   "Odemesi Tamamlanmis Siparisler" ucunda
          statu Open = PAKETLENEBILIR     (bizim: Yeni)

  Paket   GET /packages/... ucunda
          statu Open = GONDERIME HAZIR    (paket ancak
          paketleme isleminden SONRA var olur)
```

`Open` kelimesi iki uçta zıt anlama geliyor. Ayrıca paket numarası ve kargo
kodu, paketleme yapılana kadar **yok** — kullanıcının ekran görüntüsündeki
`Paket No: —` bunun sonucu.

**Sonuç (Karar 1'in açılımı):** `Package` kaydı, pazaryerinde henüz bir paket
karşılığı olmadan da var olur. Hepsiburada'da sipariş çekilirken açık
kalemlerden **bir** `Package` kurulur; `paket no` ve `kargo kodu` boş kalır,
hazırlık sonrası doldurulur. Pazaryeri hazırlık sırasında kalemleri birden
fazla pakete ayırırsa bir sonraki senkron turunda kayıt buna göre düzeltilir.

### 0.2 · N11'de paket bozma YOK — doğrulandı

N11'in sipariş belgesinde bozma ucu bulunmuyor. N11'deki `Unpacked`,
Hepsiburada'nınkinin tersi:

> *"`Unpacked`, bölündükten sonra kalan eski kabuktur. Canlı paket varken satır
> değildir."* — `n11/siparis_entegrasyonu/uygulama_notlari.md`

Yani N11'in `Unpacked`'i **Trendyol gibi ölü**, Hepsiburada gibi canlı değil.
Üç pazaryerinde aynı kelime, iki ayrı anlam. Yetenek tablosu doğrulandı:
N11'de "Paketi Boz" düğmesi gösterilmez.

**N11'de teslimat noktası ayrı bir statü değil:** `deliveryAddressType` alanı
`KTN`, `EASYPOINT` ya da `PUP` ise sipariş teslimat noktasına gidiyor demektir.
Statü `Shipped` iken "Teslim Noktasında" anlamına gelir.

### 0.3 · N11 bu değişiklikte SOAP GEREKTİRMİYOR — varsayım çürüdü

Sipariş akışındaki bütün uçlar REST:

```
  GET  /rest/delivery/v1/shipmentPackages        paket cekme
  PUT  /rest/order/v1/update                     statu guncelleme
  POST /rest/delivery/v1/splitCombinePackage     paket bolme
  POST /rest/delivery/v1/splitPackageByQuantity  adede gore bolme
```

Tek SOAP servisi **Fatura Linki Gönderme** (`SellerInvoiceService.wsdl`) ve o
`Faturalandırma` context'ine ait — bu değişiklikte kullanılmıyor.

**Sonuç:** "Riskler" bölümündeki SOAP maddesi bu değişiklik için geçersiz.
SOAP, fatura entegrasyonu yazılırken ele alınacak.

### 0.4 · Tarih biçimleri — iki yüksek risk

| Pazaryeri | İstekte gönderdiğimiz | Yanıtta aldığımız | Risk |
|---|---|---|---|
| Trendyol | epoch ms, **GMT+3** | `orderDate` epoch ms **GMT+3**, `createdDate` epoch ms **GMT** | **YÜKSEK** |
| N11 | epoch ms, **GMT+3** | epoch ms, **GMT+3** | Orta |
| Hepsiburada | — | `"2018-12-21T09:34:47"` — **offset YOK** | **YÜKSEK** |
| Pazarama | `YYYY-AA-GG` + saat | `"2026-02-18T19:00:00+03:00"` — offsetli | Düşük |

**Trendyol'un tuzağı:** aynı yanıtta iki tarih alanı iki ayrı zaman diliminde.
Belgesi bunu açıkça yazıyor:

> *"`orderDate`, Timestamp (milliseconds) formatında **GMT +3** olarak
> iletilir. `createdDate` bilgileri ise **GMT** formatında iletilir. Convert
> işlemi yaparken bu bilgiye dikkat edilmelidir."*

İkisini aynı sanmak üç saatlik kaymanın kaynağıdır.

**Hepsiburada'nın tuzağı:** ISO metni saat dilimi taşımıyor. Belge hangi dilim
olduğunu söylemiyor; Türkiye yerel saati (GMT+3) varsayılacak ve bu varsayım
**koda yorum olarak yazılacak**. Gerçek siparişle doğrulanacak (görev 11.9).

**Uygulama kuralı:** her adapter kendi tarih alanlarını kendi dilimiyle
çözümler; ortak bir "tarih çevir" yardımcısı tek bir dilim varsaymaz. Her alan
için ayrı test yazılır (görev 4.8).

## Pazaryeri başına özel durumlar (görev 0.3 genişletmesi)

Dördünde de **belgenin yazmadığı**, sahada öğrenilmiş davranışlar var. Hepsi
aynı türden: yapılmazsa sipariş sessizce kaybolur ya da panel donar. Kaynak:
önceki uygulamanın adapter yorumları (kod alınmıyor, bilgi alınıyor).

Bu davranışlar `marketplace.go`'daki ortak iskelete girmez; her biri kendi
adapter dosyasında, sebebi yazılarak durur.

### Trendyol — teslimat noktası siparişleri statü filtresinden kaçıyor

> *"Resmi doküman `status=Created` ile birlikte döneceğini yazmaz; saha
> gözleminde panel 'Yeni'de görünen PUDO siparişleri `status=Created`
> filtresinden gelmeyebilir."*

**İki çağrı gerekiyor:**

```
  1  status=Created,Picking,Invoiced,ReadyToShip,
            Shipped,AtCollectionPoint        ana cagri
  2  son 14 gun, STATUSUZ tarih penceresi    CollectionPoint
                                             paketlerini yakalamak icin
```

İkisi birleştirilir. Yalnız birincisi yapılırsa teslimat noktası siparişleri
hiç görünmez.

`Awaiting` çekilmez — belgesine göre yalnız stok durumunu anlatıyor.

### Hepsiburada — iki ayrı uç, iki ayrı şekil, bir sayfalama tuzağı

```
  /orders/merchantid/{m}    -> Open (Paketlenecek)
                               SATIR bazli, sarmalayici obje
  /packages/merchantid/{m}  -> Packaged (Gonderime Hazir)
                               PAKET bazli, duz liste
```

Bölüm "0.1-ek"teki yapı farkının uygulamadaki karşılığı: iki uç ayrı ayrı
çağrılır, sonuçlar sipariş numarasına göre birleştirilir.

**Sayfalama tuzağı:**

> *"`/packages` endpoint'i `limit+offset` olmadan yalnızca kısa bir zaman
> dilimini döndürür; eski tarihli paketler kaybolur."*

`limit` **azami 10** (belge), `offset` artırılarak sayfalanır, `timespan`
`limit+offset` ile birlikte 24 saatten büyük verilebilir. Hazır bekleyen eski
paketleri kapsaması için 7 günlük pencere kullanılır. Bu üçü birlikte
verilmezse paket sessizce kaybolur.

### N11 — paket numarası yalnız SOAP'ta, üstelik kendi hız sınırı var

Grup 0'da "SOAP gerekmiyor" denmişti; **bu tespit yanlıştı ve geri alındı.**
Belge yalnız fatura servisinin SOAP olduğunu yazıyor, ama sipariş tarafında da
gerekiyor:

> *"Satır kaynağı SOAP `DetailedOrderList`'tir: **panel paket numarası
> `item.campaignNumber`**."*
>
> *"REST, panelde görünmeyen paket numarası da döndürebilir; paket satırı
> SOAP'ta varsa REST satırı yazılmaz."*

İkisi birlikte kullanılır, biri diğerinin yerine değil:

```
  SOAP  /ws/orderService  DetailedOrderList
        -> satirin KAYNAGI
        -> panelde gorunen paket numarasi

  REST  /rest/delivery/v1/shipmentPackages
        -> SOAP'in gormedigi siparisi kacirmamak icin
        -> kargo takip numarasi (cargoSenderNumber)
```

**İki tuzak daha:**

> *"SOAP araması statüsüz yapılınca N11 yalnızca yeni siparişi döndürür;
> kargodaki sipariş listede yok sayılır ve ... onu iptal eder."*

Her statü **ayrı ayrı** sorulmak zorunda; statüsüz sorgu kargodaki siparişi
kaybettirir ve kaybolan sipariş iptal sanılır.

> *"SOAP `DetailedOrderList` üst üste çağrılırsa N11 'belli süre' hatası
> verir. Her çekimde tek statü istenir; statüler yaklaşık 20 saniyede bir
> döner."*

Yani N11 için 10 saniyelik tur **bir statü** ilerletir; tam tur statü sayısı ×
20 saniye sürer. `pkg/httpclient`'ın hız sınırlayıcısı bunu taşıyabilir ama
adapter hangi statüde kaldığını kendisi hatırlamak zorunda.

SOAP gövdesi XML'dir; istek yine HTTP POST olduğu için `pkg/httpclient`
sarmalaması değişmez. Port da değişmez — SOAP adapter'ın iç meselesidir.

### Pazarama — `packageNumber` 0 geliyor, satır donuyor

> *"Pazarama hazırlanıyor (12) ve kargoda (5) iken `packageNumber` 0 kalıp
> gönderi kodunu ayrı döndürür. Kodu paketsiz bırakırsak satır, durumu boş bir
> pakete yapışır; panel Sipariş Alındı'da donar ve kargoya çıkınca Kargoda
> sekmesine geçmez."*

**Paket kimliği kuralı:**

```
  packageNumber > 0   ->  paket kimligi = packageNumber
  packageNumber == 0  ->  paket kimligi = kargo takip numarasi
```

> *"`packageNumber` 0 ise henüz paket yok; **ürün kimliği paket
> sanılmamalı** (yoksa tek sipariş kalem sayısı kadar satıra bölünür)."*

Ürün kimliğini paket kimliği yerine koymak üç kalemli siparişi panelde üç
satıra böler ve "satır = paket" kuralını bozar.

## Doğrulanması gereken tek şey kaldı

Planlama sırasında iki şey "panel deneyimine dayanıyor, doğrulanmalı" diye
işaretlenmişti; ikisi de görev 0.1 ve 0.2'de belgeden doğrulandı.

Geriye tek varsayım kaldı: **Hepsiburada'nın saat dilimsiz tarih metninin
Türkiye yerel saati olduğu.** Belge söylemiyor. Gerçek bir siparişin termin
süresi pazaryeri paneliyle karşılaştırılarak doğrulanacak (görev 11.9).

## Sonradan eklendi — çekme bütünlüğü denetimi

Panel çalışır hâle geldikten sonra "pazaryeri panelindeki sipariş bizde de
görünüyor mu" diye bir denetim yapıldı. Dört pazaryerinde de açık çıktı; bu
bölüm neyin eksik olduğunu ve nasıl kapatılacağını yazıyor. Yeni bir yetenek
değil: yukarıdaki gereksinimlerin karşılanmamış olan kısmı.

### Pazaryeri başına uç kapsamı

| Pazaryeri | Bugün çağrılan | Eksik |
|---|---|---|
| Hepsiburada | `/orders`, `/packages` | `/packages/.../shipped`, `/delivered`, `/undelivered` |
| Trendyol | `getShipmentPackages` (statü + 14 gün penceresi) | akış ucuna geçiş, `Delivered` statüsü |
| N11 | `DetailedOrderList` statü turu (6 statü) | eksik yok |
| Pazarama | `getOrdersForApi` sayfa 0 | sayfalama döngüsü |

Hepsiburada belgesi `/packages` için *"paketlerin `Open` statüsü vardır;
`Open` gönderime hazır anlamına gelir"* diyor. Paket kargoya verilince iki
uçtan da düşüyor; bu yüzden Kargoda sekmesi bütün satıcılarda boş kalıyordu.

Hepsiburada'da iptal listeleme ucu YOK (belgesi 404 döndüğünü yazıyor);
iptal tespiti `/orders` listesindeki iptal statülerinden yapılmaya devam eder.

### Tarih penceresi sınırları

| Pazaryeri | Pencere sınırı | Dilimleme |
|---|---|---|
| Hepsiburada `/packages` | 24 saat | 24 saatlik dilimler |
| Trendyol | 14 gün, 3 ay geçmiş | 14 günlük dilimler |
| Pazarama | 1 ay | 1 aylık dilimler |
| N11 | statü turu | dilimleme yok |

Pencere `OldestOpenOrderedAt(sellerID, marketplace)`'tan türetilir — depo
arayüzünde zaten var.

### Karar: Trendyol imleç tabanlı akış ucuna geçer

Trendyol belgesi periyodik senkron ve tam tarama için
`getShipmentPackagesStream` ucunu öneriyor; kullandığımız uç azami 10.000
kayda erişiyor ve tarama için optimize edilmemiş. Günde 500 sipariş bir yılda
bu tavanı aşar ve aştığı sessizce fark edilmez.

Yanıt gövdesi aynı olduğu için `tyPackage` tipi ve `merge` değişmiyor; yalnız
sayfalama alanları değişiyor (`page`/`totalPages` yerine
`nextCursor`/`hasMore`). Geçişte eski ve yeni uç bir süre yan yana
çalıştırılıp dönen kayıt sayıları karşılaştırılır.

### Karar: ortak "çekme motoru" yazılmıyor

Her pazaryerinin sayfalama biçimi farklı: Hepsiburada 24 saatlik pencere,
Trendyol imleç, N11 statü turu, Pazarama sayfa numarası. Ortak bir gezici
bunların hepsini parametreleştirmek zorunda kalır ve en dar pazaryerine göre
şekillenir. Her adapter kendi kuralını kendi dosyasında taşımaya devam eder
(Strategy, ADR-0006).

### Yeni pazaryeri eklenirken

İdefix, PttAVM ve Amazon eklendiğinde adapter yazılmadan önce üç soru
cevaplanır ve cevaplar adapter dosyasının başına yazılır:

1. Siparişin bulunabileceği kaç uç var? (aşama başına ayrı uç var mı)
2. Sayfalama nasıl biter? (sayfa sayısı, imleç, dönen kayıt sayısı)
3. Tarih penceresinin sınırı nedir? (yoksa "yok" yazılır)

## Sonradan eklendi — kapalı kalan sunucunun telafisi

[ADR-0023](../../../docs/02-architecture/adr/tr/0023-senkronizasyon.md) bu
kararı zaten vermiş. Bağlamında aynen şu yazıyor: *"Uygulama bir gün kapalı
kalırsa açılışta yalnız pencereye sığan geliyor. Gerisi bir daha asla
görülmüyor."* Altı çekme kuralından dördü ve kapalı sipariş turu
uygulanmamış. Bu bölüm neyin eksik olduğunu ve katmanların nasıl bölüneceğini
yazıyor; yeni bir karar değil.

### Bugünkü durum

| Adapter | İmleci okuyor mu | Pencere | İmleç yazımı |
|---|---|---|---|
| Trendyol | **hayır** | 1. çağrı tarihsiz, 2. çağrı sabit 14 gün | tur eksik bitse bile `now` |
| Hepsiburada | **hayır** | sabit `timespan=168` (7 gün) | **hiç yazılmıyor** |
| N11 | evet | imleçten, ama tabanı 14 günle sınırlı | statü turu bitmeden ilerlemiyor |
| Pazarama | evet | imleçten, ama tabanı 29 günle sınırlı | tur eksik bitse bile `now` |

İki parça yazılmış ama hiçbir yere bağlanmamış:

- `OldestOpenOrderedAt` — port'ta ve PostgreSQL'de var, **üretimde tek çağrısı
  yok**.
- `closed_order_interval: 60s` — `config.yaml`'da var, **hiçbir zamanlayıcı işi
  okumuyor**. Zamanlayıcıda tek iş var: `siparis-senkronu`, 10 saniye.

Sonuç: iki hafta kapalı kalan sunucu açıldığında Hepsiburada'da 7 günden,
N11'de 14 günden, Pazarama'da 29 günden eskisi kaybolur.

### Karar: pencereyi application kurar, dilimlemeyi adapter yapar

İki bilgi iki ayrı katmanda:

```
  "hangi aralık kapanmalı"   -> application   (imleç + en eski açık sipariş)
  "bu aralık nasıl gezilir"  -> adapter       (dilim boyu, uçlar, sayfalama)
```

Application pazaryerinin sınırını bilmez, adapter veritabanını göremez. Bu
yüzden outbound port'taki `Fetch` girdisi imleç yerine aralık alır:

```go
// SyncWindow, bir çekme turunun KAPSAMASI GEREKEN aralık.
type SyncWindow struct {
	Since time.Time // imleç ile en eski açık siparişin erken olanı
	Until time.Time // turun üst sınırı
	State string    // adapter'a özel serbest alan (N11 statü turu)
}
```

`Fetch(ctx, sellerID, creds, w SyncWindow) (FetchResult, error)`

Bugün `cursor` parametresi iki adapter tarafından sessizce yok sayılıyor;
adını ve anlamını netleştirmek o sessiz davranışı da bitiriyor.

### Karar: imleç yalnız TAMAMLANAN dilime kadar ilerler

ADR-0023 kural 3 ve 6'nın tek cümlelik karşılığı. Adapter `FetchResult.Cursor`
içine son **tam bitmiş** dilimin sonunu yazar, `HasMore`'u kalan dilim varsa
`true` yapar. Handler ne bildirilirse onu saklar; dilimden haberi olmaz.

Bugünkü hata tam burada: Trendyol ve Pazarama tur eksik bitse bile `now`
yazıyor, yani bir sonraki tur atlanan aralığı bir daha hiç istemiyor.

Çakışma payı (5 dk) ADR-0019 gereği zararsız: aynı kaydı iki kez işlemek
sonucu değiştirmiyor.

### Karar: kapalı sipariş turu ayrı bir iş olarak kurulur

ADR-0023 iki iş tanımlıyor; zamanlayıcıda biri var. İkincisi
`closed_order_interval` ile kurulur ve penceresi `OldestOpenOrderedAt`'tan
türer. Açık siparişimiz yoksa istek bile atılmaz — ADR'nin yazdığı gibi.

İki iş aynı `SyncOrdersHandler`'ı çağırır; ayrım hangi `SyncWindow` ile
çağrıldığıdır, ayrı bir handler değil (ADR-0040: use case başına bir dosya;
bu iki tur aynı use case'in iki tetiklemesi).

### Karar: dilim boyu adapter sabitidir

Her adapter kendi sınırını kendi dosyasında bir sabit olarak taşır; ortak bir
tabloya toplanmaz. Sınır pazaryerinin belgesinden geliyor ve o belgeyle
birlikte okunması gerekiyor.

| Pazaryeri | Dilim boyu | Kaynak |
|---|---|---|
| Hepsiburada `/packages` | 24 saat | belgede "yalnız 24 saatlik sorgular geçerli" |
| Trendyol | 14 gün (geçmiş tavanı 3 ay) | belgede "maksimum 2 hafta" |
| Pazarama | 1 ay | belgede 1 ay |
| N11 | statü turu, dilimleme yok | her turda tek statü |

### Neden ortak bir "telafi motoru" yazılmıyor

Dilimleme kuralı pazaryerine göre değiştiği için ortak bir gezici bütün
sınırları parametreleştirmek zorunda kalır. Ortak olan tek şey **ne zaman
ilerleneceği** kuralıdır; o da zaten application'da, tek yerde. Strategy
kalıbı (ADR-0006) bozulmuyor: adapter'lar birbirini import etmiyor, ortak
davranış port imzasında yaşıyor.

---

## Sonradan eklendi — canlı ölçümler (2026-12-03)

Belgenin yazmadığı ve ancak canlı veriyle anlaşılan üç fark. Üçü de tahmin
yerine ölçümle bulundu: yanıt çözümlenemediğinde ÜST DÜZEY ALAN ADLARINI
(değerleri değil) hata mesajına yazan bir tanılama eklendi.

### 1 · Hepsiburada kapalı durum uçları zarflı dönüyor

`/packages` düz dizi döndürürken `/shipped`, `/delivered` ve `/undelivered`
sayfalama zarfı döndürüyor:

```
/packages    ->  [ {...}, {...} ]
/shipped     ->  { "items": [...], "limit": 10, "offset": 0,
                   "pageCount": 3, "totalCount": 25 }
```

Tek şekil varsaymak bütün turu düşürüyordu. `hbPaketListesi` kendi
çözümleyicisiyle ikisini de karşılıyor.

### 2 · Kapalı durum uçları KALEMSİZ kayıt döndürüyor

Dönen kayıt şu alanları taşıyor:

```
Id, MerchantId, OrderNumber, OrderNumbers, PackageNumber,
Barcode, DeliveredDate, EtgbNo, HasInvoice
```

Ürün kalemi, müşteri ve adres YOK. Yani bu uçlar "şu paket teslim edildi"
diyor, "şu paket şu ürünlerden oluşuyor" demiyor.

Sonuç: ayrı bir tip (`hbDurumKaydi`) ve ayrı bir yol. Bu uçlar
`*domain.Order` değil `application.PackageStatusReport` üretiyor. Kalem
uydurmak panelde yanlış ürün ve yanlış tutar demekti.

### 3 · Kargodaki paket başka hiçbir uçta görünmüyor

`/packages` yalnız gönderime hazır paketleri döndürüyor. Bizim
sistemimizden geçmemiş bir sipariş (eski sistemde paketlenmiş) hiçbir uçta
tam gövdesiyle gelmiyor.

Seçenek ikiydi: paketi hiç göstermemek ya da bildiği kadarıyla göstermek.
Üçüncü yol seçildi — `domain.NewStatusOnlyPackage` ile **kalemsiz paket**:
panelde paket numarası, kargo kodu ve durumuyla görünüyor, kalem sütunu boş
kalıyor. `NewPackage`'ın kalem kuralı kaldırılmadı; normal yolda kalemsiz
paket hâlâ hata, çünkü oradaki boşluk veri kaybı belirtisi.

**Ölçüm, iki satıcı, Hepsiburada:**

| | Önce | Sonra |
|---|---|---|
| Kargoda | 0 | 2 ve 9 (turlar ilerliyor) |
| Teslim | 0 | 107 ve 245 |

### 4 · Trendyol akış ucunun imleci TUR İÇİNDE tüketiliyor

Belgenin kuralı: `nextCursor` başlatıldığı FİLTREYE bağlı, aynı imleçle
filtre değişirse `400 Bad Request`. Pencerenin üst sınırı her turda
değiştiği için imleci `SyncCursor.State`'e yazıp tura taşımak her seferinde
400 demekti.

Bu yüzden akış tur içinde `hasMore=false` olana kadar tüketiliyor. Tur
yarıda kalırsa imleç kaybolur ama dilim de tamamlanmış sayılmaz; sonraki
tur o dilimi baştan ister (ADR-0019, tekrar işlemek zararsız).

`SyncCursor.State` N11'in statü turunda kullanılmaya devam ediyor.

### 5 · Hepsiburada `/orders` sayfa boyu 10 değil 50

Belge `/orders` için `limit` azamisini 50 veriyor; kod 10 istiyordu. Sonuç
aynı, istek sayısı beş katı.

### 6 · `timespan` parametresi kaldırıldı

Belge "limit + offset YA DA beginDate + endDate" diyor; ikisi alternatif.
Eski kod üçüncü bir parametreyi, `timespan=168`'i de ekliyordu ve o
parametre sonucu SON 7 GÜNE kısıyordu. `beginDate`/`endDate` yolu da
seçilmedi: o ikili 24 saatten uzun aralığı sessizce kırpıyor (`endDate`'i
yok sayıp `beginDate`'e 24 saat ekliyor) — aynı tuzağın başka biçimi.
Yalnız `limit`+`offset` ile sayfalanınca tarih sınırı kalmıyor.

### 7 · Trendyol: akış ucu ile eski ucun karşılaştırması YAPILMADI

Görev 14.7 şunu istiyordu: eski `getShipmentPackages` ucuyla yeni
`orders/stream` ucunun döndürdüğü kayıt sayısı karşılaştırılsın, sonuç buraya
yazılsın, **ancak ondan sonra** eski uç çağrısı kaldırılsın.

Bu sıra tutulmadı. Eski uç çağrısı 14.1–14.3 işlenirken kaldırıldı; iki uç
hiçbir zaman yan yana çalıştırılmadı, dolayısıyla uç-uca sayı karşılaştırması
diye bir ölçüm yok.

Yerine yapılan ölçüm, pazaryeri panelinin kendisiyle karşılaştırma:

| Satıcı / sekme | Bizde | Trendyol panelinde |
|---|---|---|
| Hamile Meyveleri · Kargoda | 13 | 13 |

Panel karşılaştırması uç-uca karşılaştırmadan güçlü bir kanıt, çünkü panel
gerçeğin kendisi; eski uç da kayıp yaşıyor olabilirdi. Ama tek sekmede ve tek
satıcıda yapıldı, "akış ucu hiçbir statüde kayıp yaşamıyor" demeye yetmez.
Görev 14.7 bu yüzden açık bırakıldı.

Aynı tur sırasında ölçülen ve kodda yazılı olan bulgu: statü filtreli çağrı
filtresiz çağrının döndürdüğünün alt kümesiydi; `Cancelled`, `Returned` ve
`UnDelivered` yalnız filtresiz çağrıdan geliyordu. Yani statü listesi eksikti
ve filtresiz çağrı bu eksiği gizliyordu. Filtre kaldırıldı.

### 8 · `UnDelivered` iki pazaryerinde başka şey anlatıyor

Aynı kelime, iki ayrı anlam:

| Pazaryeri | Ne demek | Bizdeki durum |
|---|---|---|
| Trendyol | Teslim DENEMESİ başarısız; paket hâlâ kargo ağında. İade ancak `Returned` ile tamamlanıyor | Kargoda |
| Hepsiburada | `/undelivered` KAPALI bir uç; belge onu `/shipped` ve `/delivered` ile aynı grupta sayıyor. Paket müşteriye ulaşmadı, satıcıya dönüyor | İade |

Trendyol tarafı canlıda yanlış eşlenmişti: `UnDelivered` İade'ye düşürülüyordu
ve Trendyol panelinde Kargoda görünen paket bizde kaybolmuş gibi oluyordu
(12 ≠ 13). Düzeltildikten sonra sayı tuttu.

İki eşlemeyi "tutarlılık" adına birbirine benzetmek ikisinden birini bozar.
Bu yüzden karar adapter'a ait ve gerekçe iki dosyada da yorum olarak yazılı.
Bugünkü canlı tablo bu ayrımı gösteriyor:

| Pazaryeri | İade | Ham durum |
|---|---|---|
| hepsiburada | 1 | `UnDelivered` |
| trendyol | 1 | `Returned` |

### 9 · Hiçbir paket iki sekmede birden görünmüyor (görev 10.3 / 07)

Yapısal güvence: `orders.packages.local_status` **tek** kolon ve
`ck_packages_local_status` kontrolü onu altı değerden birine kilitliyor; liste
sorgusu da `WHERE p.local_status = $N` ile çalışıyor. Bir satırın iki sekmeye
düşmesi şemanın izin verdiği bir şey değil.

Canlı doğrulama (631 paket): sekme sayaçlarının toplamı 631, tekil paket
kimliği sayısı 631. Fark yok.

### 10 · İdefix, PttAVM ve Amazon — üç sorunun cevabı (görev 17.4)

Üç soru bu belgenin "Yeni pazaryeri eklenirken" bölümünde yazılı. Cevaplar
yalnız pazaryerinin kendi geliştirici belgesinden alındı. Belgeden
okunamayan her satır "belgede doğrulanamadı" diye işaretli; uç yolu,
parametre adı ya da sayı tahminle doldurulmadı. Üçüncü taraf kaynaktan gelen
bilgi ayrı yazıldı ve koda alınmaz.

#### İdefix

Resmi belge: <https://developer.idefix.com> (İdefix API Portal).

1. **Kaç uç var?** Okuma tarafında iki uç var; aşama başına ayrı uç yok.
   - `GET https://merchantapi.idefix.com/oms/{vendorId}/list` — bütün
     sevkiyatlar tek uçtan geliyor, aşama `state` parametresiyle süzülüyor.
     Belgedeki `state` değerleri: `created`, `shipment_ready`,
     `shipment_picking`, `shipment_invoiced`, `shipment_cancelled`,
     `shipment_unsupplied`, `shipment_split`, `shipment_in_cargo`,
     `shipment_delivered`, `shipment_undeliver`, `shipment_approved`.
     Kaynak: <https://developer.idefix.com/api/siparis-entegrasyonu/siparislerin-alinmasi>
   - `GET https://merchantapi.idefix.com/oms/{vendorId}/claim-list` — iadeler
     ayrı uçta.
     Kaynak: <https://developer.idefix.com/api/siparis-entegrasyonu/iade-listesi>
   - Bölümdeki diğer sipariş uçları yazma tarafı: statü güncelleme, siparişi
     bölme, kargo kodu bildirme, fatura linki gönderme, teslim bildirimi.
     Bölüm indeksi: <https://developer.idefix.com/api/siparis-entegrasyonu>
2. **Sayfalama nasıl biter?** Sayfa numarası ve sayfa sayısıyla; imleç yok.
   İstekte `page` (öntanımlı `1`) ve `limit` (öntanımlı `10`). Yanıtta
   `totalCount`, `itemCount`, `pageCount`, `currentPage`, `limit`. `pageCount`
   döndüğü için tur `currentPage == pageCount` ile biter. `limit`in üst sınırı
   belgede yazılı değil. Sıralama `sortByField` (`id`, `createAt`, `updateAt`)
   ve `sortDirection` (`asc`, `desc`) ile veriliyor.
3. **Tarih penceresinin sınırı nedir?** Belgede bir sınır yazılı değil.
   Parametreler `startDate`, `endDate` ve `lastUpdatedAt`; biçim örneği
   `2022/09/30 23:59:59`. Doğrulanan şey "sınır yok" değil, **belgenin bir
   sınır yazmadığı**. Taban, adapter yazılırken canlıda ölçülür.

#### PttAVM

Resmi geliştirici portalı var: <https://developers.pttavm.com/tr/siparis-entegrasyonu>
ve <https://developers.pttavm.com/en>. Portal otomatik isteklere Cloudflare
engeliyle `403` dönüyor, sayfa gövdeleri okunamadı; Wayback arşivinde de kaydı
yok. Bu yüzden üç sorunun ikisi cevapsız.

1. **Kaç uç var?** Resmi portalın sipariş entegrasyonu akışında şu adımlar
   listeli: `Kargo Profil`, `Kargo Bilgi Listesi`, `Siparis Detay`,
   `Siparis Kontrol V2`, `Fatura Gönder`. İngilizce sayfada aynı grup
   `Cargo Profile`, `Cargo Information List`, `Order Control`,
   `Order Control V2`, `Send Invoice`. Buradan çıkan tek kesin sonuç: sipariş
   okuma en az iki adım — liste/kontrol ve detay. Uç yolları, istek şemaları
   ve aşama ayrımı **belgede doğrulanamadı** (sayfa gövdesi okunamadı).
2. **Sayfalama nasıl biter?** **Belgede doğrulanamadı.** Sayfa alanı, imleç ya
   da kayıt sayısı hakkında resmi tek satır okunamadı.
3. **Tarih penceresinin sınırı nedir?** **Belgede doğrulanamadı.**

Portal sayfalarının arama motoru özetinden gelen, gövdesi okunamadığı için
**tam doğrulanmamış** iki ayrıntı:

- Sipariş tarafı SOAP Web Services Security ile (kullanıcı adı/şifre)
  doğrulanıyor; kargo tarafı REST ve `Api-Key` + `access-token` başlıkları
  kullanıyor. Kargo tarafında doğrulanan tek örnek `Barkod Oluştur`:
  gövdesinde `orders` dizisi, her öğede `order_id` ve `warehouse_id`.
  Kaynak: <https://developers.pttavm.com/tr/kargo-entegrasyonu/barkod-olustur>
- Yeni jeton yapısı duyuruda var; entegratör yetkisi satıcı panelinden
  (`Hesap Yönetimi > Entegrasyon Bilgileri`) veriliyor.
  Kaynak: <https://developers.pttavm.com/tr/duyurular>

Üçüncü taraf, resmi değil, **koda alınmaz** — kendi aralarında da çelişiyorlar:

- Bir Odoo modülünün açıklaması sipariş çekmeyi `orders/search` ucu ve "en
  fazla 40 gün" penceresi diye, tabanı da `integration-api.pttavm.com` diye
  yazıyor. Kaynak: <https://apps.odoo.com/apps/modules/19.0/rasard_pttavm>,
  üçüncü taraf.
- Bir entegratör sayfası tabanı `https://ws.pttavm.com/api/v1/`, sınırı satıcı
  başına dakikada 40 istek diye yazıyor. Kaynak:
  <https://www.zunapro.com/turkey/tr/pazaryeri/pttavm>, üçüncü taraf.
- İki kaynak aynı şey için iki ayrı alan adı veriyor. `ws.pttavm.com` bu
  araştırma sırasında bağlantıyı reddetti.

Sonuç: PttAVM adapter'ı yazılmadan önce resmi entegrasyon kılavuzu satıcı
panelinden ya da PttAVM destekten istenir. Görev 17.4 bu yüzden açık kaldı.

#### Amazon (Selling Partner API)

İki resmi kaynak kullanıldı: belge sitesi ve Amazon'un kendi yayımladığı API
modelleri. Aşağıdaki parametre adları ve sayılar doğrudan modelden okundu.

| Sürüm | Liste ucu | Model |
|---|---|---|
| v0 | `GET /orders/v0/orders` (`getOrders`) | <https://github.com/amzn/selling-partner-api-models/blob/main/models/orders-api-model/ordersV0.json> |
| 2026-01-01 | `GET /orders/2026-01-01/orders` (`searchOrders`) | <https://github.com/amzn/selling-partner-api-models/blob/main/models/orders-api-model/orders_2026-01-01.json> |

Belge sayfaları: <https://developer-docs.amazon.com/sp-api/docs/orders-api-v0-reference>,
<https://developer-docs.amazon.com/sp-api/reference/searchorders>,
<https://developer-docs.amazon.com/sp-api/docs/orders-api-migration-guide>

1. **Kaç uç var?** Liste tek uç; aşama başına ayrı uç yok. Aşama v0'da
   `OrderStatuses`, 2026-01-01'de `fulfillmentStatuses` parametresiyle
   süzülüyor. v0 `OrderStatuses` değerleri: `PendingAvailability`, `Pending`,
   `Unshipped`, `PartiallyShipped`, `Shipped`, `InvoiceUnconfirmed`,
   `Canceled`, `Unfulfillable`. Listeden sonra detay ayrı uçlardan geliyor —
   v0'da `getOrder`, `getOrderItems`, `getOrderAddress`, `getOrderBuyerInfo`,
   `getOrderItemsBuyerInfo`, `getOrderRegulatedInfo`; 2026-01-01'de yalnız
   `getOrder` ve listede `includedData` parametresi. Yani bir siparişin
   kalemleri v0'da ikinci bir çağrı demek. Yazma uçları ayrı:
   `confirmShipment`, `updateShipmentStatus`, `updateVerificationStatus`.
2. **Sayfalama nasıl biter?** İmleçle. Sayfa sayısı ya da toplam kayıt sayısı
   dönmüyor.
   - v0: istekte `MaxResultsPerPage` ("Value must be 1 - 100. Default 100.")
     ve `NextToken`. Yanıt alanı `NextToken`: "When present and not empty, pass
     this string token in the next request to return the next response page."
     Tur, `NextToken` dönmeyince biter.
   - 2026-01-01: istekte `maxResultsPerPage` (1-100, öntanımlı 100) ve
     `paginationToken`; yanıtta `pagination.nextToken`. Modelin iki ek kuralı:
     son sayfada `pagination` alanı hiç dönmüyor ve **jeton 24 saat sonra
     düşüyor**. Jetonla birlikte diğer bütün parametreler aynı gönderilmek
     zorunda; yalnız `maxResultsPerPage` ve `includedData` değişebiliyor.
3. **Tarih penceresinin sınırı nedir?** Pencere uzunluğuna sınır yok; onun
   yerine üç başka sınır var.
   - `CreatedAfter` ya da `LastUpdatedAfter`'dan **tam biri** zorunlu. İkisi
     birlikte gönderilemiyor: `CreatedAfter` varsa `LastUpdatedAfter` ve
     `LastUpdatedBefore` gönderilemez, tersi de geçerli.
   - `...Before` verilecekse `...After`'dan sonra **ve istek anından en az iki
     dakika önce** olmak zorunda.
   - Veri yaşı: "Orders more than two years old don't show in the API
     response." Japonya ön siparişleri bunun dışında.
     Kaynak: <https://developer-docs.amazon.com/sp-api/docs/orders-api-v0-use-case-guide>
   - v0'da `MarketplaceIds` zorunlu parametre; 2026-01-01'de `marketplaceIds`
     isteğe bağlı.

#### Adapter yazımına etkisi

- İdefix bizdeki Pazarama ve N11 kalıbına uyuyor: tek liste ucu, aşama
  filtresi, sayfa numarası ve `pageCount`. Tarih penceresinin tabanı belgede
  yazılı olmadığı için ADR-0023'ün pencere kuralı önce canlıda ölçülür.
- Amazon imleçli ve imleç 24 saat ömürlü. Yarım kalan tur ertesi güne imleçle
  taşınamaz; kalıcı olarak saklanacak şey `paginationToken` değil tarih
  olmalı. İki yıldan eskisi hiç gelmediği için pencerenin tabanı iki yıl.
- PttAVM için üç sorudan ikisi cevapsız. Adapter sırası geldiğinde ilk iş
  resmi kılavuzu edinmek; üçüncü taraf uç adlarıyla kod yazılmaz.

---

## Sonradan eklendi — Teslim sekmesi pazaryeri paneliyle EŞLEŞMEZ

Görev 17.2 "Trendyol Kargoda ve Teslim sayıları eski sistemle eşleşsin"
diyordu. Kargoda eşleşti. **Teslim eşleşmiyor ve eşleşmesi de beklenmemeli.**
Sebebi bir hata değil, pencere kuralının doğal sonucu.

### Ölçüm

| Pazaryeri | Bizdeki en eski sipariş | Bizdeki sipariş |
|---|---|---|
| hepsiburada | 2026-10-30 (~34 gün) | 386 |
| trendyol | 2026-11-11 (~22 gün) | 237 |

Pazaryeri panellerinde teslim edilmiş sipariş yıllar geriye gidiyor.

### Niçin böyle

Çekme penceresinin başı şuradan geliyor: **imleç ile en eski AÇIK siparişin
tarihinden hangisi daha eskiyse o** (5 dakika çakışma payıyla). Pencere
"bütün geçmiş" değil.

`MaxHistory` bu sınırı belirlemiyor; yalnız **izin verilen azamiyi**
söylüyor:

| Pazaryeri | `MaxHistory` |
|---|---|
| Hepsiburada | 180 gün |
| Trendyol | 180 gün |
| Pazarama | 180 gün |
| N11 | **14 gün** |

Yani açık siparişimiz 20 gün geriye gidiyorsa pencere 20 gün açılıyor, 180
gün değil. Daha eski teslim edilmiş siparişler hiç istenmiyor — istenmesi
için bir sebep de yok, çünkü o siparişlerde yapılacak iş kalmamış.

İlk bağlantıda pazaryeri geçmiş sınırı beyan etmemişse pencere 7 gün
(`ilkBaglantiPenceresi`).

### Bu bir gerileme değil

Kullanıcının eski uygulamasının Teslim sekmesi de pazaryeri paneliyle
uyuşmuyor. Aynı sınır orada da var. Yani 17.2'nin Teslim yarısı **eski
sistemle karşılaştırılarak doğrulanabilir bir ölçüt değil**: iki sistem de
aynı sebepten eksik ve eksiklikleri aynı miktarda olmak zorunda değil (ilk
bağlantı tarihleri farklı).

### Karar gerektiren soru — bu değişikliğin DIŞINDA

Teslim sekmesi ne olmalı?

1. **Bugünkü hâli: çalışma penceresi.** İşi biten sipariş geçmişte kalır,
   geri doldurma yapılmaz. Bedeli: panel satış geçmişi arşivi değil.
2. **Tek seferlik geri doldurma.** Bağlantı kurulduğunda `MaxHistory`
   kadar geriye inilir. Bedeli: Hepsiburada ve Trendyol'da 6 ay,
   **N11'de yalnız 14 gün** — yani arşiv pazaryerine göre farklı derinlikte
   olur ve "tam arşiv" hiçbir zaman olmaz. Üstelik ilk bağlantı binlerce
   isteklik bir tur demek.

Maliyet bazlı fiyatlama satış geçmişi istiyor; o iş geldiğinde bu soru
yeniden açılacak. Bu değişikliğin kapsamında karar verilmiyor.

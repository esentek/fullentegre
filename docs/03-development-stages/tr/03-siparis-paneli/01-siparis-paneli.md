# Sipariş paneli

- **Tarih:** 2026-12-03
- **Ekran:** Sipariş paneli
- **OpenSpec change:** `06-siparis-paneli`

Bu dosya sipariş panelinin **tamamını** anlatır: ekranda ne var, hangi
pazaryeri statüsü bizim hangi durumumuza düşer, hangi işlem pazaryerine
bildirilir, hangi uç ne zaman çağrılır.

Bu dosyada olmayanlar:

- İptal, iade ve kargo firması değiştirme →
  [02-kargo-degistirme-ve-iptal-iade.md](02-kargo-degistirme-ve-iptal-iade.md)
- Kargo etiketi yazdırma, paket bölme → henüz yapılmadı

---

## 1 · Ne istendi

Satıcının pazaryerlerinden gelen siparişlerini tek ekranda toplayan panel.

Temel kural: satıcı **hem pazaryerinin kendi panelini hem bizimkini** sonuna
kadar kullanabilmeli, ikisi birbirini kilitlememeli. Bu yüzden siparişin
bizde ayrı bir yerel durumu var; pazaryerinin durumu üstüne yazılmıyor,
**eşleniyor**.

Satır birimi sipariş değil **paket**. Bir siparişin iki paketi varsa biri
kargoya verilince diğeri etkilenmiyor.

---

## 2 · Ekranın yerleşimi

![Sipariş paneli ekran görüntüsü](ekran-yerlesimi.png)

Ekran altı bölgeden oluşuyor:

| Bölge | Nerede |
|---|---|
| Pazaryeri sütunu | Solda, tam boy |
| Satıcı sekmeleri | Üstte, sağ köşede bekleyen sayacı |
| Yerel durum sekmeleri | Satıcıların altında |
| Toplu işlem şeridi | Listenin üstünde |
| Paket listesi | Ortada |
| Sayfa şeridi | Altta |

**Satıcı sekmeleri.** Bir iş ortağı sisteme **bir pazaryeri
bağlantısıyla** eklendiyse — ya da sonradan o iş ortağına bir pazaryeri
bağlantısı eklendiyse — burada sekme olarak görünür. Bağlantısı olmayan iş
ortağı listede yoktur. Firmanın kendi kaydı her zaman ilk sıradadır.

**Pazaryeri sütunu.** Seçili satıcının bağlantısı kurulmuş
pazaryerleri. Yanındaki sayı **gönderilmeyi bekleyen** paket adedi: Yeni +
Gönderime Hazır. Durum sekmesinden **bağımsızdır** — "bu pazaryerinde kaç
işim kaldı" sorusuna cevap verir, "bu sekmede kaç satır var" sorusuna değil.
Teslim sekmesine geçmek bu sayıları değiştirmez.

**Durum sekmeleri.** Altı yerel durum. Sayaçlar, durum süzgeci yok sayılarak
hesaplanır; Yeni sekmesindeyken Kargoda'nın sayısı da görünür.

**Sağ üst sayaç.** Bütün satıcıların gönderilmeyi bekleyen paket adedi.
Satıcı ve pazaryeri seçiminden bağımsızdır.

**Toplu işlem şeridi.** Seçili satırlara uygulanacak işlemler. Menü
içeriği bulunulan sekmeye göre değişir: Yeni sekmesinde "Toplu Paket
Hazırla", Gönderime Hazır sekmesinde "Toplu Paketi Boz". Yanındaki sayı
süzgece uyan toplam, sağdaki "Canlı" işareti listenin kendiliğinden
tazelendiğini söyler.

**Paket listesi.** Satır birimi **paket**. Pazaryeri durumu sütununda
iki etiket var: üstte pazaryerinin adı, altta o pazaryerindeki **ham
durumun** Türkçe karşılığı. İşlemler sütunundaki düğmeye hangi işlemin
çıkacağına sunucu karar verir; masaüstünde pazaryeri adı geçen hiçbir koşul
yoktur.

**Sayfalama.** Sayfalama veritabanı tarafında yapılır (`limit`/`offset`).
Sayfa başına 20 / 50 / 100; öntanımlı 50, sunucu tavanı 200. Toplam sayı
ayrı bir sorgudan gelir — dönen satır sayısı kaç sayfa olduğunu söylemez.
Sekme, satıcı, pazaryeri ya da süzgeç değişince ilk sayfaya dönülür ve
seçim temizlenir. Toplu işlem **yalnız o sayfadaki** satırlara uygulanır.

---

## 3 · FullEntegre sipariş paneli statüleri

Her bir pazaryerinin kendi sipariş panelindeki sipariş statüleri farklıdır.
Her bir pazaryerinin sipariş panelindeki statülerini bizim sisteme uygulamak
yerine, tüm bunları kapsayacak — yani tüm pazaryerlerindeki sipariş
panellerinin tüm statülerinin her birine denk gelecek — **ortak bir yerel
statü kümesi** oluşturuldu. Bunlar:

| Durum | Ne demek | Nasıl girilir |
|---|---|---|
| **Yeni** | Pazaryerinde sipariş var, bizde henüz hazırlanmadı | Çekme turu |
| **Gönderime Hazır** | Yeni statüsündeki paketi gönderime hazıra çektik | **Yalnız kullanıcı elle** |
| **Kargoda** | Kargocu paketi okuttu | Çekme turu |
| **Teslim** | Müşteriye ulaştı | Çekme turu |
| İptal | — | Çekme turu (kapsam dışı) |
| İade | — | Çekme turu (kapsam dışı) |

Gönderime Hazır'ın bir nüansı var; bölüm 5'te açıklanıyor.

**Geçiş kuralları.** Kargodaki paket hazırlığa geri dönmez. Teslim edilen
paket yeniden hazırlanmaz. İptal ve iade son durumdur.

---

## 4 · Pazaryeri statüleri — panel ve API karşılığı

Her pazaryerinin hem ön panelinde hem arka API'sinde statüleri farklıdır.
Aşağıdaki tablolar o eşlemeyi tutar.

**Bizim Yeni durumumuz, pazaryerinin iki kovasını birden karşılar:**

| Pazaryeri | "yeni" kovası | "gönderime hazır" kovası |
|---|---|---|
| Trendyol | Yeni | İşleme Alındı |
| Hepsiburada | Paketlenecek | Gönderime Hazır |
| N11 | Yeni | Onaylandı |
| Pazarama | Siparişiniz Alındı | Siparişiniz Hazırlanıyor |

Bu kural, en baştaki kuraldan geliyor: **satıcı hem bizim sistemimizi hem
pazaryerinin kendi panelini sonuna kadar kullanabilmeli.** Satıcı siparişi
pazaryeri panelinden hazırlarsa bizim panelimiz bozulmamalı, tersi de öyle.

Bazı entegratörler bunun yerine *"statüyü pazaryerinden değiştirmeyin,
yalnız bizim panelimizi kullanın"* diyor. Biz öyle yapmıyoruz.

### 4.1 Trendyol

| Satıcı panelinde | API statüsü | Bizde |
|---|---|---|
| Yeni | `Created` | **Yeni** |
| İşleme Alındı | `Picking` | **Yeni** |
| Faturalandı | `Invoiced` | **Yeni** |
| Taşıma Durumunda | `Shipped` | **Kargoda** |
| Teslimat Noktasında | `AtCollectionPoint` | **Kargoda** |
| Teslim Edilemedi | `UnDelivered` | **Kargoda** |
| Teslim Edildi | `Delivered` | Teslim |
| İptal | `Cancelled`, `UnSupplied` | İptal |
| İade | `Returned` | İade |
| (bölünmüş eski paket) | `UnPacked` | İptal |
| Ödeme bekliyor | `Awaiting`, `Verified` | **ALINMIYOR** |

Üç not:

- **`Invoiced` (Faturalandı) bizde Yeni'dir** ve bu doğrudur. Trendyol'un
  belgesi: *"Invoiced statüsü beslediğiniz an Trendyol panelinde 'Sipariş
  İşleme Alınmıştır' ifadesi gözükecektir."* Yani fatura kesmek kargoya
  verme değil, hazırlığın bir ara adımı — paket hâlâ rafta. `Picking` ile
  aynı kovadadır.

  `Awaiting` ile karıştırılmamalı: orada **ödeme onaylanmamıştır**, sipariş
  henüz gerçek değildir. `Invoiced`'da sipariş gerçek, ödeme alınmış,
  yalnız fatura da kesilmiştir.
- `UnDelivered` **iade değil.** Belge: *"Returned — müşteriye ulaşmayan
  siparişin tedarikçiye geri döndüğü bilgisidir."* Yani teslim edilemeyen
  paket hâlâ kargo ağında; iade ancak satıcıya ulaşınca tamamlanıyor.
- `Awaiting` / `Verified` **hiç alınmıyor.** Belge: *"ödeme onayından
  bekleyen siparişler. Bu statüdeki siparişler 'Created' statüsüne geçene
  kadar herhangi bir işlem yapmamanız gerekmektedir."* Bu aşamada paket
  numarası, kargo kodu ve taşıyıcı adı da gelmiyor.

### 4.2 Hepsiburada

| Satıcı panelinde | API statüsü / ucu | Bizde |
|---|---|---|
| Paketlenecek | `Open` | **Yeni** |
| Gönderime Hazır | `Packaged`, `ReadyToShip` | **Yeni** |
| Paketi Bozuldu | `Unpacked` | **Yeni** |
| Kargoda | `/packages/.../shipped` ucu | **Kargoda** |
| Teslim Edildi | `/packages/.../delivered` ucu | Teslim |
| Teslim Edilemedi | `/packages/.../undelivered` ucu | İade |
| İptal | `CancelledByCustomer/Merchant/Sap` | İptal |

#### "Durum gövdede değil uçta" ne demek

Diğer pazaryerlerinde bir paketi çekince gövdesinde `status: "Shipped"`
gibi bir alan gelir — paketin durumunu **paketin kendisi söyler**.

Hepsiburada'da öyle değil. Kargodaki paketleri öğrenmek için ayrı bir
adrese gidilir:

```
/packages/merchantid/{m}            → gönderime hazır paketler
/packages/merchantid/{m}/shipped    → kargodakiler
/packages/merchantid/{m}/delivered  → teslim edilenler
```

Dönen kayıtta durum alanı yoktur. "Bu paket kargoda" bilgisi, kaydın
içinde değil **hangi adresten geldiğinde** saklıdır. `/shipped` adresinden
gelen her paket kargodadır.

Pratikteki sonucu: dört ayrı çağrı yapmak zorundayız. Biri atlanırsa o
kovadaki paketler panelde **hiç görünmez**. Nitekim öyle oldu — üç kapalı
uç çağrılmadığı için bütün satıcılarda Kargoda sekmesi boştu.

#### Kargo ve teslim uçları paketin tamamını vermez

O üç uçtan dönen kayıt şunları taşır:

```
PackageNumber · OrderNumber · Barcode · DeliveredDate
```

**Ürün kalemi, müşteri adı ve adres yok.** Yani uç "şu paket teslim edildi"
der, "şu paket şu ürünlerden oluşuyor" demez.

Bu yüzden o paketler bizde önce **kalemsiz** doğar: panelde paket numarası
ve kargo koduyla görünür, ürün sütunu boş kalır. Ürün bilgisi ayrıca sipariş
numarasıyla ayrıntı ucundan çekilip tamamlanır. Kalem uydurmak panelde
yanlış ürün ve yanlış tutar demekti.

#### `Unpacked` neden "canlı" paket

Hepsiburada'da bir paketi bozduğunuzda (Paketi Boz) paket ortadan kalkar ama
**sipariş durmaya devam eder**: içindeki kalemler tekrar "Ödemesi
Tamamlanmış Siparişler" listesine düşer ve yeniden paketlenmeyi bekler.

Yani `Unpacked` = "bu sipariş hâlâ işini bekliyor" demek. Bizde **Yeni**
durumuna düşer.

Trendyol ve N11'de aynı kelime **tam tersini** anlatır: orada `UnPacked`,
bölünmüş bir paketin geriye kalan boş kabuğudur. Yerine yeni paketler
doğmuştur, o kabuk ölüdür. Bizde **İptal**'e düşer.

Aynı kelime, iki zıt anlam. Eşleme bu yüzden ortak bir tabloda tutulamaz;
her pazaryerinin kendi kodunda yaşar.

### 4.3 N11

| Satıcı panelinde | API statüsü | Bizde |
|---|---|---|
| Yeni | `New` (SOAP), `Created` (REST) | **Yeni** |
| Yeni, termini geçmiş | `LATE_SHIPMENT` | **Yeni** |
| Onaylandı | `Approved`, `Picking`, `Accepted` | **Yeni** |
| Kargolandı | `Shipped` | **Kargoda** |
| Teslim Noktasında | `Shipped` + `deliveryAddressType` | **Kargoda** |
| Teslim Edildi | `Delivered`, `Completed` | Teslim |
| İptal | `Cancelled`, `Rejected`, `UnSupplied` | İptal |
| İade | `Claimed`, `Returned` | İade |
| (bölünmüş eski kabuk) | `Unpacked` | İptal |

#### N11 iki ayrı servisle çalışıyor

Tek bir uç yetmiyor, ikisi birden gerekiyor:

| Servis | Ne veriyor |
|---|---|
| SOAP `DetailedOrderList` | Siparişin ayrıntısı: müşteri, kalemler, tutarlar |
| REST paket listesi | Paket numarası ve kargo takip bilgisi |

Aynı sipariş ikisinde de varsa SOAP satırı korunur; REST yalnız paket
numarasını ve kargo kodunu tamamlar.

#### Her turda tek statü sorulabiliyor

N11'in SOAP ucu üst üste çağrılınca *"detailedOrders belli süre
aralıklarıyla güncellenebilir"* hatası veriyor ve **bütün turu** reddediyor.
Üstelik bir çağrıda yalnız bir statü sorulabiliyor.

Bu yüzden statüler **sırayla** dolaşılıyor: her turda bir tane, imleç
sıradakini hatırlıyor. İki çağrı arasında yaklaşık 20 saniye geçmesi
gerekiyor.

Liste açık durumlar önde olacak şekilde sıralı — panelde en çok izlenenler
en erken sorulsun diye:

```
New → LATE_SHIPMENT → Approved → Shipped → Delivered → Completed → Rejected → Claimed
```

`LATE_SHIPMENT` atlanamaz: termini geçmiş **yeni** sipariş bu statüye
düşüyor ve artık `New` sorgusundan gelmiyor. Listede olmadığı sürece o
siparişler panelde hiç görünmüyordu — hem de en acil olanlar.

#### Teslimat noktası N11'de ayrı statü değil

Paket statüsü yine `Shipped`'dir. Ayırt eden şey `deliveryAddressType`
alanının `KTN`, `EASYPOINT` ya da `PUP` olması. O tipte ve `Shipped` iken
N11 panelinde "Teslim Noktasında" yazar; bizde **Kargoda**'dır — paket
gerçekten yolda.

### 4.4 Pazarama

| Satıcı panelinde | Kod | Bizde |
|---|---|---|
| Siparişiniz Alındı | `3` | **Yeni** |
| Siparişiniz Hazırlanıyor | `12` | **Yeni** |
| Siparişiniz Mağazada | `16` | **Yeni** |
| İptal Süreci Başlatıldı | `18` | **Yeni** |
| Kargoya Verildi | `5` | **Kargoda** |
| Teslimat Noktasında | `19` | **Kargoda** |
| Teslim Edildi | `11` | Teslim |
| İade Reddedildi | `9` | Teslim |
| İptal, Tedarik Edilemedi, Teslim Edilemedi | `6`, `13`, `14` | İptal |
| İade süreci / onaylandı / edildi | `7`, `8`, `10` | İade |

#### Pazarama'da statüler sayıdır

Diğer pazaryerleri `Shipped`, `Delivered` gibi adlar gönderirken Pazarama
sayı gönderiyor: `3`, `5`, `11`. Panelde yazan Türkçe karşılığı biz
tutuyoruz.

#### `12` hem hazırlık hem kapı

Pazarama'da hazırlık yalnız bir durum değişikliği değil — **kargo kartı
ancak sipariş `12`'ye alındıktan sonra açılabiliyor.** Bu yüzden "Paketi
Hazırla" pazaryerine bildirilmek zorunda.

Geri dönüşü yok: `12`'den `3`'e dönülemiyor, yani paket bozulamıyor. Düğme
hiç çizilmiyor.

Dahası hazırlık masum değil. `12`'ye alınıp kargoya verilmeyen sipariş için
Pazarama **otomatik iade süreci** başlatıyor ve satıcı puanı düşüyor. Onay
kutusu bunu kullanıcıya söylüyor.

#### `14` (Teslim Edilemedi) burada SON durum

Belgesi şunu yazıyor: dijital teslimat ürünlerinde sipariş `12`'den sonra
**kargo adımları atlanarak** doğrudan `11` (Teslim Edildi) ya da `14`
(Teslim Edilemedi) durumuna alınır.

Yani `14`, akışın bittiği yer. Trendyol'daki `UnDelivered` ile **aynı
kelime, zıt anlam**: orada paket hâlâ kargo ağında geri dönüyor, burada
süreç kapanmış.

---

## 5 · Panel Bilgi Tablosu — pazaryerlerinin davranış farkları

Bu tablo kodda `application.Capabilities` olarak yaşıyor ve **iki şeyi
birden** sürüyor: hangi düğmenin görüneceğini, ve yerel durumun pazaryerine
bağlı olup olmadığını. Masaüstünde hiçbir koşulda pazaryeri adı geçmiyor.

| | Trendyol | Hepsiburada | N11 | Pazarama |
|---|---|---|---|---|
| **Paketi Hazırla pazaryerine bildirilir mi** | Hayır | **Evet** | **Evet** | **Evet** |
| Bildirimdeki karşılığı | — | `Packaged` | `Approved` | `12` |
| **Paketi Boz var mı** | **Evet** | **Evet** | Hayır | Hayır |
| Bozma bildirilir mi | Hayır | **Evet** | — | — |
| Bozunca kargo kodu gider mi | Hayır | **Evet** | — | — |
| Kargo kodu "yeni"de gelir mi | **Evet** | Hayır | **Evet** | **Evet** |
| Geriye dönük sorgu sınırı | 180 gün | 180 gün | **14 gün** | 180 gün |
| Tek istekte en uzun aralık | 14 gün | sınırsız* | 14 gün | 1 ay |

\* Hepsiburada paket uçları `limit`+`offset` ile baştan sona geziliyor;
tarih sınırı isteğin kendisinden gelmiyor.

**Bunun pratikteki anlamı:**

- **Trendyol** — kargo kodu sipariş düşer düşmez geliyor. "Paketi Hazırla"
  tamamen **bizim kaydımız**; Trendyol'a istek atılmıyor. "Paketi Boz" da
  öyle. İkisi de anında, hatasız olmalı.
- **Hepsiburada** — kargo kodu gelmiyor. "Paketi Hazırla" **zorunlu olarak**
  pazaryerine gidiyor; paket orada oluşuyor ve kodu o zaman alıyoruz.
  "Paketi Boz" da gidiyor ve **kargo kodunu geçersizleştiriyor** — kullanıcı
  onay kutusunda uyarılıyor.
- **N11** — kargo kodu gelse bile siparişin panelde "Onaylandı"ya çekilmesi
  gerekiyor, bu yüzden hazırlık bildiriliyor. Hazırlanan paket **bozulamıyor**;
  düğme hiç çizilmiyor.
- **Pazarama** — hazırlık siparişi `12`'ye alıyor ve kargo kartı ancak ondan
  sonra açılabiliyor. `12`'den `3`'e dönüş yok, bozma yok. Ayrıca hazırlanıp
  kargoya verilmeyen sipariş için Pazarama **otomatik iade** başlatıyor ve
  satıcı puanı düşüyor; onay kutusu bunu söylüyor.

### Bozulamaz kural

> Pazaryerinin **gönderime hazır** siparişi bizde **Yeni** durabilir.
> Pazaryerinin **paketlenecek** siparişi bizde **Gönderime Hazır**
> **bulunamaz.**

İkinci yön imkânsız çünkü hazırlık bildirimi başarısız olursa yerel durum
hiç değişmiyor — kullanıcıya yalan söylenmiyor. Bildirim başarılıysa
pazaryerinin durumu bir sonraki tur beklenmeden yazılıyor, yoksa panelde
"bizde gönderime hazır, pazaryerinde paketlenecek" gibi imkânsız bir çift
kalıyordu.

Pazaryeri zaten hazırlamışsa istek **atılmıyor** ve onay kutusu
**çıkmıyor**: orada değişecek bir şey yok. Kararı sunucu veriyor
(`prepare_notifies`), masaüstü ona bakıyor; ikisi ayrışırsa kullanıcı onay
verdiği işlemden başkasını almış olurdu.

---

## 6 · Çekme turu

İki zamanlayıcı işi var, ikisi de aynı handler'ı çağırıyor; fark yalnız
pencerede.

| İş | Aralık | Penceresi |
|---|---|---|
| Açık sipariş turu | **10 sn** | İmleçten; en eski açık siparişimize kadar iner |
| Kapalı sipariş turu | **60 sn** | Aynı, ama açık siparişimiz yoksa **istek atmaz** |

**Pencere üç dayanaktan en erkeni:**

```
  imlec        ->  "en son buraya kadar gelmistim"
  en eski acik ->  "bu siparisin akibetini hala bilmiyorum"
  ilk baglanti ->  ikisi de yoksa pazaryerinin izin verdigi gecmis
```

İmleçle yetinilmiyor: imleç dün akşama kadar gelmiş olabilir ama üç
haftalık açık siparişimiz duruyorsa onun akıbeti sorulmadan tur tamamlanmış
sayılmaz. Pencere başı 5 dakika geriye çekiliyor — imleci yazdığımız an ile
pazaryerinin siparişi listeye koyduğu an aynı değil.

**Uzun pencere dilimlere bölünüyor** (Hepsiburada 24 saat, Trendyol 14 gün,
Pazarama 1 ay) ve **imleç yalnız tamamlanan dilimin sonuna** ilerliyor.
Üçüncü dilimde hata olursa imleç ikincinin sonunda kalır, ilk ikisinin
siparişleri yazılmış olur, sonraki tur üçüncüden devam eder.

### Hangi uç çağrılıyor

| Pazaryeri | Uç | Not |
|---|---|---|
| Trendyol | `GET /integration/order/sellers/{id}/orders/stream` | İmleç tabanlı, **statü filtresi yok** |
| Hepsiburada | `/orders/merchantid/{m}` | Paketlenmemiş kalemler, `limit` azami 50 |
| | `/packages/merchantid/{m}` | Gönderime hazır paketler, `limit` azami 10 |
| | `.../shipped`, `.../delivered`, `.../undelivered` | Kapalı durumlar |
| | `/orders/merchantid/{m}/ordernumber/{no}` | Kalemsiz paketlerin ürünü ve tarihi |
| N11 | SOAP `DetailedOrderList` | Turda tek statü |
| | REST paket listesi | Paket numarası ve kargo takibi |
| Pazarama | `POST /order/getOrdersForApi` | Sayfa döngüsü, `pageSize` 200 |

**Trendyol'da statü filtresi yok.** Filtre tutulduğu sürece bir statüyü
yazmayı unutmak sessiz veri kaybı demek — canlıda `Cancelled`, `Returned` ve
`UnDelivered` listede yoktu. Statüsüz tek çağrı her statüyü kapsıyor.

---

## 7 · Sunucu kapalı kaldığında

Bilgisayar bir hafta kapalı kalıp açıldığında pazaryerlerindeki durum bizde
de görünmeli.

Mekanizma: pencere imleçten **ve** en eski açık siparişimizden türüyor. İki
hafta kapalı kalan sunucunun imleci iki hafta eskidir; pencere o kadar
açılır, adapter dilimlere böler ve turlara yayarak kapatır. Takvime değil
**kendi defterimize** bağlı olduğu için boşluk atlanmıyor.

**Kapalıyken yaşanan ara adımlar görülmez.** Sipariş kapalıyken düşüp
kargoya verildiyse açılışta doğrudan **Kargoda** olarak görünür; Yeni ve
Gönderime Hazır aşamalarından geçmiş gibi bir kayıt oluşmaz. Bu kayıp değil,
**gözlemlenmemiş geçmiştir** — pazaryeri o ara adımları geriye dönük
vermiyor.

Hepsiburada'nın kargo ve teslim uçlarından gelen, bizim hiç görmediğimiz
paketler **kalemsiz** doğuyor; panelde paket numarası ve kargo koduyla
görünüyor, ürün bilgisi ayrıntı ucundan tur başına 10 sipariş olacak şekilde
tamamlanıyor. Tamamlanan bir daha sorulmuyor, iş kendiliğinden bitiyor.

---

## 8 · Hangi işlemler var

| İşlem | Nerede görünür | Ne yapar |
|---|---|---|
| **Paketi Hazırla** | Yalnız Yeni durumundaki pakette | Yerel durumu Gönderime Hazır yapar; pazaryeri gerektiriyorsa bildirir |
| **Paketi Boz** | Yalnız Gönderime Hazır'da, destekleyen pazaryerinde | Yerel durumu Yeni'ye çeker |
| **Toplu Paket Hazırla / Boz** | Toplu İşlemler menüsü | Seçili satırlara sırayla uygular; biri patlarsa diğerleri devam eder |
| **Sipariş Detayları** | Her satırda | Paketin tam kaydını açar |
| **Panel Bilgi Tablosu** | Üst çubuk | Bölüm 5'teki tabloyu gösterir |
| **Kargo Firmasını Değiştir** | Yeni ve Gönderime Hazır'da, destekleyen pazaryerinde | Taşıyıcıyı pazaryerinde değiştirir → [02](02-kargo-degistirme-ve-iptal-iade.md) |
| **Toplu Kargo Firması Değiştir** | Toplu İşlemler menüsü | Her pazaryeri için ayrı firma seçimi sunar → [02](02-kargo-degistirme-ve-iptal-iade.md) |
| Kargo etiketi, paket bölme | — | **Henüz yok** |

Durum değiştiren işlem **beyanı olmayan** pazaryerinde hiç sunulmaz.

---

## 9 · Context ve kod

| | |
|---|---|
| Context | `Order Management` · `Sales Platform Accounts` · `Business Partners` |
| Aggregate | `Order`, `Package`, `OrderLine` |
| Value object | `LocalStatus`, `MarketplaceView`, `FulfillmentModel`, `SyncWindow` |
| Şema ve tablo | `orders.orders`, `orders.packages`, `orders.order_lines`, `orders.sync_cursors` |
| Mekanizma | zamanlayıcı · imleç · devre kesici · hız sınırı · migration |

---

## 10 · Uygulanan kararlar

- [ADR-0005](../../../02-architecture/adr/tr/0005-katmanlar.md) katmanlar
- [ADR-0006](../../../02-architecture/adr/tr/0006-port-yerlesimi.md) port yerleşimi
- [ADR-0019](../../../02-architecture/adr/tr/0019-idempotency.md) tekrar işlemek zararsız
- [ADR-0023](../../../02-architecture/adr/tr/0023-senkronizasyon.md) senkronizasyon
- [ADR-0036](../../../02-architecture/adr/tr/0036-guvenlik-tabani.md) kayıt sahipliği
- [ADR-0037](../../../02-architecture/adr/tr/0037-kod-ve-belge-dili.md) kod ve belge dili
- [ADR-0040](../../../02-architecture/adr/tr/0040-use-case-yerlesimi.md) use case yerleşimi

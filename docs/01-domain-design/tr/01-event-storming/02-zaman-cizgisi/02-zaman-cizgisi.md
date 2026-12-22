# 02 · Zaman çizgisi

> Aşama 2 · **Son güncelleme:** 23 Kasım 2026

Aşama 1'de dokuz akış ayrı ayrı döküldü. Her akış kendi içinde tutarlıydı ama hiçbiri
diğerini görmüyordu. Bu adımın işi o dokuz dökümü **tek yüzeye** taşımak: olayları zaman
sırasına dizmek, aynı olayın birden fazla akışta geçtiği yerleri eşleştirmek ve hiçbir akışın
doldurmadığı boşlukları görünür kılmak.

Burada karar verilmez. Küme kurmak, pivotal olay seçmek ve sınır önermek aşama 3'ün işi.

**Kurallar:**

- Olay adları tek yüzeyde yeniden gözden geçirildi. Aynı iş her yerde aynı kelimeyle yazılır;
  aktör, yer ve koşul olay adında geçmez; bir satır bir olaydır.
- Aynı olay birden çok yoldan geliyorsa tek adla, birden fazla yerde durur. Tekrarın kendisi
  bilgi taşıyor.
- `Kim` sütunu olayı doğuran tarafı gösterir: `biz` dışındaki her satır firmanın
  kontrolünde olmayan bir olaydır.

**305 olay.**

---

## Çizgi tek değil, iki

Olaylar tek bir sıraya dizilmeye çalışıldığında oturmadı. Sebebi şu: işte **birbirinden
bağımsız hızda ilerleyen iki zaman** var.

**Ürün çizgisi** ürün başına bir kez işler ve uzundur: ürün ortaya çıkar, satış kanallarında
listelenir, pazaryerinde yaşamaya başlar. Haftalar sürebilir.

**Sipariş çizgisi** her sipariş için baştan işler ve kısadır: sipariş düşer, görülür,
hazırlanır, çıkar, kapanır. Saatler sürer, günde onlarca kez tekrarlanır.

İki çizgi iki yerde kesişiyor — ve dökümdeki sıkıntıların çoğu tam o kesişmelerde duruyor.

```mermaid
flowchart LR
  subgraph U["ÜRÜN ÇİZGİSİ · ürün başına bir kez"]
    direction TB
    UA["<b>ürün var oluyor</b><br/>al-sat · bileşenli · yarı mamulden üretim"]
    UB["<b>dropshipping'de ürün var olmuyor</b><br/>haberi geliyor"]
    UC["<b>satış kanallarında listeleniyor</b><br/>pazaryeri · satıcılar · web sitesi"]
    UD["<b>pazaryerinde yaşıyor</b><br/>onay · revize · kapatma · güncelleme"]
    UA --> UC
    UB --> UC
    UC --> UD
  end

  subgraph S["SİPARİŞ ÇİZGİSİ · her siparişte baştan"]
    direction TB
    SA["<b>pazaryeri ve web sitesi</b><br/>doğuyor · görülüyor · hazırlanıyor · çıkıyor"]
    SB["<b>dropshipping · satıcının paneli</b><br/>hazırlık dışarıda"]
    SC["<b>toptan · perakende</b>"]
    SD["<b>fatura · sapmalar</b>"]
    SA --> SD
    SB --> SD
    SC --> SD
  end

  K1(["<b>KESİŞME · STOK</b><br/>giriş de çıkış da hiçbir yere yazılmıyor"])
  K2(["<b>KESİŞME · TARAFLAR</b><br/>tek kayıt dışarıda, fatura entegrasyonunda"])

  UD --- K1
  SA --- K1
  UC --- K2
  SC --- K2
```

---

# Ürün çizgisi

## Ürün var oluyor

Firmanın kendi ürünü için. `Ürün tipi belirlendi` bir çatallanma noktası: ondan sonrası üç
ayrı yol, art arda değil yan yana. Üç dal da aynı iki olayla kapanıyor.

### Ortak başlangıç

| Olay | Kim |
|---|---|
| Ürün fikri ortaya çıktı | biz |
| Ar-Ge çalışması yapıldı | biz |

### Dal A · Al-sat

| Olay | Kim |
|---|---|
| Ürün tipi al-sat olarak belirlendi | biz |
| Ürün tedarikçiden alındı | biz |
| Tedarikçi fatura ve belge gönderdi | tedarikçi |
| Fatura, fatura entegrasyonunda kaydoldu | fatura entegrasyonu |
| Ürün dükkana geldi, rafa kondu | biz |
| Ürün satışa hazır hâle geldi ve stoklandı | biz |
| Ürünün stok girişi hiçbir yere yazılmadı | biz |

### Dal B · Bileşenli

| Olay | Kim |
|---|---|
| Ürün tipi bileşenli olarak belirlendi | biz |
| Bileşenler tedarikçiden alındı | biz |
| Tedarikçi fatura ve belge gönderdi | tedarikçi |
| Fatura, fatura entegrasyonunda kaydoldu | fatura entegrasyonu |
| Bileşenler rafa kondu | biz |
| Bileşen listesi akılda tutuldu | biz |
| Bileşenlerin stok girişi hiçbir yere yazılmadı | biz |
| Bileşenlerin stok çıkışı hiçbir yere yazılmadı | biz |
| Ürün satışa hazır hâle geldi ve stoklandı | biz |
| Ürünün stok girişi hiçbir yere yazılmadı | biz |

### Dal C · Yarı mamulden üretim

| Olay | Kim |
|---|---|
| Ürün tipi yarı mamulden üretim olarak belirlendi | biz |
| Yarı mamul tedarikçiden alındı | biz |
| Tedarikçi fatura ve belge gönderdi | tedarikçi |
| Fatura, fatura entegrasyonunda kaydoldu | fatura entegrasyonu |
| Yarı mamulün stok girişi hiçbir yere yazılmadı | biz |
| Yarı mamul işlenmek üzere dışarı gönderildi | biz |
| Yarı mamulün stok çıkışı hiçbir yere yazılmadı | biz |
| Kaç adet geleceği baştan bilinmedi | biz |
| Yarı mamul işlendi | fasoncu |
| Fasonda fire oluştu | fasoncu |
| İşlenmiş ürün geri geldi | fasoncu |
| Fason iş hiçbir yere kaydedilmedi | biz |
| Ürün satışa hazır hâle geldi ve stoklandı | biz |
| Ürünün stok girişi hiçbir yere yazılmadı | biz |

**Not.** Hazır ürünün stok çıkışı burada yok: ürün sipariş gelince çıkıyor, o yüzden sipariş
çizgisine ait. Bileşenin ve yarı mamulün çıkışı burada, çünkü ikisi de satıştan önce oluyor.
`Ürün siparişe hazırlandı` da burada yok — sipariş geldikçe hazırlama sipariş çizgisinde.

## Dropshipping'de ürün var olmuyor, haberi geliyor

Önceki bloğun karşılığı değil, yerine geçeni. Ürün firmada hiç bulunmuyor; çizgiye giren şey ürün
değil, ürünün bildirimi. Bu yüzden blokta tek bir stok satırı yok.

| Olay | Kim |
|---|---|
| Tedarikçi ürün kataloğunu XML olarak yayınladı | tedarikçi |
| Tedarikçiyle bayilik anlaşması yapıldı | biz |
| Tedarikçiye dönemsel ücret ödendi | biz |
| Tedarikçi bayiye özel XML linki tanımladı | tedarikçi |
| XML linki alındı | biz |
| XML'den ürün listesi geldi | tedarikçi |
| Tedarikçiyle çalışmaktan vazgeçildi | biz |

## Ürün satış kanallarında listeleniyor

Ürün bu bloğa girerken zaten satılabilir; burada olan şey satış kanallarında listelenmesi.
Üç dal var ve uzunlukları eşit değil.

### Ortak · İçerik hazırlığı

| Olay | Kim |
|---|---|
| Ürün görselleri hazırlandı | biz |
| Ürün videosu hazırlandı | biz |
| Kullanım kılavuzu hazırlandı | biz |
| Hazırlanan içerik bir dosyada toplandı | biz |

### Dal A · Satıcılar listeliyor

| Olay | Kim |
|---|---|
| Ürün bilgileri satıcılara gönderildi | biz |
| Ürün satıcının pazaryerlerine yüklendi | satıcı |

### Dal B · Kendi hesaplarımıza listeliyoruz

| Olay | Kim |
|---|---|
| Pazaryeri paneline girildi | biz |
| Ürün adı, açıklaması, görseli girildi | biz |
| Barkod ve kod alanları girildi | biz |
| Kategori seçildi | biz |
| Pazaryeri kategorinin özellik listesini döndürdü | pazaryeri |
| Özellikler seçildi | biz |
| Fiyat girildi | biz |
| Ürün onaya gönderildi | biz |
| Aynı işlem diğer pazaryerinde baştan tekrarlandı | biz |

### Dal C · Web sitesine listeliyoruz

| Olay | Kim |
|---|---|
| Site paneline girildi | biz |
| Ürün adı, açıklaması, görselleri girildi | biz |
| Stok kodu ve barkod girildi | biz |
| Kategori seçildi | biz |
| Yeni kategori oluşturuldu | biz |
| Marka seçildi | biz |
| Yeni marka eklendi | biz |
| Ürün özellikleri ve ek özellikler girildi | biz |
| Varyantlar girildi | biz |
| Fiyat, indirimsiz ve indirimli fiyat girildi | biz |
| Stok adedi girildi | biz |
| SEO bilgileri ve kişisel etiketler girildi | biz |
| Ürünün listeleneceği vitrin seçildi | biz |
| Ürün durumu seçildi | biz |

**Not.** Dal A iki satır, çünkü satıcıların ürünü nasıl ve ne zaman yüklediğini görmüyoruz;
bilgi eksikliği değil, erişim eksikliği. Dal C uzun, çünkü site pazaryerinde olmayan alanlar
istiyor: SEO, vitrin, kişisel etiket, indirimsiz/indirimli fiyat ayrımı.

**Pazaryeri ile sitenin üç keskin farkı:**

| Konu | Pazaryeri | Web sitesi |
|---|---|---|
| Kategori | Hazır ağaçtan seçiliyor, pazaryeri zorunlu özellik listesi döndürüyor | Yoksa oluşturuluyor; ağacın sahibi firma. Marka da yoksa ekleniyor |
| Onay | Ürün onaya gönderiliyor, reddedilebiliyor | Onay süreci yok; ürün durumu seçildiği an yayında |
| Varyant | Kullanılmıyor, her varyant ayrı ürün olarak açılıyor | Kullanılıyor, çünkü yapı firmanın kontrolünde |

Birinci satır şunu söylüyor: kategori eşleştirmenin maliyeti **yalnızca pazaryeri tarafında
var.** Aynı ürün sitede tek seferde, pazaryerinde her pazaryeri için baştan listeleniyor.

## Ürün pazaryerinde yaşıyor

Onay ve kapatma tarafı burada genelleştirilmiştir. Bazı pazaryerleri onay sürecini gösteriyor,
bazıları hiç göstermiyor; kapatılan ürünün bir kısmı düzeltilip yeniden gönderilebiliyor, bir
kısmı hiç satışa açılamıyor; satıştan çıkarma için kullanılan statüler de aynı değil. Hangi
pazaryerinin tam olarak nasıl davrandığı pazaryeri sınırı çalışılırken ele alınacak.

### Ortak

| Olay | Kim |
|---|---|
| Ürün onay sürecine girdi | pazaryeri |
| Pazaryeri ürünü inceledi | pazaryeri |
| Onay durumu paneller arası gezilerek takip edildi | biz |

### Dal 1 · Onaylandı

| Olay | Kim |
|---|---|
| Ürün onaylandı | pazaryeri |
| Ürün satışa açıldı | pazaryeri |
| Ürün ihlal tespitiyle satışa kapatıldı | pazaryeri |

### Dal 2 · Revize istendi

| Olay | Kim |
|---|---|
| Ürün revize isteğiyle onay süreci sekmesinde kaldı | pazaryeri |
| Ürün revize edildi ve tekrardan onaya gönderildi | biz |
| Revize yapılan ürün satışa açıldı | pazaryeri |

### Dal 3 · Pasife alındı ya da satışa kapatıldı

| Olay | Kim |
|---|---|
| Ürün onay sürecinden pasife alındı ya da satışa kapatıldı | pazaryeri |
| Pasife alınan, satışa kapatılan ya da onay bekleyen ürün tekrardan revize edilip onaya gönderildi | biz |
| Ürün tekrardan onay sürecine girdi | pazaryeri |
| Ürün onaylandı | pazaryeri |
| Ürün yine onaylanmadı | pazaryeri |
| Satışa kapatılan ya da pasife alınan ürün hiçbir şekilde satışa açılmadı | pazaryeri |
| Hiçbir şekilde satışa açılmayan ürün farklı barkodla tekrardan ürün olarak eklendi | biz |
| Ürün bir pazaryerinde onaylanıp diğerlerinde onaylanmadı | pazaryeri |

### Dal 4 · Ürün güncelleme

| Olay | Kim |
|---|---|
| Ürün bilgileri güncellendi | biz |
| Güncellenen ürün onaya gönderildi | biz |
| Fiyat ve stok liste satırından güncellendi | biz |

### Dal 5 · Ürünün pasife çıkması

| Olay | Kim |
|---|---|
| Ürün stok bittiği için pasife alındı ya da tükendi statüsüne geçti | pazaryeri |
| Ürün arşive alındı | pazaryeri |
| Ürün ihlal tespitiyle satışa kapatıldı | pazaryeri |
| Ürün satıştan kaldırıldı | biz |
| Ürün silindi | biz |

### Dal 6 · Tedarikçinin XML'i değişiyor

| Olay | Kim |
|---|---|
| Tedarikçi XML'i güncelledi | tedarikçi |
| Ürünün fiyatı değişti | tedarikçi |
| Ürünün stoğu değişti | tedarikçi |
| XML'e yeni ürün eklendi | tedarikçi |
| Ürün XML'den çıktı | tedarikçi |
| XML'den çıkan ürün geri geldi | tedarikçi |

---

# Sipariş çizgisi

## Sipariş doğuyor

| Olay | Kim |
|---|---|
| **pazaryeri** | |
| Müşteri sipariş verdi | müşteri |
| Sipariş pazaryerinde oluştu | pazaryeri |
| Bazı pazaryerlerinde sipariş onaya düştü | pazaryeri |
| Bazı pazaryerlerinin siparişi otomatik onaylandı | pazaryeri |
| Termin süresi başladı | pazaryeri |
| Bazı pazaryerlerinde kargo kodu oluştu | pazaryeri |
| Pazaryeri stoğu düştü | pazaryeri |
| Pazaryeri sipariş bildirimi gönderdi | pazaryeri |
| **web sitesi** | |
| Müşteri siteden sipariş verdi | müşteri |
| Sipariş sitede oluştu | site |
| Site bildirim gösterdi | site |
| Site stoğu kendiliğinden düştü | site |

## Sipariş görülüyor — pazaryeri

| Olay | Kim |
|---|---|
| Pazaryeri giriş oturumu düştü | pazaryeri |
| Panele giriş yapıldı | biz |
| Doğrulama kodu istendi | pazaryeri |
| Doğrulama kodu girildi | biz |
| Panele erişildi | pazaryeri |
| Pazaryerinin sipariş listesi açıldı | biz |
| Tüm satıcıların tüm pazaryerlerine genel bakış yapıldı | biz |
| Sipariş görüldü | biz |
| Onay bekleyen siparişler onaylandı | biz |
| Tur tamamlandı | biz |
| Tur yeniden başlatıldı | biz |

## Hazırlık kararı ve paketin şekillenmesi — pazaryeri

| Olay | Kim |
|---|---|
| Herhangi bir pazaryerinin siparişi açıldı | biz |
| Yazan Teknoloji'nin dükkanında olan ürünler seçildi | biz |
| Müşteri sorusu okundu | patron |
| Müşteri belirli bir kargo firması talep etti | müşteri |
| Kargo firması değiştirildi | biz |
| Kargo firması değişikliği reddedildi | pazaryeri |
| Kargo değişikliği sonrası bekleme süresi doğdu | pazaryeri |
| Sipariş işleme alındı / paket oluşturuldu / onaylandı | biz |
| Bazı pazaryerlerinde sipariş pazaryeri tarafından otomatik paketlendi | pazaryeri |
| Bazı siparişlerin paketinin bölünmesi gerektiği tespit edildi | biz |
| Paket bölündü | biz |
| Bölünen her paket için ayrı kargo kodu oluştu | pazaryeri |

## Fiziksel hazırlık

| Olay | Kim |
|---|---|
| Kargo etiketleri yazdırıldı | biz |
| Etiketler ürün ve adede göre masada elle gruplandı | biz |
| En çok ve hazırlaması en kolay gruptan başlandı | biz |
| Ürün raftan alındı | biz |
| Ürün paketlendi | biz |
| Etiket pakete yapıştırıldı | biz |
| Grup bitti, sonraki gruba geçildi | biz |

## Müşteri tanınmaya çalışılıyor

| Olay | Kim |
|---|---|
| Bazı pazaryerleri siparişin yanında ilk sipariş bilgisini gösterdi | pazaryeri |
| Müşterinin adı tanıdık geldi | biz |
| Panelde müşteri adıyla arama yapıldı | biz |
| Aynı arama diğer satıcıların panellerinde tekrarlandı | biz |
| Fatura entegrasyonunda müşterinin geçmişine bakıldı | biz |
| Müşterinin geçmiş siparişleri görüntülendi | biz |
| Müşterinin daha önce aldığı görüldü | biz |
| Müşterinin başka pazaryerinden de aldığı görüldü | biz |
| Müşterinin ilk kez aldığına karar verildi | biz |
| İlk kez alan müşteriye hediye kondu | biz |

## Hazırlanmış paketin bozulması

| Olay | Kim |
|---|---|
| Hazırlanmış paketin bozulması gerektiği tespit edildi | biz |
| Hazırlanmış paket bozuldu | biz |
| Bazı pazaryerleri paketin bozulmasına izin vermedi | pazaryeri |
| Paketin kargo kodu geçersiz oldu | pazaryeri |
| Etiket geçersiz oldu | pazaryeri |
| Paket yeniden hazırlandı | biz |
| Yeni etiket basıldı | biz |
| Kargocu eski etiketi okuyamadı | kargo firması |

## Web sitesi siparişi görülüyor

| Olay | Kim |
|---|---|
| Sitenin sipariş listesi açıldı | biz |
| Sitede "onaylandı" durumundakiler yeni sipariş sayıldı | biz |
| Sipariş detayı açıldı | biz |
| Müşteri bilgileri okundu | biz |
| Sipariş etiketi yazdırıldı | biz |

## Web sitesi gönderisi hazırlanıyor — kargo servisi üzerinden

| Olay | Kim |
|---|---|
| Site panelinden kargo servisine geçildi | biz |
| Bağlı site seçildi, siparişler listelendi | biz |
| Listelenen siparişlerden kargo servisi gönderisi oluşturuldu | biz |
| Kargo servisinden kargo firmalarının fiyatı talep edildi | biz |
| Kargo firmaları fiyat döndürdü | kargo servisi |
| Kargo firması seçildi | biz |
| Kargo etiketi oluşturuldu | kargo servisi |
| Etiket yazdırıldı | biz |
| Etiket pakete yapıştırıldı | biz |
| Kargo ücreti bakiyeden düşüldü | kargo servisi |
| **paket bölme — sitede böyle bir işlem yok, elle yapılıyor** | |
| Siparişin bölünmesi gerektiği görüldü | biz |
| Siteden gelen sipariş için kargo kodu alındı, bir paket sayıldı | biz |
| Kargo servisinde elle yeni gönderi oluşturuldu | biz |
| Müşteri adresi elle kopyalandı | biz |
| Kargo servisine ürün ve desi bilgisi girildi | biz |
| İkinci kargo kodu alındı | kargo servisi |
| Kalan ürünler ikinci paketle gönderildi | biz |
| İkinci paket sitede görünmedi | site |
| Müşteriyle telefonla iletişime geçildi | biz |

**Not.** Bölünen paketin ikinci yarısı kargo servisinde sıfırdan doğuyor: adres de, ürün de,
desi de elle giriliyor. `İkinci paket sitede görünmedi` satırının sebebi bu.

## Gönderi çıkıyor

| Olay | Kim |
|---|---|
| **pazaryeri** | |
| Kargocu geldi | kargo firması |
| Kargo etiketi okutuldu | kargo firması |
| Paket teslim alındı | kargo firması |
| Paket taşımaya girdi | kargo firması |
| Günün kargosu çıktı | kargo firması |
| Kargocu çıktıktan sonra yeni sipariş geldi | müşteri |
| Termin süresi elverdiği için sipariş ertesi güne bırakıldı | biz |
| Termin gün içinde dolduğu için paket kargo şubesine götürüldü | biz |
| Paket müşteriye teslim edildi | kargo firması |
| Teslim bilgisi pazaryerinden alındı | pazaryeri |
| **web sitesi** | |
| Web sitesi siparişleri kargocuya verildi | biz |
| Kargo firması durumu kargo servisine bildirdi | kargo firması |
| Kargo servisi durumu siteye yansıttı | kargo servisi |
| Sipariş durumu sitede güncellendi | site |

**Not.** Pazaryeri tarafında teslim bilgisi doğrudan pazaryerinden geliyor; site tarafında aynı
bilgi kargo firması → kargo servisi → site diye üç durak atlıyor.

## Dropshipping'de hazırlık dışarıda

Sipariş pazaryerinden geldiyse kargo kodu pazaryerinin, siteden geldiyse kargo servisinin.

| Olay | Kim |
|---|---|
| Kargo kodu kargo servisinde oluşturuldu | kargo servisi |
| Tedarikçinin sitesine girildi | biz |
| Sipariş edilen ürünler sepete eklendi | biz |
| Tedarikçiye ödeme yapıldı | biz |
| Kargo kodu tedarikçiye girildi | biz |
| Her tedarikçi için ayrı kargo kodu alındı | biz |
| Ödeme maili geldi | tedarikçi |
| Tedarikçi paketi hazırladı | tedarikçi |
| Tedarikçi paketi bizim kargo kodumuzla gönderdi | tedarikçi |

## Paneline erişemediğimiz satıcıların siparişi

Kargo kodunu satıcı veriyor, teslim takibi yapılmıyor.

| Olay | Kim |
|---|---|
| Pazaryeri bizde olmayan satıcı kendi panelinde siparişi gördü | satıcı |
| Satıcı kargo etiketini WhatsApp'tan gönderdi | satıcı |
| Etiketin çıktısı alındı | biz |
| Ürün hazırlandı ve paketlendi | biz |
| Paket kargocuya verildi | biz |
| Satıcı teslimat sorunu bildirdi | satıcı |

## Toptan siparişi

| Olay | Kim |
|---|---|
| Toptan ürün isteyen müşteri telefonla aradı | müşteri |
| Paneline eriştiğimiz satıcı toptan ürün istedi | satıcı |
| Barkod gönderen satıcı toptan ürün istedi | satıcı |
| Toptan sipariş sözlü olarak alındı | biz |
| Fiyat belirlendi | biz |
| Sipariş ayrı bir yere kaydedilmedi | biz |
| Müşteriden cari hesap bilgileri istendi | biz |
| Cari hesap fatura entegrasyonuna kaydedildi | biz |
| Sipariş kalemleri faturaya yazıldı | biz |
| Fatura kesildi | fatura entegrasyonu |
| Cari hesap takip edildi | patron |
| Müşteri gelip ürünü aldı | müşteri |
| Ürün firma aracıyla götürülüp bırakıldı | biz |
| Müşteri kargo istedi | müşteri |
| Kargo servisinde gönderi oluşturuldu | biz |
| Kargo servisine ürün ve desi bilgisi girildi | biz |
| Kargo etiketi oluşturuldu | kargo servisi |
| Etiket yazdırıldı | biz |
| Etiket pakete yapıştırıldı | biz |
| Paket kargo firmasına teslim edildi | biz |

## Perakende satışı

| Olay | Kim |
|---|---|
| Müşteri dükkana geldi | müşteri |
| Ürün vitrinden ya da raftan seçildi | müşteri |
| Fiyat sözlü olarak söylendi | biz |
| Nakit ödendi | müşteri |
| Kartla ödendi | müşteri |
| Ürün müşteriye verildi | biz |
| Satış hiçbir yere kaydedilmedi | biz |

## Fatura

| Olay | Kim |
|---|---|
| Pazaryeri fatura bekledi | pazaryeri |
| Fatura kesildi | fatura entegrasyonu |
| Fatura pazaryerine gönderildi | fatura entegrasyonu |
| Faturası kesilmediği için mikro ihracat gönderisinin kargo etiketi yazdırılmadı | pazaryeri |

Fatura elle kesilmiyor: sipariş düştüğünde fatura entegrasyonu kesip pazaryerinin API'sine
gönderiyor. Paranın firmaya gelmesi, komisyonun kesilmesi hiçbir akışta dökülmedi.

## Sapmalar — iptal, iade, kayıp, ceza

### Pazaryeri

| Olay | Kim |
|---|---|
| Termin süresi aşıldı | pazaryeri |
| Ceza kesildi | pazaryeri |
| Müşteri siparişi iptal etti | müşteri |
| Stok elde olmadığı için sipariş iptal edildi | biz |
| Kargo paketi kaybetti | kargo firması |
| Kargo firmasıyla elle iletişime geçildi | biz |
| Paket bulunamadı | kargo firması |
| Pazaryeri müşteriye parayı iade etti | pazaryeri |
| Müşteri iade talebi oluşturdu | müşteri |
| İade talebi incelendi | patron |
| İade talebi kabul edildi | patron |
| İade talebi reddedildi | patron |
| Müşteri ürünü kargoya verdi | müşteri |
| İade paketi elimize ulaştı | kargo firması |
| Pazaryeri stoğu kendiliğinden geri ekledi | pazaryeri |
| Müşteri eksik ürün talebi oluşturdu | müşteri |
| Eksik ürün için kargo etiketi oluşturuldu | biz |
| Eksik ürün gönderildi | biz |

### Web sitesi

| Olay | Kim |
|---|---|
| Müşteri siteden siparişi iptal etti | müşteri |
| Müşteri telefonla iptal istedi | müşteri |
| Siteye iptal bildirimi düştü | site |
| İptal onaylandı | biz |
| Site stoğu kendiliğinden geri ekledi | site |
| Para müşteriye iade edildi | biz |
| Müşteriye iade için kargo kodu gönderildi | biz |
| Müşteri ürünü kargoya verdi | müşteri |

### Dropshipping

| Olay | Kim |
|---|---|
| Müşteri ürünü kargoya verdi | müşteri |
| Tedarikçi iadeyi kabul etmedi | tedarikçi |
| Tedarikçi iadenin bir kısmını karşıladı | tedarikçi |
| Tedarikçi iade bedelini firmaya ödedi | tedarikçi |
| Para müşteriye iade edildi | biz |
| İade edilen ürün firmada kaldı | biz |
| Elde kalan ürün yeni siparişte gönderildi | biz |

**Not.** Para iadesi üç kanalda üç ayrı taraftan yürüyor: pazaryerinde pazaryeri doğrudan
müşteriye ödüyor, sitede firma ödüyor, dropshipping'de tedarikçi firmaya ödüyor ve firma
müşteriye. Toptan ve perakendede iade olayı hiç yok.

## Sipariş çizgisinin ortak kapanışı

Hangi kanaldan satılırsa satılsın, çizgi aynı yerde bitiyor.

| Olay | Kim |
|---|---|
| Satılan ürünün stok çıkışı hiçbir yere yazılmadı | biz |

Ürün çizgisinin üç dalı `Ürünün stok girişi hiçbir yere yazılmadı` ile kapanıyordu; sipariş çizgisi de
çıkışın aynı hâliyle kapanıyor. Ürün girerken yazılmıyor, çıkarken de yazılmıyor.

---

# Kesişmeler

## Stok

İki çizginin en çok temas ettiği yer. Blokta tek bir "stok şu oldu" olayı yok: on bir satırın
hepsi ya fark etme, ya sayma, ya panele yazma, ya yapılmama. Stoğun kendisi hiçbir olayda
geçmiyor, çünkü tutulan bir stok yok.

| Olay | Kim |
|---|---|
| Raftaki ürünün azaldığı fark edildi | biz |
| Bileşenin azaldığı fark edildi | biz |
| Bileşen sipariş edildi | biz |
| Raflar sayıldı | biz |
| Eldeki adet bulundu | biz |
| Pazaryeri stoğu elle güncellendi | biz |
| Site stoğu elle güncellendi | biz |
| Stok düşürmek unutuldu | biz |
| Düzenli sayım yapılmadı | biz |
| Fire ve kayıp kaydedilmedi | biz |
| Kritik stok seviyesine düşüldü | biz |

## Taraflar

Blok yalnızca bir tarafın ilk kez kaydolmasını anlatıyor. Üç tarafın da — satıcı, tedarikçi,
son müşteri — tek kaydı dışarıda, fatura entegrasyonunda açılıyor.

| Olay | Kim |
|---|---|
| Dropshipping hizmeti almak isteyen satıcı firmaya ulaşıp firmanın ürünlerini satmak istediğini söyledi | satıcı |
| Bazı satıcıların paneline erişim sağlandı | satıcı |
| Bazı satıcılar panel bilgisini vermek istemedi | satıcı |
| Satıcının panelinden API bilgisi alındı | biz |
| Dropshipping yapan satıcı fatura entegrasyonunda cari hesap olarak tanımlandı | biz |
| Firmanın ürün ve malzeme tedarik ettiği tedarikçi fatura entegrasyonunda tanımlandı | biz |
| Unvan, vergi numarası ve adres bilgisi girildi | biz |
| Müşteri web sitesine üye oldu | müşteri |
| Pazaryeri ve web sitesi müşterisi fatura entegrasyonuna kaydoldu | fatura entegrasyonu |

**Not.** Üç erişim seviyesinin "paneline erişemediğimiz satıcılar" seviyesi `Bazı satıcılar
panel bilgisini vermek istemedi` olayından doğuyor.

## Çizgi dışında kalan: sarf ve hediye

Ne ürüne ne siparişe ait; kendi küçük döngüsü var.

| Olay | Kim |
|---|---|
| Kargo poşeti tüketildi | biz |
| Ambalaj malzemesi tüketildi | biz |
| Etiket kağıdı tüketildi | biz |
| Hediye tüketildi | biz |
| Malzemenin azaldığı fark edildi | biz |
| Malzeme sipariş edildi | biz |
| Sarf malzemesinin stoğu hiçbir yere yazılmadı | biz |

---

# Tek yüzeyin gösterdikleri

## 1 · Her şeyin girişi ve çıkışı aynı boşluğa bakıyor

Aynı satır on beş ayrı yerde çıktı:

| Satır | Nerede | Kaç |
|---|---|---|
| Ürünün / bileşenlerin / yarı mamulün **stok girişi** hiçbir yere yazılmadı | ürün var oluyor · üç dal | 6 |
| Bileşenlerin / yarı mamulün **stok çıkışı** hiçbir yere yazılmadı | ürün var oluyor · bileşenli ve yarı mamul dalları | 2 |
| Satılan ürünün **stok çıkışı** hiçbir yere yazılmadı | sipariş çizgisinin kapanışı | 1 |
| Sarf malzemesinin stoğu hiçbir yere yazılmadı | sarf ve hediye | 1 |
| Fason iş hiçbir yere kaydedilmedi | ürün var oluyor · yarı mamul dalı | 1 |
| Sipariş ayrı bir yere kaydedilmedi | toptan | 1 |
| Satış hiçbir yere kaydedilmedi | perakende | 1 |
| Düzenli sayım yapılmadı · Fire ve kayıp kaydedilmedi · Stok düşürmek unutuldu | stok | 3 |

Dağınık dökümde bunlar sekiz ayrı eksik gibi görünüyordu. Tek yüzeyde tek bir eksik: **hiçbir
hareketin kaydı firmada yok.**

## 2 · Aynı olay birden çok yoldan geliyor

Tekrar temizlenmedi; aynı olayın birden fazla yolla oluşması bilginin kendisi.

| Olay | Nerede |
|---|---|
| Tedarikçi fatura ve belge gönderdi · Fatura, fatura entegrasyonunda kaydoldu | ürün var oluyor · üç dal |
| Ürün satışa hazır hâle geldi ve stoklandı | ürün var oluyor · üç dal |
| Kategori seçildi | listeleniyor · pazaryeri ve web sitesi dalları |
| Ürün onaylandı | pazaryerinde yaşıyor · onaylandı ve pasife alındı dalları |
| Ürün ihlal tespitiyle satışa kapatıldı | pazaryerinde yaşıyor · onaylandı ve pasife çıkma dalları |
| Fatura kesildi | toptan ve fatura |
| Kargo etiketi oluşturuldu | web sitesi gönderisi ve toptan |
| Etiket yazdırıldı · Etiket pakete yapıştırıldı | fiziksel hazırlık, web sitesi gönderisi ve toptan |
| Kargo servisine ürün ve desi bilgisi girildi | web sitesi gönderisi ve toptan |
| Müşteri ürünü kargoya verdi | sapmalar · üç kanal |
| Para müşteriye iade edildi | sapmalar · iki kanal |

## 3 · Dropshipping yalnızca üç yerde ayrışıyor

Siparişin doğuşu, görülmesi ve hazırlık kararı kendi ürünüyle aynı. Ayrışma üç blokta:
**dropshipping'de ürün var olmuyor** (ürün hiç bulunmuyor, XML geliyor),
**dropshipping'de hazırlık dışarıda** (paketleyen firma değil tedarikçi) ve
**sapmalar** (iade riski tedarikçiyle paylaşılıyor, dönen ürün kayıt dışı kalıyor).
Yani fark siparişte değil, ürün ve hazırlık tarafında.

## 4 · Çizginin tamamını yürüyen kanal yok

Sipariş çizgisinin 176 olayı kanallara şöyle dağılıyor:

| Kanal | Olay | Eksik olan |
|---|---|---|
| Pazaryeri | 88 | — |
| Web sitesi | 40 | fiziksel hazırlık ayrı dökülmemiş |
| Dropshipping | 16 | stok yok, taraf kaydı yok |
| Toptan | 19 | siparişin görülmesi, hazırlık, sapmalar |
| Perakende | 7 | fatura, cari, kargo, iade, müşteri |
| Paneline erişemediğimiz satıcılar | 6 | siparişin görülmesi, teslim takibi |

Perakende çizginin neredeyse tamamını atlıyor. Toptanda sipariş ile fatura arasındaki her şey
boş, çünkü siparişin kaydı yok.

## 5 · Çizgide duran boşluklar

**Bilgisi firmada başka kişilerde olduğu için dökülemeyenler:**

| Boşluk | Nerede olması gerekirdi |
|---|---|
| Paranın firmaya gelmesi, komisyonun kesilmesi | fatura |
| Kendi ürününün iadesinin fiziksel akıbeti | sapmalar |
| Müşteri mesajı ve pazaryeri sorusu | hazırlık kararı ile sapmalar arası; tek satır var |
| Pazaryeri puanı ve performans | sapmalar; ceza var, puan yok |
| Mal girişinin kaydı | ürün var oluyor; `stok girişi hiçbir yere yazılmadı` boşluğun kendisi |

**Tek yüzeye taşınırken görülen, bilinen ama henüz dökülmemiş olanlar:**

| Boşluk | Nerede olması gerekirdi |
|---|---|
| Web sitesindeki ürünün listelendikten sonraki hayatı — güncelleme, pasife alma, silme | pazaryerinde yaşıyor; blok yalnızca pazaryerini ve XML'i anlatıyor |
| Web sitesi faturasının pazaryeri faturasından ayrışması | fatura; pazaryerine gönderiliyor, sitede gönderilecek yer yok |
| Site paketinin müşteriye teslim edilmesi | gönderi çıkıyor · web sitesi; teslim olayı yalnızca pazaryeri tarafında var |

Bu üçü bilgi eksikliğinden değil, dökümde atlanmış olmaktan kaynaklanıyor. Olarak eklenmeleri
bekliyor; event storming'in canlı bir çalışma olduğunun kaydı olarak burada bırakıldı.


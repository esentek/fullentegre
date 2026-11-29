# Domain Vision — FullEntegre

> **Bu belge problem uzayına aittir.** *"Ne çözülmeli?"* sorusunu cevaplar; *"yazılımda nasıl çözülecek?"* sorusunu cevaplamaz.
> İçinde bounded context, aggregate, tablo, endpoint ya da ekran yok — bunların hiçbiri bu aşamada kararlaştırılmış değildir.
> Burada yazılı olan her şey, yazılım hiç yapılmasa da doğru olurdu.

**Durum:** event storming aşama 1 bittikten sonra yeniden yazıldı · **Son güncelleme:** 2026-11-23

> [!IMPORTANT]
> Bu belge ileriye bakar: hedefleri ve kapsam kararlarını içerir. İşin **bugünkü hâli**
> [`01-event-storming/01-akislar/`](../01-event-storming/01-akislar/) altındaki dokuz akış
> dosyasındadır. İkisi çeliştiğinde akış dosyası geçerlidir.

---

## 1. Bu belge nasıl ortaya çıktı

Domain-Driven Design'ın ilk adımı kod değil, konuşmadır. Bir yazılım ekibi bir iş sahibiyle masaya oturduğunda ilk iş veritabanı şeması çizmek değil, işin kendisini anlamaktır. Bu belge o konuşmanın çıktısıdır.

**Masadaki roller:**

| Rol | Ne yapar |
|-----|----------|
| **Domain expert · iş sahibi** | İş kurallarının tek kaynağı. Firmada ürün ve kargo operasyonunu bizzat yürüten kişi; işin nasıl yürüdüğünü, nerede tıkandığını, hangi kararın neden verildiğini anlatır. |
| **Yazılım mimarı** | Yöntemi belirler, gelen önerileri değerlendirir, mimari ve tasarım kararlarında son sözü söyler. |
| **Sorgulayıcı** | Duyduğunu geri anlatır, işi modele çevirip sınır önerir, çelişkileri işaretler, her "bu böyle olur" cümlesini *"peki şu durumda ne olur"* ile sınar. |
| **Kodlama** | Tasarım bittikten sonra, verilen kararları implementasyona taşır. |

Bu roller bu projede aynı kişide birleşiyor; ayrı yazılmalarının sebebi her
adımda hangi şapkayla konuşulduğunun belli olması.

**Yöntem:** düz bir gereksinim listesi verilmedi. Her madde soru-cevapla açıldı. İki kural işletildi:

1. **Bilinmeyen bir iş kuralı doldurulmadı.** Her bilinmeyen nokta *hot spot* olarak işaretlenip domain expert'e soruldu. Bu belgedeki hiçbir iş kuralı tahmin değildir.
2. **"Bizi ayıran şey" diye söylenen her madde sınıflandırıldı.** Bazıları gerçekten ayırt edici bir iş alanı çıktı; bazıları aslında bir kısıt, bazıları bir hedefti. Üçü aynı şey değil ve karıştırılması kapsamı patlatır.

**Yardımcı domain expert rolü neden var:** gerçek bir event storming oturumunda değer, çoğu zaman *iki domain expert'in anlaşamadığı* anda ortaya çıkar. Burada tek domain expert var. Bu boşluğu kapatmak için ikinci rol bilerek karşı tarafı oynadı — iddiayı doğrulamak için değil, kırılacağı yeri bulmak için sorguladı.


---

## 2. Firma ve iş modeli

**Yazan Teknoloji** — üretim ve al-sat yapan, dropshipping hizmetini hem alan hem veren, toptan ve perakende satış yapan, e-ticaret odaklı bir şirket.

Sattığı ürün dört ayrı kanaldan çıkıyor:

| Kanal | Nasıl işler | Bugün stok davranışı |
|-------|-------------|----------------------|
| **Pazaryeri** | Üç ayrı erişim seviyesi var (aşağıda). Karmaşıklığın tamamı burada. | Her pazaryeri kendi stoğunu düşürür |
| **Web sitesi** | Firmanın kendi e-ticaret sitesi. | Site kendi stoğunu düşürür, pazaryerlerinden bağımsız |
| **Perakende** | Dükkana gelen müşteri. Nakit ya da kart; fatura kesilmiyor, hiçbir kayıt tutulmuyor. | Hiçbir stok düşmez |
| **Toptan** | Telefonla ya da yerinde toplu alan müşteri. Faturalı, cari hesaplı. | Hiçbir stok düşmez; ürün çıktıktan sonra raf sayılır |

Dört kanalın hiçbiri diğerinin satışını bilmiyor.

### Dropshipping — ve firmanın onun iki tarafında da durması

**Dropshipping**, satıcının elinde bulundurmadığı bir ürünü satışa çıkarması; sipariş geldiğinde ürünün tedarikçi tarafından hazırlanıp gönderilmesidir. Satıcı depo tutmaz, stok riski almaz; karşılığında ürünün gerçek stoğunu da göremez, tedarikçinin bildirdiğine güvenir.

İş sahibinin tanımı daha kısa: **dropshipping ürünü, stoğu tutulmayan üründür.**

Yazan Teknoloji bu ilişkinin iki tarafında da duruyor:

- **Hizmeti alan taraf olarak:** tedarikçi firmaların XML ürün listelerini çekip kendi pazaryeri hesaplarında satışa çıkarıyor. Bu ürünler firmanın deposunda yok; stok bilgisi tedarikçiden okunuyor.
- **Hizmeti veren taraf olarak:** kendi ürettiği ürünü başka satıcılar kendi pazaryeri hesaplarında listeliyor. Sipariş düştüğünde ürünü firma hazırlayıp gönderiyor; o satıcılar ürünü elinde bulundurmuyor.

**Alan taraf bugün hiç yürümüyor.** Dropshipping, firmanın operasyonlarında karşılığı olmayan tek alan: tedarikçinin XML listesinden gelen binlerce ürünün kategorisinin belirlenip pazaryerlerine çıkarılmasının elle yapılabilir bir hâli yok. Diğer dört kanalda yazılım bugün yürüyen bir işi devralıyor; dropshipping tarafında ise hiç yapılmamış bir işi kuruyor.

Bu yüzden **dropshipping ürün yönetimi ve satışı FullEntegre'nin kapsamında baştan içeridedir** — var olan bir işin iyileştirilmesi olarak değil, yeni kurulan bir yetenek olarak.

### Pazaryeri kanalındaki üç erişim seviyesi

Firma ürettiği ürünü yalnız kendi hesaplarından satmıyor; farklı satıcılar da aynı ürünü kendi pazaryeri hesaplarında listeliyor. Ama her satıcıya aynı yoldan ulaşılamıyor:

| Seviye | Erişim | Sipariş bugün nasıl görülüyor |
|--------|--------|-------------------------------|
| **Şirketin kendi hesapları** | Panel ve API bizde | Her pazaryeri hesabının paneline tek tek giriliyor |
| **Paneline eriştiğimiz satıcılar** | Panel ve API bizde | Satıcının her pazaryeri paneline tek tek giriliyor |
| **Paneline erişemediğimiz satıcılar** | Ne panel ne de API bizde | Hiç görülmüyor; satıcı kargo etiketini **WhatsApp'tan** yolluyor |

İkinci ve üçüncü seviyedeki satıcılar firmanın ortağı değil, **müşterisidir**: firmanın ürününü kendi hesaplarında satarlar, firma da onlardan komisyon alır. Yani aynı taraf iki ayrı kavramla görünüyor — satış tarafında müşteri, pazaryeri operasyonunda satıcı. Panelinin bizde olması bu ilişkiyi değiştirmiyor, yalnızca siparişin bize ulaşma yolunu değiştiriyor.

Döküm bunu bir adım ileri taşıdı: aynı taraf **aynı anda** satıcı, dropshipping müşterisi ve toptan müşteri olabiliyor ve bugün bu sıfatlar hiçbir kayıtta ayrışmıyor.

Her seviyede sayı artabilir: hem bir satıcının pazaryeri sayısı, hem satıcı sayısı. Bugün üç satıcı ve yaklaşık sekiz pazaryeri hesabı var.

### Haritanın şekli

> Aşağıdaki şema **hedeflenen yapıyı** gösterir, bugünü göstermez. Bugün tek bir stok havuzu
> da, tek bir operasyon ekranı da yok; perakende satışın hiçbir kaydı yok, toptan satışın tek
> kaydı fatura ve o da dış bir uygulamada. Bugünkü hâl akış dosyalarındadır.

```mermaid
flowchart TD
  YT("<b>YAZAN TEKNOLOJİ</b><br/>üretim · al-sat · dropshipping veren ve alan · toptan · perakende")

  YT --> PY["<b>PAZARYERİ</b><br/>üç ayrı erişim seviyesi"]
  YT --> WS["<b>WEB SİTESİ</b><br/>kendi sitemiz"]
  YT --> PR["<b>PERAKENDE</b><br/>dükkana gelen müşteri · nakit / kart"]
  YT --> TP["<b>TOPTAN</b><br/>telefonla ya da yerinde · faturalı"]

  PY --> T1["<b>Şirketin kendi hesapları</b><br/>Panel ve API bizde<br/>Trendyol · Hepsiburada · N11 · Pazarama · +"]
  PY --> T2["<b>Paneline eriştiğimiz satıcılar</b><br/>Panel ve API bizde<br/>her satıcının pazaryeri sayısı artabilir · +"]
  PY --> T3["<b>Paneline erişemediğimiz satıcılar</b><br/>Ne panel ne de API bizde<br/>satıcı sayısı artabilir · +"]

  T1 -->|API ile çekilir| H
  T2 -->|API ile çekilir| H
  T3 -->|mobil uygulamadan sisteme girilir| H
  WS -->|API ile çekilir| H
  PR -->|barkod telefonla okutulur| H
  TP -->|sisteme elle girilir| H

  H["<b>HEDEF · TEK STOK HAVUZU · TEK OPERASYON EKRANI</b><br/>hangi kanaldan satılırsa satılsın aynı stoktan düşer"]

  H --> O1[kargo etiketi]
  H --> O2[stok düşümü]
  H --> O3["müşteri · cari kaydı"]
```

---

## 3. Bir iş gününün akışı

**Sabah: sipariş toplama.** Her pazaryeri hesabı tek tek dolaşılır. Her satıcının hesabı ayrı bir tarayıcıda açıktır; her hesap için ayrı oturum açılır, her oturumda SMS ya da captcha doğrulaması geçilir, siparişler taranır, kargo etiketleri yazdırılır. Sonra sıradaki hesaba geçilir. Bugün bu tur **yaklaşık sekiz kez** atılıyor — ve bir kez dolaşmakla bitmiyor: son satıcıya gelindiğinde ilk satıcıya yeni sipariş düşmüş olabiliyor.

Paneline erişilemeyen satıcılar için akış farklı: onlar kargo etiketini WhatsApp'tan yollar, etikete bakılarak ürün hazırlanır ve kargoya verilir — o siparişin firmada hiçbir kaydı kalmaz.

Dükkandan nakit çıkan ürün ile toptan çıkan ürün de hiçbir entegratörün göremediği satışlardır. Stoktan düşmesi elle yapılır, **o da her zaman yapılmaz**: perakendede rafın azaldığı gözle fark edilince pazaryerlerine girilip sayı düşürülür, toptanda ürün çıktıktan sonra raf sayılıp bulunan sayı bütün kanallara tek tek yazılır. Aradan geçen sürede pazaryerlerindeki sayı gerçekte olandan fazla gösterir; *stok elde olmadığı için siparişin iptal edilmesinin* en yakın sebebi budur.

**Gün içi: ürünü pazaryerine çıkarma.** Yeni bir ürün satışa çıkarılacaksa her pazaryeri için ayrı iş yapılır. Her pazaryerinin kendi kategori ağacı ve kendi zorunlu öznitelikleri vardır; aynı ürün Trendyol'da bir kategoriye, Hepsiburada'da başka bir kategoriye, N11'de üçüncü bir kategoriye girer. Bu eşleştirme elle yapıldığında ürün başına ciddi zaman gider. Yanlış eşleşirse ürün pazaryerinde *"onaylanmadı"* durumuna düşer — ve hangi ürünün hangi pazaryerinde neden takıldığını bulmak, yüz ürünün üzerine çıkıldığında elle izlenemez hale gelir.

Dropshipping tarafında aynı iş çok daha büyük ölçekte: tedarikçinin XML listesinden bir seferde yüzlerce, bazen binden fazla ürün gelir. Hepsinin kategorisinin belirlenmesi, fiyatının hesaplanması ve pazaryerine gönderilmesi gerekir. Bugün bu iş hiç yapılamıyor.

---

## 4. Darboğazlar

**Birinci darboğaz: tur çarpılıyor.** Sorun panellerin varlığı değil, dolaşılacak hesap sayısının `satıcı × pazaryeri` kadar olması. Yeni bir satıcı geldiğinde satış artar, ama sabah turu da artar. İşin kendisi ölçeklenir, operasyon ölçeklenmez.

**İkinci darboğaz: stok bütün değil.** Pazaryerinden satılan ürün ile dükkandan nakit çıkan ürün aynı rafı boşaltıyor, ama aynı yerde görünmüyor. Klasik entegratörler yalnız API ile bağlı kanalları gördükleri için dükkan ve toptan satışları stok hesabının dışında kalır. Döküm bunun daha derin bir hâlini de gösterdi: panele yazılan tek sayı üç farklı gerçekliği gizliyor — ürün hazır rafta duruyor olabilir, yok ama bileşenleri var olabilir, ya da yarı mamul dışarıda işleniyor olabilir.

**Üçüncü darboğaz: ürünü pazaryerine çıkarmanın maliyeti.** Her pazaryeri aynı ürün için farklı bir kategori ağacı ve farklı öznitelikler istiyor. Elle eşleştirme ürün başına zaman yiyor; yanlış eşleştirme ürünü pazaryerinde reddettiriyor ve takibi imkânsızlaştırıyor. Dropshipping ölçeğinde (binlerce ürün) bu iş elle hiç yapılamıyor.

**Dördüncü darboğaz: kontrolün kaybolması.** Dropshipping tarafında binlerce ürünün durumu kurallarla değişecek. Tedarikçinin XML'i değişiklik bildirmiyor, her zaman o anki tam listeyi veriyor; ürünün listeden çıkması sebepsiz geliyor ve çıkan ürün geri de gelebiliyor. Kararı insan vermediği için *neden* öyle olduğu bilinemez hâle gelir.

**Beşinci darboğaz: hiçbir şeyin kaydı firmada değil.** Toptan siparişin tek kaydı, tarafların tek kaydı ve mal girişinin tek izi fatura entegrasyonunda duruyor — yani dış bir uygulamada. Perakende satışın hiç kaydı yok. Bileşen listesi akılda. Fason döngüsünün hiçbir kaydı yok. Müşteri geçmişi yalnızca iş sahibinin kendi pazaryerleri için, o da dışarıda.

---

## 5. Bu yazılım neden var

Piyasadaki entegratörler **tek satıcının çok pazaryerini** çözer. Yazan Teknoloji'nin çözmesi gereken şey ise **birden fazla satıcının birden fazla pazaryeri** — üstüne üç ayrı erişim seviyesi ve pazaryeri olmayan üç satış kanalı.

FullEntegre'nin var olma sebebi:

> Birden fazla satıcının birden fazla pazaryerindeki işini tek ekranda toplamak; dükkandan nakit çıkan ürün de dahil olmak üzere her satışı aynı stok havuzundan düşmek; ve hem firmanın kendi ürünlerini hem dropshipping ürünlerini, kategori eşleştirmesi sorun olmadan tüm pazaryerlerine çıkarabilmek.

---

## 6. Bizi ayıran ne

Aşağıdaki maddeler **hipotezdir, karar değildir.** Hangisinin gerçekten *core* olduğuna subdomain sınıflandırmasında karar verilecek.

### Core adayları

**Çok satıcılı pazaryeri operasyonu.** İş biriminin `pazaryeri` değil `(satıcı × pazaryeri)` olması. Piyasada karşılığı bulunamamış olan şey bu.

**Çok kanallı tek stok havuzu.** Dört kanalın tamamı — pazaryeri, web sitesi, perakende, toptan — aynı havuzdan düşer. Klasik entegratörler yalnız API ile bağlı kanalları görür.

**Kategori ve öznitelik eşleştirme.** Pazaryerleri arası kategori farkını, yaygın çözümlerin yaptığı gibi ürün başına yapay zekâ çağırarak değil, farklı bir yaklaşımla çözme. *(Mekanizma bu belgede açıklanmıyor — bkz. §8.)*

**Maliyete dayalı fiyatlandırma.** Pazaryerinin kesintileri (komisyon, stopaj, hizmet bedeli, kargo bedeli, baremler) fiyata bağlı; fiyat da kesintilere bağlı. Dolayısıyla "hedef kârı veren fiyat" kapalı bir formülle bulunamaz, iterasyonla yakınsanır. Hedef kâr eşikli bir kuraldır: belirli bir satış fiyatının üzerinde yüzde marj, altında asgari tutar. Klasik yöntemler (sabit katsayı, yüzde ekleme, bir pazaryerinin fiyatını diğerine aktarma) da desteklenir ama ayırt edici olan bu hesap.

Dropshipping dökümü buna bir girdi daha ekledi: iade maliyeti tedarikçiye değil firmaya kalıyor, bazı tedarikçiler iadeyi hiç kabul etmiyor.

### Bir kısıt, subdomain değil

**FullEntegre pazaryeri panelini kilitlemez.** Bazı entegratörler kullanıcıdan panele dokunmamasını ister. FullEntegre'de panelden yapılan işlem sistemi bozmaz, sistemden yapılan işlem paneli bozmaz. Bu bir özellik değil, her tasarım kararına baskı yapan bir kuraldır.

### Bir hedef, kapsam değil

**"Tek panel."** Fatura, kargo, pazaryeri, web sitesi — hepsinin tek yerde toplanması arzu edilen bir yöndür, ama sınırsızdır. Hedef olarak kabul edilir, kapsam olarak §8'deki tabloya tabidir.

---

## 7. Başarı ölçüsü

| Ölçü | Bugün | Hedef |
|------|-------|-------|
| Sabah panel turu sayısı | ~8 | 1 |
| Tüm satıcı × pazaryeri siparişlerinin tek ekranda görünmesi | yok | var |
| Kargo etiketlerinin tek yerden çıkması | yok | var |
| Stoktan düşen satış kanalı sayısı | API'li kanallar | dördü |
| Bir ürünü tüm pazaryerlerine çıkarma | pazaryeri başına elle kategori eşleştirme | tek işlem |
| Dropshipping ürünlerinin pazaryerlerine çıkması | hiç yapılamıyor | yapılır |
| Bir müşterinin geçmişini görmek | 8 panel gezmek | tek yerde |

Her pazaryerinin kendi sipariş durumları da bu ekranda, kendi pazaryerindeki haliyle görünür — kanonik duruma çevrilerek değil, yanında.

---

## 8. Kapsam

| Alan | Durum |
|------|-------|
| Pazaryeri sipariş toplama (üç erişim seviyesi) | **İçeride** |
| Kargo etiketi ve gönderi hazırlama | **İçeride** |
| Stok — tek havuz, dört kanal | **İçeride** |
| Ürün/katalog, pazaryerine gönderim ve durum takibi | **İçeride** |
| Kategori ve öznitelik eşleştirme | **İçeride** |
| Dropshipping — hem alınan hem verilen taraf | **İçeride** |
| Fiyatlandırma — klasik yöntemler ve maliyete dayalı hesap | **İçeride** |
| Müşteri yönetimi | **İçeride** |
| Faturalama — fatura kesme, e-fatura / e-arşiv | **Planlı** |
| Birden fazla kargo sağlayıcısının sisteme eklenmesi | **Planlı** |
| Bulut dağıtım ve mobil erişim | **Planlı** |
| Kimlik ve yetkilendirme | **Planlı** |
| Muhasebe — defter, beyanname, mizan | **Dışarıda** |
| Taşıyıcı operasyonu — rota, araç, şube, zimmet | **Dışarıda** |

**"Planlı" ne demek:** harita tam olur, kod tam olmaz. Planlı bir alan bu belgede ve context map'te yerini alır, ama sırası gelmeden kodda boş bir modül açılmaz. Önceki denemede açılıp boş kalan modüller bu kuralın sebebidir.

**Kargo sınırı:** FullEntegre kargo *taşımaz*, kargo *sipariş eder*. Taşıyıcının kendi problemleri (rota, araç, şube, zimmet) kapsam dışıdır; satıcının gönderi tarafı (sağlayıcı ve kargo firması seçimi, gönderi oluşturma, barkod, takip, iade) kapsam içidir.

Burada bir düzeltme var: firmanın hiçbir kargo firmasıyla anlaşması yok. Aracı kargo servisiyle de anlaşma yok — üyelik var, bakiye yükleniyor ve her gönderide dönen fiyatlar arasından kargo firması seçiliyor. Yani "kargo anlaşması yönetimi" diye bir iş bugün mevcut değil; planlı olan şey, sisteme birden fazla kargo sağlayıcısının eklenebilmesi.

**Kapalı servis kararı:** kategori eşleştirme ve maliyet hesabının mekanizması FullEntegre'nin **ayrı bir servisinde** çalışır; ana kod tabanı o servise bir port arkasından istek atar. Core'u core yapan şey büyük ölçüde bu servistir, bu yüzden mekanizması açık kaynakta paylaşılmaz. Sınırın buradan geçmesi aynı zamanda tasarımsal olarak da doğrudur: ana uygulama bu hesabın *nasıl* yapıldığını bilmez, yalnızca sorar ve cevabı alır.

---

## 9. İlkeler ve kısıtlar

1. **FullEntegre pazaryeri panelini kilitlemez.** Panelden yapılan işlem sistemi, sistemden yapılan işlem paneli bozmaz. Kullanıcı FullEntegre'yi kullanmaya başladı diye kendi pazaryeri panelini kullanamaz hale gelmez.
2. **Ürün verisi iki yönlü yansır.** Fiyat, stok, ürün bilgisi, ürün durumu — sistemde değişen pazaryerinde görünür, pazaryerinde değişen sistemde görünür. Tek yönlü gönderim yok.
3. **Otomasyonun bedeli kayıttır.** Bir kararı insan değil bir kural veriyorsa, sebebi yazılır. Binlerce ürünün durumu kurallarla değişecekse, "bu ürün neden bu duruma geldi" sorusunun cevabı bir yerde duruyor olmak zorundadır. Bu kaydın kapsamı ve biçimi tasarım aşamasına aittir.
4. **Tek kiracı, çok satıcı.** Yazılım ilk aşamada yalnız bu firma için çalışır. "Müşteri" kelimesi bu belgede son müşteriyi anlatır (pazaryeri, web sitesi, dropshipping, perakende, toptan müşterileri), kiracıyı anlatmaz. Çok kiracılılık kapsamda değildir.
5. **Yerel (FullEntegre) ürün ve sipariş statüsü ile pazaryeri ürün ve sipariş statüsü yan yana yaşar.** Biri diğerine çevrilmez; ikisi birlikte görünür.
6. **Hiçbir pazaryerinin modeli kanon kabul edilmez.** Döküm boyunca ölçü dört pazaryeri değil, elli pazaryeri oldu: anlatılan her şeyin pazaryeri sayısı arttığında da geçerli kalması gerekiyor. Aynısı tedarikçiler için de geçerli.
7. **Kimlik bilgileri (API anahtarı, şifre) hiçbir belgeye, koda ya da kayda yazılmaz.**

### Çalışma ortamı — bir tasarım kısıtı olarak

İlk aşamada yerel ağda çalışır: backend ofisteki bir bilgisayarda, aynı ağa bağlanan kullanıcılar masaüstü uygulamasıyla bağlanır. Eşzamanlı kullanıcı sayısı bir elin parmakları kadardır; bu yüzden yoğun eşzamanlılık koruması (optimistic locking gibi) gerekmez. Bulut dağıtım ve mobil erişim planlıdır ama ilk sürümde yok.

### Kullanıcılar ve roller

Bugün iki kişi kullanıyor:

- **Operasyon:** sipariş toplama, kargo etiketi, ürün ekleme, stok, dropshipping yönetimi.
- **İşletme sahibi:** kendi panelini takip ediyor, fiyat değiştiriyor, kampanyalara katılıyor, iade taleplerine ve müşteri sorularına bakıyor.

İş büyüdüğünde ürün/kargo operasyonu ile stok ayrı kişilere geçecek. Bu, iş akışında sorumluluğun el değiştirdiği bir nokta olduğu için tasarımda sınır ipucu olarak değerlendirilecek.

---

## Sonraki adım

Event storming'in **aşama 1'i bitti**: dokuz akış dökümü
[`01-event-storming/01-akislar/`](../01-event-storming/01-akislar/) altında.

Sırada aşama 2 (olayların tek zaman çizgisine taşınması) ve aşama 3 (kümeler ve pivotal
olaylar, aday sınırlar) var. Ondan sonra sırayla: subdomain sınıflandırma, bounded context
sınırları, context map, ortak dil sözlüğü.

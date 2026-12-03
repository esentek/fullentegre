# 02 · Subdomain sınıflandırması

> **Son güncelleme:** 24 Kasım 2026

Aşama 3'ün çıktısı on iki aday subdomain'di. Bu belgedeki nihai liste, o adaylar üzerinde
domain expert ve geliştirici olarak yapılan fikir alışverişi sonucunda belirlendi. Adayların
bir kısmı tek alanda birleşti, biri ikiye ayrıldı, dökümde karşılığı olmadığı için görünmeyen
iki alan listeye eklendi. Her alanın hangi adaylardan geldiği kendi başlığında yazılı.

Belgenin çıktısı iki şey: **on alanlık nihai subdomain listesi** ve her alanın **core,
supporting ya da generic** olarak işaretlenmiş hâli.

## Burada sorulan soru değişiyor

Aşama 3'te soru "iş hangi parçalara ayrılıyor" idi ve ölçü, yapılan işin ve sorumluluğun
nerede değiştiğiydi. Bu adımda soru değişiyor: **hangi alan firmayı rakiplerinden ayırıyor,
hangisi yalnızca gerekli, hangisi hazır alınabilir.** Ölçü artık dil ya da sorumluluk değil,
rekabet.

Bir işletmede her alan aynı değerde değildir. Bazıları o işletmenin para kazanma biçiminin
kendisidir; bazıları olmadan iş yürümez ama iyi olmaları rekabet getirmez; bazılarının problemi
ise herkes için aynıdır ve çoktan çözülmüştür. DDD bu üçüne ad verir:

| Etiket | Ne demek | Pratik sonucu |
|---|---|---|
| **Core** | Firmanın rakiplerinden ayrıldığı yer. Burada kötü iş yapılırsa iş kaybedilir. | En iyi emek buraya gider, dışarıdan alınmaz |
| **Supporting** | Firmaya özel ama ayırt edici değil. Olmazsa iş yürümez, iyi olması fark yaratmaz. | Yeterince çalışan en basit hâli yeter |
| **Generic** | Problemi herkes için aynı; çözülmüş ve satılıyor. | Yazılmaz, entegre edilir |

Sınıflandırmanın tek işi bu: **emeğin nereye konacağını söylemek.** Her alan core olursa
hiçbiri core olmaz.

### Ölçü çubuğu

Core kararı "kime göre" sorusuna bağlıdır ve iki okuma mümkündü: firmanın kendi rekabetine göre
ya da FullEntegre'nin bir yazılım olarak piyasadaki karşılıklarına göre. İkincisi seçildi. Bunun
sebebi vision'ın §5'te zaten o gözle yazılmış olması: *piyasadaki entegratörler tek satıcının
çok pazaryerini çözer.*

Yani her alan için sorulan soru şu: **bu işi piyasadaki bir entegratör zaten çözüyor mu, yoksa
FullEntegre'nin orada yaptığı şey onlarda yok mu?**

## Nihai liste

| # | Alan | İngilizce | Etiket |
|---|---|---|---|
| 1 | Pazaryeri ve site bağlantıları | `Sales Platform Accounts` | **core** |
| 2 | Sipariş yönetimi | `Order Management` | **core** |
| 3 | Katalog yönetimi | `Catalog Management` | **core** |
| 4 | Stok | `Inventory` | **core** |
| 5 | Üretim | `Manufacturing` | supporting |
| 6 | Stoksuz tedarik | `Dropship Sourcing` | supporting |
| 7 | İş ortakları | `Business Partner Management` | supporting |
| 8 | Kargo | `Shipping` | generic |
| 9 | Faturalandırma | `Invoicing` | generic |
| 10 | Kimlik ve erişim | `Identity & Access` | generic |

```mermaid
flowchart TB
    subgraph CORE["Core — firmayı ayıran alanlar"]
        direction LR
        C1[Pazaryeri ve site<br/>bağlantıları]
        C2[Sipariş yönetimi]
        C3[Katalog yönetimi]
        C4[Stok]
    end

    subgraph SUP["Supporting — gerekli, ayırt edici değil"]
        direction LR
        S1[Üretim]
        S2[Stoksuz tedarik]
        S3[İş ortakları]
    end

    subgraph GEN["Generic — hazır alınır"]
        direction LR
        G1[Kargo]
        G2[Faturalandırma]
        G3[Kimlik ve erişim]
    end

    CORE --> SUP --> GEN
```

---

## Core subdomain'ler

Dört alan core olarak işaretlendi. Dördünün de ortak özelliği şu: piyasadaki entegratörlerin ya
hiç yapmadığı ya da yalnızca API ile bağlanabilen kanallar için yaptığı bir işi, FullEntegre'nin
bütün kanallar için yapıyor olması.

### 1 · Pazaryeri ve site bağlantıları

**Hangi adaylardan geldi.** Aday listesinde ayrı bir madde olarak yoktu. Kanıtı iki yerde
dağınık duruyordu: `Siparişin toplanması` kümesinin dilinde (panel, oturum, doğrulama, tur) ve
akış 8'in hot spot'ında — firmada hangi satıcının hangi pazaryerinde hesabı olduğunu gösteren
toplu bir kayıt yok, bilgi satıcının kendi panelinde duruyor.

**Ele aldığı problem.** Firmanın işi tek bir pazaryerinde değil, birden fazla satıcının birden
fazla pazaryerindeki hesaplarında yürüyor. Her satıcıyla kurulan ilişkinin erişim seviyesi
farklı: bazılarının API'si alınabiliyor, bazılarında yalnızca panele girilebiliyor, bazılarında
ikisi de yok. Bu seviye, o satıcının siparişinin hangi kapıdan geleceğini doğrudan belirliyor.
Web siteleri de aynı türden bir bağlantı; ileride ikinci bir site eklendiğinde yapılacak iş,
yeni bir satıcı hesabı eklemekle aynı işe dönüşüyor.

Bugün bu bilginin firmada bir karşılığı yok. Hangi satıcının nerede hesabı olduğu ve o hesaba
nasıl erişildiği kimsenin tuttuğu bir kayıt değil.

**Niçin core.** Piyasadaki entegratörler tek satıcının çok pazaryerini çözüyor; çoğaltılan eksen
satıcı olduğunda hazır bir karşılığı yok. Firmanın asıl işi de toplu dropshipping
tedarikçiliği, yani satıcılara kendi ürününü stoksuz sattırmak. Bu işin birimi tam olarak
`(satıcı × pazaryeri)` çifti ve onun sahibi bu alan.

**Core'u taşıyan kısım:** `(satıcı × pazaryeri)` ekseninin kendisi ve her çiftte hangi erişim
seviyesinin geçerli olduğu.

### 2 · Sipariş yönetimi

**Hangi adaylardan geldi.** Üç aday burada birleşti: `Siparişin toplanması`, `Paket` ve
`Sapmalar`. Paket hazırlama ayrı bir aday olarak durmuştu çünkü kendi kuralları var; iptal ve
iade ise aşama 3'te açık soru olarak bırakılmıştı. İkisi de aynı siparişin hayatının devamı
olduğu için tek alanda toplandı.

**Ele aldığı problem.** Sipariş dört satış kanalından ve üç erişim seviyesinden geliyor, ama
bugün tek bir sipariş kavramı yok. Pazaryeri ve web sitesi siparişleri kendi sistemlerinde
oluşuyor. Toptanda sipariş sözlü alınıyor ve hiçbir yere yazılmıyor; yazılı hâli ancak fatura
kesilirken fatura kalemi olarak ortaya çıkıyor. Dükkândaki satışta sipariş diye bir kayıt hiç
tutulmuyor. Paneline erişilemeyen satıcılarda ise sipariş, sipariş olarak değil, WhatsApp'tan
gelen bir kargo etiketi olarak geliyor.

Siparişin görülmesi için her sabah panel panel dolaşılıyor ve dolaşılacak hesap sayısı satış
hacmiyle değil satıcı sayısıyla büyüyor. Siparişin arkasından gelen işler de bu alanda: hazırlık
kararı, paketin oluşması ve gerektiğinde bölünmesi, etiketin basılması, kargo kodu
geçersizleştiğinde paketin baştan hazırlanması, iptal ve iade.

**Niçin core.** Ayırt edici olan, siparişlerin tek ekranda toplanması değil; onu her entegratör
yapıyor. Ayırt edici olan, **siparişin sisteme girmesi için API'nin şart olmaması.** Piyasadaki
entegratör siparişi yalnızca API'den alır, API yoksa o sipariş onun için yoktur. FullEntegre'de
sipariş hangi kapıdan gelirse gelsin — API'den, panelden, barkod okutularak, elle girilerek ya
da mobil uygulamaya düşen bir etiketten — aynı kavrama bağlanıyor.

Alanın en zor vakası da core'un durduğu yer: paneline erişilemeyen satıcının siparişi. Üç
kanalda bugün hiç sipariş kaydı olmadığı için bu alan var olan bir işi iyileştirmiyor, hiç
olmayan bir kavramı kuruyor.

**Core'u taşıyan kısım:** API'siz kanallardan sipariş girişi; mekanizma ne olursa olsun tek
sipariş kavramı.

### 3 · Katalog yönetimi

**Hangi adaylardan geldi.** İki aday birleşti: `Katalog` ve `İlanın pazaryerinde yaşaması`.
Tartışma sırasında ayrı bir `Fiyatlandırma` alanı da önerildi ve sonra bu alana dâhil edildi;
gerekçesi aşağıdaki *Kararlar* bölümünde.

**Ele aldığı problem.** Ürünün satılabilir tarifi — adı, görseli, barkodu, kategorisi,
özellikleri, varyantları — bir kere hazırlanıyor, sonra her satış kanalına ayrı ayrı giriliyor.
Zorlayan kısım kategori ve zorunlu özellikler: her pazaryerinin kendi kategori ağacı ve kendi
zorunlu alan listesi var, bu yüzden eşleştirme pazaryeri başına elle yapılıyor. Dropshipping
ürünlerinin bugüne kadar hiçbir pazaryerine çıkarılamamış olmasının sebebi de bu.

İlan, pazaryerine gönderildikten sonra orada kendi hayatını yaşıyor: onaya giriyor, onaylanıyor
ya da reddediliyor, revize isteniyor, pasife alınıyor, arşivleniyor. Aynı ürün bir pazaryerinde
satışa açılırken diğerinde açılmayabiliyor.

Fiyat da bu alanda duruyor. Satış fiyatı pazaryeri başına farklı olabiliyor, çünkü her
pazaryerinin kesintisi farklı. Maliyete dayalı hesap bugün Excel'de yapılıp panele elle
giriliyor; kesinti fiyata, fiyat kesintiye bağlı olduğu için hesap kapalı bir formülle
çözülmüyor.

**Niçin core.** Kataloğun kendisi — ad, görsel, barkod, varyant — her entegratörde var ve ayırt
edici değil. Ayırt edici olan iki parça: pazaryerleri arasındaki kategori ve öznitelik farkının
çözülmesi, ve kesintiler altında hedef kârı veren satış fiyatının bulunması. Vision §8 bu
ikisinin mekanizmasının ayrı bir serviste, port arkasında çalışacağını ve core'u core yapan
şeyin büyük ölçüde o servis olduğunu yazmıştı.

**Core'u taşıyan kısım:** kategori ve öznitelik eşleştirme; maliyete dayalı fiyat hesabı.

### 4 · Stok

**Hangi adaylardan geldi.** `Stok` adayı olduğu gibi geldi. Üzerine, aday listesinde
`Üretim ve tedarik` kümesinin içinde duran **mal girişi** eklendi.

**Ele aldığı problem.** Stoğu olan beş tür şey var: satılabilir ürün, bileşen, yarı mamul, ürün
ambalajı, bir de sevkiyat ambalajı ve sarf malzemesi. Bunlardan yalnız birinin yazılı bir sayısı
var — panellere elle girilen adet — ve o sayı da diğerlerinden türüyor: bileşenli bir üründen
kaç tane satılabileceği, rafta duran bileşenlere bakılarak çıkıyor.

Düzenli sayım yapılmadığı için panele yazılan sayı ile raftaki gerçek arasında sürekli bir kayma
var. Her panelde ayrı bir adet duruyor ve hiçbiri diğerini bilmiyor; biri değiştiğinde diğerleri
elle düzeltiliyor. Dükkândan nakit çıkan ürün ve toptan satılan ürün hiçbir yerden düşmüyor.

**Niçin core.** Stok takibinin kendisi ayırt edici değil; klasik entegratörlerde de var. Ayırt
edici olan, **dört satış kanalının tamamının aynı havuzdan düşmesi** — dükkândan nakit çıkan
ürün ve toptan satış dâhil. Klasik entegratörler yalnız API ile bağlı kanalları görüyor, diğer
ikisi onların görüş alanında yok. İkinci ayırt edici nokta, bileşenli üründe adedin reçeteden
türemesi.

**Core'u taşıyan kısım:** dört kanalın tek havuzdan düşmesi; adedin reçeteden türemesi.

---

## Supporting subdomain'ler

Üç alan supporting. Üçü de firmaya özel, üçü de olmadan iş yürümez, ama hiçbiri firmanın
rekabetini belirlemiyor. İkisi core alanlara girdi veriyor.

### 5 · Üretim

**Hangi adaylardan geldi.** `Üretim ve tedarik` adayından, mal girişi çıkarılarak.

**Ele aldığı problem.** Firma sattığı ürünlerin bir kısmını kendisi oluşturuyor. Bazı ürünler
bileşenlerinden birleştiriliyor, bazıları fasona gönderilen yarı mamulden üretiliyor. Bu alanın
işi adet tutmak değil, **tarifi ve dönüşümü** bilmek: hangi ürün hangi bileşenlerden kaçar adet
oluşuyor, hangi yarı mamulden hangi ürün çıkıyor, dönüşümde ne kadarı fire oluyor.

Bugün reçete hiçbir yerde yazılı değil. "Bu üründen kaç tane hazırlanabilir" sorusu ancak akılda
cevaplanabiliyor. Fasona giden ve geri gelen adet de yazılmadığı için yarı mamul fasondayken ne
kadarının geri geleceği bilinmiyor.

**Niçin supporting.** Sözlüğü bütün iş içinde kendine ait tek sözlük; yarı mamul, bileşen,
fason, fire, reçete kelimeleri başka hiçbir alanda geçmiyor. Yani alan olarak sağlam. Ama
firmanın rekabetini belirleyen şey üretimi değil: hiçbir satış kanalını tanımıyor, kanal sayısı
artsa etkilenmiyor. Buna karşılık iki core alana girdi veriyor — reçete `Stok`a, maliyet
`Katalog`taki fiyat hesabına.

### 6 · Stoksuz tedarik

**Hangi adaylardan geldi.** İki aday birleşti: `Tedarikçi kataloğu` ve `Dropshipping tedariki`.
İkisinde de karşı taraf aynı, iş ilişkisi aynı, dil aynı; biri o ilişkinin veri ucu, diğeri
sipariş ucu.

**Ele aldığı problem.** Firma yalnızca kendi ürününü satmıyor; bir tedarikçiyle bayilik kurup
onun ürünlerini de satıyor. Ürün firmada hiç var olmuyor, bir XML satırı olarak geliyor.
Tedarikçinin biçimi standart değil, değişiklik bildirimi yok, fiyat ve adet habersiz
değişebiliyor. Gelen adet tedarikçinin beyanı; firma onu ne doğrulayabiliyor ne
değiştirebiliyor.

Sipariş geldiğinde ürün raftan alınmıyor, tedarikçiden satın alınıyor: ürünler onun sitesinde
sepete ekleniyor, ödeme yapılıyor, kargo kodu ona bir gönderim talimatı olarak giriliyor. İade
tarafında risk firmada kalıyor, bazı tedarikçiler iadeyi hiç kabul etmiyor.

Alanın yapısal işi, tedarikçinin dünyasını firmanın dünyasına çevirmek. Çeviri burada yapıldığı
sürece `Katalog yönetimi` tedarikçi diye bir şey olduğunu bilmek zorunda kalmıyor.

**Niçin supporting.** XML entegrasyonu piyasada yaygın bir özellik, ayırt edici değil. Ayırt
edici olan, dropshipping ürününün bütün pazaryerlerine çıkabilmesi, ve onu sağlayan şey kategori
eşleştirme — yani `Katalog yönetimi`nin core parçası. Bu alana düşen kısım, ortak akışa girmeden
önceki ve çıktıktan sonraki iki uç.

### 7 · İş ortakları

**Hangi adaylardan geldi.** `Taraflar ve kimlik` adayından; adın ikinci yarısı düştü, kapsamı
aynı kaldı.

**Ele aldığı problem.** Firmayla ilişkisi olan herkes bugün tek bir kayıt türünde duruyor: cari
hesap. Satıcı da, dropshipping yapan satıcı da, toptan alan da, son müşteri de, tedarikçi de,
fasoncu da aynı türde. Rol diye bir kavram yok, oysa aynı kişi aynı anda birkaç rolü birden
taşıyabiliyor; bir satıcı aynı zamanda toptan müşteri olabiliyor ve bu hiçbir yerde görünmüyor.
Firma kendisi de bir taraftır — faturada düzenleyen taraf olarak ve API bağlantılarının asıl
sahibi olarak kendi kaydına ihtiyaç duyuyor.

Alanın kuralı iki cümle: **bir taraf tek kayıttır; rol ayrı bir kavramdır ve bir taraf aynı anda
birkaç rol taşıyabilir.** Firmanın rolü `sahip` (`Owner`); her kurulumda yalnız bir tane olur.

İkinci iş, aynı tarafın farklı yerlerdeki kayıtlarını birbirine bağlamak. Site üyeliği ayrı,
pazaryerinden düşen müşteri ayrı, cari hesap ayrı duruyor ve aralarında ortak bir anahtar yok.
Bir müşterinin geçmişini görmek için bugün sekiz panel geziliyor.

**Niçin supporting.** Kanallar arası müşteri tanıma ayırt edici bir parça, ama ortak anahtar
olmadığı için kesin sonuç vermiyor ve alanın tamamını core yapacak ağırlıkta değil. Alanın kendi
başına durmasının sebebi şu: neredeyse her alan ona dokunuyor — mal girişinde tedarikçi, fasonda
fasoncu, siparişte müşteri, faturada cari — ama hiçbiri sahibi olamaz. Ortak kullanılan bir
kayıt birinin içine gömülürse diğerleri ona bağımlı hâle gelir.

---

## Generic subdomain'ler

Üç alan generic. Üçü de gerekli, ama üçünün de problemi firmaya özel değil; çözümleri piyasada
mevcut.

### 8 · Kargo

**Hangi adaylardan geldi.** `Gönderi` adayından. Ad değişti, çünkü alan hem kargo firmalarını
hem de birden fazla firmayı bir arada sunan kargo servisini kapsıyor.

**Ele aldığı problem.** Paketin dışarı çıkışı. Gönderi bugün kargo servisi üzerinden elle
oluşturuluyor, ürün ve desi bilgisi her seferinde giriliyor, dönen fiyatlar arasından kargo
firması seçiliyor. Kargo kodunu dört ayrı taraf üretebiliyor ve kodun doğduğu an pazaryerine
göre kayıyor: kimisinde sipariş düşer düşmez, kimisinde paket hazırlandığında. Kod
geçersizleştiğinde pakete yapıştırılmış etiket de geçersiz kalıyor.

**Niçin generic.** Kargo servisi hazır bir hizmet ve alanın olaylarının çoğunu firma değil o
servis ile kargo firmaları doğuruyor; firmanın yaptığı şey istek göndermek ve seçim yapmak.
Vision'ın çizdiği sınır da burada: FullEntegre kargo taşımaz, kargo sipariş eder.

### 9 · Faturalandırma

**Hangi adaylardan geldi.** `Belge ve para` adayından. Ad daraltıldı, çünkü para tarafı —
tahsilat, ödeme, cari bakiye — henüz hiç dökülmedi ve "para" diyen bir ad elde olmayan bir
yeteneği vaat ediyor.

**Durumu: şimdilik boş.** Fatura akışı dökümde en sona bırakıldı; akış listesinde onuncu sıra
"şimdilik ele alınmıyor" olarak duruyor. Alan haritada yerini alıyor, içeriği sırası geldiğinde
dolduruluyor.

**Niçin generic.** Faturalandırma çözülmüş bir problem ve firma bugün onu zaten dışarıdan
kullanıyor. Burada dikkat edilecek şey etiketin kendisi değil, sonucu: bugün o dış uygulama
faturanın yanında üç sorumluluğu daha taşıyor — tarafların tek kaydı, toptan siparişin tek
yazılı hâli ve mal girişinin tek izi. Generic etiketi bu üçünün geri alınmasını zorunlu kılıyor.
Dışarıda kalması gereken tek şey faturanın kendisi.

### 10 · Kimlik ve erişim

**Hangi adaylardan geldi.** Aday listesinde yoktu. Dökümde karşılığı yok, çünkü ortada bir
sistem yok; vision §8'in kapsam tablosunda "planlı" olarak duruyordu.

**Ele aldığı problem.** Uygulamayı kullanan kişilerin kim olduğu, hangi rolü taşıdığı ve neye
erişebildiği. Bugün iki kişi kullanıyor ve ikisi de her şeye erişiyor. Vision, iş büyüdüğünde
ürün ve kargo operasyonu ile stoğun ayrı kişilere geçeceğini yazmış; o noktada kimin neyi görüp
değiştirebileceğinin bir karşılığı olması gerekiyor.

Kullanıcılar firmanın kendi çalışanları. Satıcılar bu uygulamanın konusu, kullanıcısı değil;
vision'ın dördüncü ilkesi gereği yazılım tek kiracı için çalışıyor.

**Niçin generic.** Kimlik doğrulama tamamen çözülmüş bir problem. Yetkilendirmenin bir kısmı iş
bilgisi taşıyor — fiyatı kimin değiştirebileceği gibi — ama bu da alanı generic olmaktan
çıkarmıyor; kuralların kendisi ilgili alanlardan geliyor, bu alan yalnızca "kim" sorusunu
çözüyor.

---

## Aday listesinden buraya

| Aşama 3'teki aday | Nereye gitti |
|---|---|
| Siparişin toplanması | 2 · Sipariş yönetimi — bağlantı tarafı 1'e ayrıldı |
| Paket | 2 · Sipariş yönetimi |
| Sapmalar | 2 · Sipariş yönetimi |
| Katalog | 3 · Katalog yönetimi |
| İlanın pazaryerinde yaşaması | 3 · Katalog yönetimi |
| Stok | 4 · Stok |
| Üretim ve tedarik | 5 · Üretim — mal girişi 4'e taşındı |
| Tedarikçi kataloğu | 6 · Stoksuz tedarik |
| Dropshipping tedariki | 6 · Stoksuz tedarik |
| Taraflar ve kimlik | 7 · İş ortakları |
| Gönderi | 8 · Kargo |
| Belge ve para | 9 · Faturalandırma |
| *(aday değildi)* | 1 · Pazaryeri ve site bağlantıları |
| *(aday değildi)* | 10 · Kimlik ve erişim |

## Vision'ın core hipotezi sınandı

Vision §6 dört maddeyi core adayı olarak yazmış ve bunların hipotez olduğunu, kararın bu adımda
verileceğini belirtmişti. Dördü de ayakta kaldı:

| Vision'daki hipotez | Sonuç |
|---|---|
| Çok satıcılı pazaryeri operasyonu | Doğrulandı, **ikiye ayrıldı**: bağlantıların yönetilmesi (1) ve siparişin toplanması (2) |
| Çok kanallı tek stok havuzu | Doğrulandı — 4 |
| Kategori ve öznitelik eşleştirme | Doğrulandı — 3'ün core parçası |
| Maliyete dayalı fiyatlandırma | Doğrulandı — 3'ün ikinci core parçası |

Hipotezin tamamen doğrulanması beklenen bir sonuç değildi; doğrulanmasının sebebi vision'ın
bunları baştan dikkatli yazmış olması. Tek değişiklik, birinci maddenin iki ayrı alana
ayrılması: bağlantıların kaydı ile siparişin toplanması aynı iş değil, ama ikincisi birincisi
olmadan yürümüyor.

## Kararlar ve gerekçeleri

Aşağıdaki kararlar, aşama 3'ün bıraktığı açık soruların cevabı ya da belgelerin ötesine geçen
tercihler. Gerekçeleriyle birlikte burada duruyorlar.

**Katalog bölünmedi.** Aşama 3, `Katalog` kümesini çatlak verenler arasına koymuştu:
pazaryerinde kategori hazır bir ağaçtan seçiliyor ve zorunlu özellik listesi geliyor, sitede
ağacın sahibi firma; varyant da ikisinde ters davranıyor. Buna rağmen alan bölünmedi, üstüne
ilan yaşam döngüsü ve fiyat da eklendi. Gerekçe: bu çatlak bir **model** farkı, yani aynı işin
iki hedef sistemin farklı kısıtları altında karşılanması. Model farkı subdomain'i değil bounded
context'i böler; kararı `03-bounded-contexts/` adımına ait.

**Fiyatlandırma ayrı alan olmadı.** Tartışma sırasında ayrı bir `Fiyatlandırma` alanı önerildi.
Vazgeçilmesinin sebebi şu: fiyat çoğu kanalda hesaplanan değil, verilen bir girdi — toptanda
müşteriye ve miktara bakılarak o an söyleniyor, dükkânda sözlü veriliyor, kendi ürünlerinde
Excel'de hesaplanıp panele elle giriliyor. Ayrı durmayı hak eden şey fiyatın kendisi değil,
kesintiler altında hedef kârı veren fiyatı bulan hesap. O hesap da `Katalog yönetimi`nin core
parçası olarak duruyor ve mekanizması zaten ayrı serviste çalışacak.

**İptal ve iade sipariş yönetimine girdi.** Aşama 3 bunu açık soru bırakmıştı: tek küme mi, her
kanalın kendi sapma tarafı mı? Karar tek alan oldu, çünkü yapılan iş aynı siparişin hayatının
devamı. Kanal başına üç ayrı para yolu olması bir model farkı ve o fark bounded context
tartışmasına taşınıyor.

**İade kararı ile iade gönderisi ayrı.** Vision, kargo sınırını anlatırken iadeyi gönderi
tarafının içinde sayıyor. Burada ikisi ayrıldı: iade talebinin değerlendirilmesi ve sonucu
`Sipariş yönetimi`nde, iade paketinin taşınması `Kargo`da.

**Mal girişi stoka taşındı.** Aday listesinde `Üretim ve tedarik` kümesinin içindeydi. Satın
alınan malın gelip rafa konması bir üretim işi değil, bir stok girişi; üretimle hiç ilgisi
olmayan al-sat ürününde de oluyor. Bu taşımayla iki alan temiz ayrılıyor: `Stok` her türün
adedini, `Üretim` tarif ve dönüşümü tutuyor.

**Dropshipping ayrı bir alan değil.** Firma dropshipping'in iki tarafında birden duruyor ve
ikisi ayrı yerlere düşüyor. Firmanın aldığı taraf `Stoksuz tedarik`te. Verdiği taraf ise ayrı
bir alan gerektirmiyor: bir satıcının firmanın ürününü stoksuz satması, erişim seviyesi ne
olursa olsun aynı iş ilişkisidir; bağlantısı 1'de, siparişi 2'de, ürünü 3'te, cari hesabı 7'de
duruyor. İleride kendi kataloğumuzun XML olarak yayınlanması gündeme gelirse bu da yeni bir alan
açmaz, var olan bağlantı alanına bir bağlantı türü olarak girer.

**Çok kiracılılık kapsam dışı.** Vision'ın dördüncü ilkesi gereği yazılım tek kiracı için
çalışıyor; satıcılar sistemin konusu, kullanıcısı değil. Bu kararın bir yan sonucu kayda değer:
iş birimi baştan `(satıcı × pazaryeri)` olarak kurulduğu için, ileride çok kiracılı bir sürüm
gündeme gelirse yalnızca iki alan etkilenir — `Kimlik ve erişim` ve `Pazaryeri ve site
bağlantıları`. Diğer sekiz alan değişmez.

## Kanıt seviyesi

Üç alan diğerleriyle eşit ağırlıkta okunmamalı:

| Alan | Kanıt durumu |
|---|---|
| **Stoksuz tedarik** | Gözlem beş ürünlük bir denemeye dayanıyor. Süreç bugün yürümüyor; vision bunu var olan bir işin iyileştirilmesi değil, yeni kurulan bir yetenek olarak yazmıştı. İlk gerçek kullanımda değişmesi beklenir. |
| **Kimlik ve erişim** | Bugün iki kişi var ve ikisi de her şeye erişiyor. Rol ayrımı gözlem değil, öngörü. |
| **Faturalandırma** | İçeriği hiç dökülmedi. |

## Sözlüğe gidecek maddeler

Bu adımda dört terim kararı çıktı; `05-sozluk/` adımının ilk maddeleri olacaklar.

- **Sipariş** tek kavramdır ve dükkândaki satış da bir siparişi başlatır. Tanım: bir müşteriye
  mal çıkışını doğuran taahhüt; hangi kapıdan girdiğine bakılmaz.
- **Dropshipping** kelimesi iki zıt rol için kullanılıyor: firmanın verdiği taraf ve aldığı
  taraf. Tek başına yazılmaz, hangi taraf olduğu belirtilir.
- **Taraf** tek, **rol** çoktur. Aynı taraf aynı anda birkaç rol taşıyabilir.
- **Ürün** üç ayrı şeyi anlatıyor: fiziksel ürün, katalog kaydı ve ilan.

## Sonraki adım

Bu listenin çıktısı [`03-bounded-contexts/`](../03-bounded-contexts/03-bounded-contexts.md) adımının girdisi oluyor. Orada sorulan soru yeniden
değişiyor: artık "hangi alan ayırt edici" değil, **"sınır nereden geçsin ve hangi model
kurulsun."** Ölçü de değişiyor; rekabet değil, model ve dil tutarlılığı.

Bu adımda bilinçli olarak ertelenen üç tartışma oraya taşınıyor: kataloğun pazaryeri ile site
arasında bölünüp bölünmeyeceği, iadenin kanal başına ayrışan para yolları, ve `Sipariş
yönetimi`nin üç işi birden taşıdığı için bölünmek isteyip istemediği.

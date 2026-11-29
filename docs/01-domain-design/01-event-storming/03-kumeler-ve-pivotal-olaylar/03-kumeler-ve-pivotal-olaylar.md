# 03 · Kümeler ve pivotal olaylar

> Aşama 3 · **Son güncelleme:** 23 Kasım 2026

Aşama 1'de olaylar akış akış döküldü, aşama 2'de tek bir zaman çizgisine dizildi. Elimizde 305
olay var ve hepsi aynı düzlemde duruyor. Bu adımın işi o düzlemi bölmek — ama zamanda değil,
**yapılan işte ve sorumlulukta.**

Çıktısı tek bir şey: **aday subdomain listesi.** Yani işin hangi parçalara ayrıldığının,
kanıtıyla birlikte yazılmış hâli.

## Bu adım niçin subdomain sınıflandırmasından önce

Subdomain keşfedilir, icat edilmez. Keşfetmek için kanıt gerekir: işin nerede el değiştirdiği,
kararı kimin verdiği, hangi kelimenin nerede ne anlama geldiği. O kanıtı üreten adım bu.

Tersi yapılsa — önce subdomain listesi çıkarılsa — liste gözlemden değil sezgiden gelirdi.
"Ürün yönetimi, sipariş yönetimi, stok yönetimi" gibi kulağa doğru gelen ama hiçbir şeye
dayanmayan bir bölme olurdu; mevcut yapının hataları da baştan içeri alınırdı.

Üç soru var, üçünün ölçüsü farklı, o yüzden üç ayrı adımda cevaplanıyor:

| Soru | Ölçü | Nerede |
|---|---|---|
| İş hangi subdomain'lere ayrılıyor? | yapılan işin ve sorumluluğun değişmesi | bu belge |
| Hangi subdomain firmayı rakiplerinden ayırıyor? | rekabet; piyasada hazır karşılığı var mı | `02-subdomain-siniflandirma/` |
| Sınır nereden geçsin, hangi model kurulsun? | model tutarlılığı, entegrasyon gerçekleri | `03-bounded-contexts/` |

Bu belge yalnızca birinci satırı yapıyor. Core kararı da sınır kararı da burada verilmiyor,
çünkü ölçüleri farklı.

## Nasıl ilerliyoruz

Dört adım, sırayla:

**Önce çizgiyi evrelere bölüyoruz.** Zaman çizgisinde öyle noktalar var ki öncesi ve sonrası
birbirine benzemiyor — konuşulan kelimeler değişiyor, işi yapan taraf değişiyor. Bunlara
pivotal olay deniyor ve çizgiyi kaba parçalara bölmenin en doğal yolu bunlar.

**Sonra kelimelere bakıyoruz.** İşin içinde en çok geçen altı kelimeyi alıp her birinin nerede
ne anlama geldiğini çıkarıyoruz. Bu, kümeleri sınarken kullanacağımız kanıt.

**Sonra olayları kümeliyoruz.** Aynı işin parçası olan ve sorumluluğu aynı yerde duran olayları
bir araya getiriyoruz, sonra her kümeyi üç testten geçiriyoruz.

**En sonunda kalan kümelere ad veriyoruz** ve her birinin niçin kendi başına durduğunu
yazıyoruz. O liste aday subdomain listesi oluyor.

---

## 1 · Pivotal olaylar

Pivotal olay, sürecin yön değiştirdiği noktadır. Zaman çizgisinde bir yere dikey çizgi
çekilir ve sorulur: bu çizginin solunda konuşulan kelimeler sağında da geçerli mi, işi yapan
taraf aynı mı, karar aynı kişide mi, sonrasında bambaşka bir süreç mi başlıyor? Birkaçı birden
değişiyorsa o olay pivotaldır.

Kesin bir kuralı yok; önemli olduğunu düşündüğümüz noktalara pivotal diyoruz. İşe yararlığı
şu: işin ayrıştığı yerler çoğu zaman bu noktaların üzerine oturuyor.

### Çizgiyi bölen yedi nokta

**`Ürün satışa hazır hâle geldi ve stoklandı`**

Solunda konuşulan kelimeler: yarı mamul, bileşen, fason, fire, reçete. Sağında: ürün, adet,
ilan, kategori, barkod. Fasoncu diye bir aktör solda var, sağda hiç yok. Solda yapılan iş
üretmek, sağda satmak. Üretim dünyası burada kapanıyor.

**`Ürün satışa açıldı`**

Solunda ürün var ama sipariş gelemez. Sağında gelebilir. Ürün çizgisi ile sipariş çizgisinin
birbirine değdiği kapı bu.

**`Sipariş pazaryerinde oluştu` · `Sipariş sitede oluştu`**

Solunda hiçbir taahhüt yok. Sağında bir müşteri, işlemeye başlamış bir termin ve düşmüş bir
stok var. Yükümlülük burada doğuyor ve doğuran taraf biz değiliz.

**`Bazı pazaryerlerinde kargo kodu oluştu`**

Çizgideki en keskin nokta. Solunda sipariş soyut bir kayıt, sağında fiziksel bir paket kimliği
var ve aşağıdaki her şey ona bağlanıyor: etiket, paket bölme, teslim takibi, iade. Kanıtı
dökümün içinde duruyor — kod geçersiz olduğunda basılmış etiket de geçersiz kalıyor ve paket
baştan hazırlanıyor. Aşağısı yukarısına bu kadar bağımlıysa orada bir eklem var.

**`Sipariş işleme alındı / paket oluşturuldu / onaylandı`**

Solunda sipariş hâlâ serbest, sağında gönderime taahhüt edilmiş. Bozmak için izin gerekiyor ve
bazı pazaryerleri bu izni vermiyor. Geri dönüşün zorlaştığı nokta.

**`Paket teslim alındı`**

Solunda paket bizim elimizde, her şeyi değiştirebiliyoruz. Sağında taşıyıcının elinde,
yalnızca izliyoruz. Kontrolün firmadan çıktığı an.

**`Paket müşteriye teslim edildi`**

Siparişi kapatıyor. Sağında kalan tek şey sapma: iade, eksik ürün, kayıp.

### Tartışmalı üç nokta

Bu üçünde ölçütlerden biri tutuyor, diğeri tutmuyor. Pivotal sayılıp sayılmayacakları açık.

**`Ürün onaya gönderildi`** · Ürünün kaderi burada pazaryerine geçiyor, yani sorumluluk el
değiştiriyor. Ama dil değişmiyor; iki yanında da kategori, özellik, barkod konuşuluyor. Ayrı
bir evrenin başlangıcı mı, yoksa aynı evrenin içinde bir durum değişimi mi?

**`Fatura kesildi`** · Satışın firma dışında yasal bir kaydı burada oluşuyor ve birkaç şeyin
tek izi bu fatura. Ama olay neredeyse görünmez: elle yapılan hiçbir iş yok, kimse beklemiyor.
Pivotal olmak için yeterince ağır mı?

**`Müşteri ürünü kargoya verdi`** · Ters yönlü akışı başlatıyor. Ama üç kanalda üç farklı
sonuca gidiyor — pazaryerinde pazaryeri parayı iade ediyor, sitede firma, dropshipping'de
tedarikçi firmaya firma da müşteriye. Arkasında tek bir dünya yok. Bir pivotal mi, üç mü?

### Pivotal olayın yeri pazaryerine göre kayıyor

`Bazı pazaryerlerinde kargo kodu oluştu` ile `Sipariş işleme alındı` arasındaki sıra sabit
değil. Bazı pazaryerlerinde kod sipariş düştüğü anda doğuyor, bazılarında paket hazırlandığında.
Yani iki pivotal olay kimi pazaryerinde üst üste biniyor, kimisinde arada bütün bir hazırlık
evresi duruyor.

Bu, tasarıma doğrudan baskı yapan bir gözlem: kargo kodunun varlığını ön koşul sayan bir model
bazı pazaryerlerinde çalışmaz.

---

## 2 · Aynı kelimenin altındaki farklar

Bu bölüm kanıt topluyor. İşin içinde en çok geçen altı kelimeyi alıp her birinin nerede ne
anlama geldiğini çıkarıyoruz. Amaç, kümeleri kurarken elimizde ölçülebilir bir şey olması.

Bunun bir gözlem olması önemli, çünkü problem uzayında kalmamızı sağlayan şey bu: o kelimeleri
konuşan taraf yazılım değil, işi yürüten insanlar. Depodaki kişi "stok" derken başka bir şeyi,
ilanı açan kişi aynı kelimeyle başka bir şeyi anlatıyorsa bu fark yazılımdan doğmuyor; yazılım
hiç yapılmasa da orada duruyor.

Altı kelimeyi geçtikten sonra şunu görmek gerekiyor: **hepsi aynı tür bulgu değil.** Kimisinde
kelime gerçekten iki ilgisiz şeyi anlatıyor — o zaman iş orada ayrışıyor. Kimisinde kelime tek
bir şeyi anlatıyor ama kaydı eksik, sahibi belirsiz ya da rolü ayrışmamış — o zaman ayrışma
değil, o alanın içinde çözülecek bir sorun var. Her kelimenin başında hangisi olduğu yazıyor.

### "Ürün" — gerçek ayrışma

Ürün kelimesi üç ilgisiz şeyi anlatıyor. Üçünün sahibi farklı, yaşam döngüsü farklı, kimliği
farklı.

| Anlam | Ne demek | Nerede geçiyor |
|---|---|---|
| **Fiziksel ürün** | Raftaki şey; nasıl var olduğuna göre bir tipi var | üretim ve stok tarafı |
| **Katalog kaydı** | Ürünün satılabilir tarifi: ad, açıklama, görsel, barkod, kategori, özellik | kendi katalog çalışmamız; tedarikçinin XML'i de bunun başkasına ait hâli |
| **İlan** | Pazaryerinde yaşayan, onaya tabi, kendi statüsü olan kayıt | pazaryeri panelleri |

**Fiziksel ürün.** Raftaki şey. Nasıl var olduğuna göre bir tipi var: al-sat, bileşenli ya da
yarı mamulden üretim. Tipi var ama statüsü yok — rafta duran ürün "onayda" ya da "pasif"
olmuyor.

**Katalog kaydı.** Ürünün satılabilir tarifi. Ne tipi var ne statüsü; yalnızca tarif.
Tedarikçinin XML'inden gelen satır da bir katalog kaydı, ama başkasının kaydı: firma onu
değiştiremiyor, içeriğinin doğruluğunu da bilemiyor.

**İlan.** Pazaryerinde yaşayan kayıt. Statüsü var — onayda, satışta, pasif, arşivde — ama tipi
yok. Her pazaryerinde ayrı yaşıyor; aynı ürün bir pazaryerinde onaylanıp diğerinde
onaylanmayabiliyor. Kimliği de sabit değil: hiçbir şekilde satışa açılamayan ürün farklı
barkodla yeniden eklendiğinde aynı fiziksel ürünün birden fazla ilanı ve birden fazla barkodu
oluyor. Varyantta da ayrışıyor — pazaryerinde her varyant ayrı ilan, sitede tek kayıt.

**Üçünün farkı tek bakışta görünüyor:** fiziksel ürünün tipi var statüsü yok, ilanın statüsü
var tipi yok, katalog kaydının ikisi de yok. Altı kelime içinde işin gerçekten ayrıştığını
gösteren tek kelime bu.

### "Stok" — tek kavram, kayıt eksikliği

Stok kelimesi her yerde aynı şeyi anlatıyor: bir şeyin elde kaç tane olduğu. Ayrışma yok. Ama
o "bir şey" beş ayrı tür olabiliyor ve yalnızca birinin yazılı sayısı var.

| Neyin stoğu | Yazılı sayısı | Nasıl biliniyor |
|---|---|---|
| **Satılabilir ürün** | Var — pazaryeri ve site panellerinde | Panele elle yazılıyor |
| **Bileşen** | Yok | Rafta azaldığı gözle fark ediliyor |
| **Yarı mamul** | Yok | Rafta duruyor; dışarıya çıkınca hiç |
| **Ürün ambalajı** | Yok | Reçetenin parçası gibi davranıyor ama sayılmıyor |
| **Sevkiyat ambalajı ve sarf** | Yok | Azaldığı gözle fark ediliyor |
| **Dropshipping ürünü** | Firmada yok, tedarikçinin XML'inde var | Tedarikçi bildiriyor |

**Satılabilir ürün.** Her pazaryeri paneline ve site paneline elle bir adet giriliyor;
müşterinin gördüğü ve yazılı olan tek sayı bu. Her panelde ayrı duruyor ve hiçbiri diğerini
bilmiyor, o yüzden biri değiştiğinde diğerleri elle düzeltiliyor — düzeltilmediğinde paneller
gerçekte olandan fazla gösteriyor. Düzenli sayım da yapılmadığı için panele yazılan sayı ile
raftaki gerçek arasında sürekli bir kayma var.

**Bileşen.** Rafta ürünlerden ayrı duruyor. Adedi hiçbir yerde yazılı değil; azaldığı gözle
fark edilince sipariş ediliyor. Aynı bileşen birden fazla üründe geçebiliyor, o yüzden bir
bileşen azaldığında etkilenen bütün ürünlerin satılabilir adedi birlikte düşüyor — ama bu bağ
hiçbir yerde görünmüyor.

**Yarı mamul.** Rafta duruyor, fasona gidince raftan çıkıyor ve çıkışı hiçbir yere yazılmıyor.
Dışarıdayken ne elde ne de kayıtta; kaç tane geri döneceği de baştan bilinmiyor çünkü kesim ve
fire adedi değiştiriyor.

**Ürün ambalajı.** Satılan şeyin parçası — üretilen ürün kutusuna konup kutuyla gönderiliyor.
Yani reçetedeki diğer kalemler gibi davranıyor, ama onlar gibi o da sayılmıyor.

**Sevkiyat ambalajı ve sarf.** Kargo poşeti, bant, etiket kağıdı, hediye. Bunların hangi ürün
için harcandığı söylenemiyor; her gönderide tüketiliyorlar ve tek bir ürüne bağlanamıyorlar.
Stokları da gözle takip ediliyor.

**Dropshipping ürünü.** Firmada hiç yok, o yüzden stoğu da tutulmuyor. Tedarikçinin XML'inde
bir adet geliyor ama bu firmanın beyanı değil tedarikçinin; firma onu ne doğrulayabiliyor ne
değiştirebiliyor.

**İki şey birden görünüyor.** Birincisi: beş türün yalnızca birinin yazılı sayısı var, geri
kalanı tamamen gözle takip ediliyor. İkincisi, daha ağır olanı: o tek yazılı sayı bağımsız
değil. Bileşenli üründe satılabilir adet, yazılı olmayan bileşen adetlerinin bir sonucu. Yani
yazılı olan sayı, yazılı olmayan sayılardan türüyor — tabanı kayıtsız olan bir piramidin
tepesi.

Üstüne o tek sayı arkadaki durumu da ayırmıyor: aynı adet hazır ürünü de, birleştirilmeyi
bekleyen bileşenleri de, fasonda olan yarı mamulü de anlatıyor olabiliyor. Panele bakan kişi
hangisi olduğunu göremiyor.

### "Sipariş" — tek kavram, bir kanalda kaydı hiç yok

Sipariş her yerde aynı şeyi anlatıyor: bir tarafın ürün istemesi. Ayrışma yok ama kaydı var
olup olmaması kanala göre tamamen değişiyor.

| Nerede | Kaydı | Ne farklı |
|---|---|---|
| **Pazaryeri** | Pazaryeri oluşturuyor | Kendi statü kümesi ve termini var; aşılırsa ceza geliyor |
| **Web sitesi** | Site oluşturuyor | Statü var ama elle seçiliyor; termin yok |
| **Toptan** | **Hiç kayıt yok** | Sözlü alınıyor; yazılı hâli sonradan fatura kalemi olarak doğuyor |
| **Perakende** | Kelime hiç kullanılmıyor | Satış var, sipariş yok |
| **Dropshipping** | Pazaryeri ya da site kaydı | Karşılığında firma tedarikçiye ikinci bir sipariş veriyor; orada müşteri firmanın kendisi |

**Pazaryeri ve web sitesi.** İkisi de kanalın kendi kaydını üretiyor. Aradaki termin ve statü
farkı varyasyon, anlam farkı değil.

**Toptan.** Siparişin kendisi hiçbir yere yazılmıyor. Ne istendiği ve hangi fiyatın verildiği
yalnızca konuşmada duruyor; yazılı hâline ancak fatura kesilirken, fatura kalemi olarak
kavuşuyor. Yani sipariş ile fatura arasında takip edilecek hiçbir şey yok.

**Perakende.** Sipariş diye bir şey hiç oluşmuyor. Müşteri geliyor, ürünü alıyor, gidiyor;
satışın da kaydı yok.

**Dropshipping.** Müşteri tarafı pazaryeri ya da site siparişiyle aynı. Farklı olan şey
karşılığında doğan ikinci sipariş: firma tedarikçinin sitesine girip ürünleri sepete ekliyor,
ödeme yapıyor, kargo kodunu giriyor. Burada müşteri taraf firmanın kendisi ve onay da
dönmüyor — gelen tek şey ödeme maili.

### "Kargo kodu" — tek kavram, dört ayrı üretici

Kargo kodu neredeyse her yerde aynı şeyi anlatıyor: paketi taşıma ağında tanımlayan kimlik.
Değişen şey anlamı değil, onu kimin ürettiği.

| Kimin ürettiği | Nerede |
|---|---|
| Pazaryeri | Pazaryeri siparişinde |
| Kargo servisi | Site siparişinde ve bölünen ikinci pakette |
| Satıcı | Paneline erişemediğimiz satıcıların siparişinde |
| Firma | Yalnızca eksik ürün gönderiminde |
| — | Dropshipping'de kod tedarikçiye veriliyor; anlamı burada kayıyor |

**Dört ayrı taraf üretiyor, firma yalnızca birinde.** Pazaryeri siparişinde kodu pazaryeri
veriyor, site siparişinde kargo servisi, paneline erişemediğimiz satıcıda satıcının kendisi.
Firmanın kodu kendi ürettiği tek durum eksik ürün gönderimi. Geri kalan her şeyde kod
dışarıdan geliyor ve firma ona uymak zorunda.

**Kodun doğduğu an da sabit değil.** Bazı pazaryerlerinde sipariş düşer düşmez doğuyor,
bazılarında paket hazırlanınca. Kod geçersiz olduğunda pakete yapıştırılmış etiket de geçersiz
kalıyor ve paket baştan hazırlanıyor.

**Anlamın kaydığı tek yer dropshipping.** Orada kod bir kimlik olmaktan çıkıp tedarikçiye
verilen bir gönderim talimatına dönüşüyor: tedarikçi o kodla gönderiyor ve alıcı ile adres
bilgisi kodun içinde taşınıyor. Tedarikçinin sitesine müşteriyle ilgili hiçbir şey girilmiyor,
girilen tek şey kod.

### "Taraf" — tek kavram, dört rol, tek kayıt

Taraf kelimesinde anlam kayması yok; her yerde aynı şeyi anlatıyor — firmayla iş yapan bir
kişi ya da firma. Kayan şey rol.

| Rol | Ne zaman bu ad kullanılıyor |
|---|---|
| **Satıcı** | Firmanın ürününü kendi pazaryeri hesabında satıyor |
| **Müşteri** | Firmadan ürün alıyor |
| **Dropshipping müşterisi** | Firmanın ürününü stoksuz satıyor |
| **Tedarikçi** | Firmaya ürün ya da malzeme satıyor |

**Satıcı.** Pazaryeri operasyonunda kullanılan ad. Firmanın ürününü kendi hesabında
listeliyor; paneli firmada olabiliyor da olmayabiliyor da, firma ondan komisyon alıyor.

**Müşteri.** Satış tarafında kullanılan ad. Son müşteri de, toptan alan da, satıcıların
kendisi de bu adla anılıyor, çünkü hepsi firmadan ürün alıyor.

**Dropshipping müşterisi.** Firmanın ürününü elinde bulundurmadan satan satıcı. Satıcıdan ayrı
bir ad ama ayrı bir taraf değil.

**Tedarikçi.** Firmaya satan taraf. Burada iki ayrı tedarikçi var ve karıştırılmamalı: ürün ve
malzeme satan tedarikçi, bir de dropshipping'in XML tedarikçisi.

**Dördü de aynı kayıtta duruyor.** Tek kayıt yeri olan fatura entegrasyonunda hepsi aynı
türde: cari hesap. Aynı kişi aynı anda satıcı, dropshipping müşterisi ve toptan müşteri
olabiliyor ve bu sıfatlar hiçbir yerde ayrışmıyor. Yani eksik olan şey kelimenin ikiye
bölünmesi değil, rolün kavram olarak hiç olmaması.

### "Fiyat" — tek kavram, üç rol

Fiyat her yerde bir tutarı anlatıyor. Ayrışma, tutarın hangi işi yaptığında.

| Rol | Ne demek | Nerede geçiyor |
|---|---|---|
| **Satış fiyatı** | Müşterinin ödediği tutar | pazaryeri, site, toptan, perakende |
| **Alış fiyatı** | Firmanın tedarikçiye ödediği tutar | üretim ve tedarik, dropshipping |
| **Referans fiyat** | Satılmayan, yalnızca gösterim için duran tutar | web sitesi, tedarikçinin XML'i |

**Satış fiyatı.** Pazaryeri başına farklı olabiliyor, çünkü her pazaryerinin komisyonu farklı.
Toptanda sabit bir liste yok, fiyat müşteriye ve miktara bakılarak o an veriliyor;
perakendede sözlü söyleniyor. Dropshipping'de ise sabit tutuluyor.

**Alış fiyatı.** Üretim ve tedarik tarafında mal girişinde doğuyor. Dropshipping'de oynak:
siparişin firmaya düştüğü an ile tedarikçiye geçildiği an arasında değişebiliyor ve geçerli
olan güncel fiyat oluyor.

**Referans fiyat.** Sitede indirimsiz fiyat ve liste fiyatı ayrı alanlar olarak giriliyor.
Tedarikçinin XML'inde de birden fazla fiyat geliyor; firma bunların arasından listeleme
fiyatını alıp kendi fiyatını ona göre belirliyor.

**Asıl ayrışma satış ile alış arasında.** Satış fiyatının kanal başına değişmesi anlam farkı
değil, aynı tutarın kanal başına ayrı değer taşıması. Satış ile alış ise gerçekten iki ayrı
iş: biri sabit tutuluyor, diğeri firmanın kontrolünde değil. Maliyete dayalı fiyatlandırma tam
bu ikisinin arasında duruyor.

### Altı kelimenin toplamı

| Kelime | Bulgu türü | İşin ayrıştığını gösteriyor mu |
|---|---|---|
| **Ürün** | Gerçek ayrışma — üç ilgisiz şey | **Evet** |
| **Stok** | Tek kavram, beş türden yalnız birinin kaydı var | Hayır — kayıt eksikliği |
| **Sipariş** | Tek kavram, bir kanalda kaydı hiç yok | Hayır — kayıt eksikliği |
| **Kargo kodu** | Tek kavram, dört ayrı üretici | Hayır — sahiplik dağınıklığı |
| **Taraf** | Tek kavram, dört rol, tek kayıt | Hayır — eksik kavram |
| **Fiyat** | Tek kavram, üç rol | Hayır — rol ayrımı eksik |

Beklenenin tersi bir sonuç. Altı kelimeden yalnız biri işin ayrıştığını gösteriyor; geri
kalan beşi **aynı işin içindeki eksikleri** gösteriyor. Bu, kümeleri kurarken işimize
yarayacak: kelime bulgusu ayrışma göstermiyorsa o kelimenin geçtiği olaylar bölünmek yerine
tek bir kümede toplanıyor.

Beşinin çözümü de ayrı ayrı sonraki adımlara gidiyor; özellikle rol ve fiyat ayrımları ortak
dil sözlüğünün (`05-sozluk/`) ilk maddeleri olacak.

---

## 3 · Olay kümeleri

Bu bölüm 305 olayı bir araya getiriyor — ama akışa göre değil. Bir arada durmalarının ölçüsü
**aynı işin parçası olmaları ve sorumluluğun aynı yerde durması.** Dil de kümenin sınandığı
yer: kümenin içinde kelimeler tek anlama geliyorsa küme sağlam, gelmiyorsa o küme bölünmek
istiyor.

Her kümeyi üç sorudan geçirdim: tek dil mi konuşuyor, sorumluluğu tek yerde mi, kanal ya da
pazaryeri sayısı arttığında ayakta kalır mı. Üçüncüsü bizde özellikle önemli, çünkü ölçü dört
pazaryeri değil elli.

Bir de şu kontrolü işlettim: bir küme tam olarak bir akış dosyasına birebir oturuyorsa
gerekçesini aradım. Yoksa keşfedilen şey işin kendi ayrımı değil, aşama 1'de akışları bölerken
yaptığımız tercihin kendisi olurdu.

| Küme | Hangi olayları topluyor | Konuştuğu dil | Sorumluluk |
|---|---|---|---|
| **Üretim ve tedarik** | Ürünün var olması; üç ürün tipinin tamamı, mal girişi, fason döngüsü | yarı mamul, bileşen, fason, fire, reçete, mal girişi | biz, fasoncu, tedarikçi |
| **Katalog** | Ürünün satılabilir tarifinin hazırlanması ve kanallara girilmesi | ad, görsel, barkod, kategori, özellik, varyant, marka, vitrin, SEO | biz; özellik listesini pazaryeri veriyor |
| **İlanın pazaryerinde yaşaması** | Onay, revize, satışa kapatma, pasife alma, arşiv, silme | onay, revize, ihlal, pasif, arşiv, statü | neredeyse tamamı pazaryeri |
| **Tedarikçi kataloğu** | XML'in gelmesi ve değişmesi, bayilik ilişkisi | XML, bayilik, link, tedarikçi kategorisi, tedarikçi barkodu | tedarikçi |
| **Siparişin toplanması** | Siparişin doğması, panellerin gezilmesi, görülmesi, onaylanması | panel, oturum, doğrulama, tur, sipariş listesi, onay bekleyen | biz; sipariş pazaryeri ve siteden geliyor |
| **Paket** | Hazırlık kararı, bölme, fiziksel hazırlık, paketin bozulması | paket, bölme, etiket, grup, işleme alma | biz; izni pazaryeri veriyor |
| **Gönderi** | Gönderi oluşturma, fiyat alma, kargo firması seçimi, taşıma, teslim takibi | gönderi, desi, bakiye, kargo firması, kargo servisi, takip | kargo servisi ve kargo firması |
| **Dropshipping tedariki** | Siparişin tedarikçiye geçilmesi, kargo kodunun verilmesi, iade | sepet, ödeme, kargo kodu, ödeme maili, iade bedeli | biz ve tedarikçi |
| **Stok** | Raf, sayım, fire, giriş ve çıkışın yazılmaması, panel eşitlemesi, sarf malzemesi | raf, adet, sayım, fire, giriş, çıkış, kritik stok | yalnızca biz |
| **Taraflar ve kimlik** | Taraf kaydının açılması, müşterinin tanınmaya çalışılması | cari hesap, unvan, vergi numarası, müşteri geçmişi | biz ve fatura entegrasyonu |
| **Belge ve para** | Fatura kesilmesi ve gönderilmesi, ödemeler | fatura, cari, ödeme | fatura entegrasyonu |
| **Sapmalar** | İptal, iade, kayıp, ceza, eksik ürün | iptal, iade talebi, ceza, eksik ürün | pazaryeri, müşteri, kargo firması, tedarikçi |

### Testi rahat geçenler

**Üretim ve tedarik** kendi sözlüğünü konuşuyor ve o sözlük başka hiçbir kümede geçmiyor.
Hiçbir satış kanalını tanımıyor; kanal sayısı artsa hiç etkilenmiyor. Akış 6'ya birebir
oturuyor ama gerekçesi var: o akış baştan doğru yerden bölünmüş.

**Tedarikçi kataloğu** da kendi başına. XML dünyasının standardı yok, bildirimi yok, kimliği
tedarikçiye özel; tedarikçi sayısı onlara çıksa yapısı değişmez.

**Gönderi** sağlam, çünkü olaylarının çoğunu biz değil kargo servisi ve kargo firması
doğuruyor. Kararın büyük kısmı dışarıda olduğunda o işin kendi başına durduğu söylenebilir.

**Stok** da testi geçiyor ama farklı bir sebeple: on bir olayının hepsini firma doğuruyor ve
hiçbiri kaydedilmiyor. Dışarıdan hiçbir şey gelmediği için düzeltecek bir kaynak da yok.
Kelime bulgusunda ayrışma çıkmadığı için bölünmüyor, tek küme olarak duruyor.

### Çatlak verenler

**Katalog** tek dil konuşmuyor. Pazaryerinde kategori hazır ağaçtan seçiliyor ve zorunlu
özellik listesi geliyor; sitede ağacın sahibi firma ve öyle bir kısıt yok. Varyant da ikisinde
ters davranıyor — pazaryerinde her varyant ayrı ilan, sitede tek kayıt. Bu küme ikiye bölünmek
isteyebilir.

**Belge ve para** eksik bir küme. Para tarafı hiç dökülemedi; elimizde yalnızca fatura var,
para akışının bilgisi firmada başka kişilerde. Bugünkü hâliyle sınanacak kadar malzeme yok.

**Sapmalar** en tartışmalısı. İptal ve iade üç kanalda üç ayrı biçimde yürüyor, özellikle para
yolu tamamen farklı: pazaryerinde pazaryeri doğrudan müşteriye ödüyor, sitede firma ödüyor,
dropshipping'de tedarikçi firmaya ve firma müşteriye ödüyor. Tek bir küme mi, yoksa her kanalın
kendi sapma tarafı mı?

### Kanal testinde kalan

**Siparişin toplanması** bugünkü hâliyle pazaryeri ve site için çalışıyor, ama paneline
erişemediğimiz satıcıların siparişi bu kümenin içinde yer bulamıyor: o sipariş sipariş olarak
hiç gelmiyor, etiket olarak geliyor. Kanal eklendiğinde kümenin şekli bozuluyor.

---

## 4 · Aday subdomain'ler

Son adım kümelere ad vermek. Subdomain, işin kendisinin böldüğü bir parçadır — bizim
böldüğümüz değil. Yazılım hiç yapılmasa da o bölünme orada durur, çünkü onu ayıran şey yapılan
işin ve sorumluluğun değişmesi.

Bu yüzden aşağıdaki liste bir sınır listesi değil. Sınırın nereden geçeceği, hangi modelin
kurulacağı ve neyin birleşip neyin ayrılacağı tasarım kararı; `03-bounded-contexts/` adımında
veriliyor. Burada her alanın yalnızca niçin kendi başına durduğu yazılı.

| Aday subdomain | Niçin kendi başına duruyor |
|---|---|
| **Üretim ve tedarik** | Sözlüğünün tamamı kendine ait: yarı mamul, bileşen, fason, fire, reçete. Hiçbir satış kanalını tanımıyor, kanal sayısı artsa etkilenmiyor. |
| **Katalog** | Ürünün satılabilir tarifi, satıldığı yerden bağımsız olarak var oluyor. Ama kategori pazaryerinde ve sitede aynı şeyi anlatmıyor; alan ikiye bölünmek isteyebilir. |
| **İlanın pazaryerinde yaşaması** | Kararların neredeyse tamamını pazaryeri veriyor. Statü kümeleri ve neyin değiştirilebilir olduğu pazaryerleri arasında en çok ayrışan şey. |
| **Tedarikçi kataloğu** | Standardı yok, bildirimi yok, kimliği tedarikçiye özel. "Ürün" burada elde duran bir şey değil, bir satır. |
| **Siparişin toplanması** | İş birimi `(satıcı × pazaryeri)`. Dolaşılacak hesap sayısı satış hacmiyle değil satıcı sayısıyla büyüyor; piyasada karşılığı bulunamamış olan şey bu. |
| **Paket** | Kargo kodu etrafında kendi kuralları var. Bölme, bozma ve etiket geçersizliği yalnızca burada anlam taşıyor. |
| **Gönderi** | Olayların çoğunu dış taraflar doğuruyor; firma istek gönderip seçim yapıyor. |
| **Dropshipping tedariki** | Sipariş karşılığında tedarikçiye ikinci bir sipariş veriliyor ve kargo kodu orada kimlik olmaktan çıkıp talimata dönüşüyor. İade riski de burada doğup firmada kalıyor. |
| **Stok** | On bir olayın hepsini firma doğuruyor ve hiçbiri kaydedilmiyor. Beş ayrı türün yalnız birinin yazılı sayısı var, o da yazılı olmayanlardan türüyor. |
| **Taraflar ve kimlik** | Dört rol var, aynı kişi birkaçını birden taşıyabiliyor ve hiçbir kayıtta ayrışmıyor. Tek kayıt yeri firmanın dışında. |
| **Belge ve para** | Satışın firma dışındaki tek yazılı hâli burada doğuyor. Para tarafı henüz dökülemedi; alan bugünkü hâliyle eksik. |
| **Sapmalar** | Ters yönlü akış kendi diliyle yürüyor. Ama kanal başına üç ayrı para yolu var; alanın tek olup olmadığı belirsiz. |

### Sonraki adımda en çok tartışılacak üç yer

Bunlar aday subdomain değil, gözlem. Ama sınır tartışması başladığında en çok buralara
dönüleceğini şimdiden söylemek mümkün.

**Kargo kodu bir eklem.** Aşağıdaki her şey ona bağlı ve dört ayrı taraf üretiyor. Üstelik
doğduğu an pazaryerine göre kayıyor, yani sabit bir yere oturmuyor.

**Stok hem en çok paylaşılan hem en sahipsiz alan.** Dört satış kanalı da ondan düşüyor,
hiçbiri onu sahiplenmiyor ve bütün olayları firmanın kendi elinde doğuyor.

**Fatura entegrasyonu üç ayrı sorumluluğu birden taşıyor.** Taraf kaydı, toptan siparişin tek
yazılı hâli ve mal girişinin tek izi — üçü de o dış uygulamada duruyor.

---

## Sonraki adım

Bu belgenin çıktısı, yani aday subdomain listesi, sınıflandırmanın girdisi oluyor:
`02-subdomain-siniflandirma/`. Orada sorulacak soru değişiyor — artık "iş hangi
subdomain'lere ayrılıyor" değil, "hangi subdomain firmayı rakiplerinden ayırıyor, hangisi
yalnızca gerekli, hangisi hazır alınabilir."

Vision'ın §6'sındaki core hipotezi de orada sınanacak: çok satıcılı pazaryeri operasyonu, çok
kanallı tek stok havuzu, kategori ve öznitelik eşleştirme, maliyete dayalı fiyatlandırma.
Vision bunları açıkça hipotez olarak yazmış; bu belgedeki aday listesiyle üst üste konduğunda
hangisinin gerçekten ayırt edici olduğu görülecek.

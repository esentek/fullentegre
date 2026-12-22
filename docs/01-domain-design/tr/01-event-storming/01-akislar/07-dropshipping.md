# Akış 7 — Dropshipping

Başkasının deposundaki ürünü kendi pazaryeri hesaplarımızda satmak: ürünün XML ile gelmesinden
siparişin tedarikçiye geçilmesine ve iadeye kadar.

Bu akış diğerlerinden bir yerde ayrılıyor. Sipariş tarafı bugün elle yürüyor ve dökülebiliyor.
Dropshipping dışı ürünlerin pazaryerlerine elle çıkarılması mümkün; dropshipping ürünlerinin
çıkarılmasının ise elle yapılabilir bir karşılığı yok: elde bir XML linki varken yazılım
olmadan yapılabilecek tek şey ürünleri tek tek kopyalayıp panele yapıştırmak. Binlerce üründe ve günlük oynayan fiyatta bunun karşılığı yok. O yüzden D
bölümünde olay yok; yalnızca biz ne yaparsak yapalım dışarıda olup bitenler yazılı.

Bu belgenin kaynağı şu: XML'den dönen üç bin ürünün arasından beş tanesi elle sisteme eklenip
pazaryerlerinde satışa açıldı ve süreç bu beş ürün üzerinden öğrenildi. Siparişin tedarikçiye
nasıl geçildiği, kargo kodunun nasıl kullanıldığı, iadenin nasıl işlediği buradan biliniyor.
Yani anlatılan süreç yaşanmış; yürümeyen şey süreç değil, ölçeği.

---

## A · Tedarikçi ve erişim

| Olay | Kim | Sıklık |
|---|---|---|
| Tedarikçi ürün kataloğunu XML olarak yayınladı | tedarikçi | çok sık |
| Tedarikçiyle bayilik anlaşması yapıldı | biz | nadiren |
| Tedarikçi bayiye özel XML linki tanımladı | tedarikçi | nadiren |
| XML linki alındı | biz | nadiren |
| Tedarikçiye dönemsel ücret ödendi | biz | nadiren |
| Tedarikçiyle çalışmaktan vazgeçildi | biz | nadiren |

Dropshipping ürünü, kataloğunu XML olarak yayınlayan toptancı firmalardan geliyor. Bu
firmaların kendi web siteleri var, XML'i orada yayınlıyorlar. Bugüne kadar iki tedarikçiyle
çalışıldı ve birinden vazgeçildi; sayının ileride onlarca olması mümkün.

Erişim iki türlü. Bazı tedarikçiler aynı linki herkese veriyor; bayi olup ücretini ödeyen o
linki kullanıyor. Bazıları ise yalnızca o bayiye tanımlı bir link veriyor. İkisinde de anahtar
ya da şifre gerekmiyor. Link sabit — bir kere alınıyor ve sürekli aynı adres kullanılıyor.

Ödeme biçimi tedarikçiye göre değişiyor: aylık, yıllık ya da paket başına.

Tedarikçi sattığımızı biliyor; satış zaten bayilik üzerinden yapılıyor.

## B · XML'in içeriği

| Olay | Kim | Sıklık |
|---|---|---|
| XML'den ürün listesi geldi | tedarikçi | çok sık |

Gelen alanlar genel olarak şunlar: ürün adı, açıklama, görsel, barkod, stok kodu, stok adedi,
fiyat, kategori, marka. Varyant tedarikçiye göre değişiyor: bazılarında varyant alanı var ama
boş geliyor, bazıları varyantlı gönderiyor.

Etiket adları her tedarikçide farklı. Ortak bir XML standardı yok. On tedarikçiyle çalışılsa
onunun yapısı da birbirinden ayrı olur.

Fiyat tek bir şey değil. Bir tedarikçi doğrudan tek bir KDV dahil fiyat gönderiyor. Bir başkası
birden fazla fiyat gönderiyor: indirimsiz fiyat, listeleme fiyatı, indirimli fiyat, KDV'siz
fiyat. Hangi alanın ne olduğu alan adından anlaşılıyor; firma bunların arasından listeleme
fiyatını alıyor ve kendi fiyatını ona göre belirliyor. Hangi alanın alınacağı her tedarikçi
için ayrı ayrı belirleniyor.

Stok gerçek adet olarak geliyor.

Kategori tedarikçinin kendi kategorisi; pazaryeri kategorisiyle hiçbir ilgisi yok. Üstelik ağaç
olarak da gelmiyor — bir ana kategori ve bir alt kategori var, altında yüzlerce ürün duruyor.

Barkod alanı ürünün barkodu olarak geliyor ve ürün başına benzersiz olduğu için kimlik yerine
kullanılıyor. Ama aynı ürün başka bir tedarikçide başka bir barkod değeriyle gelebiliyor.

Dosyadaki ürün sayısı genelde 1.500 ile 3.000 arasında, 10.000 olduğu da oluyor. Sayı sabit
değil çünkü tedarikçi sürekli ürün ekleyip çıkarıyor.

## C · XML'in değişmesi

| Olay | Kim | Sıklık |
|---|---|---|
| Tedarikçi XML'i güncelledi | tedarikçi | çok sık |
| Ürünün fiyatı değişti | tedarikçi | çok sık |
| Ürünün stoğu değişti | tedarikçi | çok sık |
| XML'e yeni ürün eklendi | tedarikçi | çok sık |
| Ürün XML'den çıktı | tedarikçi | çok sık |
| XML'den çıkan ürün geri geldi | tedarikçi | nadiren |

Tedarikçinin söylediğine göre XML günde iki üç kez güncelleniyor. Kesin bilinmiyor, tedarikçi
bir taahhüt de vermiyor.

Değiştiğini bakmadan bilmenin yolu yok. Bildirim yok, "şu değişti" diyen bir alan yok. XML her
zaman o anki tam listeyi gösteriyor.

En çok fiyat ve stok değişiyor; fiyat günlük oynuyor. Ama her şey değişebiliyor: ad, açıklama,
görsel.

Ürünün listeden çıkması tek başına bir anlam taşımıyor. Sebebi gelmiyor — stok mu bitti,
satıştan mı kalktı, geçici mi belli değil. Çıkan ürünün sonradan geri geldiği de oluyor.

XML'deki stok ile tedarikçinin elindeki gerçek stok arasında bugüne kadar uyuşmazlık çıkmadı.

Fiyat tarafında zamanlama fark yaratıyor. Siparişin firmaya düştüğü an ile tedarikçiye geçildiği
an arasında fiyat değişmişse geçerli olan güncel fiyat oluyor; iki gün önceki fiyat üzerinden
alım yapılamıyor. Müşteriye satılan fiyat sabit, tedarikçiye ödenen fiyat oynak.

## D · Ürünün pazaryerlerine çıkarılması

Bu bölümde olay yok. Beş ürünle yapılan deneme dışında listeleme tarafı yürümüyor; o deneme de
bir süreç değil, süreci öğrenmek için yapılmış bir elle girişti.

Yine de dışarıdan gelen ve ne yaparsak yapalım geçerli kalan iki şey var:

- **Tedarikçiden gelmesi satılabilir olduğu anlamına gelmiyor.** Marka sahibi firmalar "bu
  ürünü satamazsınız" diye ulaştı, halbuki ürün meşru bir XML tedarikçisinden gelmişti. Büyük
  ihtimalle tedarikçinin de haberi yok.
- **Aynı ürün birden fazla tedarikçide bulunuyor.** Ürün adı ve tanımı farklı geldiği için
  eşleştirilemiyor; aynı ürünün iki kez listelenip listelenmediği bilinmiyor.

Onay, revize ve satışa kapatma tarafı akış 5'teki gibi işliyor.

## E · Sipariş geldiğinde

| Olay | Kim | Sıklık |
|---|---|---|
| Sipariş pazaryerinde oluştu | pazaryeri | çok sık |
| Sipariş sitede oluştu | site | çok sık |
| Bazı pazaryerlerinde kargo kodu oluştu | pazaryeri | çok sık |
| Kargo kodu kargo servisinde oluşturuldu | kargo servisi | çok sık |
| Tedarikçinin sitesine girildi | biz | çok sık |
| Sipariş edilen ürünler sepete eklendi | biz | çok sık |
| Tedarikçiye ödeme yapıldı | biz | çok sık |
| Kargo kodu tedarikçiye girildi | biz | çok sık |
| Her tedarikçi için ayrı kargo kodu alındı | biz | nadiren |
| Ödeme maili geldi | tedarikçi | çok sık |
| Tedarikçi paketi hazırladı | tedarikçi | çok sık |
| Tedarikçi paketi bizim kargo kodumuzla gönderdi | tedarikçi | çok sık |

Sipariş pazaryerinden ya da siteden düşüyor; buraya kadarı akış 1 ve akış 2 ile aynı. Ayrışma
kargo kodu alındıktan sonra başlıyor.

Kargo kodu, sipariş pazaryerinden geldiyse pazaryerinin kodu; siteden geldiyse kargo servisi
üzerinden oluşturulan kod. Siteden gelen dropshipping siparişinde akış 2'deki yol izleniyor:
Yazan Teknoloji kargo servisinde gönderi oluşturuyor, ürün ve desi bilgisini giriyor, dönen
fiyatlar arasından kargo firmasını seçiyor ve ücret bakiyeden düşüyor.

Sonra tedarikçinin sitesine üye girişi yapılıyor, sipariş edilecek ürünler sepete ekleniyor,
ödeme kredi kartıyla yapılıyor ve son adımda kargo kodu giriliyor. Tedarikçi o kodla paketi
hazırlayıp gönderiyor. Sipariş verme yöntemi her tedarikçide farklı.

Tedarikçinin sitesinde müşteriyle ilgili hiçbir bilgi girilmiyor; girilen tek şey kargo kodu.
Alıcı ve adres bilgisi kodun içinde taşınıyor, tedarikçi müşteriyi görmüyor.

Aynı siparişte iki farklı tedarikçinin ürünü bulunursa akış 1'deki paket bölme durumu ortaya
çıkıyor: her tedarikçi için ayrı kargo kodu alınıyor ve sipariş iki ayrı yerden iki ayrı paket
olarak çıkıyor. Sipariş başına ek kargo maliyeti de buradan doğuyor.

Ayrı bir onay dönmüyor. Gelen tek şey ödeme maili. Ürünün gerçekten gönderilip gönderilmediği
ancak kargo hareketinden anlaşılıyor.

Pakette gönderici olarak firma görünüyor; ürünü listeleyen ve satan taraf firma. Müşteri de
firmaya ulaşıyor.

Takip pazaryerinden ya da kargo servisinden yapılıyor, çünkü kargo kodu firmanın kendi kodu.

## F · Para

| Olay | Kim | Sıklık |
|---|---|---|
| Tedarikçiye dönemsel ücret ödendi | biz | nadiren |

İki ayrı ödeme var. Biri erişim için ödenen dönemsel ücret — aylık, yıllık ya da paket başına.
Diğeri her siparişte ödenen ürün bedeli; sipariş geldikçe kredi kartıyla ödeniyor ve
bölüm E'de sipariş akışının içinde geçiyor.

## G · İade

| Olay | Kim | Sıklık |
|---|---|---|
| Müşteri ürünü kargoya verdi | müşteri | nadiren |
| Tedarikçi iadeyi kabul etmedi | tedarikçi | nadiren |
| Tedarikçi iadenin bir kısmını karşıladı | tedarikçi | nadiren |
| Tedarikçi iade bedelini firmaya ödedi | tedarikçi | nadiren |
| Para müşteriye iade edildi | biz | nadiren |
| İade edilen ürün firmada kaldı | biz | nadiren |
| Elde kalan ürün yeni siparişte gönderildi | biz | nadiren |

Akışın en sıkıntılı yeri burası ve tedarikçiden tedarikçiye değişiyor. Bir tedarikçi iadeyi
kesinlikle kabul etmiyor, ürün firmada kalıyor. Bazı tedarikçiler iadenin bir kısmını
karşılamayı kabul ediyor.

İadeyi kabul eden tedarikçi bedeli firmaya ödüyor, firma da müşteriye ödüyor. Yani para iki
durak atlıyor. Sonuçta iade maliyeti çoğunlukla firmaya kalıyor; ürün hiç firmanın elinden geçmemiş olsa bile
iade firmaya geliyor.

Firmada kalan ürün atılmıyor. Aynı üründen yeni bir sipariş geldiğinde tedarikçiye hiç
gidilmeden elde kalan ürün gönderiliyor. Yani elde ürün kalıyor ama o ürünün hiçbir yerde
stok kaydı olmuyor.

## H · Pazaryeri ve termin

Pazaryerleri dropshipping'e izin veriyor, ayrı bir kısıt koymuyor.

Termin bugüne kadar sorun çıkarmadı çünkü süreyi firma kendisi ayarlıyor. Kendi ürünlerinde bir
gün ya da aynı gün kargo seçilirken, dropshipping ürünlerinde iki gün seçiliyor.

---

## Hot spot'lar

1. **XML değişikliği bildirilmiyor.** Tedarikçi her zaman o anki tam listeyi yayınlıyor; neyin
   değiştiğini söyleyen bir alan ya da bildirim yok.

2. **Ürünün listeden çıkması anlamsız.** Sebep gelmiyor; stok bitmesi, satıştan kalkma ve
   geçici kaybolma aynı görünüyor. Çıkan ürün geri de gelebiliyor.

3. **Her tedarikçinin XML'i farklı.** Etiket adları, fiyat alanlarının sayısı ve anlamı,
   kategori yapısı tedarikçiye göre değişiyor. Ortak standart yok.

4. **Kategori en zor yer.** Tedarikçinin kendi kategorisi geliyor, pazaryeri kategorisiyle
   ilgisi yok ve ağaç olarak da gelmiyor; bir ana ve bir alt kategorinin altında yüzlerce ürün
   duruyor.

5. **Barkod ürünün kimliği değil.** Gelen değerin neyin barkodu olduğu bilinmiyor, yalnızca o
   tedarikçinin listesinde benzersiz. Aynı ürün başka tedarikçide başka değerle geliyor.

6. **Aynı ürünün iki tedarikçiden birden listelenip listelenmediği bilinmiyor.** Ad ve tanım
   farklı geldiği için eşleştirme tutmuyor.

7. **Tedarikçi, satılabilirliğin garantisi değil.** Meşru bir tedarikçiden gelen ürün için
   marka sahibi firma itiraz edebiliyor ve tedarikçinin de haberi olmuyor.

8. **Siparişin tedarikçiye geçilmesi elle ve her tedarikçide farklı yürüyor.** Her birinin
   kendi sitesi, kendi sepeti, kendi ödeme adımı var.

9. **Tedarikçiden onay dönmüyor.** Ödeme maili dışında teyit yok; ürünün gönderilip
   gönderilmediği kargo hareketinden anlaşılıyor.

10. **İade riski firmada.** Ürün hiç firmanın elinden geçmese bile iade firmaya geliyor;
    tedarikçilerin bir kısmı iadeyi hiç kabul etmiyor.

11. **Satış fiyatı sabit, alış fiyatı oynak.** Sipariş düştüğü an fiyat sabitlenmiş oluyor ama
    tedarikçiye ödeme sonra yapılıyor ve o anki fiyat geçerli. Aradaki fark firmada kalıyor.

12. **Elde kalan ürün kayıt dışı.** İade edilen ürün firmada kalıyor ve yeni siparişte oradan
    gönderiliyor, ama stoğu tutulmuyor. Yani o sipariş için tedarikçiye gidilmiyor ve bunun
    hiçbir yerde karşılığı olmuyor.

## Terimler

| Terim | Anlamı |
|---|---|
| XML tedarikçisi | Ürün kataloğunu XML olarak yayınlayan toptancı firma |
| Bayilik | Tedarikçiyle kurulan, dönemsel ücrete dayalı satış ilişkisi |
| Bayiye özel link | Tedarikçinin yalnızca o bayiye tanımladığı XML adresi |
| Tedarikçi kategorisi | Tedarikçinin kendi kategori adı; pazaryeri kategorisiyle ilgisi yok |
| Tedarikçi barkodu | XML'in barkod alanında gelen, ürün başına benzersiz değer |
| Dönemsel ücret | Tedarikçiye erişim için ödenen aylık, yıllık ya da paket başı bedel |

## Açık sorular

- Varyantlı gelen XML'de varyantlar nasıl ele alınacak? Akış 5'te firma varyantları ayrı ürün
  olarak açmayı tercih ediyor; tedarikçiden varyantlı gelen ürün için bu tercih geçerli mi?
- İade edilip elde kalan ürünün stoğu tutulmuyor. Bu adet hiçbir yerde görünmediği için
  tedarikçinin bildirdiği stokla ilişkisi de yok. Bu akışta mı ele alınacak, başka yerde mi?
- Tedarikçinin elindeki gerçek stokla XML'deki stok arasında fark çıksa bu ne zaman anlaşılır?
  Bugüne kadar çıkmadı ama çıkma ihtimali duruyor.

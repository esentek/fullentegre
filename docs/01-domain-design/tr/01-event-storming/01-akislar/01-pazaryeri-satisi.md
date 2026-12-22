# Akış 1 — Pazaryeri satışı

> [!NOTE]
> **Olay adları bu klasörde ve [`02-zaman-cizgisi/`](../02-zaman-cizgisi/) içinde birebir
> aynıdır.** Akışlarda dökülen her olay zaman çizgisinde bir zamana yerleşiyor; aynı iş iki akışta
> iki ayrı adla yazılırsa tek yüzeyde iki ayrı olay gibi görünür ve eşleştirme bozulur. Bu
> yüzden olay adı gelişigüzel seçilmez: bir akışta kullanılan ad, aynı iş için bütün
> akışlarda aynen kullanılır. Bir adın değişmesi gerektiğinde iki yerde birlikte değişir.

Bir ürünün pazaryerinde satılmasından, paketin müşteriye ulaşmasına ya da iade/iptalle
kapanmasına kadar geçen süreç. Bugünkü hâliyle anlatılmıştır: ortada yazılım yoktur,
her şey panelden ve elle yapılmaktadır.

---

## A · Erişim ve tur

Günün işi siparişlere bakmakla değil, panellere giriş yapmakla başlıyor. Her satıcının
panelleri ayrı bir tarayıcıda duruyor; tur `satıcı × pazaryeri` kadar tekrarlanıyor.

| Olay | Kim | Sıklık |
|---|---|---|
| Pazaryeri giriş oturumu düştü | pazaryeri | çok sık |
| Panele giriş yapıldı | biz | çok sık |
| Doğrulama kodu istendi | pazaryeri | çok sık |
| Doğrulama kodu girildi | biz | çok sık |
| Panele erişildi | pazaryeri | çok sık |
| Tüm satıcıların tüm pazaryerlerine genel bakış yapıldı | biz | çok sık |
| Pazaryerinin sipariş listesi açıldı | biz | çok sık |
| Onay bekleyen siparişler onaylandı | biz | nadiren |
| Tur tamamlandı | biz | çok sık |
| Tur yeniden başlatıldı | biz | çok sık |

Oturumun düşmesi bizim yaptığımız bir şey değil. Pazaryerleri güvenlik gerekçesiyle oturumu
belirli bir süre sonra kendiliğinden kapatıyor, bu yüzden her sabah her hesap için giriş ve
doğrulama adımı baştan yapılıyor.

Her panelde sipariş listesi açılıp yeni siparişler görülüyor. Onay bekleyen pazaryerlerinin
siparişleri de bu sırada onaylanıyor.

Tur bir kez dolaşmakla bitmiyor: son satıcıya gelindiğinde ilk satıcıya yeni sipariş düşmüş
olabiliyor, bu yüzden baştan göz geçirilmesi gerekiyor.

## B · Siparişin doğuşu

Bu bölümdeki olayların neredeyse tamamı bizim dışımızda olur. Biz yalnızca sonucu görürüz.

| Olay | Kim | Sıklık |
|---|---|---|
| Müşteri sipariş verdi | müşteri | çok sık |
| Sipariş pazaryerinde oluştu | pazaryeri | çok sık |
| Bazı pazaryerlerinde sipariş onaya düştü | pazaryeri | nadiren |
| Bazı pazaryerlerinin siparişi otomatik onaylandı | pazaryeri | nadiren |
| Termin süresi başladı | pazaryeri | çok sık |
| Bazı pazaryerlerinde kargo kodu oluştu | pazaryeri | çok sık |
| Pazaryeri stoğu düştü | pazaryeri | çok sık |
| Pazaryeri sipariş bildirimi gönderdi | pazaryeri | çok sık |
| Sipariş görüldü | biz | çok sık |

N11 ve Pazarama gibi pazaryerlerinin siparişleri için önce onay isteniyor; onay verilmezse
sipariş iptal oluyor. Diğerlerinde sipariş düştüğü anda vardır, onay sorulmaz.

Kargo kodunun doğduğu an da pazaryerine göre değişiyor: bazılarında sipariş oluştuğu gibi kod
da oluşuyor, bazılarında paketi hazırla dediğimizde oluşuyor.

Pazaryeri bildirimi, hesabın kendi e-posta adresine gidiyor. O posta kutusu her zaman bizde
olmadığı için siparişten haberdar olma yolu pratikte bildirim değil, sabah yapılan tur.

## C · Hazırlık kararı

| Olay | Kim | Sıklık |
|---|---|---|
| Herhangi bir pazaryerinin siparişi açıldı | biz | çok sık |
| Yazan Teknoloji'nin dükkanında olan ürünler seçildi | biz | çok sık |
| Kargo firması değiştirildi | biz | nadiren |
| Kargo firması değişikliği reddedildi | pazaryeri | nadiren |
| Kargo değişikliği sonrası bekleme süresi doğdu | pazaryeri | nadiren |
| Müşteri belirli bir kargo firması talep etti | müşteri | nadiren |
| Sipariş işleme alındı / paket oluşturuldu / onaylandı | biz | çok sık |
| Bazı siparişlerin paketinin bölünmesi gerektiği tespit edildi | biz | nadiren |
| Paket bölündü | biz | nadiren |
| Bölünen her paket için ayrı kargo kodu oluştu | pazaryeri | nadiren |
| Bazı pazaryerlerinde sipariş pazaryeri tarafından otomatik paketlendi | pazaryeri | çok sık |
| Müşteri sorusu okundu | patron | nadiren |

Hazırlık için bir pazaryerinin siparişi açılıyor ve içinden firmanın kendi dükkanında olan
ürünler seçiliyor; satıcının başka yerden sattığı ürünler bu akışın dışında kalıyor.

İşleme alma, paket oluşturma ve onaylama aynı işin pazaryerlerindeki farklı adları. Hangisi
yapılırsa sipariş gönderime hazır hâle geliyor; ayrı bir adım değil.

Paket bölmenin sabit bir sebebi yok. Panel bu seçeneği veriyor, kararı operasyon veriyor:
ürünler farklı yerlerden çıkıyor olabilir, müşteri parçaları farklı adrese ya da farklı kargo
firmasıyla istemiş olabilir. Tasarım açısından önemli olan bölmenin sebebi değil, bir
siparişin bölünebilir olması.

Bölünen paketler aynı sipariş numarası altında kalıyor, ama pazaryeri panelinde ayrı görünüyor.

## D · Fiziksel hazırlık

| Olay | Kim | Sıklık |
|---|---|---|
| Kargo etiketleri yazdırıldı | biz | çok sık |
| Etiketler ürün ve adede göre masada elle gruplandı | biz | çok sık |
| En çok ve hazırlaması en kolay gruptan başlandı | biz | çok sık |
| Ürün raftan alındı | biz | çok sık |
| Ürün paketlendi | biz | çok sık |
| Etiket pakete yapıştırıldı | biz | çok sık |
| Grup bitti, sonraki gruba geçildi | biz | çok sık |

Gruplama bugün kâğıt üzerinde, masa etrafında yapılıyor. Panellerin barkoda göre gruplaması
yeterli değil: aynı içeriğe sahip bir ürün farklı barkodlarla listelenmiş olabiliyor.

## E · Hazırlanmış paketi bozmak

| Olay | Kim | Sıklık |
|---|---|---|
| Hazırlanmış paketin bozulması gerektiği tespit edildi | biz | nadiren |
| Hazırlanmış paket bozuldu | biz | nadiren |
| Bazı pazaryerleri paketin bozulmasına izin vermedi | pazaryeri | nadiren |
| Paketin kargo kodu geçersiz oldu | pazaryeri | nadiren |
| Etiket geçersiz oldu | pazaryeri | nadiren |
| Kargocu eski etiketi okuyamadı | kargo firması | nadiren |
| Paket yeniden hazırlandı | biz | nadiren |
| Yeni etiket basıldı | biz | nadiren |

Hazırlanmış bir paketi bozmak gerekebiliyor. Bu bazı pazaryerlerinde hiç sorun değil; bazı
pazaryerleri paketi bozmaya izin vermiyor; bazılarında ise paket bozulduğunda kargo kodu
değişiyor ve pakete yapıştırılmış etiket geçersiz kalıyor. Son durumda sorun ancak kargocu
paketi okutmaya çalıştığında anlaşılıyor.

## F · Kargo

| Olay | Kim | Sıklık |
|---|---|---|
| Kargocu geldi | kargo firması | çok sık |
| Kargo etiketi okutuldu | kargo firması | çok sık |
| Paket teslim alındı | kargo firması | çok sık |
| Paket taşımaya girdi | kargo firması | çok sık |
| Günün kargosu çıktı | kargo firması | çok sık |
| Kargocu çıktıktan sonra yeni sipariş geldi | müşteri | çok sık |
| Termin süresi elverdiği için sipariş ertesi güne bırakıldı | biz | çok sık |
| Termin gün içinde dolduğu için paket kargo şubesine götürüldü | biz | nadiren |
| Paket müşteriye teslim edildi | kargo firması | çok sık |
| Teslim bilgisi pazaryerinden alındı | pazaryeri | çok sık |

Günde iki kez kargo çıkıyor. Hangi kargo firmasının kapıya geldiği iş hacmine bağlı: bir
firmaya günde yeterli sayıda gönderi verilmiyorsa o firma gelmiyor.

Paket bölündüğünde her paket kendi sipariş numarasını korumakla beraber kendi paket numarası
ve kargo numarası ile ilerliyor.

## G · Sapmalar

| Olay | Kim | Sıklık |
|---|---|---|
| Termin süresi aşıldı | pazaryeri | nadiren |
| Ceza kesildi | pazaryeri | nadiren |
| Müşteri siparişi iptal etti | müşteri | nadiren |
| Stok elde olmadığı için sipariş iptal edildi | biz | nadiren |
| Kargo paketi kaybetti | kargo firması | nadiren |
| Kargo firmasıyla elle iletişime geçildi | biz | nadiren |
| Paket bulunamadı | kargo firması | nadiren |
| Pazaryeri müşteriye parayı iade etti | pazaryeri | nadiren |

## H · İade ve eksik ürün

İade tarafına operasyon değil, paneli takip eden kişi bakıyor.

| Olay | Kim | Sıklık |
|---|---|---|
| Müşteri iade talebi oluşturdu | müşteri | nadiren |
| İade talebi incelendi | patron | nadiren |
| İade talebi kabul edildi | patron | nadiren |
| İade talebi reddedildi | patron | nadiren |
| Müşteri ürünü kargoya verdi | müşteri | nadiren |
| İade paketi elimize ulaştı | kargo firması | nadiren |
| Pazaryeri stoğu kendiliğinden geri ekledi | pazaryeri | nadiren |
| Müşteri eksik ürün talebi oluşturdu | müşteri | nadiren |
| Eksik ürün için kargo etiketi oluşturuldu | biz | nadiren |
| Eksik ürün gönderildi | biz | nadiren |

İade ya da iptal sonrasında pazaryeri, düşürdüğü stoğu kendiliğinden geri ekliyor.

Eksik ürün talebi bizden kaynaklanıyor: pakete girmesi gereken parçalardan biri eksik
gitmiştir. Pazaryeri siparişlerinde kargo kodunu bizim ürettiğimiz tek durum bu.

## I · Fatura

| Olay | Kim | Sıklık |
|---|---|---|
| Pazaryeri fatura bekledi | pazaryeri | çok sık |
| Fatura kesildi | fatura entegrasyonu | çok sık |
| Fatura pazaryerine gönderildi | fatura entegrasyonu | çok sık |
| Faturası kesilmediği için mikro ihracat gönderisinin kargo etiketi yazdırılmadı | pazaryeri | nadiren |

Fatura elle kesilmiyor. Sipariş düştüğünde fatura entegrasyonu (Bizim Hesap) faturayı kesiyor
ve pazaryerinin API'sine gönderiyor. Yasal süre sipariş tarihinden itibaren bir hafta, ama
pratikte beklenmiyor.

Tek istisna mikro ihracat. Orada fatura kesilmeden kargo etiketi yazdırılamıyor. Mikro
ihracatta iptal ve iade karşılanmıyor, kapsam dışı.

## J · Stok

| Olay | Kim | Sıklık |
|---|---|---|
| Pazaryeri stoğu elle güncellendi | biz | çok sık |
| Satılan ürünün stok çıkışı hiçbir yere yazılmadı | biz | çok sık |
| Kritik stok seviyesine düşüldü | biz | nadiren |

Stok pazaryerleri arasında paylaştırılmıyor. Elde kaç adet varsa her pazaryerine o sayı
yazılıyor, satış oldukça hepsi birlikte aşağı çekiliyor. Bu bilinçli bir tercih: paylaştırmak
satışı kısıtlardı. Karşılığında sürekli ve hızlı stok eşitlemesi zorunlu hâle geliyor.

Kritik stok sınırı: 3 adet.

Satılan ürünün raftan çıkması hiçbir yere yazılmıyor. Panellere yazılan sayı elde kalan adedi
anlatıyor; o adede nasıl gelindiğinin kaydı yok.

## K · Paneline erişemediğimiz satıcıların siparişleri

Bu satıcılar firmaya kendileri gelmiştir: *"sizin ürünleri biz listeleyelim, kargo kodunu
size gönderelim, siz gönderin."* Panelleri de API'leri de bizde değil.

| Olay | Kim | Sıklık |
|---|---|---|
| Pazaryeri bizde olmayan satıcı kendi panelinde siparişi gördü | satıcı | çok sık |
| Satıcı kargo etiketini WhatsApp'tan gönderdi | satıcı | çok sık |
| Etiketin çıktısı alındı | biz | çok sık |
| Ürün hazırlandı ve paketlendi | biz | çok sık |
| Paket kargocuya verildi | biz | çok sık |
| Satıcı teslimat sorunu bildirdi | satıcı | nadiren |

Kargo kodunu satıcı veriyor, biz üretmiyoruz. Bu siparişlerin teslim takibi yapılmıyor; bir
sorun varsa satıcı haber veriyor, o zaman bakılıyor.

Aynı satıcılar bazen sipariş yerine toptan alıyor (*"100 tane gönderin, biz buradan
hazırlarız"*). O durumda akış buradan çıkıyor, toptan satış akışına geçiyor.

---

## Varyasyonlar

Pazaryerine göre değişen davranışların özeti. Kural değil; tasarımın dayanak noktası olamazlar.

| Değişen | Gözlem |
|---|---|
| Sipariş onayı | Bazıları onay ister, onaylanmazsa sipariş iptal olur; bazıları hiç sormaz |
| Kargo kodunun doğduğu an | Sipariş düşer düşmez / paket hazırlanınca / sipariş onaylanınca |
| Paketleme zorunluluğu | Bazılarında kargo kodu için paketleme şarttır, bazılarında değildir |
| Otomatik paketleme | Bazılarında açılabilen bir ayardır |
| Paketi bozma | Bazıları izin verir, bazıları vermez, bazılarında kargo kodu değişir |
| Kargo firması değişikliği | Her dönüşüm mümkün değil; mümkün olup olmadığı denenerek öğrenilir |
| Değişiklik sonrası bekleme | Kargo değiştirildikten sonra birkaç dakika yeni işlem kabul edilmez |
| Etiket şablonu | Bazıları kendi şablonunu zorunlu kılar; diğerlerinde kendi etiketimiz basılabilir |
| Statü kümesi | Panelde görünen statülerle API'nin döndürdüğü statüler aynı küme değildir |
| Teknik yüzey | Aynı pazaryerinin farklı servisleri farklı bilgi döndürebilir |
| Özel sipariş tipleri | Teslimat noktası siparişi gibi tipler normal sipariş listesinde dönmeyebilir |
| Termin süresi | Her pazaryerinin kendi süresi ve kesme saati var; sabit varsayılamaz |

## Hot spot'lar

1. **Hazırlanan ile hazırlanmayan karışıyor.** Bazı pazaryerleri siparişleri otomatik
   paketlediğinde, hazırlanmış paketler yeni gelenlerle aynı statüde görünüyor. Bugün tarih
   filtresi ve sayarak ayrıştırılıyor. Yüz siparişin üstüne elli sipariş geldiğinde bu yöntem
   çalışmıyor.

2. **Toplama gruplaması elle yapılıyor.** Etiketler masada fiziksel olarak ayrılıyor; panel
   bunu veremiyor çünkü aynı içerikteki ürün farklı barkodlarda olabiliyor.

3. **Hazırlanmış paketi bozmak.** Bazı pazaryerleri izin vermiyor, bazılarında kargo kodu
   değişiyor ve yapıştırılmış etiket geçersiz kalıyor. Bu ancak kargocu paketi okutamadığında
   anlaşılıyor.

4. **Kargocu çıktıktan sonra gelen sipariş.** Termin gün içinde doluyorsa paket kargo
   şubesine götürülüyor; termin elveriyorsa sipariş ertesi güne kalıyor.

5. **Oturum ve doğrulama turu.** Her sabah, her hesap için tekrarlanıyor ve işin başlamasını
   geciktiriyor.

6. **Kargo iki ayrı yoldan çıkıyor:** pazaryerinin kendi anlaşması ve aracı kargo servisi.
   Firmanın hiçbir kargo firmasıyla anlaşması yok; aracı servise de üye olunmuş, bakiye
   yüklenerek kullanılıyor. Pazaryeri siparişi dışındaki her gönderi aracı servisten çıkıyor.

## Terimler

Bu akışta geçen, işin kendi kelimeleri. Sözlük belgesi bunları derleyecek; koddaki İngilizce
karşılıkları orada belirlenecek.

| Terim | Anlamı |
|---|---|
| Tur | Her satıcının her pazaryeri panelinin sırayla dolaşılması |
| Termin süresi | Pazaryerinin siparişi kargoya vermek için tanıdığı süre; aşılırsa ceza kesilir |
| Paket | Kargoya verilen fiziksel birim; kendi kargo kodu olur |
| Paket bölme | Bir siparişin birden fazla pakete ayrılması |
| Kargo kodu | Pazaryerinin ürettiği, pakete ait takip numarası |
| Kargo firması | Paketi fiziksel olarak taşıyan taşıyıcı. Firmanın hiçbiriyle doğrudan anlaşması yok; pazaryeri siparişlerinde firmayı pazaryeri atar |
| İşleme alma · paketleme · onaylama | Aynı işin pazaryerlerindeki farklı adları; siparişi gönderime hazır hâle getirir |
| Otomatik paketleme | Pazaryerinin siparişi kendiliğinden gönderime hazır hâle getirmesi |
| Toplama gruplaması | Etiketlerin ürün ve adede göre ayrılıp sırayla hazırlanması |
| Eksik ürün talebi | Pakete girmesi gereken parçalardan biri eksik gittiğinde müşterinin açtığı talep |
| Kritik stok | 3 adedin altına düşmüş stok |
| Mikro ihracat | Yurt dışına giden sipariş tipi; fatura kesilmeden etiket yazdırılamaz |
| Fatura entegrasyonu | Siparişin faturasını kesip pazaryerine gönderen dış uygulama (Bizim Hesap) |
| Satıcı | Bizim ürünümüzü kendi pazaryeri hesabında listeleyen taraf; aynı zamanda firmanın müşterisi |

## Açık sorular

- Onay isteyen pazaryerlerinde onay verilmezse sipariş ne kadar sürede iptal olur?
- Kargoya verildikten sonra iptale hangi pazaryerleri izin veriyor?
- Değişim süreci nasıl işliyor? İadeden ayrı mı yürüyor?
- Kısmi iade ve kısmi iptal mümkün mü? Bölünmüş paketlerden yalnızca biri iade edilebilir mi?
- Kargo kaybı ve hasarlı teslimat süreci kim tarafından, hangi adımlarla takip ediliyor?

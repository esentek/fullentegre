# Akış 2 — Web sitesi satışı

Firmanın kendi web sitesinden gelen siparişin, müşteriye ulaşmasına ya da iptal/iade ile
kapanmasına kadar geçen süreç. Site hazır bir e-ticaret altyapısı üzerinde çalışıyor, kargo
tarafı ise aracı bir kargo servisi üzerinden yürüyor.

Bu akış pazaryeri satışından önemli ölçüde ayrışıyor; farklar dosyanın sonunda ayrıca
toplanmıştır.

---

## A · Siparişin gelişi ve görülmesi

Web sitesi turu günün ikinci yarısında yapılıyor: önce tüm satıcıların tüm pazaryeri
siparişleri görülüp hazırlanıyor, sonra site paneline geçiliyor.

| Olay | Kim | Sıklık |
|---|---|---|
| Müşteri siteden sipariş verdi | müşteri | çok sık |
| Sipariş sitede oluştu | site | çok sık |
| Site bildirim gösterdi | site | çok sık |
| Site stoğu kendiliğinden düştü | site | çok sık |
| Sitenin sipariş listesi açıldı | biz | çok sık |
| Sitede "onaylandı" durumundakiler yeni sipariş sayıldı | biz | çok sık |
| Sipariş detayı açıldı | biz | çok sık |
| Müşteri bilgileri okundu | biz | çok sık |
| Sipariş etiketi yazdırıldı | biz | nadiren |

Sipariş listesinde sipariş numarası, sipariş notu, ad soyad, sipariş durumu, ödeme türü ve
cihaz bilgisi bulunuyor.

Sipariş **onaylandı** durumunda düşüyor. Altyapı "onay bekliyor" durumunu da destekliyor ama
sistem onaylandı olarak ayarlanmış. Diğer durumlar: hazırlanıyor, tedarik sürecinde, kargoya
verildi, teslim edildi, iptal edildi, ödeme bekleniyor ve kişiselleştirilebilen üç durum.

Panelde statü sekmesi yok. Sipariş durumu, sipariş detayındaki bir alandan elle seçiliyor.
Siparişin onaylandıdan hazırlanıyora çekilmesi gerekiyor ama panel bu iş için kullanışlı
olmadığından pratikte yapılmıyor; yeni ile hazırlanmış sipariş aynı durumda duruyor.

Müşteri bilgisi maskelenmiyor: adres, telefon, e-posta, girildiyse TC kimlik numarası
olduğu gibi görünüyor.

"Sipariş etiketi yazdır" seçeneği kargo etiketi değil; sipariş bilgisini müşteriye iletmek
için basılan belge.

Altyapı havale ve kapıda ödemeyi destekliyor, ikisi de şu an kullanılmıyor. Siparişin hangi
durumda düşeceği de ayardan belirleniyor; "ödeme bekleniyor" seçilebiliyor ama tercih
edilmiyor. Kupon, indirim ve taksit gibi tutarı etkileyen tanımlar var.

Fiziksel hazırlık pazaryeri siparişleriyle aynı yürüyor; ayrı bir düzen yok.

## B · Kargo

| Olay | Kim | Sıklık |
|---|---|---|
| Site panelinden kargo servisine geçildi | biz | çok sık |
| Bağlı site seçildi, siparişler listelendi | biz | çok sık |
| Listelenen siparişlerden kargo servisi gönderisi oluşturuldu | biz | çok sık |
| Kargo servisinden kargo firmalarının fiyatı talep edildi | biz | çok sık |
| Kargo firmaları fiyat döndürdü | kargo servisi | çok sık |
| Kargo firması seçildi | biz | çok sık |
| Kargo etiketi oluşturuldu | kargo servisi | çok sık |
| Etiket yazdırıldı | biz | çok sık |
| Etiket pakete yapıştırıldı | biz | çok sık |
| Kargo ücreti bakiyeden düşüldü | kargo servisi | çok sık |

Site panelinin "uygulamalar" bölümünden kargo servisine geçiliyor. Kargo servisi tarafında
bağlı site seçildiğinde siteye düşen siparişler listeleniyor. Gönderi o listeden
oluşturuluyor; sonra kargo firmalarının fiyatı toplu olarak talep ediliyor ve beş altı
firmanın o paket için verdiği fiyat dönüyor. Firma seçilince etiket oluşuyor.

Listeden oluşturulan gönderide ürün ve desi bilgisi girilmiyor; sipariş bilgisi siteden hazır
geliyor.

**Site panelinden kargo etiketi alınamıyor.** Hangi yol seçilirse seçilsin kargo servisine
gitmek zorunlu.

Kargo ücreti için kargo servisine önceden bakiye yükleniyor; kargo seçildiğinde o bakiyeden
düşüyor. Firmanın ne kargo firmalarıyla ne de aracı kargo servisiyle bir anlaşması var —
kargo servisine üye olunmuş ve bakiye yüklenerek kullanılıyor.

Kargo ücretini müşteri ödemiyor, firma karşılıyor. Bu bir satış politikası ve site
ayarlarından belirleniyor.

Kargo elden de verilebilir (doğrudan kargo şubesine götürmek gibi), ama olağan yol bu değil.

Burada termin yok, ceza kesen de yok. Siparişi aynı gün çıkarmaya iten şey müşteri beklentisi.

## C · Paket bölme

| Olay | Kim | Sıklık |
|---|---|---|
| Siparişin bölünmesi gerektiği görüldü | biz | nadiren |
| Siteden gelen sipariş için kargo kodu alındı, bir paket sayıldı | biz | nadiren |
| Kargo servisinde elle yeni gönderi oluşturuldu | biz | nadiren |
| Müşteri adresi elle kopyalandı | biz | nadiren |
| Kargo servisine ürün ve desi bilgisi girildi | biz | nadiren |
| İkinci kargo kodu alındı | kargo servisi | nadiren |
| Kalan ürünler ikinci paketle gönderildi | biz | nadiren |
| İkinci paket sitede görünmedi | site | nadiren |

Sitede paket bölme diye bir işlem yok. Bölme tamamen elle yapılıyor: siteden gelen siparişin
kargo servisindeki karşılığından bir kargo kodu alınıp o bir paket sayılıyor, kalan ürünler
için kargo servisi üzerinde sıfırdan gönderi oluşturuluyor.

Sıfırdan oluşturulan gönderide siteden hiçbir bilgi gelmiyor: müşterinin adresi de, ürün ve
desi bilgisi de elle giriliyor. Listeden oluşturulan ilk gönderide bunların hiçbiri
gerekmiyor.

Bölme sebebi genellikle pakette farklı yerlerden çıkan ürünlerin bulunması ya da müşterinin
bölme istemesi.

Gelen siparişin kargo takibi ikiye bölünüyor. İlk paket hem sitede hem kargo servisinde görünüyor; elle oluşturulan
ikinci paket yalnızca kargo servisinde duruyor, siteye hiç düşmüyor. Tek bir siparişin
durumunu öğrenmek için iki ayrı panele bakmak gerekiyor.

## D · Teslim bilgisi

| Olay | Kim | Sıklık |
|---|---|---|
| Web sitesi siparişleri kargocuya verildi | biz | çok sık |
| Kargo firması durumu kargo servisine bildirdi | kargo firması | çok sık |
| Kargo servisi durumu siteye yansıttı | kargo servisi | çok sık |
| Sipariş durumu sitede güncellendi | site | çok sık |
| Paket müşteriye teslim edildi | kargo firması | çok sık |

Site, kargo durumunu doğrudan kargo firmasından değil kargo servisinden alıyor. Zincirde bir
aracı daha olduğu için bilgi gecikmeli geliyor: paket kargoya verildikten sonra durum hemen
kargoya verildi olmuyor, teslim bilgisi de güvenilir biçimde yansımıyor.

## E · İptal ve iade

| Olay | Kim | Sıklık |
|---|---|---|
| Müşteri siteden siparişi iptal etti | müşteri | nadiren |
| Siteye iptal bildirimi düştü | site | nadiren |
| İptal onaylandı | biz | nadiren |
| Site stoğu kendiliğinden geri ekledi | site | nadiren |
| Para müşteriye iade edildi | biz | nadiren |
| Müşteriye iade için kargo kodu gönderildi | biz | nadiren |
| Müşteri ürünü kargoya verdi | müşteri | nadiren |
| Müşteri telefonla iptal istedi | müşteri | nadiren |

Müşteri sipariş numarasıyla ya da üyeliğiyle siteye girip siparişi iptal ediyor; bildirim
siteye düşüyor ve onaylanıyor. Para iadesi bankanın sanal POS'u üzerinden yapılıyor.

İade için ayrı bir süreç yok. Müşteriye bir kargo kodu gönderiliyor ve ürünü o kodla
kargolaması isteniyor; kargo kapısına gönderilmiyor.

İptal siteden geldiğinde site stoğu kendiliğinden geri ekliyor. Müşteri telefonla iptal
isterse ya da ürün site dışından geri dönerse site bundan haberdar olmuyor; stok
güncellenmiyor.

## F · Fatura

| Olay | Kim | Sıklık |
|---|---|---|
| Fatura kesildi | fatura entegrasyonu | çok sık |

Site, pazaryerleriyle aynı fatura entegrasyonuna (Bizim Hesap) bağlı. Sipariş düşer düşmez
fatura otomatik kesiliyor; elle yapılan bir işlem yok.

## G · Stok

| Olay | Kim | Sıklık |
|---|---|---|
| Stok adedi girildi | biz | nadiren |
| Site stoğu kendiliğinden düştü | site | çok sık |
| Site stoğu elle güncellendi | biz | çok sık |
| Satılan ürünün stok çıkışı hiçbir yere yazılmadı | biz | çok sık |

Sitenin stoğu pazaryerlerinden tamamen bağımsız. Siteye kendi başına bir sayı giriliyor ve
site bu sayıyı yalnızca kendi satışlarıyla azaltıyor.

Pazaryerinde satış olduğunda sitenin haberi olmuyor. Ürün tükendiğinde ya da azaldığında
site stoğu elle düşürülüyor.

## H · Müşteri

| Olay | Kim | Sıklık |
|---|---|---|
| Müşteri web sitesine üye oldu | müşteri | nadiren |
| Müşterinin geçmiş siparişleri görüntülendi | biz | nadiren |
| Müşteriyle telefonla iletişime geçildi | biz | nadiren |

Sitede üyelik var. Daha önce alışveriş yapmış müşterinin kaydına girilip verdiği bütün
bilgilere ulaşılabiliyor.

Telefonla iletişim, siparişte anlaşılmayan bir şey olduğunda, paketin bölünmesi gerektiğinde
ya da olağandışı bir durum çıktığında kuruluyor.

---

## Pazaryeri satışından farkları

| Konu | Pazaryeri | Web sitesi |
|---|---|---|
| Sipariş statüleri | Statü sekmeleri var, akış statüler üzerinden yürür | Statü sekmesi yok, durum elle seçilen bir alan |
| Müşteri bilgisi | Maskeli, telefon genelde gelmez | Müşterinin girdiği her bilgi açık |
| Kargo kodu | Pazaryeri üretir | Aracı kargo servisi üretir, firma fiyata bakılarak seçilir |
| Kargo firması seçimi | Pazaryeri atar, değiştirilmeye çalışılır | Baştan biz seçiyoruz |
| Etiket | Panelden toplu alınabiliyor | Panelden alınamıyor, kargo servisine gitmek zorunlu |
| Paket bölme | Panelde var, bölünen paketler aynı yerde takip ediliyor | Panelde yok, elle yapılıyor, ikinci paket yalnızca kargo servisinde görünüyor |
| Teslim bilgisi | Pazaryerinden geliyor | Kargo servisi üzerinden, aracılı ve gecikmeli |
| Fatura | Aynı fatura entegrasyonu, otomatik | Aynı fatura entegrasyonu, otomatik |
| Termin | Var, aşılırsa ceza | Yok |
| İade | Pazaryerinin iade süreci işliyor | Süreç yok, müşteriye kargo kodu gönderiliyor |

## Hot spot'lar

1. **Bölünen siparişin takibi iki panele dağılıyor.** İlk paket hem sitede hem kargo
   servisinde görünüyor, elle oluşturulan ikinci paket yalnızca kargo servisinde. Siparişin
   tamamının nerede olduğunu görmek için iki ayrı panele bakmak gerekiyor.

2. **Stok iki ayrı yerde yaşıyor.** Sitenin stoğu pazaryerlerinden bağımsız. Pazaryerinde
   satılan ürün sitede satılmaya devam edebiliyor; düzeltme elle yapılıyor.

3. **Hazırlanan ile hazırlanmayan ayrılmıyor.** Siparişi hazırlanıyor durumuna çekmek
   gerekiyor ama panel bu iş için kullanışlı olmadığından yapılmıyor. Pazaryeri tarafındaki
   aynı sorunun farklı sebepten çıkan hâli.

4. **Kargo durumu iki aracıdan geçiyor.** Kargo firması, kargo servisi, site. Her adım
   gecikme ekliyor; kargoya verildi bilgisi bile anında yansımıyor.

5. **Kargo etiketi için panel terk ediliyor.** Sipariş bir yerde, etiket başka yerde.

## Terimler

| Terim | Anlamı |
|---|---|
| Kargo firması | Paketi fiziksel olarak taşıyan taşıyıcı. Firmanın hiçbiriyle doğrudan anlaşması yok |
| Kargo servisi | Birden fazla kargo firmasını içinde barındıran kargo sağlayıcısı; bir gönderi için hepsinin fiyatını toplayıp en uygununun seçilmesini sağlar ve etiketi üretir. Firmanın bununla da anlaşması yok — üyelik var, bakiye yükleniyor |
| Bağlı site | Kargo servisinin, siparişlerini çektiği e-ticaret sitesi tanımı |
| Gönderi | Kargo servisi tarafında bir paketin karşılığı |
| Toplu fiyat alma | Bir gönderi için birden çok kargo firmasının fiyatını aynı anda sorma |
| Bakiye | Kargo servisine önceden yüklenen, kargo ücretinin düşüldüğü tutar |
| Sipariş etiketi | Kargo etiketi değil; sipariş bilgisini müşteriye iletmek için basılan belge |
| Sipariş durumu | Sitede siparişin bulunduğu aşama; sekme değil, elle seçilen bir alan |
| Fatura entegrasyonu | Hem pazaryeri hem site siparişlerinin faturasını kesen dış uygulama (Bizim Hesap) |

## Açık sorular

- Kupon, indirim ve taksit nasıl tanımlanıyor, tutarı hangi sırayla etkiliyorlar?
- Havale ve kapıda ödeme ileride açılırsa parayı kim, hangi adımda kontrol edecek?

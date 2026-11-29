# Akış 3 — Toptan satış

Firmanın, son müşteri dışındaki taraflara doğrudan ürün satması. Pazaryeri ya da site
üzerinden geçmiyor; iş telefonla konuşularak yürüyor ve karşı taraf faturalı alıyor.

---

## A · Toptan müşteri kim

Toptan müşteri bir satış kanalı değil, bir ilişki türü. **Son müşteri dışında firmadan ürün
tedarik eden herkes toptan müşteri olabiliyor**, aynı taraf başka bir sıfatla zaten iş
yapıyor olsa bile.

| Olay | Kim | Sıklık |
|---|---|---|
| Toptan ürün isteyen müşteri telefonla aradı | müşteri | nadiren |
| Paneline eriştiğimiz satıcı toptan ürün istedi | satıcı | nadiren |
| Barkod gönderen satıcı toptan ürün istedi | satıcı | nadiren |

Üç ayrı yoldan toptan müşteri doğuyor:

- **Dışarıdan gelen.** Firmayı web sitesinden buluyor, telefonla arıyor. Telefon, WhatsApp
  ya da yüz yüze olması fark etmiyor.
- **Paneline eriştiğimiz satıcı.** Panelinden biz gönderiyor olsak da ürünü kendi eline
  istiyor. Örnek: firma cumartesi çalışmıyor, satıcı o gün de gönderim yapmak istiyor.
- **Barkod gönderen satıcı.** Bir ürün sürekli gidiyorsa, her seferinde barkod göndermek
  yerine ürünü bizden toptan alıp kendi stoğundan satmaya geçiyor.

Yani aynı kişi aynı anda hem satıcı, hem dropshipping müşterisi, hem toptan müşteri olabiliyor.

## B · Siparişin alınması

| Olay | Kim | Sıklık |
|---|---|---|
| Toptan sipariş sözlü olarak alındı | biz | nadiren |
| Fiyat belirlendi | biz | nadiren |
| Sipariş ayrı bir yere kaydedilmedi | biz | nadiren |

Sabit bir toptan fiyat listesi yok. Fiyat müşteriye ve miktara bakılarak o an veriliyor;
karar tamamen firmanın.

Siparişin kendisi için ayrı bir kayıt tutulmuyor. Ne istendiği ve hangi fiyatın verildiği
sipariş anında yalnızca konuşmada kalıyor; yazılı hâle fatura kesilirken, fatura kalemleri
olarak geliyor.

## C · Cari hesap ve fatura

| Olay | Kim | Sıklık |
|---|---|---|
| Müşteriden cari hesap bilgileri istendi | biz | nadiren |
| Cari hesap fatura entegrasyonuna kaydedildi | biz | nadiren |
| Sipariş kalemleri faturaya yazıldı | biz | nadiren |
| Fatura kesildi | fatura entegrasyonu | nadiren |
| Cari hesap takip edildi | patron | nadiren |

Toptan satışın kaydı faturadan geçiyor. Müşterinin cari hesap bilgileri alınıp pazaryeri ve
site ile aynı fatura entegrasyonuna (Bizim Hesap) kaydediliyor, fatura oradan kesiliyor.

Bu, kimin hangi sıfatla aldığına bakmadan herkes için geçerli: paneline eriştiğimiz satıcı
da, barkod gönderen satıcı da, dışarıdan gelen toptancı da aynı yerden faturalanıyor.

Cari hesabı patron takip ediyor, yine fatura entegrasyonu üzerinden.

## D · Teslimat

| Olay | Kim | Sıklık |
|---|---|---|
| Müşteri gelip ürünü aldı | müşteri | nadiren |
| Ürün firma aracıyla götürülüp bırakıldı | biz | nadiren |
| Müşteri kargo istedi | müşteri | nadiren |
| Kargo servisinde gönderi oluşturuldu | biz | nadiren |
| Kargo servisine ürün ve desi bilgisi girildi | biz | nadiren |
| Kargo etiketi oluşturuldu | kargo servisi | nadiren |
| Etiket yazdırıldı | biz | nadiren |
| Etiket pakete yapıştırıldı | biz | nadiren |
| Paket kargo firmasına teslim edildi | biz | nadiren |

Üç yol da kullanılıyor; hangisinin seçildiği duruma göre değişiyor.

Müşteri kargo istediğinde gönderi kargo servisinden oluşturuluyor — akış 2'deki yolun
aynısı. Ürün ve desi bilgisi giriliyor, dönen fiyatlar arasından kargo firması seçiliyor ve
ücret yüklenmiş bakiyeden düşülüyor. Etiket yazdırılıp pakete yapıştırılıyor ve paket kargo
firmasına teslim ediliyor. Firmanın hiçbir kargo firmasıyla ayrı anlaşması yok.

## E · Stok

| Olay | Kim | Sıklık |
|---|---|---|
| Raflar sayıldı | biz | nadiren |
| Eldeki adet bulundu | biz | nadiren |
| Pazaryeri stoğu elle güncellendi | biz | nadiren |
| Site stoğu elle güncellendi | biz | nadiren |
| Satılan ürünün stok çıkışı hiçbir yere yazılmadı | biz | nadiren |

Toptan satışta stok otomatik düşmüyor. Ürün çıktıktan sonra raflara gidilip eldeki adet
sayılıyor, sonra bulunan sayı tüm pazaryerlerine ve siteye tek tek elle giriliyor. Çıkan
ürünün kendisi hiçbir yere yazılmıyor; yazılan şey sayımdan çıkan yeni adet.

Bileşenli ürünlerde ve fason yarı mamullerde stoğun nasıl davrandığı bu akışın konusu değil;
stok değişimi akışında ele alınacak.

---

## Hot spot'lar

1. **Siparişin tek kaydı fatura, o da dışarıda.** Sipariş anıyla fatura anı arasında siparişin
   hiçbir yazılı hâli yok. Yazılı hâle geldiğinde de firmanın kendi sisteminde değil, fatura
   entegrasyonunun içinde duruyor. Ne istendiğini, hangi fiyatın verildiğini ve kime
   satıldığını görmek için oraya bakmak gerekiyor.

2. **Fiyat her satışta yeniden kararlaştırılıyor.** Sabit liste yok; fiyat müşteriye ve
   miktara göre o an veriliyor. Aynı müşteriye daha önce hangi fiyatın verildiği ancak eski
   fatura kalemlerine bakılarak bulunabiliyor.

3. **Stok sayımla düzeltiliyor.** Satış stoğu düşürmüyor; ürün çıktıktan sonra raf sayılıp
   sonuç bütün kanallara elle yazılıyor. Sayım ile yazma arasında geçen süre boyunca her
   kanaldaki sayı yanlış.

4. **Aynı taraf birden çok sıfatta.** Bir kişi aynı anda satıcı, dropshipping müşterisi ve
   toptan müşteri olabiliyor. Bugün bu sıfatlar hiçbir kayıtta ayrışmıyor; kimin hangi işten
   ne kadar aldığı tek bir yerde görünmüyor.

## Terimler

| Terim | Anlamı |
|---|---|
| Toptan müşteri | Son müşteri dışında firmadan ürün tedarik eden taraf; kanal değil, ilişki türü |
| Cari hesap | Bir taraf (müşteri ya da tedarikçi) için fatura entegrasyonunda açılan kayıt; borcu ve alacağı burada tutuluyor |
| Sayım | Raflardaki ürünün elle sayılıp eldeki adedin bulunması |

## Açık sorular

Bu akışta açık soruların çoğu bilinmiyor değil, **henüz oluşmamış.** Toptan satış bugün
sözlü yürüyen, hacmi düşük bir iş. Aşağıdaki soruların cevapları operasyon büyüdükçe kendi
kendine belirecek; şimdiden karara bağlanmaları gerekmiyor.

- Toptan sipariş ne sıklıkta geliyor? Günde bir mi, ayda birkaç kez mi?
- Ödeme peşin mi vadeli mi? Vade varsa süresi nasıl belirleniyor?
- Tahsilat nasıl yapılıyor, ödenmeyen fatura ne oluyor?
- Toptan satışta iade oluyor mu? Oluyorsa nasıl yürüyor?
- Asgari sipariş miktarı var mı?
- Firma aracıyla yapılan teslimatın bir kaydı tutuluyor mu?
- Aynı müşteriye daha önce verilen fiyat nereden hatırlanıyor?

# Akış 5 — Kendi ürününün satış kanallarına çıkarılması

Bir ürünün hazırlanmasından satış kanallarında satışa açılmasına kadar geçen süreç; onay, red,
güncelleme ve satıştan kaldırma dahil. Kanallar pazaryerleri ve firmanın kendi web sitesi.

Bu akış, pazaryerlerinin birbirinden en çok ayrıştığı alan. Her pazaryerinin ürün yaşam
döngüsü, statü kümesi ve neyin değiştirilebilir olduğu farklı. Hangi pazaryerinin tam olarak
nasıl davrandığı burada tek tek yazılmıyor; o ayrıntı pazaryeri sınırı çalışılırken ele
alınacak.

Bu belgede anlatılan davranışlar bugün çalışılan pazaryerlerinden geliyor, ama ölçü dört
pazaryeri değil: **anlatılanların elli pazaryeri olsa da geçerli kalması gerekiyor.**

---

## A · Ürünü yükleyen kim

| Olay | Kim | Sıklık |
|---|---|---|
| Ürün bilgileri satıcılara gönderildi | biz | nadiren |
| Ürün satıcının pazaryerlerine yüklendi | satıcı | nadiren |

Ürün yükleme işini her pazaryeri hesabının sahibi kendisi yapıyor.

Satıcılar — paneline eriştiğimiz ve erişemediğimiz, ikisi de — ürünü kendileri yüklüyor.
Firma onlara yalnızca ana bilgiyi gönderiyor: ürün görselleri, fiyat ve ürün içeriği. Bu bilgi
WhatsApp'tan, fotoğraflar gerekirse e-postadan gidiyor. Sonrasını kendi pazaryerlerinde
kendileri hallediyorlar.

Firmanın kendi hesaplarında yükleme işini yaklaşık beşte dört oranında patron yapıyor, çünkü
içeriği kendi istediği gibi düzenletiyor. Kalanını operasyon yapıyor.

## B · Ürünün hazırlanması

| Olay | Kim | Sıklık |
|---|---|---|
| Ürün görselleri hazırlandı | biz | nadiren |
| Ürün videosu hazırlandı | biz | nadiren |
| Kullanım kılavuzu hazırlandı | biz | nadiren |
| Hazırlanan içerik bir dosyada toplandı | biz | nadiren |

Bu adımlar yazılımdan ve entegrasyondan tamamen bağımsız yürüyor. Ürün al-sat olabilir,
bileşenlerden oluşuyor olabilir ya da firmanın kendi ürettiği bir ürün olabilir; hazırlık
aşaması üçünde de aynı.

Hazırlanan görsel, metin ve kılavuz bir dosyada toplanıyor, ama o dosya firmanın kendi
bilgisayarında duruyor. Paylaşılan ya da sistemden erişilen bir yer değil.

## C · Pazaryerine giriş

| Olay | Kim | Sıklık |
|---|---|---|
| Pazaryeri paneline girildi | biz | nadiren |
| Ürün adı, açıklaması, görseli girildi | biz | nadiren |
| Barkod ve kod alanları girildi | biz | nadiren |
| Kategori seçildi | biz | nadiren |
| Pazaryeri kategorinin özellik listesini döndürdü | pazaryeri | nadiren |
| Özellikler seçildi | biz | nadiren |
| Fiyat girildi | biz | nadiren |
| Ürün onaya gönderildi | biz | nadiren |
| Aynı işlem diğer pazaryerinde baştan tekrarlandı | biz | nadiren |

Bir ürün en az iki pazaryerinde satışa çıkıyor. Aynı ürün için aynı işlem her pazaryerinde
baştan yapılıyor. Kategori seçimi de her pazaryerinde ayrı ayrı yapılıyor; seçilen
kategoriye göre pazaryeri bir özellik listesi döndürüyor ve o liste dolduruluyor.

Barkod firma tarafından üretilmiyor, doğrudan panele giriliyor. Kod alanları pazaryerine göre
değişiyor: barkod, satıcı stok kodu, model kodu, varyant, EAN kodu gibi alanlar var. Barkod
hiçbir yerde değiştirilemiyor; satıcı stok kodu bazı pazaryerlerinde değiştirilebiliyor,
bazılarında değiştirilemiyor.

Ürün başlığı ve açıklaması pazaryerleri arasında genelde aynı tutuluyor. Fiyat farklı
olabiliyor, çünkü pazaryerinin uyguladığı komisyon farklı.

## D · Web sitesine giriş

| Olay | Kim | Sıklık |
|---|---|---|
| Site paneline girildi | biz | nadiren |
| Ürün adı, açıklaması, görselleri girildi | biz | nadiren |
| Stok kodu ve barkod girildi | biz | nadiren |
| Kategori seçildi | biz | nadiren |
| Yeni kategori oluşturuldu | biz | nadiren |
| Marka seçildi | biz | nadiren |
| Yeni marka eklendi | biz | nadiren |
| Ürün özellikleri ve ek özellikler girildi | biz | nadiren |
| Varyantlar girildi | biz | nadiren |
| Fiyat, indirimsiz ve indirimli fiyat girildi | biz | nadiren |
| Stok adedi girildi | biz | nadiren |
| SEO bilgileri ve kişisel etiketler girildi | biz | nadiren |
| Ürünün listeleneceği vitrin seçildi | biz | nadiren |
| Ürün durumu seçildi | biz | nadiren |

Sitede kategori hazır bir ağaçtan seçilmiyor; ağacın sahibi firma. Kategori yoksa oluşturuluyor,
marka yoksa ekleniyor. Pazaryerinin döndürdüğü zorunlu özellik listesi gibi bir kısıt yok.

Onay süreci de yok. Ürün durumu seçildiği an yayında.

Varyant sitede kullanılıyor; pazaryerlerinde kullanılmıyor, orada her varyant ayrı ürün olarak
açılıyor.

Sitenin istediği, pazaryerlerinde karşılığı olmayan alanlar var: SEO bilgisi, vitrin seçimi,
kişisel etiket, indirimsiz ve indirimli fiyatın ayrı ayrı girilmesi.

Sitenin toplu ürün yükleme imkânı var; bugün kullanılıp kullanılmadığı netleşmedi.

## E · Onay

| Olay | Kim | Sıklık |
|---|---|---|
| Ürün onay sürecine girdi | pazaryeri | nadiren |
| Pazaryeri ürünü inceledi | pazaryeri | nadiren |
| Ürün onaylandı | pazaryeri | nadiren |
| Ürün satışa açıldı | pazaryeri | nadiren |
| Ürün ihlal tespitiyle satışa kapatıldı | pazaryeri | nadiren |
| Ürün revize isteğiyle onay süreci sekmesinde kaldı | pazaryeri | nadiren |
| Ürün revize edildi ve tekrardan onaya gönderildi | biz | nadiren |
| Revize yapılan ürün satışa açıldı | pazaryeri | nadiren |
| Ürün onay sürecinden pasife alındı ya da satışa kapatıldı | pazaryeri | nadiren |
| Pasife alınan, satışa kapatılan ya da onay bekleyen ürün tekrardan revize edilip onaya gönderildi | biz | nadiren |
| Ürün tekrardan onay sürecine girdi | pazaryeri | nadiren |
| Ürün yine onaylanmadı | pazaryeri | nadiren |
| Ürün bir pazaryerinde onaylanıp diğerlerinde onaylanmadı | pazaryeri | nadiren |
| Onay durumu paneller arası gezilerek takip edildi | biz | nadiren |
| Satışa kapatılan ya da pasife alınan ürün hiçbir şekilde satışa açılmadı | pazaryeri | nadiren |
| Hiçbir şekilde satışa açılmayan ürün farklı barkodla tekrardan ürün olarak eklendi | biz | nadiren |

Onay süreci pazaryerleri arasında ikiye ayrılıyor: bazıları ürünün onay sürecinde olduğunu
gösteriyor, bazıları hiç göstermiyor — ürün gönderiliyor ve sonucu bekleniyor.

Onaylanmama da tek bir hâl değil. İki ayrı sonuç çıkıyor:

- **Revize gerekiyor.** Ürün onay sürecinde kalıyor; kategori yanlış seçilmiş ya da açıklamada
  yasaklı kelime var gibi düzeltilebilir sebepler. Düzeltilip yeniden gönderilebiliyor.
- **Satışa kapatıldı.** Sebepleri çeşitli. Bir kısmı düzeltilip açılabiliyor, bir kısmı
  hiçbir şekilde açılamıyor; marka ihlali gibi durumlarda ürün tamamen kapanıyor.

Hiçbir şekilde açılamayan ürünlerde izlenen yol şu: **aynı ürün farklı bir barkodla sıfırdan
oluşturulup yeniden gönderiliyor.** Bu seferinde bilgiler baştan doğru giriliyor. Yani kapanan
ilan kurtarılmıyor, yerine yenisi açılıyor.

Eski ilanın akıbeti pazaryerine göre değişiyor: bazılarında pasif statüde kalmaya devam
ediyor, bazılarında siliniyor.

Bir ürünün bir pazaryerinde onaylanıp diğerinde onaylanmaması olağan. Takibi paneller arası
gezerek yapılıyor; bir ürünün hangi pazaryerinde hangi durumda olduğunu gösteren tek bir yer yok.

Onay süresi pazaryerine göre değişiyor: bazılarında aynı gün içinde sonuçlanıyor, bazılarında
iki üç günü buluyor.

## F · Güncelleme ve kaldırma

| Olay | Kim | Sıklık |
|---|---|---|
| Ürün bilgileri güncellendi | biz | nadiren |
| Güncellenen ürün onaya gönderildi | biz | nadiren |
| Fiyat ve stok liste satırından güncellendi | biz | çok sık |
| Ürün stok bittiği için pasife alındı ya da tükendi statüsüne geçti | pazaryeri | nadiren |
| Ürün ihlal tespitiyle satışa kapatıldı | pazaryeri | nadiren |
| Ürün satıştan kaldırıldı | biz | nadiren |
| Ürün silindi | biz | nadiren |
| Ürün arşive alındı | pazaryeri | nadiren |

Ürün bilgisinde yapılan her değişiklik ürünü yeniden onaya sokuyor.

Fiyat ve stok güncellemesi daha basit bir iş: ürün detayına girmeden, listelenen ürün
satırının üzerinden de yapılabiliyor. Buna rağmen bazı pazaryerlerinde bu güncelleme de
doğrudan geçmiyor, ürünü yeniden onaya sokuyor.

Varyant tarafında pazaryerleri renk ve beden gibi varyantları destekliyor, ama firma bunu
kullanmamayı tercih etmiş: **her varyant ayrı bir ürün olarak açılıyor.** Bu bir zorunluluk
değil, tercih — satıcılar aynı ürünleri varyantlı olarak da listelemiş olabiliyor. Aynı ürünün
firmada varyantsız, satıcıda varyantlı listelenmiş olması bugüne kadar bir soruna yol açmadı.

Satıştan kaldırmak ile silmek pazaryerine göre farklı davranıyor. Bazı pazaryerlerinde ve bazı
statülerdeki ürünler gerçekten siliniyor, bazıları silinmiyor, bazıları arşivde kalıyor.

---

## Hot spot'lar

1. **Aynı iş her pazaryerinde baştan yapılıyor.** Tek bir ürün için ürün adı, açıklama,
   görsel, kod alanları, kategori ve özellikler her pazaryerinde yeniden giriliyor. Sitede
   aynı iş tek seferde bitiyor; bu maliyet yalnızca pazaryeri tarafında doğuyor.

2. **Ürün yaşam döngüsü pazaryerleri arasında en çok ayrışan alan.** Statü kümeleri, onayın
   görünüp görünmemesi, neyin değiştirilebilir olduğu, silme ve arşivleme davranışı — hepsi
   farklı. Tek bir ortak modele indirgemek bu akışta açıkça zor.

3. **Onay takibi paneller arası geziyle yapılıyor.** Bir ürünün hangi pazaryerinde onaylı,
   hangisinde reddedilmiş, hangisinde revize beklediği tek bir ekranda görünmüyor.

4. **Bazı kapanmalar geri alınamıyor.** Satışa kapatılan ürünlerin bir kısmı düzeltilip
   açılabiliyor, bir kısmı hiçbir şekilde açılamıyor.

5. **Her güncelleme onay riski taşıyor.** Ürün bilgisinde yapılan basit bir değişiklik bile
   ürünü yeniden onay sürecine sokuyor.

6. **Satıcıların ürün yüklemesi firmanın elinde değil.** Firma yalnızca ana bilgiyi
   gönderiyor; listelemenin nasıl ve ne zaman yapıldığı satıcıda kalıyor. Bilgi de sistemden
   değil, WhatsApp ve e-posta üzerinden gidiyor.

7. **Ürünün ana bilgisi tek bir bilgisayarda duruyor.** Görsel, metin ve kılavuz bir dosyada
   toplanıyor ama o dosya paylaşılan bir yerde değil. Ürünün kaynak bilgisine ulaşmak o
   makineye bağlı.

8. **Kapanan ilan kurtarılmıyor, yenisi açılıyor.** Açılamayan ürün için aynı ürün farklı
   barkodla sıfırdan oluşturuluyor. Böylece aynı fiziksel ürünün pazaryerinde birden fazla
   barkodu oluşuyor. Eski ilan da ortadan kalkmıyor: bazı pazaryerlerinde pasif statüde
   duruyor, bazılarında siliniyor — yani aynı ürünün geçmişi pazaryerine göre farklı yerlerde
   kalıyor.

## Terimler

| Terim | Anlamı |
|---|---|
| Barkod | Ürünün değiştirilemeyen tanımlayıcısı; panele elle giriliyor |
| Satıcı stok kodu | Satıcının kendi verdiği kod; bazı pazaryerlerinde değiştirilebiliyor |
| Kategori özellik listesi | Seçilen kategoriye göre pazaryerinin doldurulmasını istediği alanlar |
| Onay süreci | Ürünün pazaryeri tarafından incelendiği aşama; bazı pazaryerlerinde görünmüyor |
| Revize | Ürünün düzeltilip yeniden gönderilmesini gerektiren onaylanmama hâli |
| Satışa kapatma | Ürünün satıştan çıkarılması; bir kısmı geri alınabiliyor, bir kısmı alınamıyor |

## Açık sorular

Bu akışta açık soru kalmadı.

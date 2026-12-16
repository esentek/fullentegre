# ADR-0047 — Dört pazaryerinin kategori ağacı da çekilir

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-13
- **Karar sahibi:** Yazılım geliştirici
- **Karar türü:** mimari
- **Değişen maddeler:** [ADR-0044](0044-kategori-kaynagi.md) §5'in
  "ağaç tek parça taşınmaz" kuralı yürürlüktedir ve genişler: artık dört
  ağaç için geçerli. 1. maddedeki **kaynak pazaryeri Trendyol kararı
  değişmiyor** — kullanıcı hâlâ yalnız Trendyol ağacından seçiyor.
  [ADR-0046](0046-kosullu-kategori-eslesmesi.md)'nın beş maddesi de
  yürürlüktedir.
- **İlgili:** [ADR-0044](0044-kategori-kaynagi.md), [ADR-0045](0045-kategori-kaynagi-katalogun-icinde.md), [ADR-0046](0046-kosullu-kategori-eslesmesi.md), [ADR-0023](0023-senkronizasyon.md), [ADR-0036](0036-guvenlik-tabani.md)

## Bağlam

### Bugün yalnız bir ağaç çekiliyor

[ADR-0044](0044-kategori-kaynagi.md) §1 Trendyol'u **seçim ağacı** yaptı:
kullanıcı kategoriyi Trendyol'un ağacından seçiyor, diğer pazaryerlerinin
karşılığı eşleşmeden geliyor. Çekim de buna göre kuruldu — yalnız Trendyol
ağacı çekiliyor ve `catalog.marketplace_categories` tablosunda duruyor.

Hedef pazaryerlerinin kategorileri bizde **yalnız eşleşme satırının içinde
metin olarak** duruyor: kimlik, ad, yol. Yani o kategorinin bir fotoğrafı,
canlı bağlantısı değil.

### Fotoğraf eskiyor

Pazaryerleri kategori ağaçlarını değiştiriyor. Kategori siliniyor, adı
değişiyor, yenisi açılıyor. Dört pazaryerinde de oluyor ve etkisi farklı:

**Kaynak tarafında silinme.** Trendyol bir uç kategoriyi kaldırırsa o
kategoriye bağlı bütün eşleşmeler boşa çıkıyor. Kullanıcı ekranda artık var
olmayan bir kategori görüyor ve onu seçebiliyor.

**Hedef tarafında silinme.** Hepsiburada "Erkek Şapka"yı kaldırırsa bizim
eşleşme satırımız o kimliği taşımaya devam ediyor. Ekranda yeşil çip
görünüyor, kullanıcı kategoriyi seçiyor, hata **ilan açılırken** çıkıyor.
Hatanın görüldüğü yer, sebebinin olduğu yerden günler uzakta.

Trendyol tarafında bu sorun çözülmüş durumda: ağaç günde bir çekiliyor,
değişiklikler deftere yazılıyor, ekranda şerit çıkıyor. Diğer üç pazaryeri
için o mekanizmanın hiçbiri yok.

### Eşleştirme de ağaç istiyor

Eşleşme verisi hazır yükleniyor ([ADR-0044](0044-kategori-kaynagi.md) §7) ama
eksik kalan kategoriler var. Eksiği tamamlamak için hedef pazaryerinin ağacını
gezebilmek gerekiyor; elde yalnız eşleşmiş olanların kimlikleri varken
"Hepsiburada'da bunun karşılığı hangi kategori" sorusu sorulamıyor.

### Dört pazaryeri dört ayrı iş

Çekim yolları birbirine benzemiyor:

| Pazaryeri | Erişim | Şekil |
|---|---|---|
| Trendyol | herkese açık | tek istek, iç içe ağaç |
| Hepsiburada | kimlik gerekiyor | sayfalı düz liste |
| Pazarama | kimlik gerekiyor (jeton) | tek istek, düz liste |
| n11 | kimlik gerekiyor | tek istek, iç içe ağaç |

Trendyol dışındakiler satıcı kimliği istiyor. Kategori ağacı her satıcı için
aynı olduğu için hangi satıcının kimliğiyle çekildiği sonucu değiştirmiyor.

## Karar

### 1 · Dört pazaryerinin ağacı da çekilir ve saklanır

`catalog.marketplace_categories` dört ağacı birden tutar. Tablonun anahtarı
zaten `(marketplace, external_id)`; şema değişmiyor.

**TRENDYOL SEÇİM AĞACI OLMAYA DEVAM EDİYOR.** Kullanıcı kategoriyi yalnız
ondan seçiyor ([ADR-0044](0044-kategori-kaynagi.md) §1 yürürlükte). Diğer üç
ağacın işi seçtirmek değil **doğrulamak ve eşleştirmeye zemin olmak**.

### 2 · Kimlik gerektiren çekim, bağlı bir hesabın kimliğiyle yapılır

Hepsiburada, n11 ve Pazarama ağaçları o pazaryerine bağlı **herhangi bir
aktif bağlantının** kimliğiyle çekilir.

**HANGİ SATICI OLDUĞU SONUCU DEĞİŞTİRMİYOR**: kategori ağacı pazaryerinin
kendi ağacı, satıcıya göre farklılaşmıyor. Satıcı başına ayrı ağaç tutmak
aynı veriyi satıcı sayısı kadar çoğaltmak olurdu.

Bu, [ADR-0036](0036-guvenlik-tabani.md)'nın kayıt sahipliği kuralına aykırı
değil: ağaç bir satıcının kaydı değil, kurulum geneli referans verisi. Kayıt
sahipliği satıcıya **ait** kayıtlar için geçerli.

### 3 · Bağlantısı olmayan pazaryerinin ağacı çekilmez ve bu görünür olur

Bir pazaryerine hiç aktif bağlantı yoksa ağacı çekilemez. Bu durum
**sessizce geçilmez**: o pazaryeri için "bağlantı yok, çekilemedi" bilgisi
saklanır ve ekranda yazılır.

Sessiz geçilseydi kullanıcı ağacın güncel olduğunu sanırdı. Boş bir ağaç ile
çekilememiş bir ağaç aynı görünmemeli — aynı ayrım
[ADR-0046](0046-kosullu-kategori-eslesmesi.md) §5'te eşleşme için de var.

### 4 · Hedefi silinmiş eşleşme KIRIK sayılır, silinmez

Bir eşleşmenin hedef kategorisi hedef pazaryerinin ağacında artık yoksa o
eşleşme **kırık**tır.

Kırık eşleşme **saklanmıyor, hesaplanıyor**: eşleşme satırının hedef kimliği
hedef ağaçta aranıyor. Saklansaydı iki kaynaktan doğru olması gerekirdi ve
ağaç değişip bayrak güncellenmediğinde tablo yalan söylerdi. Aynı gerekçe
[ADR-0046](0046-kosullu-kategori-eslesmesi.md) §5'te `default` durumu için de
geçerli.

**EŞLEŞME SİLİNMİYOR.** Hedef geri gelebilir; silmek elle kurulmuş bir
eşleştirmeyi geri alınamaz biçimde kaybetmek olurdu. Kırık eşleşme ekranda
kendi durumuyla görünür.

**KIRIK TESPİTİ YALNIZ AĞACI ÇEKİLMİŞ PAZARYERİ İÇİN YAPILIR.** Ağaç boşken
"hedef ağaçta var mı" sorusunun cevabı her zaman hayırdır; o pazaryerinin
bütün eşleşmeleri silinmiş görünürdü. Orada söylenecek şey "silinmiş" değil
**"bilinmiyor"**: ağaç henüz çekilmedi (§3). Çekilmemiş pazaryerinin
eşleşmeleri kendi saklanmış durumuyla görünür, ekran da o pazaryerinin ağacının
çekilmediğini ayrıca yazar.

### 5 · Değişiklik defteri pazaryeri başına okunur

Defter zaten pazaryeri kolonu taşıyor; şema değişmiyor. Dört pazaryerinin
değişiklikleri aynı deftere yazılır ve pazaryerine göre süzülerek okunur.

Ayrı defter açılmadı: değişikliğin şekli dört pazaryerinde de aynı (eklendi,
silindi, adı değişti) ve tek defter "son gördüğüm nokta" işaretini tek sayıda
tutuyor.

### 6 · Çekim sırası birbirini düşürmez

Bir pazaryerinin ağacı çekilemezse diğerlerinin çekimi durmaz. Her pazaryeri
kendi sonucunu taşır: çekilen kategori sayısı, bulunan değişiklik sayısı ya
da neden çekilemediği.

Toplu başarısızlık, bir pazaryerinin geçici arızasında bütün ağaçların bayat
kalması demek olurdu.

### 7 · Bütün ağaçlar her gece çekilir

Çekim **yalnız gece penceresinde** (02:00–06:00) yapılır ve aralık
dördünde de **günde bir**dir.

**NEDEN GECE.** Kategori ağacı gün içinde kullanılan bir veri: kullanıcı
ürün eklerken ağaçta geziniyor ve eşleşmeye bakıyor. Çekim ağacı baştan
yazıyor; gündüz koşan bir tur, gezinilen listeyi kullanıcının altından
değiştiriyor. Gece penceresinde kimse ekranda değil. Aynı pencere
pazaryerine de iyi geliyor: istek yoğunluğunun en düşük olduğu saatler.

Takvimi tanımsız bir pazaryeri de gece sayılır. Varsayılanın gündüz
olması, takvime eklenmesi unutulan bir pazaryerinin ağacı kullanıcı
ekrandayken yeniden yazması demek olurdu.

**NEDEN DÖRDÜ DE GÜNDE BİR.** Hiçbirinin çekimi pahalı değil; her biri
ağacın tamamını bir ya da birkaç istekte veriyor:

| Pazaryeri | İstek | Kategori |
|---|---|---|
| Trendyol | 1 | 3866 |
| Hepsiburada | 3 (sayfalı) | 4785 |
| Pazarama | 1 | 4272 |
| n11 | 1 | 4351 |

Çekim zamanı ve sonucu saklanıyor; "günü doldu mu" sorusu ona bakılarak
cevaplanıyor. Saklanmasaydı uygulama her açılışta bütün ağaçları yeniden
çekerdi.

**n11 İÇİN ÖNCE HAFTADA BİR DENMİŞTİ; O KARAR YANLIŞ BİR VARSAYIMA
DAYANIYORDU.** Bu ADR ilk yazıldığında n11 ağacının yalnız SOAP
`CategoryService` üzerinden, kategori kategori gezilerek çıkarılabildiği
sanılıyordu: `GetTopLevelCategories` kökleri, `GetSubCategories` tek bir
kategorinin çocuklarını veriyordu ve bir tur 668 çağrı ediyordu. Haftada
bir kararının tek gerekçesi o 668 çağrıydı.

Varsayım iki yönden yanlıştı. Birincisi, n11 ürün ve kategori SOAP
servislerini **25 Ocak 2025'te kapattı**; o yol artık çalışmıyor ve canlıda
"category bulunamadı" dönüyordu. İkincisi, desteklenen REST ucu ağacın
tamamını tek istekte veriyor: `GET /cdn/categories`, kimlik `appKey` ve
`appSecret` başlıklarında. Yanıt iç içe bir ağaç ve `subCategories` alanı
null olan düğüm uç kategori.

Gerekçe düştüğü için karar da düştü: **n11 artık diğer üçü gibi her gece
çekiliyor.** Günde bir çekim, bir gün içinde silinen bir hedef kategorinin
ertesi gün kırık olarak görünmesi demek; haftalık aralıkta o kategori altı
gün daha sağlam görünmeye devam ederdi.

**GECE KURALI DEĞİŞMEDİ.** Dördü de yalnız gece penceresinde çekiliyor;
gerekçesi çağrı sayısı değil, ekranın altından veri değiştirmemek.

## Neden diğerleri değil

### Yalnız Trendyol ağacını çekmeye devam etmek

En ucuz yol: hiçbir şey yazmamak. Bırakılmadı çünkü hedef tarafındaki
silinmeler görünmüyor ve hata ilan açılırken, sebebinden günler sonra
çıkıyor.

### Hedef kategorileri eşleşme satırında taşımaya devam etmek

Bugünkü hâl. Satırdaki ad ve yol **fotoğraf**; hedef pazaryerinde ne olduğunu
söylemiyor. Fotoğrafı tazelemek için zaten ağacı çekmek gerekiyor, yani ağacı
çekmemenin bir tasarrufu yok.

### Eşleşmeyi hedef ağaca yabancı anahtarla bağlamak

Veritabanı kısıtı, hedef silinince eşleşmeyi de silerdi. İstenen bu değil:
kırık eşleşme **görünmeli**, kaybolmamalı. Ayrıca hedef ağaç bir pazaryerinin
verisi; onu kendi tablomuzun bütünlük kısıtı yapmak, dışarıdaki bir sistemin
bizim satırlarımızı silmesine izin vermek olurdu.

### Satıcı başına ayrı ağaç tutmak

Kimlik satıcıya ait olduğu için akla geliyor. Tutulmadı: ağaç pazaryerinin
kendi ağacı ve satıcıya göre değişmiyor. Satıcı başına tutmak aynı 3866
satırı satıcı sayısı kadar çoğaltırdı.

### Kırık eşleşmeyi tabloya bayrak olarak yazmak

Okuması ucuz olurdu. Yazılmadı: bayrak ağaçtan bağımsız bir ikinci doğru
kaynağı yaratır ve ağaç değişip bayrak güncellenmediğinde tablo yalan söyler.
Hesaplamanın maliyeti bir birleştirme.

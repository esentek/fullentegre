# catalog/stock-movement Specification

## Purpose

Eldeki miktarı değiştiren her olayın kaydı. Miktar hiçbir yerde elle yazılmaz;
giriş, çıkış, fire ve sayım farkı birer hareket olarak yazılır ve eldeki miktar
bu hareketlerin toplamıdır.

## Requirements

### Requirement: Hareket bir fişe bağlı olarak yazılır

Tek başına duran hareket yazılamaz ZORUNLUDUR (SHALL). Her hareket bir fişin
satırıdır; fiş hareketlerin ortak bilgilerini taşır: tür, tarih ve türe göre
tedarikçi ve irsaliye numarası.

#### Scenario: Fiş kaydedilir

- **WHEN** kullanıcı fiş türünü, tarihini ve en az bir satırı girip kaydeder
- **THEN** fiş kaydedilir
- **AND** satırları birer hareket olarak eldeki miktarlara yansır

#### Scenario: Satırsız fiş kaydedilmek istenir

- **WHEN** kullanıcı hiç satır girmeden kaydetmeyi dener
- **THEN** fiş kaydedilmez

#### Scenario: Fişin satırları görüntülenir

- **WHEN** kullanıcı kaydedilmiş bir fişi açar
- **THEN** fişin türü, tarihi, tedarikçisi ve bütün satırları görünür

### Requirement: Fiş türü hareketin yönünü ve istenen alanları belirler

Fiş dört türden birini taşır ZORUNLUDUR (SHALL): Mal Girişi, Çıkış, Fire,
Sayım. Tür satırların yönünü belirler ve ekranda hangi alanların sorulacağını
belirler.

#### Scenario: Mal Girişi fişi

- **WHEN** kullanıcı Mal Girişi türünü seçer
- **THEN** tedarikçi, irsaliye numarası ve satır başına alış fiyatı sorulur
- **AND** bütün satırlar eldeki miktarı artırır

#### Scenario: Mal Girişi satırının kalemi reçetelidir

- **WHEN** Mal Girişi fişinin bir satırı reçetesi olan bir kaleme işaret eder
- **THEN** o satırın girişi yazılır
- **AND** reçetesindeki bileşenlerin tüketimi de aynı kaydetmeyle yazılır
- **AND** bileşen miktarları kullanıcıya sorulmaz

#### Scenario: Bütün satırları reçeteli olan Mal Girişi fişi

- **WHEN** Mal Girişi fişinin bütün satırları reçetesi olan kalemlere işaret
  eder ve tedarikçi seçilmemiştir
- **THEN** fiş kaydedilir
- **AND** tedarikçi istenmez — kimseden mal alınmamış, üretilmiştir

#### Scenario: Satın alınan satırı olan Mal Girişi fişi

- **WHEN** Mal Girişi fişinin en az bir satırı reçetesi olmayan bir kaleme
  işaret eder ve ne ortak ne de satır tedarikçisi seçilmiştir
- **THEN** fiş kaydedilmez
- **AND** tedarikçinin gerekli olduğu yazılır

#### Scenario: Fire fişi

- **WHEN** kullanıcı Fire türünü seçer
- **THEN** tedarikçi ve alış fiyatı sorulmaz
- **AND** satır başına fire sebebi sorulur
- **AND** bütün satırlar eldeki miktarı azaltır

#### Scenario: Çıkış fişi

- **WHEN** kullanıcı Çıkış türünü seçer
- **THEN** satır başına çıkış sebebi sorulur
- **AND** bütün satırlar eldeki miktarı azaltır

#### Scenario: Sebep listesinde olmayan bir sebep

- **WHEN** kullanıcının sebebi listede yoktur
- **THEN** "diğer" seçilip serbest metin yazılabilir

### Requirement: Sayım fişi aynı fişte hem artış hem azalış taşır

Sayım fişinin satırları tek bir yöne bağlı değildir ZORUNLUDUR (SHALL). Sayımda
bazı kalem fazla, bazı kalem eksik çıkar; ikisi aynı fişte yazılır.

#### Scenario: Karışık yönlü sayım fişi

- **WHEN** kullanıcı sayım fişine bir kalem için fazla, başka bir kalem için
  eksik miktar yazar
- **THEN** fiş kaydedilir
- **AND** her satır kendi yönünde eldeki miktara yansır

#### Scenario: Sayımda sayılan miktar girilir

- **WHEN** kullanıcı bir satıra sayımda bulduğu miktarı yazar
- **THEN** ekran defterdeki miktarı ve aradaki farkı gösterir
- **AND** kaydedilen hareket fark kadardır

### Requirement: Tedarikçi hareketin alanıdır, kalemin değil

Tedarikçi kalem kaydında defterin kaynağı olarak tutulmaz ZORUNLUDUR (SHALL).
Aynı kalem birden çok tedarikçiden girebilir; hangi girişin hangi tedarikçiden
geldiğinin tek doğru cevabı o hareketin kendi alanıdır.

Kalemin üstünde duran tedarikçi ve marka **son kullanılan değerin
hatırlanmasıdır** ZORUNLUDUR (SHALL): yeni bir stok girişi yapılırken alanlar
boş gelmesin diye durur. Geçmişi bu değer anlatmaz; geçmişi hareketler anlatır.

#### Scenario: Aynı kalem iki tedarikçiden girer

- **WHEN** aynı kalem için iki ayrı tedarikçiden iki Mal Girişi fişi yazılır
- **THEN** iki hareket de kaydedilir
- **AND** eldeki miktar ikisinin toplamıdır

#### Scenario: Kalemin tedarikçi geçmişi görüntülenir

- **WHEN** kullanıcı bir kalemin ekranını açar
- **THEN** o kalemin hangi tedarikçilerden hangi tarihlerde hangi fiyattan
  girdiği listelenir
- **AND** bu liste hareketlerden okunur

#### Scenario: Kalemdeki tedarikçi son girişi gösterir

- **WHEN** kullanıcı aynı kaleme iki ayrı tedarikçiden giriş yapar
- **THEN** kalemin üstündeki tedarikçi son girişin tedarikçisidir
- **AND** ilk girişin tedarikçisi o hareketin üstünde durmaya devam eder

### Requirement: Ortak tedarikçi satırları doldurur, satır kendi tedarikçisini taşıyabilir

Fişin üstünde seçilen tedarikçi bütün satırlara yerleşir ZORUNLUDUR (SHALL).
Bir satır kendi tedarikçisiyle değiştirilebilir; o satır üstteki seçimden
etkilenmez.

#### Scenario: Ortak tedarikçi seçilir

- **WHEN** kullanıcı fişin üstünde bir tedarikçi seçer
- **THEN** o anda duran bütün satırların tedarikçisi o olur
- **AND** sonradan eklenen satırlar da aynı tedarikçiyle açılır

#### Scenario: Bir satırın tedarikçisi değiştirilir

- **WHEN** kullanıcı tek bir satırın tedarikçisini başkasıyla değiştirir
- **THEN** yalnız o satır değişir
- **AND** üstteki ortak tedarikçi sonradan değiştirilse bile o satır korunur

### Requirement: Tek fişte birden çok kalem girilir

Bir fişe istenen sayıda satır eklenebilir ZORUNLUDUR (SHALL). Tek teslimatta
gelen bütün kalemler tek fişte, tek kaydetmeyle girilir; kalem başına ekran
dolaşılmaz.

#### Scenario: On kalem tek fişte girilir

- **WHEN** kullanıcı bir fişe on satır ekleyip kaydeder
- **THEN** on hareket birden kaydedilir
- **AND** on kalemin eldeki miktarı aynı anda değişir

#### Scenario: Satırlardan biri hatalıdır

- **WHEN** fişin satırlarından biri kaydedilemez
- **THEN** fişin hiçbir satırı kaydedilmez
- **AND** hangi satırın neden kaydedilemediği ekranda gösterilir

#### Scenario: Aynı kalem iki satırda geçer

- **WHEN** kullanıcı aynı kalemi iki ayrı satıra yazar
- **THEN** iki satır da kaydedilir
- **AND** ikisi de eldeki miktara ayrı ayrı yansır

### Requirement: Fiş ekranından yeni kalem açılabilir

Fiş girilirken sistemde kayıtlı olmayan bir kalem çıktığında kullanıcı ekran
değiştirmeden kalem açabilir ZORUNLUDUR (SHALL). Açılan kalem fişin satırına
yerleşir ve girilmiş diğer satırlar kaybolmaz.

#### Scenario: Fişten yeni kalem açılır

- **WHEN** kullanıcı fişte sistemde olmayan bir kalemi girmek ister
- **THEN** kalem açma ekranı açılır
- **AND** kaydedince kalem o satıra yerleşir
- **AND** fişte daha önce girilmiş satırlar olduğu gibi durur

#### Scenario: Kalem açma iptal edilir

- **WHEN** kullanıcı açtığı kalem ekranını kaydetmeden kapatır
- **THEN** fişin o satırı boş kalır
- **AND** fişin diğer satırları korunur

### Requirement: Yazılmış hareket değiştirilmez, ters hareketle kapanır

Kaydedilmiş bir hareket düzenlenemez ve silinemez ZORUNLUDUR (SHALL). Yanlış
girilmiş hareket, onu iptal eden ters bir hareketle kapanır; iki satır da
defterde durur.

Kullanıcıya bu iki ayrı yol olarak sunulur ZORUNLUDUR (SHALL): `Geri Al`
yalnız ters hareketi yazar — hareket hiç olmamalıydı demektir. `Düzelt` ters
hareketle birlikte yeni doğrusunu da yazar — hareket olmalıydı ama yanlış
girilmiştir.

#### Scenario: Hareket düzenlenmek istenir

- **WHEN** kullanıcı kaydedilmiş bir hareketin miktarını değiştirmeyi dener
- **THEN** alan düzenlenemez
- **AND** `Düzelt` ve `Geri Al` seçenekleri sunulur

#### Scenario: Ters hareket yazılır

- **WHEN** kullanıcı bir hareketi ters hareketle kapatır
- **THEN** aynı miktarda karşı yönde bir hareket oluşur
- **AND** eldeki miktar hareketten önceki hâline döner
- **AND** iki hareket birbirine bağlı görünür

#### Scenario: Kapatılmış hareket yeniden kapatılmak istenir

- **WHEN** kullanıcı zaten ters hareketi olan bir hareketi yeniden kapatmayı
  dener
- **THEN** ikinci ters hareket oluşmaz

### Requirement: Fiş toptan ters fişle kapanır

Yanlış girilmiş bir fiş satır satır düzeltilmek zorunda değildir ZORUNLUDUR
(SHALL). Fişin tamamı, satırlarının tersini taşıyan tek bir ters fişle kapanır.

#### Scenario: Fiş toptan kapatılır

- **WHEN** kullanıcı on satırlı bir fişi ters fişle kapatır
- **THEN** on satırın tersini taşıyan yeni bir fiş oluşur
- **AND** on kalemin eldeki miktarı fişten önceki hâline döner
- **AND** iki fiş birbirine bağlı görünür

#### Scenario: Kapatılmış fiş listede görünür

- **WHEN** kullanıcı fiş listesini açar
- **THEN** kapatılmış fiş kapatılmış olarak işaretli görünür
- **AND** onu kapatan ters fiş de listede durur

### Requirement: Açılış miktarı bir hareket olarak yazılır

Kalem açılırken girilen başlangıç miktarı kalemin bir alanı değildir ZORUNLUDUR
(SHALL); kaydedilince bir açılış hareketi doğar. Girilen birim maliyet de o
hareketin fiyatıdır.

#### Scenario: Başlangıç miktarıyla kalem açılır

- **WHEN** kullanıcı kalem açarken başlangıç miktarı ve birim maliyet girer
- **THEN** kalem kaydedilir
- **AND** o miktarda bir açılış hareketi oluşur
- **AND** hareketin fiyatı girilen birim maliyettir

#### Scenario: Başlangıç miktarı boş bırakılır

- **WHEN** kullanıcı başlangıç miktarı girmeden kalemi kaydeder
- **THEN** kalem kaydedilir
- **AND** hiçbir hareket oluşmaz
- **AND** eldeki miktar sıfır görünür

#### Scenario: Açılış hareketi sonradan düzeltilmek istenir

- **WHEN** kullanıcı açılış miktarını kalem ekranından değiştirmeyi dener
- **THEN** alan düzenlenemez
- **AND** düzeltmenin ters hareketle yapılacağı ekranda yazılır

### Requirement: Elle girilen çıkış eldeki miktar yetmese de kaydedilir

Çıkış, fire ve sayım hareketleri eldeki miktar yetmediği için reddedilmez
ZORUNLUDUR (SHALL). Fiilen yapılmış işin kaydedilememesi kullanıcıyı gerçek
olmayan bir giriş fişi açmaya zorlar; eksi bakiye ise girilmemiş bir girişin
görünür işaretidir.

#### Scenario: Eldeki miktardan fazla çıkış yazılır

- **WHEN** kullanıcı eldeki miktardan fazla bir çıkış satırı kaydeder
- **THEN** hareket kaydedilir
- **AND** eldeki miktar sıfırın altına düşer
- **AND** kalem eksi bakiyeli olarak işaretlenir

#### Scenario: Eksiye düşerken kullanıcı uyarılır

- **WHEN** kaydedilecek satır eldeki miktarı sıfırın altına düşürecektir
- **THEN** kaydetmeden önce uyarı gösterilir
- **AND** kullanıcı onaylayınca kayıt tamamlanır

### Requirement: Fiş irsaliye numarasıyla ve tedarikçiyle bulunur

Kaydedilmiş fişler listelenebilir ve aranabilir ZORUNLUDUR (SHALL). Arama
tedarikçi, tarih aralığı, fiş türü ve irsaliye numarası üzerinden çalışır.

#### Scenario: Tedarikçiye göre aranır

- **WHEN** kullanıcı bir tedarikçi seçer
- **THEN** o tedarikçiden gelen fişler ve her birinin satırları listelenir

#### Scenario: İrsaliye numarasına göre aranır

- **WHEN** kullanıcı bir irsaliye numarası girer
- **THEN** o numarayı taşıyan fiş listelenir

#### Scenario: Fiş listesi sayfalanır

- **WHEN** kullanıcı fiş listesini açar
- **THEN** liste sayfa sayfa gelir
- **AND** toplam fiş sayısı görünür

### Requirement: Fiş yalnız sahibi satıcıya görünür

Hiçbir fiş ve hareket sorgusu yalnız kimlikle çalışmaz ZORUNLUDUR (SHALL). Her
okuma ve her yazma satıcı kimliğiyle birlikte çalışır.

#### Scenario: Başka satıcının fişi istenir

- **WHEN** kullanıcı başka bir satıcıya ait bir fişin kimliğiyle istek yapar
- **THEN** kayıt dönmez
- **AND** fişin var olup olmadığı bilgisi sızmaz

#### Scenario: Başka satıcının kalemine hareket yazılmak istenir

- **WHEN** fiş satırı başka bir satıcının kalemine işaret eder
- **THEN** fiş kaydedilmez

### Requirement: Mal girişi satırı ambalajla girilebilir

Mal girişi fişinin satırı, stok miktarını doğrudan almak yerine **ambalaj
adı**, **ambalaj adedi** ve **ambalajın içindeki miktar** ile de alabilir.
Stok miktarı `ambalaj adedi × içindeki` olarak hesaplanır ve deftere stok
biriminde yazılır ZORUNLUDUR (SHALL).

Üç alan birlikte doldurulur ya da üçü birden boş bırakılır. Boş bırakıldığında
satır bugünkü gibi doğrudan miktarla çalışır.

#### Scenario: Ambalajla giriş

- **WHEN** birimi `Adet` olan A4 kağıdı için ambalaj `Top`, adet `1`,
  içindeki `100` girilir
- **THEN** hareket `100 Adet` olarak yazılır
- **AND** hareketin üstünde ambalaj adı `Top`, adedi `1`, içindekisi `100`
  saklanır

#### Scenario: Ambalaj girilmeden giriş

- **WHEN** satırda ambalaj alanları boş bırakılıp miktar `100` yazılır
- **THEN** hareket `100` olarak yazılır
- **AND** hareketin ambalaj bilgisi boş kalır

#### Scenario: Eksik ambalaj bilgisi reddedilir

- **WHEN** ambalaj adı girilip içindeki boş bırakılır
- **THEN** satır reddedilir ve eksik alan bildirilir

#### Scenario: Ambalaj yalnız mal girişinde

- **WHEN** çıkış, fire ya da sayım fişinin satırına ambalaj bilgisi verilir
- **THEN** istek reddedilir

### Requirement: Ambalaj bilgisi hareketin üstünde durur

Ambalaj adı ve içindeki miktar kalemin alanı değildir; her hareket kendi
ambalaj bilgisini taşır ZORUNLUDUR (SHALL). Aynı kalem farklı girişlerde
farklı ambalajla gelebilir.

#### Scenario: Aynı kalem iki farklı ambalajla

- **WHEN** A4 kağıdına önce `1 Top × 100`, sonra `2 Top × 250` girilir
- **THEN** iki hareket de yazılır ve bakiye `600 Adet` olur
- **AND** her hareket kendi ambalaj bilgisini korur

### Requirement: Ambalaj başına fiyat birim fiyata çevrilir

Satırın fiyatı ambalaj başına girilebilir. Deftere yazılan birim fiyat
`ambalaj fiyatı ÷ içindeki` olur ZORUNLUDUR (SHALL).

#### Scenario: Ambalaj fiyatı bölünüyor

- **WHEN** `1 Top × 100` için ambalaj fiyatı `180` girilir
- **THEN** hareketin birim fiyatı `1,80` olur

### Requirement: Son kullanılan ambalaj önerilir

Bir kalemin listede dönen bilgisi, o kalemin **en son mal girişindeki**
ambalaj adını ve içindeki miktarını taşır ZORUNLUDUR (SHALL). Bu bilgi
öneridir; kalemde saklanmaz, hareket geçmişinden okunur.

#### Scenario: Önceki ambalaj öneriliyor

- **WHEN** A4 kağıdına daha önce `Top × 100` ile giriş yapılmıştır
- **THEN** kalem listesinde o kalemin son ambalajı `Top` ve içindekisi `100`
  olarak döner

#### Scenario: Hiç ambalajlı giriş yoksa öneri boş

- **WHEN** kaleme hiç ambalajlı giriş yapılmamıştır
- **THEN** son ambalaj bilgisi boş döner

#### Scenario: Ters fişin hareketi öneri üretmez

- **WHEN** ambalajlı bir giriş fişi ters fişle kapatılmıştır ve başka giriş
  yoktur
- **THEN** son ambalaj bilgisi boş döner

### Requirement: Stok girişi kalem satırından tek ekranda yapılır

Kullanıcı kalem listesindeki bir satırdan o kalemin stok girişini tek bir
ekranda yapabilir ZORUNLUDUR (SHALL). Ekran tek kaleme bağlıdır; satıcı, fiş
türü, tarih ve kalem yeniden seçilmez.

Ekranda kalem adı, stok kodu ve barkod salt okunur durur. Girilen alanlar:
eklenecek stok miktarı, tedarikçi ismi, tedarikçi markası, tedarikçi barkodu,
birim maliyeti, satın alma linki, KDV oranı. Ana kalem adı ve kritik stok bu
ekranda sorulmaz.

#### Scenario: Tek kalemlik giriş kaydedilir

- **WHEN** kullanıcı eklenecek stok miktarını ve tedarikçi bilgilerini girip
  kaydeder
- **THEN** o kalem için bir mal girişi hareketi oluşur
- **AND** eldeki miktar girilen kadar artar

#### Scenario: Miktar alanının adı eklemeyi anlatır

- **WHEN** kullanıcı ekranı açar
- **THEN** miktar alanı eklenecek stok miktarı olarak adlandırılmıştır
- **AND** başlangıç miktarı ifadesi bu ekranda kullanılmaz

#### Scenario: Sistem kodları değiştirilemez

- **WHEN** kullanıcı stok kodunu ya da barkodu değiştirmeyi dener
- **THEN** alanlar düzenlenemez

#### Scenario: Miktar girilmeden kaydedilmek istenir

- **WHEN** kullanıcı miktar girmeden kaydetmeyi dener
- **THEN** hareket oluşmaz
- **AND** eksik alan ekranda işaretlenir

#### Scenario: Tedarikçi seçilmeden kaydedilmek istenir

- **WHEN** kullanıcı tedarikçi seçmeden kaydetmeyi dener
- **THEN** hareket oluşmaz
- **AND** tedarikçinin girişte zorunlu olduğu ekranda belirtilir

#### Scenario: Sevkiyat tarihi takvimden seçilir

- **WHEN** kullanıcı ekranı açar
- **THEN** kimlik alanlarının altında sevkiyat tarihi kutusu durur
- **AND** kutu bugünün tarihiyle gelir
- **AND** tarih takvimden seçilir, elle yazılmaz

#### Scenario: Geçmiş bir güne hareket yazılır

- **WHEN** kullanıcı tarihi dünün tarihiyle değiştirip kaydeder
- **THEN** hareket o günün tarihiyle yazılır
- **AND** defterde o tarihle görünür

#### Scenario: Kaydettikten sonra kalem ekranına dönülür

- **WHEN** giriş kaydedilir
- **THEN** stok girişinin yapıldığı ekranda bildirilir
- **AND** kullanıcı o kalemin düzeltme ekranına götürülür
- **AND** o ekranda son girilen tedarikçi, marka, maliyet, link ve KDV oranı
  durur

### Requirement: Stok çıkışı kalem satırından tek ekranda yapılır

Kullanıcı kalem listesindeki bir satırdan o kalemin stok çıkışını tek bir
ekranda yapabilir ZORUNLUDUR (SHALL). Çıkış ekranı girişten kısadır: miktar,
sebep ve not sorulur. Tedarikçi, birim maliyeti, satın alma linki ve KDV oranı
sorulmaz — çıkışta satın alma bilgisi yoktur.

Sebep listesi: `Satış`, `Ziyan`, `Fire`, `Numune`.

#### Scenario: Çıkış kaydedilir

- **WHEN** kullanıcı miktar ve sebep girip kaydeder
- **THEN** o kalem için bir çıkış hareketi oluşur
- **AND** eldeki miktar girilen kadar azalır

#### Scenario: Satın alma alanları sorulmaz

- **WHEN** kullanıcı çıkış ekranını açar
- **THEN** tedarikçi, birim maliyeti, satın alma linki ve KDV oranı alanları
  görünmez

#### Scenario: Sebep seçilmeden kaydedilmek istenir

- **WHEN** kullanıcı sebep seçmeden kaydetmeyi dener
- **THEN** hareket oluşmaz
- **AND** eksik alan ekranda işaretlenir

#### Scenario: Eldeki miktardan fazla çıkış girilir

- **WHEN** girilen miktar eldeki miktardan fazladır
- **THEN** kaydetmeden önce uyarı gösterilir
- **AND** kullanıcı onaylayınca hareket kaydedilir

### Requirement: Hareket elle girilen alanlarını dondurur

Hareket, girişi yapılırken elle girilen alanları kendi üstünde saklar
ZORUNLUDUR (SHALL): tedarikçi ismi, tedarikçi markası, tedarikçi barkodu, birim
maliyeti, satın alma linki, KDV oranı ve açıklama. Bu değerler kalem sonradan
değişse bile değişmez.

Kalem özellikleri, kalem reçetesi ve ana kalem cinsinden toplam miktar formülü
dondurulmaz; onlar kalemin tanımıdır ve her zaman güncel hâliyle okunur.

#### Scenario: Kalem değişse bile hareket değişmez

- **WHEN** bir giriş yapıldıktan sonra kalemin markası ve KDV oranı değiştirilir
- **THEN** eski hareketin markası ve KDV oranı eski hâliyle durur

#### Scenario: İki giriş iki ayrı değer taşır

- **WHEN** aynı kaleme iki ayrı tedarikçiden iki giriş yapılır
- **THEN** her hareket kendi tedarikçisini, markasını ve maliyetini gösterir

#### Scenario: Tanım alanları dondurulmaz

- **WHEN** kullanıcı bir hareketin bilgilerine bakar
- **THEN** kalem özellikleri, reçete ve toplam miktar formülü kalemin güncel
  hâlinden okunur

### Requirement: Hareket defteri sabit kolon sırasıyla listelenir

Bir kalemin hareket geçmişi şu kolon sırasıyla listelenir ZORUNLUDUR (SHALL):
`İşlem`, kalem adı, stok kodu, barkod, birim, miktar, tedarikçi markası, KDV
oranı, tarih. Tarih son veri kolonudur; ondan sonra yalnız satır işlemleri
gelir.

İşlem adları her kelimenin ilk harfi büyük yazılır: `Açılış`, `Mal Girişi`,
`Çıkış`, `Fire`, `Sayım`.

#### Scenario: Kolon sırası

- **WHEN** kullanıcı bir kalemin hareket geçmişini açar
- **THEN** ilk kolon işlem, son veri kolonu tarihtir
- **AND** satırın sonunda detay, düzeltme ve geri alma işlemleri durur

#### Scenario: İşlem adı büyük harfle başlar

- **WHEN** listede bir açılış hareketi vardır
- **THEN** işlem kolonunda `Açılış` yazar
- **AND** küçük harfle başlayan işlem adı gösterilmez

#### Scenario: Yön işaretle okunur

- **WHEN** listede bir giriş ve bir çıkış hareketi vardır
- **THEN** girişin miktarı artı, çıkışın miktarı eksi işaretiyle görünür

#### Scenario: Açıklama paragrafı kaldırılır

- **WHEN** kullanıcı hareket geçmişi kutusunu açar
- **THEN** başlığın altında açıklama paragrafı yoktur

### Requirement: Yanlış hareket tek adımda düzeltilir

Yanlış girilmiş bir hareket tek bir işlemle düzeltilebilir ZORUNLUDUR (SHALL).
Kullanıcı `Düzelt`i seçer, hareketin girildiği formu eski değerleriyle açar,
doğrusunu yazar ve kaydeder. Kayıt iki hareket yazar: eskinin tersi ve yeni
doğrusu. İkisi aynı işlemde oluşur; biri yazılıp öteki yazılmamış bir ara durum
görünmez.

Eski hareket silinmez. Üç satır birbirine bağlı durur ve eldeki miktar yalnız
düzeltilmiş değer kadar etkilenir.

#### Scenario: Miktar düzeltilir

- **WHEN** kullanıcı 100 girilmiş bir hareketi düzeltip 10 yazar
- **THEN** 100'ün tersi olan bir hareket oluşur
- **AND** 10'luk yeni bir hareket oluşur
- **AND** net etki 10 olur

#### Scenario: Eski satır defterde kalır

- **WHEN** bir hareket düzeltilir
- **THEN** eski hareket listede kapanmış olarak durur
- **AND** silinmez

#### Scenario: Yalnız geri alınır

- **WHEN** kullanıcı bir hareketi `Geri Al` ile kapatır
- **THEN** yalnız ters hareket oluşur
- **AND** yeni hareket oluşmaz

#### Scenario: Kapatılmış hareket yeniden düzeltilmek istenir

- **WHEN** kullanıcı zaten kapanmış bir hareketi düzeltmeyi dener
- **THEN** işlem reddedilir
- **AND** düzeltmenin yeni satır üzerinden yapılacağı ekranda yazar

#### Scenario: Düzeltme yarıda kalamaz

- **WHEN** düzeltme sırasında kayıt başarısız olur
- **THEN** ne ters hareket ne yeni hareket yazılır
- **AND** defter düzeltmeden önceki hâlindedir

### Requirement: Kapanmış hareketler varsayılan olarak gizlenir

Hareket defteri, ters hareketle kapanmış satırları ve onların ters
hareketlerini varsayılan olarak göstermez ZORUNLUDUR (SHALL). Listenin üstünde
`Kapanmış hareketleri göster` seçeneği durur; işaretlenince bütün satırlar
görünür.

Gizlenen satırlar silinmez; gizliyken de eldeki miktar hesabı değişmez, çünkü
kapanmış hareket ve tersi birbirini sıfırlar.

#### Scenario: Varsayılan liste

- **WHEN** kullanıcı hareket geçmişini açar
- **THEN** yalnız yaşayan hareketler listelenir
- **AND** kapanmış hareketler ve ters hareketleri görünmez

#### Scenario: Kapanmışlar açılır

- **WHEN** kullanıcı kapanmış hareketleri göster seçeneğini işaretler
- **THEN** kapanmış satırlar ve ters hareketleri de listelenir
- **AND** kapanmış satırlar işaretli görünür

#### Scenario: Gizlemek bakiyeyi değiştirmez

- **WHEN** liste kapanmış satırları gizler
- **THEN** ekranda gösterilen eldeki miktar değişmez

### Requirement: Hareket detayı dondurulmuş bilgileri gösterir

Hareket defterindeki her satırın detayı açılabilir ZORUNLUDUR (SHALL). Detay, o
hareketin dondurulmuş bilgilerini gösterir ve bu bilgiler değiştirilemez.

#### Scenario: Detay açılır

- **WHEN** kullanıcı bir hareket satırının detayını açar
- **THEN** o hareketin kalem adı, stok kodu, barkod, birim ve miktarı görünür
- **AND** tedarikçi ismi, tedarikçi markası, tedarikçi barkodu, birim maliyeti,
  satın alma linki, KDV oranı ve açıklaması görünür

#### Scenario: İki hareketin detayı farklıdır

- **WHEN** kullanıcı aynı kalemin iki ayrı girişinin detaylarını açar
- **THEN** iki detay kendi tedarikçisini ve maliyetini gösterir

#### Scenario: Detay değiştirilemez

- **WHEN** kullanıcı detay penceresindeki bir değeri değiştirmeyi dener
- **THEN** alan düzenlenemez
- **AND** düzeltmenin `Düzelt` ile yapılacağı ekranda yazar

### Requirement: Hareket detayında güncel bilgiler dondurulmuşlardan ayrı durur

Detay penceresinde kalemin güncel hâlinden okunan bilgiler ayrı bir bölümde
gösterilir ZORUNLUDUR (SHALL). Kullanıcı hangi bilginin o günden donduğunu,
hangisinin bugünün değeri olduğunu okuyabilmek zorundadır.

#### Scenario: Güncel bilgiler ayrı bölümde

- **WHEN** detay penceresi açıktır
- **THEN** kritik stok, kalem özellikleri, kalem reçetesi ve ana kalem cinsinden
  toplam miktar ayrı bir bölümde görünür
- **AND** bölümün güncel değerleri gösterdiği yazılıdır

#### Scenario: Kalem sonradan değişir

- **WHEN** kalemin reçetesi hareket yazıldıktan sonra değiştirilir
- **THEN** detayın güncel bölümü yeni reçeteyi gösterir
- **AND** dondurulmuş bölüm değişmez

### Requirement: Açılış hareketi geri alınamaz ve düzeltilemez

Açılış hareketi hareket defterinden geri alınamaz ve düzeltilemez
ZORUNLUDUR (SHALL). Açılış bir olay değil, defterin başlangıç noktasıdır;
geri alınırsa kalemin nereden başladığı kaybolur ve bakiye dayanaksız kalır.

Açılışın miktarı kalem ekranındaki eldeki miktar kutusundan düzeltilir.

#### Scenario: Açılış satırında geri alma düğmesi yok

- **WHEN** kullanıcı hareket defterinde açılış satırına bakar
- **THEN** satırda geri alma ve düzeltme düğmeleri yoktur
- **AND** satır açılışın geri alınamayacağını ve miktarının nereden
  düzeltileceğini söyler

#### Scenario: Açılış geri alınmak istenir

- **WHEN** açılış hareketi için geri alma isteği gönderilir
- **THEN** istek reddedilir
- **AND** miktarın kalem ekranından düzeltileceği belirtilir

#### Scenario: Açılış düzeltilmek istenir

- **WHEN** açılış hareketi için düzeltme isteği gönderilir
- **THEN** istek reddedilir

### Requirement: Eldeki miktar sayım farkıyla düzeltilir

Kalem ekranındaki eldeki miktar kutusu düzeltilebilir ZORUNLUDUR (SHALL).
Kalemin açılış dışında hareketi varsa girilen sayı açılış satırının üstüne
YAZILMAZ; girilen sayı ile defterdeki bakiye arasındaki fark bir sayım farkı
hareketi olarak yazılır ZORUNLUDUR (SHALL).

Geçmiş satırların hiçbiri değişmez. Değer değişmemişse hiçbir hareket
yazılmaz.

#### Scenario: Eldeki miktar artırılır

- **WHEN** defterdeki bakiye 365 iken kullanıcı kutuya 400 yazıp kaydeder
- **THEN** 35 miktarında bir sayım farkı hareketi yazılır
- **AND** açılış satırı değişmeden kalır
- **AND** eldeki miktar 400 olur

#### Scenario: Eldeki miktar azaltılır

- **WHEN** defterdeki bakiye 365 iken kullanıcı kutuya 300 yazıp kaydeder
- **THEN** eksi 65 miktarında bir sayım farkı hareketi yazılır
- **AND** eldeki miktar 300 olur

#### Scenario: Değer değişmeden kaydedilir

- **WHEN** kullanıcı eldeki miktara dokunmadan başka bir alanı düzeltip
  kaydeder
- **THEN** hiçbir hareket yazılmaz

#### Scenario: Tek hareketi açılış olan kalem

- **WHEN** kalemin açılış dışında hiç hareketi yoktur ve kullanıcı miktarı
  değiştirir
- **THEN** açılış hareketinin kendisi düzeltilir
- **AND** sayım farkı yazılmaz

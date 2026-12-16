# Spec Delta

## ADDED Requirements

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

## MODIFIED Requirements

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

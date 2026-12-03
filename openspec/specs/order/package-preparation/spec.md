# order/package-preparation Specification

## Purpose

Paketin gönderime hazır hâle getirilmesi ve bu işlemin pazaryerine göre
değişen davranışı. Hazırlık bizim kaydımızdır; bazı pazaryerleri bunu kendi
tarafında da bilmek ister, bazıları istemez.

## Requirements

### Requirement: Paket gönderime hazır hâle getirilir
Yetkili kullanıcı, Yeni durumundaki bir paketi gönderime hazır hâle
getirebilir ZORUNLUDUR (SHALL). Bu bizim kaydımızdır: deponun o paketi
hazırladığını söyler.

#### Scenario: Paket hazırlanır
- **WHEN** yetkili kullanıcı Yeni durumundaki bir pakette hazırlama işlemini
  onaylar
- **THEN** sistem paketi gönderime hazır durumuna taşır
- **AND** paket gönderime hazır sekmesinde görünür

#### Scenario: Pazaryerinin kendiliğinden hazırladığı paket
- **WHEN** pazaryeri paketi zaten hazırlanmış olarak bildirmiştir
- **AND** kullanıcı hazırlama işlemini onaylar
- **THEN** sistem paketi gönderime hazır durumuna taşır
- **AND** kullanıcıdan ek bir işlem istemez

#### Scenario: Hazırlanmış paket yeniden hazırlanamaz
- **WHEN** paket zaten gönderime hazır durumdadır
- **THEN** sistem hazırlama işlemini sunmaz

### Requirement: Pazaryeri gerektiriyorsa hazırlık pazaryerine bildirilir
Bazı pazaryerleri, paketin gönderilebilmesi için hazırlığın kendilerine de
bildirilmesini ister. Sistem bu bildirimi yalnız gerektiren pazaryerlerinde
yapar ZORUNLUDUR (SHALL).

#### Scenario: Bildirim gerektirmeyen pazaryeri
- **WHEN** kullanıcı bildirim gerektirmeyen bir pazaryerinin paketini hazırlar
- **THEN** sistem pazaryerine hiçbir şey göndermez
- **AND** yalnız kendi kaydını günceller

#### Scenario: Bildirim gerektiren pazaryeri
- **WHEN** kullanıcı bildirim gerektiren bir pazaryerinin paketini hazırlar
- **THEN** sistem hazırlığı pazaryerine bildirir
- **AND** bildirim başarılı olursa paketi gönderime hazır durumuna taşır

#### Scenario: Bildirim başarısız olur
- **WHEN** pazaryerine yapılan bildirim başarısız olur
- **THEN** sistem paketi gönderime hazır durumuna taşımaz
- **AND** kullanıcıya nedenini anlaşılır biçimde söyler

#### Scenario: Kargo kodu bildirimden sonra oluşur
- **WHEN** pazaryeri kargo kodunu ancak hazırlık bildirildikten sonra veriyorsa
- **THEN** sistem bildirim sonrası kargo kodunu alır ve pakete işler

### Requirement: Pazaryerine bildirim öncesi kullanıcıdan onay alınır
Pazaryerine bildirim yapılacak her durumda sistem önce kullanıcıdan onay ister
ZORUNLUDUR (SHALL). Onay metni ne olacağını ve geri dönülemez bir sonucu varsa
onu açıkça söyler.

#### Scenario: Onay istenir
- **WHEN** kullanıcı bildirim gerektiren bir pazaryerinde hazırlama işlemini
  seçer
- **THEN** sistem işlemin pazaryerindeki durumu da değiştireceğini söyleyip
  onay ister

#### Scenario: Kullanıcı vazgeçer
- **WHEN** kullanıcı onay istemini reddeder
- **THEN** sistem pazaryerine hiçbir şey göndermez
- **AND** paketin durumu değişmez

#### Scenario: Sonucu ağır olan pazaryeri
- **WHEN** pazaryeri, hazırlanıp kargoya verilmeyen siparişi kendiliğinden
  iade sürecine sokuyorsa
- **THEN** onay metni bu sonucu açıkça belirtir

### Requirement: Pazaryerinde geri alınan hazırlık bizde de geri alınır
Hazırlığı pazaryerine bildirdiğimiz bir pakette, pazaryeri hazırlığı geri
alırsa sistem kendi kaydını da geri alır ZORUNLUDUR (SHALL). Hazırlığı
bildirmediğimiz pazaryerlerinde kendi kaydımız pazaryerinden bağımsızdır.

#### Scenario: Bildirim yapılan pazaryerinde paket dışarıdan bozulur
- **WHEN** satıcı pazaryerinin kendi panelinden paketi bozar
- **AND** o pazaryeri hazırlığın bildirilmesini gerektiren bir pazaryeridir
- **THEN** sistem paketi Yeni durumuna geri alır

#### Scenario: Bildirim yapılmayan pazaryerinde durum bağımsızdır
- **WHEN** hazırlığın bildirilmediği bir pazaryerinde siparişin durumu değişir
- **THEN** sistem kendi hazırlık kaydını korur
- **AND** paket gönderime hazır durumunda kalır

#### Scenario: Pazaryeri durumu her hâlükârda görünür
- **WHEN** bizim durumumuz ile pazaryerinin durumu birbirinden ayrışır
- **THEN** sistem pazaryerinin güncel durumunu satırda göstermeye devam eder

### Requirement: Paket bozulabilir
Yetkili kullanıcı, gönderime hazır bir paketi bozup Yeni durumuna geri
alabilir ZORUNLUDUR (SHALL). Bu işlem yalnız destekleyen pazaryerlerinde
sunulur.

#### Scenario: Paket bozulur
- **WHEN** yetkili kullanıcı gönderime hazır bir pakette bozma işlemini
  onaylar
- **THEN** sistem paketi Yeni durumuna geri alır

#### Scenario: Kargo kodunun kaybolacağı önceden söylenir
- **WHEN** bozma işlemi kargo kodunun geçersizleşmesine yol açacaksa
- **THEN** sistem bunu onay isteminde açıkça söyler

#### Scenario: Bozma pazaryerine de bildirilir
- **WHEN** pazaryeri bozma işleminin kendisine bildirilmesini gerektiriyorsa
- **THEN** sistem bildirimi yapar
- **AND** başarılı olursa kendi kaydını geri alır

### Requirement: Desteklenmeyen işlem kullanıcıya sunulmaz
Sistem, bir pazaryerinin desteklemediği işlemi kullanıcıya hiç göstermez
ZORUNLUDUR (SHALL). Kullanıcı var olmayan bir seçeneği deneyip hata almaz.

#### Scenario: Bozma desteklemeyen pazaryeri
- **WHEN** pazaryeri paket bozmayı desteklemiyorsa
- **THEN** sistem o paketin işlemler menüsünde bozma seçeneğini göstermez

#### Scenario: Yeni pazaryeri eklendiğinde
- **WHEN** desteklenen pazaryerlerine yenisi eklenir
- **THEN** o pazaryerinin desteklediği işlemler kullanıcı arayüzünde
  kendiliğinden doğru görünür

### Requirement: Pazaryeri davranış farkları beyan edilir ve gösterilir
Her pazaryeri, sipariş işlemlerinde kendi davranışını beyan eder ZORUNLUDUR
(SHALL). Sistem bu beyanı hem arayüzü sürmek için kullanır hem de kullanıcıya
bir tablo olarak gösterir.

#### Scenario: Davranış tablosu görüntülenir
- **WHEN** kullanıcı pazaryeri davranış tablosunu açar
- **THEN** sistem her pazaryeri için hazırlama, bozma, kargo kodunun ne zaman
  oluştuğu ve paket bölme davranışını gösterir

#### Scenario: Beyan arayüzü sürer
- **WHEN** bir pazaryerinin beyanı bir işlemi desteklemediğini söylüyorsa
- **THEN** arayüz o işlemi o pazaryeri için göstermez

#### Scenario: Beyan edilmemiş pazaryeri
- **WHEN** bir pazaryerinin davranışı henüz beyan edilmemiştir
- **THEN** sistem tabloda bunu belirsiz olarak gösterir
- **AND** o pazaryerinde durum değiştiren işlem sunmaz

### Requirement: Kargo etiketi yalnız gönderime hazır pakete basılabilir
Sistem, kargo etiketini yalnız bizim kaydımızda gönderime hazır olan paketler
için basar ZORUNLUDUR (SHALL). Pazaryeri kargo kodunu daha erken vermiş olsa
bile bu kural değişmez.

#### Scenario: Hazır olmayan paket
- **WHEN** paket Yeni durumundadır
- **THEN** sistem kargo etiketi basma işlemini sunmaz

#### Scenario: Kargo kodu erken gelen pazaryeri
- **WHEN** pazaryeri kargo kodunu sipariş daha yeniyken vermiştir
- **THEN** sistem yine de hazırlık onaylanmadan etiket basmaz

#### Scenario: Hazır paket
- **WHEN** paket gönderime hazır durumdadır
- **THEN** sistem kargo etiketini basabilir

### Requirement: Birden fazla paket birlikte hazırlanabilir
Yetkili kullanıcı, listeden birden fazla paket seçip hepsini tek işlemde
hazırlayabilir ZORUNLUDUR (SHALL).

#### Scenario: Toplu hazırlama
- **WHEN** kullanıcı birden fazla paket seçip toplu hazırlama işlemini onaylar
- **THEN** sistem her paketi kendi pazaryerinin kuralına göre hazırlar

#### Scenario: Karışık seçimde tek onay
- **WHEN** seçimde hem bildirim gerektiren hem gerektirmeyen pazaryerlerinin
  paketleri vardır
- **THEN** sistem bildirim gerektirenleri kullanıcıya tek bir onay isteminde
  bildirir

#### Scenario: Bir paket başarısız olur
- **WHEN** toplu işlemdeki paketlerden biri hazırlanamaz
- **THEN** sistem diğerlerini hazırlamaya devam eder
- **AND** kullanıcıya hangilerinin başarısız olduğunu söyler

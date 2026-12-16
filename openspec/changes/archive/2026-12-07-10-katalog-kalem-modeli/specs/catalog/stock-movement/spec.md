# Spec Delta

## Purpose

Eldeki miktarı değiştiren her olayın kaydı. Miktar hiçbir yerde elle yazılmaz;
giriş, çıkış, fire ve sayım farkı birer hareket olarak yazılır ve eldeki miktar
bu hareketlerin toplamıdır.

## ADDED Requirements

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

Tedarikçi kalem kaydında sabit bir alan olarak tutulmaz ZORUNLUDUR (SHALL). Aynı
kalem birden çok tedarikçiden girebilir; tedarikçi girişin yapıldığı hareketin
alanıdır.

#### Scenario: Aynı kalem iki tedarikçiden girer

- **WHEN** aynı kalem için iki ayrı tedarikçiden iki Mal Girişi fişi yazılır
- **THEN** iki hareket de kaydedilir
- **AND** eldeki miktar ikisinin toplamıdır

#### Scenario: Kalemin tedarikçi geçmişi görüntülenir

- **WHEN** kullanıcı bir kalemin ekranını açar
- **THEN** o kalemin hangi tedarikçilerden hangi tarihlerde hangi fiyattan
  girdiği listelenir
- **AND** bu liste hareketlerden okunur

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

#### Scenario: Hareket düzenlenmek istenir

- **WHEN** kullanıcı kaydedilmiş bir hareketin miktarını değiştirmeyi dener
- **THEN** alan düzenlenemez
- **AND** ters hareket seçeneği sunulur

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

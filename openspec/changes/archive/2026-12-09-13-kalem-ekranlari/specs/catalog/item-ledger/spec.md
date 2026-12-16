# Spec Delta

## ADDED Requirements

### Requirement: Kalem silme

Sistem, satıcının bir kalemini kalıcı olarak silebilmelidir. Silme isteği
satıcı kimliğiyle birlikte gelir; başka satıcının kalemi için "bulunamadı"
döner ve kaydın var olup olmadığı sızmaz.

Silme KOŞULLUDUR. İki engel vardır ve ikisi de ayrı hata kodu döndürür:

- Kalemin **hareketi** varsa silinmez. Eldeki miktar hareketlerin toplamı;
  kalem silinirse hareketler sahipsiz kalır ve geçmiş anlamını yitirir.
- Kalem **başka bir kalemin içeriğinde** geçiyorsa silinmez. O satırlar
  üst kalemin ne tükettiğini anlatıyor; bileşen silinirse reçete eksilir.

Engel yoksa kalem, kendi özellikleri ve kendi içerik satırlarıyla birlikte
TEK işlemde silinir.

#### Scenario: Hiç kullanılmamış kalem siliniyor

- **GIVEN** satıcının bir kalemi var
- **AND** kalemin hiç hareketi yok
- **AND** kalem başka hiçbir kalemin içeriğinde geçmiyor
- **WHEN** kalem silme isteği gönderilir
- **THEN** kalem silinir
- **AND** kalemin özellikleri ve kendi içerik satırları da silinir
- **AND** kalem listede görünmez

#### Scenario: Hareketi olan kalem silinmiyor

- **GIVEN** kalemin en az bir stok hareketi var
- **WHEN** kalem silme isteği gönderilir
- **THEN** istek `catalog.item_has_movements` kodu ile reddedilir
- **AND** kalem, hareketleri ve özellikleri yerinde kalır

#### Scenario: Başka kalemin içeriğinde geçen kalem silinmiyor

- **GIVEN** kalem, başka bir kalemin içerik satırında bileşen olarak geçiyor
- **WHEN** kalem silme isteği gönderilir
- **THEN** istek `catalog.item_in_use_as_component` kodu ile reddedilir
- **AND** mesaj kalemi kullanan kalemin ADINI içerir

#### Scenario: Satıcı kimliği olmadan silinmiyor

- **GIVEN** silme isteği satıcı kimliği taşımıyor
- **WHEN** istek gönderilir
- **THEN** istek `catalog.owner_required` kodu ile reddedilir

#### Scenario: Başka satıcının kalemi silinmiyor

- **GIVEN** istekteki kalem başka bir satıcıya ait
- **WHEN** istek gönderilir
- **THEN** `catalog.item_not_found` döner
- **AND** kalem silinmez


### Requirement: Ana kalem adı listesi

Sistem, satıcının ANA KALEM adlarını listeleyebilmelidir.

**Ana kalem, hiçbir kalemin bileşeni olmayan kalemdir.** Ayrım reçetenin
varlığıyla yapılmaz: içeriği henüz boş olan yeni bir ana kalemin de reçetesi
yoktur ve bu tanım onu da kapsar.

Liste satıcı kimliğiyle daraltılır; başka satıcının ana kalemi görünmez.

Dönen adlar tekildir. Ad tekil bir alan değildir — yalnız stok kodu tekildir —
bu yüzden aynı ad birden çok kalemde geçebilir ve listede bir kez görünür.

Sıralama en yakın eşleşmeden uzağa doğrudur: önce aranan metinle başlayanlar,
sonra metni içinde geçirenler. Eşitlikte kısa ad önce gelir.

Yanıt, süzgece uyan toplam tekil ad sayısını da taşır. Bu sayı döndürülen ad
sayısından farklı olabilir ve ekran "tümünü gör" seçeneğini buna bakarak
gösterir.

#### Scenario: İçeriği boş ana kalem listede görünüyor

- **GIVEN** satıcının içerik satırı olmayan bir kalemi var
- **AND** bu kalem başka hiçbir kalemin içeriğinde geçmiyor
- **WHEN** ana kalem adları istenir
- **THEN** o kalemin adı listede yer alır

#### Scenario: Bileşen olan kalem listede görünmüyor

- **GIVEN** bir kalem başka bir kalemin içerik satırında bileşen olarak geçiyor
- **WHEN** ana kalem adları istenir
- **THEN** o kalemin adı listede yer almaz

#### Scenario: Arama metni listeyi daraltıyor ve en yakın eşleşme başta

- **GIVEN** satıcının "A4 Kağıt" ve "A4 Fotokopi" adlı ana kalemleri var
- **WHEN** "A4" metniyle ana kalem adları istenir
- **THEN** her iki ad da listede yer alır
- **AND** aranan metinle başlayan adlardan kısa olan ilk sırada döner

#### Scenario: Aynı ad listede bir kez dönüyor

- **GIVEN** satıcının aynı adda iki ana kalemi var
- **WHEN** ana kalem adları istenir
- **THEN** o ad listede bir kez yer alır

#### Scenario: Sınır verilmezse öntanımlı uygulanıyor

- **GIVEN** satıcının öntanımlı sınırdan çok ana kalemi var
- **WHEN** sınır verilmeden ana kalem adları istenir
- **THEN** öntanımlı sayıda ad döner
- **AND** toplam tekil ad sayısı gerçek sayıyı gösterir

#### Scenario: Tavanın üstünde sınır tavana iniyor

- **WHEN** tavandan büyük bir sınırla ana kalem adları istenir
- **THEN** istek reddedilmez
- **AND** en çok tavan kadar ad döner

#### Scenario: Satıcı kimliği olmadan listelenemiyor

- **GIVEN** istek satıcı kimliği taşımıyor
- **WHEN** ana kalem adları istenir
- **THEN** istek `catalog.owner_required` kodu ile reddedilir


### Requirement: Kalem yazma yanıtları ekranın gösterdiği alanları taşır

Kalem oluşturma ve kalem güncelleme yanıtları, ekranın satırda gösterdiği
alanların tamamını taşımalıdır: birim adı, eldeki miktar, kritik stok eşiği
ve eşiğin altında olup olmadığı.

Eksik alan dönmek, ekranın dolu değerin üstüne boş yazmasına yol açar.

#### Scenario: Oluşturma yanıtı birim adını taşıyor

- **GIVEN** bir kalem birim verilmeden açılıyor
- **WHEN** kalem oluşturulur
- **THEN** yanıt, sunucunun seçtiği birimin ADINI taşır
- **AND** yanıttaki eldeki miktar açılış miktarına eşittir

#### Scenario: Güncelleme yanıtı birim adını ve eldeki miktarı taşıyor

- **GIVEN** var olan bir kalem güncelleniyor
- **WHEN** güncelleme yapılır
- **THEN** yanıt birim adını ve kalemin güncel eldeki miktarını taşır

### Requirement: Açılış miktarı ve birim maliyeti düzeltilebilir

Kalem güncelleme isteği açılış miktarı ve açılış birim maliyeti kabul
etmelidir.

Kalemin tek hareketi açılış hareketiyse, o hareketin miktarı ve birim
fiyatı düzeltilir. Kalemin başka hareketi varsa istek reddedilir: eldeki
miktar hareketlerin toplamıdır ve geçmişin üstüne yazılmaz (ADR-0041).

#### Scenario: Yalnız açılışı olan kalemin miktarı düzeltiliyor

- **GIVEN** kalemin tek hareketi açılış hareketi
- **WHEN** güncelleme isteği yeni bir açılış miktarı taşır
- **THEN** açılış hareketinin miktarı yeni değere döner
- **AND** kalemin eldeki miktarı yeni değere eşit olur

#### Scenario: Açılış birim maliyeti düzeltiliyor

- **GIVEN** kalemin tek hareketi açılış hareketi
- **WHEN** güncelleme isteği yeni bir açılış birim maliyeti taşır
- **THEN** açılış hareketinin birim fiyatı yeni değere döner

#### Scenario: Başka hareketi olan kalemin açılışı değiştirilmiyor

- **GIVEN** kalemin açılış dışında en az bir hareketi daha var
- **WHEN** güncelleme isteği yeni bir açılış miktarı taşır
- **THEN** istek `catalog.opening_locked` kodu ile reddedilir
- **AND** hiçbir hareket değişmez

#### Scenario: Açılışı olmayan kaleme açılış yazılıyor

- **GIVEN** kalemin hiç hareketi yok
- **WHEN** güncelleme isteği bir açılış miktarı taşır
- **THEN** kaleme açılış fişi ve hareketi yazılır
- **AND** kalemin eldeki miktarı o değere eşit olur

### Requirement: Kalem listesi ana kalem adını taşır

Kalem listesinin her satırı, o kalemi içeriğinde kullanan kalemin adını
taşımalıdır.

Kalem hiçbir kalemin içeriğinde geçmiyorsa alan boştur: o kalem zaten ana
kalemdir.

#### Scenario: Asıl kalem ana kaleminin adını taşıyor

- **GIVEN** "Lügaz A4" kalemi "A4 Kağıt" kaleminin içeriğinde geçiyor
- **WHEN** kalem listesi istenir
- **THEN** "Lügaz A4" satırı ana kalem adı olarak "A4 Kağıt" taşır

#### Scenario: Ana kalemin ana kalemi yok

- **GIVEN** bir kalem hiçbir kalemin içeriğinde geçmiyor
- **WHEN** kalem listesi istenir
- **THEN** o satırın ana kalem adı boştur

## MODIFIED Requirements

### Requirement: Kalem tek birimde tutulur

Bir kalemin eldeki miktarı tek bir birimde tutulur ZORUNLUDUR (SHALL).
İkinci bir stok birimi tanımlanamaz. Birim boş bırakılamaz.

HAREKET KİLİDİ KALKTI. Önceki kural "hareketi olan bir kalemin birimi
değiştirilemez" diyordu; eldeki miktar o birimde ölçülmüş ve birim
değişince geçmiş anlamını yitiriyor. Kural doğru ama HAREKET GEÇMİŞİ
HENÜZ TASARLANMADI ve kilit, kalemin düzeltilmesini de engelliyordu:
kullanıcı yeni açtığı kalemi güncelleyemiyordu.

Hareket geçmişi kurulduğunda kural geri gelecek. O zaman tek doğru
davranış da belli olacak: birim değişince geçmiş miktarların çevrilmesi
mi, yoksa değişimin yasaklanması mı.

#### Scenario: Kalemin birimi değiştirilir

- **WHEN** kullanıcı bir kalemin birimini değiştirir
- **THEN** değişiklik kaydedilir

#### Scenario: Hareketi olan kalemin birimi de değiştirilir

- **WHEN** kullanıcı hareketi olan bir kalemin birimini değiştirir
- **THEN** değişiklik kaydedilir
- **AND** eldeki miktar olduğu gibi kalır

#### Scenario: Birim boş bırakılamaz

- **WHEN** kullanıcı birimi boş bırakarak kaydetmeyi dener
- **THEN** istek reddedilir
- **AND** sebebi ekranda yazılır

## RENAMED Requirements

- FROM: `### Requirement: Kalem tek birimde tutulur ve birim sonradan değişmez`
- TO: `### Requirement: Kalem tek birimde tutulur`

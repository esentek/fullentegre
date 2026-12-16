# Spec Delta

## Purpose

Dükkana giren her şeyin tek bir kayıt tipiyle tutulması. Satılan mal, üretime
giren malzeme, kargo poşeti ve makine bıçağı aynı tipte kayıttır; aralarındaki
ayrım kaydın tipinden değil, türünden ve reçetesinden doğar.

## ADDED Requirements

### Requirement: Kalem dört zorunlu alanla açılır

Bir kalem kaydı ad, stok kodu, birim ve tür verilmeden açılamaz ZORUNLUDUR
(SHALL). Diğer alanların hiçbiri zorunlu değildir; kalem açıldıktan sonra
tamamlanabilir.

#### Scenario: Dört alan verilir

- **WHEN** kullanıcı ad, stok kodu, birim ve tür girip kaydeder
- **THEN** kalem kaydı oluşur
- **AND** kalem listesinde görünür

#### Scenario: Zorunlu alan boş bırakılır

- **WHEN** kullanıcı birim seçmeden kaydetmeyi dener
- **THEN** kayıt oluşmaz
- **AND** eksik alan ekranda işaretlenir

#### Scenario: Zorunlu olmayan alanlar boş bırakılır

- **WHEN** kullanıcı yalnız dört zorunlu alanı doldurup kaydeder
- **THEN** kalem kaydı oluşur
- **AND** barkod, marka, raf, açıklama, KDV oranı ve kritik stok boş kalır

### Requirement: Stok kodu satıcı içinde tekildir

İki kalem aynı stok kodunu taşıyamaz ZORUNLUDUR (SHALL). Tekillik satıcı
içindedir; iki ayrı satıcının aynı stok kodunu kullanması engellenmez.

#### Scenario: Kullanılan stok kodu yeniden girilir

- **WHEN** kullanıcı başka bir kalemde duran bir stok kodunu girip kaydeder
- **THEN** kayıt oluşmaz
- **AND** o kodun hangi kalemde kullanıldığı ekranda gösterilir

#### Scenario: Başka satıcının stok kodu girilir

- **WHEN** kullanıcı yalnız başka bir satıcıda duran bir stok kodunu girer
- **THEN** kayıt oluşur

### Requirement: Kalem tek birimde tutulur ve birim sonradan değişmez

Bir kalemin eldeki miktarı tek bir birimde tutulur ZORUNLUDUR (SHALL). İkinci
bir stok birimi tanımlanamaz. Hareketi olan bir kalemin birimi değiştirilemez;
eldeki miktar o birimde ölçülmüştür ve birim değişirse geçmiş anlamını yitirir.

#### Scenario: Hareketi olmayan kalemin birimi değiştirilir

- **WHEN** kullanıcı hiç hareketi olmayan bir kalemin birimini değiştirir
- **THEN** değişiklik kaydedilir

#### Scenario: Hareketi olan kalemin birimi değiştirilmek istenir

- **WHEN** kullanıcı hareketi olan bir kalemin birimini değiştirmeyi dener
- **THEN** değişiklik kaydedilmez
- **AND** sebebi ekranda yazılır

### Requirement: Özel birim tanımlanabilir

Tüketilen birim satın alınan birimden farklı olduğunda kullanıcı kendi birimini
tanımlayabilir ZORUNLUDUR (SHALL). Hazır birim listesi kapalı değildir.

#### Scenario: Yeni birim yerinde eklenir

- **WHEN** kullanıcı birim listesinde aradığı birimi bulamayıp yeni birim ekler
- **THEN** birim kaydedilir
- **AND** açık olan kalem formunda seçili hâle gelir
- **AND** sonraki kalemlerde listede görünür

#### Scenario: Özel birimle stok tutulur

- **WHEN** birimi özel bir birim olan bir kaleme giriş yapılır
- **THEN** eldeki miktar o birimde görünür

### Requirement: Kalemin türü maliyetin nereye bineceğini söyler

Her kalem üç türden birini taşır ZORUNLUDUR (SHALL): üretim bileşeni, sarf
bileşeni, işletme bileşeni. Tür kalemin ne olduğunu değil, tüketildiğinde
maliyetin nereye bindiğini söyler. Ayırt edici soru kullanıcıya ekranda
sorulur: ürünün içine giriyor mu.

#### Scenario: Üç tür seçilebilir

- **WHEN** kullanıcı kalem formunu açar
- **THEN** üç tür seçeneği ve her birinin açıklaması görünür

#### Scenario: Tür sonradan değiştirilir

- **WHEN** kullanıcı bir kalemin türünü değiştirir
- **THEN** değişiklik kaydedilir
- **AND** geçmiş hareketler ve üretim kayıtları değişmez

### Requirement: Özellik serbest anahtar ve değer çiftidir

Kullanıcı bir kaleme istediği sayıda anahtar–değer çifti ekleyebilir ZORUNLUDUR
(SHALL). Anahtar listesi kapalı değildir; sektöre göre değişen bilgi buraya
yazılır. Özellik hiçbir şey tüketmez ve eldeki miktarı etkilemez.

#### Scenario: Özellik eklenir

- **WHEN** kullanıcı anahtarı ve değeri yazıp kaydeder
- **THEN** özellik kalemde görünür

#### Scenario: Önerilen anahtarlar gösterilir

- **WHEN** kullanıcı özellik ekleme alanına girer
- **THEN** sık kullanılan anahtarlar öneri olarak listelenir
- **AND** kullanıcı listede olmayan bir anahtar da yazabilir

#### Scenario: Aynı anahtar iki kere girilir

- **WHEN** kullanıcı bir kalemde zaten duran bir anahtarı yeniden ekler
- **THEN** ikinci kayıt oluşmaz
- **AND** var olan değerin güncellenebileceği ekranda belirtilir

### Requirement: Eldeki miktar hareketlerin toplamından okunur

Eldeki miktar hiçbir yerde elle yazılan bir alan olarak tutulmaz ZORUNLUDUR
(SHALL). Her zaman o kalemin hareketlerinin toplamıdır.

#### Scenario: Kalem listesinde miktar görünür

- **WHEN** kullanıcı kalem listesini açar
- **THEN** her satırda eldeki miktar ve kalemin birimi görünür

#### Scenario: Miktar doğrudan değiştirilmek istenir

- **WHEN** kullanıcı kalem formunda eldeki miktarı düzenlemeyi dener
- **THEN** alan düzenlenemez
- **AND** miktarın hareket girişinden değiştiği ekranda yazılır

#### Scenario: Hareket eklenince miktar değişir

- **WHEN** bir kaleme giriş hareketi yazılır
- **THEN** eldeki miktar hareket kadar artmış görünür

### Requirement: Eksi bakiyeli kalem işaretlenir

Eldeki miktarı sıfırın altına düşen kalem listede işaretli görünür ZORUNLUDUR
(SHALL) ve bu kalemler ayrıca süzülebilir. Eksi bakiye bir hata değil, girilmemiş
bir giriş hareketinin işaretidir.

#### Scenario: Kalem eksiye düşer

- **WHEN** bir kalemin eldeki miktarı sıfırın altına iner
- **THEN** kalem listedeki satırı işaretli görünür

#### Scenario: Eksideki kalemler süzülür

- **WHEN** kullanıcı "eksideki kalemler" süzgecini seçer
- **THEN** yalnız eldeki miktarı sıfırın altında olan kalemler listelenir

#### Scenario: Eksi bakiye kapanır

- **WHEN** eksideki bir kaleme yeterli giriş hareketi yazılır
- **THEN** işaret kalkar

### Requirement: Kalem listesi süzülür ve sayfalanır

Kalem listesi sayfa sayfa getirilir ZORUNLUDUR (SHALL); tüm kalemler tek
istekte çekilmez. Kullanıcı sayfa başına kaç satır göreceğini seçer ve yanıt
toplam kayıt sayısını bildirir.

#### Scenario: Sayfa başına satır sayısı seçilir

- **WHEN** kullanıcı sayfa başına 20, 50 ya da 100 satır seçer
- **THEN** liste o kadar satır gösterir
- **AND** toplam kalem sayısı ve sayfa sayısı görünür

#### Scenario: Ada, koda ve türe göre süzülür

- **WHEN** kullanıcı kalem adı, stok kodu, barkod ya da tür süzgeci girer
- **THEN** yalnız eşleşen kalemler listelenir
- **AND** sayaç süzülmüş sonucun toplamını gösterir

### Requirement: Kalem kaydı yalnız sahibi satıcıya görünür

Hiçbir kalem sorgusu yalnız kalem kimliğiyle çalışmaz ZORUNLUDUR (SHALL). Her
okuma ve her yazma satıcı kimliğiyle birlikte çalışır.

#### Scenario: Başka satıcının kalemi istenir

- **WHEN** kullanıcı başka bir satıcıya ait bir kalemin kimliğiyle istek yapar
- **THEN** kayıt dönmez
- **AND** kalemin var olup olmadığı bilgisi sızmaz

#### Scenario: Liste satıcıya göre gelir

- **WHEN** kullanıcı kalem listesini açar
- **THEN** yalnız kendi satıcısının kalemleri listelenir

#### Scenario: Ekran satıcı listesini kendi izniyle alır

- **WHEN** yalnız kalem izni olan bir kullanıcı Kalemler ekranını açar
- **THEN** satıcı seçimi dolu gelir
- **AND** liste pazaryeri bağlantısı olmayan satıcıları da içerir

### Requirement: Kalem açma ekranı her yerden çağrılır ve kendi içinde açılabilir

Kalem açma ekranı tek bir ekrandır ZORUNLUDUR (SHALL) ve üç yerden açılır:
menüden, reçete satırından, hareket fişinden. Nereden açılırsa açılsın aynı
alanları gösterir. Ekran kendi içinden yeniden açılabilir; her açılış kendi
başına kaydedilir.

#### Scenario: Reçete satırından açılır

- **WHEN** kullanıcı reçetede olmayan bir bileşen için yeni kalem açar
- **THEN** menüden açılanla aynı ekran görünür
- **AND** kaydedince açılan kalem reçete satırına yerleşir

#### Scenario: Fişten açılır

- **WHEN** kullanıcı hareket fişinde sistemde olmayan bir kalemi girmek ister
- **THEN** aynı ekran görünür
- **AND** kaydedince kalem fiş satırına yerleşir

#### Scenario: İç içe açılır

- **WHEN** kullanıcı bir kalem formunun reçetesinden yeni kalem, onun
  reçetesinden de bir başkasını açar
- **THEN** üstte hangi kalemden hangisine inildiği görünür
- **AND** her kalem kaydedildiği anda üstteki satıra yerleşir

#### Scenario: İç içe açılan ekran iptal edilir

- **WHEN** kullanıcı iç içe açtığı ekranı kaydetmeden kapatır
- **THEN** üstteki formun satırı boş kalır
- **AND** üstteki formda girilmiş bilgiler kaybolmaz

### Requirement: Tedarikçi, marka ve birim listeden seçilir, yoksa yerinde eklenir

Tedarikçi, marka ve birim serbest metin olarak yazılamaz ZORUNLUDUR (SHALL);
kayıtlı listeden seçilir. Aranan kayıt listede yoksa kullanıcı ekran
değiştirmeden yerinde ekleyebilir; yerinde eklemede yalnız ad sorulur.

#### Scenario: Listede olmayan tedarikçi eklenir

- **WHEN** kullanıcı tedarikçi listesinin altındaki ekleme seçeneğini kullanır
- **THEN** yalnız ad soran bir kutu açılır
- **AND** kaydedince tedarikçi açık formda seçili hâle gelir

#### Scenario: Yerinde eklenen kayıt eksik kalır

- **WHEN** yerinde eklenen bir tedarikçinin diğer bilgileri girilmemiştir
- **THEN** kayıt yine de kullanılabilir
- **AND** eksik bilgiler kendi yönetim ekranından tamamlanabilir

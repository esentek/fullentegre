# Spec Delta

## Purpose

Ürünü pazaryerine göndermenin kendisi. Gönderim isteği kuyruğa alınır,
gönderilir, pazaryerinin verdiği takip anahtarı saklanır ve sonuç ayrıca
sorulur. Dört pazaryerinin de ürün açma ucu asenkron: istek kabul edilir,
sonuç dakikalar sonra belli olur.

## ADDED Requirements

### Requirement: Gönderim kullanıcıyı bekletmez

Kullanıcı ürünü pazaryerlerine göndermeyi istediğinde kayıt yazılır ve her
hedef için bir gönderim işi açılır; ekran beklemeden döner ZORUNLUDUR
(SHALL).

Kayıt ile gönderim işi aynı işlemde yazılır ZORUNLUDUR (SHALL): biri olup
öteki olmaz. Kayıt yazılıp iş yazılmazsa ürün hiç gitmez; iş yazılıp kayıt
yazılmazsa olmayan ürün gönderilir.

#### Scenario: Kullanıcı cevabı beklemiyor

- **WHEN** kullanıcı ürünü iki pazaryerine göndermeyi ister
- **THEN** ürün kaydedilir ve iki gönderim işi açılır
- **AND** ekran pazaryerlerinin cevabını beklemeden kapanır
- **AND** gönderim durumu "bekliyor" olarak görünür

#### Scenario: Kayıt başarısızsa iş de açılmıyor

- **WHEN** ürün kaydı veritabanı hatasıyla başarısız olur
- **THEN** hiçbir gönderim işi açılmaz
- **AND** kullanıcıya kaydın yazılamadığı söylenir

### Requirement: İş birimi ürün, kanal ve hedef satıcıdır

Bir gönderim işi tek bir ürünün, tek bir pazaryerinde, tek bir hedef satıcı
için gönderimidir ZORUNLUDUR (SHALL).

O ürünün bütün varyantları aynı iş içinde, tek istekte ve ortak model
koduyla gönderilir ZORUNLUDUR (SHALL). Varyantlar ayrı ayrı gönderilirse
pazaryerinde ilan kartları bölünür ve kullanıcı tek ürün yerine birden çok
ilan görür.

#### Scenario: İki satıcı iki ayrı iş açıyor

- **GIVEN** bir ürün Trendyol'da iki satıcı için gönderilecek
- **WHEN** gönderim başlar
- **THEN** iki ayrı gönderim işi açılır
- **AND** her iş kendi satıcısının kimlik bilgisiyle gider

#### Scenario: Üç varyant tek istekte gidiyor

- **GIVEN** üç varyantlı bir ürün
- **WHEN** bir pazaryerine gönderilir
- **THEN** üç varyant tek istekte, aynı model koduyla gider

### Requirement: Eksik veri gönderimi başlatmaz

Bir hedefin zorunlu alanı eksikse o hedef için gönderim işi açılmaz ve eksik
kullanıcıya kayıt anında söylenir ZORUNLUDUR (SHALL).

Pazaryerine gidip reddedilmek dakikalar sonra gelen bir cevaptır; formda
söylemek anındadır.

#### Scenario: Zorunlu öznitelik eksikken iş açılmıyor

- **GIVEN** bir pazaryerinin zorunlu özniteliği doldurulmamış
- **WHEN** kullanıcı göndermeyi ister
- **THEN** o hedef için iş açılmaz
- **AND** eksik alan adıyla kullanıcıya söylenir
- **AND** eksiği olmayan diğer hedefler için iş açılır

### Requirement: Üç durum ayrı izlenir

Gönderimde üç ayrı durum vardır ve hiçbiri ötekinden türetilmez ZORUNLUDUR
(SHALL):

1. **İşin durumu** — pazaryeri isteği işledi mi.
2. **Kalemin sonucu** — o barkod kabul edildi mi, reddedildiyse sebebi ne.
3. **İlanın durumu** — ürün pazaryerinde hangi statüde.

İşin "tamamlandı" dönmesi kalemlerin başarılı olduğu anlamına gelmez; kalemin
başarılı olması ürünün satışa çıktığı anlamına gelmez ZORUNLUDUR (SHALL).

#### Scenario: İş tamamlandı ama kalemler reddedildi

- **GIVEN** bir gönderim işi pazaryerinden "tamamlandı" cevabı aldı
- **WHEN** kalem sonuçları okunur ve hepsi başarısız
- **THEN** iş "sonuçlandı" olarak işaretlenir
- **AND** her varyant için pazaryerinin ret sebebi saklanır
- **AND** kullanıcıya ürünün gönderilemediği söylenir

#### Scenario: Kalem geçti ama ürün satışta değil

- **GIVEN** kalem sonucu başarılı
- **WHEN** ilanın durumu sorulur ve "onay bekliyor" gelir
- **THEN** ürün satışta sayılmaz
- **AND** ilanın durumu olduğu gibi gösterilir

### Requirement: Takip anahtarı saklanır ve sonuç ayrıca sorulur

Gönderim cevabındaki takip anahtarı işe yazılır ZORUNLUDUR (SHALL). Sonuç bu
anahtarla ayrıca sorulur.

Takip anahtarının ömrü sınırlıdır ve pazaryerine göre değişir ZORUNLUDUR
(SHALL). Anahtar geçersizleştiğinde iş hata sayılmaz; ürünün durumu kendi
kodumuzla sorulmaya devam eder.

Bazı pazaryerleri tek ürün gönderiminde takip anahtarı vermez ve sonucu
doğrudan ilk cevapta döner; bu durum ayrı ele alınır ZORUNLUDUR (SHALL).
Anahtar beklenirse iş sonsuza kadar "sonuç bekleniyor"da kalır.

#### Scenario: Anahtar penceresi dolduğunda iş ölmüyor

- **GIVEN** takip anahtarı alınmış bir gönderim işi
- **WHEN** pazaryerinin sorgulama penceresi dolar
- **THEN** iş hata olarak işaretlenmez
- **AND** ürünün durumu kendi kodumuzla sorulmaya devam eder

#### Scenario: Anahtarsız cevap doğrudan okunuyor

- **GIVEN** bir pazaryeri tek ürün gönderiminde takip anahtarı vermiyor
- **WHEN** gönderim cevabı gelir
- **THEN** sonuç doğrudan o cevaptan okunur
- **AND** iş "sonuç bekleniyor"da bırakılmaz

### Requirement: Ürünün durumu kendi kodumuzla da sorulur

Takip anahtarı döngüsünün yanında, ürünün pazaryerindeki durumunu kendi
kodumuzla (barkod ya da satıcı stok kodu) soran sürekli bir mutabakat
çalışır ZORUNLUDUR (SHALL).

Ürün onayı takip anahtarından öğrenilemez: anahtar yalnız "istek işlendi mi"
sorusunu cevaplar. Onay süreci günler sürebilir ve anahtar o kadar yaşamaz.

#### Scenario: Onay sonucu mutabakattan öğreniliyor

- **GIVEN** gönderimi tamamlanmış ve onay sürecinde olan bir ürün
- **WHEN** mutabakat çalışır
- **THEN** ürünün pazaryerindeki güncel durumu okunur
- **AND** ilan kaydına yazılır
- **AND** durum değiştiyse kullanıcıya görünür

### Requirement: Hata metni olduğu gibi saklanır

Pazaryerinin döndüğü hata ve ret metni ham saklanır ve kullanıcıya olduğu
gibi gösterilir ZORUNLUDUR (SHALL). Bizim kelimelerimize çevrilmez.

Çevrilirse kullanıcı pazaryeri panelinde aynı cümleyi bulamaz. Bazı
pazaryerleri hata kodu vermez, yalnız serbest metin döner; metin tek
kaynaktır.

Aynı kalem için birden çok hata metni dönebilir ZORUNLUDUR (SHALL); hepsi
saklanır, biri seçilmez.

#### Scenario: Ret sebebi ham gösteriliyor

- **WHEN** pazaryeri bir varyantı reddeder ve sebebini yazar
- **THEN** sebep metni olduğu gibi saklanır
- **AND** ilan satırında aynı metinle gösterilir

#### Scenario: Okunamayan sebep gizlenmiyor

- **GIVEN** pazaryeri ret sebebini beklenen alanda vermedi
- **WHEN** sonuç işlenir
- **THEN** ürün yine "reddedildi" olarak işaretlenir
- **AND** sebebin okunamadığı kullanıcıya söylenir

### Requirement: Yeniden deneme geçici hataya göre yapılır

Ağ hatası, zaman aşımı ve geçici sunucu hatası yeniden denenir; artan
aralıkla ZORUNLUDUR (SHALL).

Pazaryerinin kalıcı reddi yeniden denenmez ZORUNLUDUR (SHALL): aynı veriyle
aynı cevap gelir ve her deneme hız sınırından yer yer.

Pazaryerinin hız sınırı ve devre kesicisi kanal bazında uygulanır
ZORUNLUDUR (SHALL); bir satıcının yoğunluğu öteki satıcıyı durdurmaz, ama
kanalın sınırı ortaktır.

#### Scenario: Ağ hatası yeniden deneniyor

- **WHEN** gönderim ağ hatası alır
- **THEN** iş "gönderilemedi" olur ve yeniden denenir
- **AND** denemeler arası süre her seferinde artar

#### Scenario: Kalıcı ret yeniden denenmiyor

- **WHEN** pazaryeri "bu barkod başka üründe kullanılıyor" der
- **THEN** iş yeniden denenmez
- **AND** sebep kullanıcıya gösterilir

### Requirement: Boru hattı kaynağı tanımaz

Gönderim boru hattı, gönderilecek ürünün nereden geldiğini bilmez
ZORUNLUDUR (SHALL). Tekil ürün formundan gelen ürün ile ileride bir
tedarikçi akışından gelen ürün aynı yolu kullanır.

Kaynak kanalı bilmez, kanal kaynağı bilmez ZORUNLUDUR (SHALL). İkisi
birbirini tanırsa her yeni kaynak için gönderim ikinci kez yazılır.

#### Scenario: İkinci kaynak gönderimi yeniden yazmıyor

- **GIVEN** gönderim boru hattı çalışıyor
- **WHEN** ürünleri başka bir kaynaktan alan yeni bir yol eklenir
- **THEN** o yol yalnız ürün kaydı üretir
- **AND** gönderim, sonuç takibi ve ilan bağı olduğu gibi çalışır

# Spec Delta

## MODIFIED Requirements

### Requirement: Kalem dört zorunlu alanla açılır

Bir kalem kaydı ad, stok kodu, birim ve tür olmadan var olamaz ZORUNLUDUR
(SHALL). Ana kalem ekranında bunlardan yalnız ikisi sorulur: ad ve tür. Stok
kodu verilmezse satıcı içinde tekil olacak şekilde otomatik üretilir. Birim
verilmezse satıcının varsayılan birimi kullanılır; asıl kalemin birimi içerik
satırında sorulmaya devam eder.

#### Scenario: Dört alan verilir

- **WHEN** istek ad, stok kodu, birim ve tür taşıyor
- **THEN** kalem kaydı oluşur
- **AND** kalem listesinde görünür

#### Scenario: Stok kodu verilmeden kaydedilir

- **WHEN** kullanıcı ana kalem ekranında yalnız ad ve tür girip kaydeder
- **THEN** kalem kaydı oluşur
- **AND** stok kodu otomatik üretilmiş olarak kalemde durur
- **AND** üretilen kod o satıcıda başka bir kalemde kullanılmıyordur

#### Scenario: Birim verilmeden kaydedilir

- **WHEN** istek birim taşımıyor
- **THEN** kalem satıcının varsayılan birimiyle oluşur
- **AND** düzeltmede o birim korunur

#### Scenario: Zorunlu alan boş bırakılır

- **WHEN** kullanıcı ad yazmadan kaydetmeyi dener
- **THEN** kayıt oluşmaz
- **AND** eksik alan ekranda işaretlenir

#### Scenario: Zorunlu olmayan alanlar boş bırakılır

- **WHEN** kullanıcı yalnız sorulan iki alanı doldurup kaydeder
- **THEN** kalem kaydı oluşur
- **AND** barkod, marka, raf, açıklama, KDV oranı, kritik stok ve kategori boş
  kalır

### Requirement: Özellik serbest anahtar ve değer çiftidir

Kullanıcı bir kaleme istediği sayıda anahtar–değer çifti ekleyebilir ZORUNLUDUR
(SHALL). Anahtar listesi kapalı değildir. Özellik hiçbir şey tüketmez ve eldeki
miktarı etkilemez. Her özellik bir değer türü taşır: `metin` ya da `sayı`
ZORUNLUDUR (SHALL); varsayılan `metin`'dir.

#### Scenario: Özellik eklenir

- **WHEN** kullanıcı anahtarı ve değeri yazıp kaydeder
- **THEN** özellik kalemde görünür
- **AND** tür seçilmemişse `metin` olarak saklanır

#### Scenario: Sayı türünde özellik eklenir

- **WHEN** kullanıcı `A4 Adedi` anahtarını, tür olarak `sayı`yı ve değer olarak
  `100`ü girer
- **THEN** özellik sayı olarak saklanır
- **AND** toplamalarda ve hesaplarda kullanılabilir

#### Scenario: Sayı türüne sayı olmayan değer girilir

- **WHEN** kullanıcı tür olarak `sayı` seçip değer olarak `yüz` yazar
- **THEN** kayıt oluşmaz
- **AND** değerin sayı olması gerektiği ekranda belirtilir

#### Scenario: Metin türündeki özellik hesaba girmez

- **WHEN** bir kalemde `Renk : mavi` metin özelliği vardır
- **THEN** o özellik hiçbir toplamda ve hesapta kullanılmaz

#### Scenario: Önerilen anahtarlar gösterilir

- **WHEN** kullanıcı özellik ekleme alanına girer
- **THEN** sık kullanılan anahtarlar öneri olarak listelenir
- **AND** kullanıcı listede olmayan bir anahtar da yazabilir

#### Scenario: Aynı anahtar iki kere girilir

- **WHEN** kullanıcı bir kalemde zaten duran bir anahtarı yeniden ekler
- **THEN** ikinci kayıt oluşmaz
- **AND** var olan değerin güncellenebileceği ekranda belirtilir

### Requirement: Kalem açma ekranı her yerden çağrılır ve kendi içinde açılabilir

Kalem açma formu tek bir formdur ZORUNLUDUR (SHALL) ve nereden açılırsa açılsın
aynı alanları gösterir. Kabuğu açıldığı kapıya göre değişir: menüden sayfa,
içerik kutusundan kutu içi form, hareket fişinden pencere. İçerik kutusundan
açılan form yeni sayfa açmaz ve üstteki formu ekrandan kaldırmaz ZORUNLUDUR
(SHALL). Her açılış kendi başına kaydedilir.

#### Scenario: Reçete satırından açılır

- **WHEN** kullanıcı içerik kutusundaki yeni kalem düğmesini kullanır
- **THEN** form aynı kutunun içinde açılır
- **AND** sayfa değişmez ve üstteki alanlar ekranda kalır
- **AND** kaydedince form kapanıp satır olur

#### Scenario: Satır yerinde düzeltilir

- **WHEN** kullanıcı bir içerik satırının güncelleme düğmesini kullanır
- **THEN** satır aşağı doğru açılıp aynı formu gösterir
- **AND** form kaydedilince satır güncellenmiş hâliyle kapanır

#### Scenario: Fişten açılır

- **WHEN** kullanıcı hareket fişinde sistemde olmayan bir kalemi girmek ister
- **THEN** aynı form pencere olarak görünür
- **AND** kaydedince kalem fiş satırına yerleşir

#### Scenario: İç içe açılır

- **WHEN** kullanıcı içerik kutusunda açtığı formun kendi içerik kutusundan bir
  kalem daha açar
- **THEN** o form da bulunduğu kutunun içinde açılır
- **AND** her kalem kaydedildiği anda üstteki satıra yerleşir

#### Scenario: İç içe açılan ekran iptal edilir

- **WHEN** kullanıcı iç içe açtığı formu kaydetmeden kapatır
- **THEN** yeni satır oluşmaz
- **AND** üstteki formda girilmiş bilgiler kaybolmaz

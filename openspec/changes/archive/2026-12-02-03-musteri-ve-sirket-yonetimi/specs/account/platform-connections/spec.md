# Spec Delta

## Purpose

Firma ve müşteri düzeyinde pazaryeri ile kargo servislerinin API bağlantı
bilgilerinin girilmesi, şifreli saklanması ve yönetilmesi. Her bağlantı bir
iş ortağı kaydına aittir ve kimlik bilgileri AES-256-GCM ile şifrelenir.

## ADDED Requirements

### Requirement: Firma düzeyinde API bağlantısı ekleme
Yetkili kullanıcı firma için bir pazaryeri veya kargo servisi API bağlantısı
ekleyebilir ZORUNLUDUR (SHALL). Her servisin kendine özgü kimlik bilgisi
alanları vardır.

#### Scenario: Trendyol bağlantısı eklenir
- **WHEN** yetkili kullanıcı Trendyol için Supplier ID, API Key ve API Secret
  girer ve kaydeder
- **THEN** sistem kimlik bilgilerini şifreli olarak saklar
- **AND** bağlantı listesinde Trendyol aktif olarak görünür

#### Scenario: Hepsiburada bağlantısı eklenir
- **WHEN** yetkili kullanıcı Hepsiburada için Mağaza ID, Kullanıcı Adı ve
  Şifre girer ve kaydeder
- **THEN** sistem kimlik bilgilerini şifreli olarak saklar

#### Scenario: N11 bağlantısı eklenir
- **WHEN** yetkili kullanıcı N11 için App Key ve App Secret girer ve kaydeder
- **THEN** sistem kimlik bilgilerini şifreli olarak saklar

#### Scenario: Pazarama bağlantısı eklenir
- **WHEN** yetkili kullanıcı Pazarama için Client ID ve Client Secret girer
  ve kaydeder
- **THEN** sistem kimlik bilgilerini şifreli olarak saklar

#### Scenario: IdeaSoft bağlantısı eklenir
- **WHEN** yetkili kullanıcı IdeaSoft için Client ID, Client Secret ve
  Redirect URI girer ve kaydeder
- **THEN** sistem kimlik bilgilerini şifreli olarak saklar

#### Scenario: Kargonomi bağlantısı eklenir
- **WHEN** yetkili kullanıcı Kargonomi için gereken kimlik bilgilerini girer
  ve kaydeder
- **THEN** sistem kimlik bilgilerini şifreli olarak saklar

### Requirement: Yakında eklenecek servisler
Amazon, İdefix ve PttAVM için API bağlantı arayüzleri "yakında" etiketiyle
gösterilir ZORUNLUDUR (SHALL). Bu servislere kimlik bilgisi girilemez.

#### Scenario: Yakında servisi görüntülenir
- **WHEN** yetkili kullanıcı API bağlantıları sayfasını açar
- **THEN** Amazon, İdefix ve PttAVM "yakında" etiketiyle görünür
- **AND** bu servislerin bağlantı formu devre dışıdır

### Requirement: Müşteri düzeyinde API bağlantısı ekleme
Yetkili kullanıcı bir müşteri için pazaryeri API bağlantısı ekleyebilir
ZORUNLUDUR (SHALL). Müşteri bağlantısı, müşteri ekleme formundaki toggle
veya müşteri detayından yönetilir.

#### Scenario: Müşteri formundan bağlantı eklenir
- **WHEN** yetkili kullanıcı müşteri ekleme formunda "Pazaryeri API'si mevcut
  mu?" toggle'ını açar ve bir pazaryerinin kimlik bilgilerini girer
- **THEN** müşteri kaydıyla birlikte o pazaryerinin bağlantısı da oluşturulur

#### Scenario: Müşteri detayından bağlantı eklenir
- **WHEN** yetkili kullanıcı mevcut bir müşterinin detay sayfasından yeni
  bir pazaryeri bağlantısı ekler
- **THEN** sistem bağlantıyı o müşteriye bağlı olarak saklar

### Requirement: Kimlik bilgisi şifreli saklama
Tüm API kimlik bilgileri veritabanında AES-256-GCM ile şifrelenmiş olarak
saklanır ZORUNLUDUR (SHALL). Şifreleme anahtarı ortam değişkeninden okunur.

#### Scenario: Kimlik bilgisi şifreli yazılır
- **WHEN** bir API bağlantısı kaydedilir
- **THEN** kimlik bilgisi alanları veritabanına şifrelenmiş olarak yazılır
- **AND** şifrelenmemiş metin veritabanında hiçbir yerde bulunmaz

#### Scenario: Kimlik bilgisi okunur
- **WHEN** yetkili kullanıcı bir API bağlantısının bilgilerini görüntüler
- **THEN** sistem şifreyi çözerek alanları gösterir
- **AND** hassas alanlar maskelenmiş olarak görünür (son 4 karakter hariç)

### Requirement: API bağlantısı düzenleme ve silme
Yetkili kullanıcı mevcut bir API bağlantısını güncelleyebilir veya silebilir
ZORUNLUDUR (SHALL).

#### Scenario: Bağlantı bilgileri güncellenir
- **WHEN** yetkili kullanıcı bir bağlantının kimlik bilgilerini değiştirip
  kaydeder
- **THEN** sistem yeni bilgileri şifreli olarak saklar

#### Scenario: Bağlantı silinir
- **WHEN** yetkili kullanıcı bir bağlantıyı silmek ister
- **THEN** sistem onay ister
- **AND** onaylandığında bağlantıyı kalıcı olarak siler

### Requirement: Bağlantı doğrulama
Yetkili kullanıcı girilen API bilgilerinin doğru olup olmadığını test
edebilir ZORUNLUDUR (SHALL).

#### Scenario: Bağlantı testi başarılı
- **WHEN** yetkili kullanıcı bir bağlantı için "Test Et" butonuna tıklar
  ve API bilgileri doğruysa
- **THEN** sistem başarı bildirimi gösterir

#### Scenario: Bağlantı testi başarısız
- **WHEN** yetkili kullanıcı bir bağlantı için "Test Et" butonuna tıklar
  ve API bilgileri hatalıysa
- **THEN** sistem hata mesajı gösterir ve neyin yanlış olduğunu belirtir

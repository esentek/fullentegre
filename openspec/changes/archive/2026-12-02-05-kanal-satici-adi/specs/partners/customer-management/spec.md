# Spec Delta

## ADDED Requirements

### Requirement: Kanal satıcı adının benzersiz olması
Sistemde iki iş ortağı aynı kanal satıcı adını taşıyamaz ZORUNLUDUR (SHALL).
Alan boş bırakılabilir; boş olanlar bu kısıta girmez.

Gerekçe: sipariş paneli gruplamayı bu ada göre yapıyor. Aynı ad iki kayıtta
bulunursa iki farklı satıcının siparişleri tek başlık altında birleşir.

#### Scenario: Aynı kanal satıcı adıyla müşteri eklenir
- **WHEN** yetkili kullanıcı, başka bir iş ortağında kayıtlı bir kanal satıcı
  adıyla müşteri eklemeye çalışır
- **THEN** sistem işlemi reddeder ve adın başka bir kayıtta kullanıldığını
  belirtir

#### Scenario: Birden fazla kayıt kanal satıcı adı olmadan durabilir
- **WHEN** birden fazla iş ortağında kanal satıcı adı girilmemiştir
- **THEN** sistem bunu benzersizlik ihlali saymaz

## MODIFIED Requirements

### Requirement: Müşteri ekleme
Yetkili kullanıcı yeni bir cari müşteri ekleyebilir ZORUNLUDUR (SHALL). Müşteri
kaydı şu bilgileri içerir: unvan, vergi dairesi, vergi numarası, yetkili kişi
adı/soyadı, telefon, e-posta, adres, kanal satıcı adı.

Kanal satıcı adı zorunlu değildir: müşterinin kanalda mağazası olmayabilir ya
da adı sonradan girilebilir.

#### Scenario: Müşteri başarıyla eklenir
- **WHEN** yetkili kullanıcı müşteri formunu doldurur ve kaydeder
- **THEN** sistem yeni bir `Customer` rollü iş ortağı kaydı oluşturur
- **AND** müşteri listesinde yeni kayıt görünür

#### Scenario: Zorunlu alanlar eksik
- **WHEN** yetkili kullanıcı unvan alanını boş bırakıp kaydetmeye çalışır
- **THEN** sistem işlemi reddeder ve eksik alanları belirtir

#### Scenario: Aynı vergi numarasıyla müşteri eklenir
- **WHEN** yetkili kullanıcı sistemde zaten kayıtlı bir vergi numarasıyla
  müşteri eklemeye çalışır
- **THEN** sistem uyarı gösterir ve aynı vergi numaralı mevcut kaydı işaret
  eder

#### Scenario: Kanal satıcı adı olmadan müşteri eklenir
- **WHEN** yetkili kullanıcı kanal satıcı adını boş bırakıp kaydeder
- **THEN** sistem müşteriyi oluşturur ve alanı boş saklar

### Requirement: Müşteri detay görüntüleme
Yetkili kullanıcı bir müşterinin tüm bilgilerini görüntüleyebilir ZORUNLUDUR
(SHALL).

#### Scenario: Müşteri detayı açılır
- **WHEN** yetkili kullanıcı listeden bir müşteriye tıklar
- **THEN** sistem o müşterinin tüm bilgilerini (unvan, vergi bilgisi,
  iletişim, adres, kanal satıcı adı, bağlı hesaplar) gösterir

### Requirement: Müşteri düzenleme
Yetkili kullanıcı mevcut müşterinin bilgilerini güncelleyebilir ZORUNLUDUR
(SHALL). Kanal satıcı adı da güncellenebilir.

#### Scenario: Müşteri bilgisi güncellenir
- **WHEN** yetkili kullanıcı müşteri bilgilerini değiştirip kaydeder
- **THEN** sistem güncel bilgiyi saklar ve başarı bildirimi gösterir

#### Scenario: Kanal satıcı adı sonradan girilir
- **WHEN** yetkili kullanıcı, kanal satıcı adı boş olan bir müşteriye ad girip
  kaydeder
- **THEN** sistem adı saklar

#### Scenario: Kanal satıcı adı boşaltılır
- **WHEN** yetkili kullanıcı kanal satıcı adını silip kaydeder
- **THEN** sistem alanı boş saklar ve işlemi reddetmez

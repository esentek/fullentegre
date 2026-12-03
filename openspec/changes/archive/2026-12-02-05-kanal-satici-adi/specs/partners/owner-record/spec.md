# Spec Delta

## ADDED Requirements

### Requirement: Kanal satıcı adının ne işe yaradığının açıklanması
Kanal satıcı adı alanının yanında, alanın niçin ayrı tutulduğunu anlatan bir
açıklama bulunur ZORUNLUDUR (SHALL). Kullanıcı bu alanı resmî unvanla
karıştırmaz.

#### Scenario: Açıklama görüntülenir
- **WHEN** yetkili kullanıcı kanal satıcı adı alanının açıklamasını açar
- **THEN** sistem, aynı satıcının mağaza adının her kanalda farklı
  olabileceğini ve bu alanın o adları tek başlık altında topladığını anlatır

## MODIFIED Requirements

### Requirement: Firma bilgileri görüntüleme
Yetkili kullanıcı firma bilgilerini (unvan, vergi dairesi, vergi numarası,
adres, telefon, e-posta, kanal satıcı adı) görüntüleyebilir ZORUNLUDUR
(SHALL).

#### Scenario: Firma bilgileri sayfası açılır
- **WHEN** yetkili kullanıcı "Firma Bilgileri" sayfasına gider
- **THEN** sistem firma kaydının tüm bilgilerini gösterir

#### Scenario: Kanal satıcı adı boş olan firma
- **WHEN** firma kaydında kanal satıcı adı girilmemiştir
- **THEN** sistem alanı boş gösterir ve bu bir hata sayılmaz

### Requirement: Firma bilgileri güncelleme
Yetkili kullanıcı firma bilgilerini güncelleyebilir ZORUNLUDUR (SHALL). Kanal
satıcı adı da güncellenebilir; zorunlu değildir ama girildiğinde sistemde
benzersiz olmak zorundadır.

#### Scenario: Firma unvanı güncellenir
- **WHEN** yetkili kullanıcı firma unvanını değiştirip kaydeder
- **THEN** sistem yeni unvanı saklar ve başarı bildirimi gösterir

#### Scenario: Zorunlu alan boş bırakılır
- **WHEN** yetkili kullanıcı unvan alanını boş bırakıp kaydetmeye çalışır
- **THEN** sistem işlemi reddeder ve "unvan zorunludur" hatası gösterir

#### Scenario: Kanal satıcı adı girilir
- **WHEN** yetkili kullanıcı firma için bir kanal satıcı adı girip kaydeder
- **THEN** sistem adı saklar
- **AND** sipariş paneli bu adı satıcı başlığı olarak kullanabilir

#### Scenario: Kanal satıcı adı başka bir iş ortağında kullanılıyor
- **WHEN** yetkili kullanıcı, başka bir iş ortağında kayıtlı bir kanal satıcı
  adını firmaya vermeye çalışır
- **THEN** sistem işlemi reddeder ve adın başka bir kayıtta kullanıldığını
  belirtir

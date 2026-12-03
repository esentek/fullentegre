# Spec Delta

## Purpose

Kurulumu yapan firmanın kendisini bir iş ortağı kaydı olarak tutar. Firma
bilgileri (unvan, vergi no, adres, iletişim) buradan okunur; faturayı düzenleyen
firma olarak ve API bağlantılarının asıl sahibi olarak kullanılır.

## ADDED Requirements

### Requirement: İlk kurulumda firma kaydı otomatik oluşur
Sistem ilk çalıştırıldığında, veritabanında hiç iş ortağı kaydı yoksa, `Owner`
rollü bir firma kaydı otomatik olarak oluşturulur ZORUNLUDUR (SHALL).

#### Scenario: İlk kurulumda seed
- **WHEN** uygulama ilk kez başlatılır ve veritabanında hiç iş ortağı kaydı yoktur
- **THEN** sistem `Owner` rollü bir firma kaydı oluşturur
- **AND** firma kaydının unvanı yapılandırma dosyasından alınır

#### Scenario: Mevcut firma kaydı varsa seed atlanır
- **WHEN** uygulama başlatılır ve veritabanında zaten bir `Owner` kaydı vardır
- **THEN** sistem yeni bir firma kaydı oluşturmaz

### Requirement: Tek sahip kısıtı
Sistemde yalnızca bir `Owner` rollü iş ortağı kaydı bulunabilir ZORUNLUDUR (SHALL).
İkinci bir sahip kaydı oluşturma girişimi reddedilir.

#### Scenario: İkinci sahip oluşturma engellenir
- **WHEN** bir kullanıcı ikinci bir `Owner` rollü iş ortağı oluşturmaya çalışır
- **THEN** sistem işlemi reddeder ve "yalnızca bir firma kaydı olabilir" hatası
  döner

### Requirement: Firma kaydı silinemez
`Owner` rollü iş ortağı kaydı silinemez ZORUNLUDUR (SHALL).

#### Scenario: Firma kaydı silme girişimi
- **WHEN** bir kullanıcı firma kaydını silmeye çalışır
- **THEN** sistem işlemi reddeder ve "firma kaydı silinemez" hatası döner

### Requirement: Firma bilgileri görüntüleme
Yetkili kullanıcı firma bilgilerini (unvan, vergi dairesi, vergi numarası,
adres, telefon, e-posta) görüntüleyebilir ZORUNLUDUR (SHALL).

#### Scenario: Firma bilgileri sayfası açılır
- **WHEN** yetkili kullanıcı "Firma Bilgileri" sayfasına gider
- **THEN** sistem firma kaydının tüm bilgilerini gösterir

### Requirement: Firma bilgileri güncelleme
Yetkili kullanıcı firma bilgilerini güncelleyebilir ZORUNLUDUR (SHALL).

#### Scenario: Firma unvanı güncellenir
- **WHEN** yetkili kullanıcı firma unvanını değiştirip kaydeder
- **THEN** sistem yeni unvanı saklar ve başarı bildirimi gösterir

#### Scenario: Zorunlu alan boş bırakılır
- **WHEN** yetkili kullanıcı unvan alanını boş bırakıp kaydetmeye çalışır
- **THEN** sistem işlemi reddeder ve "unvan zorunludur" hatası gösterir

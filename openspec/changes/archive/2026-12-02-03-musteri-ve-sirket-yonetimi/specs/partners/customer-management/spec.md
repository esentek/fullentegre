# Spec Delta

## Purpose

Firmanın iş yaptığı cari müşterilerin (paneline erişilen satıcılar, dropshipping
yapanlar, toptan alanlar) eklenmesi, listelenmesi, düzenlenmesi ve pasife
alınması. Her müşteri bir `BusinessPartner` kaydıdır ve `Customer` rolü taşır.

## ADDED Requirements

### Requirement: Müşteri ekleme
Yetkili kullanıcı yeni bir cari müşteri ekleyebilir ZORUNLUDUR (SHALL). Müşteri
kaydı şu bilgileri içerir: unvan, vergi dairesi, vergi numarası, yetkili kişi
adı/soyadı, telefon, e-posta, adres.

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

### Requirement: Müşteri listeleme
Yetkili kullanıcı tüm cari müşterileri listeleyebilir ZORUNLUDUR (SHALL).

#### Scenario: Müşteri listesi görüntülenir
- **WHEN** yetkili kullanıcı "Müşteriler" sayfasına gider
- **THEN** sistem tüm aktif müşterileri unvan, yetkili kişi ve telefon
  bilgileriyle listeler

#### Scenario: Müşteri listesinde arama
- **WHEN** yetkili kullanıcı arama kutusuna bir metin girer
- **THEN** sistem unvan veya yetkili kişi adına göre filtrelenmiş sonuçları
  gösterir

### Requirement: Müşteri detay görüntüleme
Yetkili kullanıcı bir müşterinin tüm bilgilerini görüntüleyebilir ZORUNLUDUR
(SHALL).

#### Scenario: Müşteri detayı açılır
- **WHEN** yetkili kullanıcı listeden bir müşteriye tıklar
- **THEN** sistem o müşterinin tüm bilgilerini (unvan, vergi bilgisi,
  iletişim, adres, bağlı hesaplar) gösterir

### Requirement: Müşteri düzenleme
Yetkili kullanıcı mevcut müşterinin bilgilerini güncelleyebilir ZORUNLUDUR
(SHALL).

#### Scenario: Müşteri bilgisi güncellenir
- **WHEN** yetkili kullanıcı müşteri bilgilerini değiştirip kaydeder
- **THEN** sistem güncel bilgiyi saklar ve başarı bildirimi gösterir

### Requirement: Müşteri pasife alma
Yetkili kullanıcı bir müşteriyi pasife alabilir ZORUNLUDUR (SHALL). Pasif
müşteri listede görünür ama "pasif" olarak işaretlenir.

#### Scenario: Müşteri pasife alınır
- **WHEN** yetkili kullanıcı bir müşteriyi pasife alır
- **THEN** sistem müşteriyi pasif olarak işaretler
- **AND** müşteri listesinde "pasif" etiketi görünür

#### Scenario: Pasif müşteri tekrar aktif edilir
- **WHEN** yetkili kullanıcı pasif bir müşteriyi aktif eder
- **THEN** sistem müşteriyi tekrar aktif olarak işaretler

### Requirement: Pazaryeri API toggle
Müşteri ekleme formunda "Pazaryeri API'si mevcut mu?" toggle'ı bulunur
ZORUNLUDUR (SHALL). Toggle açıldığında desteklenen pazaryeri logoları görünür
ve müşteri için hesap bağlantısı eklenebilir.

#### Scenario: Toggle açılır
- **WHEN** yetkili kullanıcı "Pazaryeri API'si mevcut mu?" toggle'ını açar
- **THEN** sistem desteklenen pazaryeri logolarını gösterir (Trendyol,
  Hepsiburada, N11, Pazarama, Amazon, İdefix, PttAVM, IdeaSoft, Kargonomi)

#### Scenario: Toggle kapalıyken müşteri eklenir
- **WHEN** yetkili kullanıcı toggle kapalıyken müşteri ekler
- **THEN** müşteri hesap bağlantısı olmadan oluşturulur

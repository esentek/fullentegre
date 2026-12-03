# identity/user-management Specification

## Purpose

Admin'in kullanıcıları ve rolleri yönetmesini sağlar: kullanıcı oluşturma,
düzenleme, pasife alma, rol ve panel izni atama, ve admin'e özel etkinlik
görünümü. Kullanıcı yönetimi veritabanına elle dokunmadan arayüzden yapılır.

## Requirements

### Requirement: Admin'in kullanıcı oluşturması

Sistem, admin'in yeni kullanıcı oluşturmasına izin vermelidir (SHALL). Oluşturma
sırasında ad, soyad, şifre, rol ve panel izinleri belirlenir. Yalnız admin ve
yönetici rolü kullanıcı oluşturabilir; etkinlik ve admin ayarlarına yalnız admin
erişir.

#### Scenario: Yeni kullanıcı oluşturma

- **WHEN** admin ad, soyad, şifre, rol ve panel izinlerini girerek kaydeder
- **THEN** sistem kullanıcıyı oluşturur ve o kullanıcı girilen bilgilerle giriş
  yapabilir

#### Scenario: Yetkisiz kullanıcı oluşturma denemesi

- **WHEN** kullanıcı oluşturma izni olmayan bir kullanıcı bu ucu çağırır
- **THEN** sistem isteği reddeder

### Requirement: Ad-soyad çiftinin benzersiz olması

Sistem, aynı ad-soyad çiftine sahip ikinci bir kullanıcının oluşturulmasını
engellemelidir (MUST). Giriş ad-soyadla yapıldığı için bu çift benzersiz olmak
zorundadır.

#### Scenario: Var olan ad-soyadla oluşturma

- **WHEN** admin, sistemde zaten bulunan bir ad-soyad çiftiyle kullanıcı
  oluşturmaya çalışır
- **THEN** sistem oluşturmayı reddeder ve çiftin benzersiz olması gerektiğini
  bildirir

### Requirement: Kullanıcının düzenlenmesi ve pasife alınması

Sistem, admin'in bir kullanıcının bilgilerini, rolünü ve izinlerini
güncellemesine ve kullanıcıyı pasife almasına izin vermelidir (SHALL). Pasif
kullanıcı giriş yapamaz.

#### Scenario: Kullanıcı düzenleme

- **WHEN** admin bir kullanıcının rolünü veya panel izinlerini değiştirip
  kaydeder
- **THEN** sistem değişikliği uygular ve kullanıcının sonraki istekleri yeni
  izinlere göre değerlendirilir

#### Scenario: Pasif kullanıcının girişi

- **WHEN** pasife alınmış bir kullanıcı giriş yapmaya çalışır
- **THEN** sistem girişi reddeder

### Requirement: Rollerin tanımlı olması

Sistem, önceden tanımlı rolleri sunmalıdır (SHALL): admin, yönetici, depo
sorumlusu, kargo/hazırlama sorumlusu ve pazaryeri sorumlusu. Admin yerleşik
roldür ve silinemez. Her rol bir varsayılan panel izni kümesi taşır.

#### Scenario: Rol listesi

- **WHEN** admin kullanıcı oluşturma ekranını açar
- **THEN** sistem tanımlı rolleri ve her birinin varsayılan panel izinlerini
  gösterir

#### Scenario: Yerleşik admin rolü

- **WHEN** admin rolünü silme isteği gelir
- **THEN** sistem silmeyi reddeder

### Requirement: Admin'e özel etkinlik ve sistem görünümü

Sistem, yalnız admin'e açık bir görünüm sunmalıdır (SHALL): etkinlik kaydı
(başarısız girişler, kullanıcı işlemleri), bağlanan adresler ve uygulamanın
çalışma süresi. Yönetici dahil diğer roller bu görünüme erişemez.

#### Scenario: Admin etkinlik görünümü

- **WHEN** admin etkinlik görünümünü açar
- **THEN** sistem başarısız girişleri, kullanıcı işlemlerini, bağlanan adresleri
  ve çalışma süresini gösterir

#### Scenario: Yöneticinin etkinlik görünümü denemesi

- **WHEN** yönetici rolündeki kullanıcı admin etkinlik görünümünün ucunu çağırır
- **THEN** sistem erişimi reddeder

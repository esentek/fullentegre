# account/platform-connections Specification

## Purpose

Firma ve müşteri düzeyinde pazaryeri ile kargo servislerinin API bağlantı
bilgilerinin girilmesi, şifreli saklanması ve yönetilmesi. Her bağlantı bir
iş ortağı kaydına aittir ve kimlik bilgileri AES-256-GCM ile şifrelenir.

## Requirements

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
- **WHEN** yetkili kullanıcı IdeaSoft kartını açmak ister
- **THEN** sistem kartın henüz kullanılamadığını belirtir
- **AND** IdeaSoft'un tarayıcı üzerinden yetki verme akışı gerektirdiğini
  belirtir

#### Scenario: Kargonomi bağlantısı eklenir
- **WHEN** yetkili kullanıcı Kargonomi için tek bir erişim jetonu girer
  ve kaydeder
- **THEN** sistem jetonu şifreli olarak saklar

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
Çözülmüş kimlik bilgisi istemciye hiçbir koşulda gönderilmez.

#### Scenario: Kimlik bilgisi şifreli yazılır
- **WHEN** bir API bağlantısı kaydedilir
- **THEN** kimlik bilgisi alanları veritabanına şifrelenmiş olarak yazılır
- **AND** şifrelenmemiş metin veritabanında hiçbir yerde bulunmaz

#### Scenario: Kimlik bilgisi okunur
- **WHEN** yetkili kullanıcı bir API bağlantısının bilgilerini görüntüler
- **THEN** sistem hassas alanları maskelenmiş olarak gösterir (son 4 karakter
  hariç)
- **AND** çözülmüş hâli istemciye gönderilmez

#### Scenario: Dokunulmayan alan korunur
- **WHEN** yetkili kullanıcı güncelleme formunda bir alanı değiştirmeden
  kaydeder
- **THEN** sistem o alanın saklı değerini korur
- **AND** kullanıcı değiştirmediği anahtarı baştan yazmak zorunda kalmaz

#### Scenario: Yazılan alan değiştirilir
- **WHEN** yetkili kullanıcı güncelleme formunda bir alana yeni değer yazar
- **THEN** sistem o alanın saklı değerini yenisiyle değiştirir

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
edebilir ZORUNLUDUR (SHALL). Doğrulama, ilgili pazaryerine gerçek bir istek
atarak yapılır; yalnız kayıtlı verinin okunabilmesi doğrulama sayılmaz.

#### Scenario: Bağlantı testi başarılı
- **WHEN** yetkili kullanıcı kimlik bilgilerini kaydedip bağlanmayı seçer
  ve bilgiler doğruysa
- **THEN** sistem pazaryerinden olumlu yanıt alır
- **AND** bağlantıyı doğrulanmış olarak işaretler
- **AND** kullanıcıya başarı bildirimi gösterir

#### Scenario: Bağlantı testi başarısız
- **WHEN** yetkili kullanıcı kimlik bilgilerini kaydedip bağlanmayı seçer
  ve bilgiler hatalıysa
- **THEN** sistem pazaryerinden yetkisiz yanıtı alır
- **AND** bağlantıyı doğrulanmamış olarak işaretler
- **AND** kullanıcıya hangi bilgilerin kontrol edilmesi gerektiğini söyler

#### Scenario: Doğrulama kayıtlı bilgiyle tekrarlanır
- **WHEN** yetkili kullanıcı daha önce kaydedilmiş bir bağlantı için
  doğrulamayı yeniden çalıştırır
- **THEN** sistem saklı kimlik bilgileriyle pazaryerine istek atar
- **AND** sonucu bağlantının durumuna yazar

### Requirement: Pazaryerine özel kimlik bilgisi formu
Yetkili kullanıcı bir pazaryerinin kartındaki düğmeye bastığında, o pazaryerinin
istediği alanları taşıyan bir form açılır ZORUNLUDUR (SHALL). Alan listesi
sunucudan gelir; her pazaryeri farklı alan ister.

#### Scenario: Form pazaryerine göre açılır
- **WHEN** yetkili kullanıcı Trendyol kartındaki düğmeye basar
- **THEN** sistem Trendyol'un istediği alanları içeren bir form gösterir
- **AND** başka bir pazaryerinin alanları formda yer almaz

#### Scenario: Gizli alanlar görünmez yazılır
- **WHEN** yetkili kullanıcı forma bir gizli anahtar yazar
- **THEN** sistem yazılanı okunamaz biçimde gösterir
- **AND** kullanıcı isterse yazdığını görünür hâle getirebilir

#### Scenario: Eksik zorunlu alanla kaydetme
- **WHEN** yetkili kullanıcı zorunlu bir alanı boş bırakıp kaydetmeye çalışır
- **THEN** sistem kaydetmeyi reddeder ve hangi alanın eksik olduğunu belirtir

### Requirement: Anahtarın satıcı panelinde nerede olduğunun gösterilmesi
Form, kimlik bilgilerinin o pazaryerinin satıcı panelinde hangi menüden
alınacağını anlatan bir yönlendirme gösterir ZORUNLUDUR (SHALL). Kullanıcı
bilgiyi nereden bulacağını aramak zorunda kalmaz.

#### Scenario: Yönlendirme formda görünür
- **WHEN** yetkili kullanıcı bir pazaryerinin formunu açar
- **THEN** sistem o pazaryerinin panelinde izlenecek menü yolunu gösterir

#### Scenario: Ek koşul varsa belirtilir
- **WHEN** pazaryeri kimlik bilgilerini yalnız belirli bir yetkiye sahip
  kullanıcıya gösteriyor
- **THEN** sistem bu koşulu yönlendirmenin içinde belirtir

### Requirement: Doğrulama başarısızken kaydın korunması
Kimlik bilgileri, doğrulama başarısız olsa bile saklanır ZORUNLUDUR (SHALL).
Kullanıcı bilgileri baştan girmek zorunda kalmadan düzeltip yeniden
deneyebilir.

#### Scenario: Doğrulama başarısız, kayıt duruyor
- **WHEN** yetkili kullanıcı kimlik bilgilerini kaydeder ve doğrulama başarısız
  olur
- **THEN** sistem bilgileri şifreli olarak saklamış olur
- **AND** kullanıcı formu yeniden açtığında bilgiler kayıtlı görünür

#### Scenario: Düzeltip yeniden deneme
- **WHEN** yetkili kullanıcı başarısız bir bağlantının yanlış alanını düzeltip
  yeniden dener
- **AND** bilgiler bu kez doğrudur
- **THEN** sistem bağlantıyı doğrulanmış olarak işaretler

### Requirement: Bağlantı durumunun kart üzerinde görünmesi
Her pazaryeri kartı, o pazaryerine bağlantının durumunu gösterir ZORUNLUDUR
(SHALL). Kullanıcı hangi pazaryerine bağlı olduğunu formu açmadan görür.

#### Scenario: Hiç bağlantı yok
- **WHEN** bir pazaryerine ait kayıt bulunmuyor
- **THEN** kart kimlik bilgisi girmeye çağıran bir düğme gösterir

#### Scenario: Bağlantı doğrulanmış
- **WHEN** bir pazaryerinin bağlantısı doğrulanmış durumda
- **THEN** kart bağlı olduğunu belirten bir işaret gösterir
- **AND** kimlik bilgilerini güncellemeye götüren bir düğme gösterir

#### Scenario: Bağlantı doğrulanamamış
- **WHEN** bir pazaryerinin kaydı var ama doğrulanmamış durumda
- **THEN** kart bağlı olmadığını belirten bir işaret gösterir
- **AND** kimlik bilgilerini güncellemeye götüren bir düğme gösterir

### Requirement: Bağlantıyı kesme
Yetkili kullanıcı doğrulanmış bir bağlantıyı kesebilir ZORUNLUDUR (SHALL).
Kesme işlemi kimlik bilgilerini silmez; bağlantıyı kullanılmaz hâle getirir.

#### Scenario: Bağlantı kesilir
- **WHEN** yetkili kullanıcı bir bağlantı için kesme işlemini onaylar
- **THEN** sistem bağlantıyı doğrulanmamış duruma çeker
- **AND** kimlik bilgileri şifreli olarak saklı kalır

#### Scenario: Kesilmiş bağlantı yeniden kurulur
- **WHEN** yetkili kullanıcı kesilmiş bir bağlantı için yeniden bağlanmayı
  seçer
- **THEN** sistem saklı bilgilerle doğrulamayı tekrar dener
- **AND** kullanıcı bilgileri baştan girmek zorunda kalmaz

### Requirement: Trendyol için entegratör adı
Trendyol bağlantısı, isteği yapan yazılımı tanıtan bir bilgi taşır ZORUNLUDUR
(SHALL). Bu bilgi olmadan Trendyol isteği reddeder. Firma kendi hesabına
bağlanırken alan boş bırakılabilir; müşterisinin hesabına bağlanırken aracı
olarak kendi adımız girilir.

#### Scenario: Entegratör adı boş bırakılır
- **WHEN** yetkili kullanıcı Trendyol formunda entegratör adını boş bırakır
- **THEN** sistem isteği kendi entegrasyonu olarak tanıtır

#### Scenario: Entegratör adı girilir
- **WHEN** yetkili kullanıcı entegratör adını girer
- **THEN** sistem isteği o ad ile tanıtır

### Requirement: Pazaryerine ulaşılamadığında kullanıcıya dönen bilgi
Doğrulama sırasında pazaryerine ulaşılamazsa, sistem bunu kimlik bilgisi
hatasından ayırarak bildirir ZORUNLUDUR (SHALL). Kullanıcı doğru bilgileri
yanlış sanıp değiştirmeye çalışmaz.

#### Scenario: Pazaryeri yanıt vermiyor
- **WHEN** doğrulama isteği zaman aşımına uğrar ya da pazaryeri hizmet veremez
- **THEN** sistem pazaryerine ulaşılamadığını bildirir
- **AND** kimlik bilgilerinin yanlış olduğunu söylemez

#### Scenario: Art arda başarısızlıkta istek kesilir
- **WHEN** bir pazaryerine yapılan istekler art arda başarısız olur
- **THEN** sistem bir süre o pazaryerine istek atmayı bırakır
- **AND** kullanıcıya daha sonra tekrar denemesi gerektiğini bildirir

#### Scenario: Pazaryeri istek sınırını aşma
- **WHEN** bir pazaryerinin izin verdiği istek sayısına yaklaşılır
- **THEN** sistem istekleri sınırın altında kalacak hızda gönderir

### Requirement: Yetkilendirmenin gecikmesinden doğan başarısızlığın ayırt edilmesi
Bazı pazaryerlerinde satıcının entegratör yetkilendirmesi hemen devreye
girmez. Bu durumdaki başarısızlık, kullanıcıya bilgilerin yanlış olduğu değil
beklemesi gerektiği biçiminde bildirilir ZORUNLUDUR (SHALL).

#### Scenario: Yetkilendirme henüz devreye girmemiş
- **WHEN** yetkilendirmenin gecikmesi bilinen bir pazaryerinde doğrulama
  başarısız olur
- **THEN** sistem yetkilendirmenin devreye girmesinin zaman alabileceğini
  belirtir
- **AND** kullanıcıya daha sonra tekrar denemesini söyler

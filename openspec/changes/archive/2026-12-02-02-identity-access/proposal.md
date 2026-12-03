# Proposal

## Why

Uygulamaya kimlik ve yetki katmanı yok. Şu an herhangi bir uç, kim istek
attığına bakmadan çalışır. Oysa içeride satıcıların pazaryeri API anahtarları,
müşteri bilgileri ve sipariş kayıtları var; bunlara kimin eriştiği kontrol
edilmek zorunda (ADR-0036, Bölüm A).

İkinci sebep operasyonel: eski uygulamada yeni bir satıcının API bilgisini
eklemek için doğrudan veritabanına gidiliyordu. Kullanıcı yönetimi arayüzden
yapılamıyordu. Bu context, giriş ekranından kullanıcı/rol yönetimine kadar olan
işi uygulamanın içine alır — ilk kurulan modül bu olur ki sonraki bütün
modüller (sipariş, stok, katalog) baştan korunmuş uçlarla yazılsın.

## What Changes

- Giriş ekranı: ad + soyad + şifre ile oturum açma. Ayrı kullanıcı adı yok.
- JWT tabanlı oturum: kısa ömürlü access jetonu (15 dk) + uzun ömürlü refresh
  jetonu. Access süresi dolunca istemci arka planda sessizce yeniler.
- Çıkışta jeton gerçekten geçersiz olur (iptal listesi, ADR-0036 kural 3).
- Giriş denemesine hız sınırı ve geçici hesap kilidi (kaba kuvvet savunması).
- Panel seviyesinde yetkilendirme (RBAC): her kullanıcı yalnız yetkili olduğu
  panelleri görür ve kullanır. İzin yoksa uç isteği reddeder.
- Rol ve izin **ayrı** tutulur: rol, izinlerin hazır bir setidir; admin kullanıcı
  eklerken rolü seçer, izinler otomatik işaretlenir, gerekirse elle değiştirir.
- Yetki her uçta **sunucuda** kontrol edilir; arayüzde menü gizlemek güvenlik
  sayılmaz (ADR-0036 kural 5).
- Kullanıcı yönetimi arayüzü: admin kullanıcı oluşturur, düzenler, pasife alır;
  rol ve panel izinlerini atar.
- İlk kurulum akışı: sistemde kullanıcı yokken otomatik bir admin oluşur; admin
  şifresini belirler; sonraki girişler kimlik ister.
- Admin'e özel görünüm: etkinlik kaydı (başarısız girişler, kullanıcı işlemleri),
  bağlanan adresler, uygulama çalışma süresi. Bu görünüme yalnız admin erişir.
- **BREAKING** değil: henüz korunan uç yok, bu context ilk kez ekleniyor.

Bu değişiklik **panel seviyesinde** durur; sipariş silme / fiyat değiştirme gibi
işlem bazlı ince yetki kapsam dışıdır (aşağıya bakın).

### Yeni bir mimari karar (ADR gerekiyor)

Yetkilendirme modelinin kendisi — rol ve iznin ayrılması, yetkinin panel
seviyesinde tutulması, rollerin hazır izin seti olması — hiçbir ADR'de yazılı
değil. ADR-0036 yalnız "yetki sunucuda kontrol edilir" diyor, modeli
tanımlamıyor. Bu model uygulamaya girmeden önce yeni bir ADR'de (öneri:
ADR-0038, Yetkilendirme modeli) yazılmalı. Bu proposal o kararın içeriğini
hazırlar; ADR yazımı ayrı bir adımdır.

## Capabilities

### New Capabilities

- `identity/authentication`: Kullanıcının kim olduğunun doğrulanması ve oturumun
  yönetilmesi. Gereksinim başlıkları:
  - Ad, soyad ve şifreyle giriş
  - Şifrenin pbkdf2 ile özütlenmesi ve doğrulanması
  - Access ve refresh jetonunun üretilmesi
  - Access jetonunun refresh ile sessiz yenilenmesi
  - Çıkışta jetonun iptal edilmesi
  - Giriş denemesine hız sınırı ve geçici hesap kilidi
  - İlk kurulumda otomatik admin oluşturulması
  - Başarısız giriş denemelerinin kaydedilmesi

- `identity/authorization`: Doğrulanmış kullanıcının ne yapabileceğinin
  belirlenmesi ve her uçta zorlanması. Gereksinim başlıkları:
  - Panel bazlı erişim kontrolü
  - Rol ile iznin ayrı tutulması
  - Rolün hazır bir izin seti sunması
  - Admin'in izin kontrolünü atlaması
  - Yetkinin her uçta sunucuda kontrol edilmesi
  - Kimlik gerektirmeyen açık uçlar (anlık sipariş ekranı)

- `identity/user-management`: Kullanıcıların ve rollerin yönetilmesi. Gereksinim
  başlıkları:
  - Admin'in kullanıcı oluşturması (rol ve panel izinleriyle)
  - Ad-soyad çiftinin benzersiz olması
  - Kullanıcının düzenlenmesi ve pasife alınması
  - Rollerin tanımlı olması (admin, yönetici, depo, kargo/hazırlama, pazaryeri)
  - Admin'e özel etkinlik ve sistem görünümü

### Modified Capabilities

Yok. Mevcut `platform/configuration` ve `platform/service-lifecycle`
yeteneklerinin gereksinimleri değişmiyor; bu context onların üstüne eklenir.

## Impact

- **Yeni modül:** `modules/identity/` — ADR-0004 modül yerleşimi, ADR-0005
  katmanları. Kendi şeması, kendi migration dosyaları (ADR-0016, ADR-0017).
- **Yeni HTTP uçları:** giriş, yenileme, çıkış, kullanıcı CRUD, rol listesi,
  etkinlik görünümü. Hepsi `openapi.yaml`'a yazılır (ADR-0035).
- **Ortak altyapıya ek:** JWT üret/ doğrula ve şifre özütleme yardımcıları —
  yalnız Go standart kütüphanesiyle (ADR-0022, ADR-0036 kütüphane kuralı).
  Jeton iptal listesinin nerede tutulacağı design.md'de kararlaştırılır
  (ADR-0036 bunu koda bırakmış).
- **Middleware:** `authMiddleware` (jeton doğrula) ve `requirePerm` (izin
  kontrol) — korunan her uç bunlardan geçer. Sonraki modüller bu middleware'leri
  kullanır.
- **İstemci (Qt masaüstü, ADR-0032):** giriş ekranı, jetonun işletim sistemi
  kasasında saklanması (ADR-0036 kural 21), her isteğe `Authorization: Bearer`
  başlığının eklenmesi, kullanıcı yönetimi ve admin ekranları.
- **Bağımlı ADR:** yeni yetkilendirme modeli ADR'si yazılana kadar implementasyon
  başlamaz (yukarıdaki not).

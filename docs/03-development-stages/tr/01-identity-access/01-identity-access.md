# Identity & Access

- **Tarih:** 2026-12-01
- **Ekran:** Giriş, kullanıcı yönetimi, etkinlik kaydı
- **OpenSpec change:** `02-identity-access`

## Ne istendi

Sistemin ilk kullanıcıdan itibaren güvenli çalışması: kim giriyor, ne yapabiliyor,
kim neyi görebiliyor. JWT tabanlı giriş (ad+soyad+şifre), panel seviyesi
yetkilendirme (RBAC), kullanıcı/rol yönetimi, ilk kurulumda otomatik admin,
masaüstü istemci (Qt/C++).

## Ne yapıldı

**Mimari kararlar:**

- ADR-0038 "Yetkilendirme modeli" — rol/izin ayrımı, panel seviyesi, admin
  muafiyeti
- ADR-0039 "Kütüphane güvenilirlik ölçütü" — kütüphane seçim kriteri alan değil
  güvenilirlik

**Domain katmanı (`modules/identity/internal/domain/`):**

- `user.go` — User aggregate: ad, soyad, aktiflik, rol; değişmezler
- `role.go` — 5 rol (admin, yonetici, depo, kargo_hazirlama, pazaryeri) ve her
  rolün varsayılan panel izin kümesi
- `permission.go` — 12 panel izin anahtarı, etkin izin hesabı (rol varsayılanı +
  kullanıcı değişikliği), admin muafiyeti

**Application katmanı (`modules/identity/internal/application/`):**

> Bu katmanın yerleşimi 03. aşamada yeniden düzenlendi (ADR-0040): `service.go`
> kalktı, her use case kendi handler dosyasına ayrıldı. Aşağıdaki liste
> **bugünkü hâli** gösteriyor; o aşamada tek bir `service.go` vardı.

- `port.go` — outbound port arayüzleri: UserRepository, RevokedTokenStore,
  LoginAttemptStore, ActivityLogger, TokenIssuer
- `credential.go` — PasswordHasher arayüzü ve Credential tipi
- `response.go` — dışa dönen yanıt tipleri ve domain → yanıt dönüşümü
- `command/login_handler.go` — kilitlenme kontrolü + şifre doğrulama + jeton
  üretimi; başarısız denemede tek tip hata (kullanıcı var/yok sızmaz)
- `command/refresh_token_handler.go` — iptal kontrolü, güncel rolle yeni access
  jetonu
- `command/logout_handler.go` — jti'yi iptal listesine yazar
- `command/create_user_handler.go` — rol doğrulama, şifre özütleme, varsayılan
  izinler
- `command/update_user_handler.go` — rol, aktiflik ve izin güncelleme
- `query/list_users_handler.go` — kullanıcı listesi
- `query/list_activity_handler.go` — etkinlik kaydı, sayfalama düzeltmesi
- `query/check_permission_handler.go` — panel izni sorgusu (HTTP ucu yok;
  middleware gateway üzerinden çağırıyor)

**Infrastructure katmanı (`modules/identity/internal/infrastructure/`):**

- `user_repository.go` — kullanıcı CRUD, ad-soyadla bulma, izin güncelleme
- `revoked_token_store.go` — jeton iptal yaz/sorgula
- `login_attempt_store.go` — giriş denemesi kaydet, eşik hesabı
- `activity_log.go` — etkinlik kaydet ve listele
- `password.go` — pbkdf2-sha256, 600.000 iterasyon, kullanıcı başına tuz,
  sabit zamanlı doğrulama (crypto/subtle)

**API katmanı (`modules/identity/internal/api/`):**

> Bu katman da 03. aşamada yeniden düzenlendi (ADR-0040): `handler.go` kalktı,
> yerine yalnız rota tablosu taşıyan `server.go` geldi. Tekrar eden controller
> kodu `pkg/httpserver.Serve`'e taşındı.

- `server.go` — rota tablosu: hangi path hangi handler'a gider; login ucuna IP
  bazlı hız sınırı (Fiber limiter). Çıkış ucu elle yazılmış, çünkü jeton
  gövdede değil `Authorization` başlığında
- `middleware.go` — AuthMiddleware (Bearer → doğrula → iptal kontrolü → context),
  RequirePerm / RequireAnyPerm (admin muafiyeti, panel izin kontrolü)

**Modül bağlama (`modules/identity/`):**

- `module.go` — Facade ve modülün composition root'u: Deps → Module →
  RegisterRoutes, AuthMiddleware, RequirePerm/RequireAnyPerm, CheckPermission
  gateway'i, SeedAdmin. Panel izin anahtarları burada dışa açılıyor (`main.go`
  `internal/`'ı import edemediği için)
- `cleanup.go` — süresi dolmuş iptal kayıtlarını temizleyen arka plan görevi

**Jeton altyapısı (`pkg/token/`):**

- access (15 dk) + refresh (7 gün) jeton üretimi ve doğrulaması
- HS256 (golang-jwt/jwt/v5), imza anahtarı ortam değişkeninden

**Paylaşılan paketler:**

- `pkg/apperr/` — ortak hata tipi (Kind → HTTP status eşlemesi)
- `pkg/testdb/` — testcontainers ile gerçek PostgreSQL entegrasyon testi altyapısı

**Veritabanı şeması (`identity` schema):**

- `users`, `user_permissions`, `revoked_tokens`, `login_attempts`, `activity_log`
- UUIDv7 birincil anahtar, ad+soyad benzersizlik kısıtı

**Qt masaüstü istemci (`fullentegre/desktop/`):**

- `loginwindow` — üç ayrı alan: ad, soyad, şifre; sunucu adresi; otomatik giriş
- `tokenvault` — Windows Credential Manager ile jeton saklama
- `apiclient` — Bearer başlığı, otomatik refresh, oturum süresi dolunca sinyal
- `mainwindow` — rol bazlı menü/panel görünürlüğü, çıkış
- `usermanager` — kullanıcı listesi, ekleme, düzenleme, pasife alma; rol seçince
  varsayılan izinler otomatik işaretleniyor

**Testler:**

- 3 domain birim testi
- 3 şifre özütleme testi
- 13 application birim testi (mock tabanlı)
- 11 infrastructure entegrasyon testi (testcontainers)
- 5 middleware birim testi
- 1 seed entegrasyon testi
- Mimari katman testi (arch_test) — 15 dosya, 0 ihlal

## Context ve kod

| | |
|---|---|
| Context | Identity & Access |
| Şema ve tablo | identity.users, identity.user_permissions, identity.revoked_tokens, identity.login_attempts, identity.activity_log |
| Mekanizma | JWT (access+refresh), pbkdf2-sha256, RBAC (panel izinleri), hesap kilitleme, hız sınırı, jeton iptali, Windows kasası |

## Uygulanan kararlar

- [ADR-0005](../../../02-architecture/adr/tr/0005-katmanlar.md) — katmanlar ve
  bağımlılık yönü
- [ADR-0006](../../../02-architecture/adr/tr/0006-port-yerlesimi.md) — hexagonal
  mimari
- [ADR-0016](../../../02-architecture/adr/tr/0016-veritabani.md) — PostgreSQL
- [ADR-0017](../../../02-architecture/adr/tr/0017-migration.md) — modül başına
  şema adımları
- [ADR-0022](../../../02-architecture/adr/tr/0022-kimlik-bilgisi.md) — kimlik
  doğrulama (JWT, HS256)
- [ADR-0024](../../../02-architecture/adr/tr/0024-hata-yonetimi.md) — hata modeli
- [ADR-0036](../../../02-architecture/adr/tr/0036-guvenlik-tabani.md) — güvenlik
  tabanı
- [ADR-0038](../../../02-architecture/adr/tr/0038-yetkilendirme-modeli.md) —
  yetkilendirme modeli
- [ADR-0039](../../../02-architecture/adr/tr/0039-kutuphane-guvenilirlik-olcutu.md) —
  kütüphane güvenilirlik ölçütü

## Sırada ne var

Pazaryeri sipariş operasyonu context'inin kurulması. Sipariş modülü identity
modülünün AuthMiddleware ve RequirePerm middleware'lerini kullanarak korunan
uçlarla çalışacak.

# Tasks

## 1. Önkoşul — yetkilendirme modeli ADR'si

- [x] 1.1 ADR-0038 "Yetkilendirme modeli"ni yaz: rol/izin ayrımı, panel seviyesi,
  rol seti, admin muafiyeti; "neden diğerleri değil" bölümüyle. İndekse ekle.
- [x] 1.2 ADR-0038'i ADR-0036'nın ilgili maddeleriyle çapraz bağla; çelişki yoksa
  doğrula, varsa gider.

## 2. Veritabanı şeması ve migration

- [x] 2.1 identity şeması migration dosyalarını yaz: `users` (+ unique
  first_name,last_name), `user_permissions`, `revoked_tokens`, `login_attempts`,
  `activity_log` (ADR-0016, ADR-0017).
- [x] 2.2 Migration'ı `main.go`'daki `moduleMigrations()` listesine ekle.
- [x] 2.3 Migration'ın temiz veritabanında uygulanıp geri alındığını test et.

## 3. Domain katmanı

- [x] 3.1 `domain/user.go`: User aggregate (DOMAIN başlığı) — ad, soyad, aktiflik,
  rol; değişmezler (boş ad/soyad olmaz).
- [x] 3.2 `domain/role.go`: Role ve her rolün varsayılan panel izin kümesi;
  panel izin anahtarlarının sabit listesi.
- [x] 3.3 `domain/permission.go`: etkin izin hesabı (rol varsayılanı + kullanıcı
  değişikliği), admin muafiyeti kuralı.
- [x] 3.4 Domain birim testleri: rol varsayılanları, izin birleşimi, admin
  muafiyeti, ad-soyad değişmezi.

**Not:** Grup 3 sırasında `pkg/apperr` (ADR-0024 ortak hata tipi) de yazıldı;
01-foundation'da eksik kalmıştı, domain için önkoşuldu.

## 4. Jeton üretimi ve doğrulama (pkg/token)

- [x] 4.1 `pkg/token/`: access ve refresh jetonu üret (`golang-jwt/jwt/v5`,
  HS256; ADR-0039); claim'ler sub, role, jti, iat, exp (ADR-0022).
- [x] 4.2 `pkg/token/`: jeton doğrula (imza + süre + yalnız HS256), durumsuz;
  iptal kontrolü dışarıda.
- [x] 4.3 İmza anahtarını config'den oku (.env, repoda yok — ADR-0036 kural 28).
- [x] 4.4 pkg/token testleri: geçerli jeton, bozuk imza, süresi dolmuş jeton,
  yanlış tip (access/refresh karışması), HS256 dışı algoritma reddi.

## 5. Şifre özütleme (identity infrastructure)

- [x] 5.1 `infrastructure/password.go`: pbkdf2-sha256 ile özütleme, kullanıcı
  başına tuz; sabit zamanlı doğrulama (crypto/subtle).
- [x] 5.2 Şifre özütleme testleri: aynı şifre farklı tuzla farklı özüt, doğru/
  yanlış şifre doğrulaması, düz metnin hiçbir yerde tutulmaması.

## 6. Application katmanı (servisler ve port'lar)

- [x] 6.1 Port arayüzleri: kullanıcı deposu, iptal deposu, giriş denemesi deposu,
  etkinlik kaydı (INBOUND/OUTBOUND PORT başlıkları).
- [x] 6.2 Giriş servisi: ad-soyad bul, şifre doğrula, hesap kilidi kontrolü,
  jeton üret, başarısız denemeyi kaydet.
- [x] 6.3 Yenileme servisi: refresh doğrula, yeni access üret.
- [x] 6.4 Çıkış servisi: jetonun jti'sini iptal listesine yaz.
- [x] 6.5 İzin kontrol servisi (gateway'in çağıracağı): kullanıcının etkin panel
  iznini döndür; admin muafiyeti.
- [x] 6.6 Application birim testleri: kilitli hesap, yanlış şifre, geçerli/
  geçersiz refresh, çıkış sonrası iptal.

## 7. Infrastructure katmanı (postgres)

- [x] 7.1 `infrastructure/user_repository.go`: kullanıcı CRUD ve ad-soyadla
  bulma; sorgular $1,$2 (ADR-0036 kural 8), DRIVEN ADAPTER başlığı.
- [x] 7.2 `infrastructure/revoked_token_store.go`: iptal yaz ve sorgula.
- [x] 7.3 `infrastructure/login_attempt_store.go`: deneme yaz, eşik ve kilit
  hesabı.
- [x] 7.4 `infrastructure/activity_log.go`: etkinlik yaz ve listele.
- [x] 7.5 Repository entegrasyon testleri (testcontainers): CRUD, benzersizlik
  ihlali, iptal kontrolü, kilit eşiği.

## 8. API katmanı ve sözleşme

- [x] 8.1 Giriş/yenileme/çıkış handler'ları ve DTO doğrulaması (ADR-0025);
  DRIVING ADAPTER başlığı. Hata cevabında iç detay sızmaz (ADR-0024).
- [x] 8.2 Kullanıcı CRUD ve rol listesi handler'ları.
- [x] 8.3 Admin etkinlik görünümü handler'ı.
- [x] 8.4 Bütün yeni uçları `openapi.yaml`'a yaz (ADR-0035).
- [x] 8.5 `module.go`: modülün dışa açık yüzü ve gateway metotları (COMPOSITION).

## 9. Middleware ve bağlama (composition)

- [x] 9.1 `authMiddleware`: Bearer başlığından jetonu al, pkg/token ile doğrula,
  iptal kontrolü, kullanıcı/rolü context'e koy; yoksa 401.
- [x] 9.2 `requirePerm(key)`: admin ise geç, değilse identity gateway'inden panel
  iznini kontrol et; yoksa 403.
- [x] 9.3 Giriş hız sınırını giriş ucuna bağla (ADR-0036 kural 4).
- [x] 9.4 Korunan ve açık uçları ayır; anlık sipariş ekranı ucu açık kalır.
- [x] 9.5 Middleware testleri: jetonsuz 401, iptal edilmiş jeton 401, izinsiz
  panel 403, admin muafiyeti, açık uç kimliksiz 200.

## 10. İlk kurulum admin

- [x] 10.1 Açılışta kullanıcı yoksa admin hesabı oluştur (seed); ilk girişte
  şifre belirleme akışı.
- [x] 10.2 İlk kurulum testi: boş sistemde admin oluşuyor, şifre belirlendikten
  sonra giriş zorunlu.

## 11. Temizlik görevi

- [x] 11.1 Süresi dolmuş `revoked_tokens` satırlarını düzenli temizleyen arka
  plan görevi (RecoverLoop ile korunur).
- [x] 11.2 Temizlik görevi testi: süresi dolan iptal kaydı siliniyor.

## 12. Qt masaüstü — kimlik

- [x] 12.1 Giriş ekranı: ad, soyad, şifre alanları; opsiyonel sunucu adresi
  alanı (ADR-0032). Güvenli tasarım (ADR-0036 Bölüm D).
- [x] 12.2 Jetonu işletim sistemi kasasında sakla (Windows Credential Manager,
  ADR-0036 kural 21); localStorage/düz dosya kullanma.
- [x] 12.3 Her isteğe `Authorization: Bearer` başlığını ekleyen istemci katmanı;
  access dolunca arka planda refresh ile yenile.
- [x] 12.4 Çıkış: jetonu iptal ucuna gönder ve kasadan sil.

## 13. Qt masaüstü — yetki ve yönetim ekranları

- [x] 13.1 Rolüne göre menü/panel görünürlüğü (sunucu yetkisi esas; menü yalnız
  kolaylık).
- [x] 13.2 Kullanıcı ekle/düzenle ekranı: ad, soyad, telefon, şifre, rol seçimi,
  panel izni kutucukları; rol seçince varsayılanlar işaretlensin.
- [x] 13.3 Kullanıcı listesi ve pasife alma.
- [x] 13.4 Admin ekranı: etkinlik kaydı, bağlanan adresler, çalışma süresi
  (yalnız admin).

## 14. Doğrulama ve kapanış

- [x] 14.1 `openspec validate 02-identity-access --strict` temiz geçsin.
- [x] 14.2 arch_test import testi identity modülünde katman ihlali bulmasın.
- [x] 14.3 Gelişim aşaması kaydını yaz (`docs/03-development-stages/`).

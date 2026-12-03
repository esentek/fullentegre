# Design

## Context

Altyapı hazır (`01-foundation`): config, log, veritabanı havuzu, migration
koşucusu, HTTP sunucusu, panik koruması. Henüz hiçbir iş modülü yok; `modules/`
boş. Bu, ilk modül.

Kimlik ve oturum kuralları ADR-0036 Bölüm A'da bağlayıcı olarak yazılı:
pbkdf2 şifre özütleme (ADR-0022), kısa access + refresh jetonu, çıkışta gerçek
iptal, giriş hız sınırı, yetkinin her uçta sunucuda kontrolü. ADR-0036 iki şeyi
"koda bırakılan" diye işaretlemiş: jeton iptal listesinin nerede tutulacağı ve
backend'in dışa açılma yöntemi. Birincisi burada kararlaştırılır.

Yetkilendirme modelinin kendisi (rol/izin ayrımı, panel seviyesi, rol seti) bir
mimari karardır ve ADR-0036'da yok. Bu design.md o modeli **kodda nasıl temsil
edeceğimizi** anlatır; modelin gerekçesi ayrı bir ADR'ye (ADR-0038, Yetkilendirme
modeli) yazılacak. Proje kuralı gereği mimari karar design.md'de değil ADR'de
yaşar.

## Goals / Non-Goals

**Goals:**

- `modules/identity/` modülünü ADR-0004/0005'e uygun kurmak.
- Giriş, jeton üretimi, sessiz yenileme, çıkış+iptal akışını kurmak.
- `authMiddleware` + `requirePerm` zincirini kurmak; sonraki modüller kullansın.
- Panel seviyesi yetkiyi, rol varsayılanı + kullanıcı başına izin olarak temsil
  etmek.
- Kullanıcı/rol yönetimi ve admin etkinlik görünümü uçlarını tanımlamak.
- İlk kurulum admin akışını açılış sürecine bağlamak.

**Non-Goals:**

- İşlem seviyesi izin (sipariş sil / fiyat değiştir gibi). Panel seviyesinde
  kalıyoruz.
- Satıcı erişim seviyeleri (ADR-0036'daki "üç erişim seviyesi"). O, satıcı
  verisi eksenidir; bu context uygulama kullanıcısı eksenidir. Ayrı.
- Web (React) ve mobil (Flutter) istemci. Şimdilik yalnız Qt masaüstü (ADR-0032).
- Şifre sıfırlama e-postası, çok faktörlü kimlik doğrulama. Sonraya.
- Yetkilendirme modelinin gerekçe ADR'si (ADR-0038); ayrı adım.

## Decisions

### 1 · Identity ayrı bir modül

Yerleşim ADR-0004:

```
modules/identity/
  module.go                      COMPOSITION — dışa açık tek yüz
  internal/
    api/                         DRIVING ADAPTER — HTTP handler, DTO, doğrulama
    application/                 INBOUND/OUTBOUND PORT + servis
    domain/                      DOMAIN — User, Role, izin kuralları
    infrastructure/              DRIVEN ADAPTER — postgres, pbkdf2, iptal deposu
  migrations/                    identity şeması tabloları (ADR-0017)
```

**Neden pkg/ değil:** Burada kullanıcı, rol ve izin diye iş kavramları ve bunlara
ait kurallar var; bu bir domain, altyapı değil. pkg/ paylaşılan teknik yardımcıya
ayrılır.

### 2 · Jeton doğrulama paylaşımlı, üretim identity'de

`pkg/token/` yalnız jetonu üretir ve doğrular (imza + süre), durumsuz,
`golang-jwt/jwt/v5` ile (yalnız HS256; ADR-0039). Üretimi identity modülü
(giriş) çağırır. Doğrulamayı `authMiddleware` çağırır.

**Neden hepsi identity modülünde değil:** Her korunan uç jetonu doğrulamak
zorunda; doğrulama identity'ye bağımlı olursa her modül identity'yi import eder.
Doğrulama durumsuz olduğu için paylaşılan pkg/'de durur, kimseye bağımlı değil.

### 3 · Access jetonu yalnız kimlik ve rol taşır, izinleri taşımaz

Access jetonu içeriği: `sub` (kullanıcı id), `role`, `jti` (jeton no), `iat`,
`exp`. Refresh jetonu: `sub`, `jti`, `iat`, `exp`, `type=refresh`.

Panel izinleri jetona konmaz; `requirePerm` gerektiğinde identity'den okur.

**Neden izinler jetona konmuyor:** Jetona koysak, admin bir kullanıcının iznini
değiştirdiğinde değişiklik ancak jeton yenilenince (15 dk) geçerli olurdu.
Spec "sonraki istekleri yeni izinlere göre değerlendirilir" diyor; bunun için
izin anlık okunmalı. Rol jetonda kalır çünkü admin muafiyeti (hızlı yol) için
veritabanına gitmeden karar verilebilsin.

### 4 · İzin kontrolü identity kapısından (gateway)

`requirePerm("panel.siparisler")` admin değilse identity modülünün gateway
metodunu çağırır (ADR-0012); o da kullanıcının etkin panel izinlerini okur.

**Neden her modül kendi okumuyor:** ADR-0016 şema ayrımı — identity izin
verisinin tek sahibi, başka modül onun tablosunu okumaz. İleride sık okuma
sorun olursa bellek önbelleği eklenir; şimdilik erken iyileştirme yapılmıyor.

### 5 · Jeton iptal listesi identity şemasında bir tablo

Çıkışta jetonun `jti`'si `revoked_tokens` tablosuna yazılır (süresi dolunca
temizlenir). `authMiddleware` doğrulamadan sonra bu tabloyu kontrol eder.

**Neden bellekte değil:** Uygulama yeniden başlayınca bellekteki iptal listesi
silinir ve çıkış yapılmış jeton tekrar geçerli olurdu. **Neden Redis değil:**
Tek kurulum, tek binary; ayrı bir servis bağımlılığı eklemek orantısız. Jeton
ömrü zaten kısa, tablo küçük kalır.

### 6 · Şifre pbkdf2-sha256, kullanıcı başına tuz

Her kullanıcının ayrı tuzu var; saklanan değer tuz + özüt + tur sayısı.
Doğrulama sabit zamanlı karşılaştırmayla (`crypto/subtle`).

**Neden argon2id / bcrypt değil:** ADR-0022 güvenlik için yalnız Go standart
kütüphanesine izin veriyor; `crypto/pbkdf2` standartta var, argon2id yok.

### 7 · Roller kodda sabit, izinler kullanıcı başına tabloda

Roller (admin, yönetici, depo, kargo/hazırlama, pazaryeri) kodda tanımlı; her
rolün varsayılan panel izni kümesi de kodda. Kullanıcı oluşturulurken seçilen
rolün varsayılanı `user_permissions` tablosuna yazılır, admin elle değiştirebilir.

**Neden roller de tabloda değil:** Roller sabit ve kod davranışı taşıyor (admin
muafiyeti bir karşılaştırma). Tabloya alıp "rol ekle/sil" özelliği getirmek
istenmeyen karmaşıklık; kullanıcının kendi istediği de buydu. İzinler kullanıcı
başına değiştiği için tabloda.

### 8 · Panel izin anahtarları bounded context'lere karşılık gelir

İzin anahtarları panellerle birebir: `panel.siparisler`, `panel.musteri`,
`panel.urun`, `panel.ilanlar`, `panel.marka`, `panel.ayarlar`, `panel.admin`.
Anlık sipariş ekranının anahtarı yok — açık uç.

**Neden serbest metin değil:** Anahtarlar sabit bir listeden gelmezse yazım
hatası sessizce yetki boşluğu açar; liste kodda sabitlenir.

### 9 · Middleware composition katmanında

`authMiddleware` ve `requirePerm` HTTP kurulumunda (composition) yaşar; identity
modülünün gateway'ini kullanır. Korunan uçlar bu ikisinden geçer, açık uçlar
geçmez.

### İstek akışı

```mermaid
flowchart TD
    A[İstek + Bearer jeton] --> B{Açık uç mu?}
    B -->|evet| H[Handler]
    B -->|hayır| C[authMiddleware]
    C --> D{Jeton geçerli ve iptal değil mi?}
    D -->|hayır| E[401]
    D -->|evet| F[requirePerm]
    F --> G{Admin mi ya da panel izni var mı?}
    G -->|hayır| I[403]
    G -->|evet| H[Handler]
```

### Veritabanı tabloları (identity şeması)

```
users             id, first_name, last_name, password_hash, salt,
                  role, is_active, created_at   · unique(first_name,last_name)
user_permissions  user_id, permission_key
revoked_tokens    jti, expires_at
login_attempts    account, attempted_at, succeeded   · hız sınırı ve kilit
activity_log      at, actor_id, action, detail        · admin görünümü
```

## Risks / Trade-offs

- **İzin her istekte okunuyor:** Admin olmayan her korunan istek identity'ye bir
  izin sorgusu yapıyor. Tek kurulumda yük düşük; sorun olursa bellek önbelleği
  eklenir. Erken iyileştirme yapılmadı.
- **Ad-soyad ile giriş:** Ad-soyad çifti benzersiz olmak zorunda; aynı isimli iki
  kişi eklenemiyor. Küçük firmada kabul edilebilir; büyürse telefon alanı girişe
  eklenir (ADR-0036 listesine yeni yüzey olarak girer).
- **Jeton iptal tablosu büyümesi:** Her çıkış bir satır yazıyor. Süresi dolan
  satırların düzenli temizlenmesi gerekir; temizlik görevi tasks'ta ayrı madde.
- **JWT kütüphane bağımlılığı:** JWT `golang-jwt` ile (ADR-0039); açık çıkınca
  güncellemesi `govulncheck` ile takip edilir. Şifre özütü (pbkdf2) hâlâ elle
  (stdlib); uç durumları testle karşılanır.
- **Model ADR'si önkoşul:** ADR-0038 yazılmadan implementasyona başlanmaz;
  başlanırsa model yazısız kalır ve proje kuralı ihlal edilir.

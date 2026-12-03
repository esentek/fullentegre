# ADR-0039 — Kütüphane güvenilirlik ölçütü

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-01
- **Karar sahibi:** Yazılım geliştirici ve Claude
- **Karar türü:** teknik tercih
- **İlgili:** [ADR-0003](0003-go-ve-fiber.md), [ADR-0022](0022-kimlik-bilgisi.md), [ADR-0030](0030-derleme-ci.md), [ADR-0036](0036-guvenlik-tabani.md)

## Bağlam

Önceki kural ([ADR-0022](0022-kimlik-bilgisi.md), [ADR-0036](0036-guvenlik-tabani.md)):
güvenlik ve şifreleme yalnız Go standart kütüphanesiyle yapılır; bu alanda üçüncü
parti kütüphane yasak.

Bu kural fazla dar yazılmış. Asıl niyet "güvenlikte stdlib" değildi; niyet
**kaynağı belirsiz, az kullanılan, denenmemiş kütüphaneleri projeye sokmamaktı.**
Kural ölçütü yanlış yere koymuş: ayırt edici olarak *alanı* (güvenlik mi değil mi)
almış, oysa asıl ölçüt kütüphanenin *güvenilirliği*.

Somut sorun JWT'de çıktı. Kural, olgun ve yaygın `golang-jwt/jwt` kütüphanesini
yasaklayıp JWT imzalama/doğrulamayı elle yazdırıyor. Elle yazılan güvenlik
kodunun kendi riski var: topluluk incelemesi yok, açıklar yalnızca
keşfedilmediği için "yok" görünüyor. golang-jwt'yi MinIO, Rancher, Google Cloud
SDK gibi projeler üretimde kullanıyor; açıkları (ör. CVE-2025-30204) bulunup
yamanıyor.

## Karar

**Kütüphane seçiminin ölçütü alan değil, güvenilirliktir.**

Bir kütüphane şu üçünü karşılıyorsa projenin her yerinde — güvenlik dahil —
kullanılabilir:

```
1  Kaynağı belli    bilinen bir bakımcı ya da kuruluş
2  Yaygın           üretimde, tanınmış projelerde kullanılıyor
3  Bakımlı          açıkları takip ediliyor ve yamanıyor
```

İki sınır:

- **stdlib hâlâ tercih edilir.** Bir iş için standart kütüphane en iyi araçsa
  (ör. AES-256-GCM için `crypto/aes`) kütüphane eklenmez. Olgun bir kütüphane
  güvenlikte de *kabul edilebilir*, ama *zorunlu* değil — çalışan stdlib kodu
  kütüphane uğruna bozulmaz.
- **Kaynağı belirsiz, az kullanılan, bakımı şüpheli kütüphaneler reddedilir** —
  her alanda, yalnız güvenlikte değil.

Somut sonuçlar:

```
JWT             golang-jwt/jwt/v5 kullanılır (elle yazım bırakıldı)
Şifre özütü     crypto/pbkdf2 (stdlib) kalır — çalışıyor, değiştirilmez
API şifreleme   crypto/aes AES-256-GCM (stdlib) kalır — en doğru araç
```

Bu ADR, [ADR-0022](0022-kimlik-bilgisi.md) ve
[ADR-0036](0036-guvenlik-tabani.md)'nın "güvenlikte yalnız stdlib" maddesini bu
ölçütle değiştirir. O ADR'lerin geri kalanı (`.env` sırları, AES-256-GCM,
pbkdf2, kayıt sahipliği, 28 kuralın diğerleri) yürürlüktedir.

## Neden diğerleri değil

### Eski "güvenlikte yalnız stdlib" kuralı

Niyeti doğruydu — tedarik zinciri riskini güvenlik alanında sıfırlamak. Ama fazla
keskin: herkesin kullandığı, test edilmiş `golang-jwt` gibi bir kütüphaneyi de
yasaklıyor ve güvenlik-kritik kodu elle yazdırıyor. Elle yazımın riski,
kütüphanenin tedarik zinciri riskinden küçük değil.

### Her kütüphaneyi serbest bırakmak

Ölçütsüz serbestlik. Kaynağı belirsiz, az indirilen bir paket bağımlılık ağacına
girdiğinde tedarik zinciri saldırısının kapısı açılıyor. Reddedilen tam olarak
bu; kural güvenilirliği zorunlu kılıyor.

### Hiç üçüncü parti kütüphane kullanmamak

Tüm projeyi stdlib'e sıkıştırmak gerçekçi değil ve zaten yapılmıyor: Fiber, pgx,
zap gibi olgun kütüphaneler ([ADR-0003](0003-go-ve-fiber.md)) baştan kabul
edilmişti. Bu ADR güvenlik alanını da aynı ölçüte bağlayarak tutarlılığı
kuruyor.

## Sonuçlar

**İyi yönü**

- Güvenlik-kritik JWT kodu olgun bir kütüphaneye devredildi; algoritma karışması
  gibi uç durumlar bizde değil, toplulukta test edilmiş.
- Kural tutarlı: her alanda aynı ölçüt (güvenilirlik). Güvenlik için ayrı,
  açıklanması güç bir istisna yok.

**Bedeli**

- golang-jwt bir güvenlik bağımlılığı; açık çıkınca güncelleme takip edilmek
  zorunda. `govulncheck` CI'da bunu yakalıyor
  ([ADR-0030](0030-derleme-ci.md), [ADR-0036](0036-guvenlik-tabani.md) kural 25).
- "Güvenilir" ölçütü yargı gerektiriyor; sınırdaki bir kütüphane için tek tek
  karar vermek gerekiyor.

**Koda bırakılan**

- golang-jwt doğrulamada yalnız `HS256` kabul edecek biçimde yapılandırılır;
  başka algoritma taşıyan jeton reddedilir (algoritma karışması savunması).

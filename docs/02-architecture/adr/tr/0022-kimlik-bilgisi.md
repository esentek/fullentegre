# ADR-0022 — Kimlik bilgisi saklama

- **Durum:** Kabul edildi
- **Tarih:** 2026-11-29
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0028](0028-yapilandirma.md), [ADR-0031](0031-yedekleme.md), [ADR-0036](0036-guvenlik-tabani.md)

## Bağlam

Domain vizyonunun yedinci ilkesi: *"Kimlik bilgileri (API anahtarı, şifre)
hiçbir belgeye, koda ya da kayda yazılmaz."*

Ama sistem Trendyol'a istek atabilmek için o anahtarı bir yerde tutmak zorunda.
İlke ile ihtiyaç arasında çözülmesi gereken bir çelişki var.

İkinci zorluk ölçekte: her satıcı × pazaryeri çifti için ayrı anahtar var ve
bunlar panelden giriliyor. Yarın yeni bir satıcı eklenince bir dosyaya elle
satır eklemek çalışmıyor.

Dikkat edilmesi gereken bir tuzak var: "şimdilik düz metin yazalım, sonra
şifreleriz" yaklaşımı. Sonra gelmiyor, çünkü düz metin çalışıyor ve bir şey
bozulmuyor. Şifreleme baştan konmazsa hiç konmuyor.

## Karar

Üç yer, üç farklı sorumluluk:

```
.env    kurulumda bir kez yazılan, satıcı-bağımsız şeyler:
           DB_PASSWORD · JWT_SECRET · SMTP şifresi
           SIFRELEME_ANAHTARI              <-- yeni

DB      satıcı × pazaryeri anahtarları, panelden girilir,
        SIFRELEME_ANAHTARI ile AES-256-GCM şifreli yazılır

kod     hiçbir anahtar yok. Tek satır bile.
```

`.env` çalışma anında okunuyor, derlemeye girmiyor. `.gitignore`'da; yanında
`.env.example` durur, içinde yalnız anahtar adları, değerler boş.

### Şifreleme

Tamamen Go standart kütüphanesiyle. Bu konuda üçüncü parti kütüphane
kullanılmaz:

| İş | Paket |
|---|---|
| Şifreleme | `crypto/aes` + `crypto/cipher` + `crypto/rand` (AES-256-GCM) |
| Şifre özeti | `crypto/pbkdf2` + `crypto/sha256` (Go 1.24'te standart kütüphaneye girdi) |
| JWT imzalama ve doğrulama | `crypto/hmac` + `crypto/sha256` + `encoding/base64` (HS256, ~80 satır) |
| Sabit zamanlı karşılaştırma | `crypto/subtle` |
| Kimlik üretimi | `crypto/rand` |

Kullanım:

```go
// panelden "apiKey: ABC123" geldi, DB'ye yazılırken
sifreli, err := crypto.Sifrele(anaAnahtar, "ABC123")

// Trendyol'a istek atarken, DB'den okuyup
acik, err := crypto.Coz(anaAnahtar, sifreli)
```

JWT doğrulamada yalnız `HS256` kabul edilir; başlıkta başka bir algoritma
yazıyorsa jeton reddedilir. Karşılaştırma `hmac.Equal` ile yapılır.

## Neden diğerleri değil

### Düz metin

Koruma yalnızca "veritabanı sunucusuna kimse erişemiyor" varsayımına dayanıyor.
Yedek dosyası bir yere kopyalandığında ([ADR-0031](0031-yedekleme.md)) tüm
pazaryeri hesapları dışarı çıkıyor. Yedek dosyası tanımı gereği ofis dışına
götürülüyor, dolayısıyla bu varsayım yedekleme kararıyla doğrudan çelişiyor.

### Her satıcının anahtarını `.env`'e yazmak

Küçük projelerde yaygın yol. Burada çalışmıyor: anahtarlar panelden giriliyor ve
satıcı sayısı değişken. Yeni satıcı eklendiğinde dosyaya elle satır eklemek ve
uygulamayı yeniden başlatmak gerekiyor.

### İşletim sisteminin kimlik kasası (Windows Credential Manager, DPAPI)

Ana anahtarı dosyada tutmaktan daha güvenli. Bedeli: işletim sistemine bağımlı
kod, ve kasaya erişim uygulamanın çalıştığı kullanıcı hesabına bağlı. Masaüstü
istemcide bu yöntem kullanılıyor
([ADR-0036](0036-guvenlik-tabani.md), 21. kural) ama sunucu tarafında `.env`
yeterli: aynı makinede çalışan bir saldırgan her iki durumda da erişebiliyor.

### Harici sır yöneticisi (HashiCorp Vault, AWS Secrets Manager)

Doğru çözüm, yanlış ölçek. Tek ofis bilgisayarında Vault kurmak ve işletmek,
koruduğu şeyden daha fazla risk getiriyor — Vault'un kendisi de yedeklenmek ve
açılışta kilidi açılmak zorunda.

### `golang.org/x/crypto/argon2` ile şifre özeti

Argon2id, PBKDF2'den daha güçlü bir şifre özeti algoritması. Ama
`golang.org/x/crypto` standart kütüphane değil, Go ekibinin genişletme deposu.
Go 1.24 `crypto/pbkdf2`'yi standart kütüphaneye aldığı için güvenlik tarafında
sıfır dış bağımlılık mümkün hale geldi; bu, Argon2'nin marjinal üstünlüğünden
önemli görüldü.

## Sonuçlar

**İyi yönü**

- Veritabanı yedeği bir USB'ye kopyalanıp kaybolsa içindeki şifreli metin
  hiçbir şey ifade etmiyor. Ana anahtar `.env`'de ve yedeğe girmiyor.
- Güvenlik tarafında dış bağımlılık yok; tedarik zinciri riski bu alanda sıfır.
- İlke 7 sağlanıyor: kodda, belgede ve commit'te anahtar yok. Kayıtta şifreli
  metin var, anahtarın kendisi değil.

**Bedeli**

- `SIFRELEME_ANAHTARI` kaybolursa bütün pazaryeri bilgileri yeniden girilmek
  zorunda. Anahtarın kendisinin yedeklenmesi kullanıcının sorumluluğunda ve bunu
  zorlayan bir mekanizma yok.
- Her okuma bir çözme işlemi; ihmal edilebilir ama ücretsiz değil.
- JWT'nin elle yazılması, hazır kütüphanenin test edilmiş uç durumlarını
  üstlenmek demek. Yalnız `HS256` desteklenerek yüzey küçültülüyor.
- Şifreli alan üzerinde `SELECT ... WHERE credentials LIKE ...` yapılamıyor;
  arama ihtiyacı doğarsa ayrı bir çözüm gerekiyor.

**Koda bırakılan**

- Ana anahtarın değiştirilmesi (key rotation) gerektiğinde mevcut kayıtların
  yeniden şifrelenmesi için bir bakım işi yazılacak. İlk sürümde yok.

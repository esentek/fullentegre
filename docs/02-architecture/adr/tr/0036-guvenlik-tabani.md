# ADR-0036 — Güvenlik tabanı

- **Durum:** Kabul edildi
- **Tarih:** 2026-11-29
- **Karar sahibi:** Yazılım geliştirici ve Claude
- **Karar türü:** iş gereksinimi (kural listesi teknik tercih)
- **İlgili:** [ADR-0016](0016-veritabani.md), [ADR-0022](0022-kimlik-bilgisi.md), [ADR-0024](0024-hata-yonetimi.md), [ADR-0030](0030-derleme-ci.md), [ADR-0031](0031-yedekleme.md), [ADR-0039](0039-kutuphane-guvenilirlik-olcutu.md)
- **Sonraki karar:** §10 (kayıt sahipliği) **yürürlüktedir ve düşmemiştir.**
  O maddedeki "satıcı kimliği" ifadesinin katalog kayıtlarında ne anlama
  geldiği [ADR-0048](0048-katalog-firmanin-ilan-saticinin.md)'de yazıldı:
  katalogda filtre **firma** kimliğidir, ilan ve siparişte **satıcı**
  kimliğidir. Bu ADR'nin gövdesi değişmedi; 28 kuralın tamamı geçerli.
  Ayrıca güvenlikte yalnız standart kütüphane kuralı
  [ADR-0039](0039-kutuphane-guvenilirlik-olcutu.md) ile genişledi.

## Bağlam

Uygulama satılacak bir ürün. İçinde satıcıların pazaryeri API anahtarları,
müşteri bilgileri ve fatura kayıtları var.

Kapsam uçtan uca tutuldu: arayüzden arka uca, veritabanından yedeğe kadar
canlıya çıkan bir uygulamanın dokunduğu her yüzey ele alındı.

SQL injection bilinen ve kolay kapatılan bir yüzey. Ama çok satıcılı bir
sistemde daha sık ihlal edilen ve sonucu daha ağır olan başka bir yüzey var:
bir satıcının başka satıcının verisine erişebilmesi. Liste bu yüzden SQL ile
sınırlı kalmıyor, kimlikten taşımaya ve arayüze kadar uzanıyor.

## Karar

Altı katman, 28 kural.

### A — Kimlik ve oturum

```
 1  şifre argon2id yerine crypto/pbkdf2 ile özetlenir
    ([ADR-0022](0022-kimlik-bilgisi.md)). Düz metin, md5, sha1 YASAK.
 2  JWT kısa ömürlü (15 dk) + yenileme jetonu. İmza anahtarı .env'de.
 3  Çıkış yapınca jeton gerçekten geçersiz olur (iptal listesi).
 4  Giriş denemesine hız sınırı + geçici hesap kilidi (kaba kuvvet).
 5  Üç erişim seviyesi HER uçta sunucuda kontrol edilir.
```

5. kural: arayüzde düğmeyi gizlemek yetmiyor. İstemci kodu değiştirilebiliyor,
yetki kontrolü sunucuda olmak zorunda.

### B — Taşıma

```
 6  HTTPS/TLS. Masaüstü ile arka uç arasında da.
 7  Sertifika doğrulaması kapatılmaz. InsecureSkipVerify YASAK.
```

### C — Backend ve API

```
 8  SQL her zaman $1,$2. ORDER BY gibi parametre alamayan yerlerde
    switch + beyaz liste. Girdi sorgu metnine ASLA birleşmez.
 9  Girdi doğrulama api/ DTO'sunda ([ADR-0025](0025-dogrulama.md)).
10  KAYIT SAHİPLİĞİ: her sorguda satıcı kimliği filtresi.
    "id=5'i getir" değil, "bu satıcının id=5'ini getir".
11  İstek gövdesi boyut sınırı (bellek tüketme saldırısı).
12  Dış uçlarda hız sınırı.
13  CORS yalnız bilinen köken. "*" YASAK.
14  Güvenlik başlıkları: CSP, X-Content-Type-Options, X-Frame-Options.
15  Hata cevabında SQL metni, dosya yolu, yığın izi YOK
    ([ADR-0024](0024-hata-yonetimi.md)).
16  Dosya yüklemede tip ve boyut kontrolü; dosya adını BİZ üretiriz.
```

**10. kural bu listenin en kritik maddesi.** SQL injection'dan çok daha sık
görülüyor: çok satıcılı bir sistemde satıcı A, URL'deki kimliği değiştirip satıcı
B'nin siparişini görüyor. Buna yetkisiz kayıt erişimi deniyor.

Önlemi tek: sorgu hiçbir zaman yalnız `id` ile çalışmıyor, her zaman satıcı
kimliğiyle birlikte çalışıyor. Bu repository seviyesinde zorlanıyor — satıcı
kimliği almayan bir sorgu fonksiyonu yazılmıyor
([ADR-0009](0009-aggregate.md), [ADR-0016](0016-veritabani.md)).

16. kuralda dosya adının bizim üretilmesi, yol kaçışını (`../../`) imkânsız
kılıyor.

### D — Arayüz (React, Qt, Flutter)

```
17  dangerouslySetInnerHTML YASAK — React'in kendi kaçışı kullanılır (XSS).
18  Jeton localStorage'da DEĞİL; httpOnly cookie ya da bellekte.
19  Cookie kullanılırsa SameSite=Strict + CSRF jetonu.
20  Hiçbir sır frontend paketine girmez — orada her şey görülüyor.
21  Masaüstünde jeton işletim sistemi kasasında (Windows Credential Manager).
```

### E — Veritabanı

```
22  Uygulamanın DB kullanıcısı kısıtlı yetkili. SUPERUSER değil.
23  Postgres yalnız localhost dinler, dışa kapalı.
24  Credential şifreli ([ADR-0022](0022-kimlik-bilgisi.md)),
    yedek şifreli ([ADR-0031](0031-yedekleme.md)).
```

### F — İşletim

```
25  govulncheck CI'da; açıklı kütüphane varsa derleme kırmızı
    ([ADR-0030](0030-derleme-ci.md)).
26  Sır loglanmaz; maskelenir ([ADR-0026](0026-gozlemlenebilirlik.md)).
27  Başarısız girişler kayda yazılır.
28  .env repoda yok, dosya izinleri kısıtlı.
```

### Makine tarafından zorlanan kurallar

1, 5, 8 ve 25 insan dikkatine bırakılmıyor:

```
golangci-lint (gosec)   InsecureSkipVerify, zayıf rastgele sayı üreteci,
                        SQL birleştirme kalıpları
govulncheck             bilinen açıklı kütüphane
import testi            güvenlik kütüphanelerinin katman sızması
```

Gerisi yazılı kural ve kod incelemesi.

### Kütüphane kuralı

Kütüphane seçiminin ölçütü alan değil güvenilirliktir
([ADR-0039](0039-kutuphane-guvenilirlik-olcutu.md)): kaynağı belli, yaygın ve
bakımlı bir kütüphane güvenlikte de kullanılabilir; kaynağı belirsiz, denenmemiş
kütüphane her alanda reddedilir. Şifreleme ve şifre özütü için stdlib en doğru
araç olduğundan orada kalır (`crypto/aes`, `crypto/pbkdf2`); JWT için olgun bir
kütüphane kullanılır (`golang-jwt`). Paket listesi
[ADR-0022](0022-kimlik-bilgisi.md) içinde.

Diğer alanlarda hazır kütüphane serbest ([ADR-0003](0003-go-ve-fiber.md)).

## Neden diğerleri değil

### Yalnız SQL injection'a odaklanmak

En bilinen açık ve parametreli sorgu kuralıyla tamamen kapanıyor. Ama 10. kural
(kayıt sahipliği) pratikte daha sık ihlal ediliyor ve çok satıcılı bir sistemde
sonucu daha ağır: bir satıcı başka satıcının siparişini görüyor. Listenin
genişletilme gerekçesi bu.

### Güvenliği gizliliğe dayandırmak

"Uçları kimse bilmesin" varsayımı. `openapi.yaml` yayınlandığında
([ADR-0035](0035-api-sozlesmesi.md)) bu varsayım çöküyor. 5. ve 10. kurallar
gizliliğe bağımlı olmayan koruma sağlıyor: saldırgan ucu bilse de yetkisi yoksa
giremiyor.

### Yetki kontrolünü arayüzde yapmak

Düğmeyi gizlemek. İstemci kodu değiştirilebiliyor; en yaygın güvenlik hatası bu.
5. kural bunu kapatıyor.

### Hazır bir güvenlik çerçevesi (Casbin gibi yetki kütüphanesi)

Üç erişim seviyesi için kural motoru fazla. Rol kontrolü basit bir karşılaştırma;
kütüphane karmaşıklık getiriyor ve yanlış yapılandırıldığında sessizce her şeye
izin veriyor.

### Sızma testi hizmeti ya da güvenlik denetimi

Doğru ama bu aşamada orantısız. Liste yazılı hale getirildiği için ileride bir
denetim yapılırsa karşılaştırılacak bir temel var.

## Sonuçlar

**İyi yönü**

- Kurallar yazılı; kod incelemesinde karşılaştırılacak bir liste var.
- Dördü otomatik zorlanıyor, insan dikkatine kalmıyor.
- Güvenlik tarafında dış bağımlılık yok; tedarik zinciri riski bu alanda sıfır.
- Her kural bir ADR'ye bağlı; "niçin böyle" sorusunun cevabı var.

**Bedeli**

- 28 kuralın çoğu kod incelemesine dayanıyor. Tek geliştiricili bir projede kod
  incelemesi kendi kendine yapılıyor ve bu zayıf bir güvence.
- 10. kural her repository metoduna satıcı kimliği parametresi ekliyor; imzalar
  uzuyor ve raporlama sorgularında fazladan koşul taşınıyor.
- JWT olgun bir kütüphaneye verildi ([ADR-0039](0039-kutuphane-guvenilirlik-olcutu.md));
  karşılığında bir güvenlik bağımlılığı geldi, güncellemesi `govulncheck` ile
  takip ediliyor. Şifreleme ve şifre özütü hâlâ elle (stdlib), uç durumları
  testle karşılanıyor.
- Liste tamamlanmış değil. Yeni bir saldırı yüzeyi (mobil istemcinin dışa açık
  adres ihtiyacı, [ADR-0034](0034-flutter-mobil.md)) eklendiğinde bu ADR
  güncellenmek zorunda.

**Koda bırakılan**

- Jeton iptal listesinin nerede tutulacağı (bellekte, DB'de, ya da jeton ömrünü
  kısa tutup iptal listesini atlamak).
- Arka ucun dışa açılması gerektiğinde (mobil istemci) hangi yöntemin
  kullanılacağı ve bunun bu listeye ne ekleyeceği.

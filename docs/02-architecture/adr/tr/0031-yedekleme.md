# ADR-0031 — Yedekleme

- **Durum:** Kabul edildi
- **Tarih:** 2026-11-29
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0016](0016-veritabani.md), [ADR-0022](0022-kimlik-bilgisi.md)

## Bağlam

Uygulama tek bir ofis bilgisayarında çalışıyor. O bilgisayardaki veritabanında
şunlar var:

```
tüm siparişler · müşteri bilgileri · ürün kataloğu
pazaryeri API anahtarları · fatura kayıtları
```

Ve o bilgisayara şunlar olabilir: disk bozulur, fidye yazılımı şifreler,
çalınır, yanar, biri yanlışlıkla siler.

Bu, projenin en büyük tek riski. Mimarinin ne kadar düzgün olduğunun önemi yok;
disk ölünce her şey gidiyor.

PostgreSQL'in hazır aracı var: `pg_dump` tüm veritabanını tek dosyaya yazıyor.

Bilinmesi gereken bir kural daha var: **test edilmemiş yedek, yedek değildir.**
Aylarca yedek alınıp ihtiyaç anında dosyanın bozuk olduğunun anlaşılması yaygın
bir durum.

## Karar

```
1  Panelde hatırlatma:  "Son yedek 7 gün önce alındı.  [Yedek Al]"
2  Düğmeye basılır  ->  şifreli yedek dosyası üretilir
                        kaydet penceresi açılır, kullanıcı harici diske koyar
3  Sistem son yedek zamanını kaydeder, hatırlatmayı ona göre yapar
```

**Dosya şifreli.** İçinde pazaryeri API anahtarları var
([ADR-0022](0022-kimlik-bilgisi.md)); şifreleme aynı standart kütüphane
yöntemiyle yapılıyor.

**Üretildikten sonra okunabilirlik kontrolü.** `pg_restore --list` ile dosyanın
sağlam olduğu doğrulanıyor. Bozuk dosya üretilmişse o anda söyleniyor, altı ay
sonra değil. Bu tam bir geri yükleme denemesi değil, yalnız bütünlük kontrolü.

**Yok:** gece otomatik yedek, harici disk algılama, otomatik kopyalama, bulut.

## Neden diğerleri değil

### Bulut depolama (Google Drive, Dropbox, S3)

Önerilen çözüm buydu. Otomatik, unutulmuyor, ofis dışında. Şifreli gittiği için
sağlayıcı içeriği göremiyor.

Reddedildi: aylık ücret ve verinin firma dışına çıkması istenmiyor. Yedek harici
bir diske alınacak.

### Gece otomatik yedek ve harici disk algılama

Daha önce önerilen hali: her gece yerel diske otomatik yedek, harici disk
takılıysa oraya kopyala, panelde "son harici yedek N gün önce" göstergesi.

Sadeleştirildi. Otomatik mekanizma, elle yapılan işe göre daha fazla kod ve daha
fazla sessiz başarısızlık yolu getiriyor; hatırlatma yeterli.

### Hiç yedekleme yapmamak

Tek disk, tek kopya. Bağlam bölümündeki beş senaryodan herhangi biri
gerçekleştiğinde kurtarma yolu yok.

### Sürekli arşivleme (PostgreSQL WAL archiving)

Herhangi bir ana geri dönmeyi sağlıyor (point-in-time recovery). Ofis
ortamında kurulum ve işletme yükü, koruduğu şeyden fazla; ayrıca arşiv dosyaları
yine bir yere kopyalanmak zorunda.

### Dosya sistemi anlık görüntüsü (snapshot)

Windows'ta gölge kopya hizmeti (VSS). PostgreSQL veri dizininin tutarlı bir
kopyasını almak için veritabanının o anda yazma yapmıyor olması gerekiyor;
`pg_dump` bu sorunu transaction tutarlılığıyla zaten çözüyor.

## Sonuçlar

**İyi yönü**

- Yedek dosyası şifreli; kaybolsa ya da yanlış ele geçse içeriği okunamıyor.
- Hatırlatma panelde; kullanıcı unutursa sistem söylüyor.
- Bozuk dosya üretildiği anda farkediliyor.
- Az kod, az sessiz başarısızlık yolu.

**Bedeli**

- Yedek alma kullanıcıya bağlı. Hatırlatmayı görmezden gelirse yedek yok ve
  sistem bunu zorlayamıyor.
- Harici disk sürekli takılı kalırsa fidye yazılımı onu da şifreliyor; aynı
  odadaki disk yangından da kurtulmuyor. Bu, yazılımın çözebileceği bir sorun
  değil.
- Şifreleme anahtarı (`SIFRELEME_ANAHTARI`) yedeğe girmiyor. Kaybolursa yedek
  açılamıyor. Anahtarın ayrı saklanması kullanıcının sorumluluğunda.
- Bütünlük kontrolü dosyanın okunabildiğini söylüyor, verinin doğru olduğunu
  değil. Gerçek geri yükleme denemesi yapılmıyor.

**Koda bırakılan**

- Hatırlatma eşiğinin kaç gün olacağı (7 gün varsayılan) ve kullanıcının bunu
  değiştirip değiştiremeyeceği.

# ADR-0007 — Zengin domain modeli

- **Durum:** Kabul edildi
- **Tarih:** 2026-11-29
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0008](0008-invariant-korumasi.md), [ADR-0009](0009-aggregate.md), [ADR-0025](0025-dogrulama.md)

## Bağlam

İki uçtan biri seçilmek zorunda.

```
ANEMIC MODEL    domain tipleri yalnız veri taşır
                bütün kural servis katmanında durur

ZENGİN MODEL    kural verinin yanında, davranış olarak durur
```

Bu uygulamanın domaini kural yoğun: stok eksiye düşmez, teslim edilmiş sipariş
iptal edilmez, fason kalem kendi reçetesini tüketir, iade stoğu geri ekler. Bu
kuralların nerede yaşayacağı mimarinin geri kalanını belirliyor.

## Karar

Zengin domain modeli. İş kuralı `domain/` içinde, aggregate ve value object
metotlarında yaşar.

Üç somut sonuç:

1. **Alanlar dışa kapalı.** Yapı dışından alan atanamaz.
2. **Yapıcı doğrular.** `New...()` geçersiz durumda `error` döner
   ([ADR-0008](0008-invariant-korumasi.md)).
3. **Durum değişimi metotla olur.** `o.Paketlendi()` gibi; dışarıdan
   `o.Durum = "paketlendi"` yazılamaz.

Para, barkod, sipariş kimliği gibi kavramlar `string` ya da `float64` değil,
kendi value object tipleri olur: `Para`, `Barkod`, `OrderID`. Bu tipler
`application/` komutlarında da kullanılır ([ADR-0025](0025-dogrulama.md)).

Application katmanı kural yazmaz, kuralı **çağırır**. Orkestrasyon ona ait:
repository'den yükle, domain metodunu çağır, kaydet, olayı yayınla.

## Neden diğerleri değil

### Anemic model, kural servis katmanında

En yaygın yaklaşım ve kısa vadede hızlı. İki sorunu var.

**Kural kopyalanıyor.** Aynı hesap birden fazla servise yazılıyor; biri
düzeltilince diğeri geride kalıyor. Fiyat hesabı buna açık bir örnek: toplu
yükleme yolu ile tek ürün güncelleme yolu aynı kuralı iki kez uygulamak zorunda.

**Geçersiz nesne oluşturulabiliyor.** Stoğu eksi olan bir kayıt bellekte
durabiliyor; kural yalnız "o servisten geçerse" uygulanıyor. Yeni bir çağrı yolu
(toplu içe alma, geri doldurma işi) açıldığında kural atlanıyor.

### Domain tiplerini doğrudan HTTP ve veritabanı tipi olarak kullanmak

Tek tip, az kod: domain struct'ına `json` ve veritabanı etiketleri eklenip her
yerde aynı tipin kullanılması.

`Para` gibi bir value object JSON'a doğrudan yazılamıyor; ayrıca API alan adı
değiştiğinde domain değişmek zorunda kalıyor. Bu yüzden ayrı DTO tutuluyor
([ADR-0025](0025-dogrulama.md)).

### Event sourcing

Aggregate durumunu olay geçmişinden kurmak; zengin modelin en uç biçimi.

Bu proje için gereksiz. Kullanıcıya gösterilen geçmiş iş verisi olarak zaten
tutuluyor ([ADR-0020](0020-urun-ve-ilan-gecmisi.md)), ama uygulamanın durumu
olaylardan yeniden kurulmuyor. Getirisi olmayan büyük bir karmaşıklık: her
sorgu için projeksiyon, olay sürümleme, anlık görüntü (snapshot) yönetimi.

## Sonuçlar

**İyi yönü**

- Geçersiz nesne oluşturulamıyor; kural tek yerde.
- İş kuralı testi veritabanı gerektirmiyor, saniyeler içinde binlercesi koşuyor
  ([ADR-0029](0029-test-stratejisi.md)).
- Kural okumak için tek dosya yeterli; servisleri taramak gerekmiyor.

**Bedeli**

- Her value object için yapıcı, doğrulama ve dönüşüm kodu yazılıyor.
- Veritabanından nesne kurmak için ayrı bir yol gerekiyor; yapıcı doğrulama
  yaptığı için kalıcı veriyi doğrudan alamıyor
  ([ADR-0008](0008-invariant-korumasi.md)).
- `domain/` ile `application/` arasında "bu kural hangisine ait" sorusu tekrar
  tekrar çıkıyor ve her seferinde muhakeme gerektiriyor.

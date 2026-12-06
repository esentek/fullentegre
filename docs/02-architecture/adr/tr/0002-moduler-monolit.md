# ADR-0002 — Modüler monolit

- **Durum:** Kabul edildi
- **Tarih:** 2026-11-29
- **Karar sahibi:** Yazılım geliştirici
- **Değişen madde:** Context sayısı on değil **dokuz** →
  [ADR-0041](0041-katalog-kalem-modeli.md). `Stok` ayrı bir context değil,
  `Katalog`un içinde. Aşağıdaki listede adı geçmeye devam ediyor; gövde
  düzeltilmiyor. **Bu ADR'nin kararı — tek binary, modüler monolit, mikroservis
  yok — yürürlüktedir.**
- **İlgili:** [ADR-0004](0004-modul-siniri.md), [ADR-0012](0012-gateway.md), [ADR-0016](0016-veritabani.md), [ADR-0041](0041-katalog-kalem-modeli.md)

## Bağlam

Uygulama on bounded context içeriyor: Hesap bağlantıları, Katalog, Listeleme,
Sipariş, Stok, Kargo, Stoksuz tedarik, İş ortakları, Faturalandırma, Kimlik.

Çalışma ortamı şöyle:

```
  Ofiste bir bilgisayar sunucu olarak ayrilir.
  Uygulama ve veritabani o makinede calisir.

  Ofisteki diger bilgisayarlar ve telefonlar ona baglanir:
     depo bilgisayari · muhasebe bilgisayari · patronun telefonu

  Ayni anda baglanan kullanici sayisi onlarca.
  Binlerce ya da yuz binlerce degil.
```

Her kurulum **tek bir firmaya** aittir. Yani uygulama bir firmaya kurulduğunda
yalnız o firmanın verisini tutar; iki firmanın verisi aynı kurulumda yan yana
bulunmaz. Her yeni müşteri için ayrı bir kurulum yapılır.

Bu üç şey — tek makine, onlarca kullanıcı, tek firma — kararın sınırlarını
çiziyor.

Soru şu: bu on context ayrı servisler mi olacak, yoksa tek uygulama içinde
modüller mi.

## Karar

Tek binary, tek veritabanı, modüler monolit. On context tek uygulama içinde modül
olarak yaşar. Modül sınırı iki yerden zorlanır: kodda import testiyle
([ADR-0004](0004-modul-siniri.md)), veritabanında şema ayrımıyla
([ADR-0016](0016-veritabani.md)).

Modüller arası senkron iletişim gateway üzerinden
([ADR-0012](0012-gateway.md)), asenkron iletişim outbox üzerinden
([ADR-0014](0014-outbox.md)) yürür. Hiçbir modül başka bir modülün tablosunu
okumaz.

## Neden diğerleri değil

### Mikroservis

Tek ofis bilgisayarında on ayrı süreç çalıştırmanın getirisi yok, götürüsü çok:
ağ üzerinden çağrı, dağıtık transaction, on ayrı dağıtım, servis keşfi, mesaj
kuyruğu altyapısı. Bu projenin ölçek sorunu bulunmuyor; mikroservisin çözdüğü
sorun burada mevcut değil.

Mikroservisin bu projede gerçek bir faydası olurdu: modül sınırını fiziksel
olarak zorlamak. Modüler monolit aynı etkiyi import testiyle çok daha ucuza
sağlıyor.

### Katmanlı monolit, modül ayrımı olmadan

Katmanlar var ama modül ayrımı yok: bütün context'ler aynı paket ağacında ve
aynı tabloları paylaşıyor.

Sorun şu: hangi kodun hangi veriden sorumlu olduğu belirsiz kalıyor. İki ayrı
akış aynı tabloya yazdığında kuralın hangisinde olduğu bilinmiyor, ve bir
context'in verisi başka bir context'in sorgusuyla okunduğunda bağımlılık
görünmez hale geliyor. Modül sınırı bu belirsizliği ortadan kaldırıyor.

## Sonuçlar

**İyi yönü**

- Tek dağıtım, tek log, tek veritabanı yedeği.
- Modüller arası çağrı derleme zamanında kontrol ediliyor; ağ hatası diye bir
  hata sınıfı yok.
- Bir modül ileride ayrı sürece taşınmak isterse sınır zaten çizili.

**Bedeli**

- Sınırı dil zorlamıyor. İmport testi olmasa modüller zamanla birbirine karışır.
- Tek süreç olduğu için bir modülün panik etmesi tüm uygulamayı düşürebilir.
  Outbox işçisi ve poller'lar bu yüzden `recover` ile sarılır.

**Koda bırakılan**

- Bir modül ayrı sürece taşınırsa o sınırda inbox gerekecek; tetikleyici
  [ADR-0019](0019-idempotency.md) içinde kayıtlı.

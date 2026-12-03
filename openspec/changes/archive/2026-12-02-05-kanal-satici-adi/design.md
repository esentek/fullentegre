# Design

## Context

`BusinessPartner` aggregate'i bugün dokuz alan taşıyor: unvan, vergi dairesi,
vergi numarası, yetkili kişi, telefon, e-posta, adres, rol, aktiflik. Kanal
mağaza adına dair hiçbir şey yok.

```
  modules/partners/internal/
    domain/business_partner.go      aggregate + NewBusinessPartner + Rehydrate
    application/port.go             BusinessPartnerRepository
    application/response.go         BusinessPartnerResponse
    application/command/            create · update · deactivate · delete
    application/query/              get_owner · get · list_customers
    infrastructure/business_partner_repository.go
    migrations/001_create_partners_schema.up.sql
```

Depoda zaten bir benzersizlik örneği var: `ExistsByTaxNumber` ve veritabanında
`uq_business_partners_tax_number`. Kanal satıcı adının benzersizliği aynı
kalıbı izleyebilir.

Tabloda `tax_number` kolonu benzersiz indeksle korunuyor ve boş değere izin
veriyor; PostgreSQL'de `NULL` değerler benzersiz indekste çakışmaz, bu yüzden
"boş bırakılabilir ama benzersiz" kuralı veritabanı tarafında doğrudan
karşılanıyor.

## Goals / Non-Goals

**Goals:**

- İş ortağı kaydı, kanallardaki mağaza adlarını birleştiren tek bir ad
  taşısın.
- Ad boş bırakılabilsin; mevcut kayıtlar güncellenebilir kalsın.
- Dolduruldu ise sistemde benzersiz olsun ve ihlal kullanıcıya anlaşılır
  biçimde bildirilsin.
- Üç formda aynı alan görünsün; davranış tek yerde tanımlı olsun.

**Non-Goals:**

- Sipariş panelinde gruplama. Bu değişiklik adı yalnız tutuyor.
- Kanal başına ayrı mağaza adı. Bu alan zaten onların birleştiricisi.
- Mevcut kayıtların otomatik doldurulması.
- Adın kanalda gerçekten var olduğunun doğrulanması. Pazaryeri API'si mağaza
  adını sorgulamaya elverişli bir uç sunmuyor; ad bizim sistemimizde
  tanımlanıyor.

## Decisions

### 1 · Alan iş ortağı kaydında, bağlantıda değil

`ChannelSellerName` `BusinessPartner` aggregate'ine giriyor;
`PlatformConnection` dokunulmuyor.

Gerekçe: alanın varlık sebebi kanalların farklı adlarını **birleştirmek**.
Kanal başına tutulsaydı birleştirilecek bir şey kalmazdı — zaten her kanalın
kendi adı pazaryerinin kendi panelinde duruyor.

**Neden diğerini seçmedik.** Bağlantı başına mağaza adı tutmak düşünüldü. O
zaman sipariş paneli gruplamayı neye göre yapacağını yine bilemezdi: üç
bağlantının üç farklı adı olurdu ve aralarındaki ilişkiyi kuran bir şey
olmazdı. İhtiyaç duyulursa ikisi birlikte de tutulabilir (üst ad + kanal
adı), ama üst ad olmadan kanal adı işe yaramıyor; bu yüzden önce o yazılıyor.

### 2 · Zorunlu değil, benzersiz

Alan boş bırakılabiliyor ama dolduruldu ise benzersiz.

```
  bos        -> serbest, birden fazla kayit bos olabilir
  dolu       -> sistemde tek olmak zorunda
```

Veritabanı tarafı: kolon `NULL` kabul ediyor ve üzerinde benzersiz indeks var.
PostgreSQL `NULL` değerleri benzersiz indekste çakıştırmadığı için ek bir
koşul yazmaya gerek kalmıyor. **Boş dize `NULL` olarak yazılıyor**: iki boş
dize çakışırdı, iki `NULL` çakışmaz.

Domain tarafı: `ExistsByChannelSellerName` port metodu, `ExistsByTaxNumber`
ile aynı kalıpta. Handler kaydetmeden önce soruyor ve çakışmada `Conflict`
dönüyor; veritabanı indeksi ikinci savunma hattı olarak kalıyor.

**Neden diğerini seçmedik.** Zorunlu yapmak düşünüldü. Reddedildi: mevcut iki
kayıt (firma ve bir müşteri) bu alan olmadan oluşturuldu; zorunlu olsaydı
güncelleme istekleri alan doldurulmadan reddedilirdi ve kullanıcı ilgisiz bir
alan yüzünden adres düzeltemezdi. Göç sırasında uydurma bir varsayılan atamak
ise daha kötü: ad benzersiz olduğu için uydurma değerler kalıcı çöp olurdu.

### 3 · Benzersizlik kontrolü güncellemede kendini saymıyor

Güncellemede kaydın kendi adı çakışma sayılmamalı: kullanıcı adres
değiştirirken adı aynı bırakıyor.

```
  ExistsByChannelSellerName(ctx, ad, haricTutulanID)
```

Port metodu hariç tutulacak kimliği alıyor. Oluşturmada boş geçiliyor,
güncellemede kaydın kendi kimliği.

**Neden diğerini seçmedik.** Önce kaydı okuyup "ad değişmiş mi" diye bakmak ve
değişmediyse kontrolü atlamak düşünüldü. Çalışır ama kural iki yere dağılıyor;
hariç tutma tek sorguda hallediyor.

### 4 · Boş dize ile NULL ayrımı tek yerde

Kullanıcı alanı boşaltabiliyor ve istemci boş dize gönderiyor. Depo katmanı
boş dizeyi `NULL` olarak yazıyor, `NULL`'u boş dize olarak okuyor.

Dönüşüm `infrastructure/` içinde; domain ve application boş dize görüyor.
Böylece `NULL` kavramı üst katmanlara sızmıyor.

**Neden diğerini seçmedik.** Domain'de `*string` kullanmak düşünüldü.
Reddedildi: aggregate'in diğer dokuz alanı düz `string` ve tek alanın
işaretçi olması okuyana "burada ne farklı?" sorusu sorduruyor — oysa fark
yalnız veritabanı temsilinde.

### 5 · Masaüstünde tek yerden tanımlı alan

Üç form da aynı bölüme (Kişisel Firma Bilgileri) aynı kutuyu koyuyor. Formlar
bugün ayrı ayrı kuruluyor; ortak bir yardımcı yok.

Alan, var olan `makeCell` yardımcısıyla ekleniyor; açıklama simgesi için
kutunun yanına bir düğme konuyor ve tıklanınca kısa bir açıklama gösteriliyor.

**Neden diğerini seçmedik.** Üç formu tek bileşene çıkarmak düşünüldü.
Reddedildi: bu değişikliğin kapsamı tek bir alan; üç formun tamamını yeniden
yazmak ilgisiz bir risk getirir. Formların ortaklaştırılması gerekiyorsa ayrı
bir iş olarak yapılır.

## Risks / Trade-offs

**Ad kanalda gerçekten var olmayabilir.** Kullanıcı yanlış yazabilir ve sistem
bunu anlayamaz; doğrulayacak bir uç yok. Etkisi sınırlı: ad yalnız bizim
ekranımızdaki başlık.

**Benzersizlik kullanıcıyı şaşırtabilir.** Pasife alınmış ya da silinmiş
sayılan bir kayıt adı tutmaya devam ediyor. Bugün silme kalıcı olduğu için
sorun küçük; pasif kayıtlar adı tutmaya devam ediyor ve kullanıcı "neden
kullanılıyor" diye sorabilir. Hata mesajı bu yüzden adın başka bir kayıtta
olduğunu açıkça söylüyor.

**Üç formda tekrar.** Aynı kutu üç yerde ayrı ayrı yazılıyor; biri
güncellenirken diğeri unutulabilir. Kapsamı dar tutmak için kabul edildi.

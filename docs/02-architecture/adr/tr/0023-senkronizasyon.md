# ADR-0023 — Senkronizasyon stratejisi

- **Durum:** Kabul edildi
- **Tarih:** 2026-11-29
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0019](0019-idempotency.md), [ADR-0020](0020-urun-ve-ilan-gecmisi.md), [ADR-0021](0021-dayaniklilik.md), [ADR-0028](0028-yapilandirma.md)

## Bağlam

Pazaryerinden ve dropspping tedarikçisinden veri çekmenin kuralı belirlenmezse her adapter
kendi kafasına göre yazıyor: biri 200'lük sayfa ve 20 sayfa sınırı, biri 50'lik
sayfa ve 1000 kayıt sınırı, biri bir haftalık tarih penceresi, biri on dört
günlük. Hepsi farklı ve hiçbiri yazılı bir kurala dayanmıyor.

Her pazaryerinin API'si ayrıca farklı davranıyor — sayfa boyu sınırı, sıralama
parametresi ve tarih filtresi aynı değil. Kural adapter'a bırakılırsa bu
farklar kurala dönüşüyor.

Kural yoksa veri kaybı üç yerden geliyor:

**1. Sert üst sınır.** 4000'i aşınca sessizce kesiyor, log bile yok. DESC
sıralı olduğu için kesilen kayıtlar en az değişenler — yani tam da unutulmuş,
sıkışmış siparişler.

**2. DESC ve atlama (offset) sayfalaması.** 20 sayfayı gezmek saniyeler
sürüyor. O arada bir paket değişirse sırada başa fırlıyor, okunmamış bir kayıt
bir sayfa ileri kayıyor ve hiç okunmuyor.

**3. "Nerede kaldım" kaydı yok.** Uygulama bir gün kapalı kalırsa açılışta
yalnız pencereye sığan geliyor. Gerisi bir daha asla görülmüyor, çünkü kimse
"bunu onaylamadım" diye tutmuyor.

## Karar

### Hangi iş ne sıklıkla

| İş | Aralık | Pencere |
|---|---|---|
| Açık sipariş listesi | 10 sn | aktif statüler |
| Kapalı sipariş listesi | 60 sn | en eski **açık** siparişimizin tarihinden beri |
| İade / iptal talebi | 60 sn | — |
| Ürün ve ilan senkronu | 1 saat | sapma tespiti ([ADR-0020](0020-urun-ve-ilan-gecmisi.md)) |
| Tedarikçi XML | firma başına | tam anlık görüntü |

Pazaryeri aralıkları `config.yaml`'da ([ADR-0028](0028-yapilandirma.md)),
panelde gösterilmiyor. Tedarikçi aralığı DB'de ve panelden ayarlanıyor — çünkü
tedarikçi başına gerçekten değişiyor, pazaryeri aralığı ise kullanıcının
ilgilenmesi gereken bir şey değil.

### Açık ve kapalı sipariş

Ayrım tek soruya dayanıyor: **durumu daha değişebilir mi?**

```
AÇIK    Created · Picking · Invoiced · ReadyToShip
        AtCollectionPoint (PUDO'da bekliyor)
        Shipped (kargoda — teslim de olabilir, geri de dönebilir)

KAPALI  Delivered · Cancelled · Returned · UnSupplied · UnPacked
```

Bu statüler Trendyol'un. Her pazaryerinin kendi isimleri var; adapter onları bu
iki kümeden birine eşler. Domain tek şey bilir: açık mı, kapalı mı.

### Kapalı sipariş penceresi

Kapalı siparişler **bir kez** çekiliyor — kapandıkları turda. Sonra bir daha
sorulmuyor.

```
1  kendi DB'mize bak: en eski AÇIK siparişimiz hangi tarihte?   -> 15 Şubat
2  pazaryerine sor: "15 Şubat'tan beri kapananları ver"
3  sayfaları sonuna kadar gez — pencere küçük olduğu için sığıyor
4  cevapta görmediğimiz açık sipariş kaldıysa SADECE onları ID ile tek tek sor
```

Pencere "1 hafta" ya da "4000 kayıt" gibi uydurma bir sayı değil; elimizdeki en
eski açık siparişe bağlı. Açık siparişimiz yoksa istek bile gitmiyor.

Garantisi tek cümleyle: **bir sipariş, kapandığını biz görene kadar açık kalır.
Pencere açık siparişlerden türediği için, görmediğimiz bir sipariş pencereden
düşemez.**

Uygulama üç gün kapalı kalsa bile kayıp olmuyor, çünkü pencere açık
siparişimize bağlı, takvime değil.

### Bir çekme turunun kuralı

Her adapter bu altı kurala uyar:

```
1  Pencere statü değil DEĞİŞİM ZAMANI
   son_senkron'dan beri değişenleri iste + 5 dk çakışma payı
   Payın bedeli yok: [ADR-0019] gereği tekrar işlemek zararsız

2  Sıralama ASC (eskiden yeniye). DESC YASAK
   Yeni değişiklik sona eklenir, okunmamış kaydı ileri itemez

3  İlerleme SAYFA SAYFA yazılır, tur sonunda değil
   7. sayfa patlarsa son_senkron 6. sayfada kalır, sonraki tur oradan devam

4  Sert sayfa sınırı YOK. Bitiş koşulu: dönen kayıt < sayfa boyu
   Sonsuz döngü koruması olarak çok yüksek bir tavan var ama ona çarpınca
   SESSİZ GEÇMEZ — ERROR loglar

5  Mutabakat TERS YÖNDE
   Pazaryerinin tüm geçmişini taramak yok; pencere bizim verimizden türüyor

6  Boşluk telafisi
   son_senkron çok eskiyse hepsini tek turda çekmeye çalışmaz;
   1 günlük dilimlere böler, her dilimi ayrı kaydeder
```

### Zamanlayıcı

`time.Ticker` ve goroutine, `pkg/scheduler/`. Açılışta bir kez hemen çalışır,
sonra aralıkla tekrarlar. Her tur `recover` ile sarılır; bir turdaki panik
zamanlayıcıyı düşürmez. Hata turu durdurmaz, sonraki turda devam eder.

**ROL:** `DRIVING ADAPTER` — uygulamayı dışarıdan bir istek beklemeden harekete
geçirir.

Hedefler her turda DB'den okunur (aktif hesaplar). Panelden satıcı eklenince
yeniden başlatma gerekmiyor.

## Neden diğerleri değil

### Sabit tur ve sayaçla seyreltme

```go
const claimsEvery = 6     // ~60 sn
const backfillEvery = 180 // ~30 dk
```

Sıklık kodda sabit. Değiştirmek için derleme gerekiyor. Ayrıca `tick % 6` ifadesi
niyeti gizliyor; "iade 60 saniyede bir" bilgisi okunabilir bir yerde durmuyor.

Bu ADR aralığı `config.yaml`'a taşıyor ama **sabit tur fikrini koruyor** —
pazaryeri tarafında her kaynağın kendi `son_senkron` damgasına göre
tetiklenmesi tartışıldı ve gereksiz bulundu.

### Satıcı × pazaryeri × iş türü başına aralık tablosu

Bir ara önerildi, geri alındı. Her satırın kendi aralığı DB'de duruyor ve
panelden ayarlanıyor. Gerekçesi şuydu: hız limitleri farklı, kullanıcı
ayarlamak isteyebilir.

Reddedilme gerekçesi: bu karar kullanıcının işi değil. Satıcı başına çekme
aralığını belirlemek bir işletme kararı değil, bir teknik ayar; kullanıcıdan
böyle bir tercih beklemek onu hiç ilgilenmediği bir konuda sorumlu kılıyor.
İleride bir "geliştirici ayarları" ekranı eklenirse `config.yaml` oradan
okunabilir.

### DESC sıralama

Mevcut kod bunu yapıyor ve 2. sorunun kaynağı. En son değişen önce geldiği için
"yakın zamanda değişenleri yakala" sezgisine uyuyor, ama atlama sayfalaması ile
birlikte veri atlıyor.

Panel sıralamasıyla karıştırılmamalı: panel kendi veritabanımızdan
`ORDER BY siparis_tarihi DESC` okuyor, en yeni sipariş en üstte. Çekme sıralaması
yalnız API'ye "hangi sayfadan başlayayım" demek; DB'ye yazıldıktan sonra hiçbir
etkisi yok.

### Pazaryeri webhook'u

Pazaryerinin bize haber vermesi. Gecikme sıfıra inerdi. Reddedilme gerekçesi:
uygulama tek ofis bilgisayarında, dışarıdan erişilebilir bir adresi yok.
Ayrıca webhook teslim garantisi vermiyor; yine bir yoklama (polling) yedeği
gerekiyor.

İleride uygulama dışa açık bir adrese taşınırsa yeniden değerlendirilir; o
durumda webhook **inbound** bir yol olur ve bu ADR'nin yoklama kuralları
yedek olarak kalır.

### Tam anlık görüntü (her turda her şeyi çekmek)

Tedarikçi XML'inde yapılan ve orada doğru: XML akışı zaten tam listeyi veriyor,
ve XML'de olmayan ürün pasife çekiliyor. Sipariş tarafında aynısını yapmak
mümkün değil; pazaryerinin geçmişi çok büyük.

## Sonuçlar

**İyi yönü**

- Veri kaybının üç kaynağı da kapanıyor.
- Uygulama günlerce kapalı kalsa bile açık siparişler kaybolmuyor.
- Pencere kendi verimizden türediği için pazaryeri geçmişi büyüdükçe sorgu
  büyümüyor.
- Sayfa sınırına çarpıldığında sessiz geçilmiyor.

**Bedeli**

- `son_senkron` damgası tutulmak zorunda; bir kaynak için bu damga bozulursa
  boşluk telafisi devreye girip büyük bir çekme turu başlatıyor.
- Çakışma payı yüzünden aynı kayıt sık sık iki kez işleniyor; idempotency
  olmadan bu kabul edilemez ([ADR-0019](0019-idempotency.md)).
- "Açık" kümesini geniş tutmak, kapalı sipariş penceresini uzun tutuyor. Sıkışmış
  tek bir sipariş pencereyi aylar geriye çekebiliyor.

**Koda bırakılan**

- `UnDelivered` (teslim edilemedi) statüsü açık mı kapalı mı. Kargo tekrar
  denerse `Delivered`, denemezse `Returned` oluyor — yani değişebilir, o zaman
  açık sayılmalı. Trendyol dokümanından doğrulanacak. Emin olunmadığında **açık**
  sayılır; fazla sormanın bedeli yok, eksik sormanın bedeli veri kaybı.
- ASC sıralamayı hangi pazaryeri destekliyor. Trendyol ve n11 destekliyor,
  Hepsiburada'da parametre görülmedi. Desteklemeyen yerde 2. kural yerine "aynı
  pencereyi iki tur üst üste çek, idempotency halleder" telafisi girer. Her
  pazaryeri için tek tek doğrulanacak.

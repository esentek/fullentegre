# ADR-0049 — Kalem bağı varyantta durur, varyantın etiketi vardır

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-14
- **Karar sahibi:** Yazılım geliştirici ve Claude
- **Karar türü:** iş gereksinimi
- **Değişen madde:** 2. madde "Varyantın stoğu hesaplanır, yazılmaz"
  düştü → [ADR-0050](0050-varyant-stogu-elle-girilir.md). Pazaryerine
  giden sayı depodaki mal değil, o kanalda satışa açılan miktar;
  kullanıcı onu kendisi giriyor. **Bu ADR'nin diğer maddeleri — kalem
  bağının varyantta olması, varyantın etiketi, pozisyonun adlandırmayı
  bırakmaması — yürürlüktedir.**
- **Değişen madde:** [ADR-0043](0043-urun-kaydi.md) §3 "Ürün kalemlere
  miktarıyla bağlanır" düştü; bağ ürün düzeyinden varyant düzeyine iner.
  ADR-0043'ün diğer kararları — ürünün ayrı kayıt olması, **stoğunun
  saklanmaması**, ürün kategorisinin `ItemGroup`'tan bağımsızlığı,
  satılabilirliğin kalemden doğmaması — yürürlüktedir.
- **İlgili:** [ADR-0041](0041-katalog-kalem-modeli.md),
  [ADR-0043](0043-urun-kaydi.md), [ADR-0048](0048-katalog-firmanin-ilan-saticinin.md),
  [05-sozluk](../../../01-domain-design/tr/05-sozluk/05-sozluk.md)

## Bağlam

ADR-0043 ürün kaydını açarken kalem bağını **ürüne** koydu: "bir adet üründe
o kalemden kaç tane var". O sırada varyant kaydı henüz yoktu.

Varyant geldikten sonra model şöyle kaldı:

```
Ürün  ──  başlık · kategori · marka · görsel
  ├── Varyant  ──  barkod · satıcı kodu · fiyat
  └── Kalem bağı  ──  kalem + adet
```

Satılan birim varyant: barkod onda, satıcı kodu onda, fiyat onda. Pazaryeri
stoğu da **barkod başına** soruyor. Ama reçete üründe durduğu için bir ürünün
bütün varyantları aynı kalemlere bakıyor ve hepsi aynı stok sayısını üretiyor.

Somut hâli: "38 Numara Mavi Panduf" ile "40 Numara Kırmızı Panduf" aynı ürünün
iki varyantı. Depoda bunlar iki ayrı kalem, iki ayrı rafta, iki ayrı sayıda.
Bugünkü modelde ikisi de aynı reçeteye bakıyor; biri tükendiğinde öteki de
tükenmiş görünüyor ya da ikisi de dolu görünüyor. Hangisi olursa olsun
pazaryerine yanlış sayı gidiyor.

İkinci boşluk daha küçük ama aynı yere bakıyor. `product_variant.go`
varyantın adını **sırasından** alıyordu ("Varyant 1", "Varyant 2") ve
gerekçesi şuydu: aynı varyantın rengi her pazaryerinde başka bir öznitelik
kimliğiyle duruyor, ortak bir ad üretmeye çalışmak üçünü de yanlış gösterir.
Gerekçe öznitelik için hâlâ doğru. Ama kullanıcının kendi gözüyle varyantı
ayırt edeceği bir yazıya ihtiyacı var: ekranda yan yana duran üç kutudan
hangisinin hangi mal olduğu sırayla anlaşılmıyor.

## Karar

### 1 · Kalem bağı varyantta durur

`ProductItem` bağı üründen varyanta iner. Bir **varyant** en az bir kaleme
miktarıyla bağlanır; bağ "bu varyanttan bir adet çıkarken o kalemden kaç tane
düşer" der.

Ürün düzeyinde kalem bağı **kalmaz**. Tek varyantlı üründe de kalem seçimi
varyant kutusunun içinde yapılır.

Bir kaleme birden çok varyant bağlanabilir ve o varyantlar aynı stoğu
paylaşır — ADR-0043 §3'ün bu cümlesi ürün yerine varyant için geçerlidir.

### 2 · Varyantın stoğu hesaplanır, yazılmaz

Varyant kaydında stok alanı yoktur. Varyantın stoğu bağlı kalemlerin
defterinden hesaplanır; kalemin kendi reçetesi varsa düşüm oradan devam eder.

Pazaryerine gönderilen stok sayısı bu hesabın sonucudur. Elle stok girişi
kalem tarafında yapılır (Kalemler Yönetimi'ndeki hareket defteri); ürün
formunda stok yazılmaz, yalnız okunur.

Bu madde ADR-0043 §2'nin aynısıdır ve değişmemiştir: iki defter aynı fiziksel
malı iki yerde sayar, sipariş geldiğinde hangisinin düşeceği belirsiz kalır.

### 3 · Varyantın etiketi vardır

`ProductVariant` serbest metin bir `Label` alanı taşır. Kullanıcının varyantı
kendi gözüyle ayırt etmesi için: "38 Numara / Mavi".

Etiket **hiçbir pazaryerine gönderilmez** ve hiçbir öznitelik kimliğiyle
eşleşmez. Pazaryerine giden ayrım, o kanalın kendi formunda seçilen öznitelik
değerleridir; etiket yalnız bizim ekranımızda yaşar.

Etiket boş olabilir. Boşsa ekran yine sırayı yazar ("Varyant 2").

### 4 · Varyant pozisyonu adlandırmayı bırakmaz

ADR-0043'ün "varyantı özelliği değil sırası adlandırıyor" gerekçesi
**öznitelik için** yürürlüktedir: varyantın rengi ya da bedeni ortak bir alana
yazılmaz, her kanalın kendi formunda durur. Etiket bu kuralın istisnası değil;
öznitelik değil, kullanıcının kendi notudur.

## Sonuçları

- `catalog.product_items` tablosu `product_id` yerine `variant_id` taşır.
- `catalog.product_variants` tablosuna `label` kolonu gelir.
- Ürün kaydı isteğinde `items` dizisi ürün düzeyinden çıkar, her varyantın
  içine girer.
- Ürün listesi ekranındaki "bağlı kalem" kolonu varyantların kalemlerinin
  birleşiminden okunur.
- Kalem silinirken engel olan bağ artık varyant bağıdır.
- Varyantın stoğu her okunduğunda hesaplanır; saklanmaz.

## Neden diğerleri değil

### Bağ üründe kalsın, varyant gerekirse ezsin

Ürün düzeyi "ortak reçete" olurdu, farklı olan varyant kendi kalemlerini
yazardı. Tek varyantlı üründe form bugünkü gibi kalırdı.

Elendi çünkü stok iki yerden okunuyor. "Bu varyantın stoğu neden böyle"
sorusunun cevabı iki tabloda aranıyor ve devralma kuralının kendisi yazılmak,
test edilmek ve açıklanmak zorunda. Kazancı yalnız bir form kolaylığı;
bedeli, sayının doğruluğunun iki kurala bağlanması.

### Varyanta kendi stok alanı vermek

Varyant kaydı `stock` kolonu taşısaydı pazaryerine giden sayı doğrudan
okunurdu ve hesap hiç yapılmazdı.

Elendi çünkü ADR-0043 §2 bunu zaten reddetti: aynı mal iki defterde sayılır.
Üstelik varyant stoğu elle yazılsaydı sipariş düşümü ikisini birden düşürmek
ya da birini seçmek zorunda kalırdı; ikisi bir gün tutmaz.

### Etiketi kanal özniteliğinden türetmek

Varyantın adı, o varyantta seçilen öznitelik değerlerinden üretilebilirdi
("Beden: 38, Renk: Mavi" → "38 / Mavi").

Elendi çünkü öznitelikler kategori seçilmeden gelmiyor ve kanal başına
değişiyor. Kullanıcı daha kategoriyi seçmeden varyantları birbirinden ayırmak
zorunda. Üstelik üç kanalda üç ayrı ad üretilirdi ve hangisinin ekranda
yazılacağı yeni bir karar gerektirirdi.

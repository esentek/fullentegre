# ADR-0050 — Varyantın stoğu elle girilir

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-14
- **Karar sahibi:** Yazılım geliştirici
- **Karar türü:** iş gereksinimi
- **Değişen madde:** [ADR-0049](0049-kalem-bagi-varyantta.md) §2
  "Varyantın stoğu hesaplanır, yazılmaz" düştü. ADR-0049'un diğer
  maddeleri — kalem bağının varyantta olması, varyantın etiketi, varyant
  pozisyonunun adlandırmayı bırakmaması — yürürlüktedir.
  [ADR-0043](0043-urun-kaydi.md) §2 "ürünün stoğu saklanmaz" da **ürün
  kaydı için** yürürlüktedir: stok alanı üründe değil varyantta.
- **İlgili:** [ADR-0041](0041-katalog-kalem-modeli.md),
  [ADR-0043](0043-urun-kaydi.md), [ADR-0049](0049-kalem-bagi-varyantta.md)

## Bağlam

ADR-0049 varyantın stoğunu bağlı kalemlerin defterinden hesaplattı ve
kutuyu salt okunur yaptı. Gerekçe ADR-0043 §2'den geliyordu: aynı
fiziksel mal iki defterde sayılırsa sipariş geldiğinde hangisinin
düşeceği belirsiz kalır.

Gerekçe doğru ama soruyu yanlış okuyor. **Pazaryerine giden sayı
depodaki mal değil, o kanalda satışa açılan miktardır.** İkisi bilerek
farklı oluyor:

- Aynı mal üç kanalda birden açılıyor; deponun tamamını her kanalda
  göstermek fazla satış demek.
- Kampanya için bir miktar ayrılıyor; depoda duruyor ama satışa
  açılmıyor.
- Tedarik yolda; depoda görünmüyor ama satışa açılıyor.

Kullanıcı bu sayıyı kendisi giriyor ve girmek zorunda: pazaryerine
gönderilecek bir sayı olmadan ilan açılmıyor.

## Karar

### 1 · Varyant kendi stok sayısını taşır

`ProductVariant` bir `Stock` alanı taşır. Kullanıcı giriyor, sistem
hesaplamıyor. Pazaryerine gönderilen sayı budur.

Boş olabilir: stok sonradan girilebiliyor. Boşken pazaryerine sayı
gönderilmiyor. Eksi değer reddediliyor.

### 2 · Kalem defteri ayrı yaşar ve iki sayı yan yana görünür

Bağlı kalemlerin defterinden hesaplanan sayı kaybolmuyor; yanıtta
`item_stock` olarak ayrıca dönüyor ve ekranda varyantın kalem
tablosunda satır satır görünüyor.

**İki sayı yan yana duruyor çünkü farkı kullanıcı yönetiyor.** Sistem
birini ötekinden türetmiyor, birini öteki için düzeltmiyor ve ikisi
tutmadığında kaydı reddetmiyor.

### 3 · Sipariş düşümü her iki tarafa birden iner

Sipariş geldiğinde:

1. O varyantın stoğu düşer.
2. Varyanta bağlı kalemlerin defteri düşer.
3. O kalemlerin kendi reçeteleri varsa düşüm oradan devam eder.

Üçü tek bir işte olur; biri olup öteki olmazsa iki taraf ayrışır.

### 4 · Stok girişinin iki ayrı yeri vardır ve ikisi aynı şey değildir

- **Kalemler Yönetimi'ndeki hareket defteri** depoya giren malı yazar.
- **Ürün formundaki varyant stoğu** o varyantın satışa açılan miktarını
  yazar.

İkisi birbirini otomatik güncellemez.

## Sonuçları

- `catalog.product_variants` tablosuna `stock numeric(18,6)` kolonu
  gelir; boş olabilir.
- Ürün kaydı isteğinde her varyant `stock` taşır.
- Ürün yanıtında `stock` (girilen) ve `item_stock` (hesaplanan) ayrı
  alanlar olarak döner.
- Ürün formundaki "Gerçek Stok" kutusu yazılabilir.
- Sipariş düşümü yazıldığında 3. maddedeki üç adımın tek işte olması
  gerekir. **Bu iş henüz yazılmadı;** bugün stok yalnız giriliyor ve
  pazaryerine gönderiliyor.

## Neden diğerleri değil

### Stoğu kalemlerden hesaplatmaya devam etmek

ADR-0049'un kararıydı. Elendi çünkü pazaryerine açılan miktar depodaki
malla aynı şey değil ve kullanıcının o farkı kurabilmesi gerekiyor.
Hesaplanan sayı tek kaynak olsaydı kampanya ayırmak, üç kanala
bölüştürmek ve yoldaki malı satışa açmak mümkün olmazdı.

### Varyanta ayrı bir hareket defteri açmak

Varyant kaydı kendi `variant_movements` tablosunu taşısaydı stok
geçmişi varyant başına okunurdu.

Elendi çünkü bugün ihtiyaç tek bir sayı. Defter açmanın bedeli büyük:
toplu sevkiyat, tekli giriş, ters kayıt, düzeltme, sayım farkı ve iki
rapor — hepsi ikinci kez yazılırdı. Geçmiş gerektiğinde ayrı bir karar
olarak açılır.

### Hesaplanan sayıyı tamamen kaldırmak

Kalem defterinden çıkan sayı gösterilmeseydi kullanıcı girdiği stoğu
neye göre ayarlayacağını bilemezdi. İki sayı yan yana duruyor;
hangisinin ne söylediği ekranda yazılı.

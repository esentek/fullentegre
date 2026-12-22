# ADR-0043 — Ürün kaydı Katalog'da ayrı kayıttır

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-12
- **Karar sahibi:** Yazılım geliştirici ve Claude
- **Karar türü:** iş gereksinimi
- **Değişen madde:** 3. madde "Ürün kalemlere miktarıyla bağlanır" düştü →
  [ADR-0049](0049-kalem-bagi-varyantta.md). Kalem bağı ürün düzeyinden varyant
  düzeyine indi: satılan birim varyant ve pazaryeri stoğu barkod başına
  soruluyor, reçete üründe kalınca bütün varyantlar aynı sayıyı üretiyordu.
  **Bu ADR'nin diğer kararları — ürünün ayrı kayıt olması, 2. maddedeki
  stoğunun saklanmaması, 4. maddedeki kategori ayrımı, 5. maddedeki
  satılabilirlik — yürürlüktedir.**
- **Değişen madde:** Ürün kategorisinin pazaryeri kategorisine eşlenecek
  olması → [ADR-0044](0044-kategori-kaynagi.md). Aşağıdaki 4. maddenin
  "ileride pazaryeri kategorisine eşlenecek olan bu" beklentisi düştü: akıllı
  kategori kaynağı açıkken ağaç eşlenmiyor, doğrudan pazaryeri ağacının
  kendisi oluyor. **Maddenin geri kalanı — ürün kategorisinin `ItemGroup`'tan
  bağımsız olması ve stok taşımaması — yürürlüktedir** ve sistem kategorisi
  modunda madde olduğu gibi geçerlidir. Bu ADR'nin diğer kararları (ürünün
  ayrı kayıt olması, stoğunun saklanmaması, kaleme miktarıyla bağlanması,
  satılabilirliğin kalemden doğmaması) değişmedi.
- **İlgili:** [ADR-0041](0041-katalog-kalem-modeli.md), [ADR-0042](0042-al-sat-kalem-turu.md), [ADR-0012](0012-gateway.md), [ADR-0016](0016-veritabani.md), [ADR-0044](0044-kategori-kaynagi.md), [05-sozluk](../../../01-domain-design/tr/05-sozluk/05-sozluk.md)

## Bağlam

[ADR-0041](0041-katalog-kalem-modeli.md) `Product` kod adını düşürdü ve
yerine `Item` koydu. Gerekçesi şuydu: bir şeyin satılık olması kaleminden
değil, bir kanalda ilan açılmasından doğuyor. Sözlük de aynı şeyi yazdı:
konuşma dilinde `ürün`, ilanı açılmış bir kalem demek — ayrı bir kayıt
değil.

Kalemler Yönetimi bitince boşluk göründü. **Kalem kaydı deponun dilini
taşıyor:** stok kodu, birim, tedarikçi, alış maliyeti, reçete, kritik stok.
Satışın dili başka: satış başlığı, satış fiyatı, satış açıklaması, kategori,
görsel. Bu alanlar kaleme konulsa kalemlerin çoğunda boş kalırdı — bıçak,
granül ve makine yağı satılmıyor.

İkinci bir gerçek daha var. **Aynı kalem iki ayrı ürün olarak
satılabiliyor:** aynı bobin bir kanalda "35cm Poşet Bobini", başka bir
kanalda "Endüstriyel Bobin XL" adıyla, iki ayrı başlık ve iki ayrı fiyatla
listelenebiliyor. Kaleme eklenen bir kolon bunu taşıyamıyor.

Üçüncüsü işin kendisinden geliyor. Bu uygulamayı bugün alan işletmenin
pazaryerinde iki yıllık ilanları var. O ilanları silip yeniden açmak söz
konusu değil; ürün kaydının var olan ilana **bağlanabilmesi** gerekiyor. Bağ
kurulacak bir ucun bizde de bir kaydı olmak zorunda.

## Karar

### 1 · Ürün Katalog'da ayrı bir kayıttır

`Product`, `Item`'dan ayrı bir aggregate. Katalog context'inin içinde durur;
yeni bir context açılmaz.

Katalog artık üç kolon taşır: **stok · üretim · ürün.**

### 2 · Ürünün stoğu saklanmaz

Ürün kaydında stok alanı yoktur ve ürüne ayrı bir hareket defteri açılmaz.
Ürünün stoğu bağlı kalemlerin defterinden hesaplanır.

İki defter aynı fiziksel malı iki yerde sayar; sipariş geldiğinde hangisinin
düşeceği belirsiz kalır ve ikisi de düşerse çift düşüm olur. Üretim
tarafında bir kez bu tuzağa düşüldü ve geri alındı.

### 3 · Ürün kalemlere miktarıyla bağlanır

Bir ürün en az bir kaleme bağlanır; bağ "bir adet üründe o kalemden kaç
tane var" der. Bir kaleme birden çok ürün bağlanabilir ve o ürünler aynı
stoğu paylaşır.

### 4 · Ürün kategorisi ana kalemden ayrı bir ağaçtır

`ProductCategory`, `ItemGroup`'tan bağımsızdır. Ana kalem depodaki kalemleri
gruplar ve stok toplamını taşır; ürün kategorisi sattığımız şeyi sınıflar ve
stok taşımaz.

### 5 · Satılabilirlik hâlâ kalemden doğmuyor

Kaleme "satılır / satılmaz" diye bir alan eklenmez. Bir kalemin satılabilir
olması, ona bağlı bir ürün kaydının bulunmasından okunur; o ürünün hangi
kanalda satışta olduğu ise `Listeleme`'nin işidir.

## Neden diğerleri değil

### Kaleme satış kolonları eklemek

En ucuz yol: `items` tablosuna satış başlığı, satış fiyatı ve kategori
kolonları. Elendi çünkü kalemlerin çoğu satılmıyor ve tablo yarı boş
kolonlarla büyürdü. Asıl engel şu: aynı kalemin iki ayrı ürün olarak
satılması kolonla ifade edilemiyor — ikinci başlık nereye yazılacak.

### Ürüne kendi hareket defteri vermek

Ürün kaydı kendi `product_movements` tablosunu taşısaydı ürün stoğu
doğrudan okunurdu. Elendi çünkü aynı mal iki defterde sayılır ve ikisi bir
gün tutmaz. Üstüne bedeli büyük: toplu sevkiyat, tekli giriş, ters kayıt,
düzeltme, sayım farkı ve iki rapor — hepsi ikinci kez yazılırdı.

### Ürünü ayrı bir context'e koymak

Ürün `Listeleme`'ye ya da yeni bir context'e konabilirdi. Elendi çünkü ürün
ile kalem **birlikte değişiyor**: ürün açılırken kalem seçiliyor, ürünün
stoğu kalemin defterinden okunuyor, kalem silinirken ürün bağı engel
oluyor. Ayrı context olsa ürün listesini çizen her ekran bir
[ADR-0012](0012-gateway.md) gateway çağrısı yapardı ve
[ADR-0016](0016-veritabani.md) başka şemaya `SELECT` atmayı yasakladığı için
bakiye hesabı iki context arasında mekik dokurdu. Bu, ADR-0041'in `Stok`u
Katalog'a sokarken kullandığı muhakemenin aynısı.

### Ana kalemi ürün kategorisi olarak kullanmak

İkisi de ağaç, ikisi de ad taşıyor. Elendi çünkü farklı soruları
cevaplıyorlar. Bobin `35cm Poşet Bobini` ana kaleminde durur — stok oradan
toplanır. Ürün olarak ise `Temizlik › Çöp Poşeti` kategorisinde satılır.
Birleştirilse ana kalem toplamları satış kategorilerine dağılır ve iki soru
da cevapsız kalır.

### Ürünü ilanla aynı şey saymak

ADR-0041 bunu varsaydı: ürün = ilanı açılmış kalem. Elendi çünkü ilan
kanala aittir — yayın durumu, onay süreci ve kategori ağacı pazaryerinin.
Ürün ise bizim: dört kanala çıkan bir ürünün başlığını dört kere yazmak
istemiyoruz. Ürün kanal-bağımsız, ilan kanal başına.

## Sonuçlar

**İyi yönü**

- Satış dili ile depo dili ayrı kayıtlarda; ikisi de kendi alanlarını
  taşıyor ve hiçbiri yarı boş durmuyor.
- Aynı kalem iki ayrı ürün olarak satılabiliyor.
- Tek defter korunuyor: ürün stoğu kalemin bakiyesinden okunuyor, çift
  sayım yok.
- Defter makinesi (sevkiyat, ters kayıt, düzeltme, raporlar) ikinci kez
  yazılmıyor.
- Var olan ilana bağlanacak bir uç doğdu; pazaryerindeki eski ilanlar
  silinmeden sisteme bağlanabilecek.

**Bedeli**

- "Kategori" kelimesi artık üç şeye bakıyor: ana kalem, kalem türü, ürün
  kategorisi. Sözlükte ayrıldı ve ekranlarda etiketleri ayrı; yine de
  karışma riski en yüksek yer burası.
- Ürün stoğu her listede hesaplanıyor. Bakiyeler toplu okunuyor, ürün
  başına sorgu açılmıyor; yine de ürün listesi kalem listesinden daha
  pahalı.
- Birden çok kaleme bağlı üründe stok "en kısıtlı kalem"den geliyor ve
  kullanıcı bunu "stoğum az görünüyor" diye okuyabiliyor.

**Koda bırakılan**

- Kalem bir ürüne bağlıyken silinmek istenirse ne olacağı. Bugünkü silme üç
  engelden geçiyor (hareket · reçete · dondurulmuş üretim). Dördüncüsü
  "ürüne bağlı" olarak ekleniyor ve **reddediyor**; onaylanabilir bir engel
  olup olmayacağı ekranda görülünce karara bağlanacak.

## ADR-0041'den düşen madde

**Düşen**

- "`Product` ve `StockItem` kod adları düştü; ikisinin yerini `Item` aldı.
  Konuşma dilinde `ürün`, ilanı açılmış bir kalem demek — **ayrı bir kayıt
  değil.**" → Ürün ayrı bir kayıt. `StockItem`'ın düşmesi **yürürlükte**:
  stok kalemi ile kalem hâlâ aynı şey.

**Yürürlükte kalan**

- Kalem tek kayıt tipi; "ham madde / mamul" ayrımı yok.
- Kaleme "ürün / ham madde" **tip alanı** konulmaması.
- Satılabilirliğin kalemin bir alanından değil, dışarıdan doğması.
- Eldeki miktar saklanmıyor, hareketlerin toplamından okunuyor.
- Dokuz context; `Stok` ve `Üretim` Katalog'un içinde.
- Tür, maliyetin nereye bindiğini söyleyen dört değerli alan
  ([ADR-0042](0042-al-sat-kalem-turu.md)).

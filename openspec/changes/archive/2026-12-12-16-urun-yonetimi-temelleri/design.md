# Design

## Context

Gerekçe için `proposal.md` → **Why**.

Bugünkü durum, tasarımı şekillendiren dört kısıt:

**1 · Defter tek ve çalışıyor.** `catalog.stock_movements` bütün giriş ve
çıkışları taşıyor; bakiye hiçbir yerde saklanmıyor, toplamdan okunuyor. Bu
change o makineye dokunmuyor.

**2 · Listeleme modülü YOK.** `modules/` altında `listing` diye bir şey
yazılmadı. Pazaryerine gönderim ve ilan eşleştirme bu change'in dışında
kalmasının sebebi bu, kapsam tercihi değil.

**3 · Kalemde zaten iki "kategori" kavramı var.** `catalog.item_groups`
(ana kalem) ve `item_type` (tür). Üçüncüsü ekleniyor ve adı benzediği için
karışma riski yüksek.

**4 · Eski sistemde bu ekranlar vardı.** `YazanSoft/yazan_entegre/
desktopgui/frontend/src/pages/` altında `AnaUrunler.tsx`,
`SaticiPazaryeriUrunleri.tsx`, `UrunEkle.tsx`, `Kategoriler.tsx` duruyor.
Ekran düzeni ve kolonlar oradan alındı; arka uç baştan yazılıyor.

## Goals / Non-Goals

**Goals**

- Ürün kaydı kalemden ayrı dursun ama ikinci bir defter doğmasın.
- Ürün kategorisi ile ana kalem ekranlarda ve kodda karışmasın.
- Bu change bittiğinde kullanıcı gerçek bir ürün tanımlayıp listede
  görebilsin.
- Yapılamayan iki sayfa boş değil, **neden boş olduğunu söyleyen** sayfa
  olsun.

**Non-Goals**

- Ürüne stok girişi yapmak. Giriş kalemin işi; ürün sayfasından açılan
  giriş de kalemin defterine yazıyor.
- Pazaryeri kavramlarının (ilan, SKU, onay durumu) Katalog'a sızması.
- Varyant.

## Decisions

### 1 · Üç yeni tablo, `catalog` şemasında

```
  catalog.product_categories      id, seller_id, name, parent_id
  catalog.products                id, seller_id, title, description,
                                  sale_price, vat_rate, brand_id,
                                  category_id, barcode
  catalog.product_items           product_id, item_id, quantity
```

`catalog.items` ve `catalog.stock_movements` DEĞİŞMİYOR.

**Neden ayrı tablo, kaleme kolon eklemek değil:** satış alanları kalemlerin
çoğunda boş kalırdı. Bıçak, granül, makine yağı satılmıyor; `items`
tablosunun yarısı boş satış başlığı taşırdı. Ayrıca bir kaleme iki ayrı
ürün bağlanabiliyor (aynı mal iki farklı adla satılıyor) ve kolon bunu
taşıyamaz.

**Neden `catalog` şeması, yeni modül değil:** ürün ile kalem **birlikte
değişiyor** — ürün açılırken kalem seçiliyor, ürünün stoğu kalemin
defterinden okunuyor. Ayrı modül olsa ürün listesini çizen her ekran bir
[ADR-0012](../../../docs/02-architecture/adr/tr/0012-gateway.md) gateway
çağrısı yapardı ve [ADR-0016](../../../docs/02-architecture/adr/tr/0016-veritabani.md)
başka şemaya `SELECT` atmayı yasakladığı için bakiye hesabı iki context
arasında mekik dokurdu. Bu, ADR-0041'in `Stok`u Katalog'a sokarken
kullandığı muhakemenin aynısı.

### 2 · Ürünün stoğu hesaplanıyor, saklanmıyor

`products` tablosunda stok kolonu yok. Ürün listesi çizilirken bağlı
kalemlerin bakiyesi okunuyor ve `floor(bakiye ÷ bağ miktarı)` ile kaç adet
ürün çıkabileceği bulunuyor. Birden çok kaleme bağlı üründe **en kısıtlı
kalem** belirliyor.

**Neden diğerini seçmedik — ürüne kendi defteri:** aynı fiziksel mal iki
yerde sayılırdı. Sipariş geldiğinde hangisinin düşeceği belirsiz kalır,
ikisi de düşerse çift düşüm olur. Bu tuzağa üretim tarafında bir kez
düşüldü ve geri alındı
([ADR-0042](../../../docs/02-architecture/adr/tr/0042-al-sat-kalem-turu.md)
öncesi tartışma); aynı hatayı ürün tarafında tekrarlamıyoruz.

**Neden diğerini seçmedik — `products.stock` kolonu, tetikleyiciyle
güncellenen:** kolon ile hareketler bir gün tutmaz ve hangisinin doğru
olduğu bilinemez. Projenin en güçlü kuralı bakiyenin saklanmaması.

### 3 · Ürün kategorisi ayrı ağaç, ana kalemden bağımsız

`product_categories` kendi `parent_id`'siyle ağaç kuruyor.
`catalog.item_groups` ile hiçbir bağı yok.

**Neden diğerini seçmedik — ana kalemi ürün kategorisi olarak kullanmak:**
ikisi farklı soruları cevaplıyor. Ana kalem "bu kalem hangi başlığın
altında ve o başlıkta toplam ne kadar var" diyor — stok sorusu. Ürün
kategorisi "bu ürün hangi raf grubunda satılıyor" diyor — satış sorusu.
Aynı bobin "35cm Poşet Bobini" ana kaleminde durur ama ürün olarak
"Temizlik › Çöp Poşeti" kategorisinde satılır. Birleştirilse ana kalem
toplamları anlamsız kategorilere dağılırdı.

### 4 · Yapılamayan iki sayfa açılıyor ve sebebini yazıyor

`Çoklu Ürün Ekle` ve `Satıcı / Pazaryeri Ürünleri` sayfaları menüde duruyor,
açılıyor ve neyin eksik olduğunu yazıyor.

**Neden diğerini seçmedik — menüden hiç göstermemek:** kullanıcı ileride
bu sayfaların geleceğini bilmiyor ve "bu nerede" diye arıyor. Eski sistemde
`CokluUrunEkle.tsx` tam olarak bu kalıpla duruyordu.

**Neden diğerini seçmedik — çalışıyormuş gibi açmak:** boş liste "hiç ilanım
yok" diye okunur. Oysa ilanlar pazaryerinde duruyor, biz henüz
çekemiyoruz. Yanlış okunan boş ekran, olmayan ekrandan kötü.

### 5 · Ürün formu kalem seçiciyi yeniden kullanıyor

Tekil Ürün Ekle formunda kalem bağlama, reçete ekranındaki
`componentpickerdialog` ile yapılıyor: kalemler ana kalemleri altında
gruplu, arama kutulu, mevcut stoğu görünen seçici.

**Neden diğerini seçmedik — yeni bir seçici yazmak:** aynı soru iki ayrı
pencereyle sorulurdu ve ikisi zamanla ayrışırdı.

### 6 · Menü yerleşimi: kardeş, alt başlık değil

```
  Kalem ve Urun Yonetimi
    > Kalemler Yonetimi
    > Urun Yonetimi            <- KARDES
        Kategoriler
        Urun Ekle
            Tekil Urun Ekle
            Coklu Urun Ekle
        Urunler
            Ana Urunler
            Satici / Pazaryeri Urunleri
```

**Neden diğerini seçmedik — Kalemler Yönetimi'nin altına koymak:** ürün
kalemin bir parçası değil, onun satış yüzü. Altına konsa kullanıcı ürünü
kalemin bir ayarı sanardı.

### 7 · Mimari karar burada değil, ADR'de

ADR-0041 "ürün ayrı bir kayıt değil" demiş durumda ve bu change onu
düşürüyor. Karar `design.md` içinde verilmiyor; **ADR-0043** olarak
yazılıyor ve ADR-0041'in başına hangi maddenin nereye taşındığı eklenip
gövdesine dokunulmuyor.

## Risks / Trade-offs

**Üç "kategori" kavramı yan yana** (ana kalem · kalem türü · ürün
kategorisi) → sözlüğe üçünü ayıran bir madde yazılıyor; ekranlarda etiketler
`ANA KALEM`, `BİLEŞEN TÜRÜ`, `ÜRÜN KATEGORİSİ` olarak ayrı duruyor.

**Ürün stoğu her listede hesaplanıyor** → yüz ürünlük sayfada yüz kalem
bakiyesi okunuyor. Bakiye zaten tek sorguda toplu okunuyor
(`MovementRepo.OnHand` kalem kimliği listesi alıyor); ürün listesi de aynı
kalıbı kullanıyor, ürün başına sorgu açılmıyor.

**Birden çok kaleme bağlı üründe stok "en kısıtlı kalem"den geliyor** →
kullanıcı bunu "stoğum az görünüyor" diye okuyabilir. Ürün satırının
ipucunda hangi kalemin kısıtladığı yazıyor.

**Pazaryeri sayfası bu change'de boş** → kullanıcı ürün yönetimini
tamamlanmış sanıp ilanlarını bekleyebilir. Sayfa metni bunu açıkça
söylüyor ve hangi change'de geleceğini yazıyor.

## Migration Plan

1. `015_product_categories` — kategori ağacı tablosu.
2. `016_products` — ürün tablosu; `category_id` kategoriye, `brand_id`
   markaya bakıyor.
3. `017_product_items` — ürün ↔ kalem bağı; `product_id` cascade,
   `item_id` kısıtlı (kalem silinirken bağ bir engel olarak okunuyor).

Üçü de yalnız **yeni tablo açıyor**; var olan hiçbir tabloya kolon
eklemiyor ve hiçbir satıra dokunmuyor. Geri alma üç tabloyu düşürüyor;
kalem tarafı etkilenmiyor.

## Open Questions

- **Kalem silinirken ürüne bağlıysa ne olacak?** Bugünkü silme üç engelden
  geçiyor (hareket · reçete · dondurulmuş üretim). Dördüncü engel "ürüne
  bağlı" olmalı ama mesajın ne diyeceği ve onaylanabilir mi olacağı
  ekranda görülünce netleşir. Bu change kalemi silerken bağı engel olarak
  okuyor ve reddediyor; onay seçeneği sonraya bırakıldı.

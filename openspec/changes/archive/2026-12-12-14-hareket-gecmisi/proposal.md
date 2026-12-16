# Proposal

## Why

Stok girişi bugün yalnız **Hareket Girişi** ekranından, toplu fiş olarak
yapılıyor. Elimize tek bir mal geldiğinde — bir top A4, bir koli bone —
kullanıcı o ekrana gidip satıcıyı, fiş türünü, tarihi ve kalemi yeniden
seçmek zorunda. Oysa kalemi zaten Asıl Kalemler listesinde görüyor.

Kalem ekranındaki **Hareket Geçmişi** kutusu da defterin kendisi değil, özeti:
altı kolon, son elli satır, satır sonunda hiçbir işlem yok. Yanlış girilmiş bir
hareketin düzeltilmesi ekrandan mümkün değil — backend'de ters hareket ucu
yazılı ama hiçbir ekrana bağlı değil. Girişte girilen tedarikçi markası,
tedarikçi barkodu, satın alma linki ve KDV oranı da harekette tutulmuyor; her
hareketin "detayı" kalemin o anki güncel değerlerini gösteriyor, yani on
hareketin onunda aynı şeyi.

## What Changes

**Kalem satırından tek kalemlik stok hareketi**

- Asıl Kalemler satırındaki ayrı `Güncelle` · `Sil` · `Hareket Girişi`
  düğmeleri tek bir **İşlemler** (⋯) menüsüne iniyor: Kalemi Güncelle · Sil ·
  Stok Girişi Yap · Stok Çıkışı Yap.
- **Stok Girişi Yap** yeni bir sayfa açıyor: kalem adı, stok kodu ve barkod
  salt okunur; girilen alanlar eklenecek stok miktarı, tedarikçi ismi,
  tedarikçi markası, tedarikçi barkodu, birim maliyeti, satın alma linki ve KDV
  oranı. Ana kalem adı ve kritik stok bu ekranda sorulmuyor.
- Kaydedince kullanıcı Kalemi Güncelle sayfasına dönüyor ve son girdiği
  değerleri orada buluyor.
- **Stok Çıkışı Yap** aynı kapıdan, daha kısa bir formla: miktar, sebep
  (Satış · Ziyan · Fire · Numune) ve not. Tedarikçi, maliyet ve KDV sorulmuyor.
- Sidebar'daki toplu **Hareket Girişi** ekranı yerinde kalıyor; kalkan yalnız
  satırdaki düğme.

**Yeni alan: tedarikçi barkodu**

- Kalem bilgilerinde barkodun altına üçlü geliyor: tedarikçi ismi · tedarikçi
  markası · tedarikçi barkodu. `stock_code` ve `barcode` bizim sistemimizin
  ürettiği kodlar; tedarikçinin kendi barkodu ayrı bir bilgi ve aynı kalem iki
  tedarikçiden girdiğinde iki ayrı barkodu olabiliyor.

**Hareket defteri**

- Hareket geçmişi kolonları: `İşlem` · Kalem Adı · Stok Kodu · Barkod · Birim ·
  Miktar · Tedarikçi Markası · KDV Oranı · Tarih, ardından `Detayı Gör` ·
  `Düzelt` · `Geri Al`.
- Hareket adları baş harfleri büyük yazılıyor: `Açılış`, `Mal Girişi`, `Çıkış`,
  `Fire`, `Sayım`.
- Kutunun üstündeki açıklama paragrafı kaldırılıyor; başlık yeterli.
- **Hareket elle girilen alanlarını donduruyor**: tedarikçi, tedarikçi markası,
  tedarikçi barkodu, birim maliyeti, satın alma linki, KDV oranı ve açıklama o
  günkü hâliyle hareketin üstünde kalıyor. Kalem özellikleri ve reçete
  dondurulmuyor — onlar kalemin tanımı ve reçetenin dondurulması gereken yerde
  (üretim) `production_components` zaten yapıyor.
- `Detayı Gör` o hareketin dondurulmuş bilgilerini pencerede gösteriyor.
- `Düzelt` yanlış girilmiş hareketi **tek adımda** düzeltiyor: ters hareket ve
  yeni doğru hareket aynı işlemde yazılıyor, üçü birbirine bağlı duruyor.
- `Geri Al` yalnız ters hareketi yazıyor — hareket hiç olmamalıydıysa.
- Listenin üstünde `Kapanmış hareketleri göster` kutusu, varsayılanı **kapalı**:
  bir düzeltme üç satır ediyor ve kullanıcı günlük işte yalnız yaşayan
  hareketleri görmek istiyor.

**Dayandığı kararlar.** ADR-0005 katmanlar, ADR-0006 port yerleşimi, ADR-0025
doğrulama, ADR-0036 kayıt sahipliği, ADR-0040 use case yerleşimi, ADR-0041
katalog kalem modeli. **Hiçbir ADR değişmiyor.**

`catalog/stock-movement` spec'indeki "yazılmış hareket değiştirilmez, ters
hareketle kapanır" kuralı **yürürlükte kalıyor**; `Düzelt` o kuralın içinde
çalışıyor, satır silinmiyor. "Tedarikçi hareketin alanıdır, kalemin değil"
kuralı da yürürlükte: kalemin üstündeki tedarikçi ve marka **son kullanılan
değerin hatırlanması**, defterin kaynağı hâlâ hareket.

## Capabilities

### New Capabilities

Yok. İki var olan yetenek genişliyor.

### Modified Capabilities

- `catalog/item-ledger`: tedarikçi barkodu kalem bilgilerine giriyor, kalem
  listesi satırı tek işlemler menüsüne dönüyor, kalemin alanları son stok
  girişinden tazeleniyor.

  Eklenen gereksinimler:
  - Kalem tedarikçi barkodunu taşır
  - Kalem listesi satırı tek işlemler menüsünden yönetilir
  - Kalem alanları son stok girişiyle tazelenir

- `catalog/stock-movement`: tek kalemlik giriş ve çıkış ekranları, hareketin
  dondurulan alanları, hareket defteri kolonları, düzeltme ve geri alma.

  Eklenen gereksinimler:
  - Stok girişi kalem satırından tek ekranda yapılır
  - Stok çıkışı kalem satırından tek ekranda yapılır
  - Hareket elle girilen alanlarını dondurur
  - Hareket defteri sabit kolon sırasıyla listelenir
  - Yanlış hareket tek adımda düzeltilir
  - Kapanmış hareketler varsayılan olarak gizlenir
  - Hareket detayı dondurulmuş bilgileri gösterir
  - Hareket detayında güncel bilgiler dondurulmuşlardan ayrı durur

  Değişen gereksinimler:
  - Yazılmış hareket değiştirilmez, ters hareketle kapanır — kullanıcıya
    `Düzelt` ve `Geri Al` olarak iki ayrı yol sunuluyor
  - Tedarikçi hareketin alanıdır, kalemin değil — kalem son kullanılan
    tedarikçiyi ve markayı hatırlıyor

## Impact

**Veritabanı.** `catalog.items` tedarikçi barkodu alanı kazanıyor.
`catalog.stock_movements` dondurulan alanları kazanıyor: tedarikçi markası,
tedarikçi barkodu, satın alma linki, KDV oranı, açıklama. `Düzelt` için
hareketin hangi hareketi düzelttiğini tutan bağ gerekiyor; `reverses_movement_id`
zaten var, düzeltmenin yeni satırı için ayrı bir bağ ekleniyor.

**Backend.** Yeni komut: tek kalemlik stok hareketi (giriş ve çıkış), hareket
düzeltme. Var olan `POST /movements/:id/reverse` ilk kez ekrana bağlanıyor.
`GET /items/:id/movements` dondurulan alanları ve kapanmış satır süzgecini
döndürecek şekilde genişliyor.

**Masaüstü.** `itemlistpage` satır işlemleri, yeni stok hareketi sayfası,
`itemeditform` hareket geçmişi kutusu, yeni hareket detayı penceresi.
`stockdocumentpage` toplu ekranı değişmiyor — yalnız ona giden satır düğmesi
kalkıyor.

**Kapsam dışı**

- Toplu **Hareket Girişi** ekranının kendisi: fiş türleri, ambalaj çarpanı,
  sayım fişi — hiçbiri değişmiyor.
- Fiş defteri: `GET /documents/:id` ile fişin satırlarını gösteren ekran bu
  change'de yazılmıyor.
- Üretim defteri: `GET /production` ve dondurulmuş reçete ekranı bu change'de
  yazılmıyor.
- Siparişten doğan otomatik stok çıkışı. Bu change yalnız elle girilen
  hareketleri kapsıyor.
- Yürüyen bakiye kolonu.

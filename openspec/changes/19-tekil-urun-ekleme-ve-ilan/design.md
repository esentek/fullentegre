# Design

## Context

Gerekçe için `proposal.md` — *Why*.

### Bugünkü durum

- `catalog.products` tek kayıt: başlık, barkod, fiyat, `seller_id`. Varyant
  katmanı yok, dolayısıyla aynı ayakkabının 38 ve 39 numarası iki ayrı ürün
  olmak zorunda.
- Ürün hiçbir kanala gönderilemiyor. `Satıcı / Pazaryeri Ürünleri` ekranı
  açıklamalı bekleme sayfası.
- Kategori ağacı ve eşleştirme HAZIR: dört kanalın ağacı çekiliyor
  (ADR-0047), koşullu eşleşme çözülüyor (ADR-0046), kırık eşleşme
  işaretleniyor.

### Kanal kuralları

Dört kanalın ürün API'si incelendi. Aynı alan dört kanalda dört farklı
davranıyor; tasarımı belirleyen asıl kısıt bu.

| Ortak alan | Trendyol | Hepsiburada | n11 | Pazarama |
|---|---|---|---|---|
| Marka | integer kimlik, yoksa **yaratılabilir** | **serbest metin**, liste ucu yok | `attributes[id=1]`, çoğu kategoride serbest metin | guid, yoksa **gönderilemez** |
| İndirimsiz fiyat | zorunlu, satıştan küçük olamaz | **kavram yok**, tek fiyat | zorunlu, satıştan küçük olamaz | var, pratikte satıştan küçük olamaz |
| Fiyat biçimi | sayı, nokta | **virgüllü metin** (`import`), sayı (`listing`) | sayı, nokta, tam 2 hane | sayı, nokta, `decimal(18,2)` |
| Barkod | 40 karakter, yalnız `. - _`, **ortadaki boşluk sessizce silinir** | **13 hane**, tekil | **zorunlu değil**, geçersizse **sessizce düşer** | 500 karakter |
| Satıcı stok kodu | 100 karakter, opsiyonel | **BÜYÜK HARF, boşluksuz** (kanal çeviriyor) | 255 karakter, mağazada tekil | 100 karakter |
| Başlık | 100 karakter | belgelenmemiş | **en az 15**, hedef 65 | `Name` 100 + `DisplayName` 250 |
| Açıklama | 30.000, HTML (JS/style/iframe yasak) | belgelenmemiş | HTML, etiketler kapalı olmalı | belgelenmemiş |
| Stok | azami 20.000 | metin (`import`) | azami 999.999 | tam sayı |
| KDV | 0, 1, 10, 20 "gibi" | belgelenmemiş | **yalnız 0, 1, 10, 20** | tam sayı |
| Varyant grup kodu | `productMainId` 40 karakter | `VaryantGroupID`, varyantsızda bile zorunlu | `productMainId` | `GroupCode` **10 KARAKTER** |
| Varyant ekseni değeri | kimlik; `allowCustom` ise serbest metin | **düz metin** | kimlik; `isCustomValue` ise serbest metin | **yalnız guid** |
| Görsel | azami 8, **https zorunlu** | azami 10, `Image1..Image10`, png/jpg | https zorunlu, 10 MB | URL 500 karakter |
| Satışa açma | onay sonrası | **ayrı `activate` çağrısı** | onay sonrası | onay sonrası |

Sessiz tuzaklar — hepsi "başarılı" görünüyor:

| Kanal | Tuzak |
|---|---|
| Trendyol | `batchRequestId` başarılı dönse de ürün kalite kontrolünden reddedilmiş olabilir |
| Trendyol | Barkodun ortasındaki boşluk silindiği için bizdeki barkod ile kanaldaki ayrışır, sonraki stok/fiyat güncellemeleri tutmaz |
| Hepsiburada | Fiyat kategori aralığının dışındaysa ürün **0 fiyat / 0 stok** ile açılır, reddedilmez |
| Hepsiburada | `importStatus = SUCCESS` iken `productStatus = "Ürün bilgileri eksik"` olabilir |
| n11 | Geçersiz barkod hata vermeden yok sayılır |
| n11 | Katalog eşleşmesinde n11'in açıklaması kullanıcınınkini ezer |
| Pazarama | İçerik güncelleme ucu **yok**; başlık, açıklama, görsel ancak ürünü yeniden oluşturarak düzelir |

Sonradan değiştirilemeyenler:

| Kanal | Değiştirilemeyen |
|---|---|
| Trendyol | barkod, `productMainId`, marka, kategori, slicer/varianter öznitelik değerleri |
| n11 | başlık, görsel, kategori, barkod, marka, renk, beden |
| Pazarama | içerik tamamı (ayrı uç yok) |
| Hepsiburada | `hbSku`; güncelleme yalnız belirli statülerde |

### Katman yerleşimi

```
modules/catalog/
  migrations/
    022_product_owner_and_variants.up.sql
    023_channel_publications.up.sql
    024_transfer_templates.up.sql
    025_channel_attributes.up.sql
  internal/
    domain/
      product.go                     ← sahiplik, varyant bağı
      product_variant.go             ← YENİ
      channel_publication.go         ← YENİ  türetilmiş/elle yazılmış
      transfer_template.go           ← YENİ
      channel_attribute.go           ← YENİ  şema, zorunluluk, varyant ekseni
      group_code.go                  ← YENİ  10 karaktere sığan üretim
    application/
      port.go                        ← ChannelProductClient, ChannelCatalogQuery,
                                        ImageStore, ChannelAttributeRepository
      command/
        create_product_handler.go
        update_product_handler.go
        upsert_transfer_template_handler.go
        upload_product_image_handler.go
      query/
        get_product_handler.go
        list_channel_attributes_handler.go
        list_transfer_templates_handler.go
        check_barcode_in_catalogs_handler.go
    infrastructure/
      postgres/
        product_variant_repository.go
        channel_publication_repository.go
        transfer_template_repository.go
        channel_attribute_repository.go
      channel/                       ← YENİ klasör; marketplace/ ile aynı modül
        trendyol_product_client.go
        hepsiburada_product_client.go
        n11_product_client.go
        pazarama_product_client.go
        ideasoft_product_client.go
      image/
        local_store.go               ← yerel disk, gerçek kaynak
        public_host.go               ← ücretsiz host zinciri
```

Yeni modül klasörü AÇILMIYOR. Kanal gönderimi Katalog içinde; sınırı
port çiziyor (ADR-0045 ile aynı gerekçe).

## Goals / Non-Goals

**Goals**

- Tek formdan hem sisteme hem seçilen satıcı × kanal kombinasyonlarına
  ürün hazırlamak
- Kanal kuralını tek yerde tutmak; masaüstünün hiçbir kanal adı bilmemesi
- Gönderilecek değerin gönderilmeden önce ekranda görünmesi
- Beşinci kanal eklenince ekran ve domain kodunun değişmemesi

**Non-Goals**

- Gönderimin kendisi ve sonucunun takibi — ayrı change
- Kanaldaki var olan ilanların çekilip ürüne bağlanması — ayrı change
- Çoklu ürün ekleme, dropshipping ürün yönetimi
- Ürüne tip alanı (ADR-0041 gereği konulmuyor)

## Decisions

### 1 · Ürün firmaya ait, satıcı yalnız ilan tarafında

Ürün, varyant, kalem ve kategori firmanın; ilan, sipariş ve kanal hesabı
satıcının.

Satıcı bu sistemde iki şeyin ortak adı: firmanın kendi birden fazla kanal
hesabı, ve firmanın ürününü kendi hesabında listeleyen iş ortağı
(sözlükte `Seller` = "firmanın ürününü kendi kanal hesabında listeleyen iş
ortağı rolü"). İkisi de ürünün sahipliğini değiştirmiyor.

**Neden ürünü satıcıya bağlı bırakmadık:** aynı ürün üç satıcının
hesabından satılıyorsa üç ayrı ürün kaydı açılırdı. Başlık değişince üç
kez değiştirilirdi, stok üç yerde sayılırdı.

**Ölçüldü:** katalog tablolarının hepsinde `seller_id` var ve hepsi tek bir
değeri taşıyor — `partners.business_partners` içindeki **sahip** kaydını
(rol `owner`). Yani kolon bugün zaten "firma" demek; adı yanlış, davranışı
doğru. Kolon DÜŞMÜYOR, 14 tablo elden geçmiyor.

Ürünün **sahibi** bundan ayrı yeni bir alan: malın kimin olduğu. Firma
kendisi ya da ürünü listelememiz için veren başka bir firma olabilir.

ADR-0036 §10 yürürlükte kalıyor; yalnız katalogdaki filtrenin satıcı değil
firma kimliği olduğu yazılacak. **Karar design.md'de değil yeni bir ADR'de
yazılacak** — ilk görev o.

### 2 · Varyant satılan birim, ürün şemsiye

İlan **varyanta** bağlanır. Sipariş çözümü:
`sipariş satırı → ilan → varyant → kalem → stok`.

**Neden her varyantı ayrı ürün yapmadık:** dört kanalın dördü de
varyantları tek kartta toplayan bir alan istiyor (`productMainId`,
`VaryantGroupID`, `GroupCode`). Ayrı ürün olsalardı o alanı üretecek ortak
bir kayıt olmazdı ve kanalda tek ilan altında renk/beden sunulamazdı.

**Neden varyantsız ürünü varyantsız bırakmadık:** Hepsiburada varyantsız
üründe bile `VaryantGroupID` istiyor. İki ayrı yol tutmak yerine her ürün
en az bir varyant taşıyor.

### 3 · Varyant özellikleri kanalın kendi formundan giriliyor

Varyant kutusunda `+ Özellik Ekle` **yok**. Renk/Beden değerleri her
kanalın kendi öznitelik formundan, kendi listesinden seçiliyor. Varyant
yapan öznitelik kanal kutusunda varyant başına bir satır olarak çiziliyor.

**Neden ortak bir öznitelik modeli kurup kanallara çevirmedik:** çeviri üç
katmanda birden kırılıyor — özniteliğin adı farklı (Beden / Ayakkabı
Numarası / Numara), değer listesi farklı, istenen biçim farklı (kimlik /
metin / yalnız kimlik). Pazarama'da serbest metin kaçışı hiç yok. Daha
önce kullanılan sistem ortak modeli denedi: varyant kutusuna yazılan değer
Trendyol'a ve n11'e hiç gitmedi, hata da verilmedi.

**Bedeli:** 4 kanal × 3 varyant = 12 seçim. Yazması uzun, ama değer o
kanalın kendi listesinden geldiği için asla reddedilmiyor.

### 4 · Kanal kuralı yalnız kanal adaptöründe

Barkod dolgusu, büyük harfe çevirme, liste fiyatı yükseltme, uzunluk
kırpma — hepsi adaptörde. Form adaptöre "bu değerleri göndersem ne gider"
diye soruyor ve dönen cevabı gösteriyor.

**Neden kuralı masaüstüne koymadık:** daha önce kullanılan sistem barkod
dolgusunu hem arayüzde (`padBarcode13`) hem sunucuda (`padBarcodeEAN13`)
ayrı yazmış; kendi belgesinde "birini değiştirirsen diğerini de değiştir"
uyarısı duruyor. İki kopya zamanla ayrışır.

**Neden kuralı domain'e koymadık:** kural kanalın kuralı, bizim değil.
Trendyol yarın 40 karakteri 50 yaparsa domain değişmemeli.

### 5 · Kanal satırının her alanı iki hâlde: türetilmiş / elle yazılmış

Ortak değer değişince **türetilmiş** alanlar yeniden hesaplanıyor, **elle
yazılmış** olanlar korunuyor. Hangisinin elle yazıldığı ekranda görünüyor.

**Neden tek hâl bırakmadık:** elle yazılan korunmasaydı kullanıcının
düzeltmesi sessizce geri alınırdı; hepsi korunsaydı ortak değeri
değiştirmek hiçbir işe yaramazdı.

**Neden satırı ürün düzeyinde tutmadık:** daha önce kullanılan sistem
tam bunu yaptı — override'ları ürün düzeyinde sakladı, arayüzde varyant
düzeyinde topladı, yalnız ilk varyantın satırını okudu ve bütün
varyantlara bastı. Çok varyantlı üründe sessiz veri kaybı. Satır
`(varyant × kanal)` düzeyinde duruyor.

### 6 · Barkod son eki kullanıcının inisiyatifinde, form uyarıyor

Barkoda kanal son eki (`_TY`, `_HB`…) eklenebiliyor; türetilmiş
varsayılan, kullanıcı silebiliyor. Form gönderimden önce barkodu kanalın
kataloğunda arıyor ve sonucu ⓘ işaretinde söylüyor.

Gerekçe: Trendyol ortak ürün kataloğu üzerinden çalışıyor, anahtar barkod.
Aynı ürünü satanlar tek sayfada buluşuyor; o sayfada birikmiş yorumlar ve
arama sıralaması var (buybox). Son ek eşleşmeyi bozuyor ve sıfırdan yeni
sayfa açılıyor.

**Neden son eki tamamen yasaklamadık:** ortak katalogda olmayan ürün için
son ek zararsız — eşleşecek sayfa zaten yok. Kural değil, uyarı.

**Neden engellemedik, uyardık:** hangi ürünün ortak sayfada durmasının
daha iyi olduğu ticari bir karar, teknik değil.

### 7 · Varyant grup kodu üretiliyor, kesilmiyor

10 karaktere sığan, çakışmayan kısa bir kod üretiliyor; bir kez üretilip
saklanıyor ve bir daha değişmiyor.

**Neden insan okunur kodu kesmedik:** Pazarama'nın `GroupCode` alanı 10
karakter ve aynı grup kodu aynı ürün kartı demek. Daha önce kullanılan
sistem uzun kodu kesiyordu (`360MamaKabi` → `360MamaKab`); iki ayrı ürünün
ilk 10 karakteri aynı olduğunda Pazarama ikisini tek kartta birleştirir.

**Neden değişmez:** grup kodu kartın kimliği. Değişirse kart bölünür ve
eski karttaki yorumlar kopar.

### 8 · Aktarım şablonu satıcı × kanal başına

**Neden kanal başına yapmadık:** her satıcının kendi kanal panelindeki
depo adresi, kargo anlaşması ve şablon adı farklı. Daha önce kullanılan
sistem şablonu yalnız kanal başına tutmuş ve tek satıcıya göre yazmış.

Şablonun alanları kanaldan geliyor; dördü farklı şey istiyor (Trendyol
kargo kodu + iki depo adresi, Hepsiburada üç kargo firması + adres
etiketi, n11 panel şablonunun **adı**, Pazarama yalnız desi).

**Neden ortak bir şablon şekli tanımlamadık:** ortak şekil dördünün
birleşimi olurdu ve her kanalda alanların çoğu boş dururdu.

### 9 · Görsel: yerel disk kaynak, herkese açık adres tek kullanımlık

Kanal bizden dosya kabul etmiyor, adres istiyor ve kendisi indiriyor.
Dosya yerelde duruyor; her gönderimden önce herkese açık bir adrese
yükleniyor ve adres doğrulanıyor.

Host sırası **ömre göre**: catbox (süresiz) → 0x0 (30-365 gün) →
litterbox (72 saat) → uguu (~3 saat).

**Neden daha önce kullanılan sistemin sırasını almadık:** o sıra tam ters
(`uguu → pomf → 0x0 → litterbox → catbox`), yani ilk denenen dosyayı en
çabuk silen host. Trendyol'un onay süreci 36-48 saat sürebiliyor; o
pencerede görsel yeniden istenirse adres ölü.

**Neden nesne depolama (S3/R2) kurmadık:** günde 4-5 ürün yükleniyor; bu
ölçekte hesap, anahtar ve kurulum adımı eklemek karşılıksız yük.
`ImageStore` port'u duruyor, ölçek büyüyünce tek adaptör yazılır.

**Neden kendi sunucumuzu açmadık:** uygulama müşterinin kendi makinesinde
çalışıyor; o makinenin internetten erişilebilir olması çoğu kurulumda yok.

### 9b · Yüklenen görsel KİMLİKLE taşınıyor, yolla değil

Yükleme ucu `image_id` döndürüyor; ürün kaydedilirken istemci o kimliği
geri gönderiyor ve sunucu yerel yolu ondan çözüyor.

**Neden yolu döndürmedik:** sunucunun dosya yolu istemciye sızar
(ADR-0036 §15 aynı gerekçeyle hata cevaplarında yol yasaklıyor).

**Neden yolu istemciden almadık:** istemci istediği yolu yazabilirdi.
Kimlik ise bizim ürettiğimiz dosya adı ve depo, kökün dışına çıkılmadığını
ayrıca doğruluyor.

**Neden adresten geri çözmedik:** ücretsiz host dosyayı kendi rastgele
adıyla yayınlıyor; adresten yerel dosyaya geri eşleme sessizce yanlış
sonuç verirdi. Daha önce kullanılan sistemin `localMediaPathForURL`
fonksiyonu tam bu yüzden kırılgandı.

### 10 · Kanal listesi veriden geliyor

Kanal adı, rengi, ürün yükleme desteği — hepsi veri. Masaüstünde kanal
adı geçen `if` yazılmıyor. Ürün yükleme desteği olmayan kanal listede
görünüyor ama kutusunda sebebi yazıyor.

**Neden gizlemedik:** kullanıcı bağladığı kanalı listede göremezse
bağlantının bozuk olduğunu sanıyor.

## Risks / Trade-offs

| Risk | Azaltma |
|---|---|
| Kanal API'si belgelenmemiş sınır taşıyor (başlık uzunluğu, KDV listesi, görsel boyutu) → sessiz kırpma ya da ret | Belgede olmayan sınır **koda yazılmıyor**. Kanalın döndüğü doğrulama mesajı kullanıcıya olduğu gibi gösteriliyor |
| Ücretsiz görsel host'u kapanır ya da yasaklar | Yerel dosya kaynak; zincirde dört host var; `ImageStore` port'u adaptör değişimine açık |
| Trendyol iade/sevkiyat adres ucu **saatte 1 istek** | Adres listesi önbelleğe alınıyor; şablon formu her açılışta çağırmıyor |
| Var olan ürün ve kalem verisinin varyant katmanına taşınması | Migration tek yönlü değil: `down` yazılıyor ve canlı geliştirme veritabanında `BEGIN…ROLLBACK` içinde denenecek |
| 4 kanal × N varyant öznitelik seçimi kullanıcıyı yoruyor | Zorunlular üstte, opsiyoneller kapalı; değer bir kez seçilince kategori başına hatırlanabilir (ileride) |
| Pazarama içerik güncellemesi kabul etmiyor | Form doğrulaması Pazarama için daha sıkı; eksik alanla gönderim engelleniyor |

## Migration Plan

1. Yeni ADR: kayıt sahipliğinin katalog ile ilan arasında bölünmesi.
   ADR-0036 silinmez; §10'un hangi kayıtlar için yürürlükte kaldığı
   başına yazılır.
2. `022` — `catalog.products`: ürünün **sahibi** için alan eklenir ve var
   olan kayıtlarda firma kaydıyla doldurulur. `seller_id` yerinde kalır.
3. `022` — `catalog.product_variants` açılır; var olan her ürün için tek
   varyant üretilir, barkod ve fiyat oraya taşınır.
4. `023`, `024`, `025` — kanal yayını, şablon ve öznitelik tabloları.
5. Her migration canlı geliştirme veritabanında `BEGIN…ROLLBACK` içinde
   denenir; kısıt davranışları tek tek doğrulanır.
6. Masaüstü en sonda: önce derlenip ekrana çıkar, ağır testler sona
   bırakılır.

## Open Questions

- Öznitelik değerinin kategori başına hatırlanması (bir kez seçilince
  sonraki üründe hazır gelmesi) bu change'de mi, sonra mı? Spec'i ve
  görev listesini değiştirmiyor; ekranın üstüne sonradan eklenebilir.
- **IdeaSoft hangi API ile bağlanacak?** Belgeler bulundu ve eklendi.
  Ürün `POST /api/products`, görsel `POST /api/product_images` ile base64
  olarak gidiyor (azami 8 görsel, `sortOrder` 1–8). Varyant ayrı kayıt
  tipi değil: varyant da bir ürün, ana ürüne `parent` ile bağlanıyor.

  **Görsel adresi sorunu:** Store API görselin herkese açık adresini
  DÖNDÜRMÜYOR — yalnız dosya adı ve dizin parçaları veriyor. Admin API
  `originalUrl` ve `thumbUrl` alanlarını veriyor. Yani IdeaSoft'u görsel
  barındırma yeri olarak kullanmak Admin API'ye bağlanmayı gerektiriyor.

  Bu change'de IdeaSoft **görsel barındırma yeri olarak kullanılmıyor**;
  9. karardaki ücretsiz host zinciri geçerli. IdeaSoft'un hangi API ile
  bağlanacağı ayrı bir karar ve kanal adaptörü yazılırken verilecek.

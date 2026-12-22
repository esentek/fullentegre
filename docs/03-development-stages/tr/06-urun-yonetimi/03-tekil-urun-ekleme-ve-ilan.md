# Tekil ürün ekleme ve ilan

- **Tarih:** 2026-12-13
- **Ekran:** Tekil Ürün Ekle · Aktarım Şablonları
- **OpenSpec change:** `19-tekil-urun-ekleme-ve-ilan`

## Ne istendi

Ürünün sisteme bir kez girilip aynı ekrandan birden fazla pazaryerine ve
web sitesine ilan olarak çıkabilmesi. Daha önce kullanılan bir sistemden
kopya çekiliyor ama orada sessizce yanlış çalışan yerler düzeltilecek.

Ekranın tarif edilen hâli:

- Genel bilgiler kutusunda ürün başlığı, kategori, marka, etiketler, ürün
  açıklaması ve ürün görselleri. **Açıklama ve görsel de zorunlu**; ikisi
  olmadan hiçbir kanala ürün açılamıyor.
- "Ürün tipi" diye bir alan yok. Tip bir maliyet sınıfı; ürünün kendi
  özelliği değil (ADR-0041). Onun yerine ürün kalemleri ve kalem reçetesi
  duruyor.
- Varyant, ürünün kendisi demek: barkod, satış fiyatı, stok varyantta.
- Her pazaryerinin kendi bölümü var; bölümün altında **satıcı** ve o
  satıcının **gönderim şablonu** seçiliyor. Alanlar statik değil, kanalın
  kendi kategorisinden geliyor.
- Varyant sayısı kaçsa her kanal bölümünde o kadar satır oluyor.
- Ortak değer kanal kuralından geçip kanal satırına **türetiliyor**;
  kullanıcı bir alanı elle yazdıysa o alan ortak değer değişse bile
  **korunuyor**.
- Görseli kullanıcı bilgisayarından yüklüyor; sistem onu herkese açık bir
  adrese çevirip kanala o adresi veriyor.
- Ürün sahibi ayrı bir alan: mal uygulamayı kullanan firmanın olabileceği
  gibi başka bir firmanın da olabiliyor.

## Ne yapıldı

### Kayıt sahipliği ikiye ayrıldı

- Katalog (ürün, kalem, kategori, marka) **firmaya** ait; ilan, sipariş ve
  kanal hesabı **satıcıya** ait (ADR-0048). Ürün ayrıca bir **ürün sahibi**
  alanı taşıyor: malın kimin olduğu, kaydın kimin olduğundan ayrı.
- `seller_id` kolon adı on dört tabloda olduğu gibi kaldı; anlamı ADR'de
  yazıldı. Yeniden adlandırmanın bedeli kazancından büyük.

### Varyant ürünün kendisi oldu

- `products` tablosundan `barcode`, `sale_price` ve `vat_rate` kalktı;
  üçü de `catalog.product_variants` tablosuna taşındı. Var olan her ürün
  için bir varyant üretildi, veri kaybı olmadı.
- Ürün bir **grup kodu** taşıyor: aynı ürünün varyantlarını kanalda bir
  arada tutan on haneli kod. Alfabede karıştırılabilen harf ve rakam yok
  (0, 1, I, O, l).
- Barkod ürün içinde tekil; boş barkod serbest, çünkü kanala göre barkodu
  olmayan varyant olabiliyor.

### Kanal satırı varyant başına tutuluyor

- `catalog.channel_publications`: her **varyant × kanal** için bir satır.
  Daha önce kullanılan sistem satırı ürün düzeyinde tutuyor ve yalnız ilk
  varyantın değerini saklıyordu.
- Her alanın yanında ayrı bir **elle yazıldı** işareti var. Ortak değer
  değişince türetilmiş alanlar yeniden hesaplanıyor, işaretli alanlara
  dokunulmuyor.
- Kanal kuralı yüzünden değişen her alan **not** olarak dönüyor: hangi
  değerin neye dönüştüğü ve sebebi ekranda yazıyor. Sessiz kırpma yok.
- Kanal kuralları tek yerde, dört adaptörde (`trendyol`, `hepsiburada`,
  `n11`, `pazarama`). Ekran hiçbir kanal kuralı bilmiyor.

### Aktarım şablonu ayrı bir ekran oldu

- `catalog.transfer_templates`: satıcı × kanal başına şablon; kargo
  firması ve iade adresi gibi alanlar şablonda duruyor. Şablon adı aynı
  satıcıda tekil, farklı satıcılarda serbest.
- Ürün formunda kanal seçilince o kanalın şablonu seçiliyor; şablonsuz
  gönderim hazırlanmıyor. Başka satıcının şablonu seçilemiyor.
- Satıcı seçilince o satıcının depo adresleri geliyor ve saklanıyor.

### Öznitelikler kanalın kendisinden geliyor

- `catalog.channel_category_attributes` ve `channel_attribute_options`:
  kanalın kategori şeması saklanıyor, bir haftadan bayatsa yeniden
  çekiliyor. Kullanıcı isterse elle tazeleyebiliyor.
- Zorunlu öznitelikler formun üstünde açık; opsiyoneller kapalı duruyor.
  Varyant ekseni olan öznitelik (renk, beden gibi) varyant başına
  soruluyor, diğerleri ürün düzeyinde.
- Marka adı her kanal için ayrıca çözülüyor. Çözülemezse kayıt durmuyor,
  **uyarı** dönüyor — kanal panelinde aranacak bir hata olmuyor.

### Görsel: yerel kopya asıl kaynak

- Kullanıcı dosyayı bilgisayarından yüklüyor. Biçim **içerikten**
  doğrulanıyor, uzantıya güvenilmiyor; dosya adını sistem üretiyor.
- Dosya yerele yazılıyor ve asıl kaynak orada duruyor. Kanala verilen
  herkese açık adres tek kullanımlık: gönderimden önce ayakta olduğu
  sınanıyor, ölü bulunursa yerelden yeniden yükleniyor.
- İstemciye yerel yol değil **kimlik** dönüyor; yol sunucuda çözülüyor.
  Sunucunun dosya yolu istemciye sızmıyor ve istemci istediği yolu
  yazamıyor.
- Barındırma zinciri ömre göre sıralı. Daha önce kullanılan sistemin
  sırası tam tersiydi: ilk denenen host dosyayı en çabuk silendi ve ürün
  kanalın onayını beklerken görsel ölüyordu.

## Context ve kod

| | |
|---|---|
| Context | `Katalog` · `Sales Platform Accounts` |
| Aggregate | `Product` (ürün sahibi, grup kodu, varyantlar, görseller), `ProductVariant`, `ChannelPublication`, `ChannelTarget`, `TransferTemplate`, `ChannelAttributeValue`, `ProductImage` |
| Şema ve tablo | `catalog.product_variants`, `catalog.channel_publications`, `catalog.product_channel_targets`, `catalog.channel_attribute_values`, `catalog.transfer_templates`, `catalog.channel_warehouse_addresses`, `catalog.channel_category_attributes`, `catalog.channel_attribute_options`, `catalog.product_images`, `catalog.products` (iki yeni kolon, üç kolon kalktı) |
| Mekanizma | dört migration (022–025) · kanal kuralı adaptörleri · marka çözümleyici · görsel barındırma zinciri · şema tazeleme (yaşa bakan) · hız sınırı |

## Ölçülenler

- Ekran testleri: **91 test, hepsi geçiyor.**
- Alan ölçümü: kanal satırındaki alanların hepsi görünür ve aynı kanalda
  aynı genişlikte (barkod 150, satıcı stok kodu 140, fiyat 104 piksel);
  satır yüksekliği en az boyutuna eşit, yani hiçbir şey sıkışmıyor.
- Uçtan uca (gerçek PostgreSQL): üç varyant × iki kanal altı satır
  üretiyor; elle yazılan değer komşu satırlara bulaşmıyor; ortak değer
  değişince türetilmiş yenileniyor, elle yazılan korunuyor; varyant
  silinince kanal satırı düşüyor; yüklenen görselin yerel kopyası ve
  adresi birlikte saklanıyor.
- Görsel zinciri uçtan uca: yükleme ucundan geçen dosya yerele yazılıyor,
  adresi üretilip doğrulanıyor, adres öldüğünde yerelden yeniden
  yükleniyor.

## Bu sırada yakalanan iki hata

- Yükleme ucu görselin kimliğini `path.Base` ile çıkarıyordu. Windows'ta
  ters bölü ayraç sayılmadığı için **bütün yol** kimlik olarak dönüyordu
  ve ürün kaydedilirken yol çözülemiyordu. `filepath.Base` ile düzeltildi.
- Ürün okunurken görselin kimliği hiç dönmüyordu. Düzenleme ekranı ürünü
  okuyup aynı listeyi geri gönderdiği için yüklenmiş görsel **ikinci
  kaydetmede kaynağını kaybediyordu.**

## Uygulanan kararlar

- [ADR-0048](../../../02-architecture/adr/tr/0048-katalog-firmanin-ilan-saticinin.md) kataloğun firmaya, ilanın satıcıya ait olması
- [ADR-0041](../../../02-architecture/adr/tr/0041-katalog-kalem-modeli.md) kalem modeli (ürün tipi alanının olmaması)
- [ADR-0036](../../../02-architecture/adr/tr/0036-guvenlik-tabani.md) kayıt sahipliği, dosya adının sunucuda üretilmesi
- [ADR-0040](../../../02-architecture/adr/tr/0040-use-case-yerlesimi.md) use case yerleşimi
- [ADR-0016](../../../02-architecture/adr/tr/0016-veritabani.md) modül başına ayrı şema, şemalar arası yabancı anahtar yok
- [ADR-0006](../../../02-architecture/adr/tr/0006-port-yerlesimi.md) port yerleşimi
- [ADR-0046](../../../02-architecture/adr/tr/0046-kosullu-kategori-eslesmesi.md) koşullu kategori eşleşmesi
- [ADR-0021](../../../02-architecture/adr/tr/0021-dayaniklilik.md) dayanıklılık (barındırma zincirinde doğrulama ve yedek)

---

## 2026-12-14 · Ekran turu: kategori paneli, pazaryeri kuralları, yerleşim

**OpenSpec change:** `19-tekil-urun-ekleme-ve-ilan`

**Ne istendi:** Ekran tek tek gözden geçirildi ve kullanıcının kendi
kullandığı eski sisteme göre düzeltmeler istendi. Üç tur sürdü.

**Ne yapıldı:**

- **Kategori seçimi açılır panel oldu.** Kutuya tıklanınca panel
  açılıyor: üstte arama kutusu, altında kaynak adı ve kategoriler. Alt
  kategorisi olanın sağında ok; tıklanınca içine iniliyor ve üstte geri
  tuşu çıkıyor. Arama kaynakta yapılıyor, silinince ağaca dönülüyor.
- **Pazaryeri alan kuralları ekrana taşındı ama ekranda yaşamıyor.**
  Dört kanal adaptörüne `Describe()` eklendi, yeni bir uç
  (`GET /catalog/channel-rules`) bunları veriyor ve her alanın yanındaki
  ⓘ bu listeden doluyor. Beşinci kanal eklendiğinde masaüstünde tek
  satır değişmiyor.
- **Türetilmiş değer kaydetmeden görünüyor.** `POST /catalog/channel-preview`
  ortak değerleri kanal kuralından geçirip sonucu döndürüyor; hiçbir
  şey yazmıyor. Kullanıcı varyantı doldurup "Ekle" dediği anda satırlar
  gerçek değerle doluyor. Ekran kuralı bilmiyor.
- **Kanal ekleri satıcı koduna da gidiyor:** `_ty`, `_hb`, `_n11`,
  `_pa`. Hepsiburada barkoda ek almıyor (on üç hane zorunlu), satıcı
  kodunu büyük harfe çevirip ek veriyor.
- **Gönderimi olmayan pazaryeri satır açmıyor.** `Platform` tipine
  `SupportsProductUpload()` eklendi; Amazon, İdefix, PttAVM ve İdeaSoft
  kapalı duruyor ve sebebi yazıyor. Kargo entegrasyonu (Kargonomi) ise
  `IsSalesChannel()` ile listeden tamamen çıkıyor.
- **Form hâli korunuyor:** sayfadan çıkıp dönünce girilen hiçbir şey
  silinmiyor; yalnız kaydedilince temizleniyor.
- **Yerleşim:** kartlar sayfanın %80'inde, bölümler katlanabilir, her
  bölümün kendi zemini var, pazaryeri kutusunun içinde çerçeveli
  "Kategori ve Özellikler" ile "Satıcı ve Gönderim Şablonu" kutuları
  duruyor. Etiket varyantın üstünde kendi satırında.
- **Nunito** fontu uygulamanın içine gömüldü (OFL lisansıyla).

**Bu turda yakalanan hatalar:**

- Ürün formu menüden açıldığında firma kimliği alamıyor ve hiçbir
  yükleme yapmıyordu; bütün kutular sessizce boş kalıyordu. Testler
  formun içini sınıyor, forma GİRİLEN YOLU sınamıyordu. Sahte bir API
  istemcisi eklendi ve açılış zinciri baştan sona test edildi.
- Satıcıları çizen fonksiyon vardı ve testi de vardı ama üretimde
  kimse çağırmıyordu.
- Ürün sahibi kutusu tedarikçi listesini çekiyordu.
- Yüklenen görselin kimliği okuma yolunda hiç dönmüyordu; düzenleme
  ekranı ikinci kaydetmede görselin kaynağını kaybediyordu.

**Context ve kod:**

| | |
|---|---|
| Context | `Katalog` · `Sales Platform Accounts` |
| Yeni uç | `GET /catalog/channel-rules` · `POST /catalog/channel-preview` |
| Şema ve tablo | değişmedi |
| Mekanizma | kanal kuralı adaptörleri · platform yetenek bayrakları |

**Kararlar:**
[ADR-0048](../../../02-architecture/adr/tr/0048-katalog-firmanin-ilan-saticinin.md)
kataloğun firmaya ait olması ·
[ADR-0040](../../../02-architecture/adr/tr/0040-use-case-yerlesimi.md) use case
yerleşimi (gövdeli sorgu `query/` altında) ·
[ADR-0006](../../../02-architecture/adr/tr/0006-port-yerlesimi.md) port yerleşimi

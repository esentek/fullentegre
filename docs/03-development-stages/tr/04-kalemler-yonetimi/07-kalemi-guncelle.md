# Kalemi Güncelle

- **Tarih:** 2026-12-12
- **Ekran:** Asıl Kalemler › İşlemler › Kalemi Güncelle
- **OpenSpec change:** `12-ana-kalem-icerigi` · `13-kalem-ekranlari` · `14-hareket-gecmisi`

## Ne yapıyor

Bir asıl kalemin bütün tanımı burada duruyor. Sayfa iki sekmeli:

- **Temel Bilgiler** — kalemin ne olduğu
- **Hareket Geçmişi** — kalemin defteri

İkinci sekme yalnız var olan bir kalemde görünüyor. Yeni kalem açılırken
defteri yok, sekme de yok.

## ASIL KALEM BİLGİLERİ

Temel Bilgiler sekmesindeki ana bölüm. Alanlar üç öbekte duruyor.

### Kimlik

| Alan | Ne yazılıyor |
|---|---|
| **Asıl kalem adı** | Tedarikçinin verdiği uzun ad. `Navigator A4 80 gr Top`. |
| **Stok kodu** | Bu sistemin ürettiği kod. Satıcı içinde tekil. |
| **Barkod** | Kalemin barkodu. |
| **Birim** | Adet, Kilogram, Top… Hareket varsa kilitli. |

### Satın alma

| Alan | Ne yazılıyor |
|---|---|
| **Tedarikçi ismi** | Listeden seçiliyor; yoksa `Yeni tedarikçi ekle` ile o anda açılıyor. |
| **Tedarikçi markası** | Aynı şekilde listeden ya da yerinde. |
| **Tedarikçi barkodu** | Malın kutusunda yazan kod. Stok kodunun ve barkodun yerine geçmiyor; tekillik aranmıyor çünkü aynı mal her tedarikçide başka barkodla gelebiliyor. |
| **Birim maliyeti** | Satın alırken ödenen birim fiyat. |
| **Üretim maliyeti** | Ürettirirken ödenen birim fiyat. Satın alma fiyatından ayrı: aynı kalemi bir gün hazır alıyorsun, bir gün ürettiriyorsun. |
| **Satın alma linki** | Tedarikçinin ürün sayfası. |
| **KDV oranı** | Bu kalemin oranı. |

Bu alanlardaki değerler **son kullanılan** değerler. Stok girişi yapıldığında
girilen tedarikçi, marka, barkod, maliyet, link ve KDV kalemin üstüne de
yazılıyor — yeni girişte kutular boş gelmesin diye. Geçmişi bu değerler
anlatmıyor; geçmişi hareketler anlatıyor ve her hareket kendi değerlerini
üstünde dondurmuş durumda.

### Miktar ve eşik

| Alan | Ne yazılıyor |
|---|---|
| **Başlangıç miktarı / Güncel Miktar** | Kalemin tek hareketi açılışsa `Başlangıç miktarı` ve düzeltilebilir. Üzerine giriş çıkış bindiyse `Güncel Miktar` oluyor. |
| **Kritik stok** | Altına inince uyarı veren eşik. |
| **Açıklama** | Serbest not. |

## Eldeki miktar kutusuna dokununca ne oluyor

Kutudaki sayı değiştirilip kaydedildiğinde sistem **ne demek istediğini
soruyor**. İki ayrı iş var ve ikisi deftere farklı yazıyor:

```
Eldeki miktar değişti
76  →  30 Adet

Bu değişiklik ne anlama geliyor?

┌──────────────────────────┐  ┌──────────────────────┐
│  Önceki Girişi Düzelt    │  │  Yeni Sayım Gir      │
└──────────────────────────┘  └──────────────────────┘
 "Yanlış yazmışım, 76         "Saydım, 30 çıktı"
  değil 30'du"
 Son girişin miktarı          Aradaki fark hareket
 düzeltilir, hareket          geçmişine Sayım Farkı
 geçmişine yeni satır         olarak yazılır; geçmiş
 eklenmez.                    satırlar değişmez.
```

Neden soruluyor: iki durum ekranda aynı görünüyor ama defterde bambaşka.
Sistem kendi başına karar verseydi birinde defter yanlış olurdu. Soru her
değişiklikte çıkıyor, tahmin yapılmıyor.

## Kalem özellikleri

Kalemin serbest tanımlı alanları. `+ Kalem Özellik Değeri Ekle` ile
ekleniyor.

Her özellik bir **ad** ve bir **değer** taşıyor. Ad serbest: `renk`,
`gramaj`, `boy`, `mikron`, `lot`, `son kullanma`, `beden`, `A4 Kağıdı Adedi`.
Kodda hiçbir özellik adı yazmıyor.

Değerin üç türü var:

| Değer türü | Ne demek |
|---|---|
| **Metin** | Düz yazı. `mavi`, `L beden`. |
| **Sayı** | Sayısal değer. Reçete ölçüsü olarak seçilebiliyor. |
| **Sistem değişkeni** | Değeri başka değerlerden **hesaplanan** özellik. Bir formül taşıyor. |

Neden serbest alan: bu sistem tek bir sektöre ait değil. Poşet satıcısının
`mikron`u, tekstilcinin `beden`i, gıdacının `son kullanma`sı var. Hepsini
kolon olarak açmak mümkün değil.

### Sistem değişkeni ve formül kurucu

Sistem değişkeni seçilince `Formül Gir` düğmesi çıkıyor ve formül kurucu
penceresi açılıyor.

Formül **yazılmıyor, kuruluyor**: kullanıcı değişkeni listeden seçiyor,
işlemi düğmeden seçiyor, parantezi düğmeden açıp kapatıyor. Bu yüzden
sözdizimi hatası, yanlış yazılmış değişken adı ve öğrenilecek bir mini dil
yok.

Formülde kullanılabilecekler:

- **Sabit sayı** — `0,25`
- **Formun bir alanı** — `Başlangıç Miktarı`, `KDV Oranı`
- **Aynı kalemin sayısal bir özelliği** — `A4 Kağıdı Adedi`
- **Başka bir kalemin değeri** — "bu poşete bir A4 kağıdının çeyreği giriyor"
  demek için A4 kaleminin değerini okumak gerekiyor
- **Bir ana kalemin toplamı**
- **Dört işlem ve yüzde**

Başka kalemin değeri **kimlikle** saklanıyor, sayı kopyalanmıyor. O kalemin
miktarı değiştiğinde formülün sonucu kendiliğinden değişiyor. Kullanıcı sayıyı
elle kopyalasaydı her değişiklikte yanlışa düşerdi.

## Kalem reçetesi

Kalemin neyden oluştuğunu söyleyen satırlar. `+ Bileşen Ekle` ile
ekleniyor.

Bileşen seçicide kalemler **ana kalemleri altında gruplanmış** olarak
duruyor. Hem bir ana kalemin tamamı hem de tek bir asıl kalem
seçilebiliyor. Listede her satırın `MEVCUT STOK`u yazıyor; fiş satırına hangi
kalemi koyacağına ona bakarak karar veriliyor.

Bir reçete satırı üç şeyden oluşuyor:

```
┌──────────────────┬───────────┬──────┬──────────────────────────┐
│ A4 Kağıt         │ × çarpı   │ 0,25 │ Ana Kalem Cinsinden      │
│ (bileşen)        │ (işlem)   │(sayı)│ Toplam (ölçü)            │
└──────────────────┴───────────┴──────┴──────────────────────────┘
→ "1 adet üretmek için 0,25 yaprak A4 Kağıt"
```

**İşlem** beş seçenekli: `× çarpı`, `÷ bölü`, `+ artı`, `− eksi`, `% yüzde`.
Normal durum çarpı; bölü "420 kiloyla 18.000 adet çıkıyor" gibi durumlarda
kullanılıyor.

**Ölçü** sayının neyin sayısı olduğunu söylüyor:

| Ölçü | Örnek |
|---|---|
| **Kalemin kendi birimi (Kilogram)** | `0,30 kg` bobin |
| **Ana Kalem Cinsinden Toplam** | `0,25 yaprak` — top değil |
| **A4 Kağıdı Adedi** gibi bir özellik | o özelliğin cinsinden |

Ölçü listesi sunucudan geliyor ve **kalemin kendi verisinden** doluyor. Kodda
hiçbir ölçü adı yazmıyor.

Bileşen bir **ana kalem** ise ölçü listesi yalnız altındaki bütün kalemlerde
bulunan özellikleri gösteriyor. Sebebi: kategorinin altından hangisinin
tüketileceği FIFO ile üretim anında belli oluyor. Yalnız birinde olan bir
özellik seçilirse öteki kalemin sırası gelince ölçü okunamaz ve üretim hata
verir.

Varsayılan ölçü satırın türüne göre: ana kalem satırı `Ana Kalem Cinsinden
Toplam`, asıl kalem satırı `Kalemin kendi birimi`.

Satırın yanında bileşenin **kendi defterindeki** miktarı da yazıyor:
`Kendi defterinde: 597 Kilogram`. Reçetedeki ölçü farklı olduğunda iki sayıyı
karıştırmamak için.

## Ana Kalem Cinsinden Toplam Miktar

Bu, kalemin özel bir **sistem değişkeni**. Adı sabit:
`Ana Kalem Cinsinden Toplam`.

Ne işe yarıyor: kalemin kendi birimindeki miktarını, ana kaleminin ortak
cinsine çeviriyor.

```
Copy Master A4 Top       5 top
  A4 Adedi özelliği    100 (yaprak/top)

  Ana Kalem Cinsinden Toplam = Başlangıç Miktarı × A4 Adedi
                             = 5 × 100
                             = 500 yaprak
```

Üç yerde okunuyor:

1. **Ana Kalemler** sayfasının `TOPLAM` kolonu — altındaki kalemlerin bu
   formül sonuçları toplanıyor.
2. **Reçete ölçüsü** olarak — `0,25 yaprak` demek için gereken cins bu.
3. **Bileşen seçici** ve **üretim detayı** pencerelerinde — ortak cinsten
   karşılaştırma.

Formül kurulmamışsa değer **boş**, sıfır değil. Bir kalemin kusurlu formülü
bütün ekranı düşürmüyor; yalnız o satırın değeri boş kalıyor.

## Hareket Geçmişi sekmesi

Kalemin defteri. İki yön sekmesi var: **Açılış ve Giriş** · **Çıkış**. İkisi
ayrı duruyor çünkü aynı tabloda karışınca hangi satırın bakiyeyi artırdığı
okunamıyordu.

Kolonlar: `İşlem` · `Kalem adı` · `Stok kodu` · `Barkod` · `Birim` ·
`Miktar` · `Tedarikçi markası` · `KDV oranı` · `Tarih` · `Detay` ·
`İşlemler`.

Her satırda üç düğme var:

| Düğme | Ne yapıyor |
|---|---|
| **Detay** | Hareketin dondurulmuş bilgilerini pencerede açıyor: o günkü tedarikçi, marka, fiyat, KDV. Kalemin bugünkü değerleri ayrı bir bölümde, dondurulmuşlardan ayrı duruyor. |
| **Düzelt** | Ters hareketi **ve** doğrusunu birlikte yazıyor. "Hareket olmalıydı ama yanlış girilmiş" demek. |
| **Geri Al** | Yalnız ters hareketi yazıyor. "Hareket hiç olmamalıydı" demek. |

Açılış satırında `Geri Al` yok: açılış defterin başlangıç noktası, geri
alınamıyor ve düzeltilemiyor. Düzeltmesi Temel Bilgiler sekmesindeki miktar
kutusundan yapılıyor.

### Geri alınanları göster

Bir kutu var ve **varsayılanı kapalı**. Sebebi: bir düzeltme üç satır ediyor —
asıl hareket, tersi, doğrusu. Kullanıcı günlük işte yalnız yaşayan hareketi
görmek istiyor.

Kapanmış satırlar silinmiyor, yalnız gizleniyor. Bakiye hesabı da
değişmiyor: kapanmış hareket ve tersi birbirini sıfırlıyor.

### (temsilî) satırlar

Üretim tüketimi satırları `(temsilî)` diye işaretli. Bu satırlar deftere
yazılıyor ama **eldeki miktarı düşürmüyor**.

Neden var: "bu kalem ürettiklerimde ne kadar kullanılmış sayılır" sorusunun
cevabı. Kutunun yanındaki `Üretim Sonucu Temsilî Miktar` düğmesi bunun
ayrıntısını açıyor — hangi kalemin üretiminde ne kadar gitmiş sayıldığı ve
sonrasında temsilî olarak ne kaldığı.

## Context ve kod

| | |
|---|---|
| Context | `Katalog` · `İş ortakları` (tedarikçi ve marka, gateway ile) |
| Aggregate | `Item`, `ComponentLine`, `StockMovement`, `ProductionRecord` |
| Value object | `Quantity`, `Money`, `ComponentBasis`, `Attribute`, `Token` |
| Şema ve tablo | `catalog.items`, `catalog.item_attributes`, `catalog.component_lines`, `catalog.stock_movements`, `catalog.production_records`, `catalog.production_components` |
| Mekanizma | formül çözümü · dondurulmuş alanlar · ters hareket · sayım farkı · reçete ölçüsü |
| Masaüstü | `itemeditform` · `itemrowform` · `formulabuilder` · `componentpickerdialog` · `movementdetaildialog` · `representativeusedialog` · `dialogs` |

## Uygulanan kararlar

- [ADR-0041](../../../02-architecture/adr/tr/0041-katalog-kalem-modeli.md) kalem modeli, defter, reçete
- [ADR-0040](../../../02-architecture/adr/tr/0040-use-case-yerlesimi.md) command / query ayrımı
- [ADR-0036](../../../02-architecture/adr/tr/0036-guvenlik-tabani.md) kayıt sahipliği
- [ADR-0025](../../../02-architecture/adr/tr/0025-dogrulama.md) doğrulama tek yerde
- [ADR-0012](../../../02-architecture/adr/tr/0012-gateway.md) tedarikçi ve marka listesi gateway ile
- [ADR-0005](../../../02-architecture/adr/tr/0005-katmanlar.md) formül çözümü `domain/` içinde, üçüncü parti yok

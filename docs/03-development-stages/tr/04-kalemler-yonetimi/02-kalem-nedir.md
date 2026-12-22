# Kalem nedir

- **Tarih:** 2026-12-12
- **Ekran:** Kalemler Yönetimi (sözlük)
- **OpenSpec change:** `10-katalog-kalem-modeli` · `12-ana-kalem-icerigi` · `13-kalem-ekranlari`

Bu dosya ekranları anlatmıyor. Ekranlarda geçen kelimelerin ne demek olduğunu
anlatıyor. Sonraki dosyalar bu kelimeleri tanımlamadan kullanıyor.

## Kalem

**Kalem**, depoya giren ve sayılan her şeydir. Bobin, A4 kağıdı, granül,
kargo kutusu, koli bandı, kesme bıçağı — hepsi birer kalem.

Eski sistemde bunlara "bileşen" deniyordu ve ayrı ayrı tutuluyordu: ham madde
bir yerde, yarı mamul başka yerde, sarf malzemesi üçüncü yerde. Bu sistemde
hepsi **tek bir kayıt tipi**: `kalem`.

Neden tek tip: bir kalemin ham madde mi yarı mamul mü olduğu kalemin kendi
alanı değil, **nerede durduğunun** sonucu.

- Bir kalemin içeriği yoksa ve başka kalemlerin içinde kullanılıyorsa, o ham
  maddedir.
- Bir kalemin içeriği varsa, o yarı mamuldür.

İkisi de sonradan değişebilir. "Granül" bugün ham madde, yarın onu da kendimiz
karıştırmaya başlarsak içerik kazanır ve yarı mamul olur. Ayrı tablolarda
tutulsaydı kaydı bir tablodan diğerine taşımak gerekirdi. Tek tipte hiçbir şey
taşınmıyor; yalnız içerik satırı ekleniyor.

## Ana kalem ve asıl kalem

Kalemler iki seviyede duruyor.

**Ana kalem** bir kategoridir. Örnek: `A4 Kağıt`, `35cm Poşet Bobini`,
`Kargo Kutusu`. Ana kalemin stok kodu yok, barkodu yok, birimi yok, eldeki
miktarı yok. **Ana kalem sayılan bir şey değil**, altındakilerin başlığı.

**Asıl kalem** sayılan şeydir. Örnek: `Navigator A4 80gr Top`,
`Copy Master A4 Top`, `Lügaz A4 Top`. Asıl kalemin stok kodu, barkodu, birimi
ve eldeki miktarı var. Hareket defteri asıl kalemler üstünde tutuluyor.

```
A4 Kağıt                      <- ANA KALEM (kategori, sayılmıyor)
├── Navigator A4 80gr Top     <- asıl kalem, 12 top
├── Copy Master A4 Top        <- asıl kalem, 5 top
└── Lügaz A4 Top              <- asıl kalem, 0 top
```

Neden ikiye ayrıldı: ikisi tek listede durunca `A4 Kağıt` ile
`Navigator A4 80gr Top` yan yana çıkıyordu ve hangisinin gerçekten sayılan şey
olduğu belli olmuyordu. Şimdi iki ayrı sayfa var: **Ana Kalemler** ve
**Asıl Kalemler**.

Ana kalem tek başına açılmıyor. Asıl kalem kaydedilirken ana kalemin adı
yazılıyor; o adda bir kategori yoksa o anda açılıyor. Ayrı bir "kategori ekle"
ekranı yok.

## Birim

Her asıl kalemin bir **birimi** var: Adet, Kilogram, Metre, Top, Litre. Miktar
hep bu birimde tutuluyor.

Kalemin **hareketi varsa birimi kilitleniyor**. Sebebi: defterde "500" yazıyor
ve birim kilogramdan adete çevrilirse o 500 sayısı anlamını değiştirir, ama
defterdeki satırlar değişmez. Defter sessizce yanlış olur.

Listede olmayan bir birim gerekiyorsa kutunun içindeki `Yeni birim ekle`
seçeneğiyle o anda açılıyor.

## Tür

Her asıl kalemin bir **türü** var. Tür, o kalemin maliyetinin nereye bineceğini
söylüyor:

| Tür | Ne demek | Örnek |
|---|---|---|
| **Üretim bileşeni** | Ürünün içine giren kalem. Maliyeti ürünün üstüne biner. | bobin, kumaş, granül, düğme |
| **Sarf bileşeni** | Siparişi hazırlarken tükenen ama ürünün içinde olmayan kalem. Maliyeti siparişin üstüne biner. | kargo kutusu, bant, etiket |
| **İşletme bileşeni** | Üretimi mümkün kılan ama hiçbir ürünün içine girmeyen kalem. Maliyeti işletmenin üstüne biner. | kesme bıçağı, kalıp, makine yağı |

Tür yalnız raporlama için değil: maliyetin hangi kalemin fiyatına gireceği
buradan çıkıyor.

## Eldeki miktar bir alan değil

Bu sistemin en önemli kuralı şudur: **kalemin eldeki miktarı hiçbir yerde
saklanmıyor.**

Kalem kaydında `miktar` diye bir kolon yok. Eldeki miktar, o kaleme ait bütün
hareketlerin toplanmasıyla okunuyor:

```
Açılış        + 500 kg
Mal girişi    + 100 kg
Fire          -   3 kg
              ─────────
Eldeki miktar   597 kg
```

Buna **defter** deniyor. Neden böyle:

- Saklanan bir miktar kolonu olsaydı, o kolonla hareketler birbirini
  tutmayabilirdi. Bir kere tutmadığında hangisinin doğru olduğu bilinemez.
- Toplamdan okunduğunda böyle bir ihtimal yok. Tek doğru kaynak hareketler.

Bunun doğal sonucu: **hiçbir hareket silinmiyor ve düzeltilmiyor.** Yanlış
girilmiş bir hareket, onu iptal eden ters bir hareketle kapanıyor. İki satır
da defterde duruyor, toplamları sıfır çıkıyor ve eldeki miktar kendiliğinden
düzeliyor.

## Kalem reçetesi

**Reçete**, bir kalemin neyden oluştuğunu söyleyen satırların listesidir.

Örnek: `Korbel Çöp Poşeti` kaleminin reçetesi şöyle olabilir.

```
1 adet Korbel Çöp Poşeti üretmek için:
  0,25 yaprak   A4 Kağıt          (ana kalem — altındakilerden FIFO ile)
  0,30 kg       35cm Poşet Bobini (asıl kalem)
```

Reçete satırı iki şeyi gösterebiliyor:

- **Asıl kalem**: tüketim doğrudan o kalemden düşer.
- **Ana kalem**: tüketim kategorinin altındaki kalemlerden **FIFO** ile düşer —
  yani önce en eski girişten. `A4 Kağıt` yazıldığında Copy Master biterse
  sıradaki kaleme geçiliyor.

### Reçete ölçüsü

Reçetedeki sayının **neyin** sayısı olduğu ayrı bir seçim. Üç ölçü var:

| Ölçü | Ne demek |
|---|---|
| **Kalemin kendi birimi** | Sayı doğrudan kalemin biriminde. `0,30 kg` bobin. |
| **Ana kalem cinsinden toplam** | Sayı, kategorinin toplam formülünün sonucu cinsinden. `0,25 yaprak` — top değil, yaprak. |
| **Kalemin bir özelliği** | Sayı, o kalemin sayısal bir özelliği cinsinden. `A4 Kağıdı Adedi` gibi. |

Bu ölçü seçimi olmasaydı kullanıcı `0,25 top` yazmak zorunda kalırdı ve bir
topun kaç yaprak olduğunu kendi hesaplamak zorunda olurdu. Ölçü seçilebildiği
için kullanıcı gerçekte düşündüğü sayıyı yazıyor.

Ölçü listesi **kodda yazmıyor**, kalemin kendi özelliklerinden doluyor. Bu
sistemde ölçü `A4 Kağıdı Adedi`; başka bir firmada `Kutudaki Çift` olacak.

## Üretim bileşen düşürmüyor

Bu kuralı ayrıca yazmak gerekiyor çünkü bir kez tersi yapıldı ve geri alındı.

Bir kaleme **üretim** olarak stok girişi yapıldığında o kalemin stoğu artıyor.
**Reçetesindeki bileşenlerin stoğu düşmüyor.**

Sebebi: bir kalemin reçetesi olması, onu her girişte **ürettiğimiz** anlamına
gelmiyor. Aynı poşeti bir gün kendimiz üretiyoruz, bir gün tedarikçiden hazır
alıyoruz. Reçetenin varlığından "bu üretildi" sonucu çıkarılamıyor — o yüzden
giriş yapılırken **Tedarik mi Üretim mi** diye açıkça soruluyor.

Bileşen tüketimi sipariş geldiğinde oluyor; stok girişi ekranı yalnız stok
ekliyor.

Reçete yine de deftere yazılıyor ama **temsilî** olarak: "bu üretim için ne
kadar bileşen gitmiş sayılır" bilgisi kaydın üstünde donuyor. Ekranda bu
satırlar `(temsilî)` diye işaretli ve eldeki miktarı değiştirmiyor.

## Sevkiyat

**Sevkiyat**, tek seferde gelen malın kaydıdır. Tedarik firması bir seferde on
kalem getiriyor ve elde bir irsaliye oluyor. O on kalem tek bir sevkiyat
kaydında duruyor.

İki yolla girilebiliyor:

- **Tekli stok girişi** — tek kalemin satırından, o kalem için.
- **Çoklu sevkiyat** — Toplu Sevkiyat Girişi ekranından, bir seferde on kalem.

Her sevkiyat `SVK-` ile başlayan bir numara alıyor. Aynı sevkiyattan gelen
bütün satırlar raporlarda **aynı numarayı** taşıyor; iki ekranı birbirine
bağlayan tek şey bu numara.

## Uygulanan kararlar

- [ADR-0041](../../../02-architecture/adr/tr/0041-katalog-kalem-modeli.md) kalem modeli: tek kayıt tipi, ana kalem / asıl kalem ayrımı, defter
- [ADR-0037](../../../02-architecture/adr/tr/0037-kod-ve-belge-dili.md) terim İngilizce, anlatım Türkçe

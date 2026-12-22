# Ana Kalemler

- **Tarih:** 2026-12-12
- **Ekran:** Kalemler Yönetimi › Kalemler › Ana Kalemler
- **OpenSpec change:** `12-ana-kalem-icerigi` · `13-kalem-ekranlari`

## Ne yapıyor

Tek bir soruya cevap veriyor: **"bu kategoride toplam ne kadar var"**.

"Elimde hangi kalemler var" sorusunun yeri bu sayfa değil, Asıl Kalemler
sayfası. İkisi ayrı duruyor çünkü ana kalem sayılan bir şey değil.

## Liste

Üstte satıcı seçimi ve bir arama kutusu var. Arama ana kalem adının bir
parçasıyla çalışıyor.

| Kolon | Ne gösteriyor |
|---|---|
| **ANA KALEM** | Kategorinin adı. Solda ve artan yeri o alıyor. |
| **KALEM SAYISI** | Altındaki asıl kalem sayısı. |
| **TOPLAM** | Altındaki kalemlerin **ana kalem cinsinden** toplamı. |
| — | `Güncelle` ve `Sil` düğmeleri. |

Sayılar sağda hizalı duruyor, ad solda. Kullanıcı satırı adından tanıyor,
sayıları yan yana karşılaştırıyor.

### TOPLAM kolonu ne anlatıyor

Bu kolon altındaki kalemlerin **bakiye toplamı değil**. Her kalemin kendi
`Ana Kalem Cinsinden Toplam Miktar` formülünün sonucu toplanıyor.

Örnek:

```
A4 Kağıt
├── Copy Master A4 Top    5 top  × 100 yaprak = 500 yaprak
└── Navigator A4 Top     10 top  × 250 yaprak = 2500 yaprak
                                   ───────────────────────
TOPLAM                                         3000 yaprak
```

Bakiyeler toplanırsa `15 top` çıkar ve o sayı hiçbir şey anlatmaz: biri 100
yapraklık top, öteki 250 yapraklık top. Formül sonuçları toplandığında ortak
bir cinste tek bir sayı çıkıyor.

Hiçbir kaleminde formül kurulmamışsa kolon **boş** görünüyor, sıfır değil.
"Sıfır tane" ile "bilinmiyor" aynı şey değil.

## + Yeni Ana Kalem

Bu düğme kategoriyi tek başına kaydetmiyor. `Yeni Kalem Ekle` formunu açıyor,
ana kalem adı kutusu boş gelmiş olarak.

Sebebi: ana kalem sayılan bir şey değil. İçinde hiç kalem olmayan bir kategori
hiçbir soruya cevap vermiyor. Kategori ilk asıl kalemiyle birlikte doğuyor.

## Güncelle — ana kalem düzeltme sayfası

Satırdaki `Güncelle` ayrı bir sayfa açıyor. Üstte kategorinin adı ve türü,
altta ona bağlı asıl kalemlerin listesi.

| Alan | Ne yapıyor |
|---|---|
| **ANA KALEM ADI** | Kategorinin adını düzeltiyor. |
| **ÜRETİM TÜRÜ** | Altındakilerin **ortak** türü. |

Tür kutusu dikkat gerektiriyor. Tür kategorinin kendi alanı değil, kalemin
alanı. Burada gösterilen altındakilerin ortak türü ve değiştirmek **hepsini
birden** değiştirmek demek.

Kalemler farklı türlerdeyse kutu `— karışık (dokunma) —` diyor ve
dokunulmadığı sürece kimseye dokunmuyor.

Alttaki liste şu kolonları taşıyor: `ASIL KALEM` · `STOK KODU` · `BARKOD` ·
`BİRİM` · `MEVCUT STOK` · `ANA KALEM CİNSİNDEN`. Son kolonda formül
kurulmamışsa `formül yok` yazıyor.

## Silme

`Sil` kategoriyi siliyor, **altındaki kalemleri silmiyor.** Kalemler
kategorisiz kalıyor ve Asıl Kalemler listesinde ana kalem kolonu boş
görünüyor.

Kategoriyi reçetesinde kullanan satırlar da düşüyor. Sebebi: gösterdiği kayıt
yok olunca o satır "bilinmeyen bir şeyden şu kadar gidiyor" demek olurdu.

## Context ve kod

| | |
|---|---|
| Context | `Katalog` |
| Aggregate | `ItemGroup`, `Item` |
| Şema ve tablo | `catalog.item_groups`, `catalog.items`, `catalog.item_attributes`, `catalog.component_lines` |
| Mekanizma | formül çözümü · sayfalama |
| Masaüstü | `itemgrouppage` · `itemgroupdetailpage` |

## Uygulanan kararlar

- [ADR-0041](../../../02-architecture/adr/tr/0041-katalog-kalem-modeli.md) ana kalem bir kalem değil, kategori
- [ADR-0040](../../../02-architecture/adr/tr/0040-use-case-yerlesimi.md) command / query ayrımı
- [ADR-0036](../../../02-architecture/adr/tr/0036-guvenlik-tabani.md) kayıt sahipliği

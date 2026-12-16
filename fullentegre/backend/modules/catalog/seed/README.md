# Kategori eşleşme verisi

Katalog'un kategori eşleşme tablosunu (`catalog.category_mappings`) ve uyarı
tablosunu (`catalog.category_mapping_notes`) dolduran dosyaların biçimi.

Veri çalışma anında üretilmiyor; hazır bir veri kümesi olarak yükleniyor
([ADR-0044](../../../../docs/02-architecture/adr/tr/0044-kategori-kaynagi.md) §7).
Şema adımı yalnız boş tabloyu kuruyor
([ADR-0046](../../../../docs/02-architecture/adr/tr/0046-kosullu-kategori-eslesmesi.md) §6).

Yükleme açılışta bir kez çalışıyor ve tekrarlanabilir: aynı dosya ikinci kez
yüklendiğinde kayıt çoğalmıyor, değişen satırlar güncelleniyor.

## Dosya yolları

| Ayar | Ne |
|---|---|
| `category.mapping_file` | Eşleşme dosyası. Boşsa yükleme atlanıyor. |
| `category.note_file` | Uyarı dosyası. Boşsa uyarı okunmuyor. |

İkisi de ortam değişkeniyle verilebiliyor: `CATEGORY_MAPPING_FILE`,
`CATEGORY_NOTE_FILE`.

## Eşleşme dosyası

Kolonlar **sıraya değil ada** göre bulunuyor; yerleri değişirse dosya yine
okunuyor, eksik kolon açıkça söyleniyor.

### Zorunlu kolonlar

| Kolon | Ne |
|---|---|
| `source_marketplace` | Kaynak pazaryeri. Ağacın çekildiği pazaryeri. |
| `source_external_id` | Kaynak uç kategorinin o pazaryerindeki kimliği. |
| `target_marketplace` | Karşılığın bulunduğu pazaryeri. |
| `target_external_id` | Hedef uç kategorinin kimliği. |
| `target_name` | Hedef kategorinin adı. |
| `target_path` | Hedefin kendi ağacındaki yolu, `A > B > C`. |

### Koşullu eşleşme kolonları — zorunlu değil

Hedef pazaryeri, kaynağın tek kategoride tuttuğu şeyi bir özniteliğin değerine
göre bölebiliyor (ADR-0046 §1). Bu kolonlar dosyada yoksa her satır **koşulsuz**
ve **kesin** sayılıyor.

| Kolon | Ne |
|---|---|
| `attribute_id` | Kaynak pazaryerinin öznitelik kimliği. Boş ya da `0` ise satır koşulsuz. |
| `attribute_name` | Özniteliğin adı. Ekran bu adı yazıyor, koşullu satırda zorunlu. |
| `attribute_value_id` | Kaynak pazaryerinin değer kimliği. |
| `attribute_value_name` | Değerin adı. |
| `status` | `resolved` · `unavailable` · `manual`. Boşsa `resolved`. |

`attribute_id` ve `attribute_value_id` **birlikte** dolu ya da **birlikte** boş
olmak zorunda; yarısı dolu satır hangi değere ait olduğunu söyleyemez.

### Durum ne anlama geliyor

| Durum | Anlamı | Hedef |
|---|---|---|
| `resolved` | Hedef uç kategori kesin. | dolu olmalı |
| `unavailable` | Kaynağın sunduğu bu değerin hedef pazaryerinde karşılığı yok. | boş olabilir |
| `manual` | Hedef belirlenemiyor, kullanıcı seçecek. | boş olabilir |

`default` ve `unmapped` **dosyaya yazılmıyor**: ikisi de çözüm anında
hesaplanıyor. Koşullu kuralı olan bir kategoride koşulsuz satır okunduğunda
durum kendiliğinden `default` oluyor; o pazaryeri için hiç satır yoksa
`unmapped` oluyor.

### Örnek

[`ornek_eslesme.csv`](ornek_eslesme.csv) dosyasında. Şapka satırları koşullu
eşleşmenin nasıl yazıldığını gösteriyor: bir koşulsuz varsayılan, iki cinsiyet
değeri ve hedefte karşılığı olmayan bir değer.

```
source_marketplace,source_external_id,target_marketplace,target_external_id,target_name,target_path,attribute_id,attribute_name,attribute_value_id,attribute_value_name,status
trendyol,394,hepsiburada,80529031,Şapka,Giyim > Aksesuar > Şapka,0,,0,,resolved
trendyol,394,hepsiburada,60001108,Erkek Şapka,Giyim > Erkek > Şapka,343,Cinsiyet,4294,Erkek,resolved
trendyol,394,hepsiburada,,,,343,Cinsiyet,4296,Unisex,unavailable
```

## Uyarı dosyası

Bir uç kategorinin serbest metin uyarısı (ADR-0046 §4). Uyarı eşleşmeyi
değiştirmiyor, yanında gösteriliyor; eşleşme kesin olsa bile görünüyor.

| Kolon | Ne |
|---|---|
| `source_marketplace` | Kaynak pazaryeri. |
| `source_external_id` | Kaynak uç kategorinin kimliği. |
| `note` | Kullanıcıya gösterilecek metin. Boş olamaz. |

Örnek: [`ornek_uyari.csv`](ornek_uyari.csv).

```
source_marketplace,source_external_id,note
trendyol,828,N11 puzzle'ı parça sayısına göre bölüyor; N11 kategorisini kontrol edin.
```

## Bozuk satır

Her iki dosyada da **bozuk tek satır yüklemenin tamamını düşürüyor** ve hata
satır numarasını taşıyor. Satırı atlayıp devam etmek eksik bir tablo üretirdi
ve eksik olduğu hiçbir yerde görünmezdi; kullanıcı o kategoride ilan açmaya
kalkana kadar fark etmezdi.

Eşleşmeler ve uyarılar **tek veritabanı işleminde** yazılıyor: biri düşerse
ikisi de yazılmıyor.

## Tekrar eden satır

Aynı anahtarın son satırı kazanıyor ve yükleme hata vermeden tamamlanıyor.
Veri elle de üretilebiliyor ve bir kategorinin düzeltilmiş hâli dosyanın sonuna
eklenmiş olabiliyor.

Eşleşme dosyasında anahtar
`(source_marketplace, source_external_id, target_marketplace, attribute_id, attribute_value_id)`;
uyarı dosyasında `(source_marketplace, source_external_id)`.

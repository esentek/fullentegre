# Spec Delta

## ADDED Requirements

### Requirement: İçerik satırı dört sabit kolonla ve ölçülebilir kolonlarla listelenir

İçerik listesinin her satırı en az **kalem ismi, birim, stok kodu ve barkod**
kolonlarını gösterir ZORUNLUDUR (SHALL).

Bunların yanına, toplanabilir olan her bilgi kendi kolonunu açar: eldeki
miktar, birim maliyet ve listedeki kalemlerde geçen her **sayı** türündeki
özellik. Metin türündeki özellik kolon açmaz.

Satırın sonunda `Güncelle` ve `Sil` düğmeleri durur ZORUNLUDUR (SHALL).

#### Scenario: Satır listelenir

- **WHEN** içerik kutusunda bir kalem satırı vardır
- **THEN** satırda kalem ismi, birim, stok kodu ve barkod görünür
- **AND** satırın sonunda güncelleme ve silme düğmeleri durur

#### Scenario: Sayısal özellik kolon açar

- **WHEN** listedeki kalemlerden birinde `A4 Adedi` adlı sayı özelliği vardır
- **THEN** listede `A4 Adedi` kolonu görünür
- **AND** o özelliği taşımayan satırlarda hücre boş kalır

#### Scenario: Metin özelliği kolon açmaz

- **WHEN** listedeki bir kalemde yalnız `Renk : mavi` metin özelliği vardır
- **THEN** o özellik için kolon açılmaz

#### Scenario: Satır silinir

- **WHEN** kullanıcı bir satırın silme düğmesini kullanır
- **THEN** satır listeden kalkar
- **AND** bileşen kaleminin kendi kaydı silinmez

### Requirement: İçerik listesi ağırlıklı toplam satırı taşır

İçerik listesinin altında bir toplam satırı durur ZORUNLUDUR (SHALL).

Toplama kuralı kolona göre değişir:

- **eldeki miktar** düz toplanır, ancak **yalnız bütün satırların birimi
  aynıysa**; birimler farklıysa o hücre boş kalır,
- **birim maliyet** ve **sayı türündeki özellikler** eldeki miktarla çarpılarak
  toplanır,
- **kritik stok** toplanmaz,
- **metin türündeki özellikler** toplanmaz.

#### Scenario: Miktar ve ağırlıklı toplamlar

- **WHEN** listede `5 Adet` / `A4 Adedi 100` / `maliyet 180` ve `2 Adet` /
  `A4 Adedi 250` / `maliyet 420` satırları vardır
- **THEN** miktar toplamı `7` olur
- **AND** `A4 Adedi` toplamı `1.000` olur
- **AND** maliyet toplamı `1.740` olur

#### Scenario: Birimler farklı olduğunda miktar toplanmaz

- **WHEN** listede biri `Adet` biri `Metre` birimli satır vardır
- **THEN** miktar toplamı gösterilmez
- **AND** ağırlıklı toplamlar yine hesaplanır

#### Scenario: Kritik stok toplanmaz

- **WHEN** satırlarda kritik stok değerleri doludur
- **THEN** toplam satırında kritik stok hücresi boş kalır

#### Scenario: Liste boşken toplam satırı yok

- **WHEN** içerik kutusunda hiç satır yoktur
- **THEN** toplam satırı gösterilmez

## MODIFIED Requirements

### Requirement: Alt seviye salt okunurdur ve kendi ekranından düzeltilir

Birinci seviyedeki içerik satırı **bulunduğu kutudan düzeltilir** ZORUNLUDUR
(SHALL): `Güncelle` düğmesi satırı aşağı doğru açıp formunu gösterir, form
kaydedilince satır güncellenir.

Birinci seviyenin **altındaki** bileşen satırları bulundukları ekrandan
düzenlenemez ZORUNLUDUR (SHALL); başka bir kalemin reçetesine aittirler ve o
kalem başka ürünlerde de kullanılıyor olabilir. Kullanıcı o kalemin kendi
ekranına geçerek düzeltir.

#### Scenario: Birinci seviye satır yerinde düzeltilir

- **WHEN** kullanıcı birinci seviye bir satırın güncelleme düğmesini kullanır
- **THEN** satır aşağı doğru açılıp formunu gösterir
- **AND** form kaydedilince satır güncellenmiş hâliyle kapanır

#### Scenario: Alt satır düzenlenmek istenir

- **WHEN** kullanıcı açılmış bir alt seviye satırının miktarını değiştirmeyi
  dener
- **THEN** alan düzenlenemez

#### Scenario: Alt satırdan o kalemin ekranına geçilir

- **WHEN** kullanıcı bir alt seviye satırının sonundaki geçiş düğmesini kullanır
- **THEN** o bileşen kaleminin kendi ekranı açılır
- **AND** reçetesi orada düzenlenebilir

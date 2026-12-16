# Spec Delta

## ADDED Requirements

### Requirement: Mal girişi satırı ambalajla girilebilir

Mal girişi fişinin satırı, stok miktarını doğrudan almak yerine **ambalaj
adı**, **ambalaj adedi** ve **ambalajın içindeki miktar** ile de alabilir.
Stok miktarı `ambalaj adedi × içindeki` olarak hesaplanır ve deftere stok
biriminde yazılır ZORUNLUDUR (SHALL).

Üç alan birlikte doldurulur ya da üçü birden boş bırakılır. Boş bırakıldığında
satır bugünkü gibi doğrudan miktarla çalışır.

#### Scenario: Ambalajla giriş
- **WHEN** birimi `Adet` olan A4 kağıdı için ambalaj `Top`, adet `1`,
  içindeki `100` girilir
- **THEN** hareket `100 Adet` olarak yazılır
- **AND** hareketin üstünde ambalaj adı `Top`, adedi `1`, içindekisi `100`
  saklanır

#### Scenario: Ambalaj girilmeden giriş
- **WHEN** satırda ambalaj alanları boş bırakılıp miktar `100` yazılır
- **THEN** hareket `100` olarak yazılır
- **AND** hareketin ambalaj bilgisi boş kalır

#### Scenario: Eksik ambalaj bilgisi reddedilir
- **WHEN** ambalaj adı girilip içindeki boş bırakılır
- **THEN** satır reddedilir ve eksik alan bildirilir

#### Scenario: Ambalaj yalnız mal girişinde
- **WHEN** çıkış, fire ya da sayım fişinin satırına ambalaj bilgisi verilir
- **THEN** istek reddedilir

### Requirement: Ambalaj bilgisi hareketin üstünde durur

Ambalaj adı ve içindeki miktar kalemin alanı değildir; her hareket kendi
ambalaj bilgisini taşır ZORUNLUDUR (SHALL). Aynı kalem farklı girişlerde farklı ambalajla
gelebilir.

#### Scenario: Aynı kalem iki farklı ambalajla
- **WHEN** A4 kağıdına önce `1 Top × 100`, sonra `2 Top × 250` girilir
- **THEN** iki hareket de yazılır ve bakiye `600 Adet` olur
- **AND** her hareket kendi ambalaj bilgisini korur

### Requirement: Ambalaj başına fiyat birim fiyata çevrilir

Satırın fiyatı ambalaj başına girilebilir. Deftere yazılan birim fiyat
`ambalaj fiyatı ÷ içindeki` olur ZORUNLUDUR (SHALL).

#### Scenario: Ambalaj fiyatı bölünüyor
- **WHEN** `1 Top × 100` için ambalaj fiyatı `180` girilir
- **THEN** hareketin birim fiyatı `1,80` olur

### Requirement: Son kullanılan ambalaj önerilir

Bir kalemin listede dönen bilgisi, o kalemin **en son mal girişindeki**
ambalaj adını ve içindeki miktarını taşır ZORUNLUDUR (SHALL). Bu bilgi öneridir; kalemde
saklanmaz, hareket geçmişinden okunur.

#### Scenario: Önceki ambalaj öneriliyor
- **WHEN** A4 kağıdına daha önce `Top × 100` ile giriş yapılmıştır
- **THEN** kalem listesinde o kalemin son ambalajı `Top` ve içindekisi `100`
  olarak döner

#### Scenario: Hiç ambalajlı giriş yoksa öneri boş
- **WHEN** kaleme hiç ambalajlı giriş yapılmamıştır
- **THEN** son ambalaj bilgisi boş döner

#### Scenario: Ters fişin hareketi öneri üretmez
- **WHEN** ambalajlı bir giriş fişi ters fişle kapatılmıştır ve başka giriş
  yoktur
- **THEN** son ambalaj bilgisi boş döner

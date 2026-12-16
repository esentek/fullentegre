# Spec Delta

## REMOVED Requirements

### Requirement: Bileşen satırı olmayan kalem al-sat kalemdir

**Reason**: Başlıktaki "al-sat kalem" ifadesi, kalem türüne eklenen
`al-sat bileşeni` değeriyle çakışıyor. Aynı kelime iki ayrı şeyi
anlatıyor: biri reçetenin yokluğu, öteki maliyet sınıfı.

**Migration**: Yerine `Reçetenin varlığı kalemin üretildiğini söyler`
gereksinimi geldi. **Kural değişmedi**: ayrım hâlâ ayrı bir alanda
tutulmuyor ve bileşen satırının varlığından okunuyor. Yalnız kelime
değişti ve türden bağımsız olduğu açıkça yazıldı.

## ADDED Requirements

### Requirement: Reçetenin varlığı kalemin üretildiğini söyler

Bir kalemin üretilen bir şey mi yoksa hazır alınmış bir şey mi olduğu ayrı
bir alanda tutulmaz ZORUNLUDUR (SHALL). Ayrım bileşen satırının
varlığından okunur: reçetesi olan kalem üretilen, reçetesi olmayan kalem
hazır alınmış kalemdir.

#### Scenario: Reçete boş bırakılır

- **WHEN** kullanıcı hiç bileşen satırı eklemeden kalemi kaydeder
- **THEN** kalem kaydedilir
- **AND** reçetesi olmayan, hazır alınmış bir kalem olarak ele alınır

#### Scenario: Reçetesi olmayan kaleme sonradan reçete yazılır

- **WHEN** kullanıcı reçetesi boş olan bir kaleme bileşen satırı ekler
- **THEN** kalem bundan sonra üretilen bir kalem olarak ele alınır
- **AND** hiçbir tip alanı değiştirilmez

### Requirement: Reçetenin varlığı kalemin türünden bağımsızdır

Reçetenin varlığı ile kalemin türü iki ayrı şeydir ZORUNLUDUR (SHALL). Tür
maliyetin nereye bineceğini söyler; reçetenin varlığı kalemin üretilip
üretilmediğini söyler. Biri ötekini belirlemez ve biri ötekini kısıtlamaz.

#### Scenario: Al-sat bileşeninin reçetesi olabiliyor

- **GIVEN** bir kalemin türü al-sat bileşeni
- **WHEN** kullanıcı o kaleme bileşen satırı ekler
- **THEN** satır kaydedilir
- **AND** kalemin türü değişmez

#### Scenario: Üretim bileşeninin reçetesi olmayabiliyor

- **GIVEN** bir kalemin türü üretim bileşeni
- **WHEN** kullanıcı hiç bileşen satırı eklemeden kaydeder
- **THEN** kalem kaydedilir
- **AND** kalemin türü değişmez

#### Scenario: Reçete eklenmesi türü değiştirmiyor

- **GIVEN** türü al-sat bileşeni olan ve reçetesi boş bir kalem
- **WHEN** kullanıcı reçeteye bir bileşen satırı ekler
- **THEN** kalem üretilen bir kalem olarak ele alınır
- **AND** türü hâlâ al-sat bileşenidir

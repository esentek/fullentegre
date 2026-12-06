# Spec Delta

## ADDED Requirements

### Requirement: Verilmeyen tarih parametresi pencerenin kalktığı anlamına gelmez
Çekme turu, bir tarih parametresini göndermemeyi "pazaryeri tarih penceresi
uygulamıyor" diye yorumlayamaz ZORUNLUDUR (SHALL). Kapsanan aralık,
parametrenin yokluğundan değil açıkça gönderilen değerden türer.

#### Scenario: Tarih parametresi verilmeyen uç
- **WHEN** bir açık sipariş ucu tarih parametresi olmadan da yanıt veriyorsa
- **THEN** sistem o parametreyi yine de gönderir
- **AND** gönderdiği değer en eski açık siparişi kapsar

#### Scenario: Sayfalama pencereyi genişletmez
- **WHEN** bir uç hem tarih penceresi hem sayfalama parametresi kabul ediyorsa
- **THEN** sistem sayfalamanın yalnız pencerenin içinde gezdiğini varsayar
- **AND** pencereyi sayfalamaya bırakmaz

#### Scenario: Pencere kuralı ölçümle doğrulanır
- **WHEN** bir tarih parametresinin kaldırılması önerilir
- **THEN** karar verilmeden önce parametreli ve parametresiz iki istek
  karşılaştırılır
- **AND** dönen kayıt sayıları aynı değilse parametre kaldırılmaz

### Requirement: Çekme turu kapsadığı en eski tarihi bildirir
Çekme turu, getirdiği kayıtların yanında kapsadığı en eski tarihi de bildirir
ZORUNLUDUR (SHALL). Turun sonucuna bakan kararlar bu tarihi kullanır.

#### Scenario: Tur tamamlanır
- **WHEN** bir çekme turu eksiksiz tamamlanır
- **THEN** sonucu kapsadığı en eski tarihi taşır

#### Scenario: Tur hatayla biter
- **WHEN** bir çekme turu hatayla biter
- **THEN** sonucu kapsanan tarih bildirmez
- **AND** o tarihe dayanan hiçbir karar çalıştırılmaz

## MODIFIED Requirements

### Requirement: Pazaryerinin kendi durumu da saklanır ve gösterilir
Sistem, pazaryerinin kullandığı durum adını kendi durumumuzun yanında saklar ve
kullanıcıya gösterir ZORUNLUDUR (SHALL). İki durum yan yana yaşar; biri
diğerinin yerine geçmez. Aynı ham durum adı iki ayrı uçta zıt anlama
geliyorsa, saklanan ad o ucun ifade ettiği anlamı taşır ZORUNLUDUR (SHALL).

#### Scenario: İki durum birlikte görünür
- **WHEN** kullanıcı bir siparişi listede görür
- **THEN** sistem bizim durumumuzu sekmede, pazaryerinin durumunu satırda
  gösterir

#### Scenario: Aynı sekmede farklı pazaryeri durumları
- **WHEN** iki farklı pazaryerinden gelen siparişler aynı sekmede listelenir
- **THEN** her satır kendi pazaryerinin durum adını gösterir
- **AND** adlar birbirine çevrilmez

#### Scenario: Tanımadığımız durum
- **WHEN** pazaryeri daha önce görmediğimiz bir durum adı gönderir
- **THEN** sistem adı olduğu gibi saklar ve gösterir
- **AND** bilgi kaybetmez

#### Scenario: Aynı ham ad iki uçta zıt anlamda
- **WHEN** bir pazaryeri aynı durum adını iki ayrı uçta zıt anlamda kullanır
- **THEN** sistem o ucun ifade ettiği anlamı saklar
- **AND** ham adı olduğu gibi yazıp anlamı kaybetmez

#### Scenario: Yanıt durum alanı taşımaz
- **WHEN** bir uç yalnız kayıtları döndürüp durum bildirmez
- **THEN** sistem o ucun ima ettiği durum adını saklar

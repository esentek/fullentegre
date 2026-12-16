# Spec Delta

## Purpose

Her kanal, her kategorisi için kendi özellik listesini tutuyor: Topuk Tipi,
Renk, Cinsiyet, Beden. Bu yetenek o listenin kanaldan nasıl okunduğunu,
nasıl saklandığını ve formda nasıl sorulduğunu tanımlar.

## ADDED Requirements

### Requirement: Kanal kategorisinin öznitelikleri kanaldan okunur ve saklanır

Bir kanal kategorisinin öznitelik listesi o kanaldan okunur ve saklanır
ZORUNLUDUR (SHALL). Liste elle yazılmaz: kanal yeni bir öznitelik
eklediğinde ekran kodu değişmemelidir.

Her öznitelik şunları taşır: adı, zorunlu olup olmadığı, varyant yapıp
yapmadığı, değerinin listeden mi seçileceği yoksa serbest metin mi
yazılacağı.

Saklanan liste tazelenir ZORUNLUDUR (SHALL): kanal öznitelik ekleyip
çıkarıyor ve bayat liste geçersiz değer gönderilmesine yol açıyor.

#### Scenario: Kategori seçilince öznitelikler geliyor

- **WHEN** kullanıcı bir kanal kategorisi seçer
- **THEN** o kategorinin öznitelikleri formda görünür
- **AND** hangilerinin zorunlu olduğu işaretlidir

#### Scenario: Öznitelik listesi olmayan kanal için alan sorulmuyor

- **GIVEN** öznitelik listesi henüz çekilememiş bir kanal
- **WHEN** kullanıcı o kanalın kutusunu açar
- **THEN** listenin çekilemediği yazar
- **AND** boş bir form gösterilmez

### Requirement: Zorunlu öznitelikler üstte, opsiyoneller kapalı gösterilir

Zorunlu öznitelikler listenin başında ve işaretli gösterilir ZORUNLUDUR
(SHALL).

Opsiyonel öznitelikler varsayılan olarak KAPALI gelir ZORUNLUDUR (SHALL) ve
sayısı başlıkta yazar. Bir kanalın opsiyonel listesi otuzdan fazla alan
olabiliyor; hepsi açıkken zorunlu olanlar kayboluyor.

#### Scenario: Opsiyonel bölüm kapalı açılıyor

- **WHEN** kullanıcı bir kanal kutusunu açar
- **THEN** zorunlu alanlar görünür
- **AND** opsiyonel bölüm kapalıdır ve kaç alan olduğu başlıkta yazar

#### Scenario: Zorunlu alan eksikse gönderim hazırlanmıyor

- **GIVEN** zorunlu bir özniteliği boş bırakılmış bir kanal
- **WHEN** kullanıcı göndermeyi dener
- **THEN** hangi kanalda hangi alanın eksik olduğu yazar

### Requirement: Varyant yapan öznitelik varyant başına sorulur

Kanalın varyant yapan olarak işaretlediği öznitelik, varyant sayısı kadar
tekrar sorulur ZORUNLUDUR (SHALL).

Varyant yapmayan öznitelikler bir kez sorulur ZORUNLUDUR (SHALL): kanallar
bunların varyantlar arasında aynı olmasını zorunlu kılıyor.

#### Scenario: Üç varyantta öznitelik üç kez soruluyor

- **GIVEN** üç varyantlı bir ürün
- **AND** kanalın varyant yapan özniteliği Beden
- **WHEN** kullanıcı o kanalın kutusunu açar
- **THEN** Beden üç satır olarak görünür, her varyant için biri

#### Scenario: Varyant yapmayan öznitelik bir kez soruluyor

- **GIVEN** üç varyantlı bir ürün
- **AND** kanalın varyant yapmayan bir özniteliği Cinsiyet
- **WHEN** kullanıcı o kanalın kutusunu açar
- **THEN** Cinsiyet tek satır olarak görünür

### Requirement: Öznitelik değeri kanalın kendi listesinden seçilir

Değer, kanalın o öznitelik için verdiği listeden seçilir ZORUNLUDUR
(SHALL). Başka kanalın değerinden çevrilmez.

Kanal serbest metne izin veriyorsa kullanıcı kendi değerini yazabilir
ZORUNLUDUR (SHALL). İzin vermiyorsa yalnız listeden seçilir.

#### Scenario: Listeye kapalı öznitelikte serbest metin yazılamıyor

- **GIVEN** serbest metne kapalı bir öznitelik
- **WHEN** kullanıcı o alana bakar
- **THEN** yalnız listeden seçebilir, metin yazamaz

#### Scenario: Serbest metne açık öznitelikte kendi değeri yazılabiliyor

- **GIVEN** serbest metne açık bir öznitelik
- **WHEN** kullanıcı listede olmayan bir değer yazar
- **THEN** değer kabul edilir

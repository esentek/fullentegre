# order/cargo-carrier-change Specification

## Purpose

Bir paketin taşıyıcısının bizim panelimizden değiştirilebilmesi. Pazaryeri
yanlış taşıyıcı atadığında kullanıcı pazaryeri paneline gitmek zorunda
kalmaz; hangi taşıyıcılara izin verildiğini ve değişikliğin kabul edilip
edilmediğini aynı ekranda görür.

## Requirements

### Requirement: Paket için izin verilen taşıyıcılar listelenir

Kullanıcı taşıyıcı değiştirmeye başladığında, o paket için pazaryerinin
kabul ettiği taşıyıcıları ve paketin şu anki taşıyıcısını görür ZORUNLUDUR
(SHALL). Liste elle yazılmaz; pazaryerinden sorulur.

#### Scenario: Taşıyıcı seçimi açılır

- **WHEN** kullanıcı bir paket için taşıyıcı değiştirmeyi başlatır
- **THEN** paketin şu anki taşıyıcısı görünür
- **AND** pazaryerinin o paket için izin verdiği taşıyıcılar listelenir

#### Scenario: Şu anki taşıyıcı seçeneklerin içinde

- **WHEN** izin verilen taşıyıcılar listesi paketin mevcut taşıyıcısını da
  içeriyorsa
- **THEN** o seçenek mevcut taşıyıcı olarak işaretlenir
- **AND** seçilemez

#### Scenario: Pazaryeri liste vermezse

- **WHEN** pazaryeri o paket için hiç taşıyıcı döndürmezse
- **THEN** kullanıcıya bu paket için taşıyıcı değiştirilemediği söylenir
- **AND** hiçbir değişiklik isteği gönderilmez

### Requirement: Taşıyıcı değiştirme yalnız destekleyen pazaryerinde ve uygun durumda sunulur

Her pazaryeri taşıyıcı değiştirmeye izin vermez; izin verenler de yalnız
belirli durumlarda verir. Kullanıcıya olmayacak bir işlem sunulmaz
ZORUNLUDUR (SHALL).

#### Scenario: Desteklemeyen pazaryeri

- **WHEN** paket, taşıyıcı değiştirmeyi desteklemeyen bir pazaryerine aitse
- **THEN** taşıyıcı değiştirme seçeneği hiç gösterilmez

#### Scenario: Uygun olmayan durum

- **WHEN** paket, o pazaryerinde taşıyıcı değiştirmeye izin verilmeyen bir
  durumdaysa
- **THEN** taşıyıcı değiştirme seçeneği gösterilmez

#### Scenario: Doğrudan gelen istek reddedilir

- **WHEN** desteklenmeyen bir paket için taşıyıcı değiştirme isteği
  arayüzü atlayarak gelirse
- **THEN** istek reddedilir
- **AND** hiçbir şey değişmez

### Requirement: Taşıyıcı değişikliği pazaryerine bildirilir ve sonuç panele yazılır

Taşıyıcı bizim kaydımız değil, pazaryerinin kaydıdır. Değişiklik ancak
pazaryeri kabul ederse gerçekleşmiş sayılır ZORUNLUDUR (SHALL).

#### Scenario: Pazaryeri değişikliği kabul eder

- **WHEN** kullanıcı bir taşıyıcı seçer ve pazaryeri isteği kabul eder
- **THEN** kullanıcıya değişikliğin yapıldığı ve yeni taşıyıcının adı
  gösterilir
- **AND** paketin taşıyıcısı panelde yeni değerle görünür

#### Scenario: Pazaryeri değişikliği reddeder

- **WHEN** pazaryeri isteği reddeder
- **THEN** paketin taşıyıcısı panelde değişmez
- **AND** kullanıcıya hangi pazaryerinin reddettiği söylenir

#### Scenario: Pazaryerine ulaşılamaz

- **WHEN** pazaryerine istek gönderilemez
- **THEN** paketin taşıyıcısı değişmez
- **AND** kullanıcıya daha sonra denemesi söylenir

### Requirement: Pazaryerinin reddi ile hız sınırı ayrı mesaj verir

Pazaryerleri taşıyıcı değiştirmeyi üst üste kabul etmiyor. "Bu taşıyıcıya
izin yok" ile "çok sık denediniz" farklı şeylerdir; kullanıcı ikisini
ayırt eder ZORUNLUDUR (SHALL): birinde başka taşıyıcı seçmeli, diğerinde
beklemeli.

#### Scenario: Seçilen taşıyıcı kabul edilmiyor

- **WHEN** pazaryeri seçilen taşıyıcıyı kabul etmediği için reddeder
- **THEN** kullanıcıya bu taşıyıcının o pazaryeri tarafından kabul
  edilmediği söylenir
- **AND** başka bir taşıyıcı seçebileceği belirtilir

#### Scenario: Üst üste istek

- **WHEN** pazaryeri isteği hız sınırı sebebiyle reddeder
- **THEN** kullanıcıya bir süre sonra tekrar denemesi söylenir
- **AND** mesaj ne kadar bekleyeceğini içerir

### Requirement: Taşıyıcı değişikliği paket numarasını ve kargo kodunu bozmaz

Taşıyıcı değiştiğinde paketin kimliği değişmez ZORUNLUDUR (SHALL).
Kullanıcı daha önce bastığı etiketi ya da not ettiği kodu kaybetmez.

#### Scenario: Değişiklik sonrası paket kimliği

- **WHEN** bir paketin taşıyıcısı başarıyla değişir
- **THEN** paketin pazaryeri paket numarası aynı kalır
- **AND** kargo kodu aynı kalır

#### Scenario: Kargo kodu henüz oluşmamış paket

- **WHEN** taşıyıcısı değişen pakette kargo kodu henüz yoksa
- **THEN** değişiklik yine de uygulanır
- **AND** kargo kodu alanı boş kalmaya devam eder

### Requirement: Toplu seçimde taşıyıcı tek tek değiştirilir

Kullanıcı birden çok paket seçip taşıyıcı değiştirir ZORUNLUDUR (SHALL).
Bir paketin reddedilmesi diğerlerini durdurmaz.

#### Scenario: Toplu değişiklik

- **WHEN** kullanıcı birden çok paket seçip taşıyıcı değiştirir
- **THEN** her paket için ayrı sonuç gösterilir
- **AND** başarılı olanların taşıyıcısı panelde yeni değerle görünür

#### Scenario: Bir paket reddedilir

- **WHEN** toplu işlemde bir paket pazaryeri tarafından reddedilir
- **THEN** diğer paketler işlenmeye devam eder
- **AND** reddedilen paketin sebebi ayrıca gösterilir

#### Scenario: Seçimde farklı pazaryerleri varsa

- **WHEN** seçili paketler birden çok pazaryerine aitse
- **THEN** taşıyıcı seçimi her pazaryeri için ayrı sunulur
- **AND** bir pazaryerinin taşıyıcısı başka pazaryerinin paketine
  uygulanmaz

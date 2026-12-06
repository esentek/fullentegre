# order/order-closure Specification

## Purpose

Siparişin kapanma yollarının panelde doğru görünmesi. Pazaryerinde iptal
edilen ya da iade talebi açılan paket açık sekmelerden düşer ve kapalı
sekmesinde görünür; pazaryeri listelerinden kaybolan paket de sessizce
asılı kalmaz.

## Requirements

### Requirement: Pazaryerinde iptal edilen paket panelde iptal görünür

Satıcının hangi pazaryerinde çalıştığından bağımsız olarak, pazaryerinde
iptal edilen bir paket çekme turundan sonra panelde İptal sekmesinde
görünür ZORUNLUDUR (SHALL).

#### Scenario: Henüz hazırlanmamış sipariş iptal edilir

- **WHEN** Yeni sekmesinde duran bir paket pazaryerinde iptal edilir
- **AND** bir çekme turu tamamlanır
- **THEN** paket İptal sekmesinde görünür
- **AND** Yeni sekmesinde artık görünmez

#### Scenario: Gönderime hazırladığımız sipariş iptal edilir

- **WHEN** Gönderime Hazır sekmesindeki bir paket pazaryerinde iptal edilir
- **AND** bir çekme turu tamamlanır
- **THEN** paket İptal sekmesinde görünür
- **AND** gönderilmeyi bekleyen sayacından düşer

#### Scenario: Kargodaki sipariş iptal edilir

- **WHEN** Kargoda sekmesindeki bir paket pazaryerinde iptal edilir
- **THEN** paket İptal sekmesinde görünür

#### Scenario: Teslim edilmiş sipariş iptal bildirimi alırsa

- **WHEN** Teslim sekmesindeki bir paket için iptal bildirimi gelir
- **THEN** paket Teslim sekmesinde kalır
- **AND** İptal sekmesinde görünmez

### Requirement: İade talebi açılan teslim edilmiş paket iadeye geçer

Müşteri teslim aldığı bir siparişe iade talebi açtığında, paket beklemeden
İade sekmesine geçer ZORUNLUDUR (SHALL). Paketin fiziksel olarak satıcıya ulaşması
beklenmez.

#### Scenario: Müşteri iade talebi açar

- **WHEN** Teslim sekmesindeki bir paket için pazaryerinde iade talebi açılır
- **AND** bir çekme turu tamamlanır
- **THEN** paket İade sekmesinde görünür
- **AND** Teslim sekmesinde artık görünmez

#### Scenario: İade paket statüsünden ayrı bir kaynakta tutulan pazaryeri

- **WHEN** pazaryeri iade talebini paketin durumundan ayrı bir kaynakta
  bildiriyorsa
- **THEN** o kaynak da çekme turunda sorulur
- **AND** talebin bağlı olduğu paket sipariş numarasıyla eşlenir

#### Scenario: Eşleşmeyen iade talebi

- **WHEN** gelen iade talebi bizim defterimizde olmayan bir siparişe aitse
- **THEN** tur hata vermez
- **AND** o talep sessizce atlanır

### Requirement: Kapanan paket açık sekmelerden düşer

Bir paket aynı anda yalnız tek bir durumda bulunur ZORUNLUDUR (SHALL).
Kapalı bir duruma geçen paket açık sekmelerde ve bekleyen sayaçlarında
görünmez.

#### Scenario: Kapanan paket iki sekmede birden görünmez

- **WHEN** bir paket İptal ya da İade durumuna geçer
- **THEN** paket yalnız o sekmede görünür
- **AND** Yeni, Gönderime Hazır, Kargoda ve Teslim sekmelerinin hiçbirinde
  görünmez

#### Scenario: Kapalı durumdan geri dönüş olmaz

- **WHEN** İade durumundaki bir paket için pazaryerinden eski bir durum
  bildirimi gelir
- **THEN** paketin durumu değişmez

#### Scenario: Kapanan paket sayaçlardan düşer

- **WHEN** gönderilmeyi bekleyen bir paket kapanır
- **THEN** pazaryeri sütunundaki sayı azalır
- **AND** sağ üstteki bekleyen sayacı azalır

### Requirement: Pazaryeri listelerinden kaybolan paket bekleme süresinden sonra iptal sayılır

Bazı pazaryerleri iptal edilen siparişi ayrı bir listede sunmaz; sipariş
yalnızca listelerden kaybolur. Böyle bir paket bekleme süresi dolduktan
sonra iptal sayılır ZORUNLUDUR (SHALL); panelde sonsuza kadar asılı
kalmaz.

Tespit, o turun kapsadığı aralıkta sipariş edilmiş paketlere uygulanır
ZORUNLUDUR (SHALL). Turun sormadığı bir tarihteki paket, listede görünmediği
için kayıp sayılamaz.

#### Scenario: Açık paket iki listede de görünmez olur

- **WHEN** açık durumdaki bir paket bir çekme turunda ne açık ne kapalı
  listede görünür
- **AND** paket o turun kapsadığı aralıkta sipariş edilmiştir
- **THEN** paket kayıp adayı olarak işaretlenir
- **AND** durumu bu turda değişmez

#### Scenario: Kaybolan paket geri gelir

- **WHEN** kayıp adayı bir paket sonraki turda yeniden görünür
- **THEN** adaylık kaydı silinir
- **AND** paketin durumu pazaryerinin bildirdiği gibi işlenir

#### Scenario: Bekleme süresi dolar

- **WHEN** bir paket bekleme süresi boyunca hiçbir turda görünmez
- **THEN** paket İptal durumuna geçer

#### Scenario: Tur hata verirse adaylık işlenmez

- **WHEN** bir çekme turu hatayla biter
- **THEN** o turun eksik listesi kayıp tespitinde kullanılmaz
- **AND** hiçbir paket kayıp adayı olarak işaretlenmez

#### Scenario: Turun kapsamadığı tarihte sipariş edilmiş paket

- **WHEN** açık bir paket, çekme turunun kapsadığı en eski tarihten önce
  sipariş edilmiştir
- **AND** o turun listelerinde görünmez
- **THEN** paket kayıp adayı olarak işaretlenmez
- **AND** açık sekmelerde görünmeye devam eder

#### Scenario: Pencere genişleyince paket yeniden sorulur

- **WHEN** bir sonraki tur daha geriye uzanan bir aralık kapsar
- **AND** paket o aralığın içine girer
- **THEN** paketin durumu pazaryerinin bildirdiği gibi işlenir

### Requirement: İade talebinin cevap süresi panelde görünür

İade talebine cevap verilmezse pazaryeri talebi kendiliğinden kabul
edebilir. Kullanıcı ne kadar süresi kaldığını panelde görür ZORUNLUDUR
(SHALL).

#### Scenario: Süreli iade talebi listelenir

- **WHEN** İade sekmesinde cevap süresi olan bir talep varsa
- **THEN** satırda kalan süre görünür

#### Scenario: Süre dolmuş talep

- **WHEN** iade talebinin cevap süresi geçmişse
- **THEN** satır süresi geçmiş olarak işaretlenir

#### Scenario: Süre bildirmeyen pazaryeri

- **WHEN** pazaryeri iade talebi için süre bildirmiyorsa
- **THEN** satırda süre alanı boş kalır
- **AND** satır süresi geçmiş olarak işaretlenmez

### Requirement: Kapalı durumlar kapalı sipariş turunda taranır

İptal ve iade, yeni sipariş kadar sık değişmez. Bu durumların taranması
açık sipariş turunu yavaşlatmaz ZORUNLUDUR (SHALL).

#### Scenario: Kapalı tur açık siparişimiz varken çalışır

- **WHEN** satıcının o pazaryerinde açık siparişi varsa
- **THEN** kapalı sipariş turu iptal ve iade kaynaklarını da sorar

#### Scenario: Açık siparişimiz yokken sipariş listesi sorulmaz

- **WHEN** satıcının o pazaryerinde hiç açık siparişi yoksa
- **THEN** kapalı sipariş listesi sorulmaz

#### Scenario: İade talebi açık siparişten bağımsız sorulur

- **WHEN** satıcının o pazaryerinde hiç açık siparişi yoksa
- **THEN** iade talepleri yine de sorulur
- **AND** iade penceresi açık siparişe değil kendi ilerlemesine bağlıdır

#### Scenario: Kapalı tur açık turu geciktirmez

- **WHEN** kapalı sipariş turu çalışıyorsa
- **THEN** açık sipariş turu kendi aralığında çalışmaya devam eder

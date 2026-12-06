# Spec Delta

## MODIFIED Requirements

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

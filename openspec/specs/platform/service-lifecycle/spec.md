# platform/service-lifecycle Specification

## Purpose

Arka ucun ayağa kalkması, hazır olup olmadığının dışarıdan sorulabilmesi ve
durdurulması. Hangi koşulda açılmayı reddediyor, kapanırken çalışan işlere ne
oluyor, bir arka plan işi beklenmedik biçimde çökünce uygulama ayakta kalıyor mu.

## Requirements

### Requirement: Şema hazır olmadan istek kabul edilmemesi

Arka uç, veritabanı şeması beklenen sürümde olmadan hiçbir istemci isteği kabul
etmemelidir. Şema adımları açılış sırasında otomatik uygulanır; uygulama adımı
SHALL complete before the HTTP server starts accepting requests.

Gerekçe: şema eski haldeyken gelen istek anlaşılmaz bir veritabanı hatası
döndürüyor. Açılmayan bir uygulama, yanlış cevap veren bir uygulamadan iyidir.

#### Scenario: Şema adımları başarıyla uygulanıyor

- **WHEN** arka uç başlatılır ve bekleyen şema adımları varsa
- **THEN** adımlar sırayla uygulanır
- **AND** adımlar bittikten sonra HTTP sunucusu istek almaya başlar

#### Scenario: Şema adımı başarısız oluyor

- **WHEN** bir şema adımı hata verir
- **THEN** uygulama açılmaz ve sıfırdan farklı bir çıkış koduyla sonlanır
- **AND** hangi adımda başarısız olduğu log'a yazılır
- **AND** HTTP sunucusu hiç başlatılmaz

### Requirement: Canlılık ve hazırlık ayrı sorulabilmesi

Arka uç iki ayrı sağlık kontrolü ucu sunmalıdır (MUST): süreç ayakta mı, ve istek
alabilir durumda mı. İkisi ayrı olmalıdır, çünkü "ayakta ama hazır değil" gerçek
bir durumdur — açılışta şema adımları koşarken süreç ayaktadır ama istek kabul
etmemelidir.

Bu uçlar kimlik doğrulaması istememelidir ve istemci sözleşmesinin sürümlenen
parçası değildir.

#### Scenario: Süreç ayakta

- **WHEN** canlılık ucuna istek gelir ve süreç çalışıyorsa
- **THEN** `200` döner
- **AND** cevap veritabanına ya da başka bir dış servise bağımlı değildir

#### Scenario: Hazır

- **WHEN** hazırlık ucuna istek gelir, veritabanı erişilebilir ve şema beklenen
  sürümdeyse
- **THEN** `200` döner

#### Scenario: Ayakta ama hazır değil

- **WHEN** hazırlık ucuna istek gelir ama veritabanı erişilemez ya da şema
  beklenen sürümde değilse
- **THEN** `503` döner
- **AND** canlılık ucu aynı anda yine `200` döndürmeye devam eder

### Requirement: Kapanışta çalışan işin bitirilmesi

Arka uç bir durdurma sinyali aldığında yeni istek almayı bırakmalı (MUST), çalışan
istekleri bitirmeli ve sonra sonlanmalıdır. Kullanıcı bir kaydetme işlemi
sırasında uygulama kapanırsa kaydın olup olmadığını bilemez; bu durum
engellenmelidir.

Bekleme süresiz olmamalıdır: tanımlı bir süre sonunda süreç yine sonlanır.

#### Scenario: Durdurma sinyali geliyor

- **WHEN** süreç `Ctrl+C` ya da işletim sistemi durdurma sinyali alır
- **THEN** HTTP sunucusu yeni istek kabul etmeyi bırakır
- **AND** o anda işlenen istekler tamamlanır
- **AND** arka plan işleri döngüden çıkar
- **AND** veritabanı bağlantıları kapanır
- **AND** süreç sıfır çıkış koduyla sonlanır

#### Scenario: Çalışan istek zaman sınırını aşıyor

- **WHEN** durdurma sinyali geldikten sonra tanımlı bekleme süresi dolar ve hâlâ
  biten istek varsa
- **THEN** süreç yine sonlanır ve sonsuza kadar beklemez
- **AND** zaman sınırının aşıldığı log'a yazılır

#### Scenario: Yarıda kesilen arka plan turu

- **WHEN** bir arka plan işi tur ortasında durdurulur
- **THEN** veri bozulmaz
- **AND** uygulama yeniden başlatıldığında o iş kaldığı yerden devam eder

### Requirement: Bir arka plan işinin çökmesi uygulamayı düşürmemesi

Uygulama tek süreç olarak çalıştığı için bir arka plan işindeki beklenmedik çökme
bütün uygulamayı düşürür. Bu kabul edilemez: ofis ortamında kullanıcı arka ucun
kendiliğinden kapanmasını farketmez ve siparişler işlenmeden kalır.

Her arka plan turu, kendi içindeki beklenmedik çökmeyi yakalayarak sürecin ayakta
kalmasını sağlamalıdır (MUST).

#### Scenario: Arka plan turu beklenmedik şekilde çöküyor

- **WHEN** bir arka plan işinin turu beklenmedik bir çökmeyle kesilir
- **THEN** süreç ayakta kalır ve diğer işler çalışmaya devam eder
- **AND** çökmenin hangi işte olduğu hata seviyesinde log'a yazılır
- **AND** o iş sonraki turunda yeniden denenir

#### Scenario: HTTP isteği içinde çökme

- **WHEN** bir istemci isteğinin işlenmesi sırasında beklenmedik bir çökme olur
- **THEN** o isteğe `500` döner
- **AND** süreç ayakta kalır
- **AND** diğer isteklere cevap verilmeye devam eder

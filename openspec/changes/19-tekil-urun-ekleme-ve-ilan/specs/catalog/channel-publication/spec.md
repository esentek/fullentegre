# Spec Delta

## Purpose

Aynı varyant her kanala aynı değerlerle gitmiyor: biri barkodu on üç haneye
tamamlıyor, biri satıcı kodunu büyük harfe çeviriyor, biri indirimsiz fiyat
kavramını hiç tanımıyor. Bu yetenek bir varyantın bir kanala hangi
değerlerle gideceğini tanımlar.

## ADDED Requirements

### Requirement: Kanal listesi bağlantılardan gelir

Formda görünen kanallar, API bağlantısı tanımlı satıcıların kanallarından
gelir ZORUNLUDUR (SHALL). Liste koda yazılmaz: yeni bir kanal bağlandığında
ekran kodu değişmemelidir.

Ürün yükleme desteği olmayan kanal listede GÖRÜNÜR ZORUNLUDUR (SHALL) ve
kutusunda sebebi yazar. Gizlemek, kullanıcının bağlantıyı bozuk sanmasına
yol açıyor.

#### Scenario: Yeni bağlanan kanal listede beliriyor

- **GIVEN** bir satıcıya yeni bir kanal bağlantısı eklendi
- **WHEN** kullanıcı ürün ekleme formunu açar
- **THEN** o kanal listede görünür

#### Scenario: Ürün yüklemesi olmayan kanal sebebiyle görünüyor

- **GIVEN** yalnız sipariş entegrasyonu olan bir kanal
- **WHEN** kullanıcı o kanalın kutusunu açar
- **THEN** ürün yükleme desteğinin henüz olmadığı yazar

### Requirement: Her varyantın her kanal için ayrı satırı vardır

Bir varyantın bir kanala gidecek değerleri ayrı bir satırda tutulur
ZORUNLUDUR (SHALL): barkod, satıcı stok kodu, indirimsiz fiyat, indirimli
fiyat, stok ve KDV oranı.

Bu satır ürün düzeyinde DEĞİL varyant düzeyinde tutulur ZORUNLUDUR (SHALL).
Ürün düzeyinde tutulursa çok varyantlı üründe yalnız bir varyantın değeri
saklanır ve diğerleri sessizce kaybolur.

#### Scenario: Her varyant kendi kanal değerlerini taşıyor

- **GIVEN** üç varyantlı bir ürün ve iki seçili kanal
- **WHEN** kullanıcı kanal değerlerini açar
- **THEN** altı ayrı satır görünür
- **AND** her satır kendi varyantının ve kanalının değerlerini taşır

### Requirement: Kanal değeri ortaktan türetilir, elle yazılan korunur

Kanal satırındaki her alan ortak değerden türetilir ZORUNLUDUR (SHALL).

Kullanıcı bir alanı elle yazdığında o alan KORUNUR ZORUNLUDUR (SHALL):
ortak değer sonradan değişse bile yeniden hesaplanmaz.

Hangi alanın elle yazıldığı ekranda görünür ZORUNLUDUR (SHALL).

#### Scenario: Ortak değer değişince türetilmiş alan yenileniyor

- **GIVEN** ortak barkoddan türetilmiş bir kanal barkodu
- **WHEN** kullanıcı ortak barkodu değiştirir
- **THEN** o kanalın barkodu yeniden hesaplanır

#### Scenario: Elle yazılan alan korunuyor

- **GIVEN** kullanıcının elle yazdığı bir kanal barkodu
- **WHEN** kullanıcı ortak barkodu değiştirir
- **THEN** elle yazılan değer aynı kalır
- **AND** elle yazıldığı ekranda işaretlidir

### Requirement: Kanal kuralı yalnız kanal adaptöründe durur

Bir değerin kanala giderken nasıl değişeceği yalnız o kanalın adaptöründe
tanımlıdır ZORUNLUDUR (SHALL). Ekran hiçbir kanal kuralı bilmez; adaptöre
"bu değerleri göndersem ne gider" diye sorar ve dönen cevabı gösterir.

Aynı kural iki yerde yazılmaz ZORUNLUDUR (SHALL). İki kopya zamanla
ayrışır ve bizdeki değer ile kanaldaki değer tutmaz.

#### Scenario: Barkod kanalın kuralına göre dönüşüyor

- **GIVEN** ortak barkodu on bir haneli olan bir varyant
- **WHEN** kullanıcı kanal değerlerini açar
- **THEN** on üç hane isteyen kanalda barkod tamamlanmış görünür
- **AND** kırk karaktere kadar kabul eden kanalda olduğu gibi görünür

#### Scenario: Satıcı kodu büyük harfe çevriliyor

- **GIVEN** küçük harfli bir satıcı stok kodu
- **WHEN** büyük harf isteyen kanalın satırı gösterilir
- **THEN** kod büyük harfli görünür

### Requirement: Değer kanal kuralıyla değişiyorsa değişmiş hâli görünür

Kullanıcının girdiği değer kanal kuralı yüzünden değişiyorsa, değişmiş
hâli gönderimden ÖNCE ekranda gösterilir ZORUNLUDUR (SHALL).

Sessiz kırpma YAPILMAZ ZORUNLUDUR (SHALL). Kullanıcı gönderdiğini sandığı
şeyden başkasının gittiğini ancak kanalın panelinde fark ediyor.

Kanalın belgelenmemiş bir sınırı koda yazılmaz ZORUNLUDUR (SHALL); kanalın
döndüğü doğrulama mesajı kullanıcıya olduğu gibi gösterilir.

#### Scenario: Uzun başlık uyarıyla gösteriliyor

- **GIVEN** yüz karakterden uzun bir başlık
- **WHEN** kullanıcı kanal kutusuna bakar
- **THEN** başlığın o kanalda kaç karakter uzun olduğu yazar
- **AND** başlık sessizce kırpılmaz

#### Scenario: Kabul edilmeyen KDV oranı uyarılıyor

- **GIVEN** kanalın kabul etmediği bir KDV oranı
- **WHEN** kullanıcı o kanalın satırına bakar
- **THEN** oranın kabul edilmediği ve hangi değerlerin kabul edildiği yazar

### Requirement: Barkod gönderimden önce kanalın kataloğunda aranır

Barkod, gönderimden önce her kanalın kendi kataloğunda aranır ZORUNLUDUR
(SHALL) ve sonucu kullanıcıya söylenir.

Gönderim ENGELLENMEZ ZORUNLUDUR (SHALL). Ortak bir ürün sayfasında durmanın
mı yoksa ayrı sayfa açmanın mı daha iyi olduğu ticari bir karardır.

Kanal son eki eklemek kullanıcının seçimidir ZORUNLUDUR (SHALL): son ek
türetilmiş varsayılandır, silinebilir.

#### Scenario: Katalogda bulunan barkod için uyarı çıkıyor

- **GIVEN** kanalın kataloğunda zaten bulunan bir barkod
- **WHEN** kullanıcı barkod alanının yanındaki işarete bakar
- **THEN** barkodun katalogda olduğu yazar
- **AND** son ek eklenirse var olan ürün sayfasıyla eşleşmeyeceği yazar

#### Scenario: Katalogda olmayan barkod için uyarı çıkmıyor

- **GIVEN** hiçbir kanalın kataloğunda olmayan bir barkod
- **WHEN** kullanıcı kanal kutusuna bakar
- **THEN** katalog uyarısı gösterilmez

#### Scenario: Son ek silinebiliyor

- **GIVEN** kanal barkodunda türetilmiş bir son ek
- **WHEN** kullanıcı son eki siler
- **THEN** değer elle yazılmış sayılır ve korunur

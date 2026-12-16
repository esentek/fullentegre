# Spec Delta

## Purpose

Kargo firması, depo adresi ve hazırlık süresi her üründe yeniden
yazılmayacak kadar sabit, ama her satıcıda farklıdır: satıcının kendi kanal
panelindeki depo bilgisi ve kargo anlaşması kendine aittir. Aktarım şablonu
bu bilgiyi bir kez tanımlayıp gönderimlerde kullanmayı sağlar.

## ADDED Requirements

### Requirement: Aktarım şablonu satıcı ve kanal başına tanımlanır

Şablon bir satıcıya ve bir kanala aittir ZORUNLUDUR (SHALL). Yalnız kanala
ait olamaz: her satıcının kendi panelindeki depo adresi, kargo anlaşması ve
şablon adı farklıdır.

Bir satıcının aynı kanalda birden fazla şablonu olabilir ZORUNLUDUR
(SHALL).

#### Scenario: Şablon satıcısıyla listeleniyor

- **WHEN** kullanıcı bir kanalın şablon listesini açar
- **THEN** her satırda şablon adı ve hangi satıcıya ait olduğu görünür

#### Scenario: Satıcı seçilmeden şablon kaydedilmiyor

- **WHEN** kullanıcı satıcı seçmeden şablonu kaydeder
- **THEN** kayıt reddedilir
- **AND** satıcının seçilmesi gerektiği yazar

### Requirement: Şablonun alanları kanaldan gelir

Şablonda hangi alanların sorulacağını kanal belirler ZORUNLUDUR (SHALL).
Kanallar farklı şeyler istiyor: biri kargo firması ve iki depo adresi, biri
üç kargo firması ve adres etiketi, biri kendi panelindeki şablonun adını,
biri yalnız desi.

Ortak bir şablon şekli dayatılmaz ZORUNLUDUR (SHALL): ortak şekil hepsinin
birleşimi olur ve her kanalda alanların çoğu boş durur.

Depo adresi gibi kanaldan okunan listeler, seçilen satıcının kimliğiyle
okunur ZORUNLUDUR (SHALL) ve saklanır: bazı kanallar bu listeyi saatte bir
istekle sınırlıyor.

#### Scenario: Her kanalın formu kendi alanlarını gösteriyor

- **WHEN** kullanıcı iki farklı kanalda şablon ekler
- **THEN** iki formda farklı alanlar görünür

#### Scenario: Depo adresleri satıcı seçildikten sonra geliyor

- **WHEN** kullanıcı şablon formunda satıcıyı seçer
- **THEN** o satıcının depo adresleri listelenir
- **AND** satıcı seçilmeden adres listesi boştur

### Requirement: Şablonu olmayan satıcıya gönderim hazırlanmaz

Ürün formunda bir kanal için seçilen her satıcıya bir şablon atanır
ZORUNLUDUR (SHALL).

Seçilen satıcının o kanalda şablonu yoksa durum ekranda yazar ve o satıcı
için gönderim hazırlanmaz ZORUNLUDUR (SHALL).

#### Scenario: Seçilen her satıcı kendi şablonunu alıyor

- **GIVEN** bir kanalda iki satıcı seçildi
- **WHEN** kullanıcı o kanalın kutusuna bakar
- **THEN** her satıcının altında kendi şablon seçimi görünür

#### Scenario: Şablonsuz satıcı uyarılıyor

- **GIVEN** o kanalda hiç şablonu olmayan bir satıcı
- **WHEN** kullanıcı o satıcıyı seçer
- **THEN** şablon tanımlı olmadığı yazar
- **AND** şablonun nereden ekleneceği söylenir

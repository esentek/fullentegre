# Spec Delta

## Purpose

Kanallar bizden dosya kabul etmiyor; bir adres istiyor ve o adrese kendileri
gidip görseli indiriyor. Bu yetenek görselin nasıl alındığını ve kanalın
erişebileceği bir adrese nasıl dönüştüğünü tanımlar.

## ADDED Requirements

### Requirement: Görsel ya adrestir ya dosyadır

Kullanıcı görseli iki biçimde verebilir ZORUNLUDUR (SHALL): hazır bir adres
yapıştırarak ya da bilgisayarından dosya yükleyerek.

Yapıştırılan adres olduğu gibi kullanılır ZORUNLUDUR (SHALL); yeniden
yüklenmez. Tedarikçi listelerinden gelen görseller zaten tedarikçinin
sunucusunda duruyor.

#### Scenario: Yapıştırılan adres olduğu gibi gidiyor

- **WHEN** kullanıcı herkese açık bir görsel adresi yapıştırır
- **THEN** adres olduğu gibi kullanılır
- **AND** görsel yeniden yüklenmez

#### Scenario: Yüklenen dosya adrese dönüşüyor

- **WHEN** kullanıcı bilgisayarından bir dosya yükler
- **THEN** görsel kanalın erişebileceği bir adrese dönüşür

### Requirement: Yüklenen görselin kalıcı kaynağı yereldir

Yüklenen dosya yerelde saklanır ZORUNLUDUR (SHALL) ve asıl kaynak odur.
Kanala verilen herkese açık adres tek kullanımlıktır.

Dosyanın gerçekten görsel olduğu doğrulanır ZORUNLUDUR (SHALL): uzantıya
güvenilmez, içeriğine bakılır.

#### Scenario: Görsel olmayan dosya reddediliyor

- **WHEN** kullanıcı uzantısı görsel olan ama içeriği görsel olmayan bir
  dosya yükler
- **THEN** yükleme reddedilir
- **AND** sebebi yazar

#### Scenario: Yerel kopya korunuyor

- **GIVEN** yüklenmiş bir görsel
- **WHEN** herkese açık adres erişilemez hâle gelir
- **THEN** görsel yerelden yeniden yüklenebilir

### Requirement: Herkese açık adres ömre göre seçilir ve doğrulanır

Herkese açık adres üretilirken en uzun ömürlü seçenek önce denenir
ZORUNLUDUR (SHALL). Kısa ömürlü bir adres, kanalın onay süreci sürerken
ölüyor ve ürün görsel hatasıyla reddediliyor.

Üretilen adres doğrulanır ZORUNLUDUR (SHALL): indirilip gerçekten görsel
döndürdüğü görülür. Doğrulanamayan adres kullanılmaz, sıradaki seçenek
denenir.

Gönderimden önce adres yeniden doğrulanır ZORUNLUDUR (SHALL); ölü adres
bulunursa yerelden yeniden yüklenir.

#### Scenario: Doğrulanamayan adres kullanılmıyor

- **GIVEN** boş içerik döndüren bir adres
- **WHEN** görsel adresi üretilir
- **THEN** o adres kullanılmaz
- **AND** sıradaki seçenek denenir

#### Scenario: Ölü adres gönderimden önce yenileniyor

- **GIVEN** artık erişilemeyen bir görsel adresi
- **WHEN** kullanıcı ürünü yeniden göndermeye hazırlanır
- **THEN** görsel yerelden yeniden yüklenir
- **AND** yeni adres kullanılır

#### Scenario: Hiçbir adres üretilemezse gönderim hazırlanmıyor

- **WHEN** hiçbir seçenek doğrulanabilir adres döndürmez
- **THEN** gönderim hazırlanmaz
- **AND** sebebi kullanıcıya yazılır

### Requirement: Kanalın görsel kuralları gönderimden önce denetlenir

Her kanalın görsel kuralları gönderimden önce denetlenir ZORUNLUDUR
(SHALL): azami görsel sayısı, kabul edilen dosya biçimi ve adresin güvenli
bağlantı gerektirip gerektirmediği.

Kurala uymayan görsel sessizce atılmaz ZORUNLUDUR (SHALL); hangi kanalda
hangi görselin neden gitmeyeceği yazılır.

İlk görsel vitrin görselidir ZORUNLUDUR (SHALL) ve sırası korunur.

#### Scenario: Sayı sınırını aşan görseller uyarılıyor

- **GIVEN** on görseli olan bir ürün
- **WHEN** azami sekiz görsel kabul eden kanalın kutusuna bakılır
- **THEN** hangi görsellerin gideceği yazar
- **AND** sessizce kırpılmaz

#### Scenario: Kabul edilmeyen biçim uyarılıyor

- **GIVEN** kanalın kabul etmediği biçimde bir görsel
- **WHEN** kullanıcı o kanalın kutusuna bakar
- **THEN** biçimin kabul edilmediği yazar

#### Scenario: İlk görsel vitrin olarak gidiyor

- **GIVEN** sıralanmış birden çok görsel
- **WHEN** gönderim hazırlanır
- **THEN** ilk görsel vitrin görseli olarak gider

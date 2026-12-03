# identity/authentication Specification

## Purpose

Uygulamaya giren kişinin gerçekten o kişi olduğunu doğrular ve oturumunu yönetir:
giriş, jeton üretimi, jetonun yenilenmesi ve çıkış. "Bu kullanıcı kim?" sorusunu
cevaplayan katman budur.

## Requirements

### Requirement: Ad, soyad ve şifreyle giriş

Sistem, kullanıcının ad, soyad ve şifresiyle giriş yapmasına izin vermelidir
(SHALL). Üç alan ayrı girilir; ayrı bir kullanıcı adı yoktur. Ad-soyad çifti
kullanıcıyı benzersiz biçimde belirler.

#### Scenario: Doğru bilgiyle giriş

- **WHEN** kullanıcı kayıtlı ad, soyad ve doğru şifresini girer
- **THEN** sistem oturumu açar ve erişim jetonu döndürür

#### Scenario: Yanlış şifreyle giriş

- **WHEN** kullanıcı doğru ad-soyad ama yanlış şifre girer
- **THEN** sistem girişi reddeder ve hangi alanın hatalı olduğunu belli etmeyen
  genel bir hata döndürür

#### Scenario: Tanımsız kullanıcı

- **WHEN** girilen ad-soyad çiftine sahip bir kullanıcı yoktur
- **THEN** sistem girişi reddeder ve yanlış şifreyle aynı genel hatayı döndürür

### Requirement: Şifrenin güvenli saklanması ve doğrulanması

Sistem, şifreyi düz metin olarak saklamamalıdır (MUST NOT). Şifre yalnızca
özütlenmiş (hash) biçimde tutulur ve girişte bu özütle karşılaştırılarak
doğrulanır. Özütleme yalnız Go standart kütüphanesiyle yapılır (ADR-0022).

#### Scenario: Şifre saklanırken

- **WHEN** bir kullanıcıya şifre belirlenir
- **THEN** sistem şifreyi özütleyerek saklar, düz metni hiçbir yere yazmaz

#### Scenario: Şifre doğrulanırken

- **WHEN** kullanıcı girişte şifresini girer
- **THEN** sistem girilen şifreyi saklı özütle karşılaştırır, düz metin şifreyi
  saklamaz ve loglamaz

### Requirement: Access ve refresh jetonunun üretilmesi

Sistem, başarılı girişte iki jeton üretmelidir (SHALL): kısa ömürlü bir access
jetonu ve uzun ömürlü bir refresh jetonu. Access jetonu kullanıcının kimliğini
ve rolünü taşır; her istekte gönderilir. Refresh jetonu yalnız yeni access
jetonu almak için kullanılır.

#### Scenario: Girişte iki jeton

- **WHEN** giriş başarılı olur
- **THEN** sistem bir access jetonu ve bir refresh jetonu birlikte döndürür

#### Scenario: Jetonla yetkili istek

- **WHEN** istemci geçerli bir access jetonunu `Authorization: Bearer` başlığıyla
  gönderir
- **THEN** sistem isteği o kullanıcı adına işler

#### Scenario: Süresi dolmuş access jetonu

- **WHEN** istemci süresi dolmuş bir access jetonu gönderir
- **THEN** sistem isteği reddeder ve jetonun süresinin dolduğunu bildirir

### Requirement: Access jetonunun sessiz yenilenmesi

Sistem, geçerli bir refresh jetonu karşılığında yeni bir access jetonu
vermelidir (SHALL). Kullanıcı bu sırada tekrar giriş yapmak zorunda kalmaz.

#### Scenario: Geçerli refresh ile yenileme

- **WHEN** istemci access jetonu dolduğunda geçerli refresh jetonunu yenileme
  ucuna gönderir
- **THEN** sistem yeni bir access jetonu döndürür ve kullanıcıdan şifre istemez

#### Scenario: Süresi dolmuş refresh ile yenileme

- **WHEN** istemci süresi dolmuş veya geçersiz bir refresh jetonu gönderir
- **THEN** sistem yenilemeyi reddeder ve kullanıcının yeniden giriş yapması
  gerektiğini bildirir

### Requirement: Çıkışta jetonun iptal edilmesi

Sistem, kullanıcı çıkış yaptığında ilgili jetonu gerçekten geçersiz kılmalıdır
(MUST). İptal edilen jeton, süresi dolmamış olsa bile sonraki isteklerde kabul
edilmez (ADR-0036 kural 3).

#### Scenario: Çıkış sonrası eski jeton

- **WHEN** kullanıcı çıkış yapar ve ardından aynı jetonla istek atılır
- **THEN** sistem isteği reddeder

### Requirement: Giriş denemesine hız sınırı ve geçici hesap kilidi

Sistem, aynı hesaba art arda başarısız giriş denemelerini sınırlamalıdır (MUST).
Belirli sayıda başarısız denemeden sonra hesap geçici olarak kilitlenir. Bu, kaba
kuvvet (deneme-yanılma) saldırısına karşıdır (ADR-0036 kural 4).

#### Scenario: Art arda başarısız deneme

- **WHEN** bir hesaba kısa sürede eşik sayısını aşan başarısız giriş yapılır
- **THEN** sistem hesabı geçici olarak kilitler ve doğru şifre girilse bile kilit
  süresince girişi reddeder

### Requirement: İlk kurulumda otomatik admin

Sistem, hiç kullanıcı yokken ilk açılışta bir admin hesabı oluşturmalıdır (SHALL).
Admin ilk girişte şifresini belirler. Şifre belirlendikten sonra bütün girişler
kimlik ister.

#### Scenario: İlk açılış

- **WHEN** sistemde hiç kullanıcı yokken uygulama ilk kez açılır
- **THEN** sistem bir admin hesabı oluşturur ve şifre belirlenmesini ister

#### Scenario: Şifre belirlendikten sonra

- **WHEN** admin şifresini belirlemiştir ve uygulama yeniden açılır
- **THEN** sistem giriş ekranını gösterir ve kimlik olmadan erişime izin vermez

### Requirement: Başarısız giriş denemelerinin kaydedilmesi

Sistem, başarısız giriş denemelerini kayda yazmalıdır (MUST). Kayıt, denemenin ne
zaman ve hangi hesap için yapıldığını içerir; şifre değeri kaydedilmez (ADR-0036
kural 27).

#### Scenario: Başarısız deneme kaydı

- **WHEN** bir giriş denemesi şifre hatasıyla başarısız olur
- **THEN** sistem denemeyi zaman ve hesap bilgisiyle kaydeder, girilen şifreyi
  kaydetmez

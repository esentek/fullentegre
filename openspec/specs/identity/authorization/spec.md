# identity/authorization Specification

## Purpose

Doğrulanmış kullanıcının hangi panelleri görüp kullanabileceğini belirler ve bunu
her istekte sunucuda zorlar. "Bu kullanıcı ne yapabilir?" sorusunu cevaplayan
katman budur.

## Requirements

### Requirement: Panel bazlı erişim kontrolü

Sistem, her kullanıcıya yalnız yetkili olduğu panellere erişim vermelidir (MUST).
Yetki panel seviyesindedir: bir panele erişen kullanıcı o panelin işlemlerini
yapabilir. Yetkisiz panel isteği reddedilir.

#### Scenario: Yetkili panel isteği

- **WHEN** kullanıcı erişim izni olan bir panelin ucuna istek atar
- **THEN** sistem isteği işler

#### Scenario: Yetkisiz panel isteği

- **WHEN** kullanıcı erişim izni olmayan bir panelin ucuna istek atar
- **THEN** sistem isteği reddeder ve yetki olmadığını bildirir

### Requirement: Rol ile iznin ayrı tutulması

Sistem, rolü ve izni ayrı kavramlar olarak tutmalıdır (SHALL). İzin, tek bir
panele erişim hakkıdır. Rol, bir izin kümesine verilen addır. Bir kullanıcının
etkin izinleri, rolünden gelen izinler ile ona özel yapılan değişikliklerin
birleşimidir.

#### Scenario: Rolden gelen izin

- **WHEN** bir kullanıcıya bir rol atanır
- **THEN** o rolün izin kümesi kullanıcının izinlerine uygulanır

#### Scenario: Role rağmen özel değişiklik

- **WHEN** admin, rolü atanmış bir kullanıcının tek bir panel iznini elle
  değiştirir
- **THEN** sistem o kullanıcı için değiştirilmiş izni esas alır

### Requirement: Rolün hazır bir izin seti sunması

Sistem, kullanıcı oluşturulurken rol seçildiğinde o rolün izinlerini varsayılan
olarak işaretlemelidir (SHALL). Admin bu varsayılanı olduğu gibi bırakabilir veya
tek tek değiştirebilir.

#### Scenario: Rol seçimiyle gelen varsayılan izinler

- **WHEN** admin kullanıcı oluştururken bir rol seçer
- **THEN** sistem o rolün izinlerini otomatik işaretli getirir

### Requirement: Admin'in izin kontrolünü atlaması

Sistem, admin rolündeki kullanıcıyı panel izni kontrolünden muaf tutmalıdır
(SHALL). Admin bütün panellere erişir; tek tek izin kontrolü yapılmaz.

#### Scenario: Admin herhangi bir panelde

- **WHEN** admin rolündeki kullanıcı herhangi bir panelin ucuna istek atar
- **THEN** sistem izin kontrolü yapmadan isteği işler

### Requirement: Yetkinin her uçta sunucuda kontrol edilmesi

Sistem, yetki kontrolünü sunucuda yapmalıdır (MUST). Arayüzde menü veya düğme
gizlemek yetki sayılmaz; istemci kodu değiştirilebilir (ADR-0036 kural 5).

#### Scenario: Arayüzde gizli ama doğrudan çağrılan uç

- **WHEN** istemci, arayüzde gösterilmeyen bir panelin ucunu doğrudan çağırır ve
  kullanıcının o panele izni yoktur
- **THEN** sistem isteği sunucuda reddeder

### Requirement: Kimlik gerektirmeyen açık uçlar

Sistem, belirlenen açık uçlara kimlik ve izin olmadan erişime izin vermelidir
(SHALL). Anlık sipariş ekranı gibi herkese açık ekranlar bu kapsamdadır; hangi
uçların açık olduğu sunucuda tanımlıdır.

#### Scenario: Açık uca kimliksiz erişim

- **WHEN** bir istek, açık olarak tanımlı bir uca kimlik olmadan gelir
- **THEN** sistem isteği işler

#### Scenario: Korunan uca kimliksiz erişim

- **WHEN** bir istek, korunan bir uca kimlik olmadan gelir
- **THEN** sistem isteği reddeder ve kimlik gerektiğini bildirir

# platform/configuration Specification

## Purpose

Uygulamanın ayarlarını nereden okuduğu, aynı ayar iki yerde tanımlıysa hangisinin
kazandığı, ve eksik ya da geçersiz ayar karşısındaki davranışı. Sırların diğer
ayarlardan ayrı tutulması da buraya ait.

## Requirements

### Requirement: Sırların diğer ayarlardan ayrı tutulması

Kimlik bilgileri ve şifreleme anahtarları, davranış ayarlarından **ayrı bir
kaynaktan** okunmalıdır (MUST). Davranış ayarları sürüm kontrolünde yaşar ve
okunabilir olmalıdır; sırlar hiçbir koşulda sürüm kontrolüne girmemelidir (MUST NOT).

Sır tutan kaynağın hangi alanları beklediği, değerleri olmadan örnek bir dosyada
listelenmelidir. Böylece yeni bir kurulumda hangi sırların doldurulması gerektiği
bilinir.

#### Scenario: Sır davranış ayarı dosyasına yazılmış

- **WHEN** sürüm kontrolünde yaşayan davranış ayarı dosyasına bir sır değeri
  yazılmışsa
- **THEN** bu bir kural ihlalidir ve denetim adımı bunu bildirir

#### Scenario: Yeni kurulum

- **WHEN** proje ilk kez kurulur
- **THEN** hangi sırların doldurulması gerektiği örnek dosyadan okunabilir
- **AND** örnek dosya hiçbir gerçek değer içermez

### Requirement: Ayar kaynaklarının öncelik sırası

Aynı ayar birden fazla kaynakta tanımlıysa hangisinin kazandığı belirli
olmalıdır (MUST). Öncelik sırası yüksekten düşüğe: ortam değişkeni, ayar dosyası, kodda
yazılı varsayılan.

Gerekçe: kurulumda tek bir değeri değiştirmek için dosya düzenlemek
gerekmemelidir.

#### Scenario: Aynı ayar iki kaynakta

- **WHEN** bir ayar hem ortam değişkeninde hem ayar dosyasında tanımlıysa
- **THEN** ortam değişkenindeki değer kullanılır

#### Scenario: Ayar hiçbir kaynakta tanımlı değil

- **WHEN** zorunlu olmayan bir ayar hiçbir kaynakta tanımlı değilse
- **THEN** kodda yazılı varsayılan kullanılır
- **AND** uygulama normal şekilde açılır

### Requirement: Eksik veya geçersiz ayarın açılışta yakalanması

Zorunlu bir ayar eksik ya da geçersizse uygulama açılmamalıdır (MUST NOT). Hata çalışma
anında değil açılışta görünmelidir: aylar sonra bir istek sırasında "bu ayar
yoktu" sürprizi yaşanmamalıdır.

Hata mesajı hangi ayarın sorunlu olduğunu söylemelidir. Mesaj hiçbir sır değerini
içermemelidir.

#### Scenario: Zorunlu ayar eksik

- **WHEN** zorunlu bir ayar hiçbir kaynakta tanımlı değilse
- **THEN** uygulama açılmaz ve sıfırdan farklı bir çıkış koduyla sonlanır
- **AND** eksik ayarın adı hata mesajında yer alır

#### Scenario: Ayar yanlış biçimde

- **WHEN** bir ayar beklenen biçimde değilse (örneğin süre bekleyen bir alanda
  süre olarak okunamayan bir değer varsa)
- **THEN** uygulama açılmaz
- **AND** hangi ayarın hangi biçimi beklediği hata mesajında yer alır

#### Scenario: Hata mesajı sır içermiyor

- **WHEN** bir sır ayarı geçersiz olduğu için açılış başarısız olursa
- **THEN** hata mesajı ayarın adını söyler ama değerini yazmaz

### Requirement: Ayarların tek yerde okunması

Yapılandırma uygulama açılışında **bir kez** okunmalı (MUST) ve ihtiyaç duyan parçalara
değer olarak geçmelidir. Hiçbir iş mantığı parçası yapılandırma kaynağına kendisi
erişmemelidir.

Gerekçe: yapılandırmaya her yerden erişilebildiğinde bir ayarın nereden geldiği
izlenemez hale geliyor, ve iş mantığı test edilirken yapılandırma kurmak
gerekiyor.

#### Scenario: İş mantığı yapılandırmaya erişmeye çalışıyor

- **WHEN** iş mantığı ya da alan modeli katmanındaki bir dosya yapılandırma
  kaynağına doğrudan erişirse
- **THEN** mimari kural testi başarısız olur

#### Scenario: İş mantığı test ediliyor

- **WHEN** bir iş kuralı test edilir
- **THEN** test yapılandırma dosyası ya da ortam değişkeni gerektirmez

# Spec Delta

## ADDED Requirements

### Requirement: Kalem tedarikçi barkodunu taşır

Kalem, tedarikçinin kendi barkodunu ayrı bir alanda tutabilir ZORUNLUDUR
(SHALL). Stok kodu ve barkod bu sistemin ürettiği kodlardır; tedarikçi barkodu
malın kutusunda yazan, tedarikçinin verdiği koddur ve ikisinin yerini almaz.

Alan zorunlu değildir. Kalem bilgilerinde barkodun altında, tedarikçi ismi ve
tedarikçi markasıyla aynı grupta durur.

#### Scenario: Tedarikçi barkodu girilir

- **WHEN** kullanıcı kalem bilgilerinde tedarikçi barkodu alanını doldurur
- **THEN** değer kalemde saklanır
- **AND** stok kodu ve barkod değişmeden kalır

#### Scenario: Tedarikçi barkodu boş bırakılır

- **WHEN** kullanıcı alanı boş bırakıp kaydeder
- **THEN** kalem kaydedilir
- **AND** alan boş görünür

#### Scenario: Alan her kalem ekranında görünür

- **WHEN** kullanıcı kalemi yeni kalem ekranından, kalem düzeltme ekranından ya
  da stok girişi ekranından açar
- **THEN** tedarikçi ismi, tedarikçi markası ve tedarikçi barkodu üçü birlikte
  görünür
- **AND** sıraları her ekranda aynıdır

#### Scenario: Aynı barkod iki kalemde kullanılır

- **WHEN** kullanıcı iki ayrı kaleme aynı tedarikçi barkodunu girer
- **THEN** ikisi de kaydedilir
- **AND** tekillik aranmaz

### Requirement: Kalem listesi satırı tek işlemler menüsünden yönetilir

Kalem listesinin her satırı, işlemlerini tek bir menüde toplar ZORUNLUDUR
(SHALL). Satırın sonunda yan yana duran ayrı düğmeler yerine bir `İşlemler`
düğmesi durur; tıklanınca menü açılır.

Menüde dört seçenek vardır: `Kalemi Güncelle`, `Sil`, `Stok Girişi Yap`,
`Stok Çıkışı Yap`.

#### Scenario: Menü açılır

- **WHEN** kullanıcı bir satırın işlemler düğmesini kullanır
- **THEN** o satıra ait menü açılır
- **AND** menüde kalemi güncelle, sil, stok girişi ve stok çıkışı seçenekleri
  durur

#### Scenario: Toplu hareket girişine giden satır düğmesi kalkar

- **WHEN** kullanıcı kalem listesine bakar
- **THEN** satırda toplu hareket girişi ekranına götüren bir düğme yoktur
- **AND** toplu hareket girişi ekranı menüden erişilebilir kalır

#### Scenario: Silme engeli menüden de uygulanır

- **WHEN** kullanıcı menüden silmeyi seçer ve kalemin hareketi vardır
- **THEN** silme reddedilir
- **AND** sebebi ekranda yazar

### Requirement: Kalem alanları son stok girişiyle tazelenir

Stok girişi ekranında girilen tedarikçi ismi, tedarikçi markası, tedarikçi
barkodu, birim maliyeti, satın alma linki ve KDV oranı, kaydedildiğinde kalemin
kendi alanlarına da yazılır ZORUNLUDUR (SHALL). Kalemde duran değer **son
kullanılan** değerdir; her girişin kendi değeri hareketin üstünde kalır.

Kritik stok, kalem özellikleri, kalem reçetesi ve ana kalem cinsinden toplam
miktar formülü bu yazmadan etkilenmez.

#### Scenario: Son giriş kalemde görünür

- **WHEN** kullanıcı stok girişinde yeni bir tedarikçi ve birim maliyeti girip
  kaydeder
- **THEN** kalem düzeltme ekranı o tedarikçiyi ve maliyeti gösterir

#### Scenario: Dokunulmayan alanlar korunur

- **WHEN** stok girişi kaydedilir
- **THEN** kalemin kritik stok değeri değişmez
- **AND** kalem özellikleri, kalem reçetesi ve toplam miktar formülü değişmez

#### Scenario: Eski değer defterde kalır

- **WHEN** kalemin tedarikçisi yeni girişle değişir
- **THEN** önceki girişin tedarikçisi o hareketin üstünde durmaya devam eder
- **AND** hareket geçmişinde okunabilir

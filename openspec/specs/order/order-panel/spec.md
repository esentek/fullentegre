# order/order-panel Specification

## Purpose

Siparişlerin tek ekranda görüntülenmesi, satıcı ve pazaryerine göre
daraltılması, süzülmesi ve üzerlerinde işlem yapılması. Firmanın her sabah her
pazaryeri panelini tek tek dolaşmasının yerini alır.

## Requirements

### Requirement: Siparişler duruma göre sekmelerde listelenir
Sipariş paneli, paketleri bizim durumumuza göre ayrı sekmelerde listeler
ZORUNLUDUR (SHALL). Her sekme o durumdaki paket sayısını gösterir.

#### Scenario: Sekmeler görüntülenir
- **WHEN** kullanıcı sipariş panelini açar
- **THEN** sistem yeni, gönderime hazır, kargoda, teslim, iptal ve iade
  sekmelerini gösterir
- **AND** her sekmenin yanında o sekmedeki paket sayısı yazar

#### Scenario: Sekme seçimi listeyi belirler
- **WHEN** kullanıcı bir sekmeye geçer
- **THEN** sistem yalnız o durumdaki paketleri listeler

#### Scenario: Boş sekme
- **WHEN** bir sekmede hiç paket yoktur
- **THEN** sistem sayıyı sıfır gösterir ve listenin boş olduğunu belirtir

### Requirement: Satıcı seçimi listeyi daraltır
Panel, siparişleri satıcıya göre ayırır ZORUNLUDUR (SHALL). Satıcı listesi
sabit değildir; pazaryeri bağlantısı olan iş ortaklarından oluşur.

#### Scenario: Satıcı listesi oluşur
- **WHEN** kullanıcı sipariş panelini açar
- **THEN** sistem ilk sırada firmanın kendi kanal satıcı adını gösterir
- **AND** ardından pazaryeri bağlantısı olan müşterilerin kanal satıcı adlarını
  gösterir

#### Scenario: Yeni satıcı belirir
- **WHEN** bir müşteriye kanal satıcı adı verilir ve bir pazaryerine bağlanır
- **THEN** o müşteri satıcı listesinde görünür

#### Scenario: Satıcı seçimi uygulanır
- **WHEN** kullanıcı bir satıcı seçer
- **THEN** sistem yalnız o satıcıya ait paketleri listeler
- **AND** sekme sayıları o satıcıya göre hesaplanır

### Requirement: Pazaryeri seçimi listeyi daraltır
Panel, seçili satıcının siparişlerini pazaryerine göre süzmeye izin verir
ZORUNLUDUR (SHALL). Pazaryeri listesi sabit değildir; bağlantısı kurulmuş
pazaryerlerinden oluşur.

#### Scenario: Pazaryeri listesi oluşur
- **WHEN** kullanıcı sipariş panelini açar
- **THEN** sistem tümü seçeneğini ve bağlantısı olan her pazaryerini listeler
- **AND** her birinin yanında o seçimdeki paket sayısını gösterir

#### Scenario: Yeni pazaryeri belirir
- **WHEN** yeni bir pazaryerine bağlantı kurulur
- **THEN** o pazaryeri listede görünür

#### Scenario: Pazaryeri seçimi uygulanır
- **WHEN** kullanıcı bir pazaryeri seçer
- **THEN** sistem yalnız o pazaryerinin paketlerini listeler

### Requirement: Liste satırı bir paketi ve kalemlerini gösterir
Listedeki her satır bir pakete karşılık gelir ZORUNLUDUR (SHALL). Satır,
kullanıcının paketi tanıyıp işlem yapabilmesi için gereken bilgiyi taşır.

#### Scenario: Satır içeriği
- **WHEN** kullanıcı listede bir paketi görür
- **THEN** satır müşteri adını, paketteki ürünleri ve fiyatlarını, kargo
  firmasını, sipariş bilgilerini, pazaryeri durumunu ve işlemler menüsünü
  gösterir

#### Scenario: Sipariş bilgileri
- **WHEN** kullanıcı bir satırın sipariş bilgilerine bakar
- **THEN** sipariş numarası, sipariş tarihi, paket numarası, stok kodu ve kalan
  süre görünür

#### Scenario: Birden fazla kalemi olan paket
- **WHEN** bir pakette birden fazla ürün vardır
- **THEN** satır her kalemi ayrı ayrı listeler
- **AND** altında paketin toplam tutarını gösterir

#### Scenario: Pazaryeri durumu her sekmede görünür
- **WHEN** kullanıcı herhangi bir sekmede bir satıra bakar
- **THEN** satır o siparişin pazaryerindeki güncel durumunu gösterir

#### Scenario: Satır işlemleri duruma göre değişir
- **WHEN** paket yeni ya da gönderime hazır durumdadır
- **THEN** işlemler menüsü hazırlama, ayrıntı ve kargo firması işlemlerini
  içerir
- **AND** kargoda, teslim ya da iptal durumunda yalnız ayrıntıyı içerir

### Requirement: Gönderilmeyi bekleyen paket sayısı gösterilir
Panel, henüz kargoya verilmemiş bütün paketlerin sayısını, seçimlerden
bağımsız olarak gösterir ZORUNLUDUR (SHALL). Kullanıcı o gün ne kadar iş
kaldığını tek bakışta görür.

#### Scenario: Sayaç görüntülenir
- **WHEN** kullanıcı sipariş panelini açar
- **THEN** sistem bütün satıcıların yeni ve gönderime hazır durumundaki
  paketlerinin toplamını gösterir

#### Scenario: Sayaç seçimden etkilenmez
- **WHEN** kullanıcı satıcı ya da pazaryeri seçimini değiştirir
- **THEN** bu sayaç değişmez

#### Scenario: Paket kargoya verilince sayaç düşer
- **WHEN** bir paket kargoda durumuna geçer
- **THEN** sayaç bir azalır

### Requirement: Siparişler ayrıntılı süzgeçle aranır
Kullanıcı, siparişleri birden fazla ölçüte göre birlikte süzebilir ZORUNLUDUR
(SHALL).

#### Scenario: Süzgeç ekranı açılır
- **WHEN** kullanıcı süzgeç işlemini seçer
- **THEN** sistem satıcı, pazaryeri, durum, müşteri adı, ürün adı, barkod, stok
  kodu, sipariş numarası, etiket ve tarih aralığı alanlarını gösterir

#### Scenario: Birden fazla ölçüt birlikte uygulanır
- **WHEN** kullanıcı birden fazla alanı doldurup arama yapar
- **THEN** sistem hepsini birlikte sağlayan paketleri listeler

#### Scenario: Etiket süzgeci henüz çalışmıyor
- **WHEN** kullanıcı etiket alanını görür
- **THEN** sistem alanın ürün yönetimi kurulunca kullanılabilir olacağını
  belirtir

#### Scenario: Süzgeç temizlenir
- **WHEN** kullanıcı süzgeci temizler
- **THEN** sistem sekme ve seçim daraltmalarını koruyarak tam listeye döner

### Requirement: Sipariş ayrıntısı görüntülenir
Kullanıcı bir paketin bütün bilgilerini tek ekranda görebilir ZORUNLUDUR
(SHALL).

#### Scenario: Ayrıntı açılır
- **WHEN** kullanıcı bir paketin ayrıntısını açar
- **THEN** sistem müşteri bilgilerini, sipariş bilgilerini, ürünleri, kargo
  bilgisini, bizim durumumuzu, pazaryeri durumunu ve kalan süreyi gösterir

#### Scenario: Müşteri bilgileri
- **WHEN** kullanıcı ayrıntı ekranına bakar
- **THEN** müşterinin adı, soyadı, şehri, ilçesi ve açık adresi görünür

#### Scenario: Bölünmüş siparişin ayrıntısı
- **WHEN** açılan paket, birden fazla pakete bölünmüş bir siparişe aittir
- **THEN** ayrıntı yalnız o paketin bilgilerini gösterir
- **AND** aynı siparişin diğer paketleri karışmaz

### Requirement: Satırlar toplu işlem için seçilir
Kullanıcı birden fazla satırı seçip tek işlemde üzerlerinde çalışabilir
ZORUNLUDUR (SHALL).

#### Scenario: Seçim yapılır
- **WHEN** kullanıcı birden fazla satırı seçer
- **THEN** sistem seçili satır sayısını gösterir
- **AND** toplu işlem menüsünü kullanılabilir hâle getirir

#### Scenario: Toplu işlem seçenekleri
- **WHEN** kullanıcı toplu işlem menüsünü açar
- **THEN** sistem toplu paket hazırlama, kargo firması değiştirme ve toplu
  kargo etiketi yazdırma seçeneklerini gösterir

#### Scenario: Seçim sekme değişince temizlenir
- **WHEN** kullanıcı başka bir sekmeye geçer
- **THEN** sistem seçimi temizler

### Requirement: Sipariş ekranları kanala göre ayrılır
Siparişler, geldikleri kanala göre ayrı ekranlarda yönetilir ZORUNLUDUR
(SHALL). Sipariş paneli yalnız pazaryeri siparişlerini gösterir.

#### Scenario: Menü bölünür
- **WHEN** kullanıcı siparişler menüsünü açar
- **THEN** sistem sipariş paneli, web sitesi siparişleri, cari müşteri
  siparişleri ve dükkan satışları sayfalarını ayrı ayrı gösterir

#### Scenario: Pazaryeri paneli yalnız kendi kanalını gösterir
- **WHEN** kullanıcı sipariş panelini açar
- **THEN** sistem yalnız pazaryeri kanalındaki siparişleri listeler

#### Scenario: Henüz doldurulmamış sayfalar
- **WHEN** kullanıcı henüz içeriği olmayan bir sipariş sayfasını açar
- **THEN** sistem o sayfanın hazırlanmakta olduğunu belirtir

### Requirement: Liste sayfalanır
Sistem sipariş listesini sayfalar ZORUNLUDUR (SHALL). Bir sekmede binlerce
paket olabilir; hepsinin tek seferde getirilmesi hem sunucuyu hem arayüzü
gereksiz yere yorar.

#### Scenario: İlk sayfa gösterilir
- **WHEN** kullanıcı bir sekmeye girer
- **THEN** sistem yalnız ilk sayfadaki paketleri getirir
- **AND** süzgece uyan toplam paket sayısını bildirir

#### Scenario: Sayfa başına kayıt sayısı seçilir
- **WHEN** kullanıcı sayfa başına kaç kayıt göreceğini seçer
- **THEN** sistem listeyi o boyutta sayfalar
- **AND** ilk sayfaya döner

#### Scenario: Süzgeç değişince sayfa başa döner
- **WHEN** kullanıcı sekmeyi, satıcıyı, pazaryerini ya da süzgeci değiştirir
- **THEN** sistem ilk sayfayı gösterir

#### Scenario: Sayaçlar sayfadan bağımsızdır
- **WHEN** kullanıcı ikinci sayfaya geçer
- **THEN** sekme sayaçları ve pazaryeri sayıları aynı kalır

#### Scenario: Sayfalama kayıt sahipliğini gevşetmez
- **WHEN** herhangi bir sayfa istenir
- **THEN** sorgu satıcı kimliğiyle birlikte çalışır

### Requirement: Toplu işlem o sayfadaki satırlara uygulanır
Toplu işlem, kullanıcının o anda gördüğü sayfadaki satırlar üzerinde çalışır
ZORUNLUDUR (SHALL). Görünmeyen satırın işleme girmesi kullanıcının
beklemediği bir sonuçtur.

#### Scenario: Tümünü seç sayfayla sınırlıdır
- **WHEN** kullanıcı sayfa başlığındaki seçim kutusunu işaretler
- **THEN** sistem yalnız o sayfada listelenen paketleri seçer

#### Scenario: Sayfa değişince seçim temizlenir
- **WHEN** kullanıcı başka bir sayfaya geçer
- **THEN** önceki sayfadaki seçim temizlenir

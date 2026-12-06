# 05 · Ortak dil sözlüğü

> Son güncelleme: 6 Aralık 2026

Bir önceki belge, [context map](../04-context-map/04-context-map.md), sınırların arasından neyin
geçtiğini çizmişti. Geçen şey veri değil, kelime: `Sipariş` `Kargo`'ya bir paket veriyor, `Katalog`
`Listeleme`'ye bir ürün veriyor. Bu belge o kelimelerin tek tanımını yazıyor.

Sorulan soru şu: **bir kelime hangi sınır içinde ne demek, ve sınırı geçerken neye dönüşüyor.**

---

## 1 · Sözlük niçin var

Ortak dil, aynı kelimenin bir sınır içinde herkes için aynı şeyi anlatmasıdır — konuşurken,
yazarken ve kodda. Tanımın yazılı olmasının sebebi anlaşmazlık çıkmasını önlemek değil;
anlaşmazlığın **nerede** olduğunu görünür kılmak.

Bizde bu iş zorunlu, çünkü dört pazaryeri, bir site ve onlarca tedarikçi aynı şeye ayrı isimler
veriyor. Çeviri yapmazsak hepsinin kelimesi aynı anda modelin içinde yaşamaya başlar — context
map'in `ACL` koyduğu her yer tam olarak bunu engellemek için var.

---

## 2 · Sözlük nasıl okunur

Her madde üç şey söylüyor: **tanımı**, **hangi context'te geçerli olduğu**, ve **koddaki adı**.
Kod adları İngilizce; konuşma dili Türkçe kalıyor, çünkü iş Türkçe konuşuluyor ve kelimeyi
değiştirmek ortak dili bozar.

Tek kural var: **bir kelime iki context'te iki ayrı şey anlatıyorsa, iki ayrı maddedir.** Ortak
bir üst tanım aranmaz, çünkü böyle bir tanım iki tarafı da yanlış anlatır.

---

## 3 · Aynı kelime, ayrı anlamlar

Beş kelime birden fazla şeyi anlatıyor. Bunlar sözlüğün asıl işi.

### ürün

İki ayrı şey. İkisi ayrı madde, aralarında tek bir ortak tanım yok.

| Context | Ne demek | Kodda |
|---|---|---|
| `Katalog` | Dükkana giren şeyin kendisi: ad, stok kodu, birim, özellik, bileşen satırı, eldeki miktar | `Item` |
| `Listeleme` | O kalemin tek bir kanaldaki hâli: fiyat, adet, kanal kimliği, yayın durumu | `Listing` |

Sınırı geçerken: bir `Item` dört kanala çıkarsa dört `Listing` doğar, ama kalem tektir.
"Bu ürün satışta mı?" sorusunun kanal söylenmeden cevaplanamamasının sebebi bu.

`Product` ve `StockItem` kod adları düştü; ikisinin yerini `Item` aldı
([ADR-0041](../../02-architecture/adr/tr/0041-katalog-kalem-modeli.md)). Konuşma dilinde `ürün`,
ilanı açılmış bir kalem demek — ayrı bir kayıt değil. İlanı olmayan kalem de dükkanda duran bir
şeydir: numune, kesme bıçağı, bobin.

### kalem

İki context'te iki ayrı şey. Birbirine çevrilmez.

| Context | Ne demek | Kodda |
|---|---|---|
| `Katalog` | Dükkana giren her şey; tek kayıt tipi | `Item` |
| `Sipariş` | Siparişteki tek bir satır: hangi ilan, kaç adet | `OrderLine` |

İkisi aynı şeye bakmıyor: Katalog'daki kalem dükkanda duran bir şey, siparişteki kalem bir
taahhüdün satırı. Konuşurken hangisi olduğu söylenmezse `sipariş kalemi` yazılır.

### listeleme ve ilan

`Listeleme` eylemin ve context'in adı; `ilan` o eylemin ürettiği kayıt.

| Terim | Ne demek | Kodda |
|---|---|---|
| listeleme | Bir ürünü bir kanalda satışa açma işi | `Listing` (context) |
| ilan | O işin ürettiği kayıt: ürün + kanal + fiyat + adet | `Listing` (aggregate) |

`ilan` kelimesi akış dosyalarının hiçbirinde geçmiyor; iş bu kayda ayrı bir isim vermemiş, çünkü
bugün böyle bir kayıt tutulmuyor — bilgi doğrudan panele giriliyor. Kelime bu adımda kondu.

### dropshipping

Zıt iki rol için kullanılıyor ve hangisi olduğu söylenmeden yazılmaz.

| Rol | Ne demek | Kodda |
|---|---|---|
| alan taraf | Firmanın tedarikçiden stoksuz mal alması | `DropshipSourcing` |
| veren taraf | Firmanın satıcıya stoksuz mal vermesi | `DropshipFulfillment` |

İkisi ayrı context'te: alan taraf `Stoksuz tedarik`, veren taraf `Sipariş`.

### paket ve gönderi

Aynı kutunun iki aşaması. İki ayrı context'in iki ayrı kaydı.

| Terim | Context | Ne demek | Kodda |
|---|---|---|---|
| paket | `Sipariş` | Bir siparişin hangi kalemlerinin aynı kutuya gireceği | `Package` |
| gönderi | `Kargo` | O paketin taşıyıcıya verilmiş hâli: etiket, takip kodu, taşıyıcı | `Shipment` |

Sınırı geçerken: `Sipariş` paketi veriyor, `Kargo` ondan bir gönderi doğuruyor. Bir sipariş
birden fazla pakete bölünebiliyor, her paket kendi gönderisini doğuruyor.

---

## 4 · Terimler

Context'e göre. Tanımlar akış dosyalarından geliyor; kod adları bu adımda kondu.

### Katalog

`Stok` ve `Üretim` ayrı context olmadığı için terimleri de burada
([ADR-0041](../../02-architecture/adr/tr/0041-katalog-kalem-modeli.md)).

| Terim | Kodda | Tanım |
|---|---|---|
| kalem | `Item` | Dükkana giren her şey: satılan mal, üretime giren malzeme, sarf, makine parçası. Tek kayıt tipi; "ham madde / mamul" ayrımı yok |
| kalem türü | `ItemType` | Kalem tükendiğinde maliyetin nereye bindiği |
| üretim bileşeni | `ProductionComponent` | Ürünün içine giren kalem türü |
| sarf bileşeni | `FulfillmentConsumable` | Siparişi hazırlarken tükenen, ürünün içinde olmayan kalem türü |
| işletme bileşeni | `OperatingSupply` | Üretimi mümkün kılan, hiçbir ürünün içine girmeyen kalem türü |
| birim | `UnitOfMeasure` | Stoğun tutulduğu ölçü. Kalem başına tek tanedir ve her çıkışta tam ölçülebilen birimdir |
| stok kodu | `StockCode` | Kalemin bizdeki tekil kodu; zorunlu |
| özellik | `Attribute` | Hiçbir şey tüketmeyen bilgi; anahtar : değer çifti, değeri boş olabilir |
| bileşen satırı | `ComponentLine` | Bir kalemin hangi kalemden, ne kadar, hangi birimde tükettiği |
| reçete | `BillOfMaterials` | Bir kalemin bileşen satırlarının tamamı. Özyinelemeli; aynı bileşen birçok kaleme girebilir |
| hareket | `StockMovement` | Eldeki miktarı değiştiren her olay: giriş, çıkış, fire, sayım farkı. Sebebini taşır |
| üretim kaydı | `ProductionRecord` | Bileşen satırlarının işletildiği olay; o günkü reçetenin kopyasını saklar |
| fason | `Subcontracting` | Bir kalemin dışarıda işlenmesi: katlama, boyama, kesim, dikim |
| fire | `Scrap` | İşleme sırasında kaybolan, hiçbir kaleme dönüşemeyen kısım |
| sayım | `StockCount` | Eldeki miktarın elle sayılıp kayıtla karşılaştırılması |
| kritik stok | `LowStockThreshold` | Altına düşüldüğünde uyarı doğuran miktar |
| varyant | `Variant` | Aynı kalemin renk, beden gibi ayrışan hâli; kendi barkodu olur. Kalem modeliyle ilişkisi ADR-0041'de koda bırakıldı |
| barkod | `Barcode` | Kalemin değiştirilemeyen tanımlayıcısı |
| satıcı stok kodu | `SellerSku` | Kanala gönderilen kod; `stok kodu`ndan türer, bazı kanallarda değiştirilebiliyor |
| kategori eşleştirme | `CategoryMapping` | Bizim kategorimizin bir kanaldaki karşılığının bulunması |

Eski `Katalog` ve `Stok` listelerinden sekiz terim düştü. Nereye gittikleri:

| Düşen terim | Nereye gitti |
|---|---|
| ürün `Product` | `kalem` `Item` |
| stok kalemi `StockItem` | `kalem` `Item` — aynı şeyin iki adıydı |
| bileşen `Component` | `bileşen satırı` — kalemin kendisi değil, iki kalem arasındaki bağ |
| yarı mamul `SemiFinishedGood` | kendi bileşen satırları olan ve başka bir kaleme giren `kalem`; ayrı tip değil |
| al-sat ürün `ResaleProduct` | bileşen satırı olmayan `kalem` |
| sarf malzemesi `Consumable` | `sarf bileşeni` türü |
| ürün ambalajı `ProductPackaging` | `üretim bileşeni` türü — satılan şeyin parçası |
| sevkiyat ambalajı `ShippingPackaging` | `sarf bileşeni` türü — tek kaleme bağlanamaz |

### Listeleme

| Terim | Kodda | Tanım |
|---|---|---|
| ilan | `Listing` | Bir ürünün tek bir kanaldaki satış kaydı |
| kanal | `SalesChannel` | Satışın yapıldığı yer: pazaryeri, site, dükkân, toptan |
| kategori özellik listesi | `CategoryAttributes` | Seçilen kategoriye göre kanalın doldurulmasını istediği alanlar |
| onay süreci | `ApprovalProcess` | İlanın kanal tarafından incelendiği aşama |
| revize | `RevisionRequired` | İlanın düzeltilip yeniden gönderilmesini gerektiren onaylanmama hâli |
| satışa kapatma | `Delisting` | İlanın satıştan çıkarılması; bir kısmı geri alınabiliyor |

### Sipariş

| Terim | Kodda | Tanım |
|---|---|---|
| sipariş | `Order` | Bir müşteriye mal çıkışını doğuran taahhüt; hangi kapıdan girdiğine bakılmaz |
| sipariş kalemi | `OrderLine` | Siparişteki tek bir ürün ve adedi |
| paket | `Package` | Siparişin aynı kutuya giren kalemleri |
| termin süresi | `DispatchDeadline` | Kanalın siparişi kargoya vermek için tanıdığı süre; aşılırsa ceza kesilir |
| mikro ihracat | `MicroExport` | Yurt dışına giden sipariş tipi; fatura kesilmeden etiket yazdırılamaz |
| gönderim modeli | `FulfillmentModel` | Siparişin hangi iş modeliyle geldiği: yurt içi, mikro ihracat, pazaryeri aracılı. Pazaryerinden bağımsız; her kanal kendi bayrağını bu üç değere eşler |
| pazaryeri aracılı | `BrokeredSale` | Faturanın müşteriye değil pazaryerinin kendi şirketine kesildiği satış. Trendyol'da `is4P` bayrağı bunu söylüyor |
| ülke kodu | `CountryCode` | Siparişin gittiği ülkenin iki harfli kodu. Gönderim modelinden BAĞIMSIZ: mikro ihracat olmayan siparişin de ülke kodu farklı olabilir |
| iade | `Return` | Müşterinin aldığı malı geri göndermesi ve bedelinin dönmesi |
| kanal | `Channel` | Siparişin hangi kapıdan geldiği: pazaryeri, web sitesi, toptan, perakende. Sipariş context'inin içinde bir varyasyon; ayrı bir sınır değil |
| lokal durum | `LocalStatus` | Siparişin BİZİM defterimizdeki durumu: yeni, gönderime hazır, kargoda, teslim, iptal, iade. Pazaryerinin kendi durumundan ayrıdır ve onunla yan yana yaşar |
| kargo kodu | `CargoCode` | Pazaryerinin pakete verdiği kod. Taşıyıcının ürettiği `takip kodu` ile aynı şey değildir; pazaryerine göre sipariş düşer düşmez ya da paket hazırlandıktan sonra oluşur |

### Kargo

| Terim | Kodda | Tanım |
|---|---|---|
| gönderi | `Shipment` | Taşıyıcıya verilmiş paket |
| takip kodu | `TrackingNumber` | Gönderiye ait, taşıyıcının ürettiği numara |
| kargo firması | `Carrier` | Paketi fiziksel olarak taşıyan taşıyıcı |
| kargo servisi | `ShippingProvider` | Birden çok kargo firmasını barındıran, fiyat toplayıp etiket üreten aracı |
| etiket | `ShippingLabel` | Pakete yapıştırılan, taşıyıcının okuduğu belge |

### İş ortakları

| Terim | Kodda | Tanım |
|---|---|---|
| iş ortağı | `BusinessPartner` | İş ilişkisi olan her kişi ya da kurum; firma kendisi de bir iş ortağıdır |
| rol | `BusinessPartnerRole` | Bir iş ortağının konumu; bir iş ortağı aynı anda birkaç rol taşıyabilir |
| sahip | `Owner` | Kurulumu yapan firmanın kendisi; faturada düzenleyen iş ortağı, API bağlantılarının asıl sahibi |
| müşteri | `Customer` | Firmadan mal alan iş ortağı rolü |
| tedarikçi | `Supplier` | Firmaya mal veren iş ortağı rolü |
| satıcı | `Seller` | Firmanın ürününü kendi kanal hesabında listeleyen iş ortağı rolü; aynı zamanda müşteridir |
| kanal satıcı adı | `ChannelSellerName` | Bir iş ortağının kanallardaki mağazalarının sistemde toplandığı tek ad. Aynı iş ortağının mağaza adı her kanalda farklı olabildiği (ad alınmışsa değiştirilmek zorunda kalındığı) için gerekiyor; sipariş paneli gruplamayı unvana değil bu ada göre yapar |
| toptan müşteri | `WholesaleCustomer` | Son müşteri dışında firmadan tedarik eden iş ortağı rolü |
| cari hesap | `CurrentAccount` | Bir iş ortağının borç ve alacağının tutulduğu kayıt |

### Hesap bağlantıları

| Terim | Kodda | Tanım |
|---|---|---|
| kanal hesabı | `PlatformAccount` | Bir satıcının bir kanaldaki hesabı |
| erişim seviyesi | `AccessLevel` | O hesapta firmanın neyi yapabildiği |

### Stoksuz tedarik

| Terim | Kodda | Tanım |
|---|---|---|
| XML tedarikçisi | `XmlSupplier` | Ürün kataloğunu XML olarak yayınlayan toptancı |
| bayilik | `DealershipAgreement` | Tedarikçiyle kurulan, dönemsel ücrete dayalı satış ilişkisi |
| bayiye özel link | `DealerFeedUrl` | Tedarikçinin yalnızca o bayiye tanımladığı XML adresi |
| tedarikçi kategorisi | `SupplierCategory` | Tedarikçinin kendi kategori adı; kanal kategorisiyle ilgisi yok |
| dönemsel ücret | `SubscriptionFee` | Tedarikçiye erişim için ödenen bedel |

### Faturalandırma

| Terim | Kodda | Tanım |
|---|---|---|
| fatura | `Invoice` | Siparişin resmî belgesi |
| fatura entegrasyonu | `InvoicingGateway` | Faturayı kesen ve kanala gönderen dış uygulama |

### Kimlik

| Terim | Kodda | Tanım |
|---|---|---|
| kullanıcı | `User` | Uygulamaya giriş yapan kişi |
| yetki | `Permission` | Bir kullanıcının neyi yapabildiği |

---

## 5 · Dış sistemlerin kelimeleri

Her `ACL`'in işi bu tablodur. Dış sistem kendi kelimesini kullanır, biz kendi kelimemize
çeviririz; dışarının kelimesi sınırın içine girmez.

| Dışarıda | Bizde | Nerede çevriliyor |
|---|---|---|
| `listingId`, `productCode`, ürün kodu | `ilan` kimliği | `Listeleme` |
| işleme alma, paketleme, onaylama | siparişin **gönderime hazırlanması** | `Sipariş` |
| otomatik paketleme | kanalın siparişi kendiliğinden hazırlaması | `Sipariş` |
| kargo kodu (kanalın ürettiği) | `takip kodu` | `Kargo` |
| bağlı site | kargo servisindeki kanal tanımı | `Kargo` |
| tedarikçi barkodu | `barkod` | `Stoksuz tedarik` |
| cari kart, cari kayıt | `cari hesap` | `Faturalandırma` |

Aynı iş için kanaldan kanala değişen üç ad — işleme alma, paketleme, onaylama — tek kelimeye
iniyor. Bu, sözlüğün en çok iş gören satırı: bugün aynı işin üç adı olduğu için her panelde
ayrı düşünmek gerekiyor.

---

## 6 · Modele girmeyen kelimeler

Akış dosyalarında geçen bazı kelimeler bugünkü elle yürüyen işin adı. Çözülen şeyin kendisi
oldukları için modelde karşılıkları yok; sözlüğe sorun olarak girmeleri, terim olarak girmemeleri
gerekiyor.

| Kelime | Bugün ne demek | Niçin modele girmiyor |
|---|---|---|
| tur | Her satıcının her panelinin sırayla dolaşılması | Panellerin tek tek dolaşılması ortadan kalkıyor |
| toplama gruplaması | Etiketlerin masada elle ayrılması | Gruplama kayıttan türeyecek, kâğıttan değil |
| sipariş etiketi | Sipariş bilgisini müşteriye iletmek için basılan belge | Kargo etiketiyle karıştığı için kullanılmıyor |

---

## Sonraki adım

Domain tasarımı burada bitiyor. Elde altı belge var: işin ne olduğu, olay dökümü, subdomain'ler,
bounded context'ler, aralarındaki harita ve bu sözlük.

Sırada kodun kendisi var. Sözlüğün kod adları doğrudan oraya geçiyor: `Item`, `Listing`,
`Order`, `Shipment`, `BusinessPartner`. Bir sınıf adı bu sözlükte yoksa ya sözlük eksiktir ya
o sınıf gereksizdir.

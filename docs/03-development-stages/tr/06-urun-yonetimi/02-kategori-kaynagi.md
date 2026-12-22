# Kategori kaynağı

- **Tarih:** 2026-12-12
- **Ekran:** Ürün Kategorileri · Tekil Ürün Ekle
- **OpenSpec change:** `17-urun-kategorisi`

## Ne istendi

Ürün eklemek için kategori gerekiyor, ama kategori ağacını elle kurmak hem
uzun sürüyor hem de pazaryerine eşlemeyi ayrı bir iş olarak bırakıyor.
İstenen şey, sistem kategorisinin doğrudan Trendyol kategorisi olması ve
diğer pazaryerlerinin kategorilerinin hazır bir eşleşme tablosundan
gelmesi.

İki kaynak birlikte duracak ve biri açık olacak: Kategoriler sayfasına bir
`Kategori Ayarları` düğmesi gelecek, oradan açılan pencere "FullEntegre
Akıllı Kategori Servisi" ile "FullEntegre Sistem Kategorisi" arasında
seçim yaptıracak. Ağaç yirmi binden fazla kategori olabileceği için bütün
hâlde taşınmayacak; seviye seviye gezilecek. Kaynağa ulaşılamadığında boş
tablo değil açık hata görünecek ve o sırada ürün eklenemeyecek.

## Ne yapıldı

- Kategoriler sayfası tek ekranın iki hâline dönüştü: sistem modunda eski
  ağaç görünümü, akıllı modda seviye seviye gezilen tablo.
- Sağ üste `Kategori Ayarları` düğmesi geldi. Açılan pencere iki kaynağı
  ne yaptıklarını yazan birer cümleyle gösteriyor; açık olan işaretli.
- Akıllı modda ekle/güncelle/sil pasif ve sebebi düğmenin ipucunda yazılı.
- Akıllı tabloda kolonlar: kategori adı, alt kategoriler, ürünler, durum,
  işlemler. Uç kategoride araya **pazaryeri eşleşmesi** kolonu giriyor ve
  eşleşmeyen pazaryeri ayrı renkle işaretleniyor.
- Arama kutusu kaynağa gidiyor; sonuç yoksa boş tablo değil yazı
  gösteriliyor. Sonuçlar tam yoluyla listeleniyor.
- Ağaç değiştiğinde sayfanın üstünde sarı bir şerit çıkıyor: hangi
  pazaryeri, ne değişti, hangi kategori ve **kaç ürünün etkilendiği**. Ad
  değişikliğinde eski ve yeni ad birlikte yazılıyor. `Okudum, kapat`
  şeridi kapatıyor ve görülen sırayı sunucuya bildiriyor.
- Tekil Ürün Ekle formunda kategori alanı aktif kaynağa göre değişiyor:
  sistem modunda açılır kutu, akıllı modda seçme penceresi açan bir düğme.
  Üst kategori seçilemiyor ve sebebi pencerede yazıyor.
- Ürün kaydı iki kategori alanı taşıyor. Mod değişince kapalı moddaki
  kategori silinmiyor; geri dönüldüğünde yerinde duruyor.
- Pazaryeri ağacı, pazaryerleri arası eşleşme ve ağaçtaki değişikliklerin
  defteri **Katalog'un `catalog` şemasında** üç tablo olarak duruyor.
  Application katmanı onları üç depo port'u üzerinden okuyor.
- Eşleşme verisi hesaplanmıyor, CSV dosyasından yükleniyor. Dosya yolu
  `config.yaml` içindeki `category.mapping_file`; boş bırakılırsa yükleme
  atlanıyor ve eşleşme kolonu boş kalıyor.

## Context ve kod

| | |
|---|---|
| Context | `Catalog` |
| Aggregate | `Product` (iki kategori bağı), `ProductCategory` |
| Şema ve tablo | `catalog.marketplace_categories`, `catalog.category_mappings`, `catalog.category_changes`, `catalog.category_settings`, `catalog.products` (iki yeni kolon) |
| Mekanizma | outbound port + iki karşılayıcı · zamanlayıcı (günde bir ağaç senkronu) · devre kesici ve hız sınırı · değişiklik defteri (append-only) · migration |

## Ölçülenler

- Ekran testleri: 59 test, hepsi geçiyor (kategori kaynağı için 16 yeni).
- `go test ./...`: hepsi geçiyor; gerçek PostgreSQL'de koşan uçtan uca
  dört senaryo dahil (ağaç gezinme ve eşleşme, mod değişiminde iki
  kategorinin korunması, silinen kategorinin şeritte etkilenen ürün
  sayısıyla çıkması, kaynak kapalıyken kaydın reddedilmesi).
- Gerçek Trendyol ağacı çekildi: **3866 kategori**, 16 kök, 3360 uç.
  İlk çekim olduğu için deftere kayıt yazılmadı.

## Uygulanan kararlar

- [ADR-0044](../../../02-architecture/adr/tr/0044-kategori-kaynagi.md) kategori kaynağı
- [ADR-0045](../../../02-architecture/adr/tr/0045-kategori-kaynagi-katalogun-icinde.md) ağacın Katalog'un içinde durması
- [ADR-0016](../../../02-architecture/adr/tr/0016-veritabani.md) modül başına ayrı şema
- [ADR-0043](../../../02-architecture/adr/tr/0043-urun-kaydi.md) ürün kaydı (kategori maddesi ADR-0044'e taşındı)
- [ADR-0040](../../../02-architecture/adr/tr/0040-use-case-yerlesimi.md) use case yerleşimi
- [ADR-0036](../../../02-architecture/adr/tr/0036-guvenlik-tabani.md) kayıt sahipliği
- [ADR-0023](../../../02-architecture/adr/tr/0023-senkronizasyon.md) senkronizasyon
- [ADR-0021](../../../02-architecture/adr/tr/0021-dayaniklilik.md) dayanıklılık

---

## 2026-12-13 · Kategori ağacı Katalog'un içine alındı

**OpenSpec change:** `17-urun-kategorisi` (14. görev grubu)

**Ne istendi:** Kategori ağacı için `modules/category/` diye ayrı bir modül
açılmıştı ve bu sorulmadan yapılmıştı. Geliştirici ayrımın gerekçesini
sorguladı; gerekçe olmadığı görüldü ve ağacın Katalog'un içine alınması
istendi.

**Ne yapıldı:**

- `modules/category/` kapandı. Domain tipleri, depolar, Trendyol çekicisi,
  CSV okuyucusu ve iki komut Katalog'un ağacına girdi.
- Üç tablo `category` şemasından `catalog` şemasına taşındı. Var olan veri
  kopyalandı — ağaç yeniden çekilmedi, defter yeniden kurulmadı.
- Tek `CategorySource` port'u kalktı; yerine üç depo port'u geldi. Seviye
  kurma ve yol şeridi tırmanışı application katmanında kaldı.
- Kimsenin çağırmadığı `/category-service` uçları kapandı. Ekranın
  kullandığı `/catalog/...` uçları değişmedi; masaüstünde tek satır
  değişmedi.

**Ne değişmedi:** Kullanıcının gördüğü hiçbir şey. İki kaynak, kaynak
ayarları penceresi, seviye seviye gezinme, eşleşme kolonu, değişiklik
şeridi ve ürün formu aynı.

**Context ve kod:** `Catalog` · `catalog.marketplace_categories` ·
`catalog.category_mappings` · `catalog.category_changes`

**Kararlar:**
[ADR-0045](../../../02-architecture/adr/tr/0045-kategori-kaynagi-katalogun-icinde.md)
ağacın Katalog'un içinde durması ·
[ADR-0016](../../../02-architecture/adr/tr/0016-veritabani.md) modül başına ayrı
şema · [ADR-0006](../../../02-architecture/adr/tr/0006-port-yerlesimi.md) port
yerleşimi

---

## 2026-12-13 · Koşullu kategori eşleşmesi

**OpenSpec change:** `18-kosullu-kategori-eslesmesi`

**Ne istendi:** Önceki sistemde kurulmuş uç kategori eşleşmesinin tamamı
aktarılsın, hiçbir veri dışarıda kalmasın. Orada "ekstrem durumlar" vardı ve
elle çözülmüştü; onlar da gelsin.

**Ne yapıldı:**

- Aktarılan veri incelendi: 3361 Trendyol uç kategorisinin tamamı eşleşmiş.
  Ama 144 kategoride hedef pazaryerinin karşılığı bir özniteliğin değerine
  göre değişiyor — kaynakta "Şapka" tek kategori, hedefte "Erkek Şapka" ve
  "Kadın Şapka" ayrı uç kategoriler. On beş öznitelik sürüyor; en büyüğü
  Cinsiyet.
- Eşleşme tablosunun tekillik anahtarı öznitelik ve değer kimliğini de
  kapsayacak şekilde genişletildi. Bir kategorinin bir pazaryerinde artık
  birden fazla satırı olabiliyor.
- Her satır bir çözüm durumu taşıyor. Koşullu kuralı olan kategoride
  koşulsuz satır yalnız **varsayılan** sayılıyor; önceki hâlinde sistem o
  satırı kesin cevap gibi gösteriyordu ve yanlış kategoriye ilan açılması
  sessizce oluyordu.
- Uç kategori başına serbest metin uyarı tutan tablo açıldı. Metinler
  hesaplanamıyor; eşleştirmeyi kuran kişinin yazdığı bilgi.
- Kategoriler ekranındaki eşleşme kolonu dört durumu ayrı çiziyor; ürün
  formu eksik özniteliği yazıyor.
- Veri yüklendi: 7633 eşleşme (913'ü koşullu), 8 uyarı, **3360 uç
  kategorinin tamamı kapsandı.** Durum dağılımı: kesin 7377, karşılığı yok
  242, elle seçim 14.

**Context ve kod:**

| | |
|---|---|
| Context | `Katalog` |
| Aggregate | `CategoryMapping`, `CategoryMappingNote` |
| Şema ve tablo | `catalog.category_mappings`, `catalog.category_mapping_notes` |
| Mekanizma | migration · dosyadan veri yükleme · tek işlemde yazma |

**Kararlar:**
[ADR-0046](../../../02-architecture/adr/tr/0046-kosullu-kategori-eslesmesi.md)
koşullu eşleşme ·
[ADR-0044](../../../02-architecture/adr/tr/0044-kategori-kaynagi.md) §7 eşleşmenin
yüklenen veri olması ·
[ADR-0045](../../../02-architecture/adr/tr/0045-kategori-kaynagi-katalogun-icinde.md)
ağacın Katalog içinde olması

---

## 2026-12-13 · Dört pazaryerinin kategori ağacı

**OpenSpec change:** `18-kosullu-kategori-eslesmesi`

**Ne istendi:** Eşleşmenin hedefi olan pazaryerlerinin kategorileri de
çekilsin. Bir kategori hedef pazaryerinden silindiğinde bu görünsün.
Kategoriler ekranında, kategori ayarlarının yanında bir bildirim penceresi
olsun; hangi pazaryerinde ne değiştiği orada izlensin.

**Ne yapıldı:**

- Dört pazaryerinin de kategori ağacı çekiliyor: Trendyol, Hepsiburada,
  n11, Pazarama. Trendyol seçim ağacı olmaya devam ediyor; diğer üçü
  eşleşmenin hedefini doğrulamak için çekiliyor.
- Kimlik isteyen çekimler bağlı herhangi bir hesabın kimliğiyle yapılıyor.
  Kategori ağacı satıcıya göre değişmiyor; bağlantı yalnız kapıyı açıyor.
- Bağlantısı olmayan pazaryerinin ağacı çekilmiyor ve bu ekranda
  **"bağlantı yok"** olarak, çekim hatasından ayrı yazılıyor.
- Hedefi hedef ağaçta bulunmayan eşleşme **kırık** görünüyor; eşleşme
  silinmiyor. Hedef geri gelirse eşleşme kendiliğinden düzeliyor.
- Kırık tespiti yalnız ağacı gerçekten çekilmiş pazaryeri için yapılıyor.
  Ağaç boşken her hedef "bulunamadı" çıkardı ve o pazaryerinin bütün
  eşleşmeleri silinmiş görünürdü; oysa orada söylenecek şey "silinmiş"
  değil "bilinmiyor".
- Çekim **yalnız gece** (02:00–06:00) yapılıyor. Ağaç gün içinde
  kullanılan bir veri; çekim onu baştan yazdığı için gündüz koşan bir tur
  kullanıcının gezindiği listeyi altından değiştiriyordu.
- **Dördü de her gece.** n11 bir ara haftada bir çekiliyordu; gerekçesi,
  ağacının kategori kategori gezilerek çıkarıldığı (bir tur 668 çağrı)
  varsayımıydı. Varsayım yanlıştı: n11 o SOAP servisini 25 Ocak 2025'te
  kapattı ve desteklenen REST ucu `GET /cdn/categories` ağacın tamamını
  tek istekte veriyor. Gerekçe düşünce karar da düştü.
- Her pazaryerinin son çekim zamanı, sonucu ve hata sebebi saklanıyor.
  Başarısız bir deneme son başarılı çekimin zamanını silmiyor.
- Kategoriler ekranına **Pazaryeri Kategori Bildirimi** penceresi eklendi:
  solda dört pazaryeri, sağda o pazaryerinin değişiklikleri, üstte son
  çekim özeti. Okunmamış değişiklik sayısı düğmede görünüyor.
- Kategori sayacı başlık satırından yol şeridine taşındı:
  `Tüm Kategoriler (16 kategori)`.

**Canlı doğrulama:** Trendyol 3866 kategori (3360 uç), Hepsiburada 5575
kategori (4783 uç), n11 4351 kategori (3686 uç, 78 kök). Hepsiburada'nın
kaldırdığı iki kategori kırık olarak yakalandı: `Bebek Diş Fırçası` ve
`Bebek Diş Macunu`. n11'in hedefli 3679 eşleşmesinin tamamı çekilen ağaçta
bulundu, yani kırık n11 eşleşmesi yok. Pazarama'nın bağlantısı olmadığı
için ağacı çekilmedi ve ekran bunu ayrı yazıyor.

**Context ve kod:**

| | |
|---|---|
| Context | `Katalog` · `Sales Platform Accounts` |
| Aggregate | `SourceCategory`, `CategoryMapping`, `CategorySyncRun` |
| Şema ve tablo | `catalog.marketplace_categories`, `catalog.category_mappings`, `catalog.category_changes`, `catalog.category_sync_runs` |
| Mekanizma | migration · zamanlayıcı · çekim takvimi · pazaryeri istemcileri (REST, OAuth) · kimlik köprüsü |

**Kararlar:**
[ADR-0047](../../../02-architecture/adr/tr/0047-butun-pazaryeri-agaclari.md)
bütün pazaryeri ağaçları ·
[ADR-0046](../../../02-architecture/adr/tr/0046-kosullu-kategori-eslesmesi.md)
koşullu eşleşme ·
[ADR-0023](../../../02-architecture/adr/tr/0023-senkronizasyon.md) senkronizasyon ·
[ADR-0036](../../../02-architecture/adr/tr/0036-guvenlik-tabani.md) kayıt sahipliği

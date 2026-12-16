# Tasks

## 1. ADR ve sözlük

- [x] 1.1 `docs/02-architecture/adr/tr/0044-kategori-kaynagi.md` yaz: kategori kaynağı portu, iki karşılayıcı, servisin `modules/category/` altında ayrı şemayla durması ve bunun neden yeni bir context olmadığı. Doğrulama: ADR şablonundaki bölümler dolu ve dayandığı ADR'ler bağlantılı
- [x] 1.2 ADR-0043'ün başına değişen madde notu ekle — ürün kategorisi artık eşlenmiyor, akıllı modda pazaryeri ağacının kendisi oluyor. Gövdesine dokunma. Doğrulama: ADR-0043 gövdesi `git diff` ile değişmemiş görünüyor
- [x] 1.3 ADR indeksine (`README.md`) 0044 satırını ekle. Doğrulama: indeksteki satır sayısı ADR dosya sayısıyla aynı
- [x] 1.4 `docs/01-domain-design/05-sozluk/05-sozluk.md`: uç kategori, kategori kaynağı, kategori eşleşmesi terimlerini ekle. Doğrulama: her terimin Türkçe karşılığı ve İngilizce kod adı yan yana yazılmış

## 2. Kategori servisi — veri ve domain

- [x] 2.1 `modules/category/migrations/`: `category` şeması, pazaryeri kategori ağacı tablosu (ad, üst, pazaryeri kimliği, uç mu). Doğrulama: `up` ve `down` ardışık çalışıyor, şema geriye temiz dönüyor
- [x] 2.2 Migration: uç kategori eşleşme tablosu (kaynak kategori, hedef pazaryeri, hedef kategori kimliği ve yolu), aynı çiftin iki kez girmesini engelleyen kısıt. Doğrulama: aynı çift ikinci kez yazılınca veritabanı reddediyor
- [x] 2.3 Migration: değişiklik defteri tablosu (sıra, pazaryeri, kategori yolu, değişim türü, eski ad, yeni ad, zaman). Doğrulama: sıra alanı artan üretiliyor (geri alınan işlemde boşluk kalması normal) ve `renamed` iki adı da taşımaya zorlanıyor
- [x] 2.4 `internal/domain/`: kategori, eşleşme ve değişiklik türleri; uç kategori kuralı domainde. ROL/KALIP başlıkları yazılacak. Doğrulama: domain paketi hiçbir üçüncü parti paket import etmiyor
- [x] 2.5 Domain testi: uç kategori ayrımı, geçersiz değişim türü, boş yol. Doğrulama: `go test ./modules/category/internal/domain/...` geçiyor

## 3. Kategori servisi — okuma ve eşleşme

- [x] 3.1 `internal/application/port.go`: servisin kendi outbound portları (ağaç deposu, eşleşme deposu, defter). ROL/KALIP başlıkları. Doğrulama: `application` paketi pgx import etmiyor
- [x] 3.2 `internal/application/query/`: kök kategoriler, bir kategorinin çocukları, kategori yolu. Doğrulama: her sorgu yalnız istenen seviyeyi döndürüyor, ağacın tamamını değil
- [x] 3.3 `internal/application/query/`: arama — eşleşen kategoriler tam yoluyla dönüyor. Doğrulama: derindeki bir kategori aramayla tek istekte bulunuyor
- [x] 3.4 `internal/application/query/`: uç kategorinin eşleşmeleri; eşleşmesi olmayan pazaryeri eşleşmesiz olarak dönüyor, hata vermiyor. Doğrulama: eşleşmesi olmayan kategori için istek başarılı dönüyor
- [x] 3.5 Üst kategorinin eşleşmesi sorulduğunda uç kategori olmadığı bildiriliyor. Doğrulama: üst kategori için yapılan istek eşleşme değil açık bir ret dönüyor
- [x] 3.6 `internal/infrastructure/postgres/`: ağaç ve eşleşme depoları. ROL/KALIP başlıkları. Doğrulama: `go test ./modules/category/...` veritabanı testleriyle geçiyor

## 4. Eşleşme verisinin yüklenmesi

- [x] 4.1 Eşleşme verisi için dosya biçimi belirle ve örnek dosya koy. Doğrulama: biçim belgesi dosyanın her kolonunu açıklıyor
- [x] 4.2 Yükleyici yaz: dosyayı okuyup eşleşme tablosuna basıyor, var olan kaydı güncelliyor, çoğaltmıyor. ROL/KALIP başlıkları. Doğrulama: aynı dosya iki kez yüklendiğinde kayıt sayısı artmıyor
- [x] 4.3 Yükleyici testi: ilk yükleme, tekrar yükleme, değişmiş eşleşme, bozuk satır. Doğrulama: bozuk satırda yükleme tamamı geri alınıyor, yarım yükleme kalmıyor

## 5. Trendyol ağaç çekimi ve senkron

- [x] 5.1 `internal/infrastructure/trendyol/`: kategori ağacı çekici, `pkg/httpclient` üzerinden. Sipariş modülündeki karşılayıcıyı import etmeyecek. ROL/KALIP başlıkları. Doğrulama: `modules/arch_test.go` import testi geçiyor
- [x] 5.2 Çekici testi: sahte yanıtla ağaç okunuyor, uç kategoriler doğru işaretleniyor. Doğrulama: `go test ./modules/category/internal/infrastructure/...` geçiyor
- [x] 5.3 Senkron: yeni ağaçla saklanan ağaç karşılaştırılıyor; eklenen, silinen, adı değişen kategoriler deftere yazılıyor. Doğrulama: üç değişim türü için ayrı test var ve değişiklik yokken deftere satır yazılmıyor
- [x] 5.4 İlk çekimde defter yazılmıyor. Doğrulama: boş veritabanında ilk senkrondan sonra defter boş
- [x] 5.5 Senkronu `pkg/scheduler`'a bağla, sıklığı yapılandırmadan okunsun. Doğrulama: yapılandırma değeri değiştiğinde zamanlama değişiyor
- [x] 5.6 Defter okuma: "şu sıradan sonrasını ver" sorgusu; hiç okumamış kurulum için kurulum tarihinden sonrası dönüyor. Doğrulama: okunmuş kaydın ikinci kez dönmediğini gösteren test var

## 6. Servisin dışa açılması

- [x] 6.1 `modules/category/module.go`: servisin composition root'u; dışa yalnız kategori sorularının cevapları açılıyor. ROL/KALIP başlıkları. Doğrulama: `main.go` servisin `internal/` paketini import etmiyor
- [x] 6.2 Servisin uzakta çalışabilmesi için HTTP rotalarını `internal/api/server.go` içinde tanımla, `pkg/httpserver.Serve[I,O]` ile bağla. Doğrulama: rota tablosu tek dosyada ve tekrar eden controller kodu yok
- [x] 6.3 Rotalara kimlik doğrulama koy; doğrulanmamış çağrı kategori verisi almıyor. `cmd/server/main.go` içindeki `guards` tablosuna satır ekle. Doğrulama: jetonsuz istek reddediliyor ve bunu gösteren test var
- [x] 6.4 `openapi.yaml`: servisin uçları ve şemaları. Doğrulama: `openapi_test.go` geçiyor, dangling `$ref` yok

## 7. Katalog tarafı — kaynak portu

- [x] 7.1 `modules/catalog/internal/application/port.go`: kategori kaynağı outbound portu (kökler, çocuklar, arama, eşleşme, görülmemiş değişiklikler). ROL/KALIP başlıkları. Doğrulama: port yalnız arayüz tanımlıyor, gövde içermiyor
- [x] 7.2 `internal/infrastructure/kategori/yerel.go`: portu servisin `module.go`'su üzerinden karşılayan yerel karşılayıcı. ROL/KALIP başlıkları. Doğrulama: Katalog, servisin `internal/` paketine hiç dokunmuyor
- [x] 7.3 Karşılayıcı testi: her port metodu için bir çağrı, servis cevabının Katalog tipine dönüşümü. Doğrulama: `go test ./modules/catalog/...` geçiyor
- [x] 7.4 `module.go` ve `cmd/server/main.go`: yapılandırmaya göre karşılayıcı seçimi. Doğrulama: yapılandırma değiştirilerek iki ayrı karşılayıcının kurulduğu testle gösteriliyor

## 8. Katalog tarafı — kaynak ayarı ve ürün bağı

- [x] 8.1 Migration: kurulumun kategori kaynağı ayarı; varsayılan sistem kategorisi. Doğrulama: var olan kurulumda migration sonrası davranış değişmiyor
- [x] 8.2 Migration: ürüne akıllı kategori alanı, boş olarak. Sistem kategorisi alanı duruyor. Doğrulama: var olan ürünlerin sistem kategorisi bağları bozulmuyor
- [x] 8.3 Ayar okuma ve yazma use case'leri (`query/` ve `command/`). ADR-0040 adlandırmasına uyulacak. Doğrulama: dosya ve tip adları `<use_case>_handler.go` kalıbına uyuyor
- [x] 8.4 Ayar değiştiğinde var olan ürün kategorilerinin silinmediğini gösteren test. Doğrulama: mod değiştirip geri dönünce eski kategoriler yerinde

## 9. Katalog tarafı — kategori soruları ve kurallar

- [x] 9.1 `query/`: aktif kaynaktan kök kategoriler, çocuklar, arama. ROL/KALIP başlıkları. Doğrulama: aktif mod sistem kategorisiyken sorular yerel ağaca, akıllı moddayken kaynağa gidiyor
- [x] 9.2 `query/`: uç kategorinin eşleşmeleri; yalnız kurulumun bağlı olduğu pazaryerleri dönüyor. Doğrulama: bağlı olmayan pazaryeri cevapta yok
- [x] 9.3 Ürün kaydında uç kategori kuralı: üst kategori reddediliyor, sebebi yazılıyor. Doğrulama: üst kategoriyle yapılan kayıt isteği reddediliyor ve bunu gösteren test var
- [x] 9.4 Kaynak cevap vermediğinde ürün kaydı reddediliyor, sebebi kategorinin seçilememesi olarak dönüyor. Doğrulama: kaynak hatasını taklit eden test kayıt reddini gösteriyor
- [x] 9.5 Görülmemiş değişiklikler sorgusu: kaynaktan gelen kayıtlara kurulumun kaç ürününün etkilendiği ekleniyor. Doğrulama: silinen bir kategoriye bağlı ürünler için sayı doğru dönüyor
- [x] 9.6 "Okudum" komutu: son görülen nokta kurulum tarafında ilerliyor. Doğrulama: okuduktan sonra aynı değişiklikler dönmüyor
- [x] 9.7 Her sorgu satıcı kimliğiyle çalışıyor ([ADR-0036](../../../docs/02-architecture/adr/tr/0036-guvenlik-tabani.md)). Doğrulama: başka satıcının ürününe erişmeye çalışan test reddediliyor
- [x] 9.8 `openapi.yaml`: Katalog'un yeni uçları ve şemaları. Doğrulama: `openapi_test.go` geçiyor

## 10. Masaüstü — kategori ayarları

- [x] 10.1 Kategoriler sayfasının sağ üstüne `Kategori Ayarları` düğmesi. ROL/KALIP başlıkları. Doğrulama: ekran testi düğmenin varlığını ve yerini ölçüyor
- [x] 10.2 Kaynak seçim penceresi: iki seçenek, her birinin ne yaptığı bir cümleyle yazılı, seçili olan işaretli. Doğrulama: ekran testi iki seçeneği ve seçili olanı okuyor
- [x] 10.3 Seçim kaydedilince sayfa aktif kaynağa göre yeniden çiziliyor. Doğrulama: ekran testi mod değişiminde tablonun değiştiğini gösteriyor
- [x] 10.4 Sistem modunda ekle/düzelt/sil açık, akıllı modda kapalı. Doğrulama: ekran testi iki modda düğme durumlarını ölçüyor

## 11. Masaüstü — akıllı mod ekranı

- [x] 11.1 Üst bilgi: başlık, ağacın düzenlenemediğini söyleyen alt yazı, bulunulan yol. ROL/KALIP başlıkları. Doğrulama: ekran testi boş durumda yerleşimin bozulmadığını ölçüyor (başlık yüksekliği sınırda)
- [x] 11.2 Arama kutusu: yazılan metin kaynağa gidiyor, sonuçlar yoluyla listeleniyor, sonuç yoksa yazıyla söyleniyor. Doğrulama: ekran testi sonuçsuz aramada boş tablo değil yazı gösterildiğini kontrol ediyor
- [x] 11.3 Tablo — üst seviyeler: kategori adı, alt kategoriler, ürünler, durum, işlemler. İşlemler pasif. Doğrulama: ekran testi kolon başlıklarını ve pasif düğmeleri okuyor
- [x] 11.4 Tablo — uç seviye: pazaryeri eşleşmesi kolonu işlemlerden önce beliriyor; eşleşmemiş pazaryeri ayrı işaretli. Doğrulama: ekran testi uç seviyede kolonun geldiğini ve üstte gelmediğini ölçüyor
- [x] 11.5 Seviye gezinme: alt kategorilere inme ve yoldan geri dönme. Doğrulama: ekran testi inip çıkınca doğru seviyenin listelendiğini gösteriyor
- [x] 11.6 Kaynak cevap vermediğinde boş tablo değil, açık hata gösteriliyor. Doğrulama: ekran testi hata metninin göründüğünü ölçüyor

## 12. Masaüstü — değişiklik şeridi ve ürün formu

- [x] 12.1 Değişiklik şeridi: pazaryeri, değişim türü, kategori yolu; adı değişende eski ve yeni ad. ROL/KALIP başlıkları. Doğrulama: ekran testi üç değişim türünün ayrı göründüğünü kontrol ediyor
- [x] 12.2 Şeritte etkilenen ürün sayısı yazılıyor. Doğrulama: ekran testi ürünü etkileyen satırda sayının göründüğünü ölçüyor
- [x] 12.3 `Okudum, kapat` şeridi kapatıyor ve sunucuya bildiriyor; sayfa yeniden açılınca şerit çıkmıyor. Doğrulama: ekran testi kapatma sonrası şeridin gelmediğini gösteriyor
- [x] 12.4 Okunmamış değişiklik yokken şerit hiç çizilmiyor. Doğrulama: ekran testi boş durumda şeridin olmadığını ölçüyor
- [x] 12.5 Tekil Ürün Ekle: kategori kutusu aktif kaynaktan besleniyor, üst kategori seçilemiyor. Doğrulama: ekran testi üst kategorinin seçilemediğini ve uyarı verdiğini gösteriyor

## 13. Uçtan uca doğrulama

- [x] 13.1 Boş veritabanında migration'ları çalıştır, ağacı çek, eşleşmeyi yükle; ağacın gezilebildiğini ve eşleşmenin döndüğünü doğrula
- [x] 13.2 Akıllı modda ürün ekle, sistem moduna geç, geri dön; her iki kategorinin de yerinde durduğunu doğrula
- [x] 13.3 Ağaçta bir kategoriyi sil, senkronu çalıştır, şeritte etkilenen ürün sayısının doğru çıktığını ve okununca bir daha gelmediğini doğrula
- [x] 13.4 Kaynağı kapat, akıllı modda ürün eklemeyi dene; kaydın reddedildiğini ve sebebinin yazıldığını doğrula
- [x] 13.5 `go test ./...` ve masaüstü ekran testlerinin tamamını çalıştır; sıfır hata
- [x] 13.6 `docs/03-development-stages/` altına aşama kaydı yaz (development-stage kuralına göre, uygun ekran klasörü kullanıcıya sorulacak)

## 14. Kategori kaynağı Katalog'un içine alınıyor (ADR-0045)

Gerekçe: `modules/category/` ayrımının ayrı dağıtım, ayrı ölçekleme ya da
ayrı ekip gerekçesi yoktu; ağacın tek müşterisi Katalog ve `CLAUDE.md`
kategori mantığının Katalog içinde durmasını söylüyor. 1-6. gruplar o
ayrımla yazıldı; bu grup ayrımı kaldırıyor.

- [x] 14.1 `docs/.../0045-kategori-kaynagi-katalogun-icinde.md` yaz; ADR-0044'ün başına hangi maddelerin düştüğü, hangilerinin durduğu yazılsın; indeks satırı eklensin. Doğrulama: ADR sayısı ile indeks satırı sayısı eşit
- [x] 14.2 Domain: `SourceCategory`, `CategoryMapping`, `CategoryChange` ve hataları Katalog domain'ine taşı; `ProductCategory` ile karışmayacak adlar. Doğrulama: `go test ./modules/catalog/internal/domain/` geçiyor
- [x] 14.3 `application/port.go`: `CategorySource` port'u kalksın, yerine üç depo port'u ve pazaryeri istemcisi port'u gelsin. Doğrulama: `go vet ./...` temiz, `CategorySource` adı kodda kalmadı
- [x] 14.4 Sorgular: seviye, arama ve değişiklik handler'ları depolardan okusun; yol şeridi tırmanışı ve arama sınırı application'da kalsın. Doğrulama: `go test ./modules/catalog/internal/application/query/` geçiyor
- [x] 14.5 Komutlar: ağaç senkronu ve eşleşme yüklemesi Katalog'un command'ına taşınsın. Doğrulama: `go test ./modules/catalog/internal/application/command/` geçiyor
- [x] 14.6 Infrastructure: üç depo `postgres/`, Trendyol çekicisi `marketplace/`, CSV okuyucusu `seed/` altına; `gateway/category_source.go` silinsin. Doğrulama: `go build ./...` temiz
- [x] 14.7 Migration 019: üç tablo `catalog` şemasında kurulsun, `category` şeması varsa verisi kopyalanıp şema düşürülsün, sıra sayacı ilerletilsin. Doğrulama: dolu bir veritabanında satır sayıları korunuyor, `category` şeması kalmıyor
- [x] 14.8 `main.go`: kategori modülü ve `/category-service` bekçi satırı kalksın, senkron ve eşleşme yüklemesi Katalog'un metotlarını çağırsın. Doğrulama: `TestModuleMigrations` beş modül bekliyor ve geçiyor
- [x] 14.9 openapi: `/category-service` yolları ve yalnız onların kullandığı şemalar silinsin; `/catalog/...` yolları değişmesin. Doğrulama: sarkan `$ref` yok, openapi uyum testi geçiyor
- [x] 14.10 `modules/category/` silinsin; testleri Katalog'un paketlerine taşınsın. Doğrulama: `go test ./...` tamamı geçiyor
- [x] 14.11 Masaüstünün dokunduğu uçlar değişmedi. Doğrulama: masaüstü yeniden derleniyor ve ekran testlerinin tamamı geçiyor
- [x] 14.12 Aşama kaydı ve change belgeleri (proposal, design, spec) yeni yerleşime göre güncellensin. Doğrulama: `openspec validate 17-urun-kategorisi` geçiyor

## Workflow follow-up

- Change gözden geçirildikten sonra arşivle.
- Arşiv sonrası ana spec'lerin `catalog/category-source` ve
  `catalog/source-category-tree` ile güncellendiğini doğrula.

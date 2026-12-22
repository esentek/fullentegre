# FullEntegre

Çok satıcı × çok pazaryeri e-ticaret entegrasyon uygulaması. Tek binary,
modüler monolit. Her kurulum tek bir firmaya aittir.

## Mimari kararlar

Bütün mimari kararlar `docs/02-architecture/adr/tr/` altındadır ve **bağlayıcıdır**.
Kod yazmadan önce ilgili ADR okunur. Bir ADR'ye aykırı kod yazılması gerekiyorsa
kod değil, ADR tartışılır. Eski ADR hiçbir durumda silinmez ve yerinde
düzeltilmez; değişiklik yeni bir ADR olarak yazılır:

- Kararın **tamamı** düşüyorsa eski ADR'nin başına `Superseded by NNNN` eklenir.
- Kararın **bir maddesi** düşüyorsa eski ADR'nin başına hangi maddenin hangi
  ADR'ye taşındığı yazılır, gövdesine dokunulmaz; yeni ADR de neyi değiştirip
  neyi yürürlükte bıraktığını açıkça yazar (örnek: ADR-0039, ADR-0040).

İndeks: [docs/02-architecture/adr/tr/README.md](docs/02-architecture/adr/tr/README.md)

## Katmanlar ve bağımlılık yönü

```
api  ->  application  ->  domain  <-  infrastructure
```

- `domain/` hiçbir şey import etmez. Üçüncü parti kütüphane yasak.
- `application/` pgx, fiber, zap, gobreaker, retryablehttp import etmez.
- Bu kural `modules/arch_test.go` içindeki import testiyle zorlanır.

## Modül yerleşimi

Her bounded context aynı ağacı kullanır (ADR-0004, ADR-0040):

```
modules/<context>/
  module.go                              modülün composition root'u — dışa açık tek dosya
  migrations/
  internal/
    api/server.go                        rota tablosu + Handlers{Commands, Queries}
    application/port.go                  outbound port arayüzleri
    application/response.go              command ve query'nin paylaştığı yanıt tipleri
    application/command/<uc>_handler.go  DURUM DEĞİŞTİRENLER — create, update, delete
    application/query/<uc>_handler.go    YALNIZ OKUYANLAR — get, list
    domain/
    infrastructure/
```

- Adlandırma zorunlu: dosya `<use_case>_handler.go`, struct `<UseCase>Handler`,
  yapıcı `New<UseCase>Handler`, istek tipi `<UseCase>Request`.
- Ayrım ölçütü: handler veritabanına **yazıyorsa** `command/`, yalnız
  **okuyorsa** `query/`.
- `service.go` ve `api/handler.go` yazılmaz. Tekrar eden controller kodu yok;
  her uç `pkg/httpserver.Serve[I,O]` ile bağlanır (ADR-0006, ADR-0025).
- `main.go` modüle yalnız iki şey verir: veritabanı havuzu ve API router'ı.
  Handler'ları `module.go` kurar — `main.go` `internal/`'ı import edemez.

## Dosya başlığı kuralı

Her kod dosyasının başında, `package` satırından önce:

```go
// ROL:     DRIVEN ADAPTER
//          application/order_repository.go'daki Repository
//          outbound port'unu karşılar.
// KALIP:   Adapter (GoF, yapısal)

package postgres
```

`ROL` şunlardan biri: `DRIVING ADAPTER` · `INBOUND PORT` · `OUTBOUND PORT` ·
`DRIVEN ADAPTER` · `DOMAIN` · `COMPOSITION`.
`KALIP` uygulanan GoF kalıbı ya da `-`.

**Başlıktan sonra boş satır zorunlu.** Boş satır olmazsa başlık paket
dokümantasyonu sayılıyor ve `gofmt` girintili satırları kod bloğuna çeviriyor.
Boş satırla ayrıldığında `gofmt` dokunmuyor ve başlık `go doc` çıktısına
girmiyor — doğrusu da bu, çünkü bu bir dosya notu, paket dokümantasyonu değil.

Klasör ve dosya **adları** "port" / "adapter" kelimelerini içermez. Hexagonal
eşlemesi yalnızca yorum satırlarında yaşar.

## Dil

| Ne | Dil |
|---|---|
| Paket, tip, fonksiyon, değişken, veritabanı şeması | İngilizce |
| Kod içindeki yorum satırları, `ROL` / `KALIP` başlıkları | Türkçe |
| ADR ve `docs/01-domain-design/tr/` belgeleri | Türkçe |
| Log ve kullanıcıya dönen hata mesajları | Türkçe |

İş teriminin İngilizce karşılığı kodda tek başına seçilmez; önce
`docs/01-domain-design/tr/05-sozluk/` içine yazılır. Ayrıntı:
[ADR-0037](docs/02-architecture/adr/tr/0037-kod-ve-belge-dili.md).

## Kütüphane kuralı

Kütüphane seçiminin ölçütü **alan değil güvenilirliktir** (ADR-0039): kaynağı
belli, yaygın kullanılan ve bakımlı bir kütüphane güvenlikte de kullanılabilir;
kaynağı belirsiz, az kullanılan, denenmemiş kütüphane her alanda reddedilir.

Standart kütüphane bir iş için en doğru araçsa orada kalır: şifreleme ve şifre
özütü stdlib ile yapılır (`crypto/aes`, `crypto/cipher`, `crypto/pbkdf2`,
`crypto/rand`, `crypto/subtle`). JWT için olgun bir kütüphane kullanılır
(`github.com/golang-jwt/jwt/v5`, yalnız HS256).

Serbest olanlar: Fiber, zap, pgx, golang-migrate, prometheus,
go-playground/validator, go-retryablehttp, gobreaker, x/time/rate,
testcontainers-go, golang-jwt.

## Güvenlik

`docs/02-architecture/adr/tr/0036-guvenlik-tabani.md` 28 kuralı listeler. En sık
ihlal edileni: **kayıt sahipliği**. Hiçbir sorgu yalnız `id` ile çalışmaz; her
sorgu satıcı kimliğiyle birlikte çalışır.

Yetki iki katmanlı ve ikisi de `cmd/server/main.go` içindeki `guards` tablosunda
kurulur (ADR-0038): önce `AuthMiddleware` (geçerli jeton), sonra
`RequireAnyPerm` (o panelin izni). **Yeni bir korunan uç öneki eklenince o
tabloya da satır eklenir** — yoksa uç sessizce korumasız kalır. Sıra
değiştirilemez: izin kontrolü kullanıcıyı jetondan okur, onu context'e koyan
`AuthMiddleware`'dir.

Hiçbir kimlik bilgisi (API anahtarı, şifre, token) koda, belgeye, log'a ya da
commit'e yazılmaz.

## Anlatım

Geliştiricinin profesyonel yazılım tecrübesi yok. Teorik bilgisi okuma ve video
izlemeden geliyor.

- **Karar sorusu sormadan önce konuyu öğret.** Önce "bu nedir, ne işe yarar",
  sonra seçenekler, en son onay isteği.
- Kısaltma açılmadan kullanılmaz (CI, CLI, DTO, TLS, PR).
- Kısa yaz. Madde madde yaz. Uzun paragraf okunamıyor.
- Kararı iki seçeneğe indir, her birinin bedelini bir cümleyle söyle.
- Bir karar değişirse NE değişti / NE değişmedi ayrı yazılır.
- **Açıklama tarzı:** Ne uzun uzun detaylara ve kalabalık cümlelere boğ,
  ne de 1-2 kelimelik slayt cümleleri kur. Karşındaki yazılım, programlama
  dili ve sistem tecrübesi olmayan biri. Açıkladığın şeylerin neyden
  bahsettiği anlaşılabilir olacak — bağlamı ver, sebebi anlat, ama lafı
  uzatma.

## Belge disiplini

- Bir dosya = bir soruya cevap. İki dosya aynı soruya cevap veriyorsa biri ölür.
- Konuşma dosyada yapılmaz. Karar dosyaya yazılır; değişirse dosya yeniden
  yazılır, altına ekleme yapılmaz.
- Terimler İngilizce, anlatım Türkçe.
- Diyagramlar Mermaid olarak yaşar. Otomatik yerleşim okları birbirine
  sokuyorsa elle yazılmış SVG kullanılır (`docs/01-domain-design/tr/04-context-map/`).
- Aforizma, vurucu tek cümle, benzetme zinciri yazılmaz. Düz teknik anlatım.

`docs/03-development-stages/` insan için tutulur; başka hiçbir işte okunmaz.

## Git

- Commit mesajlarına AI attribution eklenmez. `Co-Authored-By`,
  "Generated with Claude Code" gibi satırlar yazılmaz.
- Commit yalnızca açıkça istendiğinde atılır.

## Yayınlama

GitHub'a yalnızca şunlar gider: `fullentegre/`, `docs/`, `openspec/`,
`.claude/`, kök dosyalar. Geri kalanı `.gitignore`'dadır.

Kategori eşleştirme ve maliyet bazlı fiyatlama mantığı Katalog context'i içinde,
aynı kodda durur. Yalnızca yayınlama anında o fonksiyonların gövdesi dışarıda
bırakılır.

## OpenSpec

Kod değişiklikleri OpenSpec üzerinden yürür: `openspec/changes/<ad>/`.
Explore modunda dosya yazılmaz.

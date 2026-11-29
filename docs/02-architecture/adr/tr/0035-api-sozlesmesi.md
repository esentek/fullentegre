# ADR-0035 — API sözleşmesi ve sürümleme

- **Durum:** Kabul edildi
- **Tarih:** 2026-11-29
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0025](0025-dogrulama.md), [ADR-0030](0030-derleme-ci.md), [ADR-0034](0034-flutter-mobil.md)

## Bağlam

Üç istemci var ([ADR-0032](0032-qt-masaustu.md),
[ADR-0033](0033-react-web.md), [ADR-0034](0034-flutter-mobil.md)) ve üçü de aynı
HTTP uçlarını çağırıyor.

İki soru: uç adreslerinde sürüm numarası olacak mı, ve "hangi uca ne gönderilir"
bilgisi nerede yazılı olacak.

## Karar

### Sürümleme

Uçlar `/api/v1` öneki alır.

```go
v1 := app.Group("/api/v1")
siparisModule.RegisterRoutes(v1)
```

Kırıcı bir değişiklik gerekirse `/api/v2` açılır ve `v1` bir süre yaşamaya devam
eder.

Gerekçe tek ve somut: **Flutter.** Telefondaki uygulama zorla güncellenemiyor;
kullanıcı uygulamayı açmazsa eski sürüm cebinde kalıyor ve eski uçları çağırmaya
devam ediyor. Masaüstü ve web'de bu sorun yok — ikisini de aynı anda dağıtmak
mümkün.

Maliyeti neredeyse sıfır: route'ların önüne bir grup eklemek.

### Sözleşmenin yeri

`openapi.yaml` tek doğru kaynak. Elle yazılıyor; her yeni uç eklendiğinde bir
giriş daha ekleniyor.

```yaml
/api/v1/orders/fetch:
  post:
    parameters: [seller_id, marketplace_id]
    responses:
      200: { fetched, ingested, updated, skipped }
      400: { kod, mesaj }
```

Sır içermiyor — alan adları ve hata kodları var, API anahtarı yok.

### Uyum testi

Elle yazılan bir dosyanın en büyük riski kodla ayrışması. Bunu kapatmak için CI'da
([ADR-0030](0030-derleme-ci.md)) küçük bir test koşuyor:

```
Fiber'ın gerçekten kayıtlı route listesi  <->  openapi.yaml'daki uçlar

kodda var, yaml'da yok   ->  test patlar
yaml'da var, kodda yok   ->  test patlar
```

Yaklaşık 40 satır. Kod üretici, annotation ya da dış araç yok.

Dosyanın **içeriği** kod yazılırken doluyor; uçlar henüz mevcut değil. Şimdi
kararlaştırılan şey kuralın kendisi: her yeni uç `openapi.yaml`'a da yazılır,
yazılmazsa CI engeller.

## Neden diğerleri değil

### Sürümsüz uçlar (`/orders/fetch`)

Normalde savunulacak seçenek: API dışarıya açılmıyor, hem sunucu hem istemci
aynı kişinin. Sürümleme bürokrasisi gereksiz görünüyor.

Reddedilme gerekçesi yalnız Flutter. Mobil istemci olmasaydı bu seçenek
seçilirdi.

### Başlık (header) ile sürümleme (`Accept: application/vnd.fullentegre.v2`)

URL'yi temiz tutuyor ve REST açısından daha doğru kabul ediliyor. Bedeli: tarayıcı
adres çubuğundan ya da `curl` ile denemek zorlaşıyor, ve hangi sürümün
çağrıldığı log'da doğrudan görünmüyor. URL öneki hata ayıklamayı kolaylaştırıyor.

### Koddan sözleşme üretmek (swaggo gibi annotation araçları)

Yorum satırlarından `openapi.yaml` üretiliyor; ayrışma imkânsız.

Reddedilme gerekçesi: `api/` katmanındaki dosyalar araç sözdizimi taşıyan uzun
yorum blokları alıyor, ve bir araç kurulumu daha gerekiyor. Uyum testi aynı
güvenceyi 40 satırla sağlıyor.

### Sözleşme dosyası tutmamak

Sözleşme kodun kendisi; Flutter yazarken `fetch_orders_handler.go` dosyasındaki
`FetchOrdersRequest` struct'ına bakılıyor.

İki sorun. Üç istemci için üç kez Go koduna girmek gerekiyor, ve istemci
kodunun bir kısmının `openapi.yaml`'dan üretilme imkânı kayboluyor.

"Kod yazılırken karar verelim" seçeneği de değerlendirildi; dosyanın içeriği
gerçekten şimdi yazılamaz. Kararın **kuralı** ile **içeriği** ayrılarak
çözüldü: kural şimdi, içerik kod yazılırken.

### Önce uçları yazıp sonra toplu `openapi.yaml` çıkarmak

Savunulabilir. Bedeli: kırk uç biriktiğinde geriye dönük yazmak sıkıcı bir iş
ve büyük olasılıkla hiç yapılmıyor.

### gRPC ya da GraphQL

gRPC sözleşmeyi `.proto` dosyasıyla zorunlu kılıyor ve istemci kodu üretiyor —
teknik olarak daha güçlü. Reddedilme gerekçesi: tarayıcıdan doğrudan
çağrılamıyor (bir vekil katman gerekiyor), ve üç istemci için üç ayrı kod
üretme hattı kurulması gerekiyor.

GraphQL istemciye istediği alanı seçme imkânı veriyor. Bu projede istemciler de
sunucu da aynı kişinin; esnekliğin karşılığı yok, sorgu karmaşıklığı ve N+1
sorunu var.

## Sonuçlar

**İyi yönü**

- Eski bir mobil sürüm kırılmıyor.
- Üç istemci tek dosyaya bakıyor.
- Sözleşme ile kod arasındaki ayrışma CI'da yakalanıyor.
- Dış araç ve kod üretici yok.

**Bedeli**

- Her yeni uç iki yere yazılıyor: koda ve `openapi.yaml`'a.
- `v2` açıldığında iki sürüm bir süre birlikte yaşıyor; `api/` katmanında iki
  DTO kümesi bulunuyor. `application/` ve `domain/` etkilenmiyor
  ([ADR-0025](0025-dogrulama.md)).
- `openapi.yaml` GitHub'da yayınlandığında uç listesi herkese görünüyor.
  Güvenlik gizliliğe dayanmadığı için ([ADR-0036](0036-guvenlik-tabani.md))
  kabul edildi.
- Uyum testi uç adreslerini karşılaştırıyor, gövde şemalarını değil. Alan adı
  değişikliği testten kaçabiliyor.

# ADR-0025 — Girdi doğrulama

- **Durum:** Kabul edildi
- **Tarih:** 2026-11-29
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0007](0007-zengin-domain.md), [ADR-0008](0008-invariant-korumasi.md), [ADR-0024](0024-hata-yonetimi.md)

## Bağlam

İki ayrı doğrulama var ve karıştırılması yaygın bir hata.

```
ŞEKİL DOĞRULAMASI    "seller_id alanı boş gelmiş"
                     "adet sayı değil, metin gelmiş"
                     HTTP girdisinin biçimi hakkında

İŞ KURALI            "stok 5 iken 10 düşülemez"
                     "teslim edilmiş sipariş iptal edilemez"
                     domainin kendisi hakkında
```

İkincisi `domain/` içinde, aggregate metotlarında
([ADR-0008](0008-invariant-korumasi.md)). Bu ADR birincisinin nerede yapılacağını
belirliyor.

Kısıt şu: `application/` katmanı hexagonal sınırın içinde ve altyapı
kütüphanesi görmemesi gerekiyor ([ADR-0005](0005-katmanlar.md)). Doğrulama
kütüphanesi oraya girerse kural kırılıyor.

## Karar

**Şekil doğrulaması `api/` katmanındaki DTO'da.**

```go
// api/ katmanı
type FetchOrdersRequest struct {
    SellerID      string `query:"seller_id"      validate:"required,uuid"`
    MarketplaceID string `query:"marketplace_id" validate:"required"`
}
```

`go-playground/validator` çağrısı `pkg/httpserver/` içinde, tek yerde. Her
handler ayrı ayrı `validate.Struct(...)` çağırmıyor; bütün uçlar oradan geçtiği
için doğrulamanın atlanması mümkün değil.

**`application/` komutu domain tipleriyle çalışır.**

```go
// application/ katmanı
type FetchOrdersCommand struct {
    SellerID      domain.SellerID
    MarketplaceID domain.MarketplaceID
}
```

Etiket yok, kütüphane yok. `application/` validator'ı import etmiyor; import
testi ([ADR-0004](0004-modul-siniri.md)) bunu zorluyor.

**Dönüşümü DTO yapar.**

```go
func (r FetchOrdersRequest) ToCommand() (app.FetchOrdersCommand, error) {
    sellerID, err := domain.NewSellerID(r.SellerID)
    if err != nil {
        return app.FetchOrdersCommand{}, err
    }
    ...
}
```

**Üç katman, üç sorumluluk:**

```
api/           şekil doğru mu          validate etiketi + kütüphane
application/   orkestrasyon            domain tipleri alır
domain/        iş kuralı doğru mu      yapıcı ve metot doğrulaması
```

Hata tipi her üç katmanda da `apperr.Gecersiz`
([ADR-0024](0024-hata-yonetimi.md)); `api/` ikisini aynı biçimde 400 olarak
döndürüyor.

## Neden diğerleri değil

### Etiketleri `application/` komutuna koymak

Teknik olarak katman kuralı ihlal edilmiyor: etiket bir dize, `application/`
validator'ı import etmiyor, doğrulama yine `pkg/httpserver/` içinde yapılıyor.
Daha az dosya, daha az dönüşüm kodu.

Reddedilme gerekçesi value object'ler. `Para` tipi JSON'dan doğrudan okunamıyor
— `{"fiyat": "120.50 TRY"}` bir dize, `Para` değil. Komut domain tipleri
taşıyorsa HTTP gövdesinden doğrudan doldurulamıyor, dolayısıyla araya bir DTO
girmek zorunda. DTO zaten gerektiğinde etiketi orada tutmak daha az yer
değiştirme demek.

İkinci gerekçe API sürümleme ([ADR-0035](0035-api-sozlesmesi.md)): `v2`'de alan
adı değişirse `v2` DTO'su değişiyor, `application/` komutu aynı kalıyor. Etiket
komutta olursa iki API sürümü aynı struct'ı paylaşmak zorunda kalıyor.

### Domain struct'ını doğrudan HTTP tipi olarak kullanmak

Tek tip, en az kod: domain struct'ına `json` etiketi eklenip doğrudan
serileştirilmesi. `Para` ve `OrderID` gibi value object'ler
([ADR-0007](0007-zengin-domain.md)) bunu imkânsız kılıyor. Ayrıca domain
struct'ının alanları dışa kapalı ([ADR-0008](0008-invariant-korumasi.md)); JSON
çözücüsü onları doldurmuyor.

### Kütüphanesiz elle doğrulama

`if r.SellerID == "" { return hata }` zinciri. Yansıma (reflection) yok,
bağımlılık yok, hata mesajı tam kontrol altında.

Tartışıldı. Kütüphane kuralı yalnız güvenlik ve şifrelemeyi kapsıyor
([ADR-0022](0022-kimlik-bilgisi.md)); doğrulama o kapsamda değil. Etiketlerin
tasarruf ettiği kod gerçek: on modül × uç başına beş alan için elle yazılmış
yüzlerce koşul.

### Doğrulamayı ortak bir komut hattında yapmak

Her komutu otomatik doğrulayan bir sarmalayıcı katman. Go'da böyle bir hat
kurulmuyor ([ADR-0011](0011-mediator-yok.md)). Aynı etkiyi `pkg/httpserver/`
içindeki tek doğrulama çağrısı sağlıyor.

## Sonuçlar

**İyi yönü**

- `application/` ve `domain/` doğrulama kütüphanesi görmüyor.
- Doğrulama çağrısı tek yerde; her handler'da tekrarlanmıyor ve atlanamıyor.
- API alan adı değişikliği yalnız DTO'yu etkiliyor.
- Value object'ler domain sınırını geçmeden oluşuyor; `application/` geçersiz
  bir `Para` görmüyor.

**Bedeli**

- Her uç için bir DTO ve bir `ToCommand()` yazılıyor. Alan sayısı arttıkça
  dönüşüm kodu uzuyor.
- Aynı alan iki yerde tanımlanıyor: DTO'da `string`, komutta `SellerID`.
- Etiket tabanlı doğrulama yansıma kullanıyor; hata mesajları kütüphanenin
  biçiminde geliyor ve Türkçeleştirmek için ayrı eşleme gerekiyor.

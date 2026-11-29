# ADR-0008 — Invariant koruması

- **Durum:** Kabul edildi
- **Tarih:** 2026-11-29
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0007](0007-zengin-domain.md), [ADR-0009](0009-aggregate.md), [ADR-0024](0024-hata-yonetimi.md)

## Bağlam

**Invariant**, nesnenin her zaman doğru olmak zorunda olduğu şey. Örnekler:
siparişin en az bir kalemi olur, stok eksiye düşmez, paranın para birimi boş
olmaz.

Zengin domain modeli ([ADR-0007](0007-zengin-domain.md)) seçildiyse bu kuralların
nerede ve nasıl korunacağı belirlenmeli.

## Karar

Üç mekanizma birlikte çalışır.

**1. Alanlar dışa kapalı.**

```go
type Order struct {
    id       OrderID
    sellerID SellerID
    lines    []OrderLine
    status   OrderStatus
}
```

Küçük harfle başlayan alan paket dışından görünmez. Dışarıdan atama imkânsız.

**2. Yapıcı doğrular ve hata döner.**

```go
func NewOrder(id OrderID, sellerID SellerID, lines []OrderLine) (*Order, error) {
    if len(lines) == 0 {
        return nil, apperr.Invalid("order.no_lines", "sipariş en az bir kalem içermeli")
    }
    ...
}
```

Hiçbir yapıcı sessizce geçersiz nesne üretmez. Dönüş tipi her zaman
`(T, error)`.

**3. Durum değiştiren metotlar hata döner.**

```go
func (o *Order) Pack() error {
    if o.status != StatusNew {
        return apperr.Invalid("order.invalid_transition", "yalnız yeni sipariş paketlenebilir")
    }
    o.status = StatusPacked
    return nil
}
```

**Veritabanından kurmak için ayrı bir fonksiyon bulunur.**

```go
func RehydrateOrder(id OrderID, sellerID SellerID, lines []OrderLine,
                    status OrderStatus) *Order
```

Bu fonksiyon doğrulama yapmaz, hata dönmez. Gerekçesi: kalıcı veri zaten bir
kez doğrulanmış halde yazıldı. Yapıcıyla yüklemeye çalışmak iki soruna yol
açıyor — eski kayıtlar yeni kural yüzünden yüklenemez hale geliyor, ve durum
geçişi metotla yapılmak zorunda olduğu için `Paketlendi` durumundaki bir kaydı
yüklemek mümkün olmuyor.

Bu fonksiyon yalnız `infrastructure/` içinden çağrılır; adı bunu açıkça
belirtiyor ki `application/` katmanında yanlışlıkla kullanılmasın.

## Neden diğerleri değil

### Doğrulamayı yapıcıdan çıkarıp ayrı bir `Validate()` metoduna almak

Nesne oluşturulduktan sonra `o.Validate()` çağrılması. Yapıcı sade kalıyor ve
doğrulama istenen yerde yapılıyor. Bedeli şu — çağırmayı unutan bir kod yolu
geçersiz nesne üretiyor ve derleyici bunu söylemiyor. Yapıcıda doğrulama bu
riski ortadan kaldırıyor: geçersiz nesne hiç var olmuyor.

### Her şeyi `application/` katmanında doğrulamak

Doğrulamayı yalnız komut struct'larına konan etiketlerle yapmak. Sorunu şu —
`domain/` tipleri korunmasız kalıyor. Bir başka yoldan (geri doldurma işi, toplu
içe alma, pazaryerinden yutma) aynı nesne doğrulamasız oluşturulabiliyor, çünkü
o yollar komut struct'ından geçmiyor.

Katman bazlı doğrulama ayrı bir konu olarak duruyor
([ADR-0025](0025-dogrulama.md)); o doğrulama HTTP girdisinin şeklini kontrol
ediyor, domain invariant'ını değil. İkisi aynı şey değil.

### Panic kullanmak

`MustNewBarkod(...)` biçiminde, hata yerine panikleyen yapıcılar. Test kodunda ve
sabit değerlerde kullanışlı: `if err != nil` satırı yazmaktan kurtarıyor. Üretim
kodunda kullanılmaz, çünkü kullanıcı girdisi yüzünden süreç düşmemeli.

`Must...` biçimindeki yapıcılar yalnız test dosyalarında kullanılabilir.

## Sonuçlar

**İyi yönü**

- Bellekte geçersiz domain nesnesi bulunamıyor.
- Kural tek yerde; yeni bir çağrı yolu açıldığında otomatik uygulanıyor.
- Hata tipli olduğu için `api/` katmanı doğru HTTP kodunu üretebiliyor
  ([ADR-0024](0024-hata-yonetimi.md)).

**Bedeli**

- Her yapıcı çağrısında `error` kontrolü yazılıyor; kod uzuyor.
- `Rehydrate...` fonksiyonu doğrulamayı atladığı için bir kaçış yolu oluşturuyor.
  Bu fonksiyon yalnız `infrastructure/` içinden çağrılır; import testi bunu
  doğrudan zorlayamıyor, kod incelemesine kalıyor.

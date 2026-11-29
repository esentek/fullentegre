# ADR-0024 — Hata yönetimi

- **Durum:** Kabul edildi
- **Tarih:** 2026-11-29
- **Karar sahibi:** Yazılım geliştirici ve Claude
- **İlgili:** [ADR-0008](0008-invariant-korumasi.md), [ADR-0026](0026-gozlemlenebilirlik.md), [ADR-0036](0036-guvenlik-tabani.md)

## Bağlam

Hatanın üç ayrı tüketicisi var ve üçü farklı şey istiyor:

```
kullanıcı      "stok yetersiz" gibi anlaşılır bir mesaj
api/ katmanı   doğru HTTP durum kodu (400 mü 404 mü 500 mü)
geliştirici    hatanın hangi çağrı zincirinden geldiği
```

Go'da hata bir değer; `error` arayüzü yalnız `Error() string` sunuyor. Bu üç
ihtiyacı karşılamak için ek yapı gerekiyor.

## Karar

**Tek ortak hata tipi, `pkg/apperr`.**

```go
type Kind int

const (
    KindUnknown Kind = iota
    KindInvalid        // kullanıcı girdisi hatalı     -> 400
    KindNotFound       // kayıt yok                    -> 404
    KindUnauthorized   // kimlik doğrulanamadı         -> 401
    KindForbidden      // kimlik var, yetki yok        -> 403
    KindConflict       // aynı kayıt zaten var         -> 409
    KindExternal       // pazaryeri / tedarikçi hatası -> 502
)

type Error struct {
    Kind    Kind
    Code    string   // "order.no_lines" — makine okur
    Message string   // "sipariş en az bir kalem içermeli" — insan okur
    wrapped error
}
```

İki alan iki tüketici için: `Kind` HTTP kodunu belirliyor, `Code` istemcinin
dallanabileceği sabit bir dize.

**Sarmalama `%w` ile.** Zincir korunuyor:

```go
if err := repo.Save(ctx, o); err != nil {
    return fmt.Errorf("sipariş kaydı (id %s): %w", o.ID(), err)
}
```

`errors.As` ile en içteki `apperr.Error` bulunup `Kind` okunuyor.

**Log yalnız `api/` katmanında, bir kez.**

```go
// api/ katmanında, tek yerde
func writeError(c fiber.Ctx, err error) error {
    var ae *apperr.Error
    if errors.As(err, &ae) {
        if ae.Kind == apperr.KindInvalid || ae.Kind == apperr.KindNotFound {
            log.Warn("istek reddedildi", "code", ae.Code, "yol", c.Path())
        } else {
            log.Error("işlem başarısız", "code", ae.Code, "hata", err)
        }
        return c.Status(httpStatus(ae.Kind)).JSON(response{Code: ae.Code, Message: ae.Message})
    }
    log.Error("beklenmeyen hata", "hata", err, "yol", c.Path())
    return c.Status(500).JSON(response{Code: "internal_error", Message: "beklenmeyen bir hata oluştu"})
}
```

`domain/` ve `application/` katmanları **loglamaz**. Hata döndürürler, log üst
katmanda bir kez yazılır. Gerekçe: her katman loglarsa aynı hata üç kez
görünüyor ve log dosyasında hangisinin asıl olay olduğu kayboluyor.

Arka plan işleri (outbox işçisi, zamanlayıcı) `api/` katmanından geçmediği için
kendi tur sonlarında loglar; orası onların en üst katmanı.

**Kullanıcıya iç detay gitmiyor.** SQL metni, dosya yolu, yığın izi (stack
trace) cevaba konmuyor ([ADR-0036](0036-guvenlik-tabani.md), 15. kural). İç
detay log'a yazılıyor, kullanıcıya `Code` ve `Message` dönüyor.

## Neden diğerleri değil

### Nöbetçi hatalar (`var ErrStokYetersiz = errors.New(...)`)

Go'nun standart yolu; `errors.Is` ile kontrol ediliyor ve okunabilir.

Reddedilme gerekçesi: HTTP kodunu belirlemek için `api/` katmanının her nöbetçi
hatayı tek tek tanıması gerekiyor. On modül × modül başına on nöbetçi hata = yüz
satırlık bir eşleme tablosu, ve yeni bir hata eklendiğinde o tabloyu güncellemek
unutulabiliyor — unutulduğunda kullanıcı 400 yerine 500 görüyor.

`Kind` alanı bu eşlemeyi tek yerde ve zorunlu hale getiriyor: yeni hata
yazarken bir `Kind` seçmek zorunlu.

### Modül başına ayrı hata tipi

`OrderError`, `StockError` biçiminde. Modül sınırını hata tarafında da
sürdürüyor. Bedeli: `api/` katmanı on ayrı hata tipini tanımak zorunda ve
`errors.As` çağrısı her tip için tekrarlanıyor. Tek ortak tip bu tekrarı
ortadan kaldırıyor.

### Yalnız üç kaba tür (bilinmeyen / yetki / geçersiz girdi)

Daha az tür, daha az karar. Bu projede yedi tür gerekiyor: `KindNotFound` ve
`KindConflict` ayrı olmalı (404 ve 409 farklı anlam taşıyor), `KindExternal` de ayrı
olmalı çünkü pazaryeri hatası kullanıcının düzeltebileceği bir şey değil ve
arayüzde farklı gösterilmesi gerekiyor.

### Panik ve kurtarma (panic/recover) ile hata taşımak

İş kuralı ihlalinde panik atıp üst katmanda `recover` etmek. Daha kısa kod.
Go'da deyimsel değil, ve beklenen bir durum (geçersiz girdi) için istisna
mekanizması kullanmak gerçek bir programlama hatasıyla kullanıcı hatasını aynı
yola sokuyor.

`recover` yalnız goroutine'leri korumak için kullanılıyor (outbox işçisi,
zamanlayıcı) — hata taşımak için değil ([ADR-0027](0027-yasam-dongusu.md)).

### Her katmanda loglamak

Repository, handler ve route'un ayrı ayrı loglaması. Hatanın kaybolmayacağı
garanti ediliyor. Bedeli: log dosyasında bir sipariş hatası üç satır üretiyor ve
hangisinin kök sebep olduğu belirsizleşiyor.

## Sonuçlar

**İyi yönü**

- HTTP kodu eşlemesi tek yerde; yeni hata eklendiğinde `Kind` seçmek zorunlu.
- `Code` sabit olduğu için istemci (React, Flutter) ona göre dallanabiliyor;
  mesaj metni değişse bile istemci kırılmıyor.
- Log'da bir olay bir satır.
- Sarmalama zinciri korunduğu için hatanın nereden geldiği log'da görünüyor.

**Bedeli**

- `pkg/apperr` ortak bir paket; bütün modüller onu import ediyor. Modül
  bağımsızlığında bir istisna, ama hata sözleşmesi olmadan katmanlar arası
  iletişim kurulamıyor.
- `Code` dizeleri elle yazılıyor; yazım hatası derleme zamanında yakalanmıyor.
  Modül başına sabit olarak tanımlanır.
- Her hata dönüşünde `fmt.Errorf` ile bağlam eklemek disiplin gerektiriyor;
  eklenmezse zincir bilgi taşımıyor.

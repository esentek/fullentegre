# ADR-0012 — Modüller arası senkron çağrı (gateway)

- **Durum:** Kabul edildi
- **Tarih:** 2026-11-29
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0006](0006-port-yerlesimi.md), [ADR-0013](0013-event-bus.md), [ADR-0014](0014-outbox.md)

## Bağlam

Bazı akışlarda bir modül diğerinin cevabını **beklemek zorunda**. Perakende
satışta stok düşmezse satış tamamlanamaz; kullanıcı ekranda sonucu görmek
istiyor. Bu akış olayla çözülemez, çünkü olay asenkron
([ADR-0013](0013-event-bus.md)) ve cevap dönmüyor.

Soru: senkron çağrı nasıl yapılacak, transaction sınırı nerede olacak.

## Karar

Senkron modüller arası çağrı gateway üzerinden yapılır. Üç kural:

**1. Arayüzü çağıran modül tanımlar.**

```
modules/siparis/internal/application/stock_reducer.go
    type StockReducer interface {
        Reduce(ctx context.Context, sellerID SellerID, barcode Barcode, quantity int) error
    }

modules/siparis/internal/infrastructure/stokgw/reducer.go
    // ROL: DRIVEN ADAPTER — application/stock_reducer.go'daki
    //      StockReducer outbound port'unu karşılar.
    // KALIP: Adapter (GoF, yapısal)

modules/stok/module.go
    // ROL: INBOUND PORT — Sipariş modülünün StockReducer arayüzünü karşılar.
    // KALIP: Facade (GoF, yapısal)
```

Stok modülü Sipariş'in arayüzünü import etmez; metot imzalarını karşıladığı için
örtük olarak uyar.

**2. Çağrı birebir.** Gateway bire bir çağrı yapar, yayın yapmaz. Bir çağrının
tek bir alıcısı vardır.

**3. Her modül kendi transaction'ını açar.**

Transaction modül sınırını **geçmez**. Sipariş kendi transaction'ında kaydeder,
kapatır, sonra Stok'u çağırır. Stok kendi transaction'ını açar.

```mermaid
sequenceDiagram
    participant S as Sipariş
    participant K as Stok
    S->>S: tx1 aç · kaydet · tx1 kapat
    S->>K: Reduce(sellerID, barcode, quantity)
    K->>K: tx2 aç · düş · tx2 kapat
    K-->>S: error / nil
```

Sonucu: Stok başarısız olursa Sipariş'in kaydı geri alınmıyor. Bu durum
telafiyle çözülür — Sipariş kaydı "stok düşülemedi" olarak işaretlenir ve
kullanıcıya gösterilir.

## Neden diğerleri değil

### Transaction'ı modül sınırının üstünden geçirmek

İki modülün yazması tek transaction'da olurdu, ya ikisi de olur ya hiçbiri.
Teknik olarak mümkün — tek veritabanı, tek süreç.

Reddedilme gerekçesi: o transaction'ı kim açarsa iki modülün iç işleyişini
bilmek zorunda kalıyor. Bir aggregate kuralı ([ADR-0009](0009-aggregate.md)) da
bu durumda kırılıyor. Ayrıca bir modül ileride ayrı sürece taşınırsa bütün bu
akışların yeniden yazılması gerekiyor; sınırı şimdiden transaction'sız tutmak
o maliyeti ödememek demek.

### Her şeyi olayla çözmek

Olay asenkron ve cevap dönmüyor ([ADR-0013](0013-event-bus.md)). Perakende
satışta kullanıcı "stok yetersiz" cevabını anında görmek zorunda. Olayla bu
akış kurulamıyor.

### Modülün repository'sini doğrudan çağırmak

En az kod. Modül sınırını ([ADR-0004](0004-modul-siniri.md)) tamamen ortadan
kaldırıyor; `internal/` kuralı derleyici düzeyinde buna izin vermiyor.

### Servis bulucu (service locator) ya da DI container

Gateway'leri çalışma zamanında çözmek. [ADR-0015](0015-manuel-dependency-injection.md) gerekçesiyle
reddedildi: bağlama görünür olmalı.

## Sonuçlar

**İyi yönü**

- Modül sınırı hem derleyici hem transaction düzeyinde korunuyor.
- Sipariş modülü Stok modülünü import etmiyor; bağımlılık yalnız `main.go`'da
  görünüyor.
- Bir modülün ayrı sürece taşınması durumunda yalnız adapter değişiyor.

**Bedeli**

- Kısmi başarısızlık mümkün: Sipariş kaydedildi, stok düşülemedi. Telafi mantığı
  elle yazılıyor.
- Gateway başına bir arayüz, bir adapter ve bir bağlama satırı yazılıyor.
- Çağrı zinciri uzadığında (A → B → C) hata izini takip etmek zorlaşıyor;
  `apperr` sarmalaması ([ADR-0024](0024-hata-yonetimi.md)) bu yüzden önemli.

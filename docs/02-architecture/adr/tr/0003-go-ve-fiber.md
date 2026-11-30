# ADR-0003 — Go dili ve Fiber web çerçevesi

- **Durum:** Kabul edildi
- **Tarih:** 2026-11-29
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0005](0005-katmanlar.md), [ADR-0011](0011-mediator-yok.md)

## Bağlam

Uygulama bir arka uç servisi: pazaryeri API'lerinden veri çekiyor, dönüştürüyor,
veritabanına yazıyor, kendi arayüzlerine HTTP sunuyor. Üç istemci var — masaüstü
(Qt), web (React), mobil (Flutter).

İş yükünün karakteri belirleyici: çok sayıda eşzamanlı dış HTTP çağrısı
(satıcı × pazaryeri × iş türü), düzenli aralıklı arka plan işleri, uzun süre
çalışan tek süreç.

Dil ve web çerçevesi seçimi, geri dönülmesi en pahalı karar; baştan
gerekçelendirilmesi gerekiyor.

## Karar

Go ve Fiber ile devam edilir.

## Neden diğerleri değil

### C# / .NET

Modüler monolit ve DDD konusunda en olgun örnekler C# ekosisteminde. Ama o
örneklerin merkezindeki command bus ve dekoratör hattı, C#'ın generic
yeteneklerinden doğan çözümler ve Go'da karşılığı yok
([ADR-0011](0011-mediator-yok.md)). Aynı mimariyi C#'ta kurmak kolay olurdu ama
amaç Go'daki deyimsel çözümü öğrenmek.

Teknik gerekçe: eşzamanlı dış çağrı yönetiminde goroutine'in sağladığı sadelik,
aynı işi `async/await` ile yapmak için gereken kod miktarının altında kalıyor.
Bu uygulama satıcı × pazaryeri × iş türü boyutunda sürekli paralel çağrı
yapıyor.

### Java / Spring

Bağımlılık enjeksiyonu container üzerinden, yapılandırma annotation ile yürüyor.
[ADR-0015](0015-manuel-dependency-injection.md) kararı tam ters yönde: elle, görünür bağlama.
Spring'in getirdiği yapı bu projenin ihtiyacından büyük.

### Fiber yerine `net/http`

Go 1.22'den beri yol değişkenli yönlendirme (`GET /products/{id}`) standart
kütüphanede. Fiber'ı atmak projedeki üçüncü parti kütüphane sayısını `pgx`
dışında sıfıra indirirdi.

Fiber'ın seçilme gerekçesi: on modülün route kaydı, middleware zinciri, gövde
çözümleme ve merkezi hata yakalaması Fiber'da hazır ve birlikte çalışıyor.
`net/http` ile aynı yapıyı kurmak için bu parçaların elle yazılması gerekiyor
ve kazanç yalnız bağımlılık sayısında.

Bağımlılık riski sınırlı tutuluyor: Fiber yalnızca `api/` katmanında ve
`pkg/httpserver/` içinde görünür; `application/` ve `domain/` onu import etmez
([ADR-0005](0005-katmanlar.md)). Gerekirse değiştirmek iki klasörü etkiliyor.

## Sonuçlar

**İyi yönü**

- Tek statik binary, CGO yok. Dağıtım bir dosya kopyalamaktan ibaret.
- Goroutine ve `context` ile poller ve outbox işçisi doğal biçimde çözülüyor.
- Standart kütüphane güvenlik tarafını tek başına karşılıyor
  ([ADR-0022](0022-kimlik-bilgisi.md)).

**Bedeli**

- Fiber `net/http` arayüzlerini birebir kullanmıyor; standart kütüphane
  ekosistemindeki bazı middleware'ler doğrudan takılmıyor.
- Go'da generic metot olmadığı için command bus kurulamıyor
  ([ADR-0011](0011-mediator-yok.md)); handler bağlama elle yapılıyor.

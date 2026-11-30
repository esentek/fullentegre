# ADR-0030 — Derleme ve sürekli bütünleştirme

- **Durum:** Kabul edildi
- **Tarih:** 2026-11-29
- **Karar sahibi:** Yazılım geliştirici ve Claude
- **Karar türü:** teknik tercih
- **İlgili:** [ADR-0029](0029-test-stratejisi.md), [ADR-0035](0035-api-sozlesmesi.md), [ADR-0036](0036-guvenlik-tabani.md)

## Bağlam

**Sürekli bütünleştirme (CI)**: kod depoya yüklendiği anda, başka bir
bilgisayarın projeyi sıfırdan indirip derlemesi ve testleri koşturması. Sonuç
yeşil ya da kırmızı.

Üç sorunu çözüyor:

```
1  Kendi makinende çalışan kod başkasında çalışmayabilir
   (yüklenmeyen dosya, yerelde kurulu bir bağımlılık)

2  Testleri koşturmak unutulur

3  Altı ay sonra bir yeri değiştirip başka bir yeri bozarsan
   CI bunu sen farketmeden söyler
```

Proje GitHub'da yayınlanacak, dolayısıyla GitHub Actions doğal seçim.

Hattın içeriği teknik bir tercih; iş tarafından gelen bir kısıt yok.

## Karar

### CI hattı

Her yükleme ve her değişiklik teklifinde (pull request) sırayla:

| Adım | Ne yapıyor |
|---|---|
| `go vet ./...` | Derleyicinin yakalamadığı yaygın hataları arar |
| `golangci-lint run` | Tehlikeli kod kalıplarını arar; [ADR-0036](0036-guvenlik-tabani.md) kuralları burada zorlanır |
| `go test ./...` | Beş seviyenin hepsi ([ADR-0029](0029-test-stratejisi.md)) |
| `govulncheck ./...` | Bilinen güvenlik açığı olan kütüphane varsa kırmızı |
| `go build ./...` | Derleniyor mu |

Biri başarısız olursa değişiklik birleştirilmiyor.

**Veritabanı testleri CI'da koşar.** Docker gerektiriyor ve her koşuyu 1-2
dakika uzatıyor. Atlanması tartışıldı; koşmasına karar verildi — SQL'in
gerçekten çalıştığını kanıtlayan tek şey o ve projeye başka katkıda bulunan
yok, dolayısıyla hız bir kısıt değil.

### `golangci-lint` yapılandırması

[ADR-0036](0036-guvenlik-tabani.md)'nın makine tarafından zorlanabilen kuralları:

```
gosec       InsecureSkipVerify, zayıf rastgele sayı üreteci,
            SQL birleştirme kalıpları
errcheck    yoksayılan hata dönüşleri
ineffassign kullanılmayan atamalar
staticcheck genel statik çözümleme
```

### Yerel koşu

```
scripts/kontrol.ps1
```

CI'ın koştuğu aynı beş komut, tek dosya. `Makefile` kullanılmıyor: Windows'ta
`make` kurulu değil, bir bağımlılık daha olur. PowerShell betiği makinede hazır
çalışıyor.

### Dağıtım

Dağıtım iki dosyayla yapılır:

```
Dockerfile          çok aşamalı (multi-stage)
                    derleme aşaması: golang:1.26-alpine
                    çalışma aşaması: alpine, yalnız binary
                    CGO_ENABLED=0, -ldflags="-s -w"
                    migration'lar binary'ye gömülü ([ADR-0017](0017-migration.md))

docker-compose.yml  postgres + backend
                    geliştirme, test ve dağıtım için aynı dosya
```

**Go sürümü `govulncheck` tarafından belirleniyor.** Go standart
kütüphanesindeki bir açık yalnız yeni bir Go sürümüyle kapanıyor; `govulncheck`
kırmızıya düştüğünde çözüm sürümü yükseltmek oluyor. Bu yüzden Go sürümü
sabitlenmiyor, açık taramasının gerektirdiği en düşük sürümde tutuluyor.
Tek kaynak `go.mod`; Dockerfile ve CI onu okuyor.


### Dal stratejisi

`main` dalı her zaman derlenir ve testleri geçer. İş dalda yapılır, değişiklik
teklifiyle birleştirilir. Tek geliştirici olsa da teklif açmanın sebebi CI'ın
koşması.

## Neden diğerleri değil

### CI kullanmamak

Tek geliştirici, tek makine — testleri elle koşturmak mümkün. Üç sorun yukarıda.
Ayrıca GitHub'da yeşil bir CI rozeti, projeyi inceleyen teknik birine testlerin
gerçekten koştuğunu gösteriyor.

### `Makefile`

Go dünyasında yaygın. Windows'ta `make` kurulu değil; `choco install make` ya da
WSL gerekiyor. Tek geliştiricinin makinesinde çalışmayan bir araç, hiç olmayan
araçtan kötü.

### `Taskfile` (go-task)

Çapraz platform ve YAML tabanlı. Ayrı bir ikili dosya kurulumu gerektiriyor.
Beş komutluk bir betik için bu fazla.

### Veritabanı testlerini CI'da atlamak

`-short` bayrağıyla hızlı testleri ayırmak. Her koşu 1-2 dakika kısalıyor.
Reddedilme gerekçesi: atlanan testler zamanla hiç koşmaz hale geliyor ve
repository katmanı test edilmemiş kalıyor.

### GitHub Actions yerine yerel bir koşucu

Jenkins ya da kendi makinesinde bir betik. Ayrı bir sunucu işletmek gerekiyor ve
"başka bir bilgisayarda derleniyor mu" sorusunu cevaplamıyor.

### `govulncheck` yerine `dependabot`

Dependabot bağımlılık güncellemesi için teklif açıyor. `govulncheck` farklı bir
iş yapıyor: kodun **gerçekten çağırdığı** fonksiyonlarda açık var mı diye
bakıyor, yalnız sürüm numarasına değil. İkisi birlikte kullanılabilir;
`govulncheck` derlemeyi durdurduğu için daha güçlü.

## Sonuçlar

**İyi yönü**

- Her yüklemede projenin sıfırdan derlendiği doğrulanıyor.
- Açıklı kütüphane birleştirmeyi engelliyor.
- Mimari kurallar ([ADR-0004](0004-modul-siniri.md)) ve API sözleşmesi
  ([ADR-0035](0035-api-sozlesmesi.md)) otomatik denetleniyor.
- Yerel betik CI ile aynı komutları koşturuyor; "bende çalışıyordu" durumu
  azalıyor.

**Bedeli**

- Her değişiklik teklifi 3-5 dakika bekliyor.
- `golangci-lint` yanlış pozitif üretebiliyor; bastırma yorumları zamanla
  birikebiliyor ve her biri gözden geçirilmek zorunda.
- GitHub Actions dakikası ücretsiz katmanda sınırlı; proje özel kalırsa bu sınır
  dikkate alınmalı.
- Windows'ta PowerShell betiği, Linux'ta koşmuyor. CI Linux'ta koştuğu için
  komutlar iki yerde tanımlı; biri değişirse diğeri güncellenmeli.

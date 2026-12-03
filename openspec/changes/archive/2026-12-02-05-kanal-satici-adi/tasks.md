# Tasks

Sıra bağlayıcı: domain olmadan depo, depo olmadan handler, handler olmadan
masaüstü yazılamaz.

## 1. Domain ve şema

- [x] 1.1 `partners/internal/domain/business_partner.go` — `channelSellerName`
      alanı, `NewBusinessPartner` ve `RehydrateBusinessPartner` imzalarına
      parametre, getter
- [x] 1.2 `business_partner.go` — `UpdateChannelSellerName` ya da mevcut
      güncelleme metoduna alanın eklenmesi; boş değer serbest
- [x] 1.3 Domain birim testleri — alanın taşınması, boş bırakılabilmesi,
      güncellenebilmesi
- [x] 1.4 `partners/migrations/002_*.sql` — `channel_seller_name` kolonu
      (NULL serbest) ve benzersiz indeks; uygulanmış dosyalara dokunulmaz
- [x] 1.5 Şema adımı entegrasyon testi — kolon ve indeks oluşuyor, iki NULL
      çakışmıyor, iki aynı ad çakışıyor

## 2. Depo katmanı

- [x] 2.1 `application/port.go` — `ExistsByChannelSellerName(ctx, ad,
      haricTutulanID)` port metodu
- [x] 2.2 `infrastructure/business_partner_repository.go` — yeni kolonu
      okuma/yazma; boş dize ↔ NULL dönüşümü
- [x] 2.3 `business_partner_repository.go` — benzersizlik sorgusu, hariç
      tutulan kimlikle
- [x] 2.4 Repository entegrasyon testleri (testcontainers) — yazma/okuma, boş
      dizenin NULL olarak saklanması, benzersizlik sorgusunun kendi kaydını
      saymaması

## 3. Use case'ler

- [x] 3.1 `command/create_business_partner_handler.go` — istek alanı,
      benzersizlik kontrolü, çakışmada Conflict
- [x] 3.2 `command/update_business_partner_handler.go` — istek alanı,
      benzersizlik kontrolü kendi kaydını hariç tutarak
- [x] 3.3 `application/response.go` — yanıt alanı ve dönüşüm
- [x] 3.4 Command birim testleri — ad girilmesi, boş bırakılması, çakışmanın
      reddedilmesi, güncellemede kendi adının çakışma sayılmaması
- [x] 3.5 Query birim testleri — alanın yanıtlarda dönmesi (sahip, detay,
      liste)
- [x] 3.6 `module.go` — seed çağrısının yeni imzaya uyarlanması

## 4. API sözleşmesi

- [x] 4.1 `openapi.yaml` — `BusinessPartnerResponse`,
      `CreateBusinessPartnerRequest`, `UpdateBusinessPartnerRequest`
      şemalarına alan
- [x] 4.2 `openapi.yaml` — oluşturma ve güncellemeye 409 durumu ve açıklaması
- [x] 4.3 Uyum testini koştur (`cmd/server/openapi_test.go`)

## 5. Masaüstü

- [x] 5.1 `apiclient` — gönderilen ve okunan gövdelere alanın eklenmesi
- [x] 5.2 Firma Bilgileri formu — Kişisel Firma Bilgileri bölümüne
      "Pazaryeri / Web Sitesi Satıcı İsmi" kutusu
- [x] 5.3 Müşteri Ekle formu — aynı bölüme aynı kutu
- [x] 5.4 Müşteri Detayı formu — aynı bölüme aynı kutu, mevcut değerle dolu
- [x] 5.5 Açıklama simgesi ve metni — adın niçin ayrı tutulduğu
- [x] 5.6 Çakışma hatasının kullanıcıya gösterilmesi (409 → anlaşılır mesaj)

## 6. Uçtan uca doğrulama

- [x] 6.1 Masaüstünü derle, uygulamayı aç, üç formda da kutuyu gör
- [x] 6.2 Firma kaydına bir ad gir, kaydet, yeniden açınca dolu gör
- [x] 6.3 Bir müşteriye aynı adı vermeyi dene; çakışma mesajını gör
- [x] 6.4 Müşteriye farklı bir ad ver, kaydet, detayda dolu gör
- [x] 6.5 Adı boşaltıp kaydet; boş kalabildiğini doğrula
- [x] 6.6 Veritabanında boş değerin NULL olarak durduğunu doğrula
- [x] 6.7 `go test -p 1 ./...` tamamını koştur; `gofmt` ve `go vet` temiz
- [x] 6.8 Aşama belgesini güncelle ya da yeni kayıt yaz

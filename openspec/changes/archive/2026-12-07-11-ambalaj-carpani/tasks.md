# Görevler

## 1 · Şema

- [x] 1.1 `002_add_pack_to_movements.up.sql`: `stock_movements` üstüne
      `pack_name`, `pack_quantity`, `pack_size` kolonları
- [x] 1.2 `ck_stock_movements_pack` kısıtı: üçü birden dolu ya da üçü boş
- [x] 1.3 Öneri sorgusu için kısmi indeks (`pack_name IS NOT NULL`)
- [x] 1.4 `002_add_pack_to_movements.down.sql`

## 2 · Domain

- [x] 2.1 `StockMovement`'a `PackName`, `PackQuantity`, `PackSize`
- [x] 2.2 `StockMovement.Validate`: hepsi ya da hiçbiri; dolu ise
      `Quantity == PackQuantity.MulBy(PackSize)`
- [x] 2.3 `StockMovement.Validate`: ambalaj yalnız `MovementGoodsReceipt`'te
- [x] 2.4 `DocumentLine`'a aynı üç alan; `Movements()` onları taşısın
- [x] 2.5 `NewStockDocument`: ambalajlı satır yalnız mal girişi fişinde
- [x] 2.6 Domain testleri

## 3 · Application

- [x] 3.1 `CreateStockDocumentRequest` satırına üç alan + ambalaj fiyatı
- [x] 3.2 Handler: miktarı çarpımdan hesaplasın, ambalaj fiyatını bölsün
- [x] 3.3 `ItemWithBalance`'a `LastPackName`, `LastPackSize`
- [x] 3.4 Handler testleri (fake depo)

## 4 · Infrastructure

- [x] 4.1 Hareket yazımı üç kolonu da yazsın
- [x] 4.2 Hareket okuması üç kolonu da okusun (fiş detayı, kalem geçmişi)
- [x] 4.3 Kalem listesi sorgusuna son ambalaj için `LEFT JOIN LATERAL`
- [x] 4.4 Depo testleri: iki farklı ambalaj, ters fiş önerisi boş

## 5 · Sözleşme

- [x] 5.1 `openapi.yaml`: fiş satırı şemasına üç alan + ambalaj fiyatı
- [x] 5.2 `openapi.yaml`: kalem yanıtına son ambalaj alanları
- [x] 5.3 `openapi_test.go` geçsin

## 6 · Masaüstü

- [x] 6.1 Mal girişi satırına `Ambalaj`, `Adet`, `İçindeki` kolonları
- [x] 6.2 Miktar ambalaj doluyken hesaplanıyor ve salt okunur
- [x] 6.3 Fiyat girişi: birim başına / ambalaj başına seçimi
- [x] 6.4 Kalem satıra eklenince son ambalaj öneri olarak dolsun
- [x] 6.5 Tür değişince ambalaj kolonları kaybolsun

## 7 · Doğrulama

- [x] 7.1 Uçtan uca test: `1 Top × 100` → `100 Adet`, reçete `0,25` ile üretim
- [x] 7.2 Uçtan uca test: aynı kalem `Top × 100` ve `Top × 250`
- [x] 7.3 `gofmt` · `go vet` · tam test takımı
- [x] 7.4 Masaüstü derleme ve elle kontrol listesi

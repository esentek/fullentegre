-- Sistem kodu üründe, barkod ve satıcı kodu firma genelinde tekil
-- (ADR-0051).
--
-- ÜÇ PAZARYERİ DE AYNI MODELİ İSTİYOR: bir ürünün bütün varyantları
-- ortak bir model kodu taşıyor (Trendyol `productMainId`, Hepsiburada
-- `VaryantGroupID`, n11 `productMainId`), her varyantın ayrı bir tekil
-- stok kodu (`stockCode` / `merchantSku`) ve ayrı bir barkodu var.
--
-- Bizim "Sistem Kodu" alanımız varyant başına duruyordu; aynı ürünün
-- iki varyantı iki ayrı iç kod taşıyordu ve kullanıcı ürününü tek
-- koddan arayamıyordu. Alan ürüne taşınıyor.

-- 1 · SİSTEM KODU ÜRÜNE TAŞINIYOR.
--
-- Taşınacak veri yok: göç yazıldığında tabloda sıfır ürün vardı.
ALTER TABLE catalog.products
    ADD COLUMN IF NOT EXISTS system_code varchar NOT NULL DEFAULT '';

DROP INDEX IF EXISTS catalog.ux_product_variants_system_code;
ALTER TABLE catalog.product_variants
    DROP COLUMN IF EXISTS system_code;

DROP INDEX IF EXISTS catalog.ux_products_system_code;
CREATE UNIQUE INDEX ux_products_system_code
    ON catalog.products (seller_id, system_code)
    WHERE system_code <> '';

-- 2 · BARKOD FİRMA GENELİNDE TEKİL.
--
-- Önce yalnız ürün içinde tekildi: aynı barkod iki ayrı üründe
-- durabiliyordu. Pazaryeri bize siparişi barkodla söylüyor; iki kayıt
-- aynı barkodu taşıyınca hangi malın çıkacağı belirsiz kalıyor.
DROP INDEX IF EXISTS catalog.ux_product_variants_barcode;
CREATE UNIQUE INDEX ux_product_variants_barcode
    ON catalog.product_variants (seller_id, barcode)
    WHERE barcode <> '';

-- 3 · SATICI KODU DA FİRMA GENELİNDE TEKİL.
--
-- Pazaryerleri stok ve fiyat güncellemesini bu koda göre yapıyor
-- (n11 ve Trendyol belgelerinde açıkça "uniq" deniyor). İki varyant
-- aynı kodu taşırsa güncelleme yanlış kayda gider.
DROP INDEX IF EXISTS catalog.ux_product_variants_merchant_sku;
CREATE UNIQUE INDEX ux_product_variants_merchant_sku
    ON catalog.product_variants (seller_id, merchant_sku)
    WHERE merchant_sku <> '';

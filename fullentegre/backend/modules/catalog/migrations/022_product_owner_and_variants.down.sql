-- 022'nin geri alınması.
--
-- VERİ GERİ TAŞINIYOR: her ürünün İLK varyantının barkodu, fiyatı ve KDV
-- oranı ürün kaydına yazılıyor. Birden fazla varyantı olan üründe geri
-- kalan varyantlar kaybolur — bu geri alışın kaçınılmaz bedeli ve bu
-- yüzden geri alış yalnız geliştirme sırasında kullanılıyor.

ALTER TABLE catalog.products
    ADD COLUMN barcode    VARCHAR NOT NULL DEFAULT '',
    ADD COLUMN sale_price NUMERIC(18,4),
    ADD COLUMN vat_rate   NUMERIC(5,2);

UPDATE catalog.products p
   SET barcode    = COALESCE(v.barcode, ''),
       sale_price = v.sale_price,
       vat_rate   = v.vat_rate
  FROM (
        SELECT DISTINCT ON (product_id)
               product_id, barcode, sale_price, vat_rate
          FROM catalog.product_variants
         ORDER BY product_id, position
       ) v
 WHERE v.product_id = p.id;

ALTER TABLE catalog.products
    ADD CONSTRAINT ck_products_price
    CHECK (sale_price IS NULL OR sale_price >= 0);

DROP TABLE IF EXISTS catalog.product_variants;

DROP INDEX IF EXISTS catalog.ux_products_group_code;

ALTER TABLE catalog.products
    DROP CONSTRAINT IF EXISTS ck_products_group_code;

ALTER TABLE catalog.products
    DROP COLUMN group_code,
    DROP COLUMN owner_partner_id;

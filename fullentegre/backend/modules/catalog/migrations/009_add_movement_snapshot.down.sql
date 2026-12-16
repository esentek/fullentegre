ALTER TABLE catalog.stock_movements
    DROP CONSTRAINT IF EXISTS ck_stock_movements_duzeltme_tek_rol;

DROP INDEX IF EXISTS catalog.uq_stock_movements_corrects;

ALTER TABLE catalog.stock_movements
    DROP COLUMN IF EXISTS corrects_movement_id;

ALTER TABLE catalog.stock_movements
    DROP CONSTRAINT IF EXISTS ck_stock_movements_vat_rate;

ALTER TABLE catalog.stock_movements
    DROP COLUMN IF EXISTS vat_rate,
    DROP COLUMN IF EXISTS description,
    DROP COLUMN IF EXISTS purchase_url,
    DROP COLUMN IF EXISTS supplier_barcode,
    DROP COLUMN IF EXISTS supplier_brand;

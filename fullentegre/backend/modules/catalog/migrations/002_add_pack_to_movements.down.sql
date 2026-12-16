DROP INDEX IF EXISTS catalog.ix_stock_movements_son_ambalaj;

ALTER TABLE catalog.stock_movements
    DROP CONSTRAINT IF EXISTS ck_stock_movements_pack;

ALTER TABLE catalog.stock_movements
    DROP COLUMN IF EXISTS pack_size,
    DROP COLUMN IF EXISTS pack_quantity,
    DROP COLUMN IF EXISTS pack_name;

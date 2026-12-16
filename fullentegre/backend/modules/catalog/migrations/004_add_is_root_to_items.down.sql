DROP INDEX IF EXISTS catalog.ix_items_ana_kalem;

ALTER TABLE catalog.items
    DROP COLUMN IF EXISTS is_root;

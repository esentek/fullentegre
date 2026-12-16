ALTER TABLE catalog.items
    ADD COLUMN is_root BOOLEAN NOT NULL DEFAULT FALSE;

DROP INDEX IF EXISTS catalog.ix_items_group;
ALTER TABLE catalog.items DROP COLUMN IF EXISTS group_id;
DROP TABLE IF EXISTS catalog.item_groups;

ALTER TABLE catalog.production_components
    DROP COLUMN IF EXISTS from_group_id;

DROP INDEX IF EXISTS catalog.uq_component_lines_group;
DROP INDEX IF EXISTS catalog.uq_component_lines_item;

-- Kategori satırları geri dönüşte taşınamıyor: karşılığı olan tek bir kalem
-- yok. Satır siliniyor, reçete kalemle yazılmış satırlarıyla kalıyor.
DELETE FROM catalog.component_lines WHERE component_group_id IS NOT NULL;

ALTER TABLE catalog.component_lines
    DROP CONSTRAINT IF EXISTS ck_component_lines_hedef;
ALTER TABLE catalog.component_lines
    DROP COLUMN IF EXISTS component_group_id;
ALTER TABLE catalog.component_lines
    ALTER COLUMN component_item_id SET NOT NULL;

CREATE UNIQUE INDEX uq_component_lines_pair
    ON catalog.component_lines (item_id, component_item_id);

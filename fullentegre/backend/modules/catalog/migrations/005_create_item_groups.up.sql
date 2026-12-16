-- ANA KALEM artık bir KALEM DEĞİL, bir KATEGORİ.
--
-- Önceki iki deneme yanlıştı:
--   1. Ana kalem de catalog.items'a yazılıyordu -> Kalemler listesinde
--      "A4 Kağıdı" ile "Navigator 1 Top 100 A4" yan yana çıkıyordu.
--   2. items.is_root işaretiyle ayrılıyordu -> yine kalemdi, yine listede.
--
-- Doğrusu: ana kalem asıl kalemin ÜST KATEGORİSİ. Kendi stok kodu,
-- bakiyesi, hareketi yok; sayılabilen bir şey değil. Kalemler listesinde
-- yalnız ASIL kalemler görünüyor, ana kalem adı onların bir sütunu.
CREATE TABLE catalog.item_groups (
    id         UUID PRIMARY KEY,
    seller_id  UUID        NOT NULL,  -- ADR-0036
    name       VARCHAR     NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Ad satıcı içinde TEKİL: kategori seçilirken "hangi A4 Kağıdı" diye bir
-- soru doğmamalı. Büyük küçük harf farkı yeni kategori açmıyor.
CREATE UNIQUE INDEX uq_item_groups_name
    ON catalog.item_groups (seller_id, lower(name));

ALTER TABLE catalog.items
    ADD COLUMN group_id UUID REFERENCES catalog.item_groups (id);

CREATE INDEX ix_items_group ON catalog.items (seller_id, group_id);

-- Taşıma: is_root işaretli kalemler kategoriye dönüşüyor.
INSERT INTO catalog.item_groups (id, seller_id, name)
SELECT gen_random_uuid(), seller_id, name
  FROM catalog.items
 WHERE is_root
ON CONFLICT DO NOTHING;

-- O kalemlerin içerik satırlarındaki asıl kalemler kategoriye bağlanıyor.
UPDATE catalog.items c
   SET group_id = g.id
  FROM catalog.component_lines cl
  JOIN catalog.items p         ON p.id = cl.item_id AND p.is_root
  JOIN catalog.item_groups g   ON g.seller_id = p.seller_id
                              AND lower(g.name) = lower(p.name)
 WHERE cl.component_item_id = c.id
   AND c.seller_id = p.seller_id;

-- Kategoriye dönüşen kalemler ve onların içerik satırları düşüyor.
DELETE FROM catalog.component_lines
 WHERE item_id IN (SELECT id FROM catalog.items WHERE is_root);
DELETE FROM catalog.item_attributes
 WHERE item_id IN (SELECT id FROM catalog.items WHERE is_root);
DELETE FROM catalog.stock_movements
 WHERE item_id IN (SELECT id FROM catalog.items WHERE is_root);
DELETE FROM catalog.items WHERE is_root;

DROP INDEX IF EXISTS catalog.ix_items_ana_kalem;
ALTER TABLE catalog.items DROP COLUMN is_root;

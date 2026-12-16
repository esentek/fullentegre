-- Dördüncü tür geri alınıyor.
--
-- SIRA ÖNEMLİ: kısıt üç değere döndürülmeden önce resale_good taşıyan
-- satırlar çevrilmek zorunda, yoksa ALTER TABLE kısıtı kuramıyor ve
-- geri alma tamamen başarısız oluyor.
--
-- Çevrim hedefi production_component: dördüncü tür eklenmeden önce
-- satılan nihai mal orada duruyordu (ADR-0041'in düşen maddesi).

UPDATE catalog.items
   SET item_type = 'production_component', updated_at = now()
 WHERE item_type = 'resale_good';

ALTER TABLE catalog.items DROP CONSTRAINT ck_items_type;

ALTER TABLE catalog.items ADD CONSTRAINT ck_items_type CHECK (
    item_type IN ('production_component', 'fulfillment_consumable',
                  'operating_supply')
);

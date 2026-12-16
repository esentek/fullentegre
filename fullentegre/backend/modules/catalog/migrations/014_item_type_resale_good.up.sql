-- Kalem türüne DÖRDÜNCÜ değer: al-sat bileşeni (resale_good).
--
-- Hazır alınıp doğrudan satılan mal. Üç değer varken bu mal "üretim
-- bileşeni" olarak kaydediliyordu ve maliyetin nereye bindiği sorusu
-- cevapsız kalıyordu: bobinin maliyeti ürünün üstüne biner, bebek bezinin
-- maliyeti doğrudan satılan malın maliyetidir (ADR-0042).
--
-- VAR OLAN SATIRLARA DOKUNULMUYOR. Hangi kalemin al-sat olduğunu yalnız
-- kullanıcı biliyor; "reçetesi olmayan kalem al-sat olsun" tahmini yanlış,
-- çünkü dışarıdan alınan bobinin de reçetesi yok ama ürünün içine giriyor.

ALTER TABLE catalog.items DROP CONSTRAINT ck_items_type;

ALTER TABLE catalog.items ADD CONSTRAINT ck_items_type CHECK (
    item_type IN ('production_component', 'resale_good',
                  'fulfillment_consumable', 'operating_supply')
);

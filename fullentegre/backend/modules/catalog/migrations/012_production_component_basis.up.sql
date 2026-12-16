-- Üretim kaydının DONDURULMUŞ ölçüsü.
--
-- Reçete satırı miktarın hangi ölçüde yazıldığını taşıyor; kayıt da onu
-- taşımak zorunda. Taşımazsa detay ekranı bugünkü reçeteye bakmak zorunda
-- kalıyor ve reçete sonradan değişince kayıt o gün hangi ölçüyle
-- hesaplandığını söyleyemez hâle geliyor (ADR-0041 §8).
ALTER TABLE catalog.production_components
    ADD COLUMN basis_kind VARCHAR NOT NULL DEFAULT 'item_unit',
    ADD COLUMN basis_key  VARCHAR NOT NULL DEFAULT '';

-- Var olan kayıtlar BUGÜNKÜ davranışı alıyor: kategoriden doğan satır ana
-- kalem toplamıyla hesaplanmıştı.
UPDATE catalog.production_components
   SET basis_kind = 'group_total'
 WHERE from_group_id IS NOT NULL;

ALTER TABLE catalog.production_components
    ADD CONSTRAINT ck_production_components_basis_kind
        CHECK (basis_kind IN ('item_unit', 'group_total', 'attribute')),
    ADD CONSTRAINT ck_production_components_basis_key
        CHECK ((basis_kind = 'attribute') = (btrim(basis_key) <> ''));

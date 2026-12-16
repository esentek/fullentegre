-- Reçete satırının DÜŞÜLECEK ÖLÇÜSÜ.
--
-- Bugüne kadar miktarın hangi ölçüde yazıldığı seçilmiyordu: kalem satırı
-- kalemin kendi birimini, kategori satırı ana kalem birimini kullanıyordu
-- ve kullanıcı 0,25 yazarken bunun yaprak mı top mu olduğunu göremiyordu.
--
-- basis_kind seçimin türü, basis_key ise yalnız 'attribute' türünde dolu:
-- o kalemin SAYISAL özelliğinin adı ("A4 Kağıdı Adedi" gibi). Ad kodda
-- yazmıyor, kalemin kendi verisinden geliyor.
ALTER TABLE catalog.component_lines
    ADD COLUMN basis_kind VARCHAR NOT NULL DEFAULT 'item_unit',
    ADD COLUMN basis_key  VARCHAR NOT NULL DEFAULT '';

-- Var olan satırlar BUGÜNKÜ davranışı alıyor: kategori satırı ana kalem
-- biriminde, kalem satırı kalemin kendi biriminde yazılmıştı.
UPDATE catalog.component_lines
   SET basis_kind = 'group_total'
 WHERE component_group_id IS NOT NULL;

ALTER TABLE catalog.component_lines
    ADD CONSTRAINT ck_component_lines_basis_kind
        CHECK (basis_kind IN ('item_unit', 'group_total', 'attribute')),
    -- Özellik ölçüsünde ad ZORUNLU, ötekilerde YASAK: adsız bir özellik
    -- ölçüsü hangi sayıya böleceğini bilemez, addaki ötekiler de
    -- okunmayan bir değer taşır ve iki kaynak ayrışır.
    ADD CONSTRAINT ck_component_lines_basis_key
        CHECK ((basis_kind = 'attribute') = (btrim(basis_key) <> ''));

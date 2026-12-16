-- Reçete satırı ANA KALEMİ de gösterebiliyor.
--
-- Neden: "bir poşet için 0,25 A4 gidiyor" derken kullanıcının derdi hangi
-- MARKA A4 olduğu değil. A4 Kağıt kategorisinde üç marka varsa üçü için üç
-- ayrı reçete satırı yazmak hem yanlış (üçü birden gitmiyor) hem de marka
-- değiştiğinde reçeteyi elle düzeltmek demek.
--
-- Kategori satırında tüketim FIFO: kategorinin altındaki kalemlerden ilk
-- alınan önce tükeniyor, bitince sıradakine geçiliyor.

ALTER TABLE catalog.component_lines
    ALTER COLUMN component_item_id DROP NOT NULL;

ALTER TABLE catalog.component_lines
    ADD COLUMN component_group_id UUID
        REFERENCES catalog.item_groups (id);

-- Satır ya bir KALEMİ ya bir KATEGORİYİ gösteriyor; ikisini birden ya da
-- hiçbirini gösteren satır anlamsız.
ALTER TABLE catalog.component_lines
    ADD CONSTRAINT ck_component_lines_hedef
    CHECK (num_nonnulls(component_item_id, component_group_id) = 1);

-- Eski tekil indeks NULL'lı kolonla çalışmıyor: iki ayrı kısmi indeks.
DROP INDEX IF EXISTS catalog.uq_component_lines_pair;

CREATE UNIQUE INDEX uq_component_lines_item
    ON catalog.component_lines (item_id, component_item_id)
 WHERE component_item_id IS NOT NULL;

CREATE UNIQUE INDEX uq_component_lines_group
    ON catalog.component_lines (item_id, component_group_id)
 WHERE component_group_id IS NOT NULL;

-- Üretim kaydı, tüketimin hangi KATEGORİ satırından doğduğunu saklıyor.
--
-- Kategori satırı FIFO ile birkaç kaleme bölünebiliyor: "A4 Kağıt'tan 25"
-- satırı Lutex 15 + Navigator 10 diye iki satır doğuruyor. Bu alan olmadan
-- o iki satırın aynı reçete satırından geldiği okunamazdı.
ALTER TABLE catalog.production_components
    ADD COLUMN from_group_id UUID
        REFERENCES catalog.item_groups (id);

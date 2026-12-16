-- Geri alma: üç tablo düşüyor.
--
-- ESKİ `category` ŞEMASI GERİ KURULMUYOR. Geri alma şema adımının kendi
-- işini geri alıyor; taşınan verinin eski yerine dönmesi ayrı bir iş ve
-- o şemayı okuyan modül artık yok.
DROP TABLE IF EXISTS catalog.category_changes;
DROP TABLE IF EXISTS catalog.category_mappings;
DROP TABLE IF EXISTS catalog.marketplace_categories;

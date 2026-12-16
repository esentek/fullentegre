-- Düşürme sırası bağımlılığın tersi: önce başkasına işaret edenler.
--
-- stock_movements iki yöne de bakıyor (fiş ve üretim kaydı), o yüzden en
-- başta düşüyor. units ve brands en sonda, çünkü items onlara işaret ediyor.
DROP TABLE IF EXISTS catalog.stock_movements;
DROP TABLE IF EXISTS catalog.production_components;
DROP TABLE IF EXISTS catalog.production_records;
DROP TABLE IF EXISTS catalog.stock_documents;
DROP TABLE IF EXISTS catalog.component_lines;
DROP TABLE IF EXISTS catalog.item_attributes;
DROP TABLE IF EXISTS catalog.items;
DROP TABLE IF EXISTS catalog.brands;
DROP TABLE IF EXISTS catalog.units;
DROP SCHEMA IF EXISTS catalog;

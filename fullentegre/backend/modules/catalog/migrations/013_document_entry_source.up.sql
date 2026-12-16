-- Fişin NEREDEN girildiği.
--
-- İki ekran aynı fişi yazıyor: asıl kalem sayfasındaki tek kalemlik stok
-- girişi ve toplu sevkiyat ekranı. Defterde ikisi aynı görünüyor ve
-- "sevkiyatlarım" listesi tek kalemlik girişlerle doluyor.
--
-- Satır sayısından ÇIKARILAMIYOR: toplu ekrandan tek kalem de
-- girilebiliyor. Kaynağı bilen tek yer isteği atan ekran.
ALTER TABLE catalog.stock_documents
    ADD COLUMN entry_source VARCHAR NOT NULL DEFAULT 'single';

ALTER TABLE catalog.stock_documents
    ADD CONSTRAINT ck_stock_documents_entry_source
        CHECK (entry_source IN ('single', 'bulk'));

-- ROL:     DRIVEN ADAPTER
--          İlan satırındaki ürün atfının geri alınması (ADR-0055 §2).
-- KALIP:   -

-- GERİ ALMA KOLONU VE İNDEKSİ DÜŞÜRÜYOR. Kolonla birlikte yabancı
-- anahtar da düşüyor; ayrıca silmeye gerek yok.
--
-- VERİ KAYBI YOK: ürün kimliği varyant kaydından yeniden üretilebiliyor
-- ve ileri yön tam olarak onu yapıyor.

DROP INDEX IF EXISTS listing.ix_channel_publications_product;

ALTER TABLE IF EXISTS listing.channel_publications
    DROP COLUMN IF EXISTS product_id;

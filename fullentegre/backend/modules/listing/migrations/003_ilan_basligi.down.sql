-- ROL:     DRIVEN ADAPTER
--          İlan başlığı kolonunun geri alınması.
-- KALIP:   -

-- KOLONU DÜŞÜRÜYOR.
--
-- VERİ KAYBI VAR AMA GERİ ALINABİLİR: başlık pazaryerinden okunan veri
-- ve mutabakat döngüsü bir sonraki turda onu yeniden yazıyor. Bizde
-- üretilen hiçbir şey kaybolmuyor.

ALTER TABLE IF EXISTS listing.channel_publications
    DROP COLUMN IF EXISTS listing_title;

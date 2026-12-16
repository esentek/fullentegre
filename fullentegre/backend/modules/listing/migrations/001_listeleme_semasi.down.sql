-- ROL:     DRIVEN ADAPTER
--          Listeleme şemasının geri alınması (ADR-0055).
-- KALIP:   -

-- GERİ ALMA TABLOLARI SİLMİYOR, KATALOG'A GERİ TAŞIYOR.
--
-- İleri yön tabloları taşıdı; geri yön de taşımalı. Silseydi geri alma
-- kullanıcının kurulum verisini yok ederdi — oysa geri alma, değişikliği
-- iptal etmek demek, veriyi atmak değil.

DO $$
DECLARE
    tablo text;
    tasinacaklar text[] := ARRAY[
        'product_channel_targets',
        'channel_publications',
        'channel_attribute_values',
        'channel_category_attributes',
        'channel_attribute_options',
        'channel_warehouse_addresses',
        'transfer_templates',
        'product_dispatches'
    ];
BEGIN
    FOREACH tablo IN ARRAY tasinacaklar LOOP
        IF to_regclass('listing.' || tablo) IS NOT NULL THEN
            EXECUTE format('ALTER TABLE listing.%I SET SCHEMA catalog',
                           tablo);
        END IF;
    END LOOP;
END
$$;

-- ŞEMA BOŞSA KALKIYOR. `CASCADE` yok: içinde beklenmedik bir şey kalmışsa
-- onu sessizce silmektense geri almanın düşmesi daha iyi.
DROP SCHEMA IF EXISTS listing;

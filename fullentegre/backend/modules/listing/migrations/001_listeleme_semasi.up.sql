-- ROL:     DRIVEN ADAPTER
--          Listeleme context'inin şeması (ADR-0055).
-- KALIP:   -

-- TABLOLAR YENİDEN OLUŞTURULMUYOR, TAŞINIYOR.
--
-- Change 19 ve 20 bu tabloları `catalog` şemasında açtı; ADR-0041 ise ilanı
-- `Listeleme`'ye veriyor. Göç kaydı ekleme-only bir defterdir: eski adımlar
-- yerinde duruyor, bu adım tabloyu yeni sahibine taşıyor.
--
-- NEDEN DROP + CREATE DEĞİL: kurulumda girilmiş hedefler, aktarım şablonları
-- ve doldurulmuş öznitelik değerleri duruyor. Onları silip kullanıcıya
-- yeniden girdirmek, taşımanın bedelini kullanıcıya ödetmek olurdu.
--
-- `SET SCHEMA` indeksleri, kısıtları ve varsayılanları birlikte taşıyor;
-- yabancı anahtarlar da korunuyor — ürün tarafına bakan kısıtlar
-- `catalog.product_variants`'ı göstermeye devam ediyor ve bu doğru:
-- Listeleme ürünü Katalog'dan okuyor.

CREATE SCHEMA IF NOT EXISTS listing;

DO $$
DECLARE
    tablo text;
    -- TAŞINACAKLAR: ürünün kanalda var olmasına ve yaşamasına ait olan her
    -- şey. Ürünün kendisi, kalem defteri, stok, üretim ve kategori ağacı
    -- Katalog'da kalıyor (ADR-0055 §1).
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
        -- ADIM TEKRAR KOŞABİLİR: tablo zaten taşınmışsa atlanıyor.
        -- Göç defteri bir kez koşuyor ama testler aynı adımı iki kez
        -- çalıştırıyor ve ikincisinde düşmemeli.
        IF to_regclass('catalog.' || tablo) IS NOT NULL THEN
            EXECUTE format('ALTER TABLE catalog.%I SET SCHEMA listing',
                           tablo);
        END IF;
    END LOOP;
END
$$;

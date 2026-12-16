-- ROL:     DRIVEN ADAPTER
--          İlan satırı ürün kimliğini KENDİ taşıyor (ADR-0055 §2).
-- KALIP:   -

-- NEDEN BU KOLON: `listing.channel_publications` yalnız `variant_id`
-- taşıyordu. "Bu ürünün ilanları" sorusunu cevaplamak için varyant→ürün
-- eşlemesi gerekiyor ve o eşleme Katalog'da. Depo bu yüzden üç sorguda
-- `catalog.product_variants`'a JOIN atıyordu.
--
-- İki context aynı veritabanında ama birbirinin tablosunu OKUMUYOR
-- (ADR-0055 §2). Başka context'in aggregate'ine KİMLİKLE atıf vermek
-- doğru, TABLOSUNA JOIN atmak değil. Satır kendi atfını taşıyınca
-- çalışma anındaki sorgular Katalog'a hiç bakmıyor.
--
-- `listing.product_channel_targets` ve `listing.channel_attribute_values`
-- aynı atfı zaten taşıyor; bu adım ilan satırını onlarla aynı hâle
-- getiriyor.

DO $$
DECLARE
    yetim integer := 0;
BEGIN
    -- ADIM TEKRAR KOŞABİLİR: tablo yoksa atlanıyor. Göç defteri bir kez
    -- koşuyor ama testler aynı adımı iki kez çalıştırıyor ve ikincisinde
    -- düşmemeli.
    IF to_regclass('listing.channel_publications') IS NULL THEN
        RETURN;
    END IF;

    ALTER TABLE listing.channel_publications
        ADD COLUMN IF NOT EXISTS product_id uuid;

    -- TEK SEFERLİK DOLDURMA, KATALOG'DAN OKUYARAK.
    --
    -- BU OKUMA MEŞRU: göç şemanın kendisini değiştiriyor, çalışma
    -- anındaki sorgu değil. Var olan satırların ürün kimliği başka hiçbir
    -- yerde durmuyor; tek kaynağı varyant kaydı. Bu adımdan sonra
    -- Listeleme bu tabloya bir daha bakmıyor.
    IF to_regclass('catalog.product_variants') IS NOT NULL THEN
        UPDATE listing.channel_publications cp
           SET product_id = pv.product_id
          FROM catalog.product_variants pv
         WHERE pv.id = cp.variant_id
           AND cp.product_id IS NULL;
    END IF;

    -- DOLDURULAMAYAN SATIR SİLİNİYOR, GÖÇ DÜŞMÜYOR.
    --
    -- Böyle bir satır yetim: varyantı silinmiş ya da hiç olmamış. Yetim
    -- ilan zaten hiçbir işe girmiyor — gönderim, mutabakat ve ekran
    -- hepsi varyant üzerinden yürüyor. Göçü düşürmek, kullanılmayan bir
    -- satır yüzünden bütün kurulumu durdurmak olurdu.
    DELETE FROM listing.channel_publications
     WHERE product_id IS NULL;
    GET DIAGNOSTICS yetim = ROW_COUNT;
    IF yetim > 0 THEN
        RAISE NOTICE 'listing.channel_publications: ürünü bulunamayan '
                     '% yetim ilan satırı silindi', yetim;
    END IF;

    -- ARTIK ZORUNLU: ürün kimliği olmayan ilan satırı hiçbir sorguya
    -- girmiyor ve sessizce kaybolmuş sayılıyor. Kısıt, çağıranın alanı
    -- doldurmayı unutmasını yazma anında kesiyor.
    ALTER TABLE listing.channel_publications
        ALTER COLUMN product_id SET NOT NULL;

    -- YABANCI ANAHTAR KATALOG'A BAKIYOR ve bu doğru: atıf kimlikle
    -- veriliyor, satır Katalog'un tablosundan veri OKUMUYOR. Aynı kalıp
    -- `variant_id` kolonunda ve `listing.product_channel_targets`
    -- tablosunda zaten var.
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
         WHERE conrelid = 'listing.channel_publications'::regclass
           AND conname = 'fk_channel_publications_product'
    ) THEN
        ALTER TABLE listing.channel_publications
            ADD CONSTRAINT fk_channel_publications_product
            FOREIGN KEY (product_id)
            REFERENCES catalog.products(id) ON DELETE CASCADE;
    END IF;

    -- "BU ÜRÜNÜN İLANLARI" SORGUSU BU İNDEKSTEN GEÇİYOR. Satıcı kimliği
    -- başta: kayıt sahipliği gereği hiçbir sorgu yalnız ürünle çalışmıyor
    -- (ADR-0036).
    CREATE INDEX IF NOT EXISTS ix_channel_publications_product
        ON listing.channel_publications (seller_id, product_id);
END
$$;

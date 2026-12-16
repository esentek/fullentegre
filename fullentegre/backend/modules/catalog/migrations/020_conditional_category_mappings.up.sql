-- ROL:     DRIVEN ADAPTER
--          Katalog şemasının kategori eşleşmesi tablosunu koşullu eşleşmeyi
--          tutacak hâle getirir ve uç kategori uyarısı tablosunu kurar
--          (ADR-0046).
-- KALIP:   -

-- ESKİ SATIRLAR SİLİNİYOR. Tekillik anahtarı değiştiği için 019 ile yazılmış
-- satırların yeni anahtara göre karşılığı yok: hepsi koşulsuz satır olarak
-- durmak zorunda kalırdı ve koşullu kuralları olan kategorilerde varsayılan
-- ile kesin cevap ayırt edilemezdi. Eşleşme kurulum verisi; dosyadan yeniden
-- yükleniyor (ADR-0044 §7).
DELETE FROM catalog.category_mappings;

-- ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
-- 1 · KOŞULLU EŞLEŞME KOLONLARI
-- ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

-- Öznitelik ve değer KAYNAK PAZARYERİNİN KENDİ KİMLİKLERİ. Araya bir eşleme
-- daha konmuyor: ürün formu zaten bu kimliklerle çalışıyor.
--
-- SIFIR "koşulsuz" demek. NULL seçilmeseydi de olurdu ama NULL tekillik
-- indeksinde karşılaştırılmıyor ve aynı koşulsuz satır iki kez yazılabilirdi.
-- Sıfır kaynağın kullanmadığı bir kimlik; yüklemede bu değer reddediliyor.
ALTER TABLE catalog.category_mappings
    ADD COLUMN attribute_id         BIGINT  NOT NULL DEFAULT 0,
    ADD COLUMN attribute_name       VARCHAR NOT NULL DEFAULT '',
    ADD COLUMN attribute_value_id   BIGINT  NOT NULL DEFAULT 0,
    ADD COLUMN attribute_value_name VARCHAR NOT NULL DEFAULT '',
    ADD COLUMN status               VARCHAR NOT NULL DEFAULT 'resolved';

-- ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
-- 2 · HEDEF ARTIK BOŞ OLABİLİR
-- ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

-- Hedefi boş satır "cevap bilinmiyor" demek DEĞİL, "cevabın olmadığı
-- biliniyor" demek. Kaynağın sunduğu bir değerin hedef pazaryerinde karşılığı
-- olmayabiliyor; o değer yine bir satır olarak duruyor ki ekran "karşılığı
-- yok, seçin" diyebilsin.
ALTER TABLE catalog.category_mappings
    DROP CONSTRAINT ck_category_mappings_target_external,
    DROP CONSTRAINT ck_category_mappings_target_name,
    DROP CONSTRAINT ck_category_mappings_target_path;

-- Hedefin boş olmasına yalnız karşılığı olmayan ve elle seçilecek satırlarda
-- izin var. Kesin ve varsayılan satırın hedefi dolu olmak zorunda.
ALTER TABLE catalog.category_mappings
    ADD CONSTRAINT ck_category_mappings_status
        CHECK (status IN ('resolved', 'unavailable', 'manual')),
    ADD CONSTRAINT ck_category_mappings_target_presence
        CHECK (
            (status = 'resolved'
             AND length(btrim(target_external_id)) > 0
             AND length(btrim(target_name))        > 0
             AND length(btrim(target_path))        > 0)
            OR status IN ('unavailable', 'manual')
        ),
    -- Öznitelik ve değer BİRLİKTE dolu ya da BİRLİKTE boş. Yarısı dolu bir
    -- satır hangi değere ait olduğunu söyleyemez.
    ADD CONSTRAINT ck_category_mappings_attribute_pair
        CHECK (
            (attribute_id = 0 AND attribute_value_id = 0)
            OR (attribute_id <> 0 AND attribute_value_id <> 0)
        ),
    -- Koşullu satır özniteliğin adını taşımak zorunda; ekran o adı yazıyor.
    ADD CONSTRAINT ck_category_mappings_attribute_name
        CHECK (
            attribute_id = 0
            OR length(btrim(attribute_name)) > 0
        );

-- ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
-- 3 · TEKİLLİK ANAHTARI ÖZNİTELİĞİ DE KAPSIYOR
-- ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

-- Aynı kaynak kategorinin aynı pazaryerinde artık birden fazla satırı olabilir;
-- ayıran şey öznitelik değeri. Koşulsuz satır sıfır çiftiyle duruyor ve tek.
DROP INDEX IF EXISTS catalog.uq_category_mappings_source_target;

CREATE UNIQUE INDEX uq_category_mappings_source_target
    ON catalog.category_mappings
       (source_marketplace, source_external_id, target_marketplace,
        attribute_id, attribute_value_id);

-- ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
-- 4 · UÇ KATEGORİ UYARISI
-- ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

-- UYARI EŞLEŞME SATIRINDA DEĞİL AYRI TABLODA. Uyarı uç kategoriye ait, bir
-- hedefe değil; satıra konsaydı pazaryeri sayısı kadar tekrarlanır ve biri
-- güncellenip diğeri unutulduğunda tablo kendi içinde çelişirdi.
--
-- Metin hesaplanamıyor: eşleştirmeyi kuran kişinin yazdığı bilgi.
CREATE TABLE catalog.category_mapping_notes (
    source_marketplace VARCHAR     NOT NULL,
    source_external_id VARCHAR     NOT NULL,
    note               TEXT        NOT NULL,

    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now(),

    PRIMARY KEY (source_marketplace, source_external_id),

    CONSTRAINT ck_category_mapping_notes_marketplace
        CHECK (length(btrim(source_marketplace)) > 0),
    CONSTRAINT ck_category_mapping_notes_external
        CHECK (length(btrim(source_external_id)) > 0),
    CONSTRAINT ck_category_mapping_notes_note
        CHECK (length(btrim(note)) > 0)
);

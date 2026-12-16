-- PAZARYERİ KATEGORİ AĞACI, EŞLEŞME VE DEĞİŞİKLİK DEFTERİ (ADR-0045).
--
-- Bu üç tablo ÖNCE ayrı bir `category` şemasındaydı ve ayrı bir modül
-- okuyordu. ADR-0045 ile kategori kaynağı Katalog'un içine alındı: ağacın
-- tek müşterisi Katalog, kendi iş kuralı ve kendi uzmanı olan bir alan
-- değil. ADR-0016 "modül başına ayrı şema, başka şemaya SELECT yok"
-- dediği için tablolar da Katalog'un şemasına geçiyor — stok için
-- `inventory` şemasının açılmaması gibi.
--
-- SATICI KİMLİĞİ YOK ve bu bilerek böyle. ADR-0036'nın kayıt sahipliği
-- kuralı SATICIYA AİT kayıtlar için: kalem, ürün, sipariş. Pazaryerinin
-- kategori ağacı kimsenin kaydı değil, herkesin okuduğu referans veri.
-- Satıcı kimliği konulsa aynı ağaç her satıcı için kopyalanırdı.

-- ───────────────────────────────────────────────────────────────────────────
-- Pazaryeri kategori ağacı.
-- ───────────────────────────────────────────────────────────────────────────
CREATE TABLE catalog.marketplace_categories (
    id                 UUID        PRIMARY KEY,

    -- Hangi pazaryerinin ağacı. Bugün yalnız Trendyol'un ağacı tutuluyor;
    -- kolon baştan var çünkü eşleşme hedefleri de pazaryeri taşıyor ve
    -- ileride ikinci bir ağaç tutulursa tablo değişmesin.
    marketplace        VARCHAR     NOT NULL,

    -- Pazaryerindeki kimlik. Bizim UUID'imiz değil; ilan açılırken
    -- pazaryerine giden değer bu.
    external_id        VARCHAR     NOT NULL,

    -- Üstün pazaryeri kimliği. Boşsa kategori ağacın kökünde.
    --
    -- YABANCI ANAHTAR YOK, bilerek: ağaç senkronda tek parça yazılıyor ve
    -- çocuk üstünden önce gelebiliyor. Bütünlüğü senkron kuruyor, kısıt
    -- değil; kısıt olsa yazma sırası ağacın şekline bağımlı olurdu.
    parent_external_id VARCHAR,

    name               VARCHAR     NOT NULL,

    -- Kökten kendine kadar olan yol, " > " ile ayrılmış.
    --
    -- SAKLANMASININ SEBEBİ ARAMA: kullanıcı "çöp poşeti" aradığında sonucun
    -- nerede durduğunu görmesi gerekiyor. Yolu her seferinde özyinelemeli
    -- sorguyla kurmak, arama sonucu başına bir ağaç tırmanışı demek.
    path               TEXT        NOT NULL,

    -- Altında kategori yoksa uç kategori. İlan ancak uç kategoriyle açılıyor
    -- ve ürün yalnız uca bağlanıyor (ADR-0044 madde 6).
    is_leaf            BOOLEAN     NOT NULL,

    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT ck_marketplace_categories_name
        CHECK (length(btrim(name)) > 0),
    CONSTRAINT ck_marketplace_categories_marketplace
        CHECK (length(btrim(marketplace)) > 0),
    CONSTRAINT ck_marketplace_categories_external_id
        CHECK (length(btrim(external_id)) > 0),
    CONSTRAINT ck_marketplace_categories_path
        CHECK (length(btrim(path)) > 0),
    -- Kategori kendi üstü olamaz.
    CONSTRAINT ck_marketplace_categories_self
        CHECK (parent_external_id IS NULL OR parent_external_id <> external_id)
);

-- Aynı pazaryerinde aynı kimlik iki kez olmaz. Senkron bu anahtardan
-- yararlanıp var olanı güncelliyor, yenisini ekliyor.
CREATE UNIQUE INDEX uq_marketplace_categories_external
    ON catalog.marketplace_categories (marketplace, external_id);

-- Seviye sorgusu: "şu kategorinin çocukları". Ekranın her adımında çalışıyor.
CREATE INDEX ix_marketplace_categories_parent
    ON catalog.marketplace_categories (marketplace, parent_external_id);

-- Kök sorgusu ayrı index istiyor: parent_external_id NULL olan satırlar
-- yukarıdaki index'te karşılaştırılamıyor.
CREATE INDEX ix_marketplace_categories_root
    ON catalog.marketplace_categories (marketplace)
    WHERE parent_external_id IS NULL;

-- Arama: ad üzerinden, büyük/küçük harf ayrımsız. Yalnız uç kategoriler
-- aranıyor çünkü üst kategori zaten seçilemiyor.
CREATE INDEX ix_marketplace_categories_search
    ON catalog.marketplace_categories (marketplace, lower(name))
    WHERE is_leaf;

-- ───────────────────────────────────────────────────────────────────────────
-- Uç kategori eşleşmesi (ADR-0044 madde 7).
--
-- ÇALIŞMA ANINDA ÜRETİLMİYOR. Eşleşme hazır veri olarak yükleniyor ve
-- yükleme tekrarlanabilir. Kullanıcı kategori seçtiğinde bir modele
-- sorulsa maliyet kurulum ve ürün başına çarpılır, cevabın doğruluğu her
-- seferinde belirsiz olurdu.
-- ───────────────────────────────────────────────────────────────────────────
CREATE TABLE catalog.category_mappings (
    id                  UUID        PRIMARY KEY,

    -- Kaynak: eşleşmenin okunduğu uç kategori.
    source_marketplace  VARCHAR     NOT NULL,
    source_external_id  VARCHAR     NOT NULL,

    -- Hedef: o kategorinin başka bir pazaryerindeki karşılığı.
    target_marketplace  VARCHAR     NOT NULL,
    target_external_id  VARCHAR     NOT NULL,
    target_name         VARCHAR     NOT NULL,

    -- Hedefin kendi ağacındaki yolu. Hedef ağacın tamamı tutulmuyor; yol
    -- burada saklanmazsa kullanıcı eşleşmenin nereye düştüğünü göremezdi.
    target_path         TEXT        NOT NULL,

    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT ck_category_mappings_source_marketplace
        CHECK (length(btrim(source_marketplace)) > 0),
    CONSTRAINT ck_category_mappings_source_external
        CHECK (length(btrim(source_external_id)) > 0),
    CONSTRAINT ck_category_mappings_target_marketplace
        CHECK (length(btrim(target_marketplace)) > 0),
    CONSTRAINT ck_category_mappings_target_external
        CHECK (length(btrim(target_external_id)) > 0),
    CONSTRAINT ck_category_mappings_target_name
        CHECK (length(btrim(target_name)) > 0),
    CONSTRAINT ck_category_mappings_target_path
        CHECK (length(btrim(target_path)) > 0),
    -- Kategori kendine eşlenmez.
    CONSTRAINT ck_category_mappings_self
        CHECK (source_marketplace <> target_marketplace)
);

-- BİR KAYNAK, BİR HEDEF PAZARYERİ, TEK EŞLEŞME.
--
-- Aynı uç kategorinin Hepsiburada'da iki karşılığı olamaz: "hangisine
-- gönderelim" sorusunun iki cevabı olurdu. Yükleyici bu anahtardan
-- yararlanıp var olanı güncelliyor, çoğaltmıyor.
CREATE UNIQUE INDEX uq_category_mappings_source_target
    ON catalog.category_mappings
       (source_marketplace, source_external_id, target_marketplace);

-- Okuma yönü: "bu uç kategorinin bütün karşılıkları".
CREATE INDEX ix_category_mappings_source
    ON catalog.category_mappings (source_marketplace, source_external_id);

-- ───────────────────────────────────────────────────────────────────────────
-- Kategori değişiklik defteri (ADR-0044).
--
-- DEFTER, "SON SENKRONUN FARKI" DEĞİL. İki senkron arasında uygulamayı hiç
-- açmayan kullanıcı tek listede ilk farkı kaçırırdı. Defter artan sıralı ve
-- silinmiyor; kurulum "şu sıradan sonrasını ver" diyerek okuyor.
-- ───────────────────────────────────────────────────────────────────────────
CREATE TABLE catalog.category_changes (
    -- Artan sıra. Kurulumun "son gördüğüm nokta" işareti bu sayıyı tutuyor.
    --
    -- BIGSERIAL: sıranın üretimi veritabanının işi. Uygulama üretirse iki
    -- eşzamanlı senkron aynı sırayı yazabilir.
    sequence      BIGSERIAL   PRIMARY KEY,

    marketplace   VARCHAR     NOT NULL,
    external_id   VARCHAR     NOT NULL,

    -- added    — ağaçta daha önce olmayan kategori bulundu
    -- removed  — daha önce var olan kategori ağaçta bulunamadı
    -- renamed  — kategorinin adı değişti
    change_kind   VARCHAR     NOT NULL,

    -- Kategorinin değişim anındaki yolu. Silinen kategorinin yolu ağaçta
    -- artık yok; kullanıcıya "ne silindi" demek için burada saklanıyor.
    category_path TEXT        NOT NULL,

    -- Yalnız renamed'de dolu. Eski ve yeni ad birlikte duruyor ki kullanıcı
    -- "hangisi benim bildiğim" sorusunu cevaplayabilsin.
    old_name      VARCHAR,
    new_name      VARCHAR,

    detected_at   TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT ck_category_changes_kind
        CHECK (change_kind IN ('added', 'removed', 'renamed')),
    CONSTRAINT ck_category_changes_marketplace
        CHECK (length(btrim(marketplace)) > 0),
    CONSTRAINT ck_category_changes_external_id
        CHECK (length(btrim(external_id)) > 0),
    CONSTRAINT ck_category_changes_path
        CHECK (length(btrim(category_path)) > 0),
    -- Ad değişikliği iki adı da taşımak zorunda; diğer türlerde ikisi de boş.
    CONSTRAINT ck_category_changes_names CHECK (
        (change_kind = 'renamed'
            AND length(btrim(coalesce(old_name, ''))) > 0
            AND length(btrim(coalesce(new_name, ''))) > 0)
        OR
        (change_kind <> 'renamed'
            AND old_name IS NULL AND new_name IS NULL)
    )
);

-- Okuma yönü: "şu sıradan sonrası". Birincil anahtar zaten sıralı, ama
-- kurulum tarihine göre okuma da yapılıyor (hiç okumamış kurulum).
CREATE INDEX ix_category_changes_detected
    ON catalog.category_changes (detected_at, sequence);

-- ───────────────────────────────────────────────────────────────────────────
-- ESKİ ŞEMADAN VERİ TAŞIMA.
--
-- Bu adım yalnız `category` şeması OLAN kurulumlarda çalışıyor. Yeni
-- kurulumda şema hiç olmadığı için blok hiçbir şey yapmıyor.
--
-- Veri kopyalanıyor, silinmiyor-yeniden-çekilmiyor: ağaç 3800'den fazla
-- satır ve değişiklik defteri geçmiş taşıyor. Defter yeniden kurulsa
-- kullanıcının okuduğu kayıtlar bir daha okunmamış görünürdü.
-- ───────────────────────────────────────────────────────────────────────────
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.schemata
               WHERE schema_name = 'category') THEN

        INSERT INTO catalog.marketplace_categories
            (id, marketplace, external_id, parent_external_id, name, path,
             is_leaf, created_at, updated_at)
        SELECT id, marketplace, external_id, parent_external_id, name, path,
               is_leaf, created_at, updated_at
        FROM category.marketplace_categories;

        INSERT INTO catalog.category_mappings
            (id, source_marketplace, source_external_id, target_marketplace,
             target_external_id, target_name, target_path,
             created_at, updated_at)
        SELECT id, source_marketplace, source_external_id, target_marketplace,
               target_external_id, target_name, target_path,
               created_at, updated_at
        FROM category.category_mappings;

        INSERT INTO catalog.category_changes
            (sequence, marketplace, external_id, change_kind, category_path,
             old_name, new_name, detected_at)
        SELECT sequence, marketplace, external_id, change_kind, category_path,
               old_name, new_name, detected_at
        FROM category.category_changes;

        -- SIRA SAYACI İLERLETİLİYOR: sütun değerleri elle yazıldı, sayaç
        -- hâlâ sıfırda. İlerletilmezse sonraki kayıt var olan sıra
        -- numarasını almaya çalışıp birincil anahtarı ihlal ederdi.
        PERFORM setval(
            pg_get_serial_sequence('catalog.category_changes', 'sequence'),
            coalesce((SELECT max(sequence) FROM catalog.category_changes), 1));

        DROP SCHEMA category CASCADE;
    END IF;
END $$;

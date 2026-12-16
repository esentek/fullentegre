-- ÜRÜN KATEGORİSİ AĞACI (ADR-0043).
--
-- ANA KALEMDEN AYRI ve bilerek ayrı: ana kalem depodaki kalemleri gruplar
-- ve stok toplamı taşır; ürün kategorisi SATTIĞIMIZ şeyi sınıflar ve stok
-- taşımaz. Aynı bobin "35cm Poşet Bobini" ana kaleminde durur ama ürün
-- olarak "Temizlik › Çöp Poşeti" kategorisinde satılır.
--
-- Pazaryeri kategorisine ileride eşlenecek olan BU ağaçtır.

CREATE TABLE catalog.product_categories (
    id         UUID        PRIMARY KEY,
    seller_id  UUID        NOT NULL,  -- ADR-0036
    name       VARCHAR     NOT NULL,

    -- parent_id boşsa kategori ağacın kökünde.
    --
    -- ON DELETE SET NULL: üst kategori silinince altındakiler SESSİZCE
    -- üst seviyeye taşınmıyor, köke çıkıyor ve kullanıcı görüyor.
    parent_id  UUID        REFERENCES catalog.product_categories (id)
                           ON DELETE SET NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT ck_product_categories_name CHECK (length(btrim(name)) > 0),
    -- Kategori kendi üstü olamıyor. Dolaylı döngü SQL'de tutulamıyor;
    -- onu komut katmanı denetliyor.
    CONSTRAINT ck_product_categories_self CHECK (parent_id <> id)
);

-- AD AYNI ÜST ALTINDA TEKİL. Farklı üstler altında aynı ad serbest:
-- "Bebek Bakım › Islak Mendil" ile "Temizlik › Islak Mendil" ayrı şeyler.
--
-- İKİ İNDEKS: parent_id NULL olduğunda eşitlik karşılaştırması NULL
-- döndüğü için tek benzersiz indeks kökleri korumuyor.
CREATE UNIQUE INDEX uq_product_categories_name
    ON catalog.product_categories (seller_id, parent_id, lower(name))
 WHERE parent_id IS NOT NULL;

CREATE UNIQUE INDEX uq_product_categories_root_name
    ON catalog.product_categories (seller_id, lower(name))
 WHERE parent_id IS NULL;

CREATE INDEX ix_product_categories_seller
    ON catalog.product_categories (seller_id, parent_id);

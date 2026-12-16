-- Ürünün sahibi ve varyant katmanı (ADR-0048, change 19).
--
-- İKİ AYRI SORU, İKİ AYRI ALAN:
--
--   seller_id          hangi kurulumun kaydı        → her zaman firma
--   owner_partner_id   mal kimin                    → firma ya da başka
--                                                      bir iş ortağı
--
-- Bugüne kadar katalogdaki seller_id tek bir değeri taşıyordu: sahip
-- kaydını. Yani kolon fiilen "firma" demek. ADR-0048 bunu yazılı hâle
-- getirdi; kolon adıyla kalıyor, çünkü on dört tabloyu yalnız adlandırma
-- için elden geçirmek kazancından büyük bir iş.
--
-- Ürünün SAHİBİ bundan ayrı: bir iş ortağı "şu ürünü sen listele" diye mal
-- verebiliyor. O ürün dükkânda fiziksel olarak yok ama sisteme giriliyor.

ALTER TABLE catalog.products
    ADD COLUMN owner_partner_id UUID;

-- VAR OLAN KAYITLAR FİRMAYA YAZILIYOR: bugüne kadar açılmış her ürün
-- firmanın kendi malı. seller_id zaten firmanın kaydını gösteriyor.
UPDATE catalog.products SET owner_partner_id = seller_id
 WHERE owner_partner_id IS NULL;

ALTER TABLE catalog.products
    ALTER COLUMN owner_partner_id SET NOT NULL;

-- YABANCI ANAHTAR YOK. İş ortağı kaydı partners şemasında; şemalar arası
-- yabancı anahtar modül sınırını deler (ADR-0016). Kimlik taşınıyor,
-- doğrulamayı uygulama katmanı yapıyor — seller_id'de de böyle.
COMMENT ON COLUMN catalog.products.owner_partner_id IS
    'Malın sahibi iş ortağı: firma ya da ürünü listelememiz için veren taraf (ADR-0048 §4)';

-- ───────────────────────────────────────────────────────────────────────────
-- Grup kodu ürünün alanı, varyantın değil.
--
-- Kanalda varyantları TEK İLAN KARTINDA toplayan anahtar bu. Bir ürünün
-- bütün varyantları aynı kodu taşır; o yüzden ürünün üstünde duruyor.
--
-- ON KARAKTER: en dar kanal sınırı bu. Kod ÜRETİLİYOR, kullanıcının
-- yazdığı bir koddan kesilmiyor — kesilseydi ilk on karakteri aynı olan iki
-- ayrı ürün kanalda tek kartta birleşirdi.
--
-- BİR KEZ ÜRETİLİR VE DEĞİŞMEZ: kart kimliği. Değişirse kart bölünür ve
-- eski karttaki yorumlar kopar.
ALTER TABLE catalog.products
    ADD COLUMN group_code VARCHAR(10) NOT NULL DEFAULT '';

ALTER TABLE catalog.products
    ADD CONSTRAINT ck_products_group_code
    CHECK (group_code = '' OR length(group_code) BETWEEN 1 AND 10);

-- TEKİLLİK FİRMA İÇİNDE: iki ürün aynı grup kodunu alamaz. Boş kod
-- kısıttan muaf; eski kayıtlar doldurulana kadar boş kalabiliyor.
CREATE UNIQUE INDEX ux_products_group_code
    ON catalog.products (seller_id, group_code)
    WHERE group_code <> '';

-- ───────────────────────────────────────────────────────────────────────────
-- Varyant: satılan birim.
--
-- Ürün şemsiye, varyant satılan şey. Aynı ayakkabının 38 ve 39 numarası
-- ayrı barkod, ayrı stok, ayrı fiyattır. Kanaldaki ilan ürüne değil
-- VARYANTA bağlanıyor: sipariş geldiğinde hangi malın çıkacağı ancak
-- varyanttan okunabiliyor.
--
-- VARYANTSIZ ÜRÜN YOK, tek varyantlı ürün var. Bir kanal varyantsız üründe
-- bile grup kodu istiyor; iki ayrı yol tutmak yerine her ürün en az bir
-- varyant taşıyor.
CREATE TABLE catalog.product_variants (
    id                 UUID PRIMARY KEY,
    seller_id          UUID NOT NULL,
    product_id         UUID NOT NULL
                       REFERENCES catalog.products(id) ON DELETE CASCADE,

    -- position, varyantın ekrandaki sırası. Varyant 1, Varyant 2…
    -- Varyantlar özelliklerine göre değil sırasına göre anılıyor: özellik
    -- artık varyant kutusunda değil, kanalın kendi formunda giriliyor.
    position           INT NOT NULL,

    -- system_code, İÇ KİMLİK. Hiçbir kanala gönderilmiyor; gönderilseydi
    -- kanalın kendi verisiyle karışırdı.
    system_code        VARCHAR NOT NULL DEFAULT '',

    -- barcode ve merchant_sku kanala giden kodlar. Kanal başına
    -- türetilmiş hâlleri catalog.channel_publications içinde.
    barcode            VARCHAR NOT NULL DEFAULT '',
    merchant_sku       VARCHAR NOT NULL DEFAULT '',

    -- list_price üstü çizilen fiyat, sale_price satış fiyatı.
    -- Bir kanalda liste fiyatı kavramı hiç yok; orada yalnız sale_price
    -- gidiyor. Burada ikisi de duruyor çünkü diğer üçü istiyor.
    list_price         NUMERIC(18,4),
    sale_price         NUMERIC(18,4),
    vat_rate           NUMERIC(5,2),

    -- dimensional_weight desi. Kargo bedelinin hesabı buna bakıyor.
    dimensional_weight NUMERIC(10,2),

    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now(),

    -- Fiyatlar eksi olamaz.
    CONSTRAINT ck_product_variants_prices
        CHECK ((list_price IS NULL OR list_price >= 0)
           AND (sale_price IS NULL OR sale_price >= 0)),

    -- İNDİRİMSİZ FİYAT İNDİRİMLİDEN KÜÇÜK OLAMAZ. Üç kanal bunu kuralla
    -- zorluyor, biri de pratikte kabul etmiyor. Kırmızıya burada dönmesi,
    -- gönderimde dönmesinden iyi.
    CONSTRAINT ck_product_variants_price_order
        CHECK (list_price IS NULL OR sale_price IS NULL
            OR list_price >= sale_price),

    CONSTRAINT ck_product_variants_vat
        CHECK (vat_rate IS NULL OR (vat_rate >= 0 AND vat_rate <= 100)),

    CONSTRAINT ck_product_variants_weight
        CHECK (dimensional_weight IS NULL OR dimensional_weight >= 0),

    CONSTRAINT ck_product_variants_position
        CHECK (position >= 1)
);

-- AYNI ÜRÜNDE BARKOD TEKİL. İki varyant aynı barkodu taşıyamaz; taşırsa
-- sipariş geldiğinde hangi varyantın çıkacağı bilinemez.
-- Boş barkod kısıttan muaf: barkod bir kanalda zorunlu değil.
CREATE UNIQUE INDEX ux_product_variants_barcode
    ON catalog.product_variants (product_id, barcode)
    WHERE barcode <> '';

-- SİSTEM KODU FİRMA İÇİNDE TEKİL: iç kimlik iki varyantta aynı olamaz.
CREATE UNIQUE INDEX ux_product_variants_system_code
    ON catalog.product_variants (seller_id, system_code)
    WHERE system_code <> '';

-- Aynı üründe sıra tekil.
CREATE UNIQUE INDEX ux_product_variants_position
    ON catalog.product_variants (product_id, position);

CREATE INDEX ix_product_variants_product
    ON catalog.product_variants (seller_id, product_id, position);

-- ───────────────────────────────────────────────────────────────────────────
-- VAR OLAN ÜRÜNLER İÇİN TEK VARYANT ÜRETİLİYOR.
--
-- Barkod, fiyat ve KDV ürün kaydından varyanta taşınıyor. Taşıma bittikten
-- sonra o kolonlar üründen düşüyor: iki yerde durursa hangisinin doğru
-- olduğu bilinemez.
INSERT INTO catalog.product_variants
    (id, seller_id, product_id, position, system_code, barcode,
     merchant_sku, sale_price, vat_rate, created_at, updated_at)
SELECT gen_random_uuid(), p.seller_id, p.id, 1, '', p.barcode,
       '', p.sale_price, p.vat_rate, p.created_at, p.updated_at
  FROM catalog.products p;

ALTER TABLE catalog.products
    DROP CONSTRAINT IF EXISTS ck_products_price;

ALTER TABLE catalog.products
    DROP COLUMN barcode,
    DROP COLUMN sale_price,
    DROP COLUMN vat_rate;

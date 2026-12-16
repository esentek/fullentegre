-- Aktarım şablonu: bir satıcının bir kanalda kullandığı gönderim ayarları.
--
-- Kargo firması, depo adresi ve hazırlık süresi her üründe yeniden
-- yazılmayacak kadar sabit, ama her satıcıda farklı: satıcının kendi kanal
-- panelindeki depo bilgisi ve kargo anlaşması kendine ait.
--
-- ŞABLON SATICI × KANAL BAŞINA. Daha önce kullanılan sistem şablonu yalnız
-- kanal başına tuttu ve tek satıcıya göre yazdı; ikinci satıcı eklendiğinde
-- onun deposu ve kargosu ifade edilemiyordu.

CREATE TABLE catalog.transfer_templates (
    id          UUID PRIMARY KEY,
    seller_id   UUID NOT NULL,

    -- target_partner_id, şablonun ait olduğu SATICI.
    -- Yabancı anahtar yok: iş ortağı partners şemasında (ADR-0016).
    target_partner_id UUID NOT NULL,

    channel     VARCHAR NOT NULL,
    name        VARCHAR NOT NULL,

    -- fields, KANALA ÖZEL ALANLAR.
    --
    -- NEDEN SERBEST BİÇİM: dört kanal dört ayrı şey istiyor. Trendyol
    -- kargo firması kodu ve iki depo adresi kimliği; Hepsiburada üç kargo
    -- firması, hazırlık süresi ve adres etiketi; n11 kendi panelindeki
    -- şablonun ADINI ve hazırlık gününü; Pazarama yalnız desi. Ortak bir
    -- şekil tanımlamak dördünün birleşimini yazmak ve her kanalda alanların
    -- çoğunu boş bırakmak olurdu.
    --
    -- SERBEST TORBA DEĞİL: hangi anahtarların geçerli olduğunu kanal
    -- adaptörü söylüyor ve yazmadan önce doğruluyor. Daha önce kullanılan
    -- sistemin hatası torbanın İÇİNE UYGULAMA DURUMU da koymaktı
    -- (gönderim sonucu, hata metni); burada yalnız kullanıcı verisi var.
    fields      JSONB NOT NULL DEFAULT '{}'::jsonb,

    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT ck_transfer_templates_channel
        CHECK (length(btrim(channel)) > 0),

    CONSTRAINT ck_transfer_templates_name
        CHECK (length(btrim(name)) > 0),

    CONSTRAINT ck_transfer_templates_fields
        CHECK (jsonb_typeof(fields) = 'object')
);

-- AYNI SATICININ AYNI KANALDA AYNI ADDA İKİ ŞABLONU OLAMAZ.
-- Birden fazla şablonu olabilir; ayıran şey ad.
CREATE UNIQUE INDEX ux_transfer_templates_name
    ON catalog.transfer_templates (target_partner_id, channel, name);

CREATE INDEX ix_transfer_templates_lookup
    ON catalog.transfer_templates (seller_id, channel, target_partner_id);

-- Kanal hedefi artık şablona bağlanabiliyor.
--
-- ON DELETE SET NULL: şablon silindiğinde ürünün kanal seçimi silinmiyor,
-- yalnız şablonsuz kalıyor ve ekran bunu söylüyor. Seçimi silmek,
-- kullanıcının kurduğu hedefi habersiz kaldırmak olurdu.
ALTER TABLE catalog.product_channel_targets
    ADD CONSTRAINT fk_product_channel_targets_template
    FOREIGN KEY (template_id)
    REFERENCES catalog.transfer_templates(id) ON DELETE SET NULL;

-- ───────────────────────────────────────────────────────────────────────────
-- Kanaldan okunan depo adresleri.
--
-- Adresler satıcının kendi kanal panelinde tanımlı; listesi kanaldan o
-- satıcının kimliğiyle çekiliyor.
--
-- NEDEN SAKLANIYOR: bir kanalda bu uç SAATTE BİR İSTEKLE sınırlı. Şablon
-- formu her açıldığında çağrılsaydı ikinci açılışta liste boş gelirdi.
CREATE TABLE catalog.channel_warehouse_addresses (
    id          UUID PRIMARY KEY,
    seller_id   UUID NOT NULL,
    target_partner_id UUID NOT NULL,
    channel     VARCHAR NOT NULL,

    -- external_id, adresin kanaldaki kimliği.
    external_id VARCHAR NOT NULL,
    label       VARCHAR NOT NULL DEFAULT '',

    -- kind, adresin ne için kullanıldığı: sevkiyat, iade ya da ikisi.
    -- Kanal ayrımı yapmıyorsa boş kalıyor.
    kind        VARCHAR NOT NULL DEFAULT '',

    fetched_at  TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT ck_channel_warehouse_addresses_channel
        CHECK (length(btrim(channel)) > 0),

    CONSTRAINT ck_channel_warehouse_addresses_external
        CHECK (length(btrim(external_id)) > 0)
);

CREATE UNIQUE INDEX ux_channel_warehouse_addresses
    ON catalog.channel_warehouse_addresses
       (target_partner_id, channel, external_id, kind);

CREATE INDEX ix_channel_warehouse_addresses_lookup
    ON catalog.channel_warehouse_addresses
       (seller_id, channel, target_partner_id);

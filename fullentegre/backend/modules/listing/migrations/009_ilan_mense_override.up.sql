-- İlanın menşesi (firma / dropshipping) normalde satıcı kodu ve barkoddaki
-- önek/sonek kuralından TÜRÜYOR (application/listing_origin.go). Ama o kural
-- her ilanı doğru ayıramıyor: kodunda işaret olmayan bir dropshipping ürünü
-- firma sanılıyor ya da tam tersi. Bu tablo kullanıcının ELLE verdiği kararı
-- saklıyor; kural yanıldığında kullanıcı İşlemler menüsünden düzeltiyor.
--
-- ANAHTAR KODLARDAN: (satıcı, kanal, barkod, stok kodu). Hem bağlanmamış ilan
-- (unlinked_listings) hem yayın (channel_publications) satırı bu alanları
-- taşıyor; ortak bir `external_key` ikisinde birden yok. Kodlardan anahtar,
-- menşe kuralının kendi girdisiyle aynı eksen ve ürünün kimliği.
--
-- MAĞAZA (target_partner_id) ANAHTARDA YOK: menşe ürünün KENDİ özelliği, hangi
-- mağazada listelendiğinden bağımsız. Aynı barkod satıcının iki mağazasında da
-- aynı ürün; birinde dropshipping dendiğinde ötekinde de öyle. Menşe kuralı
-- (ListingOrigin) da zaten yalnız koda bakıyor, mağazaya değil.
--
-- AYRI TABLO, çünkü yeniden çekme (unlinked upsert) ve ana ürüne bağlama
-- (LinkFromUnlinked) satırları yeniden yazıyor; override satır üstünde bir
-- kolon olsaydı o yazımlarda korunması gerekirdi. Ayrı tabloda çekme/bağlama
-- ona hiç dokunmuyor, override kalıcı kalıyor.

CREATE TABLE IF NOT EXISTS listing.listing_origin_overrides (
    seller_id         uuid        NOT NULL,
    channel           varchar     NOT NULL,
    barcode           varchar     NOT NULL DEFAULT '',
    merchant_sku      varchar     NOT NULL DEFAULT '',
    origin            varchar     NOT NULL,
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz NOT NULL DEFAULT now(),

    PRIMARY KEY (seller_id, channel, barcode, merchant_sku),

    -- YALNIZ İKİ DEĞER: menşe ya firma ya dropshipping. Başka bir değer
    -- ekranın menşe süzgecinde hiçbir kovaya düşmez.
    CONSTRAINT ck_listing_origin_overrides_origin
        CHECK (origin IN ('firma', 'dropshipping')),

    -- EN AZ BİR KOD: barkod ve stok kodu ikisi birden boşsa eşleşecek bir
    -- ilan yok; böyle bir satır hiçbir ürünü etkilemez, yazılmasına izin
    -- verilmiyor.
    CONSTRAINT ck_listing_origin_overrides_codes
        CHECK (length(btrim(barcode)) > 0 OR length(btrim(merchant_sku)) > 0)
);

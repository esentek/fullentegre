-- İlan bağı: yayın kaydı artık SATICIYI da taşıyor ve pazaryerindeki
-- kimliği saklıyor (ADR-0048, ADR-0054).
--
-- ANAHTAR EKSİKTİ. Yayın (varyant × kanal) ile tekildi; hedef satıcıyı
-- taşımıyordu. Aynı varyantı iki satıcı aynı pazaryerinde satınca tek
-- satırı paylaşıyorlardı — oysa iki ayrı ilan, iki ayrı pazaryeri
-- kimliği, iki ayrı stok ve iki ayrı fiyat. Biri ötekinin verisini
-- eziyordu.

-- 1 · HEDEF SATICI ANAHTARA GİRİYOR.
--
-- KOLON BOŞ BIRAKILABİLİR, "NOT NULL" DEĞİL — ve hiçbir satır
-- silinmiyor.
--
-- Var olan satırlar hangi SATICIYA ait olduğunu söyleyemiyor; anahtarda
-- o alan hiç yoktu. Uydurulmuş bir kimlik yazmak ilanı yanlış hesaba
-- bağlamak, satırları silmek ise kullanıcının verisini atmak olurdu.
-- İkisi de yapılmıyor: eski satırlar olduğu gibi duruyor, alanları boş
-- kalıyor.
--
-- Yeni satırları uygulama katmanı her zaman dolduruyor; boş satır yalnız
-- bu göçten önce yazılmış olanlarda kalıyor ve o satırlar kanal kurulumu
-- bir dahaki kaydedilişinde zaten baştan yazılıyor (tablo türetilmiş
-- veri tutuyor).
ALTER TABLE catalog.channel_publications
    ADD COLUMN IF NOT EXISTS target_partner_id uuid;

-- TEKİLLİK YALNIZ DOLU SATIRLARDA.
--
-- Kısmi indeks: satıcısı yazılı olan her satır için üçlü tekil. Eski
-- boş satırlar bu kısıttan muaf; onlar zaten üzerine yazılacak.
DROP INDEX IF EXISTS catalog.ux_channel_publications_variant_channel;
DROP INDEX IF EXISTS catalog.ux_channel_publications_target;
CREATE UNIQUE INDEX ux_channel_publications_target
    ON catalog.channel_publications (variant_id, channel, target_partner_id)
    WHERE target_partner_id IS NOT NULL;

-- 2 · PAZARYERİNDEKİ KİMLİK.
--
-- Pazaryerinin ilana verdiği kimlik: Trendyol contentId/listingId,
-- Hepsiburada hbSku, n11 ürün kimliği, Pazarama ürün kimliği. Adı
-- pazaryerine göre değişiyor, bizim için tek alan.
--
-- Kimlik olmadan ilan güncellenemiyor, durumu sorulamıyor ve kullanıcı
-- ürününün pazaryerindeki karşılığını göremiyor.
ALTER TABLE catalog.channel_publications
    ADD COLUMN IF NOT EXISTS external_id varchar NOT NULL DEFAULT '';

-- 3 · PAZARYERİNİN KENDİ STATÜSÜ, HAM.
--
-- Ortak bir sözlüğe ÇEVRİLMİYOR (ADR-0054 §1): kullanıcı pazaryeri
-- panelinde kendi kelimesini görüyor. "pendingApproval", "MISSING_INFO",
-- "InCatalogApproval", "Onaylandı" — hangisi geldiyse o yazılıyor.
ALTER TABLE catalog.channel_publications
    ADD COLUMN IF NOT EXISTS external_status varchar NOT NULL DEFAULT '';

-- external_status_at, statünün okunduğu an. Mutabakat döngüsü aralığını
-- buna bakarak seyreltiyor.
ALTER TABLE catalog.channel_publications
    ADD COLUMN IF NOT EXISTS external_status_at timestamptz;

-- 4 · SON HATA VE ÇÖZÜLMEMİŞ CEVAP.
--
-- last_error pazaryerinin kendi ret metni; ham saklanıyor çünkü hata
-- KODU veren pazaryeri yok. Aynı kalem için birden çok metin dönebiliyor;
-- hepsi raw_state içinde duruyor.
ALTER TABLE catalog.channel_publications
    ADD COLUMN IF NOT EXISTS last_error varchar NOT NULL DEFAULT '';

ALTER TABLE catalog.channel_publications
    ADD COLUMN IF NOT EXISTS raw_state jsonb;

-- Ekranın okuma deseni: bir satıcının ilanları.
DROP INDEX IF EXISTS catalog.ix_channel_publications_partner;
CREATE INDEX ix_channel_publications_partner
    ON catalog.channel_publications (seller_id, target_partner_id);

-- Mutabakatın okuma deseni: pazaryerindeki kimlikten ilana.
DROP INDEX IF EXISTS catalog.ix_channel_publications_external;
CREATE INDEX ix_channel_publications_external
    ON catalog.channel_publications (seller_id, channel, external_id)
    WHERE external_id <> '';

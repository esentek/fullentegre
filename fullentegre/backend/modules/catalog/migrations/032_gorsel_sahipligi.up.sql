-- Görsel sahipliği ve silinebilir herkese açık kopya.
--
-- 1 · SİLME ANAHTARI. Görselin herkese açık kopyası artık yalnız silinebilir
-- ya da süresi kendiliğinden dolan host'lara yükleniyor. Silinebilir host
-- (0x0.st) yüklemede bir anahtar veriyor; görsel üründen çıkarılınca ya da
-- ürün silinince kopya bu anahtarla siliniyor. Anahtar API cevabına
-- konmuyor.
ALTER TABLE catalog.product_images
    ADD COLUMN IF NOT EXISTS public_delete_token VARCHAR NOT NULL DEFAULT '';

-- 2 · YÜKLENEN GÖRSELİN SAHİBİ. Görsel ürüne bağlanmadan önce yükleniyor
-- ve dosya adı yalnız bir kimlikti; kimin yüklediği tutulmuyordu. Başka
-- satıcının görsel kimliğini bilen biri onu kendi ürününe bağlayabiliyordu.
-- Artık yükleme satıcıyla birlikte kaydediliyor ve ürün kaydedilirken
-- kimlik bu kayıtla eşleştiriliyor (ADR-0036).
--
-- image_id, sunucunun ürettiği dosya adı (rastgele kimlik + uzantı).
-- public_url ve public_delete_token SUNUCUNUN ürettiği değerler; istemcinin
-- gönderdiği adres hiçbir yere yazılmıyor.
CREATE TABLE IF NOT EXISTS catalog.uploaded_images (
    image_id            VARCHAR PRIMARY KEY,
    seller_id           UUID NOT NULL,
    public_url          VARCHAR NOT NULL DEFAULT '',
    public_delete_token VARCHAR NOT NULL DEFAULT '',
    content_type        VARCHAR NOT NULL DEFAULT '',
    byte_size           BIGINT,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT ck_uploaded_images_size
        CHECK (byte_size IS NULL OR byte_size > 0)
);

CREATE INDEX IF NOT EXISTS ix_uploaded_images_seller
    ON catalog.uploaded_images (seller_id, image_id);

-- 3 · VAR OLAN GÖRSELLER KAYDA GEÇİYOR. Bugüne kadar ürüne bağlanmış her
-- yüklü görsel, bağlı olduğu ürünün satıcısına ait sayılıyor. Böylece eski
-- görseller başka bir ürüne de bağlanabilmeye devam ediyor.
--
-- Dosya adı yerel yolun son parçası; yol Windows'ta ters bölüyle
-- yazılmış olabiliyor.
INSERT INTO catalog.uploaded_images
    (image_id, seller_id, public_url, content_type, byte_size)
SELECT DISTINCT ON (name) name, seller_id, public_url, content_type, byte_size
  FROM (SELECT regexp_replace(local_path, '^.*[/\\]', '') AS name,
               seller_id, public_url, content_type, byte_size, created_at
          FROM catalog.product_images
         WHERE source = 'file' AND local_path <> '') src
 WHERE name <> ''
 ORDER BY name, created_at
ON CONFLICT (image_id) DO NOTHING;

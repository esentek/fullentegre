DROP TABLE IF EXISTS catalog.uploaded_images;

ALTER TABLE catalog.product_images DROP COLUMN IF EXISTS public_delete_token;

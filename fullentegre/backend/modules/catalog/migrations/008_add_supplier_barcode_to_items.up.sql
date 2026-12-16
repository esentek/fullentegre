-- Tedarikçinin kendi barkodu.
--
-- stock_code ve barcode BU SİSTEMİN ürettiği kodlar: stok kodu satıcı içinde
-- tekil, barkod bizim bastığımız etiket. Tedarikçi barkodu ise malın geldiği
-- kutuda yazan, tedarikçinin verdiği kod. Üçü farklı şeyler ve biri ötekinin
-- yerine geçmiyor.
--
-- NEDEN KALEMDE: stok girişi ekranı bu alanı BOŞ değil, son kullanılan
-- değerle açmak zorunda. Aynı tedarikçiden ikinci kez mal geldiğinde kullanıcı
-- barkodu yeniden yazmıyor.
--
-- Her girişin kendi barkodu ayrıca HAREKETİN üstünde duruyor (009): aynı kalem
-- iki tedarikçiden girdiğinde iki ayrı barkodu olur ve geçmişi okumak için her
-- girişin kendi değeri gerekiyor.
--
-- Tekillik ARANMIYOR: iki ayrı kalem aynı tedarikçi barkodunu taşıyabilir.
-- Tedarikçinin kodlaması bizim işimiz değil.

ALTER TABLE catalog.items
    ADD COLUMN supplier_barcode VARCHAR NOT NULL DEFAULT '';

-- Ürün formunun ZATEN topladığı alanlar kategori özniteliği olarak
-- sorulmuyor.
--
-- Pazaryerleri kategori öznitelik listesinde kendi temel alanlarını da
-- döndürüyor: Hepsiburada "Satıcı Stok Kodu", "Ürün Adı", "Barkod",
-- "Marka", "KDV", "Görsel1"; n11 "Marka". Bunların hepsi ürün ve
-- varyant formunda zaten doldurulan alanlar. Formda ikinci kez
-- sorulduklarında kullanıcı aynı değeri iki yere yazıyor ve ikisi
-- birbirinden sapıyordu.
--
-- BAYRAK SAKLANIYOR, her okumada hesaplanmıyor: kaydı kanal adaptörü
-- yazıyor (hangi kimliğin hangi alanımıza denk geldiğini yalnız o
-- biliyor), hem form sorgusu hem kayıt doğrulaması aynı satırı okuyor.
ALTER TABLE catalog.channel_category_attributes
    ADD COLUMN IF NOT EXISTS supplied_by_product boolean NOT NULL DEFAULT false;

-- ÇEKİLMİŞ SATIRLAR BİR KEZ DÜZELTİLİYOR.
--
-- Bundan sonrasını kanal adaptörü yazıyor. Ama saklanan şema bir hafta
-- bayatlamadan yeniden çekilmiyor; bu satır olmasaydı kullanıcı bir
-- hafta boyunca barkodu ve markayı formda ikinci kez görmeye devam
-- ederdi.
UPDATE catalog.channel_category_attributes
   SET supplied_by_product = true
 WHERE (channel = 'hepsiburada' AND attribute_external_id IN (
            'merchantSku', 'VaryantGroupID', 'UrunAdi', 'UrunAciklamasi',
            'Barcode', 'Marka', 'tax_vat_rate', 'price', 'stock',
            'Image1', 'Image2', 'Image3', 'Image4', 'Image5',
            'Image6', 'Image7', 'Image8', 'Image9', 'Image10'))
    OR (channel = 'n11' AND attribute_external_id = '1');

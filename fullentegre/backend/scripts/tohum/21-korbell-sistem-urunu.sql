-- =========================================================================
-- TOHUM VERİSİ · Hiçbir pazaryerinde ilanı OLMAYAN tek ürün
-- =========================================================================
--
-- NE İÇİN VAR
--
-- "Ana Ürünler" ekranı bir ürünü kanal kanal gezip her kanal için bir ilan
-- rozeti çiziyor. 20 numaralı tohum dosyasındaki üç ürünün dört kanalda da
-- ilanı var; o yüzden ekranın BOŞ HÂLİ hiç görünmüyor. Yani:
--
--   · kanal sütununun "Bu pazaryerinde ilan yok" yazdığı hücre,
--   · ürün kartının "hiç gönderilmemiş" rozeti,
--   · ilanı olmayan ürüne hangi işlemlerin açık kaldığı
--
-- test edilemiyordu. Bu dosya tam olarak o durumu kuruyor: sisteme girilmiş,
-- varyantı, görseli, fiyatı ve kalem bağı tam, ama HİÇBİR PAZARYERİNE
-- GÖNDERİLMEMİŞ bir ürün.
--
-- Ürün:  Korbell 3'lü Çöp Poşeti 9 Metre 1500 Bez Kapasiteli
--
--
-- NEDEN PAZARYERİNE GÖNDERİLMEMİŞ
--
-- Bilerek. İlan yokluğu bu dosyanın ÜRÜNÜ DEĞİL, ÜRÜNÜN AMACI. Bu yüzden
-- iki tabloya tek satır bile girmiyor:
--
--   listing.channel_publications   İlanın pazaryerinde hangi kimlikle, hangi
--                                  statüyle durduğunu saklayan türetilmiş
--                                  defter. Buraya satır yazmak pazaryerinde
--                                  bir şey yaratmıyor ama ekran "ilan var"
--                                  diyor — aradığımız boş hâl kayboluyor.
--
--   listing.product_dispatches     GÖNDERİM İŞİ kuyruğu. Arka plandaki
--                                  gönderim işçisi bu tabloyu 30 saniyede
--                                  bir tarıyor ve `bekliyor` durumundaki her
--                                  satır için pazaryerinin kendi servisine
--                                  GERÇEKTEN istek atıyor. Buraya yazılan
--                                  satır canlı ilan açar.
--
-- Dosya yalnız şu tablolara yazıyor:
--
--   catalog.product_categories     ürün kategorisi (yoksa açılıyor)
--   catalog.brands                 marka (yoksa açılıyor)
--   catalog.products               ürün başlığı, marka, kategori
--   catalog.product_variants       barkod, satıcı kodu, fiyat, stok, etiket
--   catalog.product_items          varyantın bağlı olduğu kalem (ADR-0043)
--   catalog.product_images         görsel adresi
--
--
-- MUTABAKAT DÖNGÜSÜ BU ÜRÜNE DOKUNMUYOR
--
-- Arka plandaki mutabakat döngüsü ilanların ham statüsünü pazaryerine
-- sorarak tazeliyor (ADR-0054 §2). O döngü `channel_publications`
-- satırlarını geziyor; bu ürünün orada satırı olmadığı için döngünün
-- gezecek bir şeyi yok. Dolayısıyla 20 numaralı dosyadaki "statüler
-- boşalıyor" sorunu burada yaşanmıyor ve bu ürün süresiz geçerli.
--
--
-- YENİDEN ÇALIŞTIRILABİLİR
--
-- Dosya önce kendi ürününü sabit kimlikle siliyor. Ürün silinince varyant,
-- kalem bağı ve görsel yabancı anahtar üzerinden birlikte gidiyor. Marka ve
-- kategori SİLİNMİYOR: onları başka ürünler de kullanıyor olabilir, zaten
-- yoksa açılıyor varsa olduğu gibi bırakılıyor.
--
-- BAŞKA KAYDA DOKUNULMUYOR. Silme yalnız bu dosyanın kendi kimliğini
-- kapsıyor; 20 numaralı dosyanın ürünleri ve kullanıcının elle açtıkları
-- yerinde kalıyor.
--
--
-- KİMLİK BİLGİSİ YOK
--
-- Dosyada şifre, API anahtarı ya da jeton bulunmuyor. Satıcı, marka,
-- kategori ve kalem kimlikleri elle yazılmıyor; veritabanından ADIYLA
-- okunuyor (satıcı `owner` rolünden, kalem stok kodundan).
--
--
-- ÇALIŞTIRMA
--
--   docker exec -i fullentegre-postgres-1 \
--     psql -U fullentegre -d fullentegre \
--     < fullentegre/backend/scripts/tohum/21-korbell-sistem-urunu.sql
--
-- =========================================================================

BEGIN;

-- -------------------------------------------------------------------------
-- 1 · TEMİZLİK
-- -------------------------------------------------------------------------
-- Yalnız bu dosyanın kendi ürünü. Varyant, kalem bağı ve görsel cascade ile
-- gidiyor.
DELETE FROM catalog.products
 WHERE id = '71000000-0000-4000-8000-000000000021'::uuid;


-- -------------------------------------------------------------------------
-- 2 · MARKA
-- -------------------------------------------------------------------------
-- Marka adı firma içinde tekil. Varsa dokunulmuyor.
INSERT INTO catalog.brands (id, seller_id, name)
SELECT '75000000-0000-4000-8000-000000000021'::uuid,
       f.id, 'Yerli Çöp Poşeti'
  FROM partners.business_partners f
 WHERE f.role = 'owner'
   AND NOT EXISTS (
       SELECT 1 FROM catalog.brands b
        WHERE b.seller_id = f.id
          AND lower(btrim(b.name)) = lower('Yerli Çöp Poşeti'));


-- -------------------------------------------------------------------------
-- 3 · KATEGORİ AĞACI
-- -------------------------------------------------------------------------
-- "Süpermarket > Çöp Torbası". 20 numaralı dosya bu iki satırı zaten
-- açmıştı; burada yalnız YOKSA açılıyor, varsa var olan kullanılıyor.
-- Kategori adı (satıcı, üst kategori) içinde tekil.

INSERT INTO catalog.product_categories (id, seller_id, name, parent_id)
SELECT '70000000-0000-4000-8000-000000000021'::uuid,
       f.id, 'Süpermarket', NULL
  FROM partners.business_partners f
 WHERE f.role = 'owner'
   AND NOT EXISTS (
       SELECT 1 FROM catalog.product_categories c
        WHERE c.seller_id = f.id
          AND c.parent_id IS NULL
          AND lower(c.name) = lower('Süpermarket'));

INSERT INTO catalog.product_categories (id, seller_id, name, parent_id)
SELECT '70000000-0000-4000-8000-000000000022'::uuid,
       ust.seller_id, 'Çöp Torbası', ust.id
  FROM catalog.product_categories ust
 WHERE ust.parent_id IS NULL
   AND lower(ust.name) = lower('Süpermarket')
   AND NOT EXISTS (
       SELECT 1 FROM catalog.product_categories c
        WHERE c.parent_id = ust.id
          AND lower(c.name) = lower('Çöp Torbası'));


-- -------------------------------------------------------------------------
-- 4 · ÜRÜN
-- -------------------------------------------------------------------------
-- seller_id        = FİRMA (owner rolündeki iş ortağı). Katalog firmanın
--                    (ADR-0048 §1); kayıt sahipliği buna dayanıyor.
-- owner_partner_id = MALIN SAHİBİ. Burada firma: ürün firmanın kendi malı.
-- category_id      = SİSTEM ağacındaki "Çöp Torbası".
-- source_category_* = Trendyol ağacındaki uç kategori (ADR-0044). Kategori
--                    kaynağı akıllı moddayken ekran bu alanı okuyor.
--                    1474 = Süpermarket > ... > Mutfak Sarf Malzemeleri >
--                    Çöp Torbası (uç kategori, `is_leaf` doğru).
-- group_code       = kanalda varyantları tek ilan kartında toplayan anahtar;
--                    en çok 10 karakter.
-- system_code      = kullanıcının iç kodu, firma genelinde tekil (ADR-0051 §1).
--
-- ÜRÜNDE TİP ALANI YOK: `resale_good` / `production_component` ayrımı
-- KALEMİN alanı (`catalog.items.item_type`), ürünün değil. Ürün tipini
-- bağlı kalem taşıyor.

INSERT INTO catalog.products
    (id, seller_id, owner_partner_id, title, description, brand_id,
     category_id, group_code, system_code,
     source_category_marketplace, source_category_external_id,
     created_at, updated_at)
SELECT '71000000-0000-4000-8000-000000000021'::uuid,
       f.id,
       f.id,
       'Korbell 3''lü Çöp Poşeti 9 Metre 1500 Bez Kapasiteli',
       'Korbell bebek bezi kovalarına uyumlu büzgülü yedek poşet rulosu. '
       || 'Üçlü pakette her rulo 9 metre; toplam yaklaşık 1500 bebek bezi '
       || 'kapasitesi. Büzgülü ağız kokuyu içeride tutuyor.',
       (SELECT b.id FROM catalog.brands b
         WHERE b.seller_id = f.id
           AND lower(btrim(b.name)) = lower('Yerli Çöp Poşeti')
         LIMIT 1),
       (SELECT c.id FROM catalog.product_categories c
         WHERE c.seller_id = f.id AND lower(c.name) = lower('Çöp Torbası')
         LIMIT 1),
       'KRBL3LU9M',
       'KRB-9M-3LU',
       'trendyol',
       '1474',
       now(),
       now()
  FROM partners.business_partners f
 WHERE f.role = 'owner';


-- -------------------------------------------------------------------------
-- 5 · VARYANT
-- -------------------------------------------------------------------------
-- TEK VARYANT. Varyantsız ürün yok; tek varyantlı ürün geçerli.
--
-- label = kullanıcının kendi etiketi (ADR-0049 §3). Hiçbir pazaryerine
-- gitmiyor; varyantı ekranda ayırt etmeye yarıyor.
--
-- stock = PAZARYERİNE AÇILAN miktar, elle girilen sayı (ADR-0050). Kalem
-- defterindeki fiziksel bakiyeden bilerek farklı olabiliyor. Bu üründe
-- hiçbir pazaryerine açılmış ilan yok; sayı yine de giriliyor, çünkü
-- kullanıcı ürünü gönderim öncesi böyle dolduruyor.

INSERT INTO catalog.product_variants
    (id, seller_id, product_id, position, label, barcode, merchant_sku,
     list_price, sale_price, vat_rate, dimensional_weight, stock,
     created_at, updated_at)
SELECT '72000000-0000-4000-8000-000000000021'::uuid,
       p.seller_id, p.id, 1,
       'Korbell Uyumlu / 3''lü Paket / 9 Metre',
       '8681234500034',
       'KRBL-COP-9M-3LU',
       519.90, 449.90, 20.00, 3.40, 45,
       now(), now()
  FROM catalog.products p
 WHERE p.id = '71000000-0000-4000-8000-000000000021'::uuid;


-- -------------------------------------------------------------------------
-- 6 · VARYANT ↔ KALEM BAĞI
-- -------------------------------------------------------------------------
-- Ürünün stoğu bağlı kalemin defterinden okunuyor (ADR-0043); bağ varyantta
-- duruyor (ADR-0049 §1). Kalem elle UUID ile değil STOK KODUYLA bulunuyor —
-- kimlikler kurulumdan kuruluma değişiyor.
--
-- KRB9M = "1 Adet Korbell Çöp Poşeti - 9 metre -500 Bebek Bezi Kapasiteli".
-- quantity = 3: üçlü pakette o kalemden üç adet var. 3 x 500 = 1500, yani
-- başlıktaki kapasite kalem adediyle tutuyor.
--
-- Kalem bulunamazsa satır eklenmiyor ve dosya düşmüyor; ürün kalemsiz
-- kalıyor, ekran yine çiziliyor.

INSERT INTO catalog.product_items
    (id, seller_id, variant_id, item_id, quantity, created_at)
SELECT '74000000-0000-4000-8000-000000000021'::uuid,
       i.seller_id,
       '72000000-0000-4000-8000-000000000021'::uuid,
       i.id, 3.0, now()
  FROM catalog.items i
 WHERE lower(btrim(i.stock_code)) = lower('KRB9M')
   AND EXISTS (SELECT 1 FROM catalog.product_variants pv
                WHERE pv.id = '72000000-0000-4000-8000-000000000021'::uuid);


-- -------------------------------------------------------------------------
-- 7 · GÖRSEL
-- -------------------------------------------------------------------------
-- source = 'url': kullanıcının yapıştırdığı adres, olduğu gibi duruyor.
-- Masaüstü bu adresi indirip satırda gösteriyor, o yüzden adres herkese açık
-- ve kalıcı olmalı. picsum.photos tohum (`seed`) ile çağrıldığında hep aynı
-- görseli döndürüyor; ürün görseli değil ama yer tutuyor.
--
-- Tek görsel var ve o VİTRİN görselidir (position = 1).

INSERT INTO catalog.product_images
    (id, seller_id, product_id, position, source, original_url,
     content_type, created_at, updated_at)
SELECT '73000000-0000-4000-8000-000000000021'::uuid,
       p.seller_id, p.id, 1, 'url',
       'https://picsum.photos/seed/korbell/600',
       'image/jpeg', now(), now()
  FROM catalog.products p
 WHERE p.id = '71000000-0000-4000-8000-000000000021'::uuid;


-- -------------------------------------------------------------------------
-- 8 · İLAN YOK
-- -------------------------------------------------------------------------
-- listing.channel_publications ve listing.product_dispatches tablolarına
-- BİLEREK hiçbir satır yazılmıyor. Bu dosyanın varlık sebebi o boşluk.
--
-- Aşağıdaki iki sorgu bir şey yazmıyor, yalnız doğruluyor: ikisi de 0
-- dönmeli. 0 dönmüyorsa satırlar başka bir yerden gelmiştir.
SELECT count(*) AS bu_urune_ait_ilan_sayisi
  FROM listing.channel_publications
 WHERE product_id = '71000000-0000-4000-8000-000000000021'::uuid;

SELECT count(*) AS bu_urune_ait_gonderim_isi_sayisi
  FROM listing.product_dispatches
 WHERE product_id = '71000000-0000-4000-8000-000000000021'::uuid;

COMMIT;

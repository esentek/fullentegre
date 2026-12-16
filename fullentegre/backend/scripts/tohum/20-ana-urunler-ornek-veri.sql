-- =========================================================================
-- TOHUM VERİSİ · "Ana Ürünler" ekranı için örnek ürün, varyant ve ilan
-- =========================================================================
--
-- NE İÇİN VAR
--
-- Masaüstündeki "Ana Ürünler" ekranı tasarlanırken boş veritabanında
-- çalışmıyor: ürün satırı, varyant kutuları, görsel ve kanal başına ilan
-- rozetleri ancak gerçek kayıt varken çiziliyor. Bu dosya o kayıtları
-- GELİŞTİRME veritabanına koyuyor. Üretimde çalıştırılmıyor.
--
-- İçinde üç ürün var:
--   1) tek varyantlı  — Sleepy Bahar Kokulu Islak Mendil 30'lu Cep Boy
--   2) iki varyantlı  — Bebek Bezi Kovası Uyumlu Yedek Çöp Poşeti 9 Metre
--   3) iki varyantlı  — Sleepy Sensitive Islak Mendil 120'li 3'lü Paket
-- ve bu ürünlerin iki satıcı × dört pazaryeri kırılımında ilan satırları.
--
-- ÜÇÜNCÜ ÜRÜN STATÜ ÇEŞİTLİLİĞİ İÇİN VAR. İlk iki ürünün varyant × satıcı
-- × kanal kırılımı 24 hücre veriyor; Trendyol'un tek başına dokuz ayrı
-- durumu olduğu için (satışta, onay bekleyen, revize gereken, tükenen,
-- fiyatı girilmesi gereken, bu ikisinin kesişimi, arşivde, kilitli, marka
-- ihlali) o dokuz durum altı Trendyol hücresine sığmıyordu. Üçüncü ürün
-- kalan üç durumu taşıyor.
--
--
-- NEDEN PAZARYERİNE HİÇBİR İSTEK GİTMİYOR
--
-- Bir ürünün gerçekten pazaryerine gönderilmesi `listing.product_dispatches`
-- tablosuna düşen bir GÖNDERİM İŞİ ile başlıyor. Arka plandaki gönderim
-- işçisi o tabloyu düzenli aralıkla tarıyor, `bekliyor` durumundaki her
-- satırı alıp pazaryerinin kendi servisine istek atıyor.
--
-- BU DOSYA O TABLOYA HİÇ DOKUNMUYOR. Ne satır ekliyor, ne siliyor, ne de
-- güncelliyor. Yazdığı yerler yalnızca:
--
--   catalog.product_categories     ürün kategorisi (ekrandaki süzgeç)
--   catalog.products               ürün başlığı, marka, kaynak kategori
--   catalog.product_variants       barkod, satıcı kodu, fiyat, stok, etiket
--   catalog.product_items          varyantın bağlı olduğu kalem (ADR-0043)
--   catalog.product_images         görsel adresleri
--   listing.channel_publications   ilanın pazaryerindeki hâli
--
-- `listing.channel_publications` TÜRETİLMİŞ BİR DEFTER: ilanın pazaryerinde
-- hangi kimlikle, hangi statüyle durduğunu SAKLIYOR. Oraya satır yazmak
-- pazaryerinde bir şey yaratmıyor; yalnızca "bu ilan orada şöyle duruyor"
-- demek. Gönderimi tetikleyen tek tablo `product_dispatches` ve o tabloya
-- bu dosyadan tek bir satır bile girmiyor.
--
--
-- MUTABAKAT DÖNGÜSÜ HAKKINDA UYARI
--
-- Arka planda ikinci bir işçi daha var: mutabakat döngüsü, ilanların ham
-- statüsünü pazaryerine SORARAK tazeliyor (ADR-0054 §2). Bu bir OKUMA;
-- pazaryerinde hiçbir şey değiştirmiyor. Ama buradaki barkodlar uydurma
-- olduğu için pazaryeri "ilan bulunamadı" diyecek ve döngü aşağıda yazılan
-- statüleri boşaltacak.
--
-- O yüzden ilan satırları şöyle yazılıyor:
--   created_at          45 gün öncesi  → mutabakat aralığı 24 saate düşüyor
--   external_status_at  şimdi          → sıradaki sorgu 24 saat sonra
--
-- Yani ekran tasarımı için en az bir günlük pencere var. Statüler
-- boşaldıysa bu dosya yeniden çalıştırılır.
--
--
-- YENİDEN ÇALIŞTIRILABİLİR
--
-- Dosya önce kendi eklediklerini siliyor. Ürün silinince varyant, kalem
-- bağı, görsel ve ilan satırları yabancı anahtar üzerinden birlikte
-- gidiyor; ayrıca silmeye gerek yok. BAŞKA KULLANICININ ÜRÜNLERİNE
-- DOKUNULMUYOR: silme yalnız bu dosyanın kendi sabit kimliklerini ve
-- tasarım sırasında açılmış `ewrewrwrewr` başlıklı deneme ürününü
-- kapsıyor.
--
--
-- KİMLİK BİLGİSİ YOK
--
-- Dosyada şifre, API anahtarı ya da jeton bulunmuyor. Satıcı ve kalem
-- kimlikleri elle yazılmıyor, veritabanından adıyla okunuyor.
--
--
-- ÇALIŞTIRMA
--
--   docker exec -i fullentegre-postgres-1 \
--     psql -U fullentegre -d fullentegre \
--     < fullentegre/backend/scripts/tohum/20-ana-urunler-ornek-veri.sql
--
-- =========================================================================

BEGIN;

-- -------------------------------------------------------------------------
-- 1 · TEMİZLİK
-- -------------------------------------------------------------------------
-- Deneme ürünü: tasarım sırasında klavyeye basılarak açılmış kayıt.
-- Yalnız bu başlık siliniyor.
DELETE FROM catalog.products
 WHERE title = 'ewrewrwrewr';

-- Bu dosyanın önceki çalıştırmada eklediği ürünler. Sabit kimlikle
-- silindiği için başka hiçbir ürüne dokunmuyor.
DELETE FROM catalog.products
 WHERE id IN ('71000000-0000-4000-8000-000000000001'::uuid,
              '71000000-0000-4000-8000-000000000002'::uuid,
              '71000000-0000-4000-8000-000000000003'::uuid);

-- Kategoriler en sona siliniyor: ürün onlara bakıyordu.
DELETE FROM catalog.product_categories
 WHERE id IN ('70000000-0000-4000-8000-000000000002'::uuid,
              '70000000-0000-4000-8000-000000000003'::uuid,
              '70000000-0000-4000-8000-000000000001'::uuid);


-- -------------------------------------------------------------------------
-- 2 · KATEGORİ AĞACI
-- -------------------------------------------------------------------------
-- Geliştirme veritabanında hiç ürün kategorisi yoktu; ekrandaki kategori
-- sütunu ve süzgeci boş kalıyordu. Üç satırlık küçük bir ağaç açılıyor.
--
-- `NOT EXISTS` koşulu: kullanıcı aynı adla bir kategori açmışsa bu dosya
-- onun üzerine yazmıyor, kendi satırını da eklemiyor — var olanı
-- kullanıyor. Kategori adı (satıcı, üst kategori) içinde tekil.

INSERT INTO catalog.product_categories (id, seller_id, name, parent_id)
SELECT '70000000-0000-4000-8000-000000000001'::uuid,
       f.id, 'Süpermarket', NULL
  FROM partners.business_partners f
 WHERE f.role = 'owner'
   AND NOT EXISTS (
       SELECT 1 FROM catalog.product_categories c
        WHERE c.seller_id = f.id
          AND c.parent_id IS NULL
          AND lower(c.name) = lower('Süpermarket'));

INSERT INTO catalog.product_categories (id, seller_id, name, parent_id)
SELECT '70000000-0000-4000-8000-000000000002'::uuid,
       ust.seller_id, 'Islak Mendil', ust.id
  FROM catalog.product_categories ust
 WHERE ust.parent_id IS NULL
   AND lower(ust.name) = lower('Süpermarket')
   AND NOT EXISTS (
       SELECT 1 FROM catalog.product_categories c
        WHERE c.parent_id = ust.id
          AND lower(c.name) = lower('Islak Mendil'));

INSERT INTO catalog.product_categories (id, seller_id, name, parent_id)
SELECT '70000000-0000-4000-8000-000000000003'::uuid,
       ust.seller_id, 'Çöp Torbası', ust.id
  FROM catalog.product_categories ust
 WHERE ust.parent_id IS NULL
   AND lower(ust.name) = lower('Süpermarket')
   AND NOT EXISTS (
       SELECT 1 FROM catalog.product_categories c
        WHERE c.parent_id = ust.id
          AND lower(c.name) = lower('Çöp Torbası'));


-- -------------------------------------------------------------------------
-- 3 · ÜRÜNLER
-- -------------------------------------------------------------------------
-- seller_id   = FİRMA (owner rolündeki iş ortağı). Katalog firmanın
--               (ADR-0048 §1): hangi kurulumun kaydı olduğunu söylüyor.
-- owner_partner_id = MALIN SAHİBİ. Burada ikisi de firma: ürünler firmanın
--               kendi malı, başkası listeletmiyor.
-- source_category_* = Trendyol ağacındaki uç kategori (ADR-0044). Ürünün
--               diğer pazaryerlerindeki kategorisi bundan türüyor.
-- group_code  = kanalda varyantları tek ilan kartında toplayan anahtar.

INSERT INTO catalog.products
    (id, seller_id, owner_partner_id, title, description, brand_id,
     category_id, group_code, system_code,
     source_category_marketplace, source_category_external_id,
     created_at, updated_at)
SELECT '71000000-0000-4000-8000-000000000001'::uuid,
       f.id,
       f.id,
       'Sleepy Bahar Kokulu Islak Mendil 30''lu Cep Boy',
       'Cep boy ambalajda 30 yaprak islak mendil. Bahar kokulu, '
       || 'alkolsüz, dermatolojik olarak test edilmiş. Kapaklı '
       || 'ambalaj mendilin kurumasını önlüyor.',
       (SELECT b.id FROM catalog.brands b WHERE b.name = 'Sleepy'),
       (SELECT c.id FROM catalog.product_categories c
         WHERE c.seller_id = f.id AND lower(c.name) = lower('Islak Mendil')
         LIMIT 1),
       'SLPYWET030',
       'SLPY-30',
       'trendyol',
       '1001',                       -- Süpermarket > ... > Bebek Islak Mendil
       now() - interval '45 days',
       now() - interval '45 days'
  FROM partners.business_partners f
 WHERE f.role = 'owner';

INSERT INTO catalog.products
    (id, seller_id, owner_partner_id, title, description, brand_id,
     category_id, group_code, system_code,
     source_category_marketplace, source_category_external_id,
     created_at, updated_at)
SELECT '71000000-0000-4000-8000-000000000002'::uuid,
       f.id,
       f.id,
       'Bebek Bezi Kovası Uyumlu Yedek Çöp Poşeti 9 Metre',
       'Bebek bezi kovaları için büzgülü yedek poşet rulosu. 9 metre '
       || 'uzunluk, yaklaşık 500 bebek bezi kapasitesi. Kovanızın '
       || 'markasına uygun yedeği varyant listesinden seçin.',
       (SELECT b.id FROM catalog.brands b WHERE b.name = 'Yerli Çöp Poşeti'),
       (SELECT c.id FROM catalog.product_categories c
         WHERE c.seller_id = f.id AND lower(c.name) = lower('Çöp Torbası')
         LIMIT 1),
       'COPPOSET9M',
       'COP-9M',
       'trendyol',
       '1474',                       -- Süpermarket > ... > Çöp Torbası
       now() - interval '45 days',
       now() - interval '45 days'
  FROM partners.business_partners f
 WHERE f.role = 'owner';

-- ÜÇÜNCÜ ÜRÜN: Trendyol'un arşiv, kilit, marka ihlali ve "stok 0 + fiyat
-- 0" kesişimi durumlarını taşıyor. Birinci ürünle aynı kategoride ve aynı
-- markada; ekranda ayrı bir ürün satırı olarak çiziliyor.
INSERT INTO catalog.products
    (id, seller_id, owner_partner_id, title, description, brand_id,
     category_id, group_code, system_code,
     source_category_marketplace, source_category_external_id,
     created_at, updated_at)
SELECT '71000000-0000-4000-8000-000000000003'::uuid,
       f.id,
       f.id,
       'Sleepy Sensitive Islak Mendil 120''li 3''lü Paket',
       'Hassas ciltler için parfümsüz islak mendil. Paket başına 120 '
       || 'yaprak, üçlü koli. Kapaklı ambalaj.',
       (SELECT b.id FROM catalog.brands b WHERE b.name = 'Sleepy'),
       (SELECT c.id FROM catalog.product_categories c
         WHERE c.seller_id = f.id AND lower(c.name) = lower('Islak Mendil')
         LIMIT 1),
       'SLPYSNS120',
       'SLPY-120',
       'trendyol',
       '1001',                       -- Süpermarket > ... > Bebek Islak Mendil
       now() - interval '45 days',
       now() - interval '45 days'
  FROM partners.business_partners f
 WHERE f.role = 'owner';


-- -------------------------------------------------------------------------
-- 4 · VARYANTLAR
-- -------------------------------------------------------------------------
-- Varyantsız ürün yok, tek varyantlı ürün var: birinci ürünün tek
-- varyantı, ikincisinin iki varyantı var.
--
-- label = KULLANICININ KENDİ ETİKETİ (ADR-0049). Hiçbir pazaryerine
-- gitmiyor; varyantı ekranda ayırt etmeye yarıyor.
--
-- stock = pazaryerine açılan miktar, ELLE girilen sayı (ADR-0050).
-- Kalem defterindeki fiziksel bakiyeden bilerek farklı olabiliyor.

INSERT INTO catalog.product_variants
    (id, seller_id, product_id, position, label, barcode, merchant_sku,
     list_price, sale_price, vat_rate, dimensional_weight, stock,
     created_at, updated_at)
SELECT v.id::uuid, p.seller_id, p.id, v.position, v.label, v.barcode,
       v.merchant_sku, v.list_price, v.sale_price, v.vat_rate,
       v.dimensional_weight, v.stock,
       now() - interval '45 days', now() - interval '45 days'
  FROM catalog.products p
  JOIN (VALUES
        ('72000000-0000-4000-8000-000000000001',
         '71000000-0000-4000-8000-000000000001',
         1, '30 Yaprak / Cep Boy',
         '8690632001231', 'SLPY-WET-30',
         74.90, 59.90, 20.00, 0.50, 24),

        ('72000000-0000-4000-8000-000000000002',
         '71000000-0000-4000-8000-000000000002',
         1, 'Korbell Uyumlu / 9 Metre',
         '8681234500017', 'KRBL-COP-9M',
         189.90, 149.90, 20.00, 1.20, 120),

        ('72000000-0000-4000-8000-000000000003',
         '71000000-0000-4000-8000-000000000002',
         2, 'Tommee Tippee Uyumlu / 9 Metre',
         '8681234500024', 'TTIP-COP-9M27',
         179.90, 139.90, 20.00, 1.10, 80),

        ('72000000-0000-4000-8000-000000000004',
         '71000000-0000-4000-8000-000000000003',
         1, '120 Yaprak / Tekli Paket',
         '8690632001248', 'SLPY-SNS-120',
         119.90, 94.90, 20.00, 0.90, 36),

        ('72000000-0000-4000-8000-000000000005',
         '71000000-0000-4000-8000-000000000003',
         2, '3 x 120 Yaprak / Avantaj Koli',
         '8690632001255', 'SLPY-SNS-360',
         319.90, 259.90, 20.00, 2.40, 18)
       ) AS v(id, product_id, position, label, barcode, merchant_sku,
              list_price, sale_price, vat_rate, dimensional_weight, stock)
    ON v.product_id::uuid = p.id;


-- -------------------------------------------------------------------------
-- 5 · VARYANT ↔ KALEM BAĞI
-- -------------------------------------------------------------------------
-- Ürünün stoğu bağlı kalemin defterinden okunuyor (ADR-0043); bağ
-- varyantta duruyor (ADR-0049). Kalemler elle UUID ile değil, STOK KODUYLA
-- bulunuyor — kimlikler kurulumdan kuruluma değişiyor.
--
-- Kalem bulunamazsa satır eklenmiyor ve dosya düşmüyor: ürün kalemsiz
-- kalıyor, ekran yine çiziliyor.
--
-- ÜÇÜNCÜ ÜRÜNÜN KALEM BAĞI BİLEREK YOK: o ürün statü çeşitliliği için var
-- ve kalemsiz ürün de geçerli bir durum. Ekranın kalem kolonunu boş
-- gösterdiği hâli de görünsün.

INSERT INTO catalog.product_items
    (id, seller_id, variant_id, item_id, quantity, created_at)
SELECT b.id::uuid, i.seller_id, b.variant_id::uuid, i.id, b.quantity,
       now() - interval '45 days'
  FROM (VALUES
        ('74000000-0000-4000-8000-000000000001',
         '72000000-0000-4000-8000-000000000001', 'ssss',   1.0),
        ('74000000-0000-4000-8000-000000000002',
         '72000000-0000-4000-8000-000000000002', 'KRB9M',  1.0),
        ('74000000-0000-4000-8000-000000000003',
         '72000000-0000-4000-8000-000000000003', 'TT9M27', 1.0)
       ) AS b(id, variant_id, stock_code, quantity)
  JOIN catalog.items i
    ON lower(btrim(i.stock_code)) = lower(b.stock_code)
 WHERE EXISTS (SELECT 1 FROM catalog.product_variants pv
                WHERE pv.id = b.variant_id::uuid);


-- -------------------------------------------------------------------------
-- 6 · GÖRSELLER
-- -------------------------------------------------------------------------
-- source = 'url': kullanıcının yapıştırdığı adres, olduğu gibi duruyor.
-- Masaüstü bu adresi indirip satırda gösteriyor, o yüzden adres herkese
-- açık ve kalıcı olmalı. picsum.photos tohum (`seed`) ile çağrıldığında
-- hep aynı görseli döndürüyor; ürün görseli değil ama yer tutuyor.
--
-- İlk görsel VİTRİN görselidir (position = 1).

INSERT INTO catalog.product_images
    (id, seller_id, product_id, position, source, original_url,
     content_type, created_at, updated_at)
SELECT g.id::uuid, p.seller_id, p.id, g.position, 'url', g.original_url,
       'image/jpeg', now() - interval '45 days', now() - interval '45 days'
  FROM catalog.products p
  JOIN (VALUES
        ('73000000-0000-4000-8000-000000000001',
         '71000000-0000-4000-8000-000000000001', 1,
         'https://picsum.photos/seed/islakmendil/600'),
        ('73000000-0000-4000-8000-000000000002',
         '71000000-0000-4000-8000-000000000001', 2,
         'https://picsum.photos/seed/mendilkutusu/600'),
        ('73000000-0000-4000-8000-000000000003',
         '71000000-0000-4000-8000-000000000002', 1,
         'https://picsum.photos/seed/copposeti/600'),
        ('73000000-0000-4000-8000-000000000004',
         '71000000-0000-4000-8000-000000000002', 2,
         'https://picsum.photos/seed/bezkovasi/600'),
        ('73000000-0000-4000-8000-000000000005',
         '71000000-0000-4000-8000-000000000003', 1,
         'https://picsum.photos/seed/sensitivemendil/600'),
        ('73000000-0000-4000-8000-000000000006',
         '71000000-0000-4000-8000-000000000003', 2,
         'https://picsum.photos/seed/mendilkoli/600')
       ) AS g(id, product_id, position, original_url)
    ON g.product_id::uuid = p.id;


-- -------------------------------------------------------------------------
-- 7 · İLANLAR  ·  listing.channel_publications
-- -------------------------------------------------------------------------
-- KURGU: üç ürün de tekil ürün formundan pazaryerlerine gönderilmiş, iki
-- ayrı satıcı hesabı adına. Başlık bütün kanallarda aynı (hepsine aynı
-- üründen gitti); ayrışan şey satıcı kodu, pazaryeri kimliği, stok, fiyat
-- ve statü.
--
-- listing_title = PAZARYERİNDEKİ İLANIN BAŞLIĞI, bizim gönderdiğimiz
-- değil (ADR-0054 §1). Gerçekte mutabakat döngüsü dolduruyor: ilanın
-- durumu sorulurken başlık o cevapta geliyor (Trendyol `title`, n11
-- `title`, Hepsiburada `productName`, Pazarama `name`). Tohumda o turu
-- beklemeden yazılıyor, yoksa ekrandaki "İLAN BAŞLIĞI" kolonu boş
-- çiziliyor.
--
-- seller_id          = FİRMA. Kayıt sahipliği buna dayanıyor (ADR-0036):
--                      hiçbir sorgu yalnız ürün kimliğiyle çalışmıyor.
-- target_partner_id  = İLANIN DURDUĞU SATICI hesabının sahibi (ADR-0048).
--                      Aynı varyant iki satıcıda iki AYRI ilan: iki ayrı
--                      pazaryeri kimliği, iki ayrı statü.
--
-- external_status = PAZARYERİNİN KENDİ KELİMESİ, ÇEVRİLMİYOR (ADR-0054 §1).
-- Ekrandaki işlemler menüsü bu değere bakarak çiziliyor; izin matrisinde
-- geçmeyen bir metin yazılırsa menü "tanımadığımız durum" deyip bütün
-- işlemleri kapatıyor.
--
-- DEĞERLERİN HEPSİ PAZARYERİNİN GERÇEK API DEĞERİ. Kaynak:
-- docs/04-api/api_dokumantasyonlari/pazaryeri_statu_islemleri.md. Her
-- satırın hangi bölümden geldiği aşağıda yazıyor.
--
--   trendyol     onSale            §1 · onaylı + onSale=true
--                approved          §1 · onaylı + onSale=false (üç kova)
--                pendingApproval   §1 · GET …/products/unapproved status
--                rejected          §1 · aynı uç, ikinci status değeri
--                archived          §1 · variants[].archived
--                locked            §1 · variants[].locked
--                blacklisted       §1 · variants[].blacklisted
--   hepsiburada  MATCHED           §2 · katalog ekseni productStatus
--                WAITING           §2 · aynı eksen
--                MISSING_INFO      §2 · aynı eksen
--                IsSalable         §2 · LISTING ekseni, bayrağın adı
--                IsLocked          §2 · aynı eksen
--                (boş)             §2 · adsız kova, aşağıdaki nota bak
--   n11          Active            §3 · GET /ms/product-query status
--                Suspended         §3 · aynı alan
--                InCatalogApproval §3 · aynı alan
--                CatalogRejected   §3 · aynı alan
--   pazarama     Onaylandı         §4 · stateDescription (belgeli tek değer)
--                Onay Bekliyor     §4 · onaysız listedeki kalan
--
-- İKİ EKSEN KARIŞTIRILMIYOR. Ham statü pazaryerinin kelimesi ve izin
-- matrisinin anahtarı; üst kova ile alt durum BİZİM sınıflandırmamız ve
-- çoğu pazaryerinde ham statüden değil STOK/FİYAT SAYISINDAN türüyor. Bu
-- yüzden aşağıdaki satırların stok ve fiyat değerleri de bilerek
-- seçilmiş: aynı `approved` statüsü stoğa ve fiyata göre üç ayrı alt
-- duruma düşüyor.
--
-- HEPSİBURADA'NIN BOŞ STATÜSÜ: Hepsiburada "tükendi" ve "satışa kapalı"
-- için metin statü DÖNDÜRMÜYOR, yalnız `IsSalable=false` bayrağı ve
-- `availableStock` sayısı veriyor. Ad uydurmak ADR-0054 §1'e aykırı
-- olduğu için o satırda ham statü BOŞ; kova stok sayısından türüyor.
-- `external_status_at` dolu olduğu için "hiç okunmamış ilan" ile
-- karışmıyor.
--
-- last_error = PAZARYERİNİN KENDİ RET / DURDURMA METNİ, HAM (ADR-0054
-- §4). Çevrilmiyor ve koda sınıflandırılmıyor. Aşağıdaki metinler
-- pazaryerinin yazacağı türden: Trendyol'un `rejectReason` +
-- `rejectReasonDetail` çifti serbest Türkçe metin ve bir üründe birden
-- fazla olabiliyor (ayırıcı " · "), Hepsiburada'nın `LockReasons[]`
-- KODLU (dört pazaryeri içinde kodlu sebep yalnız orada), Pazarama'nın
-- `waitingApproveExp` tek serbest metin. Sebep alanı OLMAYAN durumlarda
-- (tükendi, fiyatı girilmesi gereken) kolon boş; eksiğin ne olduğunu
-- sunucu kendi cümlesiyle yazıyor.
--
-- ÇEŞİTLİLİK BİLEREK: yirmi beş satır, üst kovanın üçünü de ve alt
-- durumun yedisini de gösteriyor. Ayrıca bazı hücreler BİLEREK BOŞ —
-- ikinci ürünün ikinci varyantının F&Y Teknoloji'de yalnız Trendyol
-- ilanı var, üçüncü ürünün hiç Pazarama ilanı yok. Ekran "bu varyant
-- oraya gitmemiş" diyebilsin diye.

CREATE TEMP TABLE tohum_ilan ON COMMIT DROP AS
SELECT gen_random_uuid()                      AS id,
       f.id                                   AS seller_id,
       s.product_id::uuid                     AS product_id,
       s.variant_id::uuid                     AS variant_id,
       s.channel::varchar                     AS channel,
       bp.id                                  AS target_partner_id,
       s.barcode::varchar                     AS barcode,
       s.merchant_sku::varchar                AS merchant_sku,
       s.list_price::numeric(18, 4)           AS list_price,
       s.sale_price::numeric(18, 4)           AS sale_price,
       s.stock::int                           AS stock,
       20.00::numeric(5, 2)                   AS vat_rate,
       s.external_id::varchar                 AS external_id,
       s.external_status::varchar             AS external_status,
       s.last_error::varchar                  AS last_error,
       b.listing_title::varchar               AS listing_title,
       now()                                  AS external_status_at,
       (now() - interval '45 days')           AS created_at,
       now()                                  AS updated_at
  FROM (VALUES
        -- ── TRENDYOL · dokuz ham statünün hepsi ───────────────────────
        --
        -- Trendyol tek başına en zengin kırılıma sahip: üç üst kovanın
        -- üçü de, yedi alt durumun altısı burada görünüyor.

        -- Satışta (aktif). Stok ve fiyat dolu.
        ('71000000-0000-4000-8000-000000000001',
         '72000000-0000-4000-8000-000000000001', 'trendyol',
         'Yazan Teknoloji', '8690632001231', 'SLPY-WET-30-TY',
         74.90, 59.90, 24, '812773401', 'onSale', ''),

        -- Onay bekleyen. Trendyol bu statüde stok ve fiyat kabul
        -- etmiyor; sebep alanı da yok.
        ('71000000-0000-4000-8000-000000000001',
         '72000000-0000-4000-8000-000000000001', 'trendyol',
         'F&Y Teknoloji', '8690632001231', 'SLPY-WET-30-TY',
         74.90, 59.90, 24, '812773488', 'pendingApproval', ''),

        -- Revize gereken. `rejectReasonDetails[]` LİSTE döndürüyor:
        -- bir üründe birden fazla sebep olabiliyor, kodsuz ve serbest
        -- Türkçe metin. Ayırıcı sunucunun kullandığı " · ".
        ('71000000-0000-4000-8000-000000000002',
         '72000000-0000-4000-8000-000000000002', 'trendyol',
         'Yazan Teknoloji', '8681234500017', 'KRBL-COP-9M-TY',
         189.90, 149.90, 120, '812773512', 'rejected',
         'Hatalı Marka Bilgisi · Ürün başlığında geçen marka ile '
         || 'seçilen marka aynı değil, marka bilgisini düzeltiniz. · '
         || 'Hatalı Görsel Linki · 2. görsel adresine erişilemedi, '
         || 'çalışan bir görsel adresi gönderiniz.'),

        -- Tükenen. Ham statü `approved`, alt durumu STOK SAYISI
        -- veriyor. Sebep alanı yok: eksiğin ne olduğunu sunucu kendi
        -- cümlesiyle yazıyor.
        ('71000000-0000-4000-8000-000000000002',
         '72000000-0000-4000-8000-000000000002', 'trendyol',
         'F&Y Teknoloji', '8681234500017', 'KRBL-COP-9M-TY',
         189.90, 149.90, 0, '812773590', 'approved', ''),

        -- Fiyatı girilmesi gereken. AYNI ham statü, bu kez satış
        -- fiyatı sıfır.
        ('71000000-0000-4000-8000-000000000002',
         '72000000-0000-4000-8000-000000000003', 'trendyol',
         'Yazan Teknoloji', '8681234500024', 'TTIP-COP-9M27-TY',
         179.90, 0.00, 80, '812773513', 'approved', ''),

        -- Satışa kapalı. AYNI ham statü, stok ve fiyat dolu: Trendyol
        -- ürünü satıştan almış ama sebebini ayrı bir alanda
        -- söylemiyor.
        ('71000000-0000-4000-8000-000000000002',
         '72000000-0000-4000-8000-000000000003', 'trendyol',
         'F&Y Teknoloji', '8681234500024', 'TTIP-COP-9M27-TY',
         179.90, 139.90, 80, '812773611', 'approved', ''),

        -- Arşivde. Stok ve fiyat yazmak arşivden çıkarmıyor; önce
        -- arşivden çıkarılması gerekiyor. `archivedDate` var, sebep
        -- metni yok.
        ('71000000-0000-4000-8000-000000000003',
         '72000000-0000-4000-8000-000000000004', 'trendyol',
         'Yazan Teknoloji', '8690632001248', 'SLPY-SNS-120-TY',
         119.90, 94.90, 36, '812774020', 'archived', ''),

        -- Kilitli. `lockReason` TEK metin, kodsuz. Resmi sebepler:
        -- düşük/yüksek fiyat, kritik fiyat hatası, tedarik edememe.
        ('71000000-0000-4000-8000-000000000003',
         '72000000-0000-4000-8000-000000000004', 'trendyol',
         'F&Y Teknoloji', '8690632001248', 'SLPY-SNS-120-TY',
         119.90, 94.90, 36, '812774021', 'locked',
         'Ürün satış fiyatı kritik fiyat seviyesinin altında kaldığı '
         || 'için ürün kilitlendi.'),

        -- Marka ihlali (kara liste). Kilit DEĞİL: kilit açma işlemi
        -- bunu çözmüyor.
        ('71000000-0000-4000-8000-000000000003',
         '72000000-0000-4000-8000-000000000005', 'trendyol',
         'Yazan Teknoloji', '8690632001255', 'SLPY-SNS-360-TY',
         319.90, 259.90, 18, '812774030', 'blacklisted',
         'Marka ihlali nedeniyle ürün satıştan kaldırıldı. '
         || 'Orijinallik belgesi Satıcı Paneli üzerinden '
         || 'yüklenmelidir.'),

        -- TÜKENEN × FİYATI GİRİLMESİ GEREKEN KESİŞİMİ: stok 0 ve
        -- fiyat 0 birden. Trendyol paneli bu ürünü iki kovada birden
        -- sayıyor; bizim ekranda alt durum TEK olmak zorunda ve
        -- `tukendi` seçiliyor — fiyatı stoksuz yazmak ürünü satışa
        -- döndürmüyor. Sebep metni iki eksiği de söylüyor, iki kutu
        -- birden açık kalıyor.
        ('71000000-0000-4000-8000-000000000003',
         '72000000-0000-4000-8000-000000000005', 'trendyol',
         'F&Y Teknoloji', '8690632001255', 'SLPY-SNS-360-TY',
         319.90, 0.00, 0, '812774031', 'approved', ''),

        -- ── HEPSİBURADA · iki eksen birden ───────────────────────────
        --
        -- Katalog ekseni (`productStatus`) ürünün katalog sürecini,
        -- listing ekseni (`IsSalable` · `IsLocked`) doğmuş ilanın
        -- durumunu anlatıyor. İkisi birbirinin devamı değil.

        -- Katalog ekseni · Satışa Hazır.
        ('71000000-0000-4000-8000-000000000001',
         '72000000-0000-4000-8000-000000000001', 'hepsiburada',
         'Yazan Teknoloji', '8690632001231', 'HBCV00000QRS12',
         74.90, 59.90, 24, 'HBCV00000QRS12', 'MATCHED', ''),

        -- Katalog ekseni · İncelenecek. Yalnız silme açık.
        ('71000000-0000-4000-8000-000000000001',
         '72000000-0000-4000-8000-000000000001', 'hepsiburada',
         'F&Y Teknoloji', '8690632001231', 'HBCV00000QRS77',
         74.90, 59.90, 24, 'HBCV00000QRS77', 'WAITING', ''),

        -- Listing ekseni · Satışta. Ham statü BAYRAĞIN ADI: panelin
        -- Türkçe kelimesini ham statü diye saklamak kendi kelimemizi
        -- uydurmak olurdu.
        ('71000000-0000-4000-8000-000000000002',
         '72000000-0000-4000-8000-000000000002', 'hepsiburada',
         'Yazan Teknoloji', '8681234500017', 'HBCV00000TUV34',
         189.90, 149.90, 120, 'HBCV00000TUV34', 'IsSalable', ''),

        -- Listing ekseni · ADSIZ KOVA. Hepsiburada tükenen ilan için
        -- metin statü döndürmüyor; ham statü boş, kova stok
        -- sayısından türüyor.
        ('71000000-0000-4000-8000-000000000002',
         '72000000-0000-4000-8000-000000000002', 'hepsiburada',
         'F&Y Teknoloji', '8681234500017', 'HBCV00000TUV99',
         189.90, 149.90, 0, 'HBCV00000TUV99', '', ''),

        -- Katalog ekseni · Eksik Bilgi. `validationResults[]` hangi
        -- özniteliğin eksik olduğunu söylüyor.
        ('71000000-0000-4000-8000-000000000002',
         '72000000-0000-4000-8000-000000000003', 'hepsiburada',
         'Yazan Teknoloji', '8681234500024', 'HBCV00000TUV35',
         179.90, 139.90, 80, 'HBCV00000TUV35', 'MISSING_INFO',
         'Zorunlu ürün özellikleri eksik: garanti süresi, menşei.'),

        -- Listing ekseni · Kilitli. `LockReasons[]` DÖRT PAZARYERİ
        -- İÇİNDE TEK KODLU SEBEP; olduğu gibi saklanıyor, Türkçeye
        -- çevrilmiyor.
        ('71000000-0000-4000-8000-000000000003',
         '72000000-0000-4000-8000-000000000004', 'hepsiburada',
         'Yazan Teknoloji', '8690632001248', 'HBCV00000WXY41',
         119.90, 94.90, 36, 'HBCV00000WXY41', 'IsLocked',
         'PriceIsLessThanThreshold'),

        -- ── N11 · onay ekseni + satış ekseni ─────────────────────────

        -- Satışta: `Active` + stok dolu.
        ('71000000-0000-4000-8000-000000000001',
         '72000000-0000-4000-8000-000000000001', 'n11',
         'Yazan Teknoloji', '8690632001231', 'SLPY-WET-30-N11',
         74.90, 59.90, 24, '4412890017', 'Active', ''),

        -- Satışta olmayan: `Suspended`. Pasife almak n11'de bu
        -- statüyü göndermek demek; arşiv ve kilit yok.
        ('71000000-0000-4000-8000-000000000001',
         '72000000-0000-4000-8000-000000000001', 'n11',
         'F&Y Teknoloji', '8690632001231', 'SLPY-WET-30-N11',
         74.90, 59.90, 24, '4412890099', 'Suspended', ''),

        -- Tükenen: `saleStatus = Out_Of_Stock`. HAM STATÜ
        -- DEĞİŞMİYOR, ürün hâlâ `Active`; alt durum ikinci eksenden
        -- (stok sayısından) türüyor ve izinler `Active`in kalıyor.
        ('71000000-0000-4000-8000-000000000002',
         '72000000-0000-4000-8000-000000000002', 'n11',
         'Yazan Teknoloji', '8681234500017', 'KRBL-COP-9M-N11',
         189.90, 149.90, 0, '4412890121', 'Active', ''),

        -- Katalog onayı bekleyen.
        ('71000000-0000-4000-8000-000000000002',
         '72000000-0000-4000-8000-000000000003', 'n11',
         'Yazan Teknoloji', '8681234500024', 'TTIP-COP-9M27-N11',
         179.90, 139.90, 80, '4412890122', 'InCatalogApproval', ''),

        -- Katalogda reddedilen. SEBEP METNİ BOŞ BIRAKILDI: n11 bunu
        -- `rejectInfo` alanında döndürüyor ama alanın alt şeması
        -- belgelenmemiş (DOĞRULANMADI). Uydurma bir şema üzerinden
        -- metin yazmak yerine kolon boş duruyor.
        ('71000000-0000-4000-8000-000000000003',
         '72000000-0000-4000-8000-000000000005', 'n11',
         'Yazan Teknoloji', '8690632001255', 'SLPY-SNS-360-N11',
         319.90, 259.90, 18, '4412890140', 'CatalogRejected', ''),

        -- ── PAZARAMA · onaylı / onay bekleyen ────────────────────────

        -- Onay bekleyen. `waitingApproveExp` TEK serbest metin.
        -- Pazarama bu statüde fiyat ve stok güncellemesini
        -- reddediyor; ekranda kutular soluk çiziliyor.
        ('71000000-0000-4000-8000-000000000001',
         '72000000-0000-4000-8000-000000000001', 'pazarama',
         'Yazan Teknoloji', '8690632001231', 'SLPY-WET-30-PA',
         74.90, 59.90, 24, '1f8a6d2c-5b41-4e7a-9c08-7d2e4a16b903',
         'Onay Bekliyor',
         'Ürün görselleri ve kategori bilgisi kontrol ediliyor.'),

        -- Satıştaki ürün.
        ('71000000-0000-4000-8000-000000000002',
         '72000000-0000-4000-8000-000000000002', 'pazarama',
         'Yazan Teknoloji', '8681234500017', 'KRBL-COP-9M-PA',
         189.90, 149.90, 120, '3c6b92ad-71f4-48de-ae15-6b90c2f7118d',
         'Onaylandı', ''),

        -- Stoğu biten. Ham statü yine `Onaylandı`; kovayı
        -- `stockCount` veriyor.
        ('71000000-0000-4000-8000-000000000002',
         '72000000-0000-4000-8000-000000000003', 'pazarama',
         'Yazan Teknoloji', '8681234500024', 'TTIP-COP-9M27-PA',
         179.90, 139.90, 0, '9ad4e0c7-2f85-4b36-8e71-04c5d9a6213f',
         'Onaylandı', ''),

        -- İkinci satıcıda da satışta: aynı varyant iki satıcıda AYRI
        -- ilan, ayrı pazaryeri kimliği, ayrı stok (ADR-0048).
        ('71000000-0000-4000-8000-000000000002',
         '72000000-0000-4000-8000-000000000002', 'pazarama',
         'F&Y Teknoloji', '8681234500017', 'KRBL-COP-9M-PA',
         189.90, 149.90, 60, 'b70d4e19-8c32-4f57-a6d1-25e8c0b94a7f',
         'Onaylandı', '')

        -- BİLEREK BOŞ BIRAKILAN HÜCRELER:
        --   ürün 1 · F&Y Teknoloji · pazarama
        --   ürün 2 · varyant 2 · F&Y Teknoloji · hepsiburada, n11, pazarama
        --   ürün 3 · her iki varyant · pazarama
        --   ürün 3 · varyant 2 · hepsiburada
        -- Ekran "bu varyant oraya gitmemiş" diyebilsin diye.
       ) AS s(product_id, variant_id, channel, satici, barcode,
              merchant_sku, list_price, sale_price, stock,
              external_id, external_status, last_error)
  -- BAŞLIK VARYANT BAŞINA, SATIR BAŞINA DEĞİL: yirmi beş satırın
  -- hepsine aynı metni yazmak yerine varyant başına bir kez yazılıyor.
  -- Satır başına yazılsaydı aynı metin dört kanalda dört kez
  -- tekrarlanır ve biri değiştirilince ötekiler sessizce ayrışırdı.
  JOIN (VALUES
        ('72000000-0000-4000-8000-000000000001',
         'Sleepy Bahar Kokulu Islak Mendil 30''lu Cep Boy'),
        ('72000000-0000-4000-8000-000000000002',
         'Bebek Bezi Kovası Uyumlu Yedek Çöp Poşeti 9 Metre '
         || '- Korbell Uyumlu'),
        ('72000000-0000-4000-8000-000000000003',
         'Bebek Bezi Kovası Uyumlu Yedek Çöp Poşeti 9 Metre '
         || '- Tommee Tippee Uyumlu'),
        ('72000000-0000-4000-8000-000000000004',
         'Sleepy Sensitive Islak Mendil 120''li - Tekli Paket'),
        ('72000000-0000-4000-8000-000000000005',
         'Sleepy Sensitive Islak Mendil 120''li - 3''lü Avantaj Koli')
       ) AS b(variant_id, listing_title)
    ON b.variant_id = s.variant_id
  CROSS JOIN LATERAL (
       SELECT id FROM partners.business_partners
        WHERE role = 'owner') AS f
  JOIN partners.business_partners bp
    ON bp.title = s.satici
 WHERE EXISTS (SELECT 1 FROM catalog.product_variants pv
                WHERE pv.id = s.variant_id::uuid);

-- `product_id` KOLONU HER KURULUMDA OLMAYABİLİR.
--
-- Listeleme göçü 002 bu kolonu ekliyor ve NOT NULL yapıyor. Göç defteri
-- henüz 001'de duran bir veritabanında kolon yok; o yüzden satırlar
-- kolonun varlığına bakılarak yazılıyor. Kolon sonradan eklendiğinde göç
-- adımı ürün kimliğini varyant kaydından geri dolduruyor.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns
                WHERE table_schema = 'listing'
                  AND table_name = 'channel_publications'
                  AND column_name = 'product_id') THEN
        EXECUTE $sql$
            INSERT INTO listing.channel_publications
                (id, seller_id, product_id, variant_id, channel,
                 target_partner_id, barcode, merchant_sku, list_price,
                 sale_price, stock, vat_rate, external_id,
                 external_status, external_status_at, last_error,
                 created_at, updated_at)
            SELECT id, seller_id, product_id, variant_id, channel,
                   target_partner_id, barcode, merchant_sku, list_price,
                   sale_price, stock, vat_rate, external_id,
                   external_status, external_status_at, last_error,
                   created_at, updated_at
              FROM tohum_ilan
        $sql$;
    ELSE
        EXECUTE $sql$
            INSERT INTO listing.channel_publications
                (id, seller_id, variant_id, channel,
                 target_partner_id, barcode, merchant_sku, list_price,
                 sale_price, stock, vat_rate, external_id,
                 external_status, external_status_at, last_error,
                 created_at, updated_at)
            SELECT id, seller_id, variant_id, channel,
                   target_partner_id, barcode, merchant_sku, list_price,
                   sale_price, stock, vat_rate, external_id,
                   external_status, external_status_at, last_error,
                   created_at, updated_at
              FROM tohum_ilan
        $sql$;
    END IF;
END
$$;

-- `listing_title` KOLONU DA HER KURULUMDA OLMAYABİLİR.
--
-- Listeleme göçü 003 bu kolonu ekliyor. Göç defteri 002'de duran bir
-- veritabanında kolon yok; betiğin orada da patlamaması gerekiyor.
--
-- NEDEN AYRI ADIM, INSERT'İN İÇİNDE DEĞİL: kolon varlığı iki ayrı
-- soruya bakıyor (`product_id` ve `listing_title`) ve ikisini tek
-- INSERT'te birleştirmek dört ayrı gövde yazmak olurdu. Başlık
-- türetilmiş veri; satır yazıldıktan sonra üstüne yazılması bir şey
-- bozmuyor.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns
                WHERE table_schema = 'listing'
                  AND table_name = 'channel_publications'
                  AND column_name = 'listing_title') THEN
        EXECUTE $sql$
            UPDATE listing.channel_publications cp
               SET listing_title = t.listing_title
              FROM tohum_ilan t
             WHERE t.id = cp.id
        $sql$;
    END IF;
END
$$;

COMMIT;


-- -------------------------------------------------------------------------
-- 8 · DOĞRULAMA
-- -------------------------------------------------------------------------
-- Dosya çalıştıktan sonra ne yazıldığını göstermek için. Hiçbir şeyi
-- değiştirmiyor.

\echo ''
\echo '--- Ürünler ---'
SELECT p.id, p.title, p.group_code,
       (SELECT c.name FROM catalog.product_categories c
         WHERE c.id = p.category_id) AS kategori,
       (SELECT count(*) FROM catalog.product_variants v
         WHERE v.product_id = p.id) AS varyant,
       (SELECT count(*) FROM catalog.product_images g
         WHERE g.product_id = p.id) AS gorsel
  FROM catalog.products p
 WHERE p.id IN ('71000000-0000-4000-8000-000000000001'::uuid,
                '71000000-0000-4000-8000-000000000002'::uuid,
                '71000000-0000-4000-8000-000000000003'::uuid)
 ORDER BY p.title;

\echo ''
\echo '--- İlanlar: ürün x satıcı x kanal ---'
-- İLAN BAŞLIĞI BU SORGUDA YOK: `listing_title` kolonu göç 003'le
-- geliyor ve 002'de duran bir veritabanında kolona adıyla bakmak bu
-- doğrulama sorgusunu düşürürdü. Başlığın yazıldığı yukarıdaki adım
-- zaten kolon varlığını kontrol ediyor.
--
-- HAM STATÜ, STOK VE FİYAT YAN YANA: üst kova ile alt durum sunucuda
-- bu üç değerden türüyor. Aynı ham statünün farklı stok/fiyatla farklı
-- alt duruma düştüğü buradan görünüyor.
SELECT p.title, bp.title AS satici, cp.channel, cp.external_status,
       v.label, cp.stock, cp.sale_price,
       left(cp.last_error, 48) AS sebep
  FROM listing.channel_publications cp
  JOIN catalog.product_variants v ON v.id = cp.variant_id
  JOIN catalog.products p ON p.id = v.product_id
  LEFT JOIN partners.business_partners bp ON bp.id = cp.target_partner_id
 WHERE p.id IN ('71000000-0000-4000-8000-000000000001'::uuid,
                '71000000-0000-4000-8000-000000000002'::uuid,
                '71000000-0000-4000-8000-000000000003'::uuid)
 ORDER BY p.title, v.position, bp.title, cp.channel;

\echo ''
\echo '--- Gönderim işleri (BOŞ OLMALI: bu dosya o tabloya yazmıyor) ---'
SELECT count(*) AS gonderim_isi FROM listing.product_dispatches;

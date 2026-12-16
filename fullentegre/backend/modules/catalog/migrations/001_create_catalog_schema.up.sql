-- Katalog şeması. Şema adı tekil kalabiliyor: CATALOG, ORDER gibi ayrılmış
-- bir kelime değil, her sorguda tırnak gerektirmiyor.
--
-- Stok ve Üretim ayrı şema DEĞİL. İkisi de burada, çünkü ayrı context
-- olmadıklarına karar verildi (ADR-0041): kalem açılınca stoğu doğuyor,
-- reçete değişince tüketimi değişiyor — birlikte değişiyorlar.
CREATE SCHEMA IF NOT EXISTS catalog;

-- ───────────────────────────────────────────────────────────────────────────
-- Birim: stoğun tutulduğu ölçü.
--
-- Liste KAPALI DEĞİL. Kullanıcı kendi birimini açabiliyor, çünkü tükettiği
-- birim satın aldığı birimden farklı olabiliyor: parfüm şişeyle alınıyor,
-- fısla tükeniyor; birim fıs oluyor.
-- ───────────────────────────────────────────────────────────────────────────
CREATE TABLE catalog.units (
    id         UUID        PRIMARY KEY,
    -- Kayıt sahipliği (ADR-0036): hiçbir sorgu yalnız id ile çalışmaz.
    seller_id  UUID        NOT NULL,  -- ADR-0036
    name       VARCHAR     NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT ck_units_name CHECK (length(btrim(name)) > 0)
);

-- Aynı satıcıda iki kere "kg" olmaz. Satıcı da anahtarda: iki satıcının aynı
-- birim adını kullanması engellenmiyor.
CREATE UNIQUE INDEX uq_units_name ON catalog.units (seller_id, lower(btrim(name)));

-- ───────────────────────────────────────────────────────────────────────────
-- Marka. Kalemin özniteliği, bir iş ortağı değil; o yüzden partners'ta değil
-- burada (partners.business_partners rol taşıyan taraf kayıtlarını tutuyor).
-- ───────────────────────────────────────────────────────────────────────────
CREATE TABLE catalog.brands (
    id         UUID        PRIMARY KEY,
    seller_id  UUID        NOT NULL,  -- ADR-0036
    name       VARCHAR     NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT ck_brands_name CHECK (length(btrim(name)) > 0)
);

CREATE UNIQUE INDEX uq_brands_name ON catalog.brands (seller_id, lower(btrim(name)));

-- ───────────────────────────────────────────────────────────────────────────
-- Kalem: dükkana giren her şey. Satılan mal, üretime giren malzeme, kargo
-- poşeti, makinenin kesme bıçağı — hepsi aynı tipte kayıt (ADR-0041).
--
-- "Ham madde mi mamul mü" diye bir kolon YOK. Ayrım sektöre göre değişiyor ve
-- zamanla dönüyor; aynı kayıt iki tip arasında gidip gelirse geçmiş bozulur.
-- Al-sat mı üretilen mi sorusunun cevabı da burada değil: bileşen satırı
-- var mı yok mu, ondan okunuyor.
--
-- on_hand (eldeki miktar) diye bir kolon da YOK. Bakiye stock_movements
-- üzerinden toplanarak okunuyor. Kolon tutulursa kolon ile defter birbirinden
-- ayrılıyor ve hangisinin doğru olduğunu söyleyen bir şey kalmıyor.
-- ───────────────────────────────────────────────────────────────────────────
CREATE TABLE catalog.items (
    id                  UUID        PRIMARY KEY,
    seller_id           UUID        NOT NULL,  -- ADR-0036

    -- Dört zorunlu alan: ad, stok kodu, birim, tür.
    name                VARCHAR     NOT NULL,
    stock_code          VARCHAR     NOT NULL,
    unit_id             UUID        NOT NULL
        REFERENCES catalog.units (id),
    -- Tür, kalemin NE OLDUĞUNU değil, tüketildiğinde maliyetin NEREYE
    -- BİNDİĞİNİ söylüyor. Ayırt edici soru: ürünün içine giriyor mu.
    item_type           VARCHAR     NOT NULL,

    barcode             VARCHAR     NOT NULL DEFAULT '',
    -- Faturaya ve fiyat hesabına giren oran. Özellik değil gerçek kolon:
    -- özellik serbest metin ve hesap yapan kod serbest metne güvenemiyor.
    vat_rate            NUMERIC(5,2),
    -- Altına düşüldüğünde uyarı doğuran miktar.
    low_stock_threshold NUMERIC(18,6),

    brand_id            UUID
        REFERENCES catalog.brands (id),
    -- Tek depo varsayımı: raf düz bir metin, bakiyeyi BÖLMÜYOR. Çok depoya
    -- geçilirse bakiye kalem × depo başına olur ve her harekete depo gerekir.
    shelf_location      VARCHAR     NOT NULL DEFAULT '',
    purchase_url        VARCHAR     NOT NULL DEFAULT '',
    description         TEXT        NOT NULL DEFAULT '',

    -- "Bu kalemi genelde X'ten alıyorum" — fiş açılırken hazır gelsin diye.
    -- Kalemin SABİT tedarikçisi değil; gerçek tedarikçi hareketin alanı,
    -- çünkü aynı kalem üç ayrı tedarikçiden girebiliyor. İş ortakları
    -- context'inin kaydına işaret ediyor, yabancı anahtar YOK (ADR-0016:
    -- başka şemaya SELECT atılmıyor, erişim gateway ile).
    default_supplier_id UUID,

    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT ck_items_name       CHECK (length(btrim(name)) > 0),
    CONSTRAINT ck_items_stock_code CHECK (length(btrim(stock_code)) > 0),
    CONSTRAINT ck_items_type       CHECK (
        item_type IN ('production_component', 'fulfillment_consumable', 'operating_supply')
    ),
    CONSTRAINT ck_items_vat_rate   CHECK (vat_rate IS NULL OR vat_rate >= 0),
    CONSTRAINT ck_items_threshold  CHECK (low_stock_threshold IS NULL OR low_stock_threshold >= 0)
);

-- İki kalem aynı stok kodunu taşıyamaz. Satıcı da anahtarda: iki ayrı
-- satıcının aynı stok kodunu kullanması engellenmiyor.
CREATE UNIQUE INDEX uq_items_stock_code
    ON catalog.items (seller_id, lower(btrim(stock_code)));

-- Kalem listesi her zaman satıcıya göre daraltılıyor.
CREATE INDEX ix_items_seller_name ON catalog.items (seller_id, name);
CREATE INDEX ix_items_seller_type ON catalog.items (seller_id, item_type);
-- Fiş ve reçete arama kutusu barkoddan da arıyor.
CREATE INDEX ix_items_seller_barcode
    ON catalog.items (seller_id, barcode) WHERE barcode <> '';

-- ───────────────────────────────────────────────────────────────────────────
-- Özellik: hiçbir şey tüketmeyen bilgi. Anahtar : değer çifti.
--
-- Liste KAPALI DEĞİL ve bilerek öyle: sektöre göre değişen her şey buraya
-- giriyor (gramaj, renk, mikron, lot, son kullanma). Sabit kolon açılırsa
-- mobilyacı "ağaç türü", gıdacı "son kullanma" kolonu ister ve kalem tablosu
-- hiçbir sektöre yetmeyecek kadar şişer.
-- ───────────────────────────────────────────────────────────────────────────
CREATE TABLE catalog.item_attributes (
    id         UUID        PRIMARY KEY,
    seller_id  UUID        NOT NULL,  -- ADR-0036
    item_id    UUID        NOT NULL
        REFERENCES catalog.items (id) ON DELETE CASCADE,
    attr_key   VARCHAR     NOT NULL,
    -- Değer boş olabilir: "bu kalemde şu anahtar var ama değeri henüz yok".
    attr_value VARCHAR     NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT ck_item_attributes_key CHECK (length(btrim(attr_key)) > 0)
);

-- Aynı kalemde aynı anahtar iki kere olmaz.
CREATE UNIQUE INDEX uq_item_attributes_key
    ON catalog.item_attributes (item_id, lower(btrim(attr_key)));

CREATE INDEX ix_item_attributes_seller ON catalog.item_attributes (seller_id, item_id);

-- ───────────────────────────────────────────────────────────────────────────
-- Bileşen satırı: "bu kalem neyden oluşur".
--
-- quantity, ÜST KALEMİN BİR BİRİMİ için tükenen miktardır. Yön önemli ve
-- tersi hesaplanamıyor: "1 bobinden kaç poşet çıkar" sorusunun cevabı yok,
-- çünkü her bobinin gramajı farklı. Cevabı olan soru "1 poşet için kaç kg
-- bobin" — ölçülebilir ve sabit.
--
-- Satırın birimi BURADA TUTULMUYOR: bileşen kaleminin kendi biriminden
-- geliyor. İki birim arasında sabit bir çevrim olmadığı için başka birimde
-- miktar yazılamıyor (ADR-0041 §4).
--
-- Yapı ağaç değil ÇİZGE: aynı bileşen birbirinden bağımsız birçok kalemde
-- geçebiliyor. Tek yasak kalemin kendini DOLAYLI olarak içermesi; o kontrol
-- domain'de, satır eklenirken yapılıyor (çevrimin hangi kalemlerden geçtiği
-- kullanıcıya gösterilmek zorunda, tetikleyici bunu yapamıyor).
-- ───────────────────────────────────────────────────────────────────────────
CREATE TABLE catalog.component_lines (
    id                UUID          PRIMARY KEY,
    seller_id         UUID          NOT NULL,  -- ADR-0036
    item_id           UUID          NOT NULL
        REFERENCES catalog.items (id) ON DELETE CASCADE,
    component_item_id UUID          NOT NULL
        REFERENCES catalog.items (id),

    -- Altı ondalık hane. numeric(14,3) YETMİYOR: reçete miktarı üst kalemin
    -- bir birimi için yazıldığı için küçülüyor — 0,0233 kg iplik/adet üç
    -- hanede 0,023'e yuvarlanıyor ve 18.000 adette 5,4 kg sapma veriyor.
    -- double precision de olmaz: kayan nokta toplamada sapıyor, defterin tek
    -- işi toplamak.
    quantity          NUMERIC(18,6) NOT NULL,
    -- Satır notu: miktarın neden o kadar olduğunu anlatan serbest metin.
    note              VARCHAR       NOT NULL DEFAULT '',

    created_at        TIMESTAMPTZ   NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ   NOT NULL DEFAULT now(),

    -- Sıfır ve eksi miktar anlamsız: tüketmeyen bir satır satır değildir.
    CONSTRAINT ck_component_lines_quantity CHECK (quantity > 0),
    -- Doğrudan kendini içerme. Dolaylı çevrim buradan yakalanamıyor,
    -- o domain'in işi; bu kısıt yalnız en bariz hatayı veritabanında kesiyor.
    CONSTRAINT ck_component_lines_self     CHECK (item_id <> component_item_id)
);

-- Aynı bileşen bir kalemin reçetesinde iki satır olmaz; miktar tek satırda
-- toplanır.
CREATE UNIQUE INDEX uq_component_lines_pair
    ON catalog.component_lines (item_id, component_item_id);

-- "Bu kalem hangi reçetelerde geçiyor" sorusu çevrim kontrolünün ve
-- "bileşeni silince ne etkilenir" sorusunun temeli.
CREATE INDEX ix_component_lines_component
    ON catalog.component_lines (seller_id, component_item_id);

-- ───────────────────────────────────────────────────────────────────────────
-- Fiş: birden çok hareketin ortak başlığı.
--
-- Neden ayrı tablo ve neden başlık her satırda tekrarlanmıyor: "bu fişi
-- toptan kapat" ve "irsaliye numarasıyla ara" başlığın TEK SATIR olmasını
-- gerektiriyor. Tekrarlayan başlıkta aynı fişin iki satırı farklı tedarikçi
-- söyleyebilir ve hangisinin doğru olduğunu söyleyen bir şey olmaz.
--
-- Tek teslimatta on kalem geliyor; eski sistemde on kalem tek tek bulunup on
-- kere giriliyordu. Fiş bunu tek kaydetmeye indiriyor.
-- ───────────────────────────────────────────────────────────────────────────
CREATE TABLE catalog.stock_documents (
    id                   UUID        PRIMARY KEY,
    seller_id            UUID        NOT NULL,  -- ADR-0036

    -- Fiş türü satırların YÖNÜNÜ ve ekranda hangi alanların sorulacağını
    -- belirliyor. count (sayım) tek istisna: aynı fişte iki yön taşıyor,
    -- çünkü sayımdan sonra bazı kalem fazla bazısı eksik çıkıyor.
    kind                 VARCHAR     NOT NULL,
    document_date        DATE        NOT NULL,

    -- Yalnız goods_receipt fişinde dolu. İş ortakları context'inin kaydına
    -- işaret ediyor, yabancı anahtar yok (ADR-0016).
    supplier_id          UUID,
    waybill_no           VARCHAR     NOT NULL DEFAULT '',

    -- Sayım fişinde kim saydı.
    counted_by           VARCHAR     NOT NULL DEFAULT '',

    -- Bu fiş hangi fişi kapatıyor. Yanlış girilmiş fiş satır satır
    -- düzeltilmiyor; satırlarının tersini taşıyan tek bir ters fişle kapanıyor.
    reverses_document_id UUID
        REFERENCES catalog.stock_documents (id),

    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT ck_stock_documents_kind CHECK (
        kind IN ('goods_receipt', 'issue', 'scrap', 'count')
    ),
    -- Tedarikçi YALNIZ mal girişinde olabiliyor; diğer türlerde sorulmuyor.
    --
    -- Mal girişinde zorunlu DEĞİL: bütün satırları üretim olan fişin
    -- tedarikçisi yok, kimseden mal alınmamış, dükkânda üretilmiş. Zorunluluk
    -- satır bazında ve application katmanında — satın alınan bir satır varsa
    -- tedarikçi isteniyor (domain.NewStockDocument). Burada tutulamıyor
    -- çünkü koşul fişin satırlarına bakıyor, başlığına değil.
    CONSTRAINT ck_stock_documents_supplier CHECK (
        kind = 'goods_receipt' OR supplier_id IS NULL
    )
);

-- Bir fiş yalnız BİR KERE kapatılabilir (spec: ikinci ters fiş oluşmaz).
CREATE UNIQUE INDEX uq_stock_documents_reverses
    ON catalog.stock_documents (reverses_document_id)
    WHERE reverses_document_id IS NOT NULL;

CREATE INDEX ix_stock_documents_seller_date
    ON catalog.stock_documents (seller_id, document_date DESC);
-- "Bu tedarikçiden hangi kalemler gelmiş" sorusu bu indeksten geçiyor.
CREATE INDEX ix_stock_documents_supplier
    ON catalog.stock_documents (seller_id, supplier_id)
    WHERE supplier_id IS NOT NULL;
CREATE INDEX ix_stock_documents_waybill
    ON catalog.stock_documents (seller_id, waybill_no)
    WHERE waybill_no <> '';

-- ───────────────────────────────────────────────────────────────────────────
-- Hareket: eldeki miktarı değiştiren her olay.
--
-- quantity İŞARETLİ. Giriş artı, çıkış ve fire eksi, sayım farkı iki yönde
-- de olabiliyor. Yön ayrı bir kolonda tutulmuyor çünkü defterin tek işi
-- toplamak: işaretli kolonda bakiye tek bir SUM, işaretsiz kolonda her sorgu
-- yönü hesaba katmak zorunda ve bir yerde atlanırsa bakiye sessizce yanlış
-- çıkıyor. Ekran mutlak değeri ve yön işaretini gösteriyor; kullanıcı eksi
-- sayı görmüyor.
--
-- kind hareketin NİÇİN doğduğunu söylüyor. sale, production_output ve
-- production_consumption elle girilmiyor; sipariş ve üretim kaydı doğuruyor.
-- ───────────────────────────────────────────────────────────────────────────
CREATE TABLE catalog.stock_movements (
    id                   UUID          PRIMARY KEY,
    seller_id            UUID          NOT NULL,  -- ADR-0036
    -- Tek başına duran hareket yok: her hareket bir fişin satırı. Üretim
    -- kaydının doğurduğu hareketler production_record_id taşıyor.
    document_id          UUID
        REFERENCES catalog.stock_documents (id) ON DELETE CASCADE,
    item_id              UUID          NOT NULL
        REFERENCES catalog.items (id),

    kind                 VARCHAR       NOT NULL,
    quantity             NUMERIC(18,6) NOT NULL,
    unit_price           NUMERIC(18,4),

    -- Satır tedarikçisi. Üstteki ortak tedarikçi satırları dolduruyor ama
    -- satır kendi değerini taşıyabiliyor: iki tedarikçinin malı aynı gün
    -- geldiyse iki fiş açmak gerekmiyor.
    supplier_id          UUID,

    -- Fire ve çıkışta sebep kapalı listeden. Sebep serbest metin olursa aynı
    -- sebep beş yazımla girilir ve fire analizi gruplanamaz. other seçilirse
    -- serbest not zorunlu — listede olmayan sebep kaydı engellemesin diye.
    reason               VARCHAR       NOT NULL DEFAULT '',
    reason_note          VARCHAR       NOT NULL DEFAULT '',

    -- Bu hareket hangi hareketi kapatıyor. Kaydedilmiş hareket düzenlenmiyor
    -- ve silinmiyor; iki satırın toplamı sıfır çıkıyor ve bakiye
    -- kendiliğinden düzeliyor — ayrıca bir düzeltme kodu gerekmiyor.
    reverses_movement_id UUID
        REFERENCES catalog.stock_movements (id),

    created_at           TIMESTAMPTZ   NOT NULL DEFAULT now(),

    CONSTRAINT ck_stock_movements_kind CHECK (
        kind IN ('opening', 'goods_receipt', 'issue', 'scrap', 'count_adjustment',
                 'production_output', 'production_consumption', 'sale', 'reversal')
    ),
    -- Sıfır hareket hiçbir şey anlatmıyor.
    CONSTRAINT ck_stock_movements_quantity   CHECK (quantity <> 0),
    CONSTRAINT ck_stock_movements_unit_price CHECK (unit_price IS NULL OR unit_price >= 0),
    -- other seçildiyse not zorunlu.
    CONSTRAINT ck_stock_movements_reason_note CHECK (
        reason <> 'other' OR length(btrim(reason_note)) > 0
    )
);

-- Bir hareket yalnız BİR KERE kapatılabilir (spec: ikinci ters hareket
-- oluşmaz).
CREATE UNIQUE INDEX uq_stock_movements_reverses
    ON catalog.stock_movements (reverses_movement_id)
    WHERE reverses_movement_id IS NOT NULL;

-- Bakiyenin okunduğu indeks. Kalem listesi kalem başına ayrı sorgu atmıyor;
-- tek bir gruplanmış toplamla çalışıyor ve bu indeksi kullanıyor.
CREATE INDEX ix_stock_movements_seller_item
    ON catalog.stock_movements (seller_id, item_id);
CREATE INDEX ix_stock_movements_document
    ON catalog.stock_movements (document_id);

-- ───────────────────────────────────────────────────────────────────────────
-- Üretim kaydı: reçetenin tek seferde işletildiği olay.
--
-- Üretilen kalemin girişi ve reçetedeki bileşenlerin çıkışı AYNI KAYITTAN
-- doğuyor. Bileşenler tek tek çıkış fişine yazılmıyor.
-- ───────────────────────────────────────────────────────────────────────────
CREATE TABLE catalog.production_records (
    id                 UUID          PRIMARY KEY,
    seller_id          UUID          NOT NULL,  -- ADR-0036
    item_id            UUID          NOT NULL
        REFERENCES catalog.items (id),

    produced_quantity  NUMERIC(18,6) NOT NULL,
    record_date        DATE          NOT NULL,
    note               VARCHAR       NOT NULL DEFAULT '',

    created_at         TIMESTAMPTZ   NOT NULL DEFAULT now(),

    CONSTRAINT ck_production_records_quantity CHECK (produced_quantity <> 0)
);

CREATE INDEX ix_production_records_seller_date
    ON catalog.production_records (seller_id, record_date DESC);
CREATE INDEX ix_production_records_item
    ON catalog.production_records (seller_id, item_id);

-- ───────────────────────────────────────────────────────────────────────────
-- Dondurulmuş reçete kopyası: üretim kaydının o günkü reçeteyi taşıdığı yer.
--
-- Kayıt reçeteye BAĞLI KALMIYOR. Hangi bileşenden ne kadar tüketildiği
-- kaydın kendisinde yazılı; reçete sonradan düzeltilince geçmiş üretim
-- kayıtları değişmiyor. Reçete miktarları başta tahmin olarak girilip
-- veriyle düzeltilebiliyor (420 kg / 18.000 adet = 0,0233) ve bu düzeltme
-- geçmişi bozmuyor.
--
-- Neden satır satır tablo, JSON kolonu değil: ters kayıt bu kopyadaki her
-- bileşen için bir hareket yazmak zorunda ve ürün analizi "bu bileşen geçen
-- ay kaç üretimde kaç kilo tükendi" diye sormak zorunda. İkisi de satır
-- bazında sorgu. Aynı kalıp orders.orders'ta da var: müşteri anlık görüntüsü
-- kolon olarak saklanıyor, blob olarak değil.
--
-- unit_name kopyalanıyor, unit_id DEĞİL: birim kaydı sonradan yeniden
-- adlandırılsa bile kaydın anlattığı şey değişmesin.
-- ───────────────────────────────────────────────────────────────────────────
CREATE TABLE catalog.production_components (
    id                UUID          PRIMARY KEY,
    seller_id         UUID          NOT NULL,  -- ADR-0036
    record_id         UUID          NOT NULL
        REFERENCES catalog.production_records (id) ON DELETE CASCADE,
    component_item_id UUID          NOT NULL
        REFERENCES catalog.items (id),

    -- Reçetedeki birim miktar (üst kalemin bir birimi için).
    unit_quantity     NUMERIC(18,6) NOT NULL,
    -- unit_quantity × produced_quantity. Hesaplanabilir olduğu hâlde
    -- saklanıyor: tüketilen miktar kaydın anlattığı şeyin kendisi ve
    -- yuvarlama kararı kayıt anında verilmiş olmak zorunda.
    total_quantity    NUMERIC(18,6) NOT NULL,
    unit_name         VARCHAR       NOT NULL,

    CONSTRAINT ck_production_components_unit_qty  CHECK (unit_quantity > 0),
    CONSTRAINT ck_production_components_total_qty CHECK (total_quantity <> 0),
    CONSTRAINT ck_production_components_unit_name CHECK (length(btrim(unit_name)) > 0)
);

CREATE UNIQUE INDEX uq_production_components_pair
    ON catalog.production_components (record_id, component_item_id);
CREATE INDEX ix_production_components_item
    ON catalog.production_components (seller_id, component_item_id);

-- ───────────────────────────────────────────────────────────────────────────
-- Hareketin üretim kaydına bağı.
--
-- ALTER ile ekleniyor çünkü iki tablo birbirine bakıyor: hareket üretim
-- kaydına işaret ediyor, üretim kaydı da hareket doğuruyor. Biri önce
-- yaratılmak zorunda.
--
-- Bir hareket EN AZ bir sahip taşıyor: ya bir fişin ya bir üretim kaydının
-- satırı. Sahipsiz hareket defterde izlenemez.
--
-- İKİSİ BİRDEN olabiliyor ve bu bilerek böyle. Reçetesi olan kaleme mal
-- girişi yapılınca aynı fiş hem üretilen kalemin girişini hem bileşenlerin
-- çıkışını doğuruyor; o hareketler hem fişe hem üretim kaydına bağlı.
-- Fişe bağlı olmaları ters fişin onları da geri almasını sağlıyor, üretim
-- kaydına bağlı olmaları hangi reçeteyle tükendiklerini saklıyor.
-- ───────────────────────────────────────────────────────────────────────────
ALTER TABLE catalog.stock_movements
    ADD COLUMN production_record_id UUID
        REFERENCES catalog.production_records (id) ON DELETE CASCADE;

ALTER TABLE catalog.stock_movements
    ADD CONSTRAINT ck_stock_movements_owner CHECK (
        document_id IS NOT NULL OR production_record_id IS NOT NULL
    );

CREATE INDEX ix_stock_movements_production
    ON catalog.stock_movements (production_record_id)
    WHERE production_record_id IS NOT NULL;

-- ───────────────────────────────────────────────────────────────────────────
-- Üretim kaydının fişe bağı.
--
-- Üretim kaydı kendi ekranından açılmıyor; reçetesi olan kaleme mal girişi
-- yapılınca fişin içinden doğuyor. Kullanıcı "100 poşet girdi" diyor,
-- bileşen miktarlarını yazmıyor — reçeteden hesaplanıyor.
--
-- Bağ ters fiş için gerekli: fiş kapatılınca o fişten doğan üretim kaydının
-- hareketleri de geri alınıyor. Kaydın kendisi yerinde duruyor; o gün ne
-- üretildiği ve hangi reçeteyle üretildiği silinmiyor.
--
-- NULL olabiliyor: kalem açılışında verilen başlangıç miktarı reçeteyi
-- işletmiyor ve gelecekte satıştan doğacak üretim kaydının fişi olmayacak.
-- ───────────────────────────────────────────────────────────────────────────
ALTER TABLE catalog.production_records
    ADD COLUMN document_id UUID
        REFERENCES catalog.stock_documents (id);

CREATE INDEX ix_production_records_document
    ON catalog.production_records (document_id)
    WHERE document_id IS NOT NULL;

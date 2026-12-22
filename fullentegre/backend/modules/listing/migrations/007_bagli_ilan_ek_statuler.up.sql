-- ROL:     DRIVEN ADAPTER
--          Bağlı ilanın (channel_publications) AYNI ANDA taşıdığı öteki
--          ham statüler.
-- KALIP:   -

-- ══════════════════════════════════════════════════════════════════════
-- NEDEN BAĞLI İLANA DA GEREKİYOR
-- ══════════════════════════════════════════════════════════════════════
--
-- 006 bu kolonu bağlanmamış ilanlara (unlinked_listings) ekledi ve kova
-- sayıları orada pazaryerinin paneliyle tuttu. Bağlı ilanlarda (bir ana
-- ürüne bağlanmış olanlar) ise kolon yoktu: mutabakat döngüsü yalnız
-- BASKIN statüyü yazıyordu ve ikincil bayraklar (aynı anda hem arşiv hem
-- kara liste gibi) kayboluyordu.
--
-- Sonuç: bir ürün bir ana ürüne bağlanır bağlanmaz, o ilan arşiv/kara
-- liste gibi kesişen kovalarda eksik sayılmaya başlıyordu. Yazan
-- Teknoloji'nin bağlı ilanı olmadığı için fark şimdilik görünmüyordu ama
-- ürünler bağlandıkça uyuşmazlık gerçek bir hata olarak geri dönerdi.
--
-- DİZİ, BAĞLANMAMIŞ İLANDAKİYLE AYNI BİÇİM: değerler satırın kendi
-- özelliği; ayrı tablo bir JOIN daha ve ikinci bir temizlik yeri demek
-- olurdu.
--
-- BOŞ DİZİ VARSAYILAN: tek statü alanı döndüren pazaryerlerinde (n11,
-- Pazarama) hiç dolmuyor; NULL bırakılsaydı okuyan her yer iki hâli
-- ayırmak zorunda kalırdı.

ALTER TABLE listing.channel_publications
    ADD COLUMN IF NOT EXISTS extra_statuses text[] NOT NULL DEFAULT '{}';
